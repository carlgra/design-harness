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

**`cmd/reverse`** writes down the design of a repository that has code and no design
(ADR-0004). Its steps:

- `survey` lists what a machine can see, including the directories that changed in the
  same changes, which is the evidence an area's boundary is drawn from.
- `skeleton` writes a `design/DESIGN.md` whose frontmatter accounts for every file and
  whose body is questions (INV-008).
- `draft` starts one read-only session in the repository, hands it
  `harness/reverse/reverse.md`, the survey and the shape to fill, and itself writes the
  reply to `design/DESIGN.md` and to the project's section of the rules file (INV-007).
- `prompt` prints what that session would be handed.
- `where` is for scripts: it prints as `key=value` lines what `bootstrap` needs to know
  of a repository: its rules file, the runner its workflows run on, and under a root its
  place in the root and the contracts repository beside it.

With `-spine <area>`, `skeleton` and `draft` do the same for one area's spine
(INV-022); a draft of the design that defines areas has each one's skeleton written
with it. `draft -rules <file>` hands the session rules a person states, to be written
as invariants whether or not the code keeps them yet. A drafting session writes no
`rules:` of its own. A draft lists under `replaces:` each existing document it brought
a rule in from, and what it took from each and what it left is kept in
`design/replaces.md`, a section to each drafted document, for the person who retires
them.

**The terms these commands share.**

- The *rules file* is the file at a repository's root that holds its standing
  instructions for an agent. It is `CLAUDE.md`, unless `CLAUDE.md` is only a link to
  `AGENTS.md` or an import of it, or `AGENTS.md` alone already holds the method's
  rules; then it is `AGENTS.md`. `bootstrap` and `draft` take the answer from one place
  and neither decides it again.
- The *method's rules* lie in the rules file between `<!-- design-harness:begin -->`
  and `<!-- design-harness:end -->`. They come from `templates/CLAUDE.md` and are never
  written by a session.
- The *project's section* lies below them, between `<!-- design:project:begin -->` and
  `<!-- design:project:end -->`. It is the only part of the rules file a draft writes.
- A *skeleton* is known by the comment `<!-- design:skeleton -->` on a line of its own;
  written inside a sentence, as here, it is not the mark. A draft does not carry it, so
  a drafted document counts as someone's and a second draft needs `-force`.
- The *runner* is the one plain label, such as `ubuntu-latest`, that every job in the
  repository's own workflows names in `runs-on:`. Where they name more than one, or
  something that is not a plain label, there is no one runner.

**`templates/`** holds the shapes: the design, a spine, a change note, the adoption
note, the rules for an agent, and the CI workflow, with a second form of the last two
for a repository under a root.

**`bootstrap`**, at this repository's root, is POSIX shell. Given a project, new or old,
it copies `harness/` in, writes the rules file or adds the method's rules to the end of
one that exists, writes the CI workflow, the skeleton and the first note, installs the
hooks, and runs the checker. Each step is skipped when the thing is already there
(INV-009). It ends by printing the steps a person takes next.

- A `harness/` directory is this harness when it holds `FRAMEWORK.md`, and an earlier
  form of it when it holds `cmd/check/`, `go.mod` and `safe-push`. An earlier form
  stops bootstrap until it is run with `--update`. Anything else called `harness/` is
  the project's own, and bootstrap stops before writing anything.
- `--update` is the one thing that replaces, and only what is the harness's (INV-009).
  A change a project made to its own copy of the harness is lost from the working tree
  and shows in `git diff`, where the person updating decides what to keep. It also
  prints each test the design names that the new harness no longer holds, since the
  checker is about to refuse those names.
- The CI workflow runs on the repository's runner where there is one. Where there is
  not, the template's `ubuntu-latest` is left and bootstrap says that `runs-on:` is a
  line to check.
- Under a root, a repository is adopted as nested: it gets no harness of its own, rules
  that name the root's harness and say to read the root's rules first, a CI workflow
  that checks the root out with this repository inside it, and the root's hooks.
  Bootstrap prints the entry for the root's map and the line for its `.gitignore`;
  those are the root's files and a person's to change. A root is bootstrapped first,
  then each repository in it.
- `--standalone` gives a repository under a root its own copy of the harness. It is
  still a repository under the root: it belongs on the map, takes the root's rules, and
  its citations of the root are followed.
- The nested workflow also checks out the contracts repository the root's map lists
  beside this one. Where that has no GitHub remote, bootstrap says the workflow cannot
  check it out, and the checker refuses in CI until a person adds the step. A private
  root or contracts repository needs a secret, which a person sets and names on the
  checkout step; the harness fixes no name for it.
- A contracts repository's first note carries an empty `servers` block. A repository
  that merged contracts already name as a server does not pass until its design names
  its tests; bootstrap prints the refusals and finishes (INV-009).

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

### ADR-0018 — What bootstrap writes fits the repository it finds

What bootstrap writes around the copy fits the repository it finds. The method's rules
go in the file that holds the repository's standing instructions: `AGENTS.md` where
`CLAUDE.md` is a link to it or only imports it, or where there is an `AGENTS.md` and no
`CLAUDE.md` at all, in which case a `CLAUDE.md` that only imports it is written beside
it; `CLAUDE.md` otherwise. Rules added to a
file that only points elsewhere are read by the one agent that follows the pointer's
file and by no other, and those agents are then told nothing of the design, the notes
or `safe-push`. Bootstrap says which file it chose, because the choice is made from what
a file contains and a person should see it made. The CI workflow runs on the runner the
repository's own workflows run on, where they agree on one: a repository that runs
everything on its own runners may have GitHub's switched off or unpaid for, and a
required check that never starts blocks every merge. Where they do not agree bootstrap
does not guess; it keeps the template's runner and says the line is one to check.

#### Alternatives rejected

- **Always add the rules to `CLAUDE.md`.** Where that file is one line importing
  `AGENTS.md`, an agent that reads `AGENTS.md` directly never sees them, and through a
  link the rules land in `AGENTS.md` without anyone having decided it.
- **Write the rules to both files.** Two copies of one rule, and an agent that reads
  both through the import is handed them twice.
- **Move a project's instructions into one file for it.** They are the project's;
  adopting overwrites nothing (INV-009).
- **Copy the first `runs-on:` found, or the commonest.** Where workflows differ, either
  is a guess, and a guess written without a word is what a person does not think to
  check.
- **Copy a list or an expression across.** A matrix's value means nothing outside its
  job, and a list of labels is copied right only by something that understands every
  form the key takes.

## Files

| File | Purpose |
|---|---|
| `bootstrap` | Adopts the method in a project: copies `harness/`, then adds what is missing, where the project keeps such things, and overwrites nothing (INV-009). `--update` replaces a project's harness and keeps its settings. |
| `harness/cmd/reverse/` | Reverse-engineering (ADR-0004): `survey.go` is the survey, the skeleton and the first note, with its empty `servers` block in a contracts repository; `main.go` the five steps, the reply's two parts, and the writes; `where.go` what the `where` step works out for `bootstrap`: the rules file, and the runner the repository's workflows run on. `bootstrap_test.go` runs the real `bootstrap`. `spine.go` is the same steps for one area with `-spine`: the survey of the area alone, the skeleton, the prompt and the draft of its spine, and the skeletons a drafted design's areas are given. `main.go` also keeps what a draft took from each existing document in `design/replaces.md`, and hands a draft the rules a person states with `-rules`. |
| `harness/reverse/` | `reverse.md`, what a drafting session is told, which under a root includes citing the root and, beside a contracts repository, filling `serves:` for each definition it serves that it can name a test for; `reverse.yaml`, the model and budget. `spine.md` is what a session drafting one area's spine is told. |
| `harness/templates/` | `DESIGN.md`, the shape of a design, with the placeholders a skeleton fills, `{{NAME}}`, `{{DATE}}`, `{{FILES}}`, `{{VALIDATE}}`, `{{COMMITS}}`, `{{SECTIONS}}`, `{{REPOS}}` and `{{PARENT}}`; `change.md`, a note; `adopt.md`, the first note; `CLAUDE.md`, the rules for an agent; `harness.yml`, the CI workflow; `CLAUDE.nested.md` and `harness.nested.yml`, the same two for a repository under a root (roots/ADR-0009). For roots/ADR-0010, `change.md` carries a comment, for contracts repositories only, showing the `servers` block; `CLAUDE.nested.md` states both halves of the rule; and `harness.nested.yml` has one line, `{{CONTRACTS_CHECKOUT}}`, that bootstrap replaces with a checkout step for the contracts repository or removes. `spine.md` is the shape of a spine, with `{{AREA}}`, `{{REPO}}` and `{{FILES}}`. |
