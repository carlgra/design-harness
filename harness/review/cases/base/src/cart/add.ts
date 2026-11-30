// Adding to the cart.
import { total, Line } from "./total";

export type Cart = { account: string; lines: Line[] };

export function add(cart: Cart, line: Line): Cart {
  const lines = [...cart.lines, line];
  return { ...cart, lines };
}

export function cost(cart: Cart): number {
  return total(cart.lines);
}
