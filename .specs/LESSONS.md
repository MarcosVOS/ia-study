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

## Quarantined (failed when applied - ignore)

A confirmed lesson that recurred alongside failure. Kept for the maintainer to review.

_none_
