// comments_profile_window_e2e_test.go proves quick 261124-f3c over the real
// router: the router hands the comment service the profile reports rule, so
// GET /api/reports/{id}/comments serves a report that ended 8 days ago, read
// only, while its reporter's profile is public, and answers 404 once the
// profile is private. Posting, Flag and Block stay refused there, and the list
// answers read_only (review fix). Every person is made up and
// uses example.com.
package handlers_test

import (
	"context"
	"net/http"
	"testing"

	"pinalert/internal/testutil"
)

func TestProfileWindowCommentsOverTheRouter(t *testing.T) {
	e := p812Setup(t, nil)
	ctx := context.Background()
	reporter := e.accountID(t, p812ReporterEmail)
	ann := e.accountID(t, p812AnnEmail)

	if _, err := e.pool.Exec(ctx,
		`UPDATE reports SET created_at = now() - interval '8 days 8 hours', expires_at = now() - interval '8 days' WHERE id = $1`,
		e.report); err != nil {
		t.Fatalf("moving the report 8 days back: %v", err)
	}
	testutil.SeedComment(t, e.pool, testutil.CommentSeed{ReportID: e.report, AccountID: ann, Body: "still readable"})

	// Amended 2026-12-01 (owner, quick 261201-jle): every account is public by
	// default now; only the delete scrub sets the flag false. With the flag false
	// the 7 day rule holds, as before.
	testutil.MustExec(t, e.pool, `UPDATE accounts SET profile_public = false WHERE id = $1`, reporter)
	p20Status(t, "list on a profile that is not public", p812Send(t, e.ben, http.MethodGet, e.commentsURL(e.report), ""), http.StatusNotFound)

	if _, err := e.pool.Exec(ctx,
		`UPDATE accounts SET profile_public = true, profile_public_at = now() WHERE id = $1`, reporter); err != nil {
		t.Fatalf("switching the reporter's profile on: %v", err)
	}
	list := e.list(t, e.ben, e.report)
	if list.CommentsOpen {
		t.Error("comments_open = true on a report that ended 8 days ago, want false")
	}
	if len(list.Comments) != 1 || list.Comments[0].Words != "still readable" || list.CommentCount != 1 {
		t.Fatalf("list = %+v, want the one comment", list)
	}
	p20Status(t, "post at day 8", e.post(t, e.ben, e.report, "a new comment", 0), http.StatusNotFound)
	p20Status(t, "like at day 8", e.act(t, e.ben, list.Comments[0].ID, "like"), http.StatusNotFound)
	// Review fix: the list says read_only, and Flag and Block are refused at
	// day 8, so the page offers neither.
	if !list.ReadOnly {
		t.Error("read_only = false on a report that ended 8 days ago, want true")
	}
	p20Status(t, "flag at day 8", e.flag(t, e.ben, list.Comments[0].ID, `{"reasons":["spam"]}`), http.StatusNotFound)
	p20Status(t, "block the author at day 8", e.act(t, e.ben, list.Comments[0].ID, "block-author"), http.StatusNotFound)

	if _, err := e.pool.Exec(ctx, `UPDATE accounts SET profile_public = false WHERE id = $1`, reporter); err != nil {
		t.Fatalf("switching the reporter's profile off: %v", err)
	}
	p20Status(t, "list after the profile went private", p812Send(t, e.ben, http.MethodGet, e.commentsURL(e.report), ""), http.StatusNotFound)
}
