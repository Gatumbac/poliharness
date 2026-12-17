# PoliHarness

A terminal AI assistant that connects students’ coursework, local files, and learning platforms.

**Status — planning and documentation.** There is no executable or installer yet. The commands below illustrate the intended experience.

Asking AI for help with an assignment often starts with copying instructions, uploading files and explaining the course all over again. Poli aims to gather the relevant material from your learning platform and an authorized folder, then let you choose what to share with your AI provider.

Imagine revising a research proposal. You ask what still needs work. Poli should match your draft to the rubric, point to the section where you describe your sample and flag that you still need to explain how you will recruit participants.

| Planned command | What a student can do |
| --- | --- |
| `poli week` | Check deadlines without configuring AI |
| `poli link` | Choose the assignment associated with this folder |
| `poli review` | Check a draft, report or code against a rubric |
| `poli` | Open an interactive session with optional connections |

Canvas LMS is the first planned integration. The demo will use synthetic coursework.

The goal is a single-command installation of a prebuilt binary and a guided first run. Students should be able to explore a synthetic course without Go, credentials or a paid model.

The project grew out of an AI club at ESPOL. Building a small agent engine lets students study tool calls, context and permissions through a familiar academic problem. PoliHarness is independent and is not affiliated with or endorsed by ESPOL or Instructure.

## Explore the project

- [Brand and messaging](docs/brand.md)
- [Product and example review](docs/product.md)
- [Architecture and diagrams](docs/architecture.md)
- [Roadmap and acceptance criteria](docs/roadmap.md)
- [Security model](docs/security.md)
- [Canvas authentication research](docs/research/canvas-authentication.md)
- [Contributing](CONTRIBUTING.md) and [agent instructions](AGENTS.md)

Released under the [MIT License](LICENSE).
