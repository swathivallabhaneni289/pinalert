// blockhide_e2e_test.go proves the owner's rule of 2026-12-09 end to end over
// the real router and a real Postgres: "If we blocked it, just keep it hidden.
// We don't have to see it." After a Block through the people route, GET
// /api/reports leaves the blocked person's report out of every view the reader
// asks for, a report link to it answers unavailable (the answer a removed report
// gives), and its comments and history answer not found. A third person and the
// blocked person see what they saw before, and Unblock brings it back. It reuses
// the plan 07 helpers by name; package level identifiers carry the bhe prefix.
// Every person is made up, at example.com.
package handlers_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"pinalert/internal/testutil"
)

const bheFeed = "/api/reports?lat=12.9716&lon=77.5946&radius_km=5"

// bheHas says whether the reports of a feed answer hold the report id.
func bheHas(obj map[string]any, id int64) bool {
	list, _ := obj["reports"].([]any)
	for _, r := range list {
		if row, ok := r.(map[string]any); ok && row["id"] == float64(id) {
			return true
		}
	}
	return false
}

// bheFocus reads a report link and returns its status word and whether a report
// came with it.
func bheFocus(t *testing.T, client *http.Client, get func(*testing.T, *http.Client, string) map[string]any, id int64) (string, bool) {
	t.Helper()
	obj := get(t, client, fmt.Sprintf("%s&view=all&report=%d", bheFeed, id))
	focus, ok := obj["focus"].(map[string]any)
	if !ok {
		t.Fatalf("the answer to a report link carries no focus: %v", obj)
	}
	status, _ := focus["status"].(string)
	report, _ := focus["report"].(map[string]any)
	return status, report != nil
}

func TestBlockHidesTheirReportsOnTheFeedAndTheLink(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	viewer, _ := p907Reporter(t, srv, mailer, pool, "bhe-viewer@example.com", "bhe_viewer")
	poster, _ := p907Reporter(t, srv, mailer, pool, "bhe-poster@example.com", "bhe_poster")
	other, _ := p907Person(t, srv, mailer, pool, "bhe-other@example.com", "bhe_other", false)

	now := time.Now().UTC()
	critical := testutil.SeedHistoryReport(t, pool, "sess-bhe_poster", "critical", "flood", now.Add(2*time.Hour))
	low := testutil.SeedHistoryReport(t, pool, "sess-bhe_poster", "low", "flood", now.Add(2*time.Hour))
	mine := testutil.SeedHistoryReport(t, pool, "sess-bhe_viewer", "low", "flood", now.Add(2*time.Hour))
	theirs := []int64{critical, low}

	get := func(t *testing.T, client *http.Client, path string) map[string]any {
		t.Helper()
		_, obj := p907Get(t, client, srv, path, http.StatusOK)
		return obj
	}
	feeds := []string{bheFeed, bheFeed + "&view=all", bheFeed + "&view=active"}

	// Before the block the viewer gets both of the poster's reports.
	for _, id := range theirs {
		if !bheHas(get(t, viewer, bheFeed+"&view=all"), id) {
			t.Fatalf("before the block: report %d is missing from the viewer's feed", id)
		}
	}

	p907Post(t, viewer, srv, "/api/people/bhe_poster/block", http.StatusNoContent)

	for _, path := range feeds {
		obj := get(t, viewer, path)
		for _, id := range theirs {
			if bheHas(obj, id) {
				t.Errorf("GET %s: the viewer still gets report %d of the person they blocked", path, id)
			}
		}
	}
	if !bheHas(get(t, viewer, bheFeed+"&view=all"), mine) {
		t.Error("the viewer's own report left their feed")
	}
	for _, id := range theirs {
		if status, has := bheFocus(t, viewer, get, id); status != "unavailable" || has {
			t.Errorf("report link %d for the viewer: status %q with a report %v, want unavailable and none", id, status, has)
		}
		for _, sub := range []string{"comments", "timeline"} {
			path := fmt.Sprintf("/api/reports/%d/%s", id, sub)
			if status, body, _ := p907Do(t, viewer, http.MethodGet, srv.URL+path, ""); status != http.StatusNotFound {
				t.Errorf("GET %s for the viewer: status %d, want 404, body %s", path, status, body)
			}
		}
	}

	// A third person sees what they saw before.
	for _, id := range theirs {
		if !bheHas(get(t, other, bheFeed+"&view=all"), id) {
			t.Errorf("the third person lost report %d", id)
		}
		if status, has := bheFocus(t, other, get, id); status != "ok" || !has {
			t.Errorf("report link %d for the third person: status %q, want ok with the report", id, status)
		}
	}

	// One way only: the blocked person still gets the viewer's report.
	if !bheHas(get(t, poster, bheFeed+"&view=all"), mine) {
		t.Error("the blocked person lost the viewer's report")
	}
	if status, has := bheFocus(t, poster, get, mine); status != "ok" || !has {
		t.Errorf("the viewer's report link for the blocked person: status %q, want ok with the report", status)
	}

	// Unblock brings the reports back.
	p907Post(t, viewer, srv, "/api/people/bhe_poster/unblock", http.StatusNoContent)
	for _, id := range theirs {
		if !bheHas(get(t, viewer, bheFeed+"&view=all"), id) {
			t.Errorf("after the unblock: report %d is still missing from the viewer's feed", id)
		}
		if status, has := bheFocus(t, viewer, get, id); status != "ok" || !has {
			t.Errorf("after the unblock: report link %d status %q, want ok with the report", id, status)
		}
	}
}
