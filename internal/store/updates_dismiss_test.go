// updates_dismiss_test.go proves the storage of the x on a bell row (quick
// 261207-mbh, owner 2026-12-07: "both"): DismissUpdate hides one row from the
// three bell reads and marks it read, touches only the caller's own row at or
// below the shown time, and the table refuses a hidden row that is unread.
// Every person here is made up and uses example.com. The tests skip without
// DATABASE_URL.
package store_test

import (
	"context"
	"testing"
	"time"

	sqlcgen "pinalert/internal/store/sqlc"
	"pinalert/internal/testutil"
)

// dismissRows reads the account's bell list, newest first.
func dismissRows(t *testing.T, q *sqlcgen.Queries, account int64) []sqlcgen.UpdatesForAccountRow {
	t.Helper()
	rows, err := q.UpdatesForAccount(context.Background(), sqlcgen.UpdatesForAccountParams{
		AccountID: account, Since: updNow.Add(-7 * 24 * time.Hour), ModeratorEmails: []string{}, RowLimit: 50,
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
	total, err := q.CountUpdatesForAccount(ctx, sqlcgen.CountUpdatesForAccountParams{
		AccountID: account, Since: since, ModeratorEmails: []string{},
	})
	if err != nil {
		t.Fatalf("CountUpdatesForAccount: %v", err)
	}
	unread, err = q.UnreadUpdateCount(ctx, sqlcgen.UnreadUpdateCountParams{
		AccountID: account, Since: since, ModeratorEmails: []string{}, Cap: 100,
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
