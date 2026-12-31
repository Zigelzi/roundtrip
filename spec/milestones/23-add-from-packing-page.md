# Milestone 23: Add an item from the packing page

**Status:** done · **Branch:** feature/add-from-packing-page
<!-- Status: draft → red-teamed → in-progress → done -->

## Why

Flow: step 6, Pack (`../user-flows.md`). While packing, a parent realises something is missing from someone's list. Today they have to go back to the trip page, find the person, add the item, and then find their way back to where they were packing. That detour is unnecessary, and it interrupts packing at the moment they are standing at the bag.

After this milestone a parent opens the add view straight from the person's list on the packing page, and Done brings them back to that list.

**Assumption to check on the next real trip:** the detour is what makes adding while packing a chore. It holds if the parents stop opening the trip page while packing just to add something.

Second of the three milestones planned on 2026-12-30: I11 (milestone 22), I12 (this one) and I13 in `../product-notes.md`.

## Scope

Words used here:

- **Person** is short for anyone with a list on the packing page, including the Family bucket.
- **Narrowed** means the packing page shows one person, chosen from the row of names at its top, instead of everyone.

- **In:**
  1. Each person's list on the packing page ends with an "Add an item" row (frame F13 of the design canvas, `../../docs/design-canvas.md`). It is there also when the person has nothing planned, and when everything of theirs is packed.
  2. The row opens the add view for that person. The add view works as it does today: several items can be added in a row, a recently added item can be removed, and the arrows step between people.
  3. Done returns to the packing page when the add view was opened from there, and to the trip page when it was opened from there. Adding, removing, stepping, a refused add and reloading do not change this.
  4. Done lands at the start of the section of the person now shown, with their name at the top, as Done does on the trip page. It is the same whether or not something was added (Q1, R1).
  5. If the packing page showed everyone, it still does after Done. If it was narrowed, it is narrowed to the person now shown.
  6. A new item starts as planned, like any other item (Q2).
  7. The phone's back returns to the packing page in one step, however many items were added or people stepped through, as it does for the trip page (21/Q4). The page reloads if the phone restores an old copy, so new items are on it (R2). Otherwise this is the phone's default behaviour: a narrowed page comes back narrowed to the person it showed before (R7).
  8. It works with JavaScript turned off. There, the phone's back goes through the pages one at a time, as today (21/R8).
- **Out:**
  1. Typing an item directly into the packing page, without opening the add view.
  2. The same row on the trip page (I13), and any change to where Done lands there.
  3. Editing or removing items on the packing page. A typo can be removed in the add view until Done, and after that on the trip page.
  4. Showing the other parent new items without a reload.
  5. A trip with no items at all: its packing page keeps today's link to the trip page.
  6. Highlighting the new item after Done, or scrolling to it (R1).
  7. Changing the phone's back after Done, which reopens the add view, as on the trip page (R5).
  8. A warning when Done is tapped with a name typed but not added, or while an add is still saving. Both work as they do today (R6).

## Plan

One vertical slice (R4). With stepping or narrowed pages left for later, Done would sometimes go to the wrong page during the first phone check.

1. Tests for the scenarios, written before the code.
2. The row, the add view remembering where it was opened from, Done, and the packing page's reload.
3. Phone check, covering the manual parts.

## Acceptance conditions (BDD)

### S1: Parent opens the add view from a person's list while packing

- Given the packing page shows everyone
- When a parent taps "Add an item" at the end of Parent 2's list
- Then the add view for Parent 2 opens

### S2: Parent sees the add row for a person with nothing left to pack

- Given everything on Parent 1's list is packed
- And Child 1 has nothing planned
- When a parent opens the packing page
- Then Parent 1's list ends with "Add an item"
- And Child 1's list ends with "Add an item"

### S3: Parent adds items while packing and finds them on the person's list after Done

- Given a parent opened the add view for Parent 1 from the packing page
- And they added "Towel"
- And they added "Goggles"
- When they tap Done
- Then the packing page opens at Parent 1's section
- And "Towel" is on Parent 1's list
- And "Goggles" is the last item Parent 1 still has to pack
- And "Goggles" is marked as planned
- Verification: manual for the position on the screen

### S4: Parent finishes without adding anything and returns to the same person's section

- Given a parent opened the add view for Parent 2 from the packing page
- When they tap Done without adding anything
- Then the packing page opens at Parent 2's section
- Verification: manual for the position on the screen

### S5: Parent opens the add view from the trip page and still returns to the trip page

- Given a parent opened the add view for Parent 1 from the trip page
- And they added "Towel"
- When they tap Done
- Then the trip page opens at Parent 1's section

### S6: Parent steps to another person and returns to that person's list

- Given the packing page showed everyone
- And a parent opened the add view for Parent 1 from there
- And they stepped to Parent 2
- And they added "Book"
- When they tap Done
- Then the packing page opens at Parent 2's section
- And it still shows everyone
- Verification: manual for the position on the screen

### S7: Parent adds an item from a narrowed page and returns to the same person's list

- Given the packing page was narrowed to Child 1
- And a parent opened the add view from there
- And they added "Teddy"
- When they tap Done
- Then the packing page shows only Child 1's list
- And "Teddy" is on it

### S8: Parent steps to another person from a narrowed page and returns to the other person's list

- Given the packing page was narrowed to Child 1
- And a parent opened the add view from there
- And they stepped to Child 2
- When they tap Done
- Then the packing page shows only Child 2's list

### S9: Parent corrects mistakes in the add view and still returns to the packing page

- Given a parent opened the add view for Parent 1 from the packing page
- And they tried to add an item Parent 1 already has, which was refused
- And they added "Gogles"
- And they removed "Gogles"
- And they reloaded the page
- When they tap Done
- Then the packing page opens at Parent 1's section
- Verification: manual for the position on the screen

### S10: Parent uses the phone's back and returns to the packing page

- Given JavaScript is turned on
- And a parent opened the add view for Parent 1 from the packing page
- And they added "Towel"
- And they added "Goggles"
- When they use the phone's back
- Then the packing page opens
- And both new items are on Parent 1's list
- Verification: manual

## Test notes

- **Remembering where the parent came from.** The add view's address carries it, beside the visit's ids (`?added=`), so reload and JavaScript turned off work without storing anything. It is one of a few known values, never an address to return to: a free address would let a crafted link send a parent to another site. An unknown value means the trip page.
- **Every address the add view writes must carry it:** the add and remove forms, the arrows, both redirects, both replaced addresses, and the page redrawn after a refused add. Same list as 21/R4, and the most likely place for a bug. It is read the same way as the visit's ids, from the page's current address (20/R7), and carried also when nothing has been added (R3). After each add, remove and step the tests open the new address and check that Done still goes to the packing page. S3, S6, S8 and S9 are tested with JavaScript on and off.
- **Done is outside what an add redraws,** so it must not depend on which items were added. Landing at the section needs only the person. Go tests check that Done's address points at that person's section and that the section exists on the page (R8).
- **The row sits outside the part a tap swaps,** so preparing or packing an item leaves it in place. It is in the primary blue without an item row's box or circle, and its spoken label names the person (R10). Phone check: pack a person's last item and see that the row moving up under the finger is not a problem.
- **Reload when restored (R2).** The trip page and the add view already reload themselves when the phone restores an old copy; the packing page gets the same script. A Go test checks it is there, S10 is the phone check. An opened packed part may close.

## Open questions

- None open.

## Decisions log

Decided before the milestone (I12, 2026-12-30):

- The way in is a row at the end of each person's list. Rejected: the person's heading, which starts at the top while the new item lands at the end, and the top bar, which does not know the person when the page shows everyone.
- The parent stays on the add view until Done, rather than returning after each item.
- Done returns at the new item. If they stepped to another person, it shows that person's list.

Settled by the F13 frame:

- The row shows for everyone, also with nothing planned or everything packed.
- A page that showed everyone stays that way after Done; a narrowed one follows the person now shown.

Human-PM answers to the draft's open questions (2026-12-31):

- **Q1 Done always lands at the end of the list of the person now shown,** whether or not something was added. One consistent rule, and it is where the parent tapped. Rejected: the start of the list for a person they only stepped to. The place changed from the end to the start of the section in R1; the one rule for every case stays.
- **Q2 A new item starts as planned,** also when added while packing. Accepted cost: an item already in hand takes two more taps. Starting it as prepared would make an item the parent only remembered look as if it is in the pile.

Red-team pass (2026-12-31), Human-PM's answers:

- **R1 Done lands at the start of the person's section,** not at the end of their list. This replaces "Done returns at the new item" from I12. It is close enough, and working out where the end of the list belongs on the screen is not worth it yet. Accepted cost: on a long list the parent scrolls down to see the new item.
- **R2** The packing page reloads when the phone restores an old copy, as the other two pages do (Scope In 7, Test notes).
- **R4** One slice instead of two (Plan).
- **R5** The phone's back after Done reopens the add view. Accepted (Out 7).
- **R6** A typed name is dropped by Done, and Done during a save is not guarded. Accepted as today; watch for it on the next trip (Out 8).
- **R7** The phone's back uses the default behaviour, with nothing built for the case where the parent stepped from a narrowed page (Scope In 7).
- **R8** S6 and S9 say their position is checked by hand, as S4 does.
- **R3, R9, R10** Accepted as proposed (Test notes, S7's title). The add row is in the primary blue, as in F13, which already sets it apart from the item rows.

Implementation (2026-12-31): the whole milestone in the main session with Opus 5.6, chosen by Human-PM.

Phone check (2026-12-31): accepted by Human-PM.

Code review (2026-12-31), round 1: no findings.
