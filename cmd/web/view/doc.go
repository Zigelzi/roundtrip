// Package view is what a page shows: the templ templates, the view models they
// are rendered from, URL builders, and number and date formatters.
//
// It holds state only a page cares about (typed form values, which row is
// being edited, element ids for htmx). Plain data shared with the rules, such
// as packing.Item, comes from internal/packing. It must not import
// internal/db; see ARCHITECTURE.md at the repository root.
//
// The *_templ.go files are generated from the .templ files by make generate.
package view
