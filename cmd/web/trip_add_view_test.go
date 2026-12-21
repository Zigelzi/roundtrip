package main

import (
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// Milestone 19 (spec/milestones/19-add-view.md), the add view per person.
//
// The page contract these tests state:
//   - the add view lives at /trips/{trip}/members/{member}/add;
//   - its form posts to the same address as before,
//     /trips/{trip}/members/{member}/items, and htmx swaps the person's list,
//     id="items-member-{member}";
//   - messages go in an element with id="add-errors", which sits under the
//     name field; an htmx reply refreshes it out of band, so a later add
//     clears an earlier message without replacing the focused field.

func addViewURLFor(tripID, memberID int64) string {
	return fmt.Sprintf("/trips/%d/members/%d/add", tripID, memberID)
}

func addItemURLFor(tripID, memberID int64) string {
	return fmt.Sprintf("/trips/%d/members/%d/items", tripID, memberID)
}

// indexOf is the position of marker in body, failing the test when absent.
func indexOf(t *testing.T, body, marker string) int {
	t.Helper()
	i := strings.Index(body, marker)
	if i < 0 {
		t.Fatalf("page has no %s", marker)
	}
	return i
}

// S1: A parent opens the add view for a person. (The cursor and keyboard are
// checked on a phone; the autofocus attribute is what asks for them.)
func TestAddViewOpensForAPerson(t *testing.T) {
	app, database := newTestApp(t)
	earlier := insertTrip(t, database, "Levi", "2026-03-01", 5)
	insertItem(t, database, earlier, "Parent 2", "Rain jacket", 1)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	insertItem(t, database, tripID, "Parent 1", "Sunscreen", 1)
	insertItem(t, database, tripID, "Parent 1", "Hat", 1)
	parent := memberID(t, database, "Parent 1")

	// The trip page's Add sits in Parent 1's heading and opens the view.
	trip := get(t, app, tripURLFor(tripID))
	heading := memberHeading(t, memberSection(t, trip, "Parent 1"))
	if want := `href="` + addViewURLFor(tripID, parent) + `"`; !strings.Contains(heading, want) {
		t.Errorf("Parent 1's heading has no Add link to %s:\n%s", addViewURLFor(tripID, parent), heading)
	}

	body := get(t, app, addViewURLFor(tripID, parent))

	title := between(t, body, "<h1", "</h1>")
	if !strings.Contains(title, "Parent 1") {
		t.Errorf("add view title does not name Parent 1: %s", title)
	}
	name := inputTag(t, body, "name")
	if !strings.Contains(name, "autofocus") {
		t.Errorf("name field is not focused when the view opens: %s", name)
	}
	if qty := inputTag(t, body, "quantity"); !strings.Contains(qty, `value="1"`) {
		t.Errorf("quantity does not start at 1: %s", qty)
	}
	list := indexOf(t, body, fmt.Sprintf(`id="items-member-%d"`, parent))
	if indexOf(t, body, `name="name"`) > list || indexOf(t, body, `name="quantity"`) > list {
		t.Errorf("the name field and stepper are not above the items")
	}
	for _, item := range []string{"Sunscreen", "Hat"} {
		if !strings.Contains(body[list:], item) {
			t.Errorf("add view does not list %s", item)
		}
	}
	// Today's suggestions: names from earlier trips, linked to the field.
	if !strings.Contains(name, `list="item-names"`) {
		t.Errorf("name field is not linked to the suggestions: %s", name)
	}
	if !strings.Contains(body, `<option value="Rain jacket">`) {
		t.Errorf("add view does not suggest the earlier item name Rain jacket")
	}
}

// S1, Scope In 2 and Out 4: the add view has no packing bar, and "Already on
// the list" is for looking, not for removing or editing. (20 lets the items
// added now be removed, not these.)
func TestAddViewHasNoBarAndNoRowActions(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	insertItem(t, database, tripID, "Parent 1", "Sunscreen", 1)

	body := get(t, app, addViewURLFor(tripID, memberID(t, database, "Parent 1")))

	if strings.Contains(body, `id="packing-bar"`) {
		t.Errorf("add view shows the packing bar")
	}
	if strings.Contains(body, `aria-label="Remove Sunscreen"`) || strings.Contains(body, `aria-label="Edit Sunscreen"`) {
		t.Errorf("add view lets a row be removed or edited; it is a place to add")
	}
}

// R15: the person's items show as one line under "Already on the list", as
// on the design canvas (C1): names in the list's order, a quantity above 1 as
// "×2", and "Nothing yet." for a person with no items.
func TestAddViewListsItemsAsOneLine(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	insertItem(t, database, tripID, "Parent 1", "Hat", 1)
	insertItem(t, database, tripID, "Parent 1", "Shoes", 2)

	body := get(t, app, addViewURLFor(tripID, memberID(t, database, "Parent 1")))
	list := body[indexOf(t, body, fmt.Sprintf(`id="items-member-%d"`, memberID(t, database, "Parent 1"))):]

	if !strings.Contains(list, "Already on the list") {
		t.Errorf("add view has no \"Already on the list\" heading:\n%s", list)
	}
	if !strings.Contains(list, "Hat, Shoes ×2") {
		t.Errorf("add view does not list the items as \"Hat, Shoes ×2\":\n%s", list)
	}
	if strings.Contains(list, "<li") {
		t.Errorf("add view lists items as rows, want one line")
	}

	empty := get(t, app, addViewURLFor(tripID, memberID(t, database, "Parent 2")))
	if !strings.Contains(empty, "Nothing yet.") {
		t.Errorf("add view for a person with no items does not say \"Nothing yet.\"")
	}
}

// Q1: the trip page has no add field under a person any more.
func TestTripPageHasNoAddForm(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)

	body := get(t, app, tripURLFor(tripID))

	for _, member := range familyMembers {
		if strings.Contains(memberSection(t, body, member), `name="name"`) {
			t.Errorf("%s's section still has an add field", member)
		}
	}
}

// S2: A parent adds an item from the add view (plain form, Q8): the add goes
// back to the add view, which lists it with an empty field and quantity 1.
func TestAddFromAddView(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	parent := memberID(t, database, "Parent 1")

	rec := send(t, app, http.MethodPost, addItemURLFor(tripID, parent), url.Values{"name": {"Swimsuit"}, "quantity": {"2"}})

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", rec.Code)
	}
	// 20: back to the add view, carrying the new item's id for "Added now".
	swimsuit := itemIDOf(t, database, tripID, parent, "Swimsuit")
	if loc, want := rec.Header().Get("Location"), addedNowURL(tripID, parent, swimsuit); loc != want {
		t.Errorf("redirect to %q, want %q (back to the add view)", loc, want)
	}
	body := get(t, app, addedNowURL(tripID, parent, swimsuit))
	if section := mustAddedNow(t, body); !strings.Contains(section, "Swimsuit") || !strings.Contains(section, "2 pcs") {
		t.Errorf("add view does not list Swimsuit with 2 pcs under \"Added now\":\n%s", section)
	}
	if name := inputTag(t, body, "name"); strings.Contains(name, `value="Swimsuit"`) {
		t.Errorf("name field is not empty after the add: %s", name)
	}
	if qty := inputTag(t, body, "quantity"); !strings.Contains(qty, `value="1"`) {
		t.Errorf("quantity is not back to 1: %s", qty)
	}
}

// S2 with htmx: the reply is the person's list and an emptied message area,
// not the form, so the focused field and the keyboard stay put.
func TestAddFromAddViewInPlace(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	parent := memberID(t, database, "Parent 1")

	body := get(t, app, addViewURLFor(tripID, parent))
	form := enclosingTag(t, body, `name="name"`, "<form")
	for _, want := range []string{
		`hx-post="` + addItemURLFor(tripID, parent) + `"`,
		`hx-target="#add-lists"`, // 20/R13: both sections
	} {
		if !strings.Contains(form, want) {
			t.Errorf("add form lacks %s: %s", want, form)
		}
	}

	rec := sendHTMX(t, app, addItemURLFor(tripID, parent), url.Values{"name": {"Swimsuit"}, "quantity": {"2"}})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	reply := rec.Body.String()
	assertOnlyMemberList(t, reply, parent)
	if section := mustAddedNow(t, reply); !strings.Contains(section, "Swimsuit") || !strings.Contains(section, "2 pcs") {
		t.Errorf("reply does not list Swimsuit with 2 pcs under \"Added now\":\n%s", reply)
	}
	errs := tagWith(t, reply, `id="add-errors"`, "<")
	if !strings.Contains(errs, `hx-swap-oob`) {
		t.Errorf("reply does not clear the message area out of band: %s", errs)
	}
	if strings.Contains(reply, `id="packing-bar"`) {
		t.Errorf("reply carries the packing bar, which the add view does not have")
	}
}

// S3: A parent adds several items in a row; each reply holds all of them.
func TestAddSeveralInARow(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	parent := memberID(t, database, "Parent 1")

	sendHTMX(t, app, addItemURLFor(tripID, parent), url.Values{"name": {"Towel"}, "quantity": {"1"}})
	rec := sendHTMX(t, app, addItemURLFor(tripID, parent), url.Values{"name": {"Goggles"}, "quantity": {"1"}})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	for _, item := range []string{"Towel", "Goggles"} {
		if !strings.Contains(rec.Body.String(), item) {
			t.Errorf("reply to the second add does not list %s", item)
		}
	}
}

// S5: Done returns to the trip page at the person's section, which shows the
// new item. (Landing there on a phone is part of the phone check.)
func TestDoneReturnsToTheTripPage(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	parent := memberID(t, database, "Parent 1")
	send(t, app, http.MethodPost, addItemURLFor(tripID, parent), url.Values{"name": {"Swimsuit"}, "quantity": {"1"}})

	body := get(t, app, addViewURLFor(tripID, parent))

	done := linkWithText(t, body, "Done")
	if want := fmt.Sprintf(`href="/trips/%d#member-%d"`, tripID, parent); !strings.Contains(done, want) {
		t.Errorf("Done does not link to Parent 1's section (%s): %s", want, done)
	}
	if !strings.Contains(memberSection(t, get(t, app, tripURLFor(tripID)), "Parent 1"), "Swimsuit") {
		t.Errorf("trip page does not list Swimsuit under Parent 1")
	}
}

// S6 and S7: a refused add answers with the add view, the message right under
// the name field (above the stepper and the items), and what was typed kept.
func TestAddViewRefusesWithMessageUnderTheField(t *testing.T) {
	tests := []struct {
		name, itemName, quantity, wantMessage string
	}{
		{"name the person already has", "sunscreen", "1", "Parent 1 already has"},
		{"empty name", "  ", "1", "Enter an item name"},
		{"quantity below 1", "Socks", "0", "Quantity must be a whole number, at least 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, database := newTestApp(t)
			tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
			insertItem(t, database, tripID, "Parent 1", "Sunscreen", 1)
			parent := memberID(t, database, "Parent 1")

			rec := send(t, app, http.MethodPost, addItemURLFor(tripID, parent), url.Values{"name": {tt.itemName}, "quantity": {tt.quantity}})

			if rec.Code != http.StatusUnprocessableEntity {
				t.Errorf("status = %d, want 422", rec.Code)
			}
			if n := count(t, database, "item"); n != 1 {
				t.Errorf("%d items saved, want 1", n)
			}
			body := rec.Body.String()
			if title := between(t, body, "<h1", "</h1>"); !strings.Contains(title, "Parent 1") {
				t.Errorf("refused add does not answer with Parent 1's add view: %s", title)
			}
			msg := indexOf(t, body, html.EscapeString(tt.wantMessage))
			if msg < indexOf(t, body, `name="name"`) || msg > indexOf(t, body, `name="quantity"`) {
				t.Errorf("message %q is not right under the name field", tt.wantMessage)
			}
			if strings.TrimSpace(tt.itemName) != "" {
				if name := inputTag(t, body, "name"); !strings.Contains(name, `value="`+tt.itemName+`"`) {
					t.Errorf("typed name is not kept: %s", name)
				}
			}
		})
	}
}

// S6 with htmx: the refusal comes back as the message area, out of band, and
// leaves the form alone so the field keeps focus.
func TestAddViewRefusesInPlace(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	insertItem(t, database, tripID, "Parent 1", "Sunscreen", 1)
	parent := memberID(t, database, "Parent 1")

	rec := sendHTMX(t, app, addItemURLFor(tripID, parent), url.Values{"name": {"sunscreen"}, "quantity": {"1"}})

	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422", rec.Code)
	}
	reply := rec.Body.String()
	assertOnlyMemberList(t, reply, parent)
	errs := between(t, reply, `id="add-errors"`, "</div>")
	if !strings.Contains(errs, "Parent 1 already has") {
		t.Errorf("message area does not say Parent 1 already has it:\n%s", errs)
	}
	if count(t, database, "item") != 1 {
		t.Errorf("the duplicate was saved")
	}
}

// S8: a family member that does not exist, or a trip that does not, has no
// add view. (Who is going is not stored, 07; every member has a section.)
func TestAddViewForMissingMemberOrTrip(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)

	for path, want := range map[string]string{
		addViewURLFor(tripID, 999):                                "Family member not found",
		addViewURLFor(999, memberID(t, database, "Parent 1")):     "Trip not found",
		fmt.Sprintf("/trips/%d/members/not-a-number/add", tripID): "Family member not found",
	} {
		rec := send(t, app, http.MethodGet, path, nil)
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s: status = %d, want 404", path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("GET %s: page does not say %q", path, want)
		}
	}
}

// S10 (observable part): the add view reloads when the phone restores it from
// memory, as the trip page does, so back after Done shows current items.
func TestAddViewReloadsWhenRestored(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)

	body := get(t, app, addViewURLFor(tripID, memberID(t, database, "Parent 1")))

	if !strings.Contains(body, "pageshow") || !strings.Contains(body, "persisted") {
		t.Errorf("add view does not reload when restored from the back-forward cache")
	}
}
