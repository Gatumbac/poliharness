"""Regression cases for CI routing. Run from the repository root."""

import runpy

ci = runpy.run_path("scripts/ci-scope.py")
for expected, paths in [
    ("skip", ["README.md", "docs/roadmap.md", "web/src/app.ts"]),
    ("fast", ["web/index.html", "internal/academic/tasks.go"]),
    ("fast", ["internal/provider/chatcompletions/testdata/review/draft.md"]),
    ("full", ["internal/agent/session.go", "internal/tui/view.go"]),
    ("full", ["go.sum"]),
    ("full", ["scripts/install.sh"]),
    ("full", [".github/workflows/ci.yml"]),
    ("full", ["unknown"]),
]:
    assert ci["scope"](paths) == expected, paths
for event in ("schedule", "workflow_dispatch"):
    assert ci["select"](event, "", "") == "full"
assert ci["select"]("push", "0" * 40, "") == "full"
assert len(ci["TARGETS"]) == 4
