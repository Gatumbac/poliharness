# PoliHarness brand and messaging

Use **PoliHarness** for the product, **Poli** for the assistant and `poli` for the executable. Keep platform and model names in integration-specific copy.

## GitHub About, README, website and outreach

> Bring your coursework, files, and AI together in one terminal.

Use this headline on the website, the opening slide of club demos and launch materials. Pair it with a concrete example from the [product guide](product.md). Label planned integrations clearly.

Reserve the Spanish headline “Tus materias, tus archivos y tu IA en una sola terminal.” for outreach. Welcome first-time users with “Bienvenido a Poli.” Use “¿En qué trabajamos hoy?” below the centered wordmark on empty Home when space permits. The conversation placeholder is “Escribe un mensaje…”. Keep CLI help focused on available actions.

Follow the [terminal design guidance](product.md#first-session). Review this page when changing the README, repository description, website or welcome screen.

## Interactive identity

Phase 5C.3 implements the wordmark and header. Phase 5F shows the home summary and a keyboard menu. Phase 5G focuses the conversation editor when a model and credential are present. Tab returns to the menu. Compact views prioritize the consent scope over artwork.

Preserve the shadowed block POLI wordmark, blue and cyan accents, and one functional summary card on home. Use the same cyan field frame for the active conversation editor, model search and masked credentials. Keep their input handling separate. Use green for verified connections, amber for warnings, red for failures and secondary text for metadata. Always include textual state labels. Use a subtle contrasting background for student turns on known light and dark themes with at least 256 colors. Keep explicit speaker labels and indentation at every color depth. These functional cues are exceptions to the general guidance on decorative elements. Use a compact heading during conversation and omit borders and large artwork in linear output. See the [screen examples](interactive-terminal.md).

## Writing for students

Use plain Spanish and address the student directly. Lead with the result or the next action. Avoid scripted introductions, generic praise, exaggerated enthusiasm and repetitive summaries. Apply the same voice to CLI help, the interactive terminal, assistant replies and review reports.

Use short headings, indentation, aligned columns and blank lines. Avoid decorative emoji, boxes and rows of symbols. Do not join fields with middle dots, bullets, dashes, pipes, arrows or semicolons. Avoid ornamental ellipses. Use normal sentence punctuation and Spanish accents. A colon can introduce a field value. Keep ✓, ◐ and ✗ for meaningful review states and express the finding in words too.

For errors, explain what happened and suggest a specific recovery step when possible. Never reveal internal errors or sensitive data. For consent, name the operation and its scope. Distinguish local access from sharing excerpts with a provider.

| Avoid | Prefer |
| --- | --- |
| A chain of project, course and task IDs separated by dots | A task heading with separate course and ID labels |
| A generic success banner | A sentence naming the linked task |
| A vague access confirmation | The authorized paths or a reminder that reading requires permission |
| Praise before every finding | The observed evidence and a concrete next step |

Apply these rules to text authored by Poli. Preserve commands, flags, punctuation in paths and IDs, external course text, quotations and JSON. Keep terminal escaping and privacy checks in place. Never strip characters globally to enforce style.

## Command suggestions

Keep command names in English and pair them with short Spanish action descriptions. Mark the selected row with a chevron and emphasis even without color. Preserve names before truncating descriptions.
