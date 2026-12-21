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

## Built ideas

- **I1 Editable basics per person.** Review and tune each person's basics once (add, remove, change quantities) instead of correcting the same rows on every trip ([A10](../activity-catalogue.md#open-items)). Serves step 1. The post-trip review (I2) changes the same basics. **Built in 06.**
- **I7 Choose who comes on a trip.** Only the people going get items, so the list holds nobody who stays home. Serves step 3. **Built in 07.**
- **I8 Prepared state.** An item can be marked as in the pile before it is packed, so what has been gathered is no longer kept in our heads. Serves step 4. **Built in 08.**
- **I9 Packed items stay under each person.** A person's packed and unpacked items are shown together, so checking one bag means looking in one place. Serves step 6. **Built in 08.**
