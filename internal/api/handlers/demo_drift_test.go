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
	demoMenu := render("demo_account_menu", struct{ Nav NavView }{demoNavFor(NavNearby, "", "")})

	if r, d := driftTriggerRe.FindString(realMenu), driftTriggerRe.FindString(demoMenu); r == "" || r != d {
		t.Errorf("the Demo menu trigger differs from the real one:\nreal: %s\ndemo: %s", r, d)
	}
	const container = `<div id="account-menu" role="menu" hidden>`
	if !strings.Contains(realMenu, container) || !strings.Contains(demoMenu, container) {
		t.Errorf("the menu container differs: real has it %v, demo has it %v", strings.Contains(realMenu, container), strings.Contains(demoMenu, container))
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
	if got, want := labelsOf(demoMenu), []string{"My profile", "Settings", "Exit demo"}; !slices.Equal(got, want) {
		t.Errorf("the Demo person menu reads %v, want %v", got, want)
	}
}
