package main

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"

	"github.com/Zigelzi/roundtrip/cmd/web/view"
	"github.com/Zigelzi/roundtrip/internal/db"
	"github.com/Zigelzi/roundtrip/internal/family"
	"github.com/Zigelzi/roundtrip/internal/packing"
)

func (app *application) handlePackPage(w http.ResponseWriter, r *http.Request) {
	tripID, err := tripIDFromPath(r)
	if err != nil {
		app.tripNotFound(w, r)
		return
	}
	page, err := app.packPage(r.Context(), tripID, memberFilter(r))
	if errors.Is(err, errTripNotFound) {
		app.tripNotFound(w, r)
		return
	}
	if err != nil {
		app.serverError(w, "load packing page", err)
		return
	}
	app.render(w, r, http.StatusOK, view.PackPage(page))
}

// Each handler below names one lifecycle step. The item moves only if it is in
// the state the step starts from.

func (app *application) handlePrepareItem(w http.ResponseWriter, r *http.Request) {
	app.moveItem(w, r, packing.Prepare)
}

func (app *application) handlePackItem(w http.ResponseWriter, r *http.Request) {
	app.moveItem(w, r, packing.Pack)
}

func (app *application) handleUnpackItem(w http.ResponseWriter, r *http.Request) {
	app.moveItem(w, r, packing.Unpack)
}

func (app *application) handleUnprepareItem(w http.ResponseWriter, r *http.Request) {
	app.moveItem(w, r, packing.Unprepare)
}

// moveItem takes an item one step along its lifecycle. The list to re-render
// is the item's own member; the path's member is the fallback for when the
// item has since been removed and there is no row left to ask.
func (app *application) moveItem(w http.ResponseWriter, r *http.Request, step packing.Step) {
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
	itemID, err := pathID(r, "itemID")
	if err != nil {
		app.tripNotFound(w, r)
		return
	}

	owner, err := app.packingStore.Move(r.Context(), tripID, itemID, step, memberID)
	if err != nil {
		app.serverError(w, "move item status", err)
		return
	}
	// Re-render the item's real owner, not whoever the path claims: the
	// changed list is the one that has to come back fresh.
	app.packingChanged(w, r, tripID, owner, memberFilter(r))
}

// packingChanged answers a tap: htmx gets the changed fragments, a plain
// form post is redirected back to the packing page.
func (app *application) packingChanged(w http.ResponseWriter, r *http.Request, tripID, memberID, filter int64) {
	if !isHTMX(r) {
		http.Redirect(w, r, view.WithFilter(view.PackURL(tripID), filter), http.StatusSeeOther)
		return
	}
	page, err := app.packPage(r.Context(), tripID, filter)
	if err != nil {
		app.serverError(w, "load packing page", err)
		return
	}
	i := slices.IndexFunc(page.Members, func(m view.PackMember) bool { return m.ID == memberID })
	if i < 0 {
		// Only reachable by hand-editing the member out of the URL. Nothing was
		// written, so the reply is a 404, not a server error.
		app.render(w, r, http.StatusNotFound, view.NotFound("Family member not found"))
		return
	}
	owner := page.Members[i]
	app.render(w, r, http.StatusOK, view.PackChanged(page, owner, wholePartSwap(r, len(owner.Packed))))
}

// wholePartSwap reports whether a tap's reply must replace the member's whole
// packed part instead of just its count and list. Swapping only the inner
// pieces keeps an open <details> open, but they exist on the page only when the
// tap form says the part is shown (packed_shown=1) and the member still has
// something packed. A form without the field gets the whole part: that may
// close an open part, but never leaves the page wrong.
func wholePartSwap(r *http.Request, packedCount int) bool {
	return r.PostFormValue("packed_shown") != "1" || packedCount == 0
}

// packPage loads the trip and splits each member's items into what is still
// to pack (planned and prepared, in the order they were added) and what is
// already in the bag (their packed part).
func (app *application) packPage(ctx context.Context, tripID, filter int64) (view.PackPageData, error) {
	trip, err := app.loadTrip(ctx, tripID)
	if err != nil {
		return view.PackPageData{}, err
	}
	members, err := app.queries.ListFamilyMembers(ctx)
	if err != nil {
		return view.PackPageData{}, err
	}
	items, err := app.packingStore.TripItems(ctx, tripID)
	if err != nil {
		return view.PackPageData{}, err
	}

	// The whole trip's counts, the same as the trip page's packing bar.
	whole := packing.ProgressOf(items)
	page := view.PackPageData{
		Trip: trip, Filter: knownMember(members, filter),
		TripTotal: whole.Total, TripPacked: whole.Packed, TripPrepared: whole.Prepared,
	}
	byMember := packing.ByMember(items)
	for _, m := range members {
		if m.Role == family.Bucket {
			page.FamilyBucketID = m.ID
		}
		toPack, packed := packing.SplitPacked(byMember[m.ID])
		page.Members = append(page.Members, view.PackMember{ID: m.ID, Name: m.Name, ToPack: toPack, Packed: packed})
	}
	// Packed and Total count only the members on screen (see
	// view.PackPageData).
	for _, m := range page.Shown() {
		page.Packed += len(m.Packed)
		page.Total += len(m.Packed) + len(m.ToPack)
	}
	return page, nil
}

// memberFilter reads the family member the page is narrowed to. Anything
// unparseable means the whole family, so a mangled link still shows a page.
func memberFilter(r *http.Request) int64 {
	id, err := strconv.ParseInt(r.URL.Query().Get("member"), 10, 64)
	if err != nil || id < 1 {
		return 0
	}
	return id
}

// knownMember is filter if it is one of the members, and 0 (everyone) if not. A
// filter naming nobody (a stale or hand-edited link) would otherwise show a
// page with no sections at all, which reads as an empty trip.
func knownMember(members []db.FamilyMember, filter int64) int64 {
	if slices.ContainsFunc(members, func(m db.FamilyMember) bool { return m.ID == filter }) {
		return filter
	}
	return 0
}
