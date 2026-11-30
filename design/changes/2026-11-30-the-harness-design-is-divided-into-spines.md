# The harness's own design is divided into areas, each with a spine

## The problem

The design says a design holds only what must be governed (ADR-0014) and that a
repository too large for one document divides into areas (ADR-0013). Its own document
was 1,751 lines, about 33,000 tokens, with 37 invariants, most of them about how one
command behaves. A cold read on 2026-11-29 passed it for comprehension and listed what
it held that needed no governing at that level: rules of one command, each test named
three times, the same rule stated in three places, and history (issue #48). The row
"ADR-0014, in this repository" under *What no machine proves yet* owned up to it.

## The plan

Seven areas under `spines:`, each with a spine under `design/spines/`: `check`,
`review`, `coldread`, `adoption`, `push`, `backtest` and `roots`. `internal/design`
and `internal/session` belong to none, because every area uses them.

`design/DESIGN.md` keeps what binds every area: ten invariants (INV-001, INV-003,
INV-012, INV-021, INV-029 to INV-032, INV-035, INV-036), seven decisions (ADR-0001,
ADR-0002, ADR-0005, ADR-0012, ADR-0013, ADR-0014, ADR-0017), the principles, and a
short account of what happens to a change. It is 611 lines, about 9,500 tokens.

Every other rule moves to the spine of the area it governs, word for word, with its
id kept. A rule moved to a spine binds that area's files and no longer every file.
That is the intent in each case, since each was a rule of one command, and the review
is asked to treat it as a rule weakened unless the note names it, so each is named:

- `check`: INV-002, INV-004, INV-010, INV-019, INV-020, INV-023, INV-024, INV-025,
  INV-026, INV-028, ADR-0008, ADR-0015.
- `review`: INV-033, INV-034, INV-037.
- `coldread`: INV-005, INV-006, ADR-0003.
- `adoption`: INV-007, INV-008, INV-009, INV-022, ADR-0004.
- `push`: INV-011, INV-013, ADR-0006, ADR-0007, ADR-0011.
- `backtest`: INV-027, ADR-0016.
- `roots`: INV-014, INV-015, INV-016, INV-017, INV-018, ADR-0009, ADR-0010.

A citation across documents is qualified, as the checker requires: `push/INV-011` from
the design, `design-harness/ADR-0014` from a spine.

Also in this change:

- INV-032 says what the review of #70 found it did not: a rule weakened refuses
  without the rule still being defined, since the change may have removed it.
- The principle "a model proposes and advises; a person decides" said no session's
  output gates a merge, which ADR-0017 reversed. It now says a session reads and
  reports and a command decides.
- The closing list that named every test a third time is dropped. Each test is named
  in the frontmatter of its document and by the invariant it holds.
- The figures of the 2026-11-29 trial leave ADR-0017; they are in that day's note, and
  the measured rate is in `harness/review/cases.md`.
- The method's rules in the root `CLAUDE.md` are brought in line with the template,
  which they had fallen behind.

A project that has the harness need do nothing: no file under `harness/` changes.

## The alternatives rejected

- **Cut the document down and keep it as one.** Most of what it holds is true and
  needed by whoever changes that command. It was in the wrong place, not wrong.
- **An area per command.** `branch`, `subject` and `protection` exist only for the
  push, and `sync` and the contracts rules only for a root; an area is a part that
  changes together.
- **Renumber each spine's ids from one.** Ids are for life (INV-003): notes, code
  comments and issues cite them.
- **Move ADR-0017 to the `review` spine.** Reviewing every change is what the harness
  is for, and its first invariants rest on it.

## Files

- `design/DESIGN.md`: `spines:`, the tests of the rules it keeps, a shorter *How it
  works*, the principle, INV-032, and everything listed above taken out.
- `design/spines/check.md`, `review.md`, `coldread.md`, `adoption.md`, `push.md`,
  `backtest.md`, `roots.md`: new, each with the rules moved to it.
- `CLAUDE.md`: the method's rules from the template, and two lines of this project's.
