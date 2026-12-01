---
# The spine of the area `roots`: its rules alone. Which files the area holds is
# said once, in design/DESIGN.md under spines:. These tests must exist in the
# area's own test files.
tests:
  - TestTheMapIsBroughtInLineWithoutMerging
  - TestTheProtoScanFindsRPCsAndRequestFields
  - TestTheServersBlockIsReadFromItsFence
  - TestARepositorysRoleIsReadFromTheRootsMap
  - TestANewDefinitionIsListedWithItsServer
  - TestAListedDefinitionIsRefusedUntilItsServerNamesATest
  - TestAPlannedEntryBindsNoServerUntilItsDefinitionMerges
  - TestTheContractsRulesSayWhenTheyAreOff
  - TestATestServesNamesExistsWhateverTheMapSays
---

# roots

Several repositories under one root: the map, citations of the root, and the contracts rules. This is the spine of one area of the harness. What binds every area is in
`design/DESIGN.md`, which is read first; its rules are cited here as `design-harness/<id>`.

## How it works

**Root, nested repository, contracts repository.** A root is a repository whose design
lists the repositories checked out beneath it (ADR-0009). A nested repository has a design
of its own and runs the root's harness by relative path (INV-016). Every command finds its
repository from the directory it was typed in, and the root as the nearest directory above
that holds both a design and a harness. A repository's name is the last part of its
`origin` remote without `.git`, or its directory's name when it has no remote; a citation
of the root is qualified by that name, `project/ADR-0004`, and one qualified by any other
name is not looked up. The contracts repository is the first entry of the map whose kind
is `contracts` and that is not planned.

**The map** is `repos:` in the root's frontmatter. An entry has a `path:` relative to the
root; a `kind:` in the root's own words, of which the harness gives meaning to one,
`contracts`; a `remote:` it is cloned from, left out for one that is local only; and
`status: planned` for one that is decided and does not exist yet. A missing or empty
`repos:` is no map, and nothing is held to it.

```yaml
repos:
  - path: contracts
    kind: contracts
    remote: git@github.com:acme/contracts.git
  - path: billing
    kind: service
    remote: git@github.com:acme/billing.git
  - path: ledger
    kind: service
    status: planned
```

`cmd/sync` makes the disk match the map: it clones a listed repository that is missing,
fetches one that is there, skips one marked planned, and never merges. The checker holds
the other direction (INV-014): a repository on disk is any directory under the root with a
`.git` of its own that is not a linked worktree, a vendored checkout included. It follows
a citation of the root into the root's design (INV-015). `cmd/reverse`, at a root, writes
the map from the repositories it finds, with a kind guessed from each name for a person to
correct.

**The contracts rules** (ADR-0010) are switched on by one thing: a map entry of kind
`contracts`. Where no entry has the kind and the signs of a contracts repository are
there, a `serves:` key, a register of servers or a hand-written `.proto` file, the checker
says in one line that the rules are off, and refuses nothing for it.

A definition is an RPC, or a field of a top-level message whose name ends `Request`, in a
`.proto` file a person wrote: one not under `gen/` at the top of the repository, nor under
a directory named `vendor` or `node_modules`. Its name is package, service or message, and
RPC or field, joined by dots: `billing.v1.BillingService.CreateInvoice`,
`billing.v1.CreateInvoiceRequest.currency`. A definition is new when the working tree has
it and the merged state, the remote's default branch as last fetched, does not. The fields
of a request message that is itself new are not listed one by one.

The contracts repository keeps one file, `design/servers.yaml`: a YAML list of the
definitions it has added, each with the repository that serves it and the ones that
call it, by their paths on the map. A change that adds a definition adds its entry in
the same change; the file is no part of the design a person approves
(design-harness/INV-039), since it says who serves what and decides nothing.

```yaml
- name: billing.v1.CreateInvoiceRequest.currency
  server: billing
  callers: [ledger]
```

A serving repository answers under `serves:` in its own frontmatter, each item a
definition's `name:` and the `test:` that covers it:

```yaml
serves:
  - name: billing.v1.CreateInvoiceRequest.currency
    test: TestAnInvoiceIsIssuedInItsCurrency
```

In the contracts repository the checker refuses (INV-017):

- a `design/servers.yaml` that cannot be read as such a list;
- an entry with no name, no server or no caller, or whose server or caller is not on the
  map;
- a new definition the file does not list;
- a remote with no default branch fetched, since a branch read against itself would pass
  everything.

In every other repository under the root it refuses (INV-018):

- an entry naming this repository as server, whose definition has merged, with no item
  under `serves:` that names a test;
- a contracts repository that is not checked out;
- a test `serves:` names that does not exist, which is held in every repository, under a
  root or not.

A malformed file is refused wherever it is read and never taken for an empty one. Whether
an entry's server and callers are on the map is checked in the contracts repository only,
so one repository never goes red for the wording of another's entry. A contracts
repository that listed its servers in notes, as every one did until 2026-12-01, is told
so, and `check -servers` writes the file from them; the notes are then removed.

## What must always hold

- **INV-014** — A root's map is true of what is on disk: where a design lists the
  repositories nested under it, every repository found under it is one it lists. One
  listed and absent is not refused; `sync` clones it. *(`test:
  TestARepositoryOnDiskIsOnTheMap`, `test: TestTheMapIsBroughtInLineWithoutMerging`)*
- **INV-015** — In a repository nested under a root, a citation qualified by the root's
  name is defined in the root's design. *(`test:
  TestACitationOfTheRootLandsInTheRootsDesign`)*
- **INV-016** — A repository adopted under a root has no harness of its own and points
  at the root's by relative path, unless it was adopted with `--standalone`; either
  way the rule it takes from the root's frontmatter, the commit convention, is written into its own, and no rule is read from the root's frontmatter when
  it is checked. What is read from the root then is its map, to find which repository
  is which, and its design, to follow a citation. *(`test:
  TestARepositoryUnderARootUsesTheRootsHarnessAndRules`, `test:
  TestANestedRepositoryTakesItsRulesFromTheRoot`, `test:
  TestARootsSkeletonCarriesTheMap`)*
- **INV-017** — In a contracts repository, every RPC and every field added to an
  existing request message is listed in `design/servers.yaml` with the repository that
  serves it and at least one that calls it, each on the root's map. *(`test:
  TestANewDefinitionIsListedWithItsServer`, `test:
  TestTheRegisterOfServersIsOneFile`, `test:
  TestTheProtoScanFindsRPCsAndRequestFields`)*
- **INV-018** — A repository the contracts repository names as serving a definition
  names, under `serves:`, a test that exists for it. A name binds from the moment a
  merged definition declares it, and not before. A contracts repository that cannot be
  read is a refusal. A test `serves:` names exists in every repository, whether or not
  a contracts repository is found; and where the map gives no repository the kind
  while the signs of one are there, the checker says the rules are off.
  *(`test: TestAListedDefinitionIsRefusedUntilItsServerNamesATest`,
  `test: TestAPlannedEntryBindsNoServerUntilItsDefinitionMerges`, `test:
  TestARepositorysRoleIsReadFromTheRootsMap`, `test:
  TestATestServesNamesExistsWhateverTheMapSays`, `test:
  TestTheContractsRulesSayWhenTheyAreOff`)*

## What no machine proves yet

Each rule below is held by a person reading, with what would prove it and what makes
that due. None is accepted as final.

| Gap | Today | Destination | Trigger |
|---|---|---|---|
| INV-017 | definitions are read from protobuf only; a contracts repository in another format, OpenAPI or JSON Schema, has its register held to its form and nothing scanned | a scan per format, behind the same two rules | the first project whose contracts are not protobuf |
| INV-017 | a contracts repository whose default branch is neither `main` nor `master`, checked out without `origin/HEAD`, as a CI checkout is, is refused until a step sets it | the workflow template sets it after checkout | the first such repository |
| INV-018 | the test a server names is proved to exist, not to exercise the definition | none a machine can give: it is read at review | not due |
| INV-016 | a nested repository's CI needs a secret that can read a private root, set by hand | none: it is a setting on the server | not due |

## Decisions

### ADR-0009 — Several repositories share one harness at a root, and take their rules from it

A root is a repository whose design lists the repositories nested under it. A nested
repository has its own design, its own history and its own remote, and no harness: it
runs the root's by relative path. What the root decided binds every repository under it
and is cited there by the root's name and the id; a nested design records only what is
its own. A rule the root's frontmatter sets for all of them, the commit convention, is written into a nested repository's own frontmatter when it adopts the
method, and from then on is read from there. The root pins no commit of any nested
repository: its map says which exist and where they come from, and `sync` clones them.

One harness because a rule that binds several repositories must be one piece of code,
reviewed once. Written into each frontmatter, and not looked up, because a design must say
what binds its repository to a reader who has only that design, and because what a
repository is held to should not change when the root's frontmatter is edited for another
repository's sake: a rule reaches a nested repository through a change to its own
design.

#### Alternatives rejected

- **A copy of the harness in every repository.** Each is updated when someone
  remembers, and the services drift onto different versions of the same check. A
  repository that needs to stand alone can still have one, with `--standalone`.
- **Inherit the root's frontmatter at check time.** What binds a repository would then not be
  in its design, and would change when it is checked out without its root.
- **Git submodules.** The root would record every nested commit, turning each change to
  a service into a second change to the root, and a fresh clone or worktree arrives
  without them.
- **One repository for everything.** A real choice for some projects, and then none of
  this applies: one design, one harness. It is not forced on a project whose services
  already have their own histories, owners and release cadences.
- **Have bootstrap edit the root's design and `.gitignore`** to add the new repository.
  They are the root's, changed through the root's own pull request; bootstrap prints
  what to add.
- **Read a name and an id with a space between, `billing push/ADR-0007`, as a citation of
  that repository.** Two forms for one thing, and a sentence that ends in a repository's
  name before an id of this design's own would be read as another's. The slash is the
  one form, and the refusal of an id that lands nowhere says so.

### ADR-0010 — A definition names the repository that serves it, and the server names its test

Where a root keeps a contracts repository, a new RPC or request field is not finished
when its definition merges. The change that adds it lists, in the contracts
repository's `design/servers.yaml`, the repository that serves it and the ones that
call it, and from the moment the definition is merged the serving
repository's checker refuses until its design names a test for it. The two halves are
checked where each is owned: the listing in the contracts repository, the test in the
server.

The fault this exists for is a definition that merges, is generated into every
client, is called, and is served by nobody, or is accepted by a server that ignores
the new field. Each repository's own checks pass throughout; only the pair of them is
wrong. A request field is held to this and a response field is not, because a server
that ignores a request field changes what a caller asked for, while a response field
nobody fills is visible to the first caller that reads it.

The list was a block in a note of each change until 2026-12-01. Notes are withdrawn
(check/ADR-0008), and a list spread over a file per change could not be read without
searching all of them. It is one file, current state, edited with the definition.

What is merged binds, and nothing else: an entry with no definition is a
design, and a branch of the contracts repository is a proposal. So a server is never
held to something that may not land, and a definition and its server can be built in
either order.

The rules bind where the root's map names a contracts repository, and the map can fail
to: the kind is a word a person types. A project with definitions, a register of servers and
`serves:` in its designs, whose map calls that repository something else, has every
rule off and a checker that passes. So the checker says when the rules are off and the
signs of a contracts repository are there. It says it in a line and refuses nothing,
because the signs are evidence and not proof: a repository may hold `.proto` files for
another reason, and a check that is sometimes wrong is switched off (design-harness/ADR-0002). One
part needs no map at all and is held everywhere: a test `serves:` names exists.

#### Alternatives rejected

- **A registry of who serves what, kept at the root.** A third place to keep in step
  with the definition and the server, changed in a third pull request.
- **An annotation in the definition itself**, an option naming the server. It ties the
  check to one format and puts a deployment fact into an interface.
- **Keep the list in a note of each change.** It was so until now: a file per change,
  and no one place that says who serves a definition.
- **Bind the server from the entry alone**, before the definition merges. A server would
  be refused for a field that does not exist yet and might never.
- **Refuse when the signs are there and the map gives no repository the kind.** A
  root that keeps `.proto` files for something other than its services' interfaces
  could not pass without mislabelling a repository.
- **Find the contracts repository by its name or its files when no entry has the
  kind.** The map would then say one thing and the checker do another; the kind is the
  one switch, and the line says to set it.
- **Skip the check when the contracts repository is not on disk.** In CI that is every
  run of a workflow someone forgot to extend, and a check that is silently skipped is
  believed.
- **Require a test that calls the definition by name.** Nothing can tell that from a
  test that merely mentions it; the name of the test is proved, and what it walks is
  read at review.

## Files

| File | Purpose |
|---|---|
| `harness/cmd/sync/` | Makes the disk match a root's map (ADR-0009). |
