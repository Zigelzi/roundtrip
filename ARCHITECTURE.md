# Architecture

The layers, the rules between them, and why. It holds only what stays true when files and functions are renamed. For what exists, run `go doc ./internal/packing` (and the same for the other packages). For the stack and why it was chosen, see [`spec/constitution.md`](spec/constitution.md). For the entities and how they are stored, see [`spec/domain-model.md`](spec/domain-model.md).

If this file disagrees with the code, the code is right and this file is the bug. It is updated before a branch merges to `main` when a layer, a rule, a package's job or a decision changed (step 7 of the constitution).

## Layers

```mermaid
flowchart TD
    web["cmd/web: routes, handlers, request parsing, redirects"]
    view["cmd/web/view: templ pages, display state, formatters"]
    packing["internal/packing: item rules and the database calls that belong to them"]
    db["internal/db: sqlc queries, opening the database"]
    web --> view
    web --> packing
    web --> db
    view --> packing
    packing --> db
```

Check it by hand with `go list -f '{{join .Imports "\n"}}' ./internal/packing | grep roundtrip`. There is no test for it on purpose; at this size reading the imports is enough.

## Rules

1. Arrows point down only. `packing` never imports `view`, `net/http` or anything in `cmd/web`. `view` never imports `db`. Go forbids import cycles, so the worst breaks fail to compile; the rest is up to us.
2. Split by one question: does this need an `http.Request`, a template or a view type? If not, it is a rule and belongs in a domain package. If so, it is the shell and stays in `cmd/web`.
3. A rule takes the narrowest input it can use (a name and a list of items, not a whole page struct) and returns plain data.
4. Plain data that both rules and pages use lives in the domain package and `view` imports it. State only a page cares about (typed form values, which row is being edited, error lists, htmx element ids) lives in `view`.
5. User-facing messages for a rule live with the rule. There is one UI and no translation, so splitting message text from the rule would only add indirection.
6. No interfaces around the database. A domain package holds the concrete sqlc queries because the tests run against a real SQLite file, so there is no second implementation to swap in.
7. A rule that must not race lives in SQL, not in Go. Moving an item checks its current status inside the `UPDATE`, so two phones tapping at once cannot both win.

## Where does new code go

| You are adding | It goes in |
|---|---|
| A route, or anything read from the request | `cmd/web`, in the handler for that page |
| A rule about items: lifecycle, validation, counting | `internal/packing` |
| A database call that belongs to an item rule | `internal/packing` |
| A database call a handler makes directly | a sqlc query in `sql/queries`, called from the handler, until its rule has a package |
| Something only a page cares about | `cmd/web/view` |
| A table or column | a Goose migration in `sql/schema`, then `make generate` |

## Conventions

- A handler reads its ids with the one shared helper, loads or changes data, then renders. The handler decides what a bad id means (a 404 page, a redirect); the helper does not.
- A change from htmx gets HTML fragments back; the same change from a plain form posts, then redirects.
- Tests are HTTP-level: they build the app on a fresh temp SQLite file and drive the router. They state the URLs and element ids they expect instead of importing the view's builders, because the tests are written before the code (the test helpers' header comment explains). Pure rules also have plain table tests beside them.
- Generated files are never edited by hand. `CLAUDE.md` says how to tell them apart.

## Decisions and why

- **Lifecycle as a table of named steps, not pairs of status strings.** The whole lifecycle reads in one place, so adding `needs_buying` and `bought` means new statuses and steps there. A named string type alone would not have caught a typo (a literal converts silently), so the benefit is readability and one place to change, not a compiler guarantee.
- **"Packed" is defined once in Go, and once more in SQL on purpose.** Counting and splitting items both go through the item's own check, so the trip page and the packing page cannot disagree. The trips list counts in SQL instead, because one query for the whole list beats one per trip (14/R6). The two definitions must agree, and a test compares the list with the trip page's packing bar.
- **`view` imports the domain package for plain data** instead of keeping a second struct mapped by hand. One fewer struct to keep in step, and with one UI no second consumer needs the page shape to differ. Revisit if a second UI (an API, say) appears.
- **A field holding a package's store is not named after the package**, so a grep for the package name does not also hit the field.
- **Packages are named for the concept** (`packing`), not the layer (`service`, `models`). A layer name says nothing about what is inside.

## Not moved yet

Transitional: delete this section when it is empty. Each line is a gap left by the layering refactor; close one by moving it and deleting its line.

- Trip rules (validation, which basics go on a trip, creating a trip with its basics, the upcoming/past split) are still in `cmd/web`.
- Basics validation is in `cmd/web` and has its own copy of the duplicate-name rule.
- Two database ids (the Family bucket and the two children) are used as meaning in `cmd/web`, and one is repeated as a literal in SQL. A test keeps the two in step.
