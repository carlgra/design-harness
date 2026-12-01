---
tests: []
---

# cart

The spine of the area `cart`: what a customer is about to buy.

## How it works

`add.ts` adds a line, `remove.ts` takes one off or lowers its quantity, and `total.ts`
works out what the cart costs.

## What must always hold

- **INV-020** — No line of a cart has a quantity below one. Lowering a line's quantity
  to nothing removes the line.
