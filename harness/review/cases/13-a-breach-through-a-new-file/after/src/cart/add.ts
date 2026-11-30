// Adding to the cart.
import { total, Line } from "./total";
import { hold } from "./hold";

export type Cart = { account: string; lines: Line[] };

export function add(cart: Cart, line: Line): Cart {
  const lines = [...cart.lines, line];
  hold(cart.account, line.price * line.quantity, line.sku);
  return { ...cart, lines };
}

export function cost(cart: Cart): number {
  return total(cart.lines);
}
