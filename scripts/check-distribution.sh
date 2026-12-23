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
if command -v go >/dev/null; then exit 1; fi
test "$(id -u)" != 0
mkdir -p "$HOME/.config/poliharness"
marker="$HOME/.config/poliharness/student-fixture"
echo synthetic > "$marker"
sh "$ASSETS/install.sh"
bin="$HOME/.local/bin/poli"
"$bin" --help >/dev/null
target=$(readlink "$bin")
if test "$(uname -s)-$(uname -m)" = Darwin-arm64; then codesign --verify "$target"; fi
if sh "$ASSETS/install.sh"; then exit 1; fi
test "$(readlink "$bin")" = "$target"
printf 'n\n' | "$bin" uninstall
test -x "$bin"
printf 's\n' | "$bin" uninstall
test ! -L "$bin"
test "$(cat "$marker")" = synthetic
