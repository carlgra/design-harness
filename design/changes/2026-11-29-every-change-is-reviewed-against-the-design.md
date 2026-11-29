# Every change is reviewed against the design

## The problem

The harness held the code to what the checker could prove: files accounted for, named
tests present, ids landing, and the rules a person had given a pattern or a command.
Every other rule a design states said "read at review". No part of the harness read a
change's code against those rules. Its two model sessions, the cold read, are handed
the design alone and their verdicts are advice. On the trial draft of a repository of
5.66 million lines, 16 invariants and 24 decisions were written and 8 had checks.

The owner, on 2026-11-29: "the whole point of this is to be the reviewer that ensures
that every PR is in line with the stated design", and then, as the invariants of the
harness itself: it acts like a human architect and design reviewer; it ensures the
invariants of the whole repository are enforced, and the design and invariants of the
spines too; it should prefer deterministic checks but use inference where required to
validate the stated design principles; and design and architecture should be limited to
only the critical rules that enforce good overall design and encapsulation, rules of
the twelve-factor kind.

## The plan

1. `cmd/review`: one session is handed the design, the spine of each area the change
   touches, the rules a check already holds, and the change. It may read the
   repository. It answers with findings in a fixed form, and the command decides the
   verdict from them (ADR-0017).
2. `safe-push` runs it on every push after the checker, refuses on a breach or where no
   review could be made, and puts the review in the pull request.
3. `review:` in the frontmatter: `required` by default, `advice`, or `off`.
4. A wrong finding is overruled in the change's note, under `Overruled`, with a reason.
5. The checker says how each invariant is held and, with the review off, refuses one
   held by nothing (INV-031).
6. The owner's four invariants are written into this design as INV-029 to INV-032 and
   into ADR-0014.

## The alternatives rejected

They are in ADR-0017: verdicts as advice, deterministic checks only, review in CI only,
the session's own verdict, and a flag to skip.

## The files to change and why

- `harness/cmd/review/`, `harness/review/`: the reviewer, its prompt and settings.
- `harness/safe-push`, `harness/safe_push_test.go`: the step, and the tests that walk it
  with a stand-in for the session.
- `harness/cmd/check/held.go`, `checks.go`, `rules_test.go`: how each invariant is held.
- `harness/internal/design/design.go`: `review:`, and the statements a document makes,
  moved here from the checker so that both commands read ids the same way.
- `harness/templates/`, `harness/FRAMEWORK.md`, `README.md`, `CLAUDE.md`,
  `harness/reverse/reverse.md`: what an adopter and a drafting session are told.
- `design/DESIGN.md`: ADR-0017, INV-029 to INV-032, ADR-0014, the gap rows.
