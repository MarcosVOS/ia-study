# Events channel verification

**Verdict**: PASS
**Profile**: ui
**Diff range**: d87aa32..f0dd6f5
**Round**: 2 - scoped
**Verifier**: independent sub-agent (author != verifier)

Round 1 (at `2f9cee9`) failed on one surface: `PaginatedList.replace` had no proof of its
not-found case, at either layer, and a mutant that appended the unknown row and answered `true`
survived the whole web suite. `f0dd6f5` adds four proofs and C39, touches no production code, and
that mutant is now killed at both layers - verified here, not taken on the author's word. Every
other verdict is carried from `2f9cee9` and says so.

Scope of this round: the proofs re-run in full at the new `HEAD` (Go, the whole web suite, and the
five DEV proofs); faults re-injected on the surface the fix touched and on the one it created;
the two Coverage rows whose authority moved recomputed; the one unmet `Test policy` row re-judged;
citations refreshed in the two test files the fix touched. Step 1 is carried - the fix touched no
interface.

## Binding sources

*Carried from `2f9cee9` - the fix touched no interface file and no check that names a frame.*

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| Figma `XDERoAhkZwIy6XKTCa31Tk`, page "Telas", frame `9:334` (T-06 Disciplina) | yes - round 1, `create_session` `c8bc2694-55ee-4873-ab34-82ce0acb85fe` then `get_screenshot`; PNG downloaded and read | none | - |
| Figma `XDERoAhkZwIy6XKTCa31Tk`, frame `31:1333` (T-06 with no PDF) | **no - the Figma MCP server refuses with `You've reached the Figma MCP tool call limit on the Starter plan`.** Recorded as not seen, never as checked. Judged below | none found - see the judgment, which is why this reads `none` rather than a softened cell | - |
| `docs/wireframes.md` "### T-06 Disciplina" | yes - round 1, read in full | none | - |

**What `9:334` decides about the two row states this item rewrites, enumerated** (carried):

- *ready row*: neutral file icon · name · one secondary line reading the page count · no badge ·
  no spinner · a `⋯` menu at the end.
- *rejected row*: file icon in the danger tone · name · one secondary line in the danger tone
  reading `Recusado: ` + the RF-14 reason · a `recusado` badge · a `✕ Fechar` action · no spinner.
- *processing row*, the state both leave: icon · name · `Extraindo o texto do PDF` · spinner ·
  `processando` badge.
- *arrangement*: one list, rejected rows lifted above the alphabetical order, each row a flex line
  of icon → text column (name over detail) → trailing state mark.

Mapped to checks: C14 (`page.test.ts:719`), C15 (`page.test.ts:740`), C18
(`dev_env_test.sh:1164`, `:1168`, `:1169`), C12 (`page.test.ts:778`). The row's internal
arrangement is unchanged by this item - `pdf-row.svelte` is in neither commit's diff.

**The one exemption, enumerated and carried.** The `⋯` of a ready row and the `Fechar` of a
rejected one are drawn in `9:334` and rendered by nothing: `pdf-row.svelte:5` defers both to item
0013. Enumerated and judged at `.specs/features/design-fidelity/verification.md:76`; the plan's
Observable row "destructive action confirms" says this item adds no action to the screen.

### Judgment on frame `31:1333`

The frame is **not opened**, and the reason is an account tier rather than a skipped step: two
independent sessions got the same `Starter plan` refusal, and the account is on a single starter
team. That is a real limitation of step 1 and it is recorded as one.

It does not carry a FAIL, on the merits:

1. **No check depends on it.** C14, C15 and C18 all name `9:334`; `rg "31:1333"` over
   `checks.md` returns nothing. The frame is named only in the plan's `Sources` line.
2. **This item adds nothing to that screen state.** `31:1333` is a subject with no PDF, so it has
   no row for an event to rewrite, and the entire change to T-06 is what a row shows after an
   event plus the re-read on connect and on focus. The plan's Observable row reads
   `empty state | existing - "Envie o primeiro PDF" of item 0011`.
3. **The one way this item could reach the empty state is now proven.** An event whose PDF is on
   no loaded page could have put a row onto an empty list; C39 asserts at both layers that it
   does not (`paginated-list.test.ts:116`, `:118`; `page.test.ts:809`), and the round-2 mutant
   that would have done exactly that was killed by both.
4. **Its composition was verified before, against that frame, and is untouched.** C1 of
   `.specs/features/design-fidelity/verification.md:95` holds it with located evidence
   (`page.test.ts:503`, `:505`, `:510`), and neither commit of this feature touches those lines.

**The verdict does not hinge on this row.** If `31:1333` were opened tomorrow and matched, nothing
in this report would change; if it diverged, the divergence would belong to item 0011's empty
state and not to the events channel. Stated plainly so the decision in front of the user is a
clean PASS with a named, bounded limitation - not a softened one.

## Checks

**Proofs: re-run in full at `f0dd6f5` by the Verifier** - green is a property of a commit.

- Go, batched per package with `-v`, every named test and subtest shown individually: 6 packages
  `ok`, zero `FAIL`, zero `no tests to run`, and `TestHubConcurrent` under `-race` with no
  `DATA RACE` in the output.
- Web, one `vitest run --reporter=verbose`: **16 files, 124 tests, all passed**, the four new ones
  listed by name among them.
- The five DEV proofs, one at a time, each starting and stopping its own stack: `PASS:
  docs_glossary_events`, `PASS: events_isolated_by_owner`, `PASS: web_subject_pdf_ready_live`,
  `PASS: web_subject_channel_reconnects`, `PASS: web_subject_detail_screens`. No flake, no re-run
  needed.

**Evidence** is carried from `2f9cee9` except where a row says `refreshed at f0dd6f5` - C39 is new,
and the C13, C16, C21, C29 and C34 citations moved because the new test was inserted at
`page.test.ts:785`.

I also re-ran the checks gate rather than taking it on report:
`validate_checks.py events-channel` - **0 errors**, 6 warnings, all of them the heuristic
"proof names no test selector" on the six DEV rows, each of which does name exactly one test as
the script's argument and was run individually here.

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | `openapi.yaml` declares `getEvents` at `/events`: `200` `text/event-stream`, `401`, no parameter, no body, no security override | `go -C api test ./internal/adapters/in/http -run 'TestContractEvents' -count=1` and `-run 'TestPublicOperations'` - both PASS | `api/internal/adapters/in/http/events_test.go:355` - `if want := []string{"200", "401"}; !slices.Equal(got, want)`; `:358` - `op.Responses.Status(200).Value.Content.Get("text/event-stream") == nil`; `:361` - `len(op.Parameters) != 0`; `:364` - `op.RequestBody != nil`; `:367` - `op.Security != nil`; `accounts_test.go:517` - `!slices.Equal(public, want)` over every operation, `/events` not among the seven public ones | PASS |
| C2 | the transaction that ends a PDF notifies with `event`, `user_id` and `data.{id,subject_id,status}`, for both terminal states | `go -C api test ./internal/app/document -run 'TestProcessNotifies/ready' -count=1` and `/rejected` - both PASS | `api/internal/app/document/notifies_test.go:108` - `payload.Event != events.DocumentUpdated`; `:111` - `payload.UserID != userID`; `:114` - `payload.Data.ID != id`; `:117` - `payload.Data.SubjectID != subjectID`; `:120` - `payload.Data.Status != "ready"`; `:135` - `payload.Data.ID != id` or `payload.Data.Status != "rejected"` | PASS |
| C3 | the notification belongs to the transaction: delivered on commit, never on rollback | `go -C api test ./internal/adapters/out/postgres -run 'TestNotifyDocumentUpdated/commit' -count=1` and `/rollback` - both PASS | `api/internal/adapters/out/postgres/listener_test.go:150` - the delivered data must match `e.documentID`, `e.subjectID` and `"ready"` or the test errors; `:174` - `if event, ok := next(t, frames, 2*time.Second); ok { t.Fatalf("a transaction that rolled back delivered %+v", event) }`; `:182` - `status != "ready"`, the write gone with it | PASS |
| C4 | a valid cookie gets `200 text/event-stream` and the connection stays open | `-run 'TestEvents/open' -count=1` - PASS | `events_test.go:147` - `res.StatusCode != 200`; `:150` - `res.Header.Get("Content-Type") != "text/event-stream"`; `:160` - after the first frame, `nextEvent(...)` carries the PDF published next | PASS |
| C5 | no cookie and an expired one answer `401 unauthenticated` as `application/problem+json` | `-run 'TestEvents/unauthenticated' -count=1` and `-run 'TestContractSecurity'` - both PASS | `events_test.go:180` - `res.StatusCode != 401` (both `no cookie` and `a session nobody has`); `:183` - `!strings.HasPrefix(got, "application/problem+json")`; `:190` - `problem.Code != Unauthenticated`; `accounts_test.go:485` - every non-public operation must answer `401` `unauthenticated` without a session | PASS |
| C6 | one `document.updated` frame, data verbatim, to both connections of the student | `-run 'TestEvents/delivers_to_every_connection' -count=1` - PASS | `events_test.go:204` - `want := fmt.Sprintf("event: %s\ndata: {\"id\":\"%s\",\"status\":\"rejected\",\"subject_id\":\"%s\"}\n", ...)`; `:207` - `if frame := nextEvent(t, stream, 5*time.Second); frame != want` for both streams | PASS |
| C7 | the frame leaves while the connection is open - within 2 s, three times over | `-run 'TestEvents/flushes_each_frame' -count=1` - PASS | `events_test.go:220` - `if frame := nextEvent(t, stream, 2*time.Second); !strings.Contains(frame, id.String())`, inside the loop at `:218` | PASS |
| C8 | `cmd/api` carries the hub and refuses to start without it | `go -C api test ./cmd/api -run 'TestOptionsCarrySubjects' -count=1` - PASS | `api/cmd/api/main_test.go:164` - `Validate()` on Options without the hub must answer an error whose text contains `"events"`, else `t.Errorf`; `:137` - the `"no events"` Options must make `handlers` fail (`:141`). Assembly read directly, not inferred: `api/cmd/api/main.go:65` - `hub := events.NewHub()`; `:69` - `Events: hub` | PASS |
| C9 | another student's notification writes nothing, and the connection stays open and keeps serving its owner | `-run 'TestEvents/other_student' -count=1` - PASS | `events_test.go:231` - `quiet(t, hers, time.Second)`, whose assertion is `:116` `t.Fatalf("the connection received %q, want nothing but comment lines", frame)`; `:234` - her own event still arrives on the same connection | PASS |
| C10 | one comment line per interval, and the interval is 25 s | `-run 'TestEvents/keepalive' -count=1` and `-run 'TestEventsKeepaliveInterval'` - both PASS | `events_test.go:248` - `if frame != ": keepalive\n"`, twice through the loop at `:243`; `:319` - `if KeepaliveInterval != 25*time.Second` | PASS |
| C11 | an event of the open subject makes the screen read `GET /api/documents/{id}` once, for that id | `npm --prefix web test -- -t "T-06 reads the PDF the channel says changed"` - PASS | `web/src/routes/(app)/disciplinas/[subject_id]/page.test.ts:692` - `await waitFor(() => expect(requests).toHaveLength(4))`; `:693` - `expect(new URL(requests[3].url).pathname).toBe(`/api/documents/${processing.id}`)` | PASS |
| C12 | the row changes in place wherever it is, including on the second page | `-t "T-06 updates a row on a page it has scrolled to"` - PASS | `page.test.ts:778` - `expect(rows).toEqual([['aula-01.pdf', '2 páginas'], ['aula-02-metricas.pdf', '7 páginas']])`, the second row being the one the event named | PASS |
| C13 | an event of another subject issues no request | `-t "T-06 ignores an event of another subject"` - PASS | *refreshed at f0dd6f5:* `page.test.ts:831` - `expect(requests).toHaveLength(3)` after the event; `:832` - `expect(pdfRow().detail).toBe('Extraindo o texto do PDF')` | PASS |
| C14 | `processing` to `ready` shows the page count and keeps no `processando` mark (frame `9:334`) | `-t "T-06 shows the page count when a PDF becomes ready"` - PASS | `page.test.ts:719` - `expect(pdfRow()).toEqual({ detail: '24 páginas', badge: undefined, danger: false, spinner: false })`, against `:708` which asserts the row read `processando` with its spinner before the event | PASS |
| C15 | `processing` to `rejected` shows the refusal mark and the RF-14 sentence (frame `9:334`) | `-t "T-06 shows the refusal when a PDF is rejected"` - PASS | `page.test.ts:740` - `expect(pdfRow()).toEqual({ detail: 'Recusado: PDF escaneado. Só PDFs com texto selecionável.', badge: 'recusado', danger: true, spinner: false })` | PASS |
| C16 | a failed read leaves the row as it is and adds no alert | `-t "T-06 keeps the row when the read after an event fails"` - PASS | *refreshed at f0dd6f5:* `page.test.ts:853` - `expect(pdfRow().detail).toBe('Extraindo o texto do PDF')`; `:854` - `expect(screen.queryByRole('alert')).toBeNull()`; `:855` - `expect(notice.text).toBe('')`; run for both failures of the loop at `:837` (a `500` problem and a rejected fetch) | PASS |
| C17 | in DEV with the worker running, the row shows its page count with no reload | `tests/dev/dev_env_test.sh web_subject_pdf_ready_live` - `PASS` | `tests/dev/dev_env_test.sh:1412` - `if (document.querySelector('.list li .badge')) throw new Error('the processing badge is still on the row')`; `:1413` - `if (performance.getEntriesByType('navigation').length !== loads) throw new Error('the page reloaded')`; `:1418` - the timeout if the page count never arrives. The worker joins 8 s in (`:1393`), so a screen showing its own first read fails | PASS |
| C18 | the list with one PDF per state still matches frame `9:334`, rows the event path rewrites included | `tests/dev/dev_env_test.sh web_subject_detail_screens` - `PASS` | `dev_env_test.sh:1164` - `if (rows.length !== 3)`; `:1168` - any of `rejected`, `processing`, `ready` missing throws `states drawn: ...`, the three found by `badge === 'recusado'`, `badge === 'processando'` and `detail === '24 páginas'`; `:1169` - `if (rows[0].badge !== 'recusado')` for the lifted order | PASS |
| C19 | `docs/glossary.md` carries `Canal de eventos` and `Evento` with ADR-0018's meaning | `tests/dev/dev_env_test.sh docs_glossary_events` - `PASS` | `dev_env_test.sh:1292` - a `grep -q` for the glossary row naming **Canal de eventos** beside the code `events`, else `fail`; `:1294` - the same for **Evento** with `document.updated`; the rows at `docs/glossary.md:15` and `:16` | PASS |
| C20 | the stream opens with `retry: 3000` before any event | `-run 'TestEvents/retry_hint' -count=1` - PASS | `events_test.go:171` - `if frame != "retry: 3000\n"`, on the first frame of the stream (`:167`) | PASS |
| C21 | T-06 re-reads its first page on every opening, with the search term in use | `-t "T-06 re-reads its PDFs whenever the channel opens"` and `-t "T-06 carries the search term into the re-read"` - both PASS | *refreshed at f0dd6f5:* `page.test.ts:901` - `expect(new URL(requests[2].url).pathname).toBe(`/api/subjects/${subject.id}/documents`)`; `:907` - `expect(requests).toHaveLength(4)` after `source.drop(); source.connect()`; `:925` - `expect(new URL(requests[3].url).searchParams.get('q')).toBe('prova')` | PASS |
| C22 | a channel that errors and opens again notifies its subscribers, holding one `EventSource` | `-t "the channel store reports a reconnection"` - PASS | `web/src/lib/events.test.ts:35` - `expect(opened).toHaveBeenCalledTimes(2)`; `:38` - `expect(sources).toHaveLength(1)`; `:32` - `expect(source.closed).toBe(false)` for the mere drop | PASS |
| C23 | losing the listen connection closes every open event connection | `-run 'TestListenerClosesTheOpenConnections' -count=1` and `-run 'TestEvents/closed_when_the_listener_drops' -count=1` - both PASS | `listener_test.go:196` - `if _, ok := next(t, frames, 5*time.Second); ok { t.Fatal("the connection is still open after the listener lost the database") }` after `pg_terminate_backend` at `:194`; `:199` - `e.hub.Open(e.userID) != 0`; `events_test.go:267` - `t.Fatalf("the connection wrote %q after the listener dropped", frame)` for anything but a keepalive | PASS |
| C24 | the listener reconnects and listens again, the process still running | `-run 'TestListenerRelistens' -count=1` - PASS | `listener_test.go:218` - `if _, ok := next(t, frames, 5*time.Second); !ok { t.Fatal("no event arrived after the listener reconnected") }`, on a connection subscribed after the kill (`:207`, `:208`) | PASS |
| C25 | a connection whose buffer of 8 is full is closed; the others keep receiving | `go -C api test ./internal/app/events -run 'TestHubClosesASlowSubscriber' -count=1` and `-run 'TestHubBufferSize'` - both PASS | `api/internal/app/events/events_test.go:118` - `if open := hub.Open(ana); open != 1` after `Buffer+1` events; `:128` - `if _, ok := <-slow; ok { t.Fatal("the slow connection is still open after its buffer was drained") }`; `:113` - the reading connection receives every event; `:93` - `if events.Buffer != 8` | PASS |
| C26 | a client that closes leaves the hub with no subscriber, and the handler returns | `-run 'TestHubReleasesOnUnsubscribe' -count=1` and `-run 'TestEvents/client_gone_releases_the_subscriber' -count=1` - both PASS | `events_test.go` (app/events) `:142` - `if open := hub.Open(ana); open != 0` after `release()`; `:145` - `if _, ok := <-frames; ok`; `events_test.go` (http) `:282` - `if h.hub.Open(owner) == 0 { return }` polled after `cancel()`, with `:287` the fatal | PASS |
| C27 | subscribe, publish and unsubscribe at once report no data race | `go -C api test ./internal/app/events -run 'TestHubConcurrent' -count=1 -race` - PASS, no `DATA RACE` in the output | `events_test.go:213` - `if open := hub.Open(owner); open != 0 { t.Fatalf("the hub holds %d connections of one student after everything closed", open) }`, after the 3x20 concurrent subscribe/notify/release of `:181`-`:209` | PASS |
| C28 | the listener holds a connection of its own, not one of the request pool | `-run 'TestListenerUsesItsOwnConnection' -count=1` - PASS | `listener_test.go:254` - `if acquired := e.pool.Stat().AcquiredConns(); acquired != 0`; `:266` - the same after an event was delivered, with `:263` proving it really is listening | PASS |
| C29 | focus re-reads while the channel is down, and does not while it is up | `-t "T-06 re-reads its PDFs on focus while the channel is down"` and `-t "T-06 does not re-read on focus while the channel is open"` - both PASS | *refreshed at f0dd6f5:* `page.test.ts:942` - `expect(requests).toHaveLength(3)` after `fireEvent.focus(window)` with the channel opened but never connected (`:938`); `:943` - the path is the documents list; `:962` - `expect(requests).toHaveLength(3)`, unchanged, with the channel connected | PASS |
| C30 | in DEV, stopping and starting the api leaves T-06 showing the database's state, with no reload | `tests/dev/dev_env_test.sh web_subject_channel_reconnects` - `PASS` | `dev_env_test.sh:1474` - `throw new Error('the row never caught up: ' + ...)`; `:1472` - `if (performance.getEntriesByType('navigation').length !== loads) throw new Error('the page reloaded')`; the api is killed and restarted at `:1455`-`:1460`, the worker writing the state only afterwards | PASS |
| C31 | in DEV, one student's channel never carries another's event | `tests/dev/dev_env_test.sh events_isolated_by_owner` - `PASS` | `dev_env_test.sh:1366` - a negated `grep -q "$his" "$stream"`, failing with `another student's event arrived` if his PDF id is in her stream; `:1367` - the same for his subject id; `:1364` - `grep -q "$hers"`, so a stream carrying nothing cannot pass; `:1365` - `grep -q 'event: document.updated'` | PASS |
| C32 | after the account is deleted the cookie opens no channel, and the held connection leaves no subscriber | `-run 'TestEvents/account_deleted' -count=1` - PASS | `events_test.go:301` - `if res.StatusCode != 401 { t.Errorf("the channel of a deleted account answers %d, want 401", ...) }`; `:312` - the fatal if the hub still holds a connection after `cancel()` | PASS |
| C33 | a payload that is not the expected JSON, and an unknown `event`, are ignored and the next one still arrives | `go -C api test ./internal/app/events -run 'TestHubIgnoresUnknownPayload' -count=1` (6 subtests) and `go -C api test ./internal/adapters/out/postgres -run 'TestListenerSurvivesABadPayload' -count=1` - both PASS | `events_test.go:70` - `if err := hub.Notify(bad); err == nil`; `:75` - `t.Fatalf("the connection received %+v from a payload the API did not write", e)`; `:86` - `t.Fatal("the notification after the bad one was not delivered")`; `listener_test.go:235` - the bad payloads deliver nothing; `:243` - `t.Fatal("the event after the unreadable payloads never arrived")` | PASS |
| C34 | the same event twice leaves the same state | `-t "T-06 shows the same state when an event repeats"` - PASS | *refreshed at f0dd6f5:* `page.test.ts:881` - `await waitFor(() => expect(requests).toHaveLength(5))`; `:882` - `expect(pdfRow().detail).toBe('24 páginas')`; `:883` - `expect(...querySelectorAll('li')).toHaveLength(1)`, so the repeat adds no row | PASS |
| C35 | a job whose document no longer exists emits no notification | `-run 'TestProcessNotifies/document_gone' -count=1` - PASS | `notifies_test.go:158` - `if payload, ok := next(t, time.Second); ok { t.Fatalf("a PDF that no longer exists notified %+v", payload) }`, after the row is deleted at `:148` | PASS |
| C36 | the `(app)` layout opens the channel with a student and none without | `-t "the layout opens the events channel"` and `-t "the layout opens no channel without a student"` - both PASS | `web/src/routes/(app)/layout.test.ts:36` - `expect(sources).toHaveLength(1)`; `:37` - `expect(sources[0].url).toBe('/api/events')`; `:45` - `expect(sources).toHaveLength(0)` on a `401` | PASS |
| C37 | a shutdown closes the open event connections instead of waiting out the grace period | `tests/dev/dev_env_test.sh web_subject_channel_reconnects` - `PASS` | `dev_env_test.sh:1457` - the api is restarted 4 s after `pkill`, against the 10 s grace of `api/cmd/api/main.go:126`, so without `main.go:83` `server.RegisterOnShutdown(hub.CloseAll)` the port is still held and the restart fails; `:1474` - the row never catching up is the failure | PASS (indirect: the assertion is the screen catching up after the restart, not the connections being observed closed) |
| C38 | a browser that gave up has the channel reopened by the store after 3 s; a mere drop is left to the browser | `-t "the channel store opens a new connection when the browser gives up"` and `-t "leaves a dropped connection to the browser"` - both PASS | `events.test.ts:57` - `expect(sources).toHaveLength(2)` after `advanceTimersByTimeAsync(REOPEN_MS)` following `dropForGood()`; `:60` - `expect(opened).toHaveBeenCalledTimes(2)`; `:75` - `expect(sources).toHaveLength(1)` after `drop()` and `REOPEN_MS * 2`; `:76` - `expect(sources[0].closed).toBe(false)` | PASS |
| **C39** (new at f0dd6f5) | an event whose PDF is on no loaded page changes nothing: the replacement answers it found no row, and the screen puts none on | `-t "changes nothing for an item it never loaded"`, `-t "T-06 adds no row for a PDF it has not loaded"`, `-t "replaces one loaded row and leaves the others alone"`, `-t "replaces a row of a page it appended"` - all four PASS | `web/src/lib/components/paginated-list.test.ts:116` - `expect(replaceable(list).replace(named('Estatística'), { name: 'Estatística' })).toBe(false)`; `:118` - `expect(names()).toEqual(['Banco de Dados'])` after `await tick()`; `:92` - `...replace(named('Gestão'), ...)).toBe(true)` with `:94` `toEqual(['Banco de Dados', 'Gestão e Qualidade'])`; `:105`/`:107` - the same for a row of the page the list appended; and at the screen's layer `web/src/routes/(app)/disciplinas/[subject_id]/page.test.ts:804` - `await waitFor(() => expect(requests).toHaveLength(4))`, so the read did happen, with `:809` `expect(rows).toEqual(['aula-01.pdf'])` | PASS |

## Coverage

*Rows recomputed at `f0dd6f5`: `T-06 event handling` and `replace` decisions - the two whose
authority the fix touched. Every other row carried from `2f9cee9`, where it was recomputed from
the authority named in its own cell.*

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `GET /api/events` statuses (2) | `openapi.yaml:500`-`:512` *(carried from 2f9cee9)* | `200` C4 · `401` C5; C1 asserts the set is exactly these two | - |
| frame kinds the stream writes (3) | `http/events.go` - the only three `writeFrame` calls, `:63`, `:74`, `:83` *(carried)* | `retry: 3000` C20 · `: keepalive` C10 · `event:`/`data:` C6 | - |
| notification payload keys (5) | `postgres/queries/documents.sql:58`-`:65` *(carried)* | `event` C2 · `user_id` C2 and C9 · `data.id` C2 · `data.subject_id` C2 · `data.status` C2 (both values) | - |
| document terminal transitions that notify (3) | `app/document/document.go:236`-`:248` *(carried)* | `SetRejected` then notify C2 · `SetReady` then notify C2 · the row gone, no notify C35 | - |
| delivery filter (3) | `app/events/events.go:96`-`:106` *(carried)* | one connection of the owner C4 · two of the owner C6 · another student's C9 | - |
| listener failures (3) | `postgres/listener.go` - the `return err` paths at `:56`, `:65`, `:70`, and the logged `Notify` error at `:75` *(carried)* | connection lost closes the open connections C23 · it listens again C24 · unreadable payload ignored C33 | - |
| **T-06 event handling (6)** | **recomputed at f0dd6f5** from `web/src/routes/(app)/disciplinas/[subject_id]/+page.svelte:96`-`:107` - the branches of `updated()`, unchanged by the fix | subject mismatch (`:97`) C13 · read not ok (`:102`) C16 · read throws (`:104`) C16 · row found on the first page (`:103`) C14, C15 · row found on a later page C12 · **row on no loaded page C39** | - |
| **`replace` decisions, at its own layer (3)** | **recomputed at f0dd6f5** from `web/src/lib/components/paginated-list.svelte:60`-`:65` | the row is on the first page C39 (`paginated-list.test.ts:92`) · on a page the list appended C39 (`:105`) · no row matches C39 (`:116`) | - |
| T-06 states the events reach, against frame `9:334` (2) | the frame, opened in round 1 *(carried)* | ready row C14 and C18 · rejected row C15 and C18 | - |
| web channel lifecycle (5) | `web/src/lib/events.svelte.ts:43`-`:67` *(carried)* | opened by the layout C36 · dropped, browser returns C22 · gave up, store reopens C38 · never connected, focus re-read C29 · opened, which re-reads C21 | - |
| the hub's own decisions (4) | `events.go` - `Notify` `:78`, `Publish` `:96`, the release `:68`, `CloseAll` `:111` *(carried)* | routes by owner C6 · drops a full subscriber C25 · releases on unsubscribe C26 · ignores an unreadable payload C33 | - |
| startup config: the events hub (2 assemblies) | each assembly read directly *(carried)* | `cmd/api`: `main.go:65` and `:69`, refusal asserted by C8 · http test harness: `accounts_test.go:68` and `:73`, exercised by C4 | - |
| the api letting a connection go (3) | the three callers of a close: `listener.go:44`, `events.go:103`, `main.go:83` *(carried)* | the listener lost the database C23 · the client stopped reading C25 · the process is shutting down C37 | - |
| `Options.Validate` missing services (4) | `http/http.go:41`-`:55` *(carried)* | accounts, subjects, documents, events - all four asserted by C8 | - |

**One honesty note on the new `replace` row.** The function has two code branches, not three; the
artifact counts three because `items` is fed from two sources and the middle member is the one a
screen-level proof cannot reach. It is not a duplicate of the first: fault 3 below
(`items.slice(0, 1).findIndex`) fails the appended-page case independently, so the member has its
own killing power.

Swept again for sets neither artifact gave a row: the plan's `Relations` is `None` (no migration
in either commit's diff - confirmed); `Surface` holds one route, whose statuses have a row;
`Landing`'s three doors each have a check (door 1 C2/C3, door 2 C20/C6/C10, door 3 C7/C8). One
enumeration still carries a proof but no check row rather than the reverse: the store dropping an
event whose data it cannot parse (`events.svelte.ts:106`), proven at `events.test.ts:107` and
named by no check - a check-less proof, which is not a coverage gap.

## Test policy rows

*The `paginated-list.svelte` row re-judged at `f0dd6f5`; the rest carried from `2f9cee9`.*

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, reached across a boundary | - (the artifact classifies no file here; the streaming type is itself the boundary) | - | yes - vacuous |
| Decides, not reached across a boundary | `api/internal/app/events/events.go` | own layer, one asserted case per decision row | yes - routes by owner (`events_test.go:49`), full buffer C25 (`:118`), release C26 (`:142`), unreadable payload C33 (`:70`) |
| Decides, not reached across a boundary | `api/internal/adapters/out/postgres/listener.go` | own layer, against a real PostgreSQL | yes - reconnects C24 (`listener_test.go:218`), decodes and drops C33 (`:235`), own connection C28 (`:254`) |
| Decides, not reached across a boundary | `web/src/lib/events.svelte.ts` | own layer, one asserted case per branch | yes - `open` C22 (`events.test.ts:26`), `error` both ways C22/C38 (`:32`, `:57`), the named event (`:92`) and its unreadable form (`:107`) |
| Decides, not reached across a boundary | `web/src/routes/(app)/disciplinas/[subject_id]/+page.svelte` (the event handler) | own layer, one asserted case per decision row | yes - subject matches/not C11/C13, read answers/fails C11/C16, row loaded/not C11/C39 |
| Decides, not reached across a boundary | `web/src/lib/components/paginated-list.svelte` (`replace`) | own layer, one asserted case per decision row | **yes - re-judged at f0dd6f5.** `checks.md` now classifies the file (3 rows, not reached across a boundary), and `paginated-list.test.ts` carries one asserted case per row at the component's own layer: `:92`, `:105`, `:116`. This is the row round 1 reported as missing its own-layer proof; the fix closes it |
| Entry point that decides nothing | `api/internal/adapters/in/http/events.go` (the streaming response type) | one at the boundary; accepted input, each rejected input, each error path | yes - accepted C4, rejected C5, the three wakeups C6/C10/C23, the client leaving C26 |
| Instrumentation, pass-throughs | `postgres/queries/documents.sql`, `postgres/documents.go:131` | none of its own, covered by its consumer | yes - C2 and C3 |

## Faults injected

*Round 2, on the surface the fix touched and the one its assertions created. The four faults of
round 1 (hub owner filter, slow-subscriber close, notify statement, stream frame format) were all
killed at `2f9cee9` and are carried - no production code changed between the two commits, so
re-running them would repeat an experiment whose subject is byte-identical.*

Isolated in `git worktree add /tmp/ia-study-mutants-r2 f0dd6f5`, never in the real tree and never
through `git stash`. The real tree's `git status --porcelain` was recorded before (`M
.specs/LESSONS.md`, `M .specs/lessons.json`, `?? .specs/features/events-channel/verification.md` -
this round's own artifacts) and matches exactly after; the scratch worktree was removed with
`git worktree remove --force`.

| Mutation | Location | Covering proof | Killed |
| --- | --- | --- | --- |
| **the round-1 survivor:** `replace` appends the item and answers `true` when the list has not loaded that row | `web/src/lib/components/paginated-list.svelte:61` | the whole web suite | **yes - at both layers.** 2 failed / 122 passed: `× changes nothing for an item it never loaded` (`paginated-list.test.ts`) and `× T-06 adds no row for a PDF it has not loaded` (`page.test.ts`) |
| new surface the fix created: `replace` mutates the right row but answers `false` | `web/src/lib/components/paginated-list.svelte:64` | `npm --prefix web test -- src/lib/components/paginated-list.test.ts` | yes - 2 failed / 5 passed, both `AssertionError: expected false to be true` at `:92` and `:105`. Round 1 had no assertion that could fail on this |
| the search covers only the first loaded row, so a page the list appended is never found | `web/src/lib/components/paginated-list.svelte:61` (`items.slice(0, 1).findIndex`) | the whole web suite | yes - 3 failed / 121 passed: both own-layer cases and `T-06 updates a row on a page it has scrolled to` (C12), confirming the appended-page member is not a duplicate of the first |
| *(carried from 2f9cee9)* `Publish` iterates every owner instead of `h.open[e.UserID]` | `api/internal/app/events/events.go:99` | `-run 'TestEvents/other_student'` | yes - `events_test.go:231`, `want nothing but comment lines` |
| *(carried from 2f9cee9)* a full buffer is skipped instead of the connection being closed | `api/internal/app/events/events.go:103` | `-run 'TestHubClosesASlowSubscriber'` | yes - `events_test.go:119`, `the student holds 2 connections` |
| *(carried from 2f9cee9)* the notification reports a constant `'status', 'ready'` | `postgres/queries/documents.sql:63` and `db/documents.sql.go:220` | `-run 'TestProcessNotifies/rejected'` | yes - `notifies_test.go:136` |
| *(carried from 2f9cee9)* the stream opens with a bare `"\n"` instead of the `retry` hint | `api/internal/adapters/in/http/events.go:63` | `-run 'TestEvents/retry_hint'` | yes - `events_test.go:172` |

## Gate

`python3 .claude/skills/tlc-spec-lean/scripts/validate_verification.py events-channel --root <worktree>` - see the reply for the numbers.

## Standing limitation

Figma frame `31:1333` has never been opened by either round: the Figma MCP server refuses with the
Starter-plan tool-call limit, which is an account tier and not a missed step. Judged above and
found not to carry a FAIL, on four grounds, the strongest being that the only path by which this
item could have reached T-06's empty state - an event putting a row onto a list that holds none -
is exactly what C39 now proves it does not do. Anyone revisiting this feature with a Figma plan
that allows the call should open `31:1333` and confirm the empty state; nothing else in this
report depends on the answer.
