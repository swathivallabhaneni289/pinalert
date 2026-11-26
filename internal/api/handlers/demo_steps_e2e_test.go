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
