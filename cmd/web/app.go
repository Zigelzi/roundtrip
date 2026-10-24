package main

import (
	"database/sql"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"time"
	_ "time/tzdata" // embed the zone database so Europe/Helsinki loads on a bare Pi

	"github.com/a-h/templ"

	"github.com/Zigelzi/roundtrip/cmd/web/view"
	"github.com/Zigelzi/roundtrip/internal/db"
	"github.com/Zigelzi/roundtrip/internal/packing"
)

// familyBucketID is the family_member row that means "the whole family", not
// a person. It is seeded out of range (see the migration comment in
// sql/schema/20260920130000_add_family_bucket.sql) so internal/db/config.go's
// positional FAMILY_NAMES mapping can never reach it. It lives here rather
// than beside one page because it spans the schema, both pages and the view
// layer. sql/queries/item.sql's ListPeople repeats the number as a literal,
// because sqlc cannot reach a Go constant; TestListPeopleExcludesTheFamilyBucket
// keeps the two in step.
const familyBucketID int64 = 100

// childIDs are the two children's family_member ids, in seed order (see
// sql/schema/20260919130000_add_family_member_and_item.sql). Found by id,
// never by name, because FAMILY_NAMES renames people at startup. A new trip
// gets the Family bucket's basics only when both are going.
var childIDs = []int64{3, 4}

// application holds the dependencies shared across HTTP handlers.
type application struct {
	// database is kept beside queries for work that must be all or nothing,
	// such as creating a trip with its basics (see createTripWithBasics).
	database *sql.DB
	queries  *db.Queries
	// packingStore holds the item rules that also need the database (see
	// internal/packing).
	packingStore *packing.Store
	// now is the clock; tests replace it to pin "today".
	now func() time.Time
}

func newApplication(database *sql.DB) *application {
	queries := db.New(database)
	return &application{database: database, queries: queries, packingStore: packing.NewStore(queries), now: time.Now}
}

// helsinki is the family's time zone; "today" means the date in Finland.
var helsinki = func() *time.Location {
	loc, err := time.LoadLocation("Europe/Helsinki")
	if err != nil {
		panic(fmt.Sprintf("failed to load Europe/Helsinki: %v", err))
	}
	return loc
}()

// today returns the current calendar date in Finland, as midnight UTC so it
// compares directly with dates parsed from the database or forms.
func (app *application) today() time.Time {
	y, m, d := app.now().In(helsinki).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// staticFS is the embedded static directory, resolved once at startup. The
// sub-FS can only fail if the embed itself is broken (a build-time invariant),
// so a panic here surfaces a programmer error rather than a request-time one.
var staticFS = func() fs.FS {
	sub, err := fs.Sub(staticFiles, "static")
	if err != nil {
		panic(fmt.Sprintf("failed to load embedded static files: %v", err))
	}
	return sub
}()

// routes wires the HTTP handlers, including the embedded static file server
// that serves the Tailwind-built stylesheet at /static/tailwind.css.
func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))
	mux.HandleFunc("GET /{$}", app.handleIndex)
	mux.HandleFunc("GET /trips/new", app.handleNewTrip)
	mux.HandleFunc("POST /trips", app.handleCreateTrip)
	mux.HandleFunc("GET /trips/{id}", app.handleTrip)
	mux.HandleFunc("GET /trips/{id}/pack", app.handlePackPage)
	mux.HandleFunc("POST /trips/{id}/members/{memberID}/items/{itemID}/prepare", app.handlePrepareItem)
	mux.HandleFunc("POST /trips/{id}/members/{memberID}/items/{itemID}/pack", app.handlePackItem)
	mux.HandleFunc("POST /trips/{id}/members/{memberID}/items/{itemID}/unpack", app.handleUnpackItem)
	mux.HandleFunc("POST /trips/{id}/members/{memberID}/items/{itemID}/unprepare", app.handleUnprepareItem)
	mux.HandleFunc("POST /trips/{id}/members/{memberID}/items", app.handleAddItem)
	mux.HandleFunc("POST /trips/{id}/items/{itemID}/delete", app.handleRemoveItem)
	mux.HandleFunc("POST /trips/{id}/items/{itemID}", app.handleSaveItem)
	mux.HandleFunc("GET "+view.BasicsURL, app.handleBasics)
	mux.HandleFunc("POST "+view.BasicsURL+"/{id}", app.handleSaveBasic)
	mux.HandleFunc("POST "+view.BasicsURL+"/{id}/delete", app.handleRemoveBasic)
	mux.HandleFunc("POST /members/{memberID}/basics", app.handleAddBasic)
	return skipDevReloadForHTMX(mux)
}

// handleIndex renders the front page: the family's trips.
func (app *application) handleIndex(w http.ResponseWriter, r *http.Request) {
	rows, err := app.queries.ListTrips(r.Context())
	if err != nil {
		app.serverError(w, "list trips", err)
		return
	}
	upcoming, past, err := sortTrips(rows, app.today())
	if err != nil {
		app.serverError(w, "sort trips", err)
		return
	}
	app.render(w, r, http.StatusOK, view.Index(upcoming, past))
}

// skipDevReloadForHTMX marks htmx replies so templ's live-reload proxy
// (make dev) leaves them alone: it would otherwise wrap each fragment in
// <html><body> and add a reload script to it. The header does nothing outside
// development.
func skipDevReloadForHTMX(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isHTMX(r) {
			w.Header().Set("templ-skip-modify", "true")
		}
		next.ServeHTTP(w, r)
	})
}

// pathID reads a numeric wildcard from the route, such as {itemID}. The error
// says it is not a whole number; what to answer then (a 404 page, a redirect)
// differs per handler, so each one still decides.
func pathID(r *http.Request, name string) (int64, error) {
	return strconv.ParseInt(r.PathValue(name), 10, 64)
}

// render writes a templ component with the given status code.
func (app *application) render(w http.ResponseWriter, r *http.Request, status int, c templ.Component) {
	// Every page shows live state (items, counts), and browsers reuse a
	// cached copy of a page on Back unless told not to: the trip page's
	// packing bar then showed the count from before packing (12, Code
	// review). no-store makes Back fetch the page again.
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := c.Render(r.Context(), w); err != nil {
		log.Printf("failed to render page: %v", err)
	}
}

func (app *application) serverError(w http.ResponseWriter, action string, err error) {
	log.Printf("failed to %s: %v", action, err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}
