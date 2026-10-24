package packing

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Zigelzi/roundtrip/internal/db"
)

// Store is how the rules in this package reach the database. It holds the
// concrete sqlc queries rather than an interface: the tests run against a real
// SQLite file, so there is no second implementation to swap in.
type Store struct {
	queries *db.Queries
}

func NewStore(queries *db.Queries) *Store {
	return &Store{queries: queries}
}

// TripItems lists every item on a trip, in the order they were added.
func (s *Store) TripItems(ctx context.Context, tripID int64) ([]Item, error) {
	rows, err := s.queries.ListTripItems(ctx, tripID)
	if err != nil {
		return nil, err
	}
	items := make([]Item, len(rows))
	for i, r := range rows {
		items[i] = Item{ID: r.ID, MemberID: r.FamilyMemberID, Name: r.Name, Quantity: r.Quantity, Status: Status(r.Status)}
	}
	return items, nil
}

// Move takes an item one step along its lifecycle and returns the id of the
// family member whose list it sits in, so the caller can show that list fresh.
// fallbackOwner is used when the item no longer exists and there is no row to
// ask; the caller passes the member the parent was looking at.
//
// A step that cannot be taken is not an error. The item moves only if it is in
// the state the step starts from, so a parent whose page is out of date cannot
// move it backwards or two steps at once; they simply get the list as it is.
func (s *Store) Move(ctx context.Context, tripID, itemID int64, step Step, fallbackOwner int64) (int64, error) {
	owner, err := s.queries.MoveItemStatus(ctx, db.MoveItemStatusParams{
		ToStatus: string(step.To), ID: itemID, TripID: tripID, FromStatus: string(step.From),
	})
	if err == nil {
		return owner, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	// Nothing moved. Either the item is in another state (the other parent got
	// there first: 08/S8, 08/S9, 08/S10) or it is gone (02/S10). Either way the
	// reply shows the list as it really is, so ask whose list that is.
	owner, err = s.queries.GetItemOwner(ctx, db.GetItemOwnerParams{ID: itemID, TripID: tripID})
	if errors.Is(err, sql.ErrNoRows) {
		// Removed on the trip page by the other parent, or an id from another
		// trip. With no row to ask, the caller's member is the list the parent
		// was looking at.
		return fallbackOwner, nil
	}
	if err != nil {
		return 0, err
	}
	return owner, nil
}
