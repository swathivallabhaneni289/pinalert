// moderate_comment_why_e2e_test.go pins why a comment is in the moderator
// list (quick 261202-mci, owner 2026-12-02: "i really cant tell what the
// complaint is and why is it reported and what was that comment"). GET
// /api/moderation/comments carries, for moderators only:
//
//   - scores and model of the check for a comment the check called near the
//     line, so the screen can say "Word check: Swearing"; none for a comment
//     whose check has not finished or that the check passed;
//   - flag_counts, each reason people gave with its open flag count, in the
//     dialog's order, never null, so the screen can say "False or a hoax 2".
//
// It reuses the p813 rig of moderate_comments_e2e_test.go. Every package
// level identifier added here carries the mci prefix.
package handlers_test

import (
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"pinalert/internal/testutil"
)

func TestMciCommentListSaysWhy(t *testing.T) {
	e := p813Setup(t)
	near := e.postComment(t, e.ann, "mci autos get through but this crap road has potholes")
	lqwExec(t, e, `UPDATE comments SET needs_review = true, verdict = 'borderline',
		scores = '{"profanity": 0.5, "hate": 0}'::jsonb, model = 'pinalert-wordlist-7', checked_at = now()
		WHERE id = $1`, near.ID)
	flagged := e.postComment(t, e.ann, "mci the bridge is fine, ignore the report")
	for i, reasons := range []string{"ARRAY['false']", "ARRAY['false','spam']", "ARRAY['spam']"} {
		acc := testutil.SeedPerson(t, e.pool, "mci-flagger-"+strconv.Itoa(i)+"@example.com", "mci_flagger_"+strconv.Itoa(i), false)
		lqwExec(t, e, `INSERT INTO comment_flags (comment_id, account_id, reasons) VALUES ($1, $2, `+reasons+`)`, flagged.ID, acc)
	}
	// A dismissed flag counts for nothing.
	gone := testutil.SeedPerson(t, e.pool, "mci-dismissed@example.com", "mci_dismissed", false)
	lqwExec(t, e, `INSERT INTO comment_flags (comment_id, account_id, reasons, dismissed_at) VALUES ($1, $2, ARRAY['false'], now())`, flagged.ID, gone)
	// A held comment keeps stale scores in its row; the list sends none.
	held := e.postComment(t, e.ann, "mci words the check has not finished")
	lqwExec(t, e, `UPDATE comments SET moderation_state = 'pending', next_attempt_at = now(),
		needs_review = true, scores = '{"profanity": 0.5}'::jsonb, model = 'pinalert-wordlist-7' WHERE id = $1`, held.ID)

	_, _, raw := e.modList(t)

	n := lqwRawItem(t, raw, near.ID)
	if n == nil {
		t.Fatalf("the near the line comment is missing: %s", raw)
	}
	if n["model"] != "pinalert-wordlist-7" {
		t.Errorf("model = %v, want pinalert-wordlist-7", n["model"])
	}
	scores, _ := n["scores"].(map[string]any)
	if scores["profanity"] != 0.5 {
		t.Errorf("scores = %v, want profanity 0.5", n["scores"])
	}
	if counts, ok := n["flag_counts"].([]any); !ok || len(counts) != 0 {
		t.Errorf("flag_counts of a comment nobody flagged = %#v, want an empty list", n["flag_counts"])
	}

	f := lqwRawItem(t, raw, flagged.ID)
	if f == nil {
		t.Fatalf("the flagged comment is missing: %s", raw)
	}
	if _, ok := f["scores"]; ok {
		t.Errorf("a comment the check passed carries scores: %v", f["scores"])
	}
	if _, ok := f["model"]; ok {
		t.Errorf("a comment the check passed carries a model: %v", f["model"])
	}
	counts, _ := f["flag_counts"].([]any)
	var got []string
	for _, c := range counts {
		entry, _ := c.(map[string]any)
		if keys := lqwKeys(entry); keys != "count,label,reason" {
			t.Errorf("a flag_counts entry has keys %s, want count,label,reason", keys)
		}
		got = append(got, entry["reason"].(string)+"|"+entry["label"].(string)+"|"+strconv.Itoa(int(entry["count"].(float64))))
	}
	// The dialog's order: spam before false.
	if want := "spam|Spam or gibberish|2,false|False or a hoax|2"; strings.Join(got, ",") != want {
		t.Errorf("flag_counts = %s, want %s", strings.Join(got, ","), want)
	}

	h := lqwRawItem(t, raw, held.ID)
	if h == nil {
		t.Fatalf("the held comment is missing: %s", raw)
	}
	if _, ok := h["scores"]; ok {
		t.Errorf("a held comment carries scores: %v", h["scores"])
	}
	if _, ok := h["model"]; ok {
		t.Errorf("a held comment carries a model: %v", h["model"])
	}

	// Only a moderator reads it: everyone else still gets the plain 404.
	for name, client := range map[string]*http.Client{"the writer": e.ann, "the reporter": e.reporter} {
		resp := e.send(t, client, http.MethodGet, "/api/moderation/comments", "")
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("%s: GET /api/moderation/comments = %d, want 404", name, resp.StatusCode)
		}
		if strings.Contains(string(body), "flag_counts") || strings.Contains(string(body), "pinalert-wordlist") {
			t.Errorf("%s: the 404 carries the check result", name)
		}
	}
}
