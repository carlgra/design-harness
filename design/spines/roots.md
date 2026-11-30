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

**Several repositories.** A system is usually several repositories: each service in
its own, checked out side by side inside a project folder, with a contracts repository
beside them holding the definitions they talk through. The project folder is itself a
repository, the root. Its design holds what binds all of them, and its frontmatter lists them
under `repos:`, the map. An entry is a `path:` relative to the root; a `kind:` in the
root's own words (service, platform), of which the harness gives meaning to one,
`contracts`, the repository that holds the definitions the others talk through; a `remote:` it is cloned from, left out for one that is local only; and
`status: planned` for one that is decided and does not exist yet:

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
 A repository nested under a root
has a design of its own and no harness of its own. It runs the root's by relative
path, `../harness` one level down, and what the root decided binds it and is cited by
the root's name, `project/ADR-0004`. Every command finds its repository from the
directory it was typed in and the harness from the nearest directory above that holds
one, so the same commands work at the root and beneath it. The root is found the same
way: the nearest directory above a repository that holds both a design and a harness.
A repository's name, the root's included, is the last part of its `origin` remote
without `.git`, or its directory's name when it has no remote; that is the name a
citation of the root is qualified by. A nested repository is worked on in place, under
its root: checked out with no root above it, it has no harness to run, which is why
its CI checks the root out around it. A citation qualified by any name other than the
root's found on disk is not looked up.

- `cmd/sync` makes the disk match the map: it clones a listed repository that is
  missing, fetches one that is there, skips one marked planned, and never merges.

- The checker, at a root whose frontmatter has a map, refuses a repository found on disk
  under it that the map does not list: any directory with a `.git` of its own that is
  not a linked worktree, a vendored checkout included, which is then listed with no
  remote. Frontmatter with no `repos:`, or an empty one, is no map and nothing is held to
  it. In a nested repository it follows a citation
  qualified by the root's name into the root's design, and refuses one not defined
  there.

- The checker holds a definition to having someone who serves it, where the root's
  map lists a repository of kind `contracts` (ADR-0010). A definition is an RPC, or a
  field of a top-level message whose name ends `Request`, fields in a `oneof` included
  and those of a message nested inside it not, in a `.proto` file a person wrote: any
  that is not under `gen/` at the top of the repository, nor under a directory named
  `vendor` or `node_modules` at any depth; its name is package, service or message, and RPC or field, joined by dots:
  `billing.v1.BillingService.CreateInvoice`, `billing.v1.CreateInvoiceRequest.currency`.
  A file with no `package` line names its definitions without one:
  `BillingService.CreateInvoice`.

  In the contracts repository, every note the rules bind carries a fenced block whose
  info string is `servers`: a YAML list of the definitions the change adds, each with
  the repository that serves it and the ones that call it, by their paths on the
  root's map, or `[]` when it adds none.

  ````
  ```servers
  - name: billing.v1.CreateInvoiceRequest.currency
    server: billing
    callers: [ledger]
  ```
  ````

  The checker refuses a bound note with no block, an entry whose server or caller is
  not on the map or that names no caller, and any RPC or request field the working
  tree has that the merged state does not and no note lists. A field is new only when
  its request message already exists at the merged state: the fields of a request
  message that is itself new are never listed one by one, whether or not an RPC takes
  it yet, because the RPC that comes to take it is listed. Every entry of every note is
  validated, whatever the note's date: an entry with no `name:`, no `server:` or no
  caller is refused, and so is one whose server or caller has left the map. A note may
  have several blocks and a name may be listed in more than one note; all are read, and
  in the server each entry that names it binds. A repository the map marks planned is
  on the map, and may be named as a server or a caller. A server may be listed among
  its own callers. The merged state is the remote's
  default branch as last fetched: `origin/HEAD`, else `origin/main`, else
  `origin/master`. In the contracts repository, where there is a remote and none of
  those is present, the checker refuses and says how to set one, since reading a branch
  against itself would pass everything; a repository with no remote at all has merged
  nothing anywhere and is read against its own `HEAD`. A server reading the contracts
  repository beside it falls back to that checkout's `HEAD`, which in CI is the default
  branch and on a machine may bind it to an entry not yet merged, never to fewer.

  In every other repository under that root, the checker reads the contracts
  repository's notes and definitions at its merged state, and for each entry naming
  this repository as server whose name a merged definition declares, requires an item
  under `serves:` in this repository's frontmatter with a `test:`. Every test `serves:`
  names must exist, and that is held in every repository, under a root or not and
  whatever the map says, since it needs no contracts repository to be found:

  ```yaml
  serves:
    - name: billing.v1.CreateInvoiceRequest.currency
      test: TestAnInvoiceIsIssuedInItsCurrency
  ```

  A block inside an HTML comment, as the note template shows one, or quoted inside
  a longer fence, is not a block and lists nothing. A malformed block, one never
  closed or not a list, is refused where it is read, in the contracts repository and
  in every server that reads its notes, and never taken for an empty one; whether an
  entry's server and callers are on the map is checked in the contracts repository
  only, so one repository never goes red for the wording of another's note. Every note of the contracts repository is read for
  entries, whatever its date; only the requirement that a note has a block follows
  `notes: from:`. An entry in a note whose definition has not merged binds nothing: it
  is a design.
  An entry on an unmerged branch of the contracts repository binds nothing. A contracts
  repository that is not checked out is a refusal, not a skip, in a repository that
  must read it. At a root, and under a root with no contracts repository, none of this
  applies but the existence of the tests `serves:` names; a contracts repository the map marks `status: planned` is no contracts
  repository yet, and where a map lists more than one the first that is not planned is
  the one.

  The rules are switched on by one thing, a map entry whose kind is `contracts`, so a
  root that lists its repository of definitions under a kind of its own has all of
  them off. The checker says so. Where no entry of the map has the kind, planned or
  not, and the signs of a contracts repository are there, it prints one line with the
  summary, `harness: the contracts rules are off: …`, giving each sign, the map that
  lacks the kind, and what to do; it refuses nothing for it and the run still passes.
  The signs are a `serves:` key in a design, a `servers` block in a note, and a
  `.proto` file a person wrote. In a nested repository they are looked for in that
  repository. At a root with a map they are looked for in each listed repository that
  is on disk and not planned. A repository under no root, and a root with no map, are
  told nothing. A repository under the root that the map does not list yet is held as a
  server: it must be able to read the contracts repository, and no entry binds it until
  the map lists it, since an entry naming a server off the map is refused in the
  contracts repository.

  The root's map is read at check time for this and for nothing else: to find which
  repository is which. No rule is taken from the root's frontmatter when a nested repository
  is checked (INV-016).

- `cmd/reverse`, in a nested repository, says in the survey where it sits and which
  siblings the root lists; writes a skeleton whose frontmatter takes the root's `commits:`
  and the sections the root asks of a note, and whose scope says how the root is cited;
  and hands a drafting session the root's design after the shape, to cite and not
  restate. It is not handed the contracts repository's entries: it is told where the
  sibling is and reads it with the tools it has, and says so if it cannot. The first
  note it writes carries every section that frontmatter asks for, since
  the note is dated the day the rules begin. At a root it writes the map into the
  skeleton from the repositories it
  finds, with a kind read from each one's name: `contracts` for one called
  `contracts`, `protos`, `api`, `schemas` or the like, `service` for any other, there
  for a person to correct.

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
  way the rules it takes from the root's frontmatter, the commit convention and the sections
  of a note, are written into its own, and no rule is read from the root's frontmatter when
  it is checked. What is read from the root then is its map, to find which repository
  is which, and its design, to follow a citation. *(`test:
  TestARepositoryUnderARootUsesTheRootsHarnessAndRules`, `test:
  TestANestedRepositoryTakesItsRulesFromTheRoot`, `test:
  TestARootsSkeletonCarriesTheMap`)*
- **INV-017** — In a contracts repository, every RPC and every field added to an
  existing request message is listed in a change note with the repository that serves
  it and at least one that calls it, each on the root's map; and every note the rules
  bind says what it adds, or that it adds nothing. *(`test:
  TestANewDefinitionIsListedWithItsServer`, `test:
  TestTheServersBlockIsReadFromItsFence`, `test:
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
| INV-017 | definitions are read from protobuf only; a contracts repository in another format, OpenAPI or JSON Schema, has its notes held to the block and nothing scanned | a scan per format, behind the same two rules | the first project whose contracts are not protobuf |
| INV-017 | a contracts repository whose default branch is neither `main` nor `master`, checked out without `origin/HEAD`, as a CI checkout is, is refused until a step sets it | the workflow template sets it after checkout | the first such repository |
| INV-018 | the test a server names is proved to exist, not to exercise the definition | none a machine can give: it is read at review | not due |
| INV-016 | a nested repository's CI needs a secret that can read a private root, set by hand | none: it is a setting on the server | not due |

## Decisions

### ADR-0009 — Several repositories share one harness at a root, and take their rules from it

A root is a repository whose design lists the repositories nested under it. A nested
repository has its own design, its own history and its own remote, and no harness: it
runs the root's by relative path. What the root decided binds every repository under it
and is cited there by the root's name and the id; a nested design records only what is
its own. A rule the root's frontmatter sets for all of them, the commit convention and the
sections of a note, is written into a nested repository's own frontmatter when it adopts the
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
when its definition merges. The note that adds it names the repository that serves it
and the ones that call it, and from the moment the definition is merged the serving
repository's checker refuses until its design names a test for it. The two halves are
checked where each is owned: the listing in the contracts repository, the test in the
server.

The fault this exists for is a definition that merges, is generated into every
client, is called, and is served by nobody, or is accepted by a server that ignores
the new field. Each repository's own checks pass throughout; only the pair of them is
wrong. A request field is held to this and a response field is not, because a server
that ignores a request field changes what a caller asked for, while a response field
nobody fills is visible to the first caller that reads it.

What is merged binds, and nothing else: a name in a note with no definition is a
design, and a branch of the contracts repository is a proposal. So a server is never
held to something that may not land, and a definition and its server can be built in
either order.

The rules bind where the root's map names a contracts repository, and the map can fail
to: the kind is a word a person types. A project with definitions, `servers` blocks and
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
- **Bind the server from the note alone**, before the definition merges. A server would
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
