package trips_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/Zigelzi/roundtrip/internal/db"
	"github.com/Zigelzi/roundtrip/internal/family"
	"github.com/Zigelzi/roundtrip/internal/trips"
)

// Also covered through HTTP in cmd/web (newtrip_participants_test.go). The ids are
// deliberately not the seeded ones: the rule must go by role.
func TestBasicsOwners(t *testing.T) {
	members := []db.FamilyMember{
		{ID: 11, Role: family.Parent},
		{ID: 12, Role: family.Parent},
		{ID: 13, Role: family.Child},
		{ID: 14, Role: family.Child},
		{ID: 15, Role: family.Bucket},
	}
	tests := []struct {
		name  string
		going []int64
		want  []int64
	}{
		{"everyone brings the Family", []int64{11, 12, 13, 14}, []int64{11, 12, 13, 14, 15}},
		{"both children alone bring the Family", []int64{13, 14}, []int64{13, 14, 15}},
		{"one child missing leaves the Family out", []int64{11, 12, 13}, []int64{11, 12, 13}},
		{"parents only", []int64{11, 12}, []int64{11, 12}},
		{"nobody", nil, nil},
		{"the bucket ticked as a person counts for nothing", []int64{11, 15}, []int64{11}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			going := map[int64]bool{}
			for _, id := range tt.going {
				going[id] = true
			}
			got := slices.Sorted(maps.Keys(trips.BasicsOwners(members, going)))
			if !slices.Equal(got, tt.want) {
				t.Errorf("owners = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBasicsOwnersWithNoChildrenIncludesTheFamily(t *testing.T) {
	members := []db.FamilyMember{{ID: 1, Role: family.Parent}, {ID: 2, Role: family.Bucket}}
	got := trips.BasicsOwners(members, map[int64]bool{1: true})
	if !got[2] {
		t.Errorf("owners = %v, want the Family bucket included when there are no children", got)
	}
}
