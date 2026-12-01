# Working in design-harness

<!-- design-harness:begin -->
Read `README.md`, then `design/DESIGN.md`. The method this repository works by is in
`harness/FRAMEWORK.md`.

## Rules

1. **The design is what has been decided, and the code is held to it.** Read the design
   for the part you are changing and keep its rules. A change to code needs nothing
   else: branch, write it, push. The checker runs at every commit and the push has the
   change reviewed against the design; where either refuses, change the code. Nothing
   you write excuses code from a rule, and nothing is written into the repository to
   describe a change.
2. **A change to the design is a proposal, in a pull request of its own.** Adding,
   changing, weakening or removing a rule or a decision, moving an area's boundary, or
   changing a setting in the design's frontmatter is never done in the same change as
   code: the checker refuses a change that alters both. Propose it alone, say why in
   the commit message, and stop there: a person reads it and approves it, and only
   once it is merged is code written against it. Such changes are rare once a project
   is established. The one thing that changes with code is the lists that account for
   it, `files:` and `tests:` in a design's frontmatter.
3. **`design/DESIGN.md` is the design, and it is current state.** What the repository is
   for, how it works, what must always hold, every decision in force with its reason and
   what was rejected, and which files realise it. It is edited in place when a decision
   changes, with the reason in the commit; git is its history. Its frontmatter lists the
   globs the code lives under and the tests that must exist, and the checker refuses a
   source file the design does not account for or a named test that does not exist.
   Decisions and invariants keep their ids, so a citation such as `ADR-0007` always lands.
4. **Never commit on `main`, and never run `git push`.** Branch first, `feat/<what>` or
   `fix/<what>`, or as `branches:` in the design's frontmatter says where it is set, and
   push with `harness/safe-push`, which runs the checker and opens the pull request. A
   person merges.
5. **A new decision is recorded; a change within the decisions in force is not one.** Add
   or amend a decision in `design/DESIGN.md` only when something is newly decided, reversed
   or renamed. Tuning a value a decision already constrains is code. Only what
   must be governed goes in the design: a choice inside one function or file, which
   whoever edits it can see and change safely, stays in the code.
6. **A rule's breach is mended, never listed.** Where the checker refuses a breach of a
   rule (`rules:` in the design or a spine), change the code. The lists under
   `design/rules/` hold the breaches that were there when a rule was adopted and only
   shrink: never add a line to one, and when you mend a listed breach run
   `go -C harness run ./cmd/check -known` to take it off.
   The push also has the change read against the design and the spine of each area it
   touches, and refuses one that breaks a rule. Change the code. Where you think the
   rule itself is wrong or is being misread, say so to the person you are working for
   and propose a change to it on its own (rule 2); never switch the review off. Push only with `safe-push`: a change pushed any other way was not reviewed.
   Before you hand a change over, run `harness/safe-push --check`: it runs everything a push
   runs and pushes nothing, so what you hand over is known to pass.
7. **Anything found and not finished is an issue before the conversation ends**, with what
   was seen and what it needs.

## Before you build

Run the checker, `go -C harness run ./cmd/check`, then read `design/DESIGN.md` for the
part you are about to change. Where the design divides the code into areas (`spines:` in its
frontmatter), each area's own rules are in its spine, `design/spines/<area>.md`:
`go -C harness run ./cmd/check -for <path>...` names the documents to read for the paths
you are about to change. Read those, and not the spines of other areas. If a rule you need is not there, propose it
(rule 2). Where a change alters the design or a spine, `harness/safe-push` has each altered
document read by a session with no memory, and refuses the push where it cannot explain
the repository from it: the document must say what it found missing. To ask before you
push, `go -C harness run ./cmd/coldread -only comprehension`, with `-spine <area>` for
an area.

## Setup after clone

```
harness/hooks/install
```
<!-- design-harness:end -->

## This project

<!-- design:project:begin -->
- This repository is the method's own, and `harness/` is what `bootstrap` copies into
  other people's projects. Nothing under `harness/` may refer to anything outside it, and
  nothing in it may name a particular project: a path, a remote, a person.
- Test with `go -C harness test ./...`; the checker's `validate:` runs vet and the tests.
  `TestBootstrappingAnExistingProjectLeavesItPassingAndOverwritesNothing` runs the real
  `bootstrap` against a throwaway repository and takes a few seconds.
- A change to `harness/templates/CLAUDE.md` is made to the block between the marks in this
  file too: this file is that template, filled in. A change to a rule there is made in
  `harness/templates/CLAUDE.nested.md` as well, which is the same rules for a repository
  under a root.
- The shell scripts are POSIX `sh`, not bash. They run on macOS and Linux as they come.
- A test is named for the fault it catches, as a sentence, and the design names it.
- The prompts under `harness/coldread/`, `harness/reverse/` and `harness/review/` are
  code, and what they tell a session is tried before it is trusted. After a change to
  `harness/review/review.md`, its settings or its cases, run
  `go -C harness run ./cmd/review -cases` and commit `harness/review/cases.md`. After a
  change to `harness/coldread/comprehension.md`, its settings or its cases, run
  `go -C harness run ./cmd/coldread -cases` and commit `harness/coldread/cases.md`.
- The design is divided into seven areas, each with a spine under `design/spines/`. A
  rule of one area goes in its spine; `design/DESIGN.md` holds what binds them all.
<!-- design:project:end -->
