package packing_test

import (
	"slices"
	"testing"

	"github.com/Zigelzi/roundtrip/internal/packing"
)

// Also covered through HTTP in cmd/web (basics_test.go). Messages are
// written out in full, as in rules_test.go.
func TestValidateBasic(t *testing.T) {
	existing := []packing.Basic{
		{ID: 1, Name: "Sunscreen"},
		{ID: 2, Name: "Äpple"},
	}
	const (
		needName = "Enter a name for the basic."
		tooMany  = "Up to 20 per field."
		empty    = "Enter how many a day, how many extra, or both."
	)
	tests := []struct {
		name               string
		in                 packing.BasicInput
		ignoreID           int64
		wantDay, wantFixed int64
		wantErrs           []string
	}{
		{"per day only", packing.BasicInput{Name: "Socks", PerDay: "1"}, 0, 1, 0, nil},
		{"fixed only", packing.BasicInput{Name: "Shoes", Fixed: "2"}, 0, 0, 2, nil},
		{"both", packing.BasicInput{Name: "Diapers", PerDay: "6", Fixed: "4"}, 0, 6, 4, nil},
		{"the most a field takes", packing.BasicInput{Name: "Wipes", PerDay: "20", Fixed: "20"}, 0, 20, 20, nil},
		{"one over", packing.BasicInput{Name: "Wipes", PerDay: "21"}, 0, 21, 0, []string{tooMany}},
		{"negative", packing.BasicInput{Name: "Wipes", Fixed: "-1"}, 0, 0, -1, []string{tooMany}},
		{"not a number", packing.BasicInput{Name: "Wipes", PerDay: "two"}, 0, 0, 0, []string{tooMany}},
		{"both empty", packing.BasicInput{Name: "Wipes"}, 0, 0, 0, []string{empty}},
		{"both zero", packing.BasicInput{Name: "Wipes", PerDay: "0", Fixed: "0"}, 0, 0, 0, []string{empty}},
		{"no name", packing.BasicInput{Fixed: "1"}, 0, 0, 1, []string{needName}},
		{"duplicate ignoring case names the existing spelling", packing.BasicInput{Name: "sunscreen", Fixed: "1"}, 0, 0, 1,
			[]string{"Parent 1 already has Sunscreen."}},
		{"duplicate ignoring case, umlaut included", packing.BasicInput{Name: "äPPLE", Fixed: "1"}, 0, 0, 1,
			[]string{"Parent 1 already has Äpple."}},
		{"renaming a basic to its own name in other case", packing.BasicInput{Name: "SUNSCREEN", Fixed: "1"}, 1, 0, 1, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			perDay, fixed, errs := packing.ValidateBasic(tt.in, "Parent 1", existing, tt.ignoreID)
			if !slices.Equal(errs, tt.wantErrs) {
				t.Errorf("errs = %q, want %q", errs, tt.wantErrs)
			}
			if perDay != tt.wantDay || fixed != tt.wantFixed {
				t.Errorf("quantities = %d, %d, want %d, %d", perDay, fixed, tt.wantDay, tt.wantFixed)
			}
		})
	}
}

func TestBasicQuantity(t *testing.T) {
	tests := []struct{ perDay, fixed, days, want int64 }{
		{1, 0, 4, 4},  // socks on a 3-night trip
		{0, 2, 4, 2},  // shoes: fixed, whatever the length
		{6, 4, 3, 22}, // diapers: per day plus extra
	}
	for _, tt := range tests {
		if got := packing.BasicQuantity(tt.perDay, tt.fixed, tt.days); got != tt.want {
			t.Errorf("BasicQuantity(%d, %d, %d) = %d, want %d", tt.perDay, tt.fixed, tt.days, got, tt.want)
		}
	}
}
