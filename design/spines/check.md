---
# The spine of the area `check`: its rules alone. Which files the area holds is
# said once, in design/DESIGN.md under spines:. These tests must exist in the
# area's own test files.
tests:
  - TestANamedTestMustExist
  - TestNotesAreNoLongerReadAndTheCheckerSaysSo
  - TestAChangeAltersTheDesignOrTheCodeAndNeverBoth
  - TestAnUnfinishedDesignIsSaidToBeUnfinished
  - TestARepositoryOnDiskIsOnTheMap
  - TestACitationOfTheRootLandsInTheRootsDesign
  - TestADesignDividedIntoAreasPasses
  - TestAnAreaHasASpineAndASpineHasAnArea
  - TestAFileIsUnderOneSpine
  - TestASpinesTestIsInItsOwnArea
  - TestACitationAcrossDocumentsLandsInTheOneNamed
  - TestAnAreasNameCanQualifyAnId
  - TestABreachIsKnownByItsFileAndTextNotItsLine
  - TestACommandsLinesAreItsBreaches
  - TestARuleRefusesABreachThatIsNotOnItsList
  - TestARuleOnlyWarnsBeforeItsDay
  - TestAMendedBreachMustComeOffTheList
  - TestRecordingNeverAddsABreachToAnExistingList
  - TestAListLengthenedByHandIsRefused
  - TestACheckBelongsToARuleTheDocumentStates
  - TestASpinesRuleReadsOnlyItsArea
  - TestNoFileMayBeWhereTheRuleSaysNone
  - TestADocumentOverItsSizeIsSaidAndNotRefused
  - TestADocumentHasNoSizeTheRepositoryDidNotSetItself
  - TestAReplacedDocumentStillThereIsNamed
  - TestAnOldDocumentIsReplacedByOneDocument
  - TestTheReportCarriesEachRuleAndWhatItFound
  - TestAKnownBreachIsFollowedWhenItsFileMoves
---

# check

The checker and the checks of rules: what is refused on every run, with no judgment. This is the spine of one area of the harness. What binds every area is in
`design/DESIGN.md`, which is read first; its rules are cited here as `design-harness/<id>`.

## How it works

**The checker**, `check`, loads the design and its spines, refuses what the invariants
below name, with no judgment, and then runs `validate:`. Under a root it also holds what
the area `roots` states. `check -for <path>` names the documents to read for a path.

**`files:`** lists the globs the code lives under; a file under none is refused. A glob
is matched one path element at a time: `*` does not cross a `/`, an element that is `**`
stands for any number of directories, none included, and a glob ending `/**` is
everything under a directory. Six files at a repository's root need no entry:
`README.md`, `CLAUDE.md`, `AGENTS.md`, `LICENSE` (with or without `.md` or `.txt`),
`.gitignore` and `.gitattributes`.

**Ids.** A decision is defined by a heading that opens with its id, `### ADR-0008 — …`;
an invariant by a list item or heading that opens with its id and then a dash or a
colon, `- **INV-002** — …`. Any other appearance is a citation. An id defined twice, or
cited and defined nowhere, is refused. Another document's id is written as its name, a
slash and the id, nothing between: `billing/ADR-0007`. Another repository's id is not
looked up. A bare id, or one after a name and a space, is this document's own.

**A change is the design's or the code's** (design-harness/INV-039). The checker
compares the design and each spine with the default branch, leaving out the lists that
account for the code, `files:` and `tests:`. Where what remains differs and the change
also alters a file the design accounts for, it refuses, and says to propose the change
to the design on its own. It is compared as a list of known breaches is (INV-025):
with the commit the branch left the default branch at, or `HARNESS_BASE`.

**`notes:`** is a key no longer read. No note is read anywhere, and a repository that
still has `design/changes/` is told it may remove it (ADR-0008); a contracts
repository whose notes listed who serves a definition is told they are not read, and
that each serving repository now says so itself (roots/ADR-0010).

**`rules:`** gives a rule a check (ADR-0015, INV-023). An entry names the `id:` of the
rule and one of four kinds: `forbid:`, a regular expression no line may match;
`require:`, one that some line of every file must match; `absent:`, globs no file may be
under; `run:`, a command run from the root, each line of whose output is a breach.
`files:` and `except:` say which files a pattern reads; a design's check reads every
file by default. `from:` is the day the rule refuses from; before it, it warns.

**Known breaches.** `check -known` writes the breaches in the tree when a rule is
adopted to `design/rules/<id>.known`, an area's to `design/rules/<area>/<id>.known`, and
later takes mended entries off and follows moved ones (INV-024, INV-025).

**The report.** `check -report <file>` writes the run as Markdown, rule by rule, and
appends it to a GitHub job's summary where there is one. `safe-push` puts it in the pull
request's body where the design gives any rule a check.

**Said, not refused.** `size:` is the number of lines a repository sets its documents,
and `replaces:` names the documents this one stands in for (INV-028). The checker also
says the size of the design and of the largest spine on every run, and counts each
`TODO(design)` outside backticks (INV-010).

## What must always hold

- **INV-002** — A test the design names exists, as a whole word, in a test file the
  design accounts for. *(`test: TestANamedTestMustExist`)*
- **INV-004** — The checker reads no note of a change: nothing under `design/changes/`
  is held to a form, and nothing in one changes what the checker refuses. A repository
  that still keeps them is told they are not read. *(`test:
  TestNotesAreNoLongerReadAndTheCheckerSaysSo`)*
- **INV-010** — A design that still says `TODO(design)` is reported as unfinished on
  every run of the checker, and is not refused for it. *(`test:
  TestAnUnfinishedDesignIsSaidToBeUnfinished`)*
- **INV-019** — The areas a design defines and the spines on disk are the same set: every
  area has a spine that reads, and every document under `design/spines/` is the spine of
  an area. A source file is under one area at most; a file under none is the design's
  own, under its `files:`, or it is refused. *(`test:
  TestAnAreaHasASpineAndASpineHasAnArea`, `test: TestAFileIsUnderOneSpine`, `test:
  TestADesignDividedIntoAreasPasses`, `test: TestAnAreasNameCanQualifyAnId`)*
- **INV-020** — A test a spine names exists in a test file its own area holds. An id
  cited across documents of one repository, an area's by the area's name or the design's
  by the repository's, is defined in the document named. *(`test:
  TestASpinesTestIsInItsOwnArea`, `test: TestACitationAcrossDocumentsLandsInTheOneNamed`)*
- **INV-023** — A rule's check belongs to an id its own document defines and is exactly
  one of the four kinds; anything else is refused, never skipped. A spine's check reads
  no file outside its area. *(`test: TestACheckBelongsToARuleTheDocumentStates`, `test:
  TestASpinesRuleReadsOnlyItsArea`, `test: TestNoFileMayBeWhereTheRuleSaysNone`)*
- **INV-024** — A breach that is not on its rule's list is refused from the rule's day and
  reported before it; one on the list is allowed. A breach is the same breach wherever
  its line moves, and a second copy of it is a new one. *(`test:
  TestARuleRefusesABreachThatIsNotOnItsList`, `test: TestARuleOnlyWarnsBeforeItsDay`,
  `test: TestABreachIsKnownByItsFileAndTextNotItsLine`)*
- **INV-025** — A list of known breaches only shrinks by the checker's hand: an entry
  that is mended is refused until it is taken off, and recording never adds to a list
  that exists; a listed breach that moved to another file is followed, one for one.
  An entry added to a list by any other hand is refused, unless the rule's own check
  changed in the same change, which means what it reads or looks for (`files`,
  `except`, `forbid`, `require`, `absent`, `run`), not its day; and where there is a
  list, and the commit the change branched from cannot be read, that is refused and
  not passed, except in a repository with no remote, which has no default branch to
  be compared with.
  *(`test: TestAMendedBreachMustComeOffTheList`, `test:
  TestRecordingNeverAddsABreachToAnExistingList`, `test:
  TestAKnownBreachIsFollowedWhenItsFileMoves`, `test:
  TestAListLengthenedByHandIsRefused`)*
- **INV-026** — A command that fails and prints no breach could not be run, and is never
  taken for a clean tree. *(`test: TestACommandsLinesAreItsBreaches`)*
- **INV-028** — A document over the size its repository set and a replaced document
  still on disk are said on every run and refuse nothing, and so is an old document that
  two documents list under `replaces:`, since one document replaces each; where no size is set, none is
  applied. *(`test: TestADocumentOverItsSizeIsSaidAndNotRefused`, `test:
  TestADocumentHasNoSizeTheRepositoryDidNotSetItself`,
  `test: TestAReplacedDocumentStillThereIsNamed`, `test:
  TestAnOldDocumentIsReplacedByOneDocument`)*

## What no machine proves yet

Each rule below is held by a person reading, with what would prove it and what makes
that due. None is accepted as final.

| Gap | Today | Destination | Trigger |
|---|---|---|---|
| INV-025 | Whether a rule's check "changed" is read from its entry under `rules:`; a change to a script that a `run:` check calls is not seen, so a list recorded afresh after one is refused until the entry itself is touched | The command's own files counted as part of the check | The first such refusal |
| INV-024 | A pattern is read a line at a time, so a rule about what spans lines, or about which module imports which, is given a `run:` check with a command of the project's own; `harness/FRAMEWORK.md` shows some. A pattern written for such a rule passes and holds nothing, and nothing says so | None planned: reading each language's imports is what those commands already do | A project whose rule no command can check |

## Decisions

### ADR-0008 — Nothing is written into the repository to describe a change

Until 2026-12-01 a change to code started with a note under `design/changes/`, in four
parts, and the checker held each note to them. It is withdrawn
(design-harness/ADR-0019). The design is the record of what is decided, each decision
with its reason and what was rejected; why a change was made is in its pull request and
its commit message, which git keeps. The checker reads no note, and tells a repository
that still has them that it may remove them.

#### Alternatives rejected

- **Keep the notes for changes to the design only.** The decision in the design already
  says why, and the pull request that proposed it says the rest. A second copy beside
  the code is one more thing to keep true.
- **Put the reasoning in the pull request** was rejected when notes were adopted,
  because it stays on the server. The commit message does not: it is in every clone.

### ADR-0015 — A rule a person states may carry a check, adopted with its breaches known

A design's rules were read out of the code by a session, and the checker proved a fixed
few things about any repository. Nothing let a person state a rule the code does not
keep yet and have the code held to it, which is what governing a large codebase is. So
an invariant or a decision may be given a check in the frontmatter, by its id: a
pattern, a path no file may be at, or a command the repository already has. The rule
stays in the body, in words, with its reason; the check is how it is held.

A rule coming into force in a tree that already breaks it does one thing: the breaches
that are there are recorded as a list beside the design, the checker allows those and
refuses every other, and the list only shrinks. A rule may also name a day, and before
it reports what it finds and refuses nothing, so that it can be seen working before it
stops anyone. What each run found, rule by rule, is written as a report a pull request
or a CI job carries.

A check belongs to an id the document defines, so that every refusal names a rule a
person can read, and a spine's check reads its own area only. A drafting session writes
no checks: a pattern nobody tried is noise, and the backtest is how one is tried.

#### Alternatives rejected

- **Hold only the files changed after a date**, as notes are held. A file touched for
  another reason would then fail for breaches it always had, and an untouched file's
  breach could be copied freely.
- **Refuse everything until the tree is clean.** A rule could then never be adopted in a
  large repository, which is where rules are needed.
- **Key a known breach by its line number.** Every edit above it would make it new.
- **A plugin a project writes in Go, compiled into the checker.** The harness is replaced
  whole on update (design-harness/ADR-0005); a project's own checks are its own commands, run through
  `run:`.
- **Warnings with no day.** A rule that only ever warns is not held; the day is what makes
  the warning a notice.

## Files

| File | Purpose |
|---|---|
| `harness/cmd/check/held.go` | How each invariant is held, and the refusal of one held by nothing (design-harness/INV-031). |
| `harness/internal/rules/` | A rule's check (ADR-0015): compiles the entries under `rules:`, finds breaches in a file's content or a command's output, reads and writes the lists of known breaches, and sets one against the other. The checker and the backtest both find a breach through it. |
| `harness/cmd/check/` | The checker (design-harness/ADR-0002): `checks.go` holds files, tests, ids and the map; `notes.go` the notes; `contracts.go` a repository's role from the root's map, the `servers` block, the scan of `.proto` files, the two rules of roots/ADR-0010 and the line that says when they are off; `main.go` runs them and then `validate:`. `checks.go` also holds the areas and their spines (design-harness/ADR-0013), and `main.go` the `-for` that names the documents to read for a path. `rules.go` runs the checks of rules (ADR-0015), records known breaches for `-known`, weighs the documents, names the replaced ones still there, and writes the report for `-report`. |
