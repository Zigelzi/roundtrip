package main

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"
)

// Milestone 14 (spec/milestones/14-trip-list-progress.md): the trips list's
// past trips group and the packing progress on upcoming trips.

// pastGroup splits the trips list at the past trips group: what comes before
// it (the upcoming trips), the group's opening <details> tag, and the group
// itself. ok is false when the page has no past trips group.
func pastGroup(t *testing.T, body string) (upcoming, openTag, group string, ok bool) {
	t.Helper()
	i := strings.Index(body, "Past trips (")
	if i < 0 {
		return body, "", "", false
	}
	start := strings.LastIndex(body[:i], "<details")
	if start < 0 {
		t.Fatalf("the past trips heading is not inside a <details> group")
	}
	end := strings.Index(body[start:], "</details>")
	if end < 0 {
		t.Fatalf("the past trips group is not closed")
	}
	tagEnd := strings.Index(body[start:], ">")
	return body[:start], body[start : start+tagEnd+1], body[start : start+end], true
}

// S1: Past trips have their own group.
// S6: A parent can open the past trips group (the observable part: it is a
// <details> group whose summary is its heading).
func TestPastTripsHaveTheirOwnGroup(t *testing.T) {
	app, database := newTestApp(t)
	app.now = fixedNow(t, "2026-09-19T09:00:00Z") // 19.9.2026 in Finland

	// Inserted out of order so the order must come from sorting.
	insertTrip(t, database, "Kuopio", "2026-06-10", 2)
	insertTrip(t, database, "Levi", "2026-12-01", 5)
	insertTrip(t, database, "Turku", "2026-08-01", 3)
	insertTrip(t, database, "Parainen", "2026-09-20", 3)

	body := get(t, app, "/")

	upcoming, openTag, group, ok := pastGroup(t, body)
	if !ok {
		t.Fatalf("no past trips group on the trips list")
	}
	parainen, levi := strings.Index(upcoming, "Parainen"), strings.Index(upcoming, "Levi")
	if parainen < 0 || levi < 0 || parainen > levi {
		t.Errorf("upcoming trips: Parainen@%d, Levi@%d; want both above the past group, nearest first", parainen, levi)
	}
	if !strings.Contains(group, "Past trips (2)") {
		t.Errorf("past group heading does not read \"Past trips (2)\":\n%s", group)
	}
	summary := between(t, group, "<summary", "</summary>")
	if !strings.Contains(summary, "Past trips (2)") {
		t.Errorf("\"Past trips (2)\" is not the group's summary, so it cannot be tapped to open it (S6):\n%s", summary)
	}
	turku, kuopio := strings.Index(group, "Turku"), strings.Index(group, "Kuopio")
	if turku < 0 || kuopio < 0 || turku > kuopio {
		t.Errorf("past trips: Turku@%d, Kuopio@%d; want both in the group, most recent first", turku, kuopio)
	}
	// 14/R9: closed by default, past trips are rarely what the app is
	// opened for.
	if strings.Contains(openTag, " open") {
		t.Errorf("past trips group is open by default, want closed: %s", openTag)
	}
}

// S2: A trip in progress is not past.
// S3: A trip is past from the day after its return.
func TestTripIsPastFromTheDayAfterItsReturn(t *testing.T) {
	tests := []struct {
		name string
		now  string
		past bool
	}{
		{"the day before departure", "2026-09-19T09:00:00Z", false},
		{"departure day", "2026-09-20T09:00:00Z", false},
		{"during the trip", "2026-09-21T09:00:00Z", false},
		{"return day", "2026-09-22T09:00:00Z", false},
		{"the day after return", "2026-09-23T09:00:00Z", true},
		// 22:30 UTC on 22.9 is already 23.9 in Finland (01/S5: "today" is
		// the Finnish date).
		{"just after midnight in Finland", "2026-09-22T22:30:00Z", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, database := newTestApp(t)
			app.now = fixedNow(t, tt.now)
			insertTrip(t, database, "Parainen", "2026-09-20", 3) // 20.–22.9.2026

			body := get(t, app, "/")

			upcoming, _, group, _ := pastGroup(t, body)
			inPast := strings.Contains(group, "Parainen")
			inUpcoming := strings.Contains(upcoming, "Parainen")
			if inPast != tt.past || inUpcoming == tt.past {
				t.Errorf("Parainen in upcoming = %v, in past = %v; want past = %v", inUpcoming, inPast, tt.past)
			}
		})
	}
}

// S4: No past group without past trips.
func TestNoPastGroupWithoutPastTrips(t *testing.T) {
	app, database := newTestApp(t)
	app.now = fixedNow(t, "2026-09-19T09:00:00Z")
	insertTrip(t, database, "Parainen", "2026-09-20", 3)
	insertTrip(t, database, "Levi", "2026-12-01", 5)

	body := get(t, app, "/")

	if _, _, _, ok := pastGroup(t, body); ok {
		t.Errorf("trips list has a past trips group with no past trips")
	}
}

// S5: Only past trips.
func TestOnlyPastTrips(t *testing.T) {
	app, database := newTestApp(t)
	app.now = fixedNow(t, "2026-09-19T09:00:00Z")
	insertTrip(t, database, "Kuopio", "2026-06-10", 2)

	body := get(t, app, "/")

	upcoming, openTag, group, ok := pastGroup(t, body)
	if !ok {
		t.Fatalf("no past trips group on a list of only past trips")
	}
	if !strings.Contains(group, "Past trips (1)") || !strings.Contains(group, "Kuopio") {
		t.Errorf("past group does not hold Kuopio under \"Past trips (1)\":\n%s", group)
	}
	if strings.Contains(openTag, " open") {
		t.Errorf("past trips group is open, want closed (14/R9): %s", openTag)
	}
	if strings.Contains(body, "No trips yet") {
		t.Errorf("trips list says \"No trips yet\" while it has a past trip")
	}
	// 16/S3: reverses 14/Q3. The heading stays, with a line saying why the
	// list above the past group is empty.
	if !strings.Contains(upcoming, ">Upcoming trips<") {
		t.Errorf("trips list has no \"Upcoming trips\" heading above the past group")
	}
	if !strings.Contains(upcoming, "No upcoming trips.") {
		t.Errorf("trips list does not say there are no upcoming trips")
	}
	if strings.Contains(upcoming, "<ul") {
		t.Errorf("trips list has an upcoming list with no upcoming trips")
	}
}

// tripRow is the trips list row of the trip going to destination: its whole
// <li>, from the list item to its end.
func tripRow(t *testing.T, body, destination string) string {
	t.Helper()
	i := strings.Index(body, ">"+destination+"<")
	if i < 0 {
		t.Fatalf("trips list has no trip to %q", destination)
	}
	start := strings.LastIndex(body[:i], "<li")
	end := strings.Index(body[i:], "</li>")
	if start < 0 || end < 0 {
		t.Fatalf("trip to %q is not a list item", destination)
	}
	return body[start : i+end]
}

// insertItems adds n items for Parent 1, the first packed of them packed and
// the next prepared of them prepared, the rest left planned.
func insertItems(t *testing.T, database *sql.DB, tripID int64, n, packed, prepared int) {
	t.Helper()
	for i := range n {
		id := insertItem(t, database, tripID, "Parent 1", fmt.Sprintf("Item %d", i+1), 1)
		switch {
		case i < packed:
			packItem(t, database, id)
		case i < packed+prepared:
			prepareItem(t, database, id)
		}
	}
}

// S7: An upcoming trip shows how far packing has got.
func TestUpcomingTripShowsPackingProgress(t *testing.T) {
	app, database := newTestApp(t)
	app.now = fixedNow(t, "2026-09-19T09:00:00Z")
	levi := insertTrip(t, database, "Levi", "2026-12-01", 5)
	insertItems(t, database, levi, 40, 18, 6)

	row := tripRow(t, get(t, app, "/"), "Levi")

	if !strings.Contains(row, "18 of 40 packed") {
		t.Errorf("Levi's row does not read \"18 of 40 packed\":\n%s", row)
	}
	// 18 of 40 is 45%, 6 of 40 is 15%.
	wantBar(t, "Levi's row", row, 45, 15)
	// Screen readers hear the words; the bar is hidden from them: the
	// segments sit inside an aria-hidden element that has not closed yet.
	if i := strings.Index(row, `data-bar="packed"`); i >= 0 {
		h := strings.LastIndex(row[:i], `aria-hidden="true"`)
		if h < 0 || strings.Contains(row[h:i], "</") {
			t.Errorf("the bar is not hidden from screen readers:\n%s", row)
		}
	}
	// The same count as the trip page's packing bar (14/R4, 12/S2).
	if bar := packingBar(t, get(t, app, tripURLFor(levi))); !strings.Contains(bar, "18 of 40 packed") {
		t.Errorf("the trip page's packing bar does not agree with the list's \"18 of 40 packed\":\n%s", bar)
	}
}

// S8: A fully packed trip reads "All packed".
func TestFullyPackedTripReadsAllPacked(t *testing.T) {
	app, database := newTestApp(t)
	app.now = fixedNow(t, "2026-09-19T09:00:00Z")
	levi := insertTrip(t, database, "Levi", "2026-12-01", 5)
	insertItems(t, database, levi, 3, 3, 0)

	row := tripRow(t, get(t, app, "/"), "Levi")

	if !strings.Contains(row, "All packed") {
		t.Errorf("Levi's row does not read \"All packed\":\n%s", row)
	}
	if strings.Contains(row, "3 of 3 packed") {
		t.Errorf("Levi's row reads \"3 of 3 packed\" beside \"All packed\":\n%s", row)
	}
	wantBar(t, "Levi's row", row, 100, 0)
}

// S9: A trip with nothing on it shows no progress.
// S10: Past trips show no progress.
func TestNoProgressWithoutItemsOrOnPastTrips(t *testing.T) {
	app, database := newTestApp(t)
	app.now = fixedNow(t, "2026-09-19T09:00:00Z")
	insertTrip(t, database, "Levi", "2026-12-01", 5) // upcoming, no items
	kuopio := insertTrip(t, database, "Kuopio", "2026-06-10", 2)
	insertItems(t, database, kuopio, 4, 2, 1)

	body := get(t, app, "/")

	for _, trip := range []struct{ destination, dates string }{
		{"Levi", "1.–5.12.2026"},
		{"Kuopio", "10.–11.6.2026"},
	} {
		row := tripRow(t, body, trip.destination)
		if !strings.Contains(row, trip.dates) {
			t.Errorf("%s's row does not show its dates %q:\n%s", trip.destination, trip.dates, row)
		}
		if strings.Contains(row, "data-bar") || strings.Contains(row, "packed") {
			t.Errorf("%s's row shows packing progress, want none:\n%s", trip.destination, row)
		}
	}
}

// S1: past trips are listed most recent first, by when they ended: a long
// trip that departed earlier but came back later is above a short one that
// sat inside it (14, Code review).
func TestPastTripsMostRecentReturnFirst(t *testing.T) {
	app, database := newTestApp(t)
	app.now = fixedNow(t, "2026-09-20T09:00:00Z")
	insertTrip(t, database, "Lapland", "2026-09-01", 14) // 1.–14.9
	insertTrip(t, database, "Turku", "2026-09-05", 2)    // 5.–6.9

	_, _, group, ok := pastGroup(t, get(t, app, "/"))
	if !ok {
		t.Fatalf("no past trips group")
	}
	lapland, turku := strings.Index(group, "Lapland"), strings.Index(group, "Turku")
	if lapland < 0 || turku < 0 || lapland > turku {
		t.Errorf("past trips: Lapland@%d, Turku@%d; want Lapland first, it came back last", lapland, turku)
	}
}

// Milestone 16 (spec/milestones/16-trips-list-upcoming.md), slice 1: the
// Upcoming heading.

// S1: Upcoming trips have a heading.
func TestUpcomingTripsHaveAHeading(t *testing.T) {
	app, database := newTestApp(t)
	app.now = fixedNow(t, "2026-09-19T09:00:00Z")
	insertTrip(t, database, "Parainen", "2026-09-20", 3)
	insertTrip(t, database, "Levi", "2026-12-01", 5)
	insertTrip(t, database, "Kuopio", "2026-06-10", 2)

	upcoming, _, _, ok := pastGroup(t, get(t, app, "/"))

	if !ok {
		t.Fatalf("no past trips group")
	}
	heading := strings.Index(upcoming, ">Upcoming trips<")
	parainen, levi := strings.Index(upcoming, "Parainen"), strings.Index(upcoming, "Levi")
	if heading < 0 || parainen < heading || levi < heading {
		t.Errorf("heading@%d, Parainen@%d, Levi@%d; want the \"Upcoming trips\" heading above both", heading, parainen, levi)
	}
	// Not inside a <details>: pastGroup cuts at the past group's <details>,
	// so anything left of it is outside every group. A heading that is a
	// real heading element is read by screen readers as one.
	if !strings.Contains(upcoming, "<h2") {
		t.Errorf("\"Upcoming trips\" is not a heading element:\n%s", upcoming)
	}
	if strings.Contains(upcoming, "No upcoming trips.") {
		t.Errorf("trips list says there are no upcoming trips while it has two")
	}
}

// S2: The heading shows without past trips.
func TestUpcomingHeadingWithoutPastTrips(t *testing.T) {
	app, database := newTestApp(t)
	app.now = fixedNow(t, "2026-09-19T09:00:00Z")
	insertTrip(t, database, "Parainen", "2026-09-20", 3)

	body := get(t, app, "/")

	if !strings.Contains(body, ">Upcoming trips<") {
		t.Errorf("trips list has no \"Upcoming trips\" heading")
	}
	if _, _, _, ok := pastGroup(t, body); ok {
		t.Errorf("trips list has a past trips group with no past trips")
	}
}

// S4: No trips at all.
func TestNoTripsAtAllHasNoUpcomingHeading(t *testing.T) {
	app, _ := newTestApp(t)
	app.now = fixedNow(t, "2026-09-19T09:00:00Z")

	body := get(t, app, "/")

	if !strings.Contains(body, "No trips yet") {
		t.Errorf("empty trips list does not say \"No trips yet\"")
	}
	if strings.Contains(body, ">Upcoming trips<") || strings.Contains(body, "No upcoming trips.") {
		t.Errorf("empty trips list shows the Upcoming heading or its empty line")
	}
}

// Slice 2: progress only once packing has started.

// S5: A planned trip shows no progress.
func TestPlannedTripShowsNoProgress(t *testing.T) {
	app, database := newTestApp(t)
	app.now = fixedNow(t, "2026-09-19T09:00:00Z")
	levi := insertTrip(t, database, "Levi", "2026-12-01", 5)
	insertItems(t, database, levi, 40, 0, 0)

	row := tripRow(t, get(t, app, "/"), "Levi")

	if !strings.Contains(row, "1.–5.12.2026") {
		t.Errorf("Levi's row does not show its dates:\n%s", row)
	}
	if strings.Contains(row, "data-bar") || strings.Contains(row, "packed") {
		t.Errorf("Levi's row shows progress with nothing prepared or packed:\n%s", row)
	}
}

// S6: Preparing an item starts the progress.
func TestPreparingAnItemStartsTheProgress(t *testing.T) {
	app, database := newTestApp(t)
	app.now = fixedNow(t, "2026-09-19T09:00:00Z")
	levi := insertTrip(t, database, "Levi", "2026-12-01", 5)
	insertItems(t, database, levi, 40, 0, 6)

	row := tripRow(t, get(t, app, "/"), "Levi")

	if !strings.Contains(row, "0 of 40 packed") {
		t.Errorf("Levi's row does not read \"0 of 40 packed\":\n%s", row)
	}
	wantBar(t, "Levi's row", row, 0, 15)
}

// S7 is 14/S7 (TestUpcomingTripShowsPackingProgress) with nothing prepared.
func TestPackingAnItemStartsTheProgress(t *testing.T) {
	app, database := newTestApp(t)
	app.now = fixedNow(t, "2026-09-19T09:00:00Z")
	levi := insertTrip(t, database, "Levi", "2026-12-01", 5)
	insertItems(t, database, levi, 40, 18, 0)

	row := tripRow(t, get(t, app, "/"), "Levi")

	if !strings.Contains(row, "18 of 40 packed") {
		t.Errorf("Levi's row does not read \"18 of 40 packed\":\n%s", row)
	}
	wantBar(t, "Levi's row", row, 45, 0)
}

// S8: Taking everything back hides the progress again. The state is set
// through the requests a parent uses, so "started" cannot be a stored flag.
func TestTakingEverythingBackHidesTheProgress(t *testing.T) {
	app, database := newTestApp(t)
	app.now = fixedNow(t, "2026-09-19T09:00:00Z")
	levi := insertTrip(t, database, "Levi", "2026-12-01", 5)
	first := memberID(t, database, familyMembers[0])
	var ids []int64
	for i := range 40 {
		id := insertItem(t, database, levi, familyMembers[0], fmt.Sprintf("Item %d", i+1), 1)
		ids = append(ids, id)
		switch {
		case i < 18:
			packItem(t, database, id)
		case i < 24:
			prepareItem(t, database, id)
		}
	}
	if row := tripRow(t, get(t, app, "/"), "Levi"); !strings.Contains(row, "18 of 40 packed") {
		t.Fatalf("setup: Levi's row does not show progress:\n%s", row)
	}

	for i, id := range ids[:24] {
		if i < 18 {
			sendHTMX(t, app, unpackItemURL(levi, first, id), nil)
		}
		sendHTMX(t, app, unprepareItemURL(levi, first, id), nil)
	}

	row := tripRow(t, get(t, app, "/"), "Levi")
	if !strings.Contains(row, "1.–5.12.2026") {
		t.Errorf("Levi's row does not show its dates:\n%s", row)
	}
	if strings.Contains(row, "data-bar") || strings.Contains(row, "packed") {
		t.Errorf("Levi's row still shows progress with everything back to planned:\n%s", row)
	}
}

// From milestone 01 (spec/milestones/01-packing-list.md): the S-numbers
// below are that milestone's trip scenarios.

// S1: Parent with no trips is prompted to create one.
func TestNoTripsPromptsToCreate(t *testing.T) {
	app, _ := newTestApp(t)

	body := get(t, app, "/")

	if !strings.Contains(body, "No trips yet") {
		t.Errorf("front page does not say there are no trips yet")
	}
	if !strings.Contains(body, `href="/trips/new"`) {
		t.Errorf("front page has no link to create a trip")
	}
}

// S2: Parent sees their trips, upcoming first.
func TestTripsListedUpcomingFirst(t *testing.T) {
	app, database := newTestApp(t)
	app.now = fixedNow(t, "2026-09-19T09:00:00Z") // 19.9.2026 in Finland

	// Inserted out of order so the list order must come from sorting.
	insertTrip(t, database, "Far away", "2026-12-01", 5)
	insertTrip(t, database, "Past trip", "2026-06-10", 2)
	insertTrip(t, database, "Parainen", "2026-09-20", 3)

	body := get(t, app, "/")

	for _, want := range []string{"Parainen", "20.–22.9.2026", "3 days", "Far away", "1.–5.12.2026", "5 days", "Past trip", "10.–11.6.2026", "2 days"} {
		if !strings.Contains(body, want) {
			t.Errorf("front page does not show %q", want)
		}
	}
	nearest, later, past := strings.Index(body, "Parainen"), strings.Index(body, "Far away"), strings.Index(body, "Past trip")
	if !(nearest < later && later < past) {
		t.Errorf("order = Parainen@%d, Far away@%d, Past trip@%d; want nearest upcoming, later upcoming, then past", nearest, later, past)
	}
	if !strings.Contains(body, `href="/trips/`) {
		t.Errorf("trips are not linked to their pages")
	}
}

// From milestone 09 (spec/milestones/09-visual-refresh.md): the S-numbers
// below are that milestone's.

// S2: Basics is beside the title on the trips page.
func TestTripsPageHasBasicsBesideTheTitle(t *testing.T) {
	app, _ := newTestApp(t)

	header := pageHeader(t, get(t, app, "/"))

	if !strings.Contains(header, ">Roundtrip</h1>") {
		t.Errorf("trips page header has no Roundtrip title:\n%s", header)
	}
	basics := strings.Index(header, `href="/basics"`)
	newTrip := strings.Index(header, `href="/trips/new"`)
	if basics < 0 {
		t.Errorf("trips page header has no link to the basics:\n%s", header)
	}
	if newTrip < 0 {
		t.Errorf("trips page header has no New trip link:\n%s", header)
	}
	if basics >= 0 && newTrip >= 0 && basics > newTrip {
		t.Errorf("Basics comes after New trip; it belongs beside the title, above New trip")
	}
}

// S3: A parent with no trips is pointed to the basics first.
func TestNoTripsPointsToTheBasics(t *testing.T) {
	app, _ := newTestApp(t)

	_, main, ok := strings.Cut(get(t, app, "/"), "</header>")
	if !ok {
		t.Fatalf("trips page has no <header>")
	}

	for _, want := range []string{"No trips yet", "basics already on the list"} {
		if !strings.Contains(main, want) {
			t.Errorf("empty trips page does not say %q", want)
		}
	}
	link := linkWithText(t, main, "Check basics")
	if !strings.Contains(link, `href="/basics"`) {
		t.Errorf("Check basics does not go to the basics page: %s", link)
	}
}
