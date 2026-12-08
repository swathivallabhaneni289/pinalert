// moderate_removed_comments_e2e_test.go proves the removed comments of the
// moderator's Removed part over the real router and a real Postgres (owner
// 2026-12-08: "i think removed comments should also be placed in the removed
// section in the moderator and it should have a dropdown for comments and
// reports"): GET /api/moderation/comments carries removed, the comments a
// moderator removed, and removed_count, and a comment Remove shows there at
// the next read. Kept and clear comments stay out, no key names an account,
// and everyone who is not a moderator gets the same plain 404 as before. It
// reuses the p813 rig. Every package level identifier added here carries the
// p1208rc prefix.
package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
)

// p1208rcItem is one removed comment as a client reads it.
type p1208rcItem struct {
	ID            int64            `json:"id"`
	ReportID      int64            `json:"report_id"`
	Report        map[string]any   `json:"report"`
	Category      string           `json:"category"`
	Words         string           `json:"words"`
	At            string           `json:"at"`
	PostedBy      string           `json:"posted_by"`
	FlaggedBy     []string         `json:"flagged_by"`
	Flags         int              `json:"flags"`
	FlagCounts    []map[string]any `json:"flag_counts"`
	FlagNotes     []map[string]any `json:"flag_notes"`
	RemovedReason string           `json:"removed_reason"`
	RemovedAt     string           `json:"removed_at"`
	DecidedBy     string           `json:"decided_by"`
}

// p1208rcRead reads the moderator's comment lists and returns the removed
// part and the raw body.
func p1208rcRead(t *testing.T, e *p813Env) ([]p1208rcItem, int64, []byte) {
	t.Helper()
	raw := p20Status(t, "moderator lists", e.send(t, e.moderator, http.MethodGet, "/api/moderation/comments", ""), http.StatusOK)
	var out struct {
		Removed      []p1208rcItem `json:"removed"`
		RemovedCount *int64        `json:"removed_count"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decoding %s: %v", raw, err)
	}
	if out.Removed == nil || out.RemovedCount == nil {
		t.Fatalf("removed or removed_count is missing or null in %s", raw)
	}
	return out.Removed, *out.RemovedCount, raw
}

func TestModerateRemovedComments(t *testing.T) {
	e := p813Setup(t)
	if _, err := e.pool.Exec(context.Background(),
		`UPDATE accounts SET display_name = 'Asha' WHERE email = $1`, p813ModEmail); err != nil {
		t.Fatalf("naming the moderator: %v", err)
	}
	if got, n, _ := p1208rcRead(t, e); len(got) != 0 || n != 0 {
		t.Fatalf("removed = %v, %d before any Remove, want none", got, n)
	}

	doomed := e.postComment(t, e.ann, "buy phones here")
	kept := e.postComment(t, e.ann, "kept words")
	e.postComment(t, e.ann, "all fine")
	for _, id := range []int64{doomed.ID, kept.ID} {
		p20Status(t, "flag", e.send(t, e.ben, http.MethodPost,
			"/api/comments/"+strconv.FormatInt(id, 10)+"/flag", `{"reasons":["spam"],"note":"it sells phones"}`), http.StatusCreated)
	}
	p20Status(t, "keep", e.send(t, e.moderator, http.MethodPost,
		"/api/moderation/comments/"+strconv.FormatInt(kept.ID, 10)+"/keep", ""), http.StatusOK)
	p20Status(t, "remove", e.send(t, e.moderator, http.MethodPost,
		"/api/moderation/comments/"+strconv.FormatInt(doomed.ID, 10)+"/remove", `{"reason":"spam"}`), http.StatusOK)

	// The Remove shows at the next read, the kept and the clear comment do not.
	got, n, raw := p1208rcRead(t, e)
	if len(got) != 1 || n != 1 || got[0].ID != doomed.ID {
		t.Fatalf("removed = %+v, count %d, want only comment %d", got, n, doomed.ID)
	}
	it := got[0]
	if it.ReportID != e.report || it.Category != "flood" || it.Words != "buy phones here" || it.At == "" {
		t.Errorf("item: report %d category %q words %q at %q", it.ReportID, it.Category, it.Words, it.At)
	}
	if it.PostedBy != "ann_p813" || it.Flags != 1 || len(it.FlaggedBy) != 1 || it.FlaggedBy[0] != "ben_p813" {
		t.Errorf("item: posted by %q, %d flags by %v, want ann_p813 and one flag by ben_p813", it.PostedBy, it.Flags, it.FlaggedBy)
	}
	if len(it.FlagCounts) != 1 || it.FlagCounts[0]["reason"] != "spam" || it.FlagCounts[0]["count"] != float64(1) {
		t.Errorf("item: flag_counts %v, want spam 1", it.FlagCounts)
	}
	if len(it.FlagNotes) != 1 || it.FlagNotes[0]["note"] != "it sells phones" {
		t.Errorf("item: flag_notes %v, want the one note", it.FlagNotes)
	}
	if it.RemovedReason != "spam" || it.DecidedBy != "Asha" || it.RemovedAt == "" {
		t.Errorf("item: removed_reason %q decided_by %q removed_at %q", it.RemovedReason, it.DecidedBy, it.RemovedAt)
	}
	if it.Report == nil || it.Report["id"] != float64(e.report) || it.Report["category"] != "flood" {
		t.Errorf("item: report %v, want the comment's report with its map place", it.Report)
	}
	// Still out of Flagged comments.
	var lists struct {
		Comments []struct {
			ID int64 `json:"id"`
		} `json:"comments"`
	}
	if err := json.Unmarshal(raw, &lists); err != nil {
		t.Fatalf("decoding: %v", err)
	}
	for _, c := range lists.Comments {
		if c.ID == doomed.ID || c.ID == kept.ID {
			t.Errorf("comment %d is still in Flagged comments", c.ID)
		}
	}

	// No key names an account, a session or an email, and no value carries
	// the reporter, an email or a moderator's address.
	var generic any
	if err := json.Unmarshal(raw, &generic); err != nil {
		t.Fatalf("decoding generically: %v", err)
	}
	var keys []string
	modWalkKeys(generic, &keys)
	for _, k := range keys {
		for _, banned := range []string{"email", "session", "account", "author", "moderator"} {
			if strings.Contains(k, banned) {
				t.Errorf("the lists carry the key %q", k)
			}
		}
	}
	for _, secret := range []string{"rep_p813", "example.com", p813ModEmail} {
		if strings.Contains(string(raw), secret) {
			t.Errorf("the lists contain %q", secret)
		}
	}

	// Everyone else gets the same plain 404 as an unknown route.
	anonymous := &http.Client{CheckRedirect: modNoFollow}
	e.ben.CheckRedirect = modNoFollow
	for _, c := range []*http.Client{anonymous, e.ben} {
		modSameAsUnknown(t, c, e.srv.URL, http.MethodGet, "/api/moderation/comments", "/api/no-such-route")
	}
}
