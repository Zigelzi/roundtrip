package packing

import "slices"

// Item is one thing to bring on a trip, as pages show it. Status says where it
// is in its life; the pages that do not show that (the planning page) still
// carry it, since the loader knows it anyway.
type Item struct {
	ID       int64
	MemberID int64
	Name     string
	Quantity int64
	Status   Status
}

// IsPrepared says whether the item is gathered but not yet in the bag.
func (i Item) IsPrepared() bool {
	return i.Status == Prepared
}

// IsPacked says whether the item is in the bag. It is the one definition of
// "packed" in Go code: counting and splitting both use it.
func (i Item) IsPacked() bool {
	return i.Status == Packed
}

// ByMember groups items by the family member they belong to, keeping the order
// they came in.
func ByMember(items []Item) map[int64][]Item {
	byMember := make(map[int64][]Item)
	for _, it := range items {
		byMember[it.MemberID] = append(byMember[it.MemberID], it)
	}
	return byMember
}

// SplitPacked divides items into what is still to pack (planned and prepared)
// and what is already in the bag, each in the order given.
func SplitPacked(items []Item) (toPack, packed []Item) {
	for _, it := range items {
		if it.IsPacked() {
			packed = append(packed, it)
		} else {
			toPack = append(toPack, it)
		}
	}
	return toPack, packed
}

// SplitAdded divides one person's items into those named by ids (oldest id
// first, as the address lists them) and the rest. added comes back newest
// first; an id that is none of items is dropped.
func SplitAdded(items []Item, ids []int64) (added, rest []Item) {
	for i := len(ids) - 1; i >= 0; i-- {
		if j := slices.IndexFunc(items, func(it Item) bool { return it.ID == ids[i] }); j >= 0 {
			added = append(added, items[j])
		}
	}
	for _, it := range items {
		if !slices.ContainsFunc(added, func(a Item) bool { return a.ID == it.ID }) {
			rest = append(rest, it)
		}
	}
	return added, rest
}

// KnownIDs returns the ids that name one of items, in their order, each once.
func KnownIDs(items []Item, ids []int64) []int64 {
	var known []int64
	for _, id := range ids {
		if !slices.Contains(known, id) && slices.ContainsFunc(items, func(it Item) bool { return it.ID == id }) {
			known = append(known, id)
		}
	}
	return known
}
