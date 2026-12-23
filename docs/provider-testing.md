# Provider testing

Run from the repository root. The standard test suite is offline. These checks are optional and require separate approval for every run.

## Optional provider development setup

Offline commands and the default test suite need no API key. Provider setup, model discovery and interactive review can contact the selected provider.

For future live development, create a private file from the template only if it does not exist. Run from this checkout on Linux or macOS.

```sh
if [ ! -e .env ] && [ ! -L .env ]; then
  (umask 077 && set -C && cat .env.example > .env)
fi
export POLI_ENV_FILE="$PWD/.env"
```

Edit the private file locally and fill in `POLI_API_KEY`. Never paste a key into a command, commit, issue or log. Keep it out of student projects. The template selects `POLI_PROVIDER=deepseek` and `POLI_MODEL=deepseek-flash`. Set `POLI_PROVIDER=openrouter` (e.g. `openai/gpt-4.1-mini`) or `POLI_PROVIDER=gemini` (e.g. `gemini-3.5-flash-lite`) to target those providers instead. Only Gemini, OpenRouter and DeepSeek are configured. No live model compatibility or quota is established by local tests.

The development loader accepts only these three assignments, blank lines and full-line comments. Use unquoted values. There is no shell evaluation or automatic file discovery. Process variables override the explicitly selected file, including empty values. Set both provider and model explicitly. There is no fallback. A key is always required to construct the development client.

### Optional live provider check

Check the project's active limits, billing and data terms with the selected provider before opting in. The following command sends synthetic prompts and generated tool results to the configured provider. It can incur charges. Use a dedicated development key. Keep this out of CI.

```sh
POLI_ENV_FILE="$PWD/.env" POLI_LIVE_TESTS=1 go test -tags=integration -count=1 -v ./internal/provider/chatcompletions -run '^TestLive$'
```

The suite uses the configured provider and model and takes up to five minutes. It allows at most 15 requests per execution, with seven seconds between request starts and no automatic retries. To isolate follow-up behavior replace the run pattern with `^TestLive$/^Conversation$` (up to six requests). Stop and check quota after HTTP 429. Timing includes pacing. Missing usage is unknown.

### Optional live review checks

Obtain explicit approval for **one** run after checking billing, quota and data terms. Select exactly one synthetic scenario. The proposal includes a follow-up (up to eight requests). For a separately authorized inventory run, replace `proposal` with `inventory` (up to ten requests). Each rerun requires fresh approval.

```sh
POLI_ENV_FILE="$PWD/.env" POLI_LIVE_TESTS=1 POLI_LIVE_REVIEW=proposal go test -tags=integration -count=1 -v ./internal/provider/chatcompletions -run '^TestLiveReview$'
```

The same model, pacing and five-minute deadline apply. An HTTP failure stops the run. Both suites skip in CI. The review check injects a bounded client into the interactive CLI, supplies synthetic input and keeps report text in memory. It checks the five expected statuses, citations and score suppression. Evidence checks accept [equivalent ranges](review.md#offline-acceptance-checks) covering the same source facts. Omissions require the complete document. Passing structural checks alone cannot establish teaching quality.

With `-v`, the development test reports request counts, timing, available usage, tool call counts and response sizes. Failures identify the stage and a bounded reason such as `stage=assessment reason=markdown_fence` or an HTTP status. When every finding fails decoding, the first rejection is reported. These diagnostics omit field names, raw errors, prompts, file contents and responses. The student CLI keeps its localized messages.
