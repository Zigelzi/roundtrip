package view

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Zigelzi/roundtrip/internal/packing"
	"github.com/Zigelzi/roundtrip/internal/trips"
)

// defaultNights is where the slider starts: 2 nights, a 3-day trip.
const defaultNights = 2

// returnHint holds the return date's place on the new trip form until a
// departure is chosen, so the line does not jump in later.
const returnHint = "Pick a departure date to see the return date."

// TripForm holds the create-trip form's values as typed, so they can be
// shown again next to validation errors.
type TripForm struct {
	Destination   string
	DepartureDate string
	Nights        string
	People        []TripPerson
	Errors        []string
}

// SliderNights is where the slider sits: the nights sent, kept within 1 to
// trips.MaxNights, or defaultNights when there are none (a new form) or they
// are not a number. Only a stale or forged form sends a value outside the
// slider; drawn as sent, the browser would move the slider into range and
// leave the label and return date disagreeing with it.
func (f TripForm) SliderNights() int {
	n, err := strconv.Atoi(f.Nights)
	if err != nil {
		return defaultNights
	}
	return min(max(n, 1), trips.MaxNights)
}

// NightsLabel is the slider's value in words, "7 nights", shown beside it and
// read out by screen readers.
func (f TripForm) NightsLabel() string {
	if n := f.SliderNights(); n != 1 {
		return fmt.Sprintf("%d nights", n)
	}
	return "1 night"
}

// ReturnDate is the day the trip comes back for the slider's nights, with its
// weekday so it can be checked against the booking: "Sun 27.12.2026". It is ""
// until a departure is known. A trip of n nights is n + 1 days, so this is the
// last day of FormatDateRange.
func (f TripForm) ReturnDate() string {
	departure, err := time.Parse(trips.DateLayout, f.DepartureDate)
	if err != nil {
		return ""
	}
	end := departure.AddDate(0, 0, f.SliderNights())
	return end.Format("Mon ") + FormatDate(end)
}

// TripPerson is one tick box on the create-trip form: a person, and whether
// they are going.
type TripPerson struct {
	ID     int64
	Name   string
	Ticked bool
}

// FormatDate shows a date the Finnish way: 20.9.2026.
func FormatDate(t time.Time) string {
	return t.Format("2.1.2006")
}

// FormatDateRange shows a trip from departure to return day, dropping the
// month and year from the start date when they repeat: 20.–22.9.2026,
// 30.11.–3.12.2026, 30.12.2026–3.1.2027. A one-day trip is just its date.
func FormatDateRange(departure time.Time, days int64) string {
	end := departure.AddDate(0, 0, int(days)-1)
	switch {
	case days <= 1:
		return FormatDate(departure)
	case departure.Year() != end.Year():
		return FormatDate(departure) + "–" + FormatDate(end)
	case departure.Month() != end.Month():
		return departure.Format("2.1.") + "–" + FormatDate(end)
	default:
		return departure.Format("2.") + "–" + FormatDate(end)
	}
}

// FormatQuantity shows how many to pack: "1 pc", "4 pcs". Written out
// rather than "× 4" so it can't be mistaken for the ✕ remove button.
func FormatQuantity(n int64) string {
	if n == 1 {
		return "1 pc"
	}
	return fmt.Sprintf("%d pcs", n)
}

// FormatItemLine shows a person's items as one line for the add view:
// "Hat, Shoes ×2", or "Nothing yet." when there are none (19/R15).
func FormatItemLine(items []packing.Item) string {
	if len(items) == 0 {
		return "Nothing yet."
	}
	names := make([]string, len(items))
	for i, it := range items {
		names[i] = it.Name
		if it.Quantity > 1 {
			names[i] += fmt.Sprintf(" ×%d", it.Quantity)
		}
	}
	return strings.Join(names, ", ")
}

// FormatDays shows a duration: "1 day", "3 days".
func FormatDays(n int64) string {
	if n == 1 {
		return "1 day"
	}
	return fmt.Sprintf("%d days", n)
}

// FormatItemCount shows how many items a person has: "1 item", "18 items".
func FormatItemCount(n int) string {
	if n == 1 {
		return "1 item"
	}
	return fmt.Sprintf("%d items", n)
}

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
func (p TripPageData) Shown() []MemberItems {
	if p.Filter == 0 {
		return p.Members
	}
	for _, m := range p.Members {
		if m.ID == p.Filter {
			return []MemberItems{m}
		}
	}
	return nil
}

// tripTabs is the trip page's tabs: everyone, then each member in the order of
// their sections.
func tripTabs(p TripPageData) []personTab {
	tabs := []personTab{{URL: TripURL(p.Trip.ID), Name: "Everyone", Current: p.Filter == 0}}
	for _, m := range p.Members {
		tabs = append(tabs, personTab{
			URL: WithFilter(TripURL(p.Trip.ID), m.ID), Name: m.Name, Current: p.Filter == m.ID,
		})
	}
	return tabs
}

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

// MemberItems is one family member's section: their items, and the add form's
// values for the add view.
type MemberItems struct {
	ID    int64
	Name  string
	Items []packing.Item
	Form  ItemForm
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
