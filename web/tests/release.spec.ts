import { expect, test } from '@playwright/test';
import { createHash } from 'node:crypto';
import { readFileSync } from 'node:fs';
import { stableRelease } from '../src/release';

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
