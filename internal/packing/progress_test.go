package packing_test

import (
	"slices"
	"testing"

	"github.com/Zigelzi/roundtrip/internal/packing"
)

func item(id, member int64, status packing.Status) packing.Item {
	return packing.Item{ID: id, MemberID: member, Name: "x", Quantity: 1, Status: status}
}

func TestProgressOf(t *testing.T) {
	tests := []struct {
		name  string
		items []packing.Item
		want  packing.Progress
	}{
		{"no items", nil, packing.Progress{}},
		{"only planned items count in the total", []packing.Item{item(1, 1, packing.Planned), item(2, 1, packing.Planned)},
			packing.Progress{Total: 2}},
		{"prepared items are not packed", []packing.Item{item(1, 1, packing.Prepared)},
			packing.Progress{Total: 1, Prepared: 1}},
		{"a mix across members", []packing.Item{
			item(1, 1, packing.Planned), item(2, 1, packing.Prepared), item(3, 2, packing.Packed), item(4, 2, packing.Packed)},
			packing.Progress{Total: 4, Prepared: 1, Packed: 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := packing.ProgressOf(tt.items); got != tt.want {
				t.Errorf("ProgressOf = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestSplitPacked(t *testing.T) {
	items := []packing.Item{
		item(1, 1, packing.Packed), item(2, 1, packing.Planned), item(3, 1, packing.Prepared), item(4, 1, packing.Packed),
	}

	toPack, packed := packing.SplitPacked(items)

	if got, want := ids(toPack), []int64{2, 3}; !slices.Equal(got, want) {
		t.Errorf("to pack = %v, want %v (planned and prepared, in order)", got, want)
	}
	if got, want := ids(packed), []int64{1, 4}; !slices.Equal(got, want) {
		t.Errorf("packed = %v, want %v (in order)", got, want)
	}
}

func TestByMemberKeepsOrderWithinEachMember(t *testing.T) {
	items := []packing.Item{item(1, 7, packing.Planned), item(2, 8, packing.Planned), item(3, 7, packing.Packed)}

	got := packing.ByMember(items)

	if want := []int64{1, 3}; !slices.Equal(ids(got[7]), want) {
		t.Errorf("member 7 = %v, want %v", ids(got[7]), want)
	}
	if want := []int64{2}; !slices.Equal(ids(got[8]), want) {
		t.Errorf("member 8 = %v, want %v", ids(got[8]), want)
	}
	if len(got[9]) != 0 {
		t.Errorf("member 9 has %d items, want none", len(got[9]))
	}
}

func ids(items []packing.Item) []int64 {
	out := make([]int64, len(items))
	for i, it := range items {
		out[i] = it.ID
	}
	return out
}
