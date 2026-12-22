# Milestone 21: Step between people

**Status:** done · **Branch:** feature/step-between-people

<!-- Status: draft → red-teamed → in-progress → done -->

## Why

Flow: step 3, Plan what to pack (`../user-flows.md`). When planning a trip, a parent adds items for several people in one sitting. Today, moving from one person to the next means tapping Done, finding the next person on the trip page and tapping Add there. Arrows on the add view take the parent straight to the next person, so the whole family can be gone through without leaving it.

Last of the three milestones planned for I10 in `../product-notes.md`: (1) the add view with the person's existing items (milestone 19); (2) an "Added now" section (milestone 20); (3) arrows to step between people (this one).

## Scope

Words used here:

- **Recently added items** (`../domain-model.md`) is the concept, and "Added now" is only the heading they are shown under, which keeps its text. The visit they belong to starts when a parent taps Add on the trip page and goes on while they step between people.
- **Person** is short for any family member on the trip page, here including the Family bucket. It does not mean attendee (`../domain-model.md`), since attendees are not stored.

- **In:**
  1. The add view gets two arrows, to the previous and the next person, in the order of the trip page. They step through everyone on the trip page, Family last (Q1). "2 of 5" under the name shows where the parent is.
  2. The arrows go around: next on the last person opens the first, and previous on the first opens the last. Both arrows always work (Q6).
  3. Stepping shows the next person's add view: their name, their items, an empty name field and quantity 1. A name typed but not added is dropped (Q3), and an earlier message is gone. The page shows from its top (R5).
  4. Recently added items are kept per person for the whole visit: stepping back to a person still shows what was added for them (20/Q8). Each person's view lists only their own items.
  5. Done returns to the trip page at the person now shown, not the one the visit started from.
  6. The top of the add view follows C1 (Q2): a bar with "Adding items" and Done, and below it a row with the person's name between the two arrows. There is a clear gap between Done and the next arrow below it, so one is not tapped for the other (R11).
  7. The phone's back returns to the trip page in one step, however many people were stepped through (Q4). It shows the trip page where the parent left it, normally at the person the visit started from, while Done goes to the person now shown (R7). With JavaScript turned off, back goes through the people one at a time (R8).
  8. The arrows work with JavaScript turned off.
- **Out:**
  1. Swiping between people.
  2. Jumping straight to any person (tabs, C2 on the adding items canvas).
  3. Adding one item to several people at once, or suggesting items from other people's lists (C3).
  4. Storing the trip's attendees, or skipping family members who are not going (Q1).
  5. Opening the add view from the pack page (step 6, Pack).
  6. Arrows on the trip, pack or basics pages.
  7. A message when a step fails because the connection dropped: the page stays as it was, as adding does today (R12).

## Plan

One vertical slice: arrows that lose the recently added items would be a half-way step to check on the phone.

1. Tests for the scenarios, written before the code.
2. The new top of the add view with the arrows and position, and the visit's ids kept for every person rather than only the one shown.
3. Phone check, covering the manual parts.

## Acceptance conditions (BDD)

### S1: Parent steps to the next person

- Given the add view for Parent 1 is open
- And Parent 2 has "Book" on the trip
- When a parent taps the next arrow
- Then the add view shows "Parent 2" as its title
- And it shows "2 of 5"
- And "Already on the list" shows "Book"
- And the name field is empty
- And the cursor is in the name field
- And the page is at its top
- Verification: manual for the cursor, the keyboard and the page being at its top

### S2: Parent steps back to the previous person

- Given the add view for Parent 2 is open
- When a parent taps the previous arrow
- Then the add view shows "Parent 1" as its title

### S3: Parent steps forward from the last person to the first

- Given the add view for Family, the last one, is open
- When a parent taps the next arrow
- Then the add view shows "Parent 1" as its title
- And it shows "1 of 5"

### S4: Parent adds an item for the person they stepped to

- Given a parent stepped from Parent 1 to Parent 2 in the add view
- When they add "Swimsuit"
- Then "Swimsuit" is among Parent 2's items
- And it is not among Parent 1's items

### S5: Parent steps back to a person and sees their recently added items

- Given a parent added "Towel" for Parent 1, stepped to Parent 2 and added "Goggles"
- When they step back to Parent 1
- Then Parent 1's recently added items show "Towel"
- And they do not show "Goggles"

### S6: Parent removes an item and the other person's recently added items stay

- Given a parent added "Towel" for Parent 1, stepped to Parent 2 and added "Gogles"
- When they remove "Gogles"
- And step back to Parent 1
- Then Parent 1's recently added items still show "Towel"

### S7: Parent finishes adding items and returns to the person they were viewing

- Given a parent opened the add view for Parent 1 and stepped to Child 1
- When they tap Done
- Then the trip page opens at Child 1's section

### S8: Parent uses the phone's back and returns to the trip page

- Given JavaScript is turned on
- And a parent opened the add view for Parent 1 from the trip page
- And stepped to Parent 2 and then to Child 1
- When they use the phone's back
- Then the trip page opens
- Verification: manual

### S9: Parent steps back from the first person to the last

- Given the add view for Parent 1, the first person, is open
- When a parent taps the previous arrow
- Then the add view shows "Family" as its title
- And it shows "5 of 5"

### S10: Parent steps to the next person and the item they had not added is dropped

- Given a parent typed "Towel" and set the quantity to 3 for Parent 1, without adding it
- When they tap the next arrow
- Then the name field is empty
- And the quantity is 1
- And "Towel" is not among anyone's items

### S11: Parent steps on right after adding and the item is still recently added

- Given JavaScript is turned on
- And a parent tapped Add for "Towel" for Parent 1
- When they tap the next arrow straight away
- And step back to Parent 1
- Then Parent 1's recently added items show "Towel"
- Verification: manual, on a slowed connection

### S12: Parent steps between people with JavaScript turned off

- Given JavaScript is turned off
- And a parent added "Towel" for Parent 1
- When they step to Parent 2
- And add "Goggles"
- And step back to Parent 1
- Then Parent 1's recently added items show "Towel"
- And they do not show "Goggles"

### S13: Parent reloads after stepping and keeps the person and the recently added items

- Given a parent added "Towel" for Parent 1
- And stepped to Parent 2 and added "Goggles"
- When they reload the page
- Then the add view shows "Parent 2" as its title
- And Parent 2's recently added items show "Goggles"
- And stepping back to Parent 1 still shows "Towel" as recently added

## Test notes

- **How a step works (R1).** Each arrow is a link with a real address, which is the path without JavaScript, and htmx takes it over when JavaScript is on. A step swaps the whole view (top, form and lists), since the form's address, placeholder and labels all name the person. The server reads the visit's ids from the page's current address, as adds do (20/R7), so an arrow drawn before the latest add still carries it. The reply asks the browser to replace the address, never to push it: this is the part of S8 a Go test checks. A fixed replace address on the arrow would go stale after an add. The page's script stays outside the swapped part, or its listener is added again on every step. The browser's title follows the person.
- **One request at a time (R2).** Adds, removes and steps share one htmx queue. Otherwise a step sent during a save carries the old ids, and a late add reply puts the previous person's address back. A Go test checks they share a queue that keeps every tap; S11 is the phone check.
- **The whole visit's ids (R3, R4).** Every address the add view writes carries the ids for all people, not only the person shown: the add and remove forms, the arrows, both redirects, both replaced addresses, and the page redrawn after a refused add. Ids are checked against the whole trip: unknown ids and other trips' ids still drop out. This narrows 20/R8 for the address only; what is shown is still only the person's own. 20's test that an add drops another person's id is rewritten to expect it kept.
- Removing an item still takes its id out of the address (20/R9), and only the person's own items can be removed from their view (20/R5).
- An earlier message being gone after a step (Scope In 3) gets a test, not a scenario (R9).
- The cap of 200 ids (20/C1) now covers a whole visit for everyone; still far above real use.
- Phone check for the taller top (R6), on the smaller of the two parents' phones: after an add with the keyboard up, is the newest row visible? If not, the "Adding items" row scrolls away and only the name and arrows stay at the top.

## Open questions

- None open. Q1 to Q6 are settled in the decisions log.

## Decisions log

Settled by the C1 frame on the [adding items canvas](https://claude.ai/artifact/BymzBzoAyT7AggTCE6yjCN) (`AddView.dc.html`):

- "2 of 5" shows under the name.
- The Family bucket is one of the steps.
- Stepping back to a person shows their recently added items again.

Human-PM answers to the draft's open questions (2026-12-22):

- **Q1 The arrows step through everyone on the trip page,** in its order, with Family last. The app does not store a trip's attendees (19/T1), so nobody is skipped.
- **Q2 The top follows C1's layout.** One row with "Adding items" and Done, then a second row with the name between the arrows. Chosen over a single row, which would leave about 70 px more for the lists above the keyboard.
- **Q3 A typed name and quantity are reset when stepping,** not carried to the next person.
- **Q4 The phone's back goes to the trip page in one step,** the same as after adding (19/Q3).
- **Q5 No preference on the keyboard.** Aim to keep it up when stepping; one tap on the field is accepted if the phone will not do it (19/Q6).
- **Q6 The arrows go around** instead of stopping at the ends, which replaces what C1 showed. Anyone is at most two taps away, the round can start at any person, and there is no dimmed arrow. "1 of 5" tells the parent they have started over.

Red-team pass (2026-12-22), all accepted by Human-PM as proposed:

- **R1** How a step works is written down, so it keeps back working and loses no recently added items (Test notes).
- **R2** Adds, removes and steps are handled one at a time (S11, Test notes).
- **R3** 20's test that an add drops another person's id is rewritten (Test notes).
- **R4** Every address the add view writes carries the whole visit's ids (Test notes, S12).
- **R5** A step shows the page from its top (Scope In 3, S1).
- **R6** The taller top gets a phone check, with a fallback (Test notes).
- **R7** Back and Done can land on different people. Accepted as an edge case (Scope In 7).
- **R8** One-step back needs JavaScript; stepping without it has a scenario (Scope In 7, S8, S12).
- **R9** Reload after a step has a scenario (S13); the message being gone gets a test only.
- **R10** S10's title says the result; S5 checks one round only.
- **R11** A clear gap between Done and the next arrow (Scope In 6). Each arrow's label for screen readers names the person it opens.
- **R12** No message when a step fails (Out 7).

Implementation (2026-12-22): Option B, chosen by Human-PM. The main session writes the tests, a Sonnet sub-agent implements against them.

Found while building slice 1 (2026-12-22):

- **T1 A tap on something that is being replaced is dropped.** htmx skips a waiting request when its button has left the page by the time its turn comes. So a second arrow tap, an Add or a remove tapped while a step is still loading does nothing, and neither does a remove tapped while an add is still saving. Nothing is saved wrongly; the parent taps again. Tapping next right after Add works (S11). Only noticeable on a slow connection.

Code review (2026-12-22), round 1, both blocking and fixed:

- **C1 A step could get stuck and fire later.** A remove waiting in the queue lost its form when the reply before it redrew the lists, and htmx then never reached the step behind it: next did nothing, and the view jumped to the next person after a later add. Now a remove tapped while something else is loading is dropped at once, which is what T1 already describes, so nothing gets stuck behind it. Reproduced in a browser on a slowed connection before the fix, gone after it.
- **C2 The name suggestions were not refreshed by a step,** so a new name added for one person was not suggested for the next. They are now part of what a step swaps.
