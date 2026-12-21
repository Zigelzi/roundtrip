package trips

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Zigelzi/roundtrip/internal/db"
	"github.com/Zigelzi/roundtrip/internal/packing"
)

// Store is how the rules in this package reach the database. It holds the
// concrete sqlc queries rather than an interface, as packing.Store does, and
// also the database itself, because creating a trip is all or nothing and a
// transaction starts there.
type Store struct {
	database *sql.DB
	queries  *db.Queries
}

func NewStore(database *sql.DB, queries *db.Queries) *Store {
	return &Store{database: database, queries: queries}
}

// Create saves the trip and the basics of the people going (see BasicsOwners)
// as its items in one transaction: either the trip arrives with all of them,
// or nothing is saved. Items are added in ListBasicItems order (owner, then
// catalogue position), which is the order the trip page lists them. params
// are the values Validate returned.
func (s *Store) Create(ctx context.Context, params db.CreateTripParams, going map[int64]bool) (int64, error) {
	tx, err := s.database.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() // a no-op once committed
	qtx := s.queries.WithTx(tx)

	id, err := qtx.CreateTrip(ctx, params)
	if err != nil {
		return 0, fmt.Errorf("save trip: %w", err)
	}
	members, err := qtx.ListFamilyMembers(ctx)
	if err != nil {
		return 0, fmt.Errorf("list family members: %w", err)
	}
	owners := BasicsOwners(members, going)
	basics, err := qtx.ListBasicItems(ctx)
	if err != nil {
		return 0, fmt.Errorf("list basics: %w", err)
	}
	for _, b := range basics {
		if !owners[b.FamilyMemberID] {
			continue
		}
		_, err := qtx.CreateItem(ctx, db.CreateItemParams{
			TripID:         id,
			FamilyMemberID: b.FamilyMemberID,
			Name:           b.Name,
			NameKey:        packing.ItemKey(b.Name),
			Quantity:       packing.BasicQuantity(b.PerDay, b.Fixed, params.DurationDays),
		})
		if err != nil {
			return 0, fmt.Errorf("add basic %q for member %d: %w", b.Name, b.FamilyMemberID, err)
		}
	}
	return id, tx.Commit()
}
