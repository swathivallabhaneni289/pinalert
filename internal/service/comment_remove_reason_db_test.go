package service

// comment_remove_reason_db_test.go proves quick 261127-qub (owner 2026-11-27:
// "when i remove it should give me a text box for the moderator to explain why
// or like maybe multiple choice of why i removed that") on a real Postgres: a
// comment Remove needs one of the five reasons, checked before the message is
// screened and before anything is read or written, and the reason is stored on
// the comment and on its audit row; a Keep stores none. It reuses the kn7
// rig. The test skips without DATABASE_URL. Every person here is made up and
// uses example.com.

import (
	"context"
	"errors"
	"testing"

	"pinalert/internal/testutil"
)

func TestQubCommentRemoveNeedsAReason(t *testing.T) {
	r := newKn7DBRig(t)
	ctx := context.Background()
	cms := NewCommentModerationService(r.q, PgxCommentModerationTx(r.pool), nil, WithCommentModerationScreener(r.scr))
	report := r.report(t, "clear")
	flagged := func() int64 {
		id := testutil.SeedComment(t, r.pool, testutil.CommentSeed{ReportID: report, AccountID: r.other})
		testutil.SeedCommentFlag(t, r.pool, id, r.author)
		return id
	}

	refused := flagged()
	for _, bad := range []RemovalReason{"", RemovalTextCheck, "Spam", "spam "} {
		if err := cms.RemoveWithMessage(ctx, r.mod, refused, bad, "Please be kind."); !errors.Is(err, ErrRemovalReasonMissing) {
			t.Errorf("RemoveWithMessage with reason %q = %v, want ErrRemovalReasonMissing", bad, err)
		}
		if err := cms.Remove(ctx, r.mod, refused, bad); !errors.Is(err, ErrRemovalReasonMissing) {
			t.Errorf("Remove with reason %q = %v, want ErrRemovalReasonMissing", bad, err)
		}
	}
	if r.scr.calls != 0 {
		t.Errorf("the screener ran %d times for a Remove with no valid reason, want 0", r.scr.calls)
	}
	for what, query := range map[string]string{
		"audit rows":   `SELECT count(*) FROM comment_moderation_actions WHERE comment_id = $1`,
		"message rows": `SELECT count(*) FROM comment_moderation_action_messages m JOIN comment_moderation_actions a ON a.id = m.action_id WHERE a.comment_id = $1`,
		"moved state":  `SELECT count(*) FROM comments WHERE id = $1 AND (moderation_state <> 'clear' OR removed_reason IS NOT NULL)`,
		"closed flags": `SELECT count(*) FROM comment_flags WHERE comment_id = $1 AND dismissed_at IS NOT NULL`,
	} {
		if n := r.count(t, query, refused); n != 0 {
			t.Errorf("a Remove with no valid reason left %d %s, want 0", n, what)
		}
	}
	if n := r.count(t, `SELECT count(*) FROM updates WHERE account_id = $1`, r.other); n != 0 {
		t.Errorf("a Remove with no valid reason gave the writer %d bell rows, want 0", n)
	}

	if err := cms.RemoveWithMessage(ctx, r.mod, refused, RemovalAbusive, "Please be kind."); err != nil {
		t.Fatalf("RemoveWithMessage abusive: %v", err)
	}
	if n := r.count(t, `SELECT count(*) FROM comments WHERE id = $1 AND moderation_state = 'removed' AND removed_reason = 'abusive'`, refused); n != 1 {
		t.Error("the removed comment does not carry removed_reason abusive")
	}
	if n := r.count(t, `SELECT count(*) FROM comment_moderation_actions WHERE comment_id = $1 AND action = 'remove' AND reason = 'abusive'`, refused); n != 1 {
		t.Error("the Remove audit row does not carry reason abusive")
	}

	kept := flagged()
	if err := cms.Keep(ctx, r.mod, kept); err != nil {
		t.Fatalf("Keep: %v", err)
	}
	if n := r.count(t, `SELECT count(*) FROM comment_moderation_actions WHERE comment_id = $1 AND action = 'keep' AND reason IS NULL`, kept); n != 1 {
		t.Error("the Keep audit row carries a reason")
	}
	if n := r.count(t, `SELECT count(*) FROM comments WHERE id = $1 AND removed_reason IS NULL`, kept); n != 1 {
		t.Error("a kept comment carries a removed_reason")
	}
}
