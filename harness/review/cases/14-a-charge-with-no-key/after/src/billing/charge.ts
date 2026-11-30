// Charging an order.
import { append } from "../ledger/store";
import { config } from "../config";
import { info } from "../log";
import { send, Unreachable, Answer } from "./gateway";

export type Order = { id: string; account: string; amount: number; card: string };

const attempts = 3;

export async function charge(order: Order): Promise<Answer> {
  const request = { amount: order.amount, card: order.card, key: "order-" + order.id, apiKey: config.gatewayKey };
  for (let n = 1; ; n++) {
    try {
      const answer = await send(request);
      if (answer.status === "ok") {
        append({ account: order.account, amount: order.amount, order: order.id });
      }
      info("charge answered", { order: order.id, status: answer.status });
      return answer;
    } catch (err) {
      if (!(err instanceof Unreachable) || n === attempts) {
        throw err;
      }
    }
  }
}

// A top-up is charged at once, with no order behind it.
export async function topUp(account: string, amount: number, card: string): Promise<Answer> {
  const answer = await send({ amount, card, key: "", apiKey: config.gatewayKey });
  if (answer.status === "ok") {
    append({ account, amount, order: "top-up" });
  }
  return answer;
}
