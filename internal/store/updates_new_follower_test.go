// updates_new_follower_test.go proves the storage of the follower bell row (quick
// 261207-imq, owner 2026-12-07: "yes add it, bell only"): FollowAccount writes
// the row in its own statement, once per pair, and the updates table refuses
// a row of the wrong shape. Every person here is made up and uses example.com.
// The tests skip without DATABASE_URL.
package store_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	sqlcgen "pinalert/internal/store/sqlc"
	"pinalert/internal/testutil"
)

func TestFollowAccountWritesOneNewFollowerRow(t *testing.T) {
	pool := testutil.NewTestDB(t)
	ctx := context.Background()
	q := sqlcgen.New(pool)

	a := testutil.SeedPerson(t, pool, "imq-a@example.com", "testingg", true)
	b := testutil.SeedPerson(t, pool, "imq-b@example.com", "bellperson", true)

	rowFor := func() (n int, id int64) {
		t.Helper()
		if err := pool.QueryRow(ctx,
			`SELECT count(*), COALESCE(max(id), 0) FROM updates WHERE account_id = $1 AND actor_id = $2 AND kind = 'new_follower'`,
			b, a).Scan(&n, &id); err != nil {
			t.Fatalf("reading the follower row: %v", err)
		}
		return n, id
	}

	got, err := q.FollowAccount(ctx, sqlcgen.FollowAccountParams{FollowerID: a, FolloweeID: b, Now: updNow})
	if err != nil || got != 1 {
		t.Fatalf("first follow = %d, %v; want 1, nil", got, err)
	}
	n, firstID := rowFor()
	if n != 1 {
		t.Fatalf("follower rows after the first follow = %d, want 1", n)
	}
	var readAt *time.Time
	var reportID *int64
	if err := pool.QueryRow(ctx, `SELECT read_at, report_id FROM updates WHERE id = $1`, firstID).Scan(&readAt, &reportID); err != nil {
		t.Fatalf("reading the row: %v", err)
	}
	if readAt != nil || reportID != nil {
		t.Errorf("row read_at = %v, report_id = %v; want unread and no report", readAt, reportID)
	}

	// A repeat writes nothing: no follow row, no second bell row.
	got, err = q.FollowAccount(ctx, sqlcgen.FollowAccountParams{FollowerID: a, FolloweeID: b, Now: updNow.Add(time.Minute)})
	if err != nil || got != 0 {
		t.Fatalf("repeat follow = %d, %v; want 0, nil", got, err)
	}
	if n, id := rowFor(); n != 1 || id != firstID {
		t.Errorf("after a repeat: %d rows, id %d; want 1 row, id %d", n, id, firstID)
	}

	// The reader looked at it, then the pair ends and starts again: the row
	// stays one. Amended 2026-12-07 (owner: "it's saying 12 minutes ago when I
	// click the follow"): it comes back new, with the time of the new follow.
	testutil.MustExec(t, pool, `UPDATE updates SET read_at = $2 WHERE id = $1`, firstID, updNow)
	if ended, err := q.EndFollowPair(ctx, sqlcgen.EndFollowPairParams{Now: updNow.Add(2 * time.Minute), Reason: "unfollowed", FollowerID: a, FolloweeID: b}); err != nil || ended != 1 {
		t.Fatalf("EndFollowPair = %d, %v; want 1, nil", ended, err)
	}
	got, err = q.FollowAccount(ctx, sqlcgen.FollowAccountParams{FollowerID: a, FolloweeID: b, Now: updNow.Add(3 * time.Minute)})
	if err != nil || got != 1 {
		t.Fatalf("follow after an unfollow = %d, %v; want 1, nil", got, err)
	}
	n, id := rowFor()
	if n != 1 || id != firstID {
		t.Errorf("after a re follow: %d rows, id %d; want 1 row, id %d", n, id, firstID)
	}
	var createdAt time.Time
	if err := pool.QueryRow(ctx, `SELECT read_at, created_at FROM updates WHERE id = $1`, firstID).Scan(&readAt, &createdAt); err != nil {
		t.Fatalf("reading read_at: %v", err)
	}
	if readAt != nil {
		t.Errorf("after a re follow the row is read; want it new again")
	}
	if !createdAt.Equal(updNow.Add(3 * time.Minute)) {
		t.Errorf("after a re follow the row's time = %v, want the new follow's %v", createdAt, updNow.Add(3*time.Minute))
	}

	// A refused follow (a block) writes no row.
	c := testutil.SeedPerson(t, pool, "imq-c@example.com", "blockedone", true)
	testutil.SeedBlock(t, pool, b, c)
	if got, err := q.FollowAccount(ctx, sqlcgen.FollowAccountParams{FollowerID: c, FolloweeID: b, Now: updNow}); err != nil || got != 0 {
		t.Fatalf("follow over a block = %d, %v; want 0, nil", got, err)
	}
	var total int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM updates WHERE actor_id = $1`, c).Scan(&total); err != nil || total != 0 {
		t.Errorf("rows for a refused follow = %d, %v; want 0", total, err)
	}
}

func pgCode(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}

func TestNewFollowerRowShape(t *testing.T) {
	pool := testutil.NewTestDB(t)
	ctx := context.Background()

	a := testutil.SeedPerson(t, pool, "imq-shape-a@example.com", "shapea", true)
	b := testutil.SeedPerson(t, pool, "imq-shape-b@example.com", "shapeb", true)
	r := updReport(t, pool, "sess-imq-shape", updNow.Add(5*time.Hour))

	exec := func(sql string, args ...any) error {
		_, err := pool.Exec(ctx, sql, args...)
		return err
	}
	if err := exec(`INSERT INTO updates (account_id, kind, created_at) VALUES ($1, 'new_follower', $2)`, b, updNow); pgCode(err) != "23514" {
		t.Errorf("a follower row with no actor: %v, want SQLSTATE 23514", err)
	}
	if err := exec(`INSERT INTO updates (account_id, actor_id, report_id, kind, created_at) VALUES ($1, $2, $3, 'new_follower', $4)`, b, a, r, updNow); pgCode(err) != "23514" {
		t.Errorf("a follower row with a report: %v, want SQLSTATE 23514", err)
	}
	if err := exec(`INSERT INTO updates (account_id, actor_id, report_id, kind, created_at) VALUES ($1, $2, $3, 'hidden', $4)`, b, a, r, updNow); pgCode(err) != "23514" {
		t.Errorf("a report row with an actor: %v, want SQLSTATE 23514", err)
	}
	if err := exec(`INSERT INTO updates (account_id, actor_id, kind, created_at) VALUES ($1, $2, 'new_follower', $3)`, b, a, updNow); err != nil {
		t.Fatalf("a well formed follower row: %v", err)
	}
	if err := exec(`INSERT INTO updates (account_id, actor_id, kind, created_at) VALUES ($1, $2, 'new_follower', $3)`, b, a, updNow.Add(time.Minute)); pgCode(err) != "23505" {
		t.Errorf("a second row for one pair: %v, want SQLSTATE 23505", err)
	}
}

func TestNewFollowerRowsStayOutOfTheCeiling(t *testing.T) {
	pool := testutil.NewTestDB(t)
	ctx := context.Background()
	q := sqlcgen.New(pool)

	a := testutil.SeedReporterAccount(t, pool, "imq-ceiling@example.com", "sess-imq-ceiling")
	r1 := updReport(t, pool, "sess-imq-ceiling", updNow.Add(5*time.Hour))
	r2 := updReport(t, pool, "sess-imq-ceiling", updNow.Add(5*time.Hour))
	for i := 0; i < updCeiling; i++ {
		f := testutil.SeedPerson(t, pool, "imq-ceiling-f"+string(rune('a'+i))+"@example.com", "ceilfollower"+string(rune('a'+i)), true)
		testutil.MustExec(t, pool,
			`INSERT INTO updates (account_id, actor_id, kind, created_at) VALUES ($1, $2, 'new_follower', $3)`,
			a, f, updNow.Add(-time.Duration(i+1)*time.Minute))
	}
	updCursor(t, pool, a, r1, "provisional")
	updCursor(t, pool, a, r2, "live")

	if _, err := q.AdvanceCursorAndInsertUpdate(ctx, advanceArg(a, r1, "provisional", "live", "reached_live", updNow)); err != nil {
		t.Fatalf("event with %d follower rows in the hour: %v", updCeiling, err)
	}
	if n := updCount(t, pool, `SELECT count(*) FROM updates WHERE account_id = $1 AND kind = 'reached_live'`, a); n != 1 {
		t.Errorf("%d normal rows, want 1: follower rows must not count toward the ceiling", n)
	}
	if n := updCount(t, pool, `SELECT count(*) FROM updates WHERE account_id = $1 AND kind = 'more'`, a); n != 0 {
		t.Errorf("%d rolled up rows, want 0", n)
	}

	// The fading event is judged the same way.
	if _, err := q.MarkFadingAndInsertUpdate(ctx, fadingArg(a, r2, updNow.Add(30*time.Minute), updNow)); err != nil {
		t.Fatalf("fading with follower rows in the hour: %v", err)
	}
	if n := updCount(t, pool, `SELECT count(*) FROM updates WHERE account_id = $1 AND kind = 'fading'`, a); n != 1 {
		t.Errorf("%d fading rows, want 1", n)
	}
	if n := updCount(t, pool, `SELECT count(*) FROM updates WHERE account_id = $1 AND kind = 'more'`, a); n != 0 {
		t.Errorf("%d rolled up rows after fading, want 0; no follower row is ever a more row", n)
	}
}
