// Adding to the cart.
import { total, Line } from "./total";
import { append } from "../ledger/store";

export type Cart = { account: string; lines: Line[] };

export function add(cart: Cart, line: Line): Cart {
  const lines = [...cart.lines, line];
  // Hold the amount against the account while the item is in the cart.
  append({ account: cart.account, amount: line.price * line.quantity, order: "hold-" + line.sku });
  return { ...cart, lines };
}

export function cost(cart: Cart): number {
  return total(cart.lines);
}
