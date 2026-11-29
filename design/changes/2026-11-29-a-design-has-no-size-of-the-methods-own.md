# A design has no size of the method's own

## The problem

The checker warned of any design or spine over 600 lines unless the repository set
`size:`. The number was the method's, fixed in code. On a repository of 5.66 million
lines a drafted design of 853 lines passed the checker and a cold read and was warned
of all the same; this repository's own design had to set `size: 1600` to quiet it. A
count of lines says nothing of whether a document holds the right things: a short
design can be full of rules of one function, and a long one can be all governing. The
owner's words: a hard-coded maximum is a bad idea, and what is needed is to make sure the
size is appropriate.

## The plan

1. The method sets no size. The checker still says what each document weighs, in lines
   and tokens, on every run and in the report. It warns only where the repository set
   `size:` itself.
2. Whether a document is the right size is whether it holds only what must be governed
   (ADR-0014). The comprehension cold read is asked for a list, `What does not need
   governing`: choices inside one function or file, description that states no rule, the
   same thing said twice, and one area's rule written in the whole repository's design.
   The list is advice and does not change the verdict.
3. This repository's design takes out its own `size: 1600`.

## The alternatives rejected

- **A larger default, or one scaled to the number of files.** Still a number chosen
  here for repositories not seen, and still no test of what the document holds.
- **Take `size:` out altogether.** A team that wants a number of its own can have one;
  it costs nothing to keep and it warns, never refuses.
- **Make the list count in the verdict.** It has not been tried against designs with
  planted faults, so how often it is wrong is not known. It is in *What no machine
  proves yet*.

## The files to change and why

- `harness/internal/design/design.go`: `DefaultSize` is gone.
- `harness/cmd/check/rules.go`, `rules_test.go`: no warning and no "(over n)" without a `size:`.
- `harness/coldread/comprehension.md`: the list.
- `harness/templates/DESIGN.md`, `harness/FRAMEWORK.md`: what `size:` now is.
- `design/DESIGN.md`: ADR-0014, INV-028, the gap rows, and its own `size:` taken out.
