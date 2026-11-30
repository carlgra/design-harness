---
# The spine of the area `coldread`: its rules alone. Which files the area holds is
# said once, in design/DESIGN.md under spines:. These tests must exist in the
# area's own test files.
tests:
  - TestASessionIsHandedItsPromptTheDesignAndNothingElse
  - TestAVerdictIsReadFromTheLastLineAndNothingElseCounts
  - TestADocumentThatIsNotADesignIsRefusedBeforeAnySessionIsStarted
  - TestADocumentThatIsNotADesignIsKnownWithoutAskingASession
---

# coldread

The cold read: two questions put to sessions with no memory, as advice. This is the spine of one area of the harness. What binds every area is in
`design/DESIGN.md`, which is read first; its rules are cited here as `design-harness/<id>`.

## How it works

- `cmd/coldread` puts two questions, comprehension and readiness, each to its own
  session. The comprehension session also lists what the document holds that needs no
  governing, which is advice and no part of its verdict. A session is the `claude` command-line tool in print mode, started with no
  tools and no persisted session, in the system's temporary directory so that it reads
  no project file. It is handed a prompt from `harness/coldread/`, the design, and for
  readiness the change: whatever text it was given with `-change`, or the contents of
  the file named with `-change-file`, usually the change's note. The command reads
  `VERDICT: PASS` or `VERDICT: FAIL` from the last line of each reply, prints the
  replies and can write them as markdown for a pull request. It exits non-zero when a
  session fails, so that a person's own script can tell; nothing in the harness reads
  that. Before it starts a session, or asks for the change, it looks at the document
  and refuses one that is not a design: `design/DESIGN.md` still a skeleton; frontmatter
  with no `files:` and no `spines:`, which accounts for no code; a document with no
  heading that opens with one of `What must always hold`, `Decisions` and `Files`,
  matched as a note's sections are, case and a leading "The" aside, and not inside a
  code fence; or, with `-spine`, that area's spine still a skeleton. It says which it
  found and what to do first, starts nothing, and exits 2, as it does for anything it
  cannot run: the outcome is "no design to test", and it is not a FAIL. A design with
  `TODO(design)` marks still in it is a design and is put to the sessions, since a cold
  read is how a draft is tried; and a design the checker refuses is too, since a person
  may want advice mid-change.

## What must always hold

- **INV-005** — A cold-read session is handed its prompt, the design and, for readiness, the
  change, and nothing else; it is started with no tools. *(`test:
  TestASessionIsHandedItsPromptTheDesignAndNothingElse`, `test:
  TestASessionIsStartedWithExactlyTheToolsItIsGiven`; what the `claude` tool itself
  adds to a session is read at review)*
- **INV-006** — The `coldread` command judges nothing: a verdict is the last line of a
  reply in the exact form, anything else is a failure, and no verdict is read by any
  other command. It starts no session on a document that is not a design, which it
  tells from the document's shape alone. *(`test:
  TestAVerdictIsReadFromTheLastLineAndNothingElseCounts`, `test:
  TestADocumentThatIsNotADesignIsRefusedBeforeAnySessionIsStarted`, `test:
  TestADocumentThatIsNotADesignIsKnownWithoutAskingASession`)*

## What no machine proves yet

Each rule below is held by a person reading, with what would prove it and what makes
that due. None is accepted as final.

| Gap | Today | Destination | Trigger |
|---|---|---|---|
| INV-005 | the command hands a session only the prompt, the design and for readiness the change, and runs it away from the project; the `claude` tool may still load a person's own global instructions and memory into it | a start-up mode of the tool that loads nothing and still uses the stored login, named in `internal/session`, with the test extended to pin it | the tool offering one |

## Decisions

### ADR-0003 — A cold read advises; it never gates

Two sessions with no memory and no tools are handed the design and one question each.
Their verdicts are printed and written for the pull request, for the person who merges.
Nothing reads a verdict to allow or refuse anything. The command is run by hand when a
change to a design is material. The model, the most a session may spend in dollars and
the form of the verdict line are values in `harness/coldread/coldread.yaml`; the questions are the two prompt files
beside it.

A document that is not yet a design is not put to a session at all. The command
refuses it first, from the document alone, and says what to do: a session handed a
skeleton or a README says so only in its verdict, as a FAIL that reads like any other,
after it has been paid for.

No tools and no memory because the question is whether the document is enough, and a
session that can read the code answers a different question. Two questions because
they fail differently: a document can describe a repository well and still leave a
particular change to guesswork.

#### Alternatives rejected

- **A required status check.** The project this method was drawn from ran it as a gate
  first. A model's verdict is not repeatable: the same design passed and failed on
  consecutive runs, each run cost money, and a gate that can be re-rolled until it
  passes proves nothing while a person waits on it.
- **A session with the repository to read.** It passes designs that say too little,
  because it fills the gaps from the code.
- **Hand a nested repository's cold read the root's design too.** It would pass a
  design that leans on the root without saying what it relies on. A session is handed
  the one design, whichever repository it is (roots/ADR-0009).
- **One question.** Comprehension alone passes a design that explains the present and
  is silent on what a change must respect.
- **Stop a cold read whenever the checker fails.** A person may want advice on a design
  mid-change, while a file is still unaccounted for. A skeleton, or a document with no
  decisions section, has no such use.
- **Refuse a design that still has marks in it.** A draft has them, and a cold read of
  a draft is the step the method asks for next.

## Files

| File | Purpose |
|---|---|
| `harness/cmd/coldread/` | The two questions (ADR-0003): refuses a document that is not a design, composes what a session is handed, reads the verdict line, prints and writes the replies. With `-spine`, what is handed is the design and then one area's spine. |
| `harness/coldread/` | `comprehension.md` and `readiness.md`, the two prompts; `coldread.yaml`, the model and the verdict prefix. |
