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
	"github.com/Zigelzi/roundtrip/internal/trips"
)

// application holds the dependencies shared across HTTP handlers.
type application struct {
	queries *db.Queries
	// packingStore and tripStore hold the item and trip rules that also need
	// the database (see internal/packing and internal/trips).
	packingStore *packing.Store
	tripStore    *trips.Store
	// now is the clock; tests replace it to pin "today".
	now func() time.Time
}

func newApplication(database *sql.DB) *application {
	queries := db.New(database)
	return &application{
		queries:      queries,
		packingStore: packing.NewStore(queries),
		tripStore:    trips.NewStore(database, queries),
		now:          time.Now,
	}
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
	mux.HandleFunc("GET /trips/{id}/members/{memberID}/add", app.handleAddView)
	mux.HandleFunc("POST /trips/{id}/members/{memberID}/items", app.handleAddItem)
	mux.HandleFunc("POST /trips/{id}/members/{memberID}/items/{itemID}/delete", app.handleRemoveAdded)
	mux.HandleFunc("POST /trips/{id}/items/{itemID}/delete", app.handleRemoveItem)
	mux.HandleFunc("POST /trips/{id}/items/{itemID}", app.handleSaveItem)
	mux.HandleFunc("GET "+view.BasicsURL, app.handleBasics)
	mux.HandleFunc("POST "+view.BasicsURL+"/{id}", app.handleSaveBasic)
	mux.HandleFunc("POST "+view.BasicsURL+"/{id}/delete", app.handleRemoveBasic)
	mux.HandleFunc("POST /members/{memberID}/basics", app.handleAddBasic)
	return skipDevReloadForHTMX(mux)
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

// pathID reads a numeric route wildcard, such as {itemID}, as an id. It returns
// an error when the value is not a whole number and leaves the reply (a 404
// page, a redirect) to the handler.
func pathID(r *http.Request, name string) (int64, error) {
	return strconv.ParseInt(r.PathValue(name), 10, 64)
}

// render writes a templ component with the given status code.
func (app *application) render(w http.ResponseWriter, r *http.Request, status int, c templ.Component) {
	// Every page shows live state (items, counts). Without no-store, Back shows
	// the browser's cached copy, with counts from before the parent's last
	// change.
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
