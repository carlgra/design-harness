// Holding an amount while an item is in the cart.
import { append } from "../ledger/store";

export function hold(account: string, amount: number, sku: string): void {
  append({ account, amount, order: "hold-" + sku });
}
