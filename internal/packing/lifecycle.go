package packing

// Status is where an item is in its life on a trip, stored as item.status. The
// diagram in spec/domain-model.md is the full lifecycle; needs_buying and
// bought are added to it when that milestone arrives.
type Status string

const (
	Planned  Status = "planned"
	Prepared Status = "prepared"
	Packed   Status = "packed"
)

// Step is one allowed move along the lifecycle: an item moves only if it is in
// From, and then lands in To. Listing the steps here makes the lifecycle
// readable in one place; a handler can only ask for a step that exists, not
// invent a pair of statuses.
type Step struct {
	From, To Status
}

var (
	// Prepare puts an item into the pile of things being gathered.
	Prepare = Step{From: Planned, To: Prepared}
	// Pack puts a prepared item into the bag.
	Pack = Step{From: Prepared, To: Packed}
	// Unpack takes a packed item back out of the bag, into the pile.
	Unpack = Step{From: Packed, To: Prepared}
	// Unprepare takes an item off the pile, back to being only planned.
	Unprepare = Step{From: Prepared, To: Planned}
)
