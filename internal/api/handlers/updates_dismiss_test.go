// updates_dismiss_test.go proves the x on a bell row over the real router and a
// real Postgres (quick 261207-mbh, owner 2026-12-07: "both"). Every person here
// is made up and uses example.com.
package handlers_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// dismissWireRow is the part of a bell row the x sends back: the id and the
// created_at string exactly as the server wrote it.
type dismissWireRow struct {
	ID        int64  `json:"id"`
	CreatedAt string `json:"created_at"`
}

func dismissRowsOf(t *testing.T, raw []byte) []dismissWireRow {
	t.Helper()
	var out struct {
		Updates []dismissWireRow `json:"updates"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decoding the bell answer: %v: %s", err, raw)
	}
	return out.Updates
}

// dismissBody builds a dismiss body from the server's own strings.
func dismissBody(id int64, createdAt string) string {
	return fmt.Sprintf(`{"id":%d,"created_at":%q}`, id, createdAt)
}

func TestBellDismissOverHTTP(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	owner, _ := p907Person(t, srv, mailer, pool, "mbh-owner@example.com", "bellowner", true)
	first, _ := p907Person(t, srv, mailer, pool, "mbh-first@example.com", "firstfan", true)
	second, _ := p907Person(t, srv, mailer, pool, "mbh-second@example.com", "secondfan", true)
	other, _ := p907Person(t, srv, mailer, pool, "mbh-other@example.com", "thirdone", true)

	p907Post(t, first, srv, "/api/people/bellowner/follow", http.StatusNoContent)
	p907Post(t, second, srv, "/api/people/bellowner/follow", http.StatusNoContent)

	got, raw := p32uPoll(t, "two followers", owner, srv.URL)
	if len(got.Updates) != 2 || got.Unread != 2 {
		t.Fatalf("two followers: %d rows, unread %d; want 2 and 2, body %s", len(got.Updates), got.Unread, raw)
	}
	rows := dismissRowsOf(t, raw)
	target, keep := rows[0], rows[1]

	// A third account sends the owner's id: 204 and the row stays.
	resp := p32uPost(t, other, srv.URL+"/api/updates/dismiss", dismissBody(target.ID, target.CreatedAt))
	p20Status(t, "another account's dismiss", resp, http.StatusNoContent)
	if got, raw := p32uPoll(t, "after a foreign dismiss", owner, srv.URL); len(got.Updates) != 2 {
		t.Fatalf("after a foreign dismiss: %d rows, want 2, body %s", len(got.Updates), raw)
	}

	// The owner removes it: 204, one row left, the number follows.
	resp = p32uPost(t, owner, srv.URL+"/api/updates/dismiss", dismissBody(target.ID, target.CreatedAt))
	p20Status(t, "the owner's dismiss", resp, http.StatusNoContent)
	got, raw = p32uPoll(t, "after the dismiss", owner, srv.URL)
	if len(got.Updates) != 1 || got.Unread != 1 || got.Updates[0].ID != keep.ID {
		t.Fatalf("after the dismiss: %d rows, unread %d, body %s; want only row %d unread 1", len(got.Updates), got.Unread, raw, keep.ID)
	}

	// My activity (the Updates list) shows the other row and not the removed one.
	body := getProfileQuery(t, owner, srv.URL, "part=updates")
	if strings.Contains(body, fmt.Sprintf(`data-update-id="%d"`, target.ID)) {
		t.Errorf("the Updates list still holds the removed row %d", target.ID)
	}
	if !strings.Contains(body, fmt.Sprintf(`data-update-id="%d"`, keep.ID)) {
		t.Errorf("the Updates list lost the kept row %d", keep.ID)
	}

	// A repeat, and an id that does not exist, answer the same 204.
	resp = p32uPost(t, owner, srv.URL+"/api/updates/dismiss", dismissBody(target.ID, target.CreatedAt))
	p20Status(t, "a repeat dismiss", resp, http.StatusNoContent)
	resp = p32uPost(t, owner, srv.URL+"/api/updates/dismiss", dismissBody(target.ID+9999, target.CreatedAt))
	p20Status(t, "a missing id", resp, http.StatusNoContent)

	// Bad bodies are 400 with the field message.
	for _, tc := range []struct{ name, body string }{
		{"id zero", dismissBody(0, target.CreatedAt)},
		{"missing created_at", fmt.Sprintf(`{"id":%d}`, keep.ID)},
		{"unknown field", fmt.Sprintf(`{"id":%d,"created_at":%q,"extra":1}`, keep.ID, keep.CreatedAt)},
		{"malformed json", `{"id":`},
	} {
		resp := p32uPost(t, owner, srv.URL+"/api/updates/dismiss", tc.body)
		p20Status(t, tc.name, resp, http.StatusBadRequest)
	}
	if got, raw := p32uPoll(t, "after the bad bodies", owner, srv.URL); len(got.Updates) != 1 {
		t.Fatalf("after the bad bodies: %d rows, want 1, body %s", len(got.Updates), raw)
	}
}
