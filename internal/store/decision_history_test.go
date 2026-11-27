package store_test

// decision_history_test.go proves the History queries of quick 261127-kn7
// against a real Postgres: one day window, newest first, at most the limit,
// with the message, its screen, the moderator's name, a deleted comment and
// the newest decision on each item; the uncapped count; the first decision.
// Every person here is made up and uses example.com.

import (
	"context"
	"testing"
	"time"

	sqlcgen "pinalert/internal/store/sqlc"
	"pinalert/internal/testutil"
)

func TestKn7DecisionHistoryQueries(t *testing.T) {
	r := newKn7Rig(t)
	ctx := context.Background()
	empty, err := r.q.DecisionHistoryFirstAt(ctx)
	if err != nil || empty.HasDecision {
		t.Fatalf("empty tables: %+v %v, want no decision", empty, err)
	}
	testutil.MustExec(t, r.pool, `UPDATE accounts SET display_name = 'Asha Mod' WHERE id = $1`, r.mod)
	writer := testutil.SeedReporterAccount(t, r.pool, "kn7-hist-writer@example.com")
	comment := testutil.SeedComment(t, r.pool, testutil.CommentSeed{ReportID: r.report, AccountID: writer})

	dayStart := time.Date(2026, 11, 20, 18, 30, 0, 0, time.UTC) // 2026-11-21 00:00 India time
	dayEnd := dayStart.Add(24 * time.Hour)
	r.act(t, r.report, "keep", nil, nil)
	r.act(t, r.report, "remove", kn7Str("Words."), kn7Str("borderline"))
	r.act(t, r.report, "restore", nil, nil)
	if err := r.q.InsertCommentModerationAction(ctx, sqlcgen.InsertCommentModerationActionParams{
		CommentID: comment, ModeratorAccountID: r.mod, Action: "keep", Message: kn7Str("Fine."), MessageScreen: kn7Str("clear"),
	}); err != nil {
		t.Fatalf("comment action: %v", err)
	}
	// keep just before the day, remove at its first instant, restore at its last.
	testutil.MustExec(t, r.pool, `UPDATE moderation_actions SET created_at = $1 WHERE action = 'keep'`, dayStart.Add(-time.Microsecond))
	testutil.MustExec(t, r.pool, `UPDATE moderation_actions SET created_at = $1 WHERE action = 'remove'`, dayStart)
	testutil.MustExec(t, r.pool, `UPDATE moderation_actions SET created_at = $1 WHERE action = 'restore'`, dayEnd.Add(-time.Microsecond))
	testutil.MustExec(t, r.pool, `UPDATE comment_moderation_actions SET created_at = $1`, dayStart.Add(time.Hour))
	testutil.MustExec(t, r.pool, `UPDATE comments SET deleted_at = now(), body = '' WHERE id = $1`, comment)

	rows, err := r.q.ReportDecisionHistory(ctx, sqlcgen.ReportDecisionHistoryParams{DayStart: dayStart, DayEnd: dayEnd, RowLimit: 100})
	if err != nil {
		t.Fatalf("ReportDecisionHistory: %v", err)
	}
	if len(rows) != 2 || rows[0].Action != "restore" || rows[1].Action != "remove" {
		t.Fatalf("rows = %+v, want restore then remove", rows)
	}
	if rows[0].Message != nil || rows[1].Message == nil || *rows[1].Message != "Words." || *rows[1].MessageScreen != "borderline" {
		t.Errorf("messages = %v %v", rows[0].Message, rows[1].Message)
	}
	if rows[1].Reason == nil || *rows[1].Reason != "false" || rows[1].DecidedBy == nil || *rows[1].DecidedBy != "Asha Mod" {
		t.Errorf("remove row = %+v", rows[1])
	}
	var newest int64
	if err := r.pool.QueryRow(ctx, `SELECT max(id) FROM moderation_actions WHERE report_id = $1`, r.report).Scan(&newest); err != nil {
		t.Fatal(err)
	}
	if rows[0].ItemLastActionID != newest || rows[1].ItemLastActionID != newest {
		t.Errorf("item_last_action_id = %d %d, want %d", rows[0].ItemLastActionID, rows[1].ItemLastActionID, newest)
	}
	limited, err := r.q.ReportDecisionHistory(ctx, sqlcgen.ReportDecisionHistoryParams{DayStart: dayStart, DayEnd: dayEnd, RowLimit: 1})
	if err != nil || len(limited) != 1 || limited[0].Action != "restore" {
		t.Errorf("limit 1 = %+v %v", limited, err)
	}

	crows, err := r.q.CommentDecisionHistory(ctx, sqlcgen.CommentDecisionHistoryParams{DayStart: dayStart, DayEnd: dayEnd, RowLimit: 100})
	if err != nil || len(crows) != 1 {
		t.Fatalf("CommentDecisionHistory: %+v %v", crows, err)
	}
	if c := crows[0]; !c.Deleted || c.Body != "" || c.ReportID != r.report || c.Message == nil || *c.Message != "Fine." || c.ItemLastActionID != c.ID {
		t.Errorf("comment row = %+v", c)
	}

	counts, err := r.q.DecisionHistoryCounts(ctx, sqlcgen.DecisionHistoryCountsParams{DayStart: dayStart, DayEnd: dayEnd})
	if err != nil || counts.ReportCount != 2 || counts.CommentCount != 1 {
		t.Errorf("counts = %+v %v, want 2 and 1", counts, err)
	}
	first, err := r.q.DecisionHistoryFirstAt(ctx)
	if err != nil || !first.HasDecision || !first.FirstAt.Equal(dayStart.Add(-time.Microsecond)) {
		t.Errorf("first = %+v %v, want the keep just before the day", first, err)
	}

	// A scrubbed moderator account reads as no name.
	testutil.MustExec(t, r.pool, `UPDATE accounts SET display_name = NULL, deleted_at = now() WHERE id = $1`, r.mod)
	rows, err = r.q.ReportDecisionHistory(ctx, sqlcgen.ReportDecisionHistoryParams{DayStart: dayStart, DayEnd: dayEnd, RowLimit: 100})
	if err != nil || rows[0].DecidedBy != nil {
		t.Errorf("after the scrub: %+v %v, want no name", rows, err)
	}
}
