# Website

Objective: installation and presentation page in `site/`, Spanish and English, with placeholders for unfinished product parts. Detailed design: [docs/site-plan.md](../../docs/site-plan.md).
Branch: `feat/website`. Delivery strategy: `ask-on-risk`, no push or pull request until the user asks. Test runner: `npm run build` and `npx astro check` in `site/`, plus `go build ./...`, `go vet ./...` for regressions.

## Specs

- S1. "La página debe ser de instalación y presentación."
- S2. "hagamos que viva en una carpeta site/ dentro de este repositorio."
- S3. "Para aquello que aún no está disponible, dejaremos una especie de placeholder para que en el momento en que esté disponible, cualquiera pueda escalar la web modificando solo esas partes."
- S4. "usemos español e inglés en toda la página."
- S5. "comencemos levantando todo localmente. No nos preocupemos de eso aún." Hosting and domain are out of scope for now.
- S6. "Para el gestor usemos npm."
- S7. "Sobre la forma final del instalador, aún no tengo idea." The installer stays a placeholder with a provisional schema.
- S8. Assumption from the repository rules: one Go module and one executable, so the site adds no Go code (AGENTS.md).

## Tasks

- [x] T1. Scaffold `site/`, Astro config, lockfile, `.gitignore` entries. S2, S5, S6. Route: inline. Commit: `feat(site): scaffold static site and build check` on `feat/website`. Evidence: `npm run build` and `npm run check` pass (0 errors), preview served `/` with 200, `go build ./...` and `go vet ./...` pass. Risk: item 5 (dependencies added; audit findings recorded in `site/README.md`)
- [x] T2. Zod schemas, three data files, build gates. S3, S4, S7. Route: inline. Commit: `feat(site): add availability data with validated placeholders` on `feat/website`. Evidence: `npm test` 25 of 25 pass, `npm run check` 0 errors, build fails on an installer without steps and on a release with a foreign host, then passes again with the data restored. Risk: item 5 (adds `@types/node`) and item 2 (link and command gates are the security control for the installer)
- [x] T3. i18n routing, layout, tokens, themes, switcher. S4. Route: inline. Commit: `feat(site): add bilingual layout and design tokens` on `feat/website`. Evidence: `npm test` 55 of 55 pass, `npm run check` 0 errors on 23 files, build produces `/es/`, `/en/` and a redirect at `/`, screenshots reviewed in light and dark at 1280, 390 and 320 px, built HTML has no command or download link while the installer is planned and renders the command when it is available. The Impeccable detector returned no findings. Risk: none (presentation only, no new dependency; the data gates from T2 are untouched)
- [ ] T4. Spanish and English copy and all sections. S1, S4. Route: inline. Commit: pending
- [ ] T5. Deploy workflow. Deferred until hosting is decided. S5. Commit: pending
- [ ] T6. `site/README.md`, README and docs updates. S3. Route: inline. Commit: pending

Route declaration: every task is inline. No Writer trigger holds because the units depend on each other and each is about 400 changed lines or fewer.

## Log

- L1 (2026-12-20). User request, verbatim: "La página debe ser de instalación y presentación. Sé que aún faltan ciertas cosas dentro del proyecto, pero estarán listas dentro de pocas horas. Primero debemos planificar detalladamente cómo construir la página. Para aquello que aún no está disponible, dejaremos una especie de placeholder para que en el momento en que esté disponible, cualquiera pueda escalar la web modificando solo esas partes."
- L2 (2026-12-20). "Por ahora, hagamos que viva en una carpeta site/ dentro de este repositorio. Luego, si es necesario cambiarlo, lo haremos."
- L3 (2026-12-20). "Go ya está instalado en esta máquina. Con respecto al idioma, usemos español e inglés en toda la página. Sobre hosting o dominio, comencemos levantando todo localmente. No nos preocupemos de eso aún. El repositorio es público. Para el gestor usemos npm. Si algo cambia, luego lo modificamos. Sobre la forma final del instalador, aún no tengo idea."
- L4 (2026-12-20). "Sí, empieza con la unidad 1."
- Note: Astro 7.5.2 (MIT) declares `node >=22.23.4`. Development machine has Node 26.15.0 and npm 12.2.3. Build-only workflow was left out of T1 because the user's approval named structure, Astro project, lockfile and `.gitignore` only.
- T1 (2026-12-20). Installed astro 7.5.2, @astrojs/check 0.9.12 and typescript 7.1.2, pinned exactly. `npm audit` reports four moderate findings through astro > svgo > css-select > css-what. The only offered fix downgrades to astro 5.15.9, so it was not applied. Recorded in `site/README.md`.
- T1 (2026-12-20). The first docs commit failed with "Author identity unknown". Earlier commits are by another author, so no identity was assumed. `docs/site-plan.md` and this file were staged. The user then supplied the GitHub login and ESPOL email, and the identity was set in the repository-local git config only. The global config was not changed.
- T2 (2026-12-20). A test caught that Zod's `trim()` ran before the command regex, so `"ls\r"` was accepted after being cleaned silently. The gate now rejects instead of trimming. Renamed the planned `since` field to `confirmedOn` in the plan. Added `@types/node@22.20.8` (MIT, types only) so `astro check` can type-check the tests. `npm audit` is unchanged at four moderate findings.
- T2 (2026-12-20). Judgment call to confirm: `confirmedOn` is `2026-12-20` for all five available entries. The user ran the offline checks that day, but live AI generation did not work with Gemini. The `evidence-review` and `ai-providers` summaries say that model availability and live quality are not guaranteed.
- Tooling (2026-12-20). On the user's request, the Impeccable skill was installed at project level in `.claude/skills/impeccable/`, copied from the audited commit `ba1ff6f68a9f5ac8b0ef3275214765a0ec41a83f` of `pbakaus/impeccable` (identical, no symlinks), not through `npx`. The audit was partial: `SKILL.md`, the launcher, checksums and the engine's network, telemetry and environment code. The 40 reference playbooks, the 14,000-line browser script and the MCP and hook crates were not read.
- Tooling (2026-12-20). The engine 0.1.51 was downloaded to `~/.impeccable/bin/0.1.51/` and its sha256 matches `engine-checksums.txt`. Telemetry is off through `.impeccable/config.json` (`"telemetry": false`). Every run of the skill must also set `DO_NOT_TRACK=1`, `IMPECCABLE_NO_TELEMETRY=1` and `IMPECCABLE_OFFLINE=1`, because `IMPECCABLE_OFFLINE` has no config file equivalent. No hooks, no login, no `live` mode.
- Tooling (2026-12-20). The engine resolved `docs/product.md` as the product file and reported it as a legacy schema. `init` would write to that file, so no write was made until the user decides where the product context should live.
- T3 (2026-12-20). The Impeccable new-work flow asks for an interview, a random direction roll against impeccable.style and a decision page. The skill itself says a direction pinned by the brief skips the roll. `docs/brand.md` and `docs/site-plan.md` pin the palette, restraint and system fonts, so the roll and the finish-reviewer subagent were not run. Its craft floor and detector were applied instead. The user can still ask for a roll.
- T3 (2026-12-20). The Playwright MCP could not start because Chrome is missing at `/opt/google/chrome/chrome`. Nothing was installed. Screenshots came from headless Brave with a temporary profile and `--blink-settings=preferredColorScheme` (0 is dark and 1 is light in this build). Keyboard focus, the skip link and a screen reader were not exercised in a real browser.
- T3 (2026-12-20). Defects found and fixed from the screenshots: the collection returned items alphabetically instead of in data-file order, now fixed with `sortByIds`, and the mobile header wrapped badly, now fixed with a two-row layout. The root redirect page generated by Astro waits 2 seconds (`meta refresh`), which is acceptable and not configurable here.
- Mirror: Engram copy under `odd/website/tasks` is pending. Auto mode blocked `mem_save` earlier because a hook rewrites its input.
