package view

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Zigelzi/roundtrip/internal/packing"
	"github.com/Zigelzi/roundtrip/internal/trips"
)

// AddPageData is everything the add view shows.
type AddPageData struct {
	Trip        trips.Trip
	Member      MemberItems
	Suggestions []string
	// From is the page the visit started from, where Done goes back to.
	From AddOrigin
	// Visit is the ids of the items added during this visit for anyone on the
	// trip, oldest first.
	Visit []int64
	// Added is what this visit added for this person, newest first: the items
	// "Added now" lists. They are also in Member.Items (the duplicate check
	// needs them).
	Added []packing.Item
	// Already is the person's other items, the line under "Already on the list".
	Already []packing.Item
	// Previous and Next are the people the arrows step to. They wrap around at
	// the ends, so both are always set.
	Previous MemberLink
	Next     MemberLink
	// Position is this person's place among People, counting from 1.
	Position int
	People   int
}

// AddOrigin is the page a visit to the add view started from, as ?from= in its
// address. It is one of the values below, never an address, so a crafted link
// cannot make Done lead to another site.
type AddOrigin string

const (
	FromTrip AddOrigin = ""
	FromPack AddOrigin = "pack"
	// FromTripPerson and FromPackPerson are those pages narrowed to one person.
	// Who that was is not kept: Done narrows the page to the person the add view
	// then shows.
	FromTripPerson AddOrigin = "trip-person"
	FromPackPerson AddOrigin = "pack-person"
)

// ParseAddOrigin reads ?from=. Anything unknown means the trip page.
func ParseAddOrigin(s string) AddOrigin {
	switch from := AddOrigin(s); from {
	case FromPack, FromTripPerson, FromPackPerson:
		return from
	default:
		return FromTrip
	}
}

// VisitQuery is what the add view remembers about the visit. Every address the
// add view writes ends with it.
func (d AddPageData) VisitQuery() string {
	return visitQuery(d.From, d.Visit...)
}

// DoneURL is the page the visit started from, showing the person shown here:
// narrowed to them if it was narrowed, otherwise at their section.
func (d AddPageData) DoneURL() string {
	switch d.From {
	case FromPack:
		return PackURL(d.Trip.ID) + "#" + memberAnchor(d.Member.ID)
	case FromPackPerson:
		return packMemberURL(d.Trip.ID, d.Member.ID)
	case FromTripPerson:
		return WithFilter(TripURL(d.Trip.ID), d.Member.ID)
	default:
		return memberURL(d.Trip.ID, d.Member.ID)
	}
}

// ItemForm holds a member's add-item form values as typed.
type ItemForm struct {
	Name     string
	Quantity string
	Errors   []string
}

// MemberLink is what a link to a member needs, such as an arrow of the
// add view: the member's id and the label.
type MemberLink struct {
	ID   int64
	Name string
}

// addItemURL is where the add view's form posts.
func addItemURL(tripID, memberID int64) string {
	return fmt.Sprintf("/trips/%d/members/%d/items", tripID, memberID)
}

// AddURL is a person's add view, without what it remembers about the visit
// (visitQuery).
func AddURL(tripID, memberID int64) string {
	return fmt.Sprintf("/trips/%d/members/%d/add", tripID, memberID)
}

// visitQuery is the query of the add view's address, such as
// ?from=pack&added=3,7: the page the visit started from, and the ids of the
// items added during it, oldest first. It is empty for a visit from the trip
// page that has added nothing.
func visitQuery(from AddOrigin, added ...int64) string {
	var parts []string
	if from != FromTrip {
		parts = append(parts, "from="+string(from))
	}
	if len(added) > 0 {
		ids := make([]string, len(added))
		for i, id := range added {
			ids[i] = strconv.FormatInt(id, 10)
		}
		parts = append(parts, "added="+strings.Join(ids, ","))
	}
	if len(parts) == 0 {
		return ""
	}
	return "?" + strings.Join(parts, "&")
}

// addListsID is the id of the container holding both lists of the add view.
const addListsID = "add-lists"

// removeAddedURL is where a row of "Added now" posts to remove its item: under
// the person, so only their items on this trip can go that way (20/R5).
func removeAddedURL(tripID, memberID, itemID int64) string {
	return fmt.Sprintf("/trips/%d/members/%d/items/%d/delete", tripID, memberID, itemID)
}
