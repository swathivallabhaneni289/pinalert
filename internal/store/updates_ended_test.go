// updates_ended_test.go is quick 261207-sz9 against a real database. The owner,
// looking at the open bell, saw a row "Fades in about an hour" about a report
// that had already expired and said "i think the notifications if they're no
// longer available they should disappear". These tests prove the ended report
// rule the three bell reads carry word for word, and the candidate read
// BellReportsToCheck that feeds it. Every person is made up, at example.com.
package store_test

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	sqlcgen "pinalert/internal/store/sqlc"
	"pinalert/internal/testutil"
)

// sz9OwnKinds are the nine rows about the reader's own report or comment, which
// always show. Amended 2026-12-08 (owner: "yes" to a Restore of a removed
// comment): ten, with own_comment_restored; "the nine own rows" below means
// all of them.
var sz9OwnKinds = []string{
	"own_shown", "own_review", "own_kept", "own_removed", "own_restored",
	"own_stays_removed", "own_looked_at", "own_comment_kept", "own_comment_removed",
	"own_comment_restored",
}

// sz9Reads runs the three bell reads with one pair of lists and returns the
// list as "kind@report" keys (a row with no report is "kind@-"), the total and
// the unread number. It fails when the total differs from the drawn rows or
// the unread number differs from the unread drawn rows.
func sz9Reads(t *testing.T, q *sqlcgen.Queries, account int64, live, resolved []int64) (keys []string, total, unread int64) {
	t.Helper()
	ctx := context.Background()
	since := updNow.Add(-7 * 24 * time.Hour)
	if live == nil {
		live = []int64{}
	}
	if resolved == nil {
		resolved = []int64{}
	}
	rows, err := q.UpdatesForAccount(ctx, sqlcgen.UpdatesForAccountParams{
		AccountID: account, Since: since, ModeratorEmails: []string{}, RowLimit: 100,
		LiveReportIds: live, ResolvedReportIds: resolved,
	})
	if err != nil {
		t.Fatalf("UpdatesForAccount: %v", err)
	}
	total, err = q.CountUpdatesForAccount(ctx, sqlcgen.CountUpdatesForAccountParams{
		AccountID: account, Since: since, ModeratorEmails: []string{},
		LiveReportIds: live, ResolvedReportIds: resolved,
	})
	if err != nil {
		t.Fatalf("CountUpdatesForAccount: %v", err)
	}
	unread, err = q.UnreadUpdateCount(ctx, sqlcgen.UnreadUpdateCountParams{
		AccountID: account, Since: since, ModeratorEmails: []string{}, Cap: 100,
		LiveReportIds: live, ResolvedReportIds: resolved,
	})
	if err != nil {
		t.Fatalf("UnreadUpdateCount: %v", err)
	}
	var drawnUnread int64
	for _, row := range rows {
		report := "-"
		if row.ReportID != nil {
			report = fmt.Sprint(*row.ReportID)
		}
		keys = append(keys, row.Kind+"@"+report)
		if !row.ReadAt.Valid {
			drawnUnread++
		}
	}
	if total != int64(len(rows)) {
		t.Errorf("total %d, drawn rows %d: the count and the list must agree", total, len(rows))
	}
	if unread != drawnUnread {
		t.Errorf("unread %d, unread drawn rows %d: the red number must equal them", unread, drawnUnread)
	}
	return keys, total, unread
}

// sz9Want fails when the drawn keys are not exactly want, in any order.
func sz9Want(t *testing.T, label string, got, want []string) {
	t.Helper()
	g := append([]string(nil), got...)
	w := append([]string(nil), want...)
	sort.Strings(g)
	sort.Strings(w)
	if strings.Join(g, " ") != strings.Join(w, " ") {
		t.Errorf("%s:\n got  %v\n want %v", label, g, w)
	}
}

// sz9Key is the key of one row in the lists above: its kind and its report.
func sz9Key(kind string, report int64) string { return fmt.Sprintf("%s@%d", kind, report) }

// TestEndedReportRuleInTheThreeReads: for every kind the rule keeps the nine
// own rows and the rolled up row whatever the lists say, shows every other row
// only while its report is in the live list, shows a resolved row also while
// its report is in the resolved list, and the three reads agree on the counts.
func TestEndedReportRuleInTheThreeReads(t *testing.T) {
	pool := testutil.NewTestDB(t)
	q := sqlcgen.New(pool)

	a := testutil.SeedReporterAccount(t, pool, "sz9-rule@example.com", "sess-sz9-rule")
	rLive := updReport(t, pool, "sess-sz9-rule", updNow.Add(5*time.Hour))
	rEnd := updReport(t, pool, "sess-sz9-rule", updNow.Add(5*time.Hour))
	rEnd2 := updReport(t, pool, "sess-sz9-rule", updNow.Add(5*time.Hour))

	minute := 0
	next := func() time.Time {
		minute++
		return updNow.Add(-time.Duration(minute) * time.Minute)
	}
	updRow(t, pool, a, rLive, "reached_live", next())
	for _, kind := range []string{"reached_live", "hidden", "resolved", "fading", "reliable_nearby", "comment_on_yours", "reply_to_yours"} {
		updRow(t, pool, a, rEnd, kind, next())
	}
	for _, kind := range sz9OwnKinds {
		updRow(t, pool, a, rEnd, kind, next())
	}
	// The shared first alert index forbids a follow note beside a Reliable
	// alert on one report, so the follow note has a report of its own.
	updRow(t, pool, a, rEnd2, "followed_posted", next())
	testutil.MustExec(t, pool,
		`INSERT INTO updates (account_id, kind, bucket_start, more_count, created_at) VALUES ($1, 'more', $2, 1, $3)`,
		a, updNow.Truncate(time.Hour), next())
	// Two rows read, so the unread number is not just the total.
	testutil.MustExec(t, pool,
		`UPDATE updates SET read_at = $2 WHERE account_id = $1 AND (kind = 'own_shown' OR (kind = 'reached_live' AND report_id = $3))`,
		a, updNow, rLive)

	own := make([]string, 0, len(sz9OwnKinds))
	for _, kind := range sz9OwnKinds {
		own = append(own, sz9Key(kind, rEnd))
	}
	more := "more@-"
	// Amended 2026-12-08 (owner: "yes" to a Restore of a removed comment): the
	// counts below follow the number of own kinds, ten since
	// own_comment_restored, instead of naming nine.
	nOwn := int64(len(sz9OwnKinds))

	// Only rLive is live: its row, the nine own rows and the rolled up row.
	keys, total, unread := sz9Reads(t, q, a, []int64{rLive}, nil)
	sz9Want(t, "live [rLive]", keys, append(append([]string{sz9Key("reached_live", rLive)}, own...), more))
	if total != nOwn+2 || unread != nOwn {
		t.Errorf("live [rLive]: total %d unread %d, want %d and %d", total, unread, nOwn+2, nOwn)
	}

	// The resolved list adds only the resolved row.
	keys, _, _ = sz9Reads(t, q, a, []int64{rLive}, []int64{rEnd})
	sz9Want(t, "live [rLive], resolved [rEnd]", keys,
		append(append([]string{sz9Key("reached_live", rLive), sz9Key("resolved", rEnd)}, own...), more))

	// The resolved list does not make a report live: only the resolved kind
	// uses it.
	keys, _, _ = sz9Reads(t, q, a, nil, []int64{rLive, rEnd, rEnd2})
	sz9Want(t, "resolved only", keys, append(append([]string{sz9Key("resolved", rEnd)}, own...), more))

	// Every report live: every row shows.
	var all []string
	all = append(all, sz9Key("reached_live", rLive), more, sz9Key("followed_posted", rEnd2))
	for _, kind := range []string{"reached_live", "hidden", "resolved", "fading", "reliable_nearby", "comment_on_yours", "reply_to_yours"} {
		all = append(all, sz9Key(kind, rEnd))
	}
	all = append(all, own...)
	keys, total, _ = sz9Reads(t, q, a, []int64{rLive, rEnd, rEnd2}, nil)
	sz9Want(t, "live [rLive, rEnd, rEnd2]", keys, all)
	if total != nOwn+10 {
		t.Errorf("every report live: total %d, want %d", total, nOwn+10)
	}

	// Two empty, non nil lists: only the nine own rows and the rolled up row.
	keys, total, _ = sz9Reads(t, q, a, []int64{}, []int64{})
	sz9Want(t, "both lists empty", keys, append(append([]string(nil), own...), more))
	if total != nOwn+1 {
		t.Errorf("both lists empty: total %d, want %d", total, nOwn+1)
	}

	// A NULL list (a nil slice) acts like an empty one.
	rows, err := q.UpdatesForAccount(context.Background(), sqlcgen.UpdatesForAccountParams{
		AccountID: a, Since: updNow.Add(-7 * 24 * time.Hour), ModeratorEmails: []string{}, RowLimit: 100,
	})
	if err != nil {
		t.Fatalf("UpdatesForAccount with nil lists: %v", err)
	}
	if int64(len(rows)) != nOwn+1 {
		t.Errorf("nil lists: %d rows, want the same %d as empty lists", len(rows), nOwn+1)
	}

	// Nothing was deleted along the way.
	if n := updCount(t, pool, `SELECT count(*) FROM updates WHERE account_id = $1`, a); int64(n) != nOwn+10 {
		t.Errorf("stored rows = %d, want %d", n, nOwn+10)
	}
}

// sz9Check runs BellReportsToCheck for one account with the given cap.
func sz9Check(t *testing.T, q *sqlcgen.Queries, pool *pgxpool.Pool, account int64, rowCap int32) []int64 {
	t.Helper()
	ids, err := q.BellReportsToCheck(context.Background(), sqlcgen.BellReportsToCheckParams{
		AccountID: account, Since: updNow.Add(-7 * 24 * time.Hour), Now: updNow, RowCap: rowCap,
	})
	if err != nil {
		t.Fatalf("BellReportsToCheck: %v", err)
	}
	return ids
}

func sz9SameIDs(got, want []int64) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

// TestBellReportsToCheck: the candidate read answers the reports behind the
// account's rows newest row first, leaves out what can never be live or
// resolved, never reads another account's rows and obeys its cap.
func TestBellReportsToCheck(t *testing.T) {
	pool := testutil.NewTestDB(t)
	q := sqlcgen.New(pool)

	a := testutil.SeedReporterAccount(t, pool, "sz9-check-a@example.com", "sess-sz9-check")
	b := testutil.SeedReporterAccount(t, pool, "sz9-check-b@example.com")
	future := updNow.Add(5 * time.Hour)
	past := updNow.Add(-time.Hour)
	rLive := updReport(t, pool, "sess-sz9-check", future)
	rEnd := updReport(t, pool, "sess-sz9-check", future)
	rEnd2 := updReport(t, pool, "sess-sz9-check", future)
	rExpired := updReport(t, pool, "sess-sz9-check", past)
	rExpiredResolved := updReport(t, pool, "sess-sz9-check", past)
	rKeptOnly := updReport(t, pool, "sess-sz9-check", future)
	rDismissed := updReport(t, pool, "sess-sz9-check", future)
	rOld := updReport(t, pool, "sess-sz9-check", future)
	rOther := updReport(t, pool, "sess-sz9-check", future)

	// Oldest to newest: rEnd2, rEnd, rLive.
	updRow(t, pool, a, rEnd2, "followed_posted", updNow.Add(-30*time.Minute))
	updRow(t, pool, a, rEnd, "fading", updNow.Add(-20*time.Minute))
	updRow(t, pool, a, rEnd, "hidden", updNow.Add(-15*time.Minute)) // a second row adds no second answer
	updRow(t, pool, a, rLive, "reached_live", updNow.Add(-10*time.Minute))
	// Never an answer: expired and named by a live kind only, own rows only,
	// removed rows, rows past the window and another account's rows.
	updRow(t, pool, a, rExpired, "fading", updNow.Add(-40*time.Minute))
	updRow(t, pool, a, rKeptOnly, "own_shown", updNow.Add(-41*time.Minute))
	updRow(t, pool, a, rKeptOnly, "own_comment_kept", updNow.Add(-42*time.Minute))
	updRow(t, pool, a, rDismissed, "fading", updNow.Add(-43*time.Minute))
	testutil.MustExec(t, pool, `UPDATE updates SET read_at = $2, dismissed_at = $2 WHERE account_id = $1 AND report_id = $3`, a, updNow, rDismissed)
	updRow(t, pool, a, rOld, "fading", updNow.Add(-8*24*time.Hour))
	updRow(t, pool, b, rOther, "reached_live", updNow.Add(-5*time.Minute))

	got := sz9Check(t, q, pool, a, 200)
	if want := []int64{rLive, rEnd, rEnd2}; !sz9SameIDs(got, want) {
		t.Fatalf("answer = %v, want %v (newest row first)", got, want)
	}

	// An expired report named by a resolved row is still resolved, so it is
	// checked, and its row is newer than rEnd2's.
	updRow(t, pool, a, rExpiredResolved, "resolved", updNow.Add(-25*time.Minute))
	got = sz9Check(t, q, pool, a, 200)
	if want := []int64{rLive, rEnd, rExpiredResolved, rEnd2}; !sz9SameIDs(got, want) {
		t.Fatalf("answer with a resolved row on an expired report = %v, want %v", got, want)
	}

	// The cap keeps the reports of the newest rows.
	got = sz9Check(t, q, pool, a, 2)
	if want := []int64{rLive, rEnd}; !sz9SameIDs(got, want) {
		t.Errorf("answer with cap 2 = %v, want %v", got, want)
	}

	// Another account sees only its own rows.
	got = sz9Check(t, q, pool, b, 200)
	if want := []int64{rOther}; !sz9SameIDs(got, want) {
		t.Errorf("account b answer = %v, want %v", got, want)
	}
}
