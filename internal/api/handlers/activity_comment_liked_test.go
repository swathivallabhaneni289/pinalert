package handlers

// activity_comment_liked_test.go pins the My activity side of the like bell row
// (quick 261207-niy, owner 2026-12-07: "it should just say liked your comment"):
// the row opens the report at the liked comment, with the thread for a reply,
// and its summary is the event plus the category. It is in package handlers
// because fillUpdatesPart is not exported.

import (
	"testing"

	"pinalert/internal/service"
)

func TestActivityUpdatesCommentLikedOpensTheComment(t *testing.T) {
	page := service.ActivityPage{Posts: []service.ActivityReport{wm5Post(1, service.VisibilityLive, false)}}
	report, comment, thread := int64(17), int64(88), int64(80)
	item := service.UpdateItem{
		ID: 7, Kind: service.UpdateCommentLiked, Available: true, Unread: true,
		CreatedAt: wm5Now,
		Event:     service.NamedCommentLine(service.UpdateCommentLiked, "carol_c", 0),
		ReportID:  &report, CommentID: &comment,
		Category: service.CategoryFlood, Severity: service.SeverityLow,
	}
	view := wm5Cards(t, page, "")
	fillUpdatesPart(&view, service.UpdatesPage{Items: []service.UpdateItem{item}, Unread: 1, Total: 1}, false, wm5Now)
	p := wm5Part(t, view, "updates")
	if len(p.Updates) != 1 {
		t.Fatalf("rows = %d, want 1", len(p.Updates))
	}
	if got := p.Updates[0].Href; got != "/?report=17&comment=88" {
		t.Errorf("Href = %q, want /?report=17&comment=88", got)
	}
	if want := "carol_c liked your comment · " + updateCategoryWord(service.CategoryFlood); p.Summary != want {
		t.Errorf("Summary = %q, want %q", p.Summary, want)
	}

	// A like on a reply adds the thread.
	item.ThreadID = &thread
	view = wm5Cards(t, page, "")
	fillUpdatesPart(&view, service.UpdatesPage{Items: []service.UpdateItem{item}, Unread: 1, Total: 1}, false, wm5Now)
	if got := wm5Part(t, view, "updates").Updates[0].Href; got != "/?report=17&comment=88&thread=80" {
		t.Errorf("Href for a reply = %q, want the thread added", got)
	}

	// With no comment id the row opens the plain report address, never an
	// address with an empty comment.
	item.CommentID, item.ThreadID = nil, nil
	view = wm5Cards(t, page, "")
	fillUpdatesPart(&view, service.UpdatesPage{Items: []service.UpdateItem{item}, Unread: 1, Total: 1}, false, wm5Now)
	if got := wm5Part(t, view, "updates").Updates[0].Href; got != "/?report=17" {
		t.Errorf("Href with no comment id = %q, want the plain report address", got)
	}
}

// TestActivityUpdatesCommentRowsOpenTheComment pins the My activity side of the
// owner's ask of 2026-12-08 ("i think when we click the notification it shuld
// open the comment section"): a comment or reply row opens the report at its
// comment, with the thread for a reply, and with no comment id at the report's
// comments, never the bare report. A row that is not available stays plain.
func TestActivityUpdatesCommentRowsOpenTheComment(t *testing.T) {
	page := service.ActivityPage{Posts: []service.ActivityReport{wm5Post(1, service.VisibilityLive, false)}}
	report, comment, thread := int64(17), int64(91), int64(80)
	hrefOf := func(item service.UpdateItem) string {
		t.Helper()
		view := wm5Cards(t, page, "")
		fillUpdatesPart(&view, service.UpdatesPage{Items: []service.UpdateItem{item}, Unread: 1, Total: 1}, false, wm5Now)
		p := wm5Part(t, view, "updates")
		if len(p.Updates) != 1 {
			t.Fatalf("rows = %d, want 1", len(p.Updates))
		}
		return p.Updates[0].Href
	}
	for _, kind := range []service.UpdateKind{service.UpdateCommentOnYours, service.UpdateReplyToYours} {
		item := service.UpdateItem{
			ID: 7, Kind: kind, Available: true, Unread: true, CreatedAt: wm5Now,
			Event:    service.NamedCommentLine(kind, "carol_c", 0),
			ReportID: &report, CommentID: &comment,
			Category: service.CategoryFlood, Severity: service.SeverityLow,
		}
		if got := hrefOf(item); got != "/?report=17&comment=91" {
			t.Errorf("%s Href = %q, want /?report=17&comment=91", kind, got)
		}
		item.ThreadID = &thread
		if got := hrefOf(item); got != "/?report=17&comment=91&thread=80" {
			t.Errorf("%s Href for a reply = %q, want the thread added", kind, got)
		}
		item.CommentID, item.ThreadID = nil, nil
		if got := hrefOf(item); got != "/?report=17&comments=open" {
			t.Errorf("%s Href with no comment id = %q, want the report at its comments", kind, got)
		}
		item.Available, item.ReportID, item.Event = false, nil, service.UnavailableLine
		if got := hrefOf(item); got != "" {
			t.Errorf("%s Href when not available = %q, want a plain row", kind, got)
		}
	}
}
