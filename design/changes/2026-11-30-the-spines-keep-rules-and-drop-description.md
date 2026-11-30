# The spines keep their rules and drop what only describes the code

## The problem

When the design was divided into areas, each spine's *How it works* was the old text
moved across. A cold read listed it as needing no governing: exit codes, flags, how
each answer of the server is sorted, every edge of which note is read. The code and
its tests state those. The cost is that whoever changes one area, a person or an agent,
reads hundreds of lines to find the few rules that bind them and misses some, and the
session that reviews each change is handed the same weight (issue #48).

## The plan

- *How it works* is rewritten in the four largest spines, `adoption`, `check`, `push`
  and `roots`: what each part is, the frontmatter keys it reads, what a person needs
  to use it, and pointers to the rules below. No invariant, decision, row of what no
  machine proves, or file row is changed in any of them.
- In `design/DESIGN.md`, the paragraph on `internal/design` is cut to what binds every
  command.
- ADR-0005's account of which file `bootstrap` writes the rules to and which runner
  it gives CI is a rule of adoption alone. It moves, word for word with its five
  rejected alternatives, to the `adoption` spine as ADR-0018, and ADR-0005 points to
  it. ADR-0005 so binds less than it did, and that is the intent.

The design is 565 lines; the largest spine is 262. A project that has the harness
need do nothing.

## The alternatives rejected

- **Delete *How it works* from the spines.** A reader with only the document must
  still learn what the area's parts are and what its frontmatter keys mean.
- **Cut the invariants too.** Each names its tests and is what the review holds a
  change to. Whether each still earns its place is a separate question, rule by rule.

## Files

- `design/spines/adoption.md`, `check.md`, `push.md`, `roots.md`: *How it works*.
- `design/spines/adoption.md`: ADR-0018, from ADR-0005.
- `design/DESIGN.md`: ADR-0005 and the paragraph on `internal/design`.
