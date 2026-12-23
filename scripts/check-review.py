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
        work = pathlib.Path(home, "work")
        work.mkdir()
        fixture = pathlib.Path(__file__).resolve().parents[1] / "internal/provider/chatcompletions/testdata/review"
        files = ["proposal.md"] if proposal else ["inventory.go", "README.md", "inventory_test.go"]
        for name in files:
            (work / name).write_bytes((fixture / name).read_bytes())
        choose = (b"7\n" if plain else b"\x1b[B" * 6 + send) if proposal else third
        if not plain:
            choose = (b"propuesta" if proposal else b"inventario") + send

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
            # The scope appears during startup, before the editor accepts input.
            ("Consulta general" if plain else "/context", b"/review" + send),
            ("evaluar", choose),
            ("Actividad y carpeta", b"Actividad y carpeta\n" if plain else third),
            (("Sin determinar: " + ("Plantilla" if proposal else "Cumplimiento")) if plain else "Ver informe", b"/report 2" + send),
            ("Criterio 2" if plain else "2 de ", b"Explica" + send if plain else b"\x1b"),
        ] + ([] if plain else [("Criterio 2", b"\x1b"), ("Escribe un mensaje…", b"Explica" + send)]) + [
            ("Respuesta sintética", update),
        ] + ([("Corrección comprobada", b"/new" + send)] if plain else [
            # The renderer can reuse cells from the previous reply. Wait for the
            # report action to return, then check the updated third finding.
            ("Ver informe", b"/report 3" + send),
            ("comprobada", b"\x1b"), ("Criterio 3", b"\x1b"),
            ("Escribe un mensaje…", b"/new" + send),
        ]) + [
            ("Nueva", b"/review" + send),
            ("evaluar", enter),
            ("Consulta general", b"/exit" + send),
        ], "1" if campus else "0")
        assert not any(marker in f.read_bytes() for f in pathlib.Path(home).rglob("*") if f.is_file())

for mode in ("inline", "plain"):
    with private_home() as home:
        work = pathlib.Path(home, "work")
        work.mkdir()
        (work / "linked.md").write_text("Synthetic draft.")
        plain = mode == "plain"
        send = b"\n" if plain else b"\r"
        enter = b"1\n" if plain else send
        second = b"2\n" if plain else b"\x1b[B\r"
        third = b"3\n" if plain else b"\x1b[B\x1b[B\r"
        walk(home, mode, [
            ("Bienvenido", enter), ("Ambas", enter), ("Usar datos", enter),
            ("Ambas", second), ("fake4", enter), ("oculta", marker + b"\r"),
            ("alpha", second), ("conservar", enter), ("actualizada", enter),
            ("Ambas", third), ("Tu trabajo actual", b"/review" + send),
            ("Actividad y carpeta", b"Cancelar\n" if plain else b"\x1b"),
            # The scope badge can return while cancellation still blocks typing.
            ("Escribe un mensaje…" if not plain else "cancelada", b"/exit" + send),
        ])
