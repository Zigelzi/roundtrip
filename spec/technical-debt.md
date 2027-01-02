# Technical debt

What makes Roundtrip harder to change than it needs to be, and what to do about it. An item leaves this file when it is fixed or Human-PM decides to live with it (then it moves to "Leave as it is" with the reason).

From a full read of the code on 2027-01-02, during milestone 25, and checked again after it was merged (`a734b23`). Counts are from the merged code and leave out what templ and sqlc generate. Trials say which version they ran on. Items are numbered `D1`, `D2`, ... and never renumbered.

## Summary

The foundations are sound: the layers, the domain packages, the item lifecycle and the database rules need no rework. The debt is in `cmd/web`, in how a page remembers what it is showing and how the server answers a tap. Both are spelled out separately for every link and form, so each new thing a page remembers touches all of them: more for Claude to read and change, more places for it to miss one, and a larger diff to review. Milestone 25 is where that became visible: its last slice alone added 34 such lines.

| # | What | Kind | Size | When |
|---|---|---|---|---|
| D1 | Every link and form carries the page's state | Structure | Small | Next, and before activities |
| D2 | Two ways of answering a tap | Structure | Medium | After D1 |
| D3 | Tests check how a reply is built, not what the parent sees | Tests | Medium | With D2 |
| D4 | A failed tap or save shows nothing | Bug | Small | Soon |
| D5 | Quick taps are lost when replies are slow | Bug | Unknown, needs a trial | Before use outside home |
| D6 | The test suite is slower than it needs to be | Tests | Small | Any time, best first |
| D7 | The add view remembers its visit in the address | Product choice | Medium | Needs a decision |
| D8 | Saving and removing items is not in the domain packages | Structure | Small | Next change to saving, at the latest with activities |
| D9 | `trip.go` holds two or three pages | Structure | Small | Now, with D6 |
| D10 | Trip and basics rows are near copies | Structure | Small | Not before activities are scoped |
| D11 | Who goes on a trip is not stored | Data | Small to medium | Decided: its own milestone, after login or activities |
| D12 | Gaps that matter once the app is public | Security | Small | With login |
| D13 | Small leftovers | Cleanup | Small | Now, with D6 |

## Decisions for Human-PM

1. **D1:** may all three pages move to the simpler way of keeping the person, on a `refactor/` branch of its own? No change for a parent with JavaScript on.
2. **D2:** may we stop promising that everything works with JavaScript turned off? Plain forms would stay underneath, but scenarios and tests would no longer cover it. Best answered together with D1, which has one gap with JavaScript off.
3. **D7:** can the add view show one list, newest first, instead of "Added now" and "Already on the list"?
4. **D7:** can Done always show only the person you were adding for, even if you came from Everyone? This replaces 25/S6.

Decided 2027-01-02: **D11,** yes. See the item.

## Items

### D1: Every link and form carries the page's state

**Now.** When a page is narrowed to a person, each link, form and redirect has to repeat that person, and forgetting one drops the parent back to everyone. In the merged code 92 lines across nine files pass it along, up from 58 in six before the basics page got its tabs. Forms state their address twice (`action` and `hx-post`), so they repeat it twice. Milestone 25's R2 to R4 are all places its first draft had missed. Activities will likely add more forms to these pages.

**Why it grew.** One remembered thing was fine (02). There are now five: the person, the row being edited, where the add view was opened from, what was added, and whether the packed part is showing.

**Do.** Read the person from the address of the page the request came from, in one function, instead of writing it on each form. The browser already sends it: htmx in the `HX-Current-URL` header, a plain form post in `Referer`. The add view does this already for its visit (`addVisit`). Links to another page (packing, back, add) still carry the person.

**Tried.** On the merged code, `memberFilter` was changed this way (about ten more lines) and the person removed from every form that posts, on all three pages. The 92 lines became 60. In a headless browser with JavaScript on, opening, cancelling, a refused save, a save after it and removing all stayed on Child 1 on the trip and basics pages, as did adding a basic and packing taps. 11 of 272 web tests failed: they look for the person in a form's address, or post without saying which page they are on, which a browser always says. Most send forms through one helper (`postForm`), so that is the main thing to change.

**Trade-off.** The person is less visible in the HTML, so the function needs a clear comment. It stops working if links are ever sent through htmx, because "Everyone" would then look like "no choice made". With JavaScript off:

- Opening a row for editing is a GET and still needs its hidden field.
- A save right after a refused one shows everyone again, because the refused page sits at the form's own address. Today it stays on the person. Accept this if D2's promise is dropped; otherwise those forms must keep naming the person.

### D2: Two ways of answering a tap

**Now.** The basics page, and opening and saving a row on the trip page, answer with the whole page, and htmx picks out the part it needs (`swapBasics`, `swapTripItems`). Packing, removing an item and the add view each put together their own set of HTML pieces, and a plain form gets a different answer from the same handler. A packing tap returns six or seven pieces, each with an id that must match the page (`PackChanged`), and a hidden field tells the server what the page is showing (`wholePartSwap`). Adding anything to a page that changes on a tap means remembering to add it to the reply too.

**Do.** Use the first way everywhere: a change always redirects to the page, and htmx swaps the page's content in place. One answer serves both cases, so nothing can be left out of a reply.

**Tried.** The packing page was converted in a throwaway copy of slice 1. Scroll position, the open packed part, the tab row's position, the address and the phone's back history all matched today's build in a headless browser. The code shrank by about 60 lines, not counting generated files. It took two fixes that are easy to miss:

- `hx-replace-url="true"` on the form. htmx 2.0.10 adds a back step for a boosted form even with `hx-push-url="false"`.
- `overflow-anchor: none` on the swapped part, or Chrome jumps the page.

It also needs about ten lines of script to keep the packed part open and the tab row in place.

**Trade-off.** A tap becomes two requests and about 58 kB instead of one request and 15 kB. On the desktop the page changed after about 35 ms instead of 13 to 20 ms. Measure it on the Pi and a phone before converting the rest.

**JavaScript turned off.** Both phones have it on, yet many scenarios are specified and tested both ways (in milestone 25, S4 and S14 to S21). With this change plain forms keep working almost for free, which still helps if a tap lands before htmx has loaded. Dropping the promise removes the double tests and the add view's second path.

**Not now: htmx 4.** [Released 2026-08-28](https://four.htmx.org/announcements/2026-08-28-htmx-4.0.0-is-released), it can update a page while keeping open parts and scroll positions, which could replace the script above. It also [changes inheritance, error handling and event names](https://four.htmx.org/migration-guide-htmx-4/). Version 2 stays supported, so nothing forces the move.

### D3: Tests check how a reply is built, not what the parent sees

**Now.** In the D2 trial on slice 1, 40 of about 250 web tests failed although the page behaved the same. They cut replies apart by element id and expect particular pieces. So a cleanup that changes nothing for a parent looks like 40 broken features, and the tests discourage the cleanups they should make safe. Some also check styling classes or `hx-` attributes. Test code is about 6,900 lines for 2,800 lines of handlers, page code and templates, not counting comments and blank lines.

**Do.** Add one test helper that does what a parent does: send the form from a given page, follow the redirect, return the page they end up on. Move packing tests to it as part of D2, and use it for all new tests. Keep the rule that tests state their own addresses. Checks on looks belong in the manual checks.

**Trade-off.** Changing tests and code together removes the safety net for that moment. Move the tests first, against today's plain form path, then change the code.

### D4: A failed tap or save shows nothing

**Now.** htmx ignores error replies by default and the app has no message for them. Two cases confirmed in a headless browser:

- Parent 1 saves an item that Parent 2 has just removed. The server answers "Item not found", the row stays open, and nothing on the page changes.
- The server cannot be reached, as when a phone switches access point. A tap on the packing page does nothing.

A server error is ignored the same way. In the second case a parent can believe something is packed when it is not.

**Do.** One listener in `Layout` for htmx's two error events, showing a short message at the top ("That did not save. Check the connection and try again."). Human-PM decides the wording.

### D5: Quick taps are lost when replies are slow

**Now.** With a simulated delay, tapping Prepare on several of one person's items in a row:

| Reply delay | Time between taps | Taps saved |
|---|---|---|
| 20 ms | 300 ms | 6 of 6 |
| 100 ms | 250 ms | 6 of 6 |
| 300 ms | 400 ms | 6 of 6 |
| 300 ms | 250 ms | 3 of 6 |
| 300 ms | 150 ms | 2 of 4 |

Taps are safe while replies come faster than taps, which fits home use. Over mobile data they may not. The likely cause is known from the add view (`removeAddedForm`'s comment): a reply replaces the list, and htmx drops a waiting tap whose form is gone. The D2 trial loses taps the same way, so D2 does not fix this.

**Do.** Try fixes before choosing one: update only the tapped row, or keep the existing rows in place during a swap. Do it before the app is used outside home (objective 1 in [`product-notes.md`](product-notes.md#direction-after-milestone-18-2026-12-21)).

### D6: The test suite is slower than it needs to be

**Now.** The web tests take about 30 seconds (26 to 33 measured), mostly waiting on disk: each test creates a database and runs every migration again. Every new migration slows every test.

**Do.** Run the migrations once and give each test a copy of the result, in `newTestApp`. Tried on slice 2: 26 seconds became 9, all tests passing, for about 15 more lines in one helper. Each test still gets its own real database file. Do this first, since every later item relies on running tests often.

### D7: The add view remembers its visit in the address

**Now.** The address holds where the visit started and the number of every item added during it (`?from=pack-person&added=3,7`). About 65 lines mention it, not counting generated files: reading and capping the list, dropping unknown numbers, replacing the address after each change, and queueing taps so none uses an old address. The two test files for the visit and the arrows run to about 1,100 lines, and milestone 20 needed a migration so item numbers are never reused. There are four starting points: the trip and packing pages, each narrowed or not.

**Options.**

| Option | Parent sees | Code |
|---|---|---|
| A. Keep it | As today | As today |
| B. One list, newest first, each with a remove button | What was just added is at the top, without a line between now and before | Everything about `added` goes |
| C. Done always shows only the person just added for | Coming from Everyone, one tap more to see everyone again | Starting points drop from four to two |

**Recommendation:** B and C. B still answers "what did I just put in?" (20, Why), but a long list makes the page longer, so check it on the canvas first. If "Added now" has proved its worth in use, keep it and do only C.

### D8: Saving and removing items is not in the domain packages

**Now.** `ARCHITECTURE.md` puts a database call that belongs to an item rule in `internal/packing`. Moving an item along its lifecycle is there. Adding, changing and removing items and basics are in the handlers, along with a rule: the same name saved twice is a double tap when adding, and a refusal when changing.

**Do.** Move them into `packing.Store` the next time saving changes (categories, I6, would do it). The store returns plain results such as "already has it" or "gone", and handlers stop building database parameters.

### D9: `trip.go` holds two or three pages

**Now.** `cmd/web/trip.go` holds the trip page and the whole add view. `cmd/web/view/trip.go` also holds the new trip form and the shared formatters. `ARCHITECTURE.md` says one handler file per page.

**Do.** Move the add view to `add.go` in both folders, the new trip form to `view/newtrip.go`, and the formatters to `view/format.go`. Rename the add view's tests to `add_`. Moving only, no changes to the code. Milestone 25 is merged, so nothing is in the way.

### D10: Trip and basics rows are near copies

**Now.** `itemRow` and `basicRow` share 41 of 49 lines once names are swapped. The edit rows share 36 of about 54.

**Do.** Share the frame of a row (the tap, the remove button, the locked look; Cancel and Save when open) and let each page fill in its own fields. Easier after D1 and D2, when the addresses are simpler. Two copies are tolerable until one has to change. Activities (pre-set items for swimming, cycling and so on) are planned to replace the basics at least partly, so wait until they are scoped: the basics row may change or go.

### D11: Who goes on a trip is not stored

**Now.** The choice on the new trip form only decides which basics are copied, and is then forgotten ([`domain-model.md`](domain-model.md), Attendee). So someone staying home has a tab, a section and a place in the add view's steps on every trip. Past trips cannot be corrected later: the app cannot tell "stayed home" from "has no items".

**Decided 2027-01-02 (Human-PM).** Yes, in the near future: parents choose who is going, and the trip shows only them. It is a feature with its own milestone, not part of this cleanup, and comes after login and invitations or after activities, whichever is built first.

**For that milestone.** Trips created before it have no record of who went, so they need a fallback, such as showing everyone as today. Open: what happens when someone joins or drops out later.

### D12: Gaps that matter once the app is public

Harmless on the home network, needed when login is built:

- **Requests from other sites** (also in the onboarding plan, on the unmerged branch `docs/onboarding-plan`). Nothing stops another website from sending a form to Roundtrip in a logged-in browser. Go's standard library has a guard (`http.CrossOriginProtection`), about one line in `routes`.
- **Slow connections.** The server starts without time limits, so a few stalled connections can hold it up. Set them in `main`.
- **An expired login.** htmx would follow the redirect to the login page and look for the trip's content in it. Expected from how `hx-select` works, not tested. The login milestone needs a scenario for it.
- **Input sizes.** Item and basic names have no maximum length, and an item's quantity has no maximum (a basic's is 20).

### D13: Small leftovers

- `handleRemoveAdded`'s comment says the database may reuse an item's number. Milestone 20's migration ended that.
- `itemsChanged` reads `?edit=`, but no remove form sends it: other rows are locked while one is open.
- A bad item number gives "Trip not found" from `handleRemoveItem` and `moveItem`, and "Item not found" elsewhere.
- The line of script that reloads a page after the phone's back is the same in four templates; the basics page was the latest to need it. It can live in `Layout`. The new trip page has its own version and must keep it.
- `Shown` (who is on screen) is the same function three times, and the three functions that build the tabs differ only in address and count, so the order "Everyone, members, Family" is decided in three places. One shared tab builder would do; D11 is likely to touch all three.

## Leave as it is

- **Loading the whole page's data for every change.** Simple, and always right. The packing page with 75 items took 3 ms on the desktop (not measured on the Pi). Look again if a page feels slow on the phone.
- **Editing inside the list.** It needs the locked rows and about 55 lines of CSS for the animation, and it works. Reconsider if the edit form gets more fields, for example categories (I6): a page per item, like the add view, would then be simpler.
- **Address and id builders repeated in tests.** Deliberate, so tests state what the page must have.
- **SQL and Go each defining "packed".** Deliberate, and a test compares them.

## Suggested order

1. **One `chore/` branch:** D6 first, then D9 and D13. Nothing changes for a parent.
2. **D1,** on a `refactor/` branch, once decided.
3. **D4,** on its own branch, since a parent sees it. It also makes the connection drops at home visible until the public address is there.
4. **D3 and D2 for the packing page,** then a check on the Pi and a phone. Convert the trip page and add view only if it feels as quick as today.
5. **D7,** once decided, before converting the add view, so code about to be removed is not converted.
6. **D5 and D12,** as part of the login and public address work.
7. **D8 and D10,** when a feature touches that code. Activities probably touches both.

D1 to D4 are worth doing before activities, which will add to the same pages. None of them has to come before login.

## How this was checked

- All tests passed on slice 1 before anything was tried, and on the merged code. Trials were made in throwaway copies and are not kept in the repository. Only D1 was tried again on the merged code; D2, D4 and D5 were tried on milestone 25's earlier slices, and the way taps are sent and answered has not changed since.
- Browser checks used headless Chrome at phone size against a trip with 75 placeholder items, with the app on the same desktop. Nothing was measured on the Pi, on a real phone or in Safari.
- Not covered: the deploy scripts beyond a read of `deploy.sh`, and looks or accessibility.
