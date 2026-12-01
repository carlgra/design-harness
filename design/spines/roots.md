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

Several repositories under one root: the map, and citations of the root. This is the spine of one area of the harness. What binds every area is in
`design/DESIGN.md`, which is read first; its rules are cited here as `design-harness/<id>`.

## How it works

**Root and nested repository.** A root is a repository whose design
lists the repositories checked out beneath it (ADR-0009). A nested repository has a design
of its own and runs the root's harness by relative path (INV-016). Every command finds its
repository from the directory it was typed in, and the root as the nearest directory above
that holds both a design and a harness. A repository's name is the last part of its
`origin` remote without `.git`, or its directory's name when it has no remote; a citation
of the root is qualified by that name, `project/ADR-0004`, and one qualified by any other
name is not looked up.

**The map** is `repos:` in the root's frontmatter. An entry has a `path:` relative to the
root; a `kind:` in the root's own words, which the harness gives no meaning to; a `remote:` it is cloned from, left out for one that is local only; and
`status: planned` for one that is decided and does not exist yet. A missing or empty
`repos:` is no map, and nothing is held to it.

```yaml
repos:
  - path: contracts
    kind: definitions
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

**How a project's parts talk to each other is the project's to say** (ADR-0010). The
harness has no notion of an interface, a definition or a service. A project that
requires its repositories or its areas to talk only through definitions kept in one
place, gRPC or anything else, states that as a rule of its design and gives it a check
where one can be written; the review holds the rest, as it holds any rule.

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
## What no machine proves yet

Each rule below is held by a person reading, with what would prove it and what makes
that due. None is accepted as final.

| Gap | Today | Destination | Trigger |
|---|---|---|---|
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

### ADR-0010 — The harness knows nothing of how a project's parts talk to each other

Until 2026-12-01 the harness had rules of its own for one way of building: a repository
of kind `contracts` holding protobuf definitions, a scan of those definitions, and a
`serves:` key by which a service named a test for each RPC it served. It was one
project's architecture, written into the tool. The owner, on 2026-12-01: "you need to
separate the harness from the implementation - it could be GRPC or it could be fastapi
or something else - the point was that the harness should enforce the rules as stated
in the design".

So those rules are withdrawn, with `serves:`, the meaning of the kind `contracts`, the
scan of `.proto` files and the two invariants of this spine that stated them. A
project that wants such a rule writes it in its own design, for instance: all
communication between areas goes through gRPC as defined in `contracts/`, with no
exceptions. It gives the rule a check where one can be written, a pattern that forbids
one area importing another's code, or a command of its own that reads its interface
definitions (check/ADR-0015); and the review holds every change to the rest
(design-harness/ADR-0017). The harness enforces what the design states. It does not
choose what a design states.

#### Alternatives rejected

- **Keep the rules for protobuf and add others as projects ask.** Each is a parser and
  a set of rules to maintain for an architecture the harness has no business choosing,
  and a project whose interfaces are in a format it does not read is held to nothing
  while appearing to be.
- **Keep them behind a switch.** They were behind one, the kind `contracts`, and a tool
  that does one project's architecture when a word is typed is still that project's
  tool.
- **Keep a list of who serves each definition**, in notes or in one file. A second
  account of what the definitions already say, maintained by hand.

## Files

| File | Purpose |
|---|---|
| `harness/cmd/sync/` | Makes the disk match a root's map (ADR-0009). |
