package service_test

// comment_restore_test.go proves the comment Restore (owner 2026-12-08, asked
// whether a mistaken comment Remove should be undone from the moderator's
// Removed part: "yes"): a removed comment shows again with its reason cleared,
// its flags handled as a Keep handles them, one restore audit row with no
// reason, and the writer's own_comment_restored bell row; it leaves Removed
// and does not come back to Flagged comments. A comment that is not removed,
// that its writer deleted, or whose report is removed is already handled and
// nothing is written; an unknown id is gone; a stale seen_action is refused.
// It reuses the cmmRig of commentmoderation_test.go on a real database.

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"pinalert/internal/service"
	"pinalert/internal/testutil"
)

// restoreState reads what a Restore changes on one comment.
func (m *cmmRig) restoreState(t *testing.T, commentID int64) (state string, reason *string) {
	t.Helper()
	if err := m.pool.QueryRow(context.Background(),
		`SELECT moderation_state, removed_reason FROM comments WHERE id = $1`, commentID).Scan(&state, &reason); err != nil {
		t.Fatalf("reading comment %d: %v", commentID, err)
	}
	return state, reason
}

// bellRows counts the writer's own_comment_restored rows.
func (m *cmmRig) bellRows(t *testing.T, accountID int64) int {
	t.Helper()
	var n int
	if err := m.pool.QueryRow(context.Background(),
		`SELECT count(*) FROM updates WHERE account_id = $1 AND kind = 'own_comment_restored'`, accountID).Scan(&n); err != nil {
		t.Fatalf("counting bell rows: %v", err)
	}
	return n
}

func TestCommentRestore(t *testing.T) {
	m := newCmmRig(t)
	ctx := context.Background()
	rep := m.open(t)

	c := testutil.SeedComment(t, m.pool, testutil.CommentSeed{ReportID: rep, AccountID: m.alice, Body: "mistaken removal"})
	m.flagBy(t, c, m.bob, "spam")
	if err := m.svc.Remove(ctx, m.moderator, c, service.RemovalSpam); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if err := m.svc.RestoreWithMessage(ctx, m.moderator, c, "sorry, my mistake"); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if state, reason := m.restoreState(t, c); state != "clear" || reason != nil {
		t.Errorf("after Restore: state %q reason %v, want clear and no reason", state, reason)
	}
	if got := m.actions(t, c); !reflect.DeepEqual(got, []string{"remove", "restore"}) {
		t.Errorf("audit rows %v, want remove then restore", got)
	}
	var reason *string
	var message string
	if err := m.pool.QueryRow(ctx,
		`SELECT a.reason, m.message FROM comment_moderation_actions a
		   JOIN comment_moderation_action_messages m ON m.action_id = a.id
		  WHERE a.comment_id = $1 AND a.action = 'restore' AND a.moderator_account_id = $2`, c, m.moderator).Scan(&reason, &message); err != nil {
		t.Fatalf("reading the restore audit row: %v", err)
	}
	if reason != nil || message != "sorry, my mistake" {
		t.Errorf("restore audit row: reason %v message %q, want none and the message", reason, message)
	}
	if n := m.bellRows(t, m.alice); n != 1 {
		t.Errorf("the writer has %d own_comment_restored rows, want 1", n)
	}
	if n := m.openFlags(t, c); n != 0 {
		t.Errorf("%d open flags after Restore, want 0", n)
	}
	queue, err := m.svc.Queue(ctx)
	if err != nil {
		t.Fatalf("Queue: %v", err)
	}
	for _, it := range queue {
		if it.ID == c {
			t.Error("the restored comment came back to Flagged comments")
		}
	}
	removed, err := m.svc.Removed(ctx)
	if err != nil {
		t.Fatalf("Removed: %v", err)
	}
	if len(removed.Items) != 0 || removed.Total != 0 {
		t.Errorf("Removed holds %+v after Restore, want nothing", removed.Items)
	}

	// Removed again after new flags: it is back in Removed with only the
	// flag the new Remove closed, not the one the undone Remove closed. A
	// Restore without a message still tells the writer, raising the same row.
	m.flagBy(t, c, m.carol, "abusive")
	if err := m.svc.Remove(ctx, m.moderator, c, service.RemovalAbusive); err != nil {
		t.Fatalf("Remove again: %v", err)
	}
	removed, err = m.svc.Removed(ctx)
	if err != nil {
		t.Fatalf("Removed: %v", err)
	}
	if len(removed.Items) != 1 || removed.Items[0].ID != c {
		t.Fatalf("Removed = %+v, want the comment removed again", removed.Items)
	}
	again := removed.Items[0]
	if again.Flags != 1 || !reflect.DeepEqual(again.FlaggedBy, []string{"carol_c"}) || again.RemovedReason != service.RemovalAbusive {
		t.Errorf("removed again: %d flags by %v, reason %q, want carol_c's one flag and abusive", again.Flags, again.FlaggedBy, again.RemovedReason)
	}
	if again.LastActionID == 0 {
		t.Error("a removed comment carries no last action id")
	}
	if err := m.svc.Restore(service.WithSeenModerationAction(ctx, again.LastActionID), m.moderator, c); err != nil {
		t.Fatalf("Restore with the seen action: %v", err)
	}
	if n := m.bellRows(t, m.alice); n != 1 {
		t.Errorf("the writer has %d own_comment_restored rows, want the one row raised again", n)
	}
}

func TestCommentRestoreRefusals(t *testing.T) {
	m := newCmmRig(t)
	ctx := context.Background()
	rep := m.open(t)
	seed := func(words string) int64 {
		t.Helper()
		return testutil.SeedComment(t, m.pool, testutil.CommentSeed{ReportID: rep, AccountID: m.alice, Body: words})
	}
	remove := func(id int64) {
		t.Helper()
		if err := m.svc.Remove(ctx, m.moderator, id, service.RemovalSpam); err != nil {
			t.Fatalf("Remove %d: %v", id, err)
		}
	}
	refused := func(name string, ctx context.Context, id int64, want error) {
		t.Helper()
		before := m.actions(t, id)
		if err := m.svc.Restore(ctx, m.moderator, id); !errors.Is(err, want) {
			t.Errorf("%s: Restore = %v, want %v", name, err, want)
		}
		if after := m.actions(t, id); !reflect.DeepEqual(after, before) {
			t.Errorf("%s: audit rows %v, want them unchanged %v", name, after, before)
		}
	}

	// Not removed: a clear comment and a kept one.
	refused("clear", ctx, seed("all fine"), service.ErrAlreadyHandled)

	// Removed, then deleted by its writer.
	gone := seed("then deleted")
	remove(gone)
	if _, err := m.pool.Exec(ctx, `UPDATE comments SET deleted_at = now(), body = '' WHERE id = $1`, gone); err != nil {
		t.Fatalf("deleting: %v", err)
	}
	refused("deleted", ctx, gone, service.ErrAlreadyHandled)

	// Already restored once: a second Restore (a double tap, another moderator).
	twice := seed("restored twice")
	remove(twice)
	if err := m.svc.Restore(ctx, m.moderator, twice); err != nil {
		t.Fatalf("first Restore: %v", err)
	}
	refused("restored already", ctx, twice, service.ErrAlreadyHandled)

	// A stale seen_action: the screen was drawn before a newer decision.
	stale := seed("stale screen")
	remove(stale)
	var oldID int64
	if err := m.pool.QueryRow(ctx, `SELECT max(id) - 1 FROM comment_moderation_actions WHERE comment_id = $1`, stale).Scan(&oldID); err != nil {
		t.Fatalf("reading action id: %v", err)
	}
	refused("stale", service.WithSeenModerationAction(ctx, oldID), stale, service.ErrAlreadyHandled)

	// The report it is on was removed.
	onRemoved := seed("on a removed report")
	remove(onRemoved)
	if _, err := m.pool.Exec(ctx, `UPDATE reports SET moderation_state = 'removed', removed_reason = 'spam', removed_at = now() WHERE id = $1`, rep); err != nil {
		t.Fatalf("removing the report: %v", err)
	}
	refused("report removed", ctx, onRemoved, service.ErrAlreadyHandled)
	if state, _ := m.restoreState(t, onRemoved); state != "removed" {
		t.Errorf("the comment on a removed report is %q, want it still removed", state)
	}

	// An unknown id is gone, not handled.
	if err := m.svc.Restore(ctx, m.moderator, 987654321); !errors.Is(err, service.ErrCommentGone) {
		t.Errorf("unknown id: Restore = %v, want ErrCommentGone", err)
	}
	if n := m.bellRows(t, m.alice); n != 1 {
		t.Errorf("the writer has %d own_comment_restored rows, want only the one of the first Restore", n)
	}
}
