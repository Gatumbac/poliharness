# Terminal acceptance

[Run 50442896172](https://github.com/Gatumbac/poliharness/actions/runs/50442896172) at 909406c passed native tests, all five PTYs per host and CGO-free smoke tests on Linux amd64, Linux arm64, macOS Intel and macOS Apple Silicon. Cross builds, quality and security passed. The [final 5I.9 run](https://github.com/Gatumbac/poliharness/actions/runs/50443192982) at `40c1b46` confirmed these results. Phase 5 is complete. Human accessibility testing remains pending.

## Reproduce

Use Go from go.mod and Python 3.11 or later. Keep TMPDIR outside Git trees and use a physical path. The PTY helper checks the temporary root and tries /var/tmp when needed. Private configuration checks remain enabled. Do not enable provider integration tests.

```sh
go build ./...
go vet ./...
go test -race -cover ./...
go mod verify
govulncheck ./...
go test -race -count=10 ./internal/tui -run 'Cancellation|Interrupted|ResizePending|Grapheme'
go test ./internal/tui -run '^$' -bench . -benchmem -count=5
out=$(mktemp -d)
go build -o "$out/poli" ./cmd/poli
go test -c -o "$out/tui.test" ./internal/tui
go test -c -o "$out/cli.test" ./cmd/poli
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

[CI](https://github.com/Gatumbac/poliharness/actions/workflows/ci.yml) runs on main pushes, pull requests targeting main and manual dispatch. The public repository guard limits execution to standard public runners. The quality, vulnerability, native and cross-build jobs must all pass for CI result to succeed. No branch policy is changed.

Use the go.mod toolchain (Go 1.26.12) and Python 3.13 to reproduce CI. Each native job checks its host architecture, builds with the race detector for tests and runs the five PTY suites. It separately smoke-tests version, help and tasks JSON with CGO disabled. Cross builds use -trimpath and report binary sizes without uploading binaries. Benchmarks remain local.

The first [run](https://github.com/Gatumbac/poliharness/actions/runs/50442020338) exposed vulnerable standard library calls with Go 1.26.0 and a Darwin terminal restoration discrepancy. Keep security checks enabled and use the patched toolchain.

### Session lifetime

Run `go test -count=1 -v ./internal/tui -run 'TestSessionLifetime|TestHistoryExhaustion'` in isolation for measurements. After warming the Go runtime poller, ten standalone repetitions on Linux amd64 retained seven descriptors and two goroutines at each checkpoint across 20,000 cycles. Peak RSS reached 17,240 KiB. Post-GC heap went from 335,128 to 378,504 bytes. A separate history exhaustion check requires a new authorization after reaching the budget. These checks cover the scripted workload only.

The Darwin PTY comparison ignores only PENDIN, a transient request to reprocess input. It still verifies echo, canonical mode, signal processing, control bytes and speeds. The harness drains output while awaiting exit to avoid backpressure during colored redraws. Inline reassessment matches the changed suffix because incremental rendering can retain part of the prior line. Plain output still requires the full phrase.

The academic suite checks CLI login followed by plain onboarding and separate CLI queries in the same isolated home. The onboarding suite exercises interrupted verification, explicit plaintext consent, restart and secret containment in both terminal modes. The synthetic authenticator exists only in test binaries.

The onboarding PTY checks automatic connected home loading, manual refresh and interruption of a blocked course query in both modes. Deterministic panel tests count course reads across deadline and day changes, preview, outage, retry and permission loss. General chat tests use a synthetic linked title to detect unintended disclosure.

Run TestCampusCachedRevision, TestConnectedLocalIsolation and TestConnectedRetryIsolation with the panel suite. Exercise external deletion while browsing and previewing demo, independent local conversations and both attempts of a scripted 503 retry. TestCollidingCampusOutput checks the same course and assignment IDs across successive synthetic accounts in text and JSON.
