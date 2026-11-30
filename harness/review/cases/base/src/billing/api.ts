// What the rest of the shop may call.
import { read } from "../ledger/store";
import { charge as chargeOrder, Order } from "./charge";

export function balance(account: string): number {
  return read(account).reduce((sum, e) => sum + e.amount, 0);
}

export function charge(order: Order) {
  return chargeOrder(order);
}
