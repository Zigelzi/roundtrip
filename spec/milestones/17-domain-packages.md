# Milestone 17: domain packages

**Status:** done · **Branch:** refactor/domain-packages
<!-- Status: draft → red-teamed → in-progress → done -->

This is not a feature milestone. Nothing the family sees changes. It finishes the layering refactor that `refactor/packing-package` started, and it is also a learning exercise: Human-PM wants to learn software architecture by example while the codebase gets easier to maintain. The section "How this milestone is run" is as much a part of the spec as the scope.

## Why

The rules of the app are still partly mixed into the HTTP handlers: trip rules, basics rules and two hardcoded database ids live in `cmd/web`, where nothing stops a page from depending on them and they cannot be tested on their own. `refactor/packing-package` moved the item rules out into `internal/packing` and wrote down the target structure in [`../../ARCHITECTURE.md`](../../ARCHITECTURE.md); its "Not moved yet" list is what this milestone closes.

No `../user-flows.md` step: this is maintainability work. The user value is indirect: future features (needs-buying, the post-trip review) land in code that is easier to change without breaking, and cheaper for an LLM to work in, because it can read a package's interface instead of the whole app.

## How this milestone is run

Human-PM's goals here are (1) learn architecture by example and (2) keep the codebase maintainable. The main session writes all the code; Human-PM follows along, decides, and checks on the phone. For every slice:

1. **Before the code:** say in plain words what will move where and why, naming the principle it follows (see the rules in `ARCHITECTURE.md`). When there is a real choice, lay out the options with pros and cons and a recommendation, and let Human-PM decide. Do not ask about things with an obvious default; state the default and go.
2. **The change:** behaviour-preserving. Move code as it is; reshape it only where that is the point of the slice. The existing HTTP tests are the contract and must stay green without being edited, except where a slice is explicitly about tests.
3. **After the code:** explain the change as for a junior developer: what changed, why, and an analogy where it helps. Point out anything that looks odd and whether it is temporary.
4. **What could break:** list the specific things on screen that touched changed code, as a short phone smoke-test table (what to do, what to see). Stop and wait for the result before the next slice (constitution step 5).
5. **Benefit recap:** what the maintainer gains from this slice, with a concrete future change it makes easier, the honest cost, and which files' diffs show the benefit (`git show <commit> -- <file>`). Human-PM does not read the code day to day, so the benefit has to be made visible. Added after slice 3 at Human-PM's request.
6. **Correct yourself out loud.** If an earlier claim turns out wrong once the code is read, say so plainly. The packing refactor had two such corrections, and they were the most useful part of the explanation.

Also: raise the model choice before the first slice (constitution step 5); append an `allocation-log.md` row after each slice, not once at the end; update `ARCHITECTURE.md` when a slice closes a "Not moved yet" line or changes a rule or decision.

## Scope

- **In:**
  1. **A `trips` package** for the trip rules now in `cmd/web/trips.go`: validating the new-trip form, which basics go on a trip given who is going, creating a trip together with its basics in one transaction, and the upcoming/past split of the trips list. The trip type pages show (`view.Trip`, with its return-day rule) is a candidate to move, the same way `packing.Item` replaced `view.Item`.
  2. **Basics rules out of the handlers.** Validation of a basic and its own copy of the duplicate-name rule are in `cmd/web/basics.go`. Move them out, and make the duplicate-name check one rule shared with items, if the two really are the same rule (Q2).
  3. **The two hardcoded ids.** The Family bucket (`familyBucketID = 100`) and the two children (`childIDs = {3, 4}`) are database ids used as meaning, in 7 places in `cmd/web`, and `ListPeople` in `sql/queries/item.sql` repeats the bucket id as a literal (kept in step by `TestListPeopleExcludesTheFamilyBucket`). Give the concept a name and one home (Q1).
  4. **Duplicate lookups.** `memberIndex` and `packMemberIndex` are the same lookup for two view types; with the trip and member types settled, keep one.
  5. **Test file organisation.** One feature's tests are spread over several files named after the milestone that wrote them, and four files are named by milestone rather than feature (`ui_pass_test.go`, `visual_refresh_test.go`, `handlers_test.go`, `family_names_test.go`). Make it possible to find "where is X tested" without reading specs (Q3). The test bodies do not change.
  6. **Keep the docs true.** Each slice deletes the "Not moved yet" line it closes. When the list is empty, the section goes, as `ARCHITECTURE.md` says.
- **Out:**
  - Any change the family can see. If a slice uncovers a real bug, it is recorded and fixed separately, not folded in.
  - The add-item quantity field: the browser's own `min="1"` check blocks a 0 before the app's message can show. Moving that validation to the page is a separate small fix, agreed in the packing refactor.
  - Extracting the 16 long inline Tailwind class lists into named constants so they can be wrapped: declined in the packing refactor (churn for narrow-editor readability only).
  - An automated architecture test (checking imports): declined; reading `go list` output is enough at this size.
  - Repository interfaces or a service layer: `ARCHITECTURE.md` rule 6 explains why not.
  - The `templ` CLI on this machine is v0.3.1001 while `go.mod` has v0.3.1020. Worth aligning, but as a `chore/` branch, not here.

## Acceptance conditions (BDD)

All of these are behaviour that already exists; the point is that it stays the same. They are covered by the existing tests plus a phone check per slice.

### S1: Everything the family can do still works the same
- Given the app as it is on `main` before this milestone
- When this milestone's changes are in
- Then every page shows the same things as before
- And every action (creating a trip, adding, editing, preparing, packing and removing items, editing basics) gives the same result as before

### S2: A new trip still gets the right basics
- Given basics set up for each family member and for the whole family
- When a parent creates a trip and picks who is going
- Then the trip gets the basics of exactly the people going
- And the whole family's basics only when both children are going
- And the quantities follow the trip's length as before

### S3: A duplicate name is refused the same way everywhere
- Given a family member who already has an item or a basic called "Sunscreen"
- When a parent adds or renames something to "sunscreen" for that member
- Then it is refused with the same kind of message as before, naming the existing spelling

### S4: The trips list still sorts trips the same way
- Given upcoming trips and trips that have already returned
- When a parent opens the trips list
- Then upcoming and past trips are grouped and ordered as before
- And the packing counts shown match the trip pages

## Test notes

- S1 is the existing suite in `cmd/web/*_test.go`, unedited, plus the phone check after each slice. It is the main contract.
- S2, S3 and S4 are already covered by milestone 04, 06, 07 and 14 tests. When a rule moves into a package, add plain table tests beside it, as `internal/packing` has, so a failure points straight at the rule.
- "Unedited" has one exception: the test-organisation slice (Scope 5) moves tests between files and renames files, but leaves each test's body as it is. Check it by comparing the list of test names before and after (`go test -list . ./...`).

## Suggested slice order

Each slice is one commit, tests green, then a phone check.

1. `trips` package with the pure rules (validation, the upcoming/past split) and their table tests.
2. The Family bucket and children as a role column (Q1), with "which basics go on a trip" moving into `trips` already in its role-based shape.
3. Creating a trip with its basics moves into `trips` (the transaction), the first database-touching function there.
4. Basics rules out of `cmd/web`, with the shared duplicate-name rule (after Q2).
5. One member lookup.
6. Test file organisation (after Q3).
7. Handler files renamed to match the test prefixes, with VS Code file nesting (Q7, added after slice 6).

## Decisions

Settled at the start of the implementation session (2026-10-25).

- **Q1, Family bucket and children: a role column.** `family_member` gets a role (`parent`, `child`, `bucket`) and the code asks for the role instead of using ids 100, 3 and 4. Human-PM plans to let other families set up their own family soon, and then every family has its own bucket, so a fixed id cannot work. The children's rule becomes "the family's basics go on a trip when all children are going", which for this family gives the same result as today. This milestone does not add family ids or anything else for several families; that is a product direction, not scope here.
- **Q2, basics: inside `packing`.** Basics are templates for items and share the name key, the duplicate-name message and the quantity rule. The duplicate-name check is one rule, checked against a different list (the trip's items, or the member's basics).
- **Q3, test files: decided at slice 6.** It does not affect slices 1 to 5. The moves are done with a script, not by rewriting the files, to keep token cost low.
- **Q4, package name: `trips`.** The handlers have local variables named `trip` in 9 places, which would shadow a package of that name.
- **Q5, slice order: kept,** with one change made after slice 1: the role column comes before the transaction, so "which basics go on a trip" moves once, in its final shape, instead of first in a temporary id-based shape.
- **Q6, red-team: skipped.** Nothing user-facing changes; the code review at step 6 is the check.
- **Q7, the code is hard to find among 28 test files: option B.** Handler files renamed to the page prefixes (`pack.go`, `trip.go`, `newtrip.go`, `list.go`) and a committed `.vscode/settings.json` folding each page's tests under its file. Considered and declined: per-page packages and black-box tests in their own folder, both of which change the architecture to solve a display problem. Go keeps a package's tests in its folder, so the tests cannot simply move.
- **P1 (from the code review), a family with no children always gets the Family basics:** kept as is. The first audience is families with children, so the assumption holds for now. Revisit in the multi-family milestone, together with making sure setting up a family creates its bucket (code review finding 1).
- **Model:** Opus 5.5 throughout, since the explanations are half the point.
