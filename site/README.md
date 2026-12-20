# PoliHarness site

Installation and presentation site for PoliHarness. It is a static Astro project that lives outside the Go module and adds no executable. See the [website plan](../docs/site-plan.md) for the design, placeholders and work units.

Status: the page is complete in Spanish and English. Hosting is not decided, and the installer and signed binaries are placeholders until the distribution work lands.

## Keeping the page true to the product

Some text mirrors product behavior, so tests tie it to the repository. When one fails, the site needs the same change as the product.

| Text on the page | Checked against |
| --- | --- |
| Review state labels (Cumplido, Parcial, Pendiente, Sin verificar, Sin determinar) | `internal/interaction/report.go` |
| The example output | `internal/demo/demo.go` for its three review lines |
| First-step and build commands | `README.md` |
| Required Go version | `go.mod` |

The example output is real, not typed by hand. To refresh it after the demo changes, build the binary and run `poli demo > site/src/data/demo-output.txt`. The file must be plain text with no terminal escape codes.

Poli prints `✓`, `◐` and `✗` in its review lines. How `◐` looks depends on the fonts of the reader's system, which is why every state also carries its name in words.

## Languages

The site exists in Spanish at `/es/` and English at `/en/`. The root `/` sends visitors to Spanish through a redirect page that works without JavaScript.

Interface strings live in `src/i18n/es.ts` and `src/i18n/en.ts`. The English file is typed against the Spanish one, so a missing or extra key fails `npm run check`, and `npm test` fails on an empty string. Data files hold both languages in every visible field, as described below. To add a language, extend `locales` in both `astro.config.mjs` and `src/i18n/index.ts`, then add its dictionary and its page under `src/pages/`. A test keeps the two lists equal.

The product speaks Spanish only. English copy must not suggest English support in Poli.

## Design tokens

Colors, type and spacing are custom properties in `src/styles/tokens.css`. The palette comes from the terminal interface: `#101820` as the dark ground, with blue and cyan accents and a darker pair on light backgrounds. The page follows the operating system theme and has no manual switch, so it works without JavaScript. `npm test` computes the WCAG contrast of every text and accent pair in both themes from the real file, so a color change that lowers contrast fails.

Text uses the system font stack, so the site makes no request to a font host.

## Changing the design

The current look is deliberately plain. It follows [the brand guide](../docs/brand.md), which asks for no decorative elements, and it was written by hand without a theme or template. The design is meant to be improved later, and the structure keeps that cheap:

| To change | Edit |
| --- | --- |
| Colors, type scale, spacing, radius | `src/styles/tokens.css` only. Components read these custom properties |
| Page-wide rules such as links, buttons, focus | `src/styles/global.css` |
| The look of one section | The `<style>` block of its component in `src/components/` |
| The order of sections | `src/components/Home.astro` |
| Texts | `src/i18n/` and the data files, in both languages |

Keep these rules while redesigning:

- Run `npm test` after any color change. The contrast test fails if a text or accent pair drops below WCAG AA.
- Do not touch the placeholder logic in `InstallSection.astro` and `TodaySection.astro` for a visual change. Style the markup instead.
- Give a row or wrapper a class. A bare `div` selector in a scoped stylesheet also matches the page container.
- Keep every state readable as words, not only as color or a symbol.
- Check the result in light and dark at 1280, 390 and 320 px, and with the keyboard.

Known candidates for improvement:

- **First viewport.** The hero is text only. Showing the example terminal output beside the headline would present the product at first sight.
- **Hierarchy of the install call to action** and of the installer state.
- **Manual checks still pending:** keyboard focus, the skip link and a screen reader in a real browser.
- **`DESIGN.md`.** Impeccable can record the visual system once the look is settled. It does not exist yet.

## Checks before a pull request

From this directory:

```sh
npm ci
npm test
npm run check
npm run build
```

A change that touches page text about the product also needs the matching product change, as described above.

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
npm test
```

`npm run dev` serves the site locally. `npm run build` writes `dist/`. `npm run check` runs Astro's type and content checks. `npm test` runs the schema tests with Node's built-in runner and needs no extra package.

## Data files and placeholders

Everything that depends on unfinished product work lives in `src/data/`. Each entry has a `state`.

| File | Holds | Initial state |
| --- | --- | --- |
| `availability.json` | What works today and what is planned | Five available, Canvas planned |
| `releases.json` | One signed binary per platform | All four planned |
| `installer.json` | The one-command installer. Its shape is provisional | Planned |

A `planned` entry carries no command, link or checksum, and the schema rejects one that does. An `available` entry must carry everything the page needs. The rules live in `src/schemas.ts` and run on every build.

| Rule | Effect |
| --- | --- |
| Every visible string has `es` and `en`, both non-empty | A missing translation fails the build |
| Download, signature and checksum links must be `https://github.com/Gatumbac/poliharness/releases/...` | Other hosts, `http`, path traversal, user info and ports fail |
| A checksum is 64 lowercase hexadecimal characters | Anything else fails |
| An available capability needs `confirmedOn` as a real `YYYY-MM-DD` date | Missing or invalid dates fail |
| An installer command is one line of printable ASCII, and every URL in it follows the link rule | Multi-line, non-ASCII or foreign-host commands fail |
| An available installer needs at least one step and a checksums or signature link | Missing pieces fail |

### Turn a placeholder into the real thing

1. Open its data file in `src/data/`.
2. Change `state` to `available`.
3. Fill in the fields the schema asks for. Run `npm run build` and read the error to see what is missing.
4. Run `npm run preview` and read the section in both languages.
5. Open a pull request.

No component, style or page file changes. A release entry needs `url`, `sha256` and `signatureUrl`. A capability needs `confirmedOn`, the date you checked the entry against the product.

## Deployment values

The build reads two optional environment variables. Locally neither is needed.

| Variable | Default | Use |
| --- | --- | --- |
| `SITE_URL` | unset | Public origin, for example when hosting is decided |
| `SITE_BASE` | `/` | Path prefix, for example `/poliharness` on GitHub Pages |

## Privacy

Astro can collect anonymous usage data. Turn it off for your machine with `npx astro telemetry disable`.

## Dependencies

All four are direct, pinned and used only at build time. None ships code to the browser.

| Package | License | Why |
| --- | --- | --- |
| `astro` | MIT | Static site generator with content collections and i18n routing. It bundles Zod 4 and exposes it as `astro/zod` |
| `@astrojs/check` | MIT | Type and content checks for `.astro` files |
| `typescript` | Apache-2.0 | Required by the checker and by typed i18n strings |
| `@types/node` | MIT | Types only, so the tests are type-checked. Pinned to the Node 22 line, the minimum this project supports |

### Known audit findings

On 2026-12-20, `npm audit` reported four moderate findings. They share one path: `astro` depends on `svgo`, which depends on `css-select` and `css-what`. The advisories concern parsing of deeply nested or crafted CSS selectors. Astro 7.5.2 was the latest release, and the only fix npm offered was downgrading to Astro 5.15.9, a breaking change.

The site has no SVG processing input from outside the repository, so the vulnerable code does not parse untrusted data. Recheck with `npm audit` when Astro publishes a new release and upgrade as soon as the dependency is patched.
