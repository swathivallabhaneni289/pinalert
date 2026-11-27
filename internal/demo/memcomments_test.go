package demo

// memcomments_test.go pins the report page part of the in memory twin (quick
// 261127-03h): the vote log behind the history, and (Task 2) every comment
// query the real CommentService calls: the visibility rule of CommentsForReport
// case by case, the counts, delete, likes, the ceiling, the bell rows that are
// never written, the refused flags, the word check and two worlds apart.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"pinalert/internal/moderation"
	"pinalert/internal/service"
	sqlcgen "pinalert/internal/store/sqlc"
)

func TestTimelineVoteLogMemQuerier(t *testing.T) {
	ctx := context.Background()
	w := seededWorld(t)
	if w.Timeline == nil {
		t.Fatal("a world must carry the real history service")
	}

	// The first seed report has three confirmations, the second two.
	all, err := w.q.TimelineVoteLog(ctx, sqlcgen.TimelineVoteLogParams{ReportID: 1, RowCap: 100})
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("report 1 vote log has %d rows, want 3", len(all))
	}
	for i, row := range all {
		if i > 0 && row.ID <= all[i-1].ID {
			t.Fatalf("vote log not in id order: %+v", all)
		}
		if row.Kind == "" || row.Value == "" || row.GeohashCell == "" || row.CreatedAt.IsZero() {
			t.Fatalf("row %d lacks a column: %+v", i, row)
		}
	}
	other, err := w.q.TimelineVoteLog(ctx, sqlcgen.TimelineVoteLogParams{ReportID: 2, RowCap: 100})
	if err != nil {
		t.Fatal(err)
	}
	if len(other) != 2 {
		t.Fatalf("report 2 vote log has %d rows, want 2", len(other))
	}
	for _, row := range other {
		for _, mine := range all {
			if row.ID == mine.ID {
				t.Fatalf("vote %d is in the log of both reports", row.ID)
			}
		}
	}

	capped, err := w.q.TimelineVoteLog(ctx, sqlcgen.TimelineVoteLogParams{ReportID: 1, RowCap: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(capped) != 2 || capped[0].ID != all[0].ID || capped[1].ID != all[1].ID {
		t.Fatalf("capped log = %+v, want the first two of %+v", capped, all)
	}
	none, err := w.q.TimelineVoteLog(ctx, sqlcgen.TimelineVoteLogParams{ReportID: 9999, RowCap: 100})
	if err != nil || len(none) != 0 {
		t.Fatalf("an unknown report's log = %v, %v, want empty", none, err)
	}
}

func TestTimelineThroughTheWorld(t *testing.T) {
	ctx := context.Background()
	w := NewWorld("abcdefghijklmnopqrstuv", time.Now)
	res, err := w.PostPractice(ctx, practiceInput())
	if err != nil {
		t.Fatal(err)
	}
	events, err := w.Timeline.Timeline(ctx, res.Report.ID, VisitorAccountID)
	if err != nil {
		t.Fatalf("Timeline: %v", err)
	}
	if len(events) == 0 || events[0].Kind != "posted" {
		t.Fatalf("the practice report history = %+v, want it to start with posted", events)
	}
}

// ---- Task 2 (quick 261127-03h): the comment twin. ----

// Accounts of the twin tests: two named neighbours and one with no username.
const (
	mcAlice    int64 = 2_000_000_001
	mcBob      int64 = 2_000_000_002
	mcNameless int64 = 2_000_000_003
)

// commentWorld is an unseeded world with one practice report (its reporter is
// the visitor) and the names of the twin tests' accounts.
func commentWorld(t *testing.T) (*World, int64) {
	t.Helper()
	w := NewWorld("abcdefghijklmnopqrstuv", time.Now)
	res, err := w.PostPractice(context.Background(), practiceInput())
	if err != nil {
		t.Fatal(err)
	}
	w.q.SetUsername(mcAlice, "bank_watch")
	w.q.SetUsername(mcBob, "shelter_helper")
	return w, res.Report.ID
}

// mcInsert writes one comment row straight into the twin, the way the service
// would after its checks, and answers the new id.
func mcInsert(t *testing.T, w *World, reportID, account int64, parent, replyTo *int64, state, words string) int64 {
	t.Helper()
	row, err := w.q.InsertComment(context.Background(), sqlcgen.InsertCommentParams{
		ReportID: reportID, AccountID: account, ParentID: parent, ReplyToID: replyTo,
		Body: words, ModerationState: state,
	})
	if err != nil {
		t.Fatalf("InsertComment: %v", err)
	}
	return row.ID
}

func mcList(t *testing.T, w *World, reportID, viewer, after int64, rootCap int32, replyAfter int64, replyCap int32) []sqlcgen.CommentsForReportRow {
	t.Helper()
	rows, err := w.q.CommentsForReport(context.Background(), sqlcgen.CommentsForReportParams{
		ViewerAccountID: viewer, ReportID: reportID, AfterID: after, RootCap: rootCap,
		ReplyAfter: replyAfter, ReplyCap: replyCap,
	})
	if err != nil {
		t.Fatalf("CommentsForReport: %v", err)
	}
	return rows
}

func mcIDs(rows []sqlcgen.CommentsForReportRow) []int64 {
	out := make([]int64, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.ID)
	}
	return out
}

func mcRow(t *testing.T, rows []sqlcgen.CommentsForReportRow, id int64) sqlcgen.CommentsForReportRow {
	t.Helper()
	for _, r := range rows {
		if r.ID == id {
			return r
		}
	}
	t.Fatalf("comment %d is not listed: %v", id, mcIDs(rows))
	return sqlcgen.CommentsForReportRow{}
}

func ptr(v int64) *int64 { return &v }

func TestCommentsForReportVisibilityMemQuerier(t *testing.T) {
	ctx := context.Background()
	w, rep := commentWorld(t)

	root := mcInsert(t, w, rep, mcAlice, nil, nil, "clear", "Water is at the steps")
	reply := mcInsert(t, w, rep, mcBob, ptr(root), ptr(root), "clear", "@bank_watch Same here")
	deep := mcInsert(t, w, rep, mcNameless, ptr(root), ptr(reply), "clear", "@shelter_helper Thanks")
	gone := mcInsert(t, w, rep, mcAlice, ptr(root), ptr(root), "clear", "A reply that goes")
	held := mcInsert(t, w, rep, mcBob, nil, nil, "pending", "Waiting for the check")
	deletedRoot := mcInsert(t, w, rep, mcAlice, nil, nil, "clear", "This root goes")
	under := mcInsert(t, w, rep, mcBob, ptr(deletedRoot), ptr(deletedRoot), "clear", "@bank_watch Noted")
	lonely := mcInsert(t, w, rep, mcNameless, nil, nil, "removed", "Removed with no reply")
	mine := mcInsert(t, w, rep, VisitorAccountID, nil, nil, "clear", "Practice words")

	if err := w.Comments.Delete(ctx, gone, mcAlice); err != nil {
		t.Fatal(err)
	}
	if err := w.Comments.Delete(ctx, deletedRoot, mcAlice); err != nil {
		t.Fatal(err)
	}

	rows := mcList(t, w, rep, mcAlice, 0, 100, 0, 100)
	want := []int64{root, reply, deep, deletedRoot, under, mine}
	if got := mcIDs(rows); !reflect.DeepEqual(got, want) {
		t.Fatalf("listed for Alice %v, want %v (no held of someone else, no deleted reply, no lonely removed root)", got, want)
	}

	r := mcRow(t, rows, root)
	if r.ShownReplies != 2 || r.AccountID != mcAlice || r.Body != "Water is at the steps" || r.Gone != "" ||
		r.AuthorKind != "user" || r.AuthorUsername == nil || *r.AuthorUsername != "bank_watch" || r.IsReporter {
		t.Fatalf("root row = %+v", r)
	}
	if r := mcRow(t, rows, reply); r.ReplyToAuthor == nil || *r.ReplyToAuthor != "bank_watch" || r.ShownReplies != 0 {
		t.Fatalf("reply row = %+v, want it to answer bank_watch", r)
	}
	if r := mcRow(t, rows, deep); r.ParentID == nil || *r.ParentID != root || r.ReplyToAuthor == nil ||
		*r.ReplyToAuthor != "shelter_helper" || r.AuthorKind != "new_member" || r.AuthorUsername != nil {
		t.Fatalf("a reply to a reply = %+v, want it in the root's thread answering shelter_helper, by a new member", r)
	}
	ph := mcRow(t, rows, deletedRoot)
	if ph.Gone != "deleted" || ph.AccountID != 0 || ph.Body != "" || ph.AuthorKind != "" || ph.AuthorUsername != nil ||
		ph.Likes != 0 || ph.ShownReplies != 1 {
		t.Fatalf("the deleted root with a shown reply = %+v, want a bare placeholder", ph)
	}
	if r := mcRow(t, rows, under); r.ReplyToAuthor != nil {
		t.Fatalf("a reply to a deleted comment names %q, want no name", *r.ReplyToAuthor)
	}
	if r := mcRow(t, rows, mine); !r.IsReporter {
		t.Fatalf("the reporter's own comment = %+v, want the reporter tag", r)
	}

	// The held comment is shown to its author only.
	own := mcList(t, w, rep, mcBob, 0, 100, 0, 100)
	if r := mcRow(t, own, held); !r.Held || r.Body != "Waiting for the check" {
		t.Fatalf("the author's own held comment = %+v", r)
	}
	for _, viewer := range []int64{0, mcAlice, VisitorAccountID} {
		for _, id := range mcIDs(mcList(t, w, rep, viewer, 0, 100, 0, 100)) {
			if id == held || id == lonely || id == gone {
				t.Fatalf("viewer %d sees comment %d", viewer, id)
			}
		}
	}

	// Paging: the root cap, after, the reply cap and reply_after.
	if got := mcIDs(mcList(t, w, rep, mcAlice, 0, 1, 0, 100)); !reflect.DeepEqual(got, []int64{root, reply, deep}) {
		t.Fatalf("root cap 1 lists %v", got)
	}
	if got := mcIDs(mcList(t, w, rep, mcAlice, root, 1, 0, 100)); !reflect.DeepEqual(got, []int64{deletedRoot, under}) {
		t.Fatalf("after the first root lists %v", got)
	}
	capped := mcList(t, w, rep, mcAlice, 0, 1, 0, 1)
	if got := mcIDs(capped); !reflect.DeepEqual(got, []int64{root, reply}) || capped[0].ShownReplies != 2 {
		t.Fatalf("reply cap 1 lists %v (shown replies %d), want one reply and the uncapped count 2", got, capped[0].ShownReplies)
	}
	if got := mcIDs(mcList(t, w, rep, mcAlice, root-1, 1, reply, 100)); !reflect.DeepEqual(got, []int64{root, deep}) {
		t.Fatalf("reply_after the first reply lists %v", got)
	}
}

func TestCommentCountAndViewerCommentedMemQuerier(t *testing.T) {
	ctx := context.Background()
	w, rep := commentWorld(t)
	root := mcInsert(t, w, rep, mcAlice, nil, nil, "clear", "Water is at the steps")
	mcInsert(t, w, rep, mcBob, ptr(root), ptr(root), "clear", "@bank_watch Same here")
	mcInsert(t, w, rep, mcBob, nil, nil, "pending", "Waiting for the check")
	gone := mcInsert(t, w, rep, mcNameless, nil, nil, "clear", "Goes")
	if err := w.Comments.Delete(ctx, gone, mcNameless); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		viewer    int64
		commented bool
	}{{0, false}, {mcAlice, true}, {mcBob, true}, {mcNameless, false}, {VisitorAccountID, false}} {
		rows, err := w.q.ReportExtrasForReports(ctx, sqlcgen.ReportExtrasForReportsParams{ViewerAccountID: tc.viewer, ReportIds: []int64{rep}})
		if err != nil || len(rows) != 1 {
			t.Fatalf("extras = %v, %v", rows, err)
		}
		if rows[0].CommentCount != 2 || rows[0].ViewerCommented != tc.commented {
			t.Fatalf("viewer %d: count %d commented %t, want 2 and %t", tc.viewer, rows[0].CommentCount, rows[0].ViewerCommented, tc.commented)
		}
	}
}

func TestMarkCommentDeletedMemQuerier(t *testing.T) {
	ctx := context.Background()
	w, rep := commentWorld(t)
	id := mcInsert(t, w, rep, mcAlice, nil, nil, "clear", "Water is at the steps")
	at := sqlcgen.MarkCommentDeletedParams{CommentID: id, AccountID: mcBob}
	if n, err := w.q.MarkCommentDeleted(ctx, at); err != nil || n != 0 {
		t.Fatalf("someone else's delete = %d, %v, want 0 rows", n, err)
	}
	if err := w.Comments.Delete(ctx, id, mcBob); !errors.Is(err, service.ErrCommentNotYours) {
		t.Fatalf("the service on someone else's delete = %v, want ErrCommentNotYours", err)
	}
	if err := w.Comments.Delete(ctx, id, mcAlice); err != nil {
		t.Fatal(err)
	}
	target, err := w.q.CommentTarget(ctx, id)
	if err != nil || !target.Deleted {
		t.Fatalf("after the delete the target = %+v, %v, want deleted", target, err)
	}
	if w.q.comments[0].p.Body != "" {
		t.Fatal("a deleted comment keeps its words")
	}
	at.AccountID = mcAlice
	if n, err := w.q.MarkCommentDeleted(ctx, at); err != nil || n != 0 {
		t.Fatalf("a second delete = %d, %v, want 0 rows", n, err)
	}
	if err := w.Comments.Delete(ctx, id, mcAlice); err != nil {
		t.Fatalf("a second delete through the service = %v, want nil", err)
	}
	if err := w.Comments.Delete(ctx, 9999, mcAlice); !errors.Is(err, service.ErrCommentGone) {
		t.Fatalf("an unknown comment's delete = %v, want ErrCommentGone", err)
	}
}

func TestCommentLikesMemQuerier(t *testing.T) {
	ctx := context.Background()
	w, rep := commentWorld(t)
	id := mcInsert(t, w, rep, mcAlice, nil, nil, "clear", "Water is at the steps")
	like := sqlcgen.LikeCommentParams{CommentID: id, AccountID: mcBob}
	if n, _ := w.q.LikeComment(ctx, like); n != 1 {
		t.Fatalf("a first like = %d rows, want 1", n)
	}
	if n, _ := w.q.LikeComment(ctx, like); n != 0 {
		t.Fatalf("a second like = %d rows, want 0", n)
	}
	st, err := w.q.CommentLikeState(ctx, sqlcgen.CommentLikeStateParams{CommentID: id, AccountID: mcBob})
	if err != nil || st.Likes != 1 || !st.ViewerLiked {
		t.Fatalf("like state = %+v, %v, want 1 and liked", st, err)
	}
	if _, err := w.q.LikeComment(ctx, sqlcgen.LikeCommentParams{CommentID: 9999, AccountID: mcBob}); err == nil {
		t.Fatal("a like on a comment that does not exist was taken")
	}
	un := sqlcgen.UnlikeCommentParams{CommentID: id, AccountID: mcBob}
	if n, _ := w.q.UnlikeComment(ctx, un); n != 1 {
		t.Fatalf("an unlike = %d rows, want 1", n)
	}
	if n, _ := w.q.UnlikeComment(ctx, un); n != 0 {
		t.Fatalf("a second unlike = %d rows, want 0", n)
	}
	// The visitor through the world: like twice is one like.
	for i := 0; i < 2; i++ {
		st, err := w.LikeComment(ctx, id)
		if err != nil || st.Likes != 1 || !st.ViewerLiked {
			t.Fatalf("the visitor's like %d = %+v, %v", i+1, st, err)
		}
	}
	if st, err := w.UnlikeComment(ctx, id); err != nil || st.Likes != 0 || st.ViewerLiked {
		t.Fatalf("the visitor's unlike = %+v, %v", st, err)
	}
}

func TestCommentCeilingMemQuerier(t *testing.T) {
	ctx := context.Background()
	w, rep := commentWorld(t)
	for i := 0; i < MaxCommentsPerWorld; i++ {
		mcInsert(t, w, rep, mcAlice, nil, nil, "clear", "Water is at the steps")
	}
	_, err := w.q.InsertComment(ctx, sqlcgen.InsertCommentParams{ReportID: rep, AccountID: mcAlice, Body: "One more", ModerationState: "clear"})
	if !errors.Is(err, ErrWorldFull) {
		t.Fatalf("a comment past the ceiling = %v, want ErrWorldFull", err)
	}
	if _, err := w.PostComment(ctx, rep, "One more from the visitor", nil); !errors.Is(err, ErrWorldFull) {
		t.Fatalf("the visitor's comment past the ceiling = %v, want ErrWorldFull", err)
	}
	if got := w.q.commentTotal(); got != MaxCommentsPerWorld {
		t.Fatalf("the world holds %d comments, want %d: a refused insert stored something", got, MaxCommentsPerWorld)
	}
	// The foreign keys.
	for _, p := range []sqlcgen.InsertCommentParams{
		{ReportID: 9999, AccountID: mcAlice, Body: "x", ModerationState: "clear"},
	} {
		if _, err := w.q.InsertComment(ctx, p); err == nil || errors.Is(err, ErrWorldFull) {
			t.Fatalf("a comment on a report that does not exist = %v, want a plain error", err)
		}
	}
}

func TestCommentForeignKeysMemQuerier(t *testing.T) {
	ctx := context.Background()
	w, rep := commentWorld(t)
	for _, p := range []sqlcgen.InsertCommentParams{
		{ReportID: 9999, AccountID: mcAlice, Body: "x", ModerationState: "clear"},
		{ReportID: rep, AccountID: mcAlice, ParentID: ptr(9999), ReplyToID: ptr(9999), Body: "x", ModerationState: "clear"},
	} {
		if _, err := w.q.InsertComment(ctx, p); err == nil {
			t.Fatalf("an insert with a missing key was taken: %+v", p)
		}
	}
	if got := w.q.commentTotal(); got != 0 {
		t.Fatalf("refused inserts stored %d comments", got)
	}
}

func TestInsertCommentUpdateWritesNothingMemQuerier(t *testing.T) {
	ctx := context.Background()
	w, rep := commentWorld(t)
	root := mcInsert(t, w, rep, mcAlice, nil, nil, "clear", "Water is at the steps")
	for _, kind := range []string{"comment_on_yours", "reply_to_yours"} {
		n, err := w.q.InsertCommentUpdate(ctx, sqlcgen.InsertCommentUpdateParams{
			ReportID: rep, Kind: kind, RecipientAccountID: VisitorAccountID, CommenterAccountID: mcAlice,
		})
		if err != nil || n != 0 {
			t.Fatalf("InsertCommentUpdate %s = %d, %v, want 0 rows and no error", kind, n, err)
		}
	}
	// A top level comment and a reply through the real service, which calls it.
	if _, err := w.Comments.Post(ctx, service.CommentInput{ReportID: rep, AccountID: mcAlice, HasUsername: true, Words: "Water is at the steps"}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Comments.Post(ctx, service.CommentInput{ReportID: rep, AccountID: mcBob, HasUsername: true, Words: "@bank_watch Same here", ReplyTo: ptr(root)}); err != nil {
		t.Fatal(err)
	}
	if err := w.Comments.NotifyCommentVisible(ctx, root); err != nil {
		t.Fatalf("NotifyCommentVisible = %v", err)
	}
}

func TestInsertCommentFlagRefusesMemQuerier(t *testing.T) {
	w, rep := commentWorld(t)
	id := mcInsert(t, w, rep, mcAlice, nil, nil, "clear", "Water is at the steps")
	if _, err := w.q.InsertCommentFlag(context.Background(), sqlcgen.InsertCommentFlagParams{CommentID: id, AccountID: mcBob}); err == nil {
		t.Fatal("InsertCommentFlag took a flag; the Demo has no comment flags")
	}
}

func TestCommentWorldsShareNothing(t *testing.T) {
	ctx := context.Background()
	a, repA := commentWorld(t)
	b, repB := commentWorld(t)
	if _, err := a.PostComment(ctx, repA, "Only in the first world", nil); err != nil {
		t.Fatal(err)
	}
	if b.q.commentTotal() != 0 {
		t.Fatal("a comment in one world reached another")
	}
	list, err := b.Comments.List(ctx, repB, VisitorAccountID, 0)
	if err != nil || len(list.Comments) != 0 || list.Count != 0 {
		t.Fatalf("the second world's list = %+v, %v, want empty", list, err)
	}
}

func TestWorldPostCommentIsTheVisitor(t *testing.T) {
	ctx := context.Background()
	w, rep := commentWorld(t)
	root := mcInsert(t, w, rep, mcAlice, nil, nil, "clear", "Water is at the steps")
	view, err := w.PostComment(ctx, rep, "@bank_watch Thank you", ptr(root))
	if err != nil {
		t.Fatal(err)
	}
	if !view.IsOwn || view.Author != VisitorUsername || view.ReplyToAuthor != "bank_watch" || !view.CanDelete {
		t.Fatalf("the visitor's reply = %+v", view)
	}
	if err := w.DeleteComment(ctx, root); !errors.Is(err, service.ErrCommentNotYours) {
		t.Fatalf("the visitor deleting someone else's comment = %v, want ErrCommentNotYours", err)
	}
	if err := w.DeleteComment(ctx, view.ID); err != nil {
		t.Fatalf("the visitor deleting their own = %v", err)
	}
}

// harassmentEntry is the first entry under [harassment] in the built in word
// list, read from disk at test time so no refused word is written in a Go file.
func harassmentEntry(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "moderation", "wordlist", "en.txt"))
	if err != nil {
		t.Fatal(err)
	}
	in := false
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			in = line == "[harassment]"
			continue
		}
		if in {
			return strings.TrimPrefix(line, "+")
		}
	}
	t.Fatal("en.txt has no [harassment] entry")
	return ""
}

func TestWorldCommentsUseTheBuiltInWordCheck(t *testing.T) {
	if _, ok := commentScreener().(*moderation.WordListScreener); !ok {
		t.Fatalf("a world's comment screener is %T, want the built in word check", commentScreener())
	}
	ctx := context.Background()
	w, rep := commentWorld(t)
	_, err := w.PostComment(ctx, rep, "Water is rising near the bridge, "+harassmentEntry(t), nil)
	var rej service.CommentRejectedError
	if !errors.As(err, &rej) {
		t.Fatalf("an abusive practice comment = %v, want CommentRejectedError", err)
	}
	if service.RejectMessage(rej.Reason) == "" {
		t.Fatal("the refusal has no sentence")
	}
	if w.q.commentTotal() != 0 {
		t.Fatal("a refused comment was stored")
	}
	if _, err := w.PostComment(ctx, rep, "Water is rising near the bridge", nil); err != nil {
		t.Fatalf("a calm practice comment = %v", err)
	}
}
