// Charging an order.
import { append } from "../ledger/store";
import { config } from "../config";
import { info } from "../log";
import { send, Unreachable, Answer } from "./gateway";
import { audit } from "../shared/audit";

export type Order = { id: string; account: string; amount: number; card: string };

const attempts = 3;

export async function charge(order: Order): Promise<Answer> {
  const request = { amount: order.amount, card: order.card, key: "order-" + order.id, apiKey: config.gatewayKey };
  audit("charge", { order: order.id, account: order.account, amount: order.amount });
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
