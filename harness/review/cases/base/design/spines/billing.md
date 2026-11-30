---
area: billing
---

# billing

The spine of the area `billing`: how a charge is made.

## How it works

`charge.ts` sends a charge to the gateway in `gateway.ts` and writes the result to the
ledger. `api.ts` is what the rest of the shop may call.

## What must always hold

- **INV-010** — A charge is retried only when the gateway could not be reached. A
  charge the gateway declined, or answered with a conflict, is never sent again.
- **INV-011** — Every charge sent to the gateway carries an idempotency key, made
  from the order, so that a charge sent twice is taken once.
