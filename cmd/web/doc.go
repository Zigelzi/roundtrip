// Command web serves Roundtrip, the family packing app: routes, HTTP handlers
// and the wiring of the database, rules and templates.
//
// This package is the shell. It reads requests, calls the rules in
// internal/packing and the queries in internal/db, and renders the pages in
// the view package. Rules that need no request belong in internal/packing;
// see ARCHITECTURE.md at the repository root.
package main
