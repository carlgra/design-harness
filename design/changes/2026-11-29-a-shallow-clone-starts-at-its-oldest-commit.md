# A shallow clone starts at its oldest commit

## The problem

The backtest was run on a shallow clone of a large open-source repository: 5.66 million
lines, 25,000 files, 8,094 changes. The commit the clone was cut at has parents that are
not there, and git shows it with none. `history` took it for a first commit and set it
against the empty tree, so it was read as one change that added every file. A rule with
19 breaches already in the tree at that commit was reported as "0 before the first of
these changes" and that commit as a change the rule would have refused, with 19 breaches
added. `git grep` at the same commit finds the 19.

## The plan

`history.CommitsSince` reads the commits the clone was cut at (git's `shallow` file) and
stops before one. That commit is the state the oldest change is set against, so what it
holds is counted as there before, and its files are still read from it. A true first
commit, in a full clone, is still a change against the empty tree. INV-027 says so.

## The alternatives rejected

- **Refuse to run on a shallow clone.** A shallow clone by date is the practical way to
  try a rule on a very large repository, and every change in it but the oldest is whole.
- **Keep the commit and mark it.** Every count that includes it is wrong, and a reader
  would have to subtract it by hand.

## The files to change and why

- `harness/internal/history/history.go`: `shallow`, and the stop in `CommitsSince`.
- `harness/internal/history/history_test.go`: `TestAShallowCloneStartsAtItsOldestCommit`.
- `design/DESIGN.md`: INV-027, the test named in the frontmatter and against the gap it closes.
