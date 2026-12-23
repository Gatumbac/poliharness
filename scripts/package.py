"""Build deterministic unsigned assets with a supplied public key."""
import base64
import gzip
import hashlib
import io
import os
from pathlib import Path
import re
import subprocess
import sys
import tarfile

def run(*args, **env):
    return subprocess.check_output(args, env={**os.environ, **env})

version, key, directory = sys.argv[1:]
if not re.fullmatch(r"v(0|[1-9][0-9]{0,8})(\.(0|[1-9][0-9]{0,8})){2}(-rc\.[1-9][0-9]{0,8})?", version):
    sys.exit("Invalid version")
out = Path(directory)
out.mkdir(parents=True)
pub = run("openssl", "pkey", "-pubin", "-in", key)
der = run("openssl", "pkey", "-pubin", "-in", key, "-outform", "DER")
revision = run("git", "rev-parse", "HEAD").decode().strip()
date = run("git", "show", "-s", "--format=%cI", "HEAD").decode().strip()
flags = (f"-X main.version={version} -X main.commit={revision} -X main.date={date} "
         "-X github.com/Gatumbac/poliharness/internal/distribution.PublicKey=" + base64.b64encode(der).decode())
(out / "release.pub").write_bytes(pub)
(out / "install.sh").write_text(Path("scripts/install.sh").read_text().replace("@KEY@", pub.decode().strip()).replace("@VERSION@", version))
(out / "revision").write_text(revision+"\n")
for platform in ("linux", "darwin"):
    for arch in ("amd64", "arm64"):
        env = dict(GOOS=platform, GOARCH=arch, CGO_ENABLED="0")
        exe = out / "poli"
        run("go", "build", "-trimpath", "-buildvcs=false", "-ldflags", flags, "-o", str(exe), "./cmd/poli", **env)
        modules = run("go", "list", "-buildvcs=false", "-deps", "-f", "{{if .Module}}{{if not .Module.Main}}{{.Module.Dir}}{{end}}{{end}}", "./cmd/poli", **env)
        notices = []
        for directory in sorted(set(modules.decode().splitlines()) - {""}):
            files = sorted(p for p in Path(directory).iterdir() if p.is_file() and p.name.upper().startswith(("LICENSE", "COPYING", "NOTICE")))
            if not files:
                sys.exit("Missing license for " + Path(directory).name)
            notices.extend(p.read_bytes() for p in files)
        path = out / f"poli_{version[1:]}_{platform}_{arch}.tar.gz"
        with gzip.GzipFile(str(path), "wb", mtime=0) as stream, tarfile.open(fileobj=stream, mode="w") as archive:
            for name, data in [("poli", exe.read_bytes()), ("LICENSE", Path("LICENSE").read_bytes()), ("NOTICE", b"\n".join(notices))]:
                info = tarfile.TarInfo(name)
                info.mode = 0o755 if name == "poli" else 0o644
                info.size = len(data)
                archive.addfile(info, io.BytesIO(data))
        exe.unlink()
(out / "SHA256SUMS").write_text("".join(f"{hashlib.sha256(p.read_bytes()).hexdigest()}  {p.name}\n" for p in sorted(out.iterdir())))
