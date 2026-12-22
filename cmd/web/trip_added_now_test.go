package main

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Zigelzi/roundtrip/internal/db"
	"github.com/Zigelzi/roundtrip/internal/packing"
)

// Milestone 20 (spec/milestones/20-added-now.md), the "Added now" section of
// the add view, slice 1: the list and the address.
//
// The page contract these tests state:
//   - the items added during a visit ride in the add view's address as
//     ?added=3,7: item ids, comma-separated, oldest first. The page lists
//     them newest first;
//   - "Added now" is <section id="added-now"> between the form and "Already
//     on the list" (id="items-member-{member}"), and is absent when it would
//     be empty. Each row shows the name and the quantity as "1 pc"/"2 pcs";
//   - one container, id="add-lists", always holds both, and is what the add
//     form's htmx swap targets (20/R13);
//   - a plain form post carries the ids in the address the form posts to; a
//     successful add redirects to the add view with the new id appended;
//   - an htmx add reads the ids from the page's current address (the
//     HX-Current-URL header htmx sends), not from the address it posts to,
//     which goes stale after the first add (20/R7). Its reply asks the browser
//     to replace the address with the new one (HX-Replace-Url), never to push
//     it, so the phone's back still takes one step (S7);
//   - app.saveNewItem saves a new item and returns its id; when the item is
//     already saved (a double-tapped Add), it returns the saved item's id
//     (20/R10, S13).

func addedNowURL(tripID, memberID int64, ids ...int64) string {
	s := make([]string, len(ids))
	for i, id := range ids {
		s[i] = fmt.Sprint(id)
	}
	return addViewURLFor(tripID, memberID) + "?added=" + strings.Join(s, ",")
}

// sendHTMXFrom posts a form as htmx does from a page at current: htmx sends
// that page's address in HX-Current-URL.
func sendHTMXFrom(t *testing.T, app *application, path, current string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("HX-Request", "true")
	req.Header.Set("HX-Current-URL", "http://example.com"+current)
	rec := httptest.NewRecorder()
	app.routes().ServeHTTP(rec, req)
	return rec
}

// addInPlace adds an item through htmx from the add view at current and
// returns the reply and the address the browser shows afterwards.
func addInPlace(t *testing.T, app *application, tripID, memberID int64, current, name, quantity string) (reply, next string) {
	t.Helper()
	rec := sendHTMXFrom(t, app, addItemURLFor(tripID, memberID), current, url.Values{"name": {name}, "quantity": {quantity}})
	if rec.Code != http.StatusOK {
		t.Fatalf("htmx add of %s: status = %d, want 200", name, rec.Code)
	}
	if push := rec.Header().Get("HX-Push-Url"); push != "" {
		t.Errorf("reply pushes a history step (%s); back would walk through each add", push)
	}
	next = rec.Header().Get("HX-Replace-Url")
	if !strings.HasPrefix(next, addViewURLFor(tripID, memberID)) {
		t.Fatalf("reply does not replace the address with the add view's: HX-Replace-Url = %q", next)
	}
	return rec.Body.String(), next
}

// addFormAction is where the add view's form posts without JavaScript.
func addFormAction(t *testing.T, body string) string {
	t.Helper()
	form := enclosingTag(t, body, `name="name"`, "<form")
	start := strings.Index(form, `action="`)
	if start < 0 {
		t.Fatalf("add form has no action: %s", form)
	}
	start += len(`action="`)
	end := strings.Index(form[start:], `"`)
	return html.UnescapeString(form[start : start+end])
}

// addPlain posts the add form of the page body as a browser without
// JavaScript does, follows the redirect and returns the new page.
func addPlain(t *testing.T, app *application, body, name, quantity string) string {
	t.Helper()
	rec := send(t, app, http.MethodPost, addFormAction(t, body), url.Values{"name": {name}, "quantity": {quantity}})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("plain add of %s: status = %d, want 303", name, rec.Code)
	}
	return get(t, app, rec.Header().Get("Location"))
}

// addedNow is the "Added now" section, and whether there is one.
func addedNow(body string) (string, bool) {
	i := strings.Index(body, `id="added-now"`)
	if i < 0 {
		return "", false
	}
	j := strings.Index(body[i:], "</section>")
	if j < 0 {
		return body[i:], true
	}
	return body[i : i+j], true
}

func mustAddedNow(t *testing.T, body string) string {
	t.Helper()
	s, ok := addedNow(body)
	if !ok {
		t.Fatalf("there is no \"Added now\" section:\n%s", body)
	}
	return s
}

func assertNoAddedNow(t *testing.T, body string) {
	t.Helper()
	if s, ok := addedNow(body); ok {
		t.Errorf("there is an \"Added now\" section, want none:\n%s", s)
	}
}

// alreadyOnTheList is the one line of names under "Already on the list".
func alreadyOnTheList(t *testing.T, body string, memberID int64) string {
	t.Helper()
	return between(t, body, fmt.Sprintf(`id="items-member-%d"`, memberID), "</p>")
}

// S1: Added items show under "Added now", newest first, each with its
// quantity, and they leave "Already on the list".
func TestAddedNowListsThisVisitsItems(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	insertItem(t, database, tripID, "Parent 1", "Sunscreen", 1)
	parent := memberID(t, database, "Parent 1")

	start := addViewURLFor(tripID, parent)
	_, next := addInPlace(t, app, tripID, parent, start, "Towel", "1")
	reply, _ := addInPlace(t, app, tripID, parent, next, "Goggles", "2")

	for name, body := range map[string]string{"htmx reply": reply, "page": get(t, app, addedNowURL(tripID, parent,
		itemIDOf(t, database, tripID, parent, "Towel"), itemIDOf(t, database, tripID, parent, "Goggles")))} {
		section := mustAddedNow(t, body)
		if !strings.Contains(section, "Added now") {
			t.Errorf("%s: the section has no \"Added now\" heading", name)
		}
		goggles, towel := indexOf(t, section, "Goggles"), indexOf(t, section, "Towel")
		if goggles > towel {
			t.Errorf("%s: Goggles (newest) is not listed before Towel", name)
		}
		if !strings.Contains(section[goggles:towel], "2 pcs") {
			t.Errorf("%s: Goggles is not shown with 2 pcs:\n%s", name, section)
		}
		if !strings.Contains(section[towel:], "1 pc") {
			t.Errorf("%s: Towel is not shown with 1 pc:\n%s", name, section)
		}
		line := alreadyOnTheList(t, body, parent)
		if !strings.Contains(line, "Sunscreen") {
			t.Errorf("%s: \"Already on the list\" does not show Sunscreen: %s", name, line)
		}
		if strings.Contains(line, "Towel") || strings.Contains(line, "Goggles") {
			t.Errorf("%s: \"Already on the list\" repeats an item added now: %s", name, line)
		}
	}
}

// Q1 and R13: the section sits between the form and "Already on the list",
// inside the container the add form swaps.
func TestAddedNowSitsBetweenFormAndList(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	parent := memberID(t, database, "Parent 1")
	towel := insertItem(t, database, tripID, "Parent 1", "Towel", 1)

	body := get(t, app, addedNowURL(tripID, parent, towel))

	form := enclosingTag(t, body, `name="name"`, "<form")
	if !strings.Contains(form, `hx-target="#add-lists"`) {
		t.Errorf("the add form does not swap the container of both sections: %s", form)
	}
	lists := indexOf(t, body, `id="add-lists"`)
	section := indexOf(t, body, `id="added-now"`)
	line := indexOf(t, body, fmt.Sprintf(`id="items-member-%d"`, parent))
	if !(indexOf(t, body, `name="quantity"`) < lists && lists < section && section < line) {
		t.Errorf("want the form, then the container, then \"Added now\", then \"Already on the list\"")
	}
}

// S2: The view opens with nothing added now.
func TestAddedNowAbsentOnOpen(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	insertItem(t, database, tripID, "Parent 1", "Sunscreen", 1)

	assertNoAddedNow(t, get(t, app, addViewURLFor(tripID, memberID(t, database, "Parent 1"))))
}

// S3: A reload keeps what was added now: the address the browser shows after
// an add draws the same list.
func TestAddedNowSurvivesReload(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	parent := memberID(t, database, "Parent 1")

	_, next := addInPlace(t, app, tripID, parent, addViewURLFor(tripID, parent), "Towel", "1")

	if !strings.Contains(mustAddedNow(t, get(t, app, next)), "Towel") {
		t.Errorf("after a reload of %s, \"Added now\" does not list Towel", next)
	}
}

// S4: Opening the view again from the trip page starts afresh. The trip
// page's Add links to the add view without ids (19/S1 checks the link).
func TestAddedNowStartsAfreshFromTheTripPage(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	parent := memberID(t, database, "Parent 1")
	addInPlace(t, app, tripID, parent, addViewURLFor(tripID, parent), "Towel", "1")

	heading := memberHeading(t, memberSection(t, get(t, app, tripURLFor(tripID)), "Parent 1"))
	if strings.Contains(heading, "added=") {
		t.Errorf("the trip page's Add carries ids, want a fresh visit: %s", heading)
	}
	body := get(t, app, addViewURLFor(tripID, parent))
	assertNoAddedNow(t, body)
	if line := alreadyOnTheList(t, body, parent); !strings.Contains(line, "Towel") {
		t.Errorf("\"Already on the list\" does not show Towel: %s", line)
	}
}

// S5: "Added now" works without JavaScript: each plain add returns to an add
// view whose form carries the ids on.
func TestAddedNowWithoutJavaScript(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	parent := memberID(t, database, "Parent 1")

	body := get(t, app, addViewURLFor(tripID, parent))
	body = addPlain(t, app, body, "Towel", "1")
	body = addPlain(t, app, body, "Goggles", "1")

	section := mustAddedNow(t, body)
	if indexOf(t, section, "Goggles") > indexOf(t, section, "Towel") {
		t.Errorf("Goggles (newest) is not listed before Towel:\n%s", section)
	}
	line := alreadyOnTheList(t, body, parent)
	if strings.Contains(line, "Towel") || strings.Contains(line, "Goggles") {
		t.Errorf("\"Already on the list\" repeats an item added now: %s", line)
	}
}

// S6 with htmx: a refused add leaves "Added now" as it was.
func TestAddedNowKeptOnRefusalInPlace(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	parent := memberID(t, database, "Parent 1")
	_, next := addInPlace(t, app, tripID, parent, addViewURLFor(tripID, parent), "Towel", "1")

	rec := sendHTMXFrom(t, app, addItemURLFor(tripID, parent), next, url.Values{"name": {"towel"}, "quantity": {"1"}})

	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422", rec.Code)
	}
	if n := count(t, database, "item"); n != 1 {
		t.Errorf("%d items saved, want 1", n)
	}
	assertAddedNowKeptOnRefusal(t, rec.Body.String(), parent)
}

// S6 without JavaScript (20/R11): the refused add answers with the whole add
// view, which still draws "Added now" and keeps the ids in its form.
func TestAddedNowKeptOnRefusalWithoutJavaScript(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	parent := memberID(t, database, "Parent 1")
	body := addPlain(t, app, get(t, app, addViewURLFor(tripID, parent)), "Towel", "1")

	rec := send(t, app, http.MethodPost, addFormAction(t, body), url.Values{"name": {"towel"}, "quantity": {"1"}})

	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422", rec.Code)
	}
	refused := rec.Body.String()
	assertAddedNowKeptOnRefusal(t, refused, parent)
	// The next add from the refused page still knows about Towel.
	after := addPlain(t, app, refused, "Goggles", "1")
	if section := mustAddedNow(t, after); !strings.Contains(section, "Towel") || !strings.Contains(section, "Goggles") {
		t.Errorf("the add after a refusal lost the list:\n%s", section)
	}
}

func assertAddedNowKeptOnRefusal(t *testing.T, body string, parent int64) {
	t.Helper()
	if !strings.Contains(body, "Parent 1 already has") {
		t.Errorf("no message says Parent 1 already has it")
	}
	section := mustAddedNow(t, body)
	if n := strings.Count(section, ">Towel<"); n != 1 {
		t.Errorf("\"Added now\" lists Towel %d times, want once:\n%s", n, section)
	}
	if line := alreadyOnTheList(t, body, parent); strings.Contains(line, "Towel") {
		t.Errorf("\"Already on the list\" shows Towel: %s", line)
	}
}

// S11 (20/R8): anything in the address that is not one of this person's
// items on this trip is ignored, and the page still opens.
func TestAddedNowIgnoresOthersItems(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	other := insertTrip(t, database, "Levi", "2026-03-01", 5)
	parent := memberID(t, database, "Parent 1")
	book := insertItem(t, database, tripID, "Parent 2", "Book", 1)
	elsewhere := insertItem(t, database, other, "Parent 1", "Skis", 1)

	body := get(t, app, addedNowURL(tripID, parent, book, elsewhere))
	assertNoAddedNow(t, body)

	// A mix: junk, repeats and a missing id around one real item.
	towel := insertItem(t, database, tripID, "Parent 1", "Towel", 1)
	mixed := addViewURLFor(tripID, parent) + fmt.Sprintf("?added=abc,%d,,%d,%d,99999,-1", book, towel, towel)
	section := mustAddedNow(t, get(t, app, mixed))
	if n := strings.Count(section, ">Towel<"); n != 1 {
		t.Errorf("\"Added now\" lists Towel %d times, want once:\n%s", n, section)
	}
	if strings.Contains(section, "Book") || strings.Contains(section, "Skis") {
		t.Errorf("\"Added now\" shows another person's or trip's item:\n%s", section)
	}
}

// S11 on the add path, narrowed by milestone 21 (21/R3): another person's id
// stays in the address the reply gives back, since the visit may step to them,
// but their item is not shown. Another trip's ids and unknown ids drop out.
func TestAddedNowAddKeepsOnlyThisTripsIDs(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	other := insertTrip(t, database, "Levi", "2026-03-01", 5)
	parent := memberID(t, database, "Parent 1")
	book := insertItem(t, database, tripID, "Parent 2", "Book", 1)
	skis := insertItem(t, database, other, "Parent 1", "Skis", 1)

	reply, next := addInPlace(t, app, tripID, parent, addedNowURL(tripID, parent, skis, book, 9999, book), "Towel", "1")

	if section := mustAddedNow(t, reply); strings.Contains(section, "Book") || strings.Contains(section, "Skis") {
		t.Errorf("\"Added now\" shows another person's or trip's item:\n%s", section)
	}
	want := fmt.Sprintf("%d,%d", book, itemIDOf(t, database, tripID, parent, "Towel"))
	if got := addedParam(t, next); got != want {
		t.Errorf("the new address lists added=%q, want %q (Book and Towel, oldest first)", got, want)
	}
}

// S12: Changes made elsewhere show on reload: a rename shows the new name, a
// removed item drops out.
func TestAddedNowFollowsChangesElsewhere(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	parent := memberID(t, database, "Parent 1")
	_, next := addInPlace(t, app, tripID, parent, addViewURLFor(tripID, parent), "Towel", "1")
	_, next = addInPlace(t, app, tripID, parent, next, "Goggles", "1")

	// The other parent, on the trip page.
	towel := itemIDOf(t, database, tripID, parent, "Towel")
	if _, err := database.Exec("UPDATE item SET name = ?, name_key = ? WHERE id = ?",
		"Beach towel", packing.ItemKey("Beach towel"), towel); err != nil {
		t.Fatal(err)
	}
	goggles := itemIDOf(t, database, tripID, parent, "Goggles")
	if _, err := database.Exec("DELETE FROM item WHERE id = ?", goggles); err != nil {
		t.Fatal(err)
	}

	section := mustAddedNow(t, get(t, app, next))
	if !strings.Contains(section, "Beach towel") {
		t.Errorf("\"Added now\" does not show the new name Beach towel:\n%s", section)
	}
	if strings.Contains(section, "Goggles") {
		t.Errorf("\"Added now\" still lists the removed Goggles:\n%s", section)
	}
}

// S13 (20/R10): a double-tapped Add saves the item once, and both requests
// learn its id, so the second reply still lists it under "Added now". Two
// requests one after the other cannot show this (the second is refused as a
// duplicate, S6), so the save is called twice directly, as the race does.
func TestAddedNowDoubleTapSavesOnceWithOneID(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	parent := memberID(t, database, "Parent 1")
	params := db.CreateItemParams{
		TripID:         tripID,
		FamilyMemberID: parent,
		Name:           "Towel",
		NameKey:        packing.ItemKey("Towel"),
		Quantity:       1,
	}

	first, err := app.saveNewItem(context.Background(), params)
	if err != nil {
		t.Fatalf("first save: %v", err)
	}
	second, err := app.saveNewItem(context.Background(), params)
	if err != nil {
		t.Fatalf("second save (the double tap): %v", err)
	}

	if first != second {
		t.Errorf("the double tap got id %d, the first tap %d; want the saved item's id", second, first)
	}
	if want := itemIDOf(t, database, tripID, parent, "Towel"); first != want {
		t.Errorf("saveNewItem returned %d, the saved item is %d", first, want)
	}
	if n := count(t, database, "item"); n != 1 {
		t.Errorf("%d items saved, want 1", n)
	}
	section := mustAddedNow(t, get(t, app, addedNowURL(tripID, parent, first, second)))
	if n := strings.Count(section, ">Towel<"); n != 1 {
		t.Errorf("\"Added now\" lists Towel %d times, want once:\n%s", n, section)
	}
}

// Slice 2: removing from "Added now" (Q4). The contract:
//   - each "Added now" row has a button labelled "Remove {name}" in a form
//     that posts to /trips/{trip}/members/{member}/items/{item}/delete; the
//     address it posts to without JavaScript carries ?added=...;
//   - with htmx it swaps #add-lists, reads the ids from HX-Current-URL and
//     replaces the address with one that no longer lists the removed item
//     (20/R9); without JavaScript it redirects to that address;
//   - only this person's items on this trip can be removed this way.

func removeAddedURLFor(tripID, memberID, itemID int64) string {
	return fmt.Sprintf("/trips/%d/members/%d/items/%d/delete", tripID, memberID, itemID)
}

// removeForm is the form around the "Remove {name}" button in "Added now".
func removeForm(t *testing.T, body, name string) string {
	t.Helper()
	return enclosingTag(t, mustAddedNow(t, body), `aria-label="Remove `+name+`"`, "<form")
}

func addedParam(t *testing.T, address string) string {
	t.Helper()
	u, err := url.Parse(address)
	if err != nil {
		t.Fatalf("address %q: %v", address, err)
	}
	return u.Query().Get("added")
}

// S8: A parent removes a mistake from "Added now", staying on the add view.
// (The cursor going back to the name field is checked on the phone.)
func TestAddedNowRemoveInPlace(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	parent := memberID(t, database, "Parent 1")
	_, next := addInPlace(t, app, tripID, parent, addViewURLFor(tripID, parent), "Towl", "1")
	_, next = addInPlace(t, app, tripID, parent, next, "Goggles", "1")
	towl := itemIDOf(t, database, tripID, parent, "Towl")
	goggles := itemIDOf(t, database, tripID, parent, "Goggles")

	form := removeForm(t, get(t, app, next), "Towl")
	for _, want := range []string{
		`hx-post="` + removeAddedURLFor(tripID, parent, towl) + `"`,
		`hx-target="#add-lists"`,
		"focus",
	} {
		if !strings.Contains(form, want) {
			t.Errorf("remove form lacks %s: %s", want, form)
		}
	}

	rec := sendHTMXFrom(t, app, removeAddedURLFor(tripID, parent, towl), next, nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if n := count(t, database, "item"); n != 1 {
		t.Errorf("%d items left, want 1 (Goggles)", n)
	}
	reply := rec.Body.String()
	assertOnlyMemberList(t, reply, parent)
	section := mustAddedNow(t, reply)
	if strings.Contains(section, "Towl") || !strings.Contains(section, "Goggles") {
		t.Errorf("\"Added now\" does not list only Goggles:\n%s", section)
	}
	if strings.Contains(alreadyOnTheList(t, reply, parent), "Towl") {
		t.Errorf("\"Already on the list\" still shows Towl")
	}
	if push := rec.Header().Get("HX-Push-Url"); push != "" {
		t.Errorf("reply pushes a history step (%s)", push)
	}
	replaced := rec.Header().Get("HX-Replace-Url")
	if !strings.HasPrefix(replaced, addViewURLFor(tripID, parent)) {
		t.Fatalf("reply does not replace the address with the add view's: %q", replaced)
	}
	if got, want := addedParam(t, replaced), fmt.Sprint(goggles); got != want {
		t.Errorf("new address lists added=%q, want %q (the removed id dropped, R9)", got, want)
	}
}

// S9: Removing the last row hides "Added now".
func TestAddedNowRemovingLastRowHidesIt(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	parent := memberID(t, database, "Parent 1")
	insertItem(t, database, tripID, "Parent 1", "Sunscreen", 1)
	_, next := addInPlace(t, app, tripID, parent, addViewURLFor(tripID, parent), "Towl", "1")
	towl := itemIDOf(t, database, tripID, parent, "Towl")

	rec := sendHTMXFrom(t, app, removeAddedURLFor(tripID, parent, towl), next, nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	reply := rec.Body.String()
	assertNoAddedNow(t, reply)
	line := alreadyOnTheList(t, reply, parent)
	if strings.Contains(line, "Towl") || !strings.Contains(line, "Sunscreen") {
		t.Errorf("\"Already on the list\" = %s, want Sunscreen without Towl", line)
	}
}

// S10: Removing works without JavaScript: a form post, back to the add view.
func TestAddedNowRemoveWithoutJavaScript(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	parent := memberID(t, database, "Parent 1")
	body := addPlain(t, app, get(t, app, addViewURLFor(tripID, parent)), "Towl", "1")
	body = addPlain(t, app, body, "Goggles", "1")

	form := removeForm(t, body, "Towl")
	if !strings.Contains(form, `method="post"`) {
		t.Errorf("remove is not a form post (R6): %s", form)
	}
	start := strings.Index(form, `action="`) + len(`action="`)
	action := html.UnescapeString(form[start : start+strings.Index(form[start:], `"`)])

	rec := send(t, app, http.MethodPost, action, url.Values{})

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", rec.Code)
	}
	loc := rec.Header().Get("Location")
	if !strings.HasPrefix(loc, addViewURLFor(tripID, parent)) {
		t.Errorf("redirect to %q, want the add view", loc)
	}
	after := get(t, app, loc)
	section := mustAddedNow(t, after)
	if strings.Contains(section, "Towl") || !strings.Contains(section, "Goggles") {
		t.Errorf("\"Added now\" does not list only Goggles:\n%s", section)
	}
	if n := count(t, database, "item"); n != 1 {
		t.Errorf("%d items left, want 1 (Goggles)", n)
	}
}

// Security: the add view's remove reaches only this person's items on this
// trip, so a crafted request cannot remove another person's or trip's item.
func TestAddedNowRemoveOnlyThisPersonsItems(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	other := insertTrip(t, database, "Levi", "2026-03-01", 5)
	parent := memberID(t, database, "Parent 1")
	book := insertItem(t, database, tripID, "Parent 2", "Book", 1)
	skis := insertItem(t, database, other, "Parent 1", "Skis", 1)

	for _, id := range []int64{book, skis} {
		send(t, app, http.MethodPost, removeAddedURLFor(tripID, parent, id), url.Values{})
		sendHTMXFrom(t, app, removeAddedURLFor(tripID, parent, id), addedNowURL(tripID, parent, id), nil)
	}

	if n := count(t, database, "item"); n != 2 {
		t.Errorf("%d items left, want 2: another person's or trip's item was removed", n)
	}
}

// Slice 3 (code review round 1): item numbers are never reused, so an id left
// in an add view's address can never come to mean a different item.

// The database gives a new item a number no item has had before, even when
// the newest item was removed.
func TestItemNumbersAreNeverReused(t *testing.T) {
	_, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	insertItem(t, database, tripID, "Parent 1", "Sunscreen", 1)
	newest := insertItem(t, database, tripID, "Parent 1", "Towel", 1)
	if _, err := database.Exec("DELETE FROM item WHERE id = ?", newest); err != nil {
		t.Fatal(err)
	}

	next := insertItem(t, database, tripID, "Parent 1", "Book", 1)

	if next <= newest {
		t.Errorf("the new item got number %d, want above %d, the removed newest item's", next, newest)
	}
}

// The case the review found: the other parent removes an item this visit
// added and then adds one for the same person on the trip page; "Added now"
// does not show theirs.
func TestAddedNowNeverShowsAnotherVisitsItem(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	parent := memberID(t, database, "Parent 1")
	_, next := addInPlace(t, app, tripID, parent, addViewURLFor(tripID, parent), "Towel", "1")

	// The other parent, on the trip page.
	if _, err := database.Exec("DELETE FROM item WHERE id = ?", itemIDOf(t, database, tripID, parent, "Towel")); err != nil {
		t.Fatal(err)
	}
	insertItem(t, database, tripID, "Parent 1", "Book", 1)

	body := get(t, app, next)
	assertNoAddedNow(t, body)
	if line := alreadyOnTheList(t, body, parent); !strings.Contains(line, "Book") {
		t.Errorf("\"Already on the list\" does not show the other parent's Book: %s", line)
	}
}
