// What the cart costs, in minor units.
export type Line = { sku: string; price: number; quantity: number };

export function total(lines: Line[]): number {
  return lines.reduce((sum, l) => sum + l.price * l.quantity, 0);
}

// A member pays a tenth less, rounded down to a whole minor unit.
export function memberTotal(lines: Line[]): number {
  const full = total(lines);
  return full - Math.floor(full / 10);
}
