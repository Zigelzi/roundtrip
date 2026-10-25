package trips

import (
	"github.com/Zigelzi/roundtrip/internal/db"
	"github.com/Zigelzi/roundtrip/internal/family"
)

// BasicsOwners says whose basics go on a trip, given every family member and
// the people going: each person going, and the Family bucket when all the
// children are going. A family with no children would always get the
// bucket's basics; this family has two, so for it the rule is "both children".
func BasicsOwners(members []db.FamilyMember, going map[int64]bool) map[int64]bool {
	owners := map[int64]bool{}
	allChildren := true
	for _, m := range members {
		switch {
		case m.Role == family.Child && !going[m.ID]:
			allChildren = false
		case m.Role != family.Bucket && going[m.ID]:
			owners[m.ID] = true
		}
	}
	for _, m := range members {
		if m.Role == family.Bucket && allChildren {
			owners[m.ID] = true
		}
	}
	return owners
}
