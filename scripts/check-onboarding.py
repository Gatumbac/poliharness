"""Run with a temporary go test -c ./internal/tui binary, never real providers."""
import os
import pathlib
import pty
import select
import subprocess
import sys
from terminal_fixture import private_home, terminal_state
import termios
import time

marker = b"sample-token"
home_ready = "Actualizado: "


def walk(home, mode, steps, campus="0"):
    master, slave = pty.openpty()
    termios.tcsetwinsize(slave, (30, 100))
    original = terminal_state(slave)
    env = dict(HOME=home, XDG_CONFIG_HOME=home, TERM="xterm-256color",
               NO_COLOR="1", POLI_FAKE_CAMPUS=campus, POLI_FAKE_TERMINAL=mode)
    try:
        with subprocess.Popen([sys.argv[1], "-test.run=^TestFakeTerminal$"],
                              stdin=slave, stdout=slave, stderr=slave, env=env) as proc:
            try:
                for expected, keys in steps:
                    deadline = time.monotonic() + 5
                    frame = b""
                    while expected.encode() not in frame:
                        assert time.monotonic() < deadline and select.select([master], [], [], 4)[0], (mode, expected)
                        frame += os.read(master, 8192)
                        assert marker not in frame
                    os.write(master, keys() if callable(keys) else keys)
                assert proc.wait(timeout=5) == 0
                while select.select([master], [], [], 0)[0]:
                    assert marker not in os.read(master, 8192)
                assert original == terminal_state(slave), (original, terminal_state(slave))
            finally:
                if proc.poll() is None:
                    proc.kill()
    finally:
        os.close(master)
        os.close(slave)


if __name__ == "__main__":
    for mode in ("plain", "inline"):
        with private_home() as home:
            plain = mode == "plain"
            enter = b"1\n" if plain else b"\r"
            second = b"2\n" if plain else b"\x1b[B\r"
            third = b"3\n" if plain else b"\x1b[B\x1b[B\r"
            quit_keys = b"/exit\n" if plain else b"\x03"
            start = [("Bienvenido", enter), ("Ambas", second), ("fake4", enter)]
            walk(home, mode, start + [("oculta", marker + b"\x1b"), ("fake4", quit_keys)])
            assert not os.listdir(home)
            walk(home, mode, start + [("oculta", marker + b"\r"), ("alpha", second),
                                     ("conservar", second), ("sin cifrar", second),
                                     ("actualizada", enter), ("Ambas", third),
                                     ("Consulta general", quit_keys)])
            walk(home, mode, [("beta", quit_keys)])
            files = [p for p in pathlib.Path(home).rglob("*") if p.is_file()]
            assert [p.name for p in files if marker in p.read_bytes()] == ["credentials.json"]
        with private_home() as home:
            setup = [("Bienvenido", enter), ("Ambas", enter), ("Conectar Aula", enter)]
            walk(home, mode, setup + [("oculto", b"wait\r"), ("Comprobando", b"\x1b"),
                                      ("cancelada", quit_keys)], "1")
            refresh = [(home_ready, b"/refresh\n" if plain else b"r"),
                       ("Datos actualizados.", quit_keys)]
            walk(home, mode, setup + [("oculto", marker + b"\r"), ("verificada", second),
                                      ("sin cifrar", second), ("Conectada", third)] + refresh, "1")
            walk(home, mode, refresh, "1")
            down = b"\x1b[B"
            walk(home, mode, [(home_ready, b"/courses\n" if plain else down * 3 + enter),
                              ("Mis materias", enter), ("Propuesta", enter),
                              ("Instrucciones", enter), ("Muestra y reclutamiento", quit_keys)], "1")
            walk(home, mode, [(home_ready, b"/week\n" if plain else second),
                              ("Mi semana", quit_keys)], "1")
            walk(home, mode, [(home_ready, b"/tasks\n" if plain else third),
                              ("Mis actividades", b"8\n" if plain else b"f"),
                              ("Filtrar actividades", second), ("Mis actividades" if plain else "F filtrar", quit_keys)], "1")
            settings = b"/connections\n" if plain else down * 4 + enter
            manage_campus = "Ambas" if plain else "Administrar Aula Virtual Espol"
            walk(home, mode, [(home_ready, settings), (manage_campus, enter),
                              ("Desconectar cuenta", third),
                              (manage_campus, quit_keys)], "1")
            pathlib.Path(home, "work").mkdir()
            send = b"\n" if plain else enter
            walk(home, mode, [(home_ready, b"/link" + send),
                              ("Vincular una actividad", second),
                              ("pedirá permiso", second),
                              ("Actividad vinculada.", b"/links" + send),
                              ("Actividades vinculadas", enter if plain else b"\x1b"),
                              ("Consulta general" if plain else "IA sin configurar", b"/unlink" + send),
                              ("conservarán", second),
                              ("Actividad desvinculada.", quit_keys)], "1")
            retry = b"/refresh\n" if plain else b"r"
            walk(home, mode, [(home_ready, retry), ("No pudimos actualizar", retry),
                              ("Actualizada ", quit_keys)], "outage")
            walk(home, mode, [("Consultando", b"\x1b"),
                              ("Consulta cancelada", quit_keys)], "blocked")
            files = [p for p in pathlib.Path(home).rglob("*") if p.is_file()]
            assert [p.name for p in files if marker in p.read_bytes()] == ["academic-credentials.json"]
            walk(home, mode, [(home_ready, retry), ("expiró", quit_keys)], "expire")
            assert not any(pathlib.Path(home).rglob("academic-credentials.json"))
            walk(home, mode, [("Tu espacio de estudio",
                               b"/connections\n" if plain else enter),
                              (manage_campus, enter), ("Conectar Aula" if plain else "Sin conectar", enter),
                              ("oculto", marker + b"\r"), ("verificada", enter),
                              ("Conectada (solo esta sesión)" if plain else "Token temporal para esta sesión", third), (home_ready, quit_keys)], "1")
