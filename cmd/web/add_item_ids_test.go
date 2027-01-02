package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// 20 (code review, C1 and C4): the add view's address is read with a cap, keeping the
// order and skipping junk and repeats.
func TestParseItemIDs(t *testing.T) {
	tests := []struct {
		raw  string
		want []int64
	}{
		{"", nil},
		{"3,7", []int64{3, 7}},
		{"abc,7,,7,-1,0, 3 ", []int64{7, 3}},
	}
	for _, tt := range tests {
		if got := parseItemIDs(tt.raw); !slices.Equal(got, tt.want) {
			t.Errorf("parseItemIDs(%q) = %v, want %v", tt.raw, got, tt.want)
		}
	}

	parts := make([]string, 100000)
	for i := range parts {
		parts[i] = fmt.Sprint(i + 1)
	}
	// The newest ids (last in the address) are kept: they are the ones a
	// parent may still want to remove (code review round 2).
	got := parseItemIDs(strings.Join(parts, ","))
	if len(got) != maxAddedIDs || got[0] != int64(len(parts)-maxAddedIDs+1) || got[len(got)-1] != int64(len(parts)) {
		t.Errorf("a long list gave %d ids from %d to %d, want the last %d", len(got), got[0], got[len(got)-1], maxAddedIDs)
	}
}
