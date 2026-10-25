package trips

import (
	"fmt"
	"time"

	"github.com/Zigelzi/roundtrip/internal/db"
)

// Trip is a trip as pages show it.
type Trip struct {
	ID           int64
	Destination  string
	Departure    time.Time
	DurationDays int64
	// Packed, Prepared and Total count the trip's items for the trips list's
	// progress (14/S7). Only the list fills them in, and only for upcoming
	// trips, so they are zero on every other page.
	Packed   int
	Prepared int
	Total    int
}

// ReturnDay is the trip's last day: the departure day counts, so a 3-day
// trip from 20.9 returns on 22.9.
func (t Trip) ReturnDay() time.Time {
	return t.Departure.AddDate(0, 0, int(t.DurationDays)-1)
}

// DateLayout is how dates travel in forms (<input type="date">) and the
// database.
const DateLayout = "2006-01-02"

// FromRow turns a stored trip into a Trip. It fails only if the stored
// departure date is not a date, which the app never writes.
func FromRow(row db.Trip) (Trip, error) {
	departure, err := time.Parse(DateLayout, row.DepartureDate)
	if err != nil {
		return Trip{}, fmt.Errorf("trip %d has invalid departure date %q: %w", row.ID, row.DepartureDate, err)
	}
	return Trip{
		ID:           row.ID,
		Destination:  row.Destination,
		Departure:    departure,
		DurationDays: row.DurationDays,
	}, nil
}
