# PoliHarness

A terminal AI assistant that connects coursework with local projects.

**Status — planning and documentation.** There is no executable or installer yet. The commands below illustrate the intended experience.

Imagine opening your programming project the evening before a deadline. Your assignment requires automated tests. Poli should point to the tests it found, explain which requirements they cover and flag that nobody has verified a passing run.

| Planned command | What a student can do |
| --- | --- |
| `poli week` | Check deadlines without configuring AI |
| `poli link` | Choose the assignment associated with this folder |
| `poli review` | Compare local evidence with rubric criteria |
| `poli` | Open an interactive session with optional connections |

The goal is a single-command installation of a prebuilt binary and a guided first run. Students should be able to explore a synthetic course without Go, credentials or a paid model.

The project grew out of an AI club at ESPOL. Building a small agent engine lets students study tool calls, context and permissions through a familiar academic problem. PoliHarness is independent and is not affiliated with or endorsed by ESPOL or Instructure.

## Explore the project

- [Product and example review](docs/product.md)
- [Architecture and diagrams](docs/architecture.md)
- [Roadmap and acceptance criteria](docs/roadmap.md)
- [Security model](docs/security.md)
- [Canvas authentication research](docs/research/canvas-authentication.md)
- [Contributing](CONTRIBUTING.md) and [agent instructions](AGENTS.md)

Released under the [MIT License](LICENSE).
