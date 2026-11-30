---
# The spine of the area `adoption`: its rules alone. Which files the area holds is
# said once, in design/DESIGN.md under spines:. These tests must exist in the
# area's own test files.
tests:
  - TestTheSurveySaysWhatIsThereAndDecidesNothing
  - TestASkeletonsFrontmatterAccountsForEveryFileAndSwitchesNothingOn
  - TestADraftIsReadAsTheDesignAndTheRules
  - TestADraftNeverReplacesADesignSomeoneWrote
  - TestTheProjectsRulesReplaceOnlyTheirOwnSection
  - TestBootstrappingAnExistingProjectLeavesItPassingAndOverwritesNothing
  - TestANestedRepositoryTakesItsRulesFromTheRoot
  - TestARootsSkeletonCarriesTheMap
  - TestARepositoryUnderARootUsesTheRootsHarnessAndRules
  - TestAnUpdateReplacesTheHarnessAndTheRulesAndNothingOfTheProjects
  - TestAnUpdateReplacesAnEarlierHarnessAndSaysWhatAnUpdateLeavesToDo
  - TestTheMethodsRulesGoWhereTheRepositorysInstructionsLive
  - TestTheRulesFileIsTheOneThatHoldsTheInstructions
  - TestAdoptionTellsEveryAgentAndKnowsAnOlderRoot
  - TestThisRepositorysRulesAreTheTemplates
  - TestTheWorkflowRunsWhereTheRepositorysWorkflowsRun
  - TestTheRunnerIsReadFromTheWorkflowsThatAreThere
  - TestASpinesSkeletonIsWrittenOnlyForAnAreaTheDesignDefines
  - TestADraftedSpineReplacesOnlyASkeleton
  - TestEveryAreaADraftDefinesIsGivenASkeleton
  - TestTheSurveyListsTheDirectoriesThatChangeTogether
  - TestWhatADraftTookFromEachDocumentIsKeptForWhoeverRetiresThem
  - TestARuleAPersonStatesIsHandedToTheDraftInTheirWords
---

# adoption

Bringing the method to a repository: bootstrap, the survey, the skeleton, the draft, the templates. This is the spine of one area of the harness. What binds every area is in
`design/DESIGN.md`, which is read first; its rules are cited here as `design-harness/<id>`.

## How it works

- `cmd/reverse` writes down the design of a repository that has code and no design.
  `survey` lists what a machine can see. `skeleton` writes a `design/DESIGN.md` whose
  frontmatter accounts for every file and whose body is questions. `draft` starts one session
  in the repository with the tools that read, `Read`, `Grep` and `Glob`, and no other,
  hands it `harness/reverse/reverse.md`, the survey and the shape to fill, and writes
  its reply to `design/DESIGN.md` and to the project's section of the rules file. `prompt`
  prints what that session would be handed. A fifth step, `where`, is for scripts: it
  prints what `bootstrap` needs to know of a repository as `key=value` lines. `rules=` is
  the rules file, and `rules_because=` why, when it is not `CLAUDE.md`. `runs_on=` is
  the runner the repository's workflows run on, or in its place `runs_on_check=` says
  what they run on when that is not one runner. Under a root it
  prints `root=`, the root's name, which is
  that of its `origin` or, with none, of its directory; `path=`, this repository's path
  from the root with forward slashes, `billing` or `services/billing`; and where the
  root's map lists a contracts repository beside it, `contracts_path=`, its path from
  the root, and `contracts_remote=`, its remote as the map gives it. `bootstrap` reads
  the first for where to write the rules and the rest to write a CI workflow.

  The rules file is the file at a repository's root that holds its standing
  instructions for an agent. It is `AGENTS.md` where `CLAUDE.md` is a link to it, or
  holds nothing but an import of it: `@AGENTS.md` or `@./AGENTS.md` on a line of its
  own, and no other line that is not blank or a heading. A file that already holds the
  method's rules is the rules file, `CLAUDE.md` before `AGENTS.md`, so that an update
  finds them where they are. In every other case it is `CLAUDE.md`, one that imports
  `AGENTS.md` among lines of its own included. `bootstrap` and `draft` both ask
  `RulesFile`, in `where.go`, and neither decides it again.

  The runner is read from the `runs-on:` of every job in every `.yml` or `.yaml` file
  under `.github/workflows/`, `harness.yml` aside, since that is the file being
  written. A plain label is one word of letters, digits, `.`, `_` and `-`:
  `ubuntu-latest`, `self-hosted`. Where every job that names a runner names the same
  plain label, that is the runner. Where they name two, or one names a list, an
  expression such as a matrix's value, or a group, or a workflow cannot be parsed,
  there is no one runner, and what was found is given in words. A job that calls
  another workflow names no runner and is passed over. With no workflow to read
  nothing is printed. A skeleton is known by one line it carries,
  the comment `<!-- design:skeleton -->` on a line of its own, which `internal/design`
  recognises for every command; the comment written inside a sentence, as this
  document writes it, is not the mark. A draft does not carry it, so once a draft
  is written the document counts as someone's and a second draft needs `-force`. The
  project's section of the rules file is what lies between the comments
  `<!-- design:project:begin -->` and `<!-- design:project:end -->`. The method's
  own rules sit above it between `<!-- design-harness:begin -->` and
  `:end -->`, come from `templates/CLAUDE.md` whichever file they are written to, and are never written by a session.

- `templates/` holds the shapes: the design, a change note, the adoption note,
  `CLAUDE.md`, and the CI workflow.

`bootstrap`, at this repository's root, is POSIX shell. Given a project, new or old, it copies
`harness/` in, then writes the rules file or adds the method's rules to the end of one
that exists, and says which file that is when it is not `CLAUDE.md`, the CI workflow, then the skeleton and the first note, then installs the
hooks, and runs the checker. Each of those is skipped when the thing is already there,
and a `harness/` directory that is not this harness stops it before anything is
written. A `harness/` is this harness when it holds `FRAMEWORK.md`. It is an earlier
form of this harness when it does not, and holds `cmd/check/`, `go.mod` and
`safe-push`: `--update` replaces that as it replaces a current one, and without
`--update` bootstrap stops and says to run it with `--update`, since the templates and
commands the other steps need are not in an earlier form. Anything else called
`harness/` is the project's own directory, and neither form of the command writes to
it. The CI workflow is written from a template whose one job runs on
`ubuntu-latest`. Where the repository's own workflows all run on one other runner,
bootstrap writes that runner in its place and says so. Where they give no one runner,
it leaves the template's and prints that `runs-on:` is a line to check, with what the
workflows run on. The same is done for a nested repository's workflow. `--update` is the one thing that replaces, and it replaces what is the
harness's: it swaps a project's `harness/` for this one, whole, keeping only the
project's two settings files, `coldread/coldread.yaml` and `reverse/reverse.yaml`;
and it rewrites the method's rules in the rules file, the lines between their two marks,
from the current template, leaving every line outside the marks as it was, and writing
the file in place so that one reached through a link stays a link. In a
repository nested under a root there is no harness to swap, so `--update` there
rewrites the rules alone, from the root's templates. A change a project made to its
own copy is lost from the working tree by that and shows in `git diff`, where the
person updating decides what to keep.

What bootstrap prints last depends on what it did. After adopting, it is the steps to a
design: draft, read, cold read, commit. After `--update` it is what an update leaves:
read the diff, run the checker, commit; none of the steps to a design, since the
project has one. A design may name tests that live in the harness. Before `--update`
swaps the harness it lists the Go tests the old one holds, and afterwards prints each
that the new one does not hold and `design/DESIGN.md` mentions, so that a person knows
which names the checker is about to refuse and why. The checker, run at the end as
always, refuses them in its own words; bootstrap still finishes.

Run on a repository under a root, `bootstrap` adopts it as nested: it copies no
harness; writes `CLAUDE.md` from `templates/CLAUDE.nested.md`, which names the path to
the root's harness and says to read the root's rules first; writes a CI workflow from
`templates/harness.nested.yml` that checks the root out and this repository inside it,
if the root has a GitHub origin to check out; installs the root's hooks by relative
path; and prints the entry for the root's map and the line for its `.gitignore`, which
are the root's files and a person's to change. `--standalone` gives such a repository
a copy of its own instead; it is still a repository under the root: it belongs on the
map, its skeleton takes the root's rules the same way, and its citations of the root
are followed. The first note bootstrap writes in a contracts repository carries an
empty `servers` block; the repository is known for one by its kind on the root's map,
or, adopted before the map lists it, by its name. A repository adopted when merged
contracts already name it as a server is refused by the checker from its first run,
for each definition it has no test named for: bootstrap prints the refusals and
finishes, and they are the first thing its design has to answer. That is the one case
in which a project bootstrap has run on does not pass (INV-009). The nested CI workflow checks out this repository with its whole
history, so that what a branch adds is read against what is merged, and the contracts
repository beside it where the root's map lists one with a GitHub remote; where it
lists one with no such remote bootstrap says the workflow cannot check it out, and the
checker refuses in CI until a person adds the step. A private contracts repository
needs a secret of its own, set by hand like the root's. The harness fixes no name for
either: the workflow's comment suggests `ROOT_READ_TOKEN` or `ROOT_DEPLOY_KEY` for the
root and `CONTRACTS_READ_TOKEN` or `CONTRACTS_DEPLOY_KEY` for the contracts
repository, and a person names the one they set on its checkout step. It checks
out the root's default branch, by the
owner and name read from the root's `origin` when bootstrap ran; the secret a private
root needs is named in the workflow's comment and set by a person. A root is bootstrapped first, then each repository in it.

**Spines.** `coldread -spine <area>` hands
its sessions the design and then that area's spine. `reverse skeleton -spine <area>`
writes a spine's skeleton for an area the design already defines, and `reverse draft
-spine <area>` has one session read that area, handed the design and a survey of the
area's files alone, and writes its reply as the spine, only over a skeleton. A draft of
the design itself that defines areas has each one's skeleton written with it.
`reverse survey` lists the directories that changed in the same changes, which is the
evidence a boundary is drawn from. A draft, of the design or of a spine, is told to
list under `replaces:` each existing document it brought a rule in from, and ends its
reply with what it took from each and what it left; that list is kept in
`design/replaces.md`, a section to each drafted document, for the person who retires
them. `reverse draft -rules <file>` hands the session rules a person states, to be
written as invariants whether or not the code keeps them yet. A drafting session writes
no `rules:` of its own.

## What must always hold

- **INV-007** — The session that drafts a design can read and cannot write. Only the
  `reverse` command writes, only `design/DESIGN.md` and the marked section of
  the rules file, and never over a design that is no longer a skeleton unless forced.
  *(`test: TestASessionIsStartedWithExactlyTheToolsItIsGiven`, `test:
  TestADraftNeverReplacesADesignSomeoneWrote`, `test:
  TestASkeletonIsKnownByItsMarkOnALineOfItsOwn`, `test:
  TestTheProjectsRulesReplaceOnlyTheirOwnSection`, `test:
  TestADraftIsReadAsTheDesignAndTheRules`)*
- **INV-008** — A survey and a skeleton decide nothing: the frontmatter a skeleton writes
  accounts for every file as it stands, names no test, asks of a note the four default
  sections from the day it is written, or under a root the sections the root asks
  (roots/INV-016), and leaves the gate and the commit convention as
  comments. The convention is written switched on in two cases only: the history
  already follows it, or the repository is nested under a root whose frontmatter asks for it,
  which is the root's decision and not the skeleton's (roots/INV-016). *(`test: TestTheSurveySaysWhatIsThereAndDecidesNothing`, `test:
  TestASkeletonsFrontmatterAccountsForEveryFileAndSwitchesNothingOn`)*
- **INV-009** — Adopting with bootstrap overwrites nothing that exists, adding to the
  end of a rules file that is already there and leaving every line of it as it was,
  and commits nothing; the rules go in the file that holds the repository's standing
  instructions, and a `CLAUDE.md` that only points at `AGENTS.md` is not written to; where there is an `AGENTS.md` and no `CLAUDE.md` the rules go into `AGENTS.md`, and a `CLAUDE.md` is written that only imports it, so that no agent is left untold; a repository under a root whose harness is an earlier form is not adopted until the root is updated, and is given no harness of its own; and a project it has run on passes the checker with its own copy of the
  harness alone, or, adopted under a root, with the root's and no copy (roots/INV-016); the
  one exception is a repository merged contracts already name as a server, which is
  refused until it names its tests (roots/INV-018). With `--update`, and only then, it replaces what is the harness's:
  `harness/`, less the project's two settings files, and the method's rules between
  their marks in the rules file; and nothing else.
  *(`test: TestBootstrappingAnExistingProjectLeavesItPassingAndOverwritesNothing`,
  `test: TestAnUpdateReplacesTheHarnessAndTheRulesAndNothingOfTheProjects`, `test:
  TestAnUpdateReplacesAnEarlierHarnessAndSaysWhatAnUpdateLeavesToDo`, `test:
  TestTheMethodsRulesGoWhereTheRepositorysInstructionsLive`, `test:
  TestTheRulesFileIsTheOneThatHoldsTheInstructions`, `test:
  TestAdoptionTellsEveryAgentAndKnowsAnOlderRoot`; this repository's own rules file is
  held to the template by `test: TestThisRepositorysRulesAreTheTemplates`)*
- **INV-022** — A spine is drafted only for an area the design defines, and a draft
  replaces only a skeleton unless forced; a reply that is not a spine is kept and not
  written. *(`test: TestASpinesSkeletonIsWrittenOnlyForAnAreaTheDesignDefines`, `test:
  TestADraftedSpineReplacesOnlyASkeleton`, `test:
  TestEveryAreaADraftDefinesIsGivenASkeleton`)*

## What no machine proves yet

Each rule below is held by a person reading, with what would prove it and what makes
that due. None is accepted as final.

| Gap | Today | Destination | Trigger |
|---|---|---|---|
| INV-009 | the runner bootstrap writes into a project's CI workflow is read from the project's other workflows, and a test proves what is written; that the job starts on that runner is seen when the project's first pull request runs | none a test here can give: it is a fact about the project's server | not due |

## Decisions

### ADR-0004 — A design is reverse-engineered in steps, and a person takes it on

For a repository with code and no design: a machine surveys, a model session drafts,
a person confirms. The survey reports and decides nothing. The drafting session is
given the tools that read and no others, and the command, not the session, writes its
reply. The session is told to mark what it could not find in the repository, in two
ways. A reason no file states ends `(inferred)`: a claim to be confirmed. Something it
could not know at all is written `TODO(design)` with the question, and alternatives
recorded nowhere are written `Not recorded. TODO(design)` rather than invented. A draft is written only over a skeleton; a design a
person has edited is replaced only with `-force`. The gate and the commit convention
are never switched on by a survey, the convention excepted when the history already
follows it or, under a root, when the root's frontmatter asks for it (INV-008). The model is a value in `harness/reverse/reverse.yaml`, and no session is given a spending cap, since one stopped short of the end has answered nothing; what
the session is told is `harness/reverse/reverse.md`.

A wrong draft is faster to correct than a blank page is to fill, so the draft is worth
having; but a design nobody has read is a guess. So the questions, the `TODO(design)`
marks, are counted by the checker on every run until a person has answered each, and
the `(inferred)` claims stay in the text for that person to confirm or correct as they
read; the checker does not count those, because a confirmed inference and an
unconfirmed one look the same to a machine.

#### Alternatives rejected

- **Let the session edit the repository itself.** It would then be trusted with every
  file in order to write two, and a design could be overwritten without the command
  being able to refuse.
- **Derive the design mechanically**, from the tree and the tests alone. That produces
  the frontmatter and a list of files; the decisions and the invariants are the part worth
  having, and they are not in the tree.
- **Require the design to be written by hand before adopting.** The repository goes
  unchecked for as long as that takes, which in practice is for good.
- **Switch on the gate the survey found.** A `validate:` that fails today refuses every
  push from the moment it is written, including the one that adopts the method.

## Files

| File | Purpose |
|---|---|
| `bootstrap` | Adopts the method in a project: copies `harness/`, then adds what is missing, where the project keeps such things, and overwrites nothing (INV-009). `--update` replaces a project's harness and keeps its settings. |
| `harness/cmd/reverse/` | Reverse-engineering (ADR-0004): `survey.go` is the survey, the skeleton and the first note, with its empty `servers` block in a contracts repository; `main.go` the five steps, the reply's two parts, and the writes; `where.go` what the `where` step works out for `bootstrap`: the rules file, and the runner the repository's workflows run on. `bootstrap_test.go` runs the real `bootstrap`. `spine.go` is the same steps for one area with `-spine`: the survey of the area alone, the skeleton, the prompt and the draft of its spine, and the skeletons a drafted design's areas are given. `main.go` also keeps what a draft took from each existing document in `design/replaces.md`, and hands a draft the rules a person states with `-rules`. |
| `harness/reverse/` | `reverse.md`, what a drafting session is told, which under a root includes citing the root and, beside a contracts repository, filling `serves:` for each definition it serves that it can name a test for; `reverse.yaml`, the model and budget. `spine.md` is what a session drafting one area's spine is told. |
| `harness/templates/` | `DESIGN.md`, the shape of a design, with the placeholders a skeleton fills, `{{NAME}}`, `{{DATE}}`, `{{FILES}}`, `{{VALIDATE}}`, `{{COMMITS}}`, `{{SECTIONS}}`, `{{REPOS}}` and `{{PARENT}}`; `change.md`, a note; `adopt.md`, the first note; `CLAUDE.md`, the rules for an agent; `harness.yml`, the CI workflow; `CLAUDE.nested.md` and `harness.nested.yml`, the same two for a repository under a root (roots/ADR-0009). For roots/ADR-0010, `change.md` carries a comment, for contracts repositories only, showing the `servers` block; `CLAUDE.nested.md` states both halves of the rule; and `harness.nested.yml` has one line, `{{CONTRACTS_CHECKOUT}}`, that bootstrap replaces with a checkout step for the contracts repository or removes. `spine.md` is the shape of a spine, with `{{AREA}}`, `{{REPO}}` and `{{FILES}}`. |
