// moderate_comment_report_e2e_test.go pins the report a flagged comment is on,
// for moderators (quick 261130-vb9, owner 2026-11-30: "but these complaints
// doesnt let me see the main report"). Each item of GET
// /api/moderation/comments carries report (modRowJSON's keys, its view built
// by the same buildRows as the Find answer) and, for a reply, thread_id. Only a
// moderator reads them. It reuses the p813 rig of moderate_comments_e2e_test.go.
// Every package level identifier added here carries the vb9 prefix.
package handlers_test

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
)

// vb9Keys is the exact key set of the report object (D-01).
//
// Amended 2026-12-02 (owner 2026-12-01, quick 261201-mmp: a map of each
// moderator list): lat, lon and approximate, the report's place under the
// moderator place rule, which must match the Find answer too.
var vb9Keys = map[string]bool{"id": true, "category": true, "severity": true, "description": true,
	"serious": true, "moderation": true, "view": true, "visibility_word": true,
	"lat": true, "lon": true, "approximate": true}

// vb9Flag has ben flag the comment so it is in the moderator list.
func vb9Flag(t *testing.T, e *p813Env, id int64) {
	t.Helper()
	p20Status(t, "ben flags", e.send(t, e.ben, http.MethodPost,
		"/api/comments/"+strconv.FormatInt(id, 10)+"/flag", `{"reasons":["spam"]}`), http.StatusCreated)
}

// vb9Reply posts a reply to root as client.
func vb9Reply(t *testing.T, e *p813Env, client *http.Client, root int64, words string) int64 {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"words": words, "reply_to": root})
	raw := p20Status(t, "reply "+words,
		e.send(t, client, http.MethodPost, "/api/reports/"+strconv.FormatInt(e.report, 10)+"/comments", string(body)),
		http.StatusCreated)
	var out struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decoding the reply %s: %v", raw, err)
	}
	return out.ID
}

// vb9Item returns the comment's item of the moderator list, decoded generically.
func vb9Item(t *testing.T, e *p813Env, id int64) map[string]any {
	t.Helper()
	_, _, raw := e.modList(t)
	it := lqwRawItem(t, raw, id)
	if it == nil {
		t.Fatalf("comment %d missing from the moderator list: %s", id, raw)
	}
	return it
}

// vb9Find returns the report object of the Find answer for the rig's report.
func vb9Find(t *testing.T, e *p813Env) map[string]any {
	t.Helper()
	raw := p20Status(t, "find", e.send(t, e.moderator, http.MethodGet,
		"/api/moderation/reports/"+strconv.FormatInt(e.report, 10), ""), http.StatusOK)
	var out struct {
		Report map[string]any `json:"report"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decoding find %s: %v", raw, err)
	}
	return out.Report
}

// vb9Check compares the item's report object with the Find answer.
func vb9Check(t *testing.T, label string, e *p813Env, item map[string]any) map[string]any {
	t.Helper()
	rep, ok := item["report"].(map[string]any)
	if !ok {
		t.Fatalf("%s: the item has no report object: %v", label, item)
	}
	for k := range rep {
		if !vb9Keys[k] {
			t.Errorf("%s: the report object carries the key %q", label, k)
		}
	}
	find := vb9Find(t, e)
	for k := range vb9Keys {
		if rep[k] != find[k] {
			t.Errorf("%s: report.%s = %v, the Find answer has %v", label, k, rep[k], find[k])
		}
	}
	return rep
}

func TestVb9CommentCarriesItsReport(t *testing.T) {
	e := p813Setup(t)
	c := e.postComment(t, e.ann, "vb9 the water is rising here")
	vb9Flag(t, e, c.ID)

	item := vb9Item(t, e, c.ID)
	rep := vb9Check(t, "live", e, item)
	if n, _ := rep["id"].(float64); int64(n) != e.report {
		t.Errorf("report.id = %v, want %d", rep["id"], e.report)
	}
	if rep["category"] != "flood" || rep["severity"] != "low" {
		t.Errorf("report category, severity = %v, %v, want flood, low", rep["category"], rep["severity"])
	}
	if d, _ := rep["description"].(string); d == "" {
		t.Error("report.description is empty")
	}
	if rep["view"] != "active" && rep["view"] != "disputed" {
		t.Errorf("a fresh report's view = %v, want active or disputed", rep["view"])
	}
	if _, has := item["thread_id"]; has {
		t.Errorf("a top level comment carries thread_id: %v", item["thread_id"])
	}

	// Hidden: the report waits for review.
	lqwExec(t, e, `UPDATE reports SET moderation_state = 'review' WHERE id = $1`, e.report)
	rep = vb9Check(t, "hidden", e, vb9Item(t, e, c.ID))
	if rep["moderation"] != "review" {
		t.Errorf("hidden: moderation = %v, want review", rep["moderation"])
	}

	// Ended: the report's time is up.
	lqwExec(t, e, `UPDATE reports SET moderation_state = 'clear', created_at = now() - interval '3 hours', expires_at = now() - interval '1 hour' WHERE id = $1`, e.report)
	rep = vb9Check(t, "ended", e, vb9Item(t, e, c.ID))
	if rep["view"] != "past" && rep["view"] != "resolved" {
		t.Errorf("ended: view = %v, want past or resolved", rep["view"])
	}

	// Removed: the moderator removes the report; the comment stays listed.
	lqwExec(t, e, `UPDATE reports SET created_at = now(), expires_at = now() + interval '6 hours' WHERE id = $1`, e.report)
	p20Status(t, "remove report", e.send(t, e.moderator, http.MethodPost,
		"/api/moderation/reports/"+strconv.FormatInt(e.report, 10)+"/remove", `{"reason":"spam"}`), http.StatusOK)
	rep = vb9Check(t, "removed", e, vb9Item(t, e, c.ID))
	if rep["moderation"] != "removed" {
		t.Errorf("removed: moderation = %v, want removed", rep["moderation"])
	}
}

func TestVb9ReplyCarriesThreadID(t *testing.T) {
	e := p813Setup(t)
	root := e.postComment(t, e.ann, "vb9 root words")
	reply := vb9Reply(t, e, e.ann, root.ID, "vb9 reply words")
	vb9Flag(t, e, root.ID)
	vb9Flag(t, e, reply)

	if got, _ := vb9Item(t, e, reply)["thread_id"].(float64); int64(got) != root.ID {
		t.Errorf("the reply's thread_id = %v, want %d", got, root.ID)
	}
	if v, has := vb9Item(t, e, root.ID)["thread_id"]; has {
		t.Errorf("the flagged root carries thread_id %v", v)
	}
}

func TestVb9CommentReportOnlyForModerators(t *testing.T) {
	e := p813Setup(t)
	root := e.postComment(t, e.ann, "vb9 root for privacy")
	reply := vb9Reply(t, e, e.ann, root.ID, "vb9 reply for privacy")
	vb9Flag(t, e, reply)
	// e.modList checks no-store on the moderator's answer.
	if it := vb9Item(t, e, reply); it["report"] == nil || it["thread_id"] == nil {
		t.Fatalf("the moderator's item lacks report or thread_id: %v", it)
	}
	for name, client := range map[string]*http.Client{"the writer": e.ann, "the flagger": e.ben, "the reporter": e.reporter} {
		resp := e.send(t, client, http.MethodGet, "/api/moderation/comments", "")
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("%s: GET /api/moderation/comments = %d, want 404", name, resp.StatusCode)
		}
		for _, key := range []string{"thread_id", "visibility_word", "vb9 reply for privacy"} {
			if strings.Contains(string(body), key) {
				t.Errorf("%s: the 404 carries %q", name, key)
			}
		}
	}
}
