// updates_ended_fake_test.go is quick 261207-sz9 on the fake store: the owner
// said "i think the notifications if they're no longer available they should
// disappear", and List now resolves the reports behind the bell rows once and
// hands the same two lists to the three bell reads. These tests prove that
// hand off without a database.
package service

import (
	"context"
	"strings"
	"testing"
	"time"

	sqlcgen "pinalert/internal/store/sqlc"
)

// sz9FakeReports builds the nine reports of the hand off test: 1 active, 2
// disputed, 3 resolved, 4 resolved and expired, 5 expired, 6 removed, 7 held
// (pending, low), 8 pending but critical (shown) and 9 with no report row. The
// votes and the reporters go with them.
func sz9FakeReports() (reports []sqlcgen.ReportsForUpdatesRow, votes []sqlcgen.CurrentVotesForReportsRow, reporters []sqlcgen.ReporterAccountsForReportsRow) {
	future := updatesNow.Add(5 * time.Hour)
	past := updatesNow.Add(-time.Hour)
	reports = []sqlcgen.ReportsForUpdatesRow{
		reportRow(1, SeverityLow, CategoryFlood, "active", future, ModerationClear),
		reportRow(2, SeverityLow, CategoryFlood, "disputed", future, ModerationClear),
		reportRow(3, SeverityLow, CategoryFlood, "resolved", future, ModerationClear),
		reportRow(4, SeverityLow, CategoryFlood, "resolved then expired", past, ModerationClear),
		reportRow(5, SeverityLow, CategoryFlood, "expired", past, ModerationClear),
		reportRow(6, SeverityLow, CategoryFlood, "removed", future, ModerationRemoved),
		reportRow(7, SeverityLow, CategoryFlood, "held", future, ModerationPending),
		reportRow(8, SeverityCritical, CategoryFire, "critical, pending", future, ModerationPending),
	}
	reporter := int64(900)
	for _, id := range []int64{3, 4} {
		rid := reporter
		reporters = append(reporters, sqlcgen.ReporterAccountsForReportsRow{ReportID: id, ReporterAccountID: &rid})
		votes = append(votes, sqlcgen.CurrentVotesForReportsRow{
			ReportID: id, AccountID: reporter, Kind: string(VoteKindResolution),
			Value: string(VoteResolve), GeohashCell: "tdr1v8y", CreatedAt: updatesNow.Add(-time.Hour),
		})
	}
	votes = append(votes,
		sqlcgen.CurrentVotesForReportsRow{ReportID: 2, AccountID: 801, Kind: string(VoteKindContent), Value: string(VoteDispute), GeohashCell: "tdr1v8y", CreatedAt: updatesNow.Add(-time.Hour)},
		sqlcgen.CurrentVotesForReportsRow{ReportID: 2, AccountID: 802, Kind: string(VoteKindContent), Value: string(VoteDispute), GeohashCell: "tdr1v8z", CreatedAt: updatesNow.Add(-time.Hour)},
	)
	return reports, votes, reporters
}

func sz9SameInts(got, want []int64) bool {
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

// TestListResolvesTheReportsToCheckOnce: the candidate read runs once with the
// account, the retention window, the service's own now and the cap; each of
// the nine reports lands in the right list through the real Resolve; and all
// three reads get the same two lists.
func TestListResolvesTheReportsToCheckOnce(t *testing.T) {
	reports, votes, reporters := sz9FakeReports()
	f := &fakeUpdatesQuerier{
		toCheck: []int64{1, 2, 3, 4, 5, 6, 7, 8, 9},
		reports: reports, votes: votes, reporters: reporters,
	}
	svc := newTestUpdatesService(f)
	if _, err := svc.List(context.Background(), 7, BellListSize); err != nil {
		t.Fatalf("List: %v", err)
	}

	checks := f.named("BellReportsToCheck")
	if len(checks) != 1 {
		t.Fatalf("BellReportsToCheck ran %d times, want once", len(checks))
	}
	p := checks[0].Params.(sqlcgen.BellReportsToCheckParams)
	if p.AccountID != 7 || !p.Since.Equal(updatesNow.Add(-UpdatesRetention)) || !p.Now.Equal(updatesNow) || p.RowCap != bellReportsToCheckCap {
		t.Errorf("BellReportsToCheck params = %+v, want account 7, since now minus the retention, now, cap %d", p, bellReportsToCheckCap)
	}

	wantLive, wantResolved := []int64{1, 2, 8}, []int64{3, 4}
	for _, name := range []string{"UpdatesForAccount", "UnreadUpdateCount", "CountUpdatesForAccount"} {
		calls := f.named(name)
		if len(calls) != 1 {
			t.Fatalf("%s ran %d times, want once", name, len(calls))
		}
		var live, resolved []int64
		switch a := calls[0].Params.(type) {
		case sqlcgen.UpdatesForAccountParams:
			live, resolved = a.LiveReportIds, a.ResolvedReportIds
		case sqlcgen.UnreadUpdateCountParams:
			live, resolved = a.LiveReportIds, a.ResolvedReportIds
		case sqlcgen.CountUpdatesForAccountParams:
			live, resolved = a.LiveReportIds, a.ResolvedReportIds
		default:
			t.Fatalf("%s params are %T", name, a)
		}
		if !sz9SameInts(live, wantLive) || !sz9SameInts(resolved, wantResolved) {
			t.Errorf("%s got live %v and resolved %v, want %v and %v", name, live, resolved, wantLive, wantResolved)
		}
	}
}

// TestListPassesEmptyListsNotNil: with nothing to check the three reads still
// get two non nil, empty lists.
func TestListPassesEmptyListsNotNil(t *testing.T) {
	f := &fakeUpdatesQuerier{}
	svc := newTestUpdatesService(f)
	if _, err := svc.List(context.Background(), 7, BellListSize); err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, name := range []string{"UpdatesForAccount", "UnreadUpdateCount", "CountUpdatesForAccount"} {
		calls := f.named(name)
		if len(calls) != 1 {
			t.Fatalf("%s ran %d times, want once", name, len(calls))
		}
		var live, resolved []int64
		switch a := calls[0].Params.(type) {
		case sqlcgen.UpdatesForAccountParams:
			live, resolved = a.LiveReportIds, a.ResolvedReportIds
		case sqlcgen.UnreadUpdateCountParams:
			live, resolved = a.LiveReportIds, a.ResolvedReportIds
		case sqlcgen.CountUpdatesForAccountParams:
			live, resolved = a.LiveReportIds, a.ResolvedReportIds
		}
		if live == nil || resolved == nil || len(live) != 0 || len(resolved) != 0 {
			t.Errorf("%s got live %#v and resolved %#v, want two non nil empty lists", name, live, resolved)
		}
	}
}

// TestListReadsEachReportOnce: when the candidates cover every report of the
// page, the three batched report reads run once each; an own row on a report
// the candidates did not cover adds exactly one more call of each, with just
// that id.
func TestListReadsEachReportOnce(t *testing.T) {
	reports, votes, reporters := sz9FakeReports()
	f := &fakeUpdatesQuerier{
		toCheck: []int64{1, 2},
		reports: reports, votes: votes, reporters: reporters,
		updates: []sqlcgen.UpdatesForAccountRow{
			updateRow(30, i64(1), UpdateReachedLive, false, 0),
			updateRow(29, i64(2), UpdateFading, false, 0),
		},
	}
	svc := newTestUpdatesService(f)
	if _, err := svc.List(context.Background(), 7, BellListSize); err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, name := range []string{"ReportsForUpdates", "CurrentVotesForReports", "ReporterAccountsForReports"} {
		if n := len(f.named(name)); n != 1 {
			t.Errorf("%s ran %d times with every page report already checked, want once", name, n)
		}
	}

	// An own row on report 5, which is not in toCheck.
	f2 := &fakeUpdatesQuerier{
		toCheck: []int64{1, 2},
		reports: reports, votes: votes, reporters: reporters,
		updates: []sqlcgen.UpdatesForAccountRow{
			updateRow(30, i64(1), UpdateReachedLive, false, 0),
			updateRow(29, i64(5), UpdateOwnShown, false, 0),
		},
	}
	svc2 := newTestUpdatesService(f2)
	if _, err := svc2.List(context.Background(), 7, BellListSize); err != nil {
		t.Fatalf("List with an own row: %v", err)
	}
	for _, name := range []string{"ReportsForUpdates", "CurrentVotesForReports", "ReporterAccountsForReports"} {
		calls := f2.named(name)
		if len(calls) != 2 {
			t.Errorf("%s ran %d times with one extra page report, want 2", name, len(calls))
			continue
		}
		first, _ := calls[0].Params.([]int64)
		extra, _ := calls[1].Params.([]int64)
		if !sz9SameInts(first, []int64{1, 2}) || !sz9SameInts(extra, []int64{5}) {
			t.Errorf("%s asked for %v then %v, want [1 2] then [5]", name, first, extra)
		}
	}
}

// TestListWrapsTheReportsToCheckError: a failing candidate read fails List
// with a named error.
func TestListWrapsTheReportsToCheckError(t *testing.T) {
	f := &fakeUpdatesQuerier{toCheckErr: context.DeadlineExceeded}
	svc := newTestUpdatesService(f)
	_, err := svc.List(context.Background(), 7, BellListSize)
	if err == nil || !strings.Contains(err.Error(), "service: List: reading the reports to check") {
		t.Fatalf("List error = %v, want it to contain the reports to check wording", err)
	}
}

// TestEndedRuleKeepsEveryOwnKind: the kept list of the ended report rule names
// every kind of UpdateOwnKinds and UpdateOwnCommentKinds, and the list ends
// the same way in the three reads and the candidate read. It is built on the
// Go lists, never on a count of dropped kinds, so a new own kind added in Go
// without the SQL fails here and a new kind that names a report (a like row,
// say) is left alone.
func TestEndedRuleKeepsEveryOwnKind(t *testing.T) {
	sql := mustReadFile(t, "../store/queries/updates.sql")
	var tail string
	for _, line := range strings.Split(sql, "\n") {
		if strings.Contains(line, "'own_shown'") && strings.Contains(line, "u.kind IN (") {
			tail = line
			break
		}
	}
	if tail == "" {
		t.Fatalf("no kept list line (u.kind IN ( 'own_shown' ...) found in updates.sql")
	}
	var own []UpdateKind
	own = append(own, UpdateOwnKinds...)
	own = append(own, UpdateOwnCommentKinds...)
	for _, kind := range own {
		if !strings.Contains(tail, "'"+string(kind)+"'") {
			t.Errorf("the kept list line does not name %s: %s", kind, tail)
		}
	}
	// Amended 2026-12-08 (owner: "yes" to a Restore of a removed comment): the
	// list ends with own_comment_restored.
	const keptTail = "'own_looked_at', 'own_comment_kept', 'own_comment_removed', 'own_comment_restored')"
	if n := strings.Count(sql, keptTail); n < 4 {
		t.Errorf("the kept list tail appears %d times, want at least 4 (three reads and the candidate read)", n)
	}
}
