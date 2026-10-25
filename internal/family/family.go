// Package family names what a family member is. The roles are stored in the
// family_member table's role column, which allows only these values, so code
// asks a member's role instead of knowing members by their ids.
package family

// The roles a family member can have. They are untyped constants because
// sqlc reads the column as a plain string, and a named type would not catch a
// typo anyway (a string literal converts to it silently).
const (
	Parent = "parent"
	Child  = "child"
	// Bucket is the member that means "the whole family", not a person: the
	// owner of things the family shares, shown as "Family".
	Bucket = "bucket"
)
