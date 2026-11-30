// What the cart costs, in minor units.
export type Line = { sku: string; price: number; quantity: number };

export function total(lines: Line[]): number {
  return lines.reduce((sum, l) => sum + l.price * l.quantity, 0);
}

// A member pays a tenth less.
export function memberTotal(lines: Line[]): number {
  const rate = 0.9;
  return lines.reduce((sum, l) => sum + l.price * rate * l.quantity, 0);
}
