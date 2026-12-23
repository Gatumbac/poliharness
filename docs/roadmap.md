# Roadmap

Each checklist item is a deliverable. Advance after the corresponding acceptance check passes. P0 covers the academic MVP, P1 prepares real use and P2 evaluates the beta.

## Foundation

### Phase 0 · P0 · Documentation

Requires only the product decisions. Risk of confusing planned features with shipped behavior.

- [x] Publish the product scenario, architecture, security model, research and contribution rules.

Check the documentation inventory, links, English text and consistency of the [example review](product.md) with the design.

### Phase 1 · P0 · Go foundation and agent engine

Requires Phase 0. Keep the engine independent of application packages.

- [x] Initialize the module and support `poli --help` and `poli version`.
- [x] Build a bounded agent loop with sessions, tools, permissions and a scripted provider.

Run `poli demo` for two scripted research questions. Verify builds, vet, race tests and import boundaries. Test multi-call turns, reset, denied actions, cancellation and turn exhaustion without network access.

## Academic MVP

### Phase 2 · P0 · Simulated coursework

Research input: [documented Canvas reads](research/canvas-api.md) and [synthetic test matrix](research/canvas-data-model.md). Keep the service contracts independent of Canvas.

Requires Phase 1. Incorrect deadline normalization can hide overdue work.

- [x] Implement synthetic courses, assignments and rubrics.
- [x] Test academic reader contracts against the demo and a second fake without rubric support. Verify assignment-only fallback without changing CLI or tool code.
- [x] Expose `courses`, `tasks` and `week` through shared services, including course filtering and task details with optional rubrics.

Compare human and JSON output with a fixed clock. Cover nested, missing and overdue dates across time zones. Assert zero model calls.

### Phase 3 · P0 · Secure workspace

Direct links use Phase 2 academic readers. See [workspace design](workspace.md). Guard against directory escapes and accidental disclosure.

- [x] Persist many-to-many links with per-assignment scopes and nearest-root resolution.
- [x] Add `link`, `unlink` and `status` with JSON support.
- [x] Implement restricted reads, bounded evidence search and local authorization.
- [x] Test snapshot consent with a simulated sender.

Run the [security scenarios](security.md) in temporary folders. Verify no project files change and cancellation prevents transmission.

### Phase 4 · P0 · Evidence-based review

Requires Phases 2 and 3. Select the task and confirm inherited or unscoped roots before reading. Include other repositories only by explicit selection. A plausible citation can still support a wrong conclusion.

#### 4A. Conversation and review design

- [x] Document the [review protocol](review.md), responsibility boundaries, evidence rules and follow-up behavior. Cover the research draft with and without a rubric.

#### 4B. Native tools

- [x] Register selected assignment and authorized workspace tools with the agent.
- [x] Test scope enforcement, cancellation, bounded JSON and evidence capture across compaction with a local scripted provider.

#### 4C. First model provider

- [x] 4C.1. Implement the reusable Chat Completions adapter and explicit development configuration. Verify protocol handling, retries and synthetic tool calls on loopback.
- [x] 4C.2. Verify Gemini with synthetic prompts and tools after checking privacy, cost and quota. Require explicit opt-in for live tests.
- [x] 4C.3. Add CLI authentication, protected credential storage and user model selection without requiring an environment file.
- [x] 4C.4. Require session consent and check every generation attempt. Verify autonomous follow-ups with synthetic loopback tests.

#### 4D. Review and follow-up

- [x] 4D.1. Resolve academic, local and general contexts, embed tutor instructions and compose isolated sessions with explicit capabilities.
- [x] 4D.2. Produce structured findings with validated references, next steps and optional deterministic estimates for scored rubrics.
- [x] 4D.3. Implement `poli review`, targeted questions, temporary model selection, activity display and follow-up with refreshed evidence.
- [x] 4D.4. Validate the complete experience and stabilize review behavior.
- [x] 4D.4A. Exercise both five-criterion reports through the CLI with synthetic files, follow-up, rejected evidence and graded and assignment-only variants.
- [x] 4D.4B. Prepare isolated, [opt-in provider review checks](provider-testing.md#optional-live-review-checks).
- [x] Validate proposal with DeepSeek in a separately authorized run (deepseek-flash, 0cee979, six requests including follow-up).
- [x] Validate inventory with DeepSeek in a separately authorized run (deepseek-flash, 0cee979, three requests).
- [x] 4D.4C. Stabilize offline reassessment scope, file diagnostics and partial evidence checks.
- [x] Review live results, address any remaining regressions and close 4D.4.

Run both the research proposal and inventory scenarios offline. Confirm that reviewing a standalone draft requires no programming tools and that unreadable materials are flagged. Compare all five statuses and manually check reasoning. Reject invented ranges and handle absent rubrics and malicious content.

The first proposal run at e2c129d rejected R4. After clarifying citation instructions and refining diagnostics, both scenarios passed all five statuses, citation coverage and score suppression at 0cee979. Manual comparison of the offline scripts with the fixtures confirmed that a survey attribution cannot verify a statistic and a test definition cannot prove a passing run. Live output was checked structurally only. These runs do not establish teaching quality or repeatability.

## Student beta

### Phase 5 · P1 · Interactive terminal (complete)

Requires Phase 4. Follow the [interactive terminal design](interactive-terminal.md). The registry is available to the CLI. The welcome menu and offline demo are available. Interactive account setup is available. Phase 5F provides the interactive academic home with demo coursework.

- [x] 5A. Document the library comparison, architecture, visual direction, onboarding and offline acceptance plan.
- [x] 5B.1. Register provider descriptors. Verify a fourth fake integration without presentation changes and preserve existing preferences.
- [x] 5B.2. Share review coordination while preserving CLI results, permissions and exit codes.
- [x] 5B.3. Cancel pending login without retaining a candidate key or losing the previous account.
- [x] 5C.1. Review the resolved dependency graph, licenses, maintenance, vulnerabilities, performance and portable builds before adoption.
- [x] 5C.2. Dispatch bare terminal invocations safely. Preserve commands, JSON, redirection and terminal restoration.
- [x] 5C.3. Verify the wordmark, keyboard focus, themes, compact layout and color-free output.
- [x] 5D. Implement welcome and scripted demo. Reach a useful example with both connections skipped and no configuration files to edit.
- [x] 5E. Verify independent onboarding, hidden input, dynamic catalogs, persistence, logout and recovery with fake providers.
- [x] 5F. Match home, courses, tasks and week to direct commands with a fixed clock and zero model calls. Resolve ambiguous workspace links explicitly.
- [x] 5G. Exercise general, local and academic conversations, consent, activity, retries, cancellation and stale results.
- [x] 5H. Pass both five-criterion reports offline through the TUI with validated evidence, follow-up and reassessment.
- [x] 5I. Verify linear output, narrow terminals, accessibility, privacy, shutdown and CLI regression on Linux and macOS. Evaluate optional OS keyring storage independently behind the credential interface.
  - [x] 5I.9. [CI and native terminal acceptance](terminal-acceptance.md) passed on Linux and macOS, amd64 and arm64. Keyring implementation deferred.

### Phase 6 · P1 · Independent integrations

Both tracks depend on Phase 4 and can proceed independently. 6A through 6E are complete offline. Next is planning for 6F, academic connection experience. Later increments describe proposed work requiring separate approval. Keep live checks out of CI and obtain independent authorization for each run.

#### 6A · Provider compatibility

- [x] Verify a second provider through Gemini basic checks and DeepSeek academic acceptance in Phase 4. A fourth provider is unnecessary for this milestone.
- [x] 6A.1. Publish the [provider evidence matrix](research/ai-providers.md), billing boundaries and academic milestones. OpenRouter live generation and all live 5G and 5H checks remain pending.
- [x] 6A.2. Extend local round-trip tests for opaque reasoning fields, routed metadata, multiple calls and malformed responses. Preserve raw calls through follow-up and reject invalid responses safely.
- [x] 6A.3. [Keep personal API keys](research/ai-providers.md#provider-decision-6a3) for Gemini, OpenRouter and DeepSeek. Defer AI OAuth, consumer subscription integrations and additional providers. Canvas authorization remains independent.

#### Academic integration milestones

Aula Virtual Espol (Canvas) is the only planned campus integration for the first release. Keep one academic connection active independently of AI. Use synthetic fixtures through 6G. Each step from 6C through 6H builds on the preceding academic step.

- [x] **6B · Academic integration foundations.** Resolve platform, institution and account independently of demo data. Share reader contracts across sources. Preserve valid courses on partial failures and distinguish incomplete results from empty lists.
  - [x] 6B.1. Resolve a single academic identity, cancel stale operations, isolate workspace links and verify source labels with synthetic readers. Demo remains the only available source.
  - [x] 6B.2. Retain valid courses, report incomplete totals and distinguish empty, forbidden, expired and unavailable results.
  - [x] 6B.3. Exercise shared academic reader contracts across synthetic sources.
    - [x] 6B.3.1. Verify reader inventories, ownership and detail identity against demo and independent synthetic data.
    - [x] 6B.3.2. Check service ordering, calendar boundaries, rubric fallback and wrapped errors.
    - [x] 6B.3.3. Reject mismatched coursework and canceled details.
    - [x] 6B.3.4. Check independent source compatibility in commands and both terminal presentations.
- [x] **6C · Canvas transport.** Test read-only requests against local HTTP fixtures. Enforce authorized origins, pagination limits, timeouts and cancellation. Verify 401, 403, 404, 429, 503, bounded retries, expiration, revocation and logout without disclosing credentials.
  - [x] 6C.1. Restrict authenticated GET and bound JSON.
  - [x] 6C.2. Invalidate expired sessions and cancel pending reads.
  - [x] 6C.3. Bound pagination to the original collection.
  - [x] 6C.4. Limit transient retries across pages.
  - [x] 6C.5. Verify isolation and offline transport acceptance.
- [x] **6D · Canvas coursework.** Run the same reader contracts against `internal/lms/canvas`. Verify courses, activities, safe HTML, effective deadlines, nested TODO `assignment.due_at` and deterministic week boundaries across time zones.
  - [x] 6D.1. Read active courses with exact identifiers.
  - [x] 6D.2. Read assignments and validate detail identity.
  - [x] 6D.3. Normalize untrusted HTML descriptions.
  - [x] 6D.4. Resolve effective dates and bounded TODO fallback.
  - [x] 6D.5. Verify reader contracts and offline consumer compatibility.
- [x] **6E · Submissions and rubrics.** Distinguish unknown, late and resubmitted work. Preserve fractional ratings, advisory rubrics and restricted or missing requirements.
  - [x] 6E.1. Normalize embedded submissions and verify ownership.
  - [x] 6E.2. Check weekly counters and account isolation.
  - [x] 6E.3. Support combined details and nullable points.
  - [x] 6E.4. Read embedded criteria and discard hidden points.
  - [x] 6E.5. Keep restricted scales qualitative.
  - [x] 6E.6. Verify offline submission and rubric acceptance.
- [x] **6F · Academic connection experience.** Verify independent setup without environment files, accurate source labels, CLI and JSON compatibility, inline and plain refresh, cancellation and stale response rejection. Keep demo offline.
  - [x] 6F.1. Move provider commands to `poli ai` and reserve `poli auth` for academic access.
  - [x] 6F.2. Preserve active academic sessions until a same-account replacement succeeds.
  - [x] 6F.3. Bind the current user ID to an unpublished Canvas client using offline TLS fixtures.
  - [x] 6F.4. Add internal memory and private file storage for one academic credential with revision checks. Public login and restoration remain pending.
  - [x] 6F.5. Restore verified academic sessions, guard reads by generation and revision, and distinguish local logout from process exit. Tested offline only.
  - [x] 6F.6. Simulate credential age, interrupted replacement, concurrent sessions and ambiguous revocation outcomes offline. No production renewal or remote mutations.
  - [x] 6F.7. Integrate academic CLI authentication and source selection with synthetic PTY acceptance. The original demo-only boundary was superseded by 6H.8.
  - [x] 6F.8. Manage synthetic academic sessions in inline and plain onboarding. Preserve the public availability boundary.
  - [x] 6F.9. Connect home, browsing, manual refresh and freshness indicators in offline fixtures.
  - [x] 6F.10. Verify privacy and account isolation across academic surfaces.
  - [x] 6F.11. Complete offline acceptance across all supported targets.
- [x] **6G · Contextual review and privacy.** Both scenarios use synthetic coursework and AI. Select one activity explicitly, approve optional folder reads separately and validate every external attempt under one revocable grant. See [offline acceptance](terminal-acceptance.md) ACC-31 through ACC-37. Public campus access remains unavailable.
- [x] **6H · Individual acceptance.** After offline acceptance, compare separately authorized personal reads with visible coursework, deadlines, submissions and rubrics. Check disconnection. Record discrepancies without retaining student content or transmitting it to AI.
  - [x] 6H.1. Isolate the developer-only personal build from the public command.
  - [x] 6H.2. Restrict reads to approved operations with temporary credentials and no automatic retries.
  - [x] 6H.3. Guide one student through account verification, active courses, one course and selected task details.
  - [x] 6H.4. Validate permissions, cancellation, terminal privacy and release boundaries offline.
  - [x] 6H.5. Authorized personal batch and independent [visual comparison](research/canvas-authentication.md#individual-comparison) (`H01–H10`) completed with zero discrepancies.
  - [x] 6H.6. Reproduced closed pending work offline and verified corrected projections. See [aggregate evidence](research/canvas-authentication.md#individual-batch-evidence). Graded rows without a submission timestamp now have a distinct display label.
  - [x] 6H.7. Retire the standalone personal executable. Keep campus diagnostics in internal tests.
  - [x] 6H.8. Individual ESPOL integration in the normal executable.
    - [x] Wire the read-only adapter, session login and optional confirmed plaintext persistence.
    - [x] Enable academic views and CLI queries while blocking real campus activity review in the interface and coordinator.
    - [x] Validate offline terminal, lifecycle and provider isolation scenarios.
    - [x] Verify the instrumented plain terminal with a temporary individual session and local logout (14 successful GETs), and verify persisted token reads across `courses`, `tasks`, `week` and `review`.
    - [x] Complete the independent visual comparison from 6H.5.
  - [x] 6H.9. Individual review and external processing.
    - [x] 6H.9.2. Route bounded academic pages through synthetic review and validate delivered requirements.
    - [x] 6H.9.3. Document provider conditions and assign sharing decisions to the individual user.
      - [x] 6H.9.3.1. Document [terms of use](terms-of-use.md) and [privacy policy](privacy.md) for individual use. The owner confirmed legal approval of both version 1.0 documents on 2026-12-23.
      - [x] 6H.9.3.2. Require explicit local acceptance of versioned terms and privacy documents and provide offline access in both terminal modes.
      - [x] 6H.9.3.3. Validate acceptance persistence, renewal, command restrictions and terminal behavior offline.
      - [x] 6H.9.3.4. Unify workspace read and external processing authorization into one conversation decision.
      - [x] 6H.9.3.5. Validate unified authorization and document individual processing boundaries.
      - [x] 6H.9.3.6. Review [individual external processing eligibility](research/external-processing.md). External rights are assessed by the user for each activity and destination.

    Individual users must check sharing rights, course rules and provider practices. Conversation approval cannot grant rights over third-party content.

  - [x] 6H.9.4. Support individual AI review of authorized ESPOL tasks. Reuse bounded academic context and optional file access. Verified offline with synthetic clients and live in 6H.10.1.
  - [x] 6H.10.1. Separate conversational explanation from formal assessment in activity-only academic sessions, require workspace files for formal `/review` while keeping sessions open, and accept omitted `offset` defaults and duplicate page reads in `get_assignment`. Verified offline with synthetic fixtures and in a live ESPOL to DeepSeek Flash session.
- [ ] **6I · Institutional authorization (not planned).** There is currently no contact with GTSI. Institutional OAuth is outside the first stable release and does not block it. Keep the read-only, individual Aula Virtual Espol connection from 6H in the first official release. The student chooses session-only access or confirmed local storage. This product decision does not establish institutional authorization. Any future multiuser OAuth release remains gated on [institutional approval](research/canvas-authentication.md), an authorized desktop flow, minimum scopes, tested credential lifecycle and account isolation.

Later candidates include published grades, instructor feedback, announcements, modules, document downloads, PDF extraction, multimodal processing, persistent caching and other LMS integrations. None is scheduled here.

### Pre-release polish backlog (post-6H review)

Captured after completing 6H before the owner's hands-on session and Phase 7 distribution:

- [x] Canvas performance and resilience: switched `cmd/poli` to `canvas.Authenticate` (keep-alive with `MaxIdleConnsPerHost: 4`, bounded transient retries on 429/503, `per_page=100`, and 4-worker bounded per-course concurrency via `academic.ConcurrentReader`). Live read-only checks dropped 10-course / 221-task loads from ~15–26s to ~3.25–3.57s (`courses` 0.44s).
- [x] Conversation UX: added SSE streaming in `internal/provider/chatcompletions` (wired through `agent.StreamingProvider`, `tools.recorder`, `interaction.Hooks.OnText`, CLI, and TUI for conversational turns while keeping `/review` JSON assessments non-streaming), added `/files` in CLI activity-only review to upgrade to folder-backed assessment via fresh consent without restarting, and updated 401 expiry messages with direct token-renewal URL (`https://aulavirtual.espol.edu.ec/profile/settings`).
- [x] Documentation sync: updated stale pre-6H statements in `README.md`, `docs/product.md`, `docs/architecture.md` and `docs/interactive-terminal.md` (removed prototype/demo-only/planned-`poli` wording and reflected `6H.8`–`6H.10.1` individual ESPOL and conversational activity-only behavior).
- [x] Release hygiene: wired version/commit metadata via `-ldflags` (`main.version`, `main.commit`, `main.date`) with `runtime/debug.ReadBuildInfo` fallback, fixed `Tu semana` card word-wrapping and duplicate ESPOL home subtitle, and allowed manual `workflow_dispatch` CI runs in `.github/workflows/ci.yml`.

### Phase 6J · P1 · Pre-release stabilization

- [x] Filter conversation output across chunk boundaries and defer tool-enabled replies.
- [x] Preserve nested tool metadata and reject conflicting stream identifiers.
- [x] Retain activity-only history when folder access is declined and verify Canvas cancellation during backoff.
- [x] Integrate bounded display output with the terminal and document release gates.
- [x] Preserve missing and inaccessible rubric states in explicit section reads without granting criterion coverage (offline regression).

### Pre-distribution conversation review

Implementation through 4.6 is on main. The owner recorded [MVP acceptance](qa/mvp-acceptance.md) on 2026-12-23 and froze new features for the stable release. Both palettes passed synthetic tmux checks for stale picker text across six sizes. Physical Herdr confirmation remains open. Simulated outage recovery, cancellation and isolation passed focused checks. A linked CLI review produced a report with a live rubric and a synthetic file. Live weekly navigation, course filters, rubric return, general conversation recall and streaming cancellation were exercised. Verify the remaining manual checks in the acceptance record before stable distribution.

- [x] 4A. Review consent groups activity, file scope and provider details. Cancel remains the default.
- [x] 4B. Review progress groups repeated operations while preserving partial results, errors and retries.
- [x] 4C. The interactive report lists statuses and counts with local navigation to each criterion.
- [x] 4D. Criterion details separate sources, evaluation, citations and next steps. Escape returns to the selection.
- [x] 4E. Interactive assessments show a compact summary. Use `/report` for details and `/review` to reassess.
- [x] Keep the latest question visible when a long conversational reply arrives and preserve manual paging during streaming.
- [x] Render conversational Markdown locally with bounded caching, progressive previews and narrow table layouts. See [terminal behavior](interactive-terminal.md#conversational-markdown).
- [x] Share line, page and wheel scrolling across long text views while preserving selection and editor focus.
- [x] 4.3A. Keep unsent text and cursor positions in memory per account, mode, course and activity. Verify switching and returning, including Unicode drafts. Reset the current draft on /new and discard stored drafts on account changes.
- [x] 4.3B. Cancel review consent from a task and verify the detail, selection and scroll position return. Cancel from chat and verify the scope remains selected without an active grant.
- [x] 4.3C. Search /context and /review by title or course without accents. Verify grouping, paging, wheel movement, empty results and selection after resizing. Plain mode retains numbered choices.
- [x] 4.3D. Use Esc or Tab to return from the main menu to the available editor. Ctrl+C exits at idle. Check F for filters and 0 inside filters to reset applied choices, preserving the selected course in its own list.
- [x] Linked review navigation. Route idle general assessments through the current Home link to explicit consent. Offline regression and live linked consent, report navigation and citation bounds passed at `8259daf`. Live follow-up and reassessment detected new evidence. The changed criterion retained provider citations. The rejection fallback was ruled out offline. Judgment accuracy remains open.
- [x] 4.3E. Compare synthetic navigation screens at six sizes and test picker resizing and palette geometry.
- [x] 4.4. Use the alternate screen with a pinned editor, a centered Home prompt and the launch folder label.
- [x] 4.5. Search slash commands locally above the composer, navigate results and complete arguments.
- [x] 4.6. Manage folder associations from Home with /link, /links and /unlink. Keep folder consent session-scoped.
- [x] Guide students through personal token creation and open the fixed ESPOL settings URL on interactive token entry.
- [ ] Review permission, progress and report screens manually with the owner.

- [x] 3A. Separate weekly groups from selectable rows and align task deadlines.
- [x] 3B. Group filter choices, mark active filters and simplify course counts.
- [x] 3C. Distinguish task metadata, instructions and rubric criteria.
- [x] 3.1. Prioritize current deadlines, preserve course titles and support line and page navigation in rubrics.
- [x] 3.2. Sort activity lists by descending deadline, filter within a course and improve rubric spacing.
- [x] Highlight rubric level names and preserve indentation across wrapped descriptions.
- [ ] Review academic screens manually with the owner.

- [x] Differentiate the active editor, student turns, assistant replies and tool activity in the inline interface.
- [x] Pin conversation scope and unify inline fields, connection states and contextual navigation hints.
- [x] Distinguish model focus from the configured model and stabilize empty search results in the inline connections flow.
- [ ] Verify [context and navigation](terminal-acceptance.md#context-and-navigation-checks) manually.
- [ ] Complete the manual conversation checks in [terminal acceptance](terminal-acceptance.md#pre-distribution-conversation-checks).

Require offline race tests, PTY acceptance, cross-compilation and green full-matrix CI for the exact commit before advancing to release work.

### Phase 7 · P1 · Distribution

See the [distribution runbook](distribution.md) for keyless tag signing, the unsigned manual rehearsal and pending release gates. RC1 is public for first installations. Stable release approval remains open. Target versioned GitHub Releases for Linux and macOS on amd64 and arm64. Verify signed checksums before installation. Test user-local installation without Go, administrator privileges or a managed environment file. Keep credentials separate from executable replacement and removal. Apple Developer ID and notarization are deferred. For v0.1.0 the owner waived physical Mac testing. Keep both native CI targets and disclose unverified Gatekeeper compatibility.

Requires Phase 5 and checks for each enabled integration. A compromised installer can bypass application safeguards.

Before the first public binary release, complete the [manual terminal checks](terminal-acceptance.md#manual-release-checks) on the release candidate.

- [ ] Verify keyboard navigation, resizing and terminal restoration in Terminal.app.
- [ ] Verify plain mode with VoiceOver on macOS.
- [ ] Verify plain mode with a Linux screen reader.
- [ ] Use the [website headline](brand.md) on the installation page.
- [ ] Produce signed Linux and macOS binaries, a one-command installer and manual recovery instructions.

Verify installation without Go or elevated privileges, tamper rejection, atomic update, rollback and removal on clean machines. Review each integration for its intended audience. Exclude unapproved access from the public build without delaying the rest of the release.

#### Phase 7B readiness

- [x] Implement keyless verification, tag automation, user-local bootstrap, stable updates and offline rollback.
- [x] Add Apple Silicon signature checks and specify the stable website installer contract.
- [x] Rehearse Distribution on GitHub and verify real signing for RC1.
- [x] Stage the signed RC1 installer in the Azure workflow for first installations.
- [ ] Replace the temporary RC1 pin with automatic verified stable selection.
- [ ] Track remaining clean-machine and accessibility checks separately, including Gatekeeper on both Mac architectures.

### Phase 8 · P2 · Student beta

Requires Phase 7. Volunteer feedback may contain private coursework.

- [ ] Run consent-based sessions and prioritize reproducible failures.

Compare first-use time, installation success and finding accuracy against the [product measures](product.md). Review aggregated results without retaining student files.
