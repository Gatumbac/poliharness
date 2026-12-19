# Terminal acceptance

Phase 5I ran offline on Linux amd64. Native macOS and assistive technology checks remain open. Cross-compilation covers Linux and Darwin on amd64 and arm64 with CGO disabled. Neither a build nor an automated PTY measures screen reader usability.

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
