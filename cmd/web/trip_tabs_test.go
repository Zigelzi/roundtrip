package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

// Milestone 25 (spec/milestones/25-person-tabs.md), the trip page's person
// tabs, and keeping the chosen person between the trip page, packing and the
// add view.
//
// The page contract these tests state:
//   - the trip page narrows with ?member=ID, like the packing page, and its
//     tabs are in the same row, id="person-tabs";
//   - every address the narrowed trip page writes keeps the person. The form
//     that opens a row is sent with GET, where the browser drops the query of
//     the form's address, so it carries the person as a hidden field;
//   - the add view opened from a narrowed trip page has from=trip-person;
//   - a page that is narrowed opens at its top, so its address has no
//     #member-ID. One showing everyone still opens at the person's section.

// narrowedTripURL is the trip page showing one person.
func narrowedTripURL(tripID, memberID int64) string {
	return fmt.Sprintf("%s?member=%d", tripURLFor(tripID), memberID)
}

// assertOnlyPerson checks that a page shows one person's section and that their
// tab, which leads to tab, is the current one.
func assertOnlyPerson(t *testing.T, when, body, member, tab string) {
	t.Helper()
	if n := strings.Count(body, "data-member="); n != 1 || !strings.Contains(body, `data-member="`+member+`"`) {
		t.Errorf("%s: the page shows %d people, want only %s", when, n, member)
	}
	assertCurrentTab(t, when, body, tab)
}

// assertEveryone checks that a page shows all five sections, under "Everyone".
func assertEveryone(t *testing.T, when, body, tab string) {
	t.Helper()
	if n := strings.Count(body, "data-member="); n != len(familyMembers)+1 {
		t.Errorf("%s: the page shows %d people, want everyone", when, n)
	}
	assertCurrentTab(t, when, body, tab)
}

func assertCurrentTab(t *testing.T, when, body, want string) {
	t.Helper()
	if n := strings.Count(body, `aria-current="page"`); n != 1 {
		t.Fatalf("%s: %d tabs are current, want 1", when, n)
	}
	if got := attr(t, tagWith(t, body, `aria-current="page"`, "<a"), "href"); got != want {
		t.Errorf("%s: the current tab leads to %s, want %s", when, got, want)
	}
}

var hiddenFieldRe = regexp.MustCompile(`<input type="hidden" name="([^"]*)" value="([^"]*)"`)

// formWith is the form holding marker: its opening tag, and its hidden fields.
func formWith(t *testing.T, body, marker string) (tag string, fields url.Values) {
	t.Helper()
	i := strings.Index(body, marker)
	if i < 0 {
		t.Fatalf("page has no %s", marker)
	}
	start := strings.LastIndex(body[:i], "<form")
	form := between(t, body[start:], "<form", "</form>")
	fields = url.Values{}
	for _, m := range hiddenFieldRe.FindAllStringSubmatch(form, -1) {
		fields.Add(m[1], m[2])
	}
	return form[:strings.Index(form, ">")+1], fields
}

// openRow taps the button with this label, which opens an item or a basic, as
// the browser does with or without JavaScript, and returns the page that comes
// back.
func openRow(t *testing.T, app *application, body, label string, js bool) string {
	t.Helper()
	form, fields := formWith(t, body, `aria-label="`+label+`"`)
	if js {
		return get(t, app, attr(t, form, "hx-get")+"?"+fields.Encode())
	}
	// A form sent with GET loses the query of its own address.
	path, _, _ := strings.Cut(attr(t, form, "action"), "#")
	path, _, _ = strings.Cut(path, "?")
	return get(t, app, path+"?"+fields.Encode())
}

// postForm sends a form of the page with the typed values, as the browser does
// with or without JavaScript, and returns the reply.
func postForm(t *testing.T, app *application, body, marker string, typed url.Values, js bool) *httptest.ResponseRecorder {
	t.Helper()
	form, fields := formWith(t, body, marker)
	for name, values := range typed {
		fields[name] = values
	}
	if js {
		return sendHTMX(t, app, attr(t, form, "hx-post"), fields)
	}
	return send(t, app, http.MethodPost, attr(t, form, "action"), fields)
}

// followed is the page a reply redirects to.
func followed(t *testing.T, app *application, rec *httptest.ResponseRecorder) string {
	t.Helper()
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303:\n%s", rec.Code, rec.Body)
	}
	path, _, _ := strings.Cut(rec.Header().Get("Location"), "#")
	return get(t, app, path)
}

func withAndWithoutJS(t *testing.T, test func(t *testing.T, js bool)) {
	for _, js := range []bool{true, false} {
		t.Run(fmt.Sprintf("JavaScript %v", js), func(t *testing.T) { test(t, js) })
	}
}

// tabsTrip is a trip where Parent 1 has a hat and socks, and Parent 2 a packed
// book.
func tabsTrip(t *testing.T) (app *application, tripID, parent1, parent2 int64) {
	t.Helper()
	app, database := newTestApp(t)
	tripID = insertTrip(t, database, "Parainen", "2026-09-20", 3)
	insertItem(t, database, tripID, "Parent 1", "Hat", 1)
	insertItem(t, database, tripID, "Parent 1", "Socks", 2)
	packItem(t, database, insertItem(t, database, tripID, "Parent 2", "Book", 1))
	return app, tripID, memberID(t, database, "Parent 1"), memberID(t, database, "Parent 2")
}

// S1, S2, S25: everyone is shown first; choosing a person shows only them, and
// "Everyone" brings the others back.
func TestTripPageNarrowsToOnePersonAndBack(t *testing.T) {
	app, tripID, parent, _ := tabsTrip(t)

	everyone := get(t, app, tripURLFor(tripID))
	assertEveryone(t, "opened", everyone, tripURLFor(tripID))

	narrowed := get(t, app, attr(t, linkWithText(t, everyone, "Parent 1"), "href"))
	assertOnlyPerson(t, "Parent 1 chosen", narrowed, "Parent 1", narrowedTripURL(tripID, parent))

	back := get(t, app, attr(t, linkWithText(t, narrowed, "Everyone"), "href"))
	assertEveryone(t, "Everyone chosen", back, tripURLFor(tripID))
}

// S3, trip half: the same tabs in the same order as on the packing page, with
// no counts.
func TestTripTabsMatchThePackingPage(t *testing.T) {
	app, tripID, _, _ := tabsTrip(t)
	page := get(t, app, tripURLFor(tripID))
	tabs := between(t, page, `id="person-tabs"`, "</nav>")

	order := []string{">Everyone<"}
	for _, name := range append(familyMembers[:len(familyMembers):len(familyMembers)], "Family") {
		order = append(order, ">"+name+"<")
	}
	assertInOrder(t, tabs, order...)
	if n := strings.Count(tabs, "<a"); n != len(order) {
		t.Errorf("%d tabs, want %d", n, len(order))
	}
	if strings.Contains(tabs, "packed") || regexp.MustCompile(`\d/\d`).MatchString(tabs) {
		t.Errorf("the trip page's tabs show counts:\n%s", tabs)
	}
	if strings.Contains(page, `href="#member-`) {
		t.Errorf("the jump links are still on the page")
	}
}

// S4: a saved item comes back to the same person.
func TestSavingAnItemKeepsThePerson(t *testing.T) {
	withAndWithoutJS(t, func(t *testing.T, js bool) {
		app, tripID, parent, _ := tabsTrip(t)
		url1 := narrowedTripURL(tripID, parent)
		open := openRow(t, app, get(t, app, url1), "Edit Hat", js)
		assertOnlyPerson(t, "row opened", open, "Parent 1", url1)

		saved := postForm(t, app, open, `aria-label="Name of Hat"`, url.Values{"name": {"Hat"}, "quantity": {"7"}}, js)

		if loc := saved.Header().Get("Location"); !strings.Contains(loc, "#item-") {
			t.Errorf("the save no longer lands on the item: %s", loc)
		}
		page := followed(t, app, saved)
		assertOnlyPerson(t, "saved", page, "Parent 1", url1)
		if !strings.Contains(page, "7 pcs") {
			t.Errorf("the new quantity is not on the page")
		}
	})
}

// S14: a cancelled edit comes back to the same person.
func TestCancellingAnItemKeepsThePerson(t *testing.T) {
	withAndWithoutJS(t, func(t *testing.T, js bool) {
		app, tripID, parent, _ := tabsTrip(t)
		url1 := narrowedTripURL(tripID, parent)
		cancel := linkWithText(t, openRow(t, app, get(t, app, url1), "Edit Hat", js), "Cancel")

		to := attr(t, cancel, "hx-get")
		if !js {
			var row string
			to, row, _ = strings.Cut(attr(t, cancel, "href"), "#")
			if !strings.HasPrefix(row, "item-") {
				t.Errorf("Cancel no longer lands on the item: %s", cancel)
			}
		}
		page := get(t, app, to)

		assertOnlyPerson(t, "cancelled", page, "Parent 1", url1)
		if strings.Contains(page, "data-editing") {
			t.Errorf("the row is still open after Cancel")
		}
	})
}

// S15: a removed item comes back to the same person, and the packing button
// still leads to them while counting the whole trip (Scope In 9).
func TestRemovingAnItemKeepsThePerson(t *testing.T) {
	withAndWithoutJS(t, func(t *testing.T, js bool) {
		app, tripID, parent, _ := tabsTrip(t)
		url1 := narrowedTripURL(tripID, parent)
		body := get(t, app, url1)

		removed := postForm(t, app, body, `aria-label="Remove Hat"`, nil, js)

		page := removed.Body.String()
		if js {
			if removed.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", removed.Code)
			}
		} else {
			if loc := removed.Header().Get("Location"); loc != url1 {
				t.Errorf("the remove leads to %s, want %s", loc, url1)
			}
			page = followed(t, app, removed)
			assertOnlyPerson(t, "removed", page, "Parent 1", url1)
		}
		bar := packingBar(t, page)
		if got := attr(t, linkWithText(t, bar+"</a>", "packing"), "href"); got != narrowedPackURL(tripID, parent) {
			t.Errorf("the packing button leads to %s, want %s", got, narrowedPackURL(tripID, parent))
		}
		if !strings.Contains(bar, "1 of 2 packed") {
			t.Errorf("the packing button does not count the whole trip:\n%s", bar)
		}
		// The rows that came back keep the person too.
		assertOnlyPerson(t, "next row opened", openRow(t, app, page, "Edit Socks", js), "Parent 1", url1)
		if got := attr(t, tagWith(t, page, `aria-label="Add an item for Parent 1"`, "<a"), "href"); !strings.Contains(got, "from=trip-person") {
			t.Errorf("the add row forgets the person after a remove: %s", got)
		}
	})
}

// Removing an item that is already gone comes back to the same person. With
// JavaScript the page is left as it is.
func TestRemovingAGoneItemKeepsThePerson(t *testing.T) {
	app, tripID, parent, _ := tabsTrip(t)
	url1 := narrowedTripURL(tripID, parent)
	body := get(t, app, url1)
	postForm(t, app, body, `aria-label="Remove Hat"`, nil, false)

	again := postForm(t, app, body, `aria-label="Remove Hat"`, nil, false)

	assertOnlyPerson(t, "removed twice", followed(t, app, again), "Parent 1", url1)
}

// S16: a refused save shows the reason and stays on the same person, and so
// does saving it again.
func TestRefusedItemSaveKeepsThePerson(t *testing.T) {
	withAndWithoutJS(t, func(t *testing.T, js bool) {
		app, tripID, parent, _ := tabsTrip(t)
		url1 := narrowedTripURL(tripID, parent)
		open := openRow(t, app, get(t, app, url1), "Edit Hat", js)

		refused := postForm(t, app, open, `aria-label="Name of Hat"`, url.Values{"name": {"socks"}, "quantity": {"1"}}, js)

		if refused.Code != http.StatusUnprocessableEntity {
			t.Fatalf("status = %d, want 422", refused.Code)
		}
		page := refused.Body.String()
		if !strings.Contains(page, `role="alert"`) {
			t.Errorf("the reason is not shown")
		}
		assertOnlyPerson(t, "refused", page, "Parent 1", url1)
		retried := postForm(t, app, page, `aria-label="Name of Hat"`, url.Values{"name": {"Cap"}, "quantity": {"1"}}, js)
		assertOnlyPerson(t, "saved after a refusal", followed(t, app, retried), "Parent 1", url1)
	})
}

// openAddFromTrip taps a person's "Add an item" on the trip page at tripURL.
func openAddFromTrip(t *testing.T, app *application, tripURL, member string) (page, current string) {
	t.Helper()
	current = attr(t, addRow(t, get(t, app, tripURL), member), "href")
	return get(t, app, current), current
}

// S5 and S12: Done comes back to the trip page narrowed to the person the add
// view shows, at the top of the page. (S6, from everyone to the person's
// section, is TestDoneFromTheTripPageIsUnchanged.)
func TestDoneReturnsToTheNarrowedTripPage(t *testing.T) {
	withAndWithoutJS(t, func(t *testing.T, js bool) {
		for _, c := range []struct {
			name, member string
			step         bool
		}{
			{"S5 no step", "Parent 1", false},
			{"S12 after a step", "Parent 2", true},
		} {
			t.Run(c.name, func(t *testing.T) {
				app, tripID, parent, parent2 := tabsTrip(t)
				person := parent
				page, current := openAddFromTrip(t, app, narrowedTripURL(tripID, parent), "Parent 1")
				if c.step {
					person = parent2
					if js {
						page, current = stepInPlace(t, app, page, current, "Next")
					} else {
						page = stepPlain(t, app, page, "Next")
					}
				}
				if js {
					_, current = addInPlace(t, app, tripID, person, current, "Towel", "1")
					page = get(t, app, current)
				} else {
					page = addPlain(t, app, page, "Towel", "1")
				}

				want := narrowedTripURL(tripID, person)
				assertDone(t, "after an add", page, want)
				trip := get(t, app, want)
				assertOnlyPerson(t, "Done", trip, c.member, want)
				if !strings.Contains(memberSection(t, trip, c.member), "Towel") {
					t.Errorf("Towel is not on %s's list", c.member)
				}
			})
		}
	})
}

// S7 and S8: the person is kept from the trip page to packing and back.
func TestThePersonIsKeptBetweenTripAndPacking(t *testing.T) {
	app, tripID, parent, parent2 := tabsTrip(t)

	button := linkWithText(t, get(t, app, narrowedTripURL(tripID, parent)), "packing")
	pack := get(t, app, attr(t, button, "href"))
	assertOnlyPerson(t, "packing opened", pack, "Parent 1", narrowedPackURL(tripID, parent))

	back := func(packURL string) string {
		return get(t, app, attr(t, tagWith(t, get(t, app, packURL), `aria-label="Back to trip"`, "<a"), "href"))
	}
	assertOnlyPerson(t, "back from Parent 2", back(narrowedPackURL(tripID, parent2)), "Parent 2", narrowedTripURL(tripID, parent2))
	assertEveryone(t, "back from everyone", back(packURLFor(tripID)), tripURLFor(tripID))
}

// S27: a person with nothing on the list can be chosen, and added to.
func TestTripPageNarrowsToAPersonWithNothing(t *testing.T) {
	app, tripID, _, _ := tabsTrip(t)
	everyone := get(t, app, tripURLFor(tripID))
	tab := attr(t, linkWithText(t, everyone, "Child 1"), "href")

	page := get(t, app, tab)

	assertOnlyPerson(t, "Child 1 chosen", page, "Child 1", tab)
	add := get(t, app, attr(t, addRow(t, page, "Child 1"), "href"))
	assertPerson(t, add, "Child 1", "3 of 5")
}

// S28: a link naming nobody in the family shows everyone.
func TestTripPageWithUnknownPersonShowsEveryone(t *testing.T) {
	app, tripID, _, _ := tabsTrip(t)

	for _, member := range []string{"999", "-1", "nobody", ""} {
		page := get(t, app, tripURLFor(tripID)+"?member="+member)
		assertEveryone(t, "member="+member, page, tripURLFor(tripID))
	}
}

// S29: a trip with no items has no tabs on the packing page, and its ways back
// to the trip page keep the person.
func TestPackingAnEmptyTripKeepsThePerson(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	parent := memberID(t, database, "Parent 1")
	button := linkWithText(t, get(t, app, narrowedTripURL(tripID, parent)), "packing")

	page := get(t, app, attr(t, button, "href"))

	if strings.Contains(page, `id="person-tabs"`) {
		t.Errorf("tabs are shown for a trip with no items")
	}
	for name, link := range map[string]string{
		"the back arrow": tagWith(t, page, `aria-label="Back to trip"`, "<a"),
		"the add link":   linkWithText(t, page, "Add items to the trip"),
	} {
		if got := attr(t, link, "href"); got != narrowedTripURL(tripID, parent) {
			t.Errorf("%s leads to %s, want %s", name, got, narrowedTripURL(tripID, parent))
		}
	}
}
