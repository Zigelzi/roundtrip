package view

import (
	"fmt"
	"strconv"
	"time"

	"github.com/Zigelzi/roundtrip/internal/trips"
)

// defaultNights is where the slider starts: 2 nights, a 3-day trip.
const defaultNights = 2

// returnHint holds the return date's place on the new trip form until a
// departure is chosen, so the line does not jump in later.
const returnHint = "Pick a departure date to see the return date."

// TripForm holds the create-trip form's values as typed, so they can be
// shown again next to validation errors.
type TripForm struct {
	Destination   string
	DepartureDate string
	Nights        string
	People        []TripPerson
	Errors        []string
}

// SliderNights is where the slider sits: the nights sent, kept within 1 to
// trips.MaxNights, or defaultNights when there are none (a new form) or they
// are not a number. Only a stale or forged form sends a value outside the
// slider; drawn as sent, the browser would move the slider into range and
// leave the label and return date disagreeing with it.
func (f TripForm) SliderNights() int {
	n, err := strconv.Atoi(f.Nights)
	if err != nil {
		return defaultNights
	}
	return min(max(n, 1), trips.MaxNights)
}

// NightsLabel is the slider's value in words, "7 nights", shown beside it and
// read out by screen readers.
func (f TripForm) NightsLabel() string {
	if n := f.SliderNights(); n != 1 {
		return fmt.Sprintf("%d nights", n)
	}
	return "1 night"
}

// ReturnDate is the day the trip comes back for the slider's nights, with its
// weekday so it can be checked against the booking: "Sun 27.12.2026". It is ""
// until a departure is known. A trip of n nights is n + 1 days, so this is the
// last day of FormatDateRange.
func (f TripForm) ReturnDate() string {
	departure, err := time.Parse(trips.DateLayout, f.DepartureDate)
	if err != nil {
		return ""
	}
	end := departure.AddDate(0, 0, f.SliderNights())
	return end.Format("Mon ") + FormatDate(end)
}

// TripPerson is one tick box on the create-trip form: a person, and whether
// they are going.
type TripPerson struct {
	ID     int64
	Name   string
	Ticked bool
}
