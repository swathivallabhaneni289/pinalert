// blockhide_notes_db_test.go proves on a real database the bell and phone half
// of the owner's rule of 2026-12-09: "If we blocked it, just keep it hidden. We
// don't have to see it." No bell row about a report posted by someone the
// reader blocked is served (rows written before the block included, and they
// come back on an unblock), no new bell row is written about it, and no phone
// note of any kind, a Critical one included, is sent about it. One way only.
// It needs DATABASE_URL and skips without it. Every person is made up, at
// example.com.
package service

import (
	"context"
	"testing"
	"time"

	"pinalert/internal/testutil"
)

// TestBlockHidesBellRowsAboutTheirReports: every row about the blocked person's
// reports leaves the bell, the total and the red number together, and comes
// back on an unblock. The rows stay stored. Only the rows about the reader's own
// report or comment (the own kinds) always show, as they did before.
func TestBlockHidesBellRowsAboutTheirReports(t *testing.T) {
	r := sz9Setup(t, SeverityLow, "clear")
	r.want("before the block", sz9AllKinds...)
	stored := r.stored()

	testutil.SeedBlock(t, r.pool, r.reader, r.reporter)
	r.want("after the block", sz9KeptKinds...)

	// One way: a block the poster makes does not touch the reader's bell.
	testutil.MustExec(t, r.pool, `DELETE FROM person_blocks WHERE blocker_id = $1`, r.reader)
	testutil.SeedBlock(t, r.pool, r.reporter, r.reader)
	r.want("the poster blocked the reader", sz9AllKinds...)

	testutil.MustExec(t, r.pool, `DELETE FROM person_blocks WHERE blocker_id = $1`, r.reporter)
	r.want("after the unblock", sz9AllKinds...)
	if n := r.stored(); n != stored {
		t.Errorf("stored rows = %d, want %d (hidden, never deleted)", n, stored)
	}
}

// TestBlockWritesNoBellRowsAboutTheirReports: a report the reader voted on is
// followed, so a refresh writes its silent baseline and later its change rows.
// While the reader blocks its poster, a refresh writes nothing about it, the
// way a mute does; after an unblock the next refresh picks it up again.
func TestBlockWritesNoBellRowsAboutTheirReports(t *testing.T) {
	r := newPushDBRig(t)
	ctx := context.Background()

	const posterSession = "bh-notes-poster"
	poster := testutil.SeedReporterAccount(t, r.pool, r.email("bh-poster"), posterSession)
	reader := testutil.SeedReporterAccount(t, r.pool, r.email("bh-reader"), "bh-notes-reader")
	voterA := testutil.SeedReporterAccount(t, r.pool, r.email("bh-voter-a"), "bh-notes-voter-a")
	voterB := testutil.SeedReporterAccount(t, r.pool, r.email("bh-voter-b"), "bh-notes-voter-b")

	report := r.report(posterSession, SeverityLow, r.base.Add(5*time.Minute), "clear")
	r.vote(report, reader, "content", "confirm", "tdr1v8y", r.base.Add(6*time.Minute))
	testutil.SeedBlock(t, r.pool, reader, poster)

	cursors := func() int {
		return r.count(`SELECT COUNT(*) FROM update_cursors WHERE account_id = $1 AND report_id = $2`, reader, report)
	}
	rows := func() int {
		return r.count(`SELECT COUNT(*) FROM updates WHERE account_id = $1 AND report_id = $2`, reader, report)
	}

	r.cur = r.base.Add(10 * time.Minute)
	if err := r.updates.Refresh(ctx, reader); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if n := cursors(); n != 0 {
		t.Errorf("cursor rows after a refresh while blocked = %d, want 0 (nothing is written)", n)
	}

	// The report goes Live; a refresh past the one hour gap still writes nothing.
	r.vote(report, voterA, "content", "confirm", "tdr1vc3", r.base.Add(12*time.Minute))
	r.vote(report, voterB, "content", "confirm", "tdr1vcb", r.base.Add(13*time.Minute))
	r.cur = r.base.Add(10*time.Minute + UpdateReportGap + time.Minute)
	if err := r.updates.Refresh(ctx, reader); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if n := rows(); n != 0 {
		t.Errorf("bell rows about the blocked person's report = %d, want 0", n)
	}

	// After an unblock the next refresh follows the report again.
	testutil.MustExec(t, r.pool, `DELETE FROM person_blocks WHERE blocker_id = $1`, reader)
	if err := r.updates.Refresh(ctx, reader); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if n := cursors(); n != 1 {
		t.Errorf("cursor rows after the unblock = %d, want 1", n)
	}
}

// TestBlockStopsPhoneNotesAboutTheirReports: a Critical report near two readers
// queues a note for each, and one of them blocked the poster after it was
// queued. The worker sends the other reader's note and skips the blocker's as
// not eligible. One way: the poster's block of a reader stops nothing.
func TestBlockStopsPhoneNotesAboutTheirReports(t *testing.T) {
	r := newPushDBRig(t)
	ctx := context.Background()

	const posterSession = "bh-push-poster"
	poster := testutil.SeedReporterAccount(t, r.pool, r.email("bh-push-poster"), posterSession)
	blocker, _ := r.reader("bh-blocker", 1, 0, true, false, false)
	other, _ := r.reader("bh-other", 1, 0, true, false, false)
	blockedBy, _ := r.reader("bh-blocked-by", 1, 0, true, false, false)

	r.cur = r.base.Add(10 * time.Minute)
	report := r.report(posterSession, SeverityCritical, r.base.Add(5*time.Minute), "clear")
	r.eval(report, 0)
	got := r.outbox(report)
	for _, id := range []int64{blocker, other, blockedBy} {
		if !outboxKindsEqual(got[id], "critical") {
			t.Fatalf("outbox = %v, want one critical row for reader %d", got, id)
		}
	}

	// The block comes after the row was queued; the worker reads it at send time.
	testutil.SeedBlock(t, r.pool, blocker, poster)
	testutil.SeedBlock(t, r.pool, poster, blockedBy)

	sender := &pwSender{answers: map[string]pwAnswer{}}
	if err := pwDBWorker(r, sender).SweepOnce(ctx); err != nil {
		t.Fatalf("worker sweep: %v", err)
	}
	if state, skip, _ := pwOutboxRow(t, r, blocker, report, "critical"); state != "skipped" || skip != "not_eligible" {
		t.Errorf("the blocker's critical note is %q (%q), want skipped as not_eligible", state, skip)
	}
	for _, id := range []int64{other, blockedBy} {
		if state, _, _ := pwOutboxRow(t, r, id, report, "critical"); state != "sent" {
			t.Errorf("reader %d: critical note is %q, want sent", id, state)
		}
	}
	if n := len(sender.messages()); n != 2 {
		t.Errorf("messages sent = %d, want 2", n)
	}
}
