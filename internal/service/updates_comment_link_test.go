package service_test

// updates_comment_link_test.go proves on a real database the comment a bell
// comment or reply row opens at (owner, 2026-12-08, on the bell row "{username}
// replied to your comment": "i think when we click the notification it shuld
// open the comment section"): the newest comment the row is about that the
// reader's comment list shows, its thread root for a reply, and no comment at
// all once none is left, while the row still opens the report. It reuses the
// cmsRig of comments_test.go and nrUpdates of updates_named_rows_test.go.

import (
	"context"
	"testing"

	"pinalert/internal/service"
	"pinalert/internal/testutil"
)

// ocrItems answers the reader's rows of one kind on one report, newest first.
func ocrItems(t *testing.T, upd *service.UpdatesService, reader, report int64, kind service.UpdateKind) []service.UpdateItem {
	t.Helper()
	page, err := upd.List(context.Background(), reader, service.ActivityUpdatesListSize)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	var out []service.UpdateItem
	for _, it := range page.Items {
		if it.Kind == kind && it.ReportID != nil && *it.ReportID == report {
			out = append(out, it)
		}
	}
	return out
}

// ocrOne is the reader's one row of a kind on a report, or a failure.
func ocrOne(t *testing.T, upd *service.UpdatesService, reader, report int64, kind service.UpdateKind) service.UpdateItem {
	t.Helper()
	got := ocrItems(t, upd, reader, report, kind)
	if len(got) != 1 {
		t.Fatalf("%s rows on report %d = %d, want exactly one", kind, report, len(got))
	}
	return got[0]
}

// ocrWant checks the comment and thread a row opens at; thread 0 means none.
func ocrWant(t *testing.T, what string, it service.UpdateItem, comment, thread int64) {
	t.Helper()
	if it.CommentID == nil || *it.CommentID != comment {
		t.Errorf("%s: comment = %v, want %d", what, ocrID(it.CommentID), comment)
	}
	switch {
	case thread == 0 && it.ThreadID != nil:
		t.Errorf("%s: thread = %d, want none", what, *it.ThreadID)
	case thread != 0 && (it.ThreadID == nil || *it.ThreadID != thread):
		t.Errorf("%s: thread = %v, want %d", what, ocrID(it.ThreadID), thread)
	}
}

// ocrNone checks a row opens the report with no comment named.
func ocrNone(t *testing.T, what string, it service.UpdateItem, report int64) {
	t.Helper()
	if it.CommentID != nil || it.ThreadID != nil {
		t.Errorf("%s: comment %v thread %v, want none", what, ocrID(it.CommentID), ocrID(it.ThreadID))
	}
	if !it.Available || it.ReportID == nil || *it.ReportID != report {
		t.Errorf("%s: available %v report %v, want the row still opening report %d", what, it.Available, ocrID(it.ReportID), report)
	}
}

func ocrID(p *int64) any {
	if p == nil {
		return "none"
	}
	return *p
}

func TestCommentRowsOpenAtTheComment(t *testing.T) {
	r := newCmsRig(t)
	ctx := context.Background()
	upd := nrUpdates(r, r.q)

	t.Run("a comment row opens at the newest top level comment by someone else", func(t *testing.T) {
		rep := r.open(t)
		r.mustPost(t, rep, r.carol, "first", nil)
		nrPause()
		second := r.mustPost(t, rep, r.alice, "second", nil)
		nrPause()
		ocrWant(t, "two comments", ocrOne(t, upd, r.reporter, rep, service.UpdateCommentOnYours), second.ID, 0)

		// The reader's own comment and a reply are newer, and neither counts.
		r.mustPost(t, rep, r.reporter, "my own words", nil)
		nrPause()
		r.mustPost(t, rep, r.carol, "an answer", &second.ID)
		nrPause()
		ocrWant(t, "after an own comment and a reply", ocrOne(t, upd, r.reporter, rep, service.UpdateCommentOnYours), second.ID, 0)
	})

	t.Run("a deleted, removed or held comment is skipped", func(t *testing.T) {
		rep := r.open(t)
		first := r.mustPost(t, rep, r.alice, "first", nil)
		nrPause()
		second := r.mustPost(t, rep, r.carol, "second", nil)
		nrPause()
		// Newer comments that the list does not show: removed, and held.
		testutil.SeedComment(t, r.pool, testutil.CommentSeed{ReportID: rep, AccountID: r.carol, State: "removed"})
		testutil.SeedComment(t, r.pool, testutil.CommentSeed{ReportID: rep, AccountID: r.alice, State: "pending"})
		ocrWant(t, "past a removed and a held comment", ocrOne(t, upd, r.reporter, rep, service.UpdateCommentOnYours), second.ID, 0)

		if err := r.svc.Delete(ctx, second.ID, r.carol); err != nil {
			t.Fatalf("Delete: %v", err)
		}
		ocrWant(t, "after the newest was deleted", ocrOne(t, upd, r.reporter, rep, service.UpdateCommentOnYours), first.ID, 0)

		testutil.MustExec(t, r.pool, `UPDATE comments SET moderation_state = 'removed' WHERE id = $1`, first.ID)
		ocrNone(t, "after the last one was removed", ocrOne(t, upd, r.reporter, rep, service.UpdateCommentOnYours), rep)
	})

	t.Run("a comment by someone the reader blocked is skipped", func(t *testing.T) {
		t.Cleanup(func() {
			testutil.MustExec(t, r.pool, `DELETE FROM person_blocks WHERE blocker_id = $1`, r.reporter)
		})
		rep := r.open(t)
		first := r.mustPost(t, rep, r.alice, "first", nil)
		nrPause()
		second := r.mustPost(t, rep, r.carol, "second", nil)
		nrPause()
		ocrWant(t, "before the block", ocrOne(t, upd, r.reporter, rep, service.UpdateCommentOnYours), second.ID, 0)
		testutil.SeedBlock(t, r.pool, r.reporter, r.carol)
		ocrWant(t, "after blocking carol", ocrOne(t, upd, r.reporter, rep, service.UpdateCommentOnYours), first.ID, 0)
	})

	t.Run("a reply row opens at the newest reply to the reader's comments, with its thread root", func(t *testing.T) {
		rep := r.open(t)
		root := r.mustPost(t, rep, r.alice, "alice root", nil)
		nrPause()
		r1 := r.mustPost(t, rep, r.carol, "answer to alice", &root.ID)
		nrPause()
		ocrWant(t, "one reply", ocrOne(t, upd, r.alice, rep, service.UpdateReplyToYours), r1.ID, root.ID)

		// alice answers in carol's thread, and carol answers that answer: the
		// newest reply to alice is in carol's thread, whose root is root2.
		root2 := r.mustPost(t, rep, r.carol, "carol root", nil)
		nrPause()
		a2 := r.mustPost(t, rep, r.alice, "alice in carol's thread", &root2.ID)
		nrPause()
		r2 := r.mustPost(t, rep, r.carol, "answer to alice again", &a2.ID)
		nrPause()
		// Newer, and about other people or by alice herself: none counts.
		r.mustPost(t, rep, r.carol, "carol to her own root", &root2.ID)
		nrPause()
		r.mustPost(t, rep, r.alice, "alice to her own root", &root.ID)
		nrPause()
		ocrWant(t, "the newest reply to alice", ocrOne(t, upd, r.alice, rep, service.UpdateReplyToYours), r2.ID, root2.ID)

		// Another reader's rows on the same report are their own: carol's reply
		// row is about alice's answer in carol's thread, and the reporter's
		// comment row about the newest top level comment, carol's root.
		ocrWant(t, "carol's reply row", ocrOne(t, upd, r.carol, rep, service.UpdateReplyToYours), a2.ID, root2.ID)
		ocrWant(t, "the reporter's comment row", ocrOne(t, upd, r.reporter, rep, service.UpdateCommentOnYours), root2.ID, 0)

		// A reply under a root the list no longer lists (held, someone else's)
		// is skipped; under a removed root it is listed again, so it counts.
		testutil.MustExec(t, r.pool, `UPDATE comments SET moderation_state = 'pending', next_attempt_at = now() WHERE id = $1`, root2.ID)
		ocrWant(t, "carol's root held", ocrOne(t, upd, r.alice, rep, service.UpdateReplyToYours), r1.ID, root.ID)
		testutil.MustExec(t, r.pool, `UPDATE comments SET moderation_state = 'removed', next_attempt_at = NULL WHERE id = $1`, root2.ID)
		ocrWant(t, "carol's root removed", ocrOne(t, upd, r.alice, rep, service.UpdateReplyToYours), r2.ID, root2.ID)

		// Every reply to alice gone: the row still opens the report, at its
		// comments.
		for _, id := range []int64{r1.ID, r2.ID} {
			if err := r.svc.Delete(ctx, id, r.carol); err != nil {
				t.Fatalf("Delete %d: %v", id, err)
			}
		}
		ocrNone(t, "no reply left", ocrOne(t, upd, r.alice, rep, service.UpdateReplyToYours), rep)
		// carol's row is untouched by that.
		ocrWant(t, "carol's reply row after", ocrOne(t, upd, r.carol, rep, service.UpdateReplyToYours), a2.ID, root2.ID)
	})

	t.Run("an older read row keeps its comment and the new row opens at the new one", func(t *testing.T) {
		rep := r.open(t)
		first := r.mustPost(t, rep, r.carol, "first", nil)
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
		second := r.mustPost(t, rep, r.alice, "second", nil)
		nrPause()
		rows := ocrItems(t, upd, r.reporter, rep, service.UpdateCommentOnYours)
		if len(rows) != 2 {
			t.Fatalf("rows = %d, want the new row and the read one", len(rows))
		}
		ocrWant(t, "the new row", rows[0], second.ID, 0)
		ocrWant(t, "the read row", rows[1], first.ID, 0)
	})
}
