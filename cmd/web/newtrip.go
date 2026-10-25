package main

import (
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/Zigelzi/roundtrip/cmd/web/view"
	"github.com/Zigelzi/roundtrip/internal/db"
	"github.com/Zigelzi/roundtrip/internal/trips"
)

func (app *application) handleNewTrip(w http.ResponseWriter, r *http.Request) {
	people, err := app.queries.ListPeople(r.Context())
	if err != nil {
		app.serverError(w, "list people", err)
		return
	}
	form := view.TripForm{People: tripPeople(people, nil)} // the slider starts at its default
	for i := range form.People {
		form.People[i].Ticked = true // everyone goes unless the parent unticks them
	}
	app.render(w, r, http.StatusOK, view.NewTrip(form, app.today().Format(trips.DateLayout)))
}

// tripPeople turns the people into tick boxes, ticking those in going.
func tripPeople(people []db.FamilyMember, going map[int64]bool) []view.TripPerson {
	boxes := make([]view.TripPerson, len(people))
	for i, p := range people {
		boxes[i] = view.TripPerson{ID: p.ID, Name: p.Name, Ticked: going[p.ID]}
	}
	return boxes
}

// goingFromForm reads the ticked boxes. Only ids of real people count: a
// forged or stale value, and the Family bucket's id, are ignored, because the
// Family follows the children. A repeated id counts once.
func goingFromForm(r *http.Request, people []db.FamilyMember) map[int64]bool {
	known := make(map[int64]bool, len(people))
	for _, p := range people {
		known[p.ID] = true
	}
	going := map[int64]bool{}
	for _, v := range r.PostForm["members"] {
		if id, err := strconv.ParseInt(v, 10, 64); err == nil && known[id] {
			going[id] = true
		}
	}
	return going
}

func (app *application) handleCreateTrip(w http.ResponseWriter, r *http.Request) {
	form := view.TripForm{
		Destination:   strings.TrimSpace(r.PostFormValue("destination")),
		DepartureDate: r.PostFormValue("departure_date"),
		Nights:        strings.TrimSpace(r.PostFormValue("nights")),
	}
	people, err := app.queries.ListPeople(r.Context())
	if err != nil {
		app.serverError(w, "list people", err)
		return
	}
	going := goingFromForm(r, people)
	form.People = tripPeople(people, going)
	today := app.today()
	params, errs := trips.Validate(trips.Input{
		Destination:   form.Destination,
		DepartureDate: form.DepartureDate,
		Nights:        form.Nights,
		Going:         len(going),
	}, today)
	if len(errs) > 0 {
		form.Errors = errs
		app.render(w, r, http.StatusUnprocessableEntity, view.NewTrip(form, today.Format(trips.DateLayout)))
		return
	}
	id, err := app.tripStore.Create(r.Context(), params, going)
	if err != nil {
		// Nothing was saved, so the parent can simply try again with the
		// form as they left it.
		log.Printf("failed to create trip: %v", err)
		form.Errors = []string{"The trip could not be created. Please try again."}
		app.render(w, r, http.StatusInternalServerError, view.NewTrip(form, today.Format(trips.DateLayout)))
		return
	}
	http.Redirect(w, r, view.TripURL(id), http.StatusSeeOther)
}
