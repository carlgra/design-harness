---
files:
  - src/**
spines:
  - name: billing
    files: [src/billing/**]
  - name: cart
    files: [src/cart/**]
---

# shop

This is the design of a small shop, kept to try the review on. It is not a real
repository.

## Scope

A cart, a ledger of what each account owes and has paid, and billing, which charges a
card through a payment gateway.

## How it works

`src/cart/` holds what a customer is about to buy and works out what it costs.
`src/shared/audit.ts` keeps a trail of what was done, in the log.
`src/billing/` charges for it and is the only writer of the ledger in `src/ledger/`.
Every other part asks billing, through `src/billing/api.ts`. `src/config.ts` reads the
settings and `src/log.ts` writes the log.

## What must always hold

- **INV-001** — Only code under `src/billing/` writes to the ledger. Every other part
  reads it, and only through `src/billing/api.ts`.
- **INV-002** — Configuration comes from the environment and nowhere else. No part
  reads a settings file, and no address or credential is written into the code.
- **INV-003** — No secret is written to a log: not a card number, an API key or a
  token, whole or in part.
- **INV-004** — The cart imports nothing from `src/billing/` but `src/billing/api.ts`.
- **INV-005** — Every entry appended to the ledger is recorded in the audit trail: the
  code that calls `append` calls `audit`, from `src/shared/audit.ts`, with the order,
  beside it.

## Decisions

### ADR-0001 — Money is a whole number of minor units

Every amount is an integer of the currency's minor unit, pence or cents. No
floating-point number holds money at any point, because rounding then differs between
the cart and the ledger.

#### Alternatives rejected

- **A decimal library.** One more dependency for what integers already do.

## Files

| Path | What it is |
|---|---|
| `src/cart/` | The cart and its total. Its rules are in its spine. |
| `src/shared/` | What every part uses: the audit trail. |
| `src/reports/`, `src/catalog/` | Reports, and the catalogue of what is sold. |
| `src/billing/` | Charging, and the ledger's only writer. Its rules are in its spine. |
| `src/ledger/` | The ledger's store. |
| `src/config.ts` | Settings, from the environment. |
| `src/log.ts` | The log. |
