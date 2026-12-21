package main

import (
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// Milestone 01 (spec/milestones/01-packing-list.md), adding and removing items
// with htmx, in place.

// S15 (automated part): adding and removing items in place. Whether the name
// field keeps focus on a phone is checked manually (see the spec).

// 19: the add form moved to the add view; its wiring is checked in
// trip_add_view_test.go. Both pages still load htmx.
func TestPagesLoadHTMX(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)

	for _, path := range []string{tripURLFor(tripID), addViewURLFor(tripID, memberID(t, database, "Parent 1"))} {
		if !strings.Contains(get(t, app, path), `src="/static/htmx.min.js"`) {
			t.Errorf("%s does not load htmx", path)
		}
	}
}

func TestAddItemInPlaceRepliesWithOnlyTheList(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	parent := memberID(t, database, "Parent 1")

	rec := sendHTMX(t, app, fmt.Sprintf("/trips/%d/members/%d/items", tripID, parent), url.Values{"name": {"Underwear"}, "quantity": {"4"}})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	assertOnlyMemberList(t, rec.Body.String(), parent)
	// 20: the new item shows under "Added now" with its quantity.
	if section := mustAddedNow(t, rec.Body.String()); !strings.Contains(section, "Underwear") || !strings.Contains(section, "4 pcs") {
		t.Errorf("reply does not list Underwear with 4 pcs under \"Added now\":\n%s", section)
	}
	if n := count(t, database, "item"); n != 1 {
		t.Errorf("%d items saved, want 1", n)
	}
}

func TestAddItemInPlaceExplainsErrors(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	parent := memberID(t, database, "Parent 1")

	rec := sendHTMX(t, app, fmt.Sprintf("/trips/%d/members/%d/items", tripID, parent), url.Values{"name": {"Socks"}, "quantity": {"0"}})

	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422", rec.Code)
	}
	assertOnlyMemberList(t, rec.Body.String(), parent)
	// 19/R3: the message goes in the area under the name field.
	errs := between(t, rec.Body.String(), `id="add-errors"`, "</div>")
	if want := html.EscapeString("Quantity must be a whole number, at least 1"); !strings.Contains(errs, want) {
		t.Errorf("message area does not explain the problem:\n%s", errs)
	}
}

func TestRemoveItemInPlaceRepliesWithOnlyTheList(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	item := insertItem(t, database, tripID, "Parent 1", "Underwear", 4)
	insertItem(t, database, tripID, "Parent 1", "Socks", 2)

	rec := sendHTMX(t, app, fmt.Sprintf("/trips/%d/items/%d/delete", tripID, item), nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	assertOnlyMemberList(t, body, memberID(t, database, "Parent 1"))
	if strings.Contains(body, "Underwear") || !strings.Contains(body, "Socks") {
		t.Errorf("reply should list Socks but not Underwear:\n%s", body)
	}
}

// assertOnlyMemberList checks a reply is just one member's item list: not a
// whole page, and without the add form (which must stay put to keep focus).
func assertOnlyMemberList(t *testing.T, body string, memberID int64) {
	t.Helper()
	if strings.Contains(body, "<html") {
		t.Errorf("reply is a whole page, want only the member's list")
	}
	if strings.Contains(body, `name="name"`) {
		t.Errorf("reply contains the add form; replacing it would lose focus")
	}
	if want := fmt.Sprintf(`id="items-member-%d"`, memberID); !strings.Contains(body, want) {
		t.Errorf("reply lacks %s", want)
	}
}

// S16 (automated part): the − and + buttons exist next to the quantity and
// are type="button". A button's default type is submit, so otherwise a
// tap would add the item instead of changing the number.
func TestQuantityStepperButtonsDoNotSubmit(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)

	// 19: the add form's stepper is on the add view now.
	section := get(t, app, addViewURLFor(tripID, memberID(t, database, "Parent 1")))

	for _, label := range []string{"Decrease quantity", "Increase quantity"} {
		tag := buttonTag(t, section, label)
		if !strings.Contains(tag, `type="button"`) {
			t.Errorf("%q button would submit the form: %s", label, tag)
		}
	}
}

// In `make dev`, templ's live-reload proxy injects a script into every HTML
// reply. htmx fragments must opt out, or each swap would wrap the list in
// <html><body> and add another reload script. Full pages keep the script.
func TestHTMXRepliesSkipDevReloadInjection(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	parent := memberID(t, database, "Parent 1")

	rec := sendHTMX(t, app, fmt.Sprintf("/trips/%d/members/%d/items", tripID, parent), url.Values{"name": {"Socks"}, "quantity": {"1"}})
	if got := rec.Header().Get("templ-skip-modify"); got != "true" {
		t.Errorf("htmx reply templ-skip-modify = %q, want \"true\"", got)
	}

	page := send(t, app, http.MethodGet, tripURLFor(tripID), nil)
	if got := page.Header().Get("templ-skip-modify"); got != "" {
		t.Errorf("full page has templ-skip-modify = %q; it would lose live reload", got)
	}
}
