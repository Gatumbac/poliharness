import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { describe, it } from 'node:test';

// Reads the real tokens, so a color change that lowers contrast fails here.
const css = readFileSync(new URL('../src/styles/tokens.css', import.meta.url), 'utf8');

function colors(block: string): Record<string, string> {
  const entries = [...block.matchAll(/--([\w-]+):\s*(#[0-9a-fA-F]{6})\s*;/g)];
  return Object.fromEntries(entries.map((match) => [match[1]!, match[2]!.toLowerCase()]));
}

function percent(name: string): number {
  const match = css.match(new RegExp(`--${name}:\\s*(\\d+)%`));
  assert.ok(match, `tokens.css must define --${name} as a percentage`);
  return Number(match[1]) / 100;
}

const lightBlock = css.match(/:root\s*{([^}]*)}/)?.[1];
const darkBlock = css.match(/prefers-color-scheme:\s*dark\)\s*{\s*:root\s*{([^}]*)}/)?.[1];
assert.ok(lightBlock && darkBlock, 'tokens.css must define a light and a dark :root block');

const light = colors(lightBlock);
const dark = { ...light, ...colors(darkBlock) };

type Rgb = [number, number, number];

const toRgb = (hex: string): Rgb => [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16)) as Rgb;

/** Paint `fg` at `alpha` over `bg`, as the browser does for a translucent tint. */
const blend = (fg: Rgb, bg: Rgb, alpha: number): Rgb =>
  fg.map((channel, i) => channel * alpha + bg[i]! * (1 - alpha)) as Rgb;

function luminance(rgb: Rgb): number {
  const [r, g, b] = rgb.map((value) => {
    const c = value / 255;
    return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!;
}

function ratio(a: Rgb, b: Rgb): number {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (hi! + 0.05) / (lo! + 0.05);
}

// Foreground, background, minimum ratio. Body text needs 4.5. Large text needs 3.
const pairs: Array<[string, string, number]> = [
  ['text', 'bg', 4.5],
  ['text', 'panel', 4.5],
  ['text', 'band', 4.5],
  ['text', 'code-bg', 4.5],
  ['text-muted', 'bg', 4.5],
  ['text-muted', 'panel', 4.5],
  ['text-muted', 'band', 4.5],
  ['accent', 'bg', 4.5],
  ['accent', 'panel', 4.5],
  ['accent', 'band', 4.5],
  ['accent-2', 'bg', 4.5],
  ['accent-2', 'panel', 4.5],
  ['accent-2', 'band', 4.5],
  ['on-accent', 'accent', 4.5],
];

for (const [theme, tokens] of [['light', light], ['dark', dark]] as const) {
  describe(`${theme} theme contrast`, () => {
    for (const [fg, bg, min] of pairs) {
      it(`${fg} on ${bg} is at least ${min}:1`, () => {
        const value = ratio(toRgb(tokens[fg]!), toRgb(tokens[bg]!));
        assert.ok(value >= min, `${fg} ${tokens[fg]} on ${bg} ${tokens[bg]} is ${value.toFixed(2)}:1`);
      });
    }

    // The hero paints a blue and a cyan tint over the page. Text there must stay
    // readable over each tint alone and over both stacked, the strongest case.
    // Buttons have their own opaque fill, so only the headline and the lead sit on the tint.
    const heroText: string[] = ['text', 'text-muted'];
    const bg = toRgb(tokens.bg!);
    const blue = blend(toRgb(tokens.accent!), bg, percent('wash-1'));
    const cyan = blend(toRgb(tokens['accent-2']!), bg, percent('wash-2'));
    const both = blend(toRgb(tokens['accent-2']!), blue, percent('wash-2'));
    for (const [name, surface] of [['blue tint', blue], ['cyan tint', cyan], ['both tints', both]] as const) {
      for (const fg of heroText) {
        it(`${fg} on the hero ${name} is at least 4.5:1`, () => {
          const value = ratio(toRgb(tokens[fg]!), surface);
          assert.ok(value >= 4.5, `${fg} on the ${name} is ${value.toFixed(2)}:1`);
        });
      }
    }
  });
}
