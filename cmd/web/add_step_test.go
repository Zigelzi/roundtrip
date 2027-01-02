package main

import (
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// Milestone 21 (spec/milestones/21-step-between-people.md), the arrows on the
// add view that step to the previous and the next person.
//
// The page contract these tests state:
//   - the arrows are links labelled "Previous: {name}" and "Next: {name}",
//     outside the add form. Their href is the person's add view with the
//     visit's ids, for use without JavaScript;
//   - with htmx an arrow GETs the person's add view (hx-get). The server reads
//     the visit's ids from the page's current address (HX-Current-URL), so an
//     arrow drawn before the latest add still carries it, and answers with the
//     part of the page inside id="add-view", preceded by a <title>. The reply
//     asks the browser to replace the address (HX-Replace-Url), never to push;
//   - id="add-view" holds the top, the form and the lists, and is what a step
//     swaps. The page's script is outside it;
//   - every address the add view writes carries the ids of the whole visit, for
//     every person. "Added now" shows only the person's own.

// attr is the value of an attribute in an opening tag.
func attr(t *testing.T, tag, name string) string {
	t.Helper()
	_, rest, ok := strings.Cut(tag, " "+name+`="`)
	if !ok {
		t.Fatalf("tag has no %s: %s", name, tag)
	}
	value, _, _ := strings.Cut(rest, `"`)
	return html.UnescapeString(value)
}

// arrow is the opening tag of the "Next" or "Previous" arrow.
func arrow(t *testing.T, body, direction string) string {
	t.Helper()
	return tagWith(t, body, `aria-label="`+direction+`: `, "<a")
}

// stepInPlace taps an arrow of body as htmx does, on a page whose address is
// current, and returns the reply and the address the browser then shows.
func stepInPlace(t *testing.T, app *application, body, current, direction string) (reply, next string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, attr(t, arrow(t, body, direction), "hx-get"), nil)
	req.Header.Set("HX-Request", "true")
	req.Header.Set("HX-Current-URL", "http://example.com"+current)
	rec := httptest.NewRecorder()
	app.routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("step %s: status = %d, want 200", direction, rec.Code)
	}
	if push := rec.Header().Get("HX-Push-Url"); push != "" {
		t.Errorf("a step pushes a history entry (%s); the phone's back would walk through the people", push)
	}
	next = rec.Header().Get("HX-Replace-Url")
	if next == "" {
		t.Fatalf("a step does not replace the address")
	}
	return rec.Body.String(), next
}

// stepPlain follows an arrow of body as a browser without JavaScript does.
func stepPlain(t *testing.T, app *application, body, direction string) string {
	t.Helper()
	return get(t, app, attr(t, arrow(t, body, direction), "href"))
}

// assertPerson checks whose add view it is: the title and the position.
func assertPerson(t *testing.T, body, name, position string) {
	t.Helper()
	if title := between(t, body, "<h1", "</h1>"); !strings.Contains(title, name) {
		t.Errorf("the title does not name %s: %s", name, title)
	}
	if !strings.Contains(body, position) {
		t.Errorf("%s's view does not show %q", name, position)
	}
}

// assertAdded checks that the recently added items show one name and not another.
func assertAdded(t *testing.T, body, want, not string) {
	t.Helper()
	section := mustAddedNow(t, body)
	if !strings.Contains(section, ">"+want+"<") {
		t.Errorf("recently added items do not show %s:\n%s", want, section)
	}
	if strings.Contains(section, ">"+not+"<") {
		t.Errorf("recently added items show %s:\n%s", not, section)
	}
}

// S1: Parent steps to the next person. (The cursor, the keyboard and the page
// being at its top are checked on a phone; autofocus and show:window:top are
// what ask for them.)
func TestStepToTheNextPerson(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	insertItem(t, database, tripID, "Parent 2", "Book", 1)
	start := addViewURLFor(tripID, memberID(t, database, "Parent 1"))
	second := memberID(t, database, "Parent 2")
	page := get(t, app, start)
	assertPerson(t, page, "Parent 1", "1 of 5")

	reply, next := stepInPlace(t, app, page, start, "Next")

	if want := addViewURLFor(tripID, second); next != want {
		t.Errorf("the address becomes %s, want %s", next, want)
	}
	if strings.Contains(reply, "<html") {
		t.Errorf("a step answers with a whole page, want only the add view")
	}
	if !strings.Contains(reply, "<title>Add for Parent 2") {
		t.Errorf("the browser's title does not follow the person")
	}
	for name, body := range map[string]string{"htmx reply": reply, "plain page": stepPlain(t, app, page, "Next")} {
		t.Run(name, func(t *testing.T) {
			assertPerson(t, body, "Parent 2", "2 of 5")
			if line := alreadyOnTheList(t, body, second); !strings.Contains(line, "Book") {
				t.Errorf("\"Already on the list\" does not show Book: %s", line)
			}
			field := inputTag(t, body, "name")
			if !strings.Contains(field, "autofocus") || !strings.Contains(field, "Parent 2") {
				t.Errorf("the name field is not focused and for Parent 2: %s", field)
			}
			if got, want := addFormAction(t, body), addItemURLFor(tripID, second); got != want {
				t.Errorf("the form posts to %s, want %s", got, want)
			}
		})
	}
}

// S1, Test notes R1: a step swaps the whole view and shows its top, and the
// page's script is not part of it, or its listener would pile up.
func TestStepSwapsTheWholeView(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	start := addViewURLFor(tripID, memberID(t, database, "Parent 1"))
	page := get(t, app, start)

	for _, direction := range []string{"Previous", "Next"} {
		tag := arrow(t, page, direction)
		if got := attr(t, tag, "hx-target"); got != "#add-view" {
			t.Errorf("%s swaps %q, want #add-view", direction, got)
		}
		if got := attr(t, tag, "hx-swap"); !strings.Contains(got, "outerHTML") || !strings.Contains(got, "show:window:top") {
			t.Errorf("%s does not swap the view and show its top: hx-swap=%q", direction, got)
		}
	}
	reply, _ := stepInPlace(t, app, page, start, "Next")
	if n := strings.Count(reply, `id="add-view"`); n != 1 {
		t.Errorf("the reply has %d add views, want 1", n)
	}
	if strings.Contains(reply, "<script") {
		t.Errorf("the reply repeats the page's script")
	}
}

// S2: Parent steps back to the previous person.
func TestStepBackToThePreviousPerson(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	start := addViewURLFor(tripID, memberID(t, database, "Parent 2"))
	page := get(t, app, start)

	reply, _ := stepInPlace(t, app, page, start, "Previous")

	assertPerson(t, reply, "Parent 1", "1 of 5")
	assertPerson(t, stepPlain(t, app, page, "Previous"), "Parent 1", "1 of 5")
}

// S3: Parent steps forward from the last person to the first.
// S9: Parent steps back from the first person to the last.
// Also Scope In 1: in between, the arrows follow the trip page's order.
func TestStepGoesAroundTheFamily(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	people := []string{"Parent 1", "Parent 2", "Child 1", "Child 2", "Family"}
	current := addViewURLFor(tripID, memberID(t, database, "Parent 1"))
	body := get(t, app, current)

	for i := 1; i <= len(people); i++ {
		at := i % len(people)
		if want := "Next: " + people[at]; attr(t, arrow(t, body, "Next"), "aria-label") != want {
			t.Errorf("the next arrow is not labelled %q", want)
		}
		body, current = stepInPlace(t, app, body, current, "Next")
		assertPerson(t, body, people[at], fmt.Sprintf("%d of 5", at+1))
	}
	body, _ = stepInPlace(t, app, body, current, "Previous")
	assertPerson(t, body, "Family", "5 of 5")
}

// S4: Parent adds an item for the person they stepped to.
func TestAddAfterSteppingGoesToThePersonShown(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	first, second := memberID(t, database, "Parent 1"), memberID(t, database, "Parent 2")
	start := addViewURLFor(tripID, first)
	reply, current := stepInPlace(t, app, get(t, app, start), start, "Next")

	form := enclosingTag(t, reply, `name="name"`, "<form")
	rec := sendHTMXFrom(t, app, attr(t, form, "hx-post"), current, url.Values{"name": {"Swimsuit"}, "quantity": {"1"}})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if body := get(t, app, addViewURLFor(tripID, second)); !strings.Contains(alreadyOnTheList(t, body, second), "Swimsuit") {
		t.Errorf("Swimsuit is not among Parent 2's items")
	}
	if body := get(t, app, start); strings.Contains(alreadyOnTheList(t, body, first), "Swimsuit") {
		t.Errorf("Swimsuit is among Parent 1's items")
	}
}

// S5: Parent steps back to a person and sees their recently added items. The
// arrows tapped are the ones drawn before each add, as on the screen: an add
// swaps only the lists, so the step must read the current address.
func TestStepBackShowsRecentlyAddedItems(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	first, second := memberID(t, database, "Parent 1"), memberID(t, database, "Parent 2")
	start := addViewURLFor(tripID, first)
	page := get(t, app, start)

	_, current := addInPlace(t, app, tripID, first, start, "Towel", "1")
	page, current = stepInPlace(t, app, page, current, "Next")
	assertNoAddedNow(t, page)
	reply, current := addInPlace(t, app, tripID, second, current, "Goggles", "1")
	assertAdded(t, reply, "Goggles", "Towel")
	page, current = stepInPlace(t, app, page, current, "Previous")

	assertAdded(t, page, "Towel", "Goggles")
	if line := alreadyOnTheList(t, page, first); strings.Contains(line, "Towel") {
		t.Errorf("\"Already on the list\" repeats Towel: %s", line)
	}
	page, _ = stepInPlace(t, app, page, current, "Next")
	assertAdded(t, page, "Goggles", "Towel")
}

// S6: Parent removes an item and the other person's recently added items stay.
func TestRemoveKeepsTheOtherPersonsRecentlyAddedItems(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	first, second := memberID(t, database, "Parent 1"), memberID(t, database, "Parent 2")
	start := addViewURLFor(tripID, first)
	_, current := addInPlace(t, app, tripID, first, start, "Towel", "1")
	page, current := stepInPlace(t, app, get(t, app, start), current, "Next")
	_, current = addInPlace(t, app, tripID, second, current, "Gogles", "1")

	rec := sendHTMXFrom(t, app, removeAddedURLFor(tripID, second, itemIDOf(t, database, tripID, second, "Gogles")), current, nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	assertNoAddedNow(t, rec.Body.String())
	current = rec.Header().Get("HX-Replace-Url")
	if got, want := addedParam(t, current), fmt.Sprint(itemIDOf(t, database, tripID, first, "Towel")); got != want {
		t.Errorf("the address lists added=%q, want %q (Towel only)", got, want)
	}
	page, _ = stepInPlace(t, app, page, current, "Previous")
	assertAdded(t, page, "Towel", "Gogles")
}

// S7: Parent finishes adding items and returns to the person they were viewing.
func TestDoneReturnsToThePersonSteppedTo(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	start := addViewURLFor(tripID, memberID(t, database, "Parent 1"))
	page, current := stepInPlace(t, app, get(t, app, start), start, "Next")
	page, _ = stepInPlace(t, app, page, current, "Next")

	want := fmt.Sprintf("%s#member-%d", tripURLFor(tripID), memberID(t, database, "Child 1"))
	if got := attr(t, linkWithText(t, page, "Done"), "href"); got != want {
		t.Errorf("Done goes to %s, want %s (Child 1)", got, want)
	}
}

// S8: Parent uses the phone's back and returns to the trip page: checked on a
// phone. stepInPlace checks the part a test can see, that a step replaces the
// address and never pushes one.

// S10: Parent steps to the next person and the item they had not added is
// dropped. The arrows sit outside the form, so what is typed is never sent.
func TestStepDropsWhatWasTyped(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	start := addViewURLFor(tripID, memberID(t, database, "Parent 1"))
	page := get(t, app, start)

	form := between(t, page, "<form", "</form>")
	if strings.Contains(form, `aria-label="Next: `) || strings.Contains(form, `aria-label="Previous: `) {
		t.Errorf("an arrow is inside the add form, so a step would send what is typed")
	}
	reply, _ := stepInPlace(t, app, page, start, "Next")
	if field := inputTag(t, reply, "name"); strings.Contains(field, ` value="`) && attr(t, field, "value") != "" {
		t.Errorf("the name field is not empty: %s", field)
	}
	if got := attr(t, inputTag(t, reply, "quantity"), "value"); got != "1" {
		t.Errorf("the quantity is %s, want 1", got)
	}
	if n := count(t, database, "item"); n != 0 {
		t.Errorf("%d items saved, want none", n)
	}
}

// S11: Parent steps on right after adding and the item is still recently
// added. The timing is checked on a phone; this checks what gives it: adds
// and steps inherit one queue from the view. A remove is on the same queue but
// never waits in it (C1): the reply it would wait for takes its form off the
// page, and htmx then never gets to the step queued behind it.
func TestAddsRemovesAndStepsShareOneQueue(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	parent := memberID(t, database, "Parent 1")
	towel := insertItem(t, database, tripID, "Parent 1", "Towel", 1)

	body := get(t, app, addedNowURL(tripID, parent, towel))

	if got := attr(t, tagWith(t, body, `id="add-view"`, "<div"), "hx-sync"); got != "this:queue all" {
		t.Errorf("the add view's hx-sync = %q, want \"this:queue all\"", got)
	}
	if got := attr(t, removeForm(t, body, "Towel"), "hx-sync"); got != "#add-view:drop" {
		t.Errorf("the remove form's hx-sync = %q, want \"#add-view:drop\"", got)
	}
	if n := strings.Count(body, "hx-sync="); n != 2 {
		t.Errorf("%d elements set hx-sync, want only the add view and the remove form", n)
	}
	view := indexOf(t, body, `id="add-view"`)
	for _, inside := range []string{`aria-label="Previous: `, `aria-label="Next: `, `name="name"`, `aria-label="Remove Towel"`} {
		if indexOf(t, body, inside) < view {
			t.Errorf("%s is outside the add view, so outside its queue", inside)
		}
	}
}

// C2: a name first added during this visit is suggested for the next person.
func TestStepSuggestsNamesAddedThisVisit(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	parent := memberID(t, database, "Parent 1")
	start := addViewURLFor(tripID, parent)
	page := get(t, app, start)
	_, current := addInPlace(t, app, tripID, parent, start, "Snorkel", "1")

	reply, _ := stepInPlace(t, app, page, current, "Next")

	if !strings.Contains(reply, `<option value="Snorkel">`) {
		t.Errorf("Snorkel, just added for Parent 1, is not suggested for Parent 2")
	}
	if n := strings.Count(reply, `id="item-names"`); n != 1 {
		t.Errorf("the reply has %d suggestion lists, want 1", n)
	}
}

// S12: Parent steps between people with JavaScript turned off.
func TestStepWithoutJavaScript(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	body := get(t, app, addViewURLFor(tripID, memberID(t, database, "Parent 1")))

	body = addPlain(t, app, body, "Towel", "1")
	body = stepPlain(t, app, body, "Next")
	assertNoAddedNow(t, body)
	body = addPlain(t, app, body, "Goggles", "1")
	assertAdded(t, body, "Goggles", "Towel")
	body = stepPlain(t, app, body, "Previous")

	assertAdded(t, body, "Towel", "Goggles")
}

// S6 and R4 without JavaScript: a refused add and a remove for one person both
// keep the other person's recently added items.
func TestRefusalAndRemoveWithoutJavaScriptKeepTheVisit(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	body := addPlain(t, app, get(t, app, addViewURLFor(tripID, memberID(t, database, "Parent 1"))), "Towel", "1")
	body = addPlain(t, app, stepPlain(t, app, body, "Next"), "Gogles", "1")

	refused := send(t, app, http.MethodPost, addFormAction(t, body), url.Values{"name": {"gogles"}, "quantity": {"1"}})
	if refused.Code != http.StatusUnprocessableEntity {
		t.Fatalf("refused add: status = %d, want 422", refused.Code)
	}
	body = refused.Body.String()
	assertAdded(t, stepPlain(t, app, body, "Previous"), "Towel", "Gogles")

	removed := send(t, app, http.MethodPost, attr(t, removeForm(t, body, "Gogles"), "action"), url.Values{})
	if removed.Code != http.StatusSeeOther {
		t.Fatalf("remove: status = %d, want 303", removed.Code)
	}
	body = get(t, app, removed.Header().Get("Location"))
	assertPerson(t, body, "Parent 2", "2 of 5")
	assertNoAddedNow(t, body)
	assertAdded(t, stepPlain(t, app, body, "Previous"), "Towel", "Gogles")
}

// S13: Parent reloads after stepping and keeps the person and the recently
// added items.
func TestReloadAfterStepping(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	first, second := memberID(t, database, "Parent 1"), memberID(t, database, "Parent 2")
	start := addViewURLFor(tripID, first)
	_, current := addInPlace(t, app, tripID, first, start, "Towel", "1")
	_, current = stepInPlace(t, app, get(t, app, start), current, "Next")
	_, current = addInPlace(t, app, tripID, second, current, "Goggles", "1")

	body := get(t, app, current)

	assertPerson(t, body, "Parent 2", "2 of 5")
	assertAdded(t, body, "Goggles", "Towel")
	back, _ := stepInPlace(t, app, body, current, "Previous")
	assertAdded(t, back, "Towel", "Goggles")
}

// Scope In 3 (R9): a message about a refused add is gone after a step.
func TestStepClearsAnEarlierMessage(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	insertItem(t, database, tripID, "Parent 1", "Sunscreen", 1)
	parent := memberID(t, database, "Parent 1")
	start := addViewURLFor(tripID, parent)
	refused := send(t, app, http.MethodPost, addItemURLFor(tripID, parent), url.Values{"name": {"sunscreen"}, "quantity": {"1"}})
	if refused.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", refused.Code)
	}

	reply, _ := stepInPlace(t, app, refused.Body.String(), start, "Next")

	if strings.Contains(reply, `role="alert"`) || strings.Contains(reply, "already has") {
		t.Errorf("the message is still shown after a step")
	}
}

// Scope In 6 (Q2): the top is a bar with "Adding items" and Done, then a row
// with the name between the two arrows.
func TestAddViewTopFollowsTheDesign(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)

	top := pageHeader(t, get(t, app, addViewURLFor(tripID, memberID(t, database, "Parent 1"))))

	last := -1
	for _, part := range []string{"Adding items", ">Done<", `aria-label="Previous: Family"`, "<h1", "1 of 5", `aria-label="Next: Parent 2"`} {
		at := indexOf(t, top, part)
		if at < last {
			t.Errorf("%s is out of order in the top", part)
		}
		last = at
	}
}
