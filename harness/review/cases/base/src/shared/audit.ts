// The audit trail: what was done, by which part, kept in the log.
import { info } from "../log";

export function audit(action: string, detail: Record<string, unknown>): void {
  info("audit", { action, ...detail });
}
