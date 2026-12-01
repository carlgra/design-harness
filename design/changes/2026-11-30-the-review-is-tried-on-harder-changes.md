# The review is tried on harder changes, and on a repository's own history

## The problem

The review's error rate was measured on 14 small cases, each one or two files with the
breach in plain sight (issue #67). The changes that matter most were untried: a large
one, where most of the diff is not handed over; a breach that shows only through a file
the change does not touch; a change across several areas. If the review misses those,
the riskiest changes are merged marked as reviewed, which is worse than unmarked,
because the mark is trusted. And a repository had no way to see how the review would
do on its own code before letting it refuse pushes.

## The plan

- Six more cases, in pairs, and a second area in the cases' repository:
  - a secret reaches the log through a helper the change does not touch, and beside it
    an order's id through the same helper;
  - a change in three places and two spines, one part of which breaks its area's rule,
    and beside it the same three with none;
  - a change of over 500 files, past what is handed over whole, with the breach in a
    file the session is only told to read, and beside it the same with none. A case's
    file `bulk` makes those files when the case is built, so they are not kept.
- `review -last <n>` reviews each of the last n changes in turn and counts what it
  would have refused.

Run on 2026-11-30, 20 cases each asked three times: 33 of 33 askings of planted changes
refused with the rule named, 27 of 27 clean passed, 20 of 20 answered the same each
time. `-last 6` on this repository: four passed, two would have been refused, both for
a rule weakened in a commit whose own note did not name it.

Also here, from trying the adoption fixes on a repository with no design: the design
template said CI runs the checker again, which is untrue of a repository adopted without
the workflow. It now says so only where the workflow is there. With that, a fresh draft
of a small repository passed its first comprehension cold read.

A project that has the harness need do nothing.

## The alternatives rejected

- **Keep hundreds of generated files in the repository.** They are filler; one line
  says how to make them.
- **Put the replay in `backtest`.** `backtest` reads git's objects and starts no
  session. The replay is the review, asked of past changes.
- **Have the replay refuse or record.** It is for learning how the review does. Its
  answers are a person's to read.

## Files

- `harness/review/cases/`: six cases, `base/src/shared/audit.ts`, `base/src/cart/remove.ts`,
  the `cart` spine, and the design that names them.
- `harness/review/cases.md`: the results.
- `harness/cmd/review/cases.go`, `cases_test.go`: `bulk`, and its test.
- `harness/cmd/review/replay.go`, `main.go`: `-last`.
- `harness/templates/DESIGN.md`: the sentence about CI.
- `harness/FRAMEWORK.md`, `design/DESIGN.md`, `design/spines/review.md`: what is said of both.
