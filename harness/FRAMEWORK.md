# The design harness

How this repository is worked on. It travels with the harness, so that the method is in
every repository that uses it and nothing has to be looked up elsewhere.

## The idea

This is a way of writing down a codebase's design and architecture and enforcing them:
the rules it is governed by, in one format, with a machine that holds the code to them.

An agent writes most of the code now. The judgments that used to be left in the code, and
in the heads of the people who wrote it, are lost every time a session ends. So the ones
that govern the codebase are written down, in one document per repository, and every
change is held to them.

It works as an architecture and design review board does: it reads every change against
what has been decided and refuses one that breaks it. It is not a way of specifying
each change before it is built. Once a project is established its design changes
seldom, and nearly every change is code within it, which needs no document of its own.

Two things keep that honest.

**The design is the repository's memory.** `design/DESIGN.md` holds what it is
for, how it works, what must always hold, every decision in force with its reason and
what was rejected, and which files realise it. It is current state. A machine, the
checker, holds the code to it on every push.

**A cold read tests it.** When the design changes, a session with no memory is handed
the changed document, and only that, and asked to explain the repository from it. What
it cannot explain, the document does not say, and the change is not pushed. Everyone
who arrives later, person or agent, starts with no memory too.

## What is where

```
README.md            what this is and why it exists
CLAUDE.md            how an agent works here: the rules, and the project's own
                     (in AGENTS.md, where CLAUDE.md only points at it)
design/DESIGN.md     the design, with its frontmatter
design/spines/       in a large repository: one document per area of the code, its spine
harness/             the checker, the cold read, the reverse command, the push script, the hooks, this file
                     (in a repository nested under a root, the root's: ../harness)
<code>               the project itself
```

## The design document

One file. Its sections, in order:

| Section | What it holds |
|---|---|
| the frontmatter | The small part a machine reads. Below. |
| Scope | What the repository is for, what it holds, what it deliberately does not. |
| How it works | The parts, what each does, how they fit together. |
| Principles | The few rules of thumb every decision refers back to, each citing the decision that set it. |
| What must always hold | The invariants, each with an id and what proves it. |
| What no machine proves yet | Each invariant held only by a person reading: how it is held today, what would prove it, what makes that due. |
| How a change lands | The path of a change to code, and of a proposal to change the design. |
| Decisions | Every decision in force: what, why, and the alternatives rejected. |
| Files | Every path the frontmatter accounts for and what it is for; then each path a fault would travel and the test that walks it. |

What belongs in it:

- **Only what must be governed.** A rule or a decision belongs in a design when it has to be governed: it binds more
  than one part or more than one person's work, a change could break it without anyone
  noticing at the place it was broken, and whoever changes the code must know it
  beforehand. A choice made inside one function or one file, which whoever edits it can
  see and can change safely, is code, and stays in the code.
  A design that holds everything is read by nobody, and a rule lost among a hundred
  descriptions is not kept.
- **One place for a rule, in one format.** A project that already has architecture
  documents, standing rules or decision records brings what they govern into the design
  when it adopts the method, as decisions and invariants, and retires the old copies. The
  design does not point at a second set of rules that stays in force: two places that
  say what governs are two standards. Every project that works this way then holds its
  standards in the same shape, and a person or an agent who knows one knows where to
  look in the next.

How it is written:

- **It is current state; git is the history.** When a decision changes, the document is
  edited in place and the reason goes in the commit. Nothing in it says "previously" or
  "superseded". A reader should never have to work out which of two statements still
  holds.
- **Ids are kept for life.** A decision is `ADR-0007`, an invariant `INV-012`, and each
  keeps its number however much its text changes, so that a citation always lands. A
  retired id is never reused. Another repository's is cited by name: `platform/ADR-0029`.
  The form is the name, a slash and the id, with nothing between: `platform ADR-0029`,
  with a space, is read as this design's own id, and refused if it defines none.
- **A decision states a constraint, never a value.** Where it depends on a number or a
  string, it says what the value must satisfy and names the file the value lives in.
  Tuning the value is then a code change, and the design does not go stale.
- **A decision records what was rejected.** The reason and the alternatives are the part
  nobody can reconstruct from the code. A decision without them is a description.
- **Not everything is a decision.** A decision is recorded when something is newly
  decided, reversed or renamed. A change within the decisions in force, even a product
  choice, is code and a pull request.
- **An invariant says what proves it.** A named test, the checker, a constraint in a
  schema, a CI step; or, honestly, `read at review`. Every one that only a person holds
  has a row under *What no machine proves yet* with a destination and a trigger. A gap
  with a destination is a plan. A gap nobody wrote down is a surprise.
- **Tests are named for the fault they catch.** The design says which paths a fault would
  travel and names the test that walks each, such as
  `TestAnEmptyCartIsRefused`. The name is in the frontmatter, and the checker refuses the push
  if the test does not exist.

## The frontmatter

```yaml
---
files:                 # the code this design accounts for
  - cmd/**             #   a trailing /** is everything under a directory
  - internal/**        #   ** as a path element is any number of directories
  - go.mod             #   otherwise a path, in which * does not cross a /
tests:                 # tests that must exist, by name
  - TestAnEmptyCartIsRefused
validate: make test    # the repository's own gate, run after the checks pass (optional)
commits: conventional  # a commit's subject is a Conventional Commit (optional)
branches: '[A-Z]+-[0-9]+/.+'  # how a change branch is named, if not feat/ or fix/ (optional)
protection: required   # the server's protection of main is read before every push (optional)
protected: ['release/*']  # branches beside the default one that are merged into and never pushed to (optional)
rules:                 # the check of a rule this document states (optional); see below
  - id: INV-002
    files: ['src/**']
    except: [src/billing/**]
    forbid: 'from "(\.\./)+billing/'
    from: 2027-01-01   #   before this day it reports; from it, it refuses
size: 800              # a size this repository sets its documents (optional; the method sets none)
review: required       # the review of each change: required (the default), advice or off
coldread: required     # the cold read of a changed design: required (the default), advice or off
replaces:              # documents the design took its rules from, to be retired (optional)
  - docs/ARCHITECTURE.md
---
```

`README.md`, `CLAUDE.md`, `AGENTS.md`, `LICENSE`, `.gitignore` and `.gitattributes` at the
root need no entry, and nothing under `design/` does. What git ignores is not looked at.
`branches:` is a regular expression, and a change branch's whole name must match it: the
one above accepts `SHOP-12/a-fourth-line` and refuses `feat/a-fourth-line`. `safe-push`
pushes a branch named so and no other. Work it finds on `main` or a stray branch it moves
to a name it can build that matches, and where it can build none it stops and says what
to type.

## Spines: a large repository, one area at a time

A design is read whole before a change. In a repository of a few thousand files that
works. In one of millions of lines it does not: the document is either too thin to build
from or too long to read, and an agent that reads the rules of every area to change one
has filled its context with rules that do not bind it.

Such a repository divides its code into **areas**, in the design's frontmatter, and gives
each a **spine**: a document with the design's sections and the rules of that area alone.

```yaml
# design/DESIGN.md
files:                          # what no area holds: the design's own
  - package.json
  - tools/**
spines:                         # the areas, defined here and nowhere else
  - name: checkout
    files: [src/checkout/**, src/payments/**]
  - name: catalogue
    files: [src/catalogue/**]
```

```
design/DESIGN.md              what binds every area, how the areas fit, and the list of them
design/spines/checkout.md     the rules of checkout: its invariants, decisions, files, tests
design/spines/catalogue.md    the rules of catalogue
```

- **The design says where the areas are; a spine says what holds inside one.** A spine's
  frontmatter has one key, `tests:`, and its tests must be in its own area's files.
- **A file is under one area at most.** One under none is the design's own and must be
  under its `files:`. An area with no spine, and a spine with no area, are refused.
- **You read the design and the spine of the area you are changing, and no other.**
  `go -C harness run ./cmd/check -for src/checkout/cart.ts` prints which documents those
  are. A change that crosses two areas reads both.
- **Each document numbers its own ids.** Inside `checkout.md`, `ADR-0003` is its own. From
  anywhere else it is `checkout/ADR-0003`. A spine cites the design as
  `<repository>/ADR-0004`. Each is looked up, and refused if it is not there.
- **A rule that binds more than one area belongs in the design**, and is cited from the
  spines, not copied into them.
- **A cold read is of one area:** `coldread -spine checkout` hands a session the design
  and that spine. Without `-spine` it is handed the design alone.

Adopt it area by area. Start with the design holding everything under `files:`; when an
area's rules are worth writing down, add it under `spines:`, and

```
go -C harness run ./cmd/reverse skeleton -spine checkout   # the spine, every section a question
go -C harness run ./cmd/reverse draft -spine checkout      # one session reads that area and drafts it
go -C harness run ./cmd/coldread -spine checkout -only comprehension
```

The drafting session is handed the design and a survey of that area's files, and reads
the area; it is not handed the other spines. `reverse draft` of the design itself, in a
large repository, proposes the areas and writes each one's skeleton.

A repository with no `spines:` is one document, and nothing above applies to it.

## Rules: stating one, trying it, adopting it

A design's first rules are read out of the code. The ones that matter most are often
the ones the code does not keep yet: a person states them, and the code is brought to
them. A rule is written where every rule is, as an invariant or a decision in the body,
in words, with its reason. What holds the code to it is a check under `rules:`, by the
rule's id, in the design or in the spine that states it:

| Check | A breach is |
|---|---|
| `forbid: <regular expression>` | a line that matches |
| `require: <regular expression>` | a file with no line that matches |
| `absent: [globs]` | a file under one of them |
| `run: <command>` | a line the command prints; the repository's own linter, say |

`files:` and `except:` say which files a pattern reads. A spine's check reads its own
area only. A command should print `path:line: what is wrong`; the line number is not
part of what a breach is known by, so a breach stays the same breach as the file
changes around it.

A pattern reads one line at a time. A rule about which part may depend on which is
often not one line: imports go through aliases or index files, or the dependency is two
steps away. A pattern written for such a rule passes and holds nothing. Give it a
`run:` check with the tool your language already has:

```yaml
rules:
  - id: INV-004   # the cart depends on nothing in billing but its API
    run: "npx depcruise src --config .dependency-cruiser.cjs --output-type err"
  - id: INV-007   # nothing in domain/ depends on a database driver
    run: "go list -deps ./domain/... | grep -E '^(database/sql|github.com/lib/pq)' || true"
  - id: INV-009   # layers import downwards only
    run: "lint-imports --no-cache | grep -E '^[^ ].* -> ' || true"
```

Each line the command prints is a breach, so end a `grep` with `|| true`: a command
that fails and prints nothing could not be run, and is refused.

**A list of known breaches only shrinks.** Never add a line to a file under
`design/rules/`: the checker refuses a change that lengthens a list, because that is a
new breach let through with the rule still reported as in force. Mend the code. The one
time a list grows is when the rule's own check is changed to find more: then delete the
list and record it afresh with `check -known`, in the same change. The checker compares
each list with the default branch, so CI must check out the history and not a depth of
1; where it cannot compare, it refuses.

**Try it first.** Before anyone is held to a rule, ask what it would have refused:

```
go -C harness run ./cmd/backtest -forbid 'from "(\.\./)+billing/' -files 'src/**' -except 'src/billing/**'
go -C harness run ./cmd/backtest -rule INV-002      # once it is in the design
```

It reads the last 200 changes (`-n` for more) and says which of them added a breach,
with the lines, how many files the check reads, and how many breaches there were before
and are now. A rule that would have refused a quarter of the changes is how the code is
written, not a rule the code keeps. A rule that reads no file, or found nothing ever,
may be checking nothing. Adjust the pattern, or `except:`, until what it catches is
what you mean.

**Adopt it with what is there known.** A large repository already breaks a new rule in
many places. Record them:

```
go -C harness run ./cmd/check -known INV-002
```

writes `design/rules/INV-002.known`, one breach to a line. From then on the checker
allows those and refuses every other. The list only shrinks: when a breach is mended
the checker refuses until it is taken off the list, with `check -known` again, and
`check -known` never adds one. A listed breach whose file is renamed, or whose line is
moved to another file, is the same breach: the checker says it moved, and `check -known`
follows it. So the rule holds for every new line from the first day,
and the old breaches are a list that is worked down and cannot grow back.

**Warn first, if you like.** `from: 2027-01-01` on a check makes it report until that
day and refuse from it.

**See what it finds.** Every run prints a line to a rule: new, known, in force or
warning. `check -report <file>` writes the same as Markdown for a pull request, and in
a GitHub workflow the report is the job's summary without being asked. `safe-push` puts
it in the pull request's body.

The same command scores the areas. With `spines:` defined, `backtest` says how many
past changes stayed inside one area, which areas keep changing together, and which
directories no area holds change most. An area is a part a change can stay inside; if
two areas move together more often than not, they are one area, or they share a rule
that belongs in the design.

## What the machine checks, and what it does not

`go -C harness run ./cmd/check` refuses, with a line saying what and where:

1. a source file under no glob in `files:`: nobody designed it;
2. a name in `tests:` that is in no test file the design accounts for;
3. a decision or invariant id defined twice, or cited and defined nowhere;
   *(where the design defines areas)* an area with no spine or a spine with no area, a
   file under two areas, a test a spine names that is not in its area, and a citation of
   another document's id that the document does not define;
4. a change that alters the design together with code: the text of the design or a
   spine, or any key of their frontmatter but `files:` and `tests:`, changed beside a
   file the design accounts for;
5. *(where a rule has a check)* a breach that is not on the rule's list, from the rule's
   day; an entry of the list that is mended and still listed; and a check that names an
   id its document does not define.

It says, and does not refuse: a breach before its rule's day, a document over `size:`
lines where the design sets itself one (the method sets none), an entry added to a list of known breaches in
this change, and a document under `replaces:` that is still on disk.

Then it runs `validate:`. The fix is to change the code; or, where it is the design that
is wrong, to propose a change to it on its own. The lists that account for the code,
`files:` and `tests:`, are kept true with the code.

It also says, without refusing, how many places a design still says `TODO(design)`.

That is all. It does not judge whether the design is good, whether a decision's reason
holds, or whether a test proves what its name says. Those are read by a person at review,
with a cold read's help. A small check that is always right is trusted; a large one that
is sometimes wrong is switched off.

## How a change lands

The design is what has been decided. People approve a change to it; the harness holds
the code to it. So a change is one of two kinds, and never both.

**A change to code** is nearly every change.

1. **Read the design** for the part you are about to change, and the spine of its area.
   `go -C harness run ./cmd/check -for <path>...` names them.
2. **Branch.** `feat/<what>` or `fix/<what>`, or as the frontmatter's `branches:` says.
   Never commit on `main`.
3. **Write the code**, keeping the rules. The checker runs at every commit. A new file
   goes under a glob in `files:`, and a new test a rule names goes in `tests:`; nothing
   else of the design changes, and nothing is written to describe the change.
4. **Push through the one door**, `harness/safe-push`. It refuses `main`, runs the
   checker, has the change reviewed against the design, pushes the branch and opens the
   pull request with the review in it. Never type `git push`.
5. **A person merges.** CI ran the checker again; `main` is protected behind it.

To know whether a change would pass before handing it over, `harness/safe-push --check`
runs every step that can refuse, on what a push would send, and pushes nothing.

**A change headed for another branch.** A repository that releases from more than one
long-lived branch lists the others under `protected:`. A fix for one is pushed with
`harness/safe-push --into release/1.2`: it is compared, reviewed and opened against
that branch, and held to the design that branch has. The hook refuses a push straight
to any of them. In CI, hand the checker the pull request's base as `HARNESS_BASE`; the
workflow `bootstrap` writes does.

**A change to the design** is a proposal: a rule or a decision added, changed, weakened
or removed, an area's boundary moved, a setting in the frontmatter changed. Once a
project is established these are rare, and they are what people are there to decide.

1. **Branch, and change the design and nothing else.** Say what will be true: a new rule
   gets an invariant, and what will hold it, a check under `rules:` or the name of the
   test that will prove it. Say why in the commit message.
2. **Push it with `harness/safe-push`.** The checker refuses it if it alters code as
   well. Each document it alters is read by a session with no memory, and one that
   cannot be explained is not pushed. The review lists, first in the pull request, each
   rule it weakens, and any code that does not yet meet a rule it adds. Neither
   refuses the push: both are for the person who approves the proposal. The design
   needs no line saying a rule is not built yet. A rule with a check under `rules:` is
   adopted with its known breaches (`check -known`).
3. **A person reads it, reasons about it and merges it.** Nothing in the harness
   approves a change to the design. Require that approval on your server: a required
   review on the default branch, and where the server has it, a rule naming who must
   approve a change under `design/`.
4. **Then the code**, as above, against the design as merged.

### The review of every change

The checker holds the code to what a pattern, a path or a command can prove. Every
other rule the design states is held by the review: `safe-push` hands one session the
design, the spine of each area the change touches, and the change, and it names each
rule the change breaks, by id, file and line. A breach refuses the push.

```
FAIL  checkout/INV-014: src/checkout/retry.ts:35: retries a charge on a conflict; the rule allows a retry only when the gateway was unreachable.
review: REFUSED. The change breaks a rule the design states.
```

There is one way on, and no flag that skips it: **change the code** so that it keeps
the rule. Nothing the author of a change writes lets a finding stand. Where the rule
itself is wrong, or says something other than what was meant, propose a change to it on
its own; a person decides, and the code follows.

The review also says, without refusing, what the change decides that the design does
not state (`the design does not say this`), which is the cue to propose it, and what it
could not tell (`unsure`).

A change to the design is reviewed too. Each rule it removes, narrows or gives an
exception to is put first in the pull request, for the person who approves it; that
refuses nothing.

`safe-push` reviews what it pushes. What stops a change that never came through it is a
step in your CI, and that step is yours to wire, because it depends on your server and
your runners. The harness gives two commands for it, and the workflow `bootstrap` writes
names them in a comment:

- `go -C harness run ./cmd/review -base <ref>` makes the review in CI. The runner needs
  the `claude` command-line tool, logged in or given a key. It exits non-zero on a breach.
- `go -C harness run ./cmd/review -recorded <commit>` runs no session. Give it the pull
  request's text on standard input, body and comments, and it exits non-zero unless
  that holds the record of a review of that commit that passed. `safe-push` puts the
  review, with its record, in the pull request it opens on GitHub. On any other server,
  push with `--no-pr`: the review is kept at `.git/harness-review.md`, and you put it in
  the pull request you open.

The review also says, first, when the
session was run by something other than the `claude` tool, and when the same code was
refused before it passed.

Prefer a check to the review wherever a rule can be given one (`rules:`): a check is
free, exact, and can be tried against the history with `backtest`. The checker says on
every run how the invariants are held, `28 invariant(s): 5 held by a check, 22 by a test
they name, 1 by the review of each change`. The frontmatter's `review:` is `required`
where it is not set; `advice` says a breach and refuses nothing, for the weeks a
repository spends learning how the review reads its code; `off` runs no session, and
then the checker refuses every invariant that has neither a check nor a test.

To see what the review would have said of a change already merged:
`go -C harness run ./cmd/review -commit <rev>`. To see what it would have said of the
last fifty: `go -C harness run ./cmd/review -last 50`. Read each one it would have
refused: it is a breach that was merged, a rule the design states wrongly, or a false
alarm, and knowing which is how you decide between `review: required` and
`review: advice`. It needs the `claude` command-line
tool, logged in; the model is in `harness/review/review.yaml`.

How often the review is wrong is kept in `harness/review/cases.md`: the review tried on
the cases under `harness/review/cases/`, each a change planted to break a rule or a
clean one beside it. Change the prompt or the model and the harness's tests fail until
you run `go -C harness run ./cmd/review -cases` and commit what it writes. When the
review misses a breach or cries one in your repository, add the change as a case.

The change ends with `design/DESIGN.md` saying what is now true.

## The cold read

Two questions, each put to its own fresh session with no tools, handed the prompt and
`design/DESIGN.md` and nothing else:

- **Comprehension.** Say what the repository is for, how it works, what must hold and
  which files realise which parts, writing only what the design supports.
- **Readiness.** Given this change, say what you would build and in which files, which
  decisions and invariants bind it, and what the design leaves you to guess.

Each ends its reply with `VERDICT: PASS` or `VERDICT: FAIL`. The script reads that line
and judges nothing itself.

**A design nobody can follow is not merged.** Where a change alters `design/DESIGN.md`
or a spine, `safe-push` puts the comprehension question to a session for each altered
document: the design alone, or the design and that spine. A FAIL refuses the push, and
it is a list of what the document does not say: mend the document and push again. A
change that alters no design document starts no session, and a text that passed is not
asked about again.

```
coldread: work: 1 changed design document(s), each read by a session with no memory

design/spines/billing.md: FAIL
  ... INV-014 says nothing is charged while the reconciler holds an account, and the
  reconciler is described nowhere in what I was given ...
```

What fails a design is listed in the prompt: a purpose or a part that cannot be said,
something the document leans on and never explains, something it sends the reader
elsewhere for, two parts that disagree, a part with no files, an answer that had to be
guessed. What it leaves to the code does not fail it, and nor does a rule that names no
test, which the checker answers for.

A model is sometimes wrong, so how often is measured. `harness/coldread/cases/` holds
small designs, clear ones and ones made unclear, and `go -C harness run ./cmd/coldread
-cases` writes how the cold read did on them to `harness/coldread/cases.md`. A pass
that follows a refusal of the same text says so in the pull request. The frontmatter's
`coldread:` is `required` unless it says `advice`, where a failure is said and nothing
is refused, or `off`. Try it on your own design before relying on it:
`go -C harness run ./cmd/coldread -only comprehension`, and with `-spine <area>`.

**Asked by hand** it is advice: both questions, of a draft during adoption or of a
change before it is built, `-change "what the change does"` for readiness.
Then a document that is not yet a design is refused before any session is started: a
skeleton nobody has drafted, one whose frontmatter accounts for no files, or one with no
section for what must always hold, for decisions or for files. A draft with
`TODO(design)` still in it is a design, and is read.

The prompts are `harness/coldread/comprehension.md` and `readiness.md`; the model is
in `harness/coldread/coldread.yaml`, and a session has no spending cap. It needs the `claude` command-line tool,
signed in.

## Reverse: a design for a repository that already has code

A repository that existed before the method has a design; it is only not written down.
`cmd/reverse` writes it down, in steps that are each less mechanical than the last:

| Step | What it does | What it decides |
|---|---|---|
| `reverse survey` | Lists what a machine can see: the files and the globs that account for them, languages, test files and names, the command the repository proves itself with, the documents that may record decisions, CI, whether the history follows a commit convention. | Nothing. |
| `reverse skeleton` | Writes `design/DESIGN.md` with frontmatter that accounts for every file as it stands, so the checker passes at once, and a body whose every section is a question. | Nothing: `validate:` and `commits:` are written as comments. |
| `reverse draft` | One session, able to read the repository and to write nothing, drafts the whole document and the project's own section of `CLAUDE.md`, or of `AGENTS.md` where `CLAUDE.md` only points at it. The command writes its reply to disk, and only over a skeleton. | Nothing: it proposes. |
| a person | Reads every line. Answers each `(inferred)` and each `TODO(design)`. Switches on `validate:`. | Everything. |

`reverse draft -rules <file>` hands the session rules you state, in your words: each is
written as an invariant whether or not the code keeps it yet, and marked where it does
not. The survey lists the directories that changed in the same changes, which is what
an area's boundary is drawn from. A session writes no `rules:` checks: those are yours
to add, once tried.

Where the repository already has architecture documents, standing rules or decision
records, the draft brings what they govern into the design, lists each such document
under `replaces:`, and ends with what it took from each and what it left, kept in
`design/replaces.md`. Adoption is finished when a person has checked that list, retired
each old document or cut it down to what the design does not hold, and emptied
`replaces:`; until then the checker names every one still there. The same holds for a
practice of writing a proposal document for each change to the architecture: a
proposal is now a pull request that changes the design, and the documents it used to
produce are retired with the rest.

`reverse prompt` prints what the drafting session is handed, to give to an agent of your
own instead.

The draft is told to write what the code proves. It can see what the code does; it usually
cannot see why, or what else was considered. So a reason no file states ends
`(inferred)`, a decision whose alternatives are recorded nowhere says
`Not recorded. TODO(design)`, and it never invents one. The checker counts the
`TODO(design)` marks on every run until none is left. Then ask a cold read for
comprehension: if a session with no memory can explain the repository from the document,
the design holds enough.

Adopting the method writes no record of itself into the repository: the pull request
that adopts it says what was adopted.

## Several repositories under one root

A system is usually several repositories: each service in its own, checked out side by
side in a project folder.

```
project/               the root: its own repository
  design/DESIGN.md     what binds every repository, and the map of them
  harness/             the one harness
  contracts/           its own repository: say, the definitions the services talk through
  billing/             its own repository: a service
    design/DESIGN.md   billing's design: only what is billing's own
    CLAUDE.md          "read the root's first"; the harness is ../harness
  ledger/              its own repository: another service
```

- **The root holds what binds all of them**, and nothing else: the decisions that apply
  everywhere, the harness, and the map. Its frontmatter lists the nested repositories:

  ```yaml
  repos:
    - path: contracts
      kind: definitions
      remote: git@github.com:acme/contracts.git
    - path: billing
      kind: service
      remote: git@github.com:acme/billing.git
  ```

  `kind:` is the root's own word for a repository; the harness gives it no meaning.
  The root's `.gitignore` ignores each of them. It pins no commit of any: the map says
  which exist and where they come from. `go -C harness run ./cmd/sync` clones what is
  missing, so a fresh machine is `git clone` of the root and one command. Where a map is
  given, the checker refuses a repository on disk under the root that it does not list.
- **A nested repository has a design and no harness.** Every command is run from its own
  directory with the root's harness: `go -C ../harness run ./cmd/check`,
  `../harness/safe-push`, `../harness/hooks/install`. It is its own git repository:
  branch, commit and push from its own root.
- **A decision lives in the repository whose scope it governs.** What applies everywhere
  is the root's. A nested design cites it by the root's name, `project/ADR-0004`, and
  does not repeat it; the checker follows the citation and refuses one the root does not
  define. The root never cites down.
- **How the repositories talk to each other is a rule of the root's design**, like any
  other. The harness has no notion of an interface, of gRPC or of a contracts
  repository: it enforces what the design states. A project that has chosen gRPC
  writes, in the root's design:

  ```
  - **INV-003** — All communication between repositories goes through gRPC, as defined
    by the definitions in `contracts/`. No exceptions: no repository imports another's
    code, reads another's database, or calls an endpoint `contracts/` does not define.
    *(a check; the review)*
  ```

  and gives it a check where one can be written, in each repository's frontmatter or
  the root's:

  ```yaml
  rules:
    - id: INV-003                      # no service imports another's code
      files: ['billing/**']
      forbid: 'from "(\.\./)+(ledger|orders)/'
    - id: INV-003                      # a command of the project's own: every call is to a defined RPC
      run: ./tools/check-rpc-calls contracts/
  ```

  What no pattern or command can decide, the review holds: it reads every change
  against the rule and refuses one that breaks it. A project that chose FastAPI, or a
  message bus, writes a different sentence and different checks. Nothing in the harness
  changes.
- **What the root's frontmatter asks of every repository is written into each.** A nested
  repository's `commits:` is its own line, taken from the root's when it
  adopted the method. Nothing is inherited at check time, so a design always says what
  binds its repository.

`bootstrap` does this by itself: run on a repository that sits under a root, it copies no
harness and sets all of the above up, then prints the entry to add to the root's map.

## Commands

```
go -C harness run ./cmd/check                    # the checks, then the repository's own gate
go -C harness run ./cmd/check -validate=false    # the checks only
go -C harness run ./cmd/check -known INV-002     # adopt a rule: record the breaches in the tree as known
go -C harness run ./cmd/check -report out.md     # the run as a report for a pull request
go -C harness run ./cmd/backtest                 # the areas and every rule, against the last 200 changes
go -C harness run ./cmd/backtest -forbid '...' -files 'src/**'   # a rule not yet written down
go -C harness run ./cmd/coldread -change "..."   # two fresh sessions read the design
go -C harness run ./cmd/coldread -changed origin/main   # what the push asks: each changed design document, read cold
go -C harness run ./cmd/coldread -cases          # try the cold read on the kept cases
go -C harness run ./cmd/coldread -only comprehension
go -C harness run ./cmd/reverse survey          # what a machine can see
go -C harness run ./cmd/reverse draft           # draft the design from the code
go -C harness run ./cmd/subject "fix: ..."       # is this subject a Conventional Commit
go -C harness run ./cmd/branch feat/a-thing      # is this name a change branch's here
harness/safe-push                                # check, push, open the pull request
harness/safe-push --check                        # would this pass? every step that can refuse, and nothing pushed
harness/safe-push --into release/1.2             # the change is headed for a branch the design protects
harness/safe-push --no-pr                        # push only
harness/safe-push --tag v1.2.0                   # tag main's tip, as merged
harness/hooks/install                            # once per clone
go -C harness run ./cmd/sync                     # at a root: make the disk match repos:
```

In a repository nested under a root, the same commands with the root's harness:
`go -C ../harness run ./cmd/check`, `../harness/safe-push`.

The harness is Go, so that each command needs nothing but the Go toolchain; the project
may be in any language. It is a module of its own in `harness/` and is part of the
repository: read it, and change it through the same door as everything else.

## What a person still does

Protect `main`: require a pull request and the `harness` status check, refuse force
pushes, and squash on merge if `commits: conventional` is on. On GitHub,
`go -C harness run ./cmd/protection -set` adds the first three to whatever the branch
already has, when you run it and never otherwise; and with `protection: required` in the
design's frontmatter, `safe-push` reads them before every push and refuses while one is
missing. Switch on "Automatically delete head branches" too, so that a pull request
stacked on another is retargeted to `main` when the one below it merges. Read the design
at review. Merge. No script here does those two, and none should.
