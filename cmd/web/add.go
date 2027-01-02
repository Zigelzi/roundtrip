package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/Zigelzi/roundtrip/cmd/web/view"
	"github.com/Zigelzi/roundtrip/internal/db"
	"github.com/Zigelzi/roundtrip/internal/packing"
)

// errMemberNotFound marks a family member id that doesn't exist (or isn't a number).
var errMemberNotFound = errors.New("family member not found")

// addPage loads the add view for one person: the trip page's data narrowed to
// them. Every family member has a section on every trip page, so the member is
// looked up there. The page also holds their items for the duplicate check.
//
// from and added are what the add view's address carries for the whole visit:
// the page it started from, and the ids of the items added. Ids that are on no
// item of this trip, and repeats, drop out here; the returned Visit holds what
// is left, and Added the part of it that is this person's.
func (app *application) addPage(ctx context.Context, tripID, memberID int64, from view.AddOrigin, added []int64) (view.AddPageData, error) {
	page, err := app.tripPage(ctx, tripID, 0, view.ItemEdit{})
	if err != nil {
		return view.AddPageData{}, err
	}
	i := slices.IndexFunc(page.Members, func(m view.MemberItems) bool { return m.ID == memberID })
	if i < 0 {
		return view.AddPageData{}, errMemberNotFound
	}
	member := page.Members[i]
	var tripItems []packing.Item
	for _, m := range page.Members {
		tripItems = append(tripItems, m.Items...)
	}
	visit := packing.KnownIDs(tripItems, added)
	now, already := packing.SplitAdded(member.Items, visit)
	people := len(page.Members)
	link := func(i int) view.MemberLink {
		m := page.Members[(i+people)%people]
		return view.MemberLink{ID: m.ID, Name: m.Name}
	}
	return view.AddPageData{
		Trip: page.Trip, Member: member, Suggestions: page.Suggestions,
		From: from, Visit: visit, Added: now, Already: already,
		Previous: link(i - 1), Next: link(i + 1), Position: i + 1, People: people,
	}, nil
}

// addVisit is what the request's address remembers about the visit to the add
// view: the page it started from, and the ids of the items added. An htmx post
// goes to a fixed address, which goes stale after the first add, so it reads
// the page's current address (the HX-Current-URL header) instead (20/R7); a
// plain post reads its own query.
func addVisit(r *http.Request) (from view.AddOrigin, added []int64) {
	query := r.URL.Query()
	if isHTMX(r) {
		query = nil
		if cur, err := url.Parse(r.Header.Get("HX-Current-URL")); err == nil {
			query = cur.Query()
		}
	}
	return view.ParseAddOrigin(query.Get("from")), parseItemIDs(query.Get("added"))
}

// maxAddedIDs caps how many ids parseItemIDs reads. A visit adds a few dozen
// items at most; the cap keeps a crafted address from costing the server
// work in proportion to its length.
const maxAddedIDs = 200

// parseItemIDs reads a comma-separated list of item ids ("3,7"), the form the
// add view carries in its address. Anything that is not a positive number is
// skipped, and so is a repeat; the order is kept. Only the last maxAddedIDs
// parts are read: the address lists ids oldest first, and the newest are the
// ones a parent may still want to remove.
func parseItemIDs(raw string) []int64 {
	var ids []int64
	seen := make(map[int64]bool)
	parts := strings.Split(raw, ",")
	if len(parts) > maxAddedIDs {
		parts = parts[len(parts)-maxAddedIDs:]
	}
	for _, part := range parts {
		id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
		if err != nil || id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	return ids
}

// saveNewItem saves an item and returns its id. A unique violation is a
// double-tapped Add: the first request already saved it, so the saved item's
// id is returned and both requests list it (20/R10).
func (app *application) saveNewItem(ctx context.Context, p db.CreateItemParams) (int64, error) {
	id, err := app.queries.CreateItem(ctx, p)
	if err != nil && db.IsUniqueViolation(err) {
		return app.queries.GetItemIDByKey(ctx, db.GetItemIDByKeyParams{
			TripID: p.TripID, FamilyMemberID: p.FamilyMemberID, NameKey: p.NameKey,
		})
	}
	return id, err
}

// addPageFailed answers a failed addPage load: 404 for a missing trip or
// member, 500 otherwise.
func (app *application) addPageFailed(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, errTripNotFound):
		app.tripNotFound(w, r)
	case errors.Is(err, errMemberNotFound):
		app.memberNotFound(w, r)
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
	from, added := addVisit(r)
	data, err := app.addPage(r.Context(), tripID, memberID, from, added)
	if err != nil {
		app.addPageFailed(w, r, err)
		return
	}
	// One address answers with two things, so a cache must not hand the part of
	// the page to a reload.
	w.Header().Set("Vary", "HX-Request")
	if !isHTMX(r) {
		app.render(w, r, http.StatusOK, view.AddPage(data))
		return
	}
	// An arrow's step. Replace, never push: the phone's back takes one step out
	// however many people were stepped through.
	w.Header().Set("HX-Replace-Url", view.AddURL(tripID, memberID)+data.VisitQuery())
	app.render(w, r, http.StatusOK, view.AddStep(data))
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
	from, added := addVisit(r)
	data, err := app.addPage(r.Context(), tripID, memberID, from, added)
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
			app.render(w, r, http.StatusUnprocessableEntity, view.AddReply(data))
			return
		}
		app.render(w, r, http.StatusUnprocessableEntity, view.AddPage(data))
		return
	}
	id, err := app.saveNewItem(r.Context(), db.CreateItemParams{
		TripID:         tripID,
		FamilyMemberID: memberID,
		Name:           form.Name,
		NameKey:        packing.ItemKey(form.Name),
		Quantity:       quantity,
	})
	if err != nil {
		app.serverError(w, "create item", err)
		return
	}
	// The visit's ids kept so far plus the new one, oldest first.
	added = append(data.Visit, id)
	// Reload so the lists hold the new item and anything the other parent added.
	data, err = app.addPage(r.Context(), tripID, memberID, from, added)
	if err != nil {
		app.addPageFailed(w, r, err)
		return
	}
	next := view.AddURL(tripID, memberID) + data.VisitQuery()
	if !isHTMX(r) {
		http.Redirect(w, r, next, http.StatusSeeOther)
		return
	}
	// Replace, never push: the phone's back still takes one step out (S7).
	w.Header().Set("HX-Replace-Url", next)
	app.render(w, r, http.StatusOK, view.AddReply(data))
}

// handleRemoveAdded removes an item from the add view's "Added now" (Q4).
// Only this person's items on this trip go this way: anything else is left
// alone, and the add view is answered as it stands. The removed id leaves the
// address, so the address lists only what is still there.
// htmx gets both lists and the address to replace; a plain post is
// redirected to the add view.
func (app *application) handleRemoveAdded(w http.ResponseWriter, r *http.Request) {
	tripID, memberID, ok := app.addIDs(w, r)
	if !ok {
		return
	}
	itemID, err := pathID(r, "itemID")
	if err != nil {
		app.itemNotFound(w, r)
		return
	}
	from, added := addVisit(r)
	data, err := app.addPage(r.Context(), tripID, memberID, from, added)
	if err != nil {
		app.addPageFailed(w, r, err)
		return
	}
	kept := data.Visit
	if slices.ContainsFunc(data.Member.Items, func(it packing.Item) bool { return it.ID == itemID }) {
		// Gone already (a double tap) is fine: the reply shows the list as it is.
		if _, err := app.queries.DeleteItem(r.Context(), db.DeleteItemParams{ID: itemID, TripID: tripID}); err != nil && !errors.Is(err, sql.ErrNoRows) {
			app.serverError(w, "delete item", err)
			return
		}
		kept = slices.DeleteFunc(kept, func(id int64) bool { return id == itemID })
	}
	data, err = app.addPage(r.Context(), tripID, memberID, from, kept)
	if err != nil {
		app.addPageFailed(w, r, err)
		return
	}
	next := view.AddURL(tripID, memberID) + data.VisitQuery()
	if !isHTMX(r) {
		http.Redirect(w, r, next, http.StatusSeeOther)
		return
	}
	w.Header().Set("HX-Replace-Url", next)
	app.render(w, r, http.StatusOK, view.AddReply(data))
}
