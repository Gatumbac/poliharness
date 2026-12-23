# AI provider compatibility

Evidence reviewed on 2026-12-18 against revision 5b0774c. Each result applies to the tested scenario and model at the time of the check. Pending means that acceptance has not been established. It does not imply a failed test.

## Evidence

| Check | Gemini | OpenRouter | DeepSeek |
| --- | --- | --- | --- |
| Registered integration | Yes | Yes | Yes |
| Offline catalog and shared protocol coverage | Yes | Yes | Yes |
| Live generation | Verified | Pending | Verified |
| Live tool use | Partial | Pending | Verified |
| Both Phase 4D.4 assessments | Pending | Pending | Accepted |
| Interactive chat (5G), live | Pending | Pending | Pending |
| Interactive assessment (5H), live | Pending | Pending | Pending |

[Phase 4C.2](../roadmap.md) exercised Gemini with synthetic prompts and tools. Quota errors and structured response difficulties limit what can be inferred about academic assessment. OpenRouter has local catalog and key validation tests. Its tool filter cannot establish live compatibility for a particular route.

The first DeepSeek proposal failed evidence or status validation on R4 after five requests. The original cause remains unknown. [Revision 0cee979](https://github.com/Gatumbac/poliharness/commit/0cee979) clarified attribution and diagnostics while retaining validation. Separately authorized runs with `deepseek-flash` passed the proposal (six requests including follow-up) and inventory (three requests). Checks covered ten criterion results, citations and suppression of unsupported estimates. [Phase 4D.4 closed at e29c405](https://github.com/Gatumbac/poliharness/commit/e29c405). These results establish the second provider milestone. Repeatability, general reasoning quality and live terminal behavior remain separate questions.

## Connection and protocol

The [built-in registry](../../internal/provider/builtin) supplies explicit provider descriptors. Login uses a personal API key and the selected provider's catalog. New installations have no default model. Keys stay in memory by default. Saving an unencrypted private file requires separate consent. See [connection instructions](../commands.md#connect-a-model-provider-from-the-binary).

| Provider | Discovery and selection |
| --- | --- |
| Gemini | Send the key in the Google API key header, follow page tokens and retain models advertising `generateContent`. |
| OpenRouter | Check the key at `/api/v1/key`, then filter `/api/v1/models` for advertised tool support. |
| DeepSeek | Authenticate directly against `/models` and validate the returned identifiers. |

All three use the shared [Chat Completions adapter](../../internal/provider/chatcompletions) for generation. Catalog access proves neither quota nor tool behavior. Only explicitly registered native tools are available. The adapter preserves opaque assistant fields and raw calls across turns, including nested signatures and large numbers covered by [wire tests](../../internal/provider/chatcompletions/wire_test.go).

Generation uses bearer authentication, rejects redirects and limits responses to 4 MiB. The default attempt timeout is 60 seconds. Only 429 and 503 trigger automatic retries, with cancelable waits of 2, 4, 8 and 16 seconds. Each external attempt must pass the [session disclosure checks](../security.md). Never switch provider, model or billing method silently. Live checks require separate authorization per run and synthetic inputs under the [live test limits](../provider-testing.md#optional-live-provider-check).

## Offline protocol checks (6A.2)

The [local HTTP tests](../../internal/provider/chatcompletions/protocol_test.go) replay [synthetic fixtures](../../internal/provider/chatcompletions/testdata/protocol) through the real agent and selected assignment tool. They check Gemini call signatures, [DeepSeek reasoning content](https://api-docs.deepseek.com/guides/thinking_mode/), [OpenRouter reasoning details](https://openrouter.ai/docs/guides/best-practices/reasoning-tokens) and unknown fields across tool results and follow-up. The fixtures exercise the shared adapter without establishing live model compatibility.

Two reads of the same task carry distinct result markers to verify call order and IDs. Duplicate IDs reject the whole response before execution. Valid JSON with a non-object argument reaches the engine, which returns a controlled tool error. Tests also cover revocation, fresh sessions, history copying and compaction. Run the focused checks with `go test -count=10 -run '^TestProtocol' ./internal/provider/chatcompletions ./internal/agent`.

## Provider decision (6A.3)

On 2026-12-19 the owner closed 6A. Gemini, OpenRouter and DeepSeek with personal API keys meet current needs. Keep the existing storage choices and provider billing arrangements. Defer AI OAuth, consumer subscription integrations and additional providers until a concrete student need justifies revisiting them. No fallback, sponsored access or new charges are authorized by this decision.

Revisit only with explicit approval and current evidence for desktop redirects, minimum permissions, storage, revocation and who pays. Pending live checks remain pending. This decision applies only to AI. [Canvas authorization](canvas-authentication.md) remains a separate requirement for multiuser access.

## Authentication research

Official references reviewed on 2026-12-18. PoliHarness currently accepts API keys only. OAuth delegates authorization. A consumer subscription alone establishes neither API access nor credits.

- Google documents [OAuth](https://ai.google.dev/gemini-api/docs/oauth) and [Gemini API billing](https://ai.google.dev/gemini-api/docs/billing). Verify desktop eligibility, scopes and the billed project before considering a connection.
- [OpenRouter OAuth with PKCE](https://openrouter.ai/docs/guides/overview/auth/oauth) issues a user-controlled API key and charges the user's credits. Confirm redirect support, limits and revocation before adopting it.
- [DeepSeek API pricing](https://api-docs.deepseek.com/quick_start/pricing/) describes consumption of granted or purchased balances. No consumer session integration has been established.
- [OpenAI billing guidance](https://help.openai.com/en/articles/9039756-managing-billing-for-chatgpt-and-the-api-platform) illustrates separate consumer and API billing. OpenAI is not registered in PoliHarness.

Require documented third-party permission, least privilege, safe credential storage, revocation and an explicit billing choice. Exclude browser cookies, credentials copied from other clients, private endpoints and reused consumer sessions.
