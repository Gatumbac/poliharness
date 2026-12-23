# PoliHarness privacy policy

Version 1.0 · Approved 2026-12-23

Poli uses your token to connect directly from your device to Aula Virtual Espol. During authentication, Poli does not send that token to PoliHarness servers or AI providers. Session-only access is the default. Local storage requires confirmation. Connecting Aula Virtual Espol is independent of AI use. One conversation decision covers processing and any selected local files.

The separate `poli demo` command runs offline with synthetic data.

## What leaves your computer

| Action | Destination and data |
| --- | --- |
| Connect to Aula Virtual Espol or query coursework | Poli sends authenticated requests to ESPOL for account verification, courses, tasks, dates, submission status and visible rubrics. These views do not call an AI model. See [ESPOL data protection](https://www.espol.edu.ec/es/proteccion-datos-personales). |
| Check an AI provider's model catalog | The provider receives a catalog request that may use your key. This does not send your coursework. |
| Authorize a conversation | The selected provider can receive your messages, conversation history, instructions, prior report content and tool results. General chat has no academic or file tools. |
| Review an ESPOL task | The provider can receive the course name, title, instructions, dates and visible rubric, including criterion and rating identifiers. |
| Include local files | The provider can receive relative names, search matches and file contents in excerpts. Repeated reads may cover a whole file, including new or changed content within the approved scope. |

Only authorize coursework you have permission to share with the chosen provider. Poli cannot tell where text you paste or include in local files came from. Remove material you cannot share. Ordinary personal information such as names and email addresses may pass through unchanged.

## Your choices

Check the provider, model, destination and scope before approving. A folder link alone does not authorize external sharing. Choose the activity alone to exclude files, include the displayed folder to allow both reading and sharing excerpts, or cancel to prevent processing. Local review requires the folder. Approval covers the conversation, including follow-ups and retries. Changing scope or destination requires fresh approval. End the conversation with `/new` or exit Poli to stop future transfers. This cannot recall data already sent.

Poli restricts file access and checks outgoing content for recognizable secrets. Detection can miss secrets. Keep keys and confidential material outside approved folders. Authentication credentials belong in dedicated prompts, never in chat.

## What providers may keep

Depending on the service, plan and settings, requests and responses may be stored, reviewed by people or used for model training. Poli cannot guarantee deletion or enforce a particular retention period.

- [Gemini API terms](https://ai.google.dev/gemini-api/terms) distinguish unpaid and paid services. Google may use unpaid content to improve products and allow human review. Do not send personal, confidential or sensitive information to unpaid services. Paid service terms exclude product improvement using prompts and responses, but limited logging may still apply.
- [DeepSeek API terms](https://cdn.deepseek.com/policies/en-US/deepseek-open-platform-terms-of-service.html) require permission to submit inputs. [Disk caching](https://api-docs.deepseek.com/guides/kv_cache) is enabled by default. Unused cache entries usually clear within hours to days. This does not establish a deletion deadline for all records or rule out training.
- [OpenRouter](https://openrouter.ai/privacy) routes requests to downstream providers. Their practices vary. [Retention controls](https://openrouter.ai/docs/guides/features/zdr) depend on account settings and endpoints. Some configurations permit safety retention even when zero data retention is requested.

Check the applicable service's current terms before sharing. Contact the receiving service about access or deletion of data it holds.

## What stays on your computer

Poli stores the accepted terms and privacy versions in a private local file called `acceptance.json`. It contains a format version and the two document versions, without a timestamp or account identifier. Deleting it prompts for acceptance again. This record never authorizes a conversation, file access or credential storage.

Poli keeps conversation history, reports and evidence in memory for the session. Terminal scrollback, redirected output and backups may retain copies. Closing Poli cannot clear those copies or guarantee physical erasure from memory.

The private user configuration directory can contain setup preferences, selected models, academic source and workspace links with paths, identifiers and scopes. Use `poli unlink` for the selected association. Unlinking leaves your project files intact.

Temporary credentials stay in process memory. Saving a credential requires confirmation and uses an **unencrypted local file**. Other programs running as you and backups may expose it. A temporary login can leave a previously saved credential in place. Use `poli auth logout` for campus access and `poli ai logout` for the selected AI connection. Revoke credentials separately at the issuing service.

## Conversation display

Poli checks reply lines for common credential patterns before displaying them. This filter can miss secrets. It does not change what has already reached the provider. Avoid entering credentials in chat.
