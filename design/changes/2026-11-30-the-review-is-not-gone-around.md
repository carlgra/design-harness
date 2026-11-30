# The review of a change is not gone around

## The problem

ADR-0017 made the review of every change a refusal at the push. Five ways past it were
left, the first found by the review itself when it read its own change (issue #66):

1. `HARNESS_CLAUDE`, which the tests need, points the review at any script, and one
   that prints a passing verdict skips the review with no record.
2. A pull request opened without `safe-push` was not reviewed: CI ran the checker only.
3. A change to the design alone was not reviewed, so a rule could be weakened or
   removed with no reader but whoever merges.
4. The author of a change writes its overrules, and nothing made them stand out.
5. A model's answer varies, and a refused push could be tried again until it passed.

## The plan

1. The review ends with its record: the commit reviewed, the verdict, the model, and
   whether the session was run by `claude` or by something in its place. A stand-in is
   said at the top of the review and in the terminal.
2. `review -recorded <commit>` reads a pull request's text and refuses unless it
   records a review of that commit that passed, by `claude`, on the configured model.
   The default branch merged in since the review does not undo it. The CI workflow,
   and both templates, run the review itself where the repository has the secret
   `ANTHROPIC_API_KEY`, and `review -recorded` where it has not. `safe-push` adds the
   review to an open pull request before it pushes, so the record is there when the
   check starts. This is INV-033.
3. A change to the design or a spine is reviewed, with or without code. The session
   reports each rule removed, narrowed or excepted as `WEAKENED`, and the command
   refuses the change unless one of its notes names the rule. This is INV-034. It
   also reports a rule added or tightened that code already breaks.
4. Overruled findings and weakened rules are put first in the review, and the checker
   counts the findings overruled across all notes.
5. Each answer is kept in git's own directory by the tree read. A pass of a tree
   refused before says so, first, in the review.

## The alternatives rejected

- **Refuse any session not run by `claude`.** The harness's own tests run `safe-push`
  with a script in its place, and a project's tests may too. It is said and recorded,
  and CI does not take it for a review.
- **Refuse every weakened rule, note or no note.** A design is changed by deciding to.
  The refusal is of weakening in passing; the note is the decision, and whoever merges
  reads it first in the pull request.
- **Have the command find weakened rules by comparing text.** It can find a removed id.
  It cannot tell "never" from "seldom", which is what a rule weakened looks like.
- **Refuse a second asking of the same code.** A session can fail for reasons that are
  not the code, and a refused change is sometimes right to ask again after a note. It
  is said, not refused.
- **Review in CI always.** It needs a key on the server, which many repositories will
  not give. Where there is none the record is read, and that it can be forged is a row
  under *What no machine proves yet*.

## Files

- `harness/cmd/review/main.go`: the design's own documents in the change, `WEAKENED`,
  what is put first in the review, `-recorded`.
- `harness/cmd/review/record.go`: the record, reading it back, and the answers kept.
- `harness/cmd/review/main_test.go`, `harness/safe_push_test.go`: the tests of each.
- `harness/internal/design/overrules.go`: reading a note's overrules, moved here so
  that the checker counts them.
- `harness/cmd/check/checks.go`, `held.go`, `rules_test.go`: the count.
- `harness/review/review.md`: what the session is told of a change to the design.
- `harness/safe-push`: the review recorded on an open pull request before the push.
- `.github/workflows/harness.yml`, `harness/templates/harness.yml`,
  `harness/templates/harness.nested.yml`: the review step.
- `harness/FRAMEWORK.md`, `harness/templates/CLAUDE.md`, `CLAUDE.nested.md`: what a
  person or an agent does about each.
- `design/DESIGN.md`: INV-033, INV-034, ADR-0017, the rows of what no machine proves.
