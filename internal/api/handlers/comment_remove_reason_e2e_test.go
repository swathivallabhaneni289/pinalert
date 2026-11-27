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
	"encoding/json"
	"net/http"
	"strings"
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

// TestQubRemovedCommentWriterIsToldWhy (quick 261127-qub, owner 2026-11-27,
// "yes" to telling the writer): a comment Remove with no message tells the
// comment's writer in the bell and the full list, with the reason in the
// words of the review box and no moderator or flagger name; a removed reply
// tells the reply's writer only, never the person replied to; nobody else and
// no public page sees the reason, and no phone row is written.
func TestQubRemovedCommentWriterIsToldWhy(t *testing.T) {
	e := kn7Setup(t)
	const why, replyWhy = "Why: Dangerous", "Why: Spam"
	for name, c := range map[string]*http.Client{"reader": e.reader, "walker": e.walker} {
		for _, p := range []string{"/api/updates", "/profile?part=updates"} {
			if body := kn7Page(t, e, c, p); strings.Contains(body, why) || strings.Contains(body, replyWhy) {
				t.Fatalf("GET %s as the %s holds a why line before any Remove", p, name)
			}
		}
	}

	// The walker replies to the reader's comment; the reply is removed.
	reply := kn7PostComment(t, e, e.walker, "I saw it too", e.comment)
	kn7FlagComment(t, e, e.target, reply)
	kn7Decide(t, e, e.mod2, kn7CommentPath(reply, "remove"), `{"reason":"spam"}`, http.StatusOK)
	// Then the reader's own comment, with no message.
	kn7FlagComment(t, e, e.target, e.comment)
	kn7Decide(t, e, e.mod1, kn7CommentPath(e.comment, "remove"), `{"reason":"dangerous"}`, http.StatusOK)

	got := kn7RowsOfKind(kn7Rows(t, e, e.reader), "own_comment_removed")
	if len(got) != 1 {
		t.Fatalf("the reader's own_comment_removed rows = %v, want 1", got)
	}
	r := got[0]
	if r["event"] != service.OwnCommentRemovedLine || r["why"] != why {
		t.Errorf("the reader's row = %v, want the removed line and %q", r, why)
	}
	if _, has := r["moderator_message"]; has {
		t.Errorf("a Remove with no message carries a message: %v", r)
	}
	if label, _ := r["label"].(string); !strings.Contains(label, why+".") {
		t.Errorf("label %q lacks %q", label, why+".")
	}
	raw, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	page := kn7Page(t, e, e.reader, "/profile?part=updates")
	if !strings.Contains(page, `<span class="urow__why">`+why+`</span>`) {
		t.Error("the reader's full list lacks the why line")
	}
	for _, name := range []string{v8nModOneName, v8nModTwoName, v8nTargetHandle} {
		if strings.Contains(string(raw), name) || strings.Contains(page, name) {
			t.Errorf("the reader's row or full list names %q", name)
		}
	}
	if strings.Contains(page, replyWhy) || strings.Contains(kn7Page(t, e, e.reader, "/api/updates"), replyWhy) {
		t.Error("the person replied to sees the reply's reason")
	}

	// The reply's writer is told with the reply's reason only.
	wg := kn7RowsOfKind(kn7Rows(t, e, e.walker), "own_comment_removed")
	if len(wg) != 1 || wg[0]["why"] != replyWhy {
		t.Errorf("the walker's own_comment_removed = %v, want one row with %q", wg, replyWhy)
	}
	if strings.Contains(kn7Page(t, e, e.walker, "/profile?part=updates"), why) {
		t.Error("the walker sees the reader's reason")
	}

	// Nobody else sees the reason, on any page, and their bell has no why key.
	kn7NoOtherSees(t, e, why, map[string]*http.Client{
		"reader": e.reader, "author": e.author, "target": e.target, "signed out": kn7SignedOut(t),
	}, map[string]string{"reader": kn7PublicOnly})
	for name, c := range map[string]*http.Client{"author": e.author, "target": e.target} {
		if body := kn7Page(t, e, c, "/api/updates"); strings.Contains(body, `"why"`) {
			t.Errorf("the %s's bell holds a why key", name)
		}
	}
	if n := v8nCount(t, e.pool, `SELECT count(*) FROM push_outbox o JOIN accounts a ON a.id = o.account_id WHERE a.email IN ($1, $2)`,
		v8nReaderEmail, v8nWalkerEmail); n != 0 {
		t.Errorf("%d phone rows for the writers, want 0", n)
	}
}
