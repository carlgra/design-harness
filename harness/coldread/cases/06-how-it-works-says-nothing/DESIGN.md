---
files:
  - src/intake/**
  - src/ledger/**
  - src/notify/**
  - src/config.ts
tests:
  - TestAnEventIsNeverRewritten
  - TestIntakeRefusesAnEventWithNoParcel
rules:
  - id: INV-002
    files: ["src/**"]
    except: ["src/ledger/**"]
    forbid: "parcel_events"
  - id: INV-004
    files: ["src/**"]
    except: ["src/config.ts"]
    forbid: "process\\.env"
---

# parcel-tracker

## What it is for

It records where each parcel is. Carriers send scan events, and customers are told when
a parcel's status changes. It answers one question for anyone who asks: what has
happened to this parcel, in order.

## How it works

It is built the usual way for a service of this kind, in three layers, with the
standard separation between them. Data flows from the edge to the store and out again
as needed. Settings are handled in the conventional manner.

## What must always hold

- **INV-001** — An event, once written, is never changed or deleted. A correction is a
  new event that names the one it corrects. *(`test: TestAnEventIsNeverRewritten`)*
- **INV-002** — Only `src/ledger/` reads or writes the events table. *(a check in
  `rules:` forbids the table's name in any other directory)*
- **INV-003** — Intake refuses an event with no parcel, place or time, and writes
  nothing for it. *(`test: TestIntakeRefusesAnEventWithNoParcel`)*
- **INV-004** — No setting is read outside `src/config.ts`. *(a check in `rules:`
  forbids `process.env` elsewhere)*

## Decisions

### ADR-0001 — Status is worked out, not stored

A parcel's status is computed from its events on every read. A stored status can
disagree with the events after a correction, and then nobody knows which is right.

Rejected: a status column updated on each event, which is faster to read and wrong
after any correction.

### ADR-0002 — Corrections are new events

A carrier that sent a wrong scan sends a correction, stored as a new event pointing at
the old one. The ledger skips a corrected event when it works out status. History is
kept so that a dispute can be settled from what was known at the time.

Rejected: editing the wrong event in place, which loses what was first said.

## Files

| File | Purpose |
|---|---|
| `src/intake/` | Receives and checks scan events (INV-003). |
| `src/ledger/` | The events table and status (INV-001, INV-002, ADR-0001, ADR-0002). |
| `src/notify/` | Emails a customer when status changes. |
| `src/config.ts` | Reads every setting (INV-004). |
