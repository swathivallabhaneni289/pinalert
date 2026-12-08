package service_test

// reportername_test.go proves reporter_name rides beside reporter_profile_path
// under exactly the same rule (quick 261201-juk): a live view whose path is set
// carries the reporter's display name, nothing else carries one, and every
// finished view carries none (D-20). It reuses the rpp helpers of
// reporterpath_test.go without editing that file.

import (
	"context"
	"testing"
	"time"

	"pinalert/internal/service"
	"pinalert/internal/testutil"
)

func TestReporterName(t *testing.T) {
	r := newRppRig(t)
	viewer := testutil.SeedReporterAccount(t, r.pool, "rpn-viewer@example.com", "rpn-viewer-s")
	named := r.person(t, "rpn-named@example.com", "rpn-named-s", "ravi.k", "clear", true)
	testutil.MustExec(t, r.pool, "UPDATE accounts SET display_name = 'Ravi Kumar' WHERE id = $1", named)
	unnamed := r.person(t, "rpn-unnamed@example.com", "rpn-unnamed-s", "no.name", "clear", true)
	testutil.MustExec(t, r.pool, "UPDATE accounts SET display_name = NULL WHERE id = $1", unnamed)
	testutil.MustExec(t, r.pool, "UPDATE accounts SET username = 'viewer.me', username_screen = 'clear', display_name = 'Viewer Me', profile_public = true, profile_public_at = now() WHERE id = $1", viewer)

	namedRep := r.live(t, "rpn-named-s")
	unnamedRep := r.live(t, "rpn-unnamed-s")
	ownRep := r.live(t, "rpn-viewer-s")

	got := r.nearby(t, viewer)
	if v := got[namedRep]; v.ReporterProfilePath != "/u/ravi.k" || v.ReporterName != "Ravi Kumar" {
		t.Errorf("Nearby named: path %q name %q, want /u/ravi.k and Ravi Kumar", v.ReporterProfilePath, v.ReporterName)
	}
	if v := got[unnamedRep]; v.ReporterProfilePath != "/u/no.name" || v.ReporterName != "" {
		t.Errorf("Nearby no display name: path %q name %q, want /u/no.name and empty", v.ReporterProfilePath, v.ReporterName)
	}
	// Amended 2026-12-08 (owner): the reader's own report carries their name.
	if v := got[ownRep]; v.ReporterProfilePath != "/u/viewer.me" || v.ReporterName != "Viewer Me" {
		t.Errorf("Nearby own report: path %q name %q, want /u/viewer.me and Viewer Me", v.ReporterProfilePath, v.ReporterName)
	}

	if v := r.focus(t, namedRep, viewer); v.ReporterProfilePath != "/u/ravi.k" || v.ReporterName != "Ravi Kumar" {
		t.Errorf("Focus named: path %q name %q, want /u/ravi.k and Ravi Kumar", v.ReporterProfilePath, v.ReporterName)
	}
	if n := r.focus(t, unnamedRep, viewer).ReporterName; n != "" {
		t.Errorf("Focus no display name: name %q, want empty", n)
	}
	if v := r.focus(t, ownRep, viewer); v.ReporterProfilePath != "/u/viewer.me" || v.ReporterName != "Viewer Me" {
		t.Errorf("Focus own report: path %q name %q, want /u/viewer.me and Viewer Me", v.ReporterProfilePath, v.ReporterName)
	}

	// The one invariant: a name never travels without a path.
	check := func(where string, v service.ReportView) {
		if v.ReporterName != "" && v.ReporterProfilePath == "" {
			t.Errorf("%s report %d: name %q without a path", where, v.ID, v.ReporterName)
		}
	}
	for _, viewerID := range []int64{viewer, 0} {
		for _, v := range r.nearby(t, viewerID) {
			check("Nearby", v)
		}
		for _, id := range []int64{namedRep, unnamedRep, ownRep} {
			check("Focus", r.focus(t, id, viewerID))
		}
	}
}

func TestFinishedViewsCarryNoReporterName(t *testing.T) {
	r := newRppRig(t)
	viewer := testutil.SeedReporterAccount(t, r.pool, "rpn2-viewer@example.com", "rpn2-viewer-s")
	voter := testutil.SeedReporterAccount(t, r.pool, "rpn2-voter@example.com")
	pub := r.person(t, "rpn2-pub@example.com", "rpn2-pub-s", "ravi.k", "clear", true)
	testutil.MustExec(t, r.pool, "UPDATE accounts SET display_name = 'Ravi Kumar' WHERE id = $1", pub)

	liveRep := r.live(t, "rpn2-pub-s")
	resolvedRep := r.live(t, "rpn2-pub-s")
	r.vote(t, resolvedRep, voter, "content", "confirm", "tdr1v8y", r.now.Add(-90*time.Minute))
	r.vote(t, resolvedRep, pub, "resolution", "resolve", "tdr1v8y", r.now.Add(-time.Hour))
	expiredRep := testutil.SeedHistoryReport(t, r.pool, "rpn2-pub-s", "low", "flood", r.now.Add(-time.Hour))
	r.vote(t, expiredRep, voter, "content", "confirm", "tdr1v8y", r.now.Add(-3*time.Hour))

	if n := r.focus(t, liveRep, viewer).ReporterName; n != "Ravi Kumar" {
		t.Fatalf("control: live Focus name = %q, want Ravi Kumar", n)
	}
	for name, id := range map[string]int64{"resolved": resolvedRep, "expired": expiredRep} {
		v := r.focus(t, id, viewer)
		if v.View != service.FeedViewResolved && v.View != service.FeedViewPast {
			t.Fatalf("Focus %s: view = %q, want a finished view", name, v.View)
		}
		if v.ReporterName != "" {
			t.Errorf("Focus %s: name = %q, want empty (D-20)", name, v.ReporterName)
		}
	}
	page, err := r.svc.History(context.Background(), service.HistoryQuery{
		Latitude: rppLat, Longitude: rppLon, RadiusKm: 10, ViewerAccountID: viewer,
	})
	if err != nil {
		t.Fatalf("History: %v", err)
	}
	seen := map[int64]bool{}
	for _, v := range page.Reports {
		seen[v.ID] = true
		if v.ReporterName != "" {
			t.Errorf("History report %d: name = %q, want empty (D-20)", v.ID, v.ReporterName)
		}
	}
	if !seen[resolvedRep] || !seen[expiredRep] {
		t.Fatalf("History listed %v, want both the resolved and the expired report", seen)
	}
}
