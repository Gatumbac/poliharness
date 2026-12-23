import { createHash } from 'node:crypto';
import { existsSync, readFileSync } from 'node:fs';

// Distribution verifies Sigstore and stages the approved bytes before the build.
// A partial handoff must never replace a working site.
export function stableRelease(tag?: string, digest?: string, path = 'public/install.sh') {
  if (!tag && !digest && !existsSync(path)) return null;
  if (
    !tag ||
    !/^v(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$/.test(tag) ||
    !digest ||
    !/^[a-f0-9]{64}$/.test(digest)
  ) {
    throw new Error('Expected a stable tag and approved installer SHA-256.');
  }
  if (createHash('sha256').update(readFileSync(path)).digest('hex') !== digest) {
    throw new Error('Staged installer does not match the approved release.');
  }
  return tag;
}

// Temporary exception for the signed first-install release only.
export function websiteRelease(env: NodeJS.ProcessEnv, path = 'public/install.sh') {
  const { POLI_RC_TAG: tag, POLI_RC_SHA256: digest, POLI_STABLE_TAG, POLI_INSTALLER_SHA256 } = env;
  if (tag === undefined && digest === undefined) {
    return stableRelease(POLI_STABLE_TAG, POLI_INSTALLER_SHA256, path);
  }
  if (
    tag !== 'v0.1.0-rc.1' ||
    POLI_STABLE_TAG !== undefined ||
    POLI_INSTALLER_SHA256 !== undefined ||
    !digest ||
    !/^[a-f0-9]{64}$/.test(digest) ||
    createHash('sha256').update(readFileSync(path)).digest('hex') !== digest
  ) {
    throw new Error('Invalid RC1 installer handoff.');
  }
  return tag;
}
