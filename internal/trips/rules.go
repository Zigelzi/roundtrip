package trips

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/Zigelzi/roundtrip/internal/db"
)

// MaxNights caps a trip's length at 14 days, so a typo can't create a trip
// with hundreds of basics that can't be deleted (04/S11). It is the end of the
// new trip form's slider, which starts at 1: a trip is at least 2 days
// (13/R2).
const MaxNights = 13

// choosePerson is the message for a trip with nobody going.
const choosePerson = "Choose at least one person who is going."

// Input is what a parent filled in for a new trip, before it is checked. The
// text fields are trimmed, as sent by the form; Going is how many real people
// were ticked.
type Input struct {
	Destination   string
	DepartureDate string
	Nights        string
	Going         int
}

// Validate checks a new trip against today. It returns the values to store,
// or one user-facing message per problem.
func Validate(in Input, today time.Time) (db.CreateTripParams, []string) {
	var errs []string
	if in.Destination == "" {
		errs = append(errs, "Enter a destination.")
	}
	departure, err := time.Parse(DateLayout, in.DepartureDate)
	switch {
	case in.DepartureDate == "":
		errs = append(errs, "Choose a departure date.")
	case err != nil:
		errs = append(errs, "Choose a valid departure date.")
	case departure.Before(today):
		errs = append(errs, "Departure date can't be in the past.")
	}

	// Trips are stored in days and the departure day counts, so 7 nights,
	// 20.–27.12, is 8 days.
	nights, err := strconv.Atoi(in.Nights)
	if err != nil || nights < 1 || nights > MaxNights {
		errs = append(errs, fmt.Sprintf("Choose 1 to %d nights.", MaxNights))
	}
	if in.Going == 0 {
		errs = append(errs, choosePerson)
	}
	return db.CreateTripParams{
		Destination:   in.Destination,
		DepartureDate: in.DepartureDate,
		DurationDays:  int64(nights + 1),
	}, errs
}

// Split splits stored trips (ordered by departure date) into the front page's
// two groups: upcoming trips, nearest first, and past trips, the most recently
// returned first. A trip is past from the day after its return, so a trip
// departing today, or one the family is on, is upcoming (14/R2). Only upcoming
// trips carry their packing counts; past trips show none (14/S10).
func Split(rows []db.ListTripsRow, today time.Time) (upcoming, past []Trip, err error) {
	for _, row := range rows {
		trip, err := FromRow(row.Trip)
		if err != nil {
			return nil, nil, err
		}
		if trip.ReturnDay().Before(today) {
			past = append(past, trip)
			continue
		}
		trip.Packed, trip.Prepared, trip.Total = int(row.Packed), int(row.Prepared), int(row.Total)
		upcoming = append(upcoming, trip)
	}
	// By return day, not departure: a long trip that left first can come
	// back last (14, Code review). Stable, so trips returning the same day
	// keep the later departure first.
	slices.Reverse(past)
	slices.SortStableFunc(past, func(a, b Trip) int {
		return b.ReturnDay().Compare(a.ReturnDay())
	})
	return upcoming, past, nil
}
