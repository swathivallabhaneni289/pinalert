// updates_named_rows_test.go proves, over the real router and a real Postgres,
// that the bell row of a comment names the commenter (quick 261207-niy, owner
// 2026-12-07: "maybe say this user commented. like how Instagram deals with
// these"): GET /api/updates, its screen reader label and the My activity part.
// Every person is made up and uses example.com.
package handlers_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// nrLikeWire is a row of GET /api/updates with the two fields of the like row.
type nrLikeWire struct {
	ID        int64  `json:"id"`
	Kind      string `json:"kind"`
	ReportID  *int64 `json:"report_id"`
	CommentID *int64 `json:"comment_id"`
	ThreadID  *int64 `json:"thread_id"`
	Unread    bool   `json:"unread"`
	Event     string `json:"event"`
	Label     string `json:"label"`
}

// nrLikeRows polls the bell and answers the like rows and the unread number.
func nrLikeRows(t *testing.T, e *p813Env, who *http.Client) ([]nrLikeWire, int) {
	t.Helper()
	_, raw := p32uPoll(t, "writer", who, e.srv.URL)
	var wire struct {
		Unread  int          `json:"unread"`
		Updates []nrLikeWire `json:"updates"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatalf("decoding %s: %v", raw, err)
	}
	var likes []nrLikeWire
	for _, u := range wire.Updates {
		if u.Kind == "comment_liked" {
			likes = append(likes, u)
		}
	}
	return likes, wire.Unread
}

// Amended 2026-12-07 (owner: "it should just say liked your comment"; quick
// 261207-niy): a like now writes the comment writer's one bell row, which
// shows through the router and goes when the like is taken back.
func TestBellLikeRowOverHTTP(t *testing.T) {
	e := p813Setup(t)
	c := e.postComment(t, e.ann, "water is rising here")
	likePath := fmt.Sprintf("/api/comments/%d/like", c.ID)
	unlikePath := fmt.Sprintf("/api/comments/%d/unlike", c.ID)

	p20Status(t, "like", e.send(t, e.ben, http.MethodPost, likePath, ""), http.StatusOK)
	likes, unread := nrLikeRows(t, e, e.ann)
	if len(likes) != 1 {
		t.Fatalf("like rows = %+v, want 1", likes)
	}
	row := likes[0]
	const want = "ben_p813 liked your comment"
	if row.Event != want || !row.Unread || !strings.HasPrefix(row.Label, "New. "+want+".") {
		t.Errorf("row = %+v, want %q unread with a label starting %q", row, want, "New. "+want+".")
	}
	if row.ReportID == nil || *row.ReportID != e.report || row.CommentID == nil || *row.CommentID != c.ID || row.ThreadID != nil {
		t.Errorf("row ids = report %v comment %v thread %v, want report %d, comment %d, no thread", row.ReportID, row.CommentID, row.ThreadID, e.report, c.ID)
	}
	if unread != 1 {
		t.Errorf("unread = %d, want 1", unread)
	}
	if body := getProfileQuery(t, e.ann, e.srv.URL, "part=updates"); !strings.Contains(body, want) {
		t.Errorf("My activity does not hold %q", want)
	}

	p20Status(t, "unlike", e.send(t, e.ben, http.MethodPost, unlikePath, ""), http.StatusOK)
	likes, unread = nrLikeRows(t, e, e.ann)
	if len(likes) != 0 || unread != 0 {
		t.Errorf("after the unlike: %+v rows, unread %d; want none and 0", likes, unread)
	}
}

func TestBellCommentRowNamesTheCommenter(t *testing.T) {
	e := p813Setup(t)
	e.postComment(t, e.ann, "water is rising here")

	wire, raw := p32uPoll(t, "reporter", e.reporter, e.srv.URL)
	var row *p32uRow
	for i := range wire.Updates {
		if wire.Updates[i].Kind == "comment_on_yours" {
			row = &wire.Updates[i]
		}
	}
	if row == nil {
		t.Fatalf("no comment_on_yours row in %s", raw)
	}
	const want = "ann_p813 commented on your report"
	if row.Event != want {
		t.Errorf("event = %q, want %q", row.Event, want)
	}
	if !strings.HasPrefix(row.Label, "New. "+want+".") {
		t.Errorf("label = %q, want it to start %q", row.Label, "New. "+want+".")
	}
	if strings.Contains(string(raw), "water is rising") {
		t.Errorf("the poll holds the comment's words: %s", raw)
	}

	if body := getProfileQuery(t, e.reporter, e.srv.URL, "part=updates"); !strings.Contains(body, want) {
		t.Errorf("My activity does not hold %q", want)
	}

	// A second person: the line counts the other.
	e.postComment(t, e.ben, "same here")
	wire, _ = p32uPoll(t, "reporter", e.reporter, e.srv.URL)
	for _, u := range wire.Updates {
		if u.Kind == "comment_on_yours" && u.Event != "ben_p813 and 1 other commented on your report" {
			t.Errorf("event after two commenters = %q", u.Event)
		}
	}
}
