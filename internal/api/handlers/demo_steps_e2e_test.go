// demo_steps_e2e_test.go proves the Demo's step line (quick 261126-x3r, owner
// 2026-11-26: "the demo should guide us on what to do"). The rendering tests
// serve the Demo routes alone and need no database: only the Demo's Nearby page
// draws the line, a Hide steps choice carried on the address hides it only for
// a living visit, and the real Nearby page and the Low data view never draw it.
package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"pinalert/internal/account"
	"pinalert/internal/api/handlers"
	"pinalert/internal/demo"
)

var (
	demoStepsBoxRe  = regexp.MustCompile(`<div class="demo-steps" id="demo-steps"( hidden)?>`)
	demoStepsVisit  = regexp.MustCompile(`data-visit="([^"]+)"`)
	demoStepsFirst  = "Step 1 of 3: Post a practice report"
	demoStepsLimits = handlers.DemoLimit{Every: time.Millisecond, Burst: 10000}
)

// demoStepsPage fetches one Demo page and requires 200.
func demoStepsPage(t *testing.T, srv *httptest.Server, path string) string {
	t.Helper()
	resp, body := demoPageGet(t, srv.Client(), srv.URL+path)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s = %d, want 200", path, resp.StatusCode)
	}
	return body
}

// demoStepsBox answers whether a page draws the step line once, and hidden.
func demoStepsBox(t *testing.T, label, body string) (hidden bool) {
	t.Helper()
	all := demoStepsBoxRe.FindAllStringSubmatch(body, -1)
	if len(all) != 1 {
		t.Fatalf("%s draws the step line %d times, want 1", label, len(all))
	}
	return all[0][1] != ""
}

// demoStepsVisitOf is the visit a Demo page names.
func demoStepsVisitOf(t *testing.T, body string) string {
	t.Helper()
	m := demoStepsVisit.FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("the Demo page names no data-visit")
	}
	return m[1]
}

// TestDemoStepsRenderedOnlyOnDemoNearby pins where the line is: once on the
// Demo's Nearby page, shown, with Step 1 and the Hide steps X; never on the
// Demo's My activity, the real Nearby page or the Low data view.
func TestDemoStepsRenderedOnlyOnDemoNearby(t *testing.T) {
	srv := demoPageServer(t, demoStepsLimits)

	nearby := demoStepsPage(t, srv, "/demo")
	if demoStepsBox(t, "GET /demo", nearby) {
		t.Errorf("a new visit draws the step line hidden")
	}
	for _, must := range []string{demoStepsFirst, `aria-label="Hide steps"`, `id="demo-steps-text" role="status" aria-live="polite"`} {
		if !strings.Contains(nearby, must) {
			t.Errorf("the Demo's Nearby page lacks %q", must)
		}
	}

	visit := demoStepsVisitOf(t, nearby)
	activity := demoStepsPage(t, srv, "/demo/activity?v="+url.QueryEscape(visit))
	if strings.Contains(activity, "demo-steps") || strings.Contains(activity, demoStepsFirst) {
		t.Errorf("the Demo's My activity draws the step line; it is on Nearby only")
	}

	tmpl, err := handlers.ParsePageTemplate()
	if err != nil {
		t.Fatalf("ParsePageTemplate: %v", err)
	}
	cfg := handlers.PageConfig{FallbackLat: 12.9716, FallbackLon: 77.5946, DefaultRadiusKm: 10, VoteRadiusKm: 1, AssetVersion: "test"}
	signedIn := func(path string) *http.Request {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		return req.WithContext(account.WithAccount(req.Context(), account.Account{ID: 1, Email: "steps@example.com"}))
	}
	rec := httptest.NewRecorder()
	handlers.Page(tmpl, cfg)(rec, signedIn("/"))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	rec2 := httptest.NewRecorder()
	handlers.LowPage(tmpl, cfg)(rec2, signedIn(handlers.LowDataPath))
	if rec2.Code != http.StatusOK {
		t.Fatalf("GET %s = %d, want 200", handlers.LowDataPath, rec2.Code)
	}
	for label, page := range map[string]string{"the real Nearby page": rec.Body.String(), "the Low data view": rec2.Body.String()} {
		if strings.Contains(page, "demo-steps") || strings.Contains(page, "Step 1 of 3") {
			t.Errorf("%s draws the Demo's step line", label)
		}
	}
}

// TestDemoStepsHiddenOnlyForALivingVisit pins the Hide steps hand over: the
// line is drawn hidden only for exactly steps=off on the same, living visit. A
// new world, from a missing or unknown visit, always shows it again, and no
// other value hides it. Nothing from the address is written into the page.
func TestDemoStepsHiddenOnlyForALivingVisit(t *testing.T) {
	srv := demoPageServer(t, demoStepsLimits)
	visit := demoStepsVisitOf(t, demoStepsPage(t, srv, "/demo"))

	hiddenPage := demoStepsPage(t, srv, "/demo?v="+url.QueryEscape(visit)+"&steps=off")
	if !demoStepsBox(t, "steps=off on the living visit", hiddenPage) {
		t.Errorf("steps=off on the living visit draws the step line shown, want hidden")
	}
	if got := demoStepsVisitOf(t, hiddenPage); got != visit {
		t.Fatalf("the page with v=%s shows visit %s: the visit was not reused", visit, got)
	}

	for _, value := range []string{"on", "OFF", "off2", ""} {
		page := demoStepsPage(t, srv, "/demo?v="+url.QueryEscape(visit)+"&steps="+url.QueryEscape(value))
		if demoStepsBox(t, "steps="+value, page) {
			t.Errorf("steps=%q hides the step line; only exactly off does", value)
		}
		if strings.Contains(page, "steps="+value+`"`) && value != "" {
			t.Errorf("steps=%q reached the page", value)
		}
	}

	for _, path := range []string{"/demo?steps=off", "/demo?v=AAAAAAAAAAAAAAAAAAAAAA&steps=off"} {
		page := demoStepsPage(t, srv, path)
		if demoStepsBox(t, path, page) {
			t.Errorf("%s starts a new world with the step line hidden; a new visit always shows it", path)
		}
		if got := demoStepsVisitOf(t, page); got == visit {
			t.Errorf("%s reused the visit %s, want a new world", path, visit)
		}
	}
}

// TestDemoStepsSignalsOverHTTP pins the three feed fields the step line reads,
// over the real router on a real database: a fresh visit has no report of the
// visitor's own and no vote; a practice post is the visitor's own and climbs to
// confirmed_by_people as the pretend neighbours vote; a confirm and a dispute on
// near reports come back as your_vote; and a vote from too far is refused and
// saves nothing, so it never moves the line.
func TestDemoStepsSignalsOverHTTP(t *testing.T) {
	d := newDemoE2E(t)

	items, _ := d.feed()
	if len(items) == 0 {
		t.Fatal("the Demo feed is empty: the checks below would prove nothing")
	}
	for _, it := range items {
		if own, _ := it["is_own_report"].(bool); own {
			t.Fatalf("a fresh visit has a report of its own: %v", it["id"])
		}
		if it["your_vote"] != nil {
			t.Fatalf("a fresh visit has a vote on report %v: %v", it["id"], it["your_vote"])
		}
	}

	// The far report is chosen as TestDemoRulesAreReal chooses it.
	var far map[string]any
	for _, it := range items {
		dist, ok := it["distance_km"].(float64)
		if ok && dist > 1.1 && dist < 4 {
			far = it
			break
		}
	}
	if far == nil {
		t.Fatal("no seed report 1.1 to 4 km from the pretend position")
	}
	near := nearSeedReports(items)
	if len(near) < 2 {
		t.Fatalf("%d seed reports within 900 m, want 2 to confirm one and dispute another", len(near))
	}

	id, _ := d.postPractice()
	items, _ = d.feed()
	mine := itemByID(items, id)
	if mine == nil {
		t.Fatalf("the practice report %d is not in the Demo feed", id)
	}
	if own, _ := mine["is_own_report"].(bool); !own {
		t.Fatalf("the practice report reads is_own_report %v, want true", mine["is_own_report"])
	}
	if confirmed, _ := mine["confirmed_by_people"].(bool); confirmed {
		t.Fatalf("the practice report reads confirmed before any neighbour voted")
	}
	d.clock.Advance(demo.NeighbourInterval + time.Second)
	d.clock.Advance(demo.NeighbourInterval)
	items, _ = d.feed()
	mine = itemByID(items, id)
	if confirmed, _ := mine["confirmed_by_people"].(bool); !confirmed {
		t.Fatalf("the practice report does not read confirmed_by_people after the neighbours voted")
	}

	confirmID, disputeID := reportIDOf(near[0]), reportIDOf(near[1])
	if status, raw := d.vote(confirmID, "confirm"); status != http.StatusOK {
		t.Fatalf("confirm on a near report = %d, want 200: %s", status, raw)
	}
	if status, raw := d.vote(disputeID, "dispute"); status != http.StatusOK {
		t.Fatalf("dispute on a near report = %d, want 200: %s", status, raw)
	}
	if status, raw := d.vote(reportIDOf(far), "confirm"); status != http.StatusForbidden {
		t.Fatalf("confirm from beyond 1 km = %d, want 403: %s", status, raw)
	}

	items, _ = d.feed()
	for _, c := range []struct {
		id   int64
		want any
	}{{confirmID, "confirm"}, {disputeID, "dispute"}, {reportIDOf(far), nil}} {
		it := itemByID(items, c.id)
		if it == nil {
			t.Fatalf("report %d left the Demo feed", c.id)
		}
		if it["your_vote"] != c.want {
			t.Errorf("report %d reads your_vote %v, want %v", c.id, it["your_vote"], c.want)
		}
	}
}
