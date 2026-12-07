// updates_named_rows_test.go proves, over the real router and a real Postgres,
// that the bell row of a comment names the commenter (quick 261207-niy, owner
// 2026-12-07: "maybe say this user commented. like how Instagram deals with
// these"): GET /api/updates, its screen reader label and the My activity part.
// Every person is made up and uses example.com.
package handlers_test

import (
	"strings"
	"testing"
)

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
