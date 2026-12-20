import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { describe, it } from 'node:test';
import { firstStepCommands } from '../src/lib/first-steps.ts';
import { statusLabels, statusOrder } from '../src/lib/review-statuses.ts';
import { REPOSITORY, sourceBuildCommands } from '../src/lib/source-build.ts';

// These tests tie the page to the product. When the Go code or the README
// changes, a failure here means the site text needs the same change.

const root = new URL('../../', import.meta.url);
const read = (path: string) => readFileSync(new URL(path, root), 'utf8');

const readme = read('README.md');
const reportGo = read('internal/interaction/report.go');
const demoGo = read('internal/demo/demo.go');
const demoOutput = readFileSync(new URL('../src/data/demo-output.txt', import.meta.url), 'utf8');

describe('review status labels', () => {
  it('match the labels Poli prints', () => {
    const line = reportGo.split('\n').find((l) => l.includes('review.Satisfied:'));
    assert.ok(line, 'internal/interaction/report.go no longer defines the status labels');
    const printed = Object.fromEntries(
      [...line.matchAll(/review\.(\w+):\s*"([^"]+)"/g)].map((m) => [m[1]!.toLowerCase(), m[2]!]),
    );
    for (const status of statusOrder) {
      assert.equal(statusLabels[status], printed[status], status);
    }
  });
});

describe('demo output sample', () => {
  it('is plain UTF-8 text with no terminal escape codes', () => {
    assert.doesNotMatch(demoOutput, /\u001b/);
    assert.ok(demoOutput.trim().length > 0);
  });

  it('keeps the three review lines that poli demo prints', () => {
    for (const marker of ['✓ Ya definiste', '◐ Describiste', '✗ Falta incluir']) {
      assert.ok(demoOutput.includes(marker), marker);
      assert.ok(demoGo.includes(marker), `internal/demo/demo.go no longer prints "${marker}"`);
    }
  });
});

describe('commands shown on the page', () => {
  it('first steps appear in the README', () => {
    for (const command of firstStepCommands) {
      assert.ok(readme.includes(`${command}\n`) || readme.includes(`\`${command}\``), command);
    }
  });

  it('the build commands are documented and are one line of printable ASCII', () => {
    for (const command of sourceBuildCommands) {
      assert.match(command, /^[\x21-\x7E]([\x20-\x7E]*[\x21-\x7E])?$/, command);
    }
    assert.ok(readme.includes('go build -o bin/poli ./cmd/poli'));
    assert.ok(readme.includes('./bin/poli demo'));
  });

  it('the only URL in a build command is this repository', () => {
    const urls = sourceBuildCommands.flatMap((command) => command.match(/https?:\/\/\S+/g) ?? []);
    assert.deepEqual(urls, [`${REPOSITORY}.git`]);
  });

  it('require the Go version the module declares', () => {
    const goMod = read('go.mod');
    assert.match(goMod, /^go 1\.26/m);
  });
});
