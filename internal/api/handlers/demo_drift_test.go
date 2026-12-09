package handlers

// demo_drift_test.go (quick 261208-wsz plan 02, 2026-12-09, owner: "yes build
// both"): the drift guards of the Demo's Settings and person menu. The Settings
// section titles have no Go source, so the guard renders the real
// settings.html.tmpl through ParsePageTemplate with the real settingsViewModel,
// which is the source the real page uses, and compares it title by title and row
// by row with GET /demo/settings. A real change to a section title, a section
// line, a row label, the Account rows or the person menu fails here until the
// Demo decides. The words of the three lists and the My activity parts have Go
// sources (settingsListKinds, activityPartSpecs), compared in their own tests.

import (
	"bytes"
	"html/template"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"pinalert/internal/demo"
	"pinalert/internal/service"
)

var (
	driftSectionRe = regexp.MustCompile(`(?s)<section class="place-section".*?</section>`)
	driftTitleRe   = regexp.MustCompile(`class="place-section__title"[^>]*>([^<]*)<`)
	driftLineRe    = regexp.MustCompile(`class="place-section__line"[^>]*>([^<]*)<`)
	driftLabelRe   = regexp.MustCompile(`class="place-row__label[^"]*">([^<]*)<`)
	driftTagRe     = regexp.MustCompile(`<[^>]*>`)
	driftMenuRe    = regexp.MustCompile(`(?s)<(?:a|button)\b[^>]*role="menuitem"[^>]*>.*?</(?:a|button)>`)
	driftTriggerRe = regexp.MustCompile(`(?s)<button type="button" id="account-menu-trigger".*?</button>`)
)

// driftSection is one Settings section as a visitor reads it.
type driftSection struct {
	Title  string
	Line   string
	Labels []string
}

// driftSections reads the place sections of a Settings page. Consecutive
// duplicate labels are dropped (the Notifications box draws the same label in
// each variant of its rows), and the labels in drop are left out.
func driftSections(page string, drop ...string) []driftSection {
	var out []driftSection
	for _, sec := range driftSectionRe.FindAllString(page, -1) {
		s := driftSection{}
		if m := driftTitleRe.FindStringSubmatch(sec); m != nil {
			s.Title = strings.TrimSpace(m[1])
		}
		if m := driftLineRe.FindStringSubmatch(sec); m != nil {
			s.Line = strings.TrimSpace(m[1])
		}
		for _, m := range driftLabelRe.FindAllStringSubmatch(sec, -1) {
			label := strings.TrimSpace(m[1])
			if slices.Contains(drop, label) {
				continue
			}
			if n := len(s.Labels); n > 0 && s.Labels[n-1] == label {
				continue
			}
			s.Labels = append(s.Labels, label)
		}
		out = append(out, s)
	}
	return out
}

// driftDemoServer serves the Demo routes alone, as the router mounts them.
func driftDemoServer(t *testing.T) *httptest.Server {
	t.Helper()
	tmpl, err := ParsePageTemplate()
	if err != nil {
		t.Fatalf("parsing the page templates: %v", err)
	}
	r := chi.NewRouter()
	r.Mount("/demo", DemoRoutes(DemoConfig{
		Store:    demo.NewStore(demo.WithWorldSetup(demo.SeedSetup)),
		Template: tmpl,
		Page: PageConfig{
			FallbackLat: 12.9716, FallbackLon: 77.5946, DefaultRadiusKm: 10, VoteRadiusKm: 1,
			AssetVersion: "test",
		},
	}))
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv
}

func driftGet(t *testing.T, url string) string {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading %s: %v", url, err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s = %d: %.200s", url, resp.StatusCode, raw)
	}
	return string(raw)
}

func TestDemoSettingsMatchesRealSettings(t *testing.T) {
	tmpl, err := ParsePageTemplate()
	if err != nil {
		t.Fatalf("parsing the page templates: %v", err)
	}
	chrome := Chrome{}.withDefaults()
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "settings.html.tmpl", settingsViewModel{
		AssetVersion:  "test",
		Chrome:        chrome,
		Nav:           navFor(NavSettings, navTitle("Settings"), navBack("/")),
		Legal:         legalTextFor(chrome),
		AlertRadiusKm: service.DefaultAlertRadiusKm,
		HasHomeArea:   true,
		AlertRadii:    service.AlertRadii,
	}); err != nil {
		t.Fatalf("rendering the real Settings: %v", err)
	}
	// "Add to Dock" and "Install app" live in the hidden app row of the real page
	// and the Demo is not installed. "Low data view" is dropped from the real
	// side with a dated reason (2026-12-09): the row leaves the Demo and the Low
	// data choice sets a cookie; the Demo sign in page keeps its own Low data
	// view button.
	real := driftSections(buf.String(), "Add to Dock", "Install app", "Low data view")

	srv := driftDemoServer(t)
	start := driftGet(t, srv.URL+"/demo")
	m := regexp.MustCompile(`data-visit="([^"]+)"`).FindStringSubmatch(start)
	if m == nil {
		t.Fatalf("the Demo Nearby names no visit")
	}
	page := driftGet(t, srv.URL+"/demo/settings?v="+m[1])
	got := driftSections(page)

	if len(got) != len(real) {
		t.Fatalf("the Demo Settings has %d sections %v, the real one has %d %v", len(got), got, len(real), real)
	}
	for i, r := range real {
		d := got[i]
		if d.Title != r.Title {
			t.Errorf("section %d: the Demo title is %q, the real one is %q", i, d.Title, r.Title)
			continue
		}
		switch r.Title {
		case "About Pinalert":
			// Pinned on both sides: a change to the real line fails here until the
			// Demo decides what its own line says.
			if r.Line != "The rules, how your data is used, and a lighter version for weak networks." {
				t.Errorf("the real About Pinalert line changed to %q: the Demo's line must follow", r.Line)
			}
			if d.Line != "The rules and how your data is used." {
				t.Errorf("the Demo About Pinalert line is %q", d.Line)
			}
		case "Account":
			if !slices.Equal(r.Labels, []string{"Log out", "Log out of all devices", "Delete my account"}) {
				t.Errorf("the real Account rows are %v: the Demo's Exit demo row must be reconsidered", r.Labels)
			}
			if !slices.Equal(d.Labels, []string{"Exit demo"}) {
				t.Errorf("the Demo Account rows are %v, want exactly [Exit demo]", d.Labels)
			}
			if d.Line != "" {
				t.Errorf("the Demo Account section has a line %q", d.Line)
			}
			continue
		default:
			if d.Line != r.Line {
				t.Errorf("section %q: the Demo line is %q, the real one is %q", r.Title, d.Line, r.Line)
			}
		}
		if !slices.Equal(d.Labels, r.Labels) {
			t.Errorf("section %q: the Demo rows are %v, the real ones are %v", r.Title, d.Labels, r.Labels)
		}
	}

	// Each Demo list page is titled as the real list page is (settingsListKinds).
	for kind, words := range settingsListKinds {
		lp := driftGet(t, srv.URL+"/demo/settings/"+kind+"?v="+m[1])
		if want := `<h1 id="settings-list-title" class="settings-list__title">` + words.Title + `</h1>`; !strings.Contains(lp, want) {
			t.Errorf("the Demo %s page is not titled %q", kind, words.Title)
		}
		for _, want := range []string{words.EmptyTitle, words.EmptyLine} {
			if !strings.Contains(lp, want) {
				t.Errorf("the Demo %s page lacks %q", kind, want)
			}
		}
	}
}

// TestDemoPersonMenuMatchesReal: amended 2026-12-09 (owner: "in the demo
// there's 2 profile on the screen", then "yeah remove that box"). The Demo has
// no person menu any more; it held My profile, Settings and Exit demo, which
// are the Profile place, the gear and the strip's Exit demo. The test still
// reads the real menu, so a change there is noticed, and pins that the Demo
// corner draws no menu and that its gear opens the Demo Settings.
//
// Amended 2026-12-09 (owner, quick 261209-kdj: "wait we have 2 profiles in our
// project?", then "i think the log out should be there"): the real top bar's
// menu is topbar_account_menu, a gear button whose menu holds Settings and Log
// out, with no My profile. It is read too, so a change there is noticed. The
// Demo corner keeps its gear straight to the Demo Settings: a Demo has no Log
// out, and Exit demo is on its strip.
func TestDemoPersonMenuMatchesReal(t *testing.T) {
	tmpl, err := ParsePageTemplate()
	if err != nil {
		t.Fatalf("parsing the page templates: %v", err)
	}
	render := func(name string, data any) string {
		t.Helper()
		var buf bytes.Buffer
		if err := tmpl.ExecuteTemplate(&buf, name, data); err != nil {
			t.Fatalf("rendering %s: %v", name, err)
		}
		return buf.String()
	}
	realMenu := render("account_header_menu", struct {
		Chrome Chrome
		Nav    NavView
	}{Chrome{}.withDefaults(), navFor(NavNearby)})
	demoNav := demoNavFor(NavNearby, "", "")
	demoCorner := render("demo_corner", struct{ Nav NavView }{demoNav})

	if driftTriggerRe.FindString(realMenu) == "" {
		t.Errorf("the real menu has no trigger")
	}
	const container = `<div id="account-menu" role="menu" hidden>`
	if !strings.Contains(realMenu, container) {
		t.Errorf("the real menu has no container")
	}
	if strings.Contains(demoCorner, "account-menu") || driftMenuRe.MatchString(demoCorner) {
		t.Errorf("the Demo corner draws a person menu: %s", demoCorner)
	}
	if want := `class="app-topbar__gear" href="` + template.HTMLEscapeString(demoNav.DemoLinks.Settings) + `" aria-label="Settings"`; !strings.Contains(demoCorner, want) {
		t.Errorf("the Demo corner lacks the gear to the Demo Settings (%s): %s", want, demoCorner)
	}
	labelsOf := func(menu string) []string {
		var out []string
		for _, item := range driftMenuRe.FindAllString(menu, -1) {
			if !strings.Contains(item, `role="menuitem"`) || !strings.Contains(item, `class="account-menu__item"`) {
				t.Errorf("a menu item lacks role menuitem or class account-menu__item: %s", item)
			}
			out = append(out, strings.Join(strings.Fields(driftTagRe.ReplaceAllString(item, "")), " "))
		}
		return out
	}
	if got, want := labelsOf(realMenu), []string{"My profile", "Settings", "Log out"}; !slices.Equal(got, want) {
		t.Errorf("the real person menu reads %v, want %v: the Demo menu must be reconsidered", got, want)
	}
	topMenu := render("topbar_account_menu", struct {
		Chrome Chrome
		Nav    NavView
	}{Chrome{}.withDefaults(), navFor(NavNearby)})
	if driftTriggerRe.FindString(topMenu) == "" || !strings.Contains(topMenu, container) {
		t.Errorf("the real top bar menu has no trigger or no container")
	}
	if got, want := labelsOf(topMenu), []string{"Settings", "Log out"}; !slices.Equal(got, want) {
		t.Errorf("the real top bar menu reads %v, want %v: the Demo corner must be reconsidered", got, want)
	}
}

// ---- Plan 03 (2026-12-09): the My activity parts and the bell ----------------

var driftHubKeyRe = regexp.MustCompile(`data-part-link="([a-z]+)"[^>]*>.*?class="activity-hub__name">([^<]*)<`)

// TestDemoActivityPartsMatchReal compares the Demo My activity list with
// activityPartSpecs, the Go source the real page builds its parts from: the
// same keys, the same names and the same order. A part added, renamed or moved
// in the real list fails here until the Demo follows. part=updates shows the
// Updates part alone, as activityShownParts does on the real page.
func TestDemoActivityPartsMatchReal(t *testing.T) {
	srv := driftDemoServer(t)
	start := driftGet(t, srv.URL+"/demo")
	m := regexp.MustCompile(`data-visit="([^"]+)"`).FindStringSubmatch(start)
	if m == nil {
		t.Fatal("GET /demo names no visit")
	}
	visit := m[1]

	list := driftGet(t, srv.URL+"/demo/activity?v="+visit)
	var gotKeys, gotNames []string
	for _, h := range driftHubKeyRe.FindAllStringSubmatch(list, -1) {
		gotKeys = append(gotKeys, h[1])
		gotNames = append(gotNames, h[2])
	}
	var wantKeys, wantNames []string
	for _, spec := range activityPartSpecs {
		wantKeys = append(wantKeys, spec.Key)
		wantNames = append(wantNames, spec.Name)
	}
	if !slices.Equal(gotKeys, wantKeys) || !slices.Equal(gotNames, wantNames) {
		t.Errorf("the Demo My activity lists %v %v, the real activityPartSpecs are %v %v: the Demo must follow",
			gotKeys, gotNames, wantKeys, wantNames)
	}

	screen := driftGet(t, srv.URL+"/demo/activity?part=updates&v="+visit)
	sections := regexp.MustCompile(`data-part-key="([a-z]+)"`).FindAllStringSubmatch(screen, -1)
	if len(sections) != 1 || sections[0][1] != activityPartUpdates {
		t.Errorf("part=updates draws the sections %v, want the Updates part alone", sections)
	}
	if strings.Contains(screen, `class="activity-hub"`) {
		t.Errorf("part=updates draws the hub")
	}
	// Every other part draws its own section with the list's four, as the real
	// page: a part screen keeps the full list of sections.
	for _, spec := range activityPartSpecs {
		if spec.Key == activityPartUpdates {
			continue
		}
		page := driftGet(t, srv.URL+"/demo/activity?part="+spec.Key+"&v="+visit)
		if !strings.Contains(page, `data-part="`+spec.Key+`"`) || !strings.Contains(page, `<h1 class="app-topbar__title">`+spec.Name+`</h1>`) {
			t.Errorf("part=%s is not the current part titled %s", spec.Key, spec.Name)
		}
	}
}

// TestDemoBellIsTheRealBell renders app_topbar for the real bar and for the Demo
// bar and compares the bell, from its trigger to the end of the Clear all box.
// With the Demo's one extra attribute (data-report-href) taken off and its See
// all updates address replaced by one placeholder, the two regions must be byte
// for byte the same, so a real change to the bell fails here until the Demo
// follows.
func TestDemoBellIsTheRealBell(t *testing.T) {
	tmpl, err := ParsePageTemplate()
	if err != nil {
		t.Fatalf("parsing the page templates: %v", err)
	}
	render := func(nav NavView) string {
		t.Helper()
		var buf bytes.Buffer
		data := struct {
			Chrome Chrome
			Nav    NavView
		}{Chrome{}.withDefaults(), nav}
		if err := tmpl.ExecuteTemplate(&buf, "app_topbar", data); err != nil {
			t.Fatalf("rendering app_topbar: %v", err)
		}
		return buf.String()
	}
	region := func(page string) string {
		t.Helper()
		from := strings.Index(page, `id="bell-trigger"`)
		endMark := `</dialog>`
		to := strings.Index(page, `id="bell-clear-confirm"`)
		if from < 0 || to < from {
			t.Fatalf("the bell is not drawn: %.300s", page)
		}
		end := strings.Index(page[to:], endMark)
		if end < 0 {
			t.Fatalf("the Clear all box does not end")
		}
		return page[from : to+end+len(endMark)]
	}
	allRe := regexp.MustCompile(`(<a class="bell-list__all" href=")[^"]*(")`)
	normal := func(r string) string {
		r = regexp.MustCompile(` data-report-href="[^"]*"`).ReplaceAllString(r, "")
		return allRe.ReplaceAllString(r, "${1}ADDRESS${2}")
	}

	visit := "abcDEF123_-xyzABCDEF12"
	real := render(navFor(NavNearby))
	demoBar := render(demoNavFor(NavNearby, visit, ""))
	if r, d := normal(region(real)), normal(region(demoBar)); r != d {
		t.Errorf("the Demo bell differs from the real bell:\nreal: %s\ndemo: %s", r, d)
	}
	// The two Demo only branches are what they should be.
	if !strings.Contains(demoBar, `data-report-href="/demo?v=`+visit+`&amp;report="`) && !strings.Contains(demoBar, `data-report-href="/demo?v=`+visit+`&report="`) {
		t.Errorf("the Demo bell's data-report-href is not the Demo report prefix: %.400s", region(demoBar))
	}
	if !strings.Contains(demoBar, `class="bell-list__all" href="/demo/activity?v=`+visit) {
		t.Errorf("the Demo bell's See all updates does not open the Demo Updates screen")
	}
	if strings.Contains(real, "data-report-href") || !strings.Contains(real, `class="bell-list__all" href="/profile?part=updates"`) {
		t.Errorf("the real bell changed: it must keep /profile?part=updates and no data-report-href")
	}
}
