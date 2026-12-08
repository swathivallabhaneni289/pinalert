package handlers

import (
	"bytes"
	"context"
	"errors"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"pinalert/internal/account"
	"pinalert/internal/service"
)

// pageTestAccount is the verified account seeded into every page_test.go
// request's context below. Page is only ever reached through
// internal/api's gated r.Group (requireVerifiedAccount), so a bare
// httptest request has no gate in front of it to populate this itself
// (DEC-P) — these tests do so directly via account.WithAccount, the same
// exported constructor internal/api's gate.go calls in production.
var pageTestAccount = account.Account{ID: 1, Email: "verified@example.com"}

// newPageTestRequest builds a GET / request carrying pageTestAccount in
// its context, so Page's account.FromContext lookup succeeds exactly as it
// would behind the real gate.
func newPageTestRequest() *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	ctx := account.WithAccount(req.Context(), pageTestAccount)
	return req.WithContext(ctx)
}

// TestPageShellServesDOMContract renders the app shell through httptest and
// asserts every DOM hook the remaining frontend plans (01-05, 01-06) depend
// on is present, plus the stylesheet/script contract's presence and order.
// This test is what stops a later plan from quietly removing a hook its
// sibling depends on.
func TestPageShellServesDOMContract(t *testing.T) {
	tmpl, err := ParsePageTemplate()
	if err != nil {
		t.Fatalf("ParsePageTemplate: %v", err)
	}

	handler := Page(tmpl, PageConfig{
		FallbackLat:     12.9716,
		FallbackLon:     77.5946,
		DefaultRadiusKm: 10,
	})

	req := newPageTestRequest()
	rec := httptest.NewRecorder()
	handler(rec, req)

	res := rec.Result()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusOK)
	}
	if ct := res.Header.Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Fatalf("Content-Type = %q, want it to contain %q", ct, "text/html")
	}

	body := rec.Body.String()

	wantIDs := []string{
		// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-10):
		// id fab-report left the list with the floating report button.
		//
		// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-16,
		// D-17): id view-toggle left the list with the List and Map switch; the
		// list pane is the phone list sheet (report-sheet) with its handle
		// button (sheet-handle). The Phase 3.1 and Phase 4 hands-on tests are
		// walked on this layout after Phase 3.4 is built.
		`id="app-shell"`, `id="map"`, `id="report-sheet"`, `id="sheet-handle"`,
		`id="report-list"`, `id="feed-skeleton"`, `id="feed-empty"`, `id="feed-error"`,
		`id="feed-retry"`, `id="report-modal"`, `id="modal-map"`, `id="coord-readout"`,
		`id="location-notice"`, `id="location-search"`, `id="location-search-results"`,
		// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-23, D-24,
		// D-24a): the window has three severity boxes in #severity-group, not the
		// range slider (severity, severity-readout), which stays in the Low data
		// view. The Phase 3.1 and Phase 4 hands-on tests are walked on this
		// layout after Phase 3.4 is built.
		`id="location-search-status"`, `id="category-grid"`, `id="severity-group"`,
		`id="near-place"`, `id="description"`, `id="shelter-fields"`,
		`id="shelter-capacity-status"`, `id="shelter-headcount"`, `id="form-error"`,
		// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-23, D-24,
		// D-24a): the Post a report window closes with the X (close-report), not
		// the Cancel report button, so cancel-report left the list. The Phase 3.1
		// and Phase 4 hands-on tests are walked on this layout after Phase 3.4 is
		// built.
		`id="submit-report"`, `id="close-report"`, `id="discard-confirm"`, `id="toast"`,
		// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-10):
		// the two app bars are part of the page contract (the top bar with the
		// Post a report link, the phone bottom bar with the Report link). The
		// Phase 3.1 and Phase 4 hands-on tests are walked on this layout after
		// Phase 3.4 is built.
		`class="app-topbar"`, `class="app-bar"`, `class="app-topbar__post" href="/?post=1" data-open-report`,
	}
	for _, want := range wantIDs {
		if !strings.Contains(body, want) {
			t.Errorf("body missing contract id: %s", want)
		}
	}

	wantStylesheets := []string{
		`/static/css/main.css`, `/static/css/modal.css`, `/static/css/feed.css`,
	}
	for _, want := range wantStylesheets {
		if !strings.Contains(body, want) {
			t.Errorf("body missing stylesheet link: %s", want)
		}
	}

	if !strings.Contains(body, "leaflet@1.9.4") {
		t.Errorf("body missing pinned Leaflet 1.9.4 reference")
	}
	if !strings.Contains(body, "integrity=") {
		t.Errorf("body missing Leaflet integrity hash")
	}

	appIdx := strings.Index(body, "/static/js/app.js")
	mapIdx := strings.Index(body, "/static/js/map.js")
	modalIdx := strings.Index(body, "/static/js/modal.js")
	feedIdx := strings.Index(body, "/static/js/feed.js")
	if appIdx == -1 || mapIdx == -1 || modalIdx == -1 || feedIdx == -1 {
		t.Fatalf("missing one or more script tags: app=%d map=%d modal=%d feed=%d", appIdx, mapIdx, modalIdx, feedIdx)
	}
	if !(appIdx < mapIdx && mapIdx < modalIdx && modalIdx < feedIdx) {
		t.Errorf("script tags out of order: app=%d map=%d modal=%d feed=%d (app.js must load first)", appIdx, mapIdx, modalIdx, feedIdx)
	}
}

// TestPageShellAppliesAssetVersionToLocalStaticAssets is 01-15's regression
// guard for the caching bug that let a human tester keep seeing pre-fix CSS
// for most of a live UAT session: PageConfig.AssetVersion must actually
// reach every local static asset URL as a "?v=" query string (see
// PageConfig's doc comment for why), and must NOT be applied to the
// third-party CDN tags, which are already pinned/SRI-hashed and would only
// gain a meaningless, cache-defeating query string from this mechanism.
func TestPageShellAppliesAssetVersionToLocalStaticAssets(t *testing.T) {
	tmpl, err := ParsePageTemplate()
	if err != nil {
		t.Fatalf("ParsePageTemplate: %v", err)
	}

	const version = "test-version-12345"
	handler := Page(tmpl, PageConfig{
		FallbackLat:     12.9716,
		FallbackLon:     77.5946,
		DefaultRadiusKm: 10,
		AssetVersion:    version,
	})

	req := newPageTestRequest()
	rec := httptest.NewRecorder()
	handler(rec, req)
	body := rec.Body.String()

	localAssets := []string{
		"/static/css/main.css", "/static/css/modal.css", "/static/css/feed.css",
		"/static/css/auth.css",
		"/static/js/app.js", "/static/js/map.js", "/static/js/modal.js", "/static/js/feed.js",
		"/static/js/account-menu.js",
	}
	for _, asset := range localAssets {
		want := asset + "?v=" + version
		if !strings.Contains(body, want) {
			t.Errorf("body missing versioned local asset URL %q — AssetVersion did not reach the template for this tag", want)
		}
	}

	if strings.Contains(body, "unpkg.com") && strings.Contains(body, "unpkg.com/leaflet@1.9.4/dist/leaflet.js?v=") {
		t.Errorf("third-party CDN script tag was versioned — only local static assets should carry ?v=")
	}
}

// TestPageShellRendersAccountMenu is plan 01.1-06's core claim (D-12): the
// app shell includes the shared account header partial, its trigger
// carries the accessible-name/state contract UI-SPEC item 14 requires, its
// panel is a real role="menu" that ships hidden, the verified caller's
// email actually reaches the panel, both menu items are present, and the
// response is no longer cacheable (DEC-Q).
func TestPageShellRendersAccountMenu(t *testing.T) {
	tmpl, err := ParsePageTemplate()
	if err != nil {
		t.Fatalf("ParsePageTemplate: %v", err)
	}

	handler := Page(tmpl, PageConfig{
		FallbackLat:     12.9716,
		FallbackLon:     77.5946,
		DefaultRadiusKm: 10,
	})

	req := newPageTestRequest()
	rec := httptest.NewRecorder()
	handler(rec, req)

	res := rec.Result()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusOK)
	}
	if cc := res.Header.Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q, want %q (DEC-Q — the shell now renders a personal email address)", cc, "no-store")
	}

	body := rec.Body.String()

	wantSubstrings := []string{
		`id="account-menu-trigger"`,
		`aria-label="Account menu"`,
		`aria-haspopup="menu"`,
		`aria-expanded="false"`,
		`aria-controls="account-menu"`,
		`id="account-menu"`,
		`role="menu"`,
		`hidden`,
		`role="menuitem"`,
		`href="/settings"`,
		`method="post"`,
		`action="/auth/logout"`,
	}
	for _, want := range wantSubstrings {
		if !strings.Contains(body, want) {
			t.Errorf("body missing account menu contract substring: %s", want)
		}
	}
	// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-11 and
	// D-26): the person menu holds Settings and Log out only, so the signed in
	// email is no longer on the page (UI-SPEC 1c). The Phase 3.1 and Phase 4
	// hands-on tests are walked on this layout after Phase 3.4 is built.
	if strings.Contains(body, pageTestAccount.Email) {
		t.Errorf("the page still renders the signed in email %q", pageTestAccount.Email)
	}
}

// TestPageShellEscapesAccountEmail is threat T-01-88's regression guard:
// the verified email is attacker-chosen text that has never before reached
// the DOM anywhere in this app, and it must survive html/template's
// contextual auto-escaping rather than being interpolated as raw markup.
func TestPageShellEscapesAccountEmail(t *testing.T) {
	tmpl, err := ParsePageTemplate()
	if err != nil {
		t.Fatalf("ParsePageTemplate: %v", err)
	}

	handler := Page(tmpl, PageConfig{
		FallbackLat:     12.9716,
		FallbackLon:     77.5946,
		DefaultRadiusKm: 10,
	})

	const maliciousEmail = `"><script>alert(1)</script>@example.com`
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	ctx := account.WithAccount(req.Context(), account.Account{ID: 2, Email: maliciousEmail})
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()
	handler(rec, req)

	body := rec.Body.String()
	if strings.Contains(body, "<script>alert(1)</script>") {
		t.Fatalf("account email rendered unescaped into the response body — stored XSS (T-01-88): %s", body)
	}
}

// p18AppShellTag returns the opening tag of the #app-shell element, from the
// last "<" before id="app-shell" to the next ">". It fails the test when the
// shell is missing from the body.
func p18AppShellTag(t *testing.T, body string) string {
	t.Helper()
	at := strings.Index(body, `id="app-shell"`)
	if at == -1 {
		t.Fatalf(`body has no id="app-shell"`)
	}
	start := strings.LastIndex(body[:at], "<")
	end := strings.Index(body[at:], ">")
	if start == -1 || end == -1 {
		t.Fatalf("could not bound the app-shell opening tag")
	}
	return body[start : at+end+1]
}

// TestPageShellCarriesVoteRadius is V-34, server half (D-22): the shell tells
// the browser the server's vote radius, taken from the one constant CastVote
// enforces, never from a number typed into the template or the wiring.
func TestPageShellCarriesVoteRadius(t *testing.T) {
	tmpl, err := ParsePageTemplate()
	if err != nil {
		t.Fatalf("ParsePageTemplate: %v", err)
	}

	render := func(radius float64) string {
		handler := Page(tmpl, PageConfig{
			FallbackLat:     12.9716,
			FallbackLon:     77.5946,
			DefaultRadiusKm: 10,
			VoteRadiusKm:    radius,
		})
		rec := httptest.NewRecorder()
		handler(rec, newPageTestRequest())
		if rec.Result().StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusOK)
		}
		return p18AppShellTag(t, rec.Body.String())
	}

	// (a) the constant reaches the shell.
	want := `data-vote-radius-km="` + strconv.FormatFloat(service.MaxVoteDistanceKm, 'f', -1, 64) + `"`
	if tag := render(service.MaxVoteDistanceKm); !strings.Contains(tag, want) {
		t.Errorf("app-shell tag %q does not contain %q", tag, want)
	}

	// (b) the attribute follows the config, so it is not a literal in the template.
	if tag := render(2.5); !strings.Contains(tag, `data-vote-radius-km="2.5"`) {
		t.Errorf("app-shell tag %q does not follow the configured radius 2.5", tag)
	}

	// (c) cmd/server/main.go wires the service constant and types no number.
	src, err := os.ReadFile(filepath.Join("..", "..", "..", "cmd", "server", "main.go"))
	if err != nil {
		t.Fatalf("read cmd/server/main.go: %v", err)
	}
	wired := regexp.MustCompile(`(?m)^\s*VoteRadiusKm:\s+service\.MaxVoteDistanceKm,\s*$`)
	if n := len(wired.FindAll(src, -1)); n != 1 {
		t.Errorf("cmd/server/main.go has %d lines wiring VoteRadiusKm to service.MaxVoteDistanceKm, want exactly 1", n)
	}
	typed := regexp.MustCompile(`VoteRadiusKm:\s*[0-9]`)
	if n := len(typed.FindAll(src, -1)); n != 0 {
		t.Errorf("cmd/server/main.go types a number into VoteRadiusKm %d times, want 0", n)
	}
}

// TestNavForMarksOnlyTheCurrentPlace pins the one list of main places (Phase
// 3.4, D-10 and D-12): navFor copies mainNavItems, so a call never changes the
// list a later call reads, marks the matching place current and nothing else,
// and Settings (which is not a main place) marks none and hides the gear.
//
// Amended 2026-11-17 (quick 261117-lq0, owner on the 7.1 UAT: "yes build it"):
// the places are Nearby, Official alerts and Profile (href /me, icon user). My
// activity is not a main place any more, so navFor(NavActivity) marks none and
// has no title of its own; the Demo keeps My activity in its own list.
func TestNavForMarksOnlyTheCurrentPlace(t *testing.T) {
	before := make([]NavItem, len(mainNavItems))
	copy(before, mainNavItems)

	want := []NavItem{
		{Key: NavNearby, Label: "Nearby", Href: "/", Icon: "map-pin"},
		{Key: NavAlerts, Label: "Official alerts", Href: "/alerts", Icon: "megaphone"},
		{Key: NavProfile, Label: "Profile", Href: "/me", Icon: "user"},
	}
	if len(mainNavItems) != len(want) {
		t.Fatalf("mainNavItems has %d places, want %d", len(mainNavItems), len(want))
	}
	for i := range want {
		if mainNavItems[i] != want[i] {
			t.Errorf("mainNavItems[%d] = %+v, want %+v", i, mainNavItems[i], want[i])
		}
	}

	activity := navFor(NavActivity)
	for _, item := range activity.Items {
		if item.Current {
			t.Errorf("navFor(NavActivity) marks %q current; My activity is not a main place", item.Label)
		}
	}
	if activity.Title != "" {
		t.Errorf("navFor(NavActivity) title = %q, want none (the page passes its own)", activity.Title)
	}

	// The Demo's list is its own: Nearby, Official alerts and Profile at the
	// Demo's own pages. Amended 2026-12-09 (quick 261208-wsz, owner: "yes build
	// both"): the third place was My activity at /demo/activity (quick
	// 261117-lq0); the Demo has a Profile now, so it is the real list's third
	// place at /demo/profile. My activity stays a Demo page, with no place of
	// its own in the bars, as on the real bar.
	demoV := demoNavFor(NavProfile, "", "")
	gotDemo := make([]string, 0, len(demoV.Items))
	for _, item := range demoV.Items {
		gotDemo = append(gotDemo, item.Label+" "+item.Href+" "+item.Icon)
		if item.Current != (item.Key == NavProfile) {
			t.Errorf("demoNavFor(NavProfile) item %q current = %v", item.Label, item.Current)
		}
	}
	if strings.Join(gotDemo, ", ") != "Nearby /demo map-pin, Official alerts /demo/alerts megaphone, Profile /demo/profile user" {
		t.Errorf("the Demo bar is %v, want Nearby, Official alerts, Profile at the Demo's own pages", gotDemo)
	}
	if demoV.Title != "Profile" {
		t.Errorf("demoNavFor(NavProfile) title = %q, want Profile", demoV.Title)
	}
	demoActivityV := demoNavFor(NavActivity, "", "")
	for _, item := range demoActivityV.Items {
		if item.Current {
			t.Errorf("demoNavFor(NavActivity) marks %q current; My activity is not a main place", item.Label)
		}
	}
	if demoActivityV.Title != "" {
		t.Errorf("demoNavFor(NavActivity) title = %q, want none (the page passes its own)", demoActivityV.Title)
	}

	for _, tc := range []struct {
		current, title string
		wantCurrent    int
	}{
		{NavNearby, "Nearby", 0},
		{NavAlerts, "Official alerts", 1},
		{NavProfile, "Profile", 2},
	} {
		v := navFor(tc.current)
		if len(v.Items) != 3 {
			t.Fatalf("navFor(%q) has %d items, want 3", tc.current, len(v.Items))
		}
		for i, item := range v.Items {
			if item.Current != (i == tc.wantCurrent) {
				t.Errorf("navFor(%q) item %q current = %v", tc.current, item.Label, item.Current)
			}
		}
		if v.Title != tc.title {
			t.Errorf("navFor(%q) title = %q, want %q", tc.current, v.Title, tc.title)
		}
		if !v.ShowGear() {
			t.Errorf("navFor(%q) hides the gear", tc.current)
		}
	}

	settings := navFor(NavSettings, navTitle("Settings"), navBack("/"))
	for _, item := range settings.Items {
		if item.Current {
			t.Errorf("Settings marks %q current; it is not a main place", item.Label)
		}
	}
	if settings.Title != "Settings" || settings.BackHref != "/" || settings.ShowGear() {
		t.Errorf("Settings view = %+v, want title Settings, back to /, no gear", settings)
	}

	for i := range mainNavItems {
		if mainNavItems[i] != before[i] {
			t.Errorf("navFor changed mainNavItems[%d] to %+v", i, mainNavItems[i])
		}
	}
}

// TestNavViewSplitsAroundReport pins the phone bottom bar order (quick
// 261202-bor, owner 2026-12-02: "move the report to where profile is and keep
// profile to the corner"): with three or more places the last one goes after
// Report and the rest before it; with fewer, every place goes before Report,
// which is then last. Both halves are the view's own places, so Current and the
// Demo addresses carry through.
func TestNavViewSplitsAroundReport(t *testing.T) {
	describe := func(items []NavItem) string {
		parts := make([]string, 0, len(items))
		for _, item := range items {
			part := item.Label + " " + item.Href
			if item.Current {
				part += " current"
			}
			parts = append(parts, part)
		}
		return strings.Join(parts, ", ")
	}
	nearby := mainNavItems[0]
	alerts := mainNavItems[1]
	for _, tc := range []struct {
		name          string
		view          NavView
		before, after string
	}{
		{"the real bar on Profile", navFor(NavProfile),
			"Nearby /, Official alerts /alerts", "Profile /me current"},
		{"the real bar on Nearby", navFor(NavNearby),
			"Nearby / current, Official alerts /alerts", "Profile /me"},
		// Amended 2026-12-09 (quick 261208-wsz): the Demo's corner place is Profile.
		{"the Demo bar on Profile", demoNavFor(NavProfile, "", ""),
			"Nearby /demo, Official alerts /demo/alerts", "Profile /demo/profile current"},
		{"the Demo bar on My activity", demoNavFor(NavActivity, "", ""),
			"Nearby /demo, Official alerts /demo/alerts", "Profile /demo/profile"},
		{"two places", NavView{Items: []NavItem{nearby, alerts}},
			"Nearby /, Official alerts /alerts", ""},
		{"no places", NavView{}, "", ""},
	} {
		if got := describe(tc.view.PlacesBeforeReport()); got != tc.before {
			t.Errorf("%s: places before Report = %q, want %q", tc.name, got, tc.before)
		}
		if got := describe(tc.view.PlacesAfterReport()); got != tc.after {
			t.Errorf("%s: places after Report = %q, want %q", tc.name, got, tc.after)
		}
		if n := len(tc.view.PlacesBeforeReport()) + len(tc.view.PlacesAfterReport()); n != len(tc.view.Items) {
			t.Errorf("%s: the halves hold %d places, want all %d", tc.name, n, len(tc.view.Items))
		}
	}

	// A fourth place would go before Report too; only the last is in the corner.
	four := NavView{Items: []NavItem{nearby, alerts, nearby, mainNavItems[2]}}
	if got := len(four.PlacesBeforeReport()); got != 3 {
		t.Errorf("four places: %d before Report, want 3", got)
	}
	if got := describe(four.PlacesAfterReport()); got != "Profile /me" {
		t.Errorf("four places: after Report = %q, want Profile /me", got)
	}
}

// TestPageRedirectsPastViewToEndedNearby pins the retirement of the Past tab
// (Phase 3.4, D-18, orchestrator decision 6): an address that asks for view
// past or view resolved is answered with a redirect to the constant
// /profile?part=ended, with the report id appended only when it is plain
// digits that parse to a positive number, and re-written from the parsed
// integer. view=disputed is left for the page (Show Disputed), and the answer
// is never cacheable.
func TestPageRedirectsPastViewToEndedNearby(t *testing.T) {
	tmpl, err := ParsePageTemplate()
	if err != nil {
		t.Fatalf("ParsePageTemplate: %v", err)
	}
	handler := Page(tmpl, PageConfig{FallbackLat: 12.9716, FallbackLon: 77.5946, DefaultRadiusKm: 10})

	cases := []struct {
		name  string
		query string
		want  string
	}{
		{"past", "view=past", "/profile?part=ended"},
		{"resolved", "view=resolved", "/profile?part=ended"},
		{"past with a report", "view=past&report=42", "/profile?part=ended&report=42"},
		{"resolved with a report", "view=resolved&report=7", "/profile?part=ended&report=7"},
		{"leading zeros are re-written", "view=past&report=0042", "/profile?part=ended&report=42"},
		{"zero is dropped", "view=past&report=0", "/profile?part=ended"},
		{"a plus sign is dropped", "view=past&report=%2B5", "/profile?part=ended"},
		{"a negative number is dropped", "view=past&report=-5", "/profile?part=ended"},
		{"a crafted value is dropped", "view=past&report=1%26next%3Dhttps%3A%2F%2Fevil.example", "/profile?part=ended"},
		{"a scheme is dropped", "view=resolved&report=https://evil.example", "/profile?part=ended"},
		{"a number past int64 is dropped", "view=past&report=99999999999999999999", "/profile?part=ended"},
		{"it comes before the full=1 handling", "view=past&full=1", "/profile?part=ended"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := newPageTestRequest()
			req.URL.RawQuery = tc.query
			rec := httptest.NewRecorder()
			handler(rec, req)
			res := rec.Result()
			if res.StatusCode != http.StatusFound {
				t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusFound)
			}
			if got := res.Header.Get("Location"); got != tc.want {
				t.Fatalf("Location = %q, want %q", got, tc.want)
			}
			if got := res.Header.Get("Cache-Control"); got != "no-store" {
				t.Fatalf("Cache-Control = %q, want no-store", got)
			}
		})
	}

	// Addresses that are not the retired Past words are never redirected here.
	for _, query := range []string{"view=disputed", "view=active", "view=all", "view=Past", "view=past%20", "report=5", ""} {
		req := newPageTestRequest()
		req.URL.RawQuery = query
		rec := httptest.NewRecorder()
		handler(rec, req)
		if loc := rec.Result().Header.Get("Location"); strings.Contains(loc, "part=ended") {
			t.Errorf("query %q was redirected to %q", query, loc)
		}
	}
}

// TestPagesCarryPushKey pins 03.3-UAT test 7 (plan 03.3-17, 2026-10-28): Nearby
// and the Low data view carry the VAPID public key as data-push-key on the app
// shell, next to data-account-id, so notify.js can register this device again
// after a sign in to the same account. The key is public by design; it is drawn
// once per page, in that one attribute, and an empty key draws an empty one.
func TestPagesCarryPushKey(t *testing.T) {
	tmpl, err := ParsePageTemplate()
	if err != nil {
		t.Fatalf("ParsePageTemplate: %v", err)
	}
	pages := []struct {
		name   string
		render func(cfg PageConfig) string
	}{
		{"Nearby", func(cfg PageConfig) string {
			rec := httptest.NewRecorder()
			Page(tmpl, cfg)(rec, newPageTestRequest())
			if rec.Code != http.StatusOK {
				t.Fatalf("Nearby status = %d, want 200", rec.Code)
			}
			return rec.Body.String()
		}},
		{"Low data", func(cfg PageConfig) string {
			req := httptest.NewRequest(http.MethodGet, LowDataPath, nil)
			req = req.WithContext(account.WithAccount(req.Context(), pageTestAccount))
			rec := httptest.NewRecorder()
			LowPage(tmpl, cfg)(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("Low data status = %d, want 200", rec.Code)
			}
			return rec.Body.String()
		}},
	}
	const key = "BPk1-test_key"
	for _, page := range pages {
		cfg := PageConfig{FallbackLat: 12.9716, FallbackLon: 77.5946, DefaultRadiusKm: 10, PushPublicKey: key}
		body := page.render(cfg)
		tag := p18AppShellTag(t, body)
		if !strings.Contains(tag, `data-push-key="`+key+`"`) {
			t.Errorf("%s: app-shell tag %q does not carry data-push-key=%q", page.name, tag, key)
		}
		if !strings.Contains(tag, "data-account-id=") {
			t.Errorf("%s: the key must ride on the element that carries data-account-id: %q", page.name, tag)
		}
		if n := strings.Count(body, key); n != 1 {
			t.Errorf("%s: the key appears %d times in the page, want exactly 1 (the attribute)", page.name, n)
		}
		if n := strings.Count(body, "data-push-key"); n != 1 {
			t.Errorf("%s: data-push-key appears %d times, want exactly 1", page.name, n)
		}

		empty := page.render(PageConfig{FallbackLat: 12.9716, FallbackLon: 77.5946, DefaultRadiusKm: 10})
		if tag := p18AppShellTag(t, empty); !strings.Contains(tag, `data-push-key=""`) {
			t.Errorf("%s: with push off the shell should carry data-push-key=\"\", got %q", page.name, tag)
		}
	}
}

// TestPagesDrawNoFirstPostPopUp pins quick 261103-jal (owner decision 2026-11-03,
// D6): Nearby and the Low data view draw no first post or vote pop-up and link
// no script for it, for any account, with a push key or without one. The old
// pop-up's id and script name are written in two pieces so no source file keeps
// the whole name.
//
// Amended 2026-11-03 by quick 261103-jal: this replaces the two old per page tests
// of the first post pop-up, whose cases were all about when the pop-up was
// drawn.
func TestPagesDrawNoFirstPostPopUp(t *testing.T) {
	tmpl, err := ParsePageTemplate()
	if err != nil {
		t.Fatalf("ParsePageTemplate: %v", err)
	}
	acc := account.Account{ID: 4242, Email: "no-first-post-popup@example.com"}
	oldID := "changes" + "-" + "ask"
	for _, key := range []string{"", "BPk1-test_key"} {
		cfg := PageConfig{FallbackLat: 12.9716, FallbackLon: 77.5946, DefaultRadiusKm: 10, PushPublicKey: key, AssetVersion: "v21test"}
		for _, page := range []struct {
			name   string
			path   string
			render func(rec *httptest.ResponseRecorder, req *http.Request)
		}{
			{"Nearby", "/", func(rec *httptest.ResponseRecorder, req *http.Request) { Page(tmpl, cfg)(rec, req) }},
			{"Low data", LowDataPath, func(rec *httptest.ResponseRecorder, req *http.Request) { LowPage(tmpl, cfg)(rec, req) }},
		} {
			req := httptest.NewRequest(http.MethodGet, page.path, nil)
			req = req.WithContext(account.WithAccount(req.Context(), acc))
			rec := httptest.NewRecorder()
			page.render(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("%s (key %q): status = %d, want 200", page.name, key, rec.Code)
			}
			if strings.Contains(rec.Body.String(), oldID) {
				t.Errorf("%s (key %q): the page still names %q", page.name, key, oldID)
			}
		}
	}
}

// stubProfiles answers Profile from fixed values and remembers which accounts it
// was asked about (Phase 7.1 plan 13c).
type stubProfiles struct {
	profile service.AccountProfile
	err     error
	asked   []int64
}

func (s *stubProfiles) Profile(_ context.Context, accountID int64) (service.AccountProfile, error) {
	s.asked = append(s.asked, accountID)
	return s.profile, s.err
}

// TestPageShellInstalledAlertsAsk pins Phase 7.1 plan 13c (D-17): Nearby renders
// the installed app alerts dialog, closed, only when the server has a push key and
// the account has a home area. It names the home area (escaped), carries the push
// key and the account id, and never fails the page: no home area, no key, no
// reader and a read error each give a 200 with no dialog, and an error is logged
// without the name. No database is needed.
func TestPageShellInstalledAlertsAsk(t *testing.T) {
	tmpl, err := ParsePageTemplate()
	if err != nil {
		t.Fatalf("ParsePageTemplate: %v", err)
	}
	const key = "BPk1-test_key"
	const version = "v13ctest"
	area := func(s string) *string { return &s }
	acc := account.Account{ID: 4243, Email: "installed-ask-reader@example.com"}

	cases := []struct {
		name      string
		key       string
		reader    *stubProfiles
		nilReader bool
		wantTitle string
		wantLog   bool
	}{
		{name: "a home area and a key render the dialog", key: key,
			reader:    &stubProfiles{profile: service.AccountProfile{HomeAreaName: area("Benz Circle, Vijayawada")}},
			wantTitle: "Get alerts for critical reports near Benz Circle, Vijayawada?"},
		{name: "markup in the home area name is escaped", key: key,
			reader:    &stubProfiles{profile: service.AccountProfile{HomeAreaName: area("<b>x</b>")}},
			wantTitle: "Get alerts for critical reports near &lt;b&gt;x&lt;/b&gt;?"},
		{name: "no home area renders none", key: key, reader: &stubProfiles{}},
		{name: "an empty home area name renders none", key: key,
			reader: &stubProfiles{profile: service.AccountProfile{HomeAreaName: area("")}}},
		{name: "no push key renders none", key: "",
			reader: &stubProfiles{profile: service.AccountProfile{HomeAreaName: area("Benz Circle")}}},
		{name: "no reader renders none", key: key, nilReader: true},
		{name: "a failed read renders none and logs without the name", key: key,
			reader:  &stubProfiles{profile: service.AccountProfile{HomeAreaName: area("Secret Place")}, err: errors.New("stub read failed")},
			wantLog: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var logged bytes.Buffer
			log.SetOutput(&logged)
			t.Cleanup(func() { log.SetOutput(os.Stderr) })

			cfg := PageConfig{FallbackLat: 12.9716, FallbackLon: 77.5946, DefaultRadiusKm: 10, PushPublicKey: tc.key, AssetVersion: version}
			if !tc.nilReader {
				cfg.Profiles = tc.reader
			}
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req = req.WithContext(account.WithAccount(req.Context(), acc))
			rec := httptest.NewRecorder()
			Page(tmpl, cfg)(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			body := rec.Body.String()

			want := 0
			if tc.wantTitle != "" {
				want = 1
			}
			if n := strings.Count(body, `id="installed-alerts-ask"`); n != want {
				t.Errorf(`id="installed-alerts-ask" appears %d times, want %d`, n, want)
			}
			script := `<script src="/static/js/installed-ask.js?v=` + version + `" defer></script>`
			if n := strings.Count(body, script); n != want {
				t.Errorf("installed-ask.js tag appears %d times, want %d", n, want)
			}
			if tc.wantTitle != "" {
				at := strings.Index(body, `<dialog id="installed-alerts-ask"`)
				if at == -1 {
					t.Fatalf("no installed-alerts-ask dialog tag in the page")
				}
				tag := body[at : at+strings.Index(body[at:], ">")]
				if regexp.MustCompile(`\sopen\b`).MatchString(tag) {
					t.Errorf("the dialog must start closed, got %q", tag)
				}
				if !strings.Contains(tag, `data-push-key="`+key+`"`) {
					t.Errorf("the dialog tag lacks data-push-key: %q", tag)
				}
				if !strings.Contains(tag, `data-account-id="4243"`) {
					t.Errorf("the dialog tag lacks data-account-id=4243: %q", tag)
				}
				if !strings.Contains(body, `id="installed-alerts-ask-title" tabindex="-1">`+tc.wantTitle+`</h2>`) {
					t.Errorf("the title is not %q", tc.wantTitle)
				}
				if strings.Contains(body, "<b>x</b>") {
					t.Errorf("the home area name was not escaped")
				}
				if len(tc.reader.asked) != 1 || tc.reader.asked[0] != acc.ID {
					t.Errorf("the reader was asked about %v, want only [%d]", tc.reader.asked, acc.ID)
				}
			}
			out := logged.String()
			if tc.wantLog && !strings.Contains(out, "4243") {
				t.Errorf("the failed read was not logged with the account id: %q", out)
			}
			if strings.Contains(out, "Secret Place") || strings.Contains(out, acc.Email) {
				t.Errorf("the log holds the home area name or the address: %q", out)
			}
		})
	}
}
