# Contributing to PoliHarness

Start with the [product scenario](docs/product.md), then read the [roadmap](docs/roadmap.md), [architecture](docs/architecture.md) and [security model](docs/security.md). Pick one unchecked deliverable and describe how you will verify it.

## Workflow

1. Use Git and a Markdown editor for documentation. Use Go 1.26 for development. Follow the [local build instructions](README.md). Race tests require a supported platform and a C compiler on Linux.
2. Branch from `main` with a short name such as `docs/review-example` or `feat/task-list`.
3. Keep changes focused. Write Markdown, code, comments, tests, issues, commits and pull requests in English. User-facing application messages are in Spanish.
4. Add deterministic tests for behavior changes. Use synthetic data and the [validation instructions](AGENTS.md). Check links and examples for documentation changes. For website changes, run the checks in the [site README](site/README.md) as well.
5. Review the staged diff for credentials and private coursework. Use Conventional Commits such as `docs: clarify review criteria`.
6. In the pull request, summarize the student impact, tests run, remaining limitations and related roadmap item. Update affected documents.

Explain why any new dependency is needed and review its license, maintenance, security and dependency tree. Verify reuse rights and preserve required attribution for contributed material. Never attach personal tokens, real submissions or unsanitized logs to issues or pull requests.

## User-facing copy review

Follow the [writing guidelines](docs/brand.md) and check the rendered output before submitting changes.

- [ ] Messages sound natural in Spanish and get to the point.
- [ ] Spacing and labels organize the output without decorative separators.
- [ ] Status indicators have a clear meaning even when read without the symbol.
- [ ] Errors suggest a useful next step when one is known.
- [ ] Technical syntax, supplied content and machine-readable output remain intact.
