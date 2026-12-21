# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project status

Deliberately not restated here. This file is loaded every session, which makes it tempting to summarise the project's state in it, and that summary goes stale: it sat two milestones behind until 2026-09-20. `spec/README.md` makes the rule explicit ("one fact lives in exactly one file", "the spec is the status tracker; there is no separate tool"), so:

- **What is built and where each milestone stands:** `spec/milestones/NN-*.md`, each carrying a Status line (`draft -> red-teamed -> in-progress -> done`). `git log --oneline main` is the merged list, one squashed commit per milestone.
- **The entities and how they are stored:** `spec/domain-model.md`.
- **What each spec file is for:** the table in `spec/README.md`.

Do not restate any of that here. Add to the file it belongs in and let this section keep pointing.

Code layout and the rules for where new code goes: `ARCHITECTURE.md` at the repository root. Read it before adding or moving code, and update it before a branch merges to `main` when the change altered a layer, a rule, a package's job or a recorded decision (step 7 of `spec/constitution.md`). Do not restate it here. `go doc ./internal/packing` (and the other packages) lists what exists.

Commands (`make`, all wrap codegen via the `generate` target: sqlc, templ and the standalone Tailwind CLI):
- `make test`: run `go test ./...` (BDD scenarios live in `cmd/web/*_test.go`)
- `make run`: start the server at http://127.0.0.1:8080
- `make run-lan`: same, but reachable from a phone on the home network (sets `ADDR=0.0.0.0:8080`, prints the URL). No auth, trusted network only; WSL needs mirrored networking, a Hyper-V firewall rule for port 8080, and the Windows network profile set to Private. From the desktop itself use `localhost:8080`, since the LAN IP only works from other devices (unless `hostAddressLoopback` is enabled)
- `make dev`: live reload for development: templ watch + proxy on :8080 (reachable from a phone, same as run-lan), Air rebuilding the app on :8081, Tailwind watch. Edits show up in the browser without restarting. sqlc isn't watched: after editing SQL run `make generate`. htmx replies send `templ-skip-modify` so the proxy doesn't inject its reload script into fragments
- `make build`: single static binary to `./build/roundtrip`
- `make deploy`: test, build for the Pi, install it there and check it answers. Setup, seeding and recovery: `docs/deployment.md`
- `make reset-trips`: delete trips created while testing (basics and family members stay). Lists what goes, asks y/N, backs up to `backups/` first. Keep some with `KEEP=2,9`. Needs the `sqlite3` CLI
- Run a single test: `go test ./cmd/web/ -run TestName -v`

Generated Go code is committed so it can be read and reviewed; `make generate` refreshes it. A file is generated if, and only if, its first line is `// Code generated ... DO NOT EDIT.` (templ's `*_templ.go`, sqlc's `internal/db/*.sql.go`, `db.go`, `models.go`): change its source (`.templ`, `sql/`) instead. Everything else, including `internal/db/config.go`, is edited directly. The built Tailwind bundle (`cmd/web/static/tailwind.css`) is gitignored (only the input `cmd/web/tailwind.css` is tracked), so on a fresh checkout run `make generate` once before a plain `go build`/`go test` (the `//go:embed static` fails without it). The runtime SQLite file and `build/` are also gitignored.

Stack (decided; see `spec/constitution.md` for the per-choice rationale): Go + [templ](https://templ.guide/llms.md) + HTMX + TailwindCSS, backed by SQLite (single file, no server process), with Goose migrations and sqlc for type-safe DB access (same tooling as go-tiimit). Alpine.js is the chosen tool for client-side reactive interactions but is added only when a milestone first needs one; prefer native HTML (`<details>`, `<dialog>`) for simple toggles/modals. The stack optimizes for interpretability, few dependencies, and single-binary deploy to the Pi; live sync is not a v1 requirement.

## What Roundtrip is

A packing app for a family that travels in Finland. It is a two-player collaboration app (the two parents pack together). Today it serves one family; opening it to other families is planned but not yet a milestone (where it sits among the next objectives: "Direction" in `spec/product-notes.md`). Minimal configuration and ideally login via Google account only. See `README.md` and `spec/user-flows.md`.

Core user flow: the numbered steps live only in `spec/user-flows.md` (not restated here, since they change; `spec/README.md` has the rule for keeping step references in sync). A distinguishing goal is the post-trip review: mark which packed items were actually useful so the future packing list improves over time, something the user finds too time-consuming with current tools.

## How work is meant to be done here

`spec/constitution.md` is the source of truth for the workflow, and `spec/README.md` for how specs are structured and written. Read them, don't rely on this summary. It defines a deliberately lean spec-driven pipeline. The operative rules for a session working here:

- Two actors: Human-PM (the user, who makes the product decisions) and the main session (does most phases inline).
- Spawn sub-agents at only two points, where independent context earns its token cost: red-teaming the spec, and code-reviewing the diff. Everything else runs inline, because each spawn starts cold and re-derives context, which is expensive.
- When goals conflict, the earlier goal wins (feedback, then quality, then tokens), and none of them justifies elaborate multi-agent orchestration. Prefer targeted work over broad codebase sweeps; flag approaches that cost notably more tokens.
- BDD acceptance conditions become tests before implementation, written independently of the code that satisfies them.
- Implement as vertical slices, sequentially (parallel dev agents only if slices provably share no files). Right-sized = one agent can implement and self-verify it in one context without re-loading the whole app.
- Code-review loop is bounded (max 2 rounds). Disputes resolve by type: factual → settle with a test; subjective → default to the simpler option; product/scope → escalate to Human-PM as a plain-language trade-off, never a technical vote.
- Starting a milestone: Human-PM opens a fresh session and describes what to build; the main session creates the `feature/<name>` branch (branch-first, at step 1) and scaffolds the spec from `_template.md` on that branch. The spec is authored on the branch, not on `main`.
- After each implementation slice, append a row to `spec/allocation-log.md` recording whether it ran in the main session or a sub-agent, and what it cost. This is an open experiment; the log is how it gets settled.
- Commits are the agent's job, with standing authorization to commit without asking. Human-PM makes only the initial baseline commit. Milestone = branch off `main`; each vertical slice = one focused commit once its test is green; merge to `main` only after Human-PM accepts (step 7).
- Git conventions: Conventional Commits (`type(scope): summary`); branch names per [Conventional Branch](https://conventionalbranch.org/) (`<type>/<description>`, lowercase + hyphens, e.g. `feature/packing-list`); squash the branch's slice commits into one Conventional Commit before merging to `main` (keep a clean linear log). Merges to `main` are local (`git merge --squash`), then `main` is pushed to `origin` (github.com/Zigelzi/roundtrip).
- Milestone 0 is a local walking skeleton (one route → templ page → SQLite query, Tailwind-styled) proving the stack end-to-end before any feature. Pi deployment is deferred to its own later milestone; don't wire up deploy early. Stack constraints: BDD conditions → standard `go test` (not `godog`); Tailwind via the standalone CLI (no Node); migrations via Goose + type-safe DB access via sqlc (same as go-tiimit; `sqlc generate` is part of the build).

The three goals shaping every decision, in priority order: (1) reduce time to feedback by right-sizing and scoping the work, (2) maximize code quality and maintainability, so a human or an LLM can extend the codebase easily and it is secure, (3) optimize token usage, to learn how to run effective agentic workflows.

## Scope constraints to respect

- One family and ~2 active users today. Other families are planned but not yet a milestone: do not build multi-family features (family ids, sign-up, per-family data) until that milestone exists, but prefer designs that do not block it, such as meaning stored as data rather than as hardcoded ids. Scale beyond a handful of families stays a thought experiment; call out the specific point where it would actually matter.
- Keep configuration and auth minimal (Google login is the preferred ceiling).

## Deployment

Initial target (per `spec/constitution.md`) is the same Raspberry Pi used for the `go-tiimit` project, deployed via `/home/zigelzi/projektit/go-tiimit/deploy.sh`. A proper hosted service may come later.
