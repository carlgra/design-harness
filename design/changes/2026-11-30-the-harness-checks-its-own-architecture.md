# The harness's own architectural rules have checks

## The problem

The harness prefers a check to a reader wherever one can be written (INV-030), and its
own design had one check, for the commands' old names. The rules that keep its
architecture were held by tests of one function or by a reader: that a session cannot
write, that the harness is self-contained.

## The plan

Three checks in this design's `rules:`, each clean on the tree as it stands, so with
no list of known breaches:

- INV-012 gains a pattern: no file under `harness/` or `bootstrap` names a path on one
  person's machine.
- INV-035, new: no command gives a session a tool that writes or runs a command, and
  the flags a session is started with are written in `internal/session` alone.
- INV-036, new: the harness builds on the standard library, its own packages and one
  YAML reader. A command rule lists the packages it builds on and prints any other.

## The alternatives rejected

- **A list of project names to forbid.** This repository is public, and such a list
  would publish the names it is there to keep out.
- **A pattern over import lines for INV-036.** It cannot tell a dependency of a
  dependency; `go list -deps` reads what is built.
- **A test per rule.** A check is tried against the history by `backtest` and reports in
  every pull request; a test does neither.

## Files

- `design/DESIGN.md`: the three checks in `rules:`, INV-035, INV-036, INV-012 and its
  row under what no machine proves.
