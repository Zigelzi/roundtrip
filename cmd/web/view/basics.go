package view

import (
	"fmt"
	"strconv"

	"github.com/Zigelzi/roundtrip/internal/packing"
)

// BasicsURL is the page listing every family member's basics.
const BasicsURL = "/basics"

// BasicsPageData is everything the basics page shows. Filter is the member the
// page is narrowed to, or 0 for everyone.
type BasicsPageData struct {
	Members []MemberBasics
	Filter  int64
	Edit    BasicEdit
}

// Shown is the sections on screen: everyone's, or only the one the page is
// narrowed to.
func (p BasicsPageData) Shown() []MemberBasics {
	if p.Filter == 0 {
		return p.Members
	}
	for _, m := range p.Members {
		if m.ID == p.Filter {
			return []MemberBasics{m}
		}
	}
	return nil
}

// basicsTabs is the basics page's tabs: everyone, then each member in the order
// of their sections.
func basicsTabs(p BasicsPageData) []personTab {
	tabs := []personTab{{URL: BasicsURL, Name: "Everyone", Current: p.Filter == 0}}
	for _, m := range p.Members {
		tabs = append(tabs, personTab{
			URL: WithFilter(BasicsURL, m.ID), Name: m.Name, Current: p.Filter == m.ID,
		})
	}
	return tabs
}

// MemberBasics is one family member's section on the basics page.
type MemberBasics struct {
	ID     int64
	Name   string
	Basics []packing.Basic
	// Form is the add form's state: empty normally, or what was typed and
	// the messages when an add was refused (only Name, PerDay, Fixed and
	// Errors are used).
	Form BasicEdit
}

// FormatBasicQuantity shows a basic's quantity: a fixed basic as its number
// ("2"), a daily one as "1 / day", plus "+ 1 extra" when it also has a fixed
// part.
func FormatBasicQuantity(perDay, fixed int64) string {
	switch {
	case perDay == 0:
		return fmt.Sprint(fixed)
	case fixed == 0:
		return fmt.Sprintf("%d / day", perDay)
	default:
		return fmt.Sprintf("%d / day + %d extra", perDay, fixed)
	}
}

// BasicEdit is the basics page's edit mode (?edit=BASIC_ID): the one basic
// being changed. While ID is set, every other row's Change button is disabled;
// zero means no row is being edited.
type BasicEdit struct {
	ID int64
	// Name, PerDay and Fixed are the values in the fields: the basic's own, or
	// what was submitted if it was refused. A zero shows as an empty field, so
	// an empty "/ day" field marks a fixed basic.
	Name   string
	PerDay string
	Fixed  string
	// Submitted means the fields hold what the parent typed, even if every
	// one is empty, so they must not be refilled from the stored basic.
	Submitted bool
	Errors    []string
}

// FieldValue is a quantity as shown in an edit field: zero is empty.
func FieldValue(n int64) string {
	if n == 0 {
		return ""
	}
	return strconv.FormatInt(n, 10)
}

// basicAnchor is the id of a basic's row on the basics page.
func basicAnchor(id int64) string {
	return fmt.Sprintf("basic-%d", id)
}

// BasicURL points at a basic's row, so the browser lands where the parent
// was working.
func BasicURL(id, filter int64) string {
	return WithFilter(BasicsURL, filter) + "#" + basicAnchor(id)
}

func basicSaveURL(id, filter int64) string {
	return WithFilter(fmt.Sprintf("%s/%d", BasicsURL, id), filter)
}

// MemberBasicsURL is where adding or removing a basic comes back to: the
// member's section, where the parent was working. A narrowed page opens at its
// top, since a jump to its only section would hide the tabs.
func MemberBasicsURL(memberID, filter int64) string {
	if filter != 0 {
		return WithFilter(BasicsURL, filter)
	}
	return BasicsURL + "#" + memberAnchor(memberID)
}

func addBasicURL(memberID, filter int64) string {
	return WithFilter(fmt.Sprintf("/members/%d/basics", memberID), filter)
}

func removeBasicURL(id, filter int64) string {
	return WithFilter(fmt.Sprintf("%s/%d/delete", BasicsURL, id), filter)
}
