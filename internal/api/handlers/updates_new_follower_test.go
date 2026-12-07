// updates_new_follower_test.go proves the follower bell row over the real router
// and a real Postgres (quick 261207-imq, owner 2026-12-07: "yes add it, bell
// only"). Every person here is made up and uses example.com.
package handlers_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestBellShowsANewFollowerRow(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	bell, _ := p907Person(t, srv, mailer, pool, "imq-bell@example.com", "bellperson", true)
	follower, _ := p907Person(t, srv, mailer, pool, "imq-follower@example.com", "testingg", true)

	if got, _ := p32uPoll(t, "before the follow", bell, srv.URL); len(got.Updates) != 0 || got.Unread != 0 {
		t.Fatalf("before the follow: %d rows, unread %d; want none", len(got.Updates), got.Unread)
	}
	p907Post(t, follower, srv, "/api/people/bellperson/follow", http.StatusNoContent)

	got, raw := p32uPoll(t, "after the follow", bell, srv.URL)
	if len(got.Updates) != 1 || got.Unread != 1 {
		t.Fatalf("after the follow: %d rows, unread %d; want 1 and 1, body %s", len(got.Updates), got.Unread, raw)
	}
	row := got.Updates[0]
	if row.Kind != "new_follower" || row.Event != "testingg started following you" {
		t.Errorf("row kind %q event %q", row.Kind, row.Event)
	}
	if !strings.HasPrefix(row.Label, "New. testingg started following you.") {
		t.Errorf("label = %q, want it to start with %q", row.Label, "New. testingg started following you.")
	}
	var generic struct {
		Updates []map[string]any `json:"updates"`
	}
	if err := json.Unmarshal(raw, &generic); err != nil {
		t.Fatalf("decoding: %v", err)
	}
	m := generic.Updates[0]
	if m["profile_path"] != "/u/testingg" {
		t.Errorf("profile_path = %v, want /u/testingg", m["profile_path"])
	}
	if _, has := m["report_id"]; has {
		t.Errorf("a follower row carries a report_id key: %v", m["report_id"])
	}

	// The follower unfollows: the row and its number go together.
	p907Post(t, follower, srv, "/api/people/bellperson/unfollow", http.StatusNoContent)
	if got, raw := p32uPoll(t, "after the unfollow", bell, srv.URL); len(got.Updates) != 0 || got.Unread != 0 {
		t.Errorf("after the unfollow: %d rows, unread %d; want none, body %s", len(got.Updates), got.Unread, raw)
	}
}
