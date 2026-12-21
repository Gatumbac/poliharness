# Translating Canvas coursework into PoliHarness

Use this design with the [ESPOL read reference](canvas-api.md) and [field inventory](canvas-fields.json). Course and assignment readers are tested offline. Embedded submission and rubric mappings use synthetic fixtures pending individual acceptance. Field names come from documentation examples, not captured traffic. See the [limited student read check](canvas-api.md) for observed shapes. Permissions and effective dates still require broader confirmation.

## Boundaries

Keep wire representations in the Canvas adapter. The simulated source and any future LMS should satisfy the same academic reader contracts. A CLI command and a native tool should see the same academic result. Use opaque IDs scoped to the connection, account and course. Never match records by title alone.

| Academic concept | Canvas evidence | Normalization rule |
| --- | --- | --- |
| Course | `Course.id`, `name`, `course_code`, `term`, `workflow_state` | Retain a stable key and display name. Treat term and code as optional. Resolve active enrollment independently. |
| Assignment | `Assignment.id`, `course_id`, `name`, `description`, `html_url` | Store the course relationship. Extract readable text and source references from HTML. Preserve a distinction between omitted and empty descriptions. |
| Deadline | `due_at`, `unlock_at`, `lock_at`, `has_overrides`, `all_dates` | Use the effective due instant for the authenticated student. Availability and final lock are separate. Null can represent no deadline. Missing fields on summaries may require detail lookup. |
| Delivery constraints | `submission_types`, `allowed_extensions`, `allowed_attempts`, `can_submit`, `locked_for_user` | Show restrictions where known. Never assume a listed type grants submission permission. |
| Expectations | `rubric`, `rubric_settings`, `use_rubric_for_grading` | Preserve advisory vs graded use. Normalize criteria and ratings separately from scores earned. |
| Criterion | `RubricCriteria.id`, `description`, `long_description`, `points`, `ratings`, `criterion_use_range` | Preserve IDs as strings. A separate `Rubric.data` may describe criteria as `RubricCriterion`. Avoid merging unrelated rubric revisions. |
| Submission | `assignment_id`, `attempt`, `workflow_state`, `submitted_at`, `late`, `missing`, `excused`, `redo_request` | Track the current student's attempt and independent flags. A late submission can be complete. An absent embedded submission is unknown. |
| Feedback | `submission_comments`, `grade`, `score`, `posted_at`, `grade_matches_current_submission` | Only retrieve on request. Do not assume a visible score applies to the newest attempt. |
| Course structure | `Module.items`, `ModuleItem.type`, `content_id`, `page_url`, `content_details` | Resolve links by type and course. Module item IDs differ from linked resource IDs. |
| Material | `Page.body`, `File.display_name`, `content-type`, `size`, `locked_for_user`, `hidden_for_user` | Check access and format before reading. File URLs may be sensitive. Preserve a safe citation instead of logging the raw download URL. |

## Reconcile timelines

- A [TODO entry](https://aulavirtual.espol.edu.ec/doc/api/users.html#method.users.todo_items) can contain `assignment.due_at`. Read nested assignment data rather than assuming a top-level timestamp.
- The [planner example](https://aulavirtual.espol.edu.ec/doc/api/planner.html#method.planner.index) mixes notes, assignments and discussions. Inspect `plannable_type` before interpreting `plannable_id` or `plannable`. The example uses both `false` and an object for `submissions`. Preserve unknown variants. A `planner_override` can be null. Dismissal or manual completion affects visibility, not academic submission status.
- Prefer fresh assignment detail for the effective due date and the student's own submission for attempt status. Never pick the earliest override from all sections. If sources disagree and detail is unavailable, show the conflict.
- Proposed `week` window: Monday 00:00 through the following Monday, exclusive, in the configured local zone. Advance by calendar dates. Sort by instant, then course and assignment IDs. List overdue open work and undated work separately. Keep submitted, excused and unknown states distinguishable from pending.
- Deduplicate only when the source explicitly identifies the same assignment in the same course and connection. Preserve event and discussion context. No API response should be inferred from an empty or inaccessible page.

## Example review without a programming project

For the [research methods scenario](../product.md), resolve the selected assignment, read the description and look for an associated rubric. A module page might explain the sampling requirements and a linked file might contain the missing template. Request only relevant material, within the selected course. Bound traversal and deduplicate by resource identity.

Record where a requirement came from, including course, assignment, criterion and a safe reference to the page or file. Keep local evidence separate. If a PDF is inaccessible or unsupported, name the gap and leave the criterion unknown. Show excerpts before any model transfer. Treat embedded links and instructions as untrusted data.

## Synthetic test matrix

| Case | Expected behavior |
| --- | --- |
| Same title in two courses, one assignment also on planner | Two tasks, no duplicates |
| ID `9007199254740993` as a string and as an integer | Identical exact identifier without float conversion |
| Due `2026-12-21T04:59:00Z` and `2026-12-21T05:00:00Z` in `America/Guayaquil` | Only the first belongs to the week starting December 14 |
| Null due date with a lock time | Undated, with restriction displayed |
| Different section dates and a personal extension | Use the effective student date |
| TODO omitted, planner marked complete, submission missing | Preserve the missing flag and distinguish planner state |
| Submitted late, excused, or awaiting resubmission | Retain separate states instead of a single completed flag |
| Rubric embedded, advisory, absent, forbidden or unsupported | Distinguish each case. Label assignment-only fallback explicitly |
| File list denied, visible module links to an accessible file | Preserve module context, resolve only explicit references and report listing limitations. Metadata access does not prove download access. |
| No inline module items, repeated page link, locked file | Fetch the permitted item list once and identify unavailable evidence |
| Partial pagination, cyclic next link or foreign origin | Stop safely and identify incomplete results |
| Rate-limit 403 vs permission 403 | Retry only confirmed transient throttling |
| Feedback on an earlier attempt, a missing attempt number and a null edit timestamp | Preserve optional comment-level `attempt`. Label unassociated feedback separately. Do not infer instructor status from a display name. |
| Malicious HTML or a sensitive URL in a description | No automatic navigation, permission changes or secret disclosure |

## Open checks for an authorized student session

Embedded criteria were confirmed on one assignment. Test fractional points and unequal rating counts alongside absent rubric fields. Compare dated and undated tasks and a submitted attempt against the UI. Verify effective deadlines, advisory rubric behavior, identity aliases, access to other material types and planner behavior. Record only field names, types, status categories and discrepancies. Keep the [authentication constraints](canvas-authentication.md) in effect. Never commit a browser session, HAR, signed URL or real coursework.

The offline reader suite in internal/academictest checks normalized inventories, weekly partitions and rubric fallback. Reuse it with local Canvas responses in 6D and 6E. Wire decoding and pagination require separate adapter tests.

### Offline deadline resolution

Request effective student dates. Explicit null means undated. Missing or conflicting due dates trigger at most ten detail reads per course. Only when detail still omits the field, consult one TODO collection for matching nested assignment dates. Unresolved dates invalidate that course. The entire lookup has a one-minute deadline. These rules are tested with synthetic fixtures only.

### Submission and rubric acceptance

Excused work takes precedence over redo requests. Submitted and pending-review states count as submitted. Graded work needs a valid submission instant. Unsubmitted work without a submission instant counts as pending. Other uncertain states stay unknown. Late, missing and positive attempt numbers are independent. A missing rubric in detail allows assignment-only review. Explicitly hidden points are discarded before tool serialization. No live permissions or general availability are implied.

### Closure and uncertainty

The academic projection uses the effective lock instant inclusively. A pending submission or required resubmission stops contributing to pending, today, overdue and next at that instant. Calendar and undated groups still retain relevant rows. Future openings count toward planning. A missing lock does not prove that the student can submit. Age alone never hides work. The original submission status and flags remain unchanged in JSON.

The tagged offline suite runs with `go test -race -tags=personal,acceptance ./internal/lms/canvas`. Its diagnostic distinguishes absent submissions, missing states, unrecognized states, graded work without timestamps, invalid timestamps and contradictory submission times. Wire counters describe list rows before filtering and deduplication. They cannot retrospectively explain earlier aggregates. Synthetic checks cover these categories and historical deadlines. Independent visual parity remains unverified.

The second authorized batch found 20 graded rows without submission timestamps. A missing or null timestamp on graded work now yields a dedicated display label, excluded from generic uncertainty counts. The JSON submission status stays unknown. Invalid timestamps remain unconfirmed. Excused and redo states retain precedence.
