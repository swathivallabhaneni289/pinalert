package official

// These tests run the GDACS feed against a real database and a fake GDACS: an
// httptest server that serves the recorded SEARCH fixtures through the client's
// test seam (plan 05-21). No test here reaches the real GDACS host. Every test
// takes its clock from gdacsNow, 2026-10-28 10:00 UTC, the day the fixtures were
// recorded, so the 48 hour keep decides what is current and not the wall clock.

import (
	"bytes"
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pinalert/internal/areas"
	sqlcgen "pinalert/internal/store/sqlc"
	"pinalert/internal/testutil"
)

type gdacsEnv struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
	srv  *fakeGdacs
	clk  *clock
	r    *Refresher
	svc  *Service
}

func newGdacsEnv(t *testing.T) *gdacsEnv {
	t.Helper()
	pool := testutil.NewTestDB(t)
	srv := newFakeGdacs(t)
	clk := &clock{t: gdacsNow}
	q := sqlcgen.New(pool)
	r := NewRefresher(pool, q, WithRefresherClock(clk.now), WithGdacs(testGdacsClient(srv.srv.URL, ClientConfig{}, 0)))
	svc := newService(r, q, areas.Default())
	svc.now = clk.now
	return &gdacsEnv{pool: pool, q: q, srv: srv, clk: clk, r: r, svc: svc}
}

// refresh moves the clock past the minimum gap and runs one GDACS refresh.
func (e *gdacsEnv) refresh(t *testing.T) (Result, error) {
	t.Helper()
	e.clk.set(e.clk.now().Add(GdacsMinGap))
	return e.r.RefreshIfDue(context.Background(), FeedGdacs)
}

func (e *gdacsEnv) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatalf("counting with %q: %v", query, err)
	}
	return n
}

func (e *gdacsEnv) hazard(t *testing.T, eventType string, eventID int64) sqlcgen.OfficialHazard {
	t.Helper()
	var h sqlcgen.OfficialHazard
	err := e.pool.QueryRow(context.Background(),
		`SELECT id, event_type, event_id, episode_id, name, alert_level, country, latitude, longitude,
		        from_date, to_date, is_current, severity_text, report_url, date_modified, first_seen_at, last_seen_at
		 FROM official_hazards WHERE event_type = $1 AND event_id = $2`, eventType, eventID).
		Scan(&h.ID, &h.EventType, &h.EventID, &h.EpisodeID, &h.Name, &h.AlertLevel, &h.Country, &h.Latitude, &h.Longitude,
			&h.FromDate, &h.ToDate, &h.IsCurrent, &h.SeverityText, &h.ReportUrl, &h.DateModified, &h.FirstSeenAt, &h.LastSeenAt)
	if err != nil {
		t.Fatalf("reading hazard %s %d: %v", eventType, eventID, err)
	}
	return h
}

func TestGdacsRefreshStores(t *testing.T) {
	e := newGdacsEnv(t)

	res, err := e.refresh(t)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if res.Skipped || res.ItemsSeen != 13 || res.Fetched != 13 || res.Stored != 5 {
		t.Fatalf("result = %+v, want 13 seen and 5 stored", res)
	}
	if e.srv.hits() != 2 {
		t.Fatalf("%d requests for one refresh, want 2", e.srv.hits())
	}
	if n := e.count(t, `SELECT count(*) FROM official_hazards`); n != 5 {
		t.Fatalf("%d hazards stored, want 5 (current cyclones from A, the in box points from B, once each)", n)
	}
	for _, dropped := range []struct {
		t  string
		id int64
	}{{"DR", 1000999}, {"DR", 1000998}, {"EQ", 1573141}, {"TC", 1001335}, {"FL", 1104239}, {"FL", 1104216}} {
		if n := e.count(t, `SELECT count(*) FROM official_hazards WHERE event_type = $1 AND event_id = $2`, dropped.t, dropped.id); n != 0 {
			t.Errorf("%s %d was stored", dropped.t, dropped.id)
		}
	}

	tc := e.hazard(t, "TC", 1001345)
	if tc.Name != "Tropical Cyclone ARNAB-26" || tc.AlertLevel != "Red" || tc.Country != "India" || !tc.IsCurrent ||
		tc.Latitude != 16.4 || tc.Longitude != 81.8 || tc.EpisodeID == nil || *tc.EpisodeID != 10 {
		t.Errorf("stored cyclone = %+v", tc)
	}
	if tc.ReportUrl != "https://www.gdacs.org/report.aspx?eventid=1001345&episodeid=10&eventtype=TC" {
		t.Errorf("stored report url = %q", tc.ReportUrl)
	}
	if !tc.ToDate.Valid || !tc.ToDate.Time.Equal(time.Date(2026, 10, 28, 6, 0, 0, 0, time.UTC)) {
		t.Errorf("stored to_date = %v", tc.ToDate)
	}
	firstSeen := tc.FirstSeenAt
	if !firstSeen.Equal(e.clk.now()) {
		t.Errorf("first_seen_at = %v, want the refresher clock %v", firstSeen, e.clk.now())
	}

	st, err := e.r.Status(context.Background(), FeedGdacs)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if st.LastSuccessAt == nil || !st.LastSuccessAt.Equal(e.clk.now()) || st.ItemsSeen != 13 || st.LastError != "" || st.ConsecutiveFailures != 0 {
		t.Errorf("gdacs status = %+v, want a success now with 13 items", st)
	}
	// SACHET's row is untouched by a GDACS refresh.
	if s, _ := e.r.Status(context.Background(), FeedSachet); s.LastAttemptAt != nil || s.LastSuccessAt != nil {
		t.Errorf("a GDACS refresh touched the sachet row: %+v", s)
	}

	// Inside the gap nothing is requested.
	e.clk.set(e.clk.now().Add(GdacsMinGap - time.Minute))
	if res, err := e.r.RefreshIfDue(context.Background(), FeedGdacs); err != nil || !res.Skipped {
		t.Fatalf("a call inside the 15 minute gap: %+v, %v; want Skipped", res, err)
	}
	if e.srv.hits() != 2 {
		t.Errorf("%d requests after a skipped call, want still 2", e.srv.hits())
	}

	// Past the gap the same events are updated in place.
	e.srv.mu.Lock()
	e.srv.a = bytes.ReplaceAll(e.srv.a, []byte("Tropical Cyclone ARNAB-26"), []byte("Tropical Cyclone ARNAB-26 (updated)"))
	e.srv.b = bytes.ReplaceAll(e.srv.b, []byte("Tropical Cyclone ARNAB-26"), []byte("Tropical Cyclone ARNAB-26 (updated)"))
	e.srv.mu.Unlock()
	res, err = e.refresh(t)
	if err != nil || res.Skipped || res.Stored != 5 {
		t.Fatalf("second refresh: %+v, %v", res, err)
	}
	if n := e.count(t, `SELECT count(*) FROM official_hazards`); n != 5 {
		t.Fatalf("%d hazards after a second refresh, want still 5", n)
	}
	again := e.hazard(t, "TC", 1001345)
	if again.ID != tc.ID || again.Name != "Tropical Cyclone ARNAB-26 (updated)" {
		t.Errorf("second refresh row = id %d name %q, want the same row renamed", again.ID, again.Name)
	}
	if !again.FirstSeenAt.Equal(firstSeen) || !again.LastSeenAt.Equal(e.clk.now()) {
		t.Errorf("first_seen_at %v last_seen_at %v, want %v kept and the new time", again.FirstSeenAt, again.LastSeenAt, firstSeen)
	}

	t.Run("what a pin may show", func(t *testing.T) {
		ctx := context.Background()
		now := time.Date(2026, 10, 28, 10, 0, 0, 0, time.UTC)
		rows, err := e.q.CurrentOfficialHazards(ctx, now.Add(-GdacsEndedKeep))
		if err != nil {
			t.Fatalf("CurrentOfficialHazards: %v", err)
		}
		var got []string
		for _, r := range rows {
			got = append(got, r.EventType+":"+strconv.FormatInt(r.EventID, 10))
		}
		// Amended 2026-11-27 (quick 261127-vlu): all five are current pins.
		// TC 1001338 (todate 25 Oct 18:00) and EQ 1573845 (25 Oct 22:01) were
		// dropped by todate before, while GDACS still marked them current. The
		// keep is now the refresher's last sight of each.
		if want := "TC:1001345,TC:1001338,EQ:1574196,EQ:1574148,EQ:1573845"; strings.Join(got, ",") != want {
			t.Errorf("current hazards = %s, want %s", strings.Join(got, ","), want)
		}

		// A box around Vijayawada and the Godavari delta holds the cyclone's point.
		box, err := e.q.OfficialHazardsInBox(ctx, sqlcgen.OfficialHazardsInBoxParams{
			SeenAfter: now.Add(-GdacsEndedKeep), MinLat: 15.5, MaxLat: 17.5, MinLon: 80, MaxLon: 82})
		if err != nil || len(box) != 1 || box[0].EventID != 1001345 {
			t.Errorf("hazards in the box = %+v, %v; want only the cyclone", box, err)
		}
		none, err := e.q.OfficialHazardsInBox(ctx, sqlcgen.OfficialHazardsInBoxParams{
			SeenAfter: now.Add(-GdacsEndedKeep), MinLat: 10, MaxLat: 12, MinLon: 76, MaxLon: 78})
		if err != nil || len(none) != 0 {
			t.Errorf("hazards in an empty box = %+v, %v", none, err)
		}
	})

	t.Run("a hazard GDACS stopped calling current leaves", func(t *testing.T) {
		e.srv.mu.Lock()
		e.srv.b = bytes.Replace(e.srv.b, []byte(`"iscurrent": "true"`), []byte(`"iscurrent": "false"`), -1)
		e.srv.mu.Unlock()
		if _, err := e.refresh(t); err != nil {
			t.Fatalf("refresh: %v", err)
		}
		rows, err := e.q.CurrentOfficialHazards(context.Background(), e.clk.now().Add(-GdacsEndedKeep))
		if err != nil {
			t.Fatalf("CurrentOfficialHazards: %v", err)
		}
		for _, r := range rows {
			if r.EventType == "EQ" {
				t.Errorf("EQ %d is still current after GDACS marked it not current", r.EventID)
			}
		}
	})

	// Quick 261127-vlu: the end query is the only path to not current, and it
	// sets last_seen_at once, so the time an ended event shows (and the 48 hour
	// keep of the Recently ended row) is the refresh that first saw it end.
	t.Run("a second refresh with the same answer keeps the ended time", func(t *testing.T) {
		endedAt := e.clk.now()
		for _, id := range []int64{1574196, 1574148, 1573845} {
			if h := e.hazard(t, "EQ", id); h.IsCurrent || !h.LastSeenAt.Equal(endedAt) {
				t.Fatalf("EQ %d = current %v last seen %v, want ended at %v", id, h.IsCurrent, h.LastSeenAt, endedAt)
			}
		}
		if _, err := e.refresh(t); err != nil {
			t.Fatalf("refresh: %v", err)
		}
		for _, id := range []int64{1574196, 1574148, 1573845} {
			if h := e.hazard(t, "EQ", id); h.IsCurrent || !h.LastSeenAt.Equal(endedAt) {
				t.Errorf("EQ %d = current %v last seen %v, want still ended at %v, the first refresh that saw it end",
					id, h.IsCurrent, h.LastSeenAt, endedAt)
			}
		}
	})

	// WR-S03 of the Phase 5 review: an event only request A returns (the
	// cyclone 1001338 lies outside the South Asia box) leaves the map when A
	// marks it not current.
	t.Run("a request A only hazard GDACS stopped calling current leaves", func(t *testing.T) {
		current := func() bool {
			t.Helper()
			rows, err := e.q.CurrentOfficialHazards(context.Background(), e.clk.now().Add(-GdacsEndedKeep))
			if err != nil {
				t.Fatalf("CurrentOfficialHazards: %v", err)
			}
			for _, r := range rows {
				if r.EventType == "TC" && r.EventID == 1001338 {
					return true
				}
			}
			return false
		}
		// First it runs on, so the row is current.
		e.srv.mu.Lock()
		e.srv.a = bytes.Replace(e.srv.a, []byte(`"todate": "2026-10-25T18:00:00"`), []byte(`"todate": "2026-10-30T18:00:00"`), 1)
		e.srv.mu.Unlock()
		if _, err := e.refresh(t); err != nil {
			t.Fatalf("refresh: %v", err)
		}
		if !current() {
			t.Fatalf("TC 1001338 is not current after request A extended it; the case needs it current first")
		}
		e.srv.mu.Lock()
		e.srv.a = bytes.Replace(e.srv.a, []byte(`"iscurrent": "true"`), []byte(`"iscurrent": "false"`), -1)
		e.srv.mu.Unlock()
		if _, err := e.refresh(t); err != nil {
			t.Fatalf("refresh: %v", err)
		}
		if current() {
			t.Errorf("TC 1001338 is still current after request A marked it not current")
		}
	})

	// Quick 261127-vlu and WR-S03: a row that was never current is never
	// stored. B's copies are all not current here; one gets an id never seen.
	t.Run("a not current B event in the box that was never stored makes no row", func(t *testing.T) {
		e.srv.mu.Lock()
		e.srv.b = bytes.Replace(e.srv.b, []byte(`"eventid": 1574196,`), []byte(`"eventid": 1579999,`), 1)
		e.srv.mu.Unlock()
		if _, err := e.refresh(t); err != nil {
			t.Fatalf("refresh: %v", err)
		}
		if n := e.count(t, `SELECT count(*) FROM official_hazards WHERE event_type = 'EQ' AND event_id = 1579999`); n != 0 {
			t.Errorf("EQ 1579999, never current, was stored")
		}
	})
}

// TestGdacsHazardWithoutEndDate: a current hazard with no end date leaves when
// it was last seen more than 48 hours ago, so a row GDACS stopped mentioning
// cannot stay on the map for ever.
//
// Amended 2026-11-27 (quick 261127-vlu): comment only. The keep is the
// refresher's last sight for every row now, with or without an end date.
func TestGdacsHazardWithoutEndDate(t *testing.T) {
	e := newGdacsEnv(t)
	insert := func(id int64, lastSeen time.Time) {
		testutil.MustExec(t, e.pool,
			`INSERT INTO official_hazards (event_type, event_id, name, alert_level, latitude, longitude, is_current, first_seen_at, last_seen_at)
			 VALUES ('EQ', $1, 'no end date', 'Green', 20, 78, true, $2, $2)`, id, lastSeen)
	}
	insert(1, gdacsNow.Add(-3*time.Hour))
	insert(2, gdacsNow.Add(-GdacsEndedKeep-time.Hour))
	rows, err := e.q.CurrentOfficialHazards(context.Background(), gdacsNow.Add(-GdacsEndedKeep))
	if err != nil || len(rows) != 1 || rows[0].EventID != 1 {
		t.Fatalf("current hazards = %+v, %v; want only the one seen 3 hours ago", rows, err)
	}
}

// TestGdacsLeavesReportsAlone: a GDACS refresh writes official_hazards and the
// feed status row and nothing else. Crowd reports and votes are the trust
// mechanic's data; an official event is never one of them (D-15, T-05-110).
func TestGdacsLeavesReportsAlone(t *testing.T) {
	e := newGdacsEnv(t)
	testutil.SeedReports(t, e.pool, 6, 16.5062, 80.6480)
	testutil.SeedOfficialAlert(t, e.pool, testutil.OfficialAlertSeed{Tier: "state", StateCodes: []int{28}})

	snap := func(table string) string {
		var s *string
		if err := e.pool.QueryRow(context.Background(),
			`SELECT md5(coalesce(string_agg(t::text, '|' ORDER BY t::text), '')) FROM `+table+` t`).Scan(&s); err != nil {
			t.Fatalf("snapshot of %s: %v", table, err)
		}
		return *s
	}
	tables := []string{"reports", "votes", "sessions", "accounts", "official_alerts", "official_alert_areas", "official_push_outbox", "push_outbox", "updates"}
	before := map[string]string{}
	for _, tb := range tables {
		before[tb] = snap(tb)
	}
	nReports := e.count(t, `SELECT count(*) FROM reports`)
	if nReports != 6 {
		t.Fatalf("test setup: %d reports", nReports)
	}

	if res, err := e.refresh(t); err != nil || res.Stored != 5 {
		t.Fatalf("refresh: %+v, %v", res, err)
	}
	if _, err := e.refresh(t); err != nil {
		t.Fatalf("second refresh: %v", err)
	}

	for _, tb := range tables {
		if got := snap(tb); got != before[tb] {
			t.Errorf("a GDACS refresh changed the %s table", tb)
		}
	}
	if e.count(t, `SELECT count(*) FROM official_hazards`) != 5 {
		t.Error("the hazards were not stored")
	}
}

// TestGdacsStatusSeparate: a failing GDACS fetch marks only the gdacs row with
// its error word and leaves SACHET's status as it was, and the view tells the
// two feeds' freshness apart (ALERT-04, D-15).
func TestGdacsStatusSeparate(t *testing.T) {
	e := newGdacsEnv(t)
	ctx := context.Background()

	sAt := gdacsNow.Add(-5 * time.Minute)
	testutil.SetOfficialFeedStatus(t, e.pool, "sachet", &sAt, &sAt, 20)
	sachetBefore, err := e.r.Status(ctx, FeedSachet)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}

	if _, err := e.refresh(t); err != nil {
		t.Fatalf("first refresh: %v", err)
	}
	firstOK := e.clk.now()

	e.srv.setMode("failB")
	res, err := e.refresh(t)
	if err == nil || res.ErrorClass != "status" {
		t.Fatalf("failing refresh: %+v, %v; want the status word", res, err)
	}
	g, err := e.r.Status(ctx, FeedGdacs)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if g.LastError != "status" || g.ConsecutiveFailures != 1 || g.LastSuccessAt == nil || !g.LastSuccessAt.Equal(firstOK) {
		t.Errorf("gdacs status = %+v, want error status, one failure and the first success kept", g)
	}
	if n := e.count(t, `SELECT count(*) FROM official_hazards`); n != 5 {
		t.Errorf("%d hazards after a failed run, want the 5 from the good run kept", n)
	}
	sachetAfter, err := e.r.Status(ctx, FeedSachet)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if sachetAfter.LastError != "" || sachetAfter.ConsecutiveFailures != 0 || sachetAfter.ItemsSeen != sachetBefore.ItemsSeen ||
		sachetAfter.LastAttemptAt == nil || !sachetAfter.LastAttemptAt.Equal(*sachetBefore.LastAttemptAt) ||
		sachetAfter.LastSuccessAt == nil || !sachetAfter.LastSuccessAt.Equal(*sachetBefore.LastSuccessAt) {
		t.Errorf("sachet status changed: before %+v after %+v", sachetBefore, sachetAfter)
	}

	// Two hours on, SACHET was checked a few minutes ago and GDACS last
	// succeeded two hours ago: the view says fresh for one and stale for the other.
	e.clk.set(firstOK.Add(2 * time.Hour))
	recent := e.clk.now().Add(-3 * time.Minute)
	testutil.SetOfficialFeedStatus(t, e.pool, "sachet", &recent, &recent, 20)
	lat, lon := 16.5062, 80.6480
	v, err := e.svc.Alerts(ctx, 0, &lat, &lon)
	if err != nil {
		t.Fatalf("Alerts: %v", err)
	}
	if v.State != StateFresh || v.HazardState != StateStale {
		t.Fatalf("state %q hazard state %q, want fresh and stale", v.State, v.HazardState)
	}
	if v.HazardAgeSeconds == nil || *v.HazardAgeSeconds != 7200 || v.HazardLastSuccessAt == nil || !v.HazardLastSuccessAt.Equal(firstOK) {
		t.Errorf("hazard age %v last success %v, want 7200 seconds since %v", v.HazardAgeSeconds, v.HazardLastSuccessAt, firstOK)
	}
	if v.AgeSeconds == nil || *v.AgeSeconds != 180 {
		t.Errorf("alerts age = %v, want 180: SACHET's own", v.AgeSeconds)
	}
}

func seedHazardRow(t *testing.T, e *gdacsEnv, id int64, level string, lat, lon float64, to time.Time) {
	t.Helper()
	testutil.MustExec(t, e.pool,
		`INSERT INTO official_hazards (event_type, event_id, name, alert_level, country, latitude, longitude, from_date, to_date, is_current, severity_text, report_url, first_seen_at, last_seen_at)
		 VALUES ('EQ', $1, 'Earthquake in India', $2, 'India', $3, $4, $5, $6, true, 'Magnitude 5.0M', 'https://www.gdacs.org/report.aspx?eventid=1', $5, $5)`,
		id, level, lat, lon, to.Add(-6*time.Hour), to)
}

// TestAlertsListHazardsFromTheDatabase: the service reads the hazards in the
// reader's district and the home district, tests the point in Go, lists nothing
// when the hazard feed is not fresh, and gives pins only when it is fresh.
func TestAlertsListHazardsFromTheDatabase(t *testing.T) {
	e := newGdacsEnv(t)
	ctx := context.Background()
	lat, lon := 16.5062, 80.6480 // Vijayawada, district 749
	ix := areas.Default()
	d, ok := ix.Locate(lat, lon)
	if !ok || d.Code != 749 {
		t.Fatalf("test setup: Vijayawada is in %+v", d)
	}

	recent := gdacsNow.Add(-2 * time.Minute)
	testutil.SetOfficialFeedStatus(t, e.pool, "sachet", &recent, &recent, 20)
	testutil.SetOfficialFeedStatus(t, e.pool, "gdacs", &recent, &recent, 5)

	// Amended 2026-11-27 (quick 261127-vlu): seedHazardRow stores last_seen_at
	// as the given todate minus 6 hours, and the keep reads last_seen_at, never
	// todate. Hazard 3 was last seen 55 hours ago, so it is gone; hazard 4 was
	// last seen (and ended) 5.5 hours ago.
	seedHazardRow(t, e, 1, "Red", lat, lon, gdacsNow.Add(-time.Hour))                                 // in the district, todate an hour ago, current
	seedHazardRow(t, e, 2, "Orange", 28.6, 77.2, gdacsNow.Add(time.Hour))                             // Delhi: another district
	seedHazardRow(t, e, 3, "Green", lat, lon, gdacsNow.Add(-GdacsEndedKeep-time.Hour))                // last seen 55 hours ago
	seedHazardRow(t, e, 4, "Green", lat+0.0005, lon+0.0005, gdacsNow.Add(30*time.Minute))             // in the district, todate ahead
	seedHazardRow(t, e, 5, "Red", -33.9, 151.2, gdacsNow.Add(time.Hour))                              // Sydney: no district
	testutil.MustExec(t, e.pool, `UPDATE official_hazards SET is_current = false WHERE event_id = 4`) // GDACS says not current

	v, err := e.svc.Alerts(ctx, 0, &lat, &lon)
	if err != nil {
		t.Fatalf("Alerts: %v", err)
	}
	if v.HazardState != StateFresh {
		t.Fatalf("hazard state = %q", v.HazardState)
	}
	// Amended 2026-11-27 (quick 261127-jwe): an ended event is listed in its
	// own Recently ended group, never in the reader's group.
	// Amended 2026-11-27 (quick 261127-vlu): hazard 1 is current, so it is
	// live in the reader's group whatever its todate (an earthquake: nothing
	// on the right). Hazard 4, which GDACS no longer marks current, is the one
	// Recently ended row, at the time it was last seen.
	if got := strings.Join(groupKinds(v), ","); got != "reader,ended" {
		t.Fatalf("groups = %s (%+v), want reader then ended", got, v.Groups)
	}
	live := v.Groups[0].Rows
	if len(live) != 1 || live[0].LevelWord != "Red" || live[0].Ended || live[0].Ongoing || !live[0].ExpiresAt.IsZero() {
		t.Errorf("reader rows = %+v, want the one live Red earthquake with no end shown", live)
	}
	ended := v.Groups[1]
	if ended.Label != "Recently ended" || len(ended.Rows) != 1 || ended.Rows[0].LevelWord != "Green" || !ended.Rows[0].Ended ||
		!ended.Rows[0].ExpiresAt.Equal(gdacsNow.Add(30*time.Minute-6*time.Hour)) {
		t.Errorf("ended group = %+v, want hazard 4 ended at its last sight", ended)
	}
	if v.Count != 1 {
		t.Errorf("Count = %d, want 1", v.Count)
	}
	if v.Banner != nil {
		t.Errorf("banner = %+v, want none", *v.Banner)
	}

	pins, err := e.svc.Pins(ctx)
	if err != nil {
		t.Fatalf("Pins: %v", err)
	}
	if pins.State != StateFresh || len(pins.Pins) != 3 {
		t.Fatalf("pins = %+v, want 3 current hazards (1, 2 and 5; 3 was last seen long ago and 4 is not current)", pins)
	}
	for _, p := range pins.Pins {
		if !p.IsCurrent {
			t.Errorf("pin %d is not current", p.ID)
		}
	}
	for _, p := range pins.Pins {
		if p.ReportURL != "https://www.gdacs.org/report.aspx?eventid=1" {
			t.Errorf("pin report url = %q", p.ReportURL)
		}
	}

	// A hazard feed last checked two hours ago lists no rows and gives no pins.
	old := gdacsNow.Add(-2 * time.Hour)
	testutil.SetOfficialFeedStatus(t, e.pool, "gdacs", &recent, &old, 5)
	v, err = e.svc.Alerts(ctx, 0, &lat, &lon)
	if err != nil || v.HazardState != StateStale || v.Count != 0 {
		t.Fatalf("stale: state %q count %d err %v, want stale with no rows", v.HazardState, v.Count, err)
	}
	pins, err = e.svc.Pins(ctx)
	if err != nil || pins.State != StateStale || len(pins.Pins) != 0 || pins.AgeSeconds == nil || *pins.AgeSeconds != 7200 {
		t.Fatalf("stale pins = %+v, %v; want stale, 7200 seconds and no pins", pins, err)
	}
}

// TestGdacsRefreshNoContentA pins quick 261127-s9w against a real database:
// request A answers 204 No Content (no Orange or Red event anywhere in 14 days,
// as on 2026-11-27) and request B answers its fixture. The refresh succeeds,
// stores what B found and records a success for the gdacs row.
func TestGdacsRefreshNoContentA(t *testing.T) {
	e := newGdacsEnv(t)
	ctx := context.Background()
	e.srv.setMode("noContentA")

	res, err := e.refresh(t)
	if err != nil {
		t.Fatalf("refresh: %v (class %s)", err, ErrorClass(err))
	}
	if res.Skipped || res.ItemsSeen != 8 || res.Fetched != 8 || res.Stored != 4 {
		t.Fatalf("result = %+v, want 8 seen and 4 stored", res)
	}
	if e.srv.hits() != 2 {
		t.Errorf("%d requests, want 2", e.srv.hits())
	}
	if n := e.count(t, `SELECT count(*) FROM official_hazards`); n != 4 {
		t.Errorf("%d hazards stored, want the 4 in box points of B", n)
	}
	if n := e.count(t, `SELECT count(*) FROM official_hazards WHERE event_type = 'TC' AND event_id = 1001338`); n != 0 {
		t.Errorf("TC 1001338, which only A returns, was stored")
	}
	st, err := e.r.Status(ctx, FeedGdacs)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if st.LastSuccessAt == nil || !st.LastSuccessAt.Equal(e.clk.now()) || st.ItemsSeen != 8 || st.LastError != "" || st.ConsecutiveFailures != 0 {
		t.Errorf("gdacs status = %+v, want a success now with 8 items", st)
	}
	if s, _ := e.r.Status(ctx, FeedSachet); s.LastAttemptAt != nil || s.LastSuccessAt != nil {
		t.Errorf("a GDACS refresh touched the sachet row: %+v", s)
	}
}

// TestGdacsRefreshAllNoContent is the test copy's state on 2026-11-27: a gdacs
// feed that never succeeded, and both requests answer 204. That is a check that
// found nothing, so it is a success with zero rows (quick 261127-s9w).
func TestGdacsRefreshAllNoContent(t *testing.T) {
	e := newGdacsEnv(t)
	e.srv.setMode("noContent")

	res, err := e.refresh(t)
	if err != nil {
		t.Fatalf("refresh: %v (class %s)", err, ErrorClass(err))
	}
	if res.Skipped || res.ItemsSeen != 0 || res.Stored != 0 {
		t.Fatalf("result = %+v, want a run that saw and stored nothing", res)
	}
	if n := e.count(t, `SELECT count(*) FROM official_hazards`); n != 0 {
		t.Errorf("%d hazards stored, want none", n)
	}
	st, err := e.r.Status(context.Background(), FeedGdacs)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if st.LastSuccessAt == nil || !st.LastSuccessAt.Equal(e.clk.now()) || st.LastError != "" || st.ConsecutiveFailures != 0 {
		t.Errorf("gdacs status = %+v, want a success now", st)
	}
}

// TestGdacsNoContentLikeEmptyList shows that a 204 from request A leaves the
// table and the status row exactly as a 200 with an empty features list does
// (quick 261127-s9w). Nothing is deleted and nothing is ended by A: a row only A
// returned keeps its last_seen_at and leaves the map 48 hours after it was last
// seen (amended 2026-11-27, quick 261127-vlu).
func TestGdacsNoContentLikeEmptyList(t *testing.T) {
	ctx := context.Background()
	run := func(mode string) (string, *gdacsEnv, time.Time, time.Time) {
		e := newGdacsEnv(t)
		if res, err := e.refresh(t); err != nil || res.Stored != 5 {
			t.Fatalf("%s: first refresh = %+v, %v; want 5 stored", mode, res, err)
		}
		first := e.clk.now()
		e.srv.setMode(mode)
		if _, err := e.refresh(t); err != nil {
			t.Fatalf("%s: second refresh: %v (class %s)", mode, err, ErrorClass(err))
		}
		second := e.clk.now()

		var sb strings.Builder
		rows, err := e.pool.Query(ctx, `SELECT event_type, event_id, is_current, alert_level, name, first_seen_at, last_seen_at
			FROM official_hazards ORDER BY event_type, event_id`)
		if err != nil {
			t.Fatalf("%s: reading hazards: %v", mode, err)
		}
		for rows.Next() {
			var (
				typ, level, name string
				id               int64
				current          bool
				firstSeen, last  time.Time
			)
			if err := rows.Scan(&typ, &id, &current, &level, &name, &firstSeen, &last); err != nil {
				t.Fatalf("%s: scanning a hazard: %v", mode, err)
			}
			fmt.Fprintf(&sb, "%s %d %v %s %q %s %s\n", typ, id, current, level, name,
				firstSeen.UTC().Format(time.RFC3339Nano), last.UTC().Format(time.RFC3339Nano))
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("%s: reading hazards: %v", mode, err)
		}
		rows.Close()
		st, err := e.r.Status(ctx, FeedGdacs)
		if err != nil {
			t.Fatalf("%s: Status: %v", mode, err)
		}
		success := "never"
		if st.LastSuccessAt != nil {
			success = st.LastSuccessAt.UTC().Format(time.RFC3339Nano)
		}
		fmt.Fprintf(&sb, "status %s %d %q %d\n", success, st.ItemsSeen, st.LastError, st.ConsecutiveFailures)
		return sb.String(), e, first, second
	}

	// Each env truncates the same database, so the first snapshot is taken in
	// full before the second env is built.
	emptyList, _, _, _ := run("emptyA")
	noContent, e, first, second := run("noContentA")
	if noContent != emptyList {
		t.Errorf("a 204 from A left\n%s\nbut a 200 with an empty list left\n%s", noContent, emptyList)
	}

	if n := e.count(t, `SELECT count(*) FROM official_hazards`); n != 5 {
		t.Errorf("%d rows after the 204, want still 5", n)
	}
	onlyA := e.hazard(t, "TC", 1001338)
	if !onlyA.IsCurrent || !onlyA.LastSeenAt.Equal(first) {
		t.Errorf("TC 1001338 = current %v, last seen %v; want still current and last seen at the first refresh %v",
			onlyA.IsCurrent, onlyA.LastSeenAt, first)
	}
	for _, id := range []struct {
		t  string
		id int64
	}{{"TC", 1001345}, {"EQ", 1574196}, {"EQ", 1574148}, {"EQ", 1573845}} {
		if h := e.hazard(t, id.t, id.id); !h.LastSeenAt.Equal(second) {
			t.Errorf("%s %d last seen %v, want the second refresh %v", id.t, id.id, h.LastSeenAt, second)
		}
	}
}

// TestGdacsKeepByLastSeen pins quick 261127-vlu: GDACS's todate is the date of
// its latest data and never ends a row. A current event stays while a search
// returned it in the last 48 hours; an ended one is listed (never a pin) for 48
// hours from the refresh that saw GDACS end it. Neither keep reads to_date.
func TestGdacsKeepByLastSeen(t *testing.T) {
	e := newGdacsEnv(t)
	ctx := context.Background()
	insert := func(id int64, typ string, current bool, to, lastSeen time.Time) {
		testutil.MustExec(t, e.pool,
			`INSERT INTO official_hazards (event_type, event_id, name, alert_level, latitude, longitude, to_date, is_current, first_seen_at, last_seen_at)
			 VALUES ($1, $2, 'keep case', 'Orange', 20, 78, $3, $4, $5, $5)`, typ, id, to, current, lastSeen)
	}
	insert(1, "FL", true, gdacsNow.Add(-72*time.Hour), gdacsNow)                    // current, todate 3 days ago, seen now
	insert(2, "TC", true, gdacsNow.Add(24*time.Hour), gdacsNow.Add(-49*time.Hour))  // current, todate ahead, seen 49 hours ago
	insert(3, "FL", false, gdacsNow.Add(24*time.Hour), gdacsNow.Add(-2*time.Hour))  // ended 2 hours ago
	insert(4, "FL", false, gdacsNow.Add(24*time.Hour), gdacsNow.Add(-49*time.Hour)) // ended 49 hours ago

	ids := func(rows []sqlcgen.OfficialHazard) string {
		var got []string
		for _, r := range rows {
			got = append(got, r.EventType+":"+strconv.FormatInt(r.EventID, 10))
		}
		return strings.Join(got, ",")
	}
	cur, err := e.q.CurrentOfficialHazards(ctx, gdacsNow.Add(-GdacsEndedKeep))
	if err != nil {
		t.Fatalf("CurrentOfficialHazards: %v", err)
	}
	if got := ids(cur); got != "FL:1" {
		t.Errorf("current hazards = %s, want FL:1 only (the TC was last seen 49 hours ago, the FLs 3 and 4 are ended)", got)
	}
	box, err := e.q.OfficialHazardsInBox(ctx, sqlcgen.OfficialHazardsInBoxParams{
		SeenAfter: gdacsNow.Add(-GdacsEndedKeep), MinLat: 19, MaxLat: 21, MinLon: 77, MaxLon: 79})
	if err != nil {
		t.Fatalf("OfficialHazardsInBox: %v", err)
	}
	if got := ids(box); got != "FL:1,FL:3" {
		t.Errorf("hazards in the box = %s, want FL:1 (current) and FL:3 (ended 2 hours ago)", got)
	}
	for _, r := range box {
		if r.EventID == 3 && r.IsCurrent {
			t.Errorf("FL 3 reads current in the box")
		}
	}
}
