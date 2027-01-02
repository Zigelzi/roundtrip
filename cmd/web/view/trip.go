package view

import (
	"fmt"

	"github.com/Zigelzi/roundtrip/internal/packing"
	"github.com/Zigelzi/roundtrip/internal/trips"
)

// TripURL is a trip's page.
func TripURL(id int64) string {
	return fmt.Sprintf("/trips/%d", id)
}

// TripPageData is everything the trip page shows.
type TripPageData struct {
	Trip    trips.Trip
	Members []MemberItems
	// Filter is the family member the page is narrowed to, 0 for everyone.
	Filter int64
	// Suggestions are item names used on any trip, offered while typing.
	Suggestions []string
	Edit        ItemEdit
	// Packed and Total count the whole trip's items, for the packing bar.
	// Prepared items are not packed.
	Packed int
	Total  int
}

// Shown is the members whose items the page is displaying: all of them, or
// just the one the page is narrowed to.
func (p TripPageData) Shown() []MemberItems { return shown(p.Members, p.Filter) }

// ItemEdit is the trip page's edit mode (?edit=ITEM_ID): the one item whose
// name and quantity are being changed. While ItemID is set, every other row's
// Edit and Remove buttons are disabled; zero means no row is being edited.
type ItemEdit struct {
	ItemID int64
	// Name and Quantity are the values in the edit fields: the item's own, or
	// what was submitted if Submitted is set (a refused save), even when that
	// is empty.
	Name      string
	Quantity  string
	Submitted bool
	Errors    []string
}

// MemberItems is one family member's section: their items, and the add form's
// values for the add view.
type MemberItems struct {
	ID    int64
	Name  string
	Items []packing.Item
	Form  ItemForm
}

func (m MemberItems) link() MemberLink { return MemberLink{ID: m.ID, Name: m.Name} }

// memberAnchor is the id of a member's section on the trip, packing and basics
// pages.
func memberAnchor(id int64) string {
	return fmt.Sprintf("member-%d", id)
}

// itemListID is the id of a member's swappable item list.
func itemListID(memberID int64) string {
	return fmt.Sprintf("items-member-%d", memberID)
}

// memberURL points at a member's section on the trip page showing everyone, so
// the browser scrolls back to where the parent was working.
func memberURL(tripID, memberID int64) string {
	return TripURL(tripID) + "#" + memberAnchor(memberID)
}

// AfterRemoveURL is where a plain remove form comes back to. A narrowed page
// opens at its top, since a jump to its only section would hide the tabs.
func AfterRemoveURL(tripID, memberID, filter int64) string {
	if filter != 0 {
		return WithFilter(TripURL(tripID), filter)
	}
	return memberURL(tripID, memberID)
}

// tripAddURL is a person's add view, opened from the trip page. It carries
// whether the page was narrowed, so Done comes back to the same kind of page.
func tripAddURL(tripID, memberID, filter int64) string {
	from := FromTrip
	if filter != 0 {
		from = FromTripPerson
	}
	return AddURL(tripID, memberID) + visitQuery(from)
}

// itemAnchor is the id of an item's row on the trip page.
func itemAnchor(id int64) string {
	return fmt.Sprintf("item-%d", id)
}

// ItemURL points at an item's row on the trip page, so on a long list the
// browser lands where the parent was working. Like the two below it keeps the
// page narrowed to filter.
func ItemURL(tripID, itemID, filter int64) string {
	return WithFilter(TripURL(tripID), filter) + "#" + itemAnchor(itemID)
}

func saveItemURL(tripID, itemID, filter int64) string {
	return WithFilter(fmt.Sprintf("/trips/%d/items/%d", tripID, itemID), filter)
}

func removeItemURL(tripID, itemID, filter int64) string {
	return WithFilter(fmt.Sprintf("/trips/%d/items/%d/delete", tripID, itemID), filter)
}
