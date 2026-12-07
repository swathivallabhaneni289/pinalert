// updates_comment_liked_test.go proves the storage and the read rule of the like
// bell row (quick 261207-niy, owner 2026-12-07: "there is option, they can just
// like it, so it should just say liked your comment or something"): LikeComment
// writes the one row of the comment's writer in its own statement, later likes
// raise it in place, the three bell reads show and count it only while it is
// true, it stays out of the hourly ceiling, and BellRowPeople names the likers.
// Every person is made up and uses example.com. The tests skip without
// DATABASE_URL.
package store_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	sqlcgen "pinalert/internal/store/sqlc"
	"pinalert/internal/testutil"
)

// clRig is one writer, one comment and a few people, on one report.
type clRig struct {
	pool    *pgxpool.Pool
	q       *sqlcgen.Queries
	writer  int64
	report  int64
	comment int64
}

func newCLRig(t *testing.T, tag string) *clRig {
	t.Helper()
	pool := testutil.NewTestDB(t)
	r := &clRig{pool: pool, q: sqlcgen.New(pool)}
	r.writer = testutil.SeedPerson(t, pool, "niy-"+tag+"-writer@example.com", tag+"writer", true)
	r.report = updReport(t, pool, "sess-niy-"+tag, time.Now().UTC().Add(5*time.Hour))
	r.comment = testutil.SeedComment(t, pool, testutil.CommentSeed{ReportID: r.report, AccountID: r.writer})
	return r
}

func (r *clRig) person(t *testing.T, tag, name string) int64 {
	t.Helper()
	return testutil.SeedPerson(t, r.pool, "niy-"+tag+"-"+name+"@example.com", tag+name, true)
}

// like runs LikeComment and returns how many likes it wrote.
func (r *clRig) like(t *testing.T, comment, by int64) int64 {
	t.Helper()
	n, err := r.q.LikeComment(context.Background(), sqlcgen.LikeCommentParams{CommentID: comment, AccountID: by})
	if err != nil {
		t.Fatalf("LikeComment(%d by %d): %v", comment, by, err)
	}
	return n
}

// likeRows counts the writer's like rows of one comment.
func (r *clRig) likeRows(t *testing.T, comment int64) int {
	t.Helper()
	return updCount(t, r.pool, `SELECT count(*) FROM updates WHERE kind = 'comment_liked' AND comment_id = $1`, comment)
}

// bell answers what the three bell reads say for the writer: the drawn like
// rows, the unread count and the total.
func (r *clRig) bell(t *testing.T, moderators []string) (drawn []sqlcgen.UpdatesForAccountRow, unread, total int64) {
	t.Helper()
	ctx := context.Background()
	since := time.Now().UTC().Add(-24 * time.Hour)
	// Amended 2026-12-07 (owner, quick 261207-sz9: "if they're no longer
	// available they should disappear"): the three reads take the live
	// reports behind the rows; every report here is live.
	live := dismissLive(t, r.q, r.writer, since)
	rows, err := r.q.UpdatesForAccount(ctx, sqlcgen.UpdatesForAccountParams{AccountID: r.writer, Since: since, RowLimit: 50, ModeratorEmails: moderators, LiveReportIds: live, ResolvedReportIds: []int64{}})
	if err != nil {
		t.Fatalf("UpdatesForAccount: %v", err)
	}
	for _, row := range rows {
		if row.Kind == "comment_liked" {
			drawn = append(drawn, row)
		}
	}
	unread, err = r.q.UnreadUpdateCount(ctx, sqlcgen.UnreadUpdateCountParams{AccountID: r.writer, Since: since, Cap: 99, ModeratorEmails: moderators, LiveReportIds: live, ResolvedReportIds: []int64{}})
	if err != nil {
		t.Fatalf("UnreadUpdateCount: %v", err)
	}
	total, err = r.q.CountUpdatesForAccount(ctx, sqlcgen.CountUpdatesForAccountParams{AccountID: r.writer, Since: since, ModeratorEmails: moderators, LiveReportIds: live, ResolvedReportIds: []int64{}})
	if err != nil {
		t.Fatalf("CountUpdatesForAccount: %v", err)
	}
	return drawn, unread, total
}

func TestLikeCommentRaisesOneRow(t *testing.T) {
	r := newCLRig(t, "lc")
	ctx := context.Background()
	l1 := r.person(t, "lc", "one")
	l2 := r.person(t, "lc", "two")
	l3 := r.person(t, "lc", "three")

	if got := r.like(t, r.comment, l1); got != 1 {
		t.Fatalf("first like wrote %d, want 1", got)
	}
	var id int64
	var readAt, dismissedAt *time.Time
	var actor *int64
	var reportID, commentID int64
	var createdAt time.Time
	read := func() {
		t.Helper()
		if err := r.pool.QueryRow(ctx,
			`SELECT id, report_id, comment_id, actor_id, created_at, read_at, dismissed_at FROM updates WHERE kind = 'comment_liked' AND account_id = $1`,
			r.writer).Scan(&id, &reportID, &commentID, &actor, &createdAt, &readAt, &dismissedAt); err != nil {
			t.Fatalf("reading the like row: %v", err)
		}
	}
	read()
	firstID, firstAt := id, createdAt
	if reportID != r.report || commentID != r.comment || actor != nil || readAt != nil || dismissedAt != nil {
		t.Errorf("row = report %d comment %d actor %v read %v dismissed %v; want the comment's report and comment, unread", reportID, commentID, actor, readAt, dismissedAt)
	}

	// A repeat like writes nothing and leaves the one row.
	if got := r.like(t, r.comment, l1); got != 0 {
		t.Errorf("repeat like wrote %d, want 0", got)
	}
	if n := r.likeRows(t, r.comment); n != 1 {
		t.Errorf("like rows after a repeat = %d, want 1", n)
	}

	// A later like raises the same row again: same id, newer time, unread.
	testutil.MustExec(t, r.pool, `UPDATE updates SET read_at = now() WHERE id = $1`, firstID)
	time.Sleep(20 * time.Millisecond)
	if got := r.like(t, r.comment, l2); got != 1 {
		t.Fatalf("second person's like wrote %d, want 1", got)
	}
	read()
	if id != firstID || !createdAt.After(firstAt) || readAt != nil {
		t.Errorf("after a later like: id %d (want %d), created %v (want after %v), read %v (want unread)", id, firstID, createdAt, firstAt, readAt)
	}

	// A removed row (the x) comes back on the next like.
	testutil.MustExec(t, r.pool, `UPDATE updates SET read_at = now(), dismissed_at = now() WHERE id = $1`, firstID)
	time.Sleep(20 * time.Millisecond)
	if got := r.like(t, r.comment, l3); got != 1 {
		t.Fatalf("third person's like wrote %d, want 1", got)
	}
	read()
	if id != firstID || readAt != nil || dismissedAt != nil {
		t.Errorf("after a like on a removed row: id %d, read %v, dismissed %v; want the same row, unread and shown", id, readAt, dismissedAt)
	}
	if n := r.likeRows(t, r.comment); n != 1 {
		t.Errorf("like rows at the end = %d, want exactly 1", n)
	}

	// The writes that must make no row.
	skips := []struct {
		name  string
		setup func(comment, report int64) (liker int64)
	}{
		{"the writer's own like", func(c, _ int64) int64 { return r.writer }},
		{"a liker whose username is pending", func(c, _ int64) int64 {
			p := r.person(t, "lc", "pend")
			testutil.SeedUsername(t, r.pool, p, "lcpend", "pending")
			return p
		}},
		{"a liker the writer blocked", func(c, _ int64) int64 {
			p := r.person(t, "lc", "blocked")
			testutil.SeedBlock(t, r.pool, r.writer, p)
			return p
		}},
		{"a liker who blocked the writer", func(c, _ int64) int64 {
			p := r.person(t, "lc", "blocker")
			testutil.SeedBlock(t, r.pool, p, r.writer)
			return p
		}},
		{"a liker the writer muted", func(c, _ int64) int64 {
			p := r.person(t, "lc", "muted")
			testutil.SeedMute(t, r.pool, r.writer, p)
			return p
		}},
		{"a report the writer muted", func(c, rep int64) int64 {
			testutil.MustExec(t, r.pool, `INSERT INTO report_mutes (account_id, report_id) VALUES ($1, $2)`, r.writer, rep)
			return r.person(t, "lc", "onmuted")
		}},
	}
	for i, s := range skips {
		rep := updReport(t, r.pool, fmt.Sprintf("sess-niy-lc-skip%d", i), time.Now().UTC().Add(5*time.Hour))
		c := testutil.SeedComment(t, r.pool, testutil.CommentSeed{ReportID: rep, AccountID: r.writer})
		liker := s.setup(c, rep)
		r.like(t, c, liker)
		if n := r.likeRows(t, c); n != 0 {
			t.Errorf("%s wrote %d like rows, want none", s.name, n)
		}
	}

	t.Run("a deleted writer gets no row", func(t *testing.T) {
		w2 := r.person(t, "lc", "gone")
		rep := updReport(t, r.pool, "sess-niy-lc-gone", time.Now().UTC().Add(5*time.Hour))
		c := testutil.SeedComment(t, r.pool, testutil.CommentSeed{ReportID: rep, AccountID: w2})
		testutil.MustExec(t, r.pool, `UPDATE accounts SET deleted_at = now() WHERE id = $1`, w2)
		r.like(t, c, l1)
		if n := r.likeRows(t, c); n != 0 {
			t.Errorf("rows for a deleted writer = %d, want none", n)
		}
	})
}

func TestLikeRowRule(t *testing.T) {
	r := newCLRig(t, "lr")
	liker := r.person(t, "lr", "liker")
	likerEmail := "niy-lr-liker@example.com"
	r.like(t, r.comment, liker)

	shown := func(label string, want bool) {
		t.Helper()
		drawn, unread, total := r.bell(t, nil)
		if want {
			if len(drawn) != 1 || unread != 1 || total != 1 {
				t.Errorf("%s: drawn %d, unread %d, total %d; want 1, 1, 1", label, len(drawn), unread, total)
			}
		} else if len(drawn) != 0 || unread != 0 || total != 0 {
			t.Errorf("%s: drawn %d, unread %d, total %d; want 0, 0, 0 (the number must equal the drawn rows)", label, len(drawn), unread, total)
		}
	}
	shown("after the like", true)
	drawn, _, _ := r.bell(t, nil)
	if drawn[0].CommentID == nil || *drawn[0].CommentID != r.comment || drawn[0].CommentThreadID != nil {
		t.Errorf("a top level comment's row carries comment %v and thread %v, want the comment and no thread", drawn[0].CommentID, drawn[0].CommentThreadID)
	}

	cases := []struct {
		name          string
		hide, restore string
		args          func() []any
	}{
		{"an unlike", `DELETE FROM comment_likes WHERE comment_id = $1 AND account_id = $2`, `INSERT INTO comment_likes (comment_id, account_id) VALUES ($1, $2)`, func() []any { return []any{r.comment, liker} }},
		{"the liker deleting the account", `UPDATE accounts SET deleted_at = now() WHERE id = $1`, `UPDATE accounts SET deleted_at = NULL WHERE id = $1`, func() []any { return []any{liker} }},
		{"a pending username", `UPDATE accounts SET username_screen = 'pending' WHERE id = $1`, `UPDATE accounts SET username_screen = 'clear' WHERE id = $1`, func() []any { return []any{liker} }},
		{"a block by the writer", `INSERT INTO person_blocks (blocker_id, blocked_id) VALUES ($2, $1)`, `DELETE FROM person_blocks WHERE blocker_id = $2 AND blocked_id = $1`, func() []any { return []any{liker, r.writer} }},
		{"a block of the writer", `INSERT INTO person_blocks (blocker_id, blocked_id) VALUES ($1, $2)`, `DELETE FROM person_blocks WHERE blocker_id = $1 AND blocked_id = $2`, func() []any { return []any{liker, r.writer} }},
		{"a mute of the liker", `INSERT INTO person_mutes (muter_id, muted_id) VALUES ($2, $1)`, `DELETE FROM person_mutes WHERE muter_id = $2 AND muted_id = $1`, func() []any { return []any{liker, r.writer} }},
		{"the comment deleted", `UPDATE comments SET deleted_at = now(), body = '' WHERE id = $1`, `UPDATE comments SET deleted_at = NULL, body = 'a seeded comment' WHERE id = $1`, func() []any { return []any{r.comment} }},
		{"the comment removed", `UPDATE comments SET moderation_state = 'removed' WHERE id = $1`, `UPDATE comments SET moderation_state = 'clear' WHERE id = $1`, func() []any { return []any{r.comment} }},
	}
	for _, c := range cases {
		testutil.MustExec(t, r.pool, c.hide, c.args()...)
		shown(c.name, false)
		testutil.MustExec(t, r.pool, c.restore, c.args()...)
		shown(c.name+" taken back", true)
	}

	// The comment held again for its text check hides the row too.
	testutil.MustExec(t, r.pool, `UPDATE comments SET moderation_state = 'pending', next_attempt_at = now() WHERE id = $1`, r.comment)
	shown("the comment held", false)
	testutil.MustExec(t, r.pool, `UPDATE comments SET moderation_state = 'clear', next_attempt_at = NULL WHERE id = $1`, r.comment)
	shown("the comment cleared", true)

	// A listed moderator's like is hidden by the argument and shown without it.
	testutil.MustExec(t, r.pool, `UPDATE accounts SET password_hash = '$argon2id$x' WHERE id = $1`, liker)
	if drawn, unread, total := r.bell(t, []string{likerEmail}); len(drawn) != 0 || unread != 0 || total != 0 {
		t.Errorf("a listed moderator's like: drawn %d, unread %d, total %d; want 0, 0, 0", len(drawn), unread, total)
	}
	if drawn, unread, total := r.bell(t, nil); len(drawn) != 1 || unread != 1 || total != 1 {
		t.Errorf("with no moderator list: drawn %d, unread %d, total %d; want 1, 1, 1", len(drawn), unread, total)
	}

	// The row of a reply carries the thread root.
	testutil.MustExec(t, r.pool, `UPDATE accounts SET password_hash = NULL WHERE id = $1`, liker)
	reply := testutil.SeedComment(t, r.pool, testutil.CommentSeed{ReportID: r.report, AccountID: r.writer, ParentID: r.comment})
	r.like(t, reply, liker)
	drawn, _, _ = r.bell(t, nil)
	var found bool
	for _, row := range drawn {
		if row.CommentID != nil && *row.CommentID == reply {
			found = true
			if row.CommentThreadID == nil || *row.CommentThreadID != r.comment {
				t.Errorf("a reply's like row carries thread %v, want %d", row.CommentThreadID, r.comment)
			}
		}
	}
	if !found {
		t.Errorf("the like row of the reply is not drawn")
	}
}

func TestLikeRowsStayOutOfTheCeiling(t *testing.T) {
	pool := testutil.NewTestDB(t)
	ctx := context.Background()
	q := sqlcgen.New(pool)

	a := testutil.SeedReporterAccount(t, pool, "niy-ceiling@example.com", "sess-niy-ceiling")
	r0 := updReport(t, pool, "sess-niy-ceiling", updNow.Add(5*time.Hour))
	r1 := updReport(t, pool, "sess-niy-ceiling", updNow.Add(5*time.Hour))
	for i := 0; i < updCeiling; i++ {
		c := testutil.SeedComment(t, pool, testutil.CommentSeed{ReportID: r0, AccountID: a})
		testutil.MustExec(t, pool,
			`INSERT INTO updates (account_id, report_id, comment_id, kind, created_at) VALUES ($1, $2, $3, 'comment_liked', $4)`,
			a, r0, c, updNow.Add(-time.Duration(i+1)*time.Minute))
	}
	updCursor(t, pool, a, r1, "provisional")

	if _, err := q.AdvanceCursorAndInsertUpdate(ctx, advanceArg(a, r1, "provisional", "live", "reached_live", updNow)); err != nil {
		t.Fatalf("event after %d like rows: %v", updCeiling, err)
	}
	if n := updCount(t, pool, `SELECT count(*) FROM updates WHERE account_id = $1 AND kind = 'reached_live'`, a); n != 1 {
		t.Errorf("normal rows = %d, want 1 (like rows never count toward the ceiling)", n)
	}
	if n := updCount(t, pool, `SELECT count(*) FROM updates WHERE account_id = $1 AND kind = 'more'`, a); n != 0 {
		t.Errorf("rolled up rows = %d, want none", n)
	}

	// The fading event counts the same way.
	r2 := updReport(t, pool, "sess-niy-ceiling", updNow.Add(30*time.Minute))
	updCursor(t, pool, a, r2, "live")
	if _, err := q.MarkFadingAndInsertUpdate(ctx, fadingArg(a, r2, updNow.Add(30*time.Minute), updNow)); err != nil {
		t.Fatalf("fading after like rows: %v", err)
	}
	if n := updCount(t, pool, `SELECT count(*) FROM updates WHERE account_id = $1 AND kind = 'fading'`, a); n != 1 {
		t.Errorf("fading rows = %d, want 1", n)
	}
	if n := updCount(t, pool, `SELECT count(*) FROM updates WHERE account_id = $1 AND kind = 'more'`, a); n != 0 {
		t.Errorf("rolled up rows after fading = %d, want none", n)
	}
}

func TestBellRowPeopleNamesTheLikers(t *testing.T) {
	r := newCLRig(t, "bl")
	ctx := context.Background()
	older := r.person(t, "bl", "older")
	newer := r.person(t, "bl", "newer")
	r.like(t, r.comment, older)
	time.Sleep(20 * time.Millisecond)
	r.like(t, r.comment, newer)

	var row int64
	if err := r.pool.QueryRow(ctx, `SELECT id FROM updates WHERE kind = 'comment_liked' AND account_id = $1`, r.writer).Scan(&row); err != nil {
		t.Fatalf("reading the like row: %v", err)
	}
	ask := func(mods []string) (sqlcgen.BellRowPeopleRow, bool) {
		t.Helper()
		got, err := r.q.BellRowPeople(ctx, sqlcgen.BellRowPeopleParams{AccountID: r.writer, UpdateIds: []int64{row}, ModeratorEmails: mods})
		if err != nil {
			t.Fatalf("BellRowPeople: %v", err)
		}
		if len(got) == 0 {
			return sqlcgen.BellRowPeopleRow{}, false
		}
		return got[0], true
	}
	if got, ok := ask(nil); !ok || got.Username != "blnewer" || got.People != 2 {
		t.Fatalf("answer = %+v (found %v), want blnewer and 2 people", got, ok)
	}

	// Each person who may not be named is left out of the name and the count.
	excluded := []struct {
		name string
		do   func(p int64)
		mods []string
		undo func(p int64)
	}{
		{"a pending username", func(p int64) {
			testutil.MustExec(t, r.pool, `UPDATE accounts SET username_screen = 'pending' WHERE id = $1`, p)
		}, nil, func(p int64) {
			testutil.MustExec(t, r.pool, `UPDATE accounts SET username_screen = 'clear' WHERE id = $1`, p)
		}},
		{"a deleted account", func(p int64) {
			testutil.MustExec(t, r.pool, `UPDATE accounts SET deleted_at = now() WHERE id = $1`, p)
		}, nil, func(p int64) { testutil.MustExec(t, r.pool, `UPDATE accounts SET deleted_at = NULL WHERE id = $1`, p) }},
		{"a block by the writer", func(p int64) { testutil.SeedBlock(t, r.pool, r.writer, p) }, nil,
			func(p int64) { testutil.MustExec(t, r.pool, `DELETE FROM person_blocks WHERE blocked_id = $1`, p) }},
		{"a block of the writer", func(p int64) { testutil.SeedBlock(t, r.pool, p, r.writer) }, nil,
			func(p int64) { testutil.MustExec(t, r.pool, `DELETE FROM person_blocks WHERE blocker_id = $1`, p) }},
		{"a mute by the writer", func(p int64) { testutil.SeedMute(t, r.pool, r.writer, p) }, nil,
			func(p int64) { testutil.MustExec(t, r.pool, `DELETE FROM person_mutes WHERE muted_id = $1`, p) }},
		{"a listed moderator", func(p int64) {
			testutil.MustExec(t, r.pool, `UPDATE accounts SET password_hash = '$argon2id$x' WHERE id = $1`, p)
		}, []string{"niy-bl-newer@example.com"},
			func(p int64) {
				testutil.MustExec(t, r.pool, `UPDATE accounts SET password_hash = NULL WHERE id = $1`, p)
			}},
	}
	for _, e := range excluded {
		e.do(newer)
		got, ok := ask(e.mods)
		if !ok || got.Username != "blolder" || got.People != 1 {
			t.Errorf("%s: answer = %+v (found %v), want only blolder", e.name, got, ok)
		}
		e.undo(newer)
	}

	// The writer's own like is not counted, and a deleted comment names nobody.
	testutil.MustExec(t, r.pool, `INSERT INTO comment_likes (comment_id, account_id) VALUES ($1, $2)`, r.comment, r.writer)
	if got, ok := ask(nil); !ok || got.People != 2 {
		t.Errorf("with the writer's own like: answer = %+v (found %v), want still 2 people", got, ok)
	}
	testutil.MustExec(t, r.pool, `UPDATE comments SET deleted_at = now(), body = '' WHERE id = $1`, r.comment)
	if got, ok := ask(nil); ok {
		t.Errorf("a deleted comment still names %+v", got)
	}
}
