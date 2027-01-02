package view

import (
	"fmt"
	"strings"
	"time"

	"github.com/Zigelzi/roundtrip/internal/packing"
)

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
