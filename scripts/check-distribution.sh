#!/bin/sh
# Exercise the installer with local release assets and a pinned Cosign download.
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export HOME="$tmp/student home" ASSETS="$(cd "$1" && pwd)"
mkdir "$HOME"
cat > "$tmp/curl" <<'SH'
#!/bin/sh
set -eu
while [ "$1" != -o ]; do shift; done
if [ "$2" = cosign ]; then exec /usr/bin/curl -q -fsSL --proto "=https" --proto-redir "=https" -o "$2" "$3"; fi
cp "$ASSETS/$2" "$2"
SH
chmod 700 "$tmp/curl"
export PATH="$tmp:/usr/bin:/bin"
sh "$ASSETS/install.sh"
bin="$HOME/.local/bin/poli"
"$bin" --help >/dev/null
if sh "$ASSETS/install.sh"; then exit 1; fi
printf 'n\n' | "$bin" uninstall
test -x "$bin"
printf 's\n' | "$bin" uninstall
test ! -L "$bin"
