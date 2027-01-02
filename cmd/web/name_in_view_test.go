package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Milestone 22 (spec/milestones/22-name-stays-in-view.md): the person's name
// stays at the top while their list scrolls. A Go test cannot see scrolling,
// so these check what makes it work: which element carries the fixed name's
// classes. The scrolling itself is checked in a browser and on a phone.

// hasClass reports whether an opening tag's class attribute holds class.
func hasClass(t *testing.T, tag, class string) bool {
	t.Helper()
	_, rest, found := strings.Cut(tag, `class="`)
	if !found {
		t.Fatalf("no class attribute in %s", tag)
	}
	classes, _, _ := strings.Cut(rest, `"`)
	return slices.Contains(strings.Fields(classes), class)
}

// wantFixedName checks that tag stays at the top, on its own background and
// above the rows (22/R2).
func wantFixedName(t *testing.T, where, tag string) {
	t.Helper()
	for _, class := range []string{"sticky", "top-0", "z-10", "bg-surface"} {
		if !hasClass(t, tag, class) {
			t.Errorf("%s: the name has no %s: %s", where, class, tag)
		}
	}
}

// wantScrollingTopBar checks that the page's top bar scrolls away.
func wantScrollingTopBar(t *testing.T, body string) {
	t.Helper()
	header := pageHeader(t, body)
	if tag := header[:strings.Index(header, ">")+1]; hasClass(t, tag, "sticky") {
		t.Errorf("the top bar still stays at the top: %s", tag)
	}
}

// S1 and S2: every person's name on the packing page stays at the top, with
// their count and bar, and the top bar does not.
func TestNamesStayInViewWhilePacking(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	insertItem(t, database, tripID, "Parent 1", "Socks", 4)

	body := get(t, app, packURLFor(tripID))

	wantScrollingTopBar(t, body)
	for _, name := range familyMembers {
		id := packHeadID(memberID(t, database, name))
		wantFixedName(t, name, tagWith(t, body, `id="`+id+`"`, "<div"))
	}
}

// S3: a tap replaces the name row, and the new one stays at the top too, with
// the new count.
func TestNameStaysInViewAfterPackingAnItem(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	packItem(t, database, insertItem(t, database, tripID, "Parent 1", "Socks", 4))
	charger := insertItem(t, database, tripID, "Parent 1", "Charger", 1)
	prepareItem(t, database, charger)
	insertItem(t, database, tripID, "Parent 1", "Book", 1)
	insertItem(t, database, tripID, "Parent 1", "Hat", 1)

	member := memberID(t, database, "Parent 1")
	reply := sendHTMX(t, app, packItemURL(tripID, member, charger), partShown).Body.String()

	head := packFragment(t, reply, packHeadID(member))
	wantFixedName(t, "the reply", tagWith(t, head, `id="`+packHeadID(member)+`"`, "<div"))
	if !strings.Contains(head, "2 of 4 packed") {
		t.Errorf("the name row does not show the new count:\n%s", head)
	}
}

// S5 and S6: every person's name on the trip page stays at the top, with
// their count, and the top bar does not. 24/S4: adding is at the end of the
// list, so the name row holds no link or button.
func TestNamesStayInViewWhilePlanning(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	insertItem(t, database, tripID, "Parent 1", "Socks", 4)

	body := get(t, app, tripURLFor(tripID))

	wantScrollingTopBar(t, body)
	for _, name := range familyMembers {
		heading := memberHeading(t, memberSection(t, body, name))
		wantFixedName(t, name, tagWith(t, heading, "class=", "<h2"))
		if !strings.Contains(heading, " item") {
			t.Errorf("%s: the name row has no item count:\n%s", name, heading)
		}
		if strings.Contains(heading, "<a") || strings.Contains(heading, "<button") {
			t.Errorf("%s: the name row still has something to tap:\n%s", name, heading)
		}
	}
}

// S7 and S9: a jump to a person puts their name at the very top, and a jump
// to an item leaves room for the name above it (56px for a row of about 48px,
// 24/S6).
func TestJumpsOnTheTripPageLeaveRoomForTheName(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	socks := insertItem(t, database, tripID, "Parent 1", "Socks", 4)

	for _, path := range []string{tripURLFor(tripID), fmt.Sprintf("%s?edit=%d", tripURLFor(tripID), socks)} {
		body := get(t, app, path)
		section := tagWith(t, body, `data-member="Parent 1"`, "<section")
		if strings.Contains(section, "scroll-mt-") {
			t.Errorf("%s: a jump to Parent 1 leaves a gap above the name: %s", path, section)
		}
		row := tagWith(t, body, fmt.Sprintf(`id="item-%d"`, socks), "<li")
		if !hasClass(t, row, "scroll-mt-14") {
			t.Errorf("%s: a jump to an item leaves no room for the name: %s", path, row)
		}
	}
}

// S8: every element that moves on its own during the edit animation has a
// name of its own, the fixed names included. The browser skips the animation
// when two elements share one.
func TestTransitionNamesOnTheTripPageAreUnique(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	for _, name := range familyMembers {
		insertItem(t, database, tripID, name, "Socks", 4)
	}

	body := get(t, app, tripURLFor(tripID))

	for _, name := range familyMembers {
		heading := tagWith(t, memberHeading(t, memberSection(t, body, name)), "class=", "<h2")
		if !strings.Contains(heading, "view-transition-name") {
			t.Errorf("%s: the name row has no transition name: %s", name, heading)
		}
	}
	assertUniqueTransitionNames(t, body)
}

func assertUniqueTransitionNames(t *testing.T, body string) {
	t.Helper()
	seen := map[string]bool{}
	for _, m := range regexp.MustCompile(`view-transition-name: ?([\w-]+)`).FindAllStringSubmatch(body, -1) {
		if seen[m[1]] {
			t.Errorf("transition name %q is used twice", m[1])
		}
		seen[m[1]] = true
	}
}

// Milestone 25: the tab row must hold its own hidden screen-reader counts.
// They are absolutely positioned, so unless the row is positioned too, the ones
// scrolled out of sight make the whole page wider than the phone, and the name
// then no longer stays at the top. A Go test cannot measure the page, so this
// checks the class that prevents it.
func TestTabRowDoesNotWidenThePage(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	insertItem(t, database, tripID, "Parent 1", "Socks", 4)

	row := tagWith(t, get(t, app, packURLFor(tripID)), `id="person-tabs"`, "<div")

	for _, class := range []string{"relative", "overflow-x-auto"} {
		if !hasClass(t, row, class) {
			t.Errorf("the tab row has no %s: %s", class, row)
		}
	}
}
