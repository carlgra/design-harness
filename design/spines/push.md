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
  - TestAnUnclearDesignIsNotPushed
  - TestACommitTheCheckerRefusesIsNotMade
  - TestAChangeHeadedForAProtectedBranchIsHeldToThatBranch
  - TestAProtectedBranchIsNeverPushedTo
  - TestACheckRunsEverythingAndPushesNothing
---

# push

The one door to the default branch: safe-push, the hooks, branch names, subjects, the server's protection. This is the spine of one area of the harness. What binds every area is in
`design/DESIGN.md`, which is read first; its rules are cited here as `design-harness/<id>`.

## How it works

- `harness/safe-push` is the one way a branch is pushed (ADR-0006). Run with no option
  it pushes the current branch and opens the pull request; `--no-pr` pushes only,
  `--draft` opens a draft, and `--tag NAME...` tags the default branch's tip as merged
  and pushes the tags. `--check` runs every step that can refuse, the checker, the
  cold read of a changed design, the review, the title and the server's protection,
  and then pushes nothing and opens nothing: it is how an author, or an agent, learns
  whether a change would pass before handing it over. It moves no work between
  branches, and says where it would have. `--into BRANCH` names the branch the change is headed for, where
  that is not the default branch; it is one the design protects (INV-041). Before it
  pushes it requires a clean tree and a branch that merges cleanly into the branch it
  is headed for, runs the checker, has each design
  document the change alters read cold (coldread/ADR-0003), checks the title
  (ADR-0007) and runs `cmd/protection` (ADR-0011); any refusal pushes nothing. It pushes
  with `--force-with-lease`. A branch whose remote is already merged is treated as a
  stray one: new work on it is moved. Where stray work cannot be given a name the
  design's pattern accepts, it refuses before anything is moved.

- **`protected:`** in the frontmatter lists the branches, beside the default branch,
  that are merged into and never pushed to: names, or patterns in which `*` stands for
  any run of characters, `release/*` for instance. A change headed for one is compared
  with it in every place a change is compared with the default branch: the merge that
  must be clean, the checker's comparisons (the base is handed to it as
  `HARNESS_BASE`), the documents read cold, the change the review reads, the server's
  protection that is read, and the pull request's base. The design it is held to is
  that branch's. A protected branch is never a change branch, whatever `branches:`
  says. In CI the base of a pull request is the server's to give: the workflow hands
  it to the checker as `HARNESS_BASE`.

- The hooks: `pre-commit` runs the checker without the repository's own gate and
  refuses the commit where it fails (design-harness/INV-040), `pre-push` refuses a push
  to the default branch or to a branch the design protects and runs the checker, `commit-msg` runs `cmd/subject`, and `install` points
  `core.hooksPath` at them (ADR-0006).

- `cmd/subject` says whether a subject is a Conventional Commit. The frontmatter key
  `commits:` has one value, `conventional`; without it nothing is checked (INV-013).

- `cmd/branch NAME` says whether a name is a change branch's, and `-form` prints what
  one is called. With no `branches:` in the frontmatter that is `feat/` or `fix/` and
  at least one character more. `branches:` is a regular expression in Go's syntax that
  the whole name must match, and `feat/` then counts only if the expression says so.
  `main`, `master` and the remote's default branch are never change branches. An
  expression that does not compile is an error and never read as no rule.

- `cmd/protection` reads how the server protects the default branch, where the
  frontmatter says `protection: required`, the key's one value; any other value is an
  error and never read as off. It requires three things: a pull request, the status
  check named `harness` (the one job in the CI workflow), and a force push refused.
  Each may come from the branch's own protection or from a ruleset that applies to it.
  - `protection` reports and refuses when something is lacking. Whoever is not shown
    the branch's protection, not being an administrator, is told so and passes.
  - `protection -set` adds what is lacking to the branch's own protection and changes
    nothing else; it acts whatever the frontmatter says. The server replaces a
    protection whole, so `-set` refuses to write over one it could not read whole. The
    settings it carries back are those named in `protection.go`; signed commits are a
    separate setting it does not touch.
  - `protection -set -n` prints what would be sent and sends nothing.
  - A server that cannot be asked, no `gh`, no network, no login, is a refusal and
    never a pass.
  - It works on GitHub only, an `origin` on the host `github.com`. Where the
    frontmatter asks and `origin` is elsewhere, it refuses.

- Under a root, `branches:` and `protection:` are each repository's own: a nested
  repository does not take them from the root's frontmatter.

## What must always hold

- **INV-011** — Nothing reaches `main` except through a pull request that passed the
  checker. *(`harness/hooks/pre-push` and `harness/safe-push` refuse the push, `test:
  TestWorkOnMainOrAStrayBranchIsMovedAndMainIsNeverPushed`, `test:
  TestABranchTheCheckerRefusesIsNotPushed`; whatever pattern the design gives for a
  change branch, `main` is not one, `test:
  TestABranchIsNamedAsTheDesignAsksAndStrayWorkIsMovedOnlyToSuchAName`; where the frontmatter asks, the server's
  protection is read before every push, `test:
  TestAPushIsRefusedWhileTheServersProtectionLacksSomething`)*
- **INV-041** — A change is held to the design of the branch it is headed for, and
  nothing is pushed straight to that branch: the default branch, and every branch the
  design lists under `protected:`. `safe-push` compares, reviews and opens the pull
  request against the branch named with `--into`, the default branch where none is
  named; it refuses a branch that is neither; and the `pre-push` hook refuses a push to
  any of them. *(`test: TestAChangeHeadedForAProtectedBranchIsHeldToThatBranch`,
  `test: TestAProtectedBranchIsNeverPushedTo`)*
- **INV-013** — The commit convention binds only a repository whose frontmatter asks for it.
  *(`test: TestTheConventionBindsOnlyARepositoryWhoseDesignAsksForIt`, `test:
  TestASubjectThatIsNotConventionalIsRefused`)*

## What no machine proves yet

Each rule below is held by a person reading, with what would prove it and what makes
that due. None is accepted as final.

| Gap | Today | Destination | Trigger |
|---|---|---|---|
| INV-011 | the server's protection is read at a push, by a repository that asks, as an administrator; switched off and merged past in the server's own pages, nothing says so until the next administrator pushes, and a repository none of whose administrators push is never read | a scheduled CI job that reads it with a token an administrator stored, and fails | the first project that asks for it |
| INV-011 | `-set` carries back the settings of a protection that `protection.go` names; one the server adds later is dropped by it without a word | `-set` refuses a protection holding a key it does not know | the first one lost |
| INV-011 | reading a branch's protection and its rulesets, and `-set`, were tried by hand against a live repository on 2026-11-30 and did what they should; no test repeats it, and the settings only an organisation's repository has (who may push, dismiss a review or bypass a pull request) have met only the stand-in server | a test against a repository kept for it, in an organisation | the server changing the shape of either, or the first organisation that adopts with such a setting |

## Decisions

### ADR-0006 — Nothing reaches main except through a pull request, and there is one door

Work is pushed with `harness/safe-push`, which never pushes `main` or any branch that
is not a change branch, moving work found on one to a branch of its own; runs the
checker, and with it the repository's gate, as CI will; and opens the pull request. A
change branch is named `feat/` or `fix/`, unless the design's frontmatter gives a
pattern under `branches:`, and then it is a name that matches the pattern. The `pre-push` hook refuses a push to `main` however it is issued and runs the
checker, and the `pre-commit` hook runs the checker at every commit. A person merges. `hooks/install` refuses to replace hooks a repository already
uses, and says how to call these from them.

A repository that releases from more than one long-lived branch lists the others under
`protected:`. Until 2026-12-01 everything was compared with the default branch alone,
so a fix headed for a release branch was read as every commit that branch has, was
opened against the wrong branch, and could be pushed straight to it; a rule could be
broken there and nobody told.

One door because an agent that is told "never push to main" forgets, and one that can
only push through a script that refuses does not need to remember.

The name is checked because a branch someone else named, the one a cloud session is
handed, is not named for the change and outlives it. What the name must be is the
repository's to say: a team that puts a ticket number or a person's name first has
tools and habits that read it, and a door that refuses its names is a door it will not
use. The pattern is a value in the design's frontmatter, so that what the door accepts
is written where the repository's other rules are.

#### Alternatives rejected

- **Work out the branch a change is headed for** from where it was cut. A branch cut
  from a release line that has since been merged forward shares history with both, and
  a guess that reviews against the wrong one says nothing is wrong. It is named.
- **Let `--into` name any branch.** A change stacked on another change is then reviewed
  as the top of the stack only, and merges into a branch nothing protects.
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
