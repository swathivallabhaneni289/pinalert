package service_test

// removed_comments_test.go proves which comments the Removed part lists under
// Comments (owner 2026-12-08: "i think removed comments should also be placed
// in the removed section in the moderator and it should have a dropdown for
// comments and reports"): a comment a moderator removed in the last 30 days,
// newest removal first, with the reason, who removed it and the flags the
// Remove closed. A kept or clear comment, an older removal, a word check
// removal (no moderator decided it, as History leaves it out) and a deleted
// comment are not listed. It reuses the cmmRig of commentmoderation_test.go
// and runs on a real database.

import (
	"context"
	"reflect"
	"testing"

	"pinalert/internal/service"
	"pinalert/internal/testutil"
)

func TestRemovedCommentsLists(t *testing.T) {
	m := newCmmRig(t)
	ctx := context.Background()
	rep := m.open(t)
	if _, err := m.pool.Exec(ctx, `UPDATE accounts SET display_name = 'Asha' WHERE id = $1`, m.moderator); err != nil {
		t.Fatalf("naming the moderator: %v", err)
	}
	seed := func(by int64, words string) int64 {
		t.Helper()
		return testutil.SeedComment(t, m.pool, testutil.CommentSeed{ReportID: rep, AccountID: by, Body: words})
	}
	remove := func(id int64, reason service.RemovalReason) {
		t.Helper()
		if err := m.svc.Remove(ctx, m.moderator, id, reason); err != nil {
			t.Fatalf("Remove %d: %v", id, err)
		}
	}

	// Listed: flagged twice, one flag with a note, then removed as spam.
	spam := seed(m.alice, "buy phones here")
	m.flagBy(t, spam, m.bob, "spam")
	if _, err := m.pool.Exec(ctx,
		`INSERT INTO comment_flags (comment_id, account_id, reasons, note) VALUES ($1, $2, $3, 'it sells phones')`,
		spam, m.carol, []string{"spam", "abusive"}); err != nil {
		t.Fatalf("flagging with a note: %v", err)
	}
	remove(spam, service.RemovalSpam)

	// Listed: kept once, flagged again and removed; only the flag the Remove
	// closed counts, not the one the Keep closed.
	again := seed(m.bob, "second time")
	m.flagBy(t, again, m.alice, "dangerous")
	if err := m.svc.Keep(ctx, m.moderator, again); err != nil {
		t.Fatalf("Keep: %v", err)
	}
	m.flagBy(t, again, m.carol, "abusive")
	remove(again, service.RemovalAbusive)

	// Not listed: kept, clear, an older removal, a word check removal and a
	// deleted one.
	kept := seed(m.alice, "kept words")
	m.flagBy(t, kept, m.bob, "spam")
	if err := m.svc.Keep(ctx, m.moderator, kept); err != nil {
		t.Fatalf("Keep: %v", err)
	}
	clear := seed(m.alice, "all fine")
	old := seed(m.alice, "long ago")
	remove(old, service.RemovalSpam)
	if _, err := m.pool.Exec(ctx,
		`UPDATE comment_moderation_actions SET created_at = now() - interval '31 days' WHERE comment_id = $1`, old); err != nil {
		t.Fatalf("aging the removal: %v", err)
	}
	wordCheck := testutil.SeedComment(t, m.pool, testutil.CommentSeed{ReportID: rep, AccountID: m.alice, Body: "word check", State: "removed"})
	gone := seed(m.alice, "then deleted")
	remove(gone, service.RemovalSpam)
	if _, err := m.pool.Exec(ctx, `UPDATE comments SET deleted_at = now(), body = '' WHERE id = $1`, gone); err != nil {
		t.Fatalf("deleting: %v", err)
	}

	got, err := m.svc.Removed(ctx)
	if err != nil {
		t.Fatalf("Removed: %v", err)
	}
	ids := []int64{}
	for _, it := range got.Items {
		ids = append(ids, it.ID)
	}
	// Newest removal first: again was removed after spam.
	if want := []int64{again, spam}; !reflect.DeepEqual(ids, want) {
		t.Fatalf("Removed lists %v, want %v (not kept %d, clear %d, old %d, word check %d, deleted %d)",
			ids, want, kept, clear, old, wordCheck, gone)
	}
	if got.Total != 2 {
		t.Errorf("Total = %d, want 2", got.Total)
	}

	first := got.Items[1]
	if first.Words != "buy phones here" || first.ReportID != rep || first.Category != "flood" || first.ThreadID != 0 {
		t.Errorf("spam item: words %q report %d category %q thread %d", first.Words, first.ReportID, first.Category, first.ThreadID)
	}
	if first.RemovedReason != service.RemovalSpam || first.DecidedBy != "Asha" || first.RemovedAt.IsZero() {
		t.Errorf("spam item: reason %q by %q at %v, want spam by Asha", first.RemovedReason, first.DecidedBy, first.RemovedAt)
	}
	if first.PostedBy != "alice_w" {
		t.Errorf("spam item: posted by %q, want alice_w", first.PostedBy)
	}
	// bob's name is still pending, so the rule shows New member.
	if first.Flags != 2 || !reflect.DeepEqual(first.FlaggedBy, []string{"carol_c", service.CommentAuthorNewMember}) {
		t.Errorf("spam item: %d flags by %v, want 2 by carol_c and New member", first.Flags, first.FlaggedBy)
	}
	counts := map[string]int64{}
	for _, c := range first.FlagCounts {
		counts[string(c.Reason)] = c.Count
	}
	if !reflect.DeepEqual(counts, map[string]int64{"spam": 2, "abusive": 1}) {
		t.Errorf("spam item: flag counts %v, want spam 2 abusive 1", first.FlagCounts)
	}
	if len(first.FlagNotes) != 1 || first.FlagNotes[0].Note != "it sells phones" {
		t.Errorf("spam item: notes %+v, want the one note", first.FlagNotes)
	}

	second := got.Items[0]
	if second.RemovedReason != service.RemovalAbusive || second.PostedBy != service.CommentAuthorNewMember {
		t.Errorf("again item: reason %q posted by %q", second.RemovedReason, second.PostedBy)
	}
	if second.Flags != 1 || !reflect.DeepEqual(second.FlaggedBy, []string{"carol_c"}) {
		t.Errorf("again item: %d flags by %v, want only carol_c's, the flag the Remove closed", second.Flags, second.FlaggedBy)
	}
	if len(second.FlagNotes) != 0 || second.FlagNotes == nil || second.FlaggedBy == nil || second.FlagCounts == nil {
		t.Errorf("again item: notes %v, none of the slices may be nil", second.FlagNotes)
	}

	// An empty list is an empty slice, not nil.
	empty := newCmmRig(t)
	none, err := empty.svc.Removed(ctx)
	if err != nil || none.Items == nil || len(none.Items) != 0 || none.Total != 0 {
		t.Errorf("empty Removed = %+v, %v, want a non nil empty list", none, err)
	}
}
