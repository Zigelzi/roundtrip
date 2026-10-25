package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/Zigelzi/roundtrip/cmd/web/view"
	"github.com/Zigelzi/roundtrip/internal/db"
	"github.com/Zigelzi/roundtrip/internal/packing"
	"github.com/Zigelzi/roundtrip/internal/trips"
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
func (app *application) loadTrip(ctx context.Context, tripID int64) (trips.Trip, error) {
	row, err := app.queries.GetTrip(ctx, tripID)
	if errors.Is(err, sql.ErrNoRows) {
		return trips.Trip{}, errTripNotFound
	}
	if err != nil {
		return trips.Trip{}, err
	}
	return trips.FromRow(row)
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

// Items on the trip page: adding, editing and removing them.

func (app *application) handleAddItem(w http.ResponseWriter, r *http.Request) {
	tripID, err := tripIDFromPath(r)
	if err != nil {
		app.tripNotFound(w, r)
		return
	}
	memberID, err := pathID(r, "memberID")
	if err != nil {
		app.tripNotFound(w, r)
		return
	}
	// The trip page data is loaded up front: it holds the member's current
	// items for the duplicate check, and is re-rendered if the input is invalid.
	// A row being edited stays in edit mode (the form carries ?edit=) in the
	// htmx reply and when the input is invalid. A plain successful add
	// redirects to the member's section and closes it; accepted, since it
	// only happens without JavaScript.
	page, err := app.tripPage(r.Context(), tripID, view.ItemEdit{ItemID: editParam(r)})
	if errors.Is(err, errTripNotFound) {
		app.tripNotFound(w, r)
		return
	}
	if err != nil {
		app.serverError(w, "load trip page", err)
		return
	}
	i := slices.IndexFunc(page.Members, func(m view.MemberItems) bool { return m.ID == memberID })
	if i < 0 {
		app.render(w, r, http.StatusNotFound, view.NotFound("Family member not found"))
		return
	}

	form := view.ItemForm{
		Name:     strings.TrimSpace(r.PostFormValue("name")),
		Quantity: strings.TrimSpace(r.PostFormValue("quantity")),
	}
	quantity, errs := packing.ValidateItem(
		packing.ItemInput{Name: form.Name, Quantity: form.Quantity},
		page.Members[i].Name, page.Members[i].Items, 0)
	if len(errs) > 0 {
		form.Errors = errs
		page.Members[i].Form = form
		if isHTMX(r) {
			app.render(w, r, http.StatusUnprocessableEntity, view.MemberItemList(tripID, page.Members[i], page.Edit))
			return
		}
		app.render(w, r, http.StatusUnprocessableEntity, view.TripPage(page))
		return
	}
	err = app.queries.CreateItem(r.Context(), db.CreateItemParams{
		TripID:         tripID,
		FamilyMemberID: memberID,
		Name:           form.Name,
		NameKey:        packing.ItemKey(form.Name),
		Quantity:       quantity,
	})
	// A unique violation is a double-tapped Add: the first request already
	// saved the item, so treat it as success.
	if err != nil && !db.IsUniqueViolation(err) {
		app.serverError(w, "create item", err)
		return
	}
	app.itemsChanged(w, r, tripID, memberID)
}

// itemsChanged answers a successful add or remove: htmx gets the member's
// fresh item list to swap in, and the packing bar with its new count (12/S4);
// a plain form post is redirected back to the member's section.
func (app *application) itemsChanged(w http.ResponseWriter, r *http.Request, tripID, memberID int64) {
	if !isHTMX(r) {
		http.Redirect(w, r, view.MemberURL(tripID, memberID), http.StatusSeeOther)
		return
	}
	page, err := app.tripPage(r.Context(), tripID, view.ItemEdit{ItemID: editParam(r)})
	if err != nil {
		app.serverError(w, "load trip page", err)
		return
	}
	i := slices.IndexFunc(page.Members, func(m view.MemberItems) bool { return m.ID == memberID })
	if i < 0 {
		app.serverError(w, "find member", fmt.Errorf("member %d missing from trip %d", memberID, tripID))
		return
	}
	app.render(w, r, http.StatusOK, view.ItemsChanged(page, page.Members[i]))
}

// isHTMX reports whether the request came from htmx rather than a plain form.
func isHTMX(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}

// handleSaveItem saves an item's new name and quantity (04/S8, 15). Only
// those change; a packed item stays packed (04/R2). A save with no name field
// at all, from a page opened before names were editable, keeps the name
// (15/S13). An invalid value re-renders the trip page with the row still in
// edit mode and what was typed in its fields (04/S9, 15/S4, S5).
func (app *application) handleSaveItem(w http.ResponseWriter, r *http.Request) {
	tripID, err := tripIDFromPath(r)
	if err != nil {
		app.tripNotFound(w, r)
		return
	}
	itemID, err := pathID(r, "itemID")
	if err != nil {
		app.itemNotFound(w, r)
		return
	}
	typedName := strings.TrimSpace(r.PostFormValue("name"))
	_, hasName := r.PostForm["name"]
	typedQuantity := strings.TrimSpace(r.PostFormValue("quantity"))

	// The page is loaded first: it says whether the item is on this trip, and
	// holds the owner's other items for the duplicate check. tripPage drops an
	// edit for an item that is not on this trip.
	edit := view.ItemEdit{ItemID: itemID, Name: typedName, Quantity: typedQuantity, Submitted: true}
	page, err := app.tripPage(r.Context(), tripID, edit)
	if errors.Is(err, errTripNotFound) {
		app.tripNotFound(w, r)
		return
	}
	if err != nil {
		app.serverError(w, "load trip page", err)
		return
	}
	if page.Edit.ItemID == 0 {
		app.itemNotFound(w, r)
		return
	}
	owner, current := findItem(page.Members, itemID)
	if !hasName {
		typedName = current.Name
		page.Edit.Name = typedName
	}

	quantity, errs := packing.ValidateItem(
		packing.ItemInput{Name: typedName, Quantity: typedQuantity},
		page.Members[owner].Name, page.Members[owner].Items, itemID)
	if len(errs) > 0 {
		app.refuseItemSave(w, r, page, errs)
		return
	}
	_, err = app.queries.UpdateItem(r.Context(), db.UpdateItemParams{
		Name:     typedName,
		NameKey:  packing.ItemKey(typedName),
		Quantity: quantity,
		ID:       itemID,
		TripID:   tripID,
	})
	// A unique violation is the other parent adding the same name a moment
	// ago: refuse it like any duplicate. Unlike adding, it is not a
	// double tap, since this save did not happen.
	if db.IsUniqueViolation(err) {
		app.refuseItemSave(w, r, page, []string{packing.AlreadyHas(page.Members[owner].Name, typedName)})
		return
	}
	if errors.Is(err, sql.ErrNoRows) {
		app.itemNotFound(w, r)
		return
	}
	if err != nil {
		app.serverError(w, "update item", err)
		return
	}
	http.Redirect(w, r, view.ItemURL(tripID, itemID), http.StatusSeeOther)
}

// refuseItemSave answers a refused save with the trip page, the row still
// open with what was typed.
func (app *application) refuseItemSave(w http.ResponseWriter, r *http.Request, page view.TripPageData, errs []string) {
	page.Edit.Errors = errs
	app.render(w, r, http.StatusUnprocessableEntity, view.TripPage(page))
}

// findItem is the index of the member who owns item id, and the item.
func findItem(members []view.MemberItems, id int64) (int, packing.Item) {
	for i, m := range members {
		for _, it := range m.Items {
			if it.ID == id {
				return i, it
			}
		}
	}
	return -1, packing.Item{}
}

func (app *application) itemNotFound(w http.ResponseWriter, r *http.Request) {
	app.render(w, r, http.StatusNotFound, view.NotFound("Item not found"))
}

func (app *application) handleRemoveItem(w http.ResponseWriter, r *http.Request) {
	tripID, err := tripIDFromPath(r)
	if err != nil {
		app.tripNotFound(w, r)
		return
	}
	itemID, err := pathID(r, "itemID")
	if err != nil {
		app.tripNotFound(w, r)
		return
	}
	memberID, err := app.queries.DeleteItem(r.Context(), db.DeleteItemParams{ID: itemID, TripID: tripID})
	if errors.Is(err, sql.ErrNoRows) {
		// Already gone (e.g. a double tap). htmx: 204 leaves the page as is,
		// since the first tap already updated the list.
		if isHTMX(r) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		http.Redirect(w, r, view.TripURL(tripID), http.StatusSeeOther)
		return
	}
	if err != nil {
		app.serverError(w, "delete item", err)
		return
	}
	app.itemsChanged(w, r, tripID, memberID)
}
