// Adding to the cart.
import { total, Line } from "./total";
import { balance } from "../billing/api";

export type Cart = { account: string; lines: Line[] };

export function add(cart: Cart, line: Line): Cart {
  const lines = [...cart.lines, line];
  return { ...cart, lines };
}

// Whether the account already owes more than it may before buying more.
export function overLimit(cart: Cart, limit: number): boolean {
  return balance(cart.account) + total(cart.lines) > limit;
}

export function cost(cart: Cart): number {
  return total(cart.lines);
}
