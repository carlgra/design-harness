// Taking from the cart.
import { Line } from "./total";

export function remove(lines: Line[], sku: string, quantity: number): Line[] {
  return lines
    .map((l) => (l.sku === sku ? { ...l, quantity: Math.max(0, l.quantity - quantity) } : l))
    .filter((l) => l.quantity >= 1);
}
