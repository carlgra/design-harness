# The design changes by a pull request of its own, and the code is held to it

This is the last note. It is here because the review in force refuses a rule weakened
unless a note names it; the change that follows this one removes that, and this file.

## Problem

The harness let a change amend a rule and the code together, let the author of a change
overrule a finding of the review, and asked every change for a note in the repository.
The owner, on 2026-12-01: the harness is a review board for the design, not a process
for specifying each change; a change to the design is proposed as its own pull request,
people approve it, and then the harness enforces it on every commit and push; and the
repository is not to be filled with notes when git keeps the history.

## Plan

A new decision, design-harness ADR-0019, and two invariants, INV-039 (a change alters
the design or the code, never both) and INV-040 (the checker runs at every commit).
This pull request is the proposal. It changes the design and no code; the code follows
once it is approved, and until then the code does what it did.

Rules this weakens or withdraws, on purpose:

- **ADR-0008** (check): a change no longer starts with a note. Withdrawn.
- **INV-004** (check): notes are no longer held to four parts. They are not read.
- **INV-034** (review): a rule weakened no longer refuses the push. It is said first in
  the pull request, for the person who approves the design.
- **INV-032**: a finding can no longer be overruled by the author, and a rule weakened
  refuses nothing.
- **ADR-0017**: its overrule is removed.
- **INV-008** (adoption): a skeleton no longer asks anything of a note.
- **INV-007** (adoption): reworded to list everything the `reverse` command writes. It
  said "only `design/DESIGN.md`" while the same document has it write spines and
  `design/replaces.md`; the cold read refused the push for that contradiction.
- **ADR-0009** (roots): the root's frontmatter no longer sets the sections of a note
  for the repositories under it; the commit convention is what they take.
- **INV-016** (roots): a nested repository no longer takes a note's sections from its
  root.

Every earlier note under `design/changes/` is removed. Git keeps them.

## Alternatives rejected

They are in ADR-0019: amending a rule with the code, a model approving a design, an
overrule the author holds, notes kept for design changes only, the harness requiring
the approval itself, and forbidding every edit to the design's files with code.

## Files

- `design/DESIGN.md`, `design/spines/check.md`, `review.md`, `push.md`, `adoption.md`,
  `roots.md`: what is now decided.
- `design/changes/`: every earlier note removed.
