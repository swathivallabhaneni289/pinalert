// moderate_comment_notes_e2e_test.go pins the notes on a flagged comment for
// moderators (quick 261130-lqw, owner 2026-11-30: "i think if they pick
// somethis else. they should answer what it is"). GET
// /api/moderation/comments carries flag_notes on each comment item, at most
// 20, newest first, naming nobody, and only a moderator ever reads them. It
// reuses the p813 rig of moderate_comments_e2e_test.go. Every package level
// identifier added here carries the lqw prefix.
package handlers_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"testing"

	"pinalert/internal/testutil"
)

// lqwExec runs one statement on the test pool or stops the test.
func lqwExec(t *testing.T, e *p813Env, sql string, args ...any) {
	t.Helper()
	if _, err := e.pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("exec (%s): %v", sql, err)
	}
}

// lqwRawItem finds the comment with this id in the generic decode of the
// moderator list.
func lqwRawItem(t *testing.T, raw []byte, id int64) map[string]any {
	t.Helper()
	var out struct {
		Comments []map[string]any `json:"comments"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decoding the moderator list %s: %v", raw, err)
	}
	for _, c := range out.Comments {
		if n, ok := c["id"].(float64); ok && int64(n) == id {
			return c
		}
	}
	return nil
}

// lqwKeys returns the keys of a JSON object, sorted by name.
func lqwKeys(m map[string]any) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return strings.Join(keys, ",")
}

func TestLqwCommentNotesCapAndOrder(t *testing.T) {
	e := p813Setup(t)
	c := e.postComment(t, e.ann, "lqw words with many flags")
	for i := 1; i <= 22; i++ {
		acc := testutil.SeedPerson(t, e.pool, fmt.Sprintf("lqw-flagger-%02d@example.com", i), fmt.Sprintf("lqw_flagger_%02d", i), false)
		// Flagger 22 is the newest.
		lqwExec(t, e, `INSERT INTO comment_flags (comment_id, account_id, reasons, note, created_at)
			VALUES ($1, $2, ARRAY['other'], $3, now() - make_interval(mins => $4))`, c.ID, acc, fmt.Sprintf("lqw note %02d", i), 23-i)
	}
	gone := testutil.SeedPerson(t, e.pool, "lqw-dismissed@example.com", "lqw_dismissed", false)
	lqwExec(t, e, `INSERT INTO comment_flags (comment_id, account_id, reasons, note) VALUES ($1, $2, ARRAY['spam'], 'lqw dismissed note')`, c.ID, gone)
	lqwExec(t, e, `UPDATE comment_flags SET dismissed_at = now() WHERE comment_id = $1 AND account_id = $2`, c.ID, gone)
	quiet := testutil.SeedPerson(t, e.pool, "lqw-quiet@example.com", "lqw_quiet", false)
	lqwExec(t, e, `INSERT INTO comment_flags (comment_id, account_id, reasons) VALUES ($1, $2, ARRAY['spam'])`, c.ID, quiet)

	byID, _, raw := e.modList(t)
	it, ok := byID[c.ID]
	if !ok {
		t.Fatalf("comment %d missing from the moderator list: %s", c.ID, raw)
	}
	if it.Flags != 23 {
		t.Errorf("flags = %d, want 23 (22 noted and one without a note)", it.Flags)
	}
	if len(it.FlagNotes) != 20 {
		t.Fatalf("flag_notes holds %d, want 20", len(it.FlagNotes))
	}
	if first, last := it.FlagNotes[0]["note"], it.FlagNotes[19]["note"]; first != "lqw note 22" || last != "lqw note 03" {
		t.Errorf("flag_notes runs %v to %v, want lqw note 22 to lqw note 03", first, last)
	}
	for i := 1; i < len(it.FlagNotes); i++ {
		if a, b := it.FlagNotes[i-1]["note"].(string), it.FlagNotes[i]["note"].(string); a <= b {
			t.Errorf("flag_notes is not newest first at %d: %q then %q", i, a, b)
		}
	}
	if strings.Contains(string(raw), "lqw dismissed note") {
		t.Error("the list carries the note of a dismissed flag")
	}
	item := lqwRawItem(t, raw, c.ID)
	notes, _ := item["flag_notes"].([]any)
	for _, n := range notes {
		entry, _ := n.(map[string]any)
		if got := lqwKeys(entry); got != "note,reasons" {
			t.Errorf("a flag_notes entry has keys %s, want note,reasons", got)
		}
		reasons, _ := entry["reasons"].([]any)
		for _, r := range reasons {
			reason, _ := r.(map[string]any)
			if got := lqwKeys(reason); got != "label,reason" {
				t.Errorf("a reason has keys %s, want label,reason", got)
			}
		}
	}
	var generic any
	if err := json.Unmarshal(raw, &generic); err != nil {
		t.Fatalf("decoding generically: %v", err)
	}
	var keys []string
	modWalkKeys(generic, &keys)
	for _, k := range keys {
		lower := strings.ToLower(k)
		for _, banned := range []string{"email", "session", "account", "flagger"} {
			if strings.Contains(lower, banned) {
				t.Errorf("the list carries the key %q", k)
			}
		}
	}

	p20Status(t, "keep", e.send(t, e.moderator, http.MethodPost,
		"/api/moderation/comments/"+strconv.FormatInt(c.ID, 10)+"/keep", ""), http.StatusOK)
	if after, _, body := e.modList(t); func() bool { _, ok := after[c.ID]; return ok }() {
		t.Errorf("the kept comment is still listed: %s", body)
	}
}

func TestLqwCommentNotesOnlyForModerators(t *testing.T) {
	e := p813Setup(t)
	const secret = "lqw only moderators read this"
	c := e.postComment(t, e.ann, "lqw words a moderator checks")
	p20Status(t, "ben flags", e.send(t, e.ben, http.MethodPost,
		"/api/comments/"+strconv.FormatInt(c.ID, 10)+"/flag",
		`{"reasons":["other"],"note":"`+secret+`"}`), http.StatusCreated)

	// The moderator reads it, so the checks below are not on an empty fixture.
	byID, _, raw := e.modList(t)
	if it, ok := byID[c.ID]; !ok || len(it.FlagNotes) != 1 || it.FlagNotes[0]["note"] != secret {
		t.Fatalf("the moderator's item does not hold the note: %s", raw)
	}

	signedOut := &http.Client{CheckRedirect: modNoFollow}
	report := strconv.FormatInt(e.report, 10)
	for name, client := range map[string]*http.Client{
		"the writer": e.ann, "the flagger": e.ben, "the reporter": e.reporter, "a signed out client": signedOut,
	} {
		for _, path := range []string{"/api/reports/" + report + "/comments", "/api/updates", "/?report=" + report, "/"} {
			resp := e.send(t, client, http.MethodGet, path, "")
			body, err := io.ReadAll(resp.Body)
			resp.Body.Close()
			if err != nil {
				t.Fatalf("%s %s: reading: %v", name, path, err)
			}
			if strings.Contains(string(body), secret) || strings.Contains(string(body), "flag_notes") {
				t.Errorf("%s: GET %s (%d) carries the flag note", name, path, resp.StatusCode)
			}
			// The signed in readers do get the comment itself, so the check
			// above reads a real answer, not an empty one.
			if client != signedOut && strings.HasSuffix(path, "/comments") && !strings.Contains(string(body), "lqw words a moderator checks") {
				t.Errorf("%s: GET %s (%d) does not list the comment", name, path, resp.StatusCode)
			}
		}
		if client == signedOut {
			continue
		}
		resp := e.send(t, client, http.MethodGet, "/api/moderation/comments", "")
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("%s: GET /api/moderation/comments = %d, want 404", name, resp.StatusCode)
		}
		if strings.Contains(string(body), secret) {
			t.Errorf("%s: the 404 carries the flag note", name)
		}
	}
}
