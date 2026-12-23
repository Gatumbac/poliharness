# Interactive terminal design

Phase 5A records the approved design. Phase 5B.1 delivered the provider registry. Phase 5B.2 delivered shared review coordination. At the Phase 4D.4 baseline (`e29c405`), bare `poli` still prints help, `poli review` supports follow-up, and coursework is synthetic. Phase 5C.1 installed the TUI modules for headless tests. Phase 5C.2 starts the minimal inline or linear interface on terminals. Phase 5C.3 adds the responsive POLI header. Phase 5D delivers the welcome menu and guided example. Phase 5E adds connection management. Phase 5F provides the interactive academic home with demo coursework.

## Student experience

As of 4.4, the interactive renderer uses the alternate screen. Earlier references to inline mode and the inline test fixture identify the graphical terminal path. Plain mode remains linear.

Open directly into a conversation with enough academic context to decide what to do next. A student can also check deadlines without AI. Keep the [product](product.md), [brand](brand.md), [review protocol](review.md) and [security model](security.md) authoritative.

### Returning home (target with future conversation support)

Use the shadowed block POLI wordmark, build version, localized headline, optional greeting, one contextual summary, local suggestions, focused composer and status line. The following Spanish UI specimens use synthetic data. Names, counts, version, provider and model are examples only.

```text
    PoliHarness                                      v0.1.0
    Carpeta: proyecto-inventario

    ██████╗  ██████╗ ██╗     ██╗
    ██╔══██╗██╔═══██╗██║     ██║
    ██████╔╝██║   ██║██║     ██║
    ██╔═══╝ ██║   ██║██║     ██║
    ██║     ╚██████╔╝███████╗██║
    ╚═╝      ╚═════╝ ╚══════╝╚═╝

    ¿En qué trabajamos hoy?

    Bienvenida, Ana.

    ╭─ Tu semana ──────────────────────────────────────────╮
    │   6 materias       4 pendientes       2 para hoy     │
    │                                                      │
    │   Próxima entrega                                    │
    │   Bases de Datos                                     │
    │   Taller 3                                Hoy 23:59  │
    ╰──────────────────────────────────────────────────────╯
    Datos de demostración actualizados al iniciar.

    Prueba preguntando

      ¿Qué tengo que entregar esta semana?
      ¿Mi trabajo cumple con la rúbrica?

    › Escribe un mensaje…

    Proveedor: DeepSeek             Modelo: deepseek-flash
    /help  Ver comandos             Ctrl+C  Salir
```

- Use a greeting only with an authorized profile or a voluntary preference. Never infer identity from a path. Hide grades. Use a safe folder label. Git branch display is optional pending a safe local design. Never invoke a shell from the agent.
- Use one clock snapshot and the academic service for local dates. Show freshness and distinguish unknown, unavailable and empty data. Only claim completion when the source establishes it.
- Prefer “Tu trabajo actual” for a selected linked task. Resolve ambiguous links explicitly. Use “Tu espacio de estudio” with AI alone. Without AI, focus available academic actions or the scripted demo instead of a composer that cannot send.
- Derive suggestions from available capabilities and local metadata. Never spend tokens, validate a key remotely or open a review merely to render home. A saved credential only establishes local presence.

### First run

Keep the wordmark above this shorter flow when space permits. Start with setup selected and keep the demo one selection away.

```text
    Bienvenido a Poli.

    ¿Cómo quieres empezar?

    › Configurar Poli
      Explorar la demostración
      Continuar sin configurar

    ↑ ↓  Navegar      Enter  Continuar      Esc  Salir
```

```text
    Configura tus conexiones

    › Plataforma académica                 Sin conectar
      Proveedor de IA                      Sin conectar
      Continuar

    Ambas conexiones son opcionales.
```

Either choice can come first. Offer only available academic sources. For now show labeled demo data or skip. The scripted demo needs no network, files, key or setup. Keep it isolated from any saved external account. Support changing choices later without repeating onboarding on every launch.

For AI, select a registered provider, explain where the key goes, accept hidden input, validate through its catalog and filter the returned models by keyboard. Explain possible charges and unknown pricing. Handle invalid keys, empty catalogs and unavailable selections without automatic fallback. Default to session memory. Require explicit confirmation after explaining the risks of unencrypted private storage.

### Review and conversation

Replace the large header with task context once work starts. Keep permissions discoverable. A consent prompt must show the actual scope before confirmation, including on narrow screens.

```text
    Autorizar revisión académica

    Cuenta: Demostración
    Actividad: Propuesta de investigación
    Lectura local: propuesta
      proposal.md

    Proveedor: DeepSeek
    Modelo: deepseek-flash
    Destino: https://api.deepseek.com

    Poli podrá leer el archivo indicado y enviar al proveedor
    tus preguntas, la conversación, las instrucciones, la
    rúbrica y fragmentos del trabajo. Pueden incluir datos
    personales y cambios durante esta sesión.
    El proveedor puede cobrar por el uso.

    › Cancelar
      Solo actividad
      Actividad y carpeta
```

Offer task-only review and optional folder access together. Default to cancellation. General chat carries no task or folder. Local review carries no academic identity. Apply [workspace rules](workspace.md) before any read.

```text
    Propuesta de investigación

    Actividad consultada
    Archivo leído: proposal.md

    ◐ Muestra y reclutamiento
      Parcial
      Describes a 30 estudiantes. Explica cómo los contactarás.
      Evidencia: proposal.md:4-8

    › Pregunta sobre el informe

    /review  Revisar de nuevo       /status  Consultar permisos
```

Use real activity and retry events, approved relative paths and controlled failures. Without tools, show complete filtered lines as they arrive and release the last fragment only after success. With tools, show the final validated reply once. Cancellation discards pending text. Previously printed CLI lines can remain visible. Avoid fabricated percentages or simulated token streaming. Render validated findings with all five evidence states, next steps and eligible estimates. Keep follow-up distinct from reassessment.

## Terminal contract

- In `cmd/poli`, preserve `cli.Run` for explicit commands and redirected bare invocations. Start full-screen interaction only with terminal stdin and stdout. Preserve stdout, stderr, JSON, exit codes and lazy service construction. Reserve `poli --plain` for line-oriented interaction on a terminal. Never prompt in a pipe.
- Use the alternate screen with an in-memory viewport. Closing a session cannot erase emulator history.
- Keep native foreground and background. Try blue/cyan accents (#60A5FA/#22D3EE dark, #1D4ED8/#0E7490 light), subtle shadow and optional gradient. Validate contrast. Honor `NO_COLOR` independently of navigation. Use plain text without cursor movement or animation for limited terminals and screen readers.
- Measure display cells and height. Start at 80 columns, reduce secondary detail below 80, use a compact single column below 60 and minimal or linear interaction below 40. Drop large branding first. Keep decisions readable and scrollable.
- Arrows navigate, Tab and Shift+Tab move focus, Enter confirms, PageUp/PageDown scroll and Esc backs out or cancels. Ctrl+C interrupts active work and exits at idle home. Deny pending consent on dismissal. Test multiline paste and key differences across terminals.
- Preserve `/help`, `/status`, `/review`, `/exit` and `/quit`. Add `/home`, `/courses`, `/tasks`, `/week`, `/connections`, `/models` and `/new` incrementally. Dispatch directly to application services. Keep academic commands model-free.

## Architecture and ownership

Keep one module and one executable. Follow [package boundaries](architecture.md). Create files only as features need them.

| Location | Planned responsibility |
| --- | --- |
| `cmd/poli` | Dispatch, terminal capability checks, lazy factories and independent integration registration |
| `internal/cli` | Existing arguments, diagnostics, output contracts and exit codes |
| `internal/interaction` | Coordinate session opening, approvals, turns, errors and closure for the CLI and future TUI (implemented) |
| `internal/tui` | Root model, update, view, typed messages, navigation, focus, keys and asynchronous operations |
| TUI views | Welcome, onboarding, connections, model picker, home, coursework, consent, conversation, report and help |
| TUI components | Brand, summary, suggestions, composer, status bar, secret input, theme and layout |

Neither presentation imports the other. Keep UI libraries out of the engine, academic domain and services. Reuse the review service’s `Resolve` and `Open` methods, then `Session.Evaluate` or `Session.Send`. Preserve evidence validation, scope checks and the engine's sequential loop.

### Provider registry (5B.1, implemented)

At the baseline, inspect `internal/provider/service.go` (fixed provider enumeration), `internal/cli/account.go` (labels, prompts and model recommendation), `internal/config/preferences.go` (defaults and validation), `internal/config/provider.go` (routing) and `cmd/poli/main.go` (registration).

Register stable IDs, labels, credential instructions, catalog, model validation, capabilities and client construction explicitly. Keep trusted destinations in integrations. Shared logic must not embed provider or model names. Preserve valid saved preferences and represent an unconfigured installation explicitly. Use deterministic ordering and a synthetic fourth provider as the contract test.

### Events and lifetime

1. The root model owns navigation, dimensions, connection summaries, drafts, visible history, operation status and dialogs. Update handles typed events. View renders sanitized state without I/O.
2. Run blocking work outside the event loop. Return results with session and operation IDs. Ignore stale results and prevent stale writes by serializing mutations. Use one owner for the mutable `provider.Service` throughout the process and one active turn per review.
3. Give the terminal one input owner. Avoid competing raw readers. Isolate secret entry from ordinary editing, snapshots, history and traces. Bound paste, clear pending credentials on abandonment and preserve the previous working account on failure.
4. Bridge approval callbacks to a cancelable request and a single response. Keep the UI responsive. Deny by default. Check the grant before every transfer including retries.
5. Cancel work, unblock pending prompts, revoke grants and coordinate reader closure on cancellation or exit. Discard history and evidence on context, account, scope, destination, provider or model changes. Require fresh consent. Data already transmitted cannot be recalled. Restore the terminal on every exit path.
6. Escape untrusted content before applying styles. Keep raw HTTP bodies, secrets and absolute paths out of diagnostics. Treat file access through the authorized reader as the only source for file selectors.

## Library decision

Phase 5A research snapshot for Go 1.26. Versions are reference points for evaluation. See the resolved versions below.

| Candidate and manifest | License | Decision |
| --- | --- | --- |
| [Bubble Tea](https://pkg.go.dev/charm.land/bubbletea/v2) [2.4.1](https://raw.githubusercontent.com/charmbracelet/bubbletea/v2.4.1/go.mod) | MIT | Prefer Model-View-Update for deterministic transitions, asynchronous commands and inline rendering |
| [Lip Gloss](https://pkg.go.dev/charm.land/lipgloss/v2) [2.1.1](https://raw.githubusercontent.com/charmbracelet/lipgloss/v2.1.1/go.mod) | MIT | Centralize style and composition |
| [Bubbles](https://github.com/charmbracelet/bubbles) [2.2.2](https://raw.githubusercontent.com/charmbracelet/bubbles/v2.2.2/go.mod) | MIT | Select viewport, editor, search and keys as needed. Review clipboard behavior |
| [Huh 2.0.3](https://raw.githubusercontent.com/charmbracelet/huh/v2.0.3/go.mod) | MIT | Defer a second navigation abstraction for forms |
| [tview 0.42.0](https://raw.githubusercontent.com/rivo/tview/v0.42.0/go.mod) | MIT | Fewer declared dependencies, useful for full-screen panels, requires coordinated widget mutation on tcell v2 |
| [tcell v3.6.0](https://raw.githubusercontent.com/gdamore/tcell/v3.6.0/go.mod) | Apache-2.0 | Direct cell control increases editor and layout work |
| [x/term](https://pkg.go.dev/golang.org/x/term) | BSD-3-Clause | Retain for CLI and terminal detection. A custom renderer would own Unicode, paste and cursor handling |

### Phase 5C.1 dependency review

On 2026-12-18 the stable v2 modules resolved to [Bubble Tea 2.4.1](https://github.com/charmbracelet/bubbletea/releases), [Lip Gloss 2.1.1](https://github.com/charmbracelet/lipgloss/releases) and [Bubbles 2.2.2](https://github.com/charmbracelet/bubbles/releases). All three use MIT licenses. Keep the related v2 releases under joint review as they share terminal and rendering dependencies. Recheck the pinned ultraviolet and uniseg pseudo-versions during upgrades. The CLI retains x/term 0.49.0.

The module graph grew from 2 to 31 external modules including test and unused edges. The manifest now lists 4 direct and 17 indirect requirements. Review with `go list -m all`, `go mod graph` and `go list -deps -test ./internal/tui`. Module license files include MIT, BSD and Apache 2.0 (cvt). Preserve applicable copyright, license, disclaimer and NOTICE text for distributed code. Recheck linked packages before shipping the UI. Module verification passed and `govulncheck -test ./...` (v1.11.0) reported no known vulnerabilities in this run.

The headless fixture checks keyboard bindings, Unicode textarea input, viewport scrolling, spinner updates, resize, Escape and context cancellation. Textarea brings in atotto/clipboard. Keep secret entry separate and prevent clipboard commands from handling credentials. Other dependencies cover ANSI, color profiles, Unicode width, terminal input cancellation and platform-specific terminal control.

#### Measurements

Linux amd64, Ryzen 7 3700U, Go 1.26.11 with nodwarf5. Compare b1c01a1 and the test-only integration using `CGO_ENABLED=0 go build -buildvcs=false -o /tmp/poli ./cmd/poli`. Help measurements are medians of 30 subprocess runs after one warm-up, with output discarded and peak RSS from wait4.

| Metric | Baseline | With test imports |
| --- | ---: | ---: |
| Executable bytes | 10,529,701 | 10,529,869 |
| Help wall time | 6.93 ms | 5.13 ms |
| Peak RSS | 13,108 KiB | 13,108 KiB |
| CLI dependency list entries | 213 | 213 |

The CLI dependency lists matched exactly. Treat timing differences as local variation. A separate temporary main rendering the test probe once measured 5,319,059 bytes versus 1,869,801 for a simple print. This estimates standalone rendering overhead only. Measure the actual linked CLI again in 5C.2.

Run `go test -bench=. -benchmem ./internal/tui`. The probe rendered in 474,505 ns/op with 15,068 B/op and 169 allocations. Resize updates took 2,833 ns/op with zero allocations. Both the CLI and compiled test binary built without CGO for Linux and macOS on amd64 and arm64. Only Linux amd64 ran locally. Native terminal restoration and visual layout remain pending.

### Phase 5C.2 production measurements

Compared 4b7d3ba with 3b9ce44 on Linux amd64 using the build flags above. The executable grew from 10,529,869 to 13,050,086 bytes (+23.9%). CGO-disabled dependency entries grew from 212 to 247. Production links Bubble Tea, colorprofile and cancelreader. The latter two existing MIT modules are now direct requirements for monochrome rendering and interruptible line input. Bubbles, Lip Gloss and clipboard remain outside the executable.

Each cell shows median / p95 wall time in milliseconds over 30 runs after a warm-up. Peak RSS via wait4 was 13,516 KiB for both builds across these commands. Launcher overhead may mask small differences.

| Command | Before | After |
| --- | ---: | ---: |
| --help | 4.49 / 6.89 | 4.57 / 6.34 |
| version | 4.64 / 5.87 | 5.01 / 6.31 |
| tasks --json | 4.85 / 6.20 | 5.61 / 7.12 |

The Linux PTY showed first content at 26.43 / 28.30 ms. Immediate resize and Ctrl+C through process exit took 514.77 / 515.57 ms. The PTY supplies no emulator replies. Bubble Tea allows 500 ms to drain pending queries. Real emulator timings remain unverified. The root resize and view benchmark measured 95.45 ns/op, 24 B/op and one allocation.

Run `python3 scripts/check-terminal.py bin/poli` with Python 3.11+ after building. The harness checks attributes, cursor visibility, signals, disconnect, resize, plain output and CLI regression. Only Linux amd64 ran natively. CGO-disabled builds passed for Linux and macOS on amd64 and arm64.

The inline view exits normally on Esc, Ctrl+C or Ctrl+D. A file-preserving reader reports EOF to the event loop. Plain input accepts up to 4096 bytes per line. Normal EOF and voluntary exit return 0. Process SIGINT and SIGTERM return 130 and 143 respectively, including conventional line-mode SIGINT. Startup failures and redirected --plain return 1. Invalid combinations retain CLI usage code 2.

### Phase 5C.3 visual identity

The header shows a six-line POLI mark at 60 columns and 12 rows or more. It uses extra whitespace at 16 rows. The title row aligns the version with the right margin. Margins are four cells from 80 columns, two from 40 and zero below 40. Smaller layouts drop artwork and secondary content before the exit hint.

A color profile triggers one asynchronous background query. Until a reply arrives, text uses native colors. Dark and light backgrounds select blue-to-cyan gradients with separate shadow colors. ANSI 16 uses two accent bands. A nonempty NO_COLOR skips the query and styles. Plain mode stays line-oriented. The available actions are exit keys only. Circular keyboard focus, disabled choices and textual markers are exercised with synthetic options pending the welcome flow.

Run `go test ./internal/tui` to compare the six layout fixtures. Inspect color separately with the PTY harness above. It simulates light, dark and missing replies. The reference contrast tests use #101820 and white. User-defined terminal palettes and font metrics can differ.

On Linux amd64 with the same CGO-disabled settings, the executable grew from 13,050,086 to 13,265,575 bytes (1.65%). Dependencies increased from 247 to 249 without clipboard support. Median / p95 times in ms over 30 warm runs were 4.84 / 6.27 for help, 4.66 / 6.06 for version and 5.17 / 6.11 for tasks JSON. Monochrome PTY first content took 26.77 / 30.60 and immediate exit took 514.78 / 518.14. The root resize and view benchmark now exercises the expanded header at 60 columns and measured 2,822 ns/op, 1,664 B/op and 14 allocations. Colored wordmark construction happens on theme events outside that benchmark.

### Phase 5D welcome and guided demo

At the 5D baseline each launch started at welcome with setup selected. Down and Enter start the example. Enter sends the follow-up in the same session. Repeating opens a fresh session. Esc returns to the originating menu and restores focus. Skipping setup exposes the example and local command guide. Plain mode accepts numbered choices and /demo. No onboarding preference is stored.

Reserve space for actions before the wordmark (at least 60 columns and 17 rows on welcome). A bounded slice of wrapped lines handles paging with Page Up and Page Down. The inline and plain presentations share menu actions. All three presentations use the same scripted session implementation. The existing MIT x/ansi dependency is now direct for cell-aware wrapping and clipping.

On Linux amd64 under the same CGO-disabled settings the executable grew from 13,265,575 to 13,321,585 bytes with 249 dependency entries unchanged. Median / p95 PTY startup took 28.87 / 31.61 ms and immediate exit took 515.46 / 519.60 ms in 30 runs. A first scripted result including agent creation took 18.41 µs/op excluding rendering. Root resize and menu view took 30.29 µs/op and 3,528 B/op. The PTY harness walks both modes. Only Linux amd64 ran natively.

### Phase 5E connection management

The welcome screen now opens independent academic and AI choices. Academic options are demo or skip. Completing or skipping setup saves version 1 onboarding.json and opens the contextual home on future launches. The demo alone does not persist a choice. A missing or unsafe configuration can never silently authorize a provider request. Local key presence does not establish remote availability.

Inline input supports typing and bracketed paste. The plain flow uses a dedicated hidden prompt with Esc cancellation. Both modes filter the returned catalog locally, four models per page. The current model is focused if listed. Changing a model preserves the current storage policy. New keys default to process memory. File storage and removal require explicit confirmation. A temporary connection can be ended without deleting a saved account.

Build a temporary test binary with `go test -c -o /tmp/poli-onboarding.test ./internal/tui` and run `python3 scripts/check-onboarding.py /tmp/poli-onboarding.test`. This harness uses an isolated home and synthetic registry, checks cancellation, terminal attributes, credential isolation and startup after saving. The fake terminal entry point is absent from production.

On Linux amd64 with the previous build flags, the executable grew from 13,321,585 to 13,396,291 bytes. The 249 dependencies still exclude clipboard support. Over 30 runs the median / p95 PTY first content took 29.77 / 53.25 ms and immediate exit took 515.50 / 530.71 ms. The menu resize and view benchmark reported 36.76 µs/op, 3,880 B/op and 38 allocations. Linux and macOS amd64 and arm64 builds passed. Only Linux amd64 ran natively.

### Phase 5F academic home

With AI omitted, home offers academic actions. The demo uses America/Guayaquil and one reference instant per snapshot. Pending counts include pending and resubmission states across all dates. Today includes earlier outstanding deadlines on the same local day. The next deadline excludes overdue work. The next interaction after a deadline or date change refreshes the menu before using a stale selection.

Open courses, tasks or the week, then select a task for instructions and optional rubric levels. Use F to filter tasks, Tab to move between filter groups and R to reload from home. The numbered interface exposes the same choices plus `/courses`, `/tasks`, `/week` and `/connections`. Run `python3 scripts/check-coursework.py bin/poli` outside a project-local configuration directory. It isolates synthetic data and checks both modes, terminal restoration and unchanged associations.

Linux amd64 measurements against aae9403 used the 5C.2 build flags and 30 launches after warm-up. The executable grew from 13,396,291 to 13,486,467 bytes (+0.67%). Dependency entries stayed at 249. Peak child RSS across the harness rose from 14,636 to 14,896 KiB.

| Median / p95 in ms | Before | After |
| --- | ---: | ---: |
| Help | 4.54 / 6.02 | 5.14 / 6.04 |
| Version | 4.70 / 5.59 | 4.94 / 6.10 |
| Tasks JSON | 4.96 / 6.41 | 5.20 / 6.01 |
| PTY welcome | 28.39 / 31.58 | 30.30 / 49.25 |

The welcome resize benchmark grew from 29.29 to 44.40 µs and from 3,880 to 5,544 B/op with the larger root model. The dashboard rendered in 297 µs with 28,151 B/op and 233 allocations. Timing samples include host load. The PTY harness observed the returning demo summary after 27.71 ms inline and 6.79 ms in plain mode in one run. Linux and macOS amd64 and arm64 compiled without CGO. Only Linux amd64 ran natively.

### Phase 5G conversation

With local credentials and a selected model the editor takes focus. Tab switches to the home menu. Task detail selects the activity. The conversation decision includes the optional folder scope. Use `/context` to start a general, local or academic conversation. The first submitted question opens consent and subsequent questions reuse the session. The terminal displays completed tool activity, retry notifications and complete replies.

### Phase 5H assessment

Use `/review [question]` or the review action in task details. The terminal retains the request during selection and defaults to task-only access. Local assessments require student instructions. A full or targeted assessment produces a validated report. Follow-up questions reuse that report until another assessment starts or the session closes.

Open `/report` to select a finding with Up and Down, then press Enter. Left and Right change criteria. Home, End and Page Up/Down scroll the report. Esc returns to the previous view. In either mode `/report N` opens finding N. Plain mode prints the result and returns to input.

Run `python3 scripts/check-review.py /tmp/poli-onboarding.test` against the freshly compiled TUI test binary. Both modes review the research proposal and inventory manager, inspect a criterion, ask a follow-up and reassess after the harness edits an isolated fixture. Use a temporary directory outside Git trees for the production coursework suite.

On Linux amd64 with CGO disabled and VCS metadata omitted, the executable grew from 13,580,240 bytes at 7fa0220 to 13,598,239 bytes with the same 20 linked dependency modules. After a warm-up, 30 alternating PTY launches per build gave the following median and p95 times in milliseconds.

| Measurement | 5G | 5H |
| --- | --- | --- |
| First welcome content | 30.83 / 33.97 | 31.35 / 35.09 |
| Launch through immediate exit | 546.82 / 549.99 | 548.01 / 552.22 |

Separate batches recorded peak child RSS of 14,764 and 14,804 KiB respectively. The criterion navigation benchmark measured 93.86 µs, 5,008 bytes and 49 allocations per iteration. These are local observations. Only Linux amd64 ran natively. CGO-free builds passed for Linux and macOS on amd64 and arm64.

Run `python3 scripts/check-conversation.py /tmp/poli-onboarding.test` against the same freshly compiled test binary as 5E. The test process replaces HTTP transport with an isolated synthetic responder. The production binary contains no fake terminal entry point.

On Linux amd64 using the 5C.2 flags, the executable grew from 13,486,467 bytes at 39bcd72 to 13,580,240 bytes (+0.70%). Both builds have 249 dependency entries. Peak child RSS was 14,884 KiB for both runs. Median / p95 times in milliseconds over 30 launches after warm-up were:

| Operation | Before | After |
| --- | ---: | ---: |
| Help | 6.73 / 11.25 | 5.10 / 6.51 |
| Version | 7.66 / 10.10 | 4.92 / 6.58 |
| Tasks JSON | 6.44 / 7.80 | 5.25 / 5.97 |
| PTY welcome | 28.69 / 46.35 | 28.00 / 32.40 |

Host load affects these measurements. An editor insert, backspace and render took about 37 µs. Rendering 100 synthetic messages took about 2.41 ms and 630 KB per operation. Linux and macOS amd64 and arm64 builds passed without CGO. Native execution was limited to Linux amd64.

## Offline acceptance

Follow the [milestones](roadmap.md) and [validation commands](../AGENTS.md). Drive updates with typed events, fixed clocks and channel barriers. Compare synthetic golden views at 120x40, 100x30, 80x24, 60x20, 40x16 and 32x12. Check focus, themes, plain output, Unicode, hostile control sequences, resizing and terminal restoration.

Use temporary stores, local HTTP fixtures, the real engine and scripted providers. Exercise double submission, pending approval, retry cancellation, late catalog replies, provider switches and shutdown. Assert zero transfers on denial, no leaked secrets and no stranded readers. Replay both five-criterion scenarios, including follow-up and partial evidence. Verify CLI output, exit codes and zero model calls for academic commands. Live checks require separate explicit approval for every run.

### Phase 5I validation

See [terminal acceptance](terminal-acceptance.md) for reproducible checks and platform limits. The composer uses the existing uniseg module directly to step over graphemes. Input sanitation still rejects format controls. Secret entry remains separate.

### Phase 5I.9 continuous integration

[Native acceptance](terminal-acceptance.md) uses separate host checks for Linux and macOS on amd64 and arm64. A cancellation that overlaps automatic cleanup now reports a closed session. The resource test checks both worker completion and release of visible session state.

### Partial coursework

Both terminal modes use the same coverage snapshot. Counts, filters and the next known deadline describe loaded courses only. A failed course keeps its name and a reason instead of zero counts. Refresh replaces the snapshot. A missing linked assignment stays associated and cannot silently select another task. Academic expiration clears the session. A restricted task stops its review without disconnecting other courses.

Offline panel tests exercise both renderers with independent synthetic data. Detail navigation reuses the current academic service. Explicit refresh constructs a new service and clock snapshot.

### Academic onboarding

Standard builds offer individual Aula Virtual Espol login (using a personal Canvas token), demo coursework or skip. Both inline and plain modes support hidden entry, cancelable verification, same-account replacement and confirmed local logout. Plain suspends line input during verification and restores terminal settings before resuming the menu.

On launch, check a saved campus preference and credential once. Return to welcome if setup is incomplete. Otherwise show home with the observed status and keep a configured conversation editor focused. An unreachable service leaves the credential unverified. Expiration requires manual reconnection. Neither condition switches to demo.

### Connected academic home

Entering home after verified login or restoration loads courses and assignments. Open a task for instructions and available rubric details. Press R in panel navigation, choose the refresh action or enter `/refresh` in chat or plain mode. Escape cancels a pending read. Date changes and passing deadlines recalculate on interaction without background requests. The last query timestamp stays visible when refresh fails. A restricted or expired session cannot reuse the previous overview as an offline fallback.

With a configured model the editor keeps focus. A linked assignment can appear on the dashboard while the conversation remains general. Students can explicitly select an activity from the task detail or `/context` in both demo and individual ESPOL sessions. Activity-only sessions remain conversational, while formal `/review` assessments require authorized workspace files. Plain mode requires the displayed phrase for the single conversation decision.

Inline and plain controllers check the observed credential revision at interaction boundaries and before restoring a suspended campus panel. Checks are local and do not refresh coursework. There is no idle polling. Existing output can remain visible until the next interaction and in terminal scrollback. If verification fails, reconnect from Connections. The AI configuration and workspace links survive disconnection.


### Home keyboard hints

With a configured chat, Tab switches between the editor and the home menu. Both reserve room for the menu before showing the large wordmark. The menu keeps the conversation context visible alongside available coursework and identifies linked folders separately. Switching focus does not grant access.

Inline shortcuts pair bold keys with secondary text when the terminal palette is known. The selection marker remains visible without color. Narrow footers show compact keys when descriptions do not fit. Linear mode retains plain text.

### Conversation editor and transcript

Home, follow-ups and manual instructions share one focused editor. At 40 columns and 12 rows or larger, a cyan frame encloses one to six content rows. Smaller usable terminals keep the prompt and cursor without a frame. The editor follows the insertion point when a draft overflows. Processing, decisions, report navigation and menus replace the editor while typing is unavailable.

Store sanitized text and roles separately in the display history. Render student messages with an inset and a full-width contrasting background on known 256-color or true-color themes. Keep assistant replies on the native background with a cyan speaker label. Group adjacent tool events without discarding them. Apply the same assistant label to filtered streaming text and final replies. Only the inline renderer adds styles. Linear mode retains plain labels and spacing.

Long inline replies open at the latest question. PgUp and PgDn browse the in-memory history without sending another request. The percentage shows scroll position when space permits. Manual paging stays anchored as text arrives. The next question resumes automatic positioning. Existing history limits and academic assessment resets still apply.

### Context and input fields

In the inline home, main menu and conversation, reserve one or two rows above the shortcut hints for the model and conversation scope. Keep these rows outside the transcript scroll region. The editor precedes the status. Narrow layouts drop provider and model before shortening the activity name. Use the opened session's approval for file access, never the selected folder or requested scope. Consent replaces the status with the full decision. Use `/status` for details.

Hide the suggestion while drafting. Academic lists show relevant navigation, refresh and filter keys without a model footer. Model search accepts typing directly and shows the end of long filters. Credential fields render only a fixed mask after input. Linear mode keeps its existing prompts and `/buscar`.

### Managing connections

After onboarding, the inline connections menu separates verified campus access from credential storage. Pending academic source changes use an explicit save action. The catalog marks the configured provider and model with a check and the word “Actual”. The arrow follows keyboard focus independently. Filtering is local. With no matches, Enter does nothing, Backspace edits the query and Esc leaves the catalog. A model change confirms the selected identifier without repeating key storage details. The linear interface retains its numbered choices.

### Academic list navigation

Weekly headings count loaded activities and do not take keyboard focus. Deadlines move below titles on small terminals. Today and overdue labels use the existing academic clock. Press F to change activity filters.

Weekly panels show pending work due today and later this week first. Other weekly items follow. Recent overdue work starts on the previous Monday. Older overdue activities remain available after undated items. These groups do not change CLI or JSON results. Course names retain their original case and period.

In an inline rubric, use Up and Down for individual lines, PgUp and PgDn for pages, Home and End for the endpoints, and Esc to return. The percentage indicates scroll position. Existing numbered criterion headings retain their original numbers. Empty activity lists accept F, Esc and R without a selectable placeholder.

Level names use bold cyan or a text label on monochrome terminals. Wrapped descriptions keep their indentation and use at most 90 text columns. Two blank lines separate criteria and one separates levels.

Tab switches between course and status filters. Check marks indicate applied filters independently of focus. Reset clears both selections. Course counts omit zero secondary totals.

Course and activity lists use descending due dates with undated items last. Equal deadlines retain their source order. In a course, F filters by status and resetting keeps the course open. In the combined list, a selected course appears once in the header. Wide lists reserve room for dates and the detail view keeps the full title. Weekly groups retain their own order.

Activity details separate status and deadlines from instructions. Rubric scores align when space permits. Use PgUp and PgDn for long text and Esc to return to the previous selection.

### Reviewing work with Poli

Review consent groups activity, file scope and provider details. Cancel remains the default.

Review progress groups repeated operations while preserving partial results, errors and retries.

The interactive report lists statuses and counts with local navigation to each criterion.

Criterion details separate sources, evaluation, citations and next steps. Escape returns to the selection.

Interactive assessments show a compact summary. Use `/report` for details and `/review` to reassess.

### Conversational Markdown

Only model replies in the inline transcript use Markdown. Prose wraps at up to 90 columns. Fenced code and tables use the available width. Wide tables repeat column names vertically. Go, Python, JavaScript and SQL fences use syntax colors when available. The renderer removes hyperlink controls and leaves URLs visible. It does not enable graphics or remote image loading. Linear output keeps the sanitized source.

The UI batches adjacent deltas for up to 50 ms. It formats completed blocks and shows the unfinished tail literally until the validated final reply arrives. The conversation caches formatted replies by source, width and theme, including the color profile. History and paging use the same display text. Large inputs (over 64 KiB or 2,000 newlines), complex nesting, display math and some ambiguous markup use sanitized text to preserve content.

Dependency review for increment 4.1 (Linux amd64, December 2026). Glamour v2.1.0 (MIT, published December 1) supplies the Markdown parser and terminal layout. Chroma v2.14.0 (MIT, already required by Glamour) formats selected code fences directly so padding cannot change indentation. The module file adds 12 requirements and upgrades x/sync from v0.22.0 to v0.25.0. Module verification and govulncheck passed. Recheck these dependencies during release preparation.

The local development binary grew from 14,828,094 bytes at 0190e28 to 26,479,805 bytes. BenchmarkReplyHistory measured 100 short synthetic messages at 1.62 ms and 67 KB for literal rendering, 22.73 ms and 6.35 MB for cold formatting, and 1.16 ms and 40 KB for cached formatting per operation. These figures measure transcript construction only. They exclude terminal painting and provider latency.

### Reading long content

When inline text overflows, the percentage measures the current offset from the first to the last visible page. Page Up and Page Down move one page with one line of overlap. Ctrl+Home and Ctrl+End jump to either end. Home and End also work in documents, rubrics and reports. In chat they retain their editor behavior.

Up and Down move one line in documents, rubrics, finding details and scrolling conversations with an empty editor, including during generation. In mixed views such as assignment details, permission prompts and the report index, arrows select actions or criteria. Paging and the wheel move the text independently. The provider catalog retains its own pagination.

Inline views request mouse tracking only for overflowing text. A vertical wheel event moves three lines. Clicks do not activate controls. Terminal emulators and multiplexers may intercept these events or require Shift for native selection. Keyboard paging remains available. Linear mode does not request mouse tracking.

### Conversation continuity

The inline editor keeps unsent text and its cursor in process memory, keyed by academic identity, mode, course and assignment. The process has one working directory. Returning to a task restores its draft. Sending clears the editor and `/new` discards the current draft. Disconnecting the account discards saved drafts. Draft storage contains no grants, history or evidence.

Canceling review consent from a task restores the detail and its navigation stack when available. Canceling from chat retains the selected scope. Both paths close the pending external session. A subsequent request needs fresh permission.

From idle general chat, `/review` and `/review <question>` use the current Home link and open evaluation consent directly. Check the task, folder and permitted paths. Cancel is the default. Activity-only consent allows questions but cannot evaluate files. A link never grants permission. A running general chat requires explicit selection before switching. Multiple unresolved choices are limited to available links. If none are available, refresh or choose another target. Explicit local and academic conversations keep their own scope.

Use `/context` for other tasks or independent local work. Linked tasks appear first among academic results without duplicates. Independent folder mode requires your own requirements for an assessment.

Type in `/context` or the general `/review` selector to filter loaded tasks by title or course, ignoring case and accents. Arrow keys move selection, the wheel moves three entries, and Home, End and paging navigate the list. Enter selects and Esc cancels. Plain mode retains numbered choices.

Esc opens the main menu from an idle editor. Esc or Tab returns to the editor when available. Ctrl+C exits at idle. Press F in the activity or course list to open filters. Press 0 inside filters to reset applied choices while keeping the current course in a course-specific view.
