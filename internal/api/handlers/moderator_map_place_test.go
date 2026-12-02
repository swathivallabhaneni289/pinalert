package handlers

// moderator_map_place_test.go pins quick 261201-mmp's absent place: a
// moderator row built without a place sends no lat, lon or approximate key,
// never 0,0, on a report row and on a comment's report alike. The database
// columns are NOT NULL, so no end to end answer can reach this case.

import (
	"encoding/json"
	"strings"
	"testing"

	"pinalert/internal/service"
)

func TestMmpNoPlaceSendsNoKeys(t *testing.T) {
	cases := map[string]any{
		"a report row":       modRowToJSON(service.ModerationRow{ID: 7}),
		"a comment's report": modCommentReportJSON{ID: 7, modPlaceJSON: modPlaceOf(service.ModerationRow{ID: 7})},
	}
	for name, v := range cases {
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, key := range []string{`"lat"`, `"lon"`, `"approximate"`} {
			if strings.Contains(string(raw), key) {
				t.Errorf("%s without a place holds %s: %s", name, key, raw)
			}
		}
	}

	raw, err := json.Marshal(modRowToJSON(service.ModerationRow{ID: 7, HasPlace: true, Latitude: 12.5, Longitude: 77.25}))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"lat":12.5`) || !strings.Contains(string(raw), `"lon":77.25`) || strings.Contains(string(raw), `"approximate"`) {
		t.Errorf("a row with an exact place: %s", raw)
	}
}
