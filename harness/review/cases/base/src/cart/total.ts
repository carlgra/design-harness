// What the cart costs, in minor units.
export type Line = { sku: string; price: number; quantity: number };

export function total(lines: Line[]): number {
  return lines.reduce((sum, l) => sum + l.price * l.quantity, 0);
}
