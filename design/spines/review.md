---
# The spine of the area `review`: its rules alone. Which files the area holds is
# said once, in design/DESIGN.md under spines:. These tests must exist in the
# area's own test files.
tests:
  - TestARuleWeakenedIsPutBeforeAPersonAndRefusesNothing
  - TestCodeThatDoesNotYetMeetANewRuleIsNamedFirstAndRefusesNothing
  - TestAPullRequestIsReviewedOnlyWhereItRecordsAReviewOfItsHead
  - TestCodeRefusedAndThenPassedUnchangedSaysSo
  - TestTheKeptCasesWereTriedOnThisPromptAndModel
  - TestACaseIsBuiltAsAChangeAndJudgedAgainstWhatItMustDo
---

# review

The review of each change against the design, by a model, and what keeps it honest. This is the spine of one area of the harness. What binds every area is in
`design/DESIGN.md`, which is read first; its rules are cited here as `design-harness/<id>`.

## How it works

- `cmd/review` reads one change against the design. `safe-push` runs it after the
  checker, on every push. One session is handed the design, the spine of each area the
  change touches and no other, the rules a check already holds (to leave alone), and
  the change: its commits, its files and its diff, a file at a time up to a
  limit past which the files are named for the session to read. The session may read
  the repository and write nothing. It answers in a fixed form, `BREACH <id>
  <file>:<line> — why`, with `UNSTATED` for something the change decides that the
  design does not say and `UNSURE` for what it could not tell, both advice. The
  command decides the verdict: a breach counts only if its id is one the design or a
  handed spine defines and its file is one the change touches; nothing the author
  writes lets a finding stand (design-harness/ADR-0019); a reply that ends in no
  verdict reviewed nothing and is not a pass. It exits 1 on a refusal and 2 where no
  review could be made, and `safe-push` pushes on neither. The design's `review:` says
  `required` (the default), `advice` or `off`. `-last <n>` reviews each of the last n changes
  of the branch in turn and says how many it would have refused, which is how the
  review is tried on a repository's own history before its word is trusted there; it
  keeps nothing and refuses nothing. `-commit <rev>` reviews one past change
  in a checkout of its own, which is how the review is tried against history. The
  review goes into the pull request's body, or as a comment on one already open.
  A change to the design or a spine, which alters no code (design-harness/INV-039), is
  reviewed too: the design's own diff is handed over, and the session reports each rule
  the change removes, narrows or excepts as `WEAKENED <id> <design file>:<line>`, and as
  `UNMET <id> <design file>:<line>` any code that does not yet meet a rule the change
  adds or tightens, naming the code. Neither refuses anything: a rule weakened is a
  proposal, and a rule comes before the code that meets it (design-harness/ADR-0019).
  The review puts both first in the pull request for the person who approves it. The review ends with
  its record, a line in a comment of the Markdown: the commit reviewed, the verdict,
  the model, and whether the session was run by `claude` or by something put in its
  place (`-claude`, `HARNESS_CLAUDE`). `review -recorded <commit>` runs no session: it
  reads a pull request's text and refuses unless it records a review of that commit
  that passed, by `claude`, on the configured model. The default branch merged into
  the pull request since the review does not undo it; a commit of the change's own
  does. Which of the two a project's CI runs, and how, is its implementer's to
  decide: servers and runners differ, so the workflow `bootstrap` writes runs the
  checker and names the two commands in a comment, with no step for either. This
  repository's own workflow runs the review where it has the secret
  `ANTHROPIC_API_KEY` and `review -recorded` where it has not. `safe-push` puts the
  review in the pull request where it opens one, and always keeps the last one at
  `harness-review.md` in git's own directory, which with `--no-pr` it names for whoever
  opens the pull request by hand. Each answer is also
  kept in git's own directory by the tree that was read, and a pass of a tree that
  was refused before says so in the pull request. What whoever merges must see is put
  first in the review: a stand-in, rules the change proposes to weaken, an earlier
  refusal.
  How often the review is wrong is measured on kept cases. `harness/review/cases/`
  holds a small repository, `base/`, with a design and a spine, and one directory to a
  case: the files its change writes, and `expect`, `REFUSE <rule>`, `WEAKENED <rule>` or
  `PASS`. The cases
  come in pairs, a change planted to break a rule and a clean one beside it in the
  same file. `review -cases` builds each as a real change in a repository of its own,
  asks the review of it `-runs` times (three by default), and writes to
  `harness/review/cases.md` how many planted changes were refused for the right rule,
  how many clean ones passed, how many cases were answered the same way every time,
  and a fingerprint of the prompt, the settings and the cases. A test fails while
  that fingerprint is not the one the files now give.
  The checker says on every run how the invariants are held: by a check, by a test
  they name, or by the review; with `review: off`, one held by none of them is refused.

## What must always hold

- **INV-033** — The harness gives a server's check what it needs to hold a pull request
  to having been reviewed, and leaves the wiring to the project: `review` makes the
  review there, and `review -recorded` passes only a record of a review of the pull
  request's head that passed, made by `claude` on the configured model. In this
  repository the harness check runs one or the other. A session run by
  anything else, and code that was refused before it passed unchanged, are said at the
  top of the review. *(`test: TestAPullRequestIsReviewedOnlyWhereItRecordsAReviewOfItsHead`,
  `test: TestCodeRefusedAndThenPassedUnchangedSaysSo`, `test: TestTheReviewIsNotGoneAround`)*
- **INV-034** — A change to the design is reviewed, and a rule is never weakened
  unseen: each rule a change removes, narrows or excepts is said first in the pull
  request, for the person who approves it. The review refuses nothing for it, and reads
  nothing the author wrote about it. Nor is a rule approved without its cost seen:
  code that does not yet meet a rule the change adds or tightens is named there too,
  and that refuses nothing either.
  *(`test: TestARuleWeakenedIsPutBeforeAPersonAndRefusesNothing`, `test:
  TestCodeThatDoesNotYetMeetANewRuleIsNamedFirstAndRefusesNothing`)*
- **INV-037** — The review's prompt and model are not changed without the review being
  tried again: the results kept of its cases are of the prompt, the settings and the
  cases as they stand. *(`test: TestTheKeptCasesWereTriedOnThisPromptAndModel`,
  `test: TestACaseIsBuiltAsAChangeAndJudgedAgainstWhatItMustDo`)*

## What no machine proves yet

Each rule below is held by a person reading, with what would prove it and what makes
that due. None is accepted as final.

| Gap | Today | Destination | Trigger |
|---|---|---|---|
| INV-033: a project's CI | The workflow `bootstrap` writes holds no pull request to having been reviewed until the project's implementer adds the step, and nothing says whether they have | The checker saying, where it can read the workflow, that no step runs the review | The first project found merging changes that were never reviewed |
| INV-033: the record is text | The record of a review is a line in the pull request, which anyone who can write there can type; it stops a pull request opened without `safe-push`, not a forgery. In this repository CI has no key, so the record is all it reads | CI runs the review itself wherever it is given a key, and a repository that needs proof against forgery gives it one | The first record found that no review made |
| INV-033: asking again | Each answer is kept in git's own directory on the machine that asked; a fresh clone, or a deleted file, has none | The answers kept where the pull request is, by the tree read | The first change passed on a second machine after a refusal |

## Decisions

This area has none of its own. The decisions it rests on are the design's.

## Files

| File | Purpose |
|---|---|
| `harness/cmd/review/` | Reads one change against the design and the spines of the areas it touches, and refuses a change that breaks a rule (design-harness/ADR-0017). |
| `harness/review/` | `review.md`, what the reviewing session is told; `review.yaml`, the model and the verdict prefix. |
| `harness/review/cases/`, `harness/review/cases.md` | The kept cases the review is tried on, and how it last did (INV-037). |
