package service_test

// blockhide_db_test.go proves on a real database the owner's rule of
// 2026-12-09: "If we blocked it, just keep it hidden. We don't have to see it."
// Every report posted by someone the reader blocked is hidden from the reader on
// every read the reader comes across it on: Nearby in every view, a report link
// (live and finished), Ended nearby, My votes, the Muted reports list, the
// comments of the report and its history. It works one way only, the trust of
// the report is the same for everyone else, and an unblock brings everything
// back. It needs DATABASE_URL and skips without it. Every person is made up, at
// example.com. Helpers carry the prefix bh.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pinalert/internal/service"
	sqlcgen "pinalert/internal/store/sqlc"
	"pinalert/internal/testutil"
)

const (
	bhLat = 12.9716
	bhLon = 77.5946
)

type bhRig struct {
	pool     *pgxpool.Pool
	now      time.Time
	reports  *service.ReportService
	auth     *service.AuthService
	mutes    *service.MuteService
	comments *service.CommentService
	timeline *service.TimelineService
}

func newBhRig(t *testing.T) *bhRig {
	t.Helper()
	pool := testutil.NewTestDB(t)
	now := time.Now().UTC().Truncate(time.Second)
	clock := func() time.Time { return now }
	q := sqlcgen.New(pool)
	reports := service.NewReportService(q, service.WithReportClock(clock))
	return &bhRig{
		pool:     pool,
		now:      now,
		reports:  reports,
		auth:     service.NewAuthService(q, nil, "https://pinalert.example", service.WithClock(clock)),
		mutes:    service.NewMuteService(q, service.WithMuteClock(clock)),
		comments: service.NewCommentService(q, service.WithCommentClock(clock)),
		timeline: service.NewTimelineService(q, reports, service.WithTimelineClock(clock)),
	}
}

// nearby returns the ids the reader gets in the given view of Nearby.
func (r *bhRig) nearby(t *testing.T, viewer int64, all, disputed bool) map[int64]bool {
	t.Helper()
	views, err := r.reports.Nearby(context.Background(), service.NearbyQuery{
		Latitude: bhLat, Longitude: bhLon, RadiusKm: 10, ViewerAccountID: viewer,
		All: all, IncludeDisputed: disputed,
	})
	if err != nil {
		t.Fatalf("Nearby: %v", err)
	}
	out := make(map[int64]bool, len(views))
	for _, v := range views {
		out[v.ID] = true
	}
	return out
}

func (r *bhRig) focus(t *testing.T, viewer, id int64) service.FocusStatus {
	t.Helper()
	res, err := r.reports.Focus(context.Background(), service.FocusQuery{
		ReportID: id, Latitude: bhLat, Longitude: bhLon, ViewerAccountID: viewer,
	})
	if err != nil {
		t.Fatalf("Focus(%d): %v", id, err)
	}
	return res.Status
}

func (r *bhRig) history(t *testing.T, viewer int64) map[int64]bool {
	t.Helper()
	page, err := r.reports.History(context.Background(), service.HistoryQuery{
		Latitude: bhLat, Longitude: bhLon, RadiusKm: 10, ViewerAccountID: viewer,
	})
	if err != nil {
		t.Fatalf("History: %v", err)
	}
	out := make(map[int64]bool, len(page.Reports))
	for _, v := range page.Reports {
		out[v.ID] = true
	}
	return out
}

func (r *bhRig) myVotes(t *testing.T, viewer int64) map[int64]bool {
	t.Helper()
	page, err := r.auth.ActivityPageForAccount(context.Background(), viewer)
	if err != nil {
		t.Fatalf("ActivityPageForAccount: %v", err)
	}
	out := make(map[int64]bool, len(page.Votes))
	for _, v := range page.Votes {
		out[v.Row.ID] = true
	}
	return out
}

// muted returns the reader's Muted reports row for the report, failing when it
// is not listed at all (a mute must always stay undoable).
func (r *bhRig) muted(t *testing.T, viewer, id int64) service.MutedReport {
	t.Helper()
	rows, err := r.mutes.MutedReports(context.Background(), viewer)
	if err != nil {
		t.Fatalf("MutedReports: %v", err)
	}
	for _, row := range rows {
		if row.ReportID == id {
			return row
		}
	}
	t.Fatalf("report %d is missing from the Muted reports list %+v", id, rows)
	return service.MutedReport{}
}

func (r *bhRig) vote(t *testing.T, reportID, account int64, cell string) {
	t.Helper()
	testutil.MustExec(t, r.pool,
		`INSERT INTO votes (report_id, account_id, kind, value, geohash_cell, created_at)
		 VALUES ($1, $2, 'content', 'confirm', $3, $4)`, reportID, account, cell, r.now.Add(-30*time.Minute))
}

// TestBlockHidesTheirReportsFromTheBlocker is the owner's rule end to end on the
// service reads: the viewer blocked the poster, so the poster's live, Critical
// and finished reports leave every read of the viewer, while a third person and
// the poster see what they saw before, and an unblock brings it all back.
func TestBlockHidesTheirReportsFromTheBlocker(t *testing.T) {
	r := newBhRig(t)
	ctx := context.Background()

	viewer := testutil.SeedReporterAccount(t, r.pool, "bh-viewer@example.com", "bh-sess-viewer")
	poster := testutil.SeedReporterAccount(t, r.pool, "bh-poster@example.com", "bh-sess-poster")
	other := testutil.SeedReporterAccount(t, r.pool, "bh-other@example.com", "bh-sess-other")

	live := testutil.SeedHistoryReport(t, r.pool, "bh-sess-poster", "low", "flood", r.now.Add(6*time.Hour))
	critical := testutil.SeedHistoryReport(t, r.pool, "bh-sess-poster", "critical", "flood", r.now.Add(6*time.Hour))
	ended := testutil.SeedHistoryReport(t, r.pool, "bh-sess-poster", "low", "flood", r.now.Add(-time.Hour))
	mine := testutil.SeedHistoryReport(t, r.pool, "bh-sess-viewer", "low", "flood", r.now.Add(6*time.Hour))
	mineEnded := testutil.SeedHistoryReport(t, r.pool, "bh-sess-viewer", "low", "flood", r.now.Add(-time.Hour))

	// The viewer confirmed the live report and muted it before the block, so it
	// is on My votes and on the Muted reports list. The third person confirmed
	// it too, from another spot.
	r.vote(t, live, viewer, "tdr1v8y")
	r.vote(t, live, other, "tdr1vc3")
	testutil.MustExec(t, r.pool, `INSERT INTO report_mutes (account_id, report_id) VALUES ($1, $2)`, viewer, live)

	theirs := []int64{live, critical}

	// Before the block the viewer sees every report, so the rig is sound.
	before := r.nearby(t, viewer, true, false)
	for _, id := range append([]int64{mine}, theirs...) {
		if !before[id] {
			t.Fatalf("before the block: report %d is missing from the viewer's Nearby %v", id, before)
		}
	}
	if !r.myVotes(t, viewer)[live] {
		t.Fatal("before the block: the confirmed report is missing from My votes")
	}
	if !r.history(t, viewer)[ended] {
		t.Fatal("before the block: the ended report is missing from Ended nearby")
	}
	if row := r.muted(t, viewer, live); !row.Available || row.Text == "" {
		t.Fatalf("before the block: the muted row is %+v, want available with words", row)
	}
	otherTrust := func() service.Trust {
		t.Helper()
		views, err := r.reports.Nearby(ctx, service.NearbyQuery{Latitude: bhLat, Longitude: bhLon, RadiusKm: 10, ViewerAccountID: other, All: true})
		if err != nil {
			t.Fatalf("Nearby for the third person: %v", err)
		}
		for _, v := range views {
			if v.ID == live {
				return v.Trust
			}
		}
		t.Fatalf("the third person cannot see report %d", live)
		return service.Trust{}
	}
	trustBefore := otherTrust()

	testutil.SeedBlock(t, r.pool, viewer, poster)

	// Nearby, in the default, the disputed and the All view.
	for _, view := range []struct {
		name          string
		all, disputed bool
	}{{"default", false, false}, {"disputed", false, true}, {"all", true, false}} {
		got := r.nearby(t, viewer, view.all, view.disputed)
		for _, id := range theirs {
			if got[id] {
				t.Errorf("%s view: the viewer still gets report %d of the person they blocked", view.name, id)
			}
		}
	}
	if got := r.nearby(t, viewer, true, false); !got[mine] {
		t.Errorf("the viewer's own report left their Nearby: %v", got)
	}

	// A report link answers unavailable, live, Critical and finished alike, the
	// answer a removed report gives.
	for _, id := range []int64{live, critical, ended} {
		if got := r.focus(t, viewer, id); got != service.FocusUnavailable {
			t.Errorf("Focus(%d) for the viewer = %q, want unavailable", id, got)
		}
	}
	if got := r.focus(t, viewer, mine); got != service.FocusOK {
		t.Errorf("Focus of the viewer's own report = %q, want ok", got)
	}

	// Ended nearby, My votes and the Muted reports list.
	if got := r.history(t, viewer); got[ended] || !got[mineEnded] {
		t.Errorf("Ended nearby for the viewer = %v, want %d left out and %d kept", got, ended, mineEnded)
	}
	if got := r.myVotes(t, viewer); got[live] {
		t.Errorf("My votes still lists report %d of the person the viewer blocked", live)
	}
	if row := r.muted(t, viewer, live); row.Available || row.Text != "" || row.Category != "" || row.Severity != "" {
		t.Errorf("the muted row of a blocked person's report = %+v, want unavailable with no words", row)
	}

	// The comments and the history of the report answer not found to the viewer.
	if _, err := r.comments.List(ctx, live, viewer, 0); !errors.Is(err, service.ErrReportNotFound) {
		t.Errorf("comments of report %d for the viewer: err = %v, want ErrReportNotFound", live, err)
	}
	if _, err := r.comments.ListReplies(ctx, live, viewer, 1, 0); !errors.Is(err, service.ErrReportNotFound) {
		t.Errorf("replies of report %d for the viewer: err = %v, want ErrReportNotFound", live, err)
	}
	if _, err := r.timeline.Timeline(ctx, live, viewer); !errors.Is(err, service.ErrReportNotFound) {
		t.Errorf("history of report %d for the viewer: err = %v, want ErrReportNotFound", live, err)
	}

	// Nothing changes for anyone else: the third person still sees it all with
	// the same trust, and the viewer's vote still counts.
	gotOther := r.nearby(t, other, true, false)
	for _, id := range theirs {
		if !gotOther[id] {
			t.Errorf("the third person lost report %d", id)
		}
		if got := r.focus(t, other, id); got != service.FocusOK {
			t.Errorf("Focus(%d) for the third person = %q, want ok", id, got)
		}
	}
	if got := r.history(t, other); !got[ended] {
		t.Errorf("Ended nearby for the third person lost report %d", ended)
	}
	if _, err := r.comments.List(ctx, live, other, 0); err != nil {
		t.Errorf("comments of report %d for the third person: %v", live, err)
	}
	if trustAfter := otherTrust(); trustAfter.ConfirmedPlaces != trustBefore.ConfirmedPlaces || trustBefore.ConfirmedPlaces != 2 {
		t.Errorf("the trust the third person sees changed: %+v, was %+v", trustAfter, trustBefore)
	}

	// One way only: the blocked person still sees the viewer's reports.
	if got := r.nearby(t, poster, true, false); !got[mine] {
		t.Errorf("the blocked person lost the viewer's report %d: %v", mine, got)
	}
	if got := r.focus(t, poster, mine); got != service.FocusOK {
		t.Errorf("Focus of the viewer's report for the blocked person = %q, want ok", got)
	}
	if got := r.history(t, poster); !got[mineEnded] {
		t.Errorf("Ended nearby for the blocked person lost the viewer's report %d", mineEnded)
	}

	// An unblock brings everything back.
	testutil.MustExec(t, r.pool, `DELETE FROM person_blocks WHERE blocker_id = $1 AND blocked_id = $2`, viewer, poster)
	after := r.nearby(t, viewer, true, false)
	for _, id := range theirs {
		if !after[id] {
			t.Errorf("after the unblock: report %d is still missing from the viewer's Nearby", id)
		}
		if got := r.focus(t, viewer, id); got != service.FocusOK {
			t.Errorf("after the unblock: Focus(%d) = %q, want ok", id, got)
		}
	}
	if !r.history(t, viewer)[ended] {
		t.Error("after the unblock: the ended report is still missing from Ended nearby")
	}
	if !r.myVotes(t, viewer)[live] {
		t.Error("after the unblock: the confirmed report is still missing from My votes")
	}
	if row := r.muted(t, viewer, live); !row.Available {
		t.Errorf("after the unblock: the muted row is %+v, want available", row)
	}
	if _, err := r.comments.List(ctx, live, viewer, 0); err != nil {
		t.Errorf("after the unblock: comments of report %d: %v", live, err)
	}
}
