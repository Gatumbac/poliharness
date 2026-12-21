"""Private PTY homes outside project trees, including on Darwin."""
import pathlib
import sys
import tempfile


def private_home():
    for candidate in (tempfile.gettempdir(), "/var/tmp"):
        base = pathlib.Path(candidate).resolve()
        if any((p / ".git").exists() for p in (base, *base.parents)):
            continue
        try:
            return tempfile.TemporaryDirectory(dir=base)
        except OSError:
            continue
    raise RuntimeError("Set TMPDIR to a writable directory outside a repository")


def configuration(home):
    base = pathlib.Path(home)
    if sys.platform == "darwin":
        base /= "Library/Application Support"
    return base / "poliharness"


def terminal_state(fd):
    """Compare settings independently of Darwin's pending input reprocessing."""
    import termios
    state = termios.tcgetattr(fd)
    if sys.platform == "darwin":
        state[3] &= ~termios.PENDIN
    return state


def accepted_home(home):
    import json
    directory = configuration(home)
    directory.mkdir(mode=0o700, parents=True, exist_ok=True)
    record = directory / "acceptance.json"
    record.write_text(json.dumps(dict(version=1, termsVersion="0.2", privacyVersion="0.2")))
    record.chmod(0o600)
    return record
