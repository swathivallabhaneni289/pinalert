// updates_ended_e2e_test.go is quick 261207-sz9 over the real router and a real
// Postgres: the owner, looking at the open bell, saw a row "Fades in about an
// hour" about a report that had already expired, and said "i think the
// notifications if they're no longer available they should disappear". A bell
// row about a report that has ended now leaves the bell answer, its red number
// and My activity's Updates list, and comes back if the report is live again.
// Nothing is ever deleted.
package handlers_test

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"pinalert/internal/testutil"
)

// sz9StoredRows is how many update rows an account holds, of any state.
func sz9StoredRows(t *testing.T, pool *pgxpool.Pool, account int64) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(),
		`SELECT count(*) FROM updates WHERE account_id = $1`, account).Scan(&n); err != nil {
		t.Fatalf("counting the stored rows of account %d: %v", account, err)
	}
	return n
}

// sz9Kinds is the kinds of a poll's rows, newest first.
func sz9Kinds(w p32uWire) []string {
	out := make([]string, 0, len(w.Updates))
	for _, u := range w.Updates {
		out = append(out, u.Kind)
	}
	return out
}

// TestBellRowAboutAnEndedReportLeaves: a report goes Live, B's bell holds the
// Now confirmed row and the owner's Fades in about an hour row; once the report
// has expired both rows are gone from the answer, the number and My activity,
// and when the report is live again (a test only device) both are back, with
// B's stored rows unchanged all the way.
func TestBellRowAboutAnEndedReportLeaves(t *testing.T) {
	srv, pool, a, b, c, d := p32uSetup(t, "sz9-end")

	id := submitReportGetID(t, a, srv.URL, p20Body("flood", "low"))
	p32uLive(t, srv, b, c, d, id)

	bID := p31AccountID(t, pool, "sz9-end-b@example.com")
	// The owner's row: a fading note written five hours ago. The e2e clock moves
	// only the rate limiters; reports and updates use real time, so SQL now() is
	// the right reference.
	testutil.MustExec(t, pool,
		`INSERT INTO updates (account_id, report_id, kind, created_at)
		 VALUES ($1, $2, 'fading', now() - interval '5 hours')`, bID, id)

	got, raw := p32uPoll(t, "B while live", b, srv.URL)
	if len(got.Updates) != 2 || got.Unread != 2 {
		t.Fatalf("B while live = %+v (body %s), want two rows and unread 2", got, raw)
	}
	kinds := strings.Join(sz9Kinds(got), ",")
	if !strings.Contains(kinds, "reached_live") || !strings.Contains(kinds, "fading") {
		t.Fatalf("kinds = %s, want reached_live and fading", kinds)
	}
	for _, u := range got.Updates {
		if u.ReportID == nil || *u.ReportID != id {
			t.Fatalf("row %+v does not name report %d", u, id)
		}
	}
	activity := getProfileQuery(t, b, srv.URL, "part=updates")
	if !strings.Contains(activity, "Fades in about an hour") {
		t.Fatalf("My activity does not show the fading row while the report is live:\n%s", activity)
	}
	stored := sz9StoredRows(t, pool, bID)

	// The report fades.
	testutil.MustExec(t, pool,
		`UPDATE reports SET expires_at = now() - interval '1 minute' WHERE id = $1`, id)
	got, raw = p32uPoll(t, "B after the report faded", b, srv.URL)
	if len(got.Updates) != 0 || got.Unread != 0 {
		t.Fatalf("B after the report faded = %+v (body %s), want no rows and unread 0", got, raw)
	}
	activity = getProfileQuery(t, b, srv.URL, "part=updates")
	if strings.Contains(activity, "Fades in about an hour") {
		t.Errorf("My activity still shows the fading row after the report faded")
	}
	if n := sz9StoredRows(t, pool, bID); n != stored {
		t.Errorf("stored rows = %d after the report faded, want %d (hidden, never deleted)", n, stored)
	}

	// Live again: the rows come back.
	testutil.MustExec(t, pool,
		`UPDATE reports SET expires_at = now() + interval '3 hours' WHERE id = $1`, id)
	got, raw = p32uPoll(t, "B with the report live again", b, srv.URL)
	if len(got.Updates) != 2 || got.Unread != 2 {
		t.Fatalf("B with the report live again = %+v (body %s), want both rows back and unread 2", got, raw)
	}
	if n := sz9StoredRows(t, pool, bID); n != stored {
		t.Errorf("stored rows = %d once live again, want %d", n, stored)
	}
}
