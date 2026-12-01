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
there, a `serves:` key or a hand-written `.proto` file, the checker
says in one line that the rules are off, and refuses nothing for it.

A definition is an RPC, or a field of a top-level message whose name ends `Request`, in a
`.proto` file a person wrote: one not under `gen/` at the top of the repository, nor under
a directory named `vendor` or `node_modules`. Its name is package, service or message, and
RPC or field, joined by dots: `billing.v1.BillingService.CreateInvoice`,
`billing.v1.CreateInvoiceRequest.currency`. A definition is new when the working tree has
it and the merged state, the remote's default branch as last fetched, does not.

The definitions in the contracts repository are the list of what must be served, and
the only one. Nothing beside them says who serves what: a repository that implements a
service says so itself, under `serves:` in its own design. An item is a claim or a
proof:

```yaml
serves:
  - name: billing.v1                                    # a claim: this repository serves the package
  - name: billing.v1.BillingService.CreateInvoice       # a proof: the test for one definition
    test: TestAnInvoiceIsCreated
  - name: billing.v1.CreateInvoiceRequest.currency
    test: TestAnInvoiceIsIssuedInItsCurrency
```

A claim names a package or a service of the definitions and has no `test:`. It takes in
every definition whose name begins with it and a dot, so a package takes in its request
fields and a service only its RPCs. Which repository serves a service is a decision of
that repository's design, proposed and approved as any other
(design-harness/ADR-0019).

In a repository that claims, the checker refuses (INV-018):

- a merged definition a claim takes in, with no item under `serves:` that names a test
  for it;
- a contracts repository that is not checked out;
- a test `serves:` names that does not exist, which is held in every repository, under a
  root or not.

At the root the checker refuses (INV-017) a merged definition that no repository on
the map claims or proves, and one that two repositories claim. It reads each
repository's design where it is checked out; where a repository on the map is not
there, as in a CI checkout of the root alone, it says it cannot tell and refuses
nothing.

In the contracts repository itself the checker asks nothing more than of any
repository. One that listed who serves its definitions in notes, as every one did until
2026-12-01, is told those are no longer read.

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
- **INV-017** — The definitions in the contracts repository are the one list of what is
  served: no second list of them is kept anywhere. Every RPC and every field of a
  request message that has merged there is claimed by exactly one repository on the
  root's map, in that repository's own design; the root's checker refuses one nobody
  claims, or two claim, where it can read every repository. *(`test:
  TestADefinitionIsServedByExactlyOneRepository`, `test:
  TestTheProtoScanFindsRPCsAndRequestFields`)*
- **INV-018** — A repository that claims a package or a service of the definitions
  names, under `serves:`, a test that exists for every merged definition the claim
  takes in. A definition binds from the moment it merges, and not before. A contracts repository that cannot be
  read is a refusal. A test `serves:` names exists in every repository, whether or not
  a contracts repository is found; and where the map gives no repository the kind
  while the signs of one are there, the checker says the rules are off.
  *(`test: TestAClaimedDefinitionIsRefusedUntilItsServerNamesATest`,
  `test: TestADefinitionBindsNoServerUntilItMerges`, `test:
  TestARepositorysRoleIsReadFromTheRootsMap`, `test:
  TestATestServesNamesExistsWhateverTheMapSays`, `test:
  TestTheContractsRulesSayWhenTheyAreOff`)*

## What no machine proves yet

Each rule below is held by a person reading, with what would prove it and what makes
that due. None is accepted as final.

| Gap | Today | Destination | Trigger |
|---|---|---|---|
| INV-017 | definitions are read from protobuf only; a contracts repository in another format, OpenAPI or JSON Schema, has nothing scanned, so nothing in it is held to being served | a scan per format, behind the same two rules | the first project whose contracts are not protobuf |
| INV-017 | a contracts repository whose default branch is neither `main` nor `master`, checked out without `origin/HEAD`, as a CI checkout is, is refused until a step sets it | the workflow template sets it after checkout | the first such repository |
| INV-017 | that every definition is claimed is read at the root, from the designs of the repositories checked out under it; a CI checkout of the root alone has none of them, so there it says it cannot tell | the root's workflow checking out every repository on the map, which is its implementer's to wire | a definition merged that nobody served |
| INV-017 | who calls a definition is recorded nowhere: a definition nobody calls is not told from one in use | none planned: callers are found by searching the code | a definition removed that something still called |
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
when its definition merges. The repository that serves it has claimed its package or
its service in its own design, and from the moment the definition is merged the serving
repository's checker refuses until its design names a test for it. The two halves are
checked where each can be seen: that somebody serves it at the root, the test in the
server.

The fault this exists for is a definition that merges, is generated into every
client, is called, and is served by nobody, or is accepted by a server that ignores
the new field. Each repository's own checks pass throughout; only the pair of them is
wrong. A request field is held to this and a response field is not, because a server
that ignores a request field changes what a caller asked for, while a response field
nobody fills is visible to the first caller that reads it.

Until 2026-12-01 who serves a definition was listed in the contracts repository, in a
block in a note of each change. Notes are withdrawn (check/ADR-0008), and the list was
a second account of the definitions that had to be kept in step with them by hand. The
owner, on 2026-12-01: "I dont want a list of services that is maintained separately".
The definitions are the list. Who serves one is said once, by the repository that
does, as a claim on a package or a service: a new RPC in a claimed service is that
repository's to serve the moment it merges, with nothing more to write anywhere but
its test.

What is merged binds, and nothing else: a claim with no definition under it is a
design, and a branch of the contracts repository is a proposal. So a server is never
held to something that may not land, and a definition and its server can be built in
either order.

The rules bind where the root's map names a contracts repository, and the map can fail
to: the kind is a word a person types. A project with definitions and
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
- **A list in the contracts repository of who serves each definition**, in a note of
  each change or in one file. It was so until now. It is a second copy of what the
  definitions already say, maintained by hand, and it is wrong the day someone forgets
  it.
- **Have each definition name its server and its callers.** Callers change with every
  repository that starts to use a definition, and nothing kept that list true.
- **Bind the server from a claim alone**, before the definition merges. A server would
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
