// Command web serves Roundtrip, the family packing app: routes, HTTP handlers
// and the wiring of the database, rules and templates.
//
// This package is the shell. It reads requests, calls the rules in
// internal/packing and internal/trips and the queries in internal/db, and
// renders the pages in the view package. Rules that need no request belong in
// a domain package; see ARCHITECTURE.md at the repository root.
//
// There is one file per page (list, newtrip, trip, add, pack, basics), and each
// page's tests share its prefix. app.go wires the app together.
package main
