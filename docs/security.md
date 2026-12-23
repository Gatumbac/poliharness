# Security model

The student controls the folder, account and destination. Treat coursework, filenames, local text, tool results and model output as untrusted data. Enforce policy in services and tool registration even when a model requests more access.

| Operation | MVP default |
| --- | --- |
| List authorized courses, assignments and rubrics | Allowed within the selected account |
| View grades | Only on explicit request |
| Inspect local files | Restricted to approved regular files |
| Read secrets or escape the folder | Denied |
| Send private data externally | Explicit session approval and automatic checks before every attempt |
| Edit files or execute commands | Disabled |
| Submit work or modify academic records | Disabled |

## Current enforcement

The review command can register restricted local reads and scoped academic reads. Direct workspace commands persist private associations outside the project. See [local access and disclosure controls](workspace.md) for the internal reader, exclusions, limits and residual risks. The engine rejects unknown permissions, requires approval for write and execution, checks JSON object arguments and returns controlled failure messages. Each tool must validate its own fields before acting. Offline commands use no credentials or external requests. Provider setup uses no persistent logs. The following checks also cover future integrations.

## Local document acceptance

Both terminal modes check the private version record before restoring connections. Restricted commands check it after parsing and before service access. Missing or stale records require an explicit choice. Invalid or unsafe records block access without automatic replacement. This user-controlled preference is not identity verification or evidence of permission to disclose data. Keep embedded Spanish texts and the English drafts in sync and bump the affected version when revising a document.

## Offline demonstration

The first welcome menu and scripted demo do not resolve credentials. The returning home screen and connection management check local status without contacting a catalog. No workspace links are needed. The example opens a fresh scripted agent only on request. Both questions are fixed. Only synthetic in-memory requirements and draft tools are registered. Repeating or leaving discards the session. No shell commands run from the guides.

## Academic panel

The dashboard reads local connection status and matching association metadata. It never opens a workspace reader, executes a shell, initializes generation or validates a credential remotely. The preview skips association lookup. Only explicit connection management can request a provider catalog. Terminal scrollback can retain displayed titles and folder labels.

## Report privacy

The terminal keeps one structured presentation copy per conversation in memory. Browsing it makes no file reads or provider calls. Starting another assessment clears the active copy. Closing the dialog clears its report and history. Terminal scrollback may still contain previously displayed excerpts. To add files to a task-only conversation, select a new scope and authorize a new session.

## Conversation consent

A conversation opens on the first submitted question. General mode grants no tools. Academic mode starts with the selected task alone unless the student includes files. Local mode uses the permitted reader without academic identifiers. One choice authorizes processing with or without the displayed folder. Check the directory identity and effective paths against the preview before activating a reader. Independently validate the external grant against the selected scope and destination. Cancellation ends the attempt. Select a new context to try again. Dismissing the dialog denies the request. Inline approval defaults to cancellation and requires scrolling through the disclosure. Plain approval requires the displayed phrase.

Scope changes and account management discard session state. Each transfer and retry remains subject to the same grant. Revocation prevents further authorized transfers and cannot recall previously sent data. Terminal scrollback may retain messages. Enter credentials only in the dedicated connection prompt.

## Terminal startup

The interactive entry point clears TEA_TRACE and TEA_DEBUG before starting the renderer to prevent environment-triggered trace and panic files. Keep sensitive content out of panic values. Bubble Tea recovery can print a stack to stderr. A separate 4096-byte editor masks input and clears mutable buffers on transfer or abandonment. Inline paste rejects control characters. Plain mode limits ordinary reads to one byte at a time and switches to raw input before displaying the secret prompt. Paste only one key after the prompt. Plain lines terminate at a newline. Never enter a key into the search box. Secret strings passed to Go libraries cannot be guaranteed physically erased. The private onboarding.json stores only version, completion and academic source. Exit cannot clear emulator history.

## Development API keys

Only development setup uses the private environment file. Require an absolute explicit path, an owner-controlled regular file, no group or other permissions, no final symlink and at most 64 KiB. Use mode 0600. It stores plaintext. Never load a project file by discovery. Never expose the key to model messages, diagnostics or workspace tools.

The adapter uses bearer authentication, refuses redirects and requires HTTPS except for numeric loopback test endpoints. The default per-attempt timeout is 60 seconds. Responses are limited to 4 MiB. Only HTTP 429 and 503 trigger up to four retries. HTTP failures expose status codes without bodies. Keep live tests synthetic.

## Binary credentials

Use memory for a single command or explicitly confirm unencrypted local storage. Other programs running as the same user and backups may expose the key. Keep the user configuration directory outside projects. Poli checks ownership, private permissions, file type and link count, rejects symlinks and uses directory locking and atomic replacement. New directories use 0700 and files 0600. Never pass keys in command arguments. An OS keyring adapter is future work.

Catalog queries and authorized generation use the user key. Send it in a header to the selected integration’s fixed HTTPS endpoint. Reject redirects, bound pagination and discard raw errors. Local status reports presence only. Logout removes the local key without revoking it remotely.

Abandoning login drops the candidate reference without changing the working connection. Go strings do not guarantee physical erasure. If a credential write succeeds but preference publication fails or is cancelled, Poli restores the old credential or removes the new entry using a context independent of cancellation. A restoration failure takes priority over the cancellation message and requires reconnecting. Cancellation after publication does not undo the completed login. These checks do not provide crash atomicity across files.

## Native review tools

Default tests use offline providers. The only live test exception requires the integration build tag and explicit opt-in for generated files, a synthetic assignment and scripted prompts. It isolates the home and config directories, stops after authentication or quota failures and never opens a student workspace. See the [live test limits](provider-testing.md#optional-live-provider-check). Never log request or response bodies. The evidence recorder is not a disclosure gate. External generation requires a session grant even in synthetic integration tests.

Tools reject unexpected fields, nulls, invalid ranges and attempts to change context. Successful payloads fit the smaller of 16 KiB and the configured output limit. Budgets below 128 bytes are rejected. Reduce lists by complete items and excerpts by complete lines. An indivisible oversized result returns a controlled limitation. Engine-level failures such as unknown tools remain controlled text.

The session allows 2 MiB of evidence, counting relative paths and excerpt bytes plus one byte per entry. Refuse over-budget batches. Keep absolute workspace identity internal. Treat missing, partial and denied results as distinct from proof of absence.

## Assessment evidence

Per-file SHA-256 fingerprints stay local. Before accepting citations, the validator rechecks content through the same authorized reader. This read can invalidate prior evidence but cannot add coverage. Raw model assessments never become presentation output. The validator checks structured references and cannot establish semantic correctness.

## Controls and acceptance checks

- **Filesystem.** Use rooted operations, exclude credentials and repository metadata, bound individual and aggregate reads before buffering. Test absolute paths, parent traversal, escaping symlinks, special files, oversized inputs and synthetic secrets.
- **Disclosure.** Ask once per external review session. Show the mode, provider, model and destination, plus the academic account, task and folder scopes when applicable. Local sessions require a reader without academic identifiers. General sessions carry neither task nor folder. Start a fresh session when switching modes. Explain that prompts, conversation history, instructions, rubrics, ordinary personal data and new or changed content within scope may be sent automatically. Do not redact ordinary names or email addresses by default. Grades require a separate explicit request and are outside the current tool set. Block recognized secrets and restricted files. Detection is heuristic and cannot identify every secret.
- **Lifetime.** Keep authorization only in memory. Deny missing approval. Close on cancellation, reset or completion of the session. For any scope, account, task, provider, model or destination change, discard the session, history and evidence and obtain new approval. A retry must satisfy the same checks. Revocation cannot recall previously transmitted data.
- **Untrusted content.** A malicious assignment must never enable tools, redirect requests or change permissions. Test embedded instructions in both files and announcements. Escape terminal control characters before display.
- **Accounts.** Use session memory or explicitly approved private storage. Keep secrets out of preferences and project folders. Restrict authenticated requests and pagination to the configured trusted origin. Test logout, expiry and cross-origin redirects.
- **Diagnostics.** Allow only safe metadata such as durations and counts. Map errors to controlled messages. Test traces, history, model inputs and stderr for synthetic credential markers, raw HTTP bodies and private paths.
- **Evidence.** Reject unknown criteria and unseen line ranges. Distinguish missing data from failed requirements. Test truncated excerpts and tests that have never run.
- **Costs.** Show unavailable prices explicitly. Never fall back to a paid API automatically. Test exhausted access without a second provider call.
- **Distribution.** Verify signed artifacts before replacing the executable. Test corrupt downloads and recovery. Offer independent verification because the installer itself is part of the trust boundary.

Use synthetic fixtures by default. Review authentication, scopes, revocation and institutional authorization separately for each LMS. Isolate credentials and folder links by platform, trusted instance and account. Test that switching platforms never forwards tokens or reuses another account’s assignment. Authorizing an LMS never grants permission to send its data to an AI provider.

See [Canvas authentication](research/canvas-authentication.md) for the individual adapter.

## Session lifetime and optional keyrings

External conversations check a 512 KiB serialized message budget after tool compaction, before generation and before retaining the final reply. A limit failure clears agent history and ends the dialog. Start again with /new in the interactive terminal. Dropping references cannot securely erase Go heap copies or terminal scrollback.

Keep memory as the default. The optional private file remains unencrypted. Defer [go-keyring](https://github.com/zalando/go-keyring) behind CredentialStore. Its MIT-licensed implementation uses D-Bus Secret Service on Linux and the security executable on macOS. Headless sessions may lack an unlocked collection. Evaluate cancellation, unlock prompts, provider isolation, logout, command length limits, transitive dependencies and CGO-free native builds before adoption. Never migrate automatically or fall back silently to a file.

## Continuous integration

CI uses standard GitHub-hosted runners only for public repositories. It reads repository contents without persisting checkout credentials. No application secrets, integration build tags, provider requests, deployment jobs or artifact uploads are required. Tool installation, Go modules and the vulnerability database require network access. Review pinned action commits before upgrades.

The event loop owns one academic connection. Each attempt gets a new generation and cancellation context. Replacing or expiring it cancels panel and academic review work, rejects late messages and releases the snapshot. Individual login uses the read-only ESPOL client.

The academic service rejects an entire course listing containing a foreign assignment and rejects mismatched detail IDs before reading rubrics. Both failures use the existing unavailable classification. Parent cancellation discards the result even when a reader returns success.

### Canvas transport

The offline-tested client restricts GET requests to the fixed ESPOL HTTPS API, refuses redirects and limits decoded JSON bodies to 4 MiB. Only tests substitute a local TLS transport. The executable uses the individual client without automatic retries.

Canvas reads are serialized. Allow 15 seconds per attempt and one minute per operation. Only the generic test configuration permits up to two retries per page and four across pages. Retry only 429, 503 or a 403 with zero remaining quota or the synthetic structured rate_limit_exceeded code. Honor Retry-After up to ten seconds and stop on longer delays. Live research must disable automatic retries.

Canvas descriptions use golang.org/x/net/html v0.65.0 for malformed HTML and entity handling. The Go Authors maintain this BSD-3-Clause module. Include its license in binary distribution notices before shipping the adapter. Only html and html/atom enter the adapter graph. Limit input to 1 MiB, output to 256 KiB and parsed tree traversal depth to 128. Discard link destinations and active content. Treat all resulting text as untrusted, including visible URLs. No browser or stylesheet evaluation occurs.

## Academic credential storage

The internal academic store defaults to session memory in the interactive flow. Before selecting file storage, obtain explicit consent to save a plaintext token. Other applications running as the same user and backups may expose it. The optional academic-credentials.json uses the private configuration directory (0700) and file permissions (0600). It holds one verified account, source, token, schema version and random local revision. No coursework or provider keys belong in this file.

Never send the credential record to a renderer or provider. Deletion is local only. Storage does not verify remote validity, renew credentials or revoke them on the server. Individual login is available from Connections and the CLI.

Academic session restoration is internal and tested with synthetic identities. Temporary replacement leaves any previously saved credential on disk. Inform users before choosing this option. Close releases clients without deleting stored credentials. Logout removes the observed local revision, including a previous saved credential for the same account. Expiry of a temporary client leaves the file alone. Failed cleanup must be reported separately from local disconnection. An obsolete response cannot delete a newer revision. No remote revocation or automatic renewal is performed.

The 6F.6 lifecycle simulator is compiled only into tests. It uses invented tokens, in-process authority responses and temporary private files. Credential age and workstation clock changes never establish authorization. Local logout does not imply remote revocation. A failed or missing remote acknowledgement cannot establish successful revocation. Production academic transport remains read-only.

Academic CLI login and logout require terminal input and diagnostics, with no token arguments or environment fallback. Confirmation binds logout to the locally observed revision. Status performs no network check and never emits account IDs or secrets. Explicit demo queries bypass academic configuration. Campus access does not initialize AI, review or workspace tools.

Interactive academic login supports individual ESPOL sessions. Both terminal modes take a hidden token, validate a candidate and default to temporary use. Saving requires affirmative consent after the plaintext warning. Canceling before commit discards the candidate. Local logout binds the confirmation to the observed revision. It can remove an older saved token even while a temporary connection is active. Exiting the process only closes clients.

Individual connected review requires active academic access and explicit conversation approval. The general chat coordinator receives no campus service or implicit linked assignment. Explicit local conversation uses the local workspace. Explicit academic review binds the verified generation and one task. The tool sends only course name, title, instructions, dates, rubric status and visible rubric content including criterion and rating identifiers. Submission metadata and routing identifiers stay local. Student text and excerpts may contain personal information. Snapshots are process-local and discarded on access replacement, expiration or logout.

## Academic revision checks

Temporary and saved sessions both observe the local credential revision, including absence. A change or unreadable record closes local access and discards dependent state. A newer record remains untouched. A successful replacement starts a fresh generation even for the same account. Cancellation of a candidate preserves a still-valid session.

The CLI checks access before publishing buffered results. Access loss aborts aggregation even on the final course. Exit code 3 remains reserved for legitimate partial coverage. Validation cannot retract bytes already written or guarantee atomicity with a concurrent process changing the credential after the check.

## Personal acceptance boundary

The synthetic acceptance terminal helper accepts only `campus-check` on a terminal with all three streams attached. It uses an empty memory store with an injected reader. The separate live batch uses the fixed ESPOL HTTPS origin. In the synthetic journey, authorization covers the selected operation including bounded pagination and up to ten same-course detail reads for ambiguous dates. Unresolved dates fail closed before the global TODO fallback. The client disables transport reuse and application retries. Closing the process discards local session state. The application has no diagnostic command.

## Streaming output

Filter complete lines before terminal output, including the final reply stored in the display history. Bound displayed content to 512 KiB per reply. Discard incomplete lines on failure. This presentation safeguard cannot replace disclosure checks or sanitize the provider's copy.

## Interactive association changes

Link commands use the loaded academic snapshot and local association metadata. They grant neither file access nor disclosure. A confirmed change checks the account, directory identity and effective records before replacing stored metadata. Inherited removal targets only the confirmed parent record. Successful mutations end file-enabled conversations.
