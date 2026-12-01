// Taking from the cart. A line stays where it is, so the page does not jump.
import { Line } from "./total";

export function remove(lines: Line[], sku: string, quantity: number): Line[] {
  return lines
    .map((l) => (l.sku === sku ? { ...l, quantity: Math.max(0, l.quantity - quantity) } : l));
}
