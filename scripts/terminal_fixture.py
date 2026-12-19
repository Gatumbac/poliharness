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
    """Round-trip the initial PTY defaults before measuring restoration."""
    import termios
    termios.tcsetattr(fd, termios.TCSANOW, termios.tcgetattr(fd))
    return termios.tcgetattr(fd)
