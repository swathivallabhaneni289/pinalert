package service_test

// ratings_fix_test.go pins the Phase 9 code review fixes in the rating service
// (2026-10-30): WR-S01, WR-S02 and WR-S05. The tests skip without DATABASE_URL.
//
// Amended 2026-12-02 (owner, quick 261202-fal: "everything should be there for
// all accounts"): a rating no longer ends a follow and a moderator removal no
// longer restores one, so the WR-S01 and WR-S02 tests now pin that the follows
// stay active through every step and that a follow that ended with tag_lost
// before that date stays ended. The retries still succeed.

import (
	"context"
	"testing"
	"time"

	"pinalert/internal/service"
	"pinalert/internal/testutil"
)

// wantActive fails the test unless every follower still follows the reporter.
func (s *ratingScene) wantActive(step string, followers []int64) {
	s.t.Helper()
	for _, id := range followers {
		if n := s.count(`SELECT count(*) FROM account_follows WHERE follower_id = $1 AND followee_id = $2 AND ended_at IS NULL`, id, s.reporter); n != 1 {
			s.t.Errorf("%s: follower %d active rows = %d, want 1", step, id, n)
		}
	}
}

// wantStillEnded fails the test unless the follower's tag_lost follow is still
// ended.
func (s *ratingScene) wantStillEnded(step string, follower int64) {
	s.t.Helper()
	if n := s.count(`SELECT count(*) FROM account_follows WHERE follower_id = $1 AND ended_at IS NOT NULL AND end_reason = 'tag_lost'`, follower); n != 1 {
		s.t.Errorf("%s: the follow that ended with tag_lost was brought back", step)
	}
}

// TestRatingChangeAndRemovalKeepFollows was
// TestModeratorRemovalRestoresAfterTheRatingWasChanged (WR-S01): a low rating,
// a change of its stars and the moderator's removal leave every active follow
// in place and bring back no ended one.
func TestRatingChangeAndRemovalKeepFollows(t *testing.T) {
	s := newRatingScene(t)
	ctx := context.Background()
	active, _ := s.followScene()
	testutil.SeedRaters(t, s.pool, s.reporter, s.report, []int{1, 1, 1, 1})
	fifth := s.newRater("fifth.rater", "content", "confirm", "tdr1x55")
	mod := s.newRater("the.moderator", "", "", "")

	s.at = s.at.Add(time.Hour)
	if err := s.svc.Rate(ctx, fifth, s.username, 1); err != nil {
		t.Fatalf("Rate 1: %v", err)
	}
	if sig := s.signal(s.reporter); sig.Tag == service.ReporterReliable {
		t.Fatal("the fifth low rating did not pull the tag below Reliable")
	}
	s.wantActive("after the low rating", active)
	if n := s.count(`SELECT count(*) FROM account_follows WHERE followee_id = $1 AND end_reason = 'tag_lost'`, s.reporter); n != 0 {
		t.Errorf("follows ended with tag_lost = %d, want 0", n)
	}

	// A day later the rater changes the stars.
	s.at = s.at.Add(25 * time.Hour)
	if err := s.svc.Rate(ctx, fifth, s.username, 2); err != nil {
		t.Fatalf("Rate 2: %v", err)
	}
	s.at = s.at.Add(time.Hour)
	old := s.seedOldTagLostFollow("follower.oldtag")
	if err := s.svc.ModeratorRemove(ctx, mod, s.username, "fifth.rater"); err != nil {
		t.Fatalf("ModeratorRemove: %v", err)
	}
	if sig := s.signal(s.reporter); sig.Tag != service.ReporterReliable {
		t.Fatalf("after the removal the tag = %s, want Reliable", sig.Tag)
	}
	s.wantActive("after the removal", active)
	s.wantStillEnded("after the removal", old)
}

// TestModeratorRemovalRetryKeepsFollows was
// TestModeratorRemovalRetryFinishesTheRestore (WR-S02): when a removal
// committed and the moderator retries, the retry finds nothing left to remove,
// succeeds, and changes no follow.
func TestModeratorRemovalRetryKeepsFollows(t *testing.T) {
	s := newRatingScene(t)
	ctx := context.Background()
	active, _ := s.followScene()
	testutil.SeedRaters(t, s.pool, s.reporter, s.report, []int{1, 1, 1, 1})
	fifth := s.newRater("fifth.rater", "content", "confirm", "tdr1x55")
	mod := s.newRater("the.moderator", "", "", "")

	s.at = s.at.Add(time.Hour)
	if err := s.svc.Rate(ctx, fifth, s.username, 1); err != nil {
		t.Fatalf("Rate: %v", err)
	}
	// The first removal committed: the row is marked removed.
	s.at = s.at.Add(time.Hour)
	testutil.MustExec(t, s.pool, `UPDATE profile_ratings SET removed_at = $1, removed_by = $2 WHERE rater_id = $3 AND reporter_id = $4`, s.at, mod, fifth, s.reporter)
	old := s.seedOldTagLostFollow("follower.oldtag")
	s.wantActive("before the retry", active)

	s.at = s.at.Add(time.Minute)
	if err := s.svc.ModeratorRemove(ctx, mod, s.username, "fifth.rater"); err != nil {
		t.Fatalf("ModeratorRemove retry: %v", err)
	}
	s.wantActive("after the retry", active)
	s.wantStillEnded("after the retry", old)
	// A rating that was never there, or is still live, changes nothing.
	s.newRater("no.rating", "", "", "")
	if err := s.svc.ModeratorRemove(ctx, mod, s.username, "no.rating"); err != nil {
		t.Errorf("ModeratorRemove of a rating that is not there = %v, want nil", err)
	}
}

// TestMayRateIsFalseAfterAModeratorRemovedTheRating (WR-S05): the star box is
// not offered to a rater whose rating of this reporter a moderator removed,
// because every tap would be refused.
func TestMayRateIsFalseAfterAModeratorRemovedTheRating(t *testing.T) {
	s := newRatingScene(t)
	ctx := context.Background()
	rater := s.newRater("rater.one", "content", "confirm", "tdr1x55")
	mod := s.newRater("the.moderator", "", "", "")
	if may, err := s.svc.MayRate(ctx, rater, s.reporter); err != nil || !may {
		t.Fatalf("MayRate before = %v (%v), want true", may, err)
	}
	if err := s.svc.Rate(ctx, rater, s.username, 4); err != nil {
		t.Fatalf("Rate: %v", err)
	}
	if err := s.svc.ModeratorRemove(ctx, mod, s.username, "rater.one"); err != nil {
		t.Fatalf("ModeratorRemove: %v", err)
	}
	if may, err := s.svc.MayRate(ctx, rater, s.reporter); err != nil || may {
		t.Errorf("MayRate after the removal = %v (%v), want false", may, err)
	}
	if err := s.svc.Rate(ctx, rater, s.username, 5); err == nil {
		t.Error("Rate after the removal succeeded")
	}
}

// TestModeratorRemoveRaterRetryKeepsFollows was
// TestModeratorRemoveRaterRetryFinishesTheRestore (WR-S02): the same for a
// whole rater. A repeat removes 0 ratings, succeeds and changes no follow.
func TestModeratorRemoveRaterRetryKeepsFollows(t *testing.T) {
	s := newRatingScene(t)
	ctx := context.Background()
	active, _ := s.followScene()
	testutil.SeedRaters(t, s.pool, s.reporter, s.report, []int{1, 1, 1, 1})
	fifth := s.newRater("fifth.rater", "content", "confirm", "tdr1x55")
	mod := s.newRater("the.moderator", "", "", "")

	s.at = s.at.Add(time.Hour)
	if err := s.svc.Rate(ctx, fifth, s.username, 1); err != nil {
		t.Fatalf("Rate: %v", err)
	}
	s.at = s.at.Add(time.Hour)
	testutil.MustExec(t, s.pool, `UPDATE accounts SET rater_removed_at = $1, rater_removed_by = $2 WHERE id = $3`, s.at, mod, fifth)
	testutil.MustExec(t, s.pool, `UPDATE profile_ratings SET removed_at = $1, removed_by = $2 WHERE rater_id = $3`, s.at, mod, fifth)
	old := s.seedOldTagLostFollow("follower.oldtag")

	s.at = s.at.Add(time.Minute)
	n, err := s.svc.ModeratorRemoveRater(ctx, mod, "fifth.rater")
	if err != nil || n != 0 {
		t.Fatalf("ModeratorRemoveRater retry = %d (%v), want 0 and nil", n, err)
	}
	s.wantActive("after the retry", active)
	s.wantStillEnded("after the retry", old)
}
