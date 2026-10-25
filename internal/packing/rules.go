package packing

import (
	"fmt"
	"strconv"
	"strings"
)

// ItemKey is how item names compare: case-insensitive, Ä/ä included (Go's
// ToLower is Unicode-aware). Stored as item.name_key.
func ItemKey(name string) string {
	return strings.ToLower(name)
}

// ItemInput is what a parent typed for an item, before it is checked. Both
// fields are trimmed text, as sent by the form.
type ItemInput struct {
	Name     string
	Quantity string
}

// ValidateItem checks a member's add-item or edit-item input against the
// items they already have. It returns the quantity to store, or one
// user-facing message per problem. ignoreID is the item being edited, which is
// not a duplicate of itself (15/S3); adding passes 0.
func ValidateItem(in ItemInput, memberName string, existing []Item, ignoreID int64) (int64, []string) {
	var errs []string
	if in.Name == "" {
		errs = append(errs, "Enter an item name.")
	} else {
		for _, it := range existing {
			if it.ID != ignoreID && ItemKey(it.Name) == ItemKey(in.Name) {
				errs = append(errs, AlreadyHas(memberName, it.Name))
				break
			}
		}
	}
	quantity, ok := parseQuantity(in.Quantity)
	if !ok {
		errs = append(errs, badQuantity)
	}
	return quantity, errs
}

// AlreadyHas is the message for a name the member already has, as an item on
// the trip or as a basic: one rule, compared by ItemKey, checked against a
// different list. It is exported because a save can also meet the duplicate
// in the database, when the other parent added the same name a moment ago.
func AlreadyHas(member, name string) string {
	return fmt.Sprintf("%s already has %s.", member, name)
}

// badQuantity is the one message for any quantity that isn't a whole number
// of at least 1, shared by adding an item and changing its quantity.
const badQuantity = "Quantity must be a whole number, at least 1."

// parseQuantity reads a typed quantity; ok is false unless it is a whole
// number of at least 1.
func parseQuantity(s string) (quantity int64, ok bool) {
	quantity, err := strconv.ParseInt(s, 10, 64)
	return quantity, err == nil && quantity >= 1
}
