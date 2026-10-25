package packing_test

import (
	"slices"
	"testing"

	"github.com/Zigelzi/roundtrip/internal/packing"
)

// The rules here are also covered through HTTP in cmd/web (trip_items_test.go,
// trip_item_name_test.go). These table tests pin the rule itself, with no server or
// database, so a failure points straight at the rule. The expected messages are
// written out in full on purpose, as the HTTP tests do.

func TestValidateItem(t *testing.T) {
	existing := []packing.Item{
		{ID: 1, Name: "Sunscreen"},
		{ID: 2, Name: "Äpple"},
	}
	const (
		needName = "Enter an item name."
		badQty   = "Quantity must be a whole number, at least 1."
	)
	tests := []struct {
		name     string
		in       packing.ItemInput
		ignoreID int64
		wantQty  int64
		wantErrs []string
	}{
		{"valid new item", packing.ItemInput{Name: "Socks", Quantity: "3"}, 0, 3, nil},
		{"empty name", packing.ItemInput{Name: "", Quantity: "1"}, 0, 1, []string{needName}},
		{"quantity zero", packing.ItemInput{Name: "Socks", Quantity: "0"}, 0, 0, []string{badQty}},
		{"quantity negative", packing.ItemInput{Name: "Socks", Quantity: "-1"}, 0, -1, []string{badQty}},
		{"quantity not whole", packing.ItemInput{Name: "Socks", Quantity: "1.5"}, 0, 0, []string{badQty}},
		{"quantity not a number", packing.ItemInput{Name: "Socks", Quantity: "many"}, 0, 0, []string{badQty}},
		{"quantity empty", packing.ItemInput{Name: "Socks", Quantity: ""}, 0, 0, []string{badQty}},
		{"duplicate ignoring case names the existing spelling", packing.ItemInput{Name: "sunscreen", Quantity: "1"}, 0, 1,
			[]string{"Parent 1 already has Sunscreen."}},
		{"duplicate ignoring case, umlaut included", packing.ItemInput{Name: "äPPLE", Quantity: "1"}, 0, 1,
			[]string{"Parent 1 already has Äpple."}},
		{"editing an item to its own name is not a duplicate", packing.ItemInput{Name: "Sunscreen", Quantity: "2"}, 1, 2, nil},
		{"editing an item to another item's name is a duplicate", packing.ItemInput{Name: "Sunscreen", Quantity: "1"}, 2, 1,
			[]string{"Parent 1 already has Sunscreen."}},
		{"every problem is reported, name first", packing.ItemInput{Name: "sunscreen", Quantity: "0"}, 0, 0,
			[]string{"Parent 1 already has Sunscreen.", badQty}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotQty, gotErrs := packing.ValidateItem(tt.in, "Parent 1", existing, tt.ignoreID)

			if !slices.Equal(gotErrs, tt.wantErrs) {
				t.Errorf("errors = %q, want %q", gotErrs, tt.wantErrs)
			}
			// The quantity is only meaningful when it is accepted.
			if len(tt.wantErrs) == 0 && gotQty != tt.wantQty {
				t.Errorf("quantity = %d, want %d", gotQty, tt.wantQty)
			}
		})
	}
}

func TestItemKey(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"lower-cases", "Sunscreen", "sunscreen"},
		{"umlauts too", "ÄPPLE", "äpple"},
		{"already lower", "socks", "socks"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := packing.ItemKey(tt.in); got != tt.want {
				t.Errorf("ItemKey(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
