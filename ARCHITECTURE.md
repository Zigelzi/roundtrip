# Architecture

The layers, the rules between them, and why. It holds only what stays true when files and functions are renamed. For what exists, run `go doc ./internal/packing` (and the same for the other packages). For the stack and why it was chosen, see [`spec/constitution.md`](spec/constitution.md). For the entities and how they are stored, see [`spec/domain-model.md`](spec/domain-model.md).

If this file disagrees with the code, the code is right and this file is the bug. It is updated before a branch merges to `main` when a layer, a rule, a package's job or a decision changed (step 7 of the constitution).

## Layers

```mermaid
flowchart TD
    web["cmd/web: routes, handlers, request parsing, redirects"]
    view["cmd/web/view: templ pages, display state, formatters"]
    packing["internal/packing: item and basics rules, and the database calls that belong to them"]
    trips["internal/trips: trip rules"]
    family["internal/family: member roles"]
    db["internal/db: sqlc queries, opening the database"]
    web --> view
    web --> packing
    web --> trips
    web --> db
    view --> packing
    view --> trips
    packing --> db
    trips --> db
    trips --> family
    trips --> packing
    web --> family
```

Check it by hand with `go list -f '{{join .Imports "\n"}}' ./internal/packing | grep roundtrip` (and the same for `./internal/trips`). There is no test for it on purpose; at this size reading the imports is enough.

## Rules

1. Arrows point down only. A domain package (`packing`, `trips`) never imports `view`, `net/http` or anything in `cmd/web`. `view` never imports `db`. Go forbids import cycles, so the worst breaks fail to compile; the rest is up to us.
2. Split by one question: does this need an `http.Request`, a template or a view type? If not, it is a rule and belongs in a domain package. If so, it is the shell and stays in `cmd/web`.
3. A rule takes the narrowest input it can use (a name and a list of items, not a whole page struct) and returns plain data.
4. Plain data that both rules and pages use lives in the domain package and `view` imports it. State only a page cares about (typed form values, which row is being edited, error lists, htmx element ids) lives in `view`.
5. User-facing messages for a rule live with the rule. There is one UI and no translation, so splitting message text from the rule would only add indirection.
6. No interfaces around the database. A domain package holds the concrete sqlc queries because the tests run against a real SQLite file, so there is no second implementation to swap in.
7. A rule that must not race lives in SQL, not in Go. Moving an item checks its current status inside the `UPDATE`, so two phones tapping at once cannot both win.

## Where does new code go

| You are adding | It goes in |
|---|---|
| A route, or anything read from the request | `cmd/web`, in that page's file (`pack.go` for the packing page) |
| A rule about items or basics: lifecycle, validation, counting, a basic's quantity on a trip | `internal/packing` |
| A database call that belongs to an item rule | `internal/packing` |
| A rule about a trip itself: validation, dates, grouping the trips list, whose basics go on it | `internal/trips` |
| A database call that belongs to a trip rule, such as creating a trip with its basics | `internal/trips` |
| A rule about who is in the family (roles) | `internal/family` |
| A database call a handler makes directly | a sqlc query in `sql/queries`, called from the handler, until its rule has a package |
| Something only a page cares about | `cmd/web/view` |
| A table or column | a Goose migration in `sql/schema`, then `make generate` |
| Anything about running on the Pi: deploy steps, systemd units, the sudo rule, snapshots | `deploy/`, with the steps a person runs in `docs/deployment.md`. Only the binary is updated by a deploy; the root script, units and sudo rule are installed by hand, so a deploy can never change what runs as root |

## Conventions

- A handler reads its ids with the one shared helper, loads or changes data, then renders. The handler decides what a bad id means (a 404 page, a redirect); the helper does not.
- Work that must be all or nothing (a trip and its basics) is one transaction inside the domain package's store, which holds the database handle for that. Handlers never open transactions.
- A change from htmx gets HTML fragments back; the same change from a plain form posts, then redirects.
- Tests are HTTP-level: they build the app on a fresh temp SQLite file and drive the router. They state the URLs and element ids they expect instead of importing the view's builders, because the tests are written before the code (the test helpers' header comment explains). Pure rules also have plain table tests beside them.
- `cmd/web` has one handler file per page (`list.go`, `newtrip.go`, `trip.go`, `add.go` for the add view, `pack.go`, `basics.go`), and the HTTP test files share the page's prefix (`pack_toggle_test.go`), or `app_` for what spans pages. `.vscode/settings.json` folds each page's tests under its handler file, and each generated `*_templ.go` under its `.templ`; that only works while the names match. A file's header names the milestone whose scenarios (S1, S2, ...) its comments refer to; tests moved in from another milestone sit under a "From milestone NN" comment.
- Generated files are never edited by hand. `CLAUDE.md` says how to tell them apart.
- Comments in production code (everything except `*_test.go`): a doc comment's first sentence starts with the name and says what it returns or does, so it works alone in `go doc`. Add more sentences only for a rule or a reason the code cannot show, one per sentence. Leave out spec ids (the tests carry the link to scenarios), history (that is git log), and the body retold in prose. Say a reason once, where the code it explains lives, rather than copying it to each caller. Readers are LLM sessions first and a junior developer second: plain full sentences, and app words (the Family bucket, the pile) used as `spec/domain-model.md` defines them.

## Decisions and why

- **Lifecycle as a table of named steps, not pairs of status strings.** The whole lifecycle reads in one place, so adding `needs_buying` and `bought` means new statuses and steps there. A named string type alone would not have caught a typo (a literal converts silently), so the benefit is readability and one place to change, not a compiler guarantee.
- **"Packed" is defined once in Go, and once more in SQL on purpose.** Counting and splitting items both go through the item's own check, so the trip page and the packing page cannot disagree. The trips list counts in SQL instead, because one query for the whole list beats one per trip (14/R6). The two definitions must agree, and a test compares the list with the trip page's packing bar.
- **`view` imports the domain package for plain data** instead of keeping a second struct mapped by hand. One fewer struct to keep in step, and with one UI no second consumer needs the page shape to differ. Revisit if a second UI (an API, say) appears.
- **A field holding a package's store is not named after the package**, so a grep for the package name does not also hit the field.
- **What a family member is lives in the data, not in ids.** The children and the Family bucket used to be ids 3, 4 and 100 in Go, repeated in SQL. They are a `role` column now, because other families are planned and each will have its own bucket and children. The SQL still says `'bucket'` as text, but the schema's CHECK defines the word, so it cannot drift the way a copied number could.
- **Packages are named for the concept** (`packing`), not the layer (`service`, `models`). A layer name says nothing about what is inside.
