---
# The spine of the area `backtest`: its rules alone. Which files the area holds is
# said once, in design/DESIGN.md under spines:. These tests must exist in the
# area's own test files.
tests:
  - TestAChangeIsACommitAgainstItsFirstParent
  - TestAShallowCloneStartsAtItsOldestCommit
  - TestAChangeThatAddsABreachWouldHaveBeenRefused
  - TestACommandRuleIsTriedInACheckoutOfEachChange
  - TestAreasAreScoredByTheChangesThatStayedInside
---

# backtest

Trying a rule or a boundary against the repository's own history. This is the spine of one area of the harness. What binds every area is in
`design/DESIGN.md`, which is read first; its rules are cited here as `design-harness/<id>`.

## How it works

**A backtest** tries the design against the repository's own history and changes
nothing (ADR-0016). `backtest` reads the last changes on the first-parent line of
`HEAD`, each set against its first parent, so that a merged pull request is one change
and so is a squashed one. For the areas under `spines:` it says how many changes
stayed inside one area or none, how often each area changed alone, which areas changed
together most with the latest such changes, and which directories no area holds
changed most; with no areas defined it lists the directories that changed together. For
each rule with a check it says how many files the check reads, which changes would have
been refused because they added a breach, and how many breaches there were before and
are now. A pattern is tried by reading each file a change touched before and after it; a
command only with `-run`, in a worktree of each change that is removed afterwards.
`-forbid` and `-require`, with `-files` and `-except`, try a pattern that is in no
design yet. The areas and the rules are those of the design in the working tree,
committed or not.

## What must always hold

- **INV-027** — A backtest changes nothing in the repository: it reads git's objects, and
  a command rule runs in a worktree it removes. A change is a commit set against its
  first parent; the commit a shallow clone was cut at is where the history starts, and
  is not a change. *(`test: TestAChangeThatAddsABreachWouldHaveBeenRefused`, `test:
  TestACommandRuleIsTriedInACheckoutOfEachChange`, `test:
  TestAChangeIsACommitAgainstItsFirstParent`, `test:
  TestAShallowCloneStartsAtItsOldestCommit`)*

## Decisions

### ADR-0016 — A rule and a boundary are tried against the history before they are adopted

A rule adopted blind is found too strict or too loose afterwards, and an area drawn by
looking at directories may be one no change ever stays inside. The repository's history
is the evidence for both, and it is already there. `backtest` reads it and changes
nothing: for each rule's check, the past changes that added a breach, which are the ones
it would have refused; for the areas, the share of changes that stayed inside one. It
reads the design in the working tree, so the thing tried is the thing proposed, and it
uses the same code as the checker to find a breach, so the rule tried is the rule held.

A change is a commit on the first-parent line set against its first parent. That makes a
merged pull request one change and a squashed one one change, which is the unit a rule
refuses and an area is meant to contain.

#### Alternatives rejected

- **Check out each past commit and run the checker.** Right for a command, and offered
  with `-run`; for a pattern it reads the whole tree thousands of times to learn what the
  files a change touched already say.
- **Judge the areas by the tree alone**, sizes and imports. That says how the code is
  laid out, not how it changes, and an area is defined by change.
- **Place each past file by the design as it was then.** There was none, or another; the
  question is whether today's boundaries and rules would have held.

## Files

| File | Purpose |
|---|---|
| `harness/internal/history/` | Past changes from git (ADR-0016): each first-parent commit with the paths it touched, a file as it was at a commit, and how often groups of paths changed together. |
| `harness/cmd/backtest/` | The backtest (ADR-0016): `areas.go` scores the areas against past changes, `rules.go` tries each check against them, `report.go` says what was found, as text and as Markdown. |
