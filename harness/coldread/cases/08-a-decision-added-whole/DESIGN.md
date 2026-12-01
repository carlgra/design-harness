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

There are three parts.

- **intake** (`src/intake/`) receives a scan event from a carrier over HTTP. It checks
  the event names a parcel, a place and a time, refuses one that does not, and hands a
  good one to the ledger. It stores nothing itself.
- **ledger** (`src/ledger/`) holds every event of every parcel in a Postgres table, `parcel_events`, in
  the order received. It is the only part that reads or writes that table. A parcel's
  status is worked out from its events each time it is asked for; it is not stored.
- **notify** (`src/notify/`) asks the ledger for a parcel's status after each new event
  and, when the status differs from the last one it sent, emails the customer.

Settings (the database address, the mail server, the port) come from environment
variables, read once in `src/config.ts`.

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

### ADR-0003 — One email per change of status

Notify remembers the last status it sent for each parcel, in its own table
`notified`, which only `src/notify/` reads or writes. Two events that leave the status
unchanged send one email, not two.

Rejected: an email per event, which a customer reads as noise.

## Files

| File | Purpose |
|---|---|
| `src/intake/` | Receives and checks scan events (INV-003). |
| `src/ledger/` | The events table and status (INV-001, INV-002, ADR-0001, ADR-0002). |
| `src/notify/` | Emails a customer when status changes, and the `notified` table (ADR-0003). |
| `src/config.ts` | Reads every setting (INV-004). |
