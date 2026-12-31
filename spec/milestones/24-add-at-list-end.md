# Milestone 24: Add at the end of the list on the trip page

**Status:** done · **Branch:** feature/add-at-list-end
<!-- Status: draft → red-teamed → in-progress → done -->

## Why

Flow: step 3, Plan what to pack (`../user-flows.md`). The two pages where a parent adds items do it differently: the packing page has an "Add an item" row at the end of each person's list (milestone 23), the trip page has an Add button beside the person's name. After this milestone adding works the same way on both, at the place where the new item lands.

It also makes the name row on the trip page slimmer. The button is what makes it tall, and since milestone 22 that row stays on the screen the whole time, so more of the list fits.

**Accepted cost:** today Add is always in view, because the name row is. After this a parent scrolls to the end of the person's list to reach it.

**Assumption to check on the next real trip:** the scroll does not matter, because one visit to the add view covers many items, and its arrows step to the other people. It is wrong if we find ourselves scrolling down only to add one thing.

Last of the three milestones planned on 2026-12-30: I11 (milestone 22), I12 (milestone 23) and I13 (this one) in `../product-notes.md`.

## Scope

"Person" includes the Family bucket.

- **In:**
  1. Each person's list on the trip page ends with the same "Add an item" row as on the packing page. It is there also when the person has no items.
  2. The Add button beside the person's name is removed. The name and the item count stay, and still stay at the top while the list scrolls.
  3. The name row gets slimmer, about as tall as on the packing page (about 48px instead of 71px). Opening the page at an item, as after saving or cancelling an edit, still shows the item just below the name.
  4. While an item is open for editing, the add row is faded and cannot be tapped, like the other rows (Q1). This changes today's behaviour (19/R9), where Add left the page and dropped the open edit.
- **Out:**
  1. Any change to the add view, or to the packing page.
  2. Where Done lands: it stays the start of the person's section, as on the packing page (Q2).
  3. The basics page, which adds with a form of its own.
  4. A second way to add from the top of the list.

## Plan

One vertical slice: tests, then the row, the slimmer name row and the room left above an item, then the phone check.

## Acceptance conditions (BDD)

### S1: Parent opens the add view from the end of a person's list on the trip page

- Given Parent 2 has items on the trip page
- When a parent taps "Add an item" at the end of Parent 2's list
- Then the add view for Parent 2 opens

### S2: Parent sees the add row for a person with no items

- Given Child 1 has no items
- When a parent opens the trip page
- Then Child 1's section says "No items yet."
- And it ends with "Add an item"

### S3: Parent adds an item from the end of the list and finds it there after Done

- Given a parent opened the add view for Parent 1 from the trip page
- And they added "Towel"
- When they tap Done
- Then the trip page opens at Parent 1's section
- And "Towel" is the last item on Parent 1's list
- And "Add an item" is right after it
- Verification: manual for the position on the screen

### S4: Parent scrolls a person's list and sees a slimmer name row without Add

- Given Parent 1's list is longer than the screen
- When a parent scrolls down the list
- Then "Parent 1" stays at the top of the screen
- And their item count stays with it
- And there is no Add button beside the name
- Verification: manual for the scrolling and the height

### S5: Parent edits an item and cannot tap the add rows until they finish

- Given a parent opened "Socks" on Parent 1's list for editing
- When they look at the add row of any person
- Then it is faded like the other rows
- And tapping it does nothing

### S6: Parent finishes editing an item and sees it just below the name

- Given a parent opened an item in the middle of a long list for editing
- When they save it
- Then the item is fully visible below the person's name
- And the add rows can be tapped again
- Verification: manual for the position on the screen

### S7: Parent removes a person's last item and the add row stays

- Given "Socks" is the only item on Parent 1's list
- When a parent removes it
- Then Parent 1's section says "No items yet."
- And it still ends with "Add an item"

## Test notes

- **One row for both pages.** The packing page's row moves to the shared templates and takes the address to open, so the two cannot drift apart.
- **The row sits inside the part that removing an item swaps,** unlike on the packing page. The name row is inside that part on this page, and it only stays at the top as far as that part reaches: with the add row outside, the name would slide away before the end of the list. So the reply to a remove carries the row, exactly once (S7).
- **A link cannot be disabled.** While an item is open the row is drawn at the same height as a link without an address, marked as disabled for screen readers, so nothing moves when editing starts (S5).
- **The room above an item goes with the name row's height.** Both are measured in headless Chrome, and the value in the existing 22/S7 test changes with it (S6).
- **Existing tests that change,** because they look for Add beside the name: 22/S5 and S6, 19/S1, 20/S4, and the quantity test for one edit at a time, which expected Add to work during an edit. The spoken label "Add an item for {name}" stays the same.
- **Phone check also covers** the last person's add row scrolling clear of the packing button, and opening an item right above the add row.

## Open questions

- None open.

## Decisions log

Decided before the milestone (I13, 2026-12-30):

- The row replaces the Add button beside the name, rather than being added next to it.

Human-PM answers to the draft's open questions (2026-12-31):

- **Q1 The add row is locked while an item is open for editing.** It can sit right under the edit form's Save, where a mis-tap would drop the unsaved edit.
- **Q2 Done keeps landing at the start of the person's section,** as on the packing page (23/R1). Settles what 22/R6 left open. Accepted cost: on a long list the parent scrolls down to see the new item.

Red-team (step 2): skipped by Human-PM (2026-12-31), as the change reuses a row that milestone 23 already put through red-team, code review and a phone check.

Implementation (2026-12-31): the whole milestone in the main session with Opus 5.6, chosen by Human-PM. Sonnet was considered, but switching models re-reads the whole conversation at full price, which outweighs its lower price for a change this small.

Phone check (2026-12-31): accepted by Human-PM.

Code review (2026-12-31), round 1: no findings.
