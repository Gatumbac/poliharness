"""Exercise the CLI test binary with a synthetic token and isolated home."""
import json
import os
import pty
import select
import subprocess
import sys
import time
import termios

from terminal_fixture import accepted_home, private_home, terminal_state

command = [sys.argv[1], "-test.run=^TestAcademicPTY$", "--"]
marker = b"synthetic-secret"


def interact(args, steps, code):
    master, slave = pty.openpty()
    termios.tcsetwinsize(slave, (35, 110))
    original = terminal_state(slave)
    try:
        with subprocess.Popen(command + args, env=env, stdin=slave,
                              stdout=slave, stderr=slave) as proc:
            try:
                transcript = b""
                for prompt, answer in steps:
                    frame = b""
                    deadline = time.monotonic() + 6
                    while prompt not in frame or (args and args != ["--plain"] and terminal_state(slave) == original):
                        assert time.monotonic() < deadline, (args, prompt)
                        if select.select([master], [], [], .02)[0]:
                            frame += os.read(master, 4096)
                    transcript += frame
                    os.write(master, answer() if callable(answer) else answer)
                assert proc.wait(timeout=6) == code
                while select.select([master], [], [], .02)[0]:
                    transcript += os.read(master, 4096)
                assert marker not in transcript and b"synthetic-other" not in transcript
                if args and args[0] == "review":
                    assert b"Conecta un proveedor de IA con poli ai login." in transcript
                assert original == terminal_state(slave)
            finally:
                if proc.poll() is None:
                    proc.kill()
    finally:
        os.close(master)
        os.close(slave)


with private_home() as home:
    env = dict(HOME=home, XDG_CONFIG_HOME=home, TERM="xterm-256color", NO_COLOR="1")
    if len(sys.argv) == 3 and sys.argv[2] == "campus-check":
        command[1] = "-test.run=^TestPersonalPTY$"
        args = ["campus-check"]
        token = (b"(oculto):", marker + b"\r")
        confirm = (b"[s/N]", b"s\r")
        interact(args, [(b"(oculto):", marker + b"\x03")], 130)
        interact(args, [token, (b"[s/N]", b"n\r")], 130)
        interact(args, [token, confirm, (b"Elige", b"1\r"), confirm,
                        (b"ALPHA", b"1\r"), confirm, (b"Actualizar tareas", b"3\r")], 0)
        assert not os.listdir(home)
        sys.exit(0)
    accepted_home(home)
    login = ["auth", "login"]
    interact(login, [(b"Token:", marker + b"\x03")], 130)
    interact(login, [(b"Token:", marker + b"\r"), (b"Elige", b"1\r"),
                     (b"[s/N]", b"s\r")], 0)
    interact(["--plain"], [(b"Bienvenido", b"3\n"), (b"Conectada", b"/exit\n")], 0)
    for args in (["courses"], ["tasks"], ["week"]):
        result = subprocess.run(command + args + ["--json"], env=env,
                                input=b"", capture_output=True, check=True, timeout=6)
        assert json.loads(result.stdout)["source"] == "canvas-espol"
        assert not result.stderr and marker not in result.stdout
    interact(["review", "--source", "canvas-espol", "--course", "1", "--id", "2"], [], 1)
    other = b"synthetic-other"
    interact(login, [(b"Token:", other + b"\r")], 1)
    interact(login, [(b"Token:", marker + b"\r"), (b"Elige", b"3\r")], 130)

    def replace_account():
        interact(["auth", "logout"], [(b"[s/N]", b"s\r")], 0)
        interact(login, [(b"Token:", other + b"\r"), (b"Elige", b"1\r"),
                         (b"[s/N]", b"s\r")], 0)
        return b"/courses\n"

    interact([], [(b"ALPHA", b"\x03")], 0)
    interact(["--plain"], [(b"ALPHA", replace_account),
                           ("cambió".encode(), b"/exit\n")], 0)
    for args, quit_keys in [([], b"\x03"), (["--plain"], b"/exit\n")]:
        interact(args, [(b"BETA", quit_keys)], 0)
    result = subprocess.run(command + ["courses", "--json"], env=env,
                            capture_output=True, check=True, timeout=6)
    assert b"BETA" in result.stdout and b"ALPHA" not in result.stdout
    interact(["auth", "logout"], [(b"[s/N]", b"s\r")], 0)
