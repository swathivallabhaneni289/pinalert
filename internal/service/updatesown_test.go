package service

// updatesown_test.go proves quick 261120-w7m (owner on the Phase 4 flag check,
// 2026-11-20: "show which report it is" and "that report should be opened up
// when you click the notification") with fakes: a row about the reader's own
// report carries the report's first line, category, severity and area in
// every moderation state when the reader is its author, never when the
// reporter is another account, never the words or area of a finished Rescue
// report, and reads as the one line once the report is gone. The hidden while
// reviewed row opens the author's box while the report is under review or
// removed, and the report once it is showing.

import (
	"context"
	"testing"
	"time"

	sqlcgen "pinalert/internal/store/sqlc"
)

const ownReader int64 = 7

// ownList reads one row of kind about one report with the given reporter.
// A nil report means the report is gone.
func ownList(t *testing.T, kind UpdateKind, rep *sqlcgen.ReportsForUpdatesRow, reporter *int64) UpdateItem {
	t.Helper()
	f := &fakeUpdatesQuerier{updates: []sqlcgen.UpdatesForAccountRow{updateRow(1, i64(40), kind, false, 0)}}
	if rep != nil {
		f.reports = []sqlcgen.ReportsForUpdatesRow{*rep}
		f.reporters = []sqlcgen.ReporterAccountsForReportsRow{{ReportID: rep.ID, ReporterAccountID: reporter}}
	}
	page, err := newTestUpdatesService(f).List(context.Background(), ownReader, 10)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(page.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(page.Items))
	}
	return page.Items[0]
}

func ownReport(mod ModerationState, cat Category, expires time.Time) *sqlcgen.ReportsForUpdatesRow {
	r := reportRow(40, SeverityLow, cat, "Water over the bridge\nsecond line", expires, mod)
	r.AreaName = strp("Labbipet")
	return &r
}

func TestOwnRowsCarryTheAuthorsReport(t *testing.T) {
	exp := updatesNow.Add(5 * time.Hour)
	type opens struct{ report, box bool }
	// What each kind opens in each state: the report on Nearby or the box.
	cases := []struct {
		kind  UpdateKind
		state ModerationState
		want  opens
	}{
		{UpdateOwnShown, ModerationClear, opens{report: true}},
		{UpdateOwnShown, ModerationReview, opens{}},
		{UpdateOwnShown, ModerationRemoved, opens{}},
		{UpdateOwnReview, ModerationClear, opens{report: true}},
		{UpdateOwnReview, ModerationReview, opens{box: true}},
		{UpdateOwnReview, ModerationRemoved, opens{box: true}},
		{UpdateOwnReview, ModerationPending, opens{}},
		{UpdateOwnKept, ModerationClear, opens{report: true}},
		{UpdateOwnKept, ModerationReview, opens{}},
		{UpdateOwnRemoved, ModerationRemoved, opens{box: true}},
		{UpdateOwnRemoved, ModerationClear, opens{}},
		{UpdateOwnRemoved, ModerationReview, opens{}},
		{UpdateOwnRestored, ModerationClear, opens{report: true}},
		{UpdateOwnRestored, ModerationRemoved, opens{}},
		{UpdateOwnStaysRemoved, ModerationRemoved, opens{box: true}},
		{UpdateOwnStaysRemoved, ModerationClear, opens{}},
	}
	for _, c := range cases {
		t.Run(string(c.kind)+" "+string(c.state), func(t *testing.T) {
			it := ownList(t, c.kind, ownReport(c.state, CategoryFlood, exp), i64(ownReader))
			if it.Event != OwnReportLine(c.kind) || !it.Available || it.Trust != "" {
				t.Errorf("row = %+v, want the own line, available and no trust line", it)
			}
			if it.ReportLine != "Water over the bridge" || it.Category != CategoryFlood || it.Severity != SeverityLow || it.Area != "Labbipet" {
				t.Errorf("row words = %q, %q, %q, %q, want the report's first line, flood, low and Labbipet",
					it.ReportLine, it.Category, it.Severity, it.Area)
			}
			gotReport := it.ReportID != nil && *it.ReportID == 40
			gotBox := it.ReviewReportID != nil && *it.ReviewReportID == 40
			if gotReport != c.want.report || gotBox != c.want.box || (it.ReportID != nil && !gotReport) || (it.ReviewReportID != nil && !gotBox) {
				t.Errorf("opens report %v box %v (%v, %v), want report %v box %v",
					gotReport, gotBox, it.ReportID, it.ReviewReportID, c.want.report, c.want.box)
			}
		})
	}
}

func TestOwnRowsOfAnotherReporterStayAsBefore(t *testing.T) {
	exp := updatesNow.Add(5 * time.Hour)
	for _, reporter := range []*int64{i64(99), nil} {
		live := ownList(t, UpdateOwnShown, ownReport(ModerationClear, CategoryFlood, exp), reporter)
		if live.ReportLine != "" || live.Category != "" || live.Severity != "" || live.Area != "Labbipet" {
			t.Errorf("reporter %v, live: %+v, want no words and the area as before", reporter, live)
		}
		removed := ownList(t, UpdateOwnRemoved, ownReport(ModerationRemoved, CategoryFlood, exp), reporter)
		if removed.ReportLine != "" || removed.Category != "" || removed.Area != "" {
			t.Errorf("reporter %v, removed: %+v, want no words and no area", reporter, removed)
		}
	}
}

func TestOwnRowsOfAFinishedRescueReport(t *testing.T) {
	past := updatesNow.Add(-time.Hour)
	for _, st := range []ModerationState{ModerationClear, ModerationReview, ModerationRemoved} {
		it := ownList(t, UpdateOwnReview, ownReport(st, CategoryRescueNeeded, past), i64(ownReader))
		if it.ReportLine != "" || it.Area != "" {
			t.Errorf("%s: finished Rescue row = %+v, want no report line and no area", st, it)
		}
		if it.Category != CategoryRescueNeeded {
			t.Errorf("%s: category %q, want rescue_needed", st, it.Category)
		}
	}
	// An unfinished Rescue report under review keeps its words for its author.
	it := ownList(t, UpdateOwnReview, ownReport(ModerationReview, CategoryRescueNeeded, updatesNow.Add(time.Hour)), i64(ownReader))
	if it.ReportLine != "Water over the bridge" || it.Area != "Labbipet" {
		t.Errorf("unfinished Rescue under review = %+v, want the line and the area", it)
	}
}

func TestOwnRowsOfAGoneReport(t *testing.T) {
	for _, k := range UpdateOwnKinds {
		it := ownList(t, k, nil, nil)
		if it.Event != OwnReportLine(k) || !it.Available || it.ReportLine != "" || it.Category != "" || it.Area != "" ||
			it.ReportID != nil || it.ReviewReportID != nil {
			t.Errorf("%s about a gone report = %+v, want the one line only", k, it)
		}
	}
}
