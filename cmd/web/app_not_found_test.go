package main

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// An address with a bad number in it says which thing was not found, the same
// way on every route.
func TestNotFoundNamesWhatIsMissing(t *testing.T) {
	app, database := newTestApp(t)
	tripID := insertTrip(t, database, "Parainen", "2026-09-20", 3)
	parent := memberID(t, database, "Parent 1")
	itemID := insertItem(t, database, tripID, "Parent 1", "Hat", 1)

	paths := map[string]string{
		fmt.Sprintf("/trips/%d/items/x", tripID):                           "Item not found",
		fmt.Sprintf("/trips/%d/items/x/delete", tripID):                    "Item not found",
		fmt.Sprintf("/trips/%d/members/%d/items/x/delete", tripID, parent): "Item not found",
		fmt.Sprintf("/trips/%d/members/%d/items/x/pack", tripID, parent):   "Item not found",
		fmt.Sprintf("/trips/%d/members/x/items/%d/pack", tripID, itemID):   "Family member not found",
		fmt.Sprintf("/trips/x/members/%d/items/%d/pack", parent, itemID):   "Trip not found",
		fmt.Sprintf("/trips/x/items/%d/delete", itemID):                    "Trip not found",
		fmt.Sprintf("/trips/x/members/%d/items/%d/delete", parent, itemID): "Trip not found",
	}
	for path, want := range paths {
		rec := send(t, app, http.MethodPost, path, url.Values{})
		if rec.Code != http.StatusNotFound {
			t.Errorf("POST %s: status = %d, want 404", path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("POST %s does not say %q", path, want)
		}
	}
}
