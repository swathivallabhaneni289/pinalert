package service_test

// updates_named_rows_test.go proves the named comment and reply rows of quick
// 261207-niy (owner, 2026-12-07: "maybe say this user commented. like how
// Instagram deals with these") on a real database: the bell row names the
// newest person behind it, counts the others, never names someone the reader
// may not see named, and keeps today's words when nobody may be named. It reuses
// the cmsRig of comments_test.go.

import (
	"context"
	"testing"
	"time"

	"pinalert/internal/service"
	sqlcgen "pinalert/internal/store/sqlc"
	"pinalert/internal/testutil"
)

// nrUpdates is an UpdatesService on the rig's pool with the real clock, so a
// read mark is later than the comments written before it.
func nrUpdates(r *cmsRig, q service.UpdatesQuerier) *service.UpdatesService {
	return service.NewUpdatesService(q, nil, service.WithUpdatesClock(func() time.Time { return time.Now().UTC() }))
}

// nrEvents answers the Event lines of the reader's rows on one report, newest
// row first.
func nrEvents(t *testing.T, upd *service.UpdatesService, reader, report int64) []string {
	t.Helper()
	page, err := upd.List(context.Background(), reader, service.ActivityUpdatesListSize)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	var out []string
	for _, it := range page.Items {
		if it.ReportID != nil && *it.ReportID == report {
			out = append(out, it.Event)
		}
	}
	return out
}

// nrOne is the one Event line of the reader's rows on a report, or a failure.
func nrOne(t *testing.T, upd *service.UpdatesService, reader, report int64) string {
	t.Helper()
	got := nrEvents(t, upd, reader, report)
	if len(got) != 1 {
		t.Fatalf("rows on report %d = %q, want exactly one", report, got)
	}
	return got[0]
}

func nrPause() { time.Sleep(30 * time.Millisecond) }

func TestCommentRowsNameThePerson(t *testing.T) {
	r := newCmsRig(t)
	ctx := context.Background()
	upd := nrUpdates(r, r.q)
	dave := testutil.SeedReporterAccount(t, r.pool, "cms-dave@example.com")
	testutil.SeedUsername(t, r.pool, dave, "dave_d", "clear")

	t.Run("names the newest commenter and counts the others", func(t *testing.T) {
		rep := r.open(t)
		r.mustPost(t, rep, r.carol, "first", nil)
		nrPause()
		if got := nrOne(t, upd, r.reporter, rep); got != "carol_c commented on your report" {
			t.Errorf("one commenter: %q", got)
		}
		r.mustPost(t, rep, r.alice, "second", nil)
		nrPause()
		if got := nrOne(t, upd, r.reporter, rep); got != "alice_w and 1 other commented on your report" {
			t.Errorf("two commenters: %q", got)
		}
		r.mustPost(t, rep, dave, "third", nil)
		nrPause()
		if got := nrOne(t, upd, r.reporter, rep); got != "dave_d and 2 others commented on your report" {
			t.Errorf("three commenters: %q", got)
		}
		// A person whose username is still pending changes nothing.
		r.mustPost(t, rep, r.bob, "fourth", nil)
		nrPause()
		if got := nrOne(t, upd, r.reporter, rep); got != "dave_d and 2 others commented on your report" {
			t.Errorf("after a pending username commented: %q", got)
		}
	})

	t.Run("a reply row names the replier, and nobody nameable keeps the old words", func(t *testing.T) {
		rep := r.open(t)
		root := r.mustPost(t, rep, r.alice, "root", nil)
		r.mustPost(t, rep, r.carol, "answer", &root.ID)
		nrPause()
		if got := nrOne(t, upd, r.alice, rep); got != "carol_c replied to your comment" {
			t.Errorf("reply row: %q", got)
		}

		rep2 := r.open(t)
		root2 := r.mustPost(t, rep2, r.alice, "root", nil)
		r.mustPost(t, rep2, r.bob, "answer", &root2.ID)
		nrPause()
		if got := nrOne(t, upd, r.alice, rep2); got != "New reply to your comment" {
			t.Errorf("a pending username replied: %q", got)
		}
	})

	t.Run("a block and a mute take people out step by step", func(t *testing.T) {
		// The block and the mute are the reporter's for the rest of the rig, so
		// they are lifted when this case ends.
		t.Cleanup(func() {
			testutil.MustExec(t, r.pool, `DELETE FROM person_blocks WHERE blocker_id = $1`, r.reporter)
			testutil.MustExec(t, r.pool, `DELETE FROM person_mutes WHERE muter_id = $1`, r.reporter)
		})
		rep := r.open(t)
		r.mustPost(t, rep, r.carol, "first", nil)
		nrPause()
		r.mustPost(t, rep, r.alice, "second", nil)
		nrPause()
		if got := nrOne(t, upd, r.reporter, rep); got != "alice_w and 1 other commented on your report" {
			t.Fatalf("before: %q", got)
		}
		testutil.SeedBlock(t, r.pool, r.reporter, r.carol)
		if got := nrOne(t, upd, r.reporter, rep); got != "alice_w commented on your report" {
			t.Errorf("after blocking carol: %q", got)
		}
		testutil.SeedMute(t, r.pool, r.reporter, r.alice)
		if got := nrOne(t, upd, r.reporter, rep); got != "New comment on your report" {
			t.Errorf("after muting alice: %q", got)
		}
	})

	t.Run("a comment that is deleted or removed leaves the row showing with the old words", func(t *testing.T) {
		rep := r.open(t)
		c := r.mustPost(t, rep, r.alice, "words", nil)
		nrPause()
		if got := nrOne(t, upd, r.reporter, rep); got != "alice_w commented on your report" {
			t.Fatalf("before: %q", got)
		}
		if err := r.svc.Delete(ctx, c.ID, r.alice); err != nil {
			t.Fatalf("Delete: %v", err)
		}
		if got := nrOne(t, upd, r.reporter, rep); got != "New comment on your report" {
			t.Errorf("after the comment was deleted: %q", got)
		}

		rep2 := r.open(t)
		c2 := r.mustPost(t, rep2, r.alice, "words", nil)
		testutil.MustExec(t, r.pool, `UPDATE comments SET moderation_state = 'removed' WHERE id = $1`, c2.ID)
		if got := nrOne(t, upd, r.reporter, rep2); got != "New comment on your report" {
			t.Errorf("after the comment was removed: %q", got)
		}
	})

	t.Run("after a read mark a new comment raises a new row naming only its writer", func(t *testing.T) {
		rep := r.open(t)
		r.mustPost(t, rep, r.carol, "first", nil)
		nrPause()
		page, err := upd.List(ctx, r.reporter, service.ActivityUpdatesListSize)
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		var newest int64
		for _, it := range page.Items {
			if it.ID > newest {
				newest = it.ID
			}
		}
		if _, err := upd.MarkRead(ctx, r.reporter, newest); err != nil {
			t.Fatalf("MarkRead: %v", err)
		}
		nrPause()
		r.mustPost(t, rep, r.alice, "second", nil)
		nrPause()
		got := nrEvents(t, upd, r.reporter, rep)
		if len(got) != 2 || got[0] != "alice_w commented on your report" || got[1] != "carol_c commented on your report" {
			t.Errorf("rows = %q, want the new row naming alice and the old one still naming carol", got)
		}
	})

	// Amended 2026-12-07 (owner, quick 261207-sz9: "if they're no longer
	// available they should disappear"): a comment row on a finished report
	// no longer shows at all, so it never needs the old words there.
	t.Run("a finished Rescue report's comment row is gone", func(t *testing.T) {
		fin := r.report(t, "rescue_needed", "critical", "clear", -time.Hour)
		testutil.SeedComment(t, r.pool, testutil.CommentSeed{ReportID: fin, AccountID: r.carol})
		testutil.MustExec(t, r.pool,
			`INSERT INTO updates (account_id, report_id, kind) VALUES ($1, $2, 'comment_on_yours')`, r.reporter, fin)
		if got := nrEvents(t, upd, r.reporter, fin); len(got) != 0 {
			t.Errorf("finished Rescue rows = %q, want none", got)
		}
	})
}

// TestCommentRowHidesAListedModerator proves the wrapper is what hides a listed
// moderator: over HideModerators the row names nobody, over the plain Queries it
// names the moderator (every seeded account has a password, so carol's email on
// the list is enough).
func TestCommentRowHidesAListedModerator(t *testing.T) {
	r := newCmsRig(t)
	rep := r.open(t)
	r.mustPost(t, rep, r.carol, "words", nil)
	nrPause()

	listed := map[string]struct{}{"cms-carol@example.com": {}}
	hidden := nrUpdates(r, service.HideModerators(sqlcgen.New(r.pool), listed))
	if got := nrOne(t, hidden, r.reporter, rep); got != "New comment on your report" {
		t.Errorf("over HideModerators: %q, want the old words", got)
	}
	plain := nrUpdates(r, sqlcgen.New(r.pool))
	if got := nrOne(t, plain, r.reporter, rep); got != "carol_c commented on your report" {
		t.Errorf("over the plain queries: %q, want carol named", got)
	}
}
