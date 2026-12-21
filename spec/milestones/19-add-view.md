# Milestone 19: Add view per person

**Status:** done · **Branch:** feature/add-view
<!-- Status: draft → red-teamed → in-progress → done -->

## Why
Flow: step 3, Plan what to pack (`../user-flows.md`). Adding items on the trip page is janky: the add form sits under each person's list, so the page scrolls after every add, it is not always clear which person an item goes to, and adding several in a row is not snappy. A view for adding to one person, titled with their name, keeps the page still and makes adding in bulk a matter of name, Enter, repeat.

First of the three milestones planned for I10 in `../product-notes.md`: (1) the add view with the person's existing items (this one); (2) an "Added now" section; (3) arrows to step between people.

## Scope
- **In:**
  1. Each person's heading on the trip page gets an Add button that opens the add view for that person. It replaces the add form under each person (Q1). Tapping Add while an item row is open leaves the row unsaved, as leaving the page does today (R9).
  2. The add view is a page of its own, with its own address (R13). From top to bottom: the person's name as the title with a Done button, the name field with the quantity stepper, then the person's items on this trip as one line of names under "Already on the list" (R3, R15). Add is the page's primary button and Done secondary (R16). It offers the same name suggestions as the trip page does today (R7). It has no packing bar (R6).
  3. The name field is focused when the view opens (Q4). If the phone does not raise the keyboard by itself, one tap on the field is accepted (Q6).
  4. Adding an item keeps the parent on the add view, with the field emptied and the quantity back to 1. A new item takes its usual place in the person's list (Q2); the refreshed list is the only sign it went in (Q5).
  5. The same checks as adding today: an empty name, a name the person already has, and the quantity. A message shows right under the name field (R3).
  6. Done and the phone's back both return to the trip page, at that person (Q3).
  7. Adding keeps working with JavaScript turned off (Q8): each add returns to the add view.
- **Out:**
  1. An "Added now" section, or any other note that an add worked (milestone 2 of I10, Q5).
  2. Arrows to step to the previous or next person (milestone 3 of I10).
  3. Opening the add view from the pack page (step 6, Pack).
  4. Editing, removing or packing items from the add view; it is a place to add.
  5. New name suggestions beyond the ones offered today.
  6. Changes to the basics page's own add form (R13).
  7. Making the phone's back skip the add view after Done (Q7).

## Plan
One vertical slice: the add view only works once the trip page's form is gone and the Add button opens it, so splitting it would leave a half-way page to check on the phone.
1. Tests for S1, S2, S3, S5 to S8 and S10's reload, written before the code; existing trip page add tests rewritten to go through the add view.
2. The add view page and its route, the add reply returning to it, the Add button in each person's heading, the trip page's add form and its scroll script removed.
3. Phone check, covering the manual parts of S1, S3, S9 and S10.

## Acceptance conditions (BDD)

### S1: A parent opens the add view for a person
- Given a trip where Parent 1 has "Sunscreen" and "Hat"
- When a parent taps Add in Parent 1's heading
- Then a view opens titled "Parent 1"
- And it has a name field and a quantity stepper above the items
- And it lists "Sunscreen" and "Hat"
- And it suggests the item names offered on the trip page
- And the cursor is in the name field
- Verification: manual for the cursor and the keyboard

### S2: A parent adds an item from the add view
- Given the add view for Parent 1 is open
- When a parent types "Swimsuit", sets the quantity to 2 and adds it
- Then "Swimsuit" with quantity 2 is among Parent 1's items in the view
- And the name field is empty again
- And the quantity is back to 1

### S3: A parent adds several items in a row without the page moving
- Given the add view for Parent 1 is open on a phone
- When a parent types "Towel", presses Enter, types "Goggles" and presses Enter
- Then both "Towel" and "Goggles" are among Parent 1's items
- And the parent is still on the add view
- And the cursor is still in the name field
- And the name field stays in the same place on the screen
- Verification: manual for the cursor, the keyboard and the field staying put

### S4: (merged into S3)

### S5: Done returns to the trip page with the new items
- Given a parent added "Swimsuit" in the add view for Parent 1
- When they tap Done
- Then the trip page opens
- And Parent 1's list shows "Swimsuit"
- And the page shows Parent 1's section, not the top of the page

### S6: A name the person already has is refused
- Given Parent 1 has "Sunscreen" on the trip
- When a parent adds "sunscreen" in the add view for Parent 1
- Then the item is not added
- And a message right under the name field says Parent 1 already has it
- And the typed name stays in the field

### S7: An empty name is refused
- Given the add view for Parent 1 is open
- When a parent adds with an empty name
- Then nothing is added
- And a message right under the name field asks for a name

### S8: A person who does not exist has no add view
- Given a trip
- When someone opens the add view's address for a family member who does not exist
- Then they see "Family member not found"

### S9: The phone's back returns to the trip page in one step
- Given a parent opened the add view for Parent 1 from the trip page
- And added three items
- When they use the phone's back
- Then the trip page opens
- And it shows the three new items
- And it shows Parent 1's section, where the parent left it
- Verification: manual

### S10: Back after Done shows the add view up to date
- Given a parent added "Swimsuit" in the add view for Parent 1 and tapped Done
- When they use the phone's back
- Then the add view for Parent 1 opens again
- And it lists "Swimsuit"
- Verification: manual

## Test notes
- Go tests post the add form as a plain form, which is the no-JavaScript path (Q8): a successful add redirects to the add view, and a refused one answers with the add view and its message. The htmx reply (the list and the emptied form) gets its own test for S2.
- The existing trip page tests that add items through the trip page form are rewritten to use the add view, and one asserts the trip page no longer has an add field under each person (Q1). Size the first slice with that in mind (R14).
- The quantity checks are today's, reused; one test that a quantity below 1 is refused on the add view is enough (R8).
- Each add redraws the person's list, so items the other parent added meanwhile show up too (R11). No scenario.
- S1's suggestions: assert the add view offers the same names as the trip page.
- S5: Done links to the trip page at Parent 1's section; the test checks the link, the phone check checks the landing.
- S10: the add view reloads when the phone restores it from memory, as the trip page does today.

## Open questions
- None open. Q1 to Q8 are settled in the decisions log.

## Decisions log
Human-PM answers to the draft's open questions (2026-12-21):
- **Q1 Add button replaces the add form.** The add form under each person on the trip page goes; the Add button is the only way to add there. The form, and the scroll after each add, are what made the page jump.
- **Q2 New items take their usual place in the list.** No newest-first ordering. An item may land out of sight in a long list; milestone 2's "Added now" section is what answers that.
- **Q3 Done button and the browser's own navigation.** Both return to the trip page, landing on the person. The phone's back must not step back through each add (S9).
- **Q4 Name field focused on open.** The keyboard comes up straight away, as a starting point to check on the phone.

Red-team pass (2026-12-21), Human-PM decisions on its questions:
- **Q5 No "added" note.** The refreshed list is the only feedback, to keep scope small; milestone 2's "Added now" gives better feedback.
- **Q6 One tap is acceptable** if the phone will not raise the keyboard when the view opens.
- **Q7 Simplest behaviour after Done.** Done is a plain link, so the phone's back after Done reopens the add view (S10). It reloads, so it is not an old copy.
- **Q8 Adding works without JavaScript.** A plain add returns to the add view. In that case back steps through each add, which is accepted.

Red-team findings, all accepted by Human-PM as proposed:
- **R1** The plain-form add returns to the add view, not the trip page, and its errors show on the add view (Scope In 7, Q8).
- **R2** Back after Done: settled by Q7 (S10, and the reload in Test notes).
- **R3** The name field sits at the top under the title, and messages show right under it (Scope In 2 and 5, S6, S7).
- **R4** No add feedback beyond the list: settled by Q5.
- **R5** Keyboard on open: settled by Q6.
- **R6** No packing bar on the add view; the trip page's count is fresh on return (Done loads it; back reloads it).
- **R7** The add view keeps today's name suggestions (S1).
- **R8** The quantity checks are covered by reusing today's checks (Test notes).
- **R9** Tapping Add while a row is open leaves it unsaved (Scope In 1).
- **R10** Add sits in the person's heading; S9 lands where the parent left the page.
- **R11** The other parent's adds show after each add (Test notes).
- **R12** Joined outcomes split, Test notes added, S8's wording matches the app, S4 merged into S3.
- **R13** The add view is a page of its own; the basics page's add form is unchanged.
- **R14** The rewrite of existing add tests is part of slice 1 (Test notes).

Found while writing the tests (2026-12-21):
- **T1 S8 reworded.** Who is going on a trip is not stored (`07-trip-participants.md`): every family member has a section on every trip page, so "a member not coming on the trip" cannot be told apart. S8 now covers a member who does not exist, which is what the app can check.
- **T2 01's "add while a row is open" test retired.** It checked the trip page's add form, which is gone (Q1); opening the add view leaves an open row unsaved (R9).

Phone check of slice 1 (2026-12-21), Human-PM's changes:
- **R15 Items as one line.** The add view lists the person's items as the design canvas's C1 frame does: a small "Already on the list" heading and one line of names, "Hat, Shoes ×2", or "Nothing yet.". Not rows like the trip page's list, which made the view read as a second planning page.
- **R16 Add is the primary button, Done secondary.** Adding is what the page is for.
