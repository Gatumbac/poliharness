"""Exercise the CLI test binary with a synthetic token and isolated home."""
import json
import os
import pty
import select
import subprocess
import sys
import time

from terminal_fixture import private_home, terminal_state

command = [sys.argv[1], "-test.run=^TestAcademicPTY$", "--"]
marker = b"synthetic-secret"


def interact(args, steps, code):
    master, slave = pty.openpty()
    original = terminal_state(slave)
    try:
        with subprocess.Popen(command + args, env=env, stdin=slave,
                              stdout=slave, stderr=slave) as proc:
            try:
                transcript = b""
                for prompt, answer in steps:
                    frame = b""
                    deadline = time.monotonic() + 6
                    while prompt not in frame or (args != ["--plain"] and terminal_state(slave) == original):
                        assert time.monotonic() < deadline, "prompt unavailable"
                        if select.select([master], [], [], .02)[0]:
                            frame += os.read(master, 4096)
                    transcript += frame
                    os.write(master, answer)
                assert proc.wait(timeout=6) == code
                while select.select([master], [], [], .02)[0]:
                    transcript += os.read(master, 4096)
                assert marker not in transcript
                assert original == terminal_state(slave)
            finally:
                if proc.poll() is None:
                    proc.kill()
    finally:
        os.close(master)
        os.close(slave)


with private_home() as home:
    env = dict(HOME=home, XDG_CONFIG_HOME=home)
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
    interact(["auth", "logout"], [(b"[s/N]", b"s\r")], 0)
