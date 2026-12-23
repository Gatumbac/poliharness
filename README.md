# PoliHarness

[![CI](https://github.com/Gatumbac/poliharness/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/Gatumbac/poliharness/actions/workflows/ci.yml)

CI targets Linux and macOS on amd64 and arm64. See [terminal acceptance](docs/terminal-acceptance.md) for verified results.

Bring your coursework, files, and AI together in one terminal.

[Binary installation and recovery](docs/distribution.md) are under validation. No public release is available yet.

[Terms of use](docs/terms-of-use.md) · [Privacy policy](docs/privacy.md) (drafts for individual testing)

Open `poli` or `poli --plain` to read and accept both documents before setup or scripted use. Reopen them from the welcome or home menu. Help, version, the standalone demo, `auth logout`, `ai logout` and `unlink` remain available without acceptance. Other valid commands exit with code 1 and a diagnostic on stderr until both versions are accepted.

**Status — individual ESPOL access, demo coursework and multi-provider review.** Build with Go 1.26 from the repository root. The demo needs no credentials. Normal source builds include read-only Aula Virtual Espol access for individual testing. Do not distribute this build. The [internal acceptance suite](docs/research/canvas-authentication.md#individual-comparison) is for separately authorized developer research only. Building downloads the Go terminal dependencies.

```sh
go build -o bin/poli ./cmd/poli
./bin/poli --help
./bin/poli version
./bin/poli demo
```

The standalone Spanish demo (`poli demo`) runs two scripted questions about a research proposal. It calls two in-memory tools and uses conversation history for the follow-up without reading local files, contacting a model or connecting to a course. Run `go test ./...` to verify the offline test suite.

## Interactive terminal

Run `poli` to open the welcome menu. Press Down and Enter to review a simulated research proposal. Press Enter again for the follow-up. Use arrows or Tab to navigate, Page Up and Page Down to scroll, and Esc to return or exit at welcome. Ctrl+C interrupts an active turn or exits at rest. Ctrl+D exits.

Choose setup to select demo coursework or skip the academic source. AI is independent. Pick a provider, wait for the hidden key prompt, enter a single API key and confirm to contact its catalog. Type to filter models locally. Use Page Up and Page Down or the page choices. Session memory is the default. Saving an unencrypted private key requires separate confirmation. A catalog result does not guarantee quota or model availability.

Completing setup or explicitly skipping it remembers your choice and opens the contextual home on later launches. Exploring the example alone writes nothing. Manage connections from home to change a model, replace a key, switch providers or disconnect. Ending a temporary overlay reveals the previously saved account. Removing a saved credential does not revoke it at the provider.

With demo coursework selected, open the next deadline, browse courses and tasks, read published rubrics or inspect the current week. Press F in the task list to filter by course and status. Press R to refresh and return home. If you skipped coursework, preview the synthetic panel without saving changes. The two-question guided example remains a separate action.

In the numbered panel use `/courses`, `/tasks`, `/week` and `/connections`. Academic queries need no AI key and make no model requests.

Use `/buscar text` in the plain model picker and `/buscar` to reset the filter. Use `poli --plain` for numbered choices and `/help`, `/back`, `/home`, `/demo`, `/exit` or `/quit`. From the first welcome menu enter 2 then 1 to try both demo turns. Free-form review remains available through `poli review`.

An unset, empty or dumb TERM selects line input. Color terminals can report their background for light or dark accents. A nonempty NO_COLOR disables colors without changing keyboard navigation. Redirecting stdin or stdout keeps the original bare welcome and help output. Explicit `--plain` requires both streams to be terminals.

## Conversation

With a provider key and model selected, type a question at home. Press Tab for the academic menu and Tab again at home to resume typing. Use Up on an empty draft to copy a suggestion. Enter submits and Alt+Enter inserts a newline. Shift+Enter also works on terminals that distinguish it. Messages are limited to 4096 bytes.

Use `/context` to choose general help, local files or an activity. At the first question or assessment, choose the activity alone, include the displayed folder scope or cancel. Only the folder option authorizes reading and sharing file excerpts. Check the actual destination and scope before authorizing. **External conversations may incur provider charges**, even with synthetic coursework. The guided example and temporary preview stay offline.

Use `/status` to inspect permission, `/new` to end the session and `/connections` or `/models` to manage the account. Esc cancels an active inline request. Already transmitted data cannot be recalled. Use `//` to send a literal leading slash. Use `/review` for a full assessment or `/review <question>` for a targeted check. You can also start a review from the activity detail. In general chat, choose a task or a local folder and supply local requirements when prompted. Task access alone cannot establish omissions in your files.

Ask follow-up questions directly. Use `/report` to browse the latest validated report or `/report 2` to inspect its second finding locally. In the inline browser, use arrows, Enter, PgUp/PgDn and Esc. After editing your files, request a fresh assessment with `/review`. These commands also work in `poli --plain`. In standalone `poli review`, use `/files [question]` to request a folder-backed assessment from an activity-only conversation. Authorizing the folder starts a fresh session without the old chat history. Cancel or choose activity only to keep the current session.

In `poli --plain`, use `/back` for the menu. Start a block with `/multiline` and finish with `/send` or discard with `/cancel`. For disclosure approval type the full Spanish option text shown, including accents. A number alone cancels. Ctrl+C interrupts the plain process.

## Individual ESPOL access

Open `/connections` in `poli` or `poli --plain`. Use your own personal Canvas token in the hidden prompt, never an institutional password. A temporary login lasts for the interactive session. For separate commands, `poli auth login` can verify once or save after explicit confirmation. The private file is unencrypted and other processes running as you can read it. Saving selects ESPOL for subsequent coursework commands. Use `poli auth logout` to remove the local credential. This does not revoke the token remotely.

The connected home loads coursework on entry. Refresh explicitly and open a task for details and rubrics. For individual AI review, select one task and authorize only material you may share with the selected provider. General chat and local files remain separate. Do not paste private coursework into a chat.

## Coursework

Use `--source demo` on courses, tasks or week to explicitly select offline examples. An explicit or preferred `canvas-espol` source fails when unavailable and never substitutes examples.

These commands use the selected source. Without a preference they use synthetic data. No model is required.

```sh
poli courses
poli tasks
poli tasks --course research
poli tasks --course research --id proposal-01
poli tasks --course programming --id inventory-01 --json
poli week --timezone UTC
```

Use the course and task IDs from the lists. Details include instructions and rubric levels when available. All three commands accept `--json`. The output identifies the demo source and contains `courses`, `tasks`, `task` or `week`. Diagnostics go to stderr. Exit codes are 0 for success, 1 for operational failures, 2 for invalid arguments and 130 for cancellation.

The demo refreshes each Monday in America/Guayaquil. Both `tasks` and `week` accept an IANA time zone from the system database. The week starts Monday at midnight and excludes the following Monday. Overdue pending work and requested resubmissions appear separately, including earlier weeks. Undated tasks retain any closing date. Use `tasks` for the full list.

## Local project links

Run from a project directory after rebuilding the executable. Use the IDs from `poli tasks`.

```sh
poli link --course programming --id inventory-01
poli status
poli unlink --course programming --id inventory-01
```

A folder can track several tasks. Without explicit scopes, linking stores only the association. See [secure workspace](docs/workspace.md) for multiple repositories, optional scopes, JSON and permissions. Use `poli review` for an interactive assessment.

## Connect a model provider from the binary

Run these commands in a Linux or macOS terminal. Get a personal key from [Google AI Studio](https://aistudio.google.com/apikey) for Gemini, [OpenRouter](https://openrouter.ai/keys) for OpenRouter, or [DeepSeek Platform](https://platform.deepseek.com/api_keys) for DeepSeek. No environment file is needed.

```sh
poli ai login
poli ai status --json
poli ai models
poli ai models select
poli ai models --json
poli ai logout
```

See [provider compatibility and live evidence](docs/research/ai-providers.md) for tested scenarios and billing limits.

Provider commands moved from `poli auth` to `poli ai`. Existing settings and keys still work. `poli models` remains an alias. Run `poli auth --help` or `poli auth status --json` to check academic availability. Status is local and reports `disconnected` or `unverified`.

Both `poli` and `poli --plain` let you configure AI independently, skip setup or explore the offline demo. Both interfaces check local account changes on interaction and discard invalid coursework without polling in the background.

Login lets you choose between Gemini, OpenRouter and DeepSeek, hides key input, validates access against the provider catalog and lets you pick a model by number or exact model ID. New installations have no default provider or model. Run `poli ai login` before using models or review. OpenRouter lists models advertising `tools` support. A listing does not guarantee tool compatibility, availability or quota. Login and both model commands contact the provider for key verification and catalog requests only. They never generate content or send coursework.

Private file storage requires confirmation and saves **unencrypted** credentials. Temporary keys last for one command. A temporary login preserves an existing saved connection. Without a saved key, interactive catalog commands prompt again and JSON listing fails without prompting. Status is local and does not verify access. Logout deletes the local key for the active provider, retaining model preferences and links. Revoke compromised keys at the provider.

## Optional provider development setup

Phase 4C.1 adds an internal Chat Completions adapter. Offline commands and the default test suite need no API key. Provider setup, model discovery and interactive review can contact the selected provider.

For future live development, create a private file from the template only if it does not exist. Run from this checkout on Linux or macOS.

```sh
if [ ! -e .env ] && [ ! -L .env ]; then
  (umask 077 && set -C && cat .env.example > .env)
fi
export POLI_ENV_FILE="$PWD/.env"
```

Edit the private file locally and fill in `POLI_API_KEY`. Never paste a key into a command, commit, issue or log. Keep it out of student projects. The template selects `POLI_PROVIDER=deepseek` and `POLI_MODEL=deepseek-flash`. Set `POLI_PROVIDER=openrouter` (e.g. `openai/gpt-4.1-mini`) or `POLI_PROVIDER=gemini` (e.g. `gemini-3.5-flash-lite`) to target those providers instead. Only Gemini, OpenRouter and DeepSeek are configured. No live model compatibility or quota is established by local tests.

The development loader accepts only these three assignments, blank lines and full-line comments. Use unquoted values. There is no shell evaluation or automatic file discovery. Process variables override the explicitly selected file, including empty values. Set both provider and model explicitly. There is no fallback. A key is always required to construct the development client.

### Optional live provider check

Check the project's active limits, billing and data terms with the selected provider before opting in. The following command sends synthetic prompts and generated tool results to the configured provider. It can incur charges. Use a dedicated development key. Keep this out of CI.

```sh
POLI_ENV_FILE="$PWD/.env" POLI_LIVE_TESTS=1 go test -tags=integration -count=1 -v ./internal/provider/chatcompletions -run '^TestLive$'
```

The suite uses the configured provider and model and takes up to five minutes. It allows at most 15 requests per execution, with seven seconds between request starts and no automatic retries. To isolate follow-up behavior replace the run pattern with `^TestLive$/^Conversation$` (up to six requests). Stop and check quota after HTTP 429. Timing includes pacing. Missing usage is unknown.

### Optional live review checks

Obtain explicit approval for **one** run after checking billing, quota and data terms. Select exactly one synthetic scenario. The proposal includes a follow-up (up to eight requests). For a separately authorized inventory run, replace `proposal` with `inventory` (up to ten requests). Each rerun requires fresh approval.

```sh
POLI_ENV_FILE="$PWD/.env" POLI_LIVE_TESTS=1 POLI_LIVE_REVIEW=proposal go test -tags=integration -count=1 -v ./internal/provider/chatcompletions -run '^TestLiveReview$'
```

The same model, pacing and five-minute deadline apply. An HTTP failure stops the run. Both suites skip in CI. The review check injects a bounded client into the interactive CLI, supplies synthetic input and keeps report text in memory. It checks the five expected statuses, citations and score suppression. Evidence checks accept [equivalent ranges](docs/review.md#offline-acceptance-checks) covering the same source facts. Omissions require the complete document. Passing structural checks alone cannot establish teaching quality.

With `-v`, the development test reports request counts, timing, available usage, tool call counts and response sizes. Failures identify the stage and a bounded reason such as `stage=assessment reason=markdown_fence` or an HTTP status. When every finding fails decoding, the first rejection is reported. These diagnostics omit field names, raw errors, prompts, file contents and responses. The student CLI keeps its localized messages.

## Interactive review

Run from an interactive terminal. Use a synthetic project first. Review sends data to the selected provider and can incur charges. Check your account limits and data terms. Put options before the optional question. Avoid sensitive content in shell arguments since the shell may retain them.

```sh
poli review --help
poli review
poli review "Which requirements are still missing?"
poli review --local
poli review --general
poli review --course programming --id inventory-01
poli review --source demo --course research --id proposal-01 --files
poli review --model gemini-3.5-flash-lite
```

Choose an activity explicitly, even with a single link. The initial scope covers only that activity. Add `--files` to request the current folder. One prompt covers the activity and optional folder. With an eligible folder, enter 1 to authorize the activity alone or 2 to include the folder. Empty input cancels. Academic tasks come from your selected source (Aula Virtual Espol or demo). Without links, choose a standalone folder, an academic task or general chat. Local mode accepts optional student instructions. General chat never opens a workspace. Use a saved key or enter one for this command. Temporary keys and model overrides require a catalog lookup before generation consent. They do not change saved preferences.

Activity-only sessions start conversationally so you can ask about instructions, dates or rubrics without forcing a formal report. Formal assessments (`/review` or `/review <question>`) require authorized files (`--files` in the CLI or authorizing a folder in a new TUI conversation); local reviews and academic reviews with files still produce an initial report. Ask follow-up questions directly, or use `/status` for session details and `/help` for commands. Leave with `/exit`, `/quit` or Ctrl+D. Ctrl+C cancels the session. Prompts and activity go to stderr. Responses and reports go to stdout. Input is limited to 4096 bytes per line.

## Review privacy

Approve the provider, destination and scope once per session. Approval includes conversation history, assignment titles, dates, instructions, visible rubrics, ordinary personal information and new or changed files within scope. Secret detection has limits. Choose narrow scopes. Reports can contain private information. Redirect output only to a trusted location. Review is read-only. Live assessment quality remains to be verified.

## Background and next milestones

Asking AI for help with an assignment often starts with copying instructions, uploading files and explaining the course all over again. Poli gathers the relevant material from your learning platform and an authorized folder, then lets you choose what to share with your AI provider.

Imagine revising a research proposal. You ask what still needs work. Poli matches your draft to the rubric, points to the section where you describe your sample and flags that you still need to explain how you will recruit participants.

Individual Aula Virtual Espol access uses a personal Canvas token; multiuser institutional OAuth (Phase 6I) is not planned while institutional support is unavailable. The demo remains available offline with synthetic coursework.

The next milestone (Phase 7) is a single-command installation of prebuilt signed binaries so students can explore synthetic coursework or connect their own accounts without Go.

The project grew out of an AI club at ESPOL. Building a small agent engine lets students study tool calls, context and permissions through a familiar academic problem. PoliHarness is independent and is not affiliated with or endorsed by ESPOL or Instructure.

## Explore the project

- [Brand and messaging](docs/brand.md)
- [Product and example review](docs/product.md)
- [Architecture and diagrams](docs/architecture.md)
- [Roadmap and acceptance criteria](docs/roadmap.md)
- [Security model](docs/security.md)
- [Canvas API research](docs/research/canvas-api.md) and [academic data mapping](docs/research/canvas-data-model.md)
- [Canvas authentication research](docs/research/canvas-authentication.md)
- [Contributing](CONTRIBUTING.md) and [agent instructions](AGENTS.md)

Released under the [MIT License](LICENSE).

See [terminal acceptance](docs/terminal-acceptance.md) for offline checks, native Linux and macOS results and pending manual accessibility checks. Use `/new` to start again after reaching the 512 KiB conversation history limit.

### Partial academic results

With a partially available source, `poli tasks` and `poli week` return exit code 3 with usable results on stdout and warnings on stderr. Only partial JSON responses add `status: "partial"` and `coverage` with `totalCourses`, `loadedCourses` and per-course `issues` (`courseId`, `reason`). Complete and empty queries return 0. Failed queries return 1, invalid arguments 2 and canceled queries 130. Partial reads are currently tested with synthetic sources only.
