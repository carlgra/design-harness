---
# The spine of the area `push`: its rules alone. Which files the area holds is
# said once, in design/DESIGN.md under spines:. These tests must exist in the
# area's own test files.
tests:
  - TestASubjectThatIsNotConventionalIsRefused
  - TestTheConventionBindsOnlyARepositoryWhoseDesignAsksForIt
  - TestAChangeBranchThatPassesIsPushed
  - TestWorkOnMainOrAStrayBranchIsMovedAndMainIsNeverPushed
  - TestABranchAlreadyMergedIsNotPushedToAgain
  - TestADirtyTreeIsRefused
  - TestABranchThatDoesNotMergeCleanlyIsRefused
  - TestABranchTheCheckerRefusesIsNotPushed
  - TestATitleThatIsNotConventionalIsRefusedWhereTheDesignAsks
  - TestABranchIsNamedAsTheDesignAsksAndStrayWorkIsMovedOnlyToSuchAName
  - TestAChangeBranchIsNamedAsTheDesignAsksOrFeatOrFix
  - TestAProtectionThatLacksSomethingIsNamedForIt
  - TestAProtectionThatCannotBeReadIsNotTakenForNone
  - TestSettingAddsWhatIsLackingAndChangesNothingElse
  - TestProtectionIsReadOnlyWhereTheDesignAsks
  - TestAPushIsRefusedWhileTheServersProtectionLacksSomething
  - TestTheReviewIsNotGoneAround
---

# push

The one door to the default branch: safe-push, the hooks, branch names, subjects, the server's protection. This is the spine of one area of the harness. What binds every area is in
`design/DESIGN.md`, which is read first; its rules are cited here as `design-harness/<id>`.

## How it works

- `cmd/subject` and `internal/convention` say whether a subject is a Conventional
  Commit, in a repository whose frontmatter asks for them.

- `cmd/branch` and `internal/convention` say whether a name is a change branch's. With
  no `branches:` in the frontmatter that is `feat/` or `fix/` and at least one
  character more. With `branches:`, a regular expression in Go's syntax, it is a name
  the whole of which matches the expression, and `feat/` is one only if the expression
  says so. `branch NAME` exits zero for a change branch's name and non-zero otherwise;
  `branch -form` prints what a change branch is called, for a message. An expression
  that does not compile is an error from this command and never read as no rule:
  `safe-push` then pushes nothing. `main`, `master` and the remote's default branch are
  never change branches, whatever the expression. Under a root each repository's
  `branches:` is its own: it is not one of the rules a nested repository takes from the
  root's frontmatter.

- `cmd/protection` reads how the server protects the default branch, in a repository
  whose frontmatter says `protection: required` (ADR-0011), and passes without reading
  anything in one that does not. It needs three things of the branch: that a pull
  request is required, that the status check named `harness` is required, which is the
  name of the one job in the CI workflow, and that a force push is refused. It reads
  them from two places and either will do for each: the branch's own protection, and
  the rules of every ruleset that applies to the branch. The first is shown to an
  administrator of the repository only; the second to anyone who can read it. With
  nothing lacking it prints one line and passes. With something lacking, read as an
  administrator, it refuses, names each thing, and prints the command that adds them.
  With something lacking and the branch's own protection not shown, it says so in one
  line and passes: whoever cannot read the setting cannot change it, and is not
  refused for it. A server that cannot be asked, no `gh`, no network, no login, is a
  refusal and never a pass. `-set` adds what is lacking and changes nothing else: it
  sends back the protection it read, with the pull request requirement, the `harness`
  check and the refusal of a force push added, and where the branch had none, the
  least that will do, a pull request with no approvals asked, so that a person working
  alone can still merge. It refuses to write over a protection it could not read, or
  one that names who may dismiss a review or bypass a pull request, which it cannot
  hand back whole; it then reads the branch again and reports what the server holds.
  `-set -n` prints what would be sent and sends nothing. `-set` acts whatever the
  frontmatter says, since the setting is made before the line that has it read is switched
  on, and where the frontmatter does not ask it says how to. When anything is lacking it
  writes all three into the branch's own protection, whatever a ruleset already
  supplies; when nothing is, it sends nothing. A value of `protection:` other than
  `required` is an error from this command, with the one value named, and never read
  as off: `safe-push` then pushes nothing. GitHub means an `origin` whose address names
  the host `github.com`, over HTTPS or SSH; any other host, a GitHub Enterprise server
  included, is elsewhere.

  What the server answers is sorted so. It is asked three things in turn: the
  repository, `repos/<owner>/<name>`; the branch's protection,
  `.../branches/<branch>/protection`; and the rules that apply to the branch,
  `.../rules/branches/<branch>`. No answer at all, or any status but 200 for the
  repository, a login that has lapsed included, is a server that cannot be asked. For
  the protection: 200 is the protection; 404 whose message says the branch is "not
  protected" is an administrator being told there is none; 403, and any other 404, is
  the protection not shown; anything else cannot be asked. The rules add to what the
  protection gave and never take away, and an answer for them that is not 200 adds
  nothing and refuses nothing, since a server may have no rulesets to offer. Of the
  rules, one of type `pull_request` is a pull request required, one of type
  `non_fast_forward` is a force push refused, and one of type `required_status_checks`
  requires each check its parameters list by `context`. The server lists there only
  rules in force, not those of a ruleset being tried out, and a rule counts whoever
  its ruleset lets bypass it, as a protection counts though an administrator may.

  What `-set` sends is the whole protection, because the server replaces it whole. Of
  what was read it carries back: for status checks, whether the branch must be up to
  date, and every check, as the list that ties a check to the app that reports it,
  with a check the server gave by name alone added to that list, and `harness` added
  untied; for reviews, the number of approvals, whether a stale review is dismissed,
  whether a code owner must review and whether the last push must be approved; who
  may push, as logins and slugs, or nobody named where nobody was; and whether
  administrators are held to it, a linear history is required, deletion is allowed,
  creation is blocked, conversations must be resolved, the branch is locked, and a
  fork may sync. A force push is always sent as refused. Signed commits are a setting
  of their own on the server that this request does not carry and does not change.
  Anything else the server holds there now or comes to hold is not carried, and is the
  limit of "changes nothing else". It reads through the `gh`
  tool as whoever is logged in, on GitHub only: where the frontmatter asks and `origin` is
  elsewhere, it refuses and says to take the line out. The default branch is
  `origin/HEAD` as last fetched, else `main`. Under a root each repository asks for
  itself: `protection:` is not one of the rules a nested repository takes from the
  root's frontmatter, because it is a fact about one repository's server settings.

- `safe-push` is the one way a branch is pushed. It never pushes `main`, or a branch
  that is not a change branch, as `cmd/branch` judges it: work it finds on one is moved, commits and uncommitted
  changes both, to a new branch, and that is what is pushed. The new branch is named
  `feat/` or `fix/` and then a slug of the first commit's subject, which is also the
  pull request's title: the subject without its Conventional Commit type, whole when it
  is short and cut at a word when it is long. It is `fix/` when the subject opens with
  `fix`, or with Fix, Correct, Repair or Revert, and `feat/` otherwise. Where the
  design sets `branches:` and that name does not match, the slug alone is tried, for a
  pattern with no prefix. Where neither matches, the pattern asks for something the
  script cannot know, a ticket number or a person's name: it refuses before anything is
  stashed or moved, gives the pattern, and says to start a branch with
  `git switch -c`. A branch whose remote is already merged
  into the default branch is treated the same way: new work on it is moved. It requires a clean tree; checks the branch merges cleanly into
  the remote's default branch; runs `go vet` over the harness itself and then the
  checker, which runs the repository's gate; checks the title; runs `cmd/protection`,
  and pushes nothing if it refuses; pushes with `--force-with-lease`; and opens the pull request on GitHub through `gh api`.

- `hooks/pre-push` refuses a push to `main` and runs the checker; `hooks/commit-msg`
  runs `cmd/subject`; `hooks/install` points `core.hooksPath` at them and refuses to
  switch off hooks already in use.

## What must always hold

- **INV-011** — Nothing reaches `main` except through a pull request that passed the
  checker. *(`harness/hooks/pre-push` and `harness/safe-push` refuse the push, `test:
  TestWorkOnMainOrAStrayBranchIsMovedAndMainIsNeverPushed`, `test:
  TestABranchTheCheckerRefusesIsNotPushed`; whatever pattern the design gives for a
  change branch, `main` is not one, `test:
  TestABranchIsNamedAsTheDesignAsksAndStrayWorkIsMovedOnlyToSuchAName`; where the frontmatter asks, the server's
  protection is read before every push, `test:
  TestAPushIsRefusedWhileTheServersProtectionLacksSomething`)*
- **INV-013** — The commit convention binds only a repository whose frontmatter asks for it.
  *(`test: TestTheConventionBindsOnlyARepositoryWhoseDesignAsksForIt`, `test:
  TestASubjectThatIsNotConventionalIsRefused`)*

## What no machine proves yet

Each rule below is held by a person reading, with what would prove it and what makes
that due. None is accepted as final.

| Gap | Today | Destination | Trigger |
|---|---|---|---|
| INV-011 | the server's protection is read at a push, by a repository that asks, as an administrator; switched off and merged past in the server's own pages, nothing says so until the next administrator pushes, and a repository none of whose administrators push is never read | a scheduled CI job that reads it with a token an administrator stored, and fails | the first project that asks for it |
| INV-011 | `-set` carries back the settings of a protection that are listed in *How it works*; one the server adds later is dropped by it without a word | `-set` refuses a protection holding a key it does not know | the first one lost |
| INV-011 | a ruleset's rules are read from the shape the server documents; no ruleset has been read from a live repository by a test | a test against a repository kept for it | the first project protected by a ruleset alone |

## Decisions

### ADR-0006 — Nothing reaches main except through a pull request, and there is one door

Work is pushed with `harness/safe-push`, which never pushes `main` or any branch that
is not a change branch, moving work found on one to a branch of its own; runs the
checker, and with it the repository's gate, as CI will; and opens the pull request. A
change branch is named `feat/` or `fix/`, unless the design's frontmatter gives a
pattern under `branches:`, and then it is a name that matches the pattern. The `pre-push` hook refuses a push to `main` however it is issued and runs the
checker. A person merges. `hooks/install` refuses to replace hooks a repository already
uses, and says how to call these from them.

One door because an agent that is told "never push to main" forgets, and one that can
only push through a script that refuses does not need to remember.

The name is checked because a branch someone else named, the one a cloud session is
handed, is not named for the change and outlives it. What the name must be is the
repository's to say: a team that puts a ticket number or a person's name first has
tools and habits that read it, and a door that refuses its names is a door it will not
use. The pattern is a value in the design's frontmatter, so that what the door accepts
is written where the repository's other rules are.

#### Alternatives rejected

- **Rely on branch protection alone.** It refuses at the server, minutes later, after
  the wrong thing has been pushed; and it is a setting someone can turn off.
- **Let the hook open the pull request.** A hook that reaches a server on every push is
  a hook people disable.
- **Install the hooks over whatever is there.** `core.hooksPath` switches off every
  hook outside it without a word.
- **`feat/` and `fix/` for every repository.** A repository with a naming rule of its
  own would have every branch moved to a name its own tools do not read.
- **A list of prefixes in place of a pattern.** It cannot say "a ticket number first".
- **Any name but `main`.** The branch a session was handed, reused for change after
  change, is the case the check exists for.
- **Move stray work to `feat/` or `fix/` whatever the pattern.** The script would make
  a branch it then refuses to push.

### ADR-0007 — The commit convention is asked for by the design, repository by repository

A repository whose frontmatter says `commits: conventional` has every commit's subject, and
its pull request's title, checked as a Conventional Commit: by the `commit-msg` hook as
it is written and by `safe-push` before it leaves. One that does not say so is bound by
nothing. The types accepted are a value in `harness/internal/convention`, and include
`design` for a change to what is decided.

Opt-in because the convention pays only where a changelog or a release is generated
from subjects, and a project adopting the method should not have its history refused.

#### Alternatives rejected

- **Always on.** Adoption would then mean rewriting how a team commits before it could
  push its first design.
- **Left to a separate tool.** The hook path is already the harness's, and a second
  tool would need the same care about not replacing it.

### ADR-0011 — The server's protection is read at the door, where the design asks

A repository whose frontmatter says `protection: required` has the server's protection of
its default branch read by `safe-push` before every push, and the push refused while a
pull request, the `harness` check or the refusal of a force push is missing. One that
does not say so has nothing read. The command that reads it can also add what is
lacking, when a person asks it to and never otherwise.

Everything else the method enforces runs on a person's machine or in CI, and what
makes CI count is one setting on the server, made by hand at adoption and never looked
at again. A repository can lose it, or never have had the check added to it, and every
local refusal still passes. Reading it at the push puts the question where an answer is
already being waited for, with a login that is already there.

It is read at the push and not by the checker, because the checker runs in CI with a
token that is not shown a branch's protection, and on every commit's hook, where a
call to a server has no place. It is opt-in because it needs GitHub, the `gh` tool
and, to be of use, an administrator among those who push.

#### Alternatives rejected

- **A check in `cmd/check`.** CI could not run it without a stored administrator's
  token, and every local run of the checker would wait on a server.
- **Refuse whoever cannot read the protection.** Every contributor who is not an
  administrator would be locked out by a setting they can neither see nor change.
- **Set the protection from `bootstrap`.** Adoption would change a setting on a server
  without being asked; `-set` is a command a person types.
- **Always on.** A project on another server, or with no `gh`, could not push.
- **Replace the protection with a known-good one.** A team's approvals, restrictions
  and other checks would be wiped by a command that said it was adding one.

## Files

| File | Purpose |
|---|---|
| `harness/internal/convention/` | Whether a subject is a Conventional Commit, and whether a repository asks for them (ADR-0007); `branch.go`, how a change branch is named here (ADR-0006). |
| `harness/cmd/subject/` | The command the hook and the push script call for ADR-0007. |
| `harness/cmd/branch/` | The command the push script calls to ask whether a name is a change branch's (ADR-0006). |
| `harness/cmd/protection/` | Reads the server's protection of the default branch, and on request adds what it lacks (ADR-0011): `protection.go` is what is read, what is lacking and what is sent; `main.go` the frontmatter's `protection:`, the `gh` tool and what is printed. |
| `harness/safe-push` | The one door (ADR-0006). |
| `harness/safe_push_test.go` | Runs the real `safe-push`, without a pull request, against a bare remote it throws away: one test for each thing the script must do or refuse. The test of ADR-0011 puts a stand-in for `gh` on the path and the remote at a path that reads as a GitHub address. The only Go file at the module's root. |
| `harness/hooks/` | `pre-push`, `commit-msg`, and `install`. |
