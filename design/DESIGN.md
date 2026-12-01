---
# The frontmatter: the part of the design a machine reads. Everything under the
# second line of dashes is read by people, and by sessions with no memory.
#
# The code this design accounts for. Every source file must be under one of
# these; the checker refuses one that is not.
files:
  - harness/**
  - bootstrap
  - .github/**
# The areas of the harness, each with a spine under design/spines/ holding its
# own rules. A file under none of them is this design's own.
spines:
  - name: check
    files:
      - harness/cmd/check/checks.go
      - harness/cmd/check/checks_test.go
      - harness/cmd/check/held.go
      - harness/cmd/check/main.go
      - harness/cmd/check/notes.go
      - harness/cmd/check/rules.go
      - harness/cmd/check/separate.go
      - harness/cmd/check/rules_test.go
      - harness/cmd/check/spines_test.go
      - harness/internal/rules/**
  - name: review
    files:
      - harness/cmd/review/**
      - harness/review/**
  - name: coldread
    files:
      - harness/cmd/coldread/**
      - harness/coldread/**
  - name: adoption
    files:
      - harness/cmd/reverse/**
      - harness/reverse/**
      - harness/templates/**
      - bootstrap
  - name: push
    files:
      - harness/safe-push
      - harness/safe_push_test.go
      - harness/hooks/**
      - harness/cmd/branch/**
      - harness/cmd/subject/**
      - harness/cmd/protection/**
      - harness/internal/convention/**
  - name: backtest
    files:
      - harness/cmd/backtest/**
      - harness/internal/history/**
  - name: roots
    files:
      - harness/cmd/sync/**
# Tests that must exist: each walks a path a fault would travel. The checker
# proves each is there; the gate below is what runs them.
tests:
  - TestEveryFileIsAccountedForOrRefused
  - TestAnIdIsDefinedOnceAndEveryCitationLands
  - TestACitationWithoutTheSlashIsToldTheFormToUse
  - TestAWorktreeIsNotANestedRepository
  - TestASessionIsStartedWithExactlyTheToolsItIsGiven
  - TestASkeletonIsKnownByItsMarkOnALineOfItsOwn
  - TestTheDocumentsToReadAreTheDesignAndTheAreasSpine
  - TestAnAreaIsReadWithTheDesignAndWithoutTheOtherAreas
  - TestASpineIsDraftedFromItsAreaAndTheDesignAlone
  - TestTheMarksLeftForAPersonAreCountedOneWay
  - TestAGlobReachesThroughDirectories
  - TestAChangeTheReviewRefusesIsNotPushed
  - TestTheReviewerIsHandedTheDesignAndOnlyTheSpinesTheChangeTouches
  - TestAnInvariantIsHeldByACheckATestOrTheReviewAndNeverByNothing
  - TestAFindingRefusesOnlyWhereItsRuleAndItsFileAreTheChanges
# The repository's own gate, run from the root after the checks pass.
validate: go -C harness vet ./... && go -C harness test ./...
# A commit's subject, and so a pull request's title, is a Conventional Commit.
commits: conventional
# The server's protection of main is read before every push, and a push is
# refused while it lacks a pull request, the harness check or the refusal of
# a force push.
protection: required
# The check of a rule this design states. The commands' old names are found
# nowhere but in the lines of bootstrap that carry an old harness across,
# which are the list of known breaches, and in the tests of that carrying.
rules:
  - id: ADR-0012
    files: [harness/**, bootstrap]
    except: ['harness/**/*_test.go']
    forbid: '(?i)elephant|goldfish'
  # The harness's own architecture, held by checks and not by a reader. Nothing
  # in it names a path on one person's machine.
  - id: INV-012
    files: [harness/**, bootstrap]
    forbid: '/Users/|/home/[a-z]+/|~/code'
  # No command gives a session a tool that writes or runs a command, and none
  # but internal/session writes the flags a session is started with.
  - id: INV-035
    files: [harness/**, bootstrap]
    except: ['harness/**/*_test.go', harness/internal/session/session.go]
    forbid: '"(Edit|Write|Bash|NotebookEdit|MultiEdit)"|--tools|--allowedTools|--dangerously-skip-permissions|--permission-mode'
  # Each line printed is a package the harness builds on that is not Go's own,
  # its own, or the one YAML reader.
  - id: INV-036
    run: "go -C harness list -deps -f '{{if not .Standard}}{{.ImportPath}}{{end}}' ./... | grep -v -e '^harness/' -e '^harness$' -e '^gopkg.in/yaml.v3$' || true"
---

# design-harness

This is the design: what this repository is for, how it works, what must always
hold, every decision in force with its reason and what was rejected, and which
files realise it. It is current state, edited in place; git is its history. It
changes by a pull request of its own, which a person approves, and code is then held
to it (ADR-0019).

## Scope

This repository is a tool for writing down a codebase's design and architecture and
enforcing them, made for codebases that agents work on: a method, and the scripts that
enforce it. It does the work of an architecture and design review board. The design is
where the mandated decisions of a codebase are kept; people reason about a change to
them and approve it; and the harness then holds every commit and every push to what
was approved, by a deterministic check wherever one can be written and by a model
reading the change wherever one cannot (ADR-0017, ADR-0019). It is not a way of
specifying each change before it is built: a design holds what must be governed and
nothing else (ADR-0014), it changes seldom once a project is established, and nothing
is written into the repository to describe a change. The method: each repository has
one design document, a machine refuses a commit or a push in which the code and the
approved document disagree, and a session with no memory is asked whether a changed
document can still be understood from its own text.

It holds three things. `harness/` is everything a project needs to work this way: the
checker, the review, the commands that draft a design and put it to a cold read, the
push script, the hooks, the templates and
the method written out in full, `harness/FRAMEWORK.md`. `bootstrap` copies `harness/`
into a project that already exists and adds what is missing around it. `design/` is
this repository's own design and the spines of its seven areas, held to the same
checker and the same review, so that the method is used on itself. Beside them is this repository's own CI workflow: the one `bootstrap` gives a project,
with a step added that holds a pull request to having been reviewed.

It holds no project's design but its own, and nothing that names a particular project.
It is not a library a project depends on: a project gets a copy and owns it (ADR-0005),
or, where it is one of several repositories under a root, uses the root's copy
(roots/ADR-0009).

## How it works

**The design** is `design/DESIGN.md`, the one thing in a repository that must not be
forgotten. It has a body, read by people and by model sessions, and YAML frontmatter,
read by a machine: which paths hold the code (`files:`), the areas the code is divided
into (`spines:`), which tests must exist (`tests:`), the checks of the rules it states
(`rules:`), the repository's own gate (`validate:`), whether each change is reviewed
(`review:`, which is `required` unless it says `advice`, where a breach is said and
nothing is refused, or `off`, where no session is run), whether a changed design is
read cold (`coldread:`, with the same three values), and what the push asks for
(`commits:`, `branches:`, `protected:`, `protection:`). `size:` is a number of lines a
repository may set for its own documents; the method sets none. Each key is defined in
the spine of the area that reads it.

**A spine** is the design of one area of a repository too large for one document
(ADR-0013). The frontmatter names each area and the files it holds, and each area has a
document, `design/spines/<name>.md`, with the same sections as the design and the rules
of that area alone. The design then holds only what binds every area. Whoever changes
an area reads the design and that area's spine, and none of the others. Each document
numbers its own ids. Within a document an id is cited bare; an area's is cited from
anywhere else as `checkout/ADR-0003`, and the design's is cited from a spine as
`<repository>/ADR-0004`.

**What happens to a change.** There are two kinds, and a change is one or the other
(ADR-0019, INV-039).

*A change to code* is nearly every change. It is held to the design as the branch it
is headed for has it, the default branch or another the design protects
(push/INV-041): the checker runs at every commit, and `safe-push`, the one way a branch
is pushed, runs in order:

1. **The checker.** It refuses what a machine can prove with no judgment: a file no
   document accounts for, a named test that does not exist, an id cited and defined
   nowhere, any breach of a rule that has a check, and a change that alters the design
   together with code.
2. **The review.** One model session reads the change against the design and the spine
   of each area it touches, and names each rule the change breaks, by id, file and
   line. The command decides from what it reports, and a breach refuses the push
   (ADR-0017). The author of a change cannot let a finding stand: the code is changed
   until it keeps the rule.
3. **The push and the pull request**, which carries the checker's report and the
   review. CI runs the checker again. Holding a pull request to having been reviewed
   is a step in a project's CI that its implementer wires, from two commands the
   harness gives (review/INV-033). A person merges.

*A change to the design* is a proposal: a rule or a decision added, changed, weakened
or removed, or an area's boundary moved. It is a pull request of its own that alters
no code. The checker runs on it; each document it alters is read cold, and one that
cannot be explained is not pushed (coldread/ADR-0003); and the review says first, in
the pull request, each rule it weakens and any code that does not yet meet a rule it adds.
None of that approves it. A person reads it, reasons about it and merges it, and only
then is code written against it. Why it changed is said in the pull request and its
commit message, which git keeps.

This repository is divided into seven areas, and uses the method on itself:

| Area | What it holds | Spine |
|---|---|---|
| `check` | The checker, and the checks of rules with their lists of known breaches | `design/spines/check.md` |
| `review` | The review of each change, its record, and the cases it is measured on | `design/spines/review.md` |
| `coldread` | The questions put to sessions with no memory; the one that refuses an unclear design at the push, and the cases it is measured on | `design/spines/coldread.md` |
| `adoption` | `bootstrap`, the survey, the skeleton, the draft and the templates | `design/spines/adoption.md` |
| `push` | `safe-push`, the hooks, branch names, subjects, the server's protection | `design/spines/push.md` |
| `backtest` | A rule or a boundary tried against the repository's history | `design/spines/backtest.md` |
| `roots` | Several repositories under one root: the map, and citations of the root | `design/spines/roots.md` |

Two packages belong to no area, because every area uses them:

- `internal/design` reads the frontmatter and finds what every command needs: the
  repository a command was typed in, its harness, the files the design must account
  for (git's view of the tree, never `.git` or `design/`), the areas and their spines.
  A directory with a `.git` of its own is another repository or another checkout, and
  is never walked into. Every command starts here.
- `internal/session` is the one place a model is started: the arguments, the settings
  file, the runner the tests replace. No session is given a tool that writes (INV-035).

## Principles

- **A design governs; it does not describe.** Only what must be governed goes in one,
  each project's rules are written once, and every project holds them in the same
  format (ADR-0014).
- **The design is current state; git is the history.** This document says what is
  decided now, is edited when that changes with the reason in the commit, and keeps
  each decision's id for life so that citations land (ADR-0001).
- **A machine checks little, and is always right about it.** Whatever cannot be
  decided without judgment is read by a person (ADR-0002).
- **A session reads and reports; a command decides.** A session that reviews a change
  may refuse it, and only for a rule the design states, named by id, in a file the
  change touches (ADR-0017). A session that reads a changed design cold may refuse it,
  and only by the verdict it ends with (coldread/ADR-0003). A session that drafts
  replaces nothing a person wrote unless that person forces it (adoption/ADR-0004).
- **People decide the design; the harness enforces what they decided.** No session and
  no command approves a change to the design, and nothing an author writes excuses
  code from a rule (ADR-0019).
- **Adopting takes nothing away.** It overwrites no file and replaces no hook a
  project already uses. What it adds that can refuse a push is the refusal to push
  `main`, and the checker, against frontmatter written so that it passes; the project's
  own gate is left for a person to switch on (adoption/ADR-0004, push/ADR-0006).
- **What a project gets is whole.** Nothing in `harness/` is needed from outside it
  (ADR-0005).

## What must always hold

The first four are what the harness is for, in the owner's words of 2026-11-29: it acts
as a human architect and design reviewer would; it enforces the invariants of the whole
repository and the design and invariants of each spine; it prefers deterministic checks
and uses inference where a stated principle needs it; and a design is limited to the
critical rules that keep the overall design good.

- **INV-029** — Every change pushed through `safe-push` is reviewed against the design
  and the spine of each area it touches, and a change that breaks a rule they state is
  not pushed. A change that could not be reviewed is not pushed either.
  *(`test: TestAChangeTheReviewRefusesIsNotPushed`)*
- **INV-030** — The reviewer is handed the whole repository's design and the spines of
  the areas the change touches, and no other spine; a rule a check already holds is
  named to it as not its to judge, so that inference is spent only where no check can
  be written. *(`test: TestTheReviewerIsHandedTheDesignAndOnlyTheSpinesTheChangeTouches`)*
- **INV-031** — Every invariant is held by something: a check, a test it names, or the
  review. With the review switched off, an invariant with neither a check nor a test is
  refused. *(`test: TestAnInvariantIsHeldByACheckATestOrTheReviewAndNeverByNothing`)*
- **INV-032** — The command decides a review's verdict, not the session. A finding
  refuses only where it names a rule that was handed over and a file the change
  touches; a rule weakened is counted where the document named is the design or a
  spine as the change alters it, whether or not the rule is still defined, since the
  change may have removed it, and it refuses nothing: it is said first in the pull
  request, for the person who approves the design; nothing the author of a change
  writes lets a finding stand; a reply with no verdict is not a pass.
  *(`test: TestAFindingRefusesOnlyWhereItsRuleAndItsFileAreTheChanges`)*
- **INV-039** — A change alters the design or the code, and never both. The design is
  `design/DESIGN.md` and the spines: their text and every key of their frontmatter but
  the lists that account for the code, `files:` and `tests:`, of the design and of each
  area, which change when a file or a test is added and decide nothing. A change that
  alters anything else of them together with a file the design accounts for is refused
  at the commit and at the push, so that code is only ever held to a design a person
  has already approved. Where the branch a change is headed for has no design yet,
  nothing is approved and nothing is compared: adopting the method adds the design and
  the harness in one change. *(the checker, `test:
  TestAChangeAltersTheDesignOrTheCodeAndNeverBoth`)*
- **INV-040** — The checker runs at every commit as well as at every push: the
  `pre-commit` hook runs it, without the repository's own gate, and refuses the commit
  where it fails. *(`test: TestACommitTheCheckerRefusesIsNotMade`)*
- **INV-035** — No session the harness starts is given a tool that writes or runs a
  command: a session reads and answers, and only a command writes. The flags a session
  is started with are written in `internal/session` and nowhere else, so that there is
  one place to read what a session can do. *(a check)*
- **INV-036** — The harness builds on Go's standard library, its own packages and one
  YAML reader, and on nothing else: a copy in a project brings no other dependency with
  it. *(a check)*
- **INV-001** — Design before code: no source file exists that the design does not
  account for. *(the checker; `test: TestEveryFileIsAccountedForOrRefused`)*
- **INV-003** — A decision or invariant id is defined once in a document, the design or
  a spine, and every id it cites as its own is defined in it; another repository's,
  qualified by its name, is not this document's to define. Qualified means the name, a
  slash and the id; an id after a name and a space is the document's own.
  *(`test: TestAnIdIsDefinedOnceAndEveryCitationLands`, `test:
  TestACitationWithoutTheSlashIsToldTheFormToUse`)*
- **INV-012** — Nothing under `harness/` needs anything outside it, or names a
  particular project. One test looks outside: `bootstrap_test.go` looks for `bootstrap`
  beside `harness/`, runs it where it finds it, which is here, and skips where it does
  not, which is in every project's copy. No file in it names a path on one person's
  machine. *(a check for such paths; the rest by the review; adoption/INV-009's test proves a
  copy works alone)*
- **INV-021** — No session and no reader is handed another area's spine: a cold read of
  one area is handed the design and that area's spine; a session drafting a spine is
  handed the design and a survey of that area's files alone; and `check -for` names the
  design and the spines of the areas the paths fall in, and no other. *(`test:
  TestAnAreaIsReadWithTheDesignAndWithoutTheOtherAreas`, `test:
  TestASpineIsDraftedFromItsAreaAndTheDesignAlone`, `test:
  TestTheDocumentsToReadAreTheDesignAndTheAreasSpine`)*

## What no machine proves yet

Each rule below is held by a person reading, with what would prove it and what makes
that due. None is accepted as final.

| Gap | Today | Destination | Trigger |
|---|---|---|---|
| A design holds only what must be governed (ADR-0014) | The prompts and the documents say so; the checker says what each document weighs; the comprehension cold read lists what the document holds that needs no governing, as advice. Whether each rule earns its place is still decided by a person | A cold read whose list is known to be right, tried on designs with planted rules of one function, and then counted in its verdict | The first design merged with rules of one function that the list did not name |
| ADR-0017: how often the review is wrong | Measured on the kept cases, whose results are in `harness/review/cases.md`: small changes, a breach seen only through a file the change does not touch, a change across three places and two spines, and a change of over 500 files. `review -last N` replays it over a repository's own history. Not measured: a real repository's largest changes, a design with dozens of spines, any model but the configured one | A case added each time the review misses a breach or cries one in use | The first breach merged that the review passed |
| ADR-0019: a person approved it | The harness makes a change to the design a pull request of its own and says first what it weakens. Whether a person read and approved it is the server's to hold: a required approval, or a rule that names who must approve a change under `design/`. The harness does not read that setting, and an agent with the right to merge could merge its own proposal | `protection` reading that the default branch requires an approval, and that `design/` has an owner where the server has such a rule | The first design change merged that no person approved |
| ADR-0019: a wrong finding | Where the review wrongly says code breaks a rule, the author cannot let it stand. The ways on are to ask again, which the pull request then says; to make the rule say what it means, by a proposal; or `review: advice` | How often it happens, counted from the refusals a repository keeps | A change held up by a finding that a person judged wrong |
| INV-040 | The hooks are installed by `harness/hooks/install`, once in each clone; a clone where nobody ran it commits unchecked, and the push and CI are what catch it | none the harness can give: git does not carry hooks with a clone | not due |
| INV-012 | a check refuses a path on one person's machine; that nothing names a particular project is held by the review | none a pattern can give without a list of every project's name | not due |

## How a change lands

As *What happens to a change* says above: a change branch, `harness/safe-push`, a pull
request, and a person merges; a change to this design or a spine first, on its own.
One thing more holds here. A change to `harness/` is a change to what every project
that updates will get, so its pull request says what a project that already has the
harness must do, or that it need do nothing.

## Decisions

One decision each, with its reason and what was rejected. The ids are kept so
that a citation always lands. A decision states a constraint, never a value:
where it depends on a number or a string, it says what the value must satisfy
and names the file the value lives in.

### ADR-0001 — One design document per repository, and it is current state

A repository's design is one file, `design/DESIGN.md`, holding purpose, mechanism,
invariants, decisions and the map of files; a repository too large for that divides
into areas, each with a document of its own under this one (ADR-0013). It is edited in place when something
changes, with the reason in the commit, and git is its history. A decision keeps its id
for life.

One file because the document's reader is handed all of it at once, a cold read most of
all, and a design spread over many files is one nobody can be handed. Current state
because a reader should never have to work out which of two statements still holds.

#### Alternatives rejected

- **One file per decision, with a status and a superseded-by chain**, the usual ADR
  directory. The project this method was drawn from worked that way first. Reading the
  design meant replaying its history, an index had to be kept in step by hand, and a
  session handed the directory spent its attention on decisions no longer in force.
- **A wiki or documents outside the repository.** They cannot be changed in the same
  pull request as the code, so they drift, and a checker cannot hold a push to them.

### ADR-0002 — The checker proves a few small things, and refuses on each

The machine checks only what it can be right about every time: files accounted for,
named tests present, ids that land, a change that is the design's or the code's. Each is a refusal with a
line saying what and where, and there are always two fixes: amend the design or change
the code. What the frontmatter does not state, the checker does not check.

A check that is sometimes wrong gets switched off, and takes the trustworthy ones with
it. The value of the small check is that a FAIL is never argued with.

#### Alternatives rejected

- **Lint the prose**: require every decision to have a reason of some length, every
  invariant a proof in a fixed grammar. It measures form, is satisfied by filler, and
  refuses honest documents that are shaped differently.
- **Have a model judge every design at every push.** A session reads a design only
  where a change alters it, and judges whether it can be followed, not its form. See
  coldread/ADR-0003.
- **Fail on `TODO(design)`.** The adoption pull request is itself pushed through the
  checker, with the marks still in it; refusing them would make the method impossible
  to adopt through its own door. They are counted and reported instead (check/INV-010).

### ADR-0005 — A project gets a copy of the harness, in Go, and owns it

`bootstrap` copies `harness/` into the project, where it is a Go module of its own
that needs nothing outside its directory and has one dependency, a YAML parser.
The commands are run with `go -C harness run`, so the checker, the hooks and the push
need the Go toolchain and git and nothing else, whatever language the project is
written in. Three things need more, and say so when it is missing: opening a pull request
needs GitHub's `gh`, so does reading the server's protection where the frontmatter asks for
it (push/ADR-0011), and the cold read and the drafting session need the `claude`
command-line tool. The scripts set `GOWORK=off` so that
a project's own Go workspace does not claim the module. Updating is running
`bootstrap --update`, which replaces the copy, an earlier form of this harness included,
and keeps the project's settings.

A copy because the hook that guards every push must work offline, from a fresh clone,
at the version the project last reviewed; and because a project should be able to read
and change what refuses its pushes.

What bootstrap writes around the copy fits the repository it finds: which file holds
the rules, and which runner CI uses. That is decided in adoption/ADR-0018.

#### Alternatives rejected

- **A released binary or `go run module@version`.** Every push would depend on a
  network and on this repository staying where it is, and the version in force would
  be a string in a script rather than code in the pull request that changed it.
- **A git submodule.** Fresh clones and worktrees arrive without it, and the hook
  fails exactly when someone new starts.
- **Python or shell for the checker.** Shell cannot parse the frontmatter safely; Python
  brings an interpreter version and a package environment into every hook. What is
  shell, `bootstrap`, `safe-push`, the two hooks and their installer, parses nothing: each only
  drives git, `gh` and the Go commands.
- **A flag that replaces whatever is in `harness/`.** One mistyped path deletes a
  directory of the project's own. An earlier harness is known by what it holds.

### ADR-0012 — The commands are named for what they do

A name says what a thing does, so that a reader needs no story to follow a command
line. The command that drafts a design from existing code is `cmd/reverse`, the one
that puts a design to sessions with no memory is `cmd/coldread`, and the one that
reviews a change against the design is `cmd/review`. A place a draft could not answer
is marked `TODO(design)`, and the marks the commands leave in a project's files are
`<!-- design:skeleton -->` and `<!-- design:project:begin -->` / `:end -->`. Two of the
commands had other names once. A check holds those names out of `harness/` and
`bootstrap`; the lines of `bootstrap` that carry an old harness across are its known
breaches, and come off the list when that carrying is dropped.

#### Alternatives rejected

- **Keep the animals and explain them in the README.** A name that needs its
  explanation read first is a cost paid by every reader, and the explanation was there
  and did not land.
- **Keep the commands' names and drop the animals from the prose only.** The README
  cannot show a command line without the name, so the question comes back there.
- **`draft` for the first command.** Its last step is `draft`, and `draft draft` reads
  as a mistake; `reverse` is what the README already called the work.

### ADR-0013 — A design may divide the code into areas, each with a spine

A design may name areas of the code in its frontmatter, under `spines:`, each with the
globs it holds. Each area then has a spine, `design/spines/<name>.md`: a document with
the design's sections and the rules of that area alone. The areas are defined in the
design and nowhere else, so that the division is one decision read in one place; a
spine says nothing about which files are its own. A file is under one area at most, and
the areas and the spines on disk are the same set (check/INV-019). Each document numbers its
own ids, and a citation across documents names the other (check/INV-020). Whoever works in an
area, person or session, is handed the design and that area's spine and no other
(INV-021).

The reason is the reader. ADR-0001 keeps a design in one file because its reader is
handed all of it at once. In a repository of millions of lines that file is either too
thin to build from or too long to read before a change, and an agent that reads the
rules of forty areas to change one has spent its attention on thirty-nine that do not
bind it. An area's rules are read by whoever changes that area. Ids are each document's
own because one sequence across a large repository is taken by two pull requests at
once, and because an area's spine can then be written, read and renumbered by the
people who own the area. The word is the one the project this method was drawn from
used for such a document; until 2026-11-27 this repository used it for a design's
frontmatter, which is now called the frontmatter.

Nothing changes for a repository with no `spines:`.

#### Alternatives rejected

- **One document, however large.** The cold read fails first, and then people stop
  reading before they change things, which is the failure the method exists to prevent.
- **A design per directory, found by walking up from a file**, as `CLAUDE.md` files are.
  The division is then nowhere written down, two documents can both claim a file with
  no rule to say which wins, and a reader cannot see the areas without walking the tree.
- **Each spine lists its own files.** The same fact in as many places as there are
  areas: an overlap is found only by reading all of them, and moving a boundary is two
  edits that can disagree.
- **One sequence of ids across the repository.** Every citation would be bare, but two
  pull requests in different areas take the same number, and a renumbering in one area
  is a change to the whole.
- **Split the repository into several under a root** (roots/ADR-0009). That is the right
  answer where the parts are built and released apart. A single application whose parts
  ship together is one repository, and its history, build and reviews should not be cut
  up to make its design readable.
- **Hand a cold read every spine.** It is the whole design, but it is the size the
  areas exist to avoid, and it is not what a person changing one area reads.

### ADR-0014 — A design holds what must be governed, and nothing else

The method is a tool for documenting a codebase's design and architecture and enforcing
them. A rule or a decision belongs in a design when it has to be governed: it binds
more than one part or more than one person's work, a change could break it without
anyone noticing at the place it was broken, and whoever changes the code must know it
beforehand. A choice inside one function or one file, which whoever edits it can see
and change safely, is code and stays there. A project that already has architecture
documents, standing rules or decision records brings what they govern into the design
when it adopts the method and retires the old copies; the design does not point at a
second set that stays in force. Every project that adopts the method so holds its
standards once, in one format.

The aim, in the owner's words of 2026-11-29, is "only the critical rules to enforce good
overall design, encapsulation etc", of the kind the twelve-factor app states: few, each
about how the parts are kept apart and what each may depend on, each one a reviewer can
hold a change to. Configuration comes from the environment; a service owns its store;
one area reaches another only through its interface. Rules of that kind, and no manual
of how the code is written.

This was the purpose from the start and was written nowhere, and what was not written
was not kept: the README described the mechanics, the drafting prompts said to write
what the code proves, and a first draft on a large repository came back with rules at
the level of one function, beside architecture documents that still said the same
things another way. A document that holds everything is read by nobody, and a rule
among a hundred descriptions is not enforced. One format across projects is what lets a
person, an agent or a check move from one to the next.

What says so: the opening of `README.md` and of `harness/FRAMEWORK.md`, the two drafting
prompts, the templates' opening paragraphs and the rules in a project's `CLAUDE.md`.
The checker says what each document weighs and names each replaced document still on
disk. It applies no size of its own: a number fixed here would be wrong for most
repositories, too tight for a very large one and no test at all of a small one that
holds the wrong things. Whether a document is the right size is whether it holds only
what must be governed, so the comprehension cold read is asked to list what it holds
that needs no governing. A repository that wants a number sets `size:` itself. Whether
a rule earns its place is decided by a person.

#### Alternatives rejected

- **A design describes the whole repository, so that a session can build from it
  alone.** It was never the aim, and it does not scale: the document grows with the
  code and goes stale with every edit. A cold read asks whether what governs a change
  is there, not whether every detail is.
- **Leave a project's existing documents in force and cite them.** Less work on the day
  of adoption, and two standards from then on, with nothing to say which wins and
  nothing a checker can hold.
- **Let each project choose its own format for its rules.** Then nothing learned in one
  carries to the next, and no check can be written once for all of them.

### ADR-0017 — Every change is reviewed against the design by a model, and a breach refuses the push

The checker proves what a pattern, a path or a command can. Most of what a design
decides is not that kind of rule: which part owns which data, what may call what, what
must happen before what. Those rules said "read at review", and in practice nobody
read them, so the code drifted from them with every change and the design described a
repository that no longer existed. The owner, on 2026-11-29: "the whole point of this
is to be the reviewer that ensures that every PR is in line with the stated design".

So `safe-push` runs `cmd/review` on every push, after the checker. A session reads the
change's code against the design and the spines of the areas it touches, and names each
rule the change breaks by id, file and line. A breach refuses the push.

A deterministic check is preferred wherever one can be written: it costs nothing, it is
never wrong, and it can be tried against the history. The review holds the rest. The
checker counts, on every run, how many invariants each holds.

A model is sometimes wrong, and the decision is built around that:

- The session reports; the command decides. A finding that cites a rule the session was
  not handed, or a file the change does not touch, refuses nothing.
- The session is told to report only what it can anchor to a rule's id and a changed
  line, and that it is not a general code reviewer.
- There is no flag that skips the review, and nothing the author writes lets a finding
  stand (ADR-0019). Until 2026-12-01 a finding could be overruled in a note of the
  change; the author is often an agent, and an agent overruling a correct finding was
  the likeliest way for a breach to merge.
- A repository may set `review: advice` while it learns how the review behaves on its
  code, or `review: off`, and then the checker refuses every invariant nothing holds.

A review that can be gone around holds nothing, so each way around it found is closed
or said (review/INV-033, review/INV-034). A pull request opened without `safe-push` is caught by a
step in CI, which runs the review or asks for its record; the harness gives the commands
and each project wires the step, as this repository's own workflow does. A change to the design is
reviewed too: each rule it weakens is said first in the pull request, for the person
who approves it. A session run by something other than `claude`, rules weakened, and
code that passed only on being asked again are each put first in the review.

How often the review is wrong is measured and kept: `harness/review/cases.md` holds
how the review did on the cases under `harness/review/cases/`, and a test fails when the
prompt, the model or the cases change without the review being tried on them again
(review/INV-037).

#### Alternatives rejected

- **Keep model verdicts as advice.** That was the decision until now, and it left every
  rule without a check held by nobody. Advice pasted into a pull request is not read.
- **Only deterministic checks.** They cannot express most architectural rules, and a
  design cut down to what a pattern can check is not the design.
- **Review in CI only.** The push is where the author is, with the change in front of
  them; CI repeats what was already said. CI is the second line, and a project wires it.
- **Let the session's own verdict stand.** Then one invented rule id refuses a change.
- **A flag to skip the review.** It would be used, and nothing would record why.

### ADR-0019 — The design changes by a pull request of its own, which a person approves, and then the code is held to it

The harness is a review board for a codebase's architecture. The design is where the
mandated decisions are kept, and the harness applies them to every commit and every
push. The owner, on 2026-12-01: "if we want to change the design, the design changes
need to be proposed as a PR to change them before code can be committed against the
changed design rules. humans need to reason about and approve changes to the design,
then the harness enforces those decisions."

Until then a change could amend a rule and the code together, and the code was judged
against the rule as amended. The instructions said so: change the code, or amend the
rule in the same change. An agent whose code broke a rule could loosen the rule in the
same pull request, and the breach merged unless whoever merged noticed one altered line
of the design among the code. A finding could also be overruled by its own author, in a
note. And every change to code was asked to start with a note under `design/changes/`,
which made the method a process each change paid for, and filled the repository with
documents that decided nothing.

So:

- A change alters the design or the code, never both (INV-039). The lists in the
  frontmatter that account for the code, `files:` and `tests:`, are not design: they
  say where the code is and which tests exist, and they change with it.
- A change to the design is a pull request of its own. The harness checks it, has it
  read cold, and says first what it weakens. A person approves it. Requiring that
  approval is the server's work, a required review or a rule naming who approves
  changes under `design/`, and each project's to set.
- Code is held to the design as approved, at every commit by the checker (INV-040) and
  at every push by the checker and the review.
- Nothing the author of a change writes excuses it. Where the review refuses a change,
  the code is changed; or, where the rule is wrong, a change to the rule is proposed.
- Nothing is written into the repository to describe a change. A design's decisions
  carry their own reasons and what was rejected; why one changed is in the pull
  request and the commit message, and git keeps both. `design/changes/` is retired
  everywhere.

A rule states what will prove it when it is proposed, `test: <name>` in its text. The
test arrives with the code, which adds its name to `tests:`; until then the review
holds the rule. A check under `rules:` is design, and is proposed with the rule, with
its list of the breaches already in the code.

A proposal comes before its code, so on the day a rule is approved there may be code
that does not meet it: a feature not yet written, or code written before the rule.
The review names that code in the proposal's pull request, for the person approving
it, and refuses nothing for it. The design carries no line saying that a rule is not
built yet. Until 2026-12-01 such code refused the proposal unless a row of *What no
machine proves yet* owned up to it, and the row became false when the code merged; it
could not be deleted with the code (INV-039), so each change to the design took a
third pull request that decided nothing.

#### Alternatives rejected

- **A row in the design for each rule approved and not yet built.** It was the rule
  until 2026-12-01. The row says nothing the proposal's pull request does not, and
  removing it is a third pull request for a person to approve.
- **Let a change to code delete such a row.** It is an exception to the rule that a
  change alters the design or the code and never both, and every exception to that
  rule is a way for code to edit what it is held to.
- **Amend the rule and the code in one change.** It was the rule until now. Whoever
  wants the code through is the one editing the rule, and the edit is one line among
  many.
- **Let a model approve a change to the design.** A model can say what a change
  weakens and whether the text can be followed. Whether the architecture should change
  is a judgment for the people answerable for it.
- **Let the author overrule a finding, on the record.** The record was read by whoever
  merged, if they read it. An escape the author holds is not a review.
- **A note in the repository for each change, or for each change to the design.** Git
  already keeps what changed and why. Notes pile up beside the code, are read once and
  go stale.
- **Have the harness require the approval itself.** It runs on the author's machine,
  where the author could answer for the reviewer. The server is where a second person
  is.
- **Forbid any edit to the design's files with code.** Adding a file under a new path,
  or a test, would then need a proposal, and people would stop keeping the lists true.

## Files

| File | Purpose |
|---|---|
| `harness/FRAMEWORK.md` | The method, written for whoever works in a project that uses it. Its presence is how `bootstrap` knows a `harness/` is this one in its current form. |
| `harness/go.mod`, `harness/go.sum` | The harness's own module, `harness`, with one dependency (ADR-0005). |
| `harness/internal/design/` | Reads the frontmatter and the spine of each area it defines (ADR-0013), walks the repository, finds the root and the harness, matches globs, recognises test files, counts the marks left for a person and knows a skeleton by its mark. |
| `harness/internal/session/` | Starts a model session through the `claude` tool with exactly the tools it is given; reads a settings file. |
| `.github/workflows/harness.yml` | This repository's CI: vet, the harness's tests, the checker. A copy of the template. |
| `.github/ISSUE_TEMPLATE/problem.md` | What a person opening an issue is asked for: what happened, what was expected, where. |
