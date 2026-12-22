# Domain model

Shared entities across milestones. One definition per entity; milestone specs link here.

- Family member: either one of the 4 fixed people in the family (two adults and two young children, in that seed order), or the Family bucket, one further row meaning "the whole family, not a person" (see `milestones/03-family-items.md`). The four people are seeded, not editable, and separate from app users (children own items but never log in). The repository is public, so the migration seeds placeholder names for the people and the real ones come from `FAMILY_NAMES` at startup (see `.env.example`); the bucket's name, "Family", is fixed and is not one of the names `FAMILY_NAMES` supplies. Each member has a role, `parent`, `child` or `bucket` (the `role` column, since milestone 17), and code finds the children and the bucket by role, never by id.
- Attendee: a family member who is going on a trip. Parents choose the attendees from the family's people when they create a trip; the Family bucket is not a person, so it is never one. Attendees are not stored yet: the choice only decides which basics are copied to the new trip (see Basic item), and afterwards the app cannot tell an attendee from a family member who stays home. Pages that go through "everyone" on a trip therefore go through all family members. Older specs call attendees "participants" or "who is going".
- Trip: destination, departure date, duration in days. The return date is derived, not stored: departure + duration − 1 (the departure day counts).
- Item: one thing taken on a trip by a family member, either a person or the Family bucket: trip + owner + name + quantity, plus where it is in its lifecycle (see below). Reuse across trips is by name. An item's number (`id`) is never reused, even after the newest item is removed (`AUTOINCREMENT`, since milestone 20), so a number kept in an address, such as the add view's "Added now" list, always means the same item or none.
- Basic item: one of the items every new trip starts with (see `milestones/04-trip-basics.md`, edited in the app since `milestones/06-edit-basics.md`): owner (a person or the Family bucket, by id, never by name) + position within the owner's list + name + quantity as so many per day plus a fixed number. A basic with nothing a day is a fixed-quantity basic (shoes: 2). Names are unique per owner, ignoring capitalisation (`name_key`, a unique index), the same rule as items on a trip. Stored in the `basic_item` table, seeded by a migration; parents then change, add and remove basics on the basics page. Creating a trip copies the basics of the people going into the trip as ordinary items (the Family bucket's only when both children are going; the choice of who is going is not stored, see `milestones/07-trip-participants.md`), with quantity per day x trip days + fixed; after that the item has no link back to its basic, so changing the basics never changes an existing trip. The app is the source of truth for the basics; `activity-catalogue.md`'s Basics section is a historical record from 2026-09-25.
- Recently added items: the items added for one person during the current visit to the add view, newest first. The add view shows them under the heading "Added now". Use "recently added" for the concept and "Added now" only for that heading. It is not a time limit or an item status, and nothing is stored: the visit's item numbers are carried in the page's address (see `milestones/20-added-now.md`).

## Item lifecycle

The item in real life goes through a defined lifecycle. It is planned, then either we already have it or we don't and it has to be bought. Everything converges on `Prepared`, the pile where the trip's things are gathered (step 3 in [`user-flows.md`](user-flows.md)), and is packed from there. A bought item joins the pile like any other; it does not go from the grocery bag straight into the duffel bag.

```mermaid
stateDiagram-v2
    direction LR
    planned : Planned
    prepared : Prepared
    needs : Needs to be bought
    bought : Bought
    packed : Packed

    [*] --> planned : added to a trip
    planned --> prepared : we have it, into the pile
    planned --> needs : we don't have it
    needs --> bought : someone buys it
    bought --> prepared : into the pile with everything else
    prepared --> packed : into the bag
    packed --> prepared : taken back out
    prepared --> planned : not on the pile after all
```

`Needs to be bought → Bought` is a detour off the main line, not a second route to the bag. Only `Prepared` leads to `Packed`.

### Undoing a step

Items come back out of the bag, and an unpacked item always returns to `Prepared`: it is back in the pile, not back to being an open question. Because every packed item came from `Prepared`, undoing is unambiguous.

A prepared item can also go back to `Planned`, when it was marked by mistake or turns out not to be on the pile. That is unambiguous only while `Planned` is the one way into `Prepared`. Once `Bought` leads there too, the status alone does not say whether a prepared item should go back to `Planned` or to `Bought`; the needs-buying milestone has to decide.

What the lifecycle does not keep is *why* an item is in the pile. The moment a bought item moves to `Prepared`, the fact that it was bought for this trip is gone. If the post-trip review wants "what did we have to buy", that has to be recorded separately, and it is not recoverable from the status, whichever option below is chosen.

### How this is stored

**One status field per item**, walking the diagram above: `planned` → `prepared` → `packed`, with the `needs_buying` → `bought` detour off `planned`. The diagram is the schema.

- Nothing contradictory is representable: an item cannot be packed while we don't own it.
- Undoing is a plain transition back (`packed` → `prepared`, `prepared` → `planned`), not a restore from history, because every packed item came from the same place.

The alternative considered was a separate `packed` yes/no flag alongside an availability status. It was rejected once the lifecycle converged on `Prepared`: a second field earns its keep only when unpacking has more than one possible destination, which it does not.

Milestone 02 (`milestones/02-pack-items.md`) built `planned` ⇄ `packed`, and milestone 08 (`milestones/08-gather-and-pack.md`) put `prepared` between them: an item goes `planned` → `prepared` → `packed`, and an unpacked item returns to `prepared`. A prepared item can be taken back to `planned` (08 slice 3). Each step only moves an item that is in the state the step starts from (08 Scope 6). `needs_buying` and `bought` arrive in a later milestone.
