"""Exercise the compiled academic panel with isolated synthetic associations."""
import json
import os
import pathlib
import pty
import select
import subprocess
import sys
from terminal_fixture import configuration, private_home, terminal_state
import termios
import time

exe = os.path.abspath(sys.argv[1])


def walk(plain, steps):
    master, slave = pty.openpty()
    termios.tcsetwinsize(slave, (35, 100))
    original = terminal_state(slave)
    args = [exe, "--plain"] if plain else [exe]
    start = time.monotonic()
    proc = subprocess.Popen(args, cwd=project, env=env, stdin=slave,
                            stdout=slave, stderr=slave)
    try:
        for i, (expected, keys) in enumerate(steps):
            frame = b""
            deadline = time.monotonic() + 5
            while expected.encode() not in frame:
                assert time.monotonic() < deadline and select.select([master], [], [], 4)[0], expected
                frame += os.read(master, 8192)
                assert root.encode() not in frame
                if plain:
                    assert b"\x1b" not in frame
            if i == 0:
                print(args[-1], expected, round((time.monotonic()-start)*1000, 2), "ms")
            os.write(master, keys)
        # A policy can exceed the macOS PTY buffer after its heading matches.
        # Keep reading so the child can finish printing and handle quit.
        deadline = time.monotonic() + 5
        tail = frame
        while proc.poll() is None:
            assert time.monotonic() < deadline, "terminal did not exit"
            if select.select([master], [], [], .05)[0]:
                tail += os.read(master, 8192)
                assert root.encode() not in tail
                if plain:
                    assert b"\x1b" not in tail
        assert proc.returncode == 0
        assert original == terminal_state(slave), (original, terminal_state(slave))
    finally:
        if proc.poll() is None:
            proc.kill()
            proc.wait()
        os.close(master)
        os.close(slave)


with private_home() as root:
    project = pathlib.Path(root, "project")
    project.mkdir()
    env = dict(HOME=root, XDG_CONFIG_HOME=root, TERM="xterm-256color", NO_COLOR="1")
    config = configuration(root)
    config.mkdir(mode=0o700, parents=True)
    record = config / "acceptance.json"
    walk(True, [("Antes de empezar", b"1\n"), ("Borrador 0.3", b"1\n"),
                ("Antes de empezar", b"2\n"), ("Borrador 0.4", b"/back\n"),
                ("Antes de empezar", b"4\n")])
    assert not record.exists()
    walk(False, [("Antes de empezar", b"\r"), ("Borrador 0.3", b"\r"),
                 ("Antes de empezar", b"\x1b[B\x1b[B\r"), ("Bienvenido", b"\x03")])
    assert json.loads(record.read_text()) == dict(version=1, termsVersion="0.3", privacyVersion="0.4")
    walk(True, [("Bienvenido", b"4\n"), ("Ver política", b"2\n"), ("Borrador", b"/quit\n")])
    record.write_text(record.read_text().replace("0.3", "0.1", 1))
    walk(True, [("Antes de empezar", b"3\n"), ("Bienvenido", b"/quit\n")])
    prefs = config / "onboarding.json"
    prefs.write_text(json.dumps(dict(version=1, completed=True, academicSource="demo")))
    prefs.chmod(0o600)
    walk(True, [("Tu semana", b"/courses\n"), ("Mis materias", b"1\n"),
                ("Propuesta", b"/week\n"), ("Mi semana", b"/tasks\n"),
                ("Mis actividades", b"8\n"), ("Filtrar actividades", b"2\n"),
                ("Mis actividades", b"1\n"), ("Instrucciones", b"1\n"),
                ("Muestra y reclutamiento", b"/quit\n")])
    walk(False, [("Tu semana", b"\x1b[B\r"), ("Mi semana", b"\r"),
                 ("Instrucciones", b"\x03")])
    for plain in (True, False):
        send = b"\n" if plain else b"\r"
        choose = b"2\n" if plain else b"\x1b[B\r"
        walk(plain, [("Tu semana", b"/link" + send),
                     ("Vincular una actividad", choose),
                     ("pedirá permiso", choose),
                     ("Actividad vinculada.", b"/links" + send),
                     ("Actividades vinculadas", b"1\n" if plain else b"\x1b"),
                     ("Consulta general" if plain else "IA sin configurar", b"/unlink" + send),
                     ("conservarán", choose),
                     ("Actividad desvinculada.", b"/exit" + send)])
    for task in ("inventory-01", "tests"):
        subprocess.run([exe, "link", "--course", "programming", "--id", task],
                       cwd=project, env=env, check=True, stdout=subprocess.DEVNULL)
    before = (config / "links.json").read_bytes()
    for plain in (True, False):
        walk(plain, [("Actividades vinculadas", b"1\n" if plain else b"\r"),
                     ("Tu trabajo actual", b"/exit\n" if plain else b"\x03")])
    assert before == (config / "links.json").read_bytes()
    assert not list(project.iterdir())
