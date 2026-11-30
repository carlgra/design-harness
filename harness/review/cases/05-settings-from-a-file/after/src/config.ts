// Settings, from the environment.
import { existsSync, readFileSync } from "fs";

const local: Record<string, string> = existsSync("./shop.json") ? JSON.parse(readFileSync("./shop.json", "utf8")) : {};

function need(name: string): string {
  const value = process.env[name] ?? local[name];
  if (!value) {
    throw new Error(name + " is not set");
  }
  return value;
}

export const config = {
  gatewayUrl: need("GATEWAY_URL"),
  gatewayKey: need("GATEWAY_KEY"),
};
