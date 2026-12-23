#!/bin/sh
set -eu
umask 077
version='@VERSION@'
for tool in curl tar openssl awk mktemp uname; do
  command -v "$tool" >/dev/null || { echo "Falta $tool." >&2; exit 1; }
done
case $(uname -s) in Linux) os=linux;; Darwin) os=darwin;; *) echo "Poli solo está disponible para Linux y macOS." >&2; exit 1;; esac
case $(uname -m) in x86_64|amd64) arch=amd64;; arm64|aarch64) arch=arm64;; *) echo "Arquitectura incompatible. Poli requiere amd64 o arm64." >&2; exit 1;; esac
name=poli_${version#v}_${os}_${arch}.tar.gz
tmp=$(mktemp -d /tmp/poli.XXXXXXXX)
trap 'rm -rf "$tmp"' EXIT
trap 'exit 1' HUP INT TERM
cd "$tmp"
cat > root.json <<'ROOT'
@ROOT@
ROOT
shash() { openssl dgst -sha256 "$1" | awk '{print $NF}'; }
case "$os-$arch" in
  darwin-amd64) pin=95e7b4de8ede9874d7e3550e80ba792341490fa6ad33b8dd704dec9fa86943b6;;
  darwin-arm64) pin=b631fe3891235e5359c0564b789b958862b36cb16ef476954caac7e57c150522;;
  linux-amd64) pin=51c91de4d1a42872db0067b48518175e8cb08f6c1d53c21bdc8cb1c552f53afe;;
  linux-arm64) pin=c84ae4e7cf6e53144927a255cc74f160d737d916332d2e78eec681ec33b90977;;
esac
curl -q -fsSL --proto '=https' --proto-redir '=https' --max-time 240 --max-filesize 536870912 -o cosign "https://github.com/sigstore/cosign/releases/download/v3.1.7/cosign-$os-$arch"
[ "$(shash cosign)" = "$pin" ] || { echo "No se pudo verificar Cosign." >&2; exit 1; }
chmod 700 cosign
download() {
  curl -q -fsSL --proto '=https' --proto-redir '=https' --max-time 120 --max-filesize 134217728 -o "$1" "https://github.com/Gatumbac/poliharness/releases/download/$version/$1"
}
download SHA256SUMS
download SHA256SUMS.sigstore.json
./cosign verify-blob --trusted-root root.json --bundle SHA256SUMS.sigstore.json \
  --certificate-identity "https://github.com/Gatumbac/poliharness/.github/workflows/distribution.yml@refs/tags/$version" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com SHA256SUMS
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
