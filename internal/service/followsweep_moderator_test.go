package service

// followsweep_moderator_test.go pins the follow-up to quick 261202-fal: an
// account whose email is added to MODERATOR_EMAILS after people followed it has
// no public face, so the follow sweep built over HideModerators ends those
// follows with reason unavailable. Before 2026-12-02 the tag_lost sweep ended
// them for a moderator who was not Reliable; now that the tag is not read, the
// moderator rule has to. The test skips without DATABASE_URL.

import (
	"context"
	"testing"
	"time"
)

func TestFollowSweepEndsAListedModeratorsFollows(t *testing.T) {
	pool, q, t0, followee := sweepRig(t, "modfollow")
	ctx := context.Background()

	// With no moderator list the account is a plain reporter: nothing ends.
	plain := NewFollowSweep(HideModerators(q, nil), WithFollowSweepClock(func() time.Time { return t0 }))
	if ended, err := plain.SweepOnce(ctx); err != nil || ended != 0 {
		t.Fatalf("no list: SweepOnce = %d, %v; want 0, nil", ended, err)
	}

	// Its email goes on the list (it has a password, as SeedReporterAccount
	// gives every seeded account): both follows end as unavailable.
	listed := map[string]struct{}{"modfollow@example.com": {}}
	sweep := NewFollowSweep(HideModerators(q, listed), WithFollowSweepClock(func() time.Time { return t0 }))
	ended, err := sweep.SweepOnce(ctx)
	if err != nil {
		t.Fatalf("SweepOnce: %v", err)
	}
	if ended != 2 {
		t.Errorf("ended = %d, want 2", ended)
	}
	var unavailable, active int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FILTER (WHERE end_reason = 'unavailable'), count(*) FILTER (WHERE ended_at IS NULL)
		 FROM account_follows WHERE followee_id = $1`, followee).Scan(&unavailable, &active); err != nil {
		t.Fatalf("counting: %v", err)
	}
	if unavailable != 2 || active != 0 {
		t.Errorf("unavailable ends = %d, active = %d; want 2 and 0", unavailable, active)
	}
}
