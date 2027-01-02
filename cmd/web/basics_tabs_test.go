package main

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// Milestone 25 (spec/milestones/25-person-tabs.md), the basics page: its
// person tabs, keeping the chosen person, and the name that stays at the top.
// The contract is the trip page's (trip_tabs_test.go), with ?member=ID on
// /basics and on every address the narrowed page writes.

func narrowedBasicsURL(memberID int64) string {
	return fmt.Sprintf("%s?member=%d", basicsURL, memberID)
}

// basicsFor opens the basics page narrowed to Child 1, who has a hat and a
// pyjama dress among their basics.
func basicsFor(t *testing.T) (app *application, page, tab string) {
	t.Helper()
	app, database := newTestApp(t)
	tab = narrowedBasicsURL(memberID(t, database, "Child 1"))
	return app, get(t, app, tab), tab
}

const (
	openHat   = "Change quantity of Hat"
	hatForm   = `aria-label="Name of Hat"`
	removeHat = `aria-label="Remove Hat"`
	addForm   = `aria-label="Basic for Child 1"`
)

func basicFields(name, perDay, fixed string) url.Values {
	return url.Values{"name": {name}, "per_day": {perDay}, "fixed": {fixed}}
}

// S26, and back to everyone.
func TestBasicsPageNarrowsToOnePersonAndBack(t *testing.T) {
	app, database := newTestApp(t)

	everyone := get(t, app, basicsURL)
	assertEveryone(t, "opened", everyone, basicsURL)

	narrowed := get(t, app, attr(t, linkWithText(t, everyone, "Child 1"), "href"))
	assertOnlyPerson(t, "Child 1 chosen", narrowed, "Child 1", narrowedBasicsURL(memberID(t, database, "Child 1")))

	back := get(t, app, attr(t, linkWithText(t, narrowed, "Everyone"), "href"))
	assertEveryone(t, "Everyone chosen", back, basicsURL)

	for _, member := range []string{"999", "nobody"} {
		assertEveryone(t, "member="+member, get(t, app, basicsURL+"?member="+member), basicsURL)
	}
}

// S3, basics half: the same names in the same order, with no counts.
func TestBasicsTabsMatchTheOtherPages(t *testing.T) {
	app, _ := newTestApp(t)
	page := get(t, app, basicsURL)
	tabs := between(t, page, `id="person-tabs"`, "</nav>")

	order := []string{">Everyone<"}
	for _, name := range append(familyMembers[:len(familyMembers):len(familyMembers)], "Family") {
		order = append(order, ">"+name+"<")
	}
	assertInOrder(t, tabs, order...)
	if n := strings.Count(tabs, "<a"); n != len(order) {
		t.Errorf("%d tabs, want %d", n, len(order))
	}
	if strings.Contains(tabs, "packed") {
		t.Errorf("the basics page's tabs show counts:\n%s", tabs)
	}
	if strings.Contains(page, `href="#member-`) {
		t.Errorf("the jump links are still on the page")
	}
}

// S9: a saved basic comes back to the same person, and lands on its row.
func TestSavingABasicKeepsThePerson(t *testing.T) {
	withAndWithoutJS(t, func(t *testing.T, js bool) {
		app, page, tab := basicsFor(t)
		open := openRow(t, app, page, openHat, js)
		assertOnlyPerson(t, "row opened", open, "Child 1", tab)

		saved := postForm(t, app, open, hatForm, basicFields("Sun hat", "", "2"), js)

		if loc := saved.Header().Get("Location"); !strings.HasPrefix(loc, tab+"#basic-") {
			t.Errorf("the save leads to %s, want the basic's row on %s", loc, tab)
		}
		after := followed(t, app, saved)
		assertOnlyPerson(t, "saved", after, "Child 1", tab)
		if !strings.Contains(after, ">Sun hat<") {
			t.Errorf("the new name is not on the page")
		}
	})
}

// S19: a cancelled edit comes back to the same person, on the basic's row.
func TestCancellingABasicKeepsThePerson(t *testing.T) {
	withAndWithoutJS(t, func(t *testing.T, js bool) {
		app, page, tab := basicsFor(t)
		cancel := linkWithText(t, openRow(t, app, page, openHat, js), "Cancel")

		to := attr(t, cancel, "hx-get")
		if !js {
			var row string
			to, row, _ = strings.Cut(attr(t, cancel, "href"), "#")
			if !strings.HasPrefix(row, "basic-") {
				t.Errorf("Cancel does not land on the basic: %s", cancel)
			}
		}
		after := get(t, app, to)

		assertOnlyPerson(t, "cancelled", after, "Child 1", tab)
		if strings.Contains(after, hatForm) {
			t.Errorf("the row is still open after Cancel")
		}
	})
}

// A refused save shows the reason and stays on the same person, and so does
// saving it again.
func TestRefusedBasicSaveKeepsThePerson(t *testing.T) {
	withAndWithoutJS(t, func(t *testing.T, js bool) {
		app, page, tab := basicsFor(t)
		open := openRow(t, app, page, openHat, js)

		refused := postForm(t, app, open, hatForm, basicFields("pyjama dress", "", "1"), js)

		assertRefused(t, refused.Code, refused.Body.String())
		assertOnlyPerson(t, "refused", refused.Body.String(), "Child 1", tab)
		retried := postForm(t, app, refused.Body.String(), hatForm, basicFields("Cap", "", "1"), js)
		assertOnlyPerson(t, "saved after a refusal", followed(t, app, retried), "Child 1", tab)
	})
}

// S17: an added basic comes back to the same person, at the top of the page
// (R5).
func TestAddingABasicKeepsThePerson(t *testing.T) {
	withAndWithoutJS(t, func(t *testing.T, js bool) {
		app, page, tab := basicsFor(t)

		added := postForm(t, app, page, addForm, basicFields("Snorkel", "", "1"), js)

		if loc := added.Header().Get("Location"); loc != tab {
			t.Errorf("the add leads to %s, want %s", loc, tab)
		}
		after := followed(t, app, added)
		assertOnlyPerson(t, "added", after, "Child 1", tab)
		if !strings.Contains(after, ">Snorkel<") {
			t.Errorf("Snorkel is not on the page")
		}
	})
}

// S20: a refused add shows the reason and stays on the same person, and so
// does adding again.
func TestRefusedBasicAddKeepsThePerson(t *testing.T) {
	withAndWithoutJS(t, func(t *testing.T, js bool) {
		app, page, tab := basicsFor(t)

		refused := postForm(t, app, page, addForm, basicFields("hat", "", "1"), js)

		assertRefused(t, refused.Code, refused.Body.String())
		assertOnlyPerson(t, "refused", refused.Body.String(), "Child 1", tab)
		retried := postForm(t, app, refused.Body.String(), addForm, basicFields("Snorkel", "", "1"), js)
		assertOnlyPerson(t, "added after a refusal", followed(t, app, retried), "Child 1", tab)
	})
}

// S18 and S21: a removed basic comes back to the same person, also when the
// other parent had already removed it. So does saving one that is gone.
func TestRemovingABasicKeepsThePerson(t *testing.T) {
	withAndWithoutJS(t, func(t *testing.T, js bool) {
		app, page, tab := basicsFor(t)
		open := openRow(t, app, page, openHat, js)

		for _, when := range []string{"removed", "already removed"} {
			reply := postForm(t, app, page, removeHat, nil, js)
			if loc := reply.Header().Get("Location"); loc != tab {
				t.Errorf("%s: the reply leads to %s, want %s", when, loc, tab)
			}
			after := followed(t, app, reply)
			assertOnlyPerson(t, when, after, "Child 1", tab)
			if strings.Contains(after, removeHat) {
				t.Errorf("%s: the hat is still on the page", when)
			}
		}

		saved := postForm(t, app, open, hatForm, basicFields("Hat", "", "3"), js)
		assertOnlyPerson(t, "saved after it was removed", followed(t, app, saved), "Child 1", tab)
	})
}

// A page showing everyone still comes back to the person's section.
func TestChangingBasicsFromEveryoneLandsAtThePerson(t *testing.T) {
	app, database := newTestApp(t)
	page := get(t, app, basicsURL)
	want := fmt.Sprintf("%s#member-%d", basicsURL, memberID(t, database, "Child 1"))

	added := postForm(t, app, page, addForm, basicFields("Snorkel", "", "1"), false)
	if loc := added.Header().Get("Location"); loc != want {
		t.Errorf("the add leads to %s, want %s", loc, want)
	}
	removed := postForm(t, app, followed(t, app, added), `aria-label="Remove Snorkel"`, nil, false)
	if loc := removed.Header().Get("Location"); loc != want {
		t.Errorf("the remove leads to %s, want %s", loc, want)
	}
}

// S13 and S24, the parts a Go test can see: the name carries the fixed name's
// classes, the top bar does not stay, and a jump to a basic leaves room for
// the name (56px for a row of about 48px).
func TestNamesStayInViewOnTheBasicsPage(t *testing.T) {
	app, _ := newTestApp(t)
	body := get(t, app, basicsURL)

	wantScrollingTopBar(t, body)
	for _, name := range familyMembers {
		section := memberSection(t, body, name)
		wantFixedName(t, name, tagWith(t, memberHeading(t, section), "class=", "<h2"))
		if tag := tagWith(t, body, `data-member="`+name+`"`, "<section"); strings.Contains(tag, "scroll-mt-") {
			t.Errorf("%s: a jump leaves a gap above the name: %s", name, tag)
		}
	}
	open := openRow(t, app, body, openHat, true)
	for what, page := range map[string]string{"closed": body, "open": open} {
		if row := tagWith(t, page, `id="basic-`, "<li"); !hasClass(t, row, "scroll-mt-14") {
			t.Errorf("%s: a jump to a basic leaves no room for the name: %s", what, row)
		}
	}
	assertUniqueTransitionNames(t, body)
	assertUniqueTransitionNames(t, open)
}

func assertRefused(t *testing.T, code int, page string) {
	t.Helper()
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", code)
	}
	if !strings.Contains(page, `role="alert"`) {
		t.Errorf("the reason is not shown")
	}
}

// Code review: each tab is a page of its own in the phone's history. One that
// the phone kept whole must reload on back, or it would show the list without
// the changes made under another tab. That it reloads is checked on a phone.
func TestBasicsPageReloadsWhenRestored(t *testing.T) {
	app, _ := newTestApp(t)

	body := get(t, app, basicsURL)

	if !strings.Contains(body, "pageshow") || !strings.Contains(body, "persisted") {
		t.Errorf("the basics page does not reload when the browser restores it")
	}
}
