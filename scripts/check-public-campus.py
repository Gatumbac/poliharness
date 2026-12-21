"""Check the shipped command without any test-only authentication wiring."""
import json
import pathlib
import subprocess
import sys

from terminal_fixture import accepted_home, private_home

binary = pathlib.Path(sys.argv[1]).resolve()
with private_home() as home:
    env = dict(HOME=home, XDG_CONFIG_HOME=home, POLI_FAKE_CAMPUS="1")

    def run(*args, code=0):
        result = subprocess.run([binary, *args], env=env, cwd=home,
                                input=b"", capture_output=True, timeout=6)
        assert result.returncode == code, (args, result.returncode)
        if code:
            assert not result.stdout and result.stderr and "aún no está disponible en esta versión".encode() not in result.stderr
        else:
            assert not result.stderr
            return json.loads(result.stdout)

    for args in (["auth", "status"], ["ai", "status"], ["models"], ["courses"], ["week"], ["tasks", "--json"], ["status"], ["review"], ["link", "--course", "1", "--id", "2"]):
        result = subprocess.run([binary, *args], env=env, cwd=home, input=b"", capture_output=True, timeout=6)
        assert result.returncode == 1 and not result.stdout and b"poli --plain" in result.stderr, args
    accepted_home(home)
    assert run("auth", "status", "--json") == dict(
        source="canvas-espol", status="disconnected", authenticated=False, credential="none")
    run("auth", "login", code=1)
    for command in ("courses", "tasks", "week"):
        run(command, "--source", "canvas-espol", "--json", code=1)
        assert run(command, "--source", "demo", "--json")["source"] == "demo"
    for command in ("link", "unlink", "review"):
        run(command, "--source", "canvas-espol", "--course", "1", "--id", "2", code=1)
    run("status", "--source", "canvas-espol", code=1)
    assert run("tasks", "--json")["source"] == "demo"
    assert not list(pathlib.Path(home).rglob("academic-credentials.json"))
    check = subprocess.run([binary, "campus-check"], env=env, cwd=home,
                           input=b"", capture_output=True, timeout=6)
    assert check.returncode == 2 and not check.stdout
    data = binary.read_bytes()
    for marker in (b"campus-check", b"POLI_FAKE_CAMPUS", b"synthetic-secret", b"synthetic-other",
                   b"TestAcademicPTY", b"TestOfflineAcademicJourney"):
        assert marker not in data
