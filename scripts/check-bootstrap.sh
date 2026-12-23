#!/bin/sh
# A corrupt verifier must stop the bootstrap before any release asset runs.
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export HOME="$tmp/home" PATH="$tmp:/usr/bin:/bin"
mkdir "$HOME"
cat > "$tmp/curl" <<'SH'
#!/bin/sh
set -eu
while [ "$1" != -o ]; do shift; done
test "$2" = cosign
printf 'exit 0\n' > "$2"
SH
chmod 700 "$tmp/curl"
if sh "$1/install.sh" >"$tmp/output" 2>&1; then exit 1; fi
grep -q 'No se pudo verificar Cosign' "$tmp/output"
test ! -e "$HOME/.local"

cat > "$tmp/uname" <<'SH'
#!/bin/sh
case "$1" in
  -s) echo Linux ;;
  -m) echo riscv64 ;;
esac
SH
chmod 700 "$tmp/uname"
if sh "$1/install.sh" >"$tmp/output" 2>&1; then exit 1; fi
grep -q 'Arquitectura incompatible' "$tmp/output"
test ! -e "$HOME/.local"
