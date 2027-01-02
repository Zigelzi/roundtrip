# Milestone 25: One row of person tabs on three pages

**Status:** done · **Branch:** feature/person-tabs
<!-- Status: draft → red-teamed → in-progress → done -->

## Why

Flow: step 1, Define the basics, step 3, Plan what to pack, and step 6, Pack everything (`../user-flows.md`). A parent usually plans one person at a time, but the trip and basics pages always show everyone: their jump links go to where a list starts, with the others still around it. The packing page can narrow to one person, with a grid that takes two rows and would take a third with one more person. After this milestone all three pages narrow the same way, with one row of tabs.

## Decided before this spec

Compared on the design canvas: the old grid (three across), a compact grid (four across), an underlined row that scrolls, and circles with initials. The scrolling row was then tried as a throwaway on the packing page and on a phone. The prototypes and the spike branch are removed; what was learned:

- One sideways-scrolling row was chosen over a grid. Seeing everyone's packing progress at once is not needed: a parent rarely checks who is furthest behind.
- The row scrolls and feels good. With only the scrolling, it was not clear there were more tabs; a half tab cut off at the edge plus a shade fixed that.
- "Everyone" is the default, and a chosen person carries from the trip page to packing.

The spike is a reference for the look and the scroll behaviour. It is not merged.

## Scope

"Person" includes the Family bucket.

- **In:**
  1. The trip, packing and basics pages have the same row of tabs: "Everyone", each family member, then "Family", the order of the sections (Q2). It replaces the jump links on the trip and basics pages and the grid on the packing page.
  2. Choosing a person shows only their section. "Everyone" shows all sections, as today.
  3. Packing tabs keep their count ("4/18"), its finished look, and the dimmed look for a person with nothing. Trip and basics tabs show the name only.
  4. About four and a half tabs fit the width of a phone, so a further tab is visibly cut off. A shade marks each side that has more tabs.
  5. The current tab is in view when a page opens. After an in-page change such as ticking an item, the row stays where the parent left it, even if that puts the current tab off screen (R6).
  6. The chosen person is kept while working: after editing, removing or adding an item or a basic, after Done on the add view, and when moving between the trip page and packing. After stepping to another person in the add view, Done shows the person stepped to (R1). This also covers opening a row, cancelling, a refused save or add, and the links that lead to packing, back to the trip page and to adding items.
  7. The basics page scrolls like the trip and packing pages: its top bar and tabs scroll away, and the name of the person on screen stays at the top (Q4). A saved or cancelled row lands just below that name (R7).
  8. When narrowed, a page that would jump to the person's section opens at its top instead, so the tabs are in view. Jumps to a single row are kept (R5).
  9. The packing button counts the whole trip, also when narrowed (R10).
  10. A trip with no items shows no tabs on the packing page, and its links still keep the person (R9).
- **Out:**
  1. Swiping the list itself to move between people.
  2. Adding or removing family members.
  3. Any change to the add view's layout, or to what the sections contain.
  4. Remembering the chosen person after leaving for the trips page.
  5. The order of the sections under "Everyone".
  6. Keeping the person over the phone's back. Back shows the page as it was chosen there, even after stepping or choosing another person since (R8).

## Plan

Three vertical slices, one per page, each ending with a phone check:

1. Packing page: the shared tab row (S10, S11, S22, S23).
2. Trip page, including moving to and from packing and the add view (S1, S2, S4 to S8, S12, S14 to S16, S25, S27 to S29).
3. Basics page, including its new scrolling (S3, S9, S13, S17 to S21, S24, S26).

## Acceptance conditions (BDD)

### S1: Parent narrows the trip page to one person

- Given Parent 1 and Parent 2 both have items on a trip
- And a parent has opened its trip page
- When they choose Parent 1
- Then only Parent 1's section is shown
- And Parent 1's tab is marked as the current one

### S2: Parent sees everyone by default

- Given a trip with items
- When a parent opens its trip page
- Then every person's section is shown
- And "Everyone" is the current tab

### S3: Parent sees the same tabs on all three pages

- Given the family has a Family bucket and four members
- And a trip has items
- When a parent looks at the tabs on the trip, packing and basics pages
- Then each page shows "Everyone", the four members and "Family", in that order
- And the packing page's tabs show counts
- And the other pages' tabs show no counts

### S4: Parent saves a changed item and stays on the same person

- Given a parent is viewing only Parent 1 on the trip page
- And they have opened one of the items
- When they change its quantity and save
- Then the page still shows only Parent 1

### S5: Parent adds an item and returns to the same person

- Given a parent is viewing only Parent 1 on the trip page
- And they have added "Towel" in the add view
- When they tap Done
- Then the trip page shows only Parent 1
- And "Towel" is on the list
- And the page opens at its top

### S6: Parent returns to Everyone after adding from Everyone

- Given a parent is viewing everyone on the trip page
- And they have added an item for Parent 2 in the add view
- When they tap Done
- Then the trip page shows everyone
- And it opens at Parent 2's section

### S7: Parent continues to packing on the same person

- Given a parent is viewing only Parent 1 on the trip page
- When they tap the packing button
- Then the packing page shows only Parent 1

### S8: Parent goes back from packing to the same person

- Given a parent is viewing only Parent 2 on the packing page
- When they tap the back arrow
- Then the trip page shows only Parent 2

### S9: Parent saves a changed basic and stays on the same person

- Given a parent is viewing only Child 1 on the basics page
- And they have opened one of the basics
- When they change it and save
- Then the page still shows only Child 1

### S10: Parent notices there are more tabs than fit

- Given more tabs than fit the width of the phone
- When a parent opens the page
- Then the last visible tab is cut in half
- And the right side of the row is shaded
- And the left side is not shaded
- Verification: manual

### S11: Parent opens a page and finds the current tab in view

- Given a parent chose the last person in the row
- When the page opens
- Then that person's tab is on the screen
- Verification: manual

### S12: Parent steps to another person while adding and returns to them

- Given a parent is viewing only Parent 1 on the trip page
- And they have opened the add view
- And they have stepped to Parent 2
- And they have added "Towel"
- When they tap Done
- Then the trip page shows only Parent 2
- And "Towel" is on the list

### S13: Parent scrolls a long list of basics and still sees the name

- Given the basics page shows Parent 1's basics, longer than the screen
- When a parent scrolls down the list
- Then "Parent 1" stays at the top of the screen
- And the top bar and tabs have scrolled away
- Verification: manual

### S14: Parent cancels an item edit and stays on the same person

- Given a parent is viewing only Parent 1 on the trip page
- And they have opened one of the items
- When they cancel
- Then the page still shows only Parent 1

### S15: Parent removes an item and stays on the same person

- Given a parent is viewing only Parent 1 on the trip page
- When they remove an item
- Then the page still shows only Parent 1
- And the packing button still leads to only Parent 1

### S16: Parent's item save is refused and they stay on the same person

- Given a parent is viewing only Parent 1 on the trip page
- And they have opened one of the items
- When they save it with a name already on Parent 1's list
- Then the reason is shown
- And the page still shows only Parent 1

### S17: Parent adds a basic and stays on the same person

- Given a parent is viewing only Child 1 on the basics page
- When they add a basic
- Then the page still shows only Child 1

### S18: Parent removes a basic and stays on the same person

- Given a parent is viewing only Child 1 on the basics page
- When they remove a basic
- Then the page still shows only Child 1

### S19: Parent cancels a basic edit and stays on the same person

- Given a parent is viewing only Child 1 on the basics page
- And they have opened one of the basics
- When they cancel
- Then the page still shows only Child 1

### S20: Parent's new basic is refused and they stay on the same person

- Given a parent is viewing only Child 1 on the basics page
- When they add a basic that Child 1 already has
- Then the reason is shown
- And the page still shows only Child 1

### S21: Parent removes a basic the other parent already removed and stays on the same person

- Given a parent is viewing only Child 1 on the basics page
- And the other parent has removed one of the basics
- When this parent removes the same basic
- Then the page still shows only Child 1

### S22: Parent swipes to the last tab and sees there is nothing more

- Given more tabs than fit the width of the phone
- When a parent swipes the row to its end
- Then the right side of the row is not shaded
- And the left side is shaded
- Verification: manual

### S23: Parent ticks an item and the row stays where they left it

- Given a parent has swiped the row away from the current tab
- When they tick an item
- Then the row stays where they left it
- Verification: manual

### S24: Parent sees a changed basic land below the name

- Given a parent has opened a basic far down a long list
- When they save it
- Then the basic is fully visible below the person's name
- Verification: manual

### S25: Parent goes back to seeing everyone

- Given a parent is viewing only Parent 1 on the trip page
- When they choose "Everyone"
- Then every person's section is shown

### S26: Parent narrows the basics page to one person

- Given Child 1 and Parent 1 both have basics
- And a parent has opened the basics page
- When they choose Child 1
- Then only Child 1's section is shown
- And Child 1's tab is marked as the current one

### S27: Parent chooses a person with nothing on the list

- Given Child 1 has no items on a trip
- And a parent has opened its trip page
- When they choose Child 1
- Then only Child 1's section is shown
- And items can be added for Child 1 from it

### S28: Parent follows a link to a person who does not exist

- Given a link that names nobody in the family
- When a parent opens it
- Then everyone is shown

### S29: Parent opens packing for a trip with no items

- Given a trip with no items
- And a parent is viewing only Parent 1 on its trip page
- When they open packing
- Then no tabs are shown
- And the back arrow still leads to only Parent 1

## Test notes

- The chosen person is in the page's address, as on the packing page today, so a server test can check it. An address naming no known person shows everyone.
- **Every address the trip page writes carries the person** (R2, R3): opening a row, cancel, save, remove, the refused save, the Add row, the packing button, and the packing bar re-sent after a remove. A form sent with GET needs the person as a hidden field, because the browser drops the query in its address. The add view needs to know it was opened from a narrowed trip page.
- **The same for basics** (R4): opening a row, cancel, add, save, remove, refused add, refused save, and the reply for a basic that is already gone.
- The tests for S4, S14 to S21 run with JavaScript on and off. A refused basic save has no scenario of its own; test it alongside S20.
- Choosing a person on the packing page is already covered by the existing packing filter tests, which should keep passing apart from any that expect Family second in the row. Tests that rely on jump links change with slices 2 and 3.
- The row works as plain links without JavaScript. The script only places the scroll and shows the shades.

## Open questions

- None open. Q1 to Q5 are settled in the decisions log.

## Decisions log

Human-PM answers to the draft's open questions (2027-01-02):

- **Q1 The phone's back steps through the chosen tabs.** Acceptable as it is.
- **Q2 One order on all pages: "Everyone", the family members, then "Family",** the same as the order of the sections. This moves Family from second to last in the packing page's row, reversing the order chosen in 03, where the row could not scroll.
- **Q3 Choosing a tab while a row is open for editing drops the unsaved edit.** The loss is minor, so a mistap costs little.
- **Q4 The basics page scrolls like the trip and packing pages.** This adds scope, accepted for this milestone. It reverses 22/Q3.
- **R1 Done shows the person now shown in the add view** when the page was narrowed, as on the packing page (23).

Red-team pass (2027-01-02), R2 to R12 all accepted by Human-PM as proposed:

- **R2** Opening a row, cancel and a refused save keep the person on the trip page (S14, S16).
- **R3** The packing button keeps the person after a remove (S15).
- **R4** The basics page keeps the person on every reply, including for a basic already removed (S17 to S21).
- **R5** A narrowed page opens at its top instead of at the person's section (Scope In 8).
- **R6** The row stays where the parent left it. The current tab is brought into view only when a page opens (S11, S23).
- **R7** On basics, a saved or cancelled row lands below the name (S24).
- **R8** The phone's back is left as it is (Scope Out 6).
- **R9** No tabs on packing for a trip with no items (S29).
- **R10** The packing button counts the whole trip (Scope In 9).
- **R11** Scenarios added for the gaps (S25 to S29).
- **R12** Scenarios rewritten to one condition per line, and split where the actions differ.
- **Scope:** the basics page stays in this milestone, as its own slice.

During implementation (2027-01-02):

- **Q5 A row that was scrolled partly under the name before saving or cancelling may close out of sight.** Left as it is, on the trip page too. The normal flow lands below the name (R7, S24); only a parent who scrolls the open row under the name first has to scroll back up.
