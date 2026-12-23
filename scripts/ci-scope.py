"""Select native CI targets from the complete Git diff, including deletions."""

import json
import os
import subprocess

TARGETS = [
    dict(runner="ubuntu-24.04", os="linux", arch="amd64"),
    dict(runner="ubuntu-24.04-arm", os="linux", arch="arm64"),
    dict(runner="macos-15-intel", os="darwin", arch="amd64"),
    dict(runner="macos-15", os="darwin", arch="arm64"),
]


def scope(paths):
    mode = "skip"
    for path in paths:
        if path.startswith(("docs/", "web/")) or ("/" not in path and path.endswith(".md")):
            continue
        if path.startswith(("internal/academic/", "internal/academictest/", "internal/agent/",
                            "internal/demo/", "internal/lms/", "internal/provider/",
                            "internal/review/", "internal/tools/")):
            mode = "fast"
        else:
            # Unknown files and platform-sensitive changes require all targets.
            return "full"
    return mode


def select(event, base, head):
    if event not in ("push", "pull_request") or not base or not base.strip("0"):
        return "full"
    # PR checkouts use the synthetic merge commit against its base.
    diff = subprocess.run(
        ["git", "diff", "--no-renames", "--name-only", "-z", base, head, "--"],
        stdout=subprocess.PIPE,
    )
    if diff.returncode or not diff.stdout:
        return "full"
    return scope(os.fsdecode(diff.stdout).rstrip("\0").split("\0"))


if __name__ == "__main__":
    mode = select(os.environ["GITHUB_EVENT_NAME"], os.environ.get("BASE"), os.environ["GITHUB_SHA"])
    print(f"mode={mode}")
    print("matrix=" + json.dumps({"include": TARGETS if mode == "full" else TARGETS[:1]}))
