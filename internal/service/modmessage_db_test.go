package service

// modmessage_db_test.go proves quick 261127-kn7 (owner 2026-11-27, a message on
// every decision) on a real Postgres. Both moderation services are built with
// their transaction funcs, because the bell row rule needs the decision, its
// message and the bell row in one transaction (one now()). The screener is a
// fake the test switches. The test skips without DATABASE_URL. Every person
// here is made up and uses example.com.

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pinalert/internal/moderation"
	sqlcgen "pinalert/internal/store/sqlc"
	"pinalert/internal/testutil"
)

// kn7DBScreener answers one outcome on demand and counts its calls.
type kn7DBScreener struct {
	outcome string
	calls   int
}

func (s *kn7DBScreener) Screen(_ context.Context, _ string) (moderation.Result, error) {
	s.calls++
	switch s.outcome {
	case "reject":
		return moderation.Result{Model: "test-model", Scores: map[string]float64{"hate": 0.95}}, nil
	case "borderline":
		return moderation.Result{Model: "test-model", Scores: map[string]float64{"hate": 0.5}}, nil
	case "unfinished":
		return moderation.Result{}, fmt.Errorf("provider down")
	}
	return moderation.Result{Model: "test-model", Scores: map[string]float64{"hate": 0.01}}, nil
}

// kn7DBRig is one author, one other person, one moderator and the services.
type kn7DBRig struct {
	pool    *pgxpool.Pool
	q       *sqlcgen.Queries
	scr     *kn7DBScreener
	mods    *ModerationService
	updates *UpdatesService
	author  int64
	other   int64
	mod     int64
}

func newKn7DBRig(t *testing.T) *kn7DBRig {
	t.Helper()
	pool := testutil.NewTestDB(t)
	q := sqlcgen.New(pool)
	r := &kn7DBRig{pool: pool, q: q, scr: &kn7DBScreener{outcome: "clear"}}
	r.author = testutil.SeedReporterAccount(t, pool, "kn7db-author@example.com", "kn7db-author-session")
	r.other = testutil.SeedReporterAccount(t, pool, "kn7db-other@example.com", "kn7db-other-session")
	r.mod = testutil.SeedReporterAccount(t, pool, "kn7db-mod@example.com")
	r.mods = NewModerationService(q, WithModerationTx(PgxModerationTx(pool)), WithModerationScreener(r.scr))
	r.updates = NewUpdatesService(q, nil)
	return r
}

// report stores one report of the author in state.
func (r *kn7DBRig) report(t *testing.T, state string) int64 {
	t.Helper()
	now := time.Now().UTC()
	return testutil.InsertStoredReport(t, r.pool, testutil.StoredReport{
		SessionID: "kn7db-author-session", Category: "flood", Severity: "low",
		Description: "kn7 service report", Latitude: 12.9716, Longitude: 77.5946,
		CreatedAt: now.Add(-time.Hour), ExpiresAt: now.Add(5 * time.Hour), ModerationState: state,
	})
}

// flag puts one open flag of the other person on report.
func (r *kn7DBRig) flag(t *testing.T, report int64) {
	t.Helper()
	testutil.MustExec(t, r.pool, `INSERT INTO report_flags (report_id, account_id, reasons) VALUES ($1, $2, '{spam}')`, report, r.other)
}

func (r *kn7DBRig) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := r.pool.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatalf("counting %q: %v", query, err)
	}
	return n
}

// bell is the reader's own row of kind about report, as List builds it.
func (r *kn7DBRig) bell(t *testing.T, reader int64, kind UpdateKind, report int64) (UpdateItem, bool) {
	t.Helper()
	page, err := r.updates.List(context.Background(), reader, 50)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, it := range page.Items {
		if it.Kind != kind {
			continue
		}
		for _, id := range []*int64{it.ReportID, it.ReviewReportID} {
			if id != nil && *id == report {
				return it, true
			}
		}
		// A row about a withheld report links nowhere; match by the stored row.
		if it.ReportID == nil && it.ReviewReportID == nil && r.count(t, `SELECT count(*) FROM updates WHERE id = $1 AND report_id = $2`, it.ID, report) == 1 {
			return it, true
		}
	}
	return UpdateItem{}, false
}

func TestKn7RemoveWithMessageStoresAndReachesTheAuthor(t *testing.T) {
	r := newKn7DBRig(t)
	ctx := context.Background()
	id := r.report(t, "clear")
	if _, err := r.mods.RemoveWithMessage(ctx, id, r.mod, RemovalFalse, " Please say which road. "); err != nil {
		t.Fatalf("RemoveWithMessage: %v", err)
	}
	if n := r.count(t, `SELECT count(*) FROM moderation_action_messages m JOIN moderation_actions a ON a.id = m.action_id
		WHERE a.report_id = $1 AND a.action = 'remove' AND m.message = 'Please say which road.' AND m.screen = 'clear'`, id); n != 1 {
		t.Errorf("%d clear message rows on the remove, want 1", n)
	}
	it, ok := r.bell(t, r.author, UpdateOwnRemoved, id)
	if !ok || it.ModeratorMessage != "Please say which road." {
		t.Errorf("own_removed = %+v %v, want the words", it, ok)
	}
	if it, ok := r.bell(t, r.other, UpdateOwnRemoved, id); ok {
		t.Errorf("another account has the row: %+v", it)
	}
}

func TestKn7RefusedMessageChangesNothing(t *testing.T) {
	r := newKn7DBRig(t)
	ctx := context.Background()
	id := r.report(t, "clear")
	r.scr.outcome = "reject"
	_, err := r.mods.RemoveWithMessage(ctx, id, r.mod, RemovalFalse, "some words")
	var rejected ModMessageRejectedError
	if !errors.As(err, &rejected) || !errors.Is(err, ErrModMessageRejected) || rejected.Reason != RejectHateful {
		t.Fatalf("err = %v, want ModMessageRejectedError hateful", err)
	}
	if r.scr.calls != 1 {
		t.Errorf("the screener ran %d times, want 1", r.scr.calls)
	}
	if n := r.count(t, `SELECT count(*) FROM moderation_actions WHERE report_id = $1`, id); n != 0 {
		t.Errorf("%d audit rows, want 0", n)
	}
	if n := r.count(t, `SELECT count(*) FROM reports WHERE id = $1 AND moderation_state = 'clear'`, id); n != 1 {
		t.Error("the report moved")
	}
	if n := r.count(t, `SELECT count(*) FROM updates WHERE report_id = $1`, id); n != 0 {
		t.Errorf("%d bell rows, want 0", n)
	}
	for _, act := range []func() error{
		func() error { _, err := r.mods.KeepWithMessage(ctx, id, r.mod, "x words"); return err },
		func() error { _, err := r.mods.RestoreWithMessage(ctx, id, r.mod, "x words"); return err },
		func() error { _, err := r.mods.KeepRemovedWithMessage(ctx, id, r.mod, "x words"); return err },
	} {
		if err := act(); !errors.Is(err, ErrModMessageRejected) {
			t.Errorf("err = %v, want rejected", err)
		}
	}

	for _, outcome := range []string{"borderline", "unfinished"} {
		r.scr.outcome = outcome
		other := r.report(t, "clear")
		if _, err := r.mods.RemoveWithMessage(ctx, other, r.mod, RemovalOther, "words for "+outcome); err != nil {
			t.Fatalf("%s: %v", outcome, err)
		}
		if n := r.count(t, `SELECT count(*) FROM moderation_action_messages WHERE screen = $1 AND message = $2`, outcome, "words for "+outcome); n != 1 {
			t.Errorf("%s: %d stored rows, want 1", outcome, n)
		}
	}
}

func TestKn7KeepWithMessage(t *testing.T) {
	r := newKn7DBRig(t)
	ctx := context.Background()

	showing := r.report(t, "clear")
	r.flag(t, showing)
	if _, err := r.mods.KeepWithMessage(ctx, showing, r.mod, "We looked."); err != nil {
		t.Fatalf("Keep showing: %v", err)
	}
	it, ok := r.bell(t, r.author, UpdateOwnLookedAt, showing)
	if !ok || it.ModeratorMessage != "We looked." || it.Event != OwnLookedAtLine || it.ReportID == nil {
		t.Errorf("own_looked_at = %+v %v, want the words, its line and a link", it, ok)
	}

	hidden := r.report(t, "review")
	r.flag(t, hidden)
	if _, err := r.mods.KeepWithMessage(ctx, hidden, r.mod, "Sorry for the wait."); err != nil {
		t.Fatalf("Keep hidden: %v", err)
	}
	if it, ok := r.bell(t, r.author, UpdateOwnKept, hidden); !ok || it.ModeratorMessage != "Sorry for the wait." {
		t.Errorf("own_kept = %+v %v, want the words", it, ok)
	}
	if n := r.count(t, `SELECT count(*) FROM updates WHERE report_id = $1 AND kind = 'own_looked_at'`, hidden); n != 0 {
		t.Error("a hidden report's Keep wrote own_looked_at")
	}

	plain := r.report(t, "clear")
	r.flag(t, plain)
	if _, err := r.mods.KeepWithMessage(ctx, plain, r.mod, "  "); err != nil {
		t.Fatalf("Keep with no message: %v", err)
	}
	if n := r.count(t, `SELECT count(*) FROM updates WHERE report_id = $1`, plain); n != 0 {
		t.Errorf("a Keep with no message on a showing report wrote %d rows", n)
	}
}

func TestKn7RestoreAndKeepRemovedWithMessage(t *testing.T) {
	r := newKn7DBRig(t)
	ctx := context.Background()
	id := r.report(t, "clear")
	if _, err := r.mods.RemoveWithMessage(ctx, id, r.mod, RemovalFalse, "Words A."); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	testutil.MustExec(t, r.pool, `INSERT INTO report_review_asks (report_id, account_id) VALUES ($1, $2)`, id, r.author)
	if _, err := r.mods.KeepRemovedWithMessage(ctx, id, r.mod, "Words B."); err != nil {
		t.Fatalf("KeepRemoved: %v", err)
	}
	if it, ok := r.bell(t, r.author, UpdateOwnStaysRemoved, id); !ok || it.ModeratorMessage != "Words B." {
		t.Errorf("own_stays_removed = %+v %v", it, ok)
	}
	if it, ok := r.bell(t, r.author, UpdateOwnRemoved, id); !ok || it.ModeratorMessage != "Words A." {
		t.Errorf("own_removed = %+v %v, want the older words", it, ok)
	}
	box, err := NewReviewAskService(r.q, nil).State(ctx, r.author, id)
	if err != nil || box.ModeratorMessage != "Words B." {
		t.Errorf("box = %+v %v, want B", box, err)
	}
	if _, err := r.mods.RestoreWithMessage(ctx, id, r.mod, "Words C."); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if it, ok := r.bell(t, r.author, UpdateOwnRestored, id); !ok || it.ModeratorMessage != "Words C." {
		t.Errorf("own_restored = %+v %v", it, ok)
	}
}

func TestKn7OldMethodsWriteNoMessage(t *testing.T) {
	r := newKn7DBRig(t)
	ctx := context.Background()
	a := r.report(t, "clear")
	r.flag(t, a)
	if _, err := r.mods.Keep(ctx, a, r.mod); err != nil {
		t.Fatalf("Keep: %v", err)
	}
	b := r.report(t, "clear")
	if _, err := r.mods.Remove(ctx, b, r.mod, RemovalSpam); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	testutil.MustExec(t, r.pool, `INSERT INTO report_review_asks (report_id, account_id) VALUES ($1, $2)`, b, r.author)
	if _, err := r.mods.KeepRemoved(ctx, b, r.mod); err != nil {
		t.Fatalf("KeepRemoved: %v", err)
	}
	if _, err := r.mods.Restore(ctx, b, r.mod); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if n := r.count(t, `SELECT count(*) FROM moderation_action_messages`); n != 0 {
		t.Errorf("%d message rows, want 0", n)
	}
	if r.scr.calls != 0 {
		t.Errorf("the screener ran %d times for no message, want 0", r.scr.calls)
	}
	if it, ok := r.bell(t, r.author, UpdateOwnRestored, b); !ok || it.ModeratorMessage != "" {
		t.Errorf("own_restored = %+v %v, want no words", it, ok)
	}
}

// TestKn7CommentDecisionsTellTheWriter: comment Keep and Remove with a message
// write the message row and the writer's own row in the decision's
// transaction, and List shows the words on it; a refused message writes
// nothing.
//
// Amended 2026-11-27 (owner, quick 261127-qub, "yes" to telling the writer):
// renamed from TestKn7CommentDecisionsTellTheWriterOnlyWithAMessage, because
// a Remove now always tells the writer, with its reason as "Why: ..."; a Keep
// with no message still gives no row.
func TestKn7CommentDecisionsTellTheWriter(t *testing.T) {
	r := newKn7DBRig(t)
	ctx := context.Background()
	cms := NewCommentModerationService(r.q, PgxCommentModerationTx(r.pool), nil, WithCommentModerationScreener(r.scr))
	report := r.report(t, "clear")
	flagged := func() int64 {
		id := testutil.SeedComment(t, r.pool, testutil.CommentSeed{ReportID: report, AccountID: r.other})
		testutil.SeedCommentFlag(t, r.pool, id, r.author)
		return id
	}

	kept := flagged()
	if err := cms.KeepWithMessage(ctx, r.mod, kept, "It stays."); err != nil {
		t.Fatalf("KeepWithMessage: %v", err)
	}
	it, ok := r.bell(t, r.other, UpdateOwnCommentKept, report)
	if !ok || it.ModeratorMessage != "It stays." || it.Event != OwnCommentKeptLine {
		t.Errorf("own_comment_kept = %+v %v", it, ok)
	}
	if _, ok := r.bell(t, r.author, UpdateOwnCommentKept, report); ok {
		t.Error("the report's author got the writer's row")
	}

	// Amended 2026-11-27 (owner, quick 261127-qub): a comment Remove needs one
	// of the five reasons.
	removed := flagged()
	if err := cms.RemoveWithMessage(ctx, r.mod, removed, RemovalAbusive, "Please be kind."); err != nil {
		t.Fatalf("RemoveWithMessage: %v", err)
	}
	it, ok = r.bell(t, r.other, UpdateOwnCommentRemoved, report)
	if !ok || it.ModeratorMessage != "Please be kind." || it.Event != OwnCommentRemovedLine || it.Why != "Why: Abusive" {
		t.Errorf("own_comment_removed = %+v %v, want the words and Why: Abusive", it, ok)
	}
	if n := r.count(t, `SELECT count(*) FROM comment_moderation_action_messages`); n != 2 {
		t.Errorf("%d comment message rows, want 2", n)
	}

	testutil.MustExec(t, r.pool, `DELETE FROM updates WHERE account_id = $1`, r.other)
	if err := cms.Keep(ctx, r.mod, flagged()); err != nil {
		t.Fatalf("Keep: %v", err)
	}
	if n := r.count(t, `SELECT count(*) FROM updates WHERE account_id = $1`, r.other); n != 0 {
		t.Errorf("a Keep with no message gave the writer %d rows, want 0", n)
	}
	if err := cms.RemoveWithMessage(ctx, r.mod, flagged(), RemovalDangerous, " "); err != nil {
		t.Fatalf("Remove with no message: %v", err)
	}
	// Amended 2026-11-27 (owner, quick 261127-qub): the owner's choice is made,
	// so the Remove with no message gives the writer exactly one
	// own_comment_removed row, with Why from its reason and no message.
	if n := r.count(t, `SELECT count(*) FROM updates WHERE account_id = $1`, r.other); n != 1 {
		t.Errorf("a Remove with no message gave the writer %d rows, want 1", n)
	}
	it, ok = r.bell(t, r.other, UpdateOwnCommentRemoved, report)
	if !ok || it.Why != "Why: Dangerous" || it.ModeratorMessage != "" {
		t.Errorf("own_comment_removed with no message = %+v %v, want Why: Dangerous and no words", it, ok)
	}
	if n := r.count(t, `SELECT count(*) FROM updates WHERE account_id = $1 AND kind LIKE 'own_comment_%'`, r.author); n != 0 {
		t.Errorf("the report's author got %d own comment rows, want 0", n)
	}
	testutil.MustExec(t, r.pool, `DELETE FROM updates WHERE account_id = $1`, r.other)

	r.scr.outcome = "reject"
	refused := flagged()
	before := r.count(t, `SELECT count(*) FROM comment_moderation_actions`)
	if err := cms.RemoveWithMessage(ctx, r.mod, refused, RemovalAbusive, "bad words"); !errors.Is(err, ErrModMessageRejected) {
		t.Fatalf("err = %v, want rejected", err)
	}
	if n := r.count(t, `SELECT count(*) FROM comment_moderation_actions`); n != before {
		t.Error("a refused comment message wrote an audit row")
	}
	if n := r.count(t, `SELECT count(*) FROM comments WHERE id = $1 AND moderation_state = 'clear'`, refused); n != 1 {
		t.Error("a refused comment message moved the comment")
	}
	if n := r.count(t, `SELECT count(*) FROM updates WHERE account_id = $1`, r.other); n != 0 {
		t.Error("a refused comment message wrote a bell row")
	}
}
