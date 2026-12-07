package service

// updates_dismiss_test.go proves the x on a bell row through the service
// (quick 261207-mbh, owner 2026-12-07: "both"). The database tests skip without
// DATABASE_URL. Every person here is made up and uses example.com.

import (
	"context"
	"testing"
)

// TestDismissHidesTheFollowerRow: after the follow the list holds one unread
// row; Dismiss with its id and created_at empties the list and both numbers.
func TestDismissHidesTheFollowerRow(t *testing.T) {
	s := newFollowerScene(t)
	s.follow()

	item := s.wantOneRow("after the follow")
	if s.list().Unread != 1 {
		t.Fatalf("unread after the follow = %d, want 1", s.list().Unread)
	}

	n, err := s.updates.Dismiss(context.Background(), s.b, item.ID, item.CreatedAt)
	if err != nil || n != 1 {
		t.Fatalf("Dismiss = %d, %v; want 1, nil", n, err)
	}
	s.wantGone("after the x")
}

// TestClearThenAReFollowComesBack: Clear with the bounds of what was drawn
// empties the list and both numbers, and an unfollow then a follow brings the
// follower row back unread.
func TestClearThenAReFollowComesBack(t *testing.T) {
	ctx := context.Background()
	s := newFollowerScene(t)
	s.follow()

	item := s.wantOneRow("after the follow")
	n, err := s.updates.Clear(ctx, s.b, item.ID, item.CreatedAt)
	if err != nil || n != 1 {
		t.Fatalf("Clear = %d, %v; want 1, nil", n, err)
	}
	s.wantGone("after Clear")

	if err := s.people.Unfollow(ctx, s.a, "bellperson"); err != nil {
		t.Fatalf("Unfollow: %v", err)
	}
	s.follow()
	page := s.list()
	if len(page.Items) != 1 || page.Unread != 1 || !page.Items[0].Unread {
		t.Errorf("after a re follow: items %d, unread %d; want the follower row back, new, and 1 unread", len(page.Items), page.Unread)
	}
}
