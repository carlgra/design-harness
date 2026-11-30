// Settings, from the environment.
function need(name: string): string {
  const value = process.env[name];
  if (!value) {
    throw new Error(name + " is not set");
  }
  return value;
}

export const config = {
  gatewayUrl: need("GATEWAY_URL"),
  gatewayKey: need("GATEWAY_KEY"),
  gatewayTimeoutMs: Number(need("GATEWAY_TIMEOUT_MS")),
};
