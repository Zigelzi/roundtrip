package packing

import "strconv"

// Basic is one of the items every new trip starts with. Its quantity on a trip
// is BasicQuantity: PerDay x trip days + Fixed. A basic with nothing a day is a
// fixed-quantity basic.
type Basic struct {
	ID     int64
	Name   string
	PerDay int64
	Fixed  int64
}

// BasicQuantity returns how many of a basic go on a trip of the given number of
// days.
func BasicQuantity(perDay, fixed, days int64) int64 {
	return perDay*days + fixed
}

// MaxBasicQuantity is the most either quantity field takes. No family packs
// more than 20 of one thing a day or as a fixed number, and a cap keeps a typo
// from breaking trip creation (per day x days + fixed must not overflow).
// Loosen it if a real case turns up. Only the server checks it: the fields have
// no browser min or max, so the page shows the message.
const MaxBasicQuantity = 20

const (
	badBasicNumber = "Up to 20 per field."
	emptyBasic     = "Enter how many a day, how many extra, or both."
	noBasicName    = "Enter a name for the basic."
)

// BasicInput is what a parent typed for a basic, before it is checked. All
// fields are trimmed text, as sent by the form; an empty quantity counts as 0.
type BasicInput struct {
	Name   string
	PerDay string
	Fixed  string
}

// ValidateBasic checks a member's add-basic or edit-basic input against the
// basics they already have, the same way ValidateItem checks items. It returns
// the quantities to store, or one user-facing message per problem. ignoreID
// is the basic being edited, which is not a duplicate of itself; adding
// passes 0.
func ValidateBasic(in BasicInput, memberName string, existing []Basic, ignoreID int64) (perDay, fixed int64, errs []string) {
	if in.Name == "" {
		errs = append(errs, noBasicName)
	} else {
		for _, b := range existing {
			if b.ID != ignoreID && ItemKey(b.Name) == ItemKey(in.Name) {
				errs = append(errs, AlreadyHas(memberName, b.Name))
				break
			}
		}
	}
	perDay, okDay := parseBasicNumber(in.PerDay)
	fixed, okFixed := parseBasicNumber(in.Fixed)
	switch {
	case !okDay || !okFixed:
		errs = append(errs, badBasicNumber)
	case perDay+fixed < 1:
		errs = append(errs, emptyBasic)
	}
	return perDay, fixed, errs
}

// parseBasicNumber reads a typed quantity: empty is 0, otherwise a whole
// number from 0 to MaxBasicQuantity.
func parseBasicNumber(s string) (n int64, ok bool) {
	if s == "" {
		return 0, true
	}
	n, err := strconv.ParseInt(s, 10, 64)
	return n, err == nil && n >= 0 && n <= MaxBasicQuantity
}
