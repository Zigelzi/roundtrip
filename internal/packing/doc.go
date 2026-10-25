// Package packing holds the rules for the items on a trip and for the basics
// every trip starts with: where an item is in its life, what counts as a
// valid item or basic, and the database calls that belong to
// those rules. It knows nothing about HTTP or HTML, so the web layer depends on
// it and never the reverse. ARCHITECTURE.md at the repository root says what
// belongs here and what does not.
package packing
