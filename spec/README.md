# Spec structure & how to write specs

Read this first before adding or editing anything under `spec/`. It defines where specs live, what each file is responsible for, and how a spec gets written. The workflow that consumes these specs (red-team → refine → implement → review) lives in [`constitution.md`](constitution.md).

## Guiding rule

One fact lives in exactly one file. When two files would state the same thing, one links to the other instead of repeating it. Duplicated docs drift apart, and that is the failure mode this structure exists to prevent.

## File responsibilities

| File | Responsibility |
|---|---|
| `constitution.md` | How we work: agentic workflow, tech stack, git conventions, Milestone 0. Governance. |
| `user-flows.md` | Human-PM's file: the family, the high-level flow, and each step's success measure and current rating (1 to 5). Agents read it, and edit it only to keep step numbers in sync; the ratings are Human-PM's alone. |
| `product-notes.md` | Reference for agents: a shortlist of observations behind each step's rating, learning from use, and the open ideas (`I1`, `I2`, ...). Agents keep it up to date. |
| `archive/product-notes.md` | Observations a milestone has addressed and ideas it has built, moved out of `product-notes.md` at merge (step 7 of `constitution.md`), idea numbers unchanged. |
| `domain-model.md` | Shared entities (Trip, Item, …). Each entity and how it is stored. |
| `activity-catalogue.md` | The activities and their default items, plus the design decisions behind them. Feeds milestone 04 and the activity milestones after it. |
| `technical-debt.md` | What makes the code harder to change than it needs to be, what to do about each item and in what order. Items leave when fixed. |
| `mobile-redesign.md` | The plan for the mobile redesign: decisions made on the design canvas, and the build order and scope of milestones 09 to 14. Each milestone's spec owns its own status. |
| [`../ARCHITECTURE.md`](../ARCHITECTURE.md) | How the code is organised (outside `spec/`, at the repository root): the layers, the rules between them, and where new code goes. Updated before a merge when a layer, rule, package job or decision changed; see step 7 of `constitution.md`. |
| `allocation-log.md` | Running record of the main-session vs sub-agent experiment, one row per slice. |
| `milestones/NN-name.md` | One unit of work. See below. |
| `milestones/_template.md` | The template new milestone specs are copied from. |

## Milestones

```
spec/milestones/
  _template.md
  00-walking-skeleton.md
  01-<name>.md
  ...
```

- One milestone = one file = one branch = one squashed commit. This 1:1:1:1 chain means the filename mirrors the branch description (`01-packing-list.md` ↔ `feature/packing-list`), and reviewing a milestone means reading one spec against one diff.
- Number by build order (`00`, `01`, …). Copy `_template.md` to start a new one.
- Each spec has four sections (kept deliberately minimal):
  - Status + Branch: the spec is the status tracker; there is no separate tool. `draft → red-teamed → in-progress → done`.
  - Why: the problem and user value, and which `user-flows.md` step it serves.
  - Scope (In / Out): the Out list is the main lever against scope creep: state what this milestone deliberately does not do.
  - Acceptance conditions (BDD): Given/When/Then, grouped into named scenarios. Write them so someone with no code knowledge (Parent 2) can read and challenge them: no table, query or attribute names. Every scenario has all three of Given, When and Then, and each condition is its own line: a second outcome is a new `And` line, not joined to the first with a comma or "and". How a scenario is tested goes in a separate Test notes section below the scenarios. Name each as who does what, in the present tense ("Parent steps to the next person"). Add the result when the action alone does not say what the scenario checks ("Parent finishes adding items and returns to the person they were viewing", "Parent removes an item and the other person's recently added items stay"). Two scenarios with the same action must be tellable apart by title alone. Specs finished before milestone 21 keep their titles. Name a scenario with no real user (an infrastructure/build check) by the behaviour proven instead. Each scenario becomes a `go test` case, written before implementation. This is the section that matters most.
  - Number scenarios `S1`, `S2`, … in the heading (`### S3: Parent creates a trip`) so they can be referenced in conversation, open items and code review. Numbers are stable: a new scenario takes the next free number, a removed one leaves a gap; never renumber. The matching test carries the number in its comment (`// S3: Parent creates a trip`). Outside the spec, prefix the milestone: `01/S3`.
  - Verify each scenario the most feasible way. A `go test` is the default; behaviour a Go test can't observe (e.g. keyboard focus on a phone) is marked `Verification: manual` under the scenario and checked by Human-PM at step 7. Still test the part that is observable (e.g. the server's reply) automatically.
  - Open questions: where a draft hands off to the red-team pass and back to Human-PM. Number them `Q1`, `Q2`, … so they can be referenced in conversation and in the decisions log. Same stability rule as scenarios: never renumber, a resolved one keeps its number and moves to the decisions log.

## Referencing things by number

One letter per kind of thing, so a number is never ambiguous across documents:

| Prefix | What | Lives in |
|---|---|---|
| `S` | A BDD scenario | A milestone spec. Prefix the milestone outside it: `03/S8`. |
| `Q` | An open question about that milestone | The same milestone spec. |
| `A` | An open item about the activity catalogue | [`activity-catalogue.md`](activity-catalogue.md), because those questions outlive any one milestone. |
| `R` | A red-team finding and the decision on it | The milestone spec's decisions log. Prefix the milestone outside it: `04/R2`. |
| `I` | An idea for improving the product | [`product-notes.md`](product-notes.md) while open, because ideas outlive any one milestone; [`archive/product-notes.md`](archive/product-notes.md) once built. |
| `D` | An item of technical debt | [`technical-debt.md`](technical-debt.md), because debt outlives any one milestone. |

Code comments are always outside the spec, so they always carry the milestone: `04/R2`, never a bare `R2`, since every milestone numbers from 1.

All six follow the scenario rule: numbers are stable, a removed one leaves a gap, never renumber. Note that `constitution.md` separately uses "Option A" and "Option B" for the allocation experiment; that is unrelated to the `A` prefix here.

### Flow steps

[`user-flows.md`](user-flows.md) owns the numbered steps of the user flow and is the single source of truth for them. The steps are expected to change as we learn. Other files may refer to a step by number, always together with its name (`step 3, Plan what to pack`), so a number that has gone stale is easy to spot.

Unlike S, Q and A numbers, flow steps may be renumbered. When a step is added, removed or reordered, the same commit updates every reference, including those in finished milestone specs:

1. Find them: `grep -rn "user-flows.md\|step [0-9]" spec CLAUDE.md README.md`, and ignore the workflow steps of `constitution.md`, which are a different numbering.
2. Update each number to match the step's name, and update the numbers inside `user-flows.md` itself (the per-step headings under "What success looks like per step", their links, and the loop diagram), and the matching step headings in `product-notes.md` and `archive/product-notes.md`. Both files use the heading `### Step N - Name`, so a link's anchor changes with the step's number or name.

## Starting a milestone

Open a fresh session and describe what you want to build; the session creates the `feature/<name>` branch and scaffolds the spec file from the template, then you write the spec into it. (Mechanics live in the workflow in `constitution.md`; this section is about the describing.)

A good kickoff description covers:

- The user goal: what the person is trying to do and why, from their point of view. "Let me set up a trip so I can plan what to pack," not "add a trips table."
- The thin slice: the smallest end-to-end path that delivers that goal. If it doesn't fit in a sentence, it is probably two milestones; say so and it gets split.
- One user goal per milestone. A kickoff joining two goals with "and" ("create a trip and add items to it") is two milestones, even if it fits in one sentence. Rough ceiling: about 8 scenarios. Milestone 01 bundled both goals and grew to 18 scenarios and 29 commits.
- In / out: what this milestone deliberately leaves for later. This is the strongest guard against scope creep.
- Which `user-flows.md` step it serves.
- What you are unsure about: these seed the red-team pass and the open questions.

Leave out the how: no database schema, no page layout, no test wording. You are describing intent; the refine step turns it into precise acceptance conditions and implementation decides the design. Rough is fine; red-team and refine sharpen it.

Example kickoff:

> Milestone 1: let me create a trip (name + dates) and add the activities we plan to do on it (swimming, hiking, …), so later I can derive a packing list from them. In scope: creating one trip and listing/adding its activities, on mobile. Out: the packing list itself, editing/deleting, multiple trips at once, auth. Serves the "plan activities" step. Unsure: do activities come from a fixed list or free text?

That is enough for the session to scaffold and for you to expand into Why + Scope + rough scenarios.

## How a spec gets written

This maps onto the workflow steps in `constitution.md`:

1. Human-PM drafts Why + Scope + rough acceptance conditions + open questions. Light and minimal: intent, not perfect BDD.
2. Red-team pass (a spawned sub-agent) pokes it for weak points and adds to Open questions.
3. Human-PM resolves the open questions.
4. Main session refines the acceptance conditions into precise Given/When/Then that become the tests.

You are not expected to write final BDD up front: you write intent, and it gets sharpened in step 4.
