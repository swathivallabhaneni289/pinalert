package handlers_test

// comment_remove_reason_e2e_test.go proves quick 261127-qub (owner
// 2026-11-27: "when i remove it should give me a text box for the moderator
// to explain why or like maybe multiple choice of why i removed that") end to
// end on Postgres: the comment remove route needs one of the five reasons,
// with the same field and the same 400 answer as the report remove route,
// changes nothing without one, stores the reason on the comment and its audit
// row, and History lists it. Every person here is made up and uses
// example.com.

import (
	"net/http"
	"testing"

	"pinalert/internal/service"
)

func TestQubCommentRemoveNeedsAReason(t *testing.T) {
	e := kn7Setup(t)
	kn7FlagComment(t, e, e.walker, e.comment)
	path := kn7CommentPath(e.comment, "remove")
	unchanged := func(label string) {
		t.Helper()
		for what, query := range map[string]string{
			"an audit row":  `SELECT count(*) FROM comment_moderation_actions WHERE comment_id = $1`,
			"a moved state": `SELECT count(*) FROM comments WHERE id = $1 AND (moderation_state <> 'clear' OR removed_reason IS NOT NULL)`,
			"a closed flag": `SELECT count(*) FROM comment_flags WHERE comment_id = $1 AND dismissed_at IS NOT NULL`,
		} {
			if n := v8nCount(t, e.pool, query, e.comment); n != 0 {
				t.Errorf("%s: %d of %s, want none", label, n, what)
			}
		}
		if n := v8nCount(t, e.pool, `SELECT count(*) FROM updates WHERE kind LIKE 'own_comment_%'`); n != 0 {
			t.Errorf("%s: %d own comment bell rows, want none", label, n)
		}
	}

	status, raw := v8nDo(t, e.mod1, e.srv.URL, http.MethodPost, path, "")
	p20WantFieldRaw(t, "an empty body", status, raw, http.StatusBadRequest, "body", "Request body is missing or malformed.")
	for _, body := range []string{`{}`, `{"reason":"text_check"}`, `{"reason":"Spam"}`, `{"reason":""}`, `{"message":"Please be kind."}`} {
		status, raw := v8nDo(t, e.mod1, e.srv.URL, http.MethodPost, path, body)
		p20WantFieldRaw(t, body, status, raw, http.StatusBadRequest, "reason", service.RemovalReasonMessage)
	}
	if status, raw := v8nDo(t, e.mod1, e.srv.URL, http.MethodPost, path, `{"reason":"spam","why":"x"}`); status != http.StatusBadRequest {
		t.Errorf("an unknown key: %d %s, want 400", status, raw)
	}
	// The comment Keep body still refuses a reason key.
	if status, raw := v8nDo(t, e.mod1, e.srv.URL, http.MethodPost, kn7CommentPath(e.comment, "keep"), `{"reason":"spam"}`); status != http.StatusBadRequest {
		t.Errorf("a comment Keep with a reason: %d %s, want 400", status, raw)
	}
	for name, c := range map[string]*http.Client{"author": e.author, "writer": e.reader, "signed out": kn7SignedOut(t)} {
		if status, raw := v8nDo(t, c, e.srv.URL, http.MethodPost, path, `{"reason":"spam"}`); status != http.StatusNotFound {
			t.Errorf("a comment Remove by the %s: %d %s, want 404", name, status, raw)
		}
	}
	unchanged("after the refusals")

	// A stale seen_action with a valid reason is 409 and writes nothing.
	if status, raw := v8nDo(t, e.mod1, e.srv.URL, http.MethodPost, path, `{"reason":"abusive","seen_action":12345}`); status != http.StatusConflict {
		t.Errorf("a stale Remove: %d %s, want 409", status, raw)
	}
	unchanged("after the stale Remove")

	kn7Decide(t, e, e.mod1, path, kn7Body(t, map[string]any{"reason": "abusive", "message": "Please be kind."}), http.StatusOK)
	if n := v8nCount(t, e.pool, `SELECT count(*) FROM comments WHERE id = $1 AND moderation_state = 'removed' AND removed_reason = 'abusive'`, e.comment); n != 1 {
		t.Error("the comment does not carry removed_reason abusive")
	}
	if n := v8nCount(t, e.pool, `SELECT count(*) FROM comment_moderation_actions WHERE comment_id = $1 AND action = 'remove' AND reason = 'abusive'`, e.comment); n != 1 {
		t.Error("the audit row does not carry reason abusive")
	}

	// A kept comment's Keep row carries no reason in History.
	kept := kn7PostComment(t, e, e.target, "Road is shut both ways", 0)
	kn7FlagComment(t, e, e.walker, kept)
	kn7Decide(t, e, e.mod2, kn7CommentPath(kept, "keep"), `{}`, http.StatusOK)
	status, h, raw := kn7History(t, e, "")
	if status != http.StatusOK {
		t.Fatalf("GET history: %d %s", status, raw)
	}
	var sawRemove, sawKeep bool
	for _, d := range h.Decisions {
		if d["item"] != "comment" {
			continue
		}
		id, _ := d["item_id"].(float64)
		switch {
		case int64(id) == e.comment && d["action"] == "remove":
			sawRemove = true
			if d["reason"] != "abusive" {
				t.Errorf("the comment Remove in History = %v, want reason abusive", d)
			}
		case int64(id) == kept && d["action"] == "keep":
			sawKeep = true
			if _, has := d["reason"]; has {
				t.Errorf("the comment Keep in History carries a reason: %v", d)
			}
		}
	}
	if !sawRemove || !sawKeep {
		t.Errorf("History lacks the comment Remove (%v) or Keep (%v): %s", sawRemove, sawKeep, raw)
	}

	// Reports answer as before: a Remove without a reason is 400 on reason, one
	// with a reason is 200.
	status, raw = v8nDo(t, e.mod1, e.srv.URL, http.MethodPost, kn7ReportPath(e.report, "remove"), `{}`)
	p20WantFieldRaw(t, "a report Remove with no reason", status, raw, http.StatusBadRequest, "reason", service.RemovalReasonMessage)
	kn7Decide(t, e, e.mod1, kn7ReportPath(e.report, "remove"), `{"reason":"spam"}`, http.StatusOK)
}
