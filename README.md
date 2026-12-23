# PoliHarness

**Bring your coursework, files, and AI together in one terminal.**

[Website](https://poliharness.dev) · [Getting started](docs/getting-started.md) · [Commands](docs/commands.md) · [Releases](https://github.com/Gatumbac/poliharness/releases) · [![CI](https://github.com/Gatumbac/poliharness/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/Gatumbac/poliharness/actions/workflows/ci.yml)

PoliHarness is a terminal app for students. Check what is due this week, open an assignment from **Aula Virtual Espol**, and compare a draft on your computer with the published rubric. The interface is in Spanish.

![Poli home with a message editor and shortcuts for the menu, context and help](docs/screenshots/home.png)

Suppose your research proposal describes who you want to interview. Does it explain how you will recruit them? With your permission, Poli can compare the rubric with your draft and point to the lines behind each finding. Edit the draft in your own editor and run `/review` again.

## Install and try the offline demo

**Linux and macOS · x86-64 and ARM64 · [v0.1.0](https://github.com/Gatumbac/poliharness/releases/tag/v0.1.0)**

Use the same command to install Poli or upgrade from RC1. Gatekeeper compatibility is unverified on both Mac architectures. Keep macOS protections enabled. You do not need Go, administrator privileges or an environment file.

```sh
curl -fsSL https://poliharness.dev/install.sh | sh
```

```sh
poli demo
```

The demo runs two scripted questions about a sample research proposal. It uses no account, model or local project files. If your shell cannot find `poli`, run `~/.local/bin/poli demo`. See [installation, verification and troubleshooting](docs/distribution.md#install-or-update).

## What can I do with Poli?

| Goal | Where to start | What you need |
| --- | --- | --- |
| Explore a sample course | Run `poli courses --source demo` | No account |
| Check deadlines and rubrics | Connect Aula Virtual Espol, then run `poli week` | Your personal Canvas token |
| Discuss a local draft | Run `poli review --local` in the project folder | An AI provider and permission to share files |
| Review against an assignment | Use `/link` in the project folder, select the task and request `/review` | Coursework, an AI provider and permission to share the relevant material |

### From a finding to the source

Open `/report` and select a criterion. In this v0.1.0 session, DeepSeek reviewed a fictional draft against real assignment instructions. One requirement was pending and one could not be verified. The second finding cites lines 1–12 of `draft.md`.

| Review summary | Evidence for the second criterion |
| --- | --- |
| ![Two requirements with separate pending and unverified statuses](docs/screenshots/report.png) | ![The selected criterion cites draft.md lines 1 through 12](docs/screenshots/evidence.png) |

[Walk through the review with screenshots →](docs/getting-started.md)

## What gets shared?

Checking coursework does not call a model. AI conversations use your own Gemini, OpenRouter or DeepSeek account and may incur charges. Linking a folder records an association. You choose whether to share just the assignment or include authorized file excerpts when starting a conversation. Poli reads your work without editing it.

Read the [privacy policy](docs/privacy.md) and [terms of use](docs/terms-of-use.md) for individual testing. Both are drafts. Only share material you have permission to disclose.

## Build from source

For development, use Go 1.26 from the repository root.

```sh
go build -o bin/poli ./cmd/poli
./bin/poli demo
go test ./...
```

See the [documentation index](docs/README.md), [architecture](docs/architecture.md), [roadmap](docs/roadmap.md) and [contributing guide](CONTRIBUTING.md).

PoliHarness grew out of an AI club at ESPOL. It is an independent project and is not affiliated with or endorsed by ESPOL or Instructure. Released under the [MIT License](LICENSE).
