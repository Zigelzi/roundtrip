# Milestone 20: Added now

**Status:** done · **Branch:** feature/added-now
<!-- Status: draft → red-teamed → in-progress → done -->

## Why
Flow: step 3, Plan what to pack (`../user-flows.md`). On the add view, an item just added only shows up somewhere in the one line of the person's items, among everything they already had. The parent cannot see at a glance what they have added during this visit, so it is easy to add something twice in a different wording ("Swimsuit" and "Swimming suit") or to miss a typo or a wrong quantity. An "Added now" section listing just this visit's adds answers "what did I just put in?" and helps catch duplicates and mistakes while adding.

Second of the three milestones planned for I10 in `../product-notes.md`: (1) the add view with the person's existing items (milestone 19); (2) an "Added now" section (this one); (3) arrows to step between people.

## Scope
- **In:**
  1. The add view gets an "Added now" section between the form and "Already on the list". It lists the items added during this visit, newest first (Q1, Q3). Items in it are left out of "Already on the list".
  2. Each row looks like an item row on the trip page: the name, the quantity as "1 pc" or "2 pcs", and the remove button (R3). Rows are tinted light blue as in C1. Tapping the row does nothing; editing stays on the trip page.
  3. Before the first add, and again after the last row is removed, the section is not shown (Q2, R1).
  4. Each add puts the new item into "Added now" straight away, without the page moving, as adding works today.
  5. The list is drawn by the server from the items added during the visit, carried in the view's address (I10). A reload keeps it, and nothing is kept in JavaScript. Anything in the address that is not one of this person's items on this trip is ignored, and the page still opens (R8).
  6. Opening the add view from the trip page starts with an empty "Added now" (Q8). The phone's back after Done reopens the add view with the list still filled, because it returns to the same visit (R4).
  7. Each row's remove button takes the item off the trip and out of the list, without leaving the add view (Q4). The cursor then goes back to the name field (R2).
  8. Adding and removing keep working with JavaScript turned off, and "Added now" works there too.
  9. An item removed or renamed elsewhere meanwhile drops out of the list or shows its new name (Q5).
- **Out:**
  1. Arrows to step to the previous or next person (milestone 3 of I10).
  2. Editing an item from "Added now" (removing it is in, Q4).
  3. Marking recently added items on the trip page (Q7) or the pack page.
  4. Warning about similar names ("Swimsuit" and "Swimming suit"); today's refusal of an exact name the person already has stays as it is.
  5. Remembering "Added now" across visits, or showing what the other parent added.
  6. Opening the add view from the pack page (step 6, Pack).
  7. Undo after a remove.

## Plan
Two vertical slices, each stopping for a phone check, as the red-team proposed:
1. **The list and the address:** S1 to S7, S11, S12 and S13. Tests first, then the "Added now" section, the ids in the address on both the htmx and the plain-form path, and the filter.
2. **Remove:** S8, S9 and S10. Tests first, then the add view's own remove (R5).
3. **Item numbers never reused** (C3, added after code review round 1): tests first, then a migration that rebuilds the item table with `AUTOINCREMENT`.

## Acceptance conditions (BDD)

### S1: Added items show under "Added now"
- Given the add view for Parent 1 is open and Parent 1 already has "Sunscreen"
- When a parent adds "Towel", then adds "Goggles" with quantity 2
- Then the add view has an "Added now" section
- And it lists "Goggles" with "2 pcs" first
- And it lists "Towel" with "1 pc" second
- And "Already on the list" shows "Sunscreen"
- And "Already on the list" does not show "Towel" or "Goggles"
- And the name field stays in the same place on the screen
- Verification: manual for the name field staying put

### S2: The view opens with nothing added now
- Given Parent 1 has items on the trip
- When a parent opens the add view for Parent 1 from the trip page
- Then there is no "Added now" section

### S3: A reload keeps what was added now
- Given a parent added "Towel" in the add view for Parent 1
- When the page is reloaded
- Then "Added now" still lists "Towel"

### S4: Opening the view again starts afresh
- Given a parent added "Towel" in the add view for Parent 1 and tapped Done
- When they tap Add in Parent 1's heading again
- Then there is no "Added now" section
- And "Already on the list" shows "Towel"

### S5: "Added now" works without JavaScript
- Given JavaScript is turned off
- When a parent adds "Towel", then adds "Goggles" in the add view for Parent 1
- Then "Added now" lists "Goggles" first
- And it lists "Towel" second
- And "Already on the list" does not show either

### S6: A refused add leaves "Added now" as it was
- Given a parent added "Towel" in the add view for Parent 1
- When they add "towel" again
- Then the item is not added
- And a message says Parent 1 already has it
- And "Added now" still lists "Towel" once
- And "Already on the list" does not show "Towel"

### S7: The phone's back still returns to the trip page in one step
- Given a parent opened the add view for Parent 1 from the trip page
- And added three items
- When they use the phone's back
- Then the trip page opens
- Verification: manual

### S8: A parent removes a mistake from "Added now"
- Given a parent added "Towl" and then "Goggles" in the add view for Parent 1
- When they tap remove on "Towl"
- Then "Towl" is no longer among Parent 1's items
- And "Added now" lists only "Goggles"
- And the parent is still on the add view
- And the cursor is in the name field
- Verification: manual for the cursor

### S9: Removing the last row hides "Added now"
- Given a parent added "Towl" in the add view for Parent 1
- When they tap remove on "Towl"
- Then there is no "Added now" section
- And "Already on the list" does not show "Towl"

### S10: Removing works without JavaScript
- Given JavaScript is turned off
- And a parent added "Towl" and then "Goggles" in the add view for Parent 1
- When they tap remove on "Towl"
- Then the parent is on the add view
- And "Added now" lists only "Goggles"
- And "Towl" is no longer among Parent 1's items

### S11: Another person's item never shows under "Added now"
- Given Parent 2 has "Book" on the trip
- When the add view for Parent 1 is opened with an address that lists "Book" as added now
- Then the add view opens
- And there is no "Added now" section

### S12: Changes made elsewhere show on reload
- Given a parent added "Towel" and "Goggles" in the add view for Parent 1
- And the other parent renamed "Towel" to "Beach towel" on the trip page
- And removed "Goggles" on the trip page
- When the add view is reloaded
- Then "Added now" lists "Beach towel"
- And it does not list "Goggles"

### S13: A double-tapped Add lists the item once
- Given the add view for Parent 1 is open with JavaScript turned on
- When a parent taps Add twice quickly for "Towel"
- Then "Added now" lists "Towel" once
- And "Already on the list" does not show "Towel"

## Test notes
- Paths: the htmx path keeps the form as it is so the field keeps focus (19), so ids written into the page when it was drawn go stale after the first add. Each htmx add and remove reads the ids from the current address, which htmx sends with every request, and the reply asks the browser to replace the address with the new one, never to push it (R7). The test for S7 checks that reply automatically; the phone check covers back. Without JavaScript, the ids ride in the address the form posts to, and a successful add or remove redirects to the add view with the new ids.
- S6 without JavaScript: the refused add answers with the full add view, which draws "Added now" from the posted ids and keeps them in the form's address (R11). One test.
- Remove (R5): the trip page's remove replies with the trip page, so the add view gets its own remove for one person on one trip, sharing only the delete underneath. It is a form post, never a link, so opening a page never removes anything (R6). No "return to" parameter, which would invite an open redirect. A remove also takes the id out of the address (R9): the database can give a deleted item's number to a new item, which must not then show as added now.
- The new item's id is needed on every add path, including the double tap that today counts as a success (R10, S13).
- The reply now changes two sections, one of which starts hidden: swap one container that always exists and holds both; the message area stays out of band as today (R13).
- S11 filters by person and by trip. Ids that are not numbers, repeats and deleted items are ignored the same way; one test with a mix is enough. The list is display only, after filtering, so a crafted address shows nothing the page does not already show.
- S1's "page does not move" is inherited from 19/S3 and checked on the phone.

## Open questions
- None open. Q1 to Q8 are settled in the decisions log.

## Decisions log
Settled by the C1 frame on the [adding items canvas](https://claude.ai/artifact/BymzBzoAyT7AggTCE6yjCN) (`AddView.dc.html`), 2026-12-21:
- **Q1 Where "Added now" sits.** Between the form and "Already on the list". Items added now are left out of "Already on the list", so nothing shows twice.
- **Q2 Before the first add.** The section is hidden.
- **Q3 What each entry looks like.** One row per item, newest first, with its name and quantity, tinted light blue.

Human-PM accepted the proposals (2026-12-21):
- **Q4 Remove from "Added now" is in.** C1 has a red × on each row. It is the most direct help with typos and wrong quantities, which the kickoff is about. It reuses the trip page's remove (S8).
- **Q5 Changes made elsewhere.** The server draws the list from the items as they are now, so an item removed or renamed elsewhere drops out or shows its new name.
- **Q6 The phone's back.** Each add replaces the address rather than adding a history step, so back still returns to the trip page in one step (19/Q3, S7). With JavaScript off, back stepping through each add stays accepted (19/Q8).
- **Q7 No tint on the trip page.** C1 tints the new items there too, but Done would have to carry the ids and a reload would drop the tint. A separate small step, not this milestone.
- **Q8 The list starts empty on each visit (S4).** C1 keeps it until the trip page reloads; in the app each Add opens a new page, and keeping it would mean carrying the ids through the trip page (Q7). For milestone 3 (arrows), the ids should stay in the address when stepping between people, so stepping back to a person still shows their adds, as C1 does.

Red-team pass (2026-12-21), Human-PM decisions:
- **R1** The section hides again when its last row is removed (S9).
- **R2** After a remove, the cursor goes back to the name field (S8).
- **R3** Rows use the trip page's item row: name, quantity as "1 pc" or "2 pcs", the 48 px remove button. This also avoids "Goggles ×2" next to a remove ×. Tap-to-edit is left off (Out 2).
- **R4** The phone's back after Done reopens the add view with the list still filled: the same visit, not a bug (Scope In 6).
- **R5** The add view gets its own remove; Q4's "reuses the trip page's remove" now means the same delete underneath (Test notes).
- **R6** Remove without JavaScript is a form post (S10).
- **R7** The htmx path reads the ids from the current address and replaces it (Test notes, S7).
- **R8** Anything in the address that is not this person's item on this trip is ignored (Scope In 5, S11).
- **R9** A remove takes the id out of the address (Test notes).
- **R10** A double-tapped Add lists the item once (S13).
- **R11** A refused add without JavaScript keeps the list (Test notes).
- **R12** Changes made elsewhere have a scenario (S12).
- **R13** One container holds both sections for the swap (Test notes).
- Wording: S1, S5 and S6 sharpened; S1 carries the manual check that the page does not move. Two slices (Plan).

Code review (2026-12-21), round 1:
- **C1 The id list read from the address is capped** at 200, and repeats are checked in constant time, so a crafted address cannot keep the Pi busy. Fixed.
- **C2 S13 covers the JavaScript path only.** Without JavaScript the second tap's page is the one shown: it says Parent 1 already has the item and lists it under "Already on the list". Nothing is saved twice and the message is true; telling a double tap from a real repeat would need the time each item was saved. Accepted by Human-PM.
- **C3 Item numbers are never reused.** SQLite gave a new item the highest number in use plus one, so after the newest item was removed on the trip page, the next item for the same person could take its number and show under "Added now" in an address that still held it. R9 only covered removes from the add view. Fixed by a migration that rebuilds the item table with `AUTOINCREMENT`, keeping every item and its number; dry-run on a copy of the desktop database (86 items, same numbers, quantities and statuses; down half restores the old table). One number removed before the migration runs can still be reused once. Accepted by Human-PM as slice 3.

Code review (2026-12-21), round 2:
- **C4 The cap keeps the newest ids.** The address lists ids oldest first, so capping at the first 200 dropped the newest, the ones a parent may still want to remove. Now the last 200 are read. Fixed.
