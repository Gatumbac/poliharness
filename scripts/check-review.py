"""Offline review PTY checks against the compiled TUI test binary."""
import itertools
import pathlib
import runpy
from terminal_fixture import private_home

helpers = runpy.run_path(str(pathlib.Path(__file__).with_name("check-onboarding.py")))
walk, marker = helpers["walk"], helpers["marker"]

for mode, proposal, campus in itertools.product(("plain", "inline"), (True, False), (True, False)):
    with private_home() as home:
        plain = mode == "plain"
        enter = b"1\n" if plain else b"\r"
        second = b"2\n" if plain else b"\x1b[B\r"
        third = b"3\n" if plain else b"\x1b[B\x1b[B\r"
        send = b"\n" if plain else b"\r"
        approval = "Autorizar esta sesión\n".encode() if plain else second
        work = pathlib.Path(home, "work")
        work.mkdir()
        fixture = pathlib.Path(__file__).resolve().parents[1] / "internal/provider/chatcompletions/testdata/review"
        files = ["proposal.md"] if proposal else ["inventory.go", "README.md", "inventory_test.go"]
        for name in files:
            (work / name).write_bytes((fixture / name).read_bytes())
        choose = (b"7\n" if plain else b"\x1b[B" * 6 + send) if proposal else third

        def update():
            path = work / ("proposal.md" if proposal else "README.md")
            change = "Updated: collect in May, analyze in June." if proposal else "Updated: install Go and run go run inventory.go."
            path.write_text(path.read_text().rstrip() + "\n" + change + "\n")
            return b"Revisa los cambios" + send

        source = [("Conectar Aula", enter), ("oculto", marker + b"\r"),
                  ("verificada", enter), ("Conectada", second)] if campus else [
                      ("Usar datos", enter), ("Ambas", second)]
        walk(home, mode, [("Bienvenido", enter), ("Ambas", enter)] + source + [
            ("fake4", enter),
            ("oculta", marker + b"\r"), ("alpha", second), ("conservar", enter),
            ("actualizada", enter), ("Ambas", third),
            ("Consulta general", b"/review" + send),
            ("evaluar", choose),
            ("Solo la actividad", second if not plain else third),
            ("Permitir lectura", b"Permitir lectura\n" if plain else second),
            ("Autorizar esta", approval),
            ("Sin determinar: " + ("Plantilla" if proposal else "Cumplimiento"), b"/report 2" + send),
            ("Criterio 2", b"Explica" + send if plain else b"\x1b"),
        ] + ([] if plain else [("Criterio 2", b"\x1b"), ("Pregúntale", b"Explica" + send)]) + [
            ("Respuesta sintética", update),
            # Inline repaint can reuse the previous line prefix. Match the unique changed suffix.
            ("Corrección comprobada" if plain else "comprobada", b"/new" + send),
            ("Nueva", b"/review" + send),
            ("evaluar", enter),
            ("Consulta general", b"/exit" + send),
        ], "1" if campus else "0")
        assert not any(marker in f.read_bytes() for f in pathlib.Path(home).rglob("*") if f.is_file())
