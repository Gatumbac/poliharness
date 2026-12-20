import assert from 'node:assert/strict';
import { describe, it } from 'node:test';
import config from '../astro.config.mjs';
import { en } from '../src/i18n/en.ts';
import { es } from '../src/i18n/es.ts';
import { defaultLocale, formatDate, getDictionary, locales } from '../src/i18n/index.ts';

function flatten(value: unknown, prefix = ''): Record<string, unknown> {
  if (typeof value !== 'object' || value === null) return { [prefix]: value };
  return Object.entries(value).reduce<Record<string, unknown>>(
    (all, [key, child]) => ({ ...all, ...flatten(child, prefix ? `${prefix}.${key}` : key) }),
    {},
  );
}

describe('dictionaries', () => {
  it('have the same keys in both languages', () => {
    assert.deepEqual(Object.keys(flatten(es)).sort(), Object.keys(flatten(en)).sort());
  });

  it('contain only non-empty strings', () => {
    for (const [name, dict] of [['es', es], ['en', en]] as const) {
      for (const [key, value] of Object.entries(flatten(dict))) {
        assert.equal(typeof value, 'string', `${name}.${key}`);
        assert.notEqual((value as string).trim(), '', `${name}.${key}`);
      }
    }
  });

  it('use the official headline of each language', () => {
    assert.equal(en.hero.headline, 'Bring your coursework, files, and AI together in one terminal.');
    assert.equal(es.hero.headline, 'Tus materias, tus archivos y tu IA en una sola terminal.');
  });

  it('give every locale a dictionary', () => {
    for (const locale of locales) assert.ok(getDictionary(locale));
  });
});

describe('locale configuration', () => {
  it('matches the Astro i18n settings', () => {
    const i18n = config.i18n as { locales: string[]; defaultLocale: string };
    assert.deepEqual(i18n.locales, [...locales]);
    assert.equal(i18n.defaultLocale, defaultLocale);
  });
});

describe('formatDate', () => {
  it('formats a data-file date in each language without a time zone shift', () => {
    assert.equal(formatDate('2026-12-20', 'en'), 'December 20, 2026');
    assert.equal(formatDate('2026-12-20', 'es'), '20 de diciembre de 2026');
  });
});
