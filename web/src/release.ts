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

export function websiteRelease(env: NodeJS.ProcessEnv, path = 'public/install.sh') {
  if (env.POLI_RC_TAG !== undefined || env.POLI_RC_SHA256 !== undefined) {
    throw new Error('Candidate installers are disabled.');
  }
  return stableRelease(env.POLI_STABLE_TAG, env.POLI_INSTALLER_SHA256, path);
}
