# Canvas authentication research

**Individual testing only.** Normal builds support temporary sessions and optional plaintext storage after confirmation. There is currently no institutional OAuth registration available to the club.

## Observations

Two trials on one account and one instance checked the current user endpoint every five minutes. A successful response followed by HTTP 401 placed loss of access near one hour after creation. Regular use did not appear to extend access.

A token created during the second trial remained usable for roughly ten minutes after its parent stopped working. The displayed expiration and API expiration field did not predict the observed lifetime. The experiment did not establish a general lifetime, the cause of expiry or reliable renewal across generations.

An automatic renewal proposal at 45 minutes remains experimental. Do not assume that extending access is authorized. The default response to an expired personal session is manual reconnection.

## Personal testing design

1. Open the configured Canvas profile page in the browser.
2. Generate a personal token for the developer's own test account.
3. Enter it through a hidden prompt. Never request an institutional password.
4. Validate the account against the configured HTTPS origin.
5. Offer a temporary session or explicitly confirmed private plaintext storage.

Keep credential retrieval separate from academic operations. `poli auth status` reports connection state without the token. On logout, clear local credentials and distinguish local removal from server-side revocation. Keep local work available after disconnection.

## Multiuser access

**Not planned (GTSI unavailable).** Institutional OAuth registration with ESPOL GTSI is currently unavailable, so Phase 6I is unscheduled and PoliHarness continues with the individual personal-token flow validated in 6H.

[Canvas OAuth guidance](https://developerdocs.instructure.com/services/canvas/oauth2/file.oauth) requires OAuth for multiuser applications and prohibits asking other users to generate and paste personal tokens. Local storage does not resolve authorization. Keep club demonstrations synthetic while institutional requirements remain unresolved.

Confirm desktop client support, permitted redirect URIs, minimum read scopes, refresh and revocation behavior, student rubric visibility and permission to share coursework externally. Never embed a confidential client secret in a distributed binary.

## Phase 6 availability gates

Reviewed on 2026-12-18. The personal testing design above is limited to separately authorized individual research. Start with temporary credentials. System keyring support remains deferred. Automatic personal token renewal and token chaining are outside the approved scope.

The [Canvas OAuth endpoints](https://developerdocs.instructure.com/services/canvas/oauth2/file.oauth_endpoints) describe an authorization code exchange involving a client secret. A distributed executable cannot protect a shared confidential secret. ESPOL support for a public desktop client using PKCE without that secret remains unconfirmed. No intermediary service is approved.

Before enabling multiuser access, obtain institutional approval for registration, redirects, minimum read scopes, refresh and revocation. Verify isolation across institutions and accounts. Confirm external processing permissions separately before sharing coursework with an AI provider. Keep public demonstrations synthetic while authorization remains unresolved.

A Canvas client belongs to one connection lifetime. Closing it cancels reads and releases its token reference locally. A 401 expires the client. Neither action renews or remotely deletes a token.

## 6F.6 offline lifecycle experiments

**Historical observations.** Two trials on one account sampled access every five minutes. The later credential outlasted the first by 601 seconds. Neither a universal lifetime nor successive renewal was established.

**Synthetic checks.** Test-only fixtures separate simulated server time from workstation time, issuance and advertised expiry. At 45 and 61 simulated minutes the authority can still accept a credential. It can also reject one after ten minutes. AcademicSession never receives these timestamps. It restores from a verified identity and handles actual rejection independently of the local clock. Restart tests reopen a temporary private directory after interrupted or confirmed replacement. Independent sessions race to commit against one saved revision.

**Limits.** The revocation model distinguishes explicit acknowledgement, denial and uncertainty. A timeout can represent either a completed operation or an unchanged authority. This is a scripted model, not a Canvas endpoint test. No production token management requests, background jobs, expiry estimates or storage fields were added. Actual lifetime, permission to renew, repeated replacement and remote revocation semantics remain unverified. Manual reconnection remains the recovery path.

## Individual comparison

Phase 6H.7 retired the separate executable. The internal campus-check journey uses synthetic authentication, loopback TLS and PTY fixtures. The application uses its regular connections interface for individual login. Independent visual comparison against Aula Virtual Espol passed on 2026-12-21 using Playwright against a live personal session and the persisted `poli` token (`H01–H04`: pass, 10/10 active student courses with zero name or ID mismatches; `H05–H07`: pass, 27/27 assignments in the sampled course with zero ID or due-date presence mismatches; `H08`: pass, 4/4 visible rubric criteria matched; `H09`: pass, absent rubric confirmed with zero visible criteria; `H10`: previously verified local disconnect and logout). A live individual conversational review (`6H.10.1`, ESPOL to DeepSeek Flash, activity-only) also passed with exit 0, one approval, zero lookup errors, zero discarded conclusions and clean `/review` folder guidance.

Run offline checks with `go test -race -tags acceptance ./cmd/poli ./internal/lms/canvas`. Automated live checks require separate authorization. Enter a token only in its private Zenity dialog. Never put it in chat, arguments, environment variables, files or screenshots.

| Check | Compare locally with Aula Virtual Espol |
| --- | --- |
| H01–H02 | The token is accepted and the active student course list belongs to the expected account. The account ID stays internal. |
| H03–H04 | Check active student memberships and select one course. |
| H05–H07 | Compare assignments, dated and undated deadlines in America/Guayaquil, availability, submission status and attempt number when available. |
| H08–H09 | Select individual tasks. Check published criteria, visible points, grading use and missing rubric behavior. |
| H10 | Disconnect locally, verify exit and confirm that no session is restored. |

Record only check numbers, pass, discrepancy or unobserved, and sanitized field or error categories. Do not retain identifiers, coursework, exact dates, response bodies or terminal recordings. Reproduce differences using synthetic data before any separately approved retest. This exercise cannot authorize institutional access.

### Individual batch evidence

One authorized session used 234 successful GETs including identity and pagination. All 10 course lists and 221 details were read. Normalized dates, submission metadata and assignment identity matched. There were 24 available rubrics and 197 absent. Restricted rubrics were not observed. Disconnect cleared the client credential. No independent UI completeness check was performed.

Before the filter correction, 42 were pending including 20 past closure (13 flagged missing), 159 submitted and 20 uncertain. Eight deadlines were more than 365 days old. These aggregates cannot identify the causes of uncertain submissions.

The developer test requires the acceptance tag. Without the explicit campus-batch flag it stays offline. Each live run requires fresh authorization, a private Zenity prompt and a maximum of 300 GETs. Never enable live runs in CI.

The third authorized batch verified the shared presentation function on 221 tasks across 10 courses. All 234 GETs succeeded. The 20 graded rows without timestamps received the dedicated label, leaving zero generic unconfirmed labels and 22 effective pending tasks. No closed row counted as pending. The JSON status remained unknown for those 20 rows. This checks presentation logic, not independent visual parity.
