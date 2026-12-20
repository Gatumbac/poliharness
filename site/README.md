# PoliHarness site

Installation and presentation site for PoliHarness. It is a static Astro project that lives outside the Go module and adds no executable. See the [website plan](../docs/site-plan.md) for the design, placeholders and work units.

Status: scaffold only. The page is a temporary stub until the bilingual layout lands.

## Requirements

Node 22.23.4 or newer and npm. The pinned versions are in `package-lock.json`.

## Commands

Run from this directory.

```sh
npm ci
npm run dev
npm run build
npm run preview
npm run check
```

`npm run dev` serves the site locally. `npm run build` writes `dist/`. `npm run check` runs Astro's type and content checks.

## Deployment values

The build reads two optional environment variables. Locally neither is needed.

| Variable | Default | Use |
| --- | --- | --- |
| `SITE_URL` | unset | Public origin, for example when hosting is decided |
| `SITE_BASE` | `/` | Path prefix, for example `/poliharness` on GitHub Pages |

## Privacy

Astro can collect anonymous usage data. Turn it off for your machine with `npx astro telemetry disable`.

## Dependencies

All three are direct, pinned and used only at build time.

| Package | License | Why |
| --- | --- | --- |
| `astro` | MIT | Static site generator with content collections and i18n routing |
| `@astrojs/check` | MIT | Type and content checks for `.astro` files |
| `typescript` | Apache-2.0 | Required by the checker and by typed i18n strings |

### Known audit findings

On 2026-12-20, `npm audit` reported four moderate findings. They share one path: `astro` depends on `svgo`, which depends on `css-select` and `css-what`. The advisories concern parsing of deeply nested or crafted CSS selectors. Astro 7.5.2 was the latest release, and the only fix npm offered was downgrading to Astro 5.15.9, a breaking change.

The site has no SVG processing input from outside the repository, so the vulnerable code does not parse untrusted data. Recheck with `npm audit` when Astro publishes a new release and upgrade as soon as the dependency is patched.
