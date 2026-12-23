#!/bin/sh
set -eu
umask 077
version='@VERSION@'
for tool in curl tar openssl awk mktemp uname; do
  command -v "$tool" >/dev/null || { echo "Falta $tool." >&2; exit 1; }
done
case $(uname -s) in Linux) os=linux;; Darwin) os=darwin;; *) exit 1;; esac
case $(uname -m) in x86_64|amd64) arch=amd64;; arm64|aarch64) arch=arm64;; *) exit 1;; esac
name=poli_${version#v}_${os}_${arch}.tar.gz
tmp=$(mktemp -d /tmp/poli.XXXXXXXX)
trap 'rm -rf "$tmp"' EXIT
trap 'exit 1' HUP INT TERM
cd "$tmp"
cat > key <<'KEY'
@KEY@
KEY
download() {
  curl -q -fsSL --proto '=https' --proto-redir '=https' --max-time 120 --max-filesize 134217728 -o "$1" "https://github.com/Gatumbac/poliharness/releases/download/$version/$1"
}
download SHA256SUMS
download SHA256SUMS.sig
openssl dgst -sha256 -verify key -signature SHA256SUMS.sig SHA256SUMS
download "$name"
expected=$(awk -v file="$name" '$2==file {print $1}' SHA256SUMS)
actual=$(openssl dgst -sha256 "$name" | awk '{print $NF}')
[ -n "$actual" ] && [ "$actual" = "$expected" ] || exit 1
[ "$(tar -tzf "$name")" = "$(printf 'poli\nLICENSE\nNOTICE')" ] || exit 1
tar -xOzf "$name" poli > poli
chmod 700 poli
./poli install "$tmp"
"$HOME/.local/bin/poli" version
case ":${PATH}:" in *:"$HOME/.local/bin":*) ;; *) echo 'Para usar poli, ejecuta export PATH="$HOME/.local/bin:$PATH"';; esac
