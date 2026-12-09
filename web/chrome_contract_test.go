package web

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

const (
	chromeHeaderCall = `{{template "account_header.html.tmpl" .}}`
	// chromeTopbarMenuCall is the menu markup the top bar calls inside a div
	// (plan 26, code review part 3 WR-05). Amended 2026-12-09 (owner, quick
	// 261209-kdj): it is the top bar's own gear menu, topbar_account_menu, not
	// the account header's account_header_menu.
	chromeTopbarMenuCall = `{{template "topbar_account_menu" .}}`
	chromeToggleCall     = `{{template "theme_toggle.html.tmpl" .}}`
	// chromeTopbarCall is the shared top bar of the main places (Phase 3.4);
	// its block in app_bar.html.tmpl calls the account header.
	chromeTopbarCall = `{{template "app_topbar" .}}`
	// chromeStripCall is the laptop notice strip (Phase 3.4, D-29). Only the
	// Nearby page makes it.
	chromeStripCall = `{{template "notice_strip.html.tmpl" .}}`
	chromeSheetLink = `href="/static/css/chrome.css?v={{.AssetVersion}}"`
)

// chromeTemplateActionPattern matches one template action.
var chromeTemplateActionPattern = regexp.MustCompile(`\{\{[^}]*\}\}`)

// TestDisclaimerBarOnEveryFullPage derives the set of full pages from the
// embedded templates (R-08), so a future full page fails the build until it is
// given a place in the table below. Every page links chrome.css once in the
// head; the pages that carry a bar open their body in the order the table
// names; no page calls the Phase 4 bar partial any more.
//
// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-29, D-30,
// D-31): the bar on every page is replaced by the laptop strip on Nearby and
// Post a report only. Phase 4 SC7 (both legal pages linked from the bar on
// every page) is retired as worded; Disclaimer and Policy are reached from the
// laptop strip's Read the disclaimer link, Settings, About Pinalert, the
// first-time flow, the login screen and the one reader. The Phase 3.1 and
// Phase 4 hands-on tests are walked on this layout after Phase 3.4 is built.
func TestDisclaimerBarOnEveryFullPage(t *testing.T) {
	pages := findFullPageTemplates(t)

	// What each page opens its body with, in order. "strip+top" is the notice
	// strip then the .top-chrome wrapper holding the top bar, "top" that
	// wrapper alone, "header" the wrapper holding only the account header,
	// "none" a body with no wrapper.
	opening := map[string]string{
		"templates/index.html.tmpl":      "strip+top",
		"templates/profile.html.tmpl":    "top",
		"templates/alerts.html.tmpl":     "top",
		"templates/settings.html.tmpl":   "top",
		"templates/low.html.tmpl":        "header",
		"templates/moderate.html.tmpl":   "header",
		"templates/login_gate.html.tmpl": "none",
		// Amended 2026-10-29 by Phase 7.1 plan 16: the link landing page entry is
		// removed with the page (D-12).
		"templates/reader.html.tmpl": "none",
		// Amended 2026-10-17 by Phase 3.4 plan 10 (D-27): the first-time flow is
		// a page of its own with no bar, no strip and no top wrapper.
		"templates/welcome.html.tmpl": "none",
		// Amended 2026-10-29 by plan 05-13 (D-05, UI-SPEC 4a): the Demo's Nearby
		// page opens with its own strip, the Demo strip, then the top bar. It is
		// the only strip there, so the notice strip is not drawn (the check
		// below that keeps the notice strip to the Nearby page still holds).
		// Amended 2026-11-26 (owner, quick 261126-x3r): the Demo's Nearby page draws
		// its step line right after the Demo strip and before the top bar, so it
		// opens with the Demo strip, the step line, then the top bar. The Demo's
		// Official alerts and My activity keep "demo+top", which also pins that
		// they draw no step line.
		"templates/demo.html.tmpl": "demo+steps+top",
		// Amended 2026-10-29 by plan 05-19 (D-05, UI-SPEC 4a): the Demo's Official
		// alerts and My activity pages open the same way as the Demo's Nearby
		// page: the Demo strip, then the top bar. The notice strip is still not
		// drawn outside Nearby.
		"templates/demo_alerts.html.tmpl":   "demo+top",
		"templates/demo_activity.html.tmpl": "demo+top",
		// Amended 2026-12-09 (quick 261208-wsz, owner: "yes build both"): the Demo's
		// own profile and its Followers and Following lists open like the other
		// Demo places: the Demo strip, then the top bar.
		"templates/demo_person.html.tmpl":      "demo+top",
		"templates/demo_people_list.html.tmpl": "demo+top",
		// Amended 2026-12-09 (quick 261208-wsz plan 02): the Demo's Settings and its
		// three lists open like the other Demo places: the Demo strip, then the top bar.
		"templates/demo_settings.html.tmpl":      "demo+top",
		"templates/demo_settings_list.html.tmpl": "demo+top",
		// Amended 2026-10-29 by Phase 8 plan 04 (D-05, UI-SPEC Surface 6): the
		// public status page of a shared link is a page of its own with no bar,
		// no strip and no top wrapper (a wordmark row only).
		"templates/share_status.html.tmpl": "none",
		// Phase 9 plan 08 (UI-SPEC 1a): the profile page opens with the top
		// bar like Settings, with no strip and no current item.
		"templates/person.html.tmpl": "top",
		// Amended 2026-12-01 (owner, quick 261201-jma): the Followers and Following
		// page carries the top bar like the profile it belongs to.
		"templates/people_list_page.html.tmpl": "top",
		// Amended 2026-12-08 (owner, of the People and reports rows of
		// Settings: "all these should open in a new page instead of pop ups"):
		// the Muted reports, Muted people and Blocked people page carries the
		// top bar like Settings, with no strip and no current item.
		"templates/settings_list_page.html.tmpl": "top",
	}

	wrapped := func(call string) *regexp.Regexp {
		return regexp.MustCompile(`(?s)<body[^>]*>\s*<div class="top-chrome">\s*` + regexp.QuoteMeta(call))
	}

	for path, text := range pages {
		t.Run(path, func(t *testing.T) {
			want, known := opening[path]
			if !known {
				t.Fatalf("%s: a full page with no entry in this table; add it with the bars it carries", path)
			}
			if strings.Contains(text, `{{template "disclaimer_bar.html.tmpl" .}}`) {
				t.Errorf("%s: the Phase 4 bar partial is gone and must not be called", path)
			}

			switch want {
			case "strip+top":
				stripFirst := regexp.MustCompile(`(?s)<body[^>]*>\s*` + regexp.QuoteMeta(chromeStripCall) + `\s*<div class="top-chrome">\s*` + regexp.QuoteMeta(chromeTopbarCall))
				if !stripFirst.MatchString(text) {
					t.Errorf("%s: <body> must open with the notice strip, then <div class=\"top-chrome\"> and the top bar call", path)
				}
			case "demo+top":
				demoFirst := regexp.MustCompile(`(?s)<body[^>]*>\s*` + regexp.QuoteMeta(`{{template "demo_strip" .}}`) + `\s*<div class="top-chrome">\s*` + regexp.QuoteMeta(chromeTopbarCall))
				if !demoFirst.MatchString(text) {
					t.Errorf("%s: <body> must open with the Demo strip, then <div class=\"top-chrome\"> and the top bar call", path)
				}
			case "demo+steps+top":
				// Amended 2026-11-26 (owner, quick 261126-x3r): the Demo strip, the
				// step line, then the top bar, with only whitespace between them.
				demoSteps := regexp.MustCompile(`(?s)<body[^>]*>\s*` + regexp.QuoteMeta(`{{template "demo_strip" .}}`) +
					`\s*<div class="demo-steps" id="demo-steps"[^>]*>.*?</div>\s*<div class="top-chrome">\s*` + regexp.QuoteMeta(chromeTopbarCall))
				if !demoSteps.MatchString(text) {
					t.Errorf("%s: <body> must open with the Demo strip, then the step line, then <div class=\"top-chrome\"> and the top bar call", path)
				}
			case "top":
				if !wrapped(chromeTopbarCall).MatchString(text) {
					t.Errorf("%s: <body> must be followed by <div class=\"top-chrome\"> and then the top bar call", path)
				}
			case "header":
				if !wrapped(chromeHeaderCall).MatchString(text) {
					t.Errorf("%s: <body> must be followed by <div class=\"top-chrome\"> and then the account header call", path)
				}
			case "none":
				if strings.Contains(text, `class="top-chrome"`) {
					t.Errorf("%s: this page carries no bar and no wrapper", path)
				}
				if strings.Contains(text, chromeHeaderCall) || strings.Contains(text, chromeTopbarCall) {
					t.Errorf("%s: this page has no account and must not call a bar", path)
				}
			}

			if want != "strip+top" && strings.Contains(text, chromeStripCall) {
				t.Errorf("%s: the notice strip is for the Nearby page only", path)
			}

			// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT
			// D-10): on the main places the account header is drawn by the
			// shared top bar, whose block in app_bar.html.tmpl calls it.
			if want == "strip+top" || want == "top" {
				bar, err := fs.ReadFile(TemplatesFS, "templates/app_bar.html.tmpl")
				if err != nil {
					t.Fatalf("reading the app bar partial: %v", err)
				}
				topbar, _, _ := strings.Cut(string(bar), `{{define "app_bottombar"}}`)
				// Amended 2026-10-17 by Phase 3.4 plan 26 (code review part 3
				// WR-05): the top bar already sits inside its own header, so it
				// calls the shared menu markup (account_header_menu, defined in
				// account_header.html.tmpl) inside a div, not the partial whose
				// root is a header. The same markup is still drawn once.
				// Amended 2026-12-09 (owner, quick 261209-kdj): the call is to the
				// top bar's gear menu, topbar_account_menu.
				if !strings.Contains(topbar, chromeTopbarMenuCall) {
					t.Errorf("%s: the app_topbar block must call its menu", path)
				}
				if strings.Contains(text, chromeHeaderCall) {
					t.Errorf("%s: the account header is drawn by the top bar, not called again", path)
				}
			}

			// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-08):
			// the light and dark button is in the laptop top bar on the pages
			// that carry it (app_bar.html.tmpl includes it), so only the Low
			// data view and the moderator screen still call it themselves, and
			// there it still follows the account header. The Phase 3.1 and
			// Phase 4 hands-on tests are walked on this layout after Phase 3.4
			// is built.
			headerAt := strings.Index(text, chromeHeaderCall)
			if topAt := strings.Index(text, chromeTopbarCall); topAt >= 0 {
				headerAt = topAt
			}
			if toggleAt := strings.Index(text, chromeToggleCall); toggleAt >= 0 && toggleAt < headerAt {
				t.Errorf("%s: the theme toggle call must come after the account header call", path)
			}

			head, _, found := strings.Cut(text, "</head>")
			if !found {
				t.Fatalf("%s: no closing head tag", path)
			}
			if got := strings.Count(head, chromeSheetLink); got != 1 {
				t.Errorf("%s: chrome.css linked %d times in the head, want exactly 1", path, got)
			}
		})
	}

	raw, err := fs.ReadFile(TemplatesFS, "templates/notice_strip.html.tmpl")
	if err != nil {
		t.Fatalf("reading the strip partial: %v", err)
	}
	partial := string(raw)
	t.Run("partial", func(t *testing.T) {
		if strings.Contains(partial, "<html") {
			t.Error("the partial must never contain the html element opening text (it would be classed as a full page)")
		}
		if !strings.Contains(partial, `<aside class="notice-strip" role="note" aria-label="Pinalert notice">`) {
			t.Error("the partial must open with the labelled aside")
		}
		if got := strings.Count(partial, "<p "); got != 1 {
			t.Errorf("the partial has %d paragraphs, want exactly 1", got)
		}
		if got := strings.Count(partial, "<a "); got != 1 {
			t.Errorf("the partial has %d links, want exactly 1", got)
		}
		for _, action := range chromeTemplateActionPattern.FindAllString(partial, -1) {
			if !strings.Contains(action, ".Chrome.") {
				t.Errorf("template action %q reads something other than Chrome data (R-07)", action)
			}
		}
	})
}

// TestDisclaimerBarStylesheet checks the shared chrome rules with contains
// checks on declarations, so a later plan can add its own height and scroll
// padding rules without editing this test.
//
// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-29, D-30,
// D-31): the bar on every page is replaced by the laptop strip on Nearby and
// Post a report only. Phase 4 SC7 (both legal pages linked from the bar on
// every page) is retired as worded; Disclaimer and Policy are reached from the
// laptop strip's Read the disclaimer link, Settings, About Pinalert, the
// first-time flow, the login screen and the one reader. The Phase 3.1 and
// Phase 4 hands-on tests are walked on this layout after Phase 3.4 is built.
// The .disclaimer-bar rules are gone; the same properties are pinned on
// .notice-strip.
func TestDisclaimerBarStylesheet(t *testing.T) {
	raw, err := fs.ReadFile(StaticFS, "static/css/chrome.css")
	if err != nil {
		t.Fatalf("reading chrome.css: %v", err)
	}
	css := stripCSSComments(string(raw))
	rules := parseCSSRules(css)

	want := func(selector string, decls map[string]string) {
		t.Helper()
		rule, ok := ruleBySelector(rules, selector)
		if !ok {
			t.Errorf("rule %q not found", selector)
			return
		}
		got := declsOf(rule.declBody)
		for name, value := range decls {
			if got[name] != value {
				t.Errorf("%s: %s = %q, want %q", selector, name, got[name], value)
			}
		}
	}

	if strings.Contains(css, "disclaimer-bar {") || strings.Contains(css, ".disclaimer-bar ") {
		t.Error("chrome.css still carries a .disclaimer-bar rule; the bar is gone")
	}

	want(".top-chrome", map[string]string{
		"position": "sticky",
		"top":      "0",
		"z-index":  "1050",
	})
	want(".notice-strip", map[string]string{
		"display":       "flex",
		"box-sizing":    "border-box",
		"min-height":    "var(--space-2xl)",
		"padding":       "var(--space-sm) var(--space-md)",
		"background":    "var(--color-notice-bg)",
		"border-bottom": "1px solid var(--color-notice-outline)",
		"color":         "var(--color-notice-text)",
		"font-size":     "var(--font-size-label)",
		"line-height":   "var(--line-height-label)",
	})
	want(".notice-strip__text", map[string]string{
		"margin": "0",
		"color":  "var(--color-notice-sub)",
	})
	// Amended 2026-10-21 by plan 42 (owner: no underlined text): the link was
	// underlined; it is now an outlined button on the dark strip, in the
	// strip's own outline colour, with no underline. The box is centred in the
	// strip (2px from its top) with the words kept at 8px, and the end margin
	// gives back the side padding and hairlines, so the margin box keeps its
	// old width and the strip text never wraps sooner.
	//
	// Amended 2026-10-30 (owner: the button looked off, the words sat at the
	// top of a taller box that ran to the window edge): the words are centred
	// in the box, the box is centred in the strip with the strip's padding
	// around it and the strip's 16px end inset, so the negative margins and
	// the top padding are gone and the strip grows to fit. The outline, the
	// colour, the radius and the 44px floor are unchanged.
	want(".notice-strip__link", map[string]string{
		"font-weight":     "var(--font-weight-semibold)",
		"white-space":     "nowrap",
		"text-decoration": "none",
		"color":           "var(--color-notice-text)",
		"align-items":     "center",
		"min-height":      "var(--touch-target-min)",
		"padding-inline":  "var(--space-sm)",
		"border":          "1px solid var(--color-notice-outline)",
		"border-radius":   "8px",
	})
	if link, ok := ruleBySelector(rules, ".notice-strip__link"); ok {
		for _, gone := range []string{"padding-top", "margin-block", "margin-inline-end"} {
			if _, set := declsOf(link.declBody)[gone]; set {
				t.Errorf(".notice-strip__link still sets %s; the button sits inside the strip's own padding now", gone)
			}
		}
	}
	want(".notice-strip__icon", map[string]string{
		"width":            "20px",
		"height":           "20px",
		"background-color": "var(--color-notice-icon)",
	})

	forced := regexp.MustCompile(`(?s)@media \(forced-colors: active\)\s*\{.*`).FindString(css)
	if forced == "" {
		t.Fatal("no forced-colors block")
	}
	forcedRules := parseCSSRules(forced)
	// parseCSSRules keeps the at-rule preamble in the head of the first rule
	// inside it, so find the strip rule by suffix.
	var barRule cssRule
	ok := false
	for _, r := range forcedRules {
		if strings.HasSuffix(r.selectorHead, ".notice-strip") {
			barRule, ok = r, true
		}
	}
	if !ok {
		t.Fatal("forced-colors block has no .notice-strip rule")
	}
	barDecls := declsOf(barRule.declBody)
	if barDecls["border-bottom"] != "1px solid CanvasText" || barDecls["color"] != "CanvasText" {
		t.Errorf("forced-colors strip = %v, want a CanvasText border and text", barDecls)
	}
	linkFound := false
	for _, r := range forcedRules {
		if strings.HasSuffix(r.selectorHead, ".notice-strip__link") && declsOf(r.declBody)["color"] == "LinkText" {
			linkFound = true
		}
	}
	if !linkFound {
		t.Error("forced-colors block must give .notice-strip__link the LinkText colour")
	}

	for _, banned := range []*regexp.Regexp{
		regexp.MustCompile(`#[0-9A-Fa-f]{3,8}\b`),
		regexp.MustCompile(`\b(rgb|rgba|hsl|hsla)\(`),
		regexp.MustCompile(`!important`),
		regexp.MustCompile(`border-radius:\s*(9999|999|50%|[0-9]{3,}px)`),
	} {
		if banned.MatchString(css) {
			t.Errorf("chrome.css matches %q", banned)
		}
	}
}
