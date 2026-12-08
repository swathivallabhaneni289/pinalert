// demo_tour_e2e_test.go proves the server's half of the Demo's guided tour
// (quick 261209-2jt, 2026-12-09; owner: "maybe we just automate it and just show
// everything around the main important features"): the Watch tour link in the
// strip, where it goes and where the tour script loads, and that the practice
// line the tour types is a line the Demo accepts and the pretend neighbours
// confirm. The tour script itself is checked by web/demo_tour_test.mjs.
package handlers_test

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"pinalert/internal/api"
	"pinalert/internal/api/handlers"
	"pinalert/internal/demo"
	"pinalert/internal/service"
	sqlcgen "pinalert/internal/store/sqlc"
	"pinalert/web"
)

var (
	demoTourTagRe   = regexp.MustCompile(`<a [^>]*demo-strip__tour[^>]*>`)
	demoTourClassRe = regexp.MustCompile(`class="([^"]*)"`)
	demoScriptRe    = regexp.MustCompile(`<script src="/static/js/([a-z0-9-]+\.js)`)
	demoVisitAttrRe = regexp.MustCompile(`data-visit="([^"]+)"`)
)

// TestDemoStripHasWatchTourLink pins the Watch tour link on the page's strip:
// one of two constant addresses by the from query, never a visit, hidden until
// the tour script shows it, and Exit demo unchanged next to it. The tour script
// loads right after demo.js and is the last script of Nearby. Two visits give
// two worlds, so the link starts the tour again in a new one.
func TestDemoStripHasWatchTourLink(t *testing.T) {
	srv := demoPageServer(t, handlers.DemoLimit{})
	for _, tc := range []struct{ query, tour, exit string }{
		{"", "/demo", "/login"},
		{"?from=welcome", "/demo?from=welcome", "/welcome"},
		{"?from=https://evil.example", "/demo", "/login"},
		{"?from=Welcome", "/demo", "/login"},
		{"?from=welcome&from=https://evil.example", "/demo?from=welcome", "/welcome"},
	} {
		resp, body := demoPageGet(t, http.DefaultClient, srv.URL+"/demo"+tc.query)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET /demo%s = %d, want 200", tc.query, resp.StatusCode)
		}
		if got := resp.Header.Values("Set-Cookie"); len(got) != 0 {
			t.Errorf("GET /demo%s set a cookie: %v", tc.query, got)
		}
		tags := demoTourTagRe.FindAllString(body, -1)
		if len(tags) != 1 {
			t.Fatalf("GET /demo%s has %d Watch tour links, want 1", tc.query, len(tags))
		}
		tag := tags[0]
		if m := demoTourClassRe.FindStringSubmatch(tag); m == nil || m[1] != "btn demo-strip__tour" {
			t.Errorf("GET /demo%s Watch tour class = %v, want btn demo-strip__tour", tc.query, m)
		}
		if !regexp.MustCompile(`\shidden[\s>]`).MatchString(tag) {
			t.Errorf("GET /demo%s Watch tour link is not drawn hidden: %s", tc.query, tag)
		}
		if m := demoHrefRe.FindStringSubmatch(tag); m == nil || m[1] != tc.tour {
			t.Errorf("GET /demo%s Watch tour goes to %v, want %q", tc.query, m, tc.tour)
		}
		if strings.Contains(tag, "v=") {
			t.Errorf("GET /demo%s Watch tour link names a visit: %s", tc.query, tag)
		}
		if !strings.Contains(body, ">Watch tour</a>") {
			t.Errorf("GET /demo%s has no Watch tour words", tc.query)
		}
		exit := demoExitRe.FindString(body)
		if m := demoHrefRe.FindStringSubmatch(exit); m == nil || m[1] != tc.exit {
			t.Errorf("GET /demo%s Exit goes to %v, want %q", tc.query, m, tc.exit)
		}
		// Watch tour comes right before Exit demo in the strip.
		if strings.Index(body, "demo-strip__tour") > strings.Index(body, "demo-strip__exit") {
			t.Errorf("GET /demo%s draws Watch tour after Exit demo", tc.query)
		}

		var scripts []string
		for _, m := range demoScriptRe.FindAllStringSubmatch(body, -1) {
			scripts = append(scripts, m[1])
		}
		n := len(scripts)
		if n < 2 || scripts[n-1] != "demo-tour.js" || scripts[n-2] != "demo.js" {
			t.Errorf("GET /demo%s loads %v, want demo-tour.js right after demo.js as the last script", tc.query, scripts)
		}
	}

	_, first := demoPageGet(t, http.DefaultClient, srv.URL+"/demo")
	_, second := demoPageGet(t, http.DefaultClient, srv.URL+"/demo")
	a, b := demoVisitAttrRe.FindStringSubmatch(first), demoVisitAttrRe.FindStringSubmatch(second)
	if a == nil || b == nil || a[1] == b[1] {
		t.Errorf("two GET /demo gave the visits %v and %v, want two different worlds", a, b)
	}
}

// TestDemoTourPracticeLineIsAccepted pins the line the tour types: the script
// holds exactly this text, the Demo API accepts it at the pretend position as a
// flood report, and the pretend neighbours make it Confirmed about 8 seconds
// later (the tour's second step can be satisfied).
func TestDemoTourPracticeLineIsAccepted(t *testing.T) {
	const line = "Water is knee deep on our street."
	raw, err := fs.ReadFile(web.StaticFS, "static/js/demo-tour.js")
	if err != nil {
		t.Fatalf("reading demo-tour.js: %v", err)
	}
	if !strings.Contains(string(raw), "var PRACTICE_LINE = '"+line+"';") {
		t.Fatalf("demo-tour.js does not hold the practice line %q", line)
	}

	d := newDemoE2E(t)
	before := tableCounts(t, d.pool)
	status, answer := d.do(http.MethodPost, "/reports", map[string]any{
		"category":    "flood",
		"severity":    "low",
		"description": line,
		"latitude":    demo.PretendLat,
		"longitude":   demo.PretendLon,
	})
	if status != http.StatusCreated {
		t.Fatalf("POST the tour's practice line = %d, want 201: %s", status, answer)
	}
	id := reportIDOf(mustDecodeAny(t, answer)["report"].(map[string]any))
	items, _ := d.feed()
	mine := itemByID(items, id)
	if mine == nil {
		t.Fatalf("the tour's practice report %d is not in the feed", id)
	}
	if confirmed, _ := mine["confirmed_by_people"].(bool); confirmed {
		t.Fatalf("the practice report reads confirmed before any neighbour voted")
	}
	d.advanceTouching(8*time.Second + time.Second)
	items, _ = d.feed()
	if confirmed, _ := itemByID(items, id)["confirmed_by_people"].(bool); !confirmed {
		t.Fatalf("the practice report does not read confirmed about 8 seconds after the post")
	}
	if got := tableCounts(t, d.pool); len(got) != len(before) {
		t.Fatalf("the table list changed: %v -> %v", before, got)
	}
	for table, n := range before {
		if got := tableCounts(t, d.pool)[table]; got != n {
			t.Errorf("the tour's practice post changed %s from %d to %d rows", table, n, got)
		}
	}
}

// demoTourVoteRadiusKm is the page's vote distance (PageConfig.VoteRadiusKm,
// 1 km), the radius the tour's two choice rules read from the page.
const demoTourVoteRadiusKm = 1.0

// demoTourKm is the great circle distance on the 6371 km sphere the tour's
// script uses (web/static/js/demo-tour.js distanceKm).
func demoTourKm(lat1, lon1, lat2, lon2 float64) float64 {
	rad := func(d float64) float64 { return d * math.Pi / 180 }
	dLat, dLon := rad(lat2-lat1), rad(lon2-lon1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(rad(lat1))*math.Cos(rad(lat2))*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * 6371 * math.Asin(math.Min(1, math.Sqrt(a)))
}

// demoTourPick is the tour's two choice rules written over a feed in Go, with
// the same fields and the same sphere: the near report (not own, no confirm or
// dispute vote of the visitor, active, within the radius; the most comments, ties
// to the nearest) and the far report (not own, active, beyond the radius; the
// nearest). Every feed item stands for a list row. Either is nil when there is
// none.
func demoTourPick(items []map[string]any) (near, far map[string]any) {
	var nearKm, farKm float64
	var nearCount int
	for _, it := range items {
		if own, _ := it["is_own_report"].(bool); own {
			continue
		}
		if view, _ := it["view"].(string); view != "active" {
			continue
		}
		lat, _ := it["latitude"].(float64)
		lon, _ := it["longitude"].(float64)
		km := demoTourKm(demo.PretendLat, demo.PretendLon, lat, lon)
		if km > demoTourVoteRadiusKm {
			if far == nil || km < farKm {
				far, farKm = it, km
			}
			continue
		}
		if vote, _ := it["your_vote"].(string); vote == "confirm" || vote == "dispute" {
			continue
		}
		count, _ := it["comment_count"].(float64)
		if near == nil || int(count) > nearCount || (int(count) == nearCount && km < nearKm) {
			near, nearKm, nearCount = it, km, int(count)
		}
	}
	return near, far
}

// TestDemoTourTargets proves the tour has something to press on a fresh world:
// after the practice report is confirmed, the two choice rules written in Go
// give a near report with comments inside the vote radius and a far report
// beyond it inside the feed radius; the near report takes the visitor's confirm
// and resolve; a vote on the far report is refused with the real too far line
// (this request is the test's own, to prove the line the tour rings is the
// server's rule; the tour never sends it); and the practice report's bell row
// is still there after the resolve, because the tour resolves the near report.
func TestDemoTourTargets(t *testing.T) {
	d := newDemoE2E(t)
	status, answer := d.do(http.MethodPost, "/reports", map[string]any{
		"category": "flood", "severity": "low", "description": "Water is knee deep on our street.",
		"latitude": demo.PretendLat, "longitude": demo.PretendLon,
	})
	if status != http.StatusCreated {
		t.Fatalf("POST the practice line = %d: %s", status, answer)
	}
	practiceID := reportIDOf(mustDecodeAny(t, answer)["report"].(map[string]any))
	d.advanceTouching(9 * time.Second)

	items, _ := d.feed()
	if confirmed, _ := itemByID(items, practiceID)["confirmed_by_people"].(bool); !confirmed {
		t.Fatal("the practice report is not confirmed, so the tour would still be waiting")
	}
	near, far := demoTourPick(items)
	if near == nil || far == nil {
		t.Fatalf("the rules found near=%v far=%v on a fresh world", near != nil, far != nil)
	}
	nearID, farID := reportIDOf(near), reportIDOf(far)
	if nearID == practiceID || farID == practiceID {
		t.Fatalf("a rule picked the visitor's own report %d", practiceID)
	}
	nearKm := demoTourKm(demo.PretendLat, demo.PretendLon, near["latitude"].(float64), near["longitude"].(float64))
	farKm := demoTourKm(demo.PretendLat, demo.PretendLon, far["latitude"].(float64), far["longitude"].(float64))
	if nearKm > demoTourVoteRadiusKm || farKm <= demoTourVoteRadiusKm || farKm > 10 {
		t.Fatalf("distances near %.3f km, far %.3f km: want near within 1 km and far beyond 1 km inside the 10 km feed", nearKm, farKm)
	}
	if count, _ := near["comment_count"].(float64); count < 1 {
		t.Fatalf("the near report has %v comments, want at least 1 so the step has something to show", near["comment_count"])
	}

	// The near report takes the visitor's confirm and then the resolve, in the
	// tour's order.
	if status, raw := d.vote(nearID, "confirm"); status != http.StatusOK {
		t.Fatalf("confirm on the near report = %d, want 200: %s", status, raw)
	}
	items, _ = d.feed()
	if vote, _ := itemByID(items, nearID)["your_vote"].(string); vote != "confirm" {
		t.Fatalf("the feed's your_vote on the near report = %q, want confirm (the tour waits for it)", vote)
	}
	if status, raw := d.vote(nearID, "resolve"); status != http.StatusOK {
		t.Fatalf("resolve on the near report = %d, want 200: %s", status, raw)
	}
	status, raw := d.do(http.MethodGet, demoFeedQuery+"&view=resolved", nil)
	if status != http.StatusOK {
		t.Fatalf("GET the resolved view = %d: %s", status, raw)
	}

	// The far report answers the real too far refusal, which is the line the
	// tour rings.
	status, raw = d.vote(farID, "confirm")
	if status != http.StatusForbidden {
		t.Fatalf("confirm on the far report = %d, want 403: %s", status, raw)
	}
	var e demoErrBody
	if err := json.Unmarshal(raw, &e); err != nil {
		t.Fatalf("decoding %s: %v", raw, err)
	}
	if e.Error.Field != "location" || e.Error.Message != service.TooFarMessage() ||
		!strings.HasPrefix(e.Error.Message, "Too far to vote") {
		t.Fatalf("the far refusal = %+v, want field location and the too far line %q", e.Error, service.TooFarMessage())
	}

	// The bell keeps the practice report's Now confirmed row.
	bell := d.bell()
	found := false
	for _, row := range bell.Updates {
		if row.Kind == string(service.UpdateReachedLive) && row.ReportID != nil && *row.ReportID == practiceID {
			found = true
		}
	}
	if !found {
		t.Fatalf("after the resolve the bell = %+v, want the practice report's reached_live row", bell)
	}
}

var demoTourVisitRe = regexp.MustCompile(`data-visit="([^"]+)"`)

// TestDemoTourTwoRunsStayUnderLimits runs the requests a whole tour causes
// twice from one client address through the real router with the default Demo
// limits: GET /demo (a new world), the feed, the practice post, the neighbours'
// time, the near confirm, the near report's history and comments, the resolve,
// the bell and its read when the list opens. The second run is a new GET /demo,
// as Watch tour makes. No answer is 429, each has the real status, none sets a
// cookie, and no table gains a row.
func TestDemoTourTwoRunsStayUnderLimits(t *testing.T) {
	clock := &demoClock{}
	store := demo.NewStore(demo.WithStoreClock(clock.Now), demo.WithWorldSetup(demo.SeedSetup))
	srv, _, pool := newE2EServerWith(t, func(d *api.Deps, _ *sqlcgen.Queries) { d.Demo = store })
	client := &http.Client{}
	before := tableCounts(t, pool)

	want := func(label string, got, status int) {
		t.Helper()
		if got == http.StatusTooManyRequests {
			t.Fatalf("%s was answered 429: the tour's requests are over a Demo limit", label)
		}
		if got != status {
			t.Fatalf("%s = %d, want %d", label, got, status)
		}
	}
	visits := map[string]bool{}
	for run := 1; run <= 2; run++ {
		resp, body := demoPageGet(t, client, srv.URL+"/demo")
		want(fmt.Sprintf("run %d GET /demo", run), resp.StatusCode, http.StatusOK)
		if got := resp.Header.Values("Set-Cookie"); len(got) != 0 {
			t.Fatalf("run %d GET /demo set a cookie: %v", run, got)
		}
		m := demoTourVisitRe.FindStringSubmatch(body)
		if m == nil || visits[m[1]] {
			t.Fatalf("run %d visit = %v, want a new world each run (seen %v)", run, m, visits)
		}
		visits[m[1]] = true
		d := &demoE2E{t: t, srv: srv, pool: pool, clock: clock, visit: m[1], client: client}

		status, answer := d.do(http.MethodPost, "/reports", map[string]any{
			"category": "flood", "severity": "low", "description": "Water is knee deep on our street.",
			"latitude": demo.PretendLat, "longitude": demo.PretendLon,
		})
		want(fmt.Sprintf("run %d POST the pinned line", run), status, http.StatusCreated)
		practiceID := reportIDOf(mustDecodeAny(t, answer)["report"].(map[string]any))
		d.advanceTouching(9 * time.Second)
		items, _ := d.feed()
		near, far := demoTourPick(items)
		if near == nil || far == nil {
			t.Fatalf("run %d: the rules found near=%v far=%v", run, near != nil, far != nil)
		}
		nearID := reportIDOf(near)
		status, raw := d.vote(nearID, "confirm")
		want(fmt.Sprintf("run %d confirm on the near report", run), status, http.StatusOK)
		status, _ = d.do(http.MethodGet, "/reports/"+strconv.FormatInt(nearID, 10)+"/timeline", nil)
		want(fmt.Sprintf("run %d GET the near report's history", run), status, http.StatusOK)
		status, _ = d.do(http.MethodGet, "/reports/"+strconv.FormatInt(nearID, 10)+"/comments", nil)
		want(fmt.Sprintf("run %d GET the near report's comments", run), status, http.StatusOK)
		status, raw = d.vote(nearID, "resolve")
		want(fmt.Sprintf("run %d resolve on the near report", run), status, http.StatusOK)
		bell := d.bell()
		var upTo int64
		for _, row := range bell.Updates {
			if row.ID > upTo {
				upTo = row.ID
			}
		}
		if upTo == 0 {
			t.Fatalf("run %d: the bell holds no row after the practice report was confirmed: %s", run, raw)
		}
		status, _ = d.do(http.MethodPost, "/updates/read", map[string]any{"up_to": upTo})
		want(fmt.Sprintf("run %d POST updates/read as the list opens", run), status, http.StatusNoContent)
		_ = practiceID
	}

	for table, n := range before {
		if got := tableCounts(t, pool)[table]; got != n {
			t.Errorf("two tour runs changed %s from %d to %d rows", table, n, got)
		}
	}
}
