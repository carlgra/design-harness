---
# The spine of the area `check`: its rules alone. Which files the area holds is
# said once, in design/DESIGN.md under spines:. These tests must exist in the
# area's own test files.
tests:
  - TestANamedTestMustExist
  - TestADesignNoteCarriesItsParts
  - TestADesignSaysWhatItsNotesCarry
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
  - TestTheCheckerCountsWhatTheNotesOverrule
  - TestAReplacedDocumentStillThereIsNamed
  - TestAnOldDocumentIsReplacedByOneDocument
  - TestTheReportCarriesEachRuleAndWhatItFound
  - TestAKnownBreachIsFollowedWhenItsFileMoves
---

# check

The checker and the checks of rules: what is refused on every run, with no judgment. This is the spine of one area of the harness. What binds every area is in
`design/DESIGN.md`, which is read first; its rules are cited here as `design-harness/<id>`.

## How it works

**The files a design accounts for.** Six files at a repository's root need no entry in `files:`, because
they are how a repository works rather than its code: `README.md`, `CLAUDE.md`,
`AGENTS.md`, `LICENSE` (with or without `.md` or `.txt`), `.gitignore` and
`.gitattributes`. A glob is matched one path element at a time: `*` does not cross a
`/`, an element that is `**` stands for any number of directories, none included, and a
glob ending `/**` is everything under a directory.

**A rule's check** is what holds the code to a rule a person stated (ADR-0015). An
entry under `rules:`, in the design or in a spine, names the `id:` of an invariant or a
decision that document defines and exactly one check: `forbid:`, a regular expression
no line may match; `require:`, one that some line of every file must match; `absent:`,
globs no file may be under; or `run:`, a command run from the root, each line of whose
output is a breach. `files:` and `except:` say which files a pattern reads; a design's
check reads every file by default, a spine's never reads outside its area. A breach is
known by its file and the text found, never its line number, so it stays the same
breach when the lines above it move; a command's `path:line:` prefix is read and the
line number dropped the same way. The breaches in the tree when a rule is adopted are
written by `check -known` to `design/rules/<id>.known`, an area's to
`design/rules/<area>/<id>.known`. The checker allows a breach on the list and refuses
any other. An entry of the list that is no longer found is refused too, until `check
-known` takes it off, and `check -known` never adds to a list that exists: so a list
only shrinks, and a breach once mended cannot return. A listed breach found under
another file, the same text after a rename or a move, is neither new nor mended: the
checker says it moved, and `check -known` follows it, so the list is no longer for it. A rule with `from:` a date
reports what it finds as warnings before that day and refuses from it. Where the
change's merge base with the default branch can be read, an entry added to an existing
list since then is said as a warning for whoever merges. `check -report <file>` writes
the run as Markdown, each rule with what is new, what is known, and what the change
mended or added, and appends the same to a GitHub job's summary where there is one. `safe-push` puts
that report in the pull request's body where the design gives any rule a check.

The checker also weighs each document, says the size of the design and of the largest
spine on every run, and warns of one over `size:` lines only where the design sets
itself a size: the method sets none, since what is right depends on the repository; and it names each document under `replaces:`, the design's or a spine's, that is
still on disk. Neither refuses.

- `cmd/check`, the checker, loads the design and refuses, in every repository, four
  things, and under a root three more that are described further down, the map, a
  citation of the root's, and the contracts rules: a file under no
  glob in `files:`; a name in `tests:` that appears in no test file the design accounts
  for; a decision or invariant id defined twice, or cited and defined nowhere; and a
  change note, dated from `notes: from:`, that lacks a section or leaves one empty.
  A note's date is the `YYYY-MM-DD` its file name opens with, and a section is a
  heading of any level whose title begins with the section's name, case and a leading
  "The" aside, so `## The problem` is the section `Problem`. A decision is defined by a heading that opens with its id, `### ADR-0008 — …`; an
  invariant by a list item or heading that opens with its id and then a dash or a colon, `- **INV-002** — …`, so that a list item which merely begins with an id cites it;
  any other appearance is a citation, and one written `other-repository/ADR-0007` is
  that repository's and is not looked up. The slash is the only form: the name, a
  slash and the id, with nothing between. An id written after a name with a space,
  `billing ADR-0008`, is a bare id, this document's own, and is refused when the
  document does not define it. Every such refusal says how another repository's id is
  cited. Where the word before the id is a name a citation could be qualified by, the
  root's, a repository's on the root's map or on this design's own, or an area's, the
  refusal names the citation it expects, `billing/ADR-0007`; the word is found through
  a space, backticks, emphasis and a possessive. The document's own name before an id
  is no such word. Then the checker runs `validate:`. It also
  counts the places the document still says `TODO(design)` outside backticks, the
  mark a draft leaves for a person, and reports the count without failing.

## What must always hold

- **INV-002** — A test the design names exists, as a whole word, in a test file the
  design accounts for. *(`test: TestANamedTestMustExist`)*
- **INV-004** — A change note dated from the frontmatter's `notes: from:` carries every
  section the frontmatter asks of a note, each with something under it; a note dated before
  is never reread. *(`test: TestADesignNoteCarriesItsParts`,
  `test: TestADesignSaysWhatItsNotesCarry`)*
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

### ADR-0008 — A change starts with a note in four parts, from a date

A change to code starts with `design/changes/<date>-<slug>.md`: the problem, the plan,
the alternatives rejected, the files. The checker requires each section of every note
dated from the frontmatter's `notes: from:`, with something under it. A repository asks more
of its notes by listing more sections in its frontmatter.

The note is where the alternatives are written while someone still remembers them. The
date is there because a rule binds what is written after it exists: rereading old notes
against new rules turns every new rule into an afternoon of editing history.

#### Alternatives rejected

- **Put the reasoning in the pull request.** It stays on the server, outside the
  repository, and is not there for the next session to read.
- **Require a new decision for every change.** Most changes are within the decisions in
  force; a record for each buries the ones that decide something.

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
