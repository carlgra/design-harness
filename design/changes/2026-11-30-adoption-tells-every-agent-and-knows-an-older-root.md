# Adoption leaves no agent untold, no second harness, and no draft that fails for the template's faults

## The problem

Five faults in adopting the method, each found in use.

1. **A repository with `AGENTS.md` and no `CLAUDE.md`** (issue #52). `bootstrap` wrote
   the method's rules into a new `CLAUDE.md`. An agent that reads only `AGENTS.md` was
   never told of the design, the notes or `safe-push`, and would commit on `main` and
   push by hand while the adopter believed the method was in force.
2. **A root whose harness is an earlier form** (issue #53). `bootstrap` knew a root by
   `harness/FRAMEWORK.md`, which an earlier harness lacks. A repository under such a
   root was adopted as standing alone and given a harness of its own: checked by other
   rules than its siblings, and left behind by every later update of the root.
3. **The template contradicted itself** (issue #17). *How a change lands* said `main`
   is protected and that the repository's own gate runs, while the frontmatter had both
   switched off. `TODO(design)` was never explained. A drafting session reported the
   six exempt root files as unaccounted for. A new adopter's first cold read failed
   for these, which taught them to distrust the cold read or the tool.
4. **This repository's own `CLAUDE.md` fell behind the template** twice (issue #54),
   so agents changing the harness itself worked from stale rules.
5. **One old document claimed by two** (issue #59). The design and a spine could both
   list a file under `replaces:`, so nobody could tell which held its rules when the
   file came to be deleted.

## The plan

1. The rules file is `AGENTS.md` where there is one and no `CLAUDE.md`. `bootstrap`
   then writes a `CLAUDE.md` holding only `@AGENTS.md`: one copy of the rules, read by
   every agent (INV-009). ADR-0005 of the design said the rules go to `AGENTS.md` only
   where `CLAUDE.md` points at it, and is amended to say this case too. The review of
   this change refused it until it was.
2. `bootstrap` stops at a directory above that holds a design and an earlier harness,
   and says to update the root first or to pass `--standalone` (INV-009).
3. The template's *How a change lands* is true before `validate:` and `protection:`
   are switched on, says what the checker proves, and explains `TODO(design)` and
   `(inferred)`. The drafting prompt names the root files that need no glob.
4. A test compares the method's rules in the root `CLAUDE.md` with the template's.
5. The checker says when two documents list one file under `replaces:` (check/INV-028),
   and the spine's drafting prompt says a file the design already lists is the
   design's unless it lies inside the area.

A project that has the harness need do nothing.

## The alternatives rejected

- **Write the rules to `AGENTS.md` and no `CLAUDE.md`.** An agent that reads only
  `CLAUDE.md` would then be the one left untold.
- **Treat an earlier harness as a root and adopt under it.** Its templates and
  commands are not the ones the nested adoption needs; updating the root is one
  command.
- **Refuse a file two documents replace.** It is a matter for whoever retires the
  file, and a draft should not fail the checker for it.

## Files

- `harness/cmd/reverse/where.go`, `where_test.go`: the rules file.
- `bootstrap`: the importing `CLAUDE.md`, and the stop at an older root.
- `harness/templates/DESIGN.md`, `harness/reverse/reverse.md`, `harness/reverse/spine.md`:
  the template and the prompts.
- `harness/cmd/check/rules.go`, `rules_test.go`: the double claim.
- `harness/cmd/reverse/bootstrap_test.go`: the tests of 1, 2 and 4.
- `design/spines/adoption.md`, `design/spines/check.md`: INV-009 and INV-028.
