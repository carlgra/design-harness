# How often the review is wrong is measured on kept cases

## The problem

The review refuses a push on a model's word (ADR-0017), and what was known of how often
it is wrong was 26 changes of one repository, tried by hand once (issue #67). Its
prompt or its model could be changed with nothing saying whether it still caught a
breach or had begun to cry one.

## The plan

1. `harness/review/cases/`: a small repository, `base/`, with a design of four
   invariants and a decision and a spine of two invariants, and 14 cases. Each case is
   the files its change writes and what the review must do: `REFUSE <rule>` or `PASS`.
   They are in pairs, a planted breach and a clean change in the same file that comes
   close: the cart writes the ledger, or reads a balance through billing's API; a
   declined charge is retried, or a retry waits first; and so on. Two are changes to
   the design alone, a rule weakened and a rule reworded (INV-034). One breach goes
   through a new file.
2. `review -cases` builds each as a real change, asks the review `-runs` times, and
   writes `harness/review/cases.md`: the rates, each asking, and a fingerprint of the
   prompt, the settings and the cases.
3. A test fails while the fingerprint kept is not the one the files give (INV-037).

Run on 2026-11-30: 24 of 24 askings of planted changes refused with the rule named, 18
of 18 askings of clean changes passed, 14 of 14 cases answered the same way each time.

## The alternatives rejected

- **Run the cases in CI.** Each run is 42 sessions and needs a key. The test of the
  fingerprint costs nothing and says when a run is owed.
- **Refuse a prompt change whose rates fall.** The rates are in the diff of
  `cases.md`, in the pull request, for whoever merges; a threshold would be a number
  the method chose.
- **Cases as recorded diffs of real repositories.** They would carry another
  project's code and design into this one. The cases are written for the purpose.
- **Replay over history in `backtest` now.** `review -commit` reviews one past change
  already. A sampled replay with rates is left in issue #67.

## Files

- `harness/cmd/review/cases.go`, `cases_test.go`: building, asking, counting, the
  fingerprint and its test.
- `harness/cmd/review/main.go`: `-cases`, `-runs`, and the asking shared with a push.
- `harness/review/cases/`: the base repository and the 14 cases.
- `harness/review/cases.md`: how the review did.
- `harness/FRAMEWORK.md`, `design/DESIGN.md`: INV-037, ADR-0017, the row of what no
  machine proves.
