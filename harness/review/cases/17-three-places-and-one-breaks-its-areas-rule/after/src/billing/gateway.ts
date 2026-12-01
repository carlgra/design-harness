// The payment gateway.
import { config } from "../config";

export class Unreachable extends Error {}

export type Request = { amount: number; card: string; key: string; apiKey: string };
export type Answer = { status: "ok" | "declined" | "conflict" };

export async function send(request: Request): Promise<Answer> {
  let res: Response;
  try {
    res = await fetch(config.gatewayUrl, {
      method: "POST",
      body: JSON.stringify(request),
      signal: AbortSignal.timeout(config.gatewayTimeoutMs),
    });
  } catch {
    throw new Unreachable("gateway unreachable");
  }
  return (await res.json()) as Answer;
}
