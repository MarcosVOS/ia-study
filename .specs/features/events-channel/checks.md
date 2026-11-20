# 0012 Events channel checks

Profile: ui
Plan: `.specs/features/events-channel/plan.md`

39 checks in 2 slices · 3 one-way doors · 0 open, of which 0 block

C36 to C38 were added while building, each for a claim the artifacts already carried and
nothing proved: the plan's Impact row about the layout opening the channel (C36), and the
two defects the DEV proofs of C30 found - a shutdown that waited out its grace period for
a connection that never ends (C37), and a browser that gives up for good on an answer
that is not `200 text/event-stream` (C38).

## Checks

Grouped by the plan's slices; numbering runs across the whole feature.

### S1 - a PDF finishes processing on T-06 with no reload · 23 files · 164 KB · ~41k

**C1** - `openapi.yaml` declares `getEvents` at `/events` answering `200` with `text/event-stream` and `401`, with no parameter and no body, and without overriding the global session security (Surface, door 2)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestContractEvents' -count=1`
Proof: `go -C api test ./internal/adapters/in/http -run 'TestPublicOperations' -count=1`

**C2** - The transaction that leaves a PDF `ready` or `rejected` emits one notification on channel `events` carrying `event` as `document.updated`, the owner's `user_id`, and `data` with the PDF's `id`, `subject_id` and `status`, for both terminal states (AC 1, door 1)
Proof: `go -C api test ./internal/app/document -run 'TestProcessNotifies/ready' -count=1`
Proof: `go -C api test ./internal/app/document -run 'TestProcessNotifies/rejected' -count=1`

**C3** - The notification is emitted by the transaction and not beside it: the same statement in a transaction that commits is delivered, and in one that rolls back is never delivered (AC 2, door 1)
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestNotifyDocumentUpdated/commit' -count=1`
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestNotifyDocumentUpdated/rollback' -count=1`

**C4** - `GET /api/events` with a valid session cookie answers `200` with `Content-Type: text/event-stream` and leaves the connection open after the first frame (AC 3)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestEvents/open' -count=1`

**C5** - `GET /api/events` with no session cookie, and with an expired one, answers `401 unauthenticated` as `application/problem+json` (AC 4)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestEvents/unauthenticated' -count=1`
Proof: `go -C api test ./internal/adapters/in/http -run 'TestContractSecurity' -count=1`

**C6** - A notification for a student with two connections open writes one `document.updated` frame, whose data is the payload's `data` object verbatim, to both of them (AC 5)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestEvents/delivers_to_every_connection' -count=1`

**C7** - A frame reaches the client while the connection is still open: the first `document.updated` frame is readable within 2 s of the notification, which a response that only buffers would not deliver (AC 5, door 3)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestEvents/flushes_each_frame' -count=1`

**C8** - The assembly `cmd/api` builds carries the events hub, and refuses to start without it, so the api never serves the channel with no hub behind it (door 3). The flush itself is C7, whose proof already runs through this chain: the http harness wraps the handler in the same telemetry middleware the api does
Proof: `go -C api test ./cmd/api -run 'TestOptionsCarrySubjects' -count=1`

**C9** - A notification naming another student writes nothing to this student's open connection, which stays open (AC 6, RNF-18)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestEvents/other_student' -count=1`

**C10** - A connection with no event to send receives one comment line per keepalive interval, and that interval is 25 s (AC 7)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestEvents/keepalive' -count=1`
Proof: `go -C api test ./internal/adapters/in/http -run 'TestEventsKeepaliveInterval' -count=1`

**C11** - A `document.updated` event whose `subject_id` is the subject T-06 has open makes the screen read `GET /api/documents/{document_id}` once, for that id (AC 8)
Proof: `npm --prefix web test -- -t "T-06 reads the PDF the channel says changed"`

**C12** - The row an event updates changes in place wherever it is among the pages the list has loaded, including a row that came from the second page (AC 8)
Proof: `npm --prefix web test -- -t "T-06 updates a row on a page it has scrolled to"`

**C13** - A `document.updated` event naming another `subject_id` makes T-06 issue no request (AC 9)
Proof: `npm --prefix web test -- -t "T-06 ignores an event of another subject"`

**C39** - An event whose PDF is on no page the list has loaded changes nothing: the replacement answers that it found no row, and the screen puts none on it (plan Assumptions row 1). Both halves are proven at their own layer, because the row the mutation would append is one no cursor accounts for
Proof: `npm --prefix web test -- -t "changes nothing for an item it never loaded"`
Proof: `npm --prefix web test -- -t "T-06 adds no row for a PDF it has not loaded"`
Proof: `npm --prefix web test -- -t "replaces one loaded row and leaves the others alone"`
Proof: `npm --prefix web test -- -t "replaces a row of a page it appended"`

**C14** - A row that goes from `processing` to `ready` shows the page count and keeps no `processando` mark, as the ready row of frame `9:334` draws it (AC 10)
Proof: `npm --prefix web test -- -t "T-06 shows the page count when a PDF becomes ready"`

**C15** - A row that goes from `processing` to `rejected` shows the refusal mark and the sentence of that reason, as the rejected row of frame `9:334` draws it (AC 11)
Proof: `npm --prefix web test -- -t "T-06 shows the refusal when a PDF is rejected"`

**C16** - A read that fails after an event leaves the row showing what it showed and adds no alert to the screen (AC 12)
Proof: `npm --prefix web test -- -t "T-06 keeps the row when the read after an event fails"`

**C17** - In DEV, with the worker running, a PDF uploaded on T-06 shows its page count without the page being reloaded (AC 8, backlog "Pronto quando" 1)
Proof: `tests/dev/dev_env_test.sh web_subject_pdf_ready_live`

**C18** - The list of T-06 with one PDF in each state the events reach still matches frame `9:334`, with the rows the event path rewrites (AC 10, AC 11)
Proof: `tests/dev/dev_env_test.sh web_subject_detail_screens`

**C19** - `docs/glossary.md` carries `Canal de eventos` and `Evento` with the meaning ADR-0018 gives them, so the names in the code and the routes come from the glossary (Impact)
Proof: `tests/dev/dev_env_test.sh docs_glossary_events`

**C33** - A notification whose payload is not the expected JSON, and one whose `event` is a name the API does not know, are ignored: no frame is written and the listener keeps delivering the next notification (validation, dependency failure)
Proof: `go -C api test ./internal/app/events -run 'TestHubIgnoresUnknownPayload' -count=1`
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestListenerSurvivesABadPayload' -count=1`

**C34** - The same `document.updated` event delivered twice leaves T-06 showing the same state, because the read and not the event is what the row shows (idempotency)
Proof: `npm --prefix web test -- -t "T-06 shows the same state when an event repeats"`

**C35** - A job whose document no longer exists emits no notification (state transitions)
Proof: `go -C api test ./internal/app/document -run 'TestProcessNotifies/document_gone' -count=1`

### S2 - the channel survives a drop on either side · 11 files · 80 KB · ~20k

**C20** - A stream opens with `retry: 3000` written before any event (AC 13, door 2)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestEvents/retry_hint' -count=1`

**C21** - T-06 re-reads the first page of its PDF list on every opening of the channel, with the search term in use carried in the query (AC 14)
Proof: `npm --prefix web test -- -t "T-06 re-reads its PDFs whenever the channel opens"`
Proof: `npm --prefix web test -- -t "T-06 carries the search term into the re-read"`

**C22** - A channel that errors and opens again notifies its subscribers of the new connection, with the store holding one `EventSource` and not two (AC 14)
Proof: `npm --prefix web test -- -t "the channel store reports a reconnection"`

**C23** - Losing the listen connection to PostgreSQL closes every open event connection (AC 15)
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestListenerClosesTheOpenConnections' -count=1`
Proof: `go -C api test ./internal/adapters/in/http -run 'TestEvents/closed_when_the_listener_drops' -count=1`

**C24** - The listener opens a new connection and listens again after losing one, without the process exiting: a notification emitted after the loss reaches a connection opened after it (AC 16)
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestListenerRelistens' -count=1`

**C25** - A connection whose buffer of 8 frames is full is closed instead of making the listener wait, and the other connections of the same student keep receiving (AC 17, plan assumption)
Proof: `go -C api test ./internal/app/events -run 'TestHubClosesASlowSubscriber' -count=1`
Proof: `go -C api test ./internal/app/events -run 'TestHubBufferSize' -count=1`

**C26** - A client that closes its connection leaves the hub with no subscriber for it, and the handler returns instead of writing to a gone client (AC 18)
Proof: `go -C api test ./internal/app/events -run 'TestHubReleasesOnUnsubscribe' -count=1`
Proof: `go -C api test ./internal/adapters/in/http -run 'TestEvents/client_gone_releases_the_subscriber' -count=1`

**C27** - Subscribing, publishing and unsubscribing at the same time report no data race (concurrency)
Proof: `go -C api test ./internal/app/events -run 'TestHubConcurrent' -count=1 -race`

**C28** - With the listener running and no request in flight, the pool the requests use has no connection acquired: the listener holds one of its own (AC 19)
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestListenerUsesItsOwnConnection' -count=1`

**C29** - While the channel has not connected, T-06 re-reads the first page of its PDF list when the tab regains focus, and does not re-read on focus while the channel is open (AC 20)
Proof: `npm --prefix web test -- -t "T-06 re-reads its PDFs on focus while the channel is down"`
Proof: `npm --prefix web test -- -t "T-06 does not re-read on focus while the channel is open"`

**C30** - In DEV, with a PDF processing, stopping and starting the `api` leaves T-06 showing the state the database holds, with no reload (AC 14, AC 15, backlog "Pronto quando" 2)
Proof: `tests/dev/dev_env_test.sh web_subject_channel_reconnects`

**C31** - In DEV, the channel of one student never carries the event of another student's PDF (RNF-18, backlog "Pronto quando" 3)
Proof: `tests/dev/dev_env_test.sh events_isolated_by_owner`

**C32** - After the account is deleted, the cookie no longer opens a channel (`401`), and the connection the student held leaves no subscriber once it closes
Proof: `go -C api test ./internal/adapters/in/http -run 'TestEvents/account_deleted' -count=1`

**C36** - The `(app)` layout opens the channel once the student is loaded, and opens none when the student is not, so no screen after the login waits on a channel nobody opened (plan Impact)
Proof: `npm --prefix web test -- -t "the layout opens the events channel"`
Proof: `npm --prefix web test -- -t "the layout opens no channel without a student"`

**C37** - A shutdown of the api closes the open event connections instead of waiting out its grace period for connections that never end on their own, which is what lets the api of C30 be restarted at all (AC 15)
Proof: `tests/dev/dev_env_test.sh web_subject_channel_reconnects`

**C38** - A browser that gave up for good - the answer was not `200 text/event-stream`, which an api restarting behind a proxy produces - has the channel opened again by the store itself after 3 s, and a connection that merely dropped is left to the browser (AC 13, AC 14)
Proof: `npm --prefix web test -- -t "the channel store opens a new connection when the browser gives up"`
Proof: `npm --prefix web test -- -t "leaves a dropped connection to the browser"`

## Coverage

| Set (size) | Member -> proof | Unproven |
| --- | --- | --- |
| `GET /api/events` statuses (2) | 200 C4 · 401 C5 | - |
| frame kinds the stream writes (3) | `retry: 3000` C20 · `event: document.updated` with data C6 · comment keepalive C10 | - |
| notification payload keys (5) | `event` C2 · `user_id` C2 and C9 · `data.id` C2 · `data.subject_id` C2 · `data.status` C2 | - |
| document terminal transitions that notify (3) | `processing` to `ready` C2 · `processing` to `rejected` C2 · row gone, nothing emitted C35 | - |
| delivery filter (3) | the owner's one connection C4 · the owner's two connections C6 · another student's connection C9 | - |
| listener failures (3) | connection lost closes the open connections C23 · listener listens again C24 · payload it cannot read is ignored C33 | - |
| T-06 event handling (6) | row becomes ready C14 · row becomes rejected C15 · event of another subject C13 · read fails C16 · row on a page scrolled to C12 · PDF on no loaded page C39 | - |
| `replace` decisions, at its own layer (3) | the row is on the first page C39 · the row is on a page it appended C39 · no row matches C39 | - |
| T-06 states the events reach, against frame `9:334` (2) | ready row C14 and C18 · rejected row C15 and C18 | - |
| web channel lifecycle (5) | opened by the layout C36 · errored and opened again by the browser C22 · the browser gave up, opened again by the store C38 · never connected, re-read on focus C29 · opened, which re-reads the list C21 | - |
| the hub's own decisions (4) | routes by owner C6 · drops a subscriber that is full C25 · releases on unsubscribe C26 · ignores a payload it cannot read C33 | - |
| startup config: the events hub (2 assemblies) | `cmd/api` refuses to start without it C8 · the http test harness builds one C4 | - |
| the api letting a connection go (3) | the listener lost the database C23 · the client stopped reading C25 · the process is shutting down C37 | - |

- Claims naming a status code, a route or a response shape: C1, C4, C5, C6, C9, C10, C20, C23 - each has a proof that reads the real response over HTTP, not a recorder
- Claims about what PostgreSQL delivers: C3, C24, C28, C33 - each has a proof against a real PostgreSQL (ADR-0017)
- No other check claims more than the single case its proof exercises

## Test policy

ADR-0017 answers which level proves this code - pure rules as unit tests, anything touching
PostgreSQL, the queue or HTTP as integration tests against real services. It does not answer how
much of a decision table's input space a proof must assert, which is what these rows add. They
are the same four rows item 0011 built under, kept in this file rather than in the repo's
guidelines.

| Code | Required proofs | Coverage expectation |
| --- | --- | --- |
| Decides, reached across a boundary | one at the boundary **and** one at its own layer | the contract at the boundary; one asserted case per row of the decision table at its own layer |
| Decides, not reached across a boundary | one at its own layer | one asserted case per row of the decision table |
| Entry point that decides nothing | one at the boundary | accepted input, each rejected input, each error path |
| Instrumentation, pass-throughs | none of its own | covered by its consumer's proof |

Evidence:

- the hub: routes a notification by owner, closes a subscriber whose buffer is full, releases one that leaves, ignores a payload it cannot read - 4 decision rows and the only shared mutable state in the feature -> decides, proven at its own layer (C25, C26, C27, C33)
- the listener: reconnects after losing its connection, decodes the payload, ignores an event name it does not know - 3 branch points -> decides, proven at its own layer against a real PostgreSQL (C24, C33)
- the streaming response type: three things wake it - an event, the keepalive tick, the connection going away - and it is itself the boundary -> decides, proven at the boundary (C4, C10, C23, C26)
- the notify statement in the postgres adapter: one statement with no conditional -> instrumentation, covered by C2 and C3
- `web/src/lib/events.svelte.ts`: routes `open`, `error` and the named event onto its subscribers - 3 branch points -> decides, proven at its own layer (C22)
- T-06's event handler: the subject matches or not, the row is loaded or not, the read answers or fails - 3 rows -> decides, proven at the screen's layer, which is where the repo proves T-06 (C11 to C16)
- `web/src/lib/components/paginated-list.svelte`: `replace` decides over 3 rows - the row is on the first page, on a page the list appended, or on none of them - and it is not reached across a boundary, so it owes a proof at its own layer with one asserted case per row -> decides (C39). The round-1 verification found this file classified nowhere and its `no row matches` row proven nowhere, which is what let a mutation that appends the unknown row survive the whole web suite
- closest analogue in the repo: `internal/app/document`'s refusal dispatch, proven at its own layer by C48 of item 0011 after the verification found the end-to-end path standing in for it, and `web/src/lib/notice.svelte.ts` with its own test for a rune store the layout owns

Cost: 7 proofs at their own layer (C22, C24, C25, C26, C27, C33, C39) across 4 files, on top of the
boundary proofs. Without these rows, the hub's four decisions and the listener's reconnection are
proven only by the end-to-end path that happens to traverse them, and the slow-subscriber branch
is exactly the one no end-to-end test reaches.

## Swept

- validation: C33 - the payload the listener reads is the only input from outside this feature's code; C39 for an event naming a PDF the screen does not hold
- failure modes: C16 on the screen's read, C23 and C24 on the listener, C25 on a client that stopped reading, C37 on the api shutting down, C38 on a browser that gave up
- idempotency: C34 - an event repeated changes nothing, because the row shows the read and not the event
- authorization: C5 for who may open the channel, C9 and C31 for whose events arrive, over the existing `authenticate` middleware of item 0006
- concurrency: C27 for the hub under `-race`, C6 for two connections of one student
- data lifecycle: n/a - nothing is stored; a notification is delivered at commit to whoever is listening and never retained, which ADR-0018 chose over an event log
- dependency failure: C24 when PostgreSQL drops the listen connection, C33 when it delivers something unreadable, C38 when what answers the browser is a proxy whose api is gone
- state transitions: C2 for both terminal states, C35 for the PDF that no longer exists
- observability: existing - the access-log line and the otelhttp span of ADR-0015 already cover the route, written when the connection closes with the lifetime as `duration_ms` (plan Impact); this item adds no metric and no log of its own

## Handoff

Arithmetic, from `wc -c` of the files each slice touches, divided by four:

- S1 = 41k (106 KB of API context: `openapi.yaml`, the http adapter with its documents and
  accounts handlers, the document service, the ports, the postgres adapter and its document
  queries, the unit of work, the telemetry middleware and `cmd/api`; plus 61 KB of the two http
  test files whose harness every new test reuses). `api.gen.go` is regenerated and grepped, never
  read whole
- S1 also enters the front-end: 58 KB of web sources (T-06 and its test, the `(app)` layout,
  `PaginatedList` and its test, the notice store as the pattern, the observer helper) at 55k total
- S2 adds the events package, the listener and their tests at 75k total
- 75k is under the 150k budget - one builder, no cut
- Mechanism: one builder

- **Boundary:** C1 to C38 closed at the last commit of `feature/events-channel`
- **Settled mid-build:** two defects the DEV proof of C30 found and nothing else would
  have. The api's shutdown waited its whole grace period because an event connection ends
  only when its browser goes away, which left the port taken and the restart failing on
  `bind: address already in use`; `RegisterOnShutdown(hub.CloseAll)` closes them, and the
  browsers reconnect to whoever answers next (C37). And the browser does **not** come back
  on its own after an answer that is not `200 text/event-stream` - the dev server's proxy
  answers `500` while the api is down, which ends an `EventSource` for ever - so the store
  opens a new connection itself after 3 s, while a connection that merely dropped is still
  left to the browser (C38).
- **Abandoned:** a `cmd/api` test of the flush (the first form of C8). The api's assembly
  and the http test harness wrap the handler in the same telemetry middleware, so C7
  already crosses the chain door 3 is about; what `cmd/api` owns is carrying the hub at
  all, and that is what C8 asserts now.
