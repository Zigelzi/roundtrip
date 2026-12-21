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

// Milestone 04 (spec/milestones/04-trip-basics.md), slice 3: changing an
// item's quantity, S8 to S10.
//
// Page contract these tests rely on:
//   - Each item row has a <button aria-label="Edit NAME"> that
//     opens the row for editing, next to the existing "Remove NAME" button.
//   - The trip page with ?edit=ITEM_ID shows that row in edit mode: an input
//     aria-label="New quantity for NAME" named "quantity", in a form that
//     posts to /trips/TRIP/items/ITEM, a Save button and a Cancel
//     link back to the plain trip page at that row (#item-ITEM). Every
//     other row's Change and Remove buttons are disabled; the add forms are
//     not.
//   - Saving without htmx redirects (303) back to the trip page.

func quantityURL(tripID, itemID int64) string {
	return fmt.Sprintf("/trips/%d/items/%d", tripID, itemID)
}

func editURL(tripID, itemID int64) string {
	return fmt.Sprintf("/trips/%d?edit=%d", tripID, itemID)
}

func saveQuantity(t *testing.T, app *application, tripID, itemID int64, quantity string) *httptest.ResponseRecorder {
	t.Helper()
	return send(t, app, http.MethodPost, quantityURL(tripID, itemID), url.Values{"quantity": {quantity}})
}

// S8: Parent changes an item's quantity while planning.
func TestChangeItemQuantity(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	underwear := insertItem(t, database, tripID, "Parent 1", "Underwear", 4)
	book := insertItem(t, database, tripID, "Parent 1", "Book", 1)
	toothbrush := insertItem(t, database, tripID, "Parent 1", "Toothbrush", 1)
	packItem(t, database, toothbrush)

	// The row opens for editing with its current quantity.
	section := memberSection(t, get(t, app, editURL(tripID, underwear)), "Parent 1")
	if tag := inputTagLabelled(t, section, "New quantity for Underwear"); !strings.Contains(tag, `value="4"`) {
		t.Errorf("edit field does not start at 4: %s", tag)
	}
	if !strings.Contains(section, fmt.Sprintf(`action="%s"`, quantityURL(tripID, underwear))) {
		t.Errorf("edit form does not post to %s", quantityURL(tripID, underwear))
	}

	for _, c := range []struct {
		id   int64
		name string
		to   string
	}{
		{underwear, "Underwear", "5"},
		{book, "Book", "2"},
		{toothbrush, "Toothbrush", "2"},
	} {
		rec := saveQuantity(t, app, tripID, c.id, c.to)
		if rec.Code != http.StatusSeeOther {
			t.Fatalf("save %s: status = %d, want 303", c.name, rec.Code)
		}
		if loc := rec.Header().Get("Location"); !strings.HasPrefix(loc, tripURLFor(tripID)) {
			t.Errorf("save %s redirects to %q, want the trip page", c.name, loc)
		}
	}

	for _, c := range []struct {
		id   int64
		want int
	}{{underwear, 5}, {book, 2}, {toothbrush, 2}} {
		var q int
		database.QueryRow("SELECT quantity FROM item WHERE id = ?", c.id).Scan(&q)
		if q != c.want {
			t.Errorf("item %d quantity = %d, want %d", c.id, q, c.want)
		}
	}
	section = memberSection(t, get(t, app, tripURLFor(tripID)), "Parent 1")
	for _, want := range []string{"5 pcs", "2 pcs"} {
		if !strings.Contains(section, want) {
			t.Errorf("trip page does not show %q", want)
		}
	}
	if s := itemStatus(t, database, toothbrush); s != "packed" {
		t.Errorf("Toothbrush status = %q after changing its quantity, want packed", s)
	}
}

// Changing a quantity through another trip's URL must not touch the item.
func TestChangeQuantityOnlyOnItsOwnTrip(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	other := insertTrip(t, database, "Levi", "2026-12-20", 5)
	item := insertItem(t, database, tripID, "Parent 1", "Underwear", 4)

	if rec := saveQuantity(t, app, other, item, "9"); rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
	if rec := saveQuantity(t, app, other, item, "0"); rec.Code != http.StatusNotFound {
		t.Errorf("invalid quantity through another trip: status = %d, want 404", rec.Code)
	}

	var q int
	database.QueryRow("SELECT quantity FROM item WHERE id = ?", item).Scan(&q)
	if q != 4 {
		t.Errorf("quantity = %d after a save through another trip's URL, want 4", q)
	}
}

// S9: An invalid quantity is refused.
func TestInvalidQuantityIsRefused(t *testing.T) {
	for _, input := range []string{"0", "-1", "2.5", "abc"} {
		t.Run(input, func(t *testing.T) {
			app, database := newTestApp(t)
			tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
			underwear := insertItem(t, database, tripID, "Parent 1", "Underwear", 4)

			rec := saveQuantity(t, app, tripID, underwear, input)

			if rec.Code != http.StatusUnprocessableEntity {
				t.Errorf("status = %d, want 422", rec.Code)
			}
			body := rec.Body.String()
			if want := html.EscapeString("Quantity must be a whole number, at least 1."); !strings.Contains(body, want) {
				t.Errorf("reply does not explain the problem")
			}
			// The row stays open so the parent can correct it.
			inputTagLabelled(t, body, "New quantity for Underwear")
			var q int
			database.QueryRow("SELECT quantity FROM item WHERE id = ?", underwear).Scan(&q)
			if q != 4 {
				t.Errorf("quantity = %d, want it kept at 4", q)
			}
		})
	}
}

// S10: Only one item is edited at a time.
func TestOnlyOneItemIsEditedAtATime(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	underwear := insertItem(t, database, tripID, "Parent 1", "Underwear", 4)
	insertItem(t, database, tripID, "Parent 1", "Socks", 4)
	insertItem(t, database, tripID, "Parent 2", "Underwear", 4)

	body := get(t, app, editURL(tripID, underwear))
	p1 := memberSection(t, body, "Parent 1")
	p2 := memberSection(t, body, "Parent 2")

	// Other rows, in the same section and in another, are locked.
	for _, c := range []struct{ section, label string }{
		{p1, "Edit Socks"},
		{p1, "Remove Socks"},
		{p2, "Edit Underwear"},
		{p2, "Remove Underwear"},
	} {
		if tag := buttonTag(t, c.section, c.label); !strings.Contains(tag, "disabled") {
			t.Errorf("%q is not disabled while another row is edited: %s", c.label, tag)
		}
	}
	// Adding a new item still works (T2): since milestone 19 that is the Add
	// link in Parent 2's heading, which opens the add view and leaves the open
	// row unsaved (19/R9).
	if want := fmt.Sprintf(`href="/trips/%d/members/%d/add"`, tripID, memberID(t, database, "Parent 2")); !strings.Contains(memberHeading(t, p2), want) {
		t.Errorf("Parent 2's heading has no Add link while a row is edited")
	}
	// Cancel goes back to the plain trip page (no ?edit), at the same row.
	if !strings.Contains(p1, fmt.Sprintf(`href="%s#item-%d"`, tripURLFor(tripID), underwear)) || !strings.Contains(p1, "Cancel") {
		t.Errorf("edit row has no Cancel link back to the trip page")
	}
	after := get(t, app, tripURLFor(tripID))
	for _, c := range []struct{ member, label string }{
		{"Parent 1", "Edit Underwear"},
		{"Parent 1", "Edit Socks"},
		{"Parent 1", "Remove Socks"},
		{"Parent 2", "Remove Underwear"},
	} {
		if tag := buttonTag(t, memberSection(t, after, c.member), c.label); strings.Contains(tag, "disabled") {
			t.Errorf("%q is still disabled after leaving edit mode: %s", c.label, tag)
		}
	}
}
