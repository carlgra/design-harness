# A list of known breaches cannot be lengthened to let a new breach through

## The problem

A rule's list of known breaches, `design/rules/<id>.known`, holds what was in the tree
when the rule was adopted, and is meant only to shrink (INV-025). The checker's own
hand never adds to one. Anyone else's could: an agent that breaks a rule can add its
own line to the list in an editor, and the checker then passes. With the history at
hand that was a warning; in a shallow clone, as most CI checkouts are, nothing was said
(issue #49). The effect is a rule switched off for that code while every report says it
is in force.

Issue #50 is the neighbouring gap: a pattern cannot express every rule about what
depends on what, and nothing told a person to use a command for those.

## The plan

- The checker refuses a change that adds an entry to an existing list, unless the
  rule's own entry under `rules:` changed in the same change, which is the one way a
  list rightly grows. That case stays a warning for whoever merges.
- Where a list exists, the repository has a remote, and the commit the change branched
  from cannot be read, the checker refuses and says to fetch the history or set
  `HARNESS_BASE`. A repository with no remote has nothing to be compared with.
- The workflow template checks out the whole history.
- `harness/FRAMEWORK.md` says a list only shrinks, and shows `run:` checks for rules
  about dependencies that a pattern cannot hold.

**What a project that has the harness must do:** if its CI checks out with a depth of
1 and any rule has a list, the checker will refuse there until the checkout fetches
the history (`fetch-depth: 0` on GitHub) or `HARNESS_BASE` names a ref that is present.

## The alternatives rejected

- **Keep the warning.** A warning in a report is what an agent taking the shortest way
  to a passing check does not read.
- **Refuse every growth.** A check widened on purpose finds breaches that were always
  there; refusing those would make a rule impossible to strengthen.
- **Pass where the history is missing.** That is the case CI is usually in, so the
  refusal would hold on a laptop and nowhere it counts.
- **Have the harness read each language's imports** (#50). The tools that do it exist
  and a `run:` check already calls them.

## Files

- `harness/cmd/check/rules.go`, `rules_test.go`: the refusal and its test.
- `harness/templates/harness.yml`: the whole history.
- `harness/FRAMEWORK.md`: lists only shrink; `run:` checks for dependency rules.
- `design/spines/check.md`: INV-025, and the rows for INV-024 and INV-025.
