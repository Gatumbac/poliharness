"""Run with python3 scripts/check-terminal.py /absolute/path/to/poli."""
import json
import os
import pty
import re
import select
import signal
import subprocess
import sys
from terminal_fixture import accepted_home, private_home, terminal_state
import termios
import time

binary = os.path.abspath(sys.argv[1])


def check(action, args=(), term="xterm-256color", background=None, walk=False):
    master, slave = pty.openpty()
    termios.tcsetwinsize(slave, (24, 80))
    original = terminal_state(slave)
    plain = bool(args) or term == "dumb"
    settings = dict(env, TERM=term)
    if background is not None:
        settings.pop("NO_COLOR")
        settings["COLORTERM"] = "truecolor"
    start = time.monotonic()
    try:
        with subprocess.Popen([binary, *args], stdin=slave, stdout=slave,
                              stderr=subprocess.PIPE, env=settings) as proc:
            try:
                data = b""
                target = b"> " if plain else b"PoliHarness"
                while target not in data:
                    assert time.monotonic() - start < 4 and select.select([master], [], [], 4)[0], data
                    data += os.read(master, 8192)
                if not plain:
                    assert "█".encode() in data
                if background is not None:
                    while b"\x1b]11;?" not in data:
                        assert select.select([master], [], [], 2)[0], data
                        data += os.read(master, 8192)
                    if background:
                        os.write(master, b"\x1b]11;rgb:" + background + b"\x07")
                        while b"38;2;" not in data:
                            assert time.monotonic() - start < 4 and select.select([master], [], [], 2)[0], data
                            data += os.read(master, 8192)
                if walk:
                    steps = [(b"2\n", b"cronograma"), (b"1\n", b"contactar"),
                             (b"3\n", b"Bienvenido")] if plain else [
                        (b"\x1b[B\r", b"cronograma"), (b"\r", b"contactar"),
                        (b"\x1b[A\r", b"Bienvenido")]
                    for keys, expected in steps:
                        os.write(master, keys)
                        frame = b""
                        while expected not in frame:
                            assert time.monotonic() - start < 6 and select.select([master], [], [], 2)[0], frame
                            frame += os.read(master, 8192)
                        data += frame
                ready = time.monotonic()
                termios.tcsetwinsize(slave, (12, 32))
                proc.send_signal(signal.SIGWINCH)
                if action is None:
                    os.close(master)
                    master = -1
                elif isinstance(action, bytes):
                    os.write(master, action)
                else:
                    proc.send_signal(action)
                # Drain color redraws while waiting. A full PTY output queue
                # can block the renderer before it restores the terminal.
                deadline = time.monotonic() + 4
                while master >= 0 and proc.poll() is None and time.monotonic() < deadline:
                    if select.select([master], [], [], .02)[0]:
                        data += os.read(master, 8192)
                code = proc.wait(timeout=max(0, deadline - time.monotonic()))
                end = time.monotonic()
                if master >= 0:
                    while select.select([master], [], [], 0)[0]:
                        data += os.read(master, 8192)
                    assert original == terminal_state(slave), (original, terminal_state(slave))
                    assert code == (128 + action if isinstance(action, int) else 0), (action, code, proc.stderr.read())
                    assert not proc.stderr.read()
                    frames = re.findall(rb"\x1b\[\?1049([hl])", data)
                    assert frames == ([] if plain else [b"h", b"l"]), frames
                    assert data.rfind(b"\x1b[?25l") <= data.rfind(b"\x1b[?25h")
                    if background is None:
                        assert b"\x1b]11;?" not in data
                        assert not re.search(rb"\x1b\[[0-9;:]+m", data), data
                    if plain:
                        assert b"\x1b" not in data
                return (ready - start) * 1000, (end - ready) * 1000
            finally:
                if proc.poll() is None:
                    proc.kill()
    finally:
        if master >= 0:
            os.close(master)
        os.close(slave)


with private_home() as home:
    env = dict(HOME=home, XDG_CONFIG_HOME=home, NO_COLOR="1",
               TEA_TRACE=os.path.join(home, "trace"), TEA_DEBUG="1")
    record = accepted_home(home)
    for action in (b"\x1b", b"\x03", b"\x04", signal.SIGINT, signal.SIGTERM, None):
        check(action)
    for action in (b"/help\n/exit\n", b"\x04", signal.SIGINT, signal.SIGTERM):
        check(action, ("--plain",))
    check(b"/quit\n", term="dumb")
    for background in (b"", b"0000/0000/0000", b"ffff/ffff/ffff"):
        check(b"\x03", background=background)
    check(b"\x03", walk=True)
    check(b"/quit\n", ("--plain",), walk=True)
    assert [p for p in record.parents[1].rglob("*") if p.is_file()] == [record]
    for args, expected in [((), 0), (("--plain",), 1), (("--plain", "tasks"), 2),
                           (("auth", "status", "--json"), 0), (("auth", "login"), 1),
                           (("courses", "--source", "canvas-espol"), 1),
                           (("courses", "--json"), 0), (("week", "--json"), 0),
                           (("--help",), 0), (("-h",), 0), (("demo",), 0),
                           (("tasks", "--json"), 0), (("version",), 0)]:
        p = subprocess.run([binary, *args], env=env, input=b"", capture_output=True, timeout=4)
        assert p.returncode == expected and b"\x1b" not in p.stdout + p.stderr
        assert bool(p.stderr) == bool(expected)
        if not args:
            assert p.stdout.startswith(b"Bienvenido a PoliHarness\nUso: poli")
        elif "--json" in args:
            json.loads(p.stdout)

    for sig in (signal.SIGINT, signal.SIGTERM):
        for hidden in (False, True):
            master, slave = pty.openpty()
            original = terminal_state(slave)
            try:
                with subprocess.Popen([binary, "ai", "login"], env=env,
                                      stdin=slave, stdout=slave, stderr=slave) as proc:
                    try:
                        for step in range(1 + hidden):
                            frame = b""
                            target = b"Introduce tu clave" if step else b"Elige el"
                            deadline = time.monotonic() + 4
                            while target not in frame or terminal_state(slave) == original:
                                assert time.monotonic() < deadline, "prompt not ready"
                                if select.select([master], [], [], .01)[0]:
                                    frame += os.read(master, 4096)
                            if hidden and not step:
                                os.write(master, b"1\r")
                        proc.send_signal(sig)
                        assert proc.wait(timeout=4) == 128 + sig
                        assert terminal_state(slave) == original
                    finally:
                        if proc.poll() is None:
                            proc.kill()
            finally:
                os.close(master)
                os.close(slave)

    for tty_input in (True, False):
        master, slave = pty.openpty()
        try:
            for args, expected in [((), 0), (("--plain",), 1)]:
                proc = subprocess.run([binary, *args], env=env, timeout=4,
                                      stdin=slave if tty_input else subprocess.DEVNULL,
                                      stdout=subprocess.PIPE if tty_input else slave,
                                      stderr=subprocess.PIPE)
                assert proc.returncode == expected
                if not args:
                    output = proc.stdout if tty_input else os.read(master, 4096)
                    assert output.startswith(b"Bienvenido a PoliHarness")
        finally:
            os.close(master)
            os.close(slave)
