# Canvas API at ESPOL — read reference

Public documentation snapshot, 2026-12-17. Start here for the [academic roadmap](../roadmap.md), then use the [data mapping and fixture plan](canvas-data-model.md). The catalogs below derive exclusively from public HTML. A separate personal read check is summarized below. The instance version is unknown.

## Personal read check — 2026-12-17

A limited single-account check returned HTTP 200 for active student courses, TODO, planner, assignment lists and one assignment detail. Only first pages were sampled. No response bodies, identifiers, course names or credentials are stored here. This does not establish access for other accounts or authorize multiuser distribution.

| Query | Observed shape | Implication for fixtures |
| --- | --- | --- |
| Courses with active student filters | String IDs, names, course codes and workflow states with the string-ID Accept header | Preserve opaque keys |
| TODO | No top-level `due_at`. Nested `assignment.due_at` was a string | Test deadline fallback |
| Planner | String `plannable_date` and nested `plannable.due_at`, object `submissions`, null `planner_override` | Keep agenda date distinct from due date |
| Assignment lists and detail with `include[]=submission` | String workflow state and submission timestamp, boolean missing and late flags, nullable assignment lock time | Test embedded submissions and null locks |
| Assignment detail | Description contained an HTML link | Treat destinations as untrusted. File access was not tested |

TODO, planner and some assignment lists advertised next pages. One list was empty. No assignment in the initial sample exposed `rubric`, `rubric_settings` or `use_rubric_for_grading`. Absence alone cannot establish a permissions issue.

### Follow-up with a known rubric

A targeted student GET to `/api/v1/courses/:course_id/assignments/:id` returned HTTP 200 with an embedded rubric, without query parameters or a separate rubric call. No submission data was requested. The response included:

- `use_rubric_for_grading` set to true and numeric assignment `points_possible`.
- `rubric_settings` with string ID and title, numeric points possible and boolean `hide_points` and `free_form_criterion_comments`.
- A `rubric` array with distinct string criterion IDs, short and long descriptions, fractional point values, boolean `criterion_use_range` and variable-length `ratings` arrays.
- Ratings with string IDs, descriptions, long descriptions and numeric points.

In this case criterion maxima summed to the assignment maximum. Do not enforce equality globally. No standalone rubric endpoint or rubric assessment access was tested.

### Follow-up on submission comments

A separate student GET to `/api/v1/courses/:course_id/assignments/:assignment_id/submissions/:user_id` with `include[]=submission_comments` returned HTTP 200. The numeric user path matched the connected student's own submission. The returned comment text and author name matched the UI after normalization. Converting `created_at` to `America/Guayaquil` reproduced the displayed date and minute.

The `submission_comments` array contained one object with string `id`, `author_id`, `author_name`, `comment` and `created_at`, null `edited_at` and integer `attempt`. The public field example omits `attempt`. One match does not establish author roles, completeness across attempts, attachment access or availability of inline document annotations.

### Follow-up on module-linked files

In a single student session, the course module list, module item sequence and specific course file metadata returned HTTP 200. The course file list returned HTTP 403 even with a one-item page. Its cause was not established. The specific file was a PDF with a folder reference and a URL. Neither user-specific hidden nor locked flags were set. That initial check stopped at metadata.

For a direct file link containing `module_item_id`, use the [item sequence](https://aulavirtual.espol.edu.ec/doc/api/modules.html#method.context_module_items_api.item_sequence) at `GET /api/v1/courses/:course_id/module_item_sequence?asset_type=ModuleItem&asset_id=:module_item_id`. Match `items[].current.id` to the module item, check type `File` and compare `current.content_id` with the file ID. This association was verified. Use `current.module_id` for module context. Never treat a denied listing as evidence that the course is empty. Do not enumerate IDs or bypass access controls.

### Course-specific file listing

A follow-up compared two courses using the same student token and identical GET requests under `/api/v1/courses/:course_id`. Both `/tabs` calls succeeded.

| Files entry in returned tabs | `/files?per_page=1` |
| --- | --- |
| Present with visibility `public` | HTTP 200 with one result |
| Absent | HTTP 403 with an authorization message and no explicit rate-limit signal |

Treat listing access as course-specific for the current user. Tab presence is a hint, not a permission check. The comparison does not isolate the exact course setting or establish anonymous access. A denied list must not disable file discovery in other courses. Keep explicitly linked resources subject to their own access checks.

### Single-file download and local extraction

A follow-up GET of the explicitly selected module PDF succeeded (HTTP 200, PDF media type, matching signature and byte count). Restrict requests to trusted HTTPS origins, bound the download and never log signed URLs. The earlier course listing denial did not prevent access to this particular linked resource.

The sample was an unencrypted slide deck. Poppler and PyMuPDF both recovered text on every page without OCR. All pages rendered locally. Some contained raster images and all included vector drawing operations, which can include decoration. Text presence alone cannot establish whether a diagram was understood. The temporary PDF was removed. No document content was sent to a model.

For future synthetic tests, preserve page numbers, flag image-heavy or text-sparse pages and distinguish text extraction from visual interpretation. Include a scanned page as a negative control. These local research tools are not runtime dependencies or a decision on Go PDF support.

## What the snapshot covers

The [ESPOL resource index](https://aulavirtual.espol.edu.ec/doc/api/all_resources.html) contains 715 method headings and 974 route declarations. A method can have several routes.

| HTTP verb | Declarations |
| --- | ---: |
| GET | 482 |
| POST | 201 |
| PUT | 176 |
| DELETE | 111 |
| PATCH | 4 |

- [GET catalog](canvas-reads.json) contains 482 rows across 126 resource labels, 481 distinct paths and 593 parameter occurrences. The two listings for `/api/v1/conversations/find_recipients` are intentional. Coverage includes administrative, SIS and LTI documentation. This is a lookup index, never a list of actions to expose to a model. GET alone guarantees neither safety nor access.
- [Field index](canvas-fields.json) contains 769 top-level field occurrences in 60 named object examples from selected academic pages. Use the page and model together as the key. Nested objects, informal examples and conditional rules require reading the source.
- Resolve `source` or `page` relative to `https://aulavirtual.espol.edu.ec/doc/api/`. The scope string identifies a documented OAuth scope. It does not establish a student's permissions. Parameter flags and choices only reflect explicit table markup. Empty parameter lists may refer to another method. Path variables, common pagination and prose constraints still apply.

For example, inspect assignment options locally from the repository root with Python 3:

```sh
python3 - <<'PY'
import json
from pathlib import Path

rows = json.loads(Path("docs/research/canvas-reads.json").read_text())
for row in rows:
    if row["resource"] == "Assignments":
        print(row["path"], [p["name"] for p in row["params"]])
PY
```

## Student workflows

All paths below are relative to `/api/v1`. In the tables, `C` abbreviates `/courses/:course_id` and `A` abbreviates `C/assignments/:assignment_id`. Treat each operation as a candidate for a future authorized adapter. Phase 2 uses synthetic sources only.

### Courses, tasks and week

| Need | GET and options | Decision |
| --- | --- | --- |
| [My courses](https://aulavirtual.espol.edu.ec/doc/api/courses.html#method.courses.index) | `/courses` with `enrollment_type=student`, `enrollment_state=active`, optional `include[]=term` | Use enrollment to select courses. Keep publication and enrollment state separate. |
| [Course assignments](https://aulavirtual.espol.edu.ec/doc/api/assignments.html#method.assignments_api.index) | `C/assignments` with `include[]=submission`, `order_by=due_at` | Baseline for task completeness. Preserve undated items. Test user-specific dates, applied by default via `override_assignment_dates`. |
| [Planner](https://aulavirtual.espol.edu.ec/doc/api/planner.html#method.planner.index) | `/planner/items` with `start_date`, `end_date`, `context_codes[]` | Candidate for the weekly agenda. Includes mixed item types and visibility overrides. Avoid `filter=new_activity` for a full week. |
| [Calendar](https://aulavirtual.espol.edu.ec/doc/api/calendar_events.html) | `/calendar_events` with date range, `context_codes[]` and `type` | Distinguish `event`, `assignment` and `sub_assignment`. Merge assignments by identity. Keep event start separate from deadlines. |
| [Dashboard](https://aulavirtual.espol.edu.ec/doc/api/users.html#method.users.todo_items) | `/users/self/todo`, `/users/self/todo_item_count`, `/users/self/upcoming_events` | Supplemental hints only. TODO is capped and counts consider only the first 100 items. A missing entry proves nothing about completion. |
| [Missing work](https://aulavirtual.espol.edu.ec/doc/api/users.html) | `/users/:user_id/missing_submissions` with `course_ids[]` | Restrict to the connected student. Check against explicit submission flags before presenting conflicts. |

Proposed query strategy: fetch courses once per command, select the requested courses and use paginated assignment lists with embedded submissions. Only fetch details when needed. Use the planner for time-window discovery and reconcile it with assignments. Label incomplete results when a source fails. Do not silently report an empty week.

### One assignment and its evidence

| Need | GET and options | Decision |
| --- | --- | --- |
| [Instructions](https://aulavirtual.espol.edu.ec/doc/api/assignments.html#method.assignments_api.show) | `C/assignments/:id` with optional `include[]=submission` | Start here. Inspect HTML instructions, locks, submission types and embedded rubric. |
| [Rubric](https://aulavirtual.espol.edu.ec/doc/api/rubrics.html) | `C/rubrics/:id` or `C/rubrics` | Use only a confirmed association and accessible rubric. The assignment ID is not a rubric ID. Avoid broad assessment queries. |
| [Own submission](https://aulavirtual.espol.edu.ec/doc/api/submissions.html#method.submissions_api.show) | `A/submissions/:user_id` | Confirm the current-user identifier before use. Opt into `include[]=submission_comments`, `submission_history` or `rubric_assessment` only when requested. |
| [Course modules](https://aulavirtual.espol.edu.ec/doc/api/modules.html) | `C/modules` with `include[]=items` and `include[]=content_details` | Inline items may be omitted. Follow `C/modules/:module_id/items` for the relevant module when needed. |
| [Pages](https://aulavirtual.espol.edu.ec/doc/api/pages.html) | `C/pages/:url_or_id` | Resolve an explicitly related page and sanitize its HTML. |
| [Files](https://aulavirtual.espol.edu.ec/doc/api/files.html) | `C/files/:id`, `C/files`, `/folders/:id/files` | Prefer metadata for an explicitly linked file. Listing a course does not establish relevance to an assignment. |

A submission assessment describes feedback on an attempt. An assignment rubric describes expectations. Use the latter for a pre-submission review. Never turn a missing assessment into a missing requirement.

### Additional candidates

- [Announcements](https://aulavirtual.espol.edu.ec/doc/api/announcements.html) — `/announcements` with `context_codes[]=course_<id>`, `start_date` and `end_date`. Retain source and publication time. Flag deadline conflicts instead of silently replacing dates.
- [Discussion topics](https://aulavirtual.espol.edu.ec/doc/api/discussion_topics.html) and [quizzes](https://aulavirtual.espol.edu.ec/doc/api/quizzes.html) — `C/discussion_topics` and `C/quizzes`. Link graded items to assignments. Avoid collecting classmates' responses or assessment questions.
- [Assignment groups](https://aulavirtual.espol.edu.ec/doc/api/assignment_groups.html) and [enrollments](https://aulavirtual.espol.edu.ec/doc/api/enrollments.html) — `C/assignment_groups` and `/users/:user_id/enrollments`. Only calculate scores when group weights, exclusions, grading periods and rules are available.
- [Smart Search](https://aulavirtual.espol.edu.ec/doc/api/smart_search.html) — `C/smartsearch` with `q` and optional `filter[]`. A discovery candidate only. Feature availability and student visibility remain unverified.

## Transport rules for the future adapter

1. [Representation](https://aulavirtual.espol.edu.ec/doc/api/index.html) — request `Accept: application/json+canvas-string-ids`. Keep IDs opaque even if received as JSON numbers. Parse ISO 8601 timestamps before conversion to the selected time zone.
2. [Pagination](https://aulavirtual.espol.edu.ec/doc/api/file.pagination.html) — default page size is 10 with an unspecified maximum. Follow opaque `rel="next"` links until absent. Read headers case-insensitively. Never rely on `last` or page length. Validate HTTPS origin and path before forwarding authorization. Bound page count and detect cycles.
3. [Throttling](https://aulavirtual.espol.edu.ec/doc/api/file.throttling.html) — ESPOL documents HTTP 403 for rate exhaustion. Distinguish an explicit rate-limit signal from denied access. Observe `X-Request-Cost` and optional `X-Rate-Limit-Remaining`. Start sequentially. Back off with bounded, cancellable retries only for transient reads. Never retry a generic authorization failure as a quota error.
4. [Authentication](canvas-authentication.md) — handle expired access separately from insufficient permission. Do not transmit bearer credentials through query strings, arbitrary links or model inputs. Follow the [security policy](../security.md).

## Reproducing this snapshot

The temporary Python extraction used public HTML only. Index SHA-256: `883caed4ea1aab75e80824affc1993a891147a0002c3aa9f4984eca0a195d734`.

1. Fetch `all_resources.html` and the linked documentation pages below without cookies. Read `index.html`, `file.pagination.html` and `file.throttling.html` for shared behavior.
2. For each `h2.api_method_name` read `data-subtopic` and `name`. Within its method container enumerate `h3.endpoint` elements in order, count each verb and keep each GET. Pair it with the following `code.scope`. Preserve duplicates.
3. Extract `tr.request-param` cells for name, flag and type, with explicit `code.enum` choices. Point to a matching named anchor on a selected page or fall back to the combined index.
4. Selected page stems: `announcements`, `assignment_groups`, `assignments`, `calendar_events`, `courses`, `discussion_topics`, `enrollments`, `files`, `groups`, `modules`, `pages`, `planner`, `quizzes`, `rubrics`, `smart_search`, `submissions`, `users`. In page order sorted by filename, find named object headings and collect quoted keys at two-space indentation from the next example. Inspect changes in formatting before treating a diff as a schema change.
5. Compare counts, verify every scope against its route and review changed fields manually. Retain only structural metadata and engineering notes. Never store student responses or a raw HTML mirror.

### Offline pagination contract

Follow validated next links on the same collection path. Reject incomplete results, cycles and collections exceeding 50 pages, 5,000 items or 32 MiB. These are local limits, not observed server limits.

### Offline coursework acceptance

The local TLS reader implements CourseReader and AssignmentReader. Consumer tests inject it into the CLI and academic snapshot loader. The executable supports read-only individual access and demo coursework. Embedded submissions now distinguish pending work, resubmission requests, excused activities and submitted attempts. Missing evidence stays unknown. Recheck effective dates and access in separately authorized individual acceptance.

### Embedded rubric reads

Canvas detail and rubric share one assignment response. No independent rubric lookup follows an omitted rubric. Missing criteria with a positive grading flag or settings are unavailable. An assignment-level 403 remains an assignment error. No separate rubric restriction marker has been confirmed. Hidden numeric fields are discarded during normalization.
