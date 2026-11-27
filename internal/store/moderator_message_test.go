package store_test

// moderator_message_test.go proves the store side of quick 261127-kn7 (owner
// 2026-11-27, a message on every decision) against a real Postgres through
// the generated code: the amended audit inserts write the message row in the
// same statement, the bell reads find each decision with its message, the own
// row inserts move a row that is already there, and the review ask box reads
// the message under its rule. Helpers carry the prefix kn7. Every person here
// is made up and uses example.com.

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	sqlcgen "pinalert/internal/store/sqlc"
	"pinalert/internal/testutil"
)

// kn7Rig is one author with one report and one moderator.
type kn7Rig struct {
	pool   *pgxpool.Pool
	q      *sqlcgen.Queries
	author int64
	mod    int64
	report int64
}

func newKn7Rig(t *testing.T) *kn7Rig {
	t.Helper()
	pool := testutil.NewTestDB(t)
	r := &kn7Rig{pool: pool, q: sqlcgen.New(pool)}
	r.author = testutil.SeedReporterAccount(t, pool, "kn7-author@example.com", "kn7-author-session")
	r.mod = testutil.SeedReporterAccount(t, pool, "kn7-mod@example.com")
	r.report = r.newReport(t)
	return r
}

func (r *kn7Rig) newReport(t *testing.T) int64 {
	t.Helper()
	now := time.Now().UTC()
	return testutil.InsertStoredReport(t, r.pool, testutil.StoredReport{
		SessionID: "kn7-author-session", Category: "flood", Severity: "low",
		Description: "kn7 store report", Latitude: 12.9716, Longitude: 77.5946,
		CreatedAt: now.Add(-time.Hour), ExpiresAt: now.Add(5 * time.Hour),
	})
}

func (r *kn7Rig) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := r.pool.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatalf("counting %q: %v", query, err)
	}
	return n
}

// act writes one report decision through the amended insert.
func (r *kn7Rig) act(t *testing.T, report int64, action string, message, screen *string) {
	t.Helper()
	var reason *string
	if action == "remove" {
		s := "false"
		reason = &s
	}
	if err := r.q.InsertModerationAction(context.Background(), sqlcgen.InsertModerationActionParams{
		ReportID: report, ModeratorAccountID: r.mod, Action: action, Reason: reason,
		Message: message, MessageScreen: screen,
	}); err != nil {
		t.Fatalf("InsertModerationAction %s: %v", action, err)
	}
}

func kn7Str(s string) *string { return &s }

// TestKn7InsertModerationActionWritesTheMessageRow: with a message the one
// statement writes the audit row and the message row with its screen; without
// one only the audit row.
func TestKn7InsertModerationActionWritesTheMessageRow(t *testing.T) {
	r := newKn7Rig(t)
	r.act(t, r.report, "keep", kn7Str("Looked at it."), kn7Str("borderline"))
	r.act(t, r.report, "remove", nil, nil)
	if n := r.count(t, `SELECT count(*) FROM moderation_actions WHERE report_id = $1`, r.report); n != 2 {
		t.Fatalf("%d audit rows, want 2", n)
	}
	if n := r.count(t, `SELECT count(*) FROM moderation_action_messages m JOIN moderation_actions a ON a.id = m.action_id
		WHERE a.report_id = $1 AND a.action = 'keep' AND m.message = 'Looked at it.' AND m.screen = 'borderline'`, r.report); n != 1 {
		t.Errorf("%d message rows on the keep, want 1", n)
	}
	if n := r.count(t, `SELECT count(*) FROM moderation_action_messages`); n != 1 {
		t.Errorf("%d message rows in all, want 1 (the remove had none)", n)
	}
}

// TestKn7ModeratorMessagesForReports: every decision of the given reports,
// newest first per report, with NULL where no message was written, and nothing
// of another report.
func TestKn7ModeratorMessagesForReports(t *testing.T) {
	r := newKn7Rig(t)
	other := r.newReport(t)
	r.act(t, r.report, "remove", kn7Str("First words."), kn7Str("clear"))
	r.act(t, r.report, "restore", nil, nil)
	r.act(t, other, "keep", kn7Str("Other words."), kn7Str("clear"))
	rows, err := r.q.ModeratorMessagesForReports(context.Background(), []int64{r.report})
	if err != nil {
		t.Fatalf("ModeratorMessagesForReports: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("%d rows, want 2: %+v", len(rows), rows)
	}
	if rows[0].Action != "restore" || rows[0].Message != nil {
		t.Errorf("first row = %+v, want the restore with no message", rows[0])
	}
	if rows[1].Action != "remove" || rows[1].Message == nil || *rows[1].Message != "First words." {
		t.Errorf("second row = %+v, want the remove with its words", rows[1])
	}
	if rows[0].CreatedAt.Before(rows[1].CreatedAt) {
		t.Error("rows are not newest first")
	}
}

// TestKn7InsertOwnReportUpdateStillMoves: an own row that is already there
// moves to now, unread, with a fresh id, and is never doubled.
func TestKn7InsertOwnReportUpdateStillMoves(t *testing.T) {
	r := newKn7Rig(t)
	ctx := context.Background()
	for _, kind := range []string{"own_looked_at", "own_removed"} {
		if _, err := r.q.InsertOwnReportUpdate(ctx, sqlcgen.InsertOwnReportUpdateParams{ReportID: r.report, Kind: kind}); err != nil {
			t.Fatalf("first %s: %v", kind, err)
		}
		var firstID int64
		if err := r.pool.QueryRow(ctx, `SELECT id FROM updates WHERE report_id = $1 AND kind = $2`, r.report, kind).Scan(&firstID); err != nil {
			t.Fatalf("reading %s: %v", kind, err)
		}
		testutil.MustExec(t, r.pool, `UPDATE updates SET read_at = now(), created_at = now() - interval '1 hour' WHERE id = $1`, firstID)
		if _, err := r.q.InsertOwnReportUpdate(ctx, sqlcgen.InsertOwnReportUpdateParams{ReportID: r.report, Kind: kind}); err != nil {
			t.Fatalf("second %s: %v", kind, err)
		}
		if n := r.count(t, `SELECT count(*) FROM updates WHERE report_id = $1 AND kind = $2`, r.report, kind); n != 1 {
			t.Errorf("%s: %d rows, want 1", kind, n)
		}
		if n := r.count(t, `SELECT count(*) FROM updates WHERE report_id = $1 AND kind = $2 AND id > $3
			AND read_at IS NULL AND created_at > now() - interval '1 minute'`, r.report, kind, firstID); n != 1 {
			t.Errorf("%s did not move to now, unread, with a new id", kind)
		}
	}
}

// TestKn7ReviewAskFactsMessageRule: the box reads the newest message on a
// remove or keep_removed decision since the newest restore.
func TestKn7ReviewAskFactsMessageRule(t *testing.T) {
	r := newKn7Rig(t)
	ctx := context.Background()
	box := func() *string {
		t.Helper()
		f, err := r.q.ReviewAskFacts(ctx, r.report)
		if err != nil {
			t.Fatalf("ReviewAskFacts: %v", err)
		}
		return f.ModeratorMessage
	}
	if got := box(); got != nil {
		t.Fatalf("no decision yet gives %q, want NULL", *got)
	}
	r.act(t, r.report, "remove", kn7Str("Words A."), kn7Str("clear"))
	r.act(t, r.report, "keep_removed", nil, nil)
	if got := box(); got == nil || *got != "Words A." {
		t.Errorf("remove A then keep removed with none gives %v, want A", got)
	}
	r.act(t, r.report, "keep_removed", kn7Str("Words B."), kn7Str("clear"))
	if got := box(); got == nil || *got != "Words B." {
		t.Errorf("keep removed B gives %v, want B", got)
	}
	r.act(t, r.report, "restore", kn7Str("Words C."), kn7Str("clear"))
	r.act(t, r.report, "remove", nil, nil)
	if got := box(); got != nil {
		t.Errorf("restore then remove with none gives %q, want NULL", *got)
	}
}

// kn7Comment seeds one comment of account on report.
func (r *kn7Rig) kn7Comment(t *testing.T, report, account int64) int64 {
	t.Helper()
	return testutil.SeedComment(t, r.pool, testutil.CommentSeed{ReportID: report, AccountID: account})
}

// TestKn7CommentDecisionsAndTheWritersRow: the amended comment insert writes
// the message row in the same statement, CommentModeratorMessagesForAccount
// reads only the given account's comments, and InsertOwnCommentUpdate writes
// for the writer, nothing for a deleted writer, and moves a repeated row to
// now as unread with a fresh id.
func TestKn7CommentDecisionsAndTheWritersRow(t *testing.T) {
	r := newKn7Rig(t)
	ctx := context.Background()
	writer := testutil.SeedReporterAccount(t, r.pool, "kn7-writer@example.com")
	other := testutil.SeedReporterAccount(t, r.pool, "kn7-other@example.com")
	mine := r.kn7Comment(t, r.report, writer)
	theirs := r.kn7Comment(t, r.report, other)
	insert := func(comment int64, action string, message *string) {
		t.Helper()
		var screen *string
		if message != nil {
			screen = kn7Str("clear")
		}
		if err := r.q.InsertCommentModerationAction(ctx, sqlcgen.InsertCommentModerationActionParams{
			CommentID: comment, ModeratorAccountID: r.mod, Action: action, Message: message, MessageScreen: screen,
		}); err != nil {
			t.Fatalf("InsertCommentModerationAction: %v", err)
		}
	}
	insert(mine, "keep", kn7Str("Kept, thanks."))
	insert(mine, "remove", nil)
	insert(theirs, "remove", kn7Str("Not yours."))
	if n := r.count(t, `SELECT count(*) FROM comment_moderation_actions`); n != 3 {
		t.Fatalf("%d audit rows, want 3", n)
	}
	if n := r.count(t, `SELECT count(*) FROM comment_moderation_action_messages`); n != 2 {
		t.Errorf("%d message rows, want 2", n)
	}
	rows, err := r.q.CommentModeratorMessagesForAccount(ctx, sqlcgen.CommentModeratorMessagesForAccountParams{AccountID: writer, ReportIds: []int64{r.report}})
	if err != nil {
		t.Fatalf("CommentModeratorMessagesForAccount: %v", err)
	}
	if len(rows) != 2 || rows[0].Action != "remove" || rows[0].Message != nil || rows[1].Action != "keep" ||
		rows[1].Message == nil || *rows[1].Message != "Kept, thanks." {
		t.Errorf("rows = %+v, want the writer's two decisions newest first", rows)
	}
	for _, row := range rows {
		if row.Message != nil && *row.Message == "Not yours." {
			t.Error("another account's comment decision was read")
		}
	}

	n, err := r.q.InsertOwnCommentUpdate(ctx, sqlcgen.InsertOwnCommentUpdateParams{Kind: "own_comment_kept", CommentID: mine})
	if err != nil || n != 1 {
		t.Fatalf("InsertOwnCommentUpdate: %d %v", n, err)
	}
	if c := r.count(t, `SELECT count(*) FROM updates WHERE account_id = $1 AND report_id = $2 AND kind = 'own_comment_kept'`, writer, r.report); c != 1 {
		t.Errorf("%d writer rows, want 1", c)
	}
	var firstID int64
	if err := r.pool.QueryRow(ctx, `SELECT id FROM updates WHERE account_id = $1 AND kind = 'own_comment_kept'`, writer).Scan(&firstID); err != nil {
		t.Fatalf("reading the row: %v", err)
	}
	testutil.MustExec(t, r.pool, `UPDATE updates SET read_at = now(), created_at = now() - interval '1 hour' WHERE id = $1`, firstID)
	if _, err := r.q.InsertOwnCommentUpdate(ctx, sqlcgen.InsertOwnCommentUpdateParams{Kind: "own_comment_kept", CommentID: mine}); err != nil {
		t.Fatalf("repeat: %v", err)
	}
	if c := r.count(t, `SELECT count(*) FROM updates WHERE account_id = $1 AND kind = 'own_comment_kept' AND id > $2
		AND read_at IS NULL AND created_at > now() - interval '1 minute'`, writer, firstID); c != 1 {
		t.Error("the repeated row did not move to now, unread, with a new id")
	}
	if c := r.count(t, `SELECT count(*) FROM updates WHERE account_id = $1 AND kind = 'own_comment_kept'`, writer); c != 1 {
		t.Errorf("%d rows after the repeat, want 1", c)
	}
	if c := r.count(t, `SELECT count(*) FROM updates WHERE account_id <> $1 AND kind LIKE 'own_comment_%'`, writer); c != 0 {
		t.Errorf("%d rows for someone else, want 0", c)
	}

	testutil.MustExec(t, r.pool, `UPDATE accounts SET deleted_at = now() WHERE id = $1`, other)
	if n, err := r.q.InsertOwnCommentUpdate(ctx, sqlcgen.InsertOwnCommentUpdateParams{Kind: "own_comment_removed", CommentID: theirs}); err != nil || n != 0 {
		t.Errorf("a deleted writer: %d rows %v, want none", n, err)
	}
}
