# MVP acceptance

**Open as of 2026-12-22.** The planned functionality through 4.3 is implemented. Final student acceptance is pending. Distribution and the student beta remain separate [roadmap](../roadmap.md) milestones.

## Verified baseline

Commit `7c9ba4c` passed build, vet, race tests, five offline PTY suites, four cross builds and [all eight CI jobs](https://github.com/Gatumbac/poliharness/actions/runs/51185243796). The local binary matched the clean source revision.

Microsoft TUI Test compared the menu, activities, filters, context picker and draft editor at six sizes from 120x40 to 32x12. The 60 temporary screenshots used monochrome synthetic fixtures. Model tests checked both palettes. Earlier Fedora/Herdr checks confirmed wheel movement, Shift selection and streaming. Live Canvas navigation and a separate general DeepSeek CLI query preceded the 4.3 fixes.

## Remaining checks

Start with A and E offline. Follow [terminal acceptance](../terminal-acceptance.md) and record the tested revision, environment, result and sanitized evidence for each row. Recheck any affected rows after fixes.

| Block | Student journey | Evidence still needed |
| --- | --- | --- |
| A | Move between the editor, menu and tasks | Check both themes in Herdr. Shrink and expand during context selection. Residual rows appeared in Microsoft TUI Test but were unconfirmed in synthetic tmux. |
| B | Find the next deadline and read the rubric | Verify real weekly and course lists, filters, instructions and a task with a rubric. Return to the same selection and scroll position. |
| C | Ask a question and switch tasks | Verify independent drafts, several turns, cancellation, reading during streaming and return to the original context after 4.3. |
| D | Review work against criteria | Verify canceling consent, scope limits, progress, report details, evidence, follow-up and reassessment with /report and /review. A real end-to-end report remains unverified. |
| E | Recover from failures | Simulate expiry, network loss, rejected access and late replies. Check that canceled sessions cannot reuse grants and that private data stays isolated. |
| F | Complete a typical week without guidance | Record the owner's usability verdict and any remaining blockers. |

Use isolated fixtures first. Obtain separate explicit owner authorization for each live Canvas or AI execution and retry. Confirm the exact academic or file scope before external disclosure. Keep credentials, private screenshots, prompts, responses and coursework out of logs, Git and project memory.

## Closure decision

Keep acceptance open until the journeys and security checks pass, critical and high findings are resolved, medium findings have a disposition, and the owner approves the tested revision. Track low-priority improvements separately. Record the final revision, CI result, remaining limitations and decision here, then reconcile the manual roadmap checks. No release is authorized by this checkpoint.
