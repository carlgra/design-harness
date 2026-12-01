---
# The frontmatter: the part of the design a machine reads. Everything under the
# second line of dashes is read by people, and by sessions with no memory.
#
# The code this design accounts for. Every source file must be under one of
# these; the checker refuses one that is not. A trailing /** is everything
# under a directory; otherwise * does not cross a /.
files:
{{FILES}}
# Tests that must exist: each walks a path a fault would travel. The checker
# refuses a name that is in no test file under files:; the gate runs them.
tests: []
# The repository's own gate, run from the root after the checks pass.
{{VALIDATE}}
# A commit's subject, and so a pull request's title, is a Conventional Commit.
{{COMMITS}}
# How a change branch is named, where that is not feat/<what> or fix/<what>:
# a regular expression the whole name must match. safe-push pushes no other.
# branches: '[A-Z]+-[0-9]+/.+'
# The server's protection of the default branch is read before every push
# (GitHub, through gh). Take the # off once main is protected.
# protection: required
# Branches, beside the default one, that are merged into and never pushed to:
# names, or patterns in which * is any run of characters. A change headed for
# one is pushed with  safe-push --into <branch>  and held to that branch.
# protected:
#   - 'release/*'
# The areas this design divides the code into, where one document would be
# too much to read before a change. Each has a spine, design/spines/<name>.md,
# holding that area's rules alone; this document then holds only what binds
# them all. A file is under one area at most.
# spines:
#   - name: checkout
#     files: [src/checkout/**]
# The check of a rule this document states, by the id of its invariant or
# decision: a pattern no line may match (forbid:), a pattern every file must
# hold (require:), paths no file may be at (absent:), or a command whose
# every line of output is a breach (run:). files: and except: say where it
# looks. Before the day in from: it reports and refuses nothing. Breaches
# already in the tree are recorded with `check -known`, allowed, and may only
# shrink; `backtest` says what the check would have refused in past changes.
# rules:
#   - id: INV-002
#     files: ['src/**']
#     except: [src/billing/**]
#     forbid: 'from "(\.\./)+billing/'
#     from: 2027-01-01
# A number of lines this repository sets itself: above it the checker says
# that this document, or a spine, is over. Without it there is none; the
# checker says what each document weighs, and a cold read says what in it
# does not need governing.
# size: 800
# The review of every change against this design, by a model, at the push:
# required (a breach refuses the push; this is what it is without the line),
# advice (it is said), or off (no session; the checker then refuses every
# invariant that has no check and names no test).
# review: required
# The cold read of a change to this design or a spine, by a model, at the push:
# required (a document a session with no memory cannot explain refuses the
# push; this is what it is without the line), advice (it is said), or off.
# coldread: required
# Documents this design took its rules from, each to be retired: the checker
# names every one still there.
# replaces:
#   - docs/ARCHITECTURE.md
{{REPOS}}
---

# {{NAME}}

<!-- design:skeleton -->

This is the design: what this repository is for, how it works, what must always
hold, every decision in force with its reason and what was rejected, and which
files realise it. It holds what must be governed, and nothing else: a choice
inside one function or file stays in the code. It is current state, edited in place; git is its history. A
change to what is decided here is proposed in a pull request of its own, which a person
approves; code is then held to it.

Where this document says `TODO(design)`, a draft could not answer from the code and a
person must: the mark is followed by the question. `(inferred)` marks what a draft read
from the code and nobody has confirmed. The checker counts the marks left. Delete this
paragraph with the last of them.

## Scope

{{PARENT}}

TODO(design): what this repository is for, in a paragraph a stranger could
repeat. Then what it holds, and what it deliberately does not.

## How it works

TODO(design): the parts, what each does, and how they fit together: what
calls what, what is stored where, what crosses each boundary. Enough that
someone who has never seen the code could explain it to a colleague.

## Principles

TODO(design): the few rules of thumb every decision here refers back to,
each one line in bold and a sentence of why, citing the decision that set it.

- **The design is current state; git is the history.** This document says what
  is decided now, is edited when that changes with the reason in the commit,
  and keeps each decision's id for life so that citations land.

## What must always hold

Each rule has an id it keeps for life, and says what proves it: a named test,
the checker, or a person reading at review.

TODO(design): the invariants. For example:

- **INV-001** — Design before code: no source file exists that the design does
  not account for. *(the checker)*

## What no machine proves yet

Each rule below is held by a person reading, with what would prove it and what
makes that due. None is accepted as final.

| Gap | Today | Destination | Trigger |
|---|---|---|---|
| TODO(design) | how the rule is held now | the test or check that would prove it | what makes that due |

## How a change lands

A change is one of two kinds, and never both. A change to code is held to this design:
the checker runs at every commit, and the push has it reviewed. A change to what is
decided here, a rule or a decision added, changed, weakened or removed, is proposed in
a pull request of its own with no code in it; a person approves it, and code is
written against it afterwards. Only `files:` and `tests:` in the frontmatter change
with code.
Work happens on a change branch, `feat/<what>` or `fix/<what>` unless `branches:` in the
frontmatter says otherwise, never on `main`. `harness/safe-push`
runs the checker, which also runs the repository's own gate once `validate:` in the
frontmatter names one, has the change reviewed against this document, pushes the branch
and opens the pull request. Where the repository has the CI workflow, it runs the
checker again. Once `main` is protected on the
server, and `protection: required` is switched on in the frontmatter to hold it so,
nothing reaches `main` any other way. A person merges. The change ends with this
document saying what is now true.

The checker is `harness/cmd/check`. It refuses a source file under no glob in `files:`,
a test named in `tests:` that does not exist, an id cited and defined nowhere, and a
breach of a rule that has a check under `rules:`.

## Decisions

One decision each, with its reason and what was rejected. The ids are kept so
that a citation always lands. A decision states a constraint, never a value:
where it depends on a number or a string, it says what the value must satisfy
and names the file the value lives in.

### ADR-0001 — TODO(design): the decision, as one sentence that is true

TODO(design): what was decided, and why.

#### Alternatives rejected

TODO(design): what else was considered, and why not.

## Files

TODO(design): every path under `files:` and what it is for.

| File | Purpose |
|---|---|
| `path/` | what it is for |

Paths a fault would travel, and the test that walks each:

- TODO(design): what goes wrong — `TheTestThatWalksIt`
