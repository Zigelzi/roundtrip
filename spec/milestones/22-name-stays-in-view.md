# Milestone 22: The person's name stays in view

**Status:** done · **Branch:** feature/name-stays-in-view
<!-- Status: draft → red-teamed → in-progress → done -->

## Why

Flow: step 3, Plan what to pack, and step 6, Pack (`../user-flows.md`). The lists are longer than a phone screen, so a parent easily loses track of whose list they are looking at. They scroll up and down to check, or add an item to the wrong person.

After this milestone the name of the person whose list is on screen is always visible at the top, on both the trip page and the packing page.

**Assumption to check on the next real trip:** knowing whose list is on screen reduces the scrolling back and forth. It holds if the parents stop scrolling just to check the name, and no item ends up on the wrong person. It does not make moving to another person faster: on the trip page the jump links now scroll away, so that can take more scrolling than today. If that is what we notice, the assumption was only half right. The same goes for Add: it can now be tapped halfway down a list, but Done returns to the start of that person's list (R6).

First of the three milestones planned on 2026-12-30: I11 (this one), I12 and I13 in `../product-notes.md`.

## Scope

- **In:**
  1. On the packing page, a person's name, packed count and progress bar stay at the top while their list is scrolled. When the next person's list reaches the top, their name takes over. A long name is cut to one line, so the row's height never changes (R4).
  2. On the trip page, a person's name, item count and Add button stay at the top in the same way, a long name cut to one line here too.
  3. On both pages the top bar scrolls away with the page: trip name, back arrow, and on the packing page the trip's progress, on the trip page the jump links. The name takes its place, so the list gets more room, not less.
  4. On the packing page the name row is slimmer than today: about 48px instead of about 72px, with the name and count on one line and the progress bar along the bottom edge (frame F17 of the design canvas, `../../docs/design-canvas.md`).
  5. Everything that opens the trip page at a person or an item (jump links, Done on the add view, saving or cancelling an edit) still shows that person or item clear of the fixed name. The exception is a person near the end of the page: see Out 6.
- **Out:**
  1. Adding from the packing page (I12), and moving Add to the end of the list (I13).
  2. The basics page, which keeps its fixed top bar with jump links (Q3).
  3. The add view, which already keeps the name at the top.
  4. A new way to move between people, such as arrows or a menu in the fixed name.
  5. A button back to the top of the page.
  6. Making every person reach the top after a jump. The page cannot scroll past its end, so when the last lists are short, jumping to Family can leave Family mid-screen with the person before them fixed at the top (R1).
  7. Changing where Done on the add view lands. It stays the start of the person's list; revisit in I13 (R6).

## Plan

Two vertical slices, each with its own phone check:

1. The packing page (S1 to S4).
2. The trip page (S5 to S9).

## Acceptance conditions (BDD)

### S1: Parent scrolls a person's list while packing and still sees the name

- Given the packing page shows Parent 1's list, longer than the screen
- When a parent scrolls down the list
- Then "Parent 1" stays at the top of the screen
- And their packed count stays with it
- And their progress bar stays with it
- And the trip's top bar has scrolled away
- Verification: manual

### S2: Parent scrolls on to the next person while packing and sees the name change

- Given the packing page shows everyone
- And "Parent 1" is at the top of the screen
- When a parent scrolls down to Parent 2's list
- Then "Parent 2" is at the top of the screen
- And "Parent 1" is no longer visible
- Verification: manual

### S3: Parent packs an item while scrolled down and the fixed count follows

- Given Parent 1 has 4 items
- And 1 of them is packed
- And 1 of them is prepared
- And the lists below Parent 1's fill the screen
- And a parent has scrolled down, with "Parent 1" at the top of the screen
- When they pack the prepared item
- Then the count beside "Parent 1" shows "2 of 4 packed"
- And "Parent 1" is still at the top of the screen
- Verification: manual for the name staying at the top

### S4: Parent opens the packed part and still sees the name

- Given Parent 1 has more packed items than fit on the screen
- When a parent opens the packed part
- And scrolls through it
- Then "Parent 1" stays at the top of the screen
- And no item is drawn over the name
- Verification: manual

### S5: Parent scrolls a person's list while planning and still sees the name

- Given the trip page shows Parent 1's list, longer than the screen
- When a parent scrolls down the list
- Then "Parent 1" stays at the top of the screen
- And their item count stays with it
- And their Add button stays with it
- And the trip's top bar has scrolled away
- And no item is drawn over the name
- Verification: manual

### S6: Parent adds an item from the fixed name and it goes to that person

- Given a parent has scrolled down the trip page to the middle of Parent 2's list
- When they tap Add at the top of the screen
- Then the add view for Parent 2 opens
- Verification: manual for the scrolling

### S7: Parent jumps to a person and sees their name and first item

- Given the trip page is open at its top
- And Child 1 has items
- And the lists from Child 1 onward are longer than the screen
- When a parent taps "Child 1" among the jump links
- Then "Child 1" is at the top of the screen
- And Child 1's first item is fully visible below it
- Verification: manual

### S8: Parent edits an item while scrolled down and the name stays

- Given a parent has scrolled down the trip page, with "Parent 1" at the top of the screen
- And they are in the middle of a list longer than the screen
- When they open an item for editing
- And save it
- Then "Parent 1" is at the top of the screen the whole time
- And no item is drawn over the name
- Verification: manual

### S9: Parent saves an item with JavaScript turned off and sees it below the name

- Given JavaScript is turned off
- And a parent has opened an item far down Parent 1's list for editing
- When they save it
- Then the trip page opens at that item
- And the item is fully visible below "Parent 1"
- Verification: manual

## Test notes

- A Go test cannot see scrolling, so most scenarios are checked by hand. Go tests cover what the server sends: the count in S3, and Add leading to the right person in S6. The main session also measures the positions in a headless browser at phone size before each phone check (`../../docs/visual-debugging.md`).
- **What is fixed (R3).** A fixed element only stays within its parent. On the packing page it is the outer element of the name row (`PackMemberHead`), which holds the bar and is also what a tap replaces, so S3 follows. On the trip page it is the `<h2>` in `MemberItemList`, whose parent spans the whole list.
- **Keeping rows behind the name (R2).** Each fixed name needs its own white background and a stacking order above its rows, during plain scrolling too: trip rows have transition names, and the packed part's chevron is rotated, and both would otherwise be drawn over it. The section's own background is removed during an edit, so the name cannot rely on it. On the trip page the name also needs a transition name, unique on the page and different from its section's.
- **Distances for jumping (R4).** `anchorClass` is shared with the basics page, which keeps its taller top bar. The trip page needs its own: none for a person, and the name row's height plus a little room for an item.
- **Also check by hand (R1, R7):** Done, including for Family; Cancel with JavaScript turned off; the packing page narrowed to one person; a jump on the basics page, which must be unchanged. On an iPhone, whether the name stays visible while typing in an open item.
- **Tidy with the change (R9):** `sticky` in `app_layout_test.go` really means "the link is in the header", so rename it. Update the comments that describe a sticky top bar on these two pages (`trip_page.templ`, `pack_page.templ`, `shared.templ`, `helpers_test.go`).

## Open questions

- None open. Q1 to Q3 are settled in the decisions log.

## Decisions log

Decided before the milestone (I11, 2026-12-30):

- On the packing page the name takes the place of the top bar, rather than sitting under a fixed one, which would cost about 40px of list.
- On the trip page the jump links scroll away with the top bar. They are little used, mostly on first arriving at the page.

Human-PM answers to the draft's open questions (2026-12-30):

- **Q1 The trip's progress and its "Everything is packed" note may scroll away on the packing page.** The person's own "All packed." still shows in their list.
- **Q2 Add stays in the fixed row on the trip page** until I13 moves it. The row is about 70px high instead of about 45px, against about 117px for today's top bar.
- **Q3 The basics page is left as it is.**

Red-team pass (2026-12-30), all accepted by Human-PM as proposed:

- **R1** Jumping to someone near the end of the page can leave another person's name at the top. Accepted rather than adding a large blank area after the last list (Out 6); checked on the phone with Family.
- **R2** The fixed name needs its own background and a place above its rows (S4, S5, Test notes).
- **R3** The fixed element is named for each page (Test notes).
- **R4** Long names are cut to one line (Scope In 1 and 2).
- **R5** The slimmer packing row has a size (Scope In 4).
- **R6** Add from mid-list does not return to mid-list. Left as it is until I13 (Why, Out 7).
- **R7** Done, Cancel, the narrowed packing page and the basics page are checked by hand, without new scenarios (Test notes).
- **R8** S1, S3, S5, S7 and S8 reworded: one result per line, and missing starting conditions added.
- **R9** Test label and comments updated with the change (Test notes). For the trip and packing pages this milestone reverses 09/S4, the back button staying in view while scrolling, and for the packing page 05/Q3, the trip name and progress staying at the top.

Phone checks (2026-12-30): both slices accepted by Human-PM. The Family jump of R1 feels fine in practice, so nothing is added after the last list.

Code review (2026-12-30), round 1: no findings.
