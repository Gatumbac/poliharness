# Individual coursework and external AI processing

Reviewed 2026-12-21 for 6H.9.3.6. This is a product decision based on public documents, not legal advice or a determination about ESPOL's contracts.

**Individual build decision.** Users assess sharing rights, course restrictions and provider practices before approving one conversation. Poli does not certify a destination or infer rights from login. This supersedes the initial proposal to block every unresolved destination. No institutional or multiuser approval is implied.

## Authority to transfer

The [Instructure API Policy](https://www.instructure.com/policies/canvas-api-policy) effective 25 November 2026 recognizes customer-authorized individual users. Section 3(a) also restricts API access to an integration subscription or express permission. Confirm how these provisions apply to this individual client under the applicable authorization before relying on personal access. [Successful reads](canvas-authentication.md#individual-batch-evidence) establish technical behavior only.

Sections 2C–E address disclosure, advance notice and the ability to decline expanded processing. For generative AI, account for both customer and user notices, storage and training practices, risks, ownership and labeling of generated reports. Clarify how to satisfy the training notices where a service may use inputs for training. A student dialog alone cannot notify the customer or establish rights to course content.

[ESPOL's privacy information](https://www.espol.edu.ec/es/proteccion-datos-personales) identifies a data protection contact. Its [GTSI guidance](https://dspace.espol.edu.ec/bitstream/123456789/62419/1/LINEAMIENTO%20DE%20PROTECCIO%CC%81N%20DE%20DATOS%20GTSI%20REV.%2007.11-signed.pdf#page=5) includes virtual classroom information among academic data. Neither source reviewed establishes a general student license to transmit course materials to external AI services.

## Evidence by material and destination

Pending means evidence is missing. Restricted means the proposed flow cannot satisfy a known condition reliably. These are research findings, not runtime filters. Users must exclude material they cannot share, including in follow-ups and file excerpts.

| Material | Gemini unpaid | Gemini paid | DeepSeek | OpenRouter |
| --- | --- | --- | --- | --- |
| Course name, task title, dates, instructions and visible rubric including criterion and rating IDs | Pending | Pending | Pending | Pending |
| Personal or confidential content embedded in those fields | Restricted | Pending | Pending | Pending |
| Third-party handouts or group work without permission | Restricted | Restricted | Restricted | Restricted |
| Student-owned files bundled with a campus activity | Pending | Pending | Pending | Pending |

Grades, submissions, private feedback, routing identifiers and credentials remain outside the automatic academic payload. The existing [local sharing rules](../privacy.md) still apply to files reviewed independently. Adding a student's own work cannot clear restrictions on the accompanying assignment.

- [Gemini API terms](https://ai.google.dev/gemini-api/terms) allow product improvement and human review for unpaid use and warn against submitting personal, sensitive or confidential material. Paid processing has different improvement and logging terms. Verify the applicable service tier and settings. A selected model alone cannot establish them.
- [DeepSeek terms §4.1](https://cdn.deepseek.com/policies/en-US/deepseek-open-platform-terms-of-service.html) require rights to process inputs. [Disk caching](https://api-docs.deepseek.com/guides/kv_cache) does not establish a general deletion deadline. Confirm retention, human access and training conditions for the actual service.
- [OpenRouter retention controls](https://openrouter.ai/docs/guides/features/zdr) distinguish strict zero retention from safety retention. Verify the router and every eligible downstream endpoint, including fallback routes, for storage, human review and training. A model name or routing preference alone is insufficient.

## Resolving uncertainty

1. Obtain an applicable policy or written clarification from ESPOL and, where needed, Instructure covering individual API use, onward AI processing and customer notices. Resolve personal data questions with ESPOL's data protection contact.
2. Establish which material the course rules and rights holders allow the student to share for this purpose. Permission to use AI for an assignment may be narrower than permission to upload the assignment itself.
3. Match those conditions to verifiable provider terms, account settings and routing constraints. Record only the source, review date, allowed categories, destination and limits. Keep student records and private correspondence out of the repository.
4. If unsure, cancel. The application asks once per conversation and defaults to cancellation.

No additional prompt, persistent waiver or live test can resolve missing authority. Independent visual comparison remains a separate open check.
