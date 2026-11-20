# LESSONS - auto-maintained by scripts/lessons.py

> Machine-owned. Do NOT hand-edit. Changes are overwritten on the next `lessons.py` write.
> Canonical state lives in `.specs/lessons.json`. Edit lessons only via the script.
> promote_threshold=2 distinct features · window_days=45 · quarantine_threshold=2

## Confirmed (load these at Plan/Checks)

Corroborated across multiple features. Safe to apply as guidance.

_none_

## Candidates (under observation - do NOT load as guidance yet)

Seen once or not yet corroborated. Tracked, not trusted.

### L-001 - Before a check names the CSS class of a Figma component, read the instance's Variant property in Figma; a look-alike variant passes every copy and order test.
- signal: `spec_deviation` · recurrence: 1 feature(s) · scope: `web` · harmful: 0
- features: password-reset
- evidence: C42, round 1: frame 31:1240 instance 31:1297 Variant=Secondary, check had .button-ghost (web)
- last seen: 2026-10-28T21:30:47Z

### L-002 - A component that draws its border with box-shadow must restore the focus ring in its own :focus-visible rule, with a test that requires it for every such variant.
- signal: `ac_gap` · recurrence: 1 feature(s) · scope: `web` · harmful: 0
- features: password-reset
- evidence: C44, round 2: web/src/lib/styles/app.css .button-secondary box-shadow hid the :focus-visible ring (web)
- last seen: 2026-10-28T21:30:47Z

### L-003 - Keep every .env value free of spaces and shell metacharacters: the same file is sourced by the shell and read by make's include, which disagree on quotes.
- signal: `spec_deviation` · recurrence: 1 feature(s) · scope: `config` · harmful: 0
- features: password-reset
- evidence: plan Landing door 4, C15: SMTP_FROM=IA Study <...> broke sourcing .env (config)
- last seen: 2026-10-28T21:30:47Z

### L-004 - A screenshot proof enumerates every state the screen's checks name, holding transient ones (loading, failure) with a preload script that stubs fetch.
- signal: `ac_gap` · recurrence: 1 feature(s) · scope: `web` · harmful: 0
- features: password-reset
- evidence: C45, round 2: tests/dev/dev_env_test.sh captured 6 of 10 screen states (web)
- last seen: 2026-10-28T21:30:47Z

### L-005 - A screenshot proof must assert a selector unique to the state it captures, not only that the files differ
- signal: `ac_gap` · recurrence: 1 feature(s) · scope: `dev-proofs` · harmful: 0
- features: delete-account
- evidence: C31 - tests/dev/dev_env_test.sh:811 (dev-proofs)
- last seen: 2026-10-29T14:34:25Z

### L-006 - Count a deleted parent's child rows by the foreign key value captured before the deletion, never through a join on the parent row
- signal: `spec_precision_gap` · recurrence: 1 feature(s) · scope: `postgres` · harmful: 0
- features: delete-account
- evidence: C20 - tests/dev/dev_env_test.sh:751 (postgres)
- last seen: 2026-10-29T14:34:25Z

### L-007 - Give every error branch the screen renders its own check, including the generic request failure the wireframe does not draw
- signal: `ac_gap` · recurrence: 1 feature(s) · scope: `web` · harmful: 0
- features: delete-account
- evidence: M-08 - web/src/routes/(app)/conta/+page.svelte:117 (web)
- last seen: 2026-10-29T14:34:26Z

### L-008 - A check's proof command must name a test-name filter that matches every test the claim relies on
- signal: `spec_precision_gap` · recurrence: 1 feature(s) · scope: `checks` · harmful: 0
- features: delete-account
- evidence: C30 - .specs/features/delete-account/checks.md:118 (checks)
- last seen: 2026-10-29T14:34:26Z

### L-009 - Re-run every DEV proof in the verifier's own environment before closing a feature, because a browser-driven proof can depend on state the author's run happened to have
- signal: `gate_fail` · recurrence: 1 feature(s) · scope: `dev-proofs` · harmful: 0
- features: delete-account
- evidence: validate_verification.py delete-account exit 1 (dev-proofs)
- last seen: 2026-10-29T14:34:26Z

### L-010 - Prove a keyboard convention at the mechanism the HTML spec defines it in: implicit submission is a click on the form's default button, so click that button instead of calling form.requestSubmit(), which submits with the form as submitter and ignores the button's disabled state
- signal: `spec_precision_gap` · recurrence: 1 feature(s) · scope: `web` · harmful: 0
- features: delete-account
- evidence: C35 - web/src/routes/(app)/conta/page.test.ts:217 (web)
- last seen: 2026-10-29T15:09:10Z

### L-011 - A vacuity guard must record a before count for every table the assertion counts, including the parent row the catalogue walk never returns
- signal: `spec_precision_gap` · recurrence: 1 feature(s) · scope: `postgres` · harmful: 0
- features: delete-account
- evidence: C16 - api/internal/app/account/deletion_test.go:137 (postgres)
- last seen: 2026-10-29T15:09:15Z

### L-012 - Before a check cites go test -run with a subtest name, run it and read the count: a pattern that matches no subtest exits 0 with '[no tests to run]', which is a green check with no test behind it.
- signal: `gate_fail` · recurrence: 1 feature(s) · scope: `api` · harmful: 0
- features: documents
- evidence: api/internal/adapters/in/http/subjects_test.go:537 (api)
- last seen: 2026-11-17T22:36:55Z

### L-013 - A count that filters by status needs a case with rows of another status in the same subject, or dropping the filter leaves every assertion green.
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `api` · harmful: 0
- features: documents
- evidence: api/internal/adapters/out/postgres/db/subjects.sql.go:63 (api)
- last seen: 2026-11-17T22:36:55Z

### L-014 - Name the Test policy row's file from the code that decides, not from the adapter that runs it: a dispatch moved into the service layer leaves its branch rows with no own-layer proof.
- signal: `spec_deviation` · recurrence: 1 feature(s) · scope: `api` · harmful: 0
- features: documents
- evidence: api/internal/app/document/document.go:296 (api)
- last seen: 2026-11-17T22:36:55Z

### L-015 - A new migration takes over 'the last migration' from the previous item's test: run the whole package, not only the proofs a check names, because a regression inside an unnamed existing test is invisible to a per-proof run.
- signal: `gate_fail` · recurrence: 1 feature(s) · scope: `api` · harmful: 0
- features: documents
- evidence: api/migrations/migrations_test.go:110 (api)
- last seen: 2026-11-17T22:36:55Z

### L-016 - Assert the not-found branch of any lookup-and-mutate helper, not only the case that finds a row
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `web-components` · harmful: 0
- features: events-channel
- evidence: web/src/lib/components/paginated-list.svelte:61 (web-components)
- last seen: 2026-11-20T14:59:35Z

### L-017 - Give every behaviour named in the plan's Assumptions a check, because an assumption the code implements is a branch nothing else asserts
- signal: `ac_gap` · recurrence: 1 feature(s) · harmful: 0
- features: events-channel
- evidence: plan.md Assumptions row 1
- last seen: 2026-11-20T14:59:44Z

### L-018 - Classify every file the item changes under the Test policy rows, including a shared component that only gains a method
- signal: `ac_gap` · recurrence: 1 feature(s) · scope: `web-components` · harmful: 0
- features: events-channel
- evidence: checks.md Test policy evidence (web-components)
- last seen: 2026-11-20T14:59:44Z

### L-019 - Open every binding Figma frame in one session before the rate limit, because a frame nobody saw cannot be recorded as checked
- signal: `gate_fail` · recurrence: 1 feature(s) · harmful: 0
- features: events-channel
- evidence: verification.md Binding sources
- last seen: 2026-11-20T14:59:44Z

## Quarantined (failed when applied - ignore)

A confirmed lesson that recurred alongside failure. Kept for the maintainer to review.

_none_
