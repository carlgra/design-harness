# Working in design-harness

<!-- design-harness:begin -->
Read `README.md`, then `design/DESIGN.md`. The method this repository works by is in
`harness/FRAMEWORK.md`.

## Rules

1. **Design before code.** A change to code starts with a short note under
   `design/changes/<date>-<slug>.md` in four parts: the problem, the plan, the alternatives
   rejected, and the files to change and why. It ends with `design/DESIGN.md` saying what
   is now true. The note is kept. `harness/templates/change.md` is the shape.
2. **`design/DESIGN.md` is the design, and it is current state.** What the repository is
   for, how it works, what must always hold, every decision in force with its reason and
   what was rejected, and which files realise it. It is edited in place when a decision
   changes, with the reason in the commit; git is its history. Its frontmatter lists the
   globs the code lives under and the tests that must exist, and the checker refuses a
   source file the design does not account for or a named test that does not exist.
   Decisions and invariants keep their ids, so a citation such as `ADR-0007` always lands.
3. **Never commit on `main`, and never run `git push`.** Branch first, `feat/<what>` or
   `fix/<what>`, or as `branches:` in the design's frontmatter says where it is set, and
   push with `harness/safe-push`, which runs the checker and opens the pull request. A
   person merges.
4. **A new decision is recorded; a change within the decisions in force is not one.** Add
   or amend a decision in `design/DESIGN.md` only when something is newly decided, reversed
   or renamed. Tuning a value a decision already constrains is code. Only what
   must be governed goes in the design: a choice inside one function or file, which
   whoever edits it can see and change safely, stays in the code.
5. **A rule's breach is mended, never listed.** Where the checker refuses a breach of a
   rule (`rules:` in the design or a spine), change the code. The lists under
   `design/rules/` hold the breaches that were there when a rule was adopted and only
   shrink: never add a line to one, and when you mend a listed breach run
   `go -C harness run ./cmd/check -known` to take it off.
   The push also has the change read against the design and the spine of each area it
   touches, and refuses one that breaks a rule. Change the code, or amend the rule in
   the design in the same change with the reason; only where the review is wrong, list
   the finding in the change's note under `Overruled` with why. Never switch the review off.
   A change that weakens a rule of the design says so in its note, by the rule's id, or
   it is refused. Push only with `safe-push`: a change pushed any other way was not reviewed.
6. **Anything found and not finished is an issue before the conversation ends**, with what
   was seen and what it needs.

## Before you build

Run the checker, `go -C harness run ./cmd/check`, then read `design/DESIGN.md` for the
part you are about to change. Where the design divides the code into areas (`spines:` in its
frontmatter), each area's own rules are in its spine, `design/spines/<area>.md`:
`go -C harness run ./cmd/check -for <path>...` names the documents to read for the paths
you are about to change. Read those, and not the spines of other areas. If what you need is not there, that is the first thing to
fix. Where a change alters the design or a spine, `harness/safe-push` has each altered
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
  code: a change to what a session is told is a change with a note. After a change to
  `harness/review/review.md`, its settings or its cases, run
  `go -C harness run ./cmd/review -cases` and commit `harness/review/cases.md`. After a
  change to `harness/coldread/comprehension.md`, its settings or its cases, run
  `go -C harness run ./cmd/coldread -cases` and commit `harness/coldread/cases.md`.
- The design is divided into seven areas, each with a spine under `design/spines/`. A
  rule of one area goes in its spine; `design/DESIGN.md` holds what binds them all.
<!-- design:project:end -->
