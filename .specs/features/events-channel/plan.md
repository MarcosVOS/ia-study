# 0012 Events channel

## Problem

A PDF the student just sent sits on T-06 with the `processando` mark and stays there. The worker
finishes the extraction in a few seconds (RNF-05 bounds it at 10 s) and writes `ready` or
`rejected`, and the screen never hears about it: `+page.svelte` reads the list once on mount and
only ever reads again when the student searches, uploads or reloads the page. The comment the
upload path carries says it out loud — "nothing pushes the result to the screen until item
0012: T-06 shows the new state on its next read".

So the student watches a mark that will never resolve, and the only way out is to press reload,
which the wireframe never asks of them. The state table of T-06 in `docs/wireframes.md` promises
the opposite: "depois do envio, fica com a marca 'processando' até ficar pronto ou ser recusado"
is a transition the screen is supposed to show, not a state it is supposed to freeze in.

Evidence: `docs/backlog/0012-canal-de-eventos.md` names the three "Pronto quando" lines, and
ADR-0018 decided the mechanism on 2026-10-25, before any of it was built. This is construction,
not measured pain — the pilot starts after item 0020.

The same channel is what item 0017 needs for the preparation of a session, which can take up to
60 s (RNF-03) and whose result has to reach the subject even after the student leaves T-08
(RF-22). This item builds the channel and puts the first event through it.

When this ships, a student drops a PDF on a subject, keeps reading the screen, and the row turns
into a page count or into a refusal with its reason on its own.

## Flow

This reuses the `UnitOfWork` and the transaction that already writes the terminal state of a PDF
(`document.Service.Process`), the `authenticate` middleware and `currentUserID`, the generated
strict router of `openapi.yaml` (ADR-0010), the `GET /api/documents/{document_id}` route item
0011 added, the `PaginatedList` of item 0009, the `notice.svelte.ts` store pattern, and the
`LISTEN/NOTIFY` of PostgreSQL that ADR-0008 already chose for the workers. It adds no
dependency: `pg_notify` is the database's, and `EventSource` is the browser's.

```mermaid
flowchart TD
    W["documents worker (exists, jobs adapter)"] -->|"UnitOfWork.Do (exists)"| TX["Tx.Documents() SetReady / SetRejected (exists)"]
    TX -->|"same transaction, one statement joining subjects for the owner (door 1)"| PG[("pg_notify on channel events")]
    PG -.->|"delivered at commit, to every listener"| L["notification listener (new, no door - placement)"]
    L -->|"decodes event, user_id, data"| HUB["events hub (new, no door - placement)"]
    HUB -->|"only the connections of that user_id"| SSE["GET /api/events, streaming response inside the strict handler (door 2, door 3)"]
    SSE -->|"event: document.updated, data {id, subject_id, status}, flushed"| ST["events store (new, no door - placement), opened by the (app) layout (exists)"]
    ST -->|"event of the open subject"| T06["T-06 +page.svelte (exists)"]
    T06 -->|"GET /api/documents/{document_id} (exists)"| API["http adapter (exists)"]
    API -->|"the PDF's current state"| ROW["out: the row shows the page count or the refusal, with no reload"]
    ST -.->|"on every connection and reconnection"| RELOAD["out: T-06 re-reads the first page of its list"]
    L -.->|"its own connection is lost"| CLOSE["out: every open event connection is closed, so each browser reconnects and re-reads"]
```

Every API process LISTENs, and PostgreSQL delivers a notification to all of them, so a second
API process serves its own connections without anything being routed between processes. The
event is a hint and never the source of truth (ADR-0018): the screen reads the PDF's state from
the route it already uses.

## Impact

| Front | What changes |
| --- | --- |
| domain | new term: `Canal de eventos` joins `docs/glossary.md` — the open connection that carries the background state changes of one student, named in ADR-0018 and `docs/api-map.md` and absent from the glossary, which `CLAUDE.md` makes the source of the names |
| domain | new term: `Evento` joins the same table — the notice that one thing changed (`document.updated`), carrying the id and the new state and nothing else |
| domain | existing term: `PDF` keeps its meaning and its three states; nothing about the aggregate changes, only who gets told when it leaves `processing` |
| stored data | nothing to migrate and no migration: the notification is transient, there is no event table, and an event nobody heard is lost by design (ADR-0018) |
| config | none: the listener connects with `DATABASE_URL` (ADR-0005), and the 25 s keepalive and the 3 s retry are constants in the code |
| contract | `openapi.yaml` gains `GET /events` with `text/event-stream`, so `api.gen.go` and `web/src/lib/api/schema.d.ts` are regenerated and `make check-generated` keeps passing. The store does not call the typed client: `EventSource` is not `fetch` |
| front-end | `PaginatedList` gains an optional way to replace one loaded row by id, used by T-06; T-05 and T-11 pass nothing and keep behaving as they do |
| front-end | the `(app)` layout opens the channel for every screen after login, which is a side effect every screen test of `(app)` now sees — jsdom has no `EventSource`, so the screen tests stub it, as they already stub `fetch` |
| observability | an access-log line and an otelhttp span for `/api/events` are written when the connection closes, with `duration_ms` equal to the whole lifetime of the connection. The route's own duration histogram is minutes wide by nature; the other routes keep their own attribute and are not touched (ADR-0015) |
| tests | RNF-18 gains a route whose isolation is not a `404`: the contract walk of `TestContractIsolation` only covers routes carrying an id, so the channel's isolation is proven by its own test — an event of another student never arrives |

## Relations

`None - no stored-data shape change`

The notification is transient: `pg_notify` delivers at commit to whoever is listening, and
nothing is stored. No table, no column, no migration.

## Surface

| Route | In | Out | Status |
| --- | --- | --- | --- |
| `GET /api/events` | session cookie, no body and no parameter | `text/event-stream`: `retry: 3000` once, then `document.updated` events whose data is `id` · `subject_id` · `status`, and a comment line every 25 s | `200`, `401` |

## Landing

| One-way door | Literal shape | Alternative rejected |
| --- | --- | --- |
| 1. The notification channel and its payload | `SELECT pg_notify('events', json_build_object('event', 'document.updated', 'user_id', s.user_id, 'data', json_build_object('id', d.id, 'subject_id', d.subject_id, 'status', d.status))::text) FROM documents d JOIN subjects s ON s.id = d.subject_id WHERE d.id = $1`, run inside the transaction that wrote the state, so it is delivered only if that transaction commits | One channel per kind of event (`document_updated`, then `quiz_preparation_updated` in 0017): each new kind then needs its own `LISTEN` on the dedicated connection, and a kind nobody remembered to add is never delivered and never errors — a silent omission instead of a payload the listener does not know |
| 2. The stream's contract | `retry: 3000\n\n`, then `event: document.updated\ndata: {"id":"…","subject_id":"…","status":"ready"}\n\n`, and `: keepalive\n\n` every 25 s | A stream of bare `data:` frames with the type inside the JSON: `EventSource.addEventListener('document.updated')` could not route, so every consumer would parse every frame before deciding whether it is theirs, and item 0017's events would be indistinguishable from these without that parse. Polling was already rejected by ADR-0018 |
| 3. Streaming from inside the generated strict handler | a hand-written response type implementing `VisitGetEventsResponse(w http.ResponseWriter) error`, which sets the headers and then flushes each frame with `http.NewResponseController(w).Flush()` — not a `http.Flusher` type assertion, which fails because `telemetry.statusWriter` embeds the `ResponseWriter` interface and only implements `Unwrap()` | Registering `GET /api/events` directly on the `ServeMux` ahead of the generated router: the route then has no `SessionScopes` in its context, so the one route that holds a connection open for minutes would be the only one whose authentication is hand-rolled instead of the `authenticate` middleware's, and it would leave `openapi.yaml` describing a route the generated code does not serve (ADR-0010) |

- The hub, the listener, the store and their packages are placement: the repo's conventions
  answer where they go, and a refactor moves them.
- The optional row replacement on `PaginatedList` is a component contract inside this
  repository, reversible by a refactor of its three callers.

## Criteria

### S1: a PDF finishes processing on T-06 with no reload (P1)

The student sends a PDF, keeps reading the screen, and the row turns into a page count or a
refusal on its own.

**Acceptance Criteria**

1. WHEN the transaction that leaves a PDF `ready` or `rejected` commits THEN the system SHALL emit a PostgreSQL notification on channel `events` whose payload carries `event` as `document.updated`, the owner's `user_id`, and `data` with the PDF's `id`, `subject_id` and `status`.
2. IF the transaction that would leave a PDF `ready` or `rejected` is rolled back THEN the system SHALL emit no notification for that PDF.
3. WHEN a request carrying a valid session cookie reaches `GET /api/events` THEN the API SHALL answer `200` with `Content-Type: text/event-stream` and hold the connection open.
4. IF a request to `GET /api/events` carries no valid session cookie THEN the API SHALL answer `401` with the `unauthenticated` Problem Details of ADR-0013.
5. WHEN the API reads a notification on channel `events` THEN it SHALL write one `document.updated` frame, whose data is the payload's `data` object, to every open connection of the `user_id` the payload names, flushed before the write returns.
6. IF a notification names a `user_id` other than the one a connection belongs to THEN the API SHALL write nothing to that connection (RNF-18).
7. WHILE a connection to `GET /api/events` is open with no event to send, the API SHALL write a comment line to it every 25 s.
8. WHEN T-06 receives a `document.updated` event whose `subject_id` is the subject it has open THEN the screen SHALL read `GET /api/documents/{document_id}` and show that PDF's new state in its own row, wherever that row is among the pages already loaded, with no page reload.
9. IF a `document.updated` event names a `subject_id` other than the one T-06 has open THEN the screen SHALL issue no request.
10. WHEN the row of a PDF on T-06 goes from `processing` to `ready` THEN it SHALL show the page count as the ready row of frame `9:334` draws it, with no `processando` mark left on it.
11. WHEN the row of a PDF on T-06 goes from `processing` to `rejected` THEN it SHALL show the refusal mark and the reason of RF-14 as the rejected row of frame `9:334` draws it.
12. IF the read of `GET /api/documents/{document_id}` that an event triggered fails THEN T-06 SHALL leave the row as it is and show no error message, because the student took no action to be told about.

**Independent test:** send a PDF on T-06 in the DEV environment with the worker running, do not
touch the browser, and watch the row become a page count.

### S2: the channel survives a drop on either side (P2)

A connection that breaks — the browser's or the API's — leaves no screen showing a state that is
no longer true.

**Acceptance Criteria**

13. WHEN a connection to `GET /api/events` opens THEN the API SHALL write `retry: 3000` before any event, so a browser that loses the connection opens a new one after 3 s.
14. WHEN the channel connects or reconnects THEN T-06 SHALL re-read the first page of its PDF list with the search term in use, so a state that changed while the channel was down reaches the screen.
15. IF the API's listen connection to PostgreSQL is lost THEN the API SHALL close every open event connection, so each browser reconnects and re-reads instead of holding a channel that no longer hears the database.
16. IF the API's listen connection to PostgreSQL is lost THEN the API SHALL open a new one and listen again, without the process exiting.
17. IF a connection's pending frames fill its buffer THEN the API SHALL close that connection instead of making the listener wait on a client that is not reading.
18. WHEN a browser closes its connection to `GET /api/events` THEN the API SHALL release that subscriber, leaving the hub with no subscriber for a closed connection.
19. The API SHALL listen for notifications on one connection of its own, never one taken from the pool the requests use (ADR-0018).
20. WHILE the channel has not connected, T-06 SHALL re-read the first page of its PDF list when the tab regains focus (ADR-0018).

**Independent test:** with a PDF processing, stop and start the `api` process; the screen
reconnects on its own and shows the state the database holds.

## Out of scope

| Excluded | Why |
| --- | --- |
| The `quiz_preparation.updated` event | item 0017 creates the data it would carry; the channel it travels on is what this item builds, and the payload's `event` key is what carries it then with no new `LISTEN` |
| Replay of events missed while disconnected (`Last-Event-ID`, a stored event log) | the screen re-reads its state on every connection and reconnection (AC 14), so a lost event never leaves it wrong, and ADR-0018 chose exactly this instead of a log |
| An event for a PDF that was created or deleted | the creation is answered to the tab that uploaded it, and the deletion is item 0013 |
| T-05 reacting to events | `document_count` counts PDFs in every status, so a PDF leaving `processing` changes nothing T-05 shows |
| A cap on how many connections one student may hold | see Assumptions |

## Assumptions

| Assumption | Chosen default | Rationale | Confirmed? |
| --- | --- | --- | --- |
| An event for a PDF that is not among the rows T-06 has loaded (sent from another tab) | ignore it, beyond the re-read of AC 14 | the list holds keyset pages, and a row inserted outside them would sit in a position no cursor accounts for; the next connection or navigation brings it in | n |
| How many connections one student may hold at once | no cap in this item | RNF-09 is 50 simultaneous students, which ADR-0018 counts as some dozens of connections held by cheap goroutines; a cap needs a product rule about which tab loses its channel | n |
| How many frames a connection may fall behind before it is closed (AC 17) | a buffer of 8 frames per connection | one event per PDF transition and 10 s of processing make a burst of 8 a client that is not reading at all, and closing it costs that client one reconnect and one re-read | n |

**Open questions:** none - all resolved or logged above.

## Observable

| Surface | Decision | Landing |
| --- | --- | --- |
| screen T-06 | a PDF row reaching `ready` or `rejected` while the screen is open | AC 8, AC 10, AC 11 |
| screen T-06 | loading state of the row being re-read | n/a - the row keeps the state it already shows until the read answers, and frame `9:334` draws no waiting form for a row that is already on screen |
| screen T-06 | error state of the read an event triggered | AC 12 |
| screen T-06 | empty state | existing - "Envie o primeiro PDF" of item 0011; an event whose PDF is not a loaded row is the Assumptions row above |
| screen T-06 | unauthorised | existing - the API client sends the browser to the login on a `401` with code `unauthenticated` (RF-05) |
| screen T-06 | destructive action confirms | n/a - this item adds no action to the screen; it only changes what a row shows |
| screen T-06 | density and ordering | existing - RF-19's order and the lifting of uploads and refusals, unchanged: a row that changes state keeps its place |
| API `GET /api/events` | response shape | AC 3, AC 5, AC 7, AC 13 |
| API `GET /api/events` | error shape and codes | AC 4 |
| API `GET /api/events` | who may call it | AC 4, AC 6 |
| API `GET /api/events` | what happens at the rate limit | n/a - the IP limiter of ADR-0015 covers `POST /api/client_errors` only, and no per-user cap is set in this item (Assumptions) |
| API `GET /api/events` | versioning | n/a - the API carries no version (ADR-0010) and the only client ships with it |
| command or scheduled task | — | n/a - this item adds none; the periodic tasks are item 0015 |
| document `docs/glossary.md` | structure and what the reader does next | existing - two terms join the existing table in its existing form (Impact) |
| collection being organised | — | n/a - nothing is grouped, named or deduplicated here |

## Sources

- `docs/backlog/0012-canal-de-eventos.md` - the three "Pronto quando" lines, which AC 8, AC 14 and AC 6 carry.
- ADR-0018 - the mechanism: SSE per tab, `NOTIFY` in the transaction, the event as a hint, the re-read on connect, the 25 s comment, the focus fallback.
- `docs/api-map.md#canal-de-eventos` - the route, the event names and the `{ id, subject_id, status }` payload.
- Figma `XDERoAhkZwIy6XKTCa31Tk`, frames `9:334` and `31:1333` (**binding**) - how a T-06 row looks in each state the events reach, which AC 10 and AC 11 name.
