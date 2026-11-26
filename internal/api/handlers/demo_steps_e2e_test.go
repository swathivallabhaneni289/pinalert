// demo_steps_e2e_test.go proves the Demo's step line (quick 261126-x3r, owner
// 2026-11-26: "the demo should guide us on what to do"). The rendering tests
// serve the Demo routes alone and need no database: only the Demo's Nearby page
// draws the line, a Hide steps choice carried on the address hides it only for
// a living visit, and the real Nearby page and the Low data view never draw it.
package handlers_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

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

// demoStepsAttrRe reads the step line's open tag with its progress marks.
var demoStepsAttrRe = regexp.MustCompile(`<div class="demo-steps" id="demo-steps"((?: data-[a-z]+="1")*)( hidden)?>`)

// demoStepsMarks is the data attributes on the page's step line.
func demoStepsMarks(t *testing.T, label, body string) string {
	t.Helper()
	m := demoStepsAttrRe.FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("%s draws no step line", label)
	}
	return strings.TrimSpace(m[1])
}

// TestDemoStepsSurviveResolveAndReturn (quick 261126-x3r review) pins that a
// done step stays done when the practice report leaves the feed: post, Mark
// resolved before the neighbours confirmed it, let them vote, go to My
// activity and back. The feed answer's Demo-Steps header and the Nearby page's
// data attributes both still say posted and confirmed, and a vote adds voted.
// It serves the Demo routes alone, with no database.
func TestDemoStepsSurviveResolveAndReturn(t *testing.T) {
	tmpl, err := handlers.ParsePageTemplate()
	if err != nil {
		t.Fatalf("ParsePageTemplate: %v", err)
	}
	clock := &demoClock{}
	r := chi.NewRouter()
	r.Mount("/demo", handlers.DemoRoutes(handlers.DemoConfig{
		Store:      demo.NewStore(demo.WithStoreClock(clock.Now), demo.WithWorldSetup(demo.SeedSetup)),
		VisitLimit: demoStepsLimits,
		WriteLimit: demoStepsLimits,
		Template:   tmpl,
		Page: handlers.PageConfig{
			FallbackLat: 12.9716, FallbackLon: 77.5946, DefaultRadiusKm: 10, VoteRadiusKm: 1,
			AssetVersion: "test",
		},
	}))
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)

	first := demoStepsPage(t, srv, "/demo")
	visit := demoStepsVisitOf(t, first)
	if got := demoStepsMarks(t, "a new visit", first); got != "" {
		t.Errorf("a new visit marks %q on the step line, want none", got)
	}
	api := srv.URL + "/demo/api/v/" + visit
	send := func(method, path string, body string) (*http.Response, []byte) {
		t.Helper()
		var rd io.Reader
		if body != "" {
			rd = strings.NewReader(body)
		}
		req, err := http.NewRequest(method, api+path, rd)
		if err != nil {
			t.Fatalf("building %s %s: %v", method, path, err)
		}
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := srv.Client().Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		defer resp.Body.Close()
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("reading %s %s: %v", method, path, err)
		}
		return resp, raw
	}
	feed := func() (string, []map[string]any) {
		t.Helper()
		resp, raw := send(http.MethodGet, demoFeedQuery, "")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET Demo feed = %d: %s", resp.StatusCode, raw)
		}
		var whole struct {
			Reports []map[string]any `json:"reports"`
		}
		if err := json.Unmarshal(raw, &whole); err != nil {
			t.Fatalf("decoding the Demo feed: %v", err)
		}
		return resp.Header.Get("Demo-Steps"), whole.Reports
	}
	at := fmt.Sprintf(`{"latitude":%v,"longitude":%v}`, demo.PretendLat, demo.PretendLon)

	if got, _ := feed(); got != "" {
		t.Errorf("a new visit's feed sends Demo-Steps %q, want none", got)
	}

	resp, raw := send(http.MethodPost, "/reports", fmt.Sprintf(
		`{"category":"flood","severity":"low","description":"Water rising near the bridge","latitude":%v,"longitude":%v}`,
		demo.PretendLat, demo.PretendLon))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST practice report = %d: %s", resp.StatusCode, raw)
	}
	var posted struct {
		Report struct {
			ID int64 `json:"id"`
		} `json:"report"`
	}
	if err := json.Unmarshal(raw, &posted); err != nil || posted.Report.ID == 0 {
		t.Fatalf("decoding the practice report %s: %v", raw, err)
	}
	id := posted.Report.ID
	if got, _ := feed(); got != "posted" {
		t.Errorf("after the post the feed sends Demo-Steps %q, want posted", got)
	}

	// Mark resolved before any neighbour voted: the report leaves the list.
	resp, raw = send(http.MethodPost, "/reports/"+strconv.FormatInt(id, 10)+"/resolve", at)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Mark resolved on the practice report = %d: %s", resp.StatusCode, raw)
	}
	steps, items := feed()
	if itemByID(items, id) != nil {
		t.Fatalf("the resolved practice report %d is still in the feed: this test would prove nothing", id)
	}
	if steps != "posted" {
		t.Errorf("after Mark resolved the feed sends Demo-Steps %q, want posted", steps)
	}

	// The neighbours still vote; the list never shows the report again.
	clock.Advance(demo.NeighbourInterval + time.Second)
	clock.Advance(demo.NeighbourInterval)
	steps, items = feed()
	if itemByID(items, id) != nil {
		t.Fatalf("the resolved practice report %d came back to the feed", id)
	}
	if steps != "posted,confirmed" {
		t.Errorf("after the neighbours voted the feed sends Demo-Steps %q, want posted,confirmed", steps)
	}

	// My activity, then back to Nearby, in the same visit.
	demoStepsPage(t, srv, "/demo/activity?v="+url.QueryEscape(visit))
	back := demoStepsPage(t, srv, "/demo?v="+url.QueryEscape(visit))
	if got := demoStepsVisitOf(t, back); got != visit {
		t.Fatalf("back on Nearby the page shows visit %s, want %s", got, visit)
	}
	if got := demoStepsMarks(t, "back on Nearby", back); got != `data-posted="1" data-confirmed="1"` {
		t.Errorf("back on Nearby the step line marks %q, want posted and confirmed", got)
	}

	near := nearSeedReports(items)
	if len(near) == 0 {
		t.Fatal("no seed report within 900 m to confirm")
	}
	if resp, raw := send(http.MethodPost, "/reports/"+strconv.FormatInt(reportIDOf(near[0]), 10)+"/confirm", at); resp.StatusCode != http.StatusOK {
		t.Fatalf("confirm on a near report = %d: %s", resp.StatusCode, raw)
	}
	if got, _ := feed(); got != "posted,confirmed,voted" {
		t.Errorf("after a vote the feed sends Demo-Steps %q, want posted,confirmed,voted", got)
	}
	again := demoStepsPage(t, srv, "/demo?v="+url.QueryEscape(visit))
	if got := demoStepsMarks(t, "after a vote", again); got != `data-posted="1" data-confirmed="1" data-voted="1"` {
		t.Errorf("after a vote the step line marks %q, want all three", got)
	}
}

// TestDemoStepsHeaderOnlyFromTheDemoFeed: the Demo-Steps header is written in
// demo.go alone (demoNearby), never by the shared feed handler, so the real
// GET /api/reports cannot send it.
func TestDemoStepsHeaderOnlyFromTheDemoFeed(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("reading the handlers folder: %v", err)
	}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("reading %s: %v", name, err)
		}
		text := string(raw)
		if name == "demo.go" {
			if n := strings.Count(text, "Header().Set(demoStepsHeaderName"); n != 1 {
				t.Errorf("demo.go sets the Demo-Steps header %d times, want once, in demoNearby", n)
			}
			continue
		}
		if strings.Contains(text, "demoStepsHeaderName") || strings.Contains(text, `"Demo-Steps"`) {
			t.Errorf("%s names the Demo-Steps header; only demoNearby in demo.go sends it", name)
		}
	}
}
