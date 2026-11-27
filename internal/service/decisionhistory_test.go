package service

// decisionhistory_test.go proves History (quick 261127-kn7) with a fake
// querier and a fixed clock: the India day rule, the merge order, the cut to
// DecisionHistoryLimit, the keys, the count and the first day.

import (
	"context"
	"errors"
	"testing"
	"time"

	sqlcgen "pinalert/internal/store/sqlc"
)

type kn7HistoryFake struct {
	reports  []sqlcgen.ReportDecisionHistoryRow
	comments []sqlcgen.CommentDecisionHistoryRow
	counts   sqlcgen.DecisionHistoryCountsRow
	first    sqlcgen.DecisionHistoryFirstAtRow

	reportArgs  []sqlcgen.ReportDecisionHistoryParams
	commentArgs []sqlcgen.CommentDecisionHistoryParams
	countArgs   []sqlcgen.DecisionHistoryCountsParams
}

func (f *kn7HistoryFake) ReportDecisionHistory(_ context.Context, a sqlcgen.ReportDecisionHistoryParams) ([]sqlcgen.ReportDecisionHistoryRow, error) {
	f.reportArgs = append(f.reportArgs, a)
	return f.reports, nil
}

func (f *kn7HistoryFake) CommentDecisionHistory(_ context.Context, a sqlcgen.CommentDecisionHistoryParams) ([]sqlcgen.CommentDecisionHistoryRow, error) {
	f.commentArgs = append(f.commentArgs, a)
	return f.comments, nil
}

func (f *kn7HistoryFake) DecisionHistoryCounts(_ context.Context, a sqlcgen.DecisionHistoryCountsParams) (sqlcgen.DecisionHistoryCountsRow, error) {
	f.countArgs = append(f.countArgs, a)
	return f.counts, nil
}

func (f *kn7HistoryFake) DecisionHistoryFirstAt(_ context.Context) (sqlcgen.DecisionHistoryFirstAtRow, error) {
	return f.first, nil
}

func TestKn7ParseHistoryDay(t *testing.T) {
	// 18:29:59 UTC is 23:59:59 India time: still the UTC date.
	before := time.Date(2026, 11, 27, 18, 29, 59, 0, time.UTC)
	if day, _, _, err := ParseHistoryDay("", before); err != nil || day != "2026-11-27" {
		t.Errorf("at 18:29:59 UTC: %q %v, want 2026-11-27", day, err)
	}
	// 18:30:00 UTC is 00:00 India time the next day.
	at := time.Date(2026, 11, 27, 18, 30, 0, 0, time.UTC)
	day, start, end, err := ParseHistoryDay("", at)
	if err != nil || day != "2026-11-28" {
		t.Fatalf("at 18:30 UTC: %q %v, want 2026-11-28", day, err)
	}
	if !start.Equal(at) || end.Sub(start) != 24*time.Hour {
		t.Errorf("start %v end %v, want India midnight and 24 hours", start, end)
	}
	if start.In(DecisionHistoryZone).Hour() != 0 || end.In(DecisionHistoryZone).Hour() != 0 {
		t.Error("the bounds are not India midnights")
	}
	for _, bad := range []string{"2026-02-30", "2026-2-03", "26-11-27", "2026-11-27x", " 2026-11-27", "2026-11-29", "tomorrow"} {
		if _, _, _, err := ParseHistoryDay(bad, at); !errors.Is(err, ErrHistoryDay) {
			t.Errorf("%q: %v, want ErrHistoryDay", bad, err)
		}
	}
	old := at.AddDate(0, 0, -400).In(DecisionHistoryZone).Format("2006-01-02")
	if day, _, _, err := ParseHistoryDay(old, at); err != nil || day != old {
		t.Errorf("a day 400 days back: %q %v", day, err)
	}
	if DecisionHistoryZone.String() != "Asia/Kolkata" {
		t.Errorf("zone = %q", DecisionHistoryZone)
	}
}

func TestKn7HistoryMergeKeysCountAndFirstDay(t *testing.T) {
	now := time.Date(2026, 11, 27, 6, 0, 0, 0, time.UTC)
	t0 := time.Date(2026, 11, 27, 4, 0, 0, 0, time.UTC)
	f := &kn7HistoryFake{
		reports: []sqlcgen.ReportDecisionHistoryRow{
			{ID: 5, ReportID: 40, Action: "remove", Reason: kn7Ptr("false"), CreatedAt: t0, DecidedBy: kn7Ptr("Asha"), Message: kn7Ptr("Words."), MessageScreen: kn7Ptr("borderline"), Category: "flood", Severity: "low", ModerationState: "removed", ItemLastActionID: 9},
			{ID: 3, ReportID: 41, Action: "keep", CreatedAt: t0.Add(-time.Hour), Category: "fire", Severity: "critical", ModerationState: "clear", ItemLastActionID: 3},
		},
		comments: []sqlcgen.CommentDecisionHistoryRow{
			{ID: 5, CommentID: 70, ReportID: 40, Action: "keep", CreatedAt: t0, Category: "flood", Body: "", ModerationState: "clear", Deleted: true, ItemLastActionID: 5},
		},
		counts: sqlcgen.DecisionHistoryCountsRow{ReportCount: 2, CommentCount: 1},
		first:  sqlcgen.DecisionHistoryFirstAtRow{HasDecision: true, FirstAt: time.Date(2026, 10, 1, 19, 0, 0, 0, time.UTC)},
	}
	h, err := NewDecisionHistoryService(f, WithDecisionHistoryClock(func() time.Time { return now })).History(context.Background(), "")
	if err != nil {
		t.Fatalf("History: %v", err)
	}
	if h.Day != "2026-11-27" || h.Today != "2026-11-27" || h.FirstDay != "2026-10-02" || h.Count != 3 {
		t.Errorf("history = %+v", h)
	}
	if len(h.Decisions) != 3 {
		t.Fatalf("%d decisions, want 3", len(h.Decisions))
	}
	// Equal times: the higher key first, so the comment (11) before the report (10).
	if h.Decisions[0].Key != 11 || h.Decisions[1].Key != 10 || h.Decisions[2].Key != 6 {
		t.Errorf("keys = %d %d %d, want 11 10 6", h.Decisions[0].Key, h.Decisions[1].Key, h.Decisions[2].Key)
	}
	c, r := h.Decisions[0], h.Decisions[1]
	if c.Item != DecisionItemComment || c.ItemID != 70 || c.State != DecisionStateDeleted || c.Words != "" || c.Severity != "" {
		t.Errorf("comment decision = %+v", c)
	}
	if r.Item != DecisionItemReport || r.Reason != RemovalFalse || r.Message != "Words." || r.MessageScreen != "borderline" || r.DecidedBy != "Asha" || r.ItemLastActionID != 9 {
		t.Errorf("report decision = %+v", r)
	}
	if f.reportArgs[0].RowLimit != DecisionHistoryLimit || f.commentArgs[0].RowLimit != DecisionHistoryLimit || DecisionHistoryLimit != 100 {
		t.Errorf("limits = %d %d, want %d", f.reportArgs[0].RowLimit, f.commentArgs[0].RowLimit, DecisionHistoryLimit)
	}
	if f.countArgs[0].DayEnd.Sub(f.countArgs[0].DayStart) != 24*time.Hour {
		t.Error("the count reads another window")
	}
}

func TestKn7HistoryCutAndEmpty(t *testing.T) {
	now := time.Date(2026, 11, 27, 6, 0, 0, 0, time.UTC)
	base := time.Date(2026, 11, 27, 1, 0, 0, 0, time.UTC)
	f := &kn7HistoryFake{counts: sqlcgen.DecisionHistoryCountsRow{ReportCount: 130, CommentCount: 30}}
	for i := 0; i < 100; i++ {
		f.reports = append(f.reports, sqlcgen.ReportDecisionHistoryRow{ID: int64(1000 - i), Action: "keep", CreatedAt: base.Add(-time.Duration(2*i) * time.Second)})
	}
	for i := 0; i < 30; i++ {
		f.comments = append(f.comments, sqlcgen.CommentDecisionHistoryRow{ID: int64(500 - i), Action: "keep", CreatedAt: base.Add(-time.Duration(2*i+1) * time.Second)})
	}
	svc := NewDecisionHistoryService(f, WithDecisionHistoryClock(func() time.Time { return now }))
	h, err := svc.History(context.Background(), "2026-11-27")
	if err != nil {
		t.Fatalf("History: %v", err)
	}
	if len(h.Decisions) != 100 || h.Count != 160 {
		t.Errorf("%d decisions and count %d, want 100 and 160", len(h.Decisions), h.Count)
	}
	for i := 1; i < len(h.Decisions); i++ {
		if h.Decisions[i].At.After(h.Decisions[i-1].At) {
			t.Fatal("decisions are not newest first")
		}
	}
	if h.Decisions[1].Item != DecisionItemComment {
		t.Error("the merge did not interleave the two lists by time")
	}

	h, err = NewDecisionHistoryService(&kn7HistoryFake{}, WithDecisionHistoryClock(func() time.Time { return now })).History(context.Background(), "2026-11-01")
	if err != nil {
		t.Fatalf("History: %v", err)
	}
	if h.Decisions == nil || len(h.Decisions) != 0 || h.FirstDay != "" || h.Day != "2026-11-01" {
		t.Errorf("an empty day = %+v, want [] and no first day", h)
	}
	if _, err := svc.History(context.Background(), "2026-11-28"); !errors.Is(err, ErrHistoryDay) {
		t.Errorf("tomorrow: %v, want ErrHistoryDay", err)
	}
}
