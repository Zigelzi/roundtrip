package trips_test

import (
	"slices"
	"testing"
	"time"

	"github.com/Zigelzi/roundtrip/internal/db"
	"github.com/Zigelzi/roundtrip/internal/trips"
)

// The rules here are also covered through HTTP in cmd/web (newtrip_test.go,
// newtrip_nights_test.go, newtrip_participants_test.go, list_test.go). These
// table tests pin the rule itself, with no server or database, so a failure
// points straight at the rule. The expected messages are written out in full on
// purpose, as the HTTP tests do.

func TestValidate(t *testing.T) {
	today := time.Date(2026, 10, 25, 0, 0, 0, 0, time.UTC)
	const (
		needDestination = "Enter a destination."
		needDate        = "Choose a departure date."
		badDate         = "Choose a valid departure date."
		pastDate        = "Departure date can't be in the past."
		badNights       = "Choose 1 to 13 nights."
		needPerson      = "Choose at least one person who is going."
	)
	valid := trips.Input{Destination: "Oulu", DepartureDate: "2026-10-25", Nights: "7", Going: 2}
	with := func(change func(*trips.Input)) trips.Input {
		in := valid
		change(&in)
		return in
	}
	tests := []struct {
		name     string
		in       trips.Input
		wantDays int64
		wantErrs []string
	}{
		{"valid, departing today, nights plus the departure day", valid, 8, nil},
		{"no destination", with(func(in *trips.Input) { in.Destination = "" }), 8, []string{needDestination}},
		{"no date", with(func(in *trips.Input) { in.DepartureDate = "" }), 8, []string{needDate}},
		{"not a date", with(func(in *trips.Input) { in.DepartureDate = "25.10.2026" }), 8, []string{badDate}},
		{"yesterday", with(func(in *trips.Input) { in.DepartureDate = "2026-10-24" }), 8, []string{pastDate}},
		{"one night is the shortest", with(func(in *trips.Input) { in.Nights = "1" }), 2, nil},
		{"zero nights", with(func(in *trips.Input) { in.Nights = "0" }), 1, []string{badNights}},
		{"the longest trip", with(func(in *trips.Input) { in.Nights = "13" }), 14, nil},
		{"one night too many", with(func(in *trips.Input) { in.Nights = "14" }), 15, []string{badNights}},
		{"nights not a number", with(func(in *trips.Input) { in.Nights = "a week" }), 1, []string{badNights}},
		{"nobody going", with(func(in *trips.Input) { in.Going = 0 }), 8, []string{needPerson}},
		{"everything wrong, in form order", trips.Input{}, 1,
			[]string{needDestination, needDate, badNights, needPerson}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params, errs := trips.Validate(tt.in, today)
			if !slices.Equal(errs, tt.wantErrs) {
				t.Errorf("errs = %q, want %q", errs, tt.wantErrs)
			}
			if params.DurationDays != tt.wantDays {
				t.Errorf("DurationDays = %d, want %d", params.DurationDays, tt.wantDays)
			}
		})
	}
}

func TestReturnDay(t *testing.T) {
	trip := trips.Trip{Departure: time.Date(2026, 9, 20, 0, 0, 0, 0, time.UTC), DurationDays: 3}
	if got, want := trip.ReturnDay(), time.Date(2026, 9, 22, 0, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("ReturnDay = %v, want %v", got, want)
	}
}

func TestSplit(t *testing.T) {
	today := time.Date(2026, 10, 25, 0, 0, 0, 0, time.UTC)
	row := func(id int64, departure string, days int64) db.ListTripsRow {
		return db.ListTripsRow{
			Trip:  db.Trip{ID: id, Destination: "Trip", DepartureDate: departure, DurationDays: days},
			Total: 3, Packed: 2, Prepared: 1,
		}
	}
	// Ordered by departure date, as ListTrips returns them.
	rows := []db.ListTripsRow{
		row(1, "2026-09-01", 30), // left first, returned last of the past ones: 30.9
		row(2, "2026-09-10", 3),  // returned 12.9
		row(3, "2026-09-26", 5),  // returned 30.9, same day as trip 1
		row(4, "2026-10-23", 3),  // returns today: still upcoming
		row(5, "2026-11-01", 2),
	}
	upcoming, past, err := trips.Split(rows, today)
	if err != nil {
		t.Fatal(err)
	}
	ids := func(ts []trips.Trip) []int64 {
		var out []int64
		for _, tr := range ts {
			out = append(out, tr.ID)
		}
		return out
	}
	if got, want := ids(upcoming), []int64{4, 5}; !slices.Equal(got, want) {
		t.Errorf("upcoming = %v, want %v (nearest first)", got, want)
	}
	if got, want := ids(past), []int64{3, 1, 2}; !slices.Equal(got, want) {
		t.Errorf("past = %v, want %v (latest return first, a tie keeps the later departure first)", got, want)
	}
	if u := upcoming[0]; u.Packed != 2 || u.Prepared != 1 || u.Total != 3 {
		t.Errorf("upcoming counts = %d/%d/%d, want 2/1/3", u.Packed, u.Prepared, u.Total)
	}
	if p := past[0]; p.Packed != 0 || p.Prepared != 0 || p.Total != 0 {
		t.Errorf("past counts = %d/%d/%d, want none", p.Packed, p.Prepared, p.Total)
	}
}

func TestSplitRejectsABadStoredDate(t *testing.T) {
	rows := []db.ListTripsRow{{Trip: db.Trip{ID: 7, DepartureDate: "not a date"}}}
	if _, _, err := trips.Split(rows, time.Now()); err == nil {
		t.Error("Split accepted a trip with no valid departure date")
	}
}
