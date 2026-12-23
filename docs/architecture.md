# Architecture

The sole entry point dispatches the full application with the individual Canvas authenticator. The acceptance tag enables test helpers only and never selects a different application.

Use one module, `github.com/Gatumbac/poliharness`, and one executable, `poli`. Go 1.26 supports [os.Root](https://go.dev/blog/osroot) for workspace operations. Follow the [Go module layout guide](https://go.dev/doc/modules/layout). Internal packages allow changes without a public library compatibility commitment.

## Implemented engine

Only the standalone CLI receives the scripted demo factory. Both interactive modes start with a local workspace and bind coursework after verification. The demo session enforces ordered, single-use questions with one agent session. The interactive model cancels abandoned turns and ignores stale operation IDs. A buffered result channel lets each worker finish independently of rendering. Shutdown cancels the context before joining workers. Help and version need no agent. The demo builds a scripted provider and registers two read-only tools. The engine imports only standard packages.

Each session runs sequentially in memory. Each send allows ten provider calls by default. The final call must return a reply before any further tools can run. Failed sends preserve prior history and count reported usage. Missing prices or incomplete usage leave cost unknown.

Successful tool payloads default to 16 KiB before the truncation marker. Above an approximate 120,000-byte threshold, compact older tool results while keeping the last four messages intact. This threshold does not guarantee a token limit. Trace callbacks receive event kinds and turn numbers only.
External coordinator sessions also enforce a 512 KiB serialized history budget after compaction. The agent rejects oversized history without splitting tool exchanges.

## Implemented academic queries

Direct commands construct an academic service for one invocation using a single time snapshot. The demo source anchors deadlines in America/Guayaquil. The service converts instants into the requested zone and groups tasks by local calendar boundaries. Readers supply effective deadlines and unique assignments per course.

Course and assignment readers form the required source. Only task detail checks for an optional rubric reader. The result distinguishes available, absent, unsupported, forbidden and temporarily unavailable rubrics while preserving the assignment. The CLI renders these results without constructing an agent.

## Interactive coursework

The executable shares lazy source and workspace factories across presentations. The academic overview lists each course once and reuses the sorted tasks for the direct weekly grouping. Each successful course contributes its assignments to the overview. Coverage records failed courses without raw errors. Expiration and cancellation discard the entire snapshot. Details use the same snapshot service and resolve optional rubrics on demand.

The interaction layer projects nearest-root metadata onto course and assignment pairs. The terminal retains only the folder label, inheritance and task matches. The inline loop discards canceled operation IDs. The line reader drives the same actions synchronously. Filters, selection and preview data live in memory.

## Interactive conversation

A single terminal input owner resolves selections and consent. The dialog worker owns coordinator opening, serialized interaction.Turn requests and closure. Both terminal modes handle interaction.Result as either a conversational reply or a consolidated report. The interaction layer shares finding and report formatting with the CLI. The review service alone validates evidence and computes estimates. Each session has its own event channel. The terminal rejects results from a replaced worker. Shutdown cancels its context before joining workers. The coordinator borrows the existing provider service, including temporary credentials. Connection changes close the dialog.

The interactive model sets Bubble Tea AltScreen on every view, including the embedded policy model. Each program owns its terminal restoration. A sanitized home-relative path (basename outside home) is retained for the header. Never use this display field to resolve a workspace, authorize disclosure or compose provider requests. Reserve one global top row at 20 terminal rows or more. Use the remaining height for layout and paging. Reserve header and footer rows before calculating scroll limits. Empty display rows stay outside history.

The full-screen editor uses Bubble Tea key and paste events and UTF-8 cursor boundaries to avoid clipboard commands. The plain reader uses the same commands and decisions. Both presentations keep visible messages in memory, capped at 100 entries and 512 KiB. The engine independently manages conversation compaction.

## Implemented workspace

The CLI validates links with the academic assignment reader. The workspace service owns directory resolution, per-link scopes, the LinkStore interface, bounded readers and the snapshot consent guard. Config implements LinkStore. The executable wires both lazily. See [workspace contracts](workspace.md). The internal review service owns the reader for each session.

## Native review tools

Phase 4B provides an internal session for offline integration tests. The caller selects one assignment, opens an optional authorized reader and closes it after the session. The tools package builds a fresh registry and sequential agent session for this context. The CLI demo still uses its own scripted tools.

| Tool | Input | Source |
| --- | --- | --- |
| `get_assignment` | Empty object or section, offset and optional fragment | Selected course name and task detail, with bounded pages for long instructions and rubrics |
| `list_files` | Empty object | Authorized relative paths |
| `read_file` | Relative path and optional pair of inclusive line numbers | Numbered lines from one workspace snapshot with total line count |
| `search_files` | Literal query | Matching lines from the reader |

Only academic sessions register get_assignment. File tools require a matching authorized reader. General sessions register no tools. A provider wrapper records complete excerpts present in the completion request after agent compaction. Read results include line numbers in the tool output budget. The evidence record retains only original source lines, without added numbering. Each session owns its own evidence collection. Discard it when changing context.

## Assistance sessions

The internal review service resolves link metadata before opening a session. Resolve returns choices when selection is pending. Open rechecks metadata, obtains the optional local reader and requires an external provider with a target and a session approval callback by default. Offline mode is reserved for trusted scripted providers. Always close the session and use a new one for context changes.

The engine prepends the optional system prompt to each completion outside the stored conversation. The embedded Poli instructions are application-owned. Manual requirements enter the first user message with user provenance. No task content, filenames or model output can replace the system prompt.

## Structured assessment

Session.Evaluate runs the real agent with isolated history and a fresh evidence ledger, preserving the existing grant. Session.Send remains conversational. Only the latest validated report is retained in memory and LastReport returns a copy. Reassessment invalidates the previous report. Structured responses are limited to 128 KiB and 128 findings. Invalid envelopes fail without repair calls. Independent valid findings survive rejected items.

## Development provider

The internal Chat Completions adapter implements `agent.Provider` and `agent.StreamingProvider` over HTTP. Conversation turns accept SSE or JSON. The engine suppresses provisional text whenever the request declares tools. Structured assessments use JSON without streaming. Its constructor accepts a base URL, model, API key and optional HTTP client. The opt-in development factory resolves credentials separately and uses the same ordered registry as the CLI. `internal/provider/builtin` registers adapter descriptors with trusted endpoints, catalog access, model validation and presentation metadata. Settings receive the registry validator. Missing preferences leave provider and model unset. Direct commands never initialize this factory.

The adapter preserves opaque assistant fields and original function calls across turns. Only complete token counts become usage. Pricing remains unset. Loopback HTTP tests exercise the agent and selected assignment tool. The [opt-in live check](provider-testing.md#optional-live-provider-check) connects a real session to the configured model through the same adapter. Its test-only transport counts requests, disables retries through client configuration and isolates temporary links from the student's configuration. The model receives only synthetic context.

Phase 4C.3 separates provider management from credential storage. The CLI and interactive connection flows share provider management. The three registered integrations use one generation protocol with [different catalogs and acceptance evidence](research/ai-providers.md). The Gemini (`internal/provider/gemini`), OpenRouter (`internal/provider/openrouter`) and DeepSeek (`internal/provider/deepseek`) adapters discover candidate models independently of Chat Completions; OpenRouter verifies the API key against `/api/v1/key` before listing `/api/v1/models` filtered to `tools`-capable models, while DeepSeek authenticates directly on `/models`. Selection uses the validated catalog, with no automatic provider or model fallback. The service restores prior credentials if saving preferences fails. Each file replacement is atomic individually. A crash or concurrent login across files can still leave mismatched preferences.

The private directory holds config.json for preferences, credentials.json for optional plaintext keys and links.json for independent workspace links. The credential interface allows future OS keyring integration. The CLI uses Go's BSD-licensed x/term with x/sys to control echo and restore terminal state on Linux and macOS without CGO. Environment files remain development-only.

## Interactive connections

The entry point injects a lazy provider factory and a private directory resolver. A single interaction.Connections instance owns the service and active attempt for the process. The two presentations share menu actions, numbered pages and typed operation results. Inline work runs outside Update. Cancellation waits for the operation response before another mutation can start. A successful catalog retains its context through selection. EndTemporary removes only the active memory key. Login and model commits remain independent of the final onboarding preference write.

## Provider login attempts

Phase 5B.3 separates read-only catalog queries from single-use login attempts. Keep one owner for provider changes. BeginLogin validates a candidate outside the mutation lock. BeginModelSelection uses the current connection without copying its credential into the attempt. Both return a private catalog snapshot through Models. Defer Cancel immediately and call Commit once after selection. A new attempt or logout invalidates the previous attempt by identity and cancels its context. Late results cannot replace the current selection.

## Session disclosure control

The interaction coordinator passes a display copy of the scope to the presentation. A single decision can cover local access and disclosure only for matching inputs. Choosing the activity alone excludes the reader and file tools immediately. Cancellation never triggers a second request. Cancellation revokes access through the session context. Closure waits for the active turn before releasing the reader.

Phase 4C.4 adds an internal external-session constructor. The caller supplies the selected academic reader, workspace reader and trusted approval callback. Each session owns one revocable grant. Bind it only around the provider call after compaction. The Chat Completions adapter requires matching authorization for every POST, including loopback and retries. It checks the serialized payload without rewriting opaque fields. Commit pending excerpts to the evidence record only after a successful completion. Authentication and catalog requests have no review content and remain separate. The review CLI combines local and transfer approval for matching scopes. It rechecks the actual scope before activation. Follow-up calls attach the latest validated report to the current request without duplicating it in history. Activity events expose operation names, outcomes and approved relative read paths only.

## Target system

Target runtime flow. The demo substitutes local data and scripted model responses for external services.

```mermaid
flowchart LR
    Student --> Poli
    Poli --> CLI
    Poli --> TUI
    CLI --> Academic
    TUI --> Academic
    CLI --> Review
    TUI --> Review
    Review --> Agent
    Agent --> Tools
    Tools --> Academic
    Tools --> Workspace
    Academic --> Source[Academic capabilities]
    Source --> Canvas
    Source --> Demo
    Agent --> Provider
```

## Package boundaries

Create packages only when a working feature needs them. Start with `cmd/poli` for composition and `internal/cli` for argument handling. Add the engine with a scripted provider before introducing network clients.

| Internal package | Owns |
| --- | --- |
| `agent` | Bounded loop, sessions, tool registry, permissions, context, usage and trace events |
| `provider/chatcompletions` | HTTP protocol, serialization, retries and provider-specific metadata |
| `academic` | Courses, tasks, rubrics, weekly deadlines and deterministic calculations |
| `lms/canvas` | Authenticated requests, pagination and translation into academic types |
| `demo` | Synthetic academic data and scripted completions |
| `workspace` | Authorized local reads, search and resource limits |
| `interaction` | Shared review selection, approval coordination, turn routing and session lifetime |
| `review` | Review orchestration, evidence records and report validation |
| `tools` | Native adapters for academic and workspace services |
| `cli` | Commands, JSON, diagnostics and exit codes |
| `tui` | Terminal state, events, navigation and consent prompts |
| `config` | Nonsecret preferences and folder associations |
| `credentials` | Secure storage and session-only fallback |

### Import direction

Arrows show allowed dependencies for the core packages. Define small interfaces at the consumer and inject implementations at startup. The engine knows neither academic types nor concrete providers. The academic service is independent of LMS adapters and the agent.

```mermaid
flowchart TD
    cli --> academic
    tui --> academic
    cli --> interaction
    tui --> interaction
    interaction --> review
    interaction --> provider
    interaction --> academic
    review --> agent
    review --> academic
    review --> workspace
    tools --> agent
    tools --> academic
    tools --> workspace
    canvas[lms/canvas] --> academic
    chatcompletions --> agent
    demo --> agent
    demo --> academic
```

### Interchangeable learning platforms

Compose the AI provider and academic source independently in `cmd/poli`. Define small consumer interfaces in `academic` as features need them. Start with `CourseReader` and `AssignmentReader`. Keep `RubricReader` and `GradeReader` optional. Use neutral types and opaque IDs. Keep platform JSON, authentication, pagination and nested deadline fields inside each `internal/lms/<platform>` adapter.

When rubric access is unsupported, offer an assignment-only review and label inferred requirements. Distinguish unsupported access from an absent rubric, denied permission or a temporary failure. Never infer missing student work from unavailable data.

Add future adapters through explicit wiring and shared contract tests. No dynamic plugin loader or simultaneous account routing is needed.

Reader tests use internal/academictest with a fresh source factory and an explicit course-to-assignment inventory. Keep this package out of production imports.

### Direct command

```mermaid
sequenceDiagram
    Student->>CLI: poli tasks --json
    CLI->>Academic: List assignments
    Academic->>Source: Read authorized pages
    Source-->>Academic: Assignment data
    Academic-->>CLI: Normalized assignments
    CLI-->>Student: JSON on stdout
```

Initialize only the requested services. Send diagnostics to stderr. Avoid prompts and colors in automation. Native tools call the same services directly. Handle missing dates and configurable time zones. Compute grades only with complete rules and weights.

### Interactive review

The [review protocol](review.md) defines the boundary between model interpretation and application enforcement. The model can request additional evidence through native tools. Poli scopes every read and validates proposed findings against the session evidence record. The following interaction shows an external provider. Offline execution skips the transfer step.

```mermaid
sequenceDiagram
    Student->>Review: Select assignment and folder
    Review->>Academic: Read requirements
    Review->>Student: Confirm local read scope if files are requested
    Review->>Student: Explain scope and destination
    Student-->>Review: Authorize session
    loop Each external request including retries
    Review->>Workspace: Validate reader and scope if present
    Review->>Review: Check generation, grant and final payload
    Review->>Agent: Analyze approved evidence
    end
    Agent-->>Review: Proposed findings
    Review->>Review: Check criteria and cited ranges
    Review-->>Student: Findings and uncertainties
```

Apply the [security policy](security.md) before each transfer. Keep the evidence record separate from compacted conversation history. Check citations against the exact excerpts inspected. A valid reference alone cannot establish semantic correctness.

## Engine and dependencies

Support multiple tool calls per turn, explicit registration, cancellation, bounded output and session reset. Preserve raw tool calls and opaque provider fields across requests. For Chat Completions, test bounded retries on 429 and 503 with cancellable delays of 2, 4, 8 and 16 seconds. Report unknown usage and prices as unavailable.

Prefer standard Go packages for HTTP, JSON and testing. Phase 5C.1 added Bubble Tea, Lip Gloss and Bubbles v2 to the module. Phase 5C.2 links Bubble Tea in production. Phase 5C.3 adds Lip Gloss and Bubbles key bindings to production. The entry point supplies one version to both presentations. The entry point owns signals and selects a single input owner. Explicit CLI prompts retain their stdin and stderr checks. Interactive startup requires terminal stdin and stdout and constructs no application services. Keep terminal dependencies out of services and the engine. See the [dependency review](interactive-terminal.md#phase-5c1-dependency-review). Defer Cobra and Glamour. Evaluate GoReleaser separately for releases.

## Development observations (2026-12-17)

An initial manual check listed both Gemini 4 Hydrogen and Gemini 3.5 Flash Lite. Hydrogen timed out before headers at 60 seconds. A separate reported HTTP 503 indicated high demand. Neither observation establishes billing eligibility or permanent availability.

Flash Lite passed text generation and each of the four synthetic tool checks individually. The initial live suite stopped on HTTP 429 during conversation at request 13. A separate paced conversation run passed in six requests, recovering both the original title and a generated file marker. The complete paced suite has not been run as one batch. No billing amount was verified.

### Academic identity (6B.1)

The reserved demo pair remains `demo/demo`. The `canvas-espol` source binds an opaque student ID to the exact HTTPS origin `https://aulavirtual.espol.edu.ec`. Credentials and presentation labels are not identity keys. Normal source builds support both `demo` and individual `canvas-espol` sessions.

CLI, inline and plain coursework use the same identity, source factory and workspace binding. Demo generation uses America/Guayaquil even when the CLI renders a different time zone. Additional sources beyond `demo` and `canvas-espol` are test-only.

### Canvas HTTP boundary

The internal Canvas client accepts a connection lifetime and a temporary token. Canvas readers use get for raw JSON and list for complete arrays of raw JSON elements. Validate and map those elements inside the adapter before returning academic types. Each operation accepts its own cancellation context. Normal builds wire the read-only client into `cmd/poli` for individual ESPOL sessions, while offline tests exercise the transport against local TLS fixtures.

Canvas course reads request active student enrollments and string IDs. Decimal JSON integers are also accepted without floating-point conversion. Identical normalized course rows collapse in server order. Conflicting identities invalidate the inventory.

Canvas reads request embedded submission metadata. NewStudentClient accepts a previously verified ESPOL identity. A mismatched assignment or user invalidates the read, including a user ID on an unbound client. The adapter does not retain submission bodies, comments or official grades.

An optional DetailReader supplies assignment and rubric together. Service.Task validates the selected identity and converts dates on both paths. Null criterion and rating points denote unavailable values. A published zero remains numeric.

The internal Authenticate constructor verifies the current user before exposing a reader. Only the exact account ID is retained. AuthenticatePersonal disables retries and global TODO lookups.

AcademicMemoryStore and AcademicFileStore in internal/credentials share Load, Save and Delete semantics. Only offer saving after identity verification. Use an empty revision to create and the last observed revision to replace or delete. Each successful save returns a new revision. The file store checks the existing account and revision under the same exclusive directory lock as the mutation. On ErrConflict discard the stale operation and reload before making another decision. Never retry deletion against a newly loaded revision automatically. Network operations stay outside the lock.

AcademicSession owns AcademicConnection and serializes transitions. Inject the academic store and authenticator. Call Close on process exit. Status reads local state only. Restore verifies the saved identity before publishing AcademicAccess. For manual login, pass a mutable token buffer to BeginLogin and use its attempt ID with CancelLogin or CommitLogin. Select persistence only with explicit consent. Cancel an in-flight authentication through its operation context. Bind grants to the returned lifetime and use only its guarded source. Persistent reads check the file revision before and after each reader operation. Authentication and coursework network calls run outside local locks.

The CLI resolves coursework after argument validation. An explicit source overrides the onboarding preference, with demo as the unconfigured default. A saved campus preference survives expiry. Login and logout update only the source and preserve onboarding progress. A preference write failure is reported separately from the credential change. Individual review binds one verified session to one task and checks conversation consent before sending material. Offline tests inject synthetic clients through the same constructor.

The interactive composition injects an optional AcademicSession alongside provider management. Both terminal loops close it after canceling work and joining workers. Views retain an observed status and attempt ID. Only AcademicSession owns AcademicConnection. Panel fixtures borrow the guarded source and lifetime from Access. Entering home after verification binds the guarded source to the workspace for that identity. Temporary access takes precedence without rewriting the saved preference.

Completing onboarding checks the observed source under the private directory lock. A concurrent source change prevents the stale write. A temporary login overrides the source for the current process only. Persistent login and local logout update the source independently of the completion flag.

Snapshot.FetchedAt records the reference instant of the accepted query. Overview.Recalculate updates time-dependent projections from loaded tasks without moving that timestamp or calling a reader. Manual refresh replaces the overview and service together. A usable partial response replaces previous data without merging missing courses. A recoverable outage can keep the prior overview only within the current access lifetime. Interactive startup treats a legacy demo preference as disconnected and retains its observed value for the next guarded save.

AcademicAccess.Validate checks the captured generation and observed revision before reuse. ErrAccessInvalid carries terminal access loss through aggregation without exposing storage dependencies to the academic domain. The CLI and interactive controllers own publication checks.

## Chat commands

The TUI uses one local catalog for suggestions and chat help. Match exact names and aliases first, then prefixes, substrings, ordered characters and Spanish descriptions or keywords. Preserve catalog order within each rank. Overlay up to eight rows above the composer without changing transcript offsets. Only explicit submission reaches the existing chat dispatcher and its permission checks.
