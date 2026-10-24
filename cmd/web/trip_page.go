package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/Zigelzi/roundtrip/cmd/web/view"
	"github.com/Zigelzi/roundtrip/internal/packing"
)

const defaultQuantity = "1"

// errTripNotFound marks a trip id that doesn't exist (or isn't a number).
var errTripNotFound = errors.New("trip not found")

func (app *application) handleTrip(w http.ResponseWriter, r *http.Request) {
	tripID, err := tripIDFromPath(r)
	if err != nil {
		app.tripNotFound(w, r)
		return
	}
	page, err := app.tripPage(r.Context(), tripID, view.ItemEdit{ItemID: editParam(r)})
	if errors.Is(err, errTripNotFound) {
		app.tripNotFound(w, r)
		return
	}
	if err != nil {
		app.serverError(w, "load trip page", err)
		return
	}
	app.render(w, r, http.StatusOK, view.TripPage(page))
}

// tripPage loads everything the trip page shows: the trip, each family
// member's items with an empty add form, and item names to suggest. edit is
// the row to show in edit mode; it is dropped if the item is not on this
// trip, and its fields start at the item's own values unless edit was submitted.
func (app *application) tripPage(ctx context.Context, tripID int64, edit view.ItemEdit) (view.TripPageData, error) {
	trip, err := app.loadTrip(ctx, tripID)
	if err != nil {
		return view.TripPageData{}, err
	}
	members, err := app.queries.ListFamilyMembers(ctx)
	if err != nil {
		return view.TripPageData{}, err
	}
	items, err := app.packingStore.TripItems(ctx, tripID)
	if err != nil {
		return view.TripPageData{}, err
	}

	suggestions, err := app.queries.ListItemNames(ctx)
	if err != nil {
		return view.TripPageData{}, err
	}

	// The packing bar counts the whole trip, the same way the packing page does
	// (12/S2): both ask packing.ProgressOf.
	progress := packing.ProgressOf(items)
	page := view.TripPageData{Trip: trip, Suggestions: suggestions, Packed: progress.Packed, Total: progress.Total}
	for _, it := range items {
		if it.ID == edit.ItemID {
			page.Edit = edit
			if !edit.Submitted {
				page.Edit.Name = it.Name
				page.Edit.Quantity = strconv.FormatInt(it.Quantity, 10)
			}
		}
	}
	byMember := packing.ByMember(items)
	for _, m := range members {
		page.Members = append(page.Members, view.MemberItems{
			ID: m.ID, Name: m.Name, Items: byMember[m.ID], Form: view.ItemForm{Quantity: defaultQuantity},
		})
	}
	return page, nil
}

// loadTrip reads a trip as pages show it. errTripNotFound says there is no such
// trip.
func (app *application) loadTrip(ctx context.Context, tripID int64) (view.Trip, error) {
	row, err := app.queries.GetTrip(ctx, tripID)
	if errors.Is(err, sql.ErrNoRows) {
		return view.Trip{}, errTripNotFound
	}
	if err != nil {
		return view.Trip{}, err
	}
	return toViewTrip(row)
}

// editParam is the ?edit= item id, or 0 when absent or not a number.
func editParam(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.URL.Query().Get("edit"), 10, 64)
	return id
}

// tripIDFromPath is the trip id of a /trips/{id} route. It exists to name what
// the wildcard "id" means there; on the basics routes the same wildcard is a
// basic item's id.
func tripIDFromPath(r *http.Request) (int64, error) {
	return pathID(r, "id")
}

func (app *application) tripNotFound(w http.ResponseWriter, r *http.Request) {
	app.render(w, r, http.StatusNotFound, view.NotFound("Trip not found"))
}
