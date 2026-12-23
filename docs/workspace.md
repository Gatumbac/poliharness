# Secure workspace

A workspace is a local directory. A link identifies one assignment in one workspace. Each link has its own optional scope. A semester project can have several milestones across courses, and a single milestone can span several repositories.

```mermaid
erDiagram
    WORKSPACE ||--o{ LINK : contains
    COURSE ||--o{ ASSIGNMENT : contains
    ASSIGNMENT ||--o{ LINK : references
    LINK ||--o{ SCOPE : restricts
```

## Direct commands

From a synthetic project with an existing src directory and README.md, run:

```sh
poli link --course programming --id inventory-01 --scope src --scope README.md
poli link --course programming --id tests
poli status --json
poli link --course programming --id tests --scope src --replace
poli unlink --course programming --id tests
```

All three commands accept `--json`. Link and unlink act on the exact current directory. Link checks the assignment through the active academic reader. Repeating the same link is safe. Changing scopes requires an explicit replacement. Each replacement supplies the entire new scope list. Omitting scopes removes prior read authorization. Unlink skips assignment lookup. Connected commands restore the selected account before resolving its links. Individual builds support ESPOL and demo coursework. Campus review requires separate conversation approval. A link alone grants no access. All three commands accept `--source`.

When opening a conversation, the selected activity defaults to task-only access. Adding files requires choosing the combined context and authorizing the displayed scope. Without an academic source, local conversation resolves restrictions across sources and strips academic identity before generation. A temporary conversation never persists a link. A task without a matching link may use a temporary folder only when there are no conflicting associations. Otherwise choose coursework alone or explicitly link that task. Removing or changing the selected link invalidates the reader on the next authorization check.

The interactive demo panel uses the same nearest-root lookup. A single resolved task can appear on the dashboard. Starting academic chat still requires an explicit selection. Several links require selection or an explicit decision to continue without one. Esc dismisses the selector. Reopen it from home to change the session choice. Unavailable entries still count toward ambiguity. No selection updates stored links or grants file access.

Status resolves the nearest linked directory from the current location upward for the active source and account. It reports inherited context, paths, scopes, IDs and available task titles. It preserves unavailable links and never reads project content. Treat this output as private. No matches produce an empty list. A nested workspace wins over its parent. Permissions never merge.

## Storage

On Linux and macOS the application stores version 1 JSON in poliharness/links.json beneath the Go user configuration directory. Keep this directory outside your project. Each record includes a canonical path, device and inode identity, source, account, course, assignment and relative scopes. The demo uses the fixed demo source and account. Future connections must include the trusted instance in source identity.

The store uses private permissions, advisory directory locking and atomic file replacement. Invalid data blocks updates. Preserve a backup before repairing a damaged file. Unlink before moving a project, then link at its new location. Old paths are not automatically migrated. A detected identity change blocks reads until the link is replaced. Filesystem identity can be reused and is not proof of ownership.

## Local access

An explicit scope grants local access for requested operations at the linked root. Repeat the flag for individual files and directories. A dot selects the entire permitted tree. Absolute paths, parent traversal, missing targets and symlinks are rejected. There is no glob expansion by Poli.

An empty scope list records only the association. Opening a reader then requires explicit confirmation of the permitted tree. Inherited contexts always require confirmation. Only the nearest workspace is selected. Future review will require explicit selection of any additional repositories and confirmation for each applicable root.

The internal reader uses Go os.Root, checks path components and file identity, and rejects device changes, special files and multiply linked regular files. It skips repository metadata, common dependency and build directories, common credential names and selected unsupported formats. Reads reject invalid UTF-8, NUL bytes and recognizable secret patterns. These checks are conservative heuristics. Use narrow scopes in trusted local projects. They cannot detect every secret, same-device bind mount or concurrent hostile filesystem change.

## Temporary readers

An unlinked folder requires explicit local approval even for a single command. Opening it never writes an association. Without an academic account, the local workspace service checks the nearest links across sources. Existing restrictions still apply. Select one scope when several apply. Local choices show relative scope labels without course, assignment or student identifiers. Academic status requires a bound identity. Temporary readers use the same exclusions and limits as persistent associations.

## Evidence and disclosure

The internal API lists paths, reads text and inclusive one-based line ranges, and searches literal text by sorted relative path and line number. Evidence retains workspace identity internally. Search caps each file at 256 KiB and each search at 2 MiB, with up to 100 files, 5,000 directory entries, 12 levels below selected scopes and 50 matches. A partial result cannot establish absence. Individual reads fail closed on unsupported input.

Interactive review can share authorized excerpts. Direct workspace commands remain offline. The transfer guard passes an immutable destination and payload to a cancellable sender. Session approval covers fresh reads and new files within the same effective scopes. One explicit decision can authorize both local reads and external disclosure. Check each capability independently. A directory metadata preview grants neither capability. Additional repositories require a fresh session. The session binds one authorized reader for its lifetime.

## Acceptance checks

Use temporary directories and isolated user configuration. Verify two tasks in one folder, one task in two folders, nearest-root resolution, scoped reads, selective unlink and persistence. Exercise corrupt stores, concurrent updates, denied paths, oversized files, incomplete search, refusal and cancellation. Confirm the project tree stays unchanged and no model is initialized.

TestInheritedCollidingScopes verifies that identical course and assignment IDs in different accounts retain separate inherited file scopes. Changing academic access discards active readers and leaves stored links and personal files intact.

## Interactive links

From Home, use /link to select a loaded activity by course or title. With an academic source and no configured model, type / to open the link commands. Plain mode accepts the same commands and numbered choices. Temporary previews cannot change links.

Confirming creates a metadata-only link in the launch directory. A nested link hides inherited links. Repeating /link preserves an existing association unless you explicitly remove its saved scopes. Existing scoped links keep their limits until then. In a new conversation, choose activity only or authorize the permitted folder tree for that session. The interactive editor has no individual path selection.

/links lists the nearest associations for the current account. /unlink removes one confirmed association, including unavailable activities. For inherited records the confirmation identifies the parent and warns about other subfolders. Removing the last direct record restores nearest-parent resolution. Successful changes close conversations with file access. Other chats stay open.
