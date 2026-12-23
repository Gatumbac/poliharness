# Terminal acceptance

[Run 50442896172](https://github.com/Gatumbac/poliharness/actions/runs/50442896172) at 909406c passed native tests, all five PTYs per host and CGO-free smoke tests on Linux amd64, Linux arm64, macOS Intel and macOS Apple Silicon. Cross builds, quality and security passed. The [final 5I.9 run](https://github.com/Gatumbac/poliharness/actions/runs/50443192982) at `40c1b46` confirmed these results. Phase 5 is complete. Human accessibility testing remains pending.

## Document acceptance

The coursework PTY exercises first use, both embedded documents, exit without acceptance, interactive acceptance, subsequent access and version renewal in a temporary home. Other suites use an isolated current record when testing later workflows. The public binary check verifies restricted commands before installing that fixture.

## Reproduce

Use Go from go.mod and Python 3.11 or later. Keep TMPDIR outside Git trees and use a physical path. The PTY helper checks the temporary root and tries /var/tmp when needed. Private configuration checks remain enabled. Do not enable provider integration tests.

```sh
go build ./...
go vet ./...
go test -race -cover ./...
go mod verify
govulncheck ./...
go test -race -count=10 ./internal/tui -run 'Cancellation|Interrupted|ResizePending|Grapheme'
go test -race -count=10 ./internal/interaction ./internal/tui ./internal/cli ./internal/lms/canvas -run 'Lifecycle|AcademicSession|TemporaryRevision|UnreadableAcademic|CampusCachedRevision|CampusLatePanel|CanceledAndStalePanel|LastCourseConflict|OfflineAcademicJourney'
go test ./internal/tui -run '^$' -bench . -benchmem -count=5
out=$(mktemp -d)
go build -o "$out/poli" ./cmd/poli
go test -c -o "$out/tui.test" ./internal/tui
go test -c -o "$out/cli.test" ./cmd/poli
python3 -B scripts/check-public-campus.py "$out/poli"
python3 -B scripts/check-academic.py "$out/cli.test"
for suite in terminal coursework; do
    python3 -B "scripts/check-$suite.py" "$out/poli" || exit 1
done
for suite in onboarding conversation review; do
    python3 -B "scripts/check-$suite.py" "$out/tui.test" || exit 1
done
for os in linux darwin; do
    for arch in amd64 arm64; do
        CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -buildvcs=false -o "$out/$os-$arch" ./cmd/poli || exit 1
    done
done
```

The first two suites use production dispatch. The other three use synthetic providers in the test executable. Check both modes, rejected authorization, session reset, proposal-01 and inventory-01, report navigation and reassessment. Authentication signal probes stop before submitting any key. SIGINT and SIGTERM must restore visible and hidden prompts and exit with 130 and 143. A typed control key follows the active screen's binding.

## Pre-distribution conversation checks

Offline fixtures cover editor sizing, Unicode drafts, cursor visibility, role separation, grouped activity, color fallbacks and reference contrast. Manual acceptance remains pending. Compare empty and multiline drafts, Tab round trips, submission, cancellation, tool activity, streaming, final replies and several turns on light and dark terminals. Resize from 120x40 through 80x24 and 40x16 to 32x12. Verify the insertion point stays visible, inactive screens show no editable prompt, and speaker labels remain distinct with NO_COLOR and plain output.

## Context and navigation checks

Verify the model and scope remain below the editor when paging through long conversations. Compare pending permission, activity only, activity with files and local folder sessions. Check the full consent text remains reachable after resizing. Confirm the main menu retains scope, academic lists expose refresh, filters expose group navigation, and search shows an empty-result recovery hint. Verify fixed credential masking with synthetic input only. Compare light, dark, limited color and linear output.

## Manual release checks

Record each result in the [Phase 7 checklist](roadmap.md#phase-7--p1--distribution) before publishing the first binary. Use synthetic data and the offline harness for consent prompts.

On a native Mac repeat the commands with an isolated home. Confirm the application support directory, permissions, resize during pending operations and terminal restoration in Terminal.app. With VoiceOver, navigate the numbered plain menus, read consent through the final choice, cancel and return to the panel. Repeat with an available Linux screen reader. Record OS, architecture, terminal and results separately. Never record private transcripts.

## Linux amd64 observations

Compared b43af99 with the 5I production code using the same CGO-disabled build without VCS metadata. One warm-up and 30 alternating launches per binary. Times are median / p95 in milliseconds. The monochrome 80x24 PTY waited for PoliHarness and sent Ctrl+C without emulator query replies.

| Measurement | 5H | 5I |
|---|---:|---:|
| Help | 8.49 / 9.54 | 8.72 / 10.22 |
| Version | 7.41 / 10.71 | 6.78 / 9.41 |
| Tasks JSON | 6.97 / 9.64 | 7.15 / 9.59 |
| First content | 28.19 / 31.85 | 28.14 / 31.01 |
| Exit | 505.27 / 506.61 | 505.39 / 505.97 |
| Maximum child RSS (KiB) | 13,600 | 13,600 |
| Bytes | 13,598,239 | 13,598,965 |

Five 100 ms samples showed composer and criterion navigation medians increasing from 49.24 to 59.08 and 101.14 to 121.36 microseconds. Five longer 500 ms candidate samples gave 45.49 and 97.29 microseconds with unchanged allocation counts (40 and 49). Timing varies with host load. Session creation, synthetic approval, reply and reset took 67.92 microseconds and 94 allocations per cycle. These are allocation measurements, not retained heap measurements.

All five PTYs and existing golden fixtures passed. The race-enabled coverage run measured 75.4% of TUI statements. Pending approval cancellation exercises 20 resize and shutdown cycles, checks explicit worker completion and rejects stale results. This does not establish a process-wide descriptor or heap leak guarantee.

## Continuous integration

[CI](https://github.com/Gatumbac/poliharness/actions/workflows/ci.yml) runs on main pushes, pull requests targeting main, manual dispatch and a daily schedule at 08:17 UTC. The public repository guard applies to automatic runs. CI result checks the selection and requires every selected job to succeed. Concurrency groups separate fast and full checks by event, ref, job and target. Documentation and web pushes leave earlier Go jobs running. No branch policy is changed.

- Changes confined to docs/, root Markdown or web/ skip Go jobs. Azure deployment listens only to web/ changes.
- Academic, agent, demo, LMS, provider, review and tool changes run quality, vulnerability scanning, cross-builds and native Linux amd64 race and terminal checks. The quality job covers Linux amd64 build and vet.
- Other changes, including platform code, Go module files, scripts and workflows, run all four native targets with coverage and repeated tests. Manual and scheduled runs always select this mode. Missing diff history falls back to the full matrix.

Native jobs cache Go modules and build outputs using go.mod and go.sum. Run `python3 scripts/check-ci-scope.py` to check routing. Compare the separate race, repetition, fixture and terminal steps between cold and warm runs.

Use the go.mod toolchain (Go 1.26.12) and Python 3.13 to reproduce CI. Each native job checks its host architecture, builds with the race detector for tests and runs the seven PTY suites. It separately smoke-tests version, help and the public campus boundary with CGO disabled. Four parallel Linux jobs cross-build one target each. They use -trimpath and report binary sizes without uploading binaries. Benchmarks remain local.

The first [run](https://github.com/Gatumbac/poliharness/actions/runs/50442020338) exposed vulnerable standard library calls with Go 1.26.0 and a Darwin terminal restoration discrepancy. Keep security checks enabled and use the patched toolchain.

### Session lifetime

Run `go test -count=1 -v ./internal/tui -run 'TestSessionLifetime|TestHistoryExhaustion'` in isolation for measurements. After warming the Go runtime poller, ten standalone repetitions on Linux amd64 retained seven descriptors and two goroutines at each checkpoint across 20,000 cycles. Peak RSS reached 17,240 KiB. Post-GC heap went from 335,128 to 378,504 bytes. A separate history exhaustion check requires a new authorization after reaching the budget. These checks cover the scripted workload only.

The Darwin PTY comparison ignores only PENDIN, a transient request to reprocess input. It still verifies echo, canonical mode, signal processing, control bytes and speeds. The harness drains output while awaiting exit to avoid backpressure during colored redraws. Inline reassessment matches the changed suffix because incremental rendering can retain part of the prior line. Plain output still requires the full phrase.

The academic suite checks CLI login followed by plain onboarding and separate CLI queries in the same isolated home. The onboarding suite exercises interrupted verification, explicit plaintext consent, restart and secret containment in both terminal modes. The synthetic authenticator exists only in test binaries.

The onboarding PTY checks automatic connected home loading, manual refresh and interruption of a blocked course query in both modes. Deterministic panel tests count course reads across deadline and day changes, preview, outage, retry and permission loss. General chat tests use a synthetic linked title to detect unintended disclosure.

Run TestCampusCachedRevision, TestConnectedLocalIsolation and TestConnectedRetryIsolation with the panel suite. Exercise external deletion while browsing and previewing demo, independent local conversations and both attempts of a scripted 503 retry. TestCollidingCampusOutput checks the same course and assignment IDs across successive synthetic accounts in text and JSON.

## Phase 6F offline acceptance

The academic PTY drives the command dispatcher across processes. The onboarding PTY exercises both interactive modes. The TLS journey uses a loopback server, a private temporary store and the Canvas adapter. The public binary has no injected authenticator. Reproduce the CGO-free boundary separately with `CGO_ENABLED=0 go build -o "$out/static-poli" ./cmd/poli` and `python3 -B scripts/check-public-campus.py "$out/static-poli"`.

| ID | Required behavior | Executable evidence |
|---|---|---|
| ACC-01 | Fresh setup in an isolated home | check-onboarding.py |
| ACC-02 | Independent academic setup | check-academic.py, TestCampusOutput |
| ACC-03 | Temporary access without storage | TestCampusOnboarding |
| ACC-04 | Explicit plaintext consent and private file | check-onboarding.py, TestAcademicFiles |
| ACC-05 | Restart and restore | check-academic.py, TestOfflineAcademicJourney |
| ACC-06 | Real adapter with synthetic local TLS | TestOfflineAcademicJourney |
| ACC-07 | Pagination and course mapping | TestPages, TestCourses, TestContracts |
| ACC-08 | Assignment detail and instructions | check-onboarding.py, TestContracts |
| ACC-09 | Submission and rubric visibility | TestSubmission, TestHiddenScaleConsumers, TestEmbedded |
| ACC-10 | Week boundaries and deadlines | TestSubmissionWeek, TestZones |
| ACC-11 | Empty courses or assignments | TestEmptyAcademicHome |
| ACC-12 | Partial coverage and exit code 3 | TestPartialCLI, TestCoverage |
| ACC-13 | Refresh changed data | TestOfflineAcademicJourney, check-onboarding.py |
| ACC-14 | Local rollover without extra requests | TestCampusFreshness |
| ACC-15 | Outage fallback and retry | check-onboarding.py, TestCampusFreshness |
| ACC-16 | Cancellation and late results | TestCanceledAndStalePanel, TestStopRetries, check-onboarding.py |
| ACC-17 | Expiry and cleanup | TestSessionRestoreTLS, check-onboarding.py |
| ACC-18 | Reconnect after expiry | TestOfflineAcademicJourney, check-onboarding.py |
| ACC-19 | Interrupted and concurrent replacement | TestLifecycleInterruptedReplacement, TestLifecycleConcurrentCommit |
| ACC-20 | External revision change | check-academic.py, TestCampusCachedRevision, TestLastCourseConflict |
| ACC-21 | Account and inherited scope isolation | TestCollidingCampusOutput, TestInheritedCollidingScopes |
| ACC-22 | Demo preview and return | check-onboarding.py, TestCampusFreshness |
| ACC-23 | Logout and credential ownership | TestAcademicSessionRestore, TestAcademicSessionStorageFailure, check-academic.py |
| ACC-24 | CLI text, JSON and exit codes | TestCampusCommands, TestPartialCLI, TestLastCourseConflict |
| ACC-25 | Inline and plain navigation parity | check-onboarding.py |
| ACC-26 | No implicit campus disclosure | TestConnectedGeneralChat, TestConnectedLocalIsolation, TestConnectedRetryIsolation |
| ACC-27 | Public campus unavailable, demo usable | check-public-campus.py |
| ACC-28 | Native Linux and macOS on amd64 and arm64 | CI native validation matrix and host checks |
| ACC-29 | Terminal restoration and hidden input | check-academic.py, check-onboarding.py, check-terminal.py |
| ACC-30 | Synthetic campus and provider requests only | TestOfflineAcademicJourney, TestConnectedRetryIsolation, check-public-campus.py |
| ACC-31 | Explicit selection and task-only default | TestResolve, TestConversationModes, TestCampusFreshness |
| ACC-32 | Separate permissions and terminal denial | TestFixedPermission, TestReviewPermissionDenial |
| ACC-33 | Unrelated links and removed scopes | TestReviewLinkRevision, TestInheritedCollidingScopes |
| ACC-34 | Local TLS Canvas and HTTP provider, both CLI scenarios | TestCampusReviewCLI |
| ACC-35 | Demo and synthetic campus reviews, both terminal modes | check-review.py, TestReviewScenarios |
| ACC-36 | Disclosure revocation during 429 and 503 waits | TestRevisionBeforeRetry, TestRevokeBeforeRetry |
| ACC-37 | Public review and link boundaries | check-public-campus.py |

The full native matrix repeats lifecycle and stale-result tests ten times. Manual device acceptance remains a distribution prerequisite. These checks do not establish live Canvas compatibility or institutional authorization.

## Internal acceptance checks

Run `go test -race -tags acceptance -run '^TestPersonal' ./cmd/poli ./internal/lms/canvas`. Compile the tagged command tests with `go test -tags acceptance -c -o "$out/acceptance.test" ./cmd/poli` and run `python3 -B scripts/check-academic.py "$out/acceptance.test" campus-check`. The helper uses synthetic authentication for hidden input, rejection, cancellation, selection, logout and terminal restoration. Never enable live acceptance in CI. The ordinary and CGO-free public binaries must reject the command and omit its command string.

## Interactive assessment review

With synthetic data, compare activity-only and folder grants, cancellation and retries. Check each status, a long criterion list and multiple citations. Resize from 120x40 to 32x12. Open /report and /report 2 locally, return to the conversation and reevaluate. Check that failed assessments invalidate the current report. Compare monochrome and both color themes with the full linear output.

### 4.3A acceptance

Keep unsent text and cursor positions in memory per account, mode, course and activity. Verify switching and returning, including Unicode drafts. Reset the current draft on /new and discard stored drafts on account changes.

### 4.3B acceptance

Cancel review consent from a task and verify the detail, selection and scroll position return. Cancel from chat and verify the scope remains selected without an active grant.

### 4.3C acceptance

Search /context and /review by title or course without accents. Verify grouping, paging, wheel movement, empty results and selection after resizing. Plain mode retains numbered choices.

### 4.3D acceptance

Use Esc or Tab to return from the main menu to the available editor. Ctrl+C exits at idle. Check F for filters and 0 inside filters to reset applied choices, preserving the selected course in its own list.

### 4.3E visual comparison

Use Microsoft TUI Test locally with the synthetic inline terminal fixture. Start a fresh session per size and compare the home menu, tasks, filters, context picker and a draft after reselecting its task. Cover 120x40, 100x30, 80x24, 60x20, 40x16 and 32x12. Keep captures outside the repository. Test resizing separately from fixed-size comparisons. Check residual rows in another emulator before attributing them to the application. The fixture is monochrome. Test both palettes directly in the model.

### 4.4 full-screen acceptance

Use the same six sizes and a synthetic working directory. At 20 rows or more, verify one blank row above every interactive screen, including token entry, policies, model selection and permissions. Below 20 rows, reclaim that space. Check that Home shows the home-relative path with a leading tilde, the empty editor sits above the status and shortcuts, and typing multiple lines grows upward. Tab and return, page during streaming, open a report, resize during permission review and confirm that every decision remains reachable. Distinguish the launch folder from the authorized root. Check the original shell after exit, rejection and interruption. Plain output must never request the alternate screen. The legacy inline fixture now exercises the full-screen renderer.

## Command selector

At all six sizes, type a slash, page through results, resize, search in Spanish and dismiss. Check the editor position and history before and after. Verify wheel ownership, empty results, Tab completion with arguments, Enter dispatch, literal double slashes and normal menu access. Check that credentials, permission prompts and reports never display suggestions.

## Interactive links

Use an isolated demo account without a model. Select a task with /link, cancel once, confirm, inspect /links, restart and remove it with /unlink. Verify inherited warnings, preservation of existing restrictions and cancellation. Repeat with a scripted provider and check that only a successful change closes a file-enabled chat.
