# Installation, recovery and release engineering

**Pre-release engineering guide.** The published v0.1.0-rc.1 prerelease uses the original first-install-only script. The stable installer described here is pending release. Distribution uses keyless Sigstore signing. The owner accepted the MVP on 2026-12-23 and froze features. Manual release checks and publication approval remain open. A student can try the synthetic research proposal with `poli demo` without connecting a provider.

## RC1 first installation

The Azure workflow serves the verified GitHub Release script for v0.1.0-rc.1 only.
Check the production digest after deployment. Use a fresh user installation.
This preview does not support repeat installs or upgrades through the script.

```sh
curl -fsSL https://poliharness.dev/install.sh | sh
```

RC1 targets Linux and macOS on x86-64 and ARM64. It requires curl, tar, OpenSSL, awk and basic POSIX utilities. The command trusts the website to deliver the script over HTTPS. The script verifies Cosign against a pinned digest, verifies the signed release manifest and checks the platform archive before installation.

### Check the installation

```sh
~/.local/bin/poli version
~/.local/bin/poli demo
```

Expect `poli v0.1.0-rc.1 (902ac62)`. The [offline demo](getting-started.md) requires no account.

| Symptom | What to do |
| --- | --- |
| The shell cannot find `poli` | Run `export PATH="$HOME/.local/bin:$PATH"` in the current shell. Add it to your shell configuration if you want it to persist. |
| The installer appears quiet | Allow time for the temporary Cosign download. RC1 allows four minutes for this step. |
| curl reports a timeout | Check whether `~/.local/bin/poli` already exists. Retry on a reliable connection only if installation never completed and the destination is clear. |
| A signature or checksum fails | Stop. Do not run the downloaded binary or bypass verification. |
| macOS blocks the launch | Keep Gatekeeper enabled. Manual compatibility checks remain open. |

## Stable installation after approval

Linux and macOS targets are amd64 and arm64. Minimum OS versions and Gatekeeper acceptance remain unverified. Require curl, tar, OpenSSL, awk and basic POSIX utilities. No Go, sudo or environment file is needed. Use a user-owned home with real directories under ~/.local. The installer never edits shell profiles.

Publish the following single command with VERSION and HASH replaced by the approved tag and independently verified installer SHA-256. Keep the expected digest on a trusted installation page separate from the download. The website shortcut trusts the site's HTTPS delivery of the installer. Use the digest-pinned alternative below for independent bootstrap verification.

```sh
( set -eu; d=$(mktemp -d); trap 'rm -rf "$d"' EXIT; curl -q -fsSL --proto '=https' --proto-redir '=https' https://github.com/Gatumbac/poliharness/releases/download/VERSION/install.sh -o "$d/install.sh"; test "$(openssl dgst -sha256 "$d/install.sh" | awk '{print $NF}')" = HASH; sh "$d/install.sh" )
```

Use `~/.local/bin/poli version` if the directory is outside PATH. Add `export PATH="$HOME/.local/bin:$PATH"` to your shell configuration if desired. Never bypass Gatekeeper.

Run the same approved stable installer for a first installation or an upgrade. It uses the tag pinned in the script without querying the latest release at runtime. A newer stable version replaces a verified managed installation, including RC1. Repeating the same version verifies the stored release and leaves the launcher and rollback history unchanged. A stale installer or a different candidate cannot replace the active version. Unrelated files, broken links and unverifiable installations stop setup. Inspect the destination and use manual recovery for damaged installations.

## Maintenance and recovery

- `poli update --check` queries GitHub for the latest stable release. Startup makes no update requests.
- `poli update` installs a newer stable version. `poli update --version v0.1.0-rc.1` explicitly selects a candidate or older version. Check storage compatibility before downgrading.
- `poli rollback` revalidates the previous archive offline. Each switch atomically replaces the launcher symlink. Keep the current and previous versions under ~/.local/share/poliharness/distribution/versions.
- `poli uninstall` asks for confirmation and removes the launcher and managed releases. Empty directories may remain. Account settings, local acceptance and workspace links stay separate. Use `poli auth logout` and `poli ai logout` before removal to clear saved credentials. Revoke tokens with the respective service if needed.

For manual recovery, obtain the signed release manifest, SHA256SUMS.sigstore.json and the platform archive in a private directory. Use a trusted Cosign installation and the independently reviewed trust snapshot. Set VERSION to the exact release tag and ROOT to the snapshot path.

```sh
cosign verify-blob --trusted-root "$ROOT" --bundle SHA256SUMS.sigstore.json \
  --certificate-identity "https://github.com/Gatumbac/poliharness/.github/workflows/distribution.yml@refs/tags/$VERSION" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com SHA256SUMS
```

Stop on any verification error. Compare the archive's `openssl dgst -sha256` result to the exact filename in the verified manifest. Confirm tar lists only poli, LICENSE and NOTICE, in order. Extract only the executable using `tar -xOzf "$archive" poli > poli`, then `chmod 700 poli` and check `./poli version`. Move aside only the broken managed launcher symlink and its matching version directory if damaged. Run `./poli install "$PWD"` from the verified directory. Keep backups until the replacement works.

## Release engineering

Use dev for source builds, v0.1.0-rc.1 for the initial rehearsal, v0.1.0 for the first approved release, patch increments for compatible fixes and minor increments for features. Reserve v1.0.0 for a separate stability decision. Never move tags or overwrite assets. Document incompatible storage changes and rollback limits in release notes.

From a clean checkout with the go.mod toolchain and Python 3.13, run an unsigned rehearsal without identity credentials.

```sh
work=$(mktemp -d)
python3 scripts/package.py v0.1.0-rc.1 "$work/assets"
sh scripts/check-bootstrap.sh "$work/assets"
go test -race ./internal/distribution
```

The Go verifier uses Apache-2.0 sigstore-go v1.3.0 for certificate identity, log inclusion, observer time and certificate transparency verification. Its dependency graph includes Rekor, protobuf and gRPC. Keep gRPC at least at 1.83.1 for GO-2026-6348. Review release sizes, module notices, dependency maintenance and govulncheck before upgrades. The snapshot in internal/distribution/trusted_root.json came from root.FetchTrustedRoot using the public Sigstore TUF repository. Before each release refresh through authenticated TUF, review rotations and retain historical verification material for offline rollback. Check all four Cosign asset digests against the pinned release before changing the installer or signer. Cosign is downloaded to a temporary directory during setup only.

## Publication controls

1. Require a successful CI push on main and a successful full native matrix for the exact commit. If the push selected fast checks or skipped Go, run CI manually on main before tagging. Distribution checks the latest push, manual or scheduled CI run for that SHA and requires all four native jobs plus CI result. Manual Distribution on main builds unsigned archives and checks native execution and rejection of a corrupted verifier. One-day workflow artifacts can be visible to repository readers. Obtain authorization before dispatch. Use standard public runners and review account quotas.
2. Retain the MVP feature freeze. Legal approval was confirmed on 2026-12-23. Complete integration review, license checks and manual terminal acceptance. Test clean machines, interrupted updates, concurrent commands and browser downloads. Developer ID and notarization are deferred. Verify native Apple Silicon ad hoc signatures and record Gatekeeper results separately on both Mac architectures. A blocked launch is a compatibility finding. Never disable OS protections. Institutional Canvas OAuth (phase 6I) is not planned for the first stable release and is not a release prerequisite. The first official release targets individual, read-only Aula Virtual Espol access with a personal token. Authentication goes directly from the device to ESPOL. Storage defaults to the session and saving locally requires confirmation. The release scope does not establish permission for third-party token onboarding or multiuser distribution. See the [Canvas authorization boundaries](research/canvas-authentication.md).
3. Protect v* tags and configure production with required reviewers and APPROVED_DISTRIBUTION_SHA set to the exact approved commit. After explicit approval create a version tag on a green main revision. A tag initiates public Sigstore transparency logging even before the production deployment. The separate signing job uses GitHub OIDC and pinned Cosign to sign SHA256SUMS. It needs no stored key. A signed candidate must pass installation on all four runners before production approval. Clear the approval variable after use.
4. Verify the published assets, generated notes, candidate status and stable channel selection. Never reuse tags. Recommend rollback if necessary and release a new patch.

## Website contract

The current RC1 exception pins the candidate and its verified installer hash in the Azure workflow. The stable rollout will replace that exception in the same workflow. Keep the site, workflow and repository accounts protected.

### Stable deployment checks

The Azure workflow must resolve the stable tag once, reject drafts, prereleases and candidate tags, and download install.sh, SHA256SUMS and SHA256SUMS.sigstore.json from that exact release. Use the manual verification policy above with a separately trusted root. Require exactly one install.sh entry, verify its SHA-256 and match the tag and digest approved for deployment. Fail before replacing the current site on any mismatch or interrupted download.

Copy the verified bytes unchanged to public/install.sh during staging. Keep application code in src/ and never generate a second installer there. Check the deployed HTTPS response against the approved digest before advertising the shortcut. Roll back by redeploying a previously approved stable pair.

### Candidate acceptance

Run the offline rehearsal above before requesting a signed run. Native CI checks unsupported architectures and a corrupted Cosign download. The Go tests simulate GitHub responses, including an interrupted archive, and exercise candidate-to-stable migration, stable upgrades, repeat installation, stale installers, unrelated destinations and offline recovery. Synthetic trust fixtures do not establish production signing.

The signed tag job additionally runs scripts/check-distribution.sh with local release assets, a downloaded pinned verifier, a temporary home and no Go on PATH. It checks successful repeat installation, cancellation, personal file retention and Apple Silicon signature integrity. Physical Mac checks were waived by the owner for v0.1.0. Gatekeeper remains unverified on both architectures. For future verification on a clean Mac, test the normal browser and terminal download paths separately on Intel and Apple Silicon. Record OS version, architecture, installation method, Gatekeeper outcome and launch result. An ad hoc signature check alone cannot establish Gatekeeper acceptance.

The one-time Verify signed RC1 workflow recovers the immutable candidate from Distribution run 51229922897 after the original test detected system Go before launching the installer. It pins the original artifact digest, uses an isolated utility path on all four runners and requires production approval. It cannot rebuild, re-sign, move the tag or replace a release. It expires with the original artifact.
