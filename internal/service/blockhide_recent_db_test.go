package service_test

// blockhide_recent_db_test.go: the counts of an empty Active tab leave out the
// reports of a person the reader blocked (owner 2026-12-09: "If we blocked it,
// just keep it hidden. We don't have to see it."), so they match what Ended
// nearby lists for the same reader. It reuses the bh rig of blockhide_db_test.go
// and needs DATABASE_URL.

import (
	"context"
	"testing"
	"time"

	"pinalert/internal/service"
	"pinalert/internal/testutil"
)

func TestBlockLeavesTheirReportsOutOfTheRecentCounts(t *testing.T) {
	r := newBhRig(t)

	viewer := testutil.SeedReporterAccount(t, r.pool, "bh-recent-viewer@example.com", "bh-recent-viewer")
	poster := testutil.SeedReporterAccount(t, r.pool, "bh-recent-poster@example.com", "bh-recent-poster")
	testutil.SeedHistoryReport(t, r.pool, "bh-recent-poster", "low", "flood", r.now.Add(-time.Hour))
	testutil.SeedHistoryReport(t, r.pool, "bh-recent-viewer", "low", "flood", r.now.Add(-time.Hour))

	expired := func(viewer int64) int {
		t.Helper()
		counts, err := r.reports.RecentHistoryCounts(context.Background(), service.RecentQuery{
			Latitude: bhLat, Longitude: bhLon, RadiusKm: 10, ViewerAccountID: viewer,
		})
		if err != nil {
			t.Fatalf("RecentHistoryCounts: %v", err)
		}
		return counts.Expired
	}

	if got := expired(viewer); got != 2 {
		t.Fatalf("before the block: %d faded, want 2", got)
	}
	testutil.SeedBlock(t, r.pool, viewer, poster)
	if got := expired(viewer); got != 1 {
		t.Errorf("after the block: the viewer's count is %d faded, want 1", got)
	}
	if got := expired(poster); got != 2 {
		t.Errorf("after the block: the blocked person's count is %d faded, want 2 (one way only)", got)
	}
	if got := expired(0); got != 2 {
		t.Errorf("after the block: viewer 0 counts %d faded, want 2", got)
	}
}
