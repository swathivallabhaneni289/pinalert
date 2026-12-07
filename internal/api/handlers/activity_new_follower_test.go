package handlers

// activity_new_follower_test.go: the My activity Updates part opens a follower
// row at the follower's profile (quick 261207-imq, owner 2026-12-07).

import (
	"testing"

	"pinalert/internal/service"
)

func TestActivityUpdatesNewFollowerOpensTheProfile(t *testing.T) {
	page := service.ActivityPage{Posts: []service.ActivityReport{wm5Post(1, service.VisibilityLive, false)}}
	view := wm5Cards(t, page, "")
	item := service.UpdateItem{
		ID: 7, Kind: service.UpdateNewFollower, Available: true, Unread: true,
		CreatedAt:   wm5Now,
		Event:       service.NewFollowerLine("testingg"),
		ProfilePath: "/u/testingg",
	}
	fillUpdatesPart(&view, service.UpdatesPage{Items: []service.UpdateItem{item}, Unread: 1, Total: 1}, false, wm5Now)
	p := wm5Part(t, view, "updates")
	if len(p.Updates) != 1 {
		t.Fatalf("rows = %d, want 1", len(p.Updates))
	}
	row := p.Updates[0]
	if row.Href != "/u/testingg" {
		t.Errorf("Href = %q, want /u/testingg", row.Href)
	}
	if p.Summary != "testingg started following you" {
		t.Errorf("Summary = %q, want the event line itself", p.Summary)
	}

	// A follower row with no path opens nothing.
	item.ProfilePath = ""
	view = wm5Cards(t, page, "")
	fillUpdatesPart(&view, service.UpdatesPage{Items: []service.UpdateItem{item}, Unread: 1, Total: 1}, false, wm5Now)
	if got := wm5Part(t, view, "updates").Updates[0].Href; got != "" {
		t.Errorf("Href with no path = %q, want none", got)
	}
}
