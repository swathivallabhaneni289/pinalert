// updates_dismiss_test.go proves the storage of the x on a bell row (quick
// 261207-mbh, owner 2026-12-07: "both"): DismissUpdate hides one row from the
// three bell reads and marks it read, touches only the caller's own row at or
// below the shown time, and the table refuses a hidden row that is unread.
// Every person here is made up and uses example.com. The tests skip without
// DATABASE_URL.
package store_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	sqlcgen "pinalert/internal/store/sqlc"
	"pinalert/internal/testutil"
)

// dismissLive is what List works out for these tests: the reports behind the
// account's rows, all clear, unvoted and unexpired at updNow, so each one is
// live.
//
// Amended 2026-12-07 (owner: "i think the notifications if they're no longer
// available they should disappear", quick 261207-sz9): the three reads show a
// report row only when the caller names its report live, so these tests ask the
// candidate read for the list, as List does.
func dismissLive(t *testing.T, q *sqlcgen.Queries, account int64, since time.Time) []int64 {
	t.Helper()
	live, err := q.BellReportsToCheck(context.Background(), sqlcgen.BellReportsToCheckParams{
		AccountID: account, Since: since, Now: updNow, RowCap: 200,
	})
	if err != nil {
		t.Fatalf("BellReportsToCheck: %v", err)
	}
	if live == nil {
		live = []int64{}
	}
	return live
}

// dismissRows reads the account's bell list, newest first.
func dismissRows(t *testing.T, q *sqlcgen.Queries, account int64) []sqlcgen.UpdatesForAccountRow {
	t.Helper()
	since := updNow.Add(-7 * 24 * time.Hour)
	rows, err := q.UpdatesForAccount(context.Background(), sqlcgen.UpdatesForAccountParams{
		AccountID: account, Since: since, ModeratorEmails: []string{}, RowLimit: 50,
		LiveReportIds: dismissLive(t, q, account, since), ResolvedReportIds: []int64{},
	})
	if err != nil {
		t.Fatalf("UpdatesForAccount: %v", err)
	}
	return rows
}

func dismissCounts(t *testing.T, q *sqlcgen.Queries, account int64) (total, unread int64) {
	t.Helper()
	ctx := context.Background()
	since := updNow.Add(-7 * 24 * time.Hour)
	live := dismissLive(t, q, account, since)
	total, err := q.CountUpdatesForAccount(ctx, sqlcgen.CountUpdatesForAccountParams{
		AccountID: account, Since: since, ModeratorEmails: []string{},
		LiveReportIds: live, ResolvedReportIds: []int64{},
	})
	if err != nil {
		t.Fatalf("CountUpdatesForAccount: %v", err)
	}
	unread, err = q.UnreadUpdateCount(ctx, sqlcgen.UnreadUpdateCountParams{
		AccountID: account, Since: since, ModeratorEmails: []string{}, Cap: 100,
		LiveReportIds: live, ResolvedReportIds: []int64{},
	})
	if err != nil {
		t.Fatalf("UnreadUpdateCount: %v", err)
	}
	return total, unread
}

func TestDismissUpdateHidesOneRow(t *testing.T) {
	pool := testutil.NewTestDB(t)
	ctx := context.Background()
	q := sqlcgen.New(pool)

	a := testutil.SeedReporterAccount(t, pool, "mbh-a@example.com", "sess-mbh-a")
	r := updReport(t, pool, "sess-mbh-a", updNow.Add(5*time.Hour))
	for i := 0; i < 3; i++ {
		updRow(t, pool, a, r, "hidden", updNow.Add(-time.Duration(3-i)*time.Minute))
	}
	rows := dismissRows(t, q, a)
	if len(rows) != 3 {
		t.Fatalf("seeded rows = %d, want 3", len(rows))
	}
	// Newest first, so rows[1] is the middle one.
	middle := rows[1]

	n, err := q.DismissUpdate(ctx, sqlcgen.DismissUpdateParams{
		Now: updNow, AccountID: a, ID: middle.ID, ShownAt: middle.CreatedAt,
	})
	if err != nil || n != 1 {
		t.Fatalf("DismissUpdate = %d, %v; want 1, nil", n, err)
	}

	left := dismissRows(t, q, a)
	if len(left) != 2 {
		t.Fatalf("rows after the dismissal = %d, want 2", len(left))
	}
	for _, row := range left {
		if row.ID == middle.ID {
			t.Errorf("the dismissed row %d still shows", middle.ID)
		}
	}
	total, unread := dismissCounts(t, q, a)
	if total != 2 || unread != 2 {
		t.Errorf("total %d, unread %d; want 2, 2", total, unread)
	}

	var readAt, dismissedAt *time.Time
	if err := pool.QueryRow(ctx, `SELECT read_at, dismissed_at FROM updates WHERE id = $1`, middle.ID).Scan(&readAt, &dismissedAt); err != nil {
		t.Fatalf("reading the row: %v", err)
	}
	if readAt == nil || dismissedAt == nil {
		t.Errorf("read_at = %v, dismissed_at = %v; both should be set", readAt, dismissedAt)
	}

	// A read mark up to the newest id leaves the dismissed row's times alone.
	if _, err := q.MarkUpdatesRead(ctx, sqlcgen.MarkUpdatesReadParams{Now: updNow.Add(time.Hour), AccountID: a, UpTo: rows[0].ID}); err != nil {
		t.Fatalf("MarkUpdatesRead: %v", err)
	}
	var readAfter *time.Time
	if err := pool.QueryRow(ctx, `SELECT read_at FROM updates WHERE id = $1`, middle.ID).Scan(&readAfter); err != nil {
		t.Fatalf("reading the row: %v", err)
	}
	if readAfter == nil || !readAfter.Equal(*readAt) {
		t.Errorf("read_at moved from %v to %v; the read mark must not touch a dismissed row", readAt, readAfter)
	}

	// A second call changes nothing.
	n, err = q.DismissUpdate(ctx, sqlcgen.DismissUpdateParams{
		Now: updNow, AccountID: a, ID: middle.ID, ShownAt: middle.CreatedAt,
	})
	if err != nil || n != 0 {
		t.Errorf("repeat DismissUpdate = %d, %v; want 0, nil", n, err)
	}
}

func TestDismissUpdateScopedAndStale(t *testing.T) {
	pool := testutil.NewTestDB(t)
	ctx := context.Background()
	q := sqlcgen.New(pool)

	a := testutil.SeedReporterAccount(t, pool, "mbh-scope-a@example.com", "sess-mbh-scope-a")
	b := testutil.SeedReporterAccount(t, pool, "mbh-scope-b@example.com")
	r := updReport(t, pool, "sess-mbh-scope-a", updNow.Add(5*time.Hour))
	updRow(t, pool, a, r, "hidden", updNow.Add(-time.Minute))
	row := dismissRows(t, q, a)[0]

	// Another account's call for this id changes nothing.
	n, err := q.DismissUpdate(ctx, sqlcgen.DismissUpdateParams{Now: updNow, AccountID: b, ID: row.ID, ShownAt: row.CreatedAt})
	if err != nil || n != 0 {
		t.Fatalf("another account's DismissUpdate = %d, %v; want 0, nil", n, err)
	}
	if got := dismissRows(t, q, a); len(got) != 1 {
		t.Fatalf("the owner's rows after a foreign call = %d, want 1", len(got))
	}

	// A shown time one microsecond before the stored one is the row raised
	// again in place: it is left.
	n, err = q.DismissUpdate(ctx, sqlcgen.DismissUpdateParams{
		Now: updNow, AccountID: a, ID: row.ID, ShownAt: row.CreatedAt.Add(-time.Microsecond),
	})
	if err != nil || n != 0 {
		t.Fatalf("stale DismissUpdate = %d, %v; want 0, nil", n, err)
	}
	if got := dismissRows(t, q, a); len(got) != 1 {
		t.Fatalf("rows after a stale call = %d, want 1", len(got))
	}

	// A missing id changes nothing and is not an error.
	n, err = q.DismissUpdate(ctx, sqlcgen.DismissUpdateParams{Now: updNow, AccountID: a, ID: row.ID + 1000, ShownAt: row.CreatedAt})
	if err != nil || n != 0 {
		t.Errorf("missing id DismissUpdate = %d, %v; want 0, nil", n, err)
	}
}

func TestDismissedRowShape(t *testing.T) {
	pool := testutil.NewTestDB(t)
	ctx := context.Background()

	a := testutil.SeedReporterAccount(t, pool, "mbh-shape@example.com", "sess-mbh-shape")
	r := updReport(t, pool, "sess-mbh-shape", updNow.Add(5*time.Hour))
	updRow(t, pool, a, r, "hidden", updNow.Add(-time.Minute))

	// A hidden row that is unread breaks updates_dismissed_is_read.
	_, err := pool.Exec(ctx, `UPDATE updates SET dismissed_at = $1 WHERE account_id = $2`, updNow, a)
	if code := pgCode(err); code != "23514" {
		t.Errorf("hiding an unread row: SQLSTATE %q (err %v), want 23514", code, err)
	}
	// Hiding it together with a read time is allowed.
	if _, err := pool.Exec(ctx, `UPDATE updates SET dismissed_at = $1, read_at = $1 WHERE account_id = $2`, updNow, a); err != nil {
		t.Errorf("hiding a read row: %v", err)
	}
	// Putting the read time back without clearing the hide fails loudly.
	_, err = pool.Exec(ctx, `UPDATE updates SET read_at = NULL WHERE account_id = $1`, a)
	if code := pgCode(err); code != "23514" {
		t.Errorf("raising a hidden row without clearing the hide: SQLSTATE %q (err %v), want 23514", code, err)
	}
}

// mbhShown reads the stored created_at of one row, the value the list would
// send back.
func mbhShown(t *testing.T, pool *pgxpool.Pool, id int64) time.Time {
	t.Helper()
	var at time.Time
	if err := pool.QueryRow(context.Background(), `SELECT created_at FROM updates WHERE id = $1`, id).Scan(&at); err != nil {
		t.Fatalf("reading created_at of %d: %v", id, err)
	}
	return at
}

// mbhDismiss removes one row the way the x does and requires that it changed
// and that the row left the list.
func mbhDismiss(t *testing.T, q *sqlcgen.Queries, pool *pgxpool.Pool, account, id int64) {
	t.Helper()
	n, err := q.DismissUpdate(context.Background(), sqlcgen.DismissUpdateParams{
		Now: updNow, AccountID: account, ID: id, ShownAt: mbhShown(t, pool, id),
	})
	if err != nil || n != 1 {
		t.Fatalf("DismissUpdate(%d) = %d, %v; want 1, nil", id, n, err)
	}
	for _, row := range dismissRows(t, q, account) {
		if row.ID == id {
			t.Fatalf("row %d still shows after the dismissal", id)
		}
	}
}

// mbhWantShown requires that row id shows in the bell again, unread, counted
// in the number, with dismissed_at empty.
func mbhWantShown(t *testing.T, q *sqlcgen.Queries, pool *pgxpool.Pool, account, id int64) {
	t.Helper()
	found := false
	for _, row := range dismissRows(t, q, account) {
		if row.ID == id {
			found = true
			if row.ReadAt.Valid {
				t.Errorf("row %d came back read", id)
			}
		}
	}
	if !found {
		t.Fatalf("row %d does not show after being raised again", id)
	}
	if _, unread := dismissCounts(t, q, account); unread != 1 {
		t.Errorf("unread = %d, want 1", unread)
	}
	var dismissed *time.Time
	if err := pool.QueryRow(context.Background(), `SELECT dismissed_at FROM updates WHERE id = $1`, id).Scan(&dismissed); err != nil {
		t.Fatalf("reading dismissed_at: %v", err)
	}
	if dismissed != nil {
		t.Errorf("dismissed_at = %v after the re-raise, want empty", dismissed)
	}
}

// mbhOneID reads the one row of a kind for an account.
func mbhOneID(t *testing.T, pool *pgxpool.Pool, account int64, kind string) int64 {
	t.Helper()
	var id int64
	if err := pool.QueryRow(context.Background(), `SELECT id FROM updates WHERE account_id = $1 AND kind = $2`, account, kind).Scan(&id); err != nil {
		t.Fatalf("reading the %s row: %v", kind, err)
	}
	return id
}

// TestReRaiseBringsADismissedRowBack pins every statement that raises a row in
// place (design call 5): a row the reader removed shows again, unread, when
// that statement raises it, and the table check never trips.
func TestReRaiseBringsADismissedRowBack(t *testing.T) {
	ctx := context.Background()

	t.Run("FollowAccount after an unfollow", func(t *testing.T) {
		pool := testutil.NewTestDB(t)
		q := sqlcgen.New(pool)
		a := testutil.SeedPerson(t, pool, "mbh-rf-a@example.com", "mbhfollower", true)
		b := testutil.SeedPerson(t, pool, "mbh-rf-b@example.com", "mbhfollowed", true)
		if n, err := q.FollowAccount(ctx, sqlcgen.FollowAccountParams{FollowerID: a, FolloweeID: b, Now: updNow}); err != nil || n != 1 {
			t.Fatalf("follow: %d, %v", n, err)
		}
		row := dismissRows(t, q, b)[0]
		mbhDismiss(t, q, pool, b, row.ID)
		if _, err := q.EndFollowPair(ctx, sqlcgen.EndFollowPairParams{Now: updNow.Add(time.Minute), Reason: "unfollowed", FollowerID: a, FolloweeID: b}); err != nil {
			t.Fatalf("unfollow: %v", err)
		}
		if n, err := q.FollowAccount(ctx, sqlcgen.FollowAccountParams{FollowerID: a, FolloweeID: b, Now: updNow.Add(2 * time.Minute)}); err != nil || n != 1 {
			t.Fatalf("follow again: %d, %v", n, err)
		}
		mbhWantShown(t, q, pool, b, row.ID)
	})

	t.Run("MarkFadingAndInsertUpdate refreshes the fading row", func(t *testing.T) {
		pool := testutil.NewTestDB(t)
		q := sqlcgen.New(pool)
		a := testutil.SeedReporterAccount(t, pool, "mbh-rf-fading@example.com", "sess-mbh-rf-fading")
		r := updReport(t, pool, "sess-mbh-rf-fading", updNow.Add(30*time.Minute))
		updCursor(t, pool, a, r, "live")
		id, err := q.MarkFadingAndInsertUpdate(ctx, fadingArg(a, r, updNow.Add(30*time.Minute), updNow))
		if err != nil {
			t.Fatalf("first fading: %v", err)
		}
		mbhDismiss(t, q, pool, a, id)
		later := updNow.Add(3*time.Hour + 30*time.Minute)
		again, err := q.MarkFadingAndInsertUpdate(ctx, fadingArg(a, r, updNow.Add(4*time.Hour), later))
		if err != nil || again != id {
			t.Fatalf("second fading = %d, %v; want the same row %d", again, err, id)
		}
		mbhWantShown(t, q, pool, a, id)
	})

	t.Run("AdvanceCursorAndInsertUpdate rolled up row", func(t *testing.T) {
		pool := testutil.NewTestDB(t)
		q := sqlcgen.New(pool)
		a := testutil.SeedReporterAccount(t, pool, "mbh-rf-more@example.com", "sess-mbh-rf-more")
		r0 := updReport(t, pool, "sess-mbh-rf-more", updNow.Add(5*time.Hour))
		r1 := updReport(t, pool, "sess-mbh-rf-more", updNow.Add(5*time.Hour))
		r2 := updReport(t, pool, "sess-mbh-rf-more", updNow.Add(5*time.Hour))
		for i := 0; i < updCeiling; i++ {
			updRow(t, pool, a, r0, "hidden", updNow.Add(-time.Duration(i+1)*time.Minute))
		}
		// The ten ceiling rows are read, so only the rolled up row can be unread.
		testutil.MustExec(t, pool, `UPDATE updates SET read_at = $2 WHERE account_id = $1`, a, updNow)
		updCursor(t, pool, a, r1, "provisional")
		updCursor(t, pool, a, r2, "provisional")
		id, err := q.AdvanceCursorAndInsertUpdate(ctx, advanceArg(a, r1, "provisional", "live", "reached_live", updNow))
		if err != nil {
			t.Fatalf("first event over the ceiling: %v", err)
		}
		mbhDismiss(t, q, pool, a, id)
		again, err := q.AdvanceCursorAndInsertUpdate(ctx, advanceArg(a, r2, "provisional", "live", "reached_live", updNow.Add(time.Minute)))
		if err != nil || again != id {
			t.Fatalf("second event over the ceiling = %d, %v; want the same rolled up row %d", again, err, id)
		}
		mbhWantShown(t, q, pool, a, id)
	})

	t.Run("MarkFadingAndInsertUpdate rolled up row", func(t *testing.T) {
		pool := testutil.NewTestDB(t)
		q := sqlcgen.New(pool)
		a := testutil.SeedReporterAccount(t, pool, "mbh-rf-fmore@example.com", "sess-mbh-rf-fmore")
		r0 := updReport(t, pool, "sess-mbh-rf-fmore", updNow.Add(5*time.Hour))
		r1 := updReport(t, pool, "sess-mbh-rf-fmore", updNow.Add(30*time.Minute))
		r2 := updReport(t, pool, "sess-mbh-rf-fmore", updNow.Add(30*time.Minute))
		for i := 0; i < updCeiling; i++ {
			updRow(t, pool, a, r0, "hidden", updNow.Add(-time.Duration(i+1)*time.Minute))
		}
		testutil.MustExec(t, pool, `UPDATE updates SET read_at = $2 WHERE account_id = $1`, a, updNow)
		updCursor(t, pool, a, r1, "live")
		updCursor(t, pool, a, r2, "live")
		id, err := q.MarkFadingAndInsertUpdate(ctx, fadingArg(a, r1, updNow.Add(30*time.Minute), updNow))
		if err != nil {
			t.Fatalf("first fading over the ceiling: %v", err)
		}
		mbhDismiss(t, q, pool, a, id)
		again, err := q.MarkFadingAndInsertUpdate(ctx, fadingArg(a, r2, updNow.Add(30*time.Minute), updNow.Add(time.Minute)))
		if err != nil || again != id {
			t.Fatalf("second fading over the ceiling = %d, %v; want the same rolled up row %d", again, err, id)
		}
		mbhWantShown(t, q, pool, a, id)
	})

	t.Run("InsertOwnReportUpdate", func(t *testing.T) {
		r := newKn7Rig(t)
		if _, err := r.q.InsertOwnReportUpdate(ctx, sqlcgen.InsertOwnReportUpdateParams{ReportID: r.report, Kind: "own_looked_at"}); err != nil {
			t.Fatalf("first own row: %v", err)
		}
		id := mbhOneID(t, r.pool, r.author, "own_looked_at")
		mbhDismiss(t, r.q, r.pool, r.author, id)
		if _, err := r.q.InsertOwnReportUpdate(ctx, sqlcgen.InsertOwnReportUpdateParams{ReportID: r.report, Kind: "own_looked_at"}); err != nil {
			t.Fatalf("second own row: %v", err)
		}
		fresh := mbhOneID(t, r.pool, r.author, "own_looked_at")
		if fresh <= id {
			t.Errorf("the raised own row kept id %d, want a fresh one", id)
		}
		mbhWantShown(t, r.q, r.pool, r.author, fresh)
	})

	t.Run("InsertOwnCommentUpdate", func(t *testing.T) {
		r := newKn7Rig(t)
		writer := testutil.SeedReporterAccount(t, r.pool, "mbh-rf-writer@example.com")
		comment := r.kn7Comment(t, r.report, writer)
		if n, err := r.q.InsertOwnCommentUpdate(ctx, sqlcgen.InsertOwnCommentUpdateParams{Kind: "own_comment_kept", CommentID: comment}); err != nil || n != 1 {
			t.Fatalf("first comment row: %d, %v", n, err)
		}
		id := mbhOneID(t, r.pool, writer, "own_comment_kept")
		mbhDismiss(t, r.q, r.pool, writer, id)
		if n, err := r.q.InsertOwnCommentUpdate(ctx, sqlcgen.InsertOwnCommentUpdateParams{Kind: "own_comment_kept", CommentID: comment}); err != nil || n != 1 {
			t.Fatalf("second comment row: %d, %v", n, err)
		}
		mbhWantShown(t, r.q, r.pool, writer, mbhOneID(t, r.pool, writer, "own_comment_kept"))
	})

	t.Run("FinishCheckAndSetState with an own kind", func(t *testing.T) {
		r := newKn7Rig(t)
		// The report waits for its text check; finishing it writes own_shown.
		testutil.MustExec(t, r.pool, `UPDATE reports SET moderation_state = 'pending' WHERE id = $1`, r.report)
		if err := r.q.InsertModerationCheck(ctx, sqlcgen.InsertModerationCheckParams{
			ReportID: r.report, Status: "pending", NextAttemptAt: updNow.Add(-time.Minute),
		}); err != nil {
			t.Fatalf("pending check: %v", err)
		}
		kind := "own_shown"
		finish := func() {
			t.Helper()
			if err := r.q.FinishCheckAndSetState(ctx, sqlcgen.FinishCheckAndSetStateParams{
				ModerationState: "clear", Verdict: "pass", ReportID: r.report, OwnKind: &kind,
			}); err != nil {
				t.Fatalf("FinishCheckAndSetState: %v", err)
			}
		}
		finish()
		id := mbhOneID(t, r.pool, r.author, "own_shown")
		mbhDismiss(t, r.q, r.pool, r.author, id)
		// A later check of the same report is finished again.
		testutil.MustExec(t, r.pool, `UPDATE reports SET moderation_state = 'pending' WHERE id = $1`, r.report)
		testutil.MustExec(t, r.pool, `UPDATE moderation_checks SET status = 'pending', lease_until = NULL WHERE report_id = $1`, r.report)
		finish()
		mbhWantShown(t, r.q, r.pool, r.author, mbhOneID(t, r.pool, r.author, "own_shown"))
	})
}

// TestDismissedMoreRowRestartsItsCount: a rolled up row the reader removed
// restarts at 1 when it is raised again, so it never says the old total; a
// row that was never removed keeps counting up.
func TestDismissedMoreRowRestartsItsCount(t *testing.T) {
	pool := testutil.NewTestDB(t)
	ctx := context.Background()
	q := sqlcgen.New(pool)

	a := testutil.SeedReporterAccount(t, pool, "mbh-more@example.com", "sess-mbh-more")
	r0 := updReport(t, pool, "sess-mbh-more", updNow.Add(5*time.Hour))
	reports := make([]int64, 4)
	for i := range reports {
		reports[i] = updReport(t, pool, "sess-mbh-more", updNow.Add(5*time.Hour))
		updCursor(t, pool, a, reports[i], "provisional")
	}
	for i := 0; i < updCeiling; i++ {
		updRow(t, pool, a, r0, "hidden", updNow.Add(-time.Duration(i+1)*time.Minute))
	}
	moreCount := func() int {
		t.Helper()
		return updCount(t, pool, `SELECT more_count FROM updates WHERE account_id = $1 AND kind = 'more'`, a)
	}

	id, err := q.AdvanceCursorAndInsertUpdate(ctx, advanceArg(a, reports[0], "provisional", "live", "reached_live", updNow))
	if err != nil {
		t.Fatalf("event 1: %v", err)
	}
	if _, err := q.AdvanceCursorAndInsertUpdate(ctx, advanceArg(a, reports[1], "provisional", "live", "reached_live", updNow.Add(time.Minute))); err != nil {
		t.Fatalf("event 2: %v", err)
	}
	if got := moreCount(); got != 2 {
		t.Fatalf("never removed: more_count = %d, want 2 (it keeps counting)", got)
	}

	mbhDismiss(t, q, pool, a, id)
	if _, err := q.AdvanceCursorAndInsertUpdate(ctx, advanceArg(a, reports[2], "provisional", "live", "reached_live", updNow.Add(2*time.Minute))); err != nil {
		t.Fatalf("event 3: %v", err)
	}
	if got := moreCount(); got != 1 {
		t.Errorf("after a removal: more_count = %d, want 1 (And 1 more change, not the old total)", got)
	}
	if _, err := q.AdvanceCursorAndInsertUpdate(ctx, advanceArg(a, reports[3], "provisional", "live", "reached_live", updNow.Add(3*time.Minute))); err != nil {
		t.Fatalf("event 4: %v", err)
	}
	if got := moreCount(); got != 2 {
		t.Errorf("after the restart: more_count = %d, want 2 (it counts up again)", got)
	}
}

// TestDismissedCommentRowLetsTheNextCommentIn: a comment row the reader
// removed is read, so it leaves uq_updates_comment_unread and the next
// comment writes a fresh unread row.
func TestDismissedCommentRowLetsTheNextCommentIn(t *testing.T) {
	pool := testutil.NewTestDB(t)
	ctx := context.Background()
	q := sqlcgen.New(pool)

	owner := testutil.SeedReporterAccount(t, pool, "mbh-cm-owner@example.com", "sess-mbh-cm")
	commenter := testutil.SeedReporterAccount(t, pool, "mbh-cm-commenter@example.com")
	r := updReport(t, pool, "sess-mbh-cm", updNow.Add(5*time.Hour))

	write := func() int64 {
		t.Helper()
		n, err := q.InsertCommentUpdate(ctx, sqlcgen.InsertCommentUpdateParams{
			ReportID: r, Kind: "comment_on_yours", RecipientAccountID: owner, CommenterAccountID: commenter,
		})
		if err != nil {
			t.Fatalf("InsertCommentUpdate: %v", err)
		}
		return n
	}
	if n := write(); n != 1 {
		t.Fatalf("first comment row = %d, want 1", n)
	}
	if n := write(); n != 0 {
		t.Fatalf("a second comment while the first is unread = %d, want 0 (the unread index)", n)
	}
	row := dismissRows(t, q, owner)[0]
	mbhDismiss(t, q, pool, owner, row.ID)
	if n := write(); n != 1 {
		t.Fatalf("a comment after the removal = %d, want 1 (the removed row left the unread index)", n)
	}
	rows := dismissRows(t, q, owner)
	if len(rows) != 1 || rows[0].ID == row.ID || rows[0].ReadAt.Valid {
		t.Errorf("rows = %+v, want one fresh unread comment row", rows)
	}
}

// TestClearUpdatesBounds: ClearUpdates hides the caller's rows at or below both
// bounds, including rows older than the ten a list draws, and leaves a row
// with a higher id, a row raised in place after the list was drawn (old id,
// newer created_at) and everything of another account.
func TestClearUpdatesBounds(t *testing.T) {
	pool := testutil.NewTestDB(t)
	ctx := context.Background()
	q := sqlcgen.New(pool)

	a := testutil.SeedReporterAccount(t, pool, "mbh-clear-a@example.com", "sess-mbh-clear")
	b := testutil.SeedReporterAccount(t, pool, "mbh-clear-b@example.com")
	r := updReport(t, pool, "sess-mbh-clear", updNow.Add(5*time.Hour))

	// Five rows for a, oldest first by id: 0 is older than what the list drew,
	// 1 is raised in place after the list was drawn (old id, newer created_at,
	// set below), 2 is the newest drawn row (the shown_at bound), 3 and 4
	// arrived after the list was drawn (higher ids).
	for i := 0; i < 5; i++ {
		updRow(t, pool, a, r, "hidden", updNow.Add(-time.Duration(10-i)*time.Minute))
	}
	updRow(t, pool, b, r, "hidden", updNow.Add(-time.Minute))
	var ids []int64
	rs, err := pool.Query(ctx, `SELECT id FROM updates WHERE account_id = $1 ORDER BY id`, a)
	if err != nil {
		t.Fatalf("listing ids: %v", err)
	}
	for rs.Next() {
		var id int64
		if err := rs.Scan(&id); err != nil {
			t.Fatalf("scanning id: %v", err)
		}
		ids = append(ids, id)
	}
	rs.Close()
	if len(ids) != 5 {
		t.Fatalf("seeded %d rows, want 5", len(ids))
	}
	shownAt := mbhShown(t, pool, ids[2])
	upTo := ids[2]
	// Row 1 is raised in place: it keeps its id and gets a newer created_at.
	testutil.MustExec(t, pool, `UPDATE updates SET created_at = $2 WHERE id = $1`, ids[1], shownAt.Add(time.Minute))

	n, err := q.ClearUpdates(ctx, sqlcgen.ClearUpdatesParams{Now: updNow, AccountID: a, UpTo: upTo, ShownAt: shownAt})
	if err != nil {
		t.Fatalf("ClearUpdates: %v", err)
	}
	// Rows 0 and 2 are inside both bounds. Row 1 was raised in place (newer
	// created_at) and rows 3 and 4 have higher ids.
	if n != 2 {
		t.Errorf("ClearUpdates changed %d rows, want 2", n)
	}
	left := map[int64]bool{}
	for _, row := range dismissRows(t, q, a) {
		left[row.ID] = true
	}
	for i, want := range []bool{false, true, false, true, true} {
		if left[ids[i]] != want {
			t.Errorf("row %d shows = %v, want %v", i, left[ids[i]], want)
		}
	}
	if rows := dismissRows(t, q, b); len(rows) != 1 {
		t.Errorf("another account's rows = %d, want 1 (untouched)", len(rows))
	}
	// The cleared rows are read; the unread number counts what is left.
	if _, unread := dismissCounts(t, q, a); unread != 3 {
		t.Errorf("unread = %d, want 3", unread)
	}
	// A repeat changes nothing.
	if n, err := q.ClearUpdates(ctx, sqlcgen.ClearUpdatesParams{Now: updNow, AccountID: a, UpTo: upTo, ShownAt: shownAt}); err != nil || n != 0 {
		t.Errorf("repeat ClearUpdates = %d, %v; want 0, nil", n, err)
	}
	// Another account's clear with the same bounds changes nothing of a's.
	if n, err := q.ClearUpdates(ctx, sqlcgen.ClearUpdatesParams{Now: updNow, AccountID: b + 1000, UpTo: ids[4], ShownAt: shownAt.Add(time.Hour)}); err != nil || n != 0 {
		t.Errorf("a stranger's ClearUpdates = %d, %v; want 0, nil", n, err)
	}
}

// TestDismissedFirstAlertStaysGone: a reliable_nearby row the reader removed
// never comes back, because nothing raises it again and the first alert index
// still sees it.
func TestDismissedFirstAlertStaysGone(t *testing.T) {
	pool := testutil.NewTestDB(t)
	ctx := context.Background()
	q := sqlcgen.New(pool)

	recipient := testutil.SeedReporterAccount(t, pool, "mbh-fa-recipient@example.com")
	testutil.SeedReporterAccount(t, pool, "mbh-fa-reporter@example.com", "sess-mbh-fa")
	r := updReport(t, pool, "sess-mbh-fa", updNow.Add(5*time.Hour))
	arg := func(now time.Time) sqlcgen.InsertReliableAlertParams {
		return sqlcgen.InsertReliableAlertParams{
			AccountID: recipient, ReportID: r, Now: now, HourEdge: now.Add(-time.Hour), Ceiling: updCeiling, State: "provisional",
		}
	}
	id, err := q.InsertReliableAlert(ctx, arg(updNow))
	if err != nil {
		t.Fatalf("first alert: %v", err)
	}
	mbhDismiss(t, q, pool, recipient, id)
	if _, err := q.InsertReliableAlert(ctx, arg(updNow.Add(time.Minute))); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("the same alert after a removal: want pgx.ErrNoRows, got %v", err)
	}
	if rows := dismissRows(t, q, recipient); len(rows) != 0 {
		t.Errorf("rows after the removal and a repeat = %d, want 0", len(rows))
	}
}
