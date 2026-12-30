package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The front page links the Tailwind stylesheet (carried over from the
// Milestone 0 greeting scenario, whose greeting was removed in 01).
func TestIndexLinksStylesheet(t *testing.T) {
	app, _ := newTestApp(t)

	if body := get(t, app, "/"); !strings.Contains(body, "/static/tailwind.css") {
		t.Errorf("index page does not link the Tailwind stylesheet")
	}
}

// Scenario: Tailwind stylesheet is generated and served.
func TestTailwindStylesheetServed(t *testing.T) {
	app, _ := newTestApp(t)

	rec := httptest.NewRecorder()
	app.routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/static/tailwind.css", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (did `tailwindcss` build run?)", rec.Code)
	}
	body := rec.Body.String()
	if len(strings.TrimSpace(body)) == 0 {
		t.Fatal("stylesheet is empty")
	}
	// 09/S1: the colour tokens are built in. bg-primary is on the index
	// page's New trip button.
	for _, want := range []string{".bg-primary", "--color-primary"} {
		if !strings.Contains(body, want) {
			t.Errorf("stylesheet has no %s, which the index page uses", want)
		}
	}
}

// From milestone 09 (spec/milestones/09-visual-refresh.md): the S-numbers
// below are that milestone's.

// S4: Every inner page has a back button at the top.
func TestInnerPagesHaveABackButton(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	insertItem(t, database, tripID, "Parent 1", "Socks", 4)

	pages := []struct {
		name, path, label, href string
		inHeader                bool
	}{
		{"trip page", tripURLFor(tripID), "Back to trips", "/", true},
		{"packing page", packURLFor(tripID), "Back to trip", tripURLFor(tripID), true},
		{"basics page", basicsURL, "Back to trips", "/", true},
		{"new trip page", "/trips/new", "Back to trips", "/", false},
	}
	for _, p := range pages {
		t.Run(p.name, func(t *testing.T) {
			body := get(t, app, p.path)
			if p.inHeader {
				body = pageHeader(t, body)
			}
			link := tagWith(t, body, `aria-label="`+p.label+`"`, "<a")
			if !strings.Contains(link, `href="`+p.href+`"`) {
				t.Errorf("%s does not go to %s: %s", p.label, p.href, link)
			}
		})
	}
}
