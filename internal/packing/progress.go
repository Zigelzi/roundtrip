package packing

// Progress counts a set of items by where they are in the lifecycle. Prepared
// items are not packed, so Packed and Prepared never overlap; planned items
// are only in Total.
type Progress struct {
	Total    int
	Prepared int
	Packed   int
}

// ProgressOf counts the given items.
func ProgressOf(items []Item) Progress {
	p := Progress{Total: len(items)}
	for _, it := range items {
		switch {
		case it.IsPacked():
			p.Packed++
		case it.IsPrepared():
			p.Prepared++
		}
	}
	return p
}
