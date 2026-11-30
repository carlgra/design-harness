# The review step in a project's CI is its implementer's to wire

## The problem

The workflow `bootstrap` writes had gained a step that held a pull request to having
been reviewed (review/INV-033). It was written for GitHub Actions: it read the pull
request through `gh`, took a key from a GitHub secret and installed the claude tool
with npm. The owner, on 2026-11-30: the harness will not be running on his GitHub, so
the runner in CI is to be left to the implementer. A project's server and runners are
not the harness's to assume.

## The plan

- The two workflow templates run the checker, as before, and carry a comment naming
  the two commands a review step is made from, `review` and `review -recorded`. They
  hold no such step.
- This repository's own workflow keeps its step. It is no longer a copy of the template.
- `safe-push` keeps the last review at `harness-review.md` in git's own directory, and
  with `--no-pr` says where it is, so that on a server it opens no pull request on, the
  record can be put in by whoever opens one.
- INV-033 is amended and so weakened: it no longer says every project's harness check
  holds a pull request to a review. It says the harness gives the commands, and this
  repository's check uses them. A row under what no machine proves says a project's CI
  holds nothing until its implementer adds the step.

A project that has the harness need do nothing. One that copied the review step from
the earlier template may keep it.

## The alternatives rejected

- **Keep the GitHub step in the template.** It fails on every other server, and on
  GitHub it fails every pull request of a project that has not decided how its CI
  reviews.
- **A step per server.** The harness would hold a workflow for each CI system and be
  wrong about most.
- **Drop `review -recorded`.** It is the part that needs no key and no model on the
  runner, and it reads text from standard input, which any server can supply.

## Files

- `harness/templates/harness.yml`, `harness.nested.yml`: the step out, the comment in.
- `harness/safe-push`, `harness/safe_push_test.go`: the review kept, and its test.
- `harness/FRAMEWORK.md`, `harness/templates/CLAUDE.md`, `CLAUDE.nested.md`,
  `CLAUDE.md`: what a project does.
- `design/DESIGN.md`, `design/spines/review.md`: INV-033 and the text around it.
