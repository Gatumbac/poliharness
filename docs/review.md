# Conversational academic review

Compare authorized files with a rubric or your own requirements. The [illustrated walkthrough](getting-started.md) shows how to inspect each finding. Use `poli review --general` for conversation without file access. See the [CLI examples](commands.md#interactive-review).

## Available internally

Phase 5G uses the same coordinator for conversation. The terminal sends the initial question as a conversational turn in all three modes. A task-only request omits file tools. Activity-only academic sessions run conversationally without forcing a formal report; formal `/review` assessments require authorized workspace files (`--files` in CLI or authorizing the folder in a new TUI conversation) and keep the session open when declined. The CLI retains initial assessment for local review and academic review with authorized files. Phase 5H accepts explicit assessment turns in both terminal modes. Start with `/review` or the activity detail action. General chat requires context selection first. A local assessment needs student instructions. The existing ParseTurn rules recognize reassessment phrases. Ordinary questions continue as FollowUp turns.

Use `/report` or `/report N` to inspect the latest report or its one-based finding locally. A targeted assessment replaces the previous report and carries no overall estimate. A failed reassessment leaves no current report. A historical transcript entry is not evidence of the current file version.

Phase 5B.2 introduced `interaction.Coordinator.Open`. Presentations implement `Prompter` for decisions and supply hooks for progress, tool activity and retries. Use `Session.Initial` for the optional first turn and `ParseTurn` for subsequent requests. Pass each turn to `Session.Run` and render the returned report or reply. The review service owns the evidence and validated report. Only one turn may run at a time. Call `Cancel` to interrupt work and defer `Close` after opening.

Phase 4B tests the [native tools](architecture.md#native-review-tools) with a scripted local provider. The agent can fetch a selected task, list scoped paths, search literal text and read up to 100 lines per request. With no range it reads the first page. Each line in a read result starts with its one-based number and a vertical bar. Use the numbers for citations and omit the prefixes from exact quotations. Check the returned line range, total and partial flag before requesting more. An oversized line cannot establish an omission.

The session retains exact delivered excerpts separately from chat history. Repeated identical evidence is stored once. Changed text at the same location is retained separately. Evidence capture does not validate academic conclusions. Use `/review` to inspect changes under the existing grant.

Phase 4D.1 adds internal context resolution and conversation sessions. An academic session selects one task with an optional reader. A local session uses only an approved reader. A general conversation needs neither. With no unambiguous default, the caller must select a task or explicitly choose standalone assistance. Student instructions stay distinct from published requirements. Phase 4D.2 adds internal structured evaluation. Follow-up messages receive the latest validated report as data. Poli should reuse it for explanations and consult tools again for missing facts, changes or explicit verification. Explicit reevaluation replaces that report. A standalone “revisa los cambios” starts the same full assessment as `/review`. A more specific request such as “vuelve a evaluar la muestra” preserves the question and omits the overall estimate.

## Starting a conversation

When a student opens Poli, show the nearest linked project, its assignments and available capabilities. Resolve associations from metadata before reading file contents. Keep direct commands such as `poli week` independent of the model.

| Situation | Expected behavior |
| --- | --- |
| One linked task | Show the task on Home. In the terminal UI, an explicit `/review` from idle general chat opens consent for that task. Other conversations require explicit selection. |
| Several linked tasks | Use the linked task selected on Home for an idle general `/review`. Otherwise ask which linked task to review. A complete course and assignment ID pair also selects a task. |
| No link | Offer task selection or general assistance. Never create a persistent link implicitly. |
| No academic connection | Offer local help using an approved folder and student-provided instructions. Identify their source. |
| No model | Offer direct queries and the scripted demo. Explain that open-ended review needs a model. |
| Several linked repositories | Start with the current workspace. Include another root only after explicit selection and an independent access check. |
| Insufficient access | Explain the requested scope and why it matters. Allow refusal and report what remains unresolved. |

Keep the selected task, scope and conversation in memory for the session. When switching tasks or accounts, resolve context again and exclude unrelated evidence. Do not persist transcripts.

## From request to finding

1. Resolve the task by source, account, course and assignment. Refresh instructions and rubric availability through the academic service. Ask for clarification before evaluating an ambiguous request.
2. Record each requirement with a source and a precise reference, such as a rubric criterion ID or an exact instruction passage. Preserve the difference between advisory and graded rubrics.
3. Preview the effective folder scope, including previously scoped links, under the [workspace rules](workspace.md). Let the agent request relevant files or searches through bounded read-only tools. Treat file content and course text as untrusted evidence. Neither grants permissions.
4. Before external review, obtain one [session approval](security.md) for the chosen scope, including both reading and disclosing excerpts if files are selected. Explain the scope, destination and possible disclosure of personal information. Decline by default. Validate each request automatically, including retries and follow-ups. Never prompt again for in-scope evidence. Close and start over with fresh approval for context changes. Offline review needs no external transfer.
5. Evaluate each requirement against inspected evidence. Validate the proposed findings before displaying them. Report gaps in coverage and offer a concrete next step.

### Requirement sources

| Source | Interpretation |
| --- | --- |
| `rubric` | Published criterion with its original identity. Use as the primary evaluation reference. |
| `assignment` | Explicit requirement traceable to the instructions. Label the interpretation as derived from the prompt. |
| `reference` | Requirement from an explicitly referenced, accessible document. Cite the relevant section. |
| `user` | Additional instruction supplied by the student. Keep it distinct from published requirements. |
| `general` | Optional advice requested by the student. Present separately from course findings. |

A rubric is optional. Report whether it is absent, unsupported, forbidden or temporarily unavailable. Continue with explicit instructions when possible. Avoid duplicating a requirement repeated in the prompt. If sources conflict, cite both and ask which applies. Leave the disputed conclusion unresolved. With insufficient instructions, request more context or offer a general review and wait for the student's choice. Never invent requirements, weights or grades.

### Findings and validation

Each finding includes the `criterion`, its `source` and source reference, a `status`, an `explanation`, the available `evidence` and a `next_step`. For a completed requirement, the next step may simply be to keep the relevant passage. For missing evidence, explain the limitation.

| Status | Decision rule |
| --- | --- |
| `satisfied` | Inspected evidence supports the whole criterion within the stated scope. |
| `partial` | Evidence supports a specific part and identifies a remaining gap. |
| `missing` | Complete inspection of the relevant scope establishes the omission. |
| `unverified` | A relevant claim or artifact exists but independent confirmation is unavailable. |
| `unknown` | The requirement or available information is too incomplete to assess. |

Resolve unavailable specifications and claims requiring independent verification before evaluating completion. For a multi-part requirement, check every part. The existence of a test, a citation or a heading alone cannot establish the corresponding outcome.

The model interprets instructions, requests evidence and proposes conclusions. Poli controls access, limits, disclosure and presentation. Keep a session evidence record separate from compacted messages. Identify each excerpt by workspace, relative path, inclusive line range and the exact inspected text. Reject unknown criteria, invalid statuses, invented paths and unseen ranges. Withhold invalid findings and explain what could not be validated. A valid citation does not establish that the interpretation is correct.

A failed search, unreadable file or truncated result cannot establish absence. On follow-up, explain the original finding using its recorded evidence. On a request to review changes, refresh requirements and affected evidence, invalidate stale findings and repeat applicable permission checks.

## Assessment validation

The evaluator accepts one JSON object, either bare or inside a single triple-backtick block with an optional `json` label. The 128 KiB limit applies before unwrapping. Both forms use the same strict decoder and evidence checks. Surrounding prose and multiple blocks are rejected.

Evaluate refreshes the selected task and starts a fresh conversation and evidence pass under the same grant. The evaluator and get_assignment use the same detail snapshot during that assessment. Follow-ups receive the validated report without course or assignment identifiers. Starting another academic assessment also clears the displayed transcript. Terminal scrollback may retain earlier output. Callers identify reference documents with explicit relative paths. Findings cite published IDs or exact passages from the selected source. Unknown criteria, conflicting duplicate IDs, invalid states and unverifiable citations are withheld. Omitted rubric criteria in full assessments become unknown. General advice stays separate. Conflict interpretation and semantic relevance still require judgment.

Missing is limited to a cited document spanning all lines read from a single version. Search results can support positive findings only. No project-wide absence is inferred. An unreadable or changed document invalidates dependent citations.

The model may propose a rating ID. Go checks the published level and sums points on the original scale only for a full graded rubric. Complete, partial and missing findings require maximum, interior and zero levels respectively. Unknown, unverified and targeted assessments never produce an overall estimate. Never present estimates as official grades.

## Acceptance conversation

Use the [research proposal scenario](product.md#acceptance-scenario--research-proposal). The student has one linked assignment, no preset scope and a complete twelve-line draft named `proposal.md`. This synthetic offline interaction requires no compiler, tests or external transfer.

```text
Estudiante: Revisa mi propuesta según la rúbrica.

Poli: Encontré la tarea Propuesta de investigación en Metodología
de la Investigación. La rúbrica tiene cinco criterios.
¿Me permites leer proposal.md para revisarlos?

Estudiante: Sí.

Poli: Revisión de la propuesta

✓ Pregunta de investigación
  Preguntas cómo se relaciona la duración del viaje con la asistencia.
  Conserva esa pregunta al revisar el borrador.
  proposal.md, líneas 1 a 3.

◐ Muestra y reclutamiento
  Describes una muestra de 30 estudiantes. Explica cómo los elegirás
  y cómo los invitarás a participar.
  proposal.md, líneas 4 a 8.

✗ Cronograma
  Leí el borrador completo y no encontré un cronograma.
  Añade las fechas de recolección y análisis.
  proposal.md, líneas 1 a 12.

Estadística sin verificar
  Citas una encuesta. Necesito la fuente original para comprobar la cifra.
  proposal.md, líneas 9 a 12.

Plantilla por confirmar
  La rúbrica pide usar la plantilla del departamento, pero no indica
  la versión. ¿Puedes compartir la que pidió el profesor?

Estudiante: ¿Por dónde empiezo?

Poli: Empieza por explicar cómo contactarás a los 30 estudiantes.
Después, añade el cronograma. Para terminar la revisión, busca
la encuesta original y la plantilla del departamento.
```

Expect the five findings in order to be `satisfied`, `partial`, `missing`, `unverified` and `unknown`. The last finding refers to the rubric itself. Do not fabricate a draft citation for it.

### Same draft without a rubric

Use this synthetic instruction as the only academic source.

```text
Describe la muestra y el reclutamiento. Incluye un cronograma.
```

After the same local authorization, the response should reflect only those requirements.

```text
Poli: Esta tarea no tiene rúbrica. Usé las instrucciones de la tarea.

◐ Muestra y reclutamiento
  Mencionas a 30 estudiantes en las líneas 4 a 8 de proposal.md.
  Explica cómo los invitarás a participar.

✗ Cronograma
  Revisé las 12 líneas de proposal.md y falta el cronograma.
  Añade las fechas de recolección y análisis.
```

Both findings use `assignment` and cite the corresponding sentence. If only lines 4 to 8 were readable, the timeline would be `unknown`. If the student declines access, do not read the draft or claim to have assessed it.

## Offline acceptance checks

Run `go test ./internal/provider/chatcompletions -run '^TestReview(Scenarios|RubricAvailability)$'` from the module root. The tests drive the interactive CLI with scripted input and an isolated workspace. Compare the explanations and actions in the two scripts with the [product scenarios](product.md#acceptance-scenario--research-proposal) and the numbered files under `testdata/review`. The scripts exercise evidence validation and rendering. They cannot measure a model's reasoning.

The scripts assert the reference ranges exactly. Live checks also accept alternate ranges covering the same facts in the expected file. For example, the inventory review must cite both persistence and empty startup, either together or separately. A missing section still requires a single full-document citation. All five statuses, sources and the score policy remain mandatory.

For unverified claims, cite the inspected statement and attribution or the test and assertion. The external source or execution result remains unavailable. Development diagnostics distinguish missing citations, unavailable documents, invalid ranges, incomplete reads and mismatched quotes without exposing content.

The proposal follow-up checks that a rejected citation never reaches the conversation. Separate cases cover an unofficial score, a draft without a rubric, misleading file instructions and an unavailable document. The sample inventory test is evidence of a test definition only. The review never executes it.

### Loss of academic access

A missing or restricted rubric still permits a limited assessment using available instructions. Losing access to the selected assignment stops the turn and revokes disclosure before another provider request. Expiration also invalidates the academic connection. Course list failures elsewhere do not invalidate a readable selected assignment.

Hidden points, unknown grading, ranges, free-form rubrics and incomplete discrete scales support qualitative feedback only. A selectable scale must have published zero and maximum levels. Never infer hidden points from text.

## Long assignments

In synthetic academic review, call `get_assignment({})` first. A small response includes the selected course name when available. Reuse complete results. A partial summary lists sections. Only request the rubric when listed and its status is `available`. A first-page request for a missing or inaccessible rubric returns empty `criteria` and preserves `rubric_status` (`absent`, `unsupported`, `forbidden` or `unavailable`). Do not retry or infer absence from an access failure. This page contributes no criterion evidence. Nonzero offsets or fragments without a rubric remain invalid. Request each with offset zero (or omit `offset` to default to zero), for example `{"section":"instructions","offset":0}`. Follow next_offset in Unicode code points for instructions and criterion indexes for rubrics. For an oversized criterion, concatenate criterion_json strings before parsing. Pass next_fragment as fragment with the same rubric offset until the criterion ends.

The tool checks for recognized secrets before splitting. One conversational turn shares a detail snapshot. A new turn can fetch a fresh detail. Assessments track successful delivery after compaction. Read pages in order from the beginning. Incomplete coverage prevents an overall estimate and unseen criteria remain unknown in full reports. Turn and history limits still apply. Individual campus review requires active academic access and explicit conversation approval.

## Changing folder access

In the standalone CLI, `/files [question]` requests fresh authorization for the current assignment. Replace the conversation only after folder access is confirmed. Canceling, selecting activity only or lacking an eligible folder preserves the existing conversation. A successful switch starts a new assessment without importing earlier messages. Loss of academic access ends the session.
