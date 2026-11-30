// moderate_remove_other_e2e_test.go pins that a Remove with reason Other needs
// a message (quick 261130-vb9, owner 2026-11-30: "yes it should have a
// written"). For a report and a comment, reason other with no message, an empty
// one, spaces or a lone zero width space answers 400 on field message with
// "Write why you removed it." before anything is read or written; Other with
// words, and any other reason with no message, still remove. It reuses the kn7
// rig of moderator_message_e2e_test.go. Every package level identifier added
// here carries the vb9 prefix.
package handlers_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"pinalert/internal/service"
)

// vb9NeedsWords sends one refused Remove and checks the answer.
func vb9NeedsWords(t *testing.T, e *kn7Env, path, body string) {
	t.Helper()
	raw := kn7Decide(t, e, e.mod1, path, body, http.StatusBadRequest)
	var out struct {
		Error struct {
			Field   string `json:"field"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatalf("decoding %s: %v", raw, err)
	}
	if out.Error.Field != "message" || out.Error.Message != service.ModMessageNeededMessage {
		t.Errorf("POST %s %s answered %s, want field message, %q", path, body, raw, service.ModMessageNeededMessage)
	}
}

var vb9EmptyBodies = []string{`{"reason":"other"}`, `{"reason":"other","message":""}`,
	`{"reason":"other","message":"   "}`, `{"reason":"other","message":"​"}`}

func TestVb9RemoveOtherNeedsAMessage(t *testing.T) {
	e := kn7Setup(t)
	kn7FlagComment(t, e, e.walker, e.comment)
	counts := func() (string, string, int, int, int) {
		var rs, cs string
		if err := e.pool.QueryRow(t.Context(), `SELECT moderation_state FROM reports WHERE id = $1`, e.report).Scan(&rs); err != nil {
			t.Fatal(err)
		}
		if err := e.pool.QueryRow(t.Context(), `SELECT moderation_state FROM comments WHERE id = $1`, e.comment).Scan(&cs); err != nil {
			t.Fatal(err)
		}
		return rs, cs,
			v8nCount(t, e.pool, `SELECT count(*) FROM moderation_actions`),
			v8nCount(t, e.pool, `SELECT count(*) FROM comment_moderation_actions`),
			v8nCount(t, e.pool, `SELECT count(*) FROM updates`)
	}
	rs, cs, ra, ca, up := counts()
	for _, body := range vb9EmptyBodies {
		vb9NeedsWords(t, e, kn7ReportPath(e.report, "remove"), body)
		vb9NeedsWords(t, e, kn7CommentPath(e.comment, "remove"), body)
	}
	if rs2, cs2, ra2, ca2, up2 := counts(); rs2 != rs || cs2 != cs || ra2 != ra || ca2 != ca || up2 != up {
		t.Errorf("a refused Remove wrote something: report %s to %s, comment %s to %s, actions %d to %d, comment actions %d to %d, updates %d to %d",
			rs, rs2, cs, cs2, ra, ra2, ca, ca2, up, up2)
	}
	status, raw := v8nDo(t, e.mod1, e.srv.URL, http.MethodGet, "/api/moderation/comments", "")
	if status != http.StatusOK || vb9Listed(raw, e.comment) == false {
		t.Errorf("the comment left the moderator list after a refused Remove: %d %s", status, raw)
	}

	// An invalid reason is still 400 on reason, before the message rule.
	raw = kn7Decide(t, e, e.mod1, kn7ReportPath(e.report, "remove"), `{"reason":"bogus"}`, http.StatusBadRequest)
	if !json.Valid([]byte(raw)) || !vb9HasField(raw, "reason") {
		t.Errorf("an invalid reason answered %s, want field reason", raw)
	}

	// Other with words removes; another reason with no message removes too.
	kn7Decide(t, e, e.mod1, kn7CommentPath(e.comment, "remove"), `{"reason":"other","message":"It was an advert"}`, http.StatusOK)
	kn7Decide(t, e, e.mod1, kn7ReportPath(e.report, "remove"), `{"reason":"spam"}`, http.StatusOK)
}

// vb9HasField reports whether a 400 body names the field.
func vb9HasField(raw, field string) bool {
	var out struct {
		Error struct {
			Field string `json:"field"`
		} `json:"error"`
	}
	return json.Unmarshal([]byte(raw), &out) == nil && out.Error.Field == field
}

// vb9Listed reports whether the moderator list holds the comment.
func vb9Listed(raw string, id int64) bool {
	var out struct {
		Comments []struct {
			ID int64 `json:"id"`
		} `json:"comments"`
	}
	if json.Unmarshal([]byte(raw), &out) != nil {
		return false
	}
	for _, c := range out.Comments {
		if c.ID == id {
			return true
		}
	}
	return false
}
