// moderate_comment_restore_e2e_test.go proves the comment Restore over the
// real router and a real Postgres (owner 2026-12-08, asked whether a mistaken
// comment Remove should be undone from the moderator's Removed part: "yes"):
// POST /api/moderation/comments/{id}/restore shows the comment again, takes
// it off Removed, gives its writer the bell row "A moderator restored your
// comment." with any message, and History says "Restored by" the moderator.
// A second Restore, a stale seen_action, a comment its writer deleted and a
// comment on a removed report answer 409 in the words of Keep and Remove, an
// unknown id 404, and everyone who is not a moderator the plain 404 of the
// other comment routes (TestModerateCommentsNonModerator404). It reuses the
// p813 rig. Every package level identifier added here carries the p1208rs
// prefix.
package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"pinalert/internal/service"
)

// p1208rsPath is the Restore address of one comment.
func p1208rsPath(id int64) string {
	return "/api/moderation/comments/" + strconv.FormatInt(id, 10) + "/restore"
}

// p1208rsBell reads the caller's bell rows of one kind.
func p1208rsBell(t *testing.T, e *p813Env, client *http.Client, kind string) []map[string]any {
	t.Helper()
	raw := p20Status(t, "updates", e.send(t, client, http.MethodGet, "/api/updates", ""), http.StatusOK)
	var out struct {
		Updates []map[string]any `json:"updates"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decoding updates %s: %v", raw, err)
	}
	var rows []map[string]any
	for _, r := range out.Updates {
		if r["kind"] == kind {
			rows = append(rows, r)
		}
	}
	return rows
}

func TestModerateCommentRestore(t *testing.T) {
	e := p813Setup(t)
	ctx := context.Background()
	if _, err := e.pool.Exec(ctx, `UPDATE accounts SET display_name = 'Asha' WHERE email = $1`, p813ModEmail); err != nil {
		t.Fatalf("naming the moderator: %v", err)
	}
	remove := func(id int64) {
		t.Helper()
		p20Status(t, "remove", e.send(t, e.moderator, http.MethodPost,
			"/api/moderation/comments/"+strconv.FormatInt(id, 10)+"/remove", `{"reason":"spam"}`), http.StatusOK)
	}

	c := e.postComment(t, e.ann, "a mistaken removal")
	p20Status(t, "flag", e.send(t, e.ben, http.MethodPost,
		"/api/comments/"+strconv.FormatInt(c.ID, 10)+"/flag", `{"reasons":["spam"]}`), http.StatusCreated)
	remove(c.ID)
	got, _, _ := p1208rcRead(t, e)
	if len(got) != 1 || got[0].ID != c.ID {
		t.Fatalf("removed = %+v, want comment %d", got, c.ID)
	}
	var item struct {
		Removed []struct {
			ID           int64 `json:"id"`
			LastActionID int64 `json:"last_action_id"`
		} `json:"removed"`
	}
	raw := p20Status(t, "lists", e.send(t, e.moderator, http.MethodGet, "/api/moderation/comments", ""), http.StatusOK)
	if err := json.Unmarshal(raw, &item); err != nil || len(item.Removed) != 1 || item.Removed[0].LastActionID == 0 {
		t.Fatalf("the removed item carries no last_action_id: %s (%v)", raw, err)
	}
	seen := item.Removed[0].LastActionID

	// A stale seen_action is refused and changes nothing.
	p20WantError(t, "stale", e.send(t, e.moderator, http.MethodPost, p1208rsPath(c.ID),
		`{"seen_action":`+strconv.FormatInt(seen-1, 10)+`}`), http.StatusConflict, "id", service.ModCommentAlreadyHandledMessage)
	// A reason is a Remove's key, never a Restore's.
	p20Status(t, "a reason", e.send(t, e.moderator, http.MethodPost, p1208rsPath(c.ID), `{"reason":"spam"}`), http.StatusBadRequest)
	if _, ok := e.shown(t, e.ben, c.ID); ok {
		t.Fatal("the comment shows before any Restore")
	}

	// Restore with the seen action and a message.
	resp := p20Status(t, "restore", e.send(t, e.moderator, http.MethodPost, p1208rsPath(c.ID),
		`{"seen_action":`+strconv.FormatInt(seen, 10)+`,"message":"Sorry, my mistake."}`), http.StatusOK)
	var answer map[string]any
	if err := json.Unmarshal(resp, &answer); err != nil || answer["action"] != "restore" || answer["id"] != float64(c.ID) {
		t.Errorf("restore answer %s (%v), want the id and action restore", resp, err)
	}
	if _, ok := e.shown(t, e.ben, c.ID); !ok {
		t.Error("the restored comment is not shown to others")
	}
	if got, n, _ := p1208rcRead(t, e); len(got) != 0 || n != 0 {
		t.Errorf("removed = %+v, count %d after Restore, want none", got, n)
	}
	byID, _, _ := e.modList(t)
	if _, back := byID[c.ID]; back {
		t.Error("the restored comment came back to Flagged comments")
	}

	// The writer's bell row, with the message, opening the report.
	rows := p1208rsBell(t, e, e.ann, "own_comment_restored")
	if len(rows) != 1 || rows[0]["event"] != service.OwnCommentRestoredLine ||
		rows[0]["moderator_message"] != "Sorry, my mistake." || rows[0]["report_id"] != float64(e.report) {
		t.Errorf("the writer's own_comment_restored rows = %v", rows)
	}
	if other := p1208rsBell(t, e, e.ben, "own_comment_restored"); len(other) != 0 {
		t.Errorf("the flagger got %v, want no restore row", other)
	}

	// History says who restored it.
	hist := p20Status(t, "history", e.send(t, e.moderator, http.MethodGet, "/api/moderation/history", ""), http.StatusOK)
	var day struct {
		Decisions []struct {
			Item      string `json:"item"`
			ItemID    int64  `json:"item_id"`
			Action    string `json:"action"`
			DecidedBy string `json:"decided_by"`
			Message   string `json:"message"`
			State     string `json:"state"`
		} `json:"decisions"`
	}
	if err := json.Unmarshal(hist, &day); err != nil {
		t.Fatalf("decoding history %s: %v", hist, err)
	}
	found := false
	for _, d := range day.Decisions {
		if d.Item == "comment" && d.ItemID == c.ID && d.Action == "restore" {
			found = true
			if d.DecidedBy != "Asha" || d.Message != "Sorry, my mistake." || d.State != "clear" {
				t.Errorf("the restore decision = %+v, want by Asha with the message, now clear", d)
			}
		}
	}
	if !found {
		t.Errorf("History has no restore of comment %d: %s", c.ID, hist)
	}

	// Refusals: restored already, deleted by its writer, on a removed report,
	// an unknown id.
	p20WantError(t, "restore again", e.send(t, e.moderator, http.MethodPost, p1208rsPath(c.ID), ""),
		http.StatusConflict, "id", service.ModCommentAlreadyHandledMessage)
	gone := e.postComment(t, e.ann, "then deleted")
	remove(gone.ID)
	if _, err := e.pool.Exec(ctx, `UPDATE comments SET deleted_at = now(), body = '' WHERE id = $1`, gone.ID); err != nil {
		t.Fatalf("deleting: %v", err)
	}
	p20WantError(t, "deleted", e.send(t, e.moderator, http.MethodPost, p1208rsPath(gone.ID), ""),
		http.StatusConflict, "id", service.ModCommentAlreadyHandledMessage)
	onRemoved := e.postComment(t, e.ann, "on a removed report")
	remove(onRemoved.ID)
	p20Status(t, "remove the report", e.send(t, e.moderator, http.MethodPost,
		"/api/moderation/reports/"+strconv.FormatInt(e.report, 10)+"/remove", `{"reason":"false"}`), http.StatusOK)
	p20WantError(t, "report removed", e.send(t, e.moderator, http.MethodPost, p1208rsPath(onRemoved.ID), ""),
		http.StatusConflict, "id", service.ModCommentAlreadyHandledMessage)
	p20WantError(t, "unknown", e.send(t, e.moderator, http.MethodPost, p1208rsPath(987654321), ""),
		http.StatusNotFound, "id", service.ModCommentNotFoundMessage)
	if n := e.count(t, `SELECT count(*) FROM comment_moderation_actions WHERE action = 'restore'`); n != 1 {
		t.Errorf("restore audit rows = %d, want only the one Restore", n)
	}
}
