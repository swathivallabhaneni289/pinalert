package service_test

// updates_comment_liked_test.go proves the like bell row of quick 261207-niy
// (owner, 2026-12-07: "there is option, they can just like it, so it should
// just say liked your comment or something") on a real database: who gets the
// row, how it reads and opens, that it is raised in place, that it shows and
// counts only while it is true, and that a listed moderator is never named. It
// reuses the cmsRig of comments_test.go and the helpers of
// updates_named_rows_test.go. That it never reaches a phone is
// TestCommentLikedRowIsNeverPushed in pushcomments_test.go.

import (
	"context"
	"testing"
	"time"

	"pinalert/internal/service"
	sqlcgen "pinalert/internal/store/sqlc"
	"pinalert/internal/testutil"
)

// clItems reads the account's bell list and answers the like rows it draws,
// the unread count and every drawn unread row, so a test can check that the
// red number equals the drawn rows.
func clItems(t *testing.T, upd *service.UpdatesService, account int64) (likes []service.UpdateItem, unread int, drawnUnread int) {
	t.Helper()
	page, err := upd.List(context.Background(), account, service.ActivityUpdatesListSize)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, it := range page.Items {
		if it.Kind == service.UpdateCommentLiked {
			likes = append(likes, it)
		}
		if it.Unread {
			drawnUnread++
		}
	}
	return likes, page.Unread, drawnUnread
}

func clPerson(t *testing.T, r *cmsRig, email, username string) int64 {
	t.Helper()
	id := testutil.SeedReporterAccount(t, r.pool, email)
	testutil.SeedUsername(t, r.pool, id, username, "clear")
	return id
}

func TestCommentLikedBellRow(t *testing.T) {
	r := newCmsRig(t)
	ctx := context.Background()
	upd := nrUpdates(r, r.q)
	dave := clPerson(t, r, "cms-dave@example.com", "dave_d")
	erin := clPerson(t, r, "cms-erin@example.com", "erin_e")
	frank := clPerson(t, r, "cms-frank@example.com", "frank_f")

	rep := r.open(t)
	c := r.mustPost(t, rep, r.alice, "words to like", nil)
	if _, err := r.svc.Like(ctx, c.ID, r.carol); err != nil {
		t.Fatalf("Like: %v", err)
	}
	likes, unread, drawn := clItems(t, upd, r.alice)
	if len(likes) != 1 {
		t.Fatalf("like rows = %d, want 1", len(likes))
	}
	row := likes[0]
	if row.Event != "carol_c liked your comment" || !row.Unread || !row.Available || row.Trust == "" {
		t.Errorf("row = %+v, want an unread, available row reading %q with a trust line", row, "carol_c liked your comment")
	}
	if row.ReportID == nil || *row.ReportID != rep || row.CommentID == nil || *row.CommentID != c.ID || row.ThreadID != nil {
		t.Errorf("row opens report %v comment %v thread %v, want report %d, comment %d and no thread", row.ReportID, row.CommentID, row.ThreadID, rep, c.ID)
	}
	if unread != drawn || unread != 1 {
		t.Errorf("unread = %d, drawn unread = %d, want both 1", unread, drawn)
	}

	// A second liker while it is unread: still one row, with the count.
	nrPause()
	if _, err := r.svc.Like(ctx, c.ID, dave); err != nil {
		t.Fatalf("Like: %v", err)
	}
	likes, _, _ = clItems(t, upd, r.alice)
	if len(likes) != 1 || likes[0].Event != "dave_d and 1 other liked your comment" {
		t.Errorf("after a second like: %+v, want one row reading dave_d and 1 other", likes)
	}

	// After the writer reads it, a third like raises the same row again.
	if _, err := upd.MarkRead(ctx, r.alice, row.ID); err != nil {
		t.Fatalf("MarkRead: %v", err)
	}
	if likes, _, _ = clItems(t, upd, r.alice); len(likes) != 1 || likes[0].Unread {
		t.Fatalf("after reading: %+v, want one read row", likes)
	}
	nrPause()
	if _, err := r.svc.Like(ctx, c.ID, erin); err != nil {
		t.Fatalf("Like: %v", err)
	}
	likes, unread, _ = clItems(t, upd, r.alice)
	if len(likes) != 1 || likes[0].ID != row.ID || !likes[0].Unread || likes[0].Event != "erin_e and 2 others liked your comment" || unread != 1 {
		t.Errorf("after a like on a read row: %+v (unread %d), want the same id, unread, erin_e and 2 others", likes, unread)
	}

	// After the writer removes it with the x, a new like brings it back.
	if n, err := upd.Dismiss(ctx, r.alice, row.ID, likes[0].CreatedAt); err != nil || n != 1 {
		t.Fatalf("Dismiss = %d, %v; want 1, nil", n, err)
	}
	if likes, _, _ = clItems(t, upd, r.alice); len(likes) != 0 {
		t.Fatalf("a removed like row is still drawn: %+v", likes)
	}
	nrPause()
	if _, err := r.svc.Like(ctx, c.ID, frank); err != nil {
		t.Fatalf("Like: %v", err)
	}
	likes, _, _ = clItems(t, upd, r.alice)
	if len(likes) != 1 || likes[0].ID != row.ID || !likes[0].Unread || likes[0].Event != "frank_f and 3 others liked your comment" {
		t.Errorf("after a like on a removed row: %+v, want the same row back, unread", likes)
	}

	t.Run("a like on a reply opens its thread", func(t *testing.T) {
		rep2 := r.open(t)
		root := r.mustPost(t, rep2, r.reporter, "root", nil)
		reply := r.mustPost(t, rep2, r.alice, "my reply", &root.ID)
		if _, err := r.svc.Like(ctx, reply.ID, r.carol); err != nil {
			t.Fatalf("Like: %v", err)
		}
		likes, _, _ := clItems(t, upd, r.alice)
		var got *service.UpdateItem
		for i := range likes {
			if likes[i].CommentID != nil && *likes[i].CommentID == reply.ID {
				got = &likes[i]
			}
		}
		if got == nil || got.ThreadID == nil || *got.ThreadID != root.ID {
			t.Fatalf("the reply's like row = %+v, want thread %d", got, root.ID)
		}
	})

	t.Run("your own like, a pending username and a block write no row", func(t *testing.T) {
		rep3 := r.open(t)
		c3 := r.mustPost(t, rep3, r.alice, "another", nil)
		for name, by := range map[string]int64{"own": r.alice, "pending": r.bob} {
			if _, err := r.svc.Like(ctx, c3.ID, by); err != nil {
				t.Fatalf("%s Like: %v", name, err)
			}
		}
		if n := cmuCount(t, r, r.alice, "comment_liked", rep3, false); n != 0 {
			t.Errorf("rows from your own like and a pending username = %d, want none", n)
		}
		testutil.SeedBlock(t, r.pool, r.alice, dave)
		t.Cleanup(func() { testutil.MustExec(t, r.pool, `DELETE FROM person_blocks WHERE blocker_id = $1`, r.alice) })
		if _, err := r.svc.Like(ctx, c3.ID, dave); err != nil {
			t.Fatalf("blocked Like: %v", err)
		}
		if n := cmuCount(t, r, r.alice, "comment_liked", rep3, false); n != 0 {
			t.Errorf("rows from a person alice blocked = %d, want none", n)
		}
	})
}

func TestCommentLikedRowGoesAwayWhenItStopsBeingTrue(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name string
		hide func(t *testing.T, r *cmsRig, commentID int64)
	}{
		{"an unlike", func(t *testing.T, r *cmsRig, c int64) {
			if _, err := r.svc.Unlike(ctx, c, r.carol); err != nil {
				t.Fatalf("Unlike: %v", err)
			}
		}},
		{"the liker deleting the account", func(t *testing.T, r *cmsRig, c int64) {
			if err := service.NewAccountDeletionService(r.q, service.PgxAccountTx(r.pool)).DeleteAccount(ctx, r.carol); err != nil {
				t.Fatalf("DeleteAccount: %v", err)
			}
		}},
		{"a block by the writer", func(t *testing.T, r *cmsRig, c int64) {
			if err := service.NewPeopleService(r.q).Block(ctx, r.alice, "carol_c"); err != nil {
				t.Fatalf("Block: %v", err)
			}
		}},
		{"a mute by the writer", func(t *testing.T, r *cmsRig, c int64) {
			if err := service.NewPeopleService(r.q).Mute(ctx, r.alice, "carol_c"); err != nil {
				t.Fatalf("Mute: %v", err)
			}
		}},
		{"the comment deleted", func(t *testing.T, r *cmsRig, c int64) {
			if err := r.svc.Delete(ctx, c, r.alice); err != nil {
				t.Fatalf("Delete: %v", err)
			}
		}},
		{"the comment removed by a moderator", func(t *testing.T, r *cmsRig, c int64) {
			testutil.SeedCommentFlag(t, r.pool, c, r.bob)
			cms := service.NewCommentModerationService(r.q, service.PgxCommentModerationTx(r.pool), nil)
			if err := cms.Remove(ctx, r.reporter, c, service.RemovalSpam); err != nil {
				t.Fatalf("Remove: %v", err)
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newCmsRig(t)
			upd := nrUpdates(r, r.q)
			rep := r.open(t)
			cm := r.mustPost(t, rep, r.alice, "words to like", nil)
			if _, err := r.svc.Like(ctx, cm.ID, r.carol); err != nil {
				t.Fatalf("Like: %v", err)
			}
			if likes, unread, drawn := clItems(t, upd, r.alice); len(likes) != 1 || unread != drawn {
				t.Fatalf("before: %d like rows, unread %d, drawn unread %d; want 1 row and equal counts", len(likes), unread, drawn)
			}
			c.hide(t, r, cm.ID)
			likes, unread, drawn := clItems(t, upd, r.alice)
			if len(likes) != 0 {
				t.Errorf("after %s the like row is still drawn: %+v", c.name, likes)
			}
			if unread != drawn {
				t.Errorf("after %s unread = %d but %d unread rows are drawn", c.name, unread, drawn)
			}
		})
	}
}

func TestCommentLikedRowComesBack(t *testing.T) {
	r := newCmsRig(t)
	ctx := context.Background()
	upd := nrUpdates(r, r.q)
	rep := r.open(t)
	cm := r.mustPost(t, rep, r.alice, "words to like", nil)
	if _, err := r.svc.Like(ctx, cm.ID, r.carol); err != nil {
		t.Fatalf("Like: %v", err)
	}
	likes, _, _ := clItems(t, upd, r.alice)
	if len(likes) != 1 {
		t.Fatalf("like rows = %d, want 1", len(likes))
	}
	id := likes[0].ID

	if _, err := r.svc.Unlike(ctx, cm.ID, r.carol); err != nil {
		t.Fatalf("Unlike: %v", err)
	}
	if likes, _, _ = clItems(t, upd, r.alice); len(likes) != 0 {
		t.Fatalf("after the unlike: %+v, want none", likes)
	}
	nrPause()
	if _, err := r.svc.Like(ctx, cm.ID, r.carol); err != nil {
		t.Fatalf("Like again: %v", err)
	}
	likes, _, _ = clItems(t, upd, r.alice)
	if len(likes) != 1 || likes[0].ID != id || !likes[0].Unread || likes[0].Event != "carol_c liked your comment" {
		t.Errorf("after a like back: %+v, want the same row (id %d), unread", likes, id)
	}
	if n := cmuCount(t, r, r.alice, "comment_liked", rep, false); n != 1 {
		t.Errorf("like rows stored = %d, want 1", n)
	}

	// A block lifted brings it back too.
	testutil.SeedBlock(t, r.pool, r.alice, r.carol)
	if likes, _, _ = clItems(t, upd, r.alice); len(likes) != 0 {
		t.Fatalf("after the block: %+v, want none", likes)
	}
	testutil.MustExec(t, r.pool, `DELETE FROM person_blocks WHERE blocker_id = $1`, r.alice)
	if likes, _, _ = clItems(t, upd, r.alice); len(likes) != 1 || likes[0].ID != id {
		t.Errorf("after the block was lifted: %+v, want the same row back", likes)
	}
}

// TestCommentLikedRowHidesAListedModerator proves the wrapper is what hides a
// listed moderator's like: over HideModerators the row is not drawn and not
// counted, over the plain Queries it shows with the moderator named.
func TestCommentLikedRowHidesAListedModerator(t *testing.T) {
	r := newCmsRig(t)
	ctx := context.Background()
	rep := r.open(t)
	cm := r.mustPost(t, rep, r.alice, "words to like", nil)
	if _, err := r.svc.Like(ctx, cm.ID, r.carol); err != nil {
		t.Fatalf("Like: %v", err)
	}

	listed := map[string]struct{}{"cms-carol@example.com": {}}
	hidden := nrUpdates(r, service.HideModerators(sqlcgen.New(r.pool), listed))
	if likes, unread, drawn := clItems(t, hidden, r.alice); len(likes) != 0 || unread != 0 || drawn != 0 {
		t.Errorf("over HideModerators: %d like rows, unread %d, drawn %d; want none", len(likes), unread, drawn)
	}
	plain := nrUpdates(r, sqlcgen.New(r.pool))
	likes, unread, _ := clItems(t, plain, r.alice)
	if len(likes) != 1 || likes[0].Event != "carol_c liked your comment" || unread != 1 {
		t.Errorf("over the plain queries: %+v (unread %d), want carol named", likes, unread)
	}
}

// TestCommentLikedRowOnWithheldAndFinishedReports: a like row on a report now
// withheld reads as no longer available, and on a finished Rescue report it
// reads the same with no link and no name, because that report lists no
// comments (03.1 D-23).
func TestCommentLikedRowOnWithheldAndFinishedReports(t *testing.T) {
	r := newCmsRig(t)
	upd := nrUpdates(r, r.q)
	ctx := context.Background()

	for name, rep := range map[string]int64{
		"a withheld report":        r.report(t, "flood", "low", "removed", 6*time.Hour),
		"a finished Rescue report": r.report(t, "rescue_needed", "critical", "clear", -time.Hour),
	} {
		c := testutil.SeedComment(t, r.pool, testutil.CommentSeed{ReportID: rep, AccountID: r.alice})
		if n, err := r.q.LikeComment(ctx, sqlcgen.LikeCommentParams{CommentID: c, AccountID: r.carol}); err != nil || n != 1 {
			t.Fatalf("%s: LikeComment = %d, %v", name, n, err)
		}
		if n := cmuCount(t, r, r.alice, "comment_liked", rep, false); n != 1 {
			t.Fatalf("%s: stored like rows = %d, want 1", name, n)
		}
		page, err := upd.List(ctx, r.alice, service.ActivityUpdatesListSize)
		if err != nil {
			t.Fatalf("%s: List: %v", name, err)
		}
		var found bool
		for _, it := range page.Items {
			if it.Kind != service.UpdateCommentLiked {
				continue
			}
			found = true
			if it.Event != service.UnavailableLine || it.ReportID != nil || it.CommentID != nil || it.Available {
				t.Errorf("%s: row = %+v, want the no longer available line, no link and no name", name, it)
			}
		}
		if !found {
			t.Errorf("%s: no like row drawn", name)
		}
	}
}
