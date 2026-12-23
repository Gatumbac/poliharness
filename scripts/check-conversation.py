"""Offline conversation PTY checks against the compiled TUI test binary."""
import pathlib
import runpy
from terminal_fixture import private_home

helpers = runpy.run_path(str(pathlib.Path(__file__).with_name("check-onboarding.py")))
walk, marker = helpers["walk"], helpers["marker"]

for mode in ("plain", "inline"):
    with private_home() as home:
        plain = mode == "plain"
        enter = b"1\n" if plain else b"\r"
        second = b"2\n" if plain else b"\x1b[B\r"
        third = b"3\n" if plain else b"\x1b[B\x1b[B\r"
        send = b"\n" if plain else b"\r"
        approval = "Autorizar esta sesión\n".encode() if plain else second
        walk(home, mode, [
            ("Bienvenido", enter), ("Ambas", second), ("fake4", enter),
            ("oculta", marker + b"\r"), ("alpha", second), ("conservar", enter),
            ("actualizada", enter), ("Ambas", third),
        ] + ([("Consulta general", b"Pregunta" + send)] if plain else [
            ("/context", b"/"),
            ("1/17", b"permisos"),
            ("permisos▏", send),
            ("Sin autorización", b"Pregunta" + send),
        ]) + [
            ("Autorizar esta", approval),
            ("Respuesta sintética", b"/status" + send),
            ("vigente", b"/new" + send),
            ("Nueva", b"Pregunta" + send),
            ("Autorizar esta", enter),
            ("cancelada", b"/exit" + send),
        ])
        assert not any(marker in f.read_bytes() for f in pathlib.Path(home).rglob("*") if f.is_file())

# SGR wheel down scrolls three rows without changing focus or sending text.
with private_home() as home:
    walk(home, "wheel", [("Historial 0%", b"\x1b[<65;10;10M"), ("Wheel reached", b"\x04")])
