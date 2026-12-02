package handlers_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"pinalert/internal/testutil"
)

// TestProfileStarsFromFirstRating pins quick 261202-pst (owner 2026-12-02, "the
// stars should be visible for everyone"): one rating shows the stars and "1
// rating" on the profile answer and page, while the tag keeps its outcome only
// value; another person's page draws the laptop Back.
func TestProfileStarsFromFirstRating(t *testing.T) {
	srv, mailer, pool := p915Server(t)
	viewer, _ := p907Person(t, srv, mailer, pool, "pst-viewer@example.com", "pst.viewer", false)

	now := time.Now().UTC()
	id := testutil.SeedPublicReporter(t, pool, "pst-one@example.com", "pstone", "pst-one-sess", now)
	report := testutil.SeedHistoryReport(t, pool, "pst-one-sess", "low", "flood", now.Add(time.Hour))
	baseTag, baseNumber, _ := p915Profile(t, viewer, srv, "pstone")
	if baseNumber != "3.9" {
		t.Fatalf("before any rating: %q stars, want the outcome only 3.9", baseNumber)
	}

	testutil.SeedRaters(t, pool, id, report, []int{1})
	_, obj := p907Get(t, viewer, srv, "/api/people/pstone", http.StatusOK)
	// Outcome 78 and one 1: (78 + 20 + 1) / 2 is 49 points, 2.4 stars.
	if obj["stars_number"] != "2.4" || obj["stars_count"] != "1 rating" || obj["stars_label"] != "Stars: 2.4 out of 5. 1 rating." {
		t.Errorf("one rating: %v %v %v, want 2.4, 1 rating and its label", obj["stars_number"], obj["stars_count"], obj["stars_label"])
	}
	if obj["tag_word"] != baseTag || obj["stars_from_ratings"] != "" {
		t.Errorf("one rating moved the tag or drew a part: %v %v, want %q and none", obj["tag_word"], obj["stars_from_ratings"], baseTag)
	}

	status, page, _ := p907Do(t, viewer, http.MethodGet, srv.URL+"/u/pstone", "")
	if status != http.StatusOK {
		t.Fatalf("GET /u/pstone: status %d", status)
	}
	for _, want := range []string{
		`class="person-stars__number">2.4</span>`,
		`class="person-stars__word">1 rating</span>`,
		`id="person-back"`,
		`id="person-stats-row"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the profile page lacks %s", want)
		}
	}
}
