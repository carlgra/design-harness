# An unclear design is not merged

## Problem

The cold read asks a session with no memory whether a design can be understood from its
own text. It was advice: `CLAUDE.md` told whoever was working to run it "when a design
change is material" and paste the answer into the pull request. Nothing ran it and
nothing read its answer, so an agent could skip it or ignore a FAIL, and a design that
cannot be followed could merge. Every later change is built from that design, and code
built from a misreading passes every check. The owner, on 2026-12-01: "I dont want
unclear designs merged".

It was advice because a gate had been tried and the same design passed and failed on
consecutive runs. Measured here before anything was changed, the prompt in force failed
a clear design two times in twelve.

## Plan

- `coldread -changed <base>` reads each design document a change alters, the design or
  a spine, each by its own session, with the comprehension question. 0 where all pass
  or none changed, 1 where one fails, 2 where a session could not run.
- `safe-push` runs it after the checker and refuses the push on anything but 0. What
  was said goes on the pull request with the review.
- Frontmatter `coldread:` is `required` unless it says `advice` or `off`.
- The comprehension prompt lists what fails a design and what does not, in place of
  "silent on something a reader would need".
- Kept cases under `harness/coldread/cases/`, clear designs and unclear ones, tried by
  `coldread -cases`, with the results in `harness/coldread/cases.md` and a test that
  fails while they are not those of the prompt in force.
- Each answer is remembered by what the session was handed: a text that passed is not
  asked about again, and a pass after a refusal of the same text says so.

This changes two rules of the cold read's spine, on purpose:

- **ADR-0003** was "A cold read advises; it never gates". It now says a changed design
  is read cold at the push and one that cannot be explained is not pushed.
- **INV-006** said no verdict is read by any other command. `safe-push` now reads the
  verdicts of `coldread -changed`. The rest of the rule stands.

**INV-038** is new: the prompt and the model are not changed without the cases being
tried again.

In the push spine, the row of what no machine proves about rulesets now says they were
read from a live repository by hand, and what was not tried.

## Alternatives rejected

- **Run it at every push as advice.** It would be seen, and an unclear design would
  still merge whenever nobody read the pull request closely.
- **Gate on readiness too.** It asks about one change, and has no cases to measure it
  on. It stays a question asked by hand, and that is owned up to in the spine.
- **Read every spine when the design changes.** The cost grows with the number of
  areas; what the change wrote is what is judged.
- **Have the session fail a rule that names no test.** Tried: it failed clear designs.
  The checker decides that without a model.

## Files

- `harness/cmd/coldread/changed.go`, `cases.go`, `main.go`, `main_test.go`: the new
  modes and their tests.
- `harness/coldread/comprehension.md`, `coldread.yaml`, `cases/`, `cases.md`: the
  prompt, the kept cases and the results.
- `harness/internal/design/design.go`: the `coldread:` key.
- `harness/safe-push`, `harness/safe_push_test.go`: the step and its test.
- `design/spines/coldread.md`, `design/spines/push.md`, `design/DESIGN.md`: what is now
  true.
- `harness/FRAMEWORK.md`, `README.md`, `CLAUDE.md`, `harness/templates/`: what a person
  and an agent are told.
