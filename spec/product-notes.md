# Product notes: why steps feel the way they do, and ideas

Reference for sessions working on Roundtrip. [`user-flows.md`](user-flows.md) is Human-PM's: the flow, the success measures and the current rating of each step. This file holds the detail behind those ratings and the ideas for improving them. Agents keep it up to date; Human-PM reads it when deciding what to build next.

What is built is not restated here: each milestone's Status line in `milestones/` is the record. When a milestone addresses an observation below, tick it, add what addressed it by name and idea number, for example "Addressed by editable basics (I1)", and move it to the [archive](archive/product-notes.md) together with the idea (an improvement built without an idea gets a number there). An observation only partly addressed stays here, unticked. Judging whether a fix worked is left to Human-PM's next rating.

## Observations per step

A shortlist of problems and ideas, one short line each, under the step it belongs to. Step numbers are those of `user-flows.md` (see the renumbering rule in [`README.md`](README.md#flow-steps)).

### Step 1 - Define the basics

- [ ] Some items daily count is incorrect or hard to represent. For example in longer trips I'd want 1 T-shirt for 2 days without making adding the counts too complicated.

### Step 2 - Plan activities

- [ ] Not built: I can't pick activities, so their items are added by hand.

### Step 3 - Plan what to pack

- [ ] Most of the editing is correcting the basics (step 1). Partly addressed by editable basics (I1) and choosing who comes on a trip (I7).

### Step 4 - Gather items

- [ ] The other parent may see an out-of-date list of what is gathered and prepared, so we aren't both sure what is already in the pile. Same cause as the out-of-date packed list in step 6: a page shows what was true when it loaded.

### Step 5 - Review what is missing

- [ ] Not built.

### Step 6 - Pack

- [ ] The long list is tiring to review.
- [ ] Things to pack turn up while gathering and packing, and each one means a trip to the plan page and back. The add view (I10) could open from the pack page too. Planned as I12.
- [ ] The lists are long, and it is easy to forget whose list is on screen while scrolling. Planned as I11.
- [ ] Other parent views stale list of packed items and thinks something isn't packed and then gets surprised that everything in that category is packed when they pack something (fresh data is fetched).

### After the trip

- [ ] Not built.

## Learning from use

- 2026-10-10: milestone 02 moved packed items into one collapsed section at the end of the page, so that what is left to pack shrinks as packing goes on. That serves "what is left?" but works against a second job that showed up in real use, "is this person's bag right?", which needs a person's packed items next to their unpacked ones. Addressed by keeping packed items under each person (I9).
- Each person packs their own bag, so the packing page's person filter already matches how we pack.

## Ideas for keeping a growing list manageable

The number of items grows with every activity and trip. What limits the app is our attention on a phone screen, not the data. Milestone 05 made long lists easier to move through. Beyond that, the lever is showing fewer things that need attention, not showing more of them.

Ideas are numbered `I1`, `I2`, ... and the numbers are stable (never renumber; a dropped idea keeps its number and says so). Not decided or scheduled unless marked. Only open ideas are listed here: once a milestone builds an idea, it moves to [`archive/product-notes.md`](archive/product-notes.md) (I1, I7, I8, I9 and I10 are there). A new idea takes the next number free across both files.

- **I2 Post-trip review by exception.** Assume everything was useful and only ask "what did you not use?" and "what was missing?". This keeps the review to a couple of minutes, and it is what shrinks the list over time instead of only growing it. Its answers adjust the basics (step 1), so it needed I1 first.
- **I3 Kits.** One row that stands for a set of things packed together (toiletry bag, nappy bag), checked when the kit is restocked rather than on every trip. We already keep some kits, but not everything is in one. Changes what an item is, so it is a larger change.
- **I4 Group by where things are gathered.** Order a list by where in the house things are picked up (bathroom, wardrobe, storage room), as grocery apps order by store aisle, rather than by category. Serves step 4. Weigh against categories (I6): categories help check, locations help gather.
- **I5 Essentials check.** A short "don't leave without" list (ID, medicine, chargers) kept apart from the bulk. Low priority, since we rarely forget things.
- **I6 Categories as lists within the list.** Group each person's items into categories (outdoor, hygiene, sports, general), as the old Notion page did, so a whole category can be checked as packed and correct in one go. Fewer things to review at once, which helps steps 1 and 3. Wanted since milestone 04. Open questions from the 2026-10-11 codebase audit: a fixed list or editable by the parents; is the packed part grouped too; can a whole category be packed in one tap; what category existing items and basics get.
- **I11 The person's name stays in view.** While a person's list is scrolled, their name is fixed at the top. On the packing page it takes the place of the trip bar, which scrolls away, so the list gets slightly more room than today (design canvas F17, chosen 2026-12-30 over keeping the name under a fixed trip bar, which costs about 40px of list). The same on the trip page, where the jump links scroll away with the top bar: they are little used, mostly on first arriving at the page (decided 2026-12-30). Serves steps 3 and 6. **First of three milestones, order below.**
- **I12 Add from the packing page.** An "Add an item" row at the end of each person's list opens the add view (canvas F13, chosen over the person's heading, which starts at the top while the new item lands at the end, and the top bar, which does not know the person in the Everyone view). Decided 2026-12-30: the parent stays on the add view until Done; Done returns to the packing page at the new item; if they stepped to another person, Done shows that person's list. Serves step 6. **Second.**
- **I13 Add at the end of the list on the trip page.** The same row as I12 on the trip page, replacing the heading's Add button, so adding works the same way on both pages (decided 2026-12-30). Serves step 3. **Third.**

## Direction after milestone 18 (2026-12-21)

Three objectives, in Human-PM's priority order. Not milestones yet: each becomes one or more once chosen and scoped (one user goal per milestone, see [`README.md`](README.md#starting-a-milestone)).

1. **Use Roundtrip outside the home network, for our family.**
   - Pain: the Pi is reached by an internal IP that has to be remembered or bookmarked, and it stops answering when the phone switches access point (walking between floors), which makes packing and following up cumbersome.
   - Outside the home matters less: packing on the way back and planning a trip away from home are real but rare.
   - Direction: users and login, and a public deploy on the Pi, for example `roundtrip.tiumo.fi` next to go-tiimit. Milestone 18's hard rule applies: no nginx route to Roundtrip before login works ([18/R14](milestones/18-pi-deploy.md)). go-tiimit's login (username and password, invite links, first user from settings) can be ported rather than designed anew.
   - 2026-12-21: go-tiimit at `tiumo.fi` has not shown the same timeouts when switching access point, so the public domain likely fixes the drops at home too. Unconfirmed cause: the upstairs access point may hand out a different address range, which the Pi's firewall (home network only, 18/R1) would block. Tailscale is ruled out by Human-PM.
2. **Make planning and packing smoother.** The observations from the 6-day trip (2026-12-21) are filed under steps 1, 2, 3 and 6 [above](#observations-per-step). Likely three milestones, in order of how quickly each gives feedback: quick adding on the plan page (step 3; built in milestones 19 to 21, I10), adding from the pack page (step 6; planned 2026-12-30 as I11, I12 and I13, in that order), activities (step 2).
3. **Release to a few friends as internal testers.** Needs a basic onboarding flow: (1) admin invites a user, (2) the user creates an account, (3) sets up their family members, (4) sets up the basics and activity templates, (5) creates the first trip (value moment 1), (6) packs it (value moment 2, the primary one). The least important of the three, but required before opening the app to anyone else. It is the multi-family milestone that `CLAUDE.md` says must exist before family ids or per-family data are built.

Order decided 2026-12-21: the two small improvements (quick adding on the plan page, then adding from the pack page) come first, then objective 1 (login and the public domain), then activities, then objective 3.
