# MVP acceptance

**Open as of 2026-12-22.** The planned functionality through 4.3 is implemented. Final student acceptance is pending. Distribution and the student beta remain separate [roadmap](../roadmap.md) milestones.

## Verified baseline

Commit `7c9ba4c` passed build, vet, race tests, five offline PTY suites, four cross builds and [all eight CI jobs](https://github.com/Gatumbac/poliharness/actions/runs/51185243796). The local binary matched the clean source revision.

Microsoft TUI Test compared the menu, activities, filters, context picker and draft editor at six sizes from 120x40 to 32x12. The 60 temporary screenshots used monochrome synthetic fixtures. Model tests checked both palettes. Earlier Fedora/Herdr checks confirmed wheel movement, Shift selection and streaming. Live Canvas navigation and a separate general DeepSeek CLI query preceded the 4.3 fixes.

## Acceptance run on 2026-12-22

Linux amd64, clean binary at `7c9ba4c`, test fixtures built at `1098677` ([CI passed 8/8](https://github.com/Gatumbac/poliharness/actions/runs/51186840198)).

- A, medium, emulator-specific so far. Microsoft TUI Test 0.1.2 drove synthetic onboarding, menu, activities, filters and context selection at 120x40, 100x30, 80x24, 60x20, 40x16 and 32x12. The compact picker kept search, cancellation and navigation visible. Expand to 120x40 and press Esc. Five smaller starting sizes showed stale rows above Home. The unchanged 120x40 control looked clean. A separate tmux 120x40 to 32x12 to 120x40 check returned to the editor without stale picker labels. Repeat in both Herdr themes before changing redraw behavior. Captures were monochrome.
- B, partial. One authorized Canvas task listing returned exit 0. No academic content was used in the folder test. Listing success does not establish rubric access or navigation continuity.
- E, partial. Offline onboarding and conversation PTYs passed. A focused Go run passed 39 top-level tests including expired and late reads, access loss, transport retries and revocation. Separate workspace, consent, review, tools and TUI checks passed for selected scope and evidence cases. Still verify recovery in a connected student journey with simulated outages.

### Standalone folder

Use a fresh directory with only `proposal.md`. Put an objective on line one and omit sample size. Run `poli review --local` from that directory. Check provider, project and scope before consent. Expect an objective supported by line one and no credit for numeric sample size. For a separately authorized reassessment, add a sample size on line two, run `/review` and check updated citations. Separately test refusing access and switching to an academic task without inheriting the previous grant.

Two individually authorized DeepSeek sessions used only this synthetic project. The first check established topic and file mentions only. The second verified one of two requirements satisfied, the objective satisfied, sample size pending and line one cited for both. The CLI returned to the conversation prompt. This does not establish reassessment or real coursework quality.

### Linked folder with a live rubric

D, partial. One authorized CLI assessment used a real Canvas rubric and DeepSeek with a synthetic draft in a separate directory. The link scoped access to one Markdown file. The report covered all four criteria, cited the file five times, displayed the estimate field and returned to the conversation prompt. This verifies report generation only. Check citation accuracy, the interactive report, follow-up and reassessment separately. No submission was changed.

### Linked review navigation

High severity. Home showed a current task while `/review` opened the full catalog. Choosing the folder requested manual instructions. A regression test with over 200 activities failed before the fix and now opens consent without generation. Synthetic plain and inline PTYs verify a scoped link and cancellation. Microsoft TUI Test 0.1.2 showed the combined option at all six baseline sizes. The owner reported checking the shortcut. A separately authorized live run at `8259daf` ([CI 8/8](https://github.com/Gatumbac/poliharness/actions/runs/51195542794)) used Microsoft TUI Test at 150x55 on Linux with Canvas and DeepSeek. Home opened evaluation consent directly through `/review`. The displayed scope contained only the synthetic draft. Combined consent produced a report. Opening `/report`, inspecting all four rubric details and returning to chat with Esc succeeded. Six displayed citation ranges were within the file. This checks navigation and range bounds. It does not establish grading accuracy, follow-up or reassessment.

### Same-session reassessment

A separate authorized run at `8259daf` used real Canvas criteria and DeepSeek with a synthetic file. Initial review, follow-up, append-only editing and reassessment completed in one interactive session. The second report cited added lines and recognized partial progress. The draft table separators were normalized after the assessment without another provider call.

Medium, open. One previously satisfied criterion became undetermined even though the original text remained intact. This observation alone does not establish which judgment was correct. A fixed synthetic rubric preserved a satisfied finding after an append. An explicit unknown finding retained its two valid citations, while an invalid range produced a fallback with no citations. The changed live criterion retained citations, ruling out the rejection fallback for that criterion. The specific reason for the provider decision and its correctness remain unverified. Do not assume that additional text must improve every result.

The documentation checkpoint [2ce9b8d](https://github.com/Gatumbac/poliharness/actions/runs/51197237821) failed native terminal acceptance on Darwin arm64. The linked cancellation PTY timed out waiting for process exit. The previous scope badge can appear before input is accepted. A model test reproduced that timing window. The PTY now waits for the editor before sending the exit command. The failed run did not capture the exact frame.

### Academic navigation and conversation at `76a8761`

- B. Live Canvas in Microsoft TUI Test at 145x46 showed upcoming and overdue work. Applied and reset the pending filter in a course, opened instructions and a rubric and returned to the same selected task. Full terminal frames differed. A separate synthetic long-list check restored identical focus, scroll and rendered content. Exact live viewport restoration and the nearest deadline remain unconfirmed.
- C. A general DeepSeek conversation recalled a synthetic code on turn two. A third response streamed before Page Up and cancellation. The editor returned. Switching between two academic contexts and back left access unauthorized. No coursework or files were included in the provider session. Independent drafts and streaming scroll position passed offline.

## Remaining checks

Start with A and E offline. Follow [terminal acceptance](../terminal-acceptance.md) and record the tested revision, environment, result and sanitized evidence for each row. Recheck any affected rows after fixes.

| Block | Student journey | Evidence still needed |
| --- | --- | --- |
| A | Move between the editor, menu and tasks | Check both themes in Herdr. Shrink and expand during context selection. Residual rows appeared in Microsoft TUI Test but were unconfirmed in synthetic tmux. |
| B | Find the next deadline and read the rubric | Verify real weekly and course lists, filters, instructions and a task with a rubric. Return to the same selection and scroll position. |
| C | Ask a question and switch tasks | Verify independent drafts, several turns, cancellation, reading during streaming and return to the original context after 4.3. |
| D | Review work against criteria | Verify canceling consent, scope limits, progress, report details, evidence, follow-up and reassessment with /report and /review. The linked live report and detail navigation passed. Live follow-up and reassessment ran. Resolve the consistency finding below before sign-off. |
| E | Recover from failures | Simulate expiry, network loss, rejected access and late replies. Check that canceled sessions cannot reuse grants and that private data stays isolated. |
| F | Complete a typical week without guidance | Record the owner's usability verdict and any remaining blockers. |

Use isolated fixtures first. Obtain separate explicit owner authorization for each live Canvas or AI execution and retry. Confirm the exact academic or file scope before external disclosure. Keep credentials, private screenshots, prompts, responses and coursework out of logs, Git and project memory.

## Closure decision

Keep acceptance open until the journeys and security checks pass, critical and high findings are resolved, medium findings have a disposition, and the owner approves the tested revision. Track low-priority improvements separately. Record the final revision, CI result, remaining limitations and decision here, then reconcile the manual roadmap checks. No release is authorized by this checkpoint.
