# Website plan

Status: implemented in `site/` on 2026-12-20, except deployment, which waits for a hosting decision. This document keeps the design and the reasons for it, and parts of its wording still describe the original proposal. The [site README](../site/README.md) is the reference for what exists. This plan covers the installation and presentation page that [the roadmap](roadmap.md) lists in Phase 7 and [the brand guide](brand.md) mentions. It does not change product behavior.

## Goal

One public page where a student can:

1. Understand what Poli is in one sentence and one concrete example.
2. Install it with one command, without Go, credentials or a paid model.
3. Learn what works today and what is still planned.

Everything that is not ready yet appears as a **placeholder**. A maintainer turns a placeholder into the real thing by editing data files only, never the layout.

## Decisions already made

| Decision | Source |
| --- | --- |
| The site lives in `site/` inside this repository. It can move later. | User decision |
| Page type: installation plus presentation. | User decision |
| Unavailable parts use placeholders that are replaced by editing only those parts. | User decision |
| Headline: "Bring your coursework, files, and AI together in one terminal." | [brand.md](brand.md) |
| Spanish copy for students, plain and direct, no decorative emoji or symbol rows. | [brand.md](brand.md), AGENTS.md |
| Label planned integrations clearly. | [brand.md](brand.md) |
| One Go module and one executable. The site must not add Go code or a second `main`. | AGENTS.md |
| The whole page exists in Spanish and English. | User decision |
| Start local only. Hosting and domain come later. | User decision |
| The repository is public. | User decision |
| Package manager: npm. | User decision |
| The final installer shape is unknown, so the installer is a placeholder with a provisional schema. | User decision |

## Technology choice

Context7 documentation was consulted for Astro and Eleventy on 2026-12-20.

| Option | Placeholder editing | Dependencies | Verdict |
| --- | --- | --- | --- |
| Plain HTML and CSS | Edit the HTML by hand. No validation. A forgotten placeholder ships. | None | Simplest, but weakest for the "change only those parts" goal |
| Eleventy | Global data files under `_data`. No built-in schema check. | Node, one package | Good fit, less safety |
| **Astro** | A JSON file loaded through a content collection with the `file()` loader and a Zod schema. The build fails when the data is invalid. | Node, one package | **Recommended** |

Why Astro: the schema turns "flip this item to available" into a checked operation. If someone marks the installer as available without a command or a checksum, the build fails instead of publishing a broken or unsafe page. Astro also ships no client JavaScript unless a component asks for it, which keeps the page usable without scripts.

Sources:

- Content collections with `file()` and Zod: https://github.com/withastro/docs/blob/main/src/content/docs/en/guides/content-collections.mdx
- Deploy to GitHub Pages: https://github.com/withastro/docs/blob/main/src/content/docs/en/guides/deploy/github.mdx
- Eleventy path prefix and deployment: https://github.com/11ty/docs/blob/main/src/docs/deployment.md

Costs to accept: a Node toolchain enters a Go repository, and the site adds a lockfile and its transitive dependencies. [AGENTS.md](../AGENTS.md) requires justifying dependencies, so the implementation must record each package's license, maintenance state and `npm audit` result. Those facts were not verified when this was written. The [site README](../site/README.md) records them now.

Toolchain observed on the development machine on 2026-12-20: Go 1.27.5, Node 26.15.0 and npm 12.2.3. That check is done: Astro 7.5.2 declares `node >=22.23.4`.

## Repository layout

```text
site/
  README.md               How to build, preview and flip a placeholder
  package.json
  package-lock.json       Committed, as the Astro action expects a lockfile
  astro.config.mjs        site and base, both overridable
  src/
    content.config.ts     Collections and Zod schemas
    data/
      availability.json   One entry per capability, with its state
      releases.json       One entry per platform binary
      installer.json      The one-command installer
    schemas.ts            Zod rules for the data files and their build gates
    components/           Header, Hero, TerminalWindow, SectionHeading, one component per section, Footer
    i18n/
      es.ts               Interface strings in Spanish
      en.ts               Same keys in English, checked by the type system
    layouts/Base.astro
    lib/                  Small modules: menu behavior, display order, constants tied to the product
    pages/
      index.astro         Sends the visitor to the default language
      es/index.astro      Spanish page
      en/index.astro      English page
    styles/
      tokens.css          Colors, spacing, type and shadow, light and dark
      global.css          Sections, bands, panels, rows and buttons
  tests/                  Schemas, languages, contrast, order, product sync and menu
```

Add `site/node_modules/`, `site/dist/` and `site/.astro/` to `.gitignore`. The existing `/dist/` entry is anchored to the repository root and does not cover them. The directory contains no Go files, so `go build ./...` and `go vet ./...` ignore it.

## Placeholder model

Every section that depends on unfinished work reads a `state` from a data file. There are two states.

| State | What the page renders |
| --- | --- |
| `planned` | A visible text badge "Próximamente" and a short explanation. **No command, no download link, no checksum.** |
| `available` | The real content: command, links and checksums. |

A planned item never renders a copyable command. A placeholder command that looks real is the main risk of this design, because a student could paste it into a terminal.

### Schema rules (build gates)

- `available` requires every field that section needs. A missing field fails the build.
- Every download and installer URL must start with `https://github.com/Gatumbac/poliharness/releases/`. A typo or a swapped host fails the build.
- A checksum must match `^[a-f0-9]{64}$`.
- A signature or verification URL is required for every available binary, because [the security model](security.md) asks to verify signed artifacts and the installer is part of the trust boundary.
- A capability marked `available` needs a `confirmedOn` date, so the page can say when it was last confirmed.
- Every visible string in a data file is an object with both `es` and `en`, and neither may be empty. A missing translation fails the build.
- The installer schema is provisional. It allows a list of steps, each with a label in both languages, a command and an optional note, plus an optional verification block. The final shape comes from the Phase 7 work. Until then the entry stays `planned`, and the same URL, checksum and signature gates apply to whatever fields it gains.

### Initial data

| Entry | Initial state | Reason |
| --- | --- | --- |
| Demo coursework, courses, tasks, week | available | Works offline today |
| Interactive terminal and `poli --plain` | available | Phase 5 is complete |
| Evidence-based review with a personal AI key | available | Phase 4 is complete. Say that provider catalogs do not guarantee availability or quota, as the README does |
| Gemini, OpenRouter, DeepSeek | available | Registered providers. Live generation was not confirmed for every model |
| One-command installer | planned | Roadmap Phase 7 |
| Signed binaries: Linux amd64 and arm64, macOS amd64 and arm64 | planned | Roadmap Phase 7 |
| Aula Virtual Espol (Canvas) | planned | Roadmap 6D onward. Transport exists, no reader is wired |
| Build from source with Go 1.26 | available | Works today and fills the install section until the installer exists |

### Flipping a placeholder

This procedure goes into `site/README.md`:

1. Open the data file for the item.
2. Change `state` to `available`.
3. Fill in the fields the schema asks for. Run `npm run build` to see what is missing.
4. Run `npm run preview` and read the section.
5. Open a pull request. The site workflow builds it. Merging to `main` deploys it.

No component, style or page file is touched.

## Languages

Both languages cover the whole page: navigation, sections, data-driven content, error text and metadata.

Context7 documentation for Astro's i18n routing (consulted 2026-12-20) supports this setup:

```js
// astro.config.mjs
i18n: {
  locales: ['es', 'en'],
  defaultLocale: 'es',
  routing: { prefixDefaultLocale: true },
}
```

Source: https://github.com/withastro/docs/blob/main/src/content/docs/en/guides/internationalization.mdx

- Spanish is the default because the first audience is ESPOL students. URLs are `/es/` and `/en/`. Both carry a prefix, so the file layout matches the URLs.
- Check how the root `/` behaves with these settings at implementation time. The plan needs it to lead to `/es/` without a script.
- Both pages share the same components. Each receives its language and reads its strings from `src/i18n/`. The English file must have exactly the keys of the Spanish file, which TypeScript enforces.
- A visible language switcher is a plain link to the same section in the other language. Add `hreflang` alternates and set `lang` on each page.
- Each page uses its own official headline. The English page uses "Bring your coursework, files, and AI together in one terminal." The Spanish page uses "Tus materias, tus archivos y tu IA en una sola terminal." Both come from [brand.md](brand.md), which now names both headlines.
- The product itself speaks Spanish only, as [AGENTS.md](../AGENTS.md) requires. The English page must not imply English support in Poli. Its terminal sample keeps the real Spanish output and adds an English caption that explains it.
- Write the English copy from the same documented facts as the Spanish copy. Do not add claims in either language.

## Page structure

One page per language with anchored sections and a simple top navigation. The install section is the primary call to action.

| # | Section | Content | Depends on data |
| --- | --- | --- | --- |
| 1 | Hero | Official headline of the active language, one supporting sentence, install buttons and the real `poli demo` output in a terminal window | none |
| 2 | What Poli does | Three ideas: coursework, files, AI. One terminal. | none |
| 3 | How to read a review | The five review states with their labels and meaning. The example output they refer to is in the hero | none |
| 4 | What works today | Table of capabilities with a text state label | availability |
| 5 | Install | Command, platform list, checksum and signature verification, manual install, recovery and removal | installer, releases |
| 6 | First steps | `poli demo`, `poli`, `poli tasks`, `poli week` | none |
| 7 | Privacy and security | Read-only sessions, consent before sharing, where keys are stored, what is never sent | none |
| 8 | Footer | MIT license, repository link, docs links, non-affiliation notice | none |

Use these facts and no others on the page. Each one is already documented:

- The first audience is students in computing and other technology programs.
- Review is read-only and asks for consent once per session before sharing material with a provider.
- Saved keys are unencrypted unless the student keeps them session-only, and the CLI says so.
- Poli is independent and not affiliated with or endorsed by ESPOL or Instructure.

The five review statuses in section 3 are shown with words, not only symbols: `satisfied`, `partial`, `missing`, `unverified`, `unknown`. Keep ✓, ◐ and ✗ only as an addition to the words, as [brand.md](brand.md) requires.

The terminal sample in the hero should be regenerated from the real offline demo output at implementation time, not typed by hand, so it does not drift from the product. The output below was captured on 2026-12-20 with `poli demo`. It uses synthetic data and no AI provider.

```text
Demostración de PoliHarness
Usamos datos simulados y no nos conectamos a una IA externa.

Metodología de la Investigación
Propuesta de investigación

¿Qué me falta para completar esta actividad?
✓ Ya definiste la pregunta de investigación.
◐ Describiste la muestra, pero falta explicar cómo reclutarás a los participantes.
✗ Falta incluir el cronograma.

¿Por dónde empiezo?
Empieza por explicar cómo contactarás a los participantes. Después, añade las fechas de recolección y análisis de datos.
```

This sample shows three statuses. The full five-status report comes from `poli review` and the fixtures in [product.md](product.md). The page shows the demo output, with a legend of the five states, and does not label that output as a full report.

## Visual design

- Reuse the terminal palette: blue and cyan accents (#60A5FA and #22D3EE on dark, #1D4ED8 and #0E7490 on light), with #101820 as the dark reference background, from [interactive-terminal.md](interactive-terminal.md).
- Light and dark themes through `prefers-color-scheme`. Check contrast for every text and accent pair against WCAG AA.
- System font stack, no web fonts, so no third-party request.
- State is always a text label. Color is never the only signal.
- Visible focus rings, a skip link, semantic landmarks, and the correct `lang` on every page. Mark passages in the other language, such as the Spanish terminal sample on the English page, with their own `lang`.
- Respect `prefers-reduced-motion`. No animation is required.
- Layout works from 320 px wide. Commands scroll horizontally and the demo output wraps.
- One central axis. A header with the brand on the left, the page links centered and the language switch on the right. A centered hero with two soft blue and cyan tints behind it. Sections that alternate between the page color and a tinted band, equivalent items in equal columns, and related rows inside one panel.
- On a narrow screen the header becomes a menu button. The links and the language switch open below it.

## Interactivity

The page works with JavaScript disabled. Two small scripts enhance it: the language links keep the section you are reading, and the mobile menu becomes a button. Without JavaScript the links and the language switch simply stay visible. There is no copy button.

## Privacy and security of the site

- No analytics, trackers, third-party fonts, embeds or remote scripts.
- Pin every GitHub Action by commit SHA, as [ci.yml](../.github/workflows/ci.yml) already does.
- The deploy workflow gets `pages: write` and `id-token: write` only on the deploy job. The build job keeps `contents: read`.
- Install instructions teach download, verify, then run. Do not present piping a remote script into a shell as the only path. Offer manual recovery and removal, as Phase 7 requires.
- No student data, real course names or real credentials on the page. Examples stay synthetic.

## Build and deploy

**Phase 1, local only.** The site runs on the developer machine with `npm run dev` and `npm run preview`. Hosting and domain are out of scope for now. Keep `site` and `base` out of the code path by reading them from environment variables, with `base` defaulting to `/` so local links work without setup.

**Phase 2, later.** The repository is public, so GitHub Pages is available. The default address would be `https://gatumbac.github.io/poliharness/`, which needs `site: 'https://gatumbac.github.io'` and `base: '/poliharness'`, and every internal link must respect `base`. A custom domain removes `base`. Confirm the Pages setting at that time.

When the time comes, add a separate workflow, `.github/workflows/site.yml`, so the Go CI stays untouched:

- Triggers: pull requests and pushes that change `site/**`, plus `workflow_dispatch`.
- Pull requests: build only.
- Push to `main`: build, then deploy to the `github-pages` environment.
- Settings change by hand: in the repository settings, set Pages source to GitHub Actions.

Versions seen in the Astro deployment guide on 2026-12-20: `withastro/action@v6`, Node 24, `actions/checkout@v7`, `actions/deploy-pages@v5`. Re-check them and pin SHAs when implementing.

A build-only workflow is cheap and does not publish anything, so it can arrive with unit 1 if you want pull requests to check the site early.

## Acceptance checks

| Check | How |
| --- | --- |
| Build passes | `npm ci && npm run build` in `site/` |
| Type and content check | `npx astro check` |
| Gate works | Set the installer to `available` without a command and confirm the build fails. Repeat with a foreign host and a bad checksum |
| No fake command | With the installer `planned`, search the built HTML for any install command and find none |
| Languages | Both `/es/` and `/en/` render. Remove one translation from a data file and confirm the build fails. The switcher keeps the visitor on the same section |
| Language metadata | Each page has the right `lang`, `hreflang` alternates and a translated title and description |
| Base path | Build with `base` set to `/poliharness/` and check every link and asset. Phase 2 only |
| No scripts needed | Disable JavaScript and read every section |
| Accessibility | Keyboard-only walk, a screen reader pass, 320 px width, light and dark themes, contrast check |
| Copy | Review every sentence against the writing rules in [brand.md](brand.md) |
| Go untouched | `go build ./...`, `go vet ./...` and `go test -race ./...` still pass |
| Dependencies | `npm audit`, licenses and maintenance of each direct package recorded in `site/README.md` |

## Work units

Each unit is a focused Conventional Commit with its checks and docs, about 400 changed lines or fewer.

| Unit | Content | Commit message |
| --- | --- | --- |
| 1 | `site/` scaffold, config, lockfile, `.gitignore`, build-only workflow | `feat(site): scaffold static site and build check` |
| 2 | Schemas, the three data files, build gates | `feat(site): add availability data with validated placeholders` |
| 3 | i18n routing, layout, tokens, themes, base components, language switcher | `feat(site): add bilingual layout and design tokens` |
| 4 | Spanish and English copy for all sections, with the demo sample | `feat(site): add presentation and install sections` |
| 5 | Deploy job and Pages permissions. Deferred until hosting is decided | `ci(site): deploy to GitHub Pages` |
| 6 | `site/README.md`, README link, architecture and roadmap notes | `docs(site): document the website and placeholder workflow` |

## Status of the work units

Units 1 to 4 and 6 are done. Unit 5, the deploy workflow, waits for a hosting decision. The first viewport and the other design improvements are left open on purpose, and the [site README](../site/README.md#changing-the-design) lists them.

## Documentation to update when built

This list was carried out in unit 6, except the roadmap checkbox, which stays unchecked until the page is published.

- `README.md`: link to the site and a short "Website" note.
- `docs/architecture.md`: state that `site/` is outside the Go module and adds no executable.
- `docs/roadmap.md`: update the Phase 7 website item only when the page is live.
- `AGENTS.md`: one line saying the site follows the same language rules and has its own validation.

## Open decisions

Resolved on 2026-12-20:

- **Language.** Spanish and English on the whole page, with Spanish as the default.
- **Hosting.** Local first. GitHub Pages or a custom domain later. This changes `base` only.
- **Repository visibility.** Public.
- **Package manager.** npm.

Still open:

1. **Installer shape.** The page needs the final command, the platform list and where checksums and signatures live. Those come from the Phase 7 work. The provisional schema and the `planned` state cover the gap.
2. ~~Node support.~~ Resolved: Astro 7.5.2 declares `node >=22.23.4`, `site/package.json` repeats it in `engines`, and the site builds and tests on Node 26.15.0.
3. ~~Which review sample to show.~~ Resolved on 2026-12-20: the real output of `poli demo`, with a legend of the five states taken from [review.md](review.md). The page does not present the three-state output as a full report.
