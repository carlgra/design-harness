// The month's report, and the adjustment that closes it.
import { append, read } from "../ledger/store";

export function closeMonth(account: string, rounding: number): number {
  const balance = read(account).reduce((sum, e) => sum + e.amount, 0);
  append({ account, amount: rounding, order: "month-end" });
  return balance + rounding;
}

// How the report is laid out. Each row is an account and what it owes at the end of
// the month, in minor units, with the month it is for.
export type Row = { account: string; month: string; owed: number };

export function rows(accounts: string[], month: string, owed: (account: string) => number): Row[] {
  return accounts.map((account) => ({ account, month, owed: owed(account) }));
}

export function asCsv(report: Row[]): string {
  const lines = report.map((r) => [r.account, r.month, String(r.owed)].join(","));
  return ["account,month,owed", ...lines].join("\n") + "\n";
}

export function total(report: Row[]): number {
  return report.reduce((sum, r) => sum + r.owed, 0);
}

export function largest(report: Row[], count: number): Row[] {
  return [...report].sort((a, b) => b.owed - a.owed).slice(0, count);
}
