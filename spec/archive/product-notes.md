# Product notes archive: what is done

Observations and ideas from [`../product-notes.md`](../product-notes.md) that a milestone has addressed, moved here at merge (step 7 of [`../constitution.md`](../constitution.md)) so that file holds only what is still open. Idea numbers are unchanged, and a new idea takes the next number free across both files. Each idea names the milestone that built it; that milestone's spec in [`../milestones/`](../milestones/) is the record of what was built.

## Addressed observations

### Step 1 - Define the basics

- [x] Basics are fixed in the app and can't be reviewed or tuned ([A10](../activity-catalogue.md#open-items)). Addressed by editable basics (I1).

### Step 3 - Plan what to pack

- [x] Adding an item feels janky, as the jump to scroll position feels off. Addressed by the add view per person (I10, part 1 built in 19): adding happens on a page of its own, so the trip page no longer scrolls.
- [x] Unclear which person I'm adding an item to. Addressed by the add view per person (I10, part 1 built in 19), titled with their name.
- [x] Adding several items in a row isn't snappy. Addressed by the add view per person (I10): name, Enter, repeat (part 1, built in 19), and "Added now" listing this visit's adds with a remove on each (part 2, built in 20).

### Step 4 - Gather items

- [x] No "prepared" state between packed and not packed, so what's already in the pile is kept in our heads. Addressed by the prepared state (I8).

### Step 6 - Pack

- [x] Packed items move to one section at the end, so checking a person's bag means looking in two places. Addressed by keeping packed items under each person (I9).
- [x] The lists are long, and it is easy to forget whose list is on screen while scrolling. Addressed by the person's name staying in view (I11, built in 22).
- [x] Things to pack turn up while gathering and packing, and each one means a trip to the plan page and back. Addressed by adding from the packing page (I12, built in 23).

## Built ideas

- **I1 Editable basics per person.** Review and tune each person's basics once (add, remove, change quantities) instead of correcting the same rows on every trip ([A10](../activity-catalogue.md#open-items)). Serves step 1. The post-trip review (I2) changes the same basics. **Built in 06.**
- **I7 Choose who comes on a trip.** Only the people going get items, so the list holds nobody who stays home. Serves step 3. **Built in 07.**
- **I8 Prepared state.** An item can be marked as in the pile before it is packed, so what has been gathered is no longer kept in our heads. Serves step 4. **Built in 08.**
- **I9 Packed items stay under each person.** A person's packed and unpacked items are shown together, so checking one bag means looking in one place. Serves step 6. **Built in 08.**
- **I10 Add view per person.** Tap Add on a person to open a full-screen view for adding to them: the person's name as its title, arrows to step to the previous or next person, a name field with the quantity stepper, and the items added so far. Nothing on the page jumps while adding, it is always clear who items go to, and adding several in a row is name, Enter, repeat. Serves step 3, and the same view could open from the pack page for things found while packing (step 6). Chosen by Human-PM on 2026-12-21: option C1 on the [adding items canvas](https://claude.ai/artifact/BymzBzoAyT7AggTCE6yjCN), over a form at the top of each person (A), one add field in the header (B), tabs with one list (C2) and suggestions from others' items (C3). Planned as three milestones, each building on the last: (1) the add view with the person's existing items; (2) an "Added now" section, drawn by the server from the ids of items added during the visit, carried in the view's address, so no list is kept in JavaScript; (3) arrows to step between people. 2 and 3 may merge if they turn out small. **Built in 19, 20 (with a remove on each "Added now" row, which C1 showed) and 21 (the arrows go around instead of stopping at the ends).** Opening it from the pack page is I12.
- **I11 The person's name stays in view.** While a person's list is scrolled, their name is fixed at the top. On the packing page it takes the place of the trip bar, which scrolls away, so the list gets slightly more room than today (design canvas F17, chosen 2026-12-30 over keeping the name under a fixed trip bar, which costs about 40px of list). The same on the trip page, where the jump links scroll away with the top bar: they are little used, mostly on first arriving at the page (decided 2026-12-30). Serves steps 3 and 6. Built in milestone 22; the basics page was left as it is (22/Q3). To watch on the next real trip: whether scrolling back and forth drops, and whether reaching another person's list takes more scrolling now that the jump links scroll away.
- **I12 Add from the packing page.** An "Add an item" row at the end of each person's list opens the add view (canvas F13, chosen over the person's heading, which starts at the top while the new item lands at the end, and the top bar, which does not know the person in the Everyone view). Decided 2026-12-30: the parent stays on the add view until Done; Done returns to the packing page at the section of the person now shown (changed from "at the new item" on 2026-12-31, 23/R1). Serves step 6. **Built in 23.** To watch on the next real trip: whether we stop opening the trip page while packing just to add something, whether a typed name gets lost by tapping Done (23/R6), and whether scrolling down to the new item is annoying (23/R1).
- **I13 Add at the end of the list on the trip page.** The same row as I12 on the trip page, replacing the heading's Add button, so adding works the same way on both pages (decided 2026-12-30). Serves step 3. **Built in 24.** To watch on the next real trip: whether scrolling to the end of a long list to add one thing is a nuisance, now that Add is no longer always in view.
