# User flows - What users do in Roundtrip

Roundtrip will be used by our family and should be built fully to our family, without any need for multi-tenancy, minimal configuration, only minimal login ideally with Google account.

Our family includes two adults and two young children. The two adults are the ones preparing and packing together, so this is two player collaboration app.

## High level flow

1. Define the basics. Done once before any trip, then adjusted after trips.
2. Plan what activites we're doing on the trip.
3. Plan what to pack based on that.
4. Gather the items to one place (e.g on top of bed).
5. Review if something is missing and needs to be bought.
6. Pack everything after confirming everything is available.

After the trip I'd want to review what is useful and which were not to remove unuseful items from the future packing list. This is to optimize the packing in the future. I don't do this because it's too time consuming and hard to maintain with current tools.

So the flow is a loop, not a line: the basics are set up once, every trip starts from them, and the review after a trip adjusts them for the next one. Previously the basics lived in a Notion page split into categories (outdoor, hygiene, sports, general).

```mermaid
flowchart LR
  B["1. Define the basics"] --> T["2 to 6. Plan and pack a trip"]
  T --> R["After the trip: review"]
  R -->|adjusts| B
```

Other spec files refer to these steps by number. When steps are added, removed or reordered, follow the rule in [README.md](README.md#flow-steps) so those references stay correct.

## What success looks like per step

We rarely forget anything today. The cost is that preparing is an intensive task, so the success measure for Roundtrip is **how much time and energy we spend preparing for a trip**. Forgetting nothing matters most to us, but it is a guardrail, not the goal: it is already good, and a change that saves effort must not make us forget more.

Each step has a value moment (when the app has clearly helped) and a rough measure. The measures are a gut-feel way for us to pick which step to improve next, assessed by us after a trip, not something the app tracks.

**Rating** is how the step feels right now, 1 to 5: 1 is draining, 5 is effortless. The lowest rating is the next candidate to improve. Ratings are Human-PM's alone: agents never fill in or change them, and propose a re-rating in conversation instead. Why a step feels the way it does, and the ideas for improving it, are in [`product-notes.md`](product-notes.md#observations-per-step), under the same step headings as below.

### Step 1 - Define the basics

Parents should be able to get good defaults for items that are usually packed to every trip and adjust them to fit their family's needs easily.

**Value moment:** New trip contains correct number of all the items that are always taken to the trip and setting them up for the family is effortless.

**Rough measure:**

1. Number of manual changes (add, edit, remove) to the items on a new trip.
2. Number of manual adjustments (add, edit, remove) to the basics.

**Rating:** 4

**Rated on:** 21.12.2026

**Why:** [observations](product-notes.md#step-1---define-the-basics)

### Step 2 - Plan activities

**Value moment:** picking what we will do takes a minute, and the list follows from it.

**Rough measure:** minutes from "new trip" to activities chosen.

**Rating:** N/A.

**Rated on:** 21.12.2026

**Why:** [observations](product-notes.md#step-2---plan-activities)

### Step 3 - Plan what to pack

The parent should be able to plan the items that are needed for the trip quickly and effortlessly, based on what activities the family is doing on the trip and with the basics that are taken to every trip.

**Value moment:** The packing list for a new trip contains almost all items for the trip and only few specific items need to be added or edited manually.

**Rough measure:**

1. Number of manual changes (add, edit, remove) on a trip.
2. Time spent on planning. Lower is better.

**Rating:** 3

**Rated on:** 21.12.2026

**Why:** [observations](product-notes.md#step-3---plan-what-to-pack)

### Step 4 - Gather items

**Value moment:** All items are gathered to one place and both parents are up to date what is gathered and prepared.

**Rough measure:**

1. Time spent gathering items. Lower is better.

**Rating:** 4

**Rated on:** 21.12.2026

**Why:** [observations](product-notes.md#step-4---gather-items)

### Step 5 - Review what is missing

**Value moment:** The parent sees immediately which items needs to be get from somewhere else (bought, borrowed) and get them.

**Rough measure:** time to a shopping list.

**Rating:** N/A

**Rated on:** 21.12.2026

**Why:** [observations](product-notes.md#step-5---review-what-is-missing)

### Step 6 - Pack

Parents should be able to pack all the items needed on the trip together and communicate effectively what still needs to be packed.

**Value moment:** Both parents are aware what has been packed and everything that is needed packed.

**Rough measure:**

1. Number of forgotten items from the trip.
2. Number of reversed actions (pack -> prepared and prepared -> planned indicating mistakes)
3. Time spent on packing.
4. Amount of communication between parents.

**Rating:** 4

**Rated on:** 21.12.2026

**Why:** [observations](product-notes.md#step-6---pack)

### After the trip

**Value moment:** saying what was not used, or was missing, takes a couple of minutes.

**Rough measure:** whether we actually do it; fewer basics changes needed on the next trip.

**Rating:** N/A

**Rated on:** 21.12.2026

**Why:** [observations](product-notes.md#after-the-trip)
