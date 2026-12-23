# Bring your coursework, files, and AI together in one terminal.

**Pre-release engineering guide.** No public binaries or production key yet. MVP acceptance remains open. A student can try the synthetic research proposal with `poli demo` without connecting a provider.

## Installation after approval

Linux and macOS targets are amd64 and arm64. Minimum OS versions and Gatekeeper acceptance remain unverified. Require curl, tar, OpenSSL, awk and basic POSIX utilities. No Go, sudo or environment file is needed. Use a user-owned home with real directories under ~/.local. The installer never edits shell profiles.

Publish the following single command with VERSION and HASH replaced by the approved tag and independently verified installer SHA-256. Keep the expected digest on a trusted installation page separate from the download. Never pipe unverified downloads into a shell.

```sh
( set -eu; d=$(mktemp -d); trap 'rm -rf "$d"' EXIT; curl -q -fsSL --proto '=https' --proto-redir '=https' https://github.com/Gatumbac/poliharness/releases/download/VERSION/install.sh -o "$d/install.sh"; test "$(openssl dgst -sha256 "$d/install.sh" | awk '{print $NF}')" = HASH; sh "$d/install.sh" )
```

Use `~/.local/bin/poli version` if the directory is outside PATH. Add `export PATH="$HOME/.local/bin:$PATH"` to your shell configuration if desired. Installation stops on an existing destination. Never bypass Gatekeeper.

## Maintenance and recovery

- `poli update --check` queries GitHub for the latest stable release. Startup makes no update requests.
- `poli update` installs a newer stable version. `poli update --version v0.1.0-rc.1` explicitly selects a candidate or older version. Check storage compatibility before downgrading.
- `poli rollback` revalidates the previous archive offline. Each switch atomically replaces the launcher symlink. Keep the current and previous versions under ~/.local/share/poliharness/distribution/versions.
- `poli uninstall` asks for confirmation and removes the launcher and managed releases. Empty directories may remain. Account settings, local acceptance and workspace links stay separate. Use `poli auth logout` and `poli ai logout` before removal to clear saved credentials. Revoke tokens with the respective service if needed.

For manual recovery, obtain the trusted public key and check its DER SHA-256 fingerprint against the independently published value. In a private temporary directory place the selected archive, SHA256SUMS and SHA256SUMS.sig. Verify with `openssl dgst -sha256 -verify release.pub -signature SHA256SUMS.sig SHA256SUMS`. Compare the archive's `openssl dgst -sha256` result to the exact filename in the verified manifest. Confirm tar lists only poli, LICENSE and NOTICE, in order. Extract only the executable using `tar -xOzf "$archive" poli > poli`, then `chmod 700 poli` and check `./poli version`. Move aside only the broken managed launcher symlink and its matching version directory if damaged. Run `./poli install "$PWD"` from the verified directory. Keep backups until the replacement works.

## Release engineering

Use dev for source builds, v0.1.0-rc.1 for the initial rehearsal, v0.1.0 for the first approved release, patch increments for compatible fixes and minor increments for features. Reserve v1.0.0 for a separate stability decision. Never move tags or overwrite assets. Document incompatible storage changes and rollback limits in release notes.

From a clean checkout with the go.mod toolchain, Python 3.13 and OpenSSL, rehearse with an ephemeral key in a private temporary directory.

```sh
work=$(mktemp -d)
openssl genrsa -out "$work/test.key" 3072
openssl pkey -in "$work/test.key" -pubout -out "$work/key.pub"
python3 scripts/package.py v0.1.0-rc.1 "$work/key.pub" "$work/assets"
openssl dgst -sha256 -sign "$work/test.key" -out "$work/assets/SHA256SUMS.sig" "$work/assets/SHA256SUMS"
sh scripts/check-distribution.sh "$work/assets"
```

Each archive includes an executable, project license and module notices. Review notices and bundled assets manually. Rebuild twice with identical inputs and compare manifests. Validate native installation, cancellation, corrupt downloads, disk exhaustion, concurrent commands, foreign files, clean machines, browser downloads and terminal accessibility. Record OS, architecture and result without private transcripts.

The manual Distribution workflow runs only on public main after successful push CI. Its one-day artifacts may be accessible to repository readers. Obtain approval before dispatch. Use standard runners only and check account budgets and artifact quotas. No paid runner or Apple membership is provisioned.

1. Before production, review and commit only the public RSA key as release.pub. Publish its fingerprint independently using `openssl pkey -pubin -in release.pub -outform DER | openssl dgst -sha256`. Keep the private key offline. A key change requires a fresh verified bootstrap. On compromise freeze publication, revoke trust publicly, replace the key and instruct users to reinstall independently.
2. Run validate. Without a production key this uses an ephemeral signature. With a production key it exports unsigned assets for offline review. Check the revision, all hashes, integration permissions, license notices and release notes. Finish MVP approval, legal review, manual terminal gates and native macOS signing and notarization before public release. The current packager does not perform Apple signing. Add that step before archiving and hashing. If integrations are unavailable, block normal builds pending a separately reviewed demo-only variant.
3. After explicit authorization, protect the production environment with required reviewers, restrict tags, create the approved tag at the exact validated main SHA and set environment variable APPROVED_DISTRIBUTION_SHA to that SHA. Sign the verified manifest offline with RSA PKCS#1 v1.5 SHA-256. Supply the base64 signature to publish. The rebuild must match the signed manifest. Native jobs exercise the installer before the write-enabled job verifies the tag and publishes. Clear the approval variable afterwards.
4. Check downloaded assets, signatures, release notes, stable channel selection and installation on all four targets. Keep candidate releases marked as prereleases. If a defect appears, warn users, recommend rollback and issue a new version. Never reuse a tag.
