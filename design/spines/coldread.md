---
# The spine of the area `coldread`: its rules alone. Which files the area holds is
# said once, in design/DESIGN.md under spines:. These tests must exist in the
# area's own test files.
tests:
  - TestASessionIsHandedItsPromptTheDesignAndNothingElse
  - TestAVerdictIsReadFromTheLastLineAndNothingElseCounts
  - TestADocumentThatIsNotADesignIsRefusedBeforeAnySessionIsStarted
  - TestADocumentThatIsNotADesignIsKnownWithoutAskingASession
  - TestOnlyTheChangedDocumentsAreReadAndAPassIsKept
  - TestTheColdReadsCasesWereTriedWithThisPrompt
  - TestTheCasesAreTalliedFromTheAnswers
---

# coldread

The cold read: questions put to sessions with no memory. At a push, the one that asks
whether a changed design can be understood refuses a design that cannot. This is the
spine of one area of the harness. What binds every area is in `design/DESIGN.md`, which
is read first; its rules are cited here as `design-harness/<id>`.

## How it works

- **A session.** The `claude` command-line tool in print mode, started with no tools and
  no persisted session, in the system's temporary directory so that it reads no project
  file. It is handed a prompt from `harness/coldread/` and the design, or the design and
  then one area's spine. The command reads `VERDICT: PASS` or `VERDICT: FAIL` from the
  last line of its reply.
- **Two questions.** Comprehension: explain the repository from the document alone. The
  prompt lists what fails it (a purpose or a part that cannot be said, something the
  document leans on and never explains, something it sends the reader elsewhere for, two
  parts that disagree, a part with no files, an answer that had to be guessed) and what
  does not (what is left to the code; a rule that names no test, which the checker and
  the review answer for). Readiness: could a given change be built from the document
  alone; it is handed the change as `-change` text or a `-change-file`.
- **At a push** (ADR-0003). `safe-push` runs `coldread -changed <base>` after the
  checker and before the review. It finds each design document the change alters, the
  design or a spine the design names, and puts the comprehension question to one
  session for each: the design alone, or the design and that spine. It answers 0 where
  every one passed or none changed, 1 where one failed, and 2 where a session could not
  be run, and `safe-push` pushes only on 0. The frontmatter key `coldread:` is
  `required` unless it says `advice`, where a failure is said and nothing is refused,
  or `off`, where no session is started; anything else is read as `required`. A
  skeleton nobody has drafted is not read, since adopting the method pushes one. What
  the sessions said is written for the pull request after the review, and kept at
  `<git dir>/harness-coldread.md` for the author.
- **What is remembered.** Each answer is kept in `<git common dir>/harness-coldreads.jsonl`
  by a hash of the model and everything the session was handed. A text that passed is
  not asked about again. A text that passes after it was refused says how often it was
  refused, first, in the pull request.
- **Asked by a person.** With no `-changed`, the command asks both questions, or one
  with `-only`, of the design or with `-spine` of one area, prints the replies and can
  write them with `-out`. This is how a draft is tried during adoption and how a change
  is tried before it is built. Here it refuses a document that is not a design before
  any session is started, and exits 2: a skeleton, frontmatter with no `files:` and no
  `spines:`, or no heading that opens with one of `What must always hold`, `Decisions`
  and `Files`.
- **The cases** (INV-038). `harness/coldread/cases/` holds small designs, each with
  `expect` saying `PASS` or `FAIL`: clear ones, and the same design with one thing a
  reader needs taken out, contradicted or sent elsewhere. `coldread -cases [-runs N]`
  asks the comprehension question of each several times and writes how it did to
  `harness/coldread/cases.md` with a fingerprint of the prompt, the settings and the
  cases. `-wrong DIR` keeps the reply of each wrong answer.

## What must always hold

- **INV-005** — A cold-read session is handed its prompt, the design and, for readiness, the
  change, and nothing else; it is started with no tools. *(`test:
  TestASessionIsHandedItsPromptTheDesignAndNothingElse`, `test:
  TestASessionIsStartedWithExactlyTheToolsItIsGiven`; what the `claude` tool itself
  adds to a session is read at review)*
- **INV-006** — The `coldread` command judges nothing: a verdict is the last line of a
  reply in the exact form, and anything else is a failure. One command reads a verdict
  to refuse anything, `safe-push`, and only the verdicts of `coldread -changed`, on the
  documents the change alters. Asked by a person, the command starts no session on a
  document that is not a design, which it tells from the document's shape alone.
  *(`test: TestAVerdictIsReadFromTheLastLineAndNothingElseCounts`, `test:
  TestADocumentThatIsNotADesignIsRefusedBeforeAnySessionIsStarted`, `test:
  TestADocumentThatIsNotADesignIsKnownWithoutAskingASession`, `test:
  TestOnlyTheChangedDocumentsAreReadAndAPassIsKept`, `test:
  TestAnUnclearDesignIsNotPushed`)*
- **INV-038** — The comprehension prompt and the cold read's model are not changed
  without the cold read being tried again on the kept cases, which hold both clear
  designs and unclear ones. *(`test: TestTheColdReadsCasesWereTriedWithThisPrompt`,
  `test: TestTheCasesAreTalliedFromTheAnswers`)*

## What no machine proves yet

Each rule below is held by a person reading, with what would prove it and what makes
that due. None is accepted as final.

| Gap | Today | Destination | Trigger |
|---|---|---|---|
| INV-005 | the command hands a session only the prompt, the design and for readiness the change, and runs it away from the project; the `claude` tool may still load a person's own global instructions and memory into it | a start-up mode of the tool that loads nothing and still uses the stored login, named in `internal/session`, with the test extended to pin it | the tool offering one |
| ADR-0003: how often the cold read is wrong | Measured on the kept cases, whose results are in `harness/coldread/cases.md`, and on this repository's own design and seven spines, each asked three times. The cases are small designs of one made-up service. Not measured: a design of thousands of lines, or one unclear in a way no case has | Cases drawn from real designs that were found unclear after they merged | The first design merged that a person then could not follow, or the first clear one refused |
| ADR-0003: asking again | An answer is kept on the machine that asked; a fresh clone has none, so a refusal there is not counted | The answers kept where every clone sees them | A design merged after being refused elsewhere |
| ADR-0003: readiness | Whether a change could be built from the design is asked only when a person asks; nothing runs it | A decision on whether it belongs at the push, with its own cases | A change built wrongly from a design that passed comprehension |

## Decisions

### ADR-0003 — A changed design is read cold at the push, and one that cannot be explained is not pushed

A design is what every later change is built from, by people and by agents with no
memory of why it says what it says. One that cannot be followed is misread, and the
code built from the misreading passes every check, because the checks hold the code to
the design as written. The owner, on 2026-12-01: "I dont want unclear designs merged".

So where a change alters the design or a spine, `safe-push` has each altered document
read by a session with no memory and no tools, which is asked to explain the repository
from it alone. A document it cannot explain refuses the push, with what it found
missing. A change that alters no design document starts no session.

Until this decision the cold read was advice, asked for by hand, and nothing ran it: an
instruction an agent could skip, whose answer could be ignored. It was advice because
the project this method was drawn from had run it as a gate and found the same design
pass and fail on consecutive runs. That is answered here, not waved away:

- What fails is listed in the prompt, and what does not. The earlier prompt failed a
  design for anything a reader "would need", which no two sessions read alike. On the
  kept cases that prompt failed a clear design two times in twelve. How the one in
  force does is in `harness/coldread/cases.md`, and it passed this repository's design
  and seven spines twenty-four times in twenty-four.
- The prompt and the model are not changed without the cases being tried again
  (INV-038).
- Only the documents a change alters are read, so a change to code is never held up by
  it, and a text that passed is not asked about again.
- A pass that follows a refusal of the same text says so, first, in the pull request.
- A repository may say `coldread: advice` while it learns how the cold read behaves on
  its design, or `coldread: off`. Both are in the design, on the record.

No tools and no memory because the question is whether the document is enough, and a
session that can read the code answers a different question. Only comprehension gates:
readiness asks about one change, needs that change described, and has no cases yet; it
stays a question a person or an agent asks before building.

#### Alternatives rejected

- **Leave it as advice, asked for by hand.** Nothing ran it. A rule that depends on
  whoever is working choosing to check it is not held.
- **Run it at every push and refuse nothing.** It would be seen, and an unclear design
  would still merge whenever nobody read the pull request closely.
- **Read every spine whenever the design changes.** A change to the design can make a
  spine harder to follow, but the cost grows with the number of areas, and what the
  change wrote is what is judged.
- **Fail a design for a rule that names no test.** The checker decides that from the
  document, without a model, and refuses a rule nothing holds.
- **A session with the repository to read.** It passes designs that say too little,
  because it fills the gaps from the code.
- **Hand a nested repository's cold read the root's design too.** It would pass a
  design that leans on the root without saying what it relies on. A session is handed
  the one design, whichever repository it is (roots/ADR-0009).
- **Stop a hand-asked cold read whenever the checker fails.** A person may want advice
  on a design mid-change, while a file is still unaccounted for.
- **Refuse a design that still has marks in it.** A draft has them, and a cold read of
  a draft is the step the method asks for next.

## Files

| File | Purpose |
|---|---|
| `harness/cmd/coldread/` | The questions (ADR-0003): composes what a session is handed and reads the verdict line; `changed.go` reads the documents a change alters, for the push; `cases.go` tries the kept cases (INV-038). |
| `harness/coldread/` | `comprehension.md` and `readiness.md`, the two prompts; `coldread.yaml`, the model and the verdict prefix; `cases/` and `cases.md`, the kept designs and how the cold read last did on them. |
