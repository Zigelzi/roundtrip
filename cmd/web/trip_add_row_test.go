package main

import (
	"fmt"
	"strings"
	"testing"
)

// Milestone 24 (spec/milestones/24-add-at-list-end.md), the "Add an item" row
// at the end of each person's list on the trip page.
//
// The page contract these tests state:
//   - each person's section on the trip page ends with a link "Add an item",
//     labelled "Add an item for {name}", to their add view;
//   - it is inside the part of the section that removing an item swaps, since
//     the fixed name only reaches as far as that part does;
//   - while an item is open for editing the row stays, faded, as a link with no
//     href and aria-disabled="true".
//
// The name row without Add (S4) and the room above an item (S6) are in
// name_in_view_test.go.

// assertAddRowLast checks that a person's add row comes after before, with
// nothing else to tap behind it, and that there is only one.
func assertAddRowLast(t *testing.T, html, member, before string) {
	t.Helper()
	label := `aria-label="Add an item for ` + member + `"`
	if n := strings.Count(html, label); n != 1 {
		t.Fatalf("%s has %d add rows, want 1:\n%s", member, n, html)
	}
	last := strings.LastIndex(html, before)
	if last < 0 {
		t.Fatalf("%s: no %q in:\n%s", member, before, html)
	}
	row := strings.Index(html, label)
	if row < last {
		t.Errorf("%s: the add row is above %q", member, before)
	}
	rest := html[row:]
	if !strings.Contains(rest, "Add an item\n") && !strings.Contains(rest, "Add an item<") {
		t.Errorf("%s: the row does not say \"Add an item\"", member)
	}
	for _, tag := range []string{"<a ", "<button", "<li"} {
		if strings.Contains(rest, tag) {
			t.Errorf("%s: there is a %s after the add row", member, tag)
		}
	}
}

// S1: Parent opens the add view from the end of a person's list on the trip
// page.
func TestTripAddRowOpensTheAddView(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	insertItem(t, database, tripID, "Parent 2", "Book", 1)

	trip := get(t, app, tripURLFor(tripID))

	assertAddRowLast(t, memberSection(t, trip, "Parent 2"), "Parent 2", "Remove Book")
	assertPerson(t, get(t, app, attr(t, addRow(t, trip, "Parent 2"), "href")), "Parent 2", "2 of 5")
}

// S2: Parent sees the add row for a person with no items.
func TestTripAddRowForAPersonWithNoItems(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)

	body := get(t, app, tripURLFor(tripID))

	for _, member := range familyMembers {
		assertAddRowLast(t, memberSection(t, body, member), member, "No items yet.")
	}
}

// S3: Parent adds an item from the end of the list and finds it there after
// Done.
func TestAddFromTripPageAndDone(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	insertItem(t, database, tripID, "Parent 1", "Socks", 4)
	parent := memberID(t, database, "Parent 1")
	start := attr(t, addRow(t, get(t, app, tripURLFor(tripID)), "Parent 1"), "href")

	_, current := addInPlace(t, app, tripID, parent, start, "Towel", "1")

	assertDone(t, "from the trip page", get(t, app, current), fmt.Sprintf("%s#member-%d", tripURLFor(tripID), parent))
	section := memberSection(t, get(t, app, tripURLFor(tripID)), "Parent 1")
	if indexOf(t, section, "Remove Towel") < indexOf(t, section, "Remove Socks") {
		t.Errorf("Towel is not the last item on Parent 1's list")
	}
	assertAddRowLast(t, section, "Parent 1", "Remove Towel")
}

// S5: Parent edits an item and cannot tap the add rows until they finish.
func TestAddRowsAreLockedWhileAnItemIsEdited(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	socks := insertItem(t, database, tripID, "Parent 1", "Socks", 4)

	editing := get(t, app, editURL(tripID, socks))
	for _, member := range familyMembers {
		row := addRow(t, editing, member)
		if strings.Contains(row, "href=") || !strings.Contains(row, `aria-disabled="true"`) {
			t.Errorf("%s: the add row can be tapped while an item is edited: %s", member, row)
		}
		if !hasClass(t, row, "opacity-40") {
			t.Errorf("%s: the add row is not faded while an item is edited: %s", member, row)
		}
	}

	after := get(t, app, tripURLFor(tripID))
	for _, member := range familyMembers {
		row := addRow(t, after, member)
		if !strings.Contains(row, "href=") || strings.Contains(row, "aria-disabled") || hasClass(t, row, "opacity-40") {
			t.Errorf("%s: the add row is still locked with nothing open: %s", member, row)
		}
	}
}

// S7: Parent removes a person's last item and the add row stays.
func TestAddRowStaysAfterRemovingTheLastItem(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	socks := insertItem(t, database, tripID, "Parent 1", "Socks", 4)

	reply := sendHTMX(t, app, fmt.Sprintf("/trips/%d/items/%d/delete", tripID, socks), nil).Body.String()

	list, _, found := strings.Cut(reply, `id="packing-bar"`)
	if !found {
		t.Fatalf("the reply has no packing bar after the list:\n%s", reply)
	}
	list = list[:strings.LastIndex(list, "<")]
	assertAddRowLast(t, list, "Parent 1", "No items yet.")
	if row := addRow(t, get(t, app, tripURLFor(tripID)), "Parent 1"); !strings.Contains(row, "href=") {
		t.Errorf("the add row does not open the add view: %s", row)
	}
}
