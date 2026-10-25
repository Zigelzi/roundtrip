package main

import (
	"net/http"

	"github.com/Zigelzi/roundtrip/cmd/web/view"
	"github.com/Zigelzi/roundtrip/internal/trips"
)

// handleIndex renders the front page: the family's trips.
func (app *application) handleIndex(w http.ResponseWriter, r *http.Request) {
	rows, err := app.queries.ListTrips(r.Context())
	if err != nil {
		app.serverError(w, "list trips", err)
		return
	}
	upcoming, past, err := trips.Split(rows, app.today())
	if err != nil {
		app.serverError(w, "sort trips", err)
		return
	}
	app.render(w, r, http.StatusOK, view.Index(upcoming, past))
}
