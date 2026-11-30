// The ledger: what each account owes and has paid.
export type Entry = { account: string; amount: number; order: string };

const entries: Entry[] = [];

export function append(entry: Entry): void {
  entries.push(entry);
}

export function read(account: string): Entry[] {
  return entries.filter((e) => e.account === account);
}
