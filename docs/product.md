<!-- impeccable:product-schema 1 -->
# Product

PoliHarness connects Aula Virtual Espol, local course materials and a student’s chosen AI provider in a Spanish-language terminal. See the [illustrated walkthrough](getting-started.md). Students should be able to return to an assignment without repeatedly uploading documents, sharing screenshots or explaining the course from scratch.

The first audience is students in computing and other technology programs. Every course in their degree is in scope. Poli is the assistant and `poli` is the executable.

## Platform choice

Interactive token setup in the panel, plain mode and `poli auth login` shows the [ESPOL settings link](https://aulavirtual.espol.edu.ec/profile/settings) and attempts to open it on Linux and macOS. Students create the token themselves. Leaving both expiration fields empty creates a token without expiry. The link remains available if the browser cannot start.

Students choose an academic connection independently of their AI provider. Gemini, OpenRouter and DeepSeek are [registered AI providers](research/ai-providers.md). The first release targets one student connection to **Aula Virtual Espol** (Canvas at ESPOL). There is no institution picker or custom server setting. Individual builds support ESPOL and synthetic coursework. Individual AI review requires permission to share the selected task and explicit conversation approval.

Show only available integrations during onboarding. Explain missing capabilities and let students skip either connection. Follow the [brand guide](brand.md) for the welcome screen.

## Academic assistance

Poli is a flexible tutor. Prioritize understanding, explain choices and provide complete worked solutions when requested. Support course tasks, independent projects with optional student instructions and general study questions. Sessions are read-only. Students can review coursework inside the terminal (`poli`), in `poli --plain` or through `poli review`, using an individual Aula Virtual Espol connection. Students select one task explicitly. One conversation decision covers external processing and, only when selected, local reads and disclosure of file excerpts. Activity-only sessions remain conversational for explaining instructions and rubrics, while formal `/review` assessments require authorized workspace files and allow inspecting individual criteria locally and reassessing changes within scope.

## Academic home

Connect Aula Virtual Espol to browse courses, deadlines and rubrics in either terminal mode independently of provider setup. The next delivery includes future weeks. Pending totals include overdue work, future openings and required resubmissions until the effective closing instant. Closed work remains visible in task lists and applicable calendar groups. Neither an old deadline nor a missing flag establishes closure. Unknown submission states do not establish completion.

## Across courses

| Course | Question | Useful action |
| --- | --- | --- |
| Research methods | What is missing from my proposal? | Compare the methods section with the rubric and cite gaps. |
| Sustainability science | Which conclusions lack support? | Match claims in a report to observations in field notes. |
| Requirements engineering | Can we verify each requirement? | Identify ambiguous wording and suggest acceptance criteria. |
| Software engineering | What is left before the milestone? | Compare the design document, test evidence and course checklist. |

Reuse assignment links and ask once per external review session before sharing in-scope material, including changes and personal information. Start with readable text and Markdown. Defer PDFs, slides and photos. Identify unreadable material explicitly. Support subscriptions only through authorized integrations.

## Semester projects

Use [workspace links](workspace.md) to track several assignments in one project, including milestones from different courses. Link the same assignment from separate application and documentation repositories when needed. Future review starts from the nearest linked workspace and lets the student explicitly select additional roots.

## Conversational experience

Conversation is the primary way to ask Poli for help. Follow the [review protocol](review.md) to resolve ambiguous tasks, request access and answer follow-up questions. Direct commands remain available independently of AI. On a terminal, `poli` opens onboarding or the contextual home. A configured AI account focuses the editor. A linked task initially excludes local files. The separate `poli demo` command runs a scripted example.

## Provider setup from the binary

Students should be able to install and use the binary without Go, environment files or manual configuration. Phase 4C.3 provides `poli ai login`, `poli ai logout`, `poli ai status`, `poli ai models` and `poli ai models select`. Hide key entry, validate the connection and offer compatible models from the provider catalog. The CLI and [interactive onboarding](interactive-terminal.md) use the selected integration’s catalog without a hardcoded default. A catalog listing guarantees neither quota nor availability.

Allow skipping AI and choosing session-only access or protected storage. Phase 5E reuses these services for interactive onboarding in inline and plain modes.

## First session

On a capable terminal, `poli` uses the alternate screen from policy acceptance through the interactive session. Home, menu and chat display the launch path relative to `~` (only the folder name outside home) when space permits. This label grants no file access. The editor stays at the bottom while history scrolls above it. Exiting returns to the shell. Use `poli --plain` for linear output. During saved-account restoration and the first academic fetch, Home shows progress inside the weekly card. The editor remains visible for configured chat and accepts input once loading finishes.


Both terminal modes (`poli` and `poli --plain`) provide a welcome menu, independent connection setup, a local command guide and the contextual academic home described below. The stable installer supports first installations, repeats and upgrades from RC1. See the [distribution runbook](distribution.md).

Install a prebuilt binary with one command. Open Poli, configure or skip connections, confirm the working folder and review permissions. All connections are optional and can be changed later. Keep folder associations outside the student's repository. Ask the student to choose when several assignments match.

| Available access | Intended experience |
| --- | --- |
| Neither connection | Synthetic coursework, sample review and help |
| Model only | Local assistance within an approved folder |
| Coursework only | Courses, tasks and weekly deadlines without AI |
| Both | Review a selected assignment against local work |

The interactive home screen should show upcoming work, folder, connection state and data freshness. Hide grades by default. Use blue and cyan accents, text labels for status, keyboard navigation, light and dark themes, compact layouts and plain output with `NO_COLOR` support. Application text is Spanish. Keep machine-readable fields in English.

## Acceptance scenario — Research proposal

Use a synthetic research methods assignment asking how commuting affects attendance. The complete submission is a Markdown draft. Review it without a source tree, build tools or test runner.

| Criterion | Expected status | Evidence and next step |
| --- | --- | --- |
| State a research question | `satisfied` | `proposal.md:1–3` asks how commute duration relates to attendance. |
| Describe sample and recruitment | `partial` | `proposal.md:4–8` describes 30 students. Explain how they will be recruited. |
| Include a timeline in the draft | `missing` | The entire draft, lines 1–12, contains no schedule. Add dates for collection and analysis. |
| Verify the cited statistic | `unverified` | Lines 9–12 cite a survey. Check the figure against the unavailable original. |
| Follow the department template | `unknown` | The required template is unspecified. Ask which version applies. |

## Acceptance scenario — Inventory manager

Use a synthetic programming course and assignment `inventory-01`. The student must reject negative quantities, save and reload inventory, document installation in the README and pass automated tests. A fifth criterion refers to an unavailable appendix.

The complete sample folder contains three files. The numbered descriptions below specify the fixture for the [review milestone](roadmap.md). Line numbers are relative to each file.

| File | Contents |
| --- | --- |
| `inventory.go` | Lines 1–9 declare the inventory. Lines 10–14 reject negative quantities. Lines 15–22 save records. Line 23 starts each session with an empty inventory. |
| `inventory_test.go` | Lines 1–12 define a negative quantity test. No execution result is available. |
| `README.md` | Lines 1–2 contain only the title and project description. |

| Rubric criterion | Expected status | Evidence and next step |
| --- | --- | --- |
| R1 Reject negative quantities | `satisfied` | `inventory.go:10–14` rejects the specified input. Limit the claim to this case. |
| R2 Save and restore | `partial` | `inventory.go:15–23` saves but starts empty. Load saved records on startup. |
| R3 README installation steps | `missing` | The complete `README.md:1–2` lacks instructions. Add prerequisites and a run command. |
| R4 Passing tests | `unverified` | `inventory_test.go:1–12` establishes presence only. Obtain a test result. |
| R5 Appendix compliance | `unknown` | The assignment omits the appendix. Request it before evaluating compliance. |

A finding needs a criterion, status, explanation, available evidence and next step. Use `missing` only when the inspected scope establishes an omission. A truncated or inaccessible file cannot establish absence. If the rubric is unavailable, label requirements inferred from the assignment separately. Show an unofficial point estimate only for a full assessment with a complete graded rubric and supported levels for every criterion. Keep the original scale. A missing estimate is distinct from zero.

## MVP boundaries and evaluation

Start with synthetic coursework, read-only local inspection and a deterministic provider. Defer editing, shell execution, submissions, background sync, hosted sessions, plugins and additional learning platforms.

Measure time to first useful review, unsupported conclusions, valid citations, deadline accuracy and installation success. Record cost only when pricing and usage are known. Collect feedback with consent and exclude private content.

### Academic CLI availability

Standard builds support local availability reporting through `poli auth`. For individual use, `poli auth login` checks one account, offers a one-command check or consent to plaintext storage, and selects Aula Virtual Espol after saving. `poli auth logout` confirms local deletion. Individual acceptance with real Aula Virtual Espol credentials and live conversational review was verified in Phase 6H.

During onboarding, successful login returns to connections. Students decide when to leave setup. Launch verifies a stored token only when Aula Virtual Espol is selected. Verification can be canceled. Demo previews preserve an existing campus preference. Entering home with verified access loads coursework once. Students can browse without AI, explicitly refresh or cancel. A recoverable outage retains the last usable snapshot in memory with a warning and its original timestamp.

## Chat command discovery

Type `/` at the start of the interactive editor to browse commands. Search by command name or Spanish terms, including unaccented text. Use arrows, page keys or the wheel to select, Enter to run, Tab to complete and Esc to dismiss without losing text. Completion adds a space for optional arguments. Use `//` for a literal leading slash. Plain mode keeps direct command entry.

Use /link, /links and /unlink to manage [folder associations](workspace.md#interactive-links) without IDs or a configured model.

## Platform

web

## Operating Context

The public website supports the terminal application.

Static Astro site with Spanish at / and English at /en/.

### Website users

Students exploring PoliHarness on desktop or mobile, including first-time terminal users.

### Website purpose

Help students install PoliHarness on Linux or macOS. Offer the offline demo as a secondary first step after installation.

## Brand Commitments

Use clear language and a restrained professional presentation. Avoid decorative emoji and generic marketing copy.

## Evidence on Hand

Use the approved terminal captures in `docs/screenshots/`. Distinguish real coursework from the fictional draft used in the review.

## Product Principles

- Keep installation easy to find and the command easy to copy.
- Explain what students can try without accounts.
- Keep the guide available when students open external resources in new tabs.
