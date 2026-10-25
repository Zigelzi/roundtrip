// Package trips holds the rules for a trip itself: what counts as a valid new
// trip, when it comes back, how the trips list groups trips, whose basics go
// on a new trip, and creating a trip with those basics in one transaction
// (Store). It knows nothing about HTTP or HTML, so the web layer depends on it
// and never the reverse. ARCHITECTURE.md at the repository root says what
// belongs here and what does not.
package trips
