package main

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// Milestone 23 (spec/milestones/23-add-from-packing-page.md), adding an item
// from the packing page.
//
// The page contract these tests state:
//   - each person's section on the packing page has id="member-{id}" and ends
//     with a link "Add an item", labelled "Add an item for {name}", outside the
//     list a tap swaps;
//   - the link carries where the visit started in its address: from=pack when
//     the page shows everyone, from=pack-person when it is narrowed. No from,
//     or an unknown one, means the trip page;
//   - every address the add view writes keeps it, also when nothing has been
//     added, and the server reads it from the page's current address, as it
//     reads the visit's ids (20/R7);
//   - Done goes to the section of the person shown, on the page the visit
//     started from.

// addRow is the opening tag of a person's "Add an item" link, on the packing page
// or the trip page.
func addRow(t *testing.T, body, member string) string {
	t.Helper()
	return tagWith(t, memberSection(t, body, member), `aria-label="Add an item for `+member+`"`, "<a")
}

// openAddFromPacking taps a person's "Add an item" on the packing page at
// packURL, and returns the add view and its address.
func openAddFromPacking(t *testing.T, app *application, packURL, member string) (page, current string) {
	t.Helper()
	current = attr(t, addRow(t, get(t, app, packURL), member), "href")
	return get(t, app, current), current
}

// assertDone checks where an add view's Done goes.
func assertDone(t *testing.T, when, body, want string) {
	t.Helper()
	if got := attr(t, linkWithText(t, body, "Done"), "href"); got != want {
		t.Errorf("%s: Done goes to %s, want %s", when, got, want)
	}
}

// packSectionURL is a person's section on the packing page showing everyone,
// and narrowedSectionURL the page narrowed to them. That one opens at its top, so
// the tabs are in view (25/R5).
func packSectionURL(tripID, member int64) string {
	return fmt.Sprintf("%s#member-%d", packURLFor(tripID), member)
}

func narrowedSectionURL(tripID, member int64) string {
	return narrowedPackURL(tripID, member)
}

func assertNumberOfSections(t *testing.T, body string, want int) {
	t.Helper()
	if n := strings.Count(body, "data-member="); n != want {
		t.Errorf("the packing page shows %d people, want %d", n, want)
	}
}

// S1: Parent opens the add view from a person's list while packing.
func TestAddRowOpensTheAddView(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	insertItem(t, database, tripID, "Parent 1", "Book", 1)

	page, _ := openAddFromPacking(t, app, packURLFor(tripID), "Parent 2")

	assertPerson(t, page, "Parent 2", "2 of 5")
}

// S2: Parent sees the add row for a person with nothing left to pack. The row
// is last in the section and outside the list a tap swaps, so it stays.
func TestAddRowEndsEveryList(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	book := insertItem(t, database, tripID, "Parent 1", "Book", 1)
	packItem(t, database, book)
	insertItem(t, database, tripID, "Parent 2", "Charger", 1)

	body := get(t, app, packURLFor(tripID))

	for member, before := range map[string]string{
		"Parent 1": "All packed.", "Parent 2": "Charger", "Child 1": "Nothing planned.", "Family": "Nothing planned.",
	} {
		section := memberSection(t, body, member)
		row := indexOf(t, section, `aria-label="Add an item for `+member+`"`)
		if row < strings.LastIndex(section, before) {
			t.Errorf("%s: the add row is above %q", member, before)
		}
		if !strings.Contains(section[row:], "Add an item\n") && !strings.Contains(section[row:], "Add an item<") {
			t.Errorf("%s: the row does not say \"Add an item\"", member)
		}
	}
	parent := memberID(t, database, "Parent 2")
	charger := itemIDOf(t, database, tripID, parent, "Charger")
	reply := sendHTMX(t, app, prepareItemURL(tripID, parent, charger), url.Values{"packed_shown": {"0"}})
	if strings.Contains(reply.Body.String(), "Add an item for") {
		t.Errorf("a tap's reply repeats the add row, which it does not replace")
	}
}

// S3: Parent adds items while packing and finds them on the person's list after
// Done. (The position on the screen is checked on a phone.)
func TestAddFromPackingAndDone(t *testing.T) {
	for _, js := range []bool{true, false} {
		t.Run(fmt.Sprintf("JavaScript %v", js), func(t *testing.T) {
			app, database := newTestApp(t)
			tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
			insertItem(t, database, tripID, "Parent 1", "Book", 1)
			parent := memberID(t, database, "Parent 1")
			page, current := openAddFromPacking(t, app, packURLFor(tripID), "Parent 1")
			done := packSectionURL(tripID, parent)
			assertDone(t, "before an add", page, done)

			for _, name := range []string{"Towel", "Goggles"} {
				if js {
					_, current = addInPlace(t, app, tripID, parent, current, name, "1")
					page = get(t, app, current)
				} else {
					page = addPlain(t, app, page, name, "1")
				}
				assertDone(t, "after adding "+name, page, done)
			}
			assertAdded(t, page, "Goggles", "Book")

			section := memberSection(t, get(t, app, packURLFor(tripID)), "Parent 1")
			assertInOrder(t, section, "Book", "Towel", "Goggles")
			// Its tap offers to prepare it, so it is planned.
			buttonTag(t, section, "Prepare Goggles")
			if !strings.Contains(section, fmt.Sprintf(`id="member-%d"`, parent)) {
				t.Errorf("Parent 1's section has no id for Done to land on")
			}
		})
	}
}

// S4: Parent finishes without adding anything and returns to the same person's
// section.
func TestDoneFromPackingWithoutAdding(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	insertItem(t, database, tripID, "Parent 1", "Book", 1)

	page, _ := openAddFromPacking(t, app, packURLFor(tripID), "Parent 2")

	assertDone(t, "nothing added", page, packSectionURL(tripID, memberID(t, database, "Parent 2")))
}

// S5: Parent opens the add view from the trip page and still returns to the
// trip page. So does a visit whose address names no known page: it is never
// taken as an address to go to.
func TestDoneFromTheTripPageIsUnchanged(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	parent := memberID(t, database, "Parent 1")
	want := fmt.Sprintf("%s#member-%d", tripURLFor(tripID), parent)
	start := attr(t, tagWith(t, get(t, app, tripURLFor(tripID)), `aria-label="Add an item for Parent 1"`, "<a"), "href")

	_, current := addInPlace(t, app, tripID, parent, start, "Towel", "1")

	assertDone(t, "from the trip page", get(t, app, current), want)
	for _, from := range []string{"nowhere", "https://example.com/"} {
		page := get(t, app, addViewURLFor(tripID, parent)+"?from="+url.QueryEscape(from))
		assertDone(t, "from="+from, page, want)
		if strings.Contains(page, from) {
			t.Errorf("the unknown from=%s is written back into the page", from)
		}
	}
}

// S6: Parent steps to another person and returns to that person's list. The
// first step is before anything is added, when the visit has no ids yet.
func TestStepFromPackingAndDone(t *testing.T) {
	for _, js := range []bool{true, false} {
		t.Run(fmt.Sprintf("JavaScript %v", js), func(t *testing.T) {
			app, database := newTestApp(t)
			tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
			insertItem(t, database, tripID, "Parent 1", "Hat", 1)
			second := memberID(t, database, "Parent 2")
			page, current := openAddFromPacking(t, app, packURLFor(tripID), "Parent 1")

			want := packSectionURL(tripID, second)

			if js {
				page, current = stepInPlace(t, app, page, current, "Next")
				assertDone(t, "after a step", page, want)
				_, current = addInPlace(t, app, tripID, second, current, "Book", "1")
				page = get(t, app, current)
			} else {
				page = stepPlain(t, app, page, "Next")
				assertDone(t, "after a step", page, want)
				page = addPlain(t, app, page, "Book", "1")
			}

			assertDone(t, "after a step and an add", page, want)
			body := get(t, app, strings.Split(want, "#")[0])
			assertNumberOfSections(t, body, 5)
			if !strings.Contains(memberSection(t, body, "Parent 2"), "Book") {
				t.Errorf("Book is not on Parent 2's list")
			}
		})
	}
}

// S7: Parent adds an item from a narrowed page and returns to the same person's
// list.
func TestAddFromNarrowedPageAndDone(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	insertItem(t, database, tripID, "Child 1", "Hat", 1)
	child := memberID(t, database, "Child 1")
	_, current := openAddFromPacking(t, app, narrowedPackURL(tripID, child), "Child 1")

	_, current = addInPlace(t, app, tripID, child, current, "Teddy", "1")

	want := narrowedSectionURL(tripID, child)
	assertDone(t, "after an add", get(t, app, current), want)
	body := get(t, app, strings.Split(want, "#")[0])
	assertNumberOfSections(t, body, 1)
	if !strings.Contains(memberSection(t, body, "Child 1"), "Teddy") {
		t.Errorf("Teddy is not on Child 1's list")
	}
}

// S8: Parent steps to another person from a narrowed page and returns to the
// other person's list.
func TestStepFromNarrowedPageAndDone(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	insertItem(t, database, tripID, "Child 1", "Hat", 1)
	page, current := openAddFromPacking(t, app, narrowedPackURL(tripID, memberID(t, database, "Child 1")), "Child 1")
	want := narrowedSectionURL(tripID, memberID(t, database, "Child 2"))

	reply, next := stepInPlace(t, app, page, current, "Next")

	assertDone(t, "the step's reply", reply, want)
	assertDone(t, "reloaded after the step", get(t, app, next), want)
	assertDone(t, "without JavaScript", stepPlain(t, app, page, "Next"), want)
	body := get(t, app, strings.Split(want, "#")[0])
	assertNumberOfSections(t, body, 1)
	memberSection(t, body, "Child 2")
}

// S9: Parent corrects mistakes in the add view and still returns to the packing
// page. The refusal comes first and the remove empties the visit, the two times
// its address has no ids to carry.
func TestMistakesFromPackingKeepTheWayBack(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	insertItem(t, database, tripID, "Parent 1", "Hat", 1)
	parent := memberID(t, database, "Parent 1")
	want := packSectionURL(tripID, parent)
	hat := url.Values{"name": {"hat"}, "quantity": {"1"}}

	t.Run("JavaScript on", func(t *testing.T) {
		_, current := openAddFromPacking(t, app, packURLFor(tripID), "Parent 1")
		refused := sendHTMXFrom(t, app, addItemURLFor(tripID, parent), current, hat)
		if refused.Code != http.StatusUnprocessableEntity {
			t.Fatalf("refused add: status = %d, want 422", refused.Code)
		}
		if next := refused.Header().Get("HX-Replace-Url"); next != "" {
			t.Errorf("a refused add changes the address to %s", next)
		}
		_, current = addInPlace(t, app, tripID, parent, current, "Gogles", "1")
		removed := sendHTMXFrom(t, app, removeAddedURLFor(tripID, parent, itemIDOf(t, database, tripID, parent, "Gogles")), current, nil)
		if removed.Code != http.StatusOK {
			t.Fatalf("remove: status = %d, want 200", removed.Code)
		}
		assertDone(t, "reloaded after a remove", get(t, app, removed.Header().Get("HX-Replace-Url")), want)
	})
	t.Run("JavaScript off", func(t *testing.T) {
		page, _ := openAddFromPacking(t, app, packURLFor(tripID), "Parent 1")
		refused := send(t, app, http.MethodPost, addFormAction(t, page), hat)
		if refused.Code != http.StatusUnprocessableEntity {
			t.Fatalf("refused add: status = %d, want 422", refused.Code)
		}
		page = refused.Body.String()
		assertDone(t, "after a refused add", page, want)
		page = addPlain(t, app, page, "Gogles", "1")
		removed := send(t, app, http.MethodPost, attr(t, removeForm(t, page, "Gogles"), "action"), url.Values{})
		if removed.Code != http.StatusSeeOther {
			t.Fatalf("remove: status = %d, want 303", removed.Code)
		}
		assertDone(t, "after a remove", get(t, app, removed.Header().Get("Location")), want)
	})
}

// S10: Parent uses the phone's back and returns to the packing page: checked on
// a phone. A page the phone kept whole must reload, or it would show the list
// without the new items.
func TestPackingPageReloadsWhenRestored(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	insertItem(t, database, tripID, "Parent 1", "Book", 1)

	body := get(t, app, packURLFor(tripID))

	if !strings.Contains(body, "pageshow") || !strings.Contains(body, "persisted") {
		t.Errorf("the packing page does not reload when the browser restores it")
	}
}
