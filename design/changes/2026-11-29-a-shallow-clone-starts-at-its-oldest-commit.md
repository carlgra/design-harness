# A shallow clone starts at its oldest commit

## The problem

The backtest was run on a shallow clone of a large open-source repository: 5.66 million
lines, 25,000 files, 8,094 changes. The commit the clone was cut at has parents that are
not there, and git shows it with none. `history` took it for a first commit and set it
against the empty tree, so it was read as one change that added every file. A rule with
19 breaches already in the tree at that commit was reported as "0 before the first of
these changes" and that commit as a change the rule would have refused, with 19 breaches
added. `git grep` at the same commit finds the 19.

The same trial drafted the repository's design and one area's spine with a model, and
found two more faults.

- The drafted design cited an invariant at the start of a list item, "- INV-120 holds
  for any code on either side", under a decision. The checker took that for a second
  definition and refused a correct document.
- The repository's `CLAUDE.md` holds only an import of `AGENTS.md`. Bootstrap put the
  method's rules in `AGENTS.md`, as it should, and the draft then wrote the project's
  own section into `CLAUDE.md`: `writeProject` chose the right file and the draft
  command did not call it. The test called the function, not the command.

## The plan

`history.CommitsSince` reads the commits the clone was cut at (git's `shallow` file) and
stops before one. That commit is the state the oldest change is set against, so what it
holds is counted as there before, and its files are still read from it. A true first
commit, in a full clone, is still a change against the empty tree. INV-027 says so.

An invariant is defined by a list item or heading that opens with its id followed by a
dash or a colon. An id followed by anything else is cited. The draft command writes the
project's section through `writeProject`, and the test now runs the command with a
stand-in for the model.

`check -known` no longer prints "0 mended breach(es) taken off" after it has followed
moved breaches and taken none off.

## The alternatives rejected

- **Refuse to run on a shallow clone.** A shallow clone by date is the practical way to
  try a rule on a very large repository, and every change in it but the oldest is whole.
- **Keep the commit and mark it.** Every count that includes it is wrong, and a reader
  would have to subtract it by hand.

## The files to change and why

- `harness/internal/history/history.go`: `shallow`, and the stop in `CommitsSince`.
- `harness/internal/history/history_test.go`: `TestAShallowCloneStartsAtItsOldestCommit`.
- `harness/cmd/check/checks.go`, `checks_test.go`: what defines an invariant.
- `harness/cmd/reverse/main.go`, `bootstrap_test.go`: the project's section goes to the rules file.
- `harness/cmd/check/rules.go`: the line `-known` prints.
- `design/DESIGN.md`: how an invariant is defined; INV-027, the test named in the frontmatter and against the gap it closes.
