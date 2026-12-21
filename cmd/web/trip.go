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

// tripPage loads everything the trip page shows: the trip, each family member's
// items, and item names to suggest. edit is the row to
// show in edit mode. It is cleared if the item is not on this trip, and filled
// from the stored item unless it holds a refused submission.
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

	// The packing bar counts the whole trip, the same as the packing page.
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

// loadTrip reads a trip as pages show it, or returns errTripNotFound when there
// is no such trip.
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

// Items on the trip page: removing and editing them. Adding has its own view,
// one person at a time.

// errMemberNotFound marks a family member id that doesn't exist (or isn't a number).
var errMemberNotFound = errors.New("family member not found")

// addPage loads the add view for one person: the trip page's data narrowed to
// them. Every family member has a section on every trip page, so the member is
// looked up there. The page also holds their items for the duplicate check.
func (app *application) addPage(ctx context.Context, tripID, memberID int64) (view.AddPageData, error) {
	page, err := app.tripPage(ctx, tripID, view.ItemEdit{})
	if err != nil {
		return view.AddPageData{}, err
	}
	i := slices.IndexFunc(page.Members, func(m view.MemberItems) bool { return m.ID == memberID })
	if i < 0 {
		return view.AddPageData{}, errMemberNotFound
	}
	return view.AddPageData{Trip: page.Trip, Member: page.Members[i], Suggestions: page.Suggestions}, nil
}

// addPageFailed answers a failed addPage load: 404 for a missing trip or
// member, 500 otherwise.
func (app *application) addPageFailed(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, errTripNotFound):
		app.tripNotFound(w, r)
	case errors.Is(err, errMemberNotFound):
		app.render(w, r, http.StatusNotFound, view.NotFound("Family member not found"))
	default:
		app.serverError(w, "load add view", err)
	}
}

// addIDs reads the trip and member ids of the add routes. A bad id is a 404
// for the thing it names, so the reply is written here.
func (app *application) addIDs(w http.ResponseWriter, r *http.Request) (tripID, memberID int64, ok bool) {
	tripID, err := tripIDFromPath(r)
	if err != nil {
		app.tripNotFound(w, r)
		return 0, 0, false
	}
	memberID, err = pathID(r, "memberID")
	if err != nil {
		app.addPageFailed(w, r, errMemberNotFound)
		return 0, 0, false
	}
	return tripID, memberID, true
}

func (app *application) handleAddView(w http.ResponseWriter, r *http.Request) {
	tripID, memberID, ok := app.addIDs(w, r)
	if !ok {
		return
	}
	data, err := app.addPage(r.Context(), tripID, memberID)
	if err != nil {
		app.addPageFailed(w, r, err)
		return
	}
	app.render(w, r, http.StatusOK, view.AddPage(data))
}

// handleAddItem adds an item from the add view. Success: htmx gets the fresh
// list and an emptied message area, a plain form post is redirected back to
// the add view. A refusal answers 422 with the message under the name field:
// htmx gets the list and message area only (the form is left alone, so the
// field keeps focus), a plain post gets the whole add view with what was typed.
func (app *application) handleAddItem(w http.ResponseWriter, r *http.Request) {
	tripID, memberID, ok := app.addIDs(w, r)
	if !ok {
		return
	}
	data, err := app.addPage(r.Context(), tripID, memberID)
	if err != nil {
		app.addPageFailed(w, r, err)
		return
	}

	form := view.ItemForm{
		Name:     strings.TrimSpace(r.PostFormValue("name")),
		Quantity: strings.TrimSpace(r.PostFormValue("quantity")),
	}
	quantity, errs := packing.ValidateItem(
		packing.ItemInput{Name: form.Name, Quantity: form.Quantity},
		data.Member.Name, data.Member.Items, 0)
	if len(errs) > 0 {
		form.Errors = errs
		data.Member.Form = form
		if isHTMX(r) {
			app.render(w, r, http.StatusUnprocessableEntity, view.AddReply(data.Member))
			return
		}
		app.render(w, r, http.StatusUnprocessableEntity, view.AddPage(data))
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
	if !isHTMX(r) {
		http.Redirect(w, r, view.AddURL(tripID, memberID), http.StatusSeeOther)
		return
	}
	// Reload so the list holds the new item and anything the other parent added.
	data, err = app.addPage(r.Context(), tripID, memberID)
	if err != nil {
		app.addPageFailed(w, r, err)
		return
	}
	app.render(w, r, http.StatusOK, view.AddReply(data.Member))
}

// itemsChanged answers a successful remove: htmx gets the member's fresh item
// list to swap in, and the packing bar with its new count; a plain form post
// is redirected back to the member's section.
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

// handleSaveItem saves an item's new name and quantity; its status is
// untouched, so a packed item stays packed. A save with no name field keeps the
// old name, so a page opened before names were editable cannot blank it.
// Invalid input re-renders the trip page with the row still open and what was
// typed in its fields.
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

// findItem returns the index of the member who owns item id, and the item.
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
