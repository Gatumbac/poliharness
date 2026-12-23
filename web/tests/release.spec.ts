import { expect, test } from '@playwright/test';
import { createHash } from 'node:crypto';
import { readFileSync } from 'node:fs';
import { stableRelease, websiteRelease } from '../src/release';

test('only complete stable handoffs match staged bytes', () => {
  const path = 'tests/release.spec.ts';
  const digest = createHash('sha256').update(readFileSync(path)).digest('hex');
  expect(stableRelease('v1.2.3', digest, path)).toBe('v1.2.3');
  expect(stableRelease(undefined, undefined, 'missing.sh')).toBeNull();
  expect(() => stableRelease('v1.2.3-rc.1', digest, path)).toThrow();
  expect(() => stableRelease('v1.2.3', '0'.repeat(64), path)).toThrow();
  expect(() => stableRelease(undefined, undefined, path)).toThrow();
  expect(() => stableRelease('v1.2.3', digest, 'missing.sh')).toThrow();
});

test('stable builds reject legacy and mixed channels', () => {
  const path = 'tests/release.spec.ts';
  const env = {
    POLI_STABLE_TAG: 'v0.1.0',
    POLI_INSTALLER_SHA256: createHash('sha256').update(readFileSync(path)).digest('hex'),
  };
  expect(websiteRelease(env, path)).toBe('v0.1.0');
  const rc = { POLI_RC_TAG: 'v0.1.0-rc.1', POLI_RC_SHA256: env.POLI_INSTALLER_SHA256 };
  expect(() => websiteRelease(rc, path)).toThrow();
  expect(() => websiteRelease({ ...env, ...rc }, path)).toThrow();
  expect(() => websiteRelease({ POLI_STABLE_TAG: env.POLI_STABLE_TAG }, path)).toThrow();
});
