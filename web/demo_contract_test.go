package web

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// This file holds the static contract tests of plan 05-13, the Demo's Nearby
// page (D-01, D-02, D-05, ROBUST-06, ROBUST-07). The Demo page is its own
// template that mirrors index.html.tmpl, so the many tests that pin the real
// page stay as they are. The real scripts run the Demo through two seams: the
// report API base (window.PinalertApiBase, default /api) and a fixed pretend
// position (data-fixed-lat and data-fixed-lon on the page shell). Nothing here
// needs a database or a server: the tests read the embedded static and
// template trees and inspect the shipped text, like the other contract files.
// Every helper carries the dm13 prefix so a later plan cannot clash with it.

// dm13Scripts returns the file names of the local scripts a template loads, in
// document order, without the version query.
func dm13Scripts(text string) []string {
	re := regexp.MustCompile(`<script src="/static/js/([a-z0-9-]+\.js)`)
	var names []string
	for _, m := range re.FindAllStringSubmatch(text, -1) {
		names = append(names, m[1])
	}
	return names
}

// dm13Index is the position of name in names, or -1.
func dm13Index(names []string, name string) int {
	for i, n := range names {
		if n == name {
			return i
		}
	}
	return -1
}

// dm13Code is a JavaScript text without the lines that are only a comment.
func dm13Code(text string) string { return p13CodeLines(text) }

// dm13OpenTag returns the opening tag of the element that carries attr, from
// its "<" to its ">".
func dm13OpenTag(t *testing.T, text, attr string) string {
	t.Helper()
	at := strings.Index(text, attr)
	if at == -1 {
		t.Fatalf("%q is not in the template", attr)
	}
	start := strings.LastIndex(text[:at], "<")
	end := strings.Index(text[at:], ">")
	if start == -1 || end == -1 {
		t.Fatalf("the tag carrying %q is not closed", attr)
	}
	return text[start : at+end+1]
}

// dm13Rule returns the body of the one CSS rule that starts with head, from the
// head to the first closing brace.
func dm13Rule(t *testing.T, css, head string) string {
	t.Helper()
	at := strings.Index(css, "\n"+head)
	if at == -1 && strings.HasPrefix(css, head) {
		at = -1
	} else if at == -1 {
		t.Fatalf("demo.css has no rule %q", head)
	}
	rest := css[at+1:]
	end := strings.Index(rest, "}")
	if end == -1 {
		t.Fatalf("the rule %q is not closed", head)
	}
	return rest[:end]
}

var dm13ActionRe = regexp.MustCompile(`\{\{-?\s*(if|range|define|with|end|else)\b[^}]*\}\}`)

// dm13GuardsOf returns the actions of every block that is open at the needle,
// outermost first, so a test can require that an element sits under a Demo
// guard. A block that has turned to its else branch is written "else of ...".
func dm13GuardsOf(t *testing.T, text, needle string) []string {
	t.Helper()
	at := strings.Index(text, needle)
	if at == -1 {
		t.Fatalf("%q is not in the template", needle)
	}
	var open []string
	for _, loc := range dm13ActionRe.FindAllStringSubmatchIndex(text[:at], -1) {
		action := text[loc[0]:loc[1]]
		switch text[loc[2]:loc[3]] {
		case "end":
			if len(open) > 0 {
				open = open[:len(open)-1]
			}
		case "else":
			if len(open) > 0 && !strings.HasPrefix(open[len(open)-1], "else of ") {
				open[len(open)-1] = "else of " + open[len(open)-1]
			}
		default:
			open = append(open, action)
		}
	}
	return open
}

// dm13UnderDemoGuard says whether the needle sits in the true branch of an
// {{if not .Nav.Demo}} block.
func dm13UnderDemoGuard(t *testing.T, text, needle string) bool {
	t.Helper()
	for _, g := range dm13GuardsOf(t, text, needle) {
		if strings.Contains(g, "not .Nav.Demo") && !strings.HasPrefix(g, "else of ") {
			return true
		}
	}
	return false
}

// TestDemoPageMarkup pins the Demo Nearby page's frame: the strip first, the
// Demo top bar, the shell with the four data attributes the scripts read, the
// map and the list pane, and none of the parts the Demo leaves out.
func TestDemoPageMarkup(t *testing.T) {
	page := p13ReadTemplate(t, "demo.html.tmpl")

	// Amended 2026-11-26 (owner, quick 261126-x3r): the step line sits between the
	// Demo strip and the top bar.
	p13Ordered(t, page, "demo page",
		`<body`, `{{template "demo_strip" .}}`, `id="demo-steps"`, `<div class="top-chrome">`, `{{template "app_topbar" .}}`,
		`id="app-shell"`, `class="pane pane--map"`, `id="map"`, `class="pane pane--list"`,
		`id="report-list"`, `id="report-modal"`, `{{template "app_bottombar" .}}`)

	shell := dm13OpenTag(t, page, `id="app-shell"`)
	p13MustContain(t, "#app-shell", shell,
		`data-demo="1"`, `data-api-base="{{.APIBase}}"`, `data-fixed-lat="{{.FixedLat}}"`,
		`data-fixed-lon="{{.FixedLon}}"`, `data-vote-radius-km="{{.VoteRadiusKm}}"`,
		`data-default-radius-km="{{.DefaultRadiusKm}}"`)
	p13MustNotContain(t, "#app-shell", shell, "data-account-id", "data-push-key")

	// The Demo draws one strip. The laptop Unofficial strip, the Search a place
	// form, the flag dialog, the Only Reliable reporters item, the reader
	// window, the first-post pop-up and every tel link are left out.
	p13MustNotContain(t, "demo page", page,
		`notice_strip`, `place_search`, `flag_dialog`, `data-reliable`, `reader_dialog`,
		`tel:`, `TelHref`, `Only Reliable reporters`, `href="/alerts"`, `href="/profile`)

	// The strip partial and the page both name the same strip once.
	if n := strings.Count(page, `{{template "demo_strip"`); n != 1 {
		t.Errorf("demo.html.tmpl draws the Demo strip %d times, want 1", n)
	}
}

// TestDemoPageLoadsNoForbiddenScripts pins the script order and the scripts the
// Demo must not load: api-base.js is first and runs before app.js; the offline
// queue, the service worker, the bell, the flag and mute controls, the person
// menu, the reader window and the stored position never load.
func TestDemoPageLoadsNoForbiddenScripts(t *testing.T) {
	page := p13ReadTemplate(t, "demo.html.tmpl")
	names := dm13Scripts(page)

	// Amended 2026-10-29 by plan 05-19: official-banner.js loads right after
	// app.js, as it does on the real Nearby page, so the Demo's sample banner
	// is drawn by the real banner script. Every other script and the order of
	// the rest are as they were.
	//
	// Amended 2026-11-27 (owner, quick 261127-03h: "we should have the comment
	// section also"): report-page.js loads right after trust.js, as on the real
	// Nearby page, so a sample report opens the real report page. The Share and
	// star scripts join the ban list: the Demo has no Share and no stars.
	// comments.js loads right after report-page.js (Task 2), as on the real
	// Nearby page, so the report page carries the sample and practice comments.
	//
	// Amended 2026-12-09 (quick 261208-wsz, owner: "yes build both"): account-menu.js loads right before app-bar.js, as on
	// the real pages, because the Demo bar draws the person menu now (My profile,
	// Exit demo). It is no longer banned here.
	//
	// Amended 2026-12-09 (quick 261208-wsz plan 03): updates.js loads right after
	// app-bar.js and before demo.js, the real pages' order, because the Demo bars
	// draw the bell now. It takes every address from the page's Demo base and the
	// bell's data-report-href, and is no longer banned here.
	//
	// Amended 2026-12-09 (quick 261209-2jt, the guided tour): demo-tour.js loads
	// immediately after demo.js, which it needs first (demo.js owns the address
	// and the step line). On the Nearby page that makes it the last script.
	want := []string{"api-base.js", "app.js", "official-banner.js", "votes.js", "visibility.js", "trust.js",
		"report-page.js", "comments.js", "report-form.js", "sheet.js", "map.js", "modal.js", "ended-cards.js", "show-menu.js", "feed.js",
		"map-tools.js", "account-menu.js", "app-bar.js", "updates.js", "demo.js", "demo-tour.js"}
	var local []string
	for _, n := range names {
		if n != "theme.js" {
			local = append(local, n)
		}
	}
	if strings.Join(local, ",") != strings.Join(want, ",") {
		t.Errorf("the Demo page loads %v, want %v in this order", local, want)
	}
	if dm13Index(names, "api-base.js") == -1 || dm13Index(names, "api-base.js") > dm13Index(names, "app.js") {
		t.Errorf("api-base.js must load before app.js: %v", names)
	}
	for _, banned := range []string{"notify.js", "queue.js", "flag.js", "mute.js",
		"position.js", "reader.js", "reliable.js", "settings-alerts.js", "slow-notice.js",
		"low.js", "welcome.js", "share.js", "stars.js"} {
		if dm13Index(names, banned) != -1 {
			t.Errorf("the Demo page must not load %s", banned)
		}
	}
	// The app_head partial registers the service worker (it loads notify.js).
	p13MustNotContain(t, "demo page", page, `template "app_head"`, "manifest", "serviceWorker")
}

// TestDemoPageHasNoAccountAndNoStorageWrites pins that the Demo page names no
// account and that the two scripts the plan adds write no browser storage.
func TestDemoPageHasNoAccountAndNoStorageWrites(t *testing.T) {
	page := p13ReadTemplate(t, "demo.html.tmpl")
	p13MustNotContain(t, "demo page", page, "data-account-id", "AccountID", ".Email")

	// Amended 2026-11-27 (owner, quick 261127-03h): the storage scan also
	// covers comments.js and report-page.js, the two real scripts the Demo page
	// now loads for the report page.
	//
	// Amended 2026-12-09 (quick 261208-wsz, owner: "yes build both"): the scan also covers account-menu.js and
	// person-reports.js, the two real scripts the Demo pages now load.
	//
	// Amended 2026-12-09 (quick 261208-wsz plan 03): the scan also covers
	// updates.js and reader.js, which the Demo pages load now.
	//
	// Amended 2026-12-09 (quick 261209-2jt): the scan also covers demo-tour.js,
	// the guided tour. A second scan below holds it to the stronger rule that it
	// sends no request of any kind and names no real API address: it only presses
	// controls that already send to the visit's own Demo base.
	for _, name := range []string{"api-base.js", "demo.js", "comments.js", "report-page.js", "account-menu.js", "person-reports.js", "updates.js", "reader.js", "demo-tour.js"} {
		code := dm13Code(p13ReadStatic(t, "static/js/"+name))
		p13MustNotContain(t, name, code, "localStorage", "sessionStorage", "indexedDB", "IndexedDB",
			"lowLastPosition", "document.cookie", "navigator.geolocation", "serviceWorker")
	}
	tour := dm13Code(p13ReadStatic(t, "static/js/demo-tour.js"))
	p13MustNotContain(t, "demo-tour.js", tour,
		"fetch(", "XMLHttpRequest", "sendBeacon", "EventSource", "WebSocket", "importScripts", "navigator.",
		"/api/", "/demo/api", "innerHTML", "outerHTML", "insertAdjacentHTML", "document.write", "eval(", "new Function",
		"history.back", "history.go", "history.pushState", "history.replaceState", "window.open", "location.")
}

// TestDemoStripCopyAndExit pins the strip's words and the Exit button, and the
// stylesheet's size, underline and corner rules for them.
func TestDemoStripCopyAndExit(t *testing.T) {
	strip := p13ReadTemplate(t, "demo_strip.html.tmpl")
	p13MustContain(t, "demo strip", strip,
		`{{define "demo_strip"}}`, `<aside class="demo-strip" role="note" aria-label="Demo">`,
		`Demo. Nothing here is real.`, `class="btn demo-strip__exit"`, `href="{{.ExitHref}}"`,
		`>Exit demo</a>`)
	// Amended 2026-10-29 by the Phase 5 review fix (WR-T07): the case that required
	// `aria-label="Exit the demo"` is reversed. A label that differs from the visible
	// words fails WCAG 2.5.3 (Label in Name) for voice control, so the accessible
	// name is now the visible text "Exit demo" and no aria-label is allowed.
	p13MustNotContain(t, "demo strip", strip, `aria-label="Exit the demo"`)
	p13MustNotContain(t, "demo strip", strip, "<button", "tel:")

	css := p13ReadStatic(t, "static/css/demo.css")
	block := dm13Rule(t, css, ".demo-strip {")
	p13MustContain(t, ".demo-strip", block, "min-height: 52px", "background: var(--color-surface)",
		"border-bottom: 2px solid var(--color-text)", "display: flex", "gap: 12px", "padding: 4px 16px",
		"align-items: center")

	exit := dm13Rule(t, css, ".demo-strip__exit {")
	p13MustContain(t, ".demo-strip__exit", exit, "min-height: 44px", "text-decoration: none")
	// Amended 2026-10-29 by the Phase 5 review fix (IN-T02): the UI-SPEC
	// Typography table sets buttons (Exit demo, Try the demo) at Body 16px, so
	// the label is 16px with the body line height, never the 14px label size.
	p13MustContain(t, ".demo-strip__exit", exit, "font-size: var(--font-size-body)", "line-height: var(--line-height-body)")
	p13MustNotContain(t, ".demo-strip__exit", exit, "--font-size-label", "--line-height-label")
	p13MustNotContain(t, "demo.css", css, "border-radius: 999", "border-radius: 50%", "border-radius: 9999", "opacity:")

	// Amended 2026-12-09 (quick 261209-2jt, the guided tour): the strip also
	// holds the Watch tour link, drawn hidden right before Exit demo. It is a link
	// because it loads a new page (the strip still bans button elements), its
	// address is the handler's constant, and it shares the Exit demo button's
	// 44px outlined look (the same rule, so it can never drift).
	p13MustContain(t, "demo strip", strip,
		`<a class="btn demo-strip__tour" href="{{.TourHref}}" hidden>Watch tour</a>`)
	if strings.Index(strip, "demo-strip__tour") > strings.Index(strip, "demo-strip__exit") {
		t.Error("Watch tour must come right before Exit demo in the strip")
	}
	head := css[:strings.Index(css, "\n.demo-strip__exit {")]
	head = head[strings.LastIndex(head, "}")+1:]
	p13MustContain(t, "the Exit demo rule's selector list", head, ".demo-strip__tour", ".demo-tour__next", ".demo-tour__stop")
	// The hidden attribute needs a rule of its own where the shared look sits on
	// the .btn base, which sets display.
	p13MustContain(t, "demo.css", css, ".demo-strip__tour[hidden]", ".demo-tour__next[hidden]")
}

// TestDemoTourBarLook pins the tour bar's stylesheet rules (quick 261209-2jt,
// 2026-12-09): the bar sits above every other layer, the ring is a steady
// outline with no animation, and the page keeps clear of the bar.
func TestDemoTourBarLook(t *testing.T) {
	css := p13ReadStatic(t, "static/css/demo.css")
	bar := dm13Rule(t, css, ".demo-tour:not([hidden]) {")
	p13MustContain(t, ".demo-tour", bar, "position: fixed", "bottom: 0", "z-index: 1300", "display: flex",
		"min-height: 52px", "background: var(--color-surface)", "border-top: 2px solid var(--color-text)",
		"env(safe-area-inset-bottom)")
	ring := dm13Rule(t, css, "html[data-demo-tour] .demo-tour-ring {")
	p13MustContain(t, "the ring", ring, "outline: 3px solid var(--color-focus-ring)", "outline-offset: -3px")
	p13MustNotContain(t, "the ring", ring, "animation", "transition")
	p13MustNotContain(t, "demo.css", css, "@keyframes", "transition:", "animation:")
	p13MustContain(t, "demo.css", css,
		"html[data-demo-tour] #toast:not([hidden])",
		"html[data-demo-tour] .modal-backdrop.post-window:not([hidden])",
		"html[data-demo-tour] body > .app-bar",
		"--demo-tour-height",
		"outline-color: Highlight")
	p13MustContain(t, "app.js", p13ReadStatic(t, "static/js/app.js"), "var LOCK_EXEMPT_IDS = ['toast', 'notice-live', 'demo-tour'];")
}

// demoTourNoRingHead is the selector of demo.css's no ring rule, as the CSS
// parser writes it (white space folded to one space).
const demoTourNoRingHead = "html[data-demo-tour] :focus-visible:not(#demo-tour *):not(.demo-tour-ring), " +
	"html[data-demo-tour-quiet] :focus-visible:not(#demo-tour *):not(.demo-tour-ring)"

// TestDemoTourLeavesNoFocusMarks pins the fix for the marks the tour left
// (owner 2026-12-09: black marks behind a pin after the tour closed a report,
// then "yes" to a tour that leaves no marks). The tour presses for the
// visitor, so while it plays nothing outside its bar draws the keyboard focus
// ring, except the tour's own ring; after a stop with focus outside the bar the
// ring stays off until the first key press. The rule is the only one in
// demo.css that names the quiet mark, it sits outside any media block, and the
// script sets the mark only from a stop that did not have focus in the bar.
func TestDemoTourLeavesNoFocusMarks(t *testing.T) {
	css := p13ReadStatic(t, "static/css/demo.css")
	found := 0
	for _, rule := range p16ParseCSS("static/css/demo.css", css) {
		if !strings.Contains(rule.Head, "data-demo-tour-quiet") {
			continue
		}
		found++
		if rule.Head != demoTourNoRingHead {
			t.Errorf("demo.css %q names the quiet mark, want only %q", rule.Head, demoTourNoRingHead)
		}
		if rule.Media != "" {
			t.Errorf("demo.css no ring rule sits in %q, want no media block (every size)", rule.Media)
		}
		if len(rule.Decls) != 1 || rule.Decls["outline"] != "none" {
			t.Errorf("demo.css no ring rule declares %v, want only outline: none", rule.Decls)
		}
	}
	if found != 1 {
		t.Errorf("demo.css has %d rules naming the quiet mark, want 1", found)
	}
	js := p13ReadStatic(t, "static/js/demo-tour.js")
	p13MustContain(t, "demo-tour.js", js,
		"var QUIET_MARK = 'data-demo-tour-quiet';",
		"root.setAttribute(QUIET_MARK, '1');",
		"window.addEventListener('keydown', endQuiet, true);",
		"document.documentElement.removeAttribute(QUIET_MARK);",
		"window.removeEventListener('keydown', endQuiet, true);")
	stop := jsFunctionBody(t, js, "stop()")
	p13MustMatch(t, "demo-tour.js stop", stop, `if \(!hadFocus\) \{\s*quietUntilKey\(root\);\s*\}\s*root\.removeAttribute\(ROOT_MARK\);`)
}

// TestDemoPageLoadsTourScriptOnce pins that the Demo Nearby page names the tour
// script exactly once (its script tag) and no template comment names the file.
func TestDemoPageLoadsTourScriptOnce(t *testing.T) {
	page := p13ReadTemplate(t, "demo.html.tmpl")
	if n := strings.Count(page, "demo-tour.js"); n != 1 {
		t.Errorf("demo.html.tmpl names demo-tour.js %d times, want exactly once (its script tag)", n)
	}
	strip := p13ReadTemplate(t, "demo_strip.html.tmpl")
	if strings.Contains(strip, "demo-tour.js") {
		t.Error("the strip template names the tour script's file")
	}
}

// TestDemoNavHidesBellGearSearch pins that the app bar draws no Search a place
// form, no real gear and no real person menu on the Demo, draws the bell (amended
// 2026-12-09, quick 261208-wsz plan 03), keeps the theme toggle, and that the
// Demo's places point at the Demo.
func TestDemoNavHidesBellGearSearch(t *testing.T) {
	bar := p13ReadTemplate(t, "app_bar.html.tmpl")
	// Amended 2026-12-09 (quick 261208-wsz plan 03, owner: "yes build both"): the
	// bell is no longer under the Demo guard. It is drawn on the Demo bars from
	// the same markup, with two Demo only branches checked below. The Search a
	// place form, the real gear and the real person menu stay under it, and the
	// moderator's back link too.
	// Amended 2026-12-09 (owner, quick 261209-kdj): the real menu the bar draws is
	// topbar_account_menu, the gear button, and it stays under the guard.
	for _, needle := range []string{`place_search.html.tmpl" .}}`, `id="mod-back"`,
		`class="app-topbar__gear"`, `template "topbar_account_menu" .`} {
		if !dm13UnderDemoGuard(t, bar, needle) {
			t.Errorf("%s is not under {{if not .Nav.Demo}}; the open blocks are %q", needle, dm13GuardsOf(t, bar, needle))
		}
	}
	if dm13UnderDemoGuard(t, bar, `id="bell-trigger"`) || dm13UnderDemoGuard(t, bar, `id="bell-list"`) || dm13UnderDemoGuard(t, bar, `id="bell-clear-confirm"`) {
		t.Error("the bell must be drawn on the Demo bars, but it sits under {{if not .Nav.Demo}}")
	}
	p13MustContain(t, "app_bar.html.tmpl", bar,
		`data-poll-interval-ms="30000"{{if .Nav.Demo}} data-report-href="{{.Nav.DemoLinks.ReportPrefix}}"{{end}}>`,
		`href="{{if .Nav.Demo}}{{.Nav.DemoLinks.Updates}}{{else}}/profile?part=updates{{end}}">See all updates</a>`)
	// The theme toggle stays on the laptop bar in the Demo.
	if dm13UnderDemoGuard(t, bar, `template "theme_toggle.html.tmpl" .`) {
		t.Error("the theme toggle must stay in the Demo, but it sits under {{if not .Nav.Demo}}")
	}

	nav, err := os.ReadFile("../internal/api/handlers/nav.go")
	if err != nil {
		t.Fatalf("reading nav.go: %v", err)
	}
	// Amended 2026-12-09 (quick 261208-wsz, owner: "yes build both"): the Demo's third place is Profile at /demo/profile; the
	// real gear and person menu stay under the guard, and its else branch draws the
	// Demo's own corner. My activity keeps its address for the Demo page.
	p13MustContain(t, "nav.go", string(nav), "func demoNavFor(", "Demo bool",
		`"/demo"`, `"/demo/alerts"`, `"/demo/activity"`, `"/demo/profile"`)
	p13MustContain(t, "app_bar.html.tmpl", bar, `{{else}}`, `{{template "demo_corner" .}}`)
	// Amended 2026-12-09 (quick 261208-wsz plan 02, owner: "yes build both"): the
	// real gear line stays under the guard above, and the Demo's corner holds its
	// own gear to the Demo Settings, under the same ShowGear condition.
	corner := p13ReadTemplate(t, "demo_bar.html.tmpl")
	p13MustContain(t, "demo_bar.html.tmpl", corner, `{{define "demo_corner"}}`, `{{if .Nav.ShowGear}}`,
		`class="app-topbar__gear" href="{{.Nav.DemoLinks.Settings}}" aria-label="Settings"`)
}

// TestApiBaseSeam pins that the three scripts that build report URLs hold no
// literal /api/reports path outside the base expression and read
// PinalertApiBase with the /api default.
func TestApiBaseSeam(t *testing.T) {
	// Amended 2026-11-27 (owner, quick 261127-03h): report-page.js, which the
	// Demo page now loads, reads the history through the same seam.
	// comments.js joins too (Task 2): every comments call goes through it, so
	// it holds no literal /api/reports or /api/comments path either.
	for _, name := range []string{"app.js", "votes.js", "ended-nearby.js", "report-page.js", "comments.js"} {
		code := dm13Code(p13ReadStatic(t, "static/js/"+name))
		p13MustContain(t, name, code, "PinalertApiBase", "'/api'")
		p13MustNotContain(t, name, code, "'/api/reports", `"/api/reports`)
		p13MustNotContain(t, name, code, "'/api/comments", `"/api/comments`)
	}
	base := p13ReadStatic(t, "static/js/api-base.js")
	p13MustContain(t, "api-base.js", base, "PinalertApiBase", "PinalertDemoPage", "data-api-base", "data-demo", "'/api'")
	// The base is checked before it is used: a path on this site only.
	p13MustMatch(t, "api-base.js", base, `/\^\\/`)

	// The app.js feed event for the banner (D-09).
	app := dm13Code(p13ReadStatic(t, "static/js/app.js"))
	p13MustContain(t, "app.js", app, "FEED_CENTRE_EVENT", "'pinalert:feed-centre'", "typeof CustomEvent")
}

// TestFixedPositionSeam pins that map.js, modal.js and votes.js read the page's
// fixed pretend position before any browser location call, and return early when
// it is there.
func TestFixedPositionSeam(t *testing.T) {
	for _, tc := range []struct {
		file, fn, call string
	}{
		{"map.js", "locateReader(onFix, onFail)", "navigator.geolocation.getCurrentPosition("},
		{"modal.js", "initLocation()", "navigator.geolocation.getCurrentPosition("},
		{"votes.js", "getVoterLocation(opts)", "navigator.geolocation.getCurrentPosition("},
	} {
		code := dm13Code(p13ReadStatic(t, "static/js/"+tc.file))
		p13MustContain(t, tc.file, code, "data-fixed-lat", "data-fixed-lon")
		body := jsFunctionBody(t, code, tc.fn)
		fixedAt := strings.Index(body, "fixedPosition()")
		callAt := strings.Index(body, tc.call)
		if fixedAt == -1 {
			t.Errorf("%s: %s does not read fixedPosition()", tc.file, tc.fn)
			continue
		}
		if callAt != -1 && fixedAt > callAt {
			t.Errorf("%s: %s reads the fixed position after the browser location call", tc.file, tc.fn)
		}
		if !strings.Contains(body[fixedAt:], "return") {
			t.Errorf("%s: %s does not return early on a fixed position", tc.file, tc.fn)
		}
	}
	// The hint that marks far reports reads the same position, so the row says
	// Too far to vote with no stored fix.
	votes := dm13Code(p13ReadStatic(t, "static/js/votes.js"))
	peek := jsFunctionBody(t, votes, "peekVoterLocation()")
	if !strings.Contains(peek, "fixedPosition()") {
		t.Error("votes.js: peekVoterLocation does not read the fixed position")
	}
}

// TestDemoMarksInFeedAndMap pins the marks (D-02, ROBUST-06, T-05-71): the Demo
// tag on every row and popup, the pin name that starts with Demo., that a Demo
// pin has no ring of its own and is the same round crowd pin, and no Flag and
// no Mute control on the Demo page.
//
// Amended 2026-10-30 by quick 261030-v5f (owner decision): the Demo pin ring is
// removed, a Demo pin looks exactly like a crowd pin.
func TestDemoMarksInFeedAndMap(t *testing.T) {
	feed := dm13Code(p13ReadStatic(t, "static/js/feed.js"))
	create := jsFunctionBody(t, feed, "createRow(id)")
	p13MustContain(t, "feed.js createRow", create, "PinalertDemoPage", "addDemoRowMarks(body)")
	marks := jsFunctionBody(t, feed, "addDemoRowMarks(body)")
	p13MustContain(t, "feed.js addDemoRowMarks", marks, "demo-tag", "'Demo'", "'Demo. '", "report-row__stateline")
	if strings.Contains(create, "PinalertFlag") || strings.Contains(create, "PinalertMute") {
		t.Error("feed.js createRow draws a Flag or Mute control")
	}

	mapJS := dm13Code(p13ReadStatic(t, "static/js/map.js"))
	badge := jsFunctionBody(t, mapJS, "buildBadgeElement(report)")
	p13MustNotContain(t, "map.js buildBadgeElement", badge, "PinalertDemoPage", "icon-badge--demo")
	p13MustNotContain(t, "map.js", mapJS, "icon-badge--demo")
	pinName := jsFunctionBody(t, mapJS, "pinName(report)")
	p13MustContain(t, "map.js pinName", pinName, "PinalertDemoPage", "'Demo. '")
	popup := jsFunctionBody(t, mapJS, "buildPopupCard(report)")
	p13MustContain(t, "map.js buildPopupCard", popup, "PinalertDemoPage", "demo-tag")
	// Flag and Mute are not drawn on the Demo page, whatever scripts loaded.
	p13MustMatch(t, "map.js mute", popup, `window\.PinalertMute\s*&&\s*!window\.PinalertDemoPage`)
	p13MustMatch(t, "map.js flag", popup, `window\.PinalertFlag\s*&&\s*!window\.PinalertDemoPage`)

	css := p13ReadStatic(t, "static/css/demo.css")
	for _, rule := range p16ParseCSS("static/css/demo.css", css) {
		if strings.Contains(rule.Head, "icon-badge") {
			t.Errorf("demo.css %q: a Demo pin has no rule of its own, it is the crowd pin", rule.Head)
		}
		for prop, value := range rule.Decls {
			// Amended 2026-12-09 (quick 261209-2jt, the guided tour): the tour's
			// ring around the control it is about to press is an outline, and
			// only its own rule (html[data-demo-tour] .demo-tour-ring, with
			// its forced colours twin) may set one. A Demo pin still has none.
			// Amended 2026-12-09 (owner: black marks behind a pin after the tour
			// closed a report, then "yes" to a tour that leaves no marks): the
			// ring rule is named whole, as its selector, so a rule that only
			// names the ring in a :not() is not let through; and the tour's no
			// ring rule may set outline to none, which draws no ring at all.
			ringRule := rule.Head == "html[data-demo-tour] .demo-tour-ring"
			noRing := rule.Head == demoTourNoRingHead && prop == "outline" && value == "none"
			if strings.HasPrefix(prop, "outline") && !ringRule && !noRing {
				t.Errorf("demo.css %q sets %s: a Demo pin has no ring", rule.Head, prop)
			}
			if strings.Contains(value, "dashed") {
				t.Errorf("demo.css %q { %s: %s }: a Demo pin has no dashed ring", rule.Head, prop, value)
			}
		}
	}
	p13MustContain(t, "demo.css", css, ".demo-tag", "forced-colors: active")
}

// TestRealPageUnchangedByDemoSeams pins that the real Nearby page holds none of
// the Demo's attributes, so the seams default to the real behaviour, and that
// the real page still loads no Demo file.
func TestRealPageUnchangedByDemoSeams(t *testing.T) {
	index := p13ReadTemplate(t, "index.html.tmpl")
	p13MustNotContain(t, "index.html.tmpl", index, "data-demo", "data-api-base", "data-fixed-lat",
		"data-fixed-lon", "api-base.js", "demo.js", "demo.css", "demo_strip")
	low := p13ReadTemplate(t, "low.html.tmpl")
	p13MustNotContain(t, "low.html.tmpl", low, "api-base.js", "data-fixed-lat")
}

// This part is plan 05-17, the Demo's practice posting (D-01, D-05, UI-SPEC 4d,
// T-05-91 to T-05-95). The rendered pages are pinned in
// internal/api/handlers/demo_practice_e2e_test.go; here the shipped source is
// read. Every helper carries the dm17 prefix.

// dm17Sentence is the toast after a practice post, word for word (UI-SPEC 4d step 2).
const dm17Sentence = "Practice report posted. Pretend neighbours will confirm it in a few seconds."

// TestDemoPracticeFlowSource pins the shape of the practice flow: the poll
// length, the toast, the announcement prefix, the event the app raises and the
// rule that the page never types a trust sentence of the server's (T-05-92).
func TestDemoPracticeFlowSource(t *testing.T) {
	demo := p13ReadStatic(t, "static/js/demo.js")
	// Amended 2026-10-29 by the Phase 5 review fix (IN-B02): the practice poll is
	// 2000 ms (it was 3000), at most half the neighbours' 4 second gap.
	// Amended 2026-12-09 (owner: no unnecessary gaps): 1000 ms, at most half the
	// neighbours' gap, which is 2 seconds now.
	p13MustContain(t, "demo.js", demo, "PRACTICE_POLL_MS = 1000", dm17Sentence, "'Practice report confirmed. '",
		"pinalert:report-posted", "Pinalert.subscribe(", "openReport(", "function onPosted(", "function watchPractice(",
		"function stopWatching(", "function announceConfirmed(", "function onEndedVisit(", "confirmed_by_people")
	// The page reads the sentences from the server's trust object and types none.
	code := dm13Code(demo)
	p13MustNotContain(t, "demo.js code", code, "Needs 1 more person", "Needs 2 people", "Confirmed by ",
		"at different spots")

	app := p13ReadStatic(t, "static/js/app.js")
	p13MustContain(t, "app.js", app, "REPORT_POSTED_EVENT = 'pinalert:report-posted'", "PinalertDemoEnded", "'visit'")
}

// TestDemoFormGuardSource pins the Demo mode of the shared report form: the Call
// 112 box and the What is happening picks sit under one Demo guard, and the
// Demo's post window has no address search, no location notice and no tel link.
func TestDemoFormGuardSource(t *testing.T) {
	form := p13ReadTemplate(t, "report_form.html.tmpl")
	for _, needle := range []string{`id="call-112-box"`, `id="happening-fields"`} {
		guarded := false
		for _, g := range dm13GuardsOf(t, form, needle) {
			if g == "{{if not .Demo}}" {
				guarded = true
			}
		}
		if !guarded {
			t.Errorf("%s in report_form.html.tmpl is not under {{if not .Demo}}", needle)
		}
	}
	demoPage := p13ReadTemplate(t, "demo.html.tmpl")
	p13MustContain(t, "demo.html.tmpl", demoPage, "data-pretend-place=", `id="near-place"`)
	p13MustNotContain(t, "demo.html.tmpl", demoPage, `id="location-search"`, `id="location-search-results"`,
		`id="location-search-status"`, `id="location-notice"`, "location-search-field", "tel:")
}

// TestReportFormToleratesNoSearch pins that the form scripts accept a window
// without the address search and the location notice (the Demo's post window),
// and that the Demo's success toast is the practice sentence.
func TestReportFormToleratesNoSearch(t *testing.T) {
	form := p13ReadStatic(t, "static/js/report-form.js")
	p13MustContain(t, "report-form.js", form, "PinalertDemoPage")
	modal := p13ReadStatic(t, "static/js/modal.js")
	p13MustMatch(t, "modal.js", modal, `if \(locationNotice\)`)
	p13MustContain(t, "modal.js", modal, "data-pretend-place")
}

// ---- Plan 05-19: the Demo's other two places and the sample banner ----------
//
// Official alerts and My activity each have their own Demo template, with the
// same shell as the real page and the Demo strip first. The helpers carry the
// dm19 prefix.

// dm19Attribution is the one sentence the Demo's Official alerts page ends with
// (UI-SPEC 1a). The real page's attribution names the issuers; the Demo's
// names none, because nothing on it is from an issuer.
const dm19Attribution = "These alerts are made up for the Demo."

// TestDemoAlertsPageMarkup pins the Demo's Official alerts page (plan 05-19,
// D-05, D-06, ROBUST-06, UI-SPEC 4b and 4c): the Demo strip first, the same
// shell the real renderer fills, the Demo's API base and pretend position on
// the page root, no account, no stored position, and the Demo attribution in
// place of the real one.
func TestDemoAlertsPageMarkup(t *testing.T) {
	page := p13ReadTemplate(t, "demo_alerts.html.tmpl")

	p13Ordered(t, page, "demo alerts page",
		`<body`, `{{template "demo_strip" .}}`, `<div class="top-chrome">`, `{{template "app_topbar" .}}`,
		`id="official-page"`, `id="official-status"`, `id="official-section"`, `id="official-list"`,
		`id="official-attribution"`, `{{template "app_bottombar" .}}`)

	root := dm13OpenTag(t, page, `id="official-page"`)
	p13MustContain(t, "#official-page", root,
		`data-demo="1"`, `data-api-base="{{.APIBase}}"`, `data-fixed-lat="{{.FixedLat}}"`, `data-fixed-lon="{{.FixedLon}}"`)

	if n := strings.Count(page, dm19Attribution); n != 1 {
		t.Errorf("demo_alerts.html.tmpl holds the Demo attribution %d times, want 1", n)
	}
	attribution := dm13OpenTag(t, page, `id="official-attribution"`)
	at := strings.Index(page, attribution) + len(attribution)
	if got := page[at : at+strings.Index(page[at:], "</p>")]; got != dm19Attribution {
		t.Errorf("#official-attribution says %q, want %q", got, dm19Attribution)
	}

	// The real page names the issuers and holds an account id and the stored
	// position script. None of that belongs to the Demo.
	p13MustNotContain(t, "demo alerts page", page,
		"data-account-id", "AccountID", ".Email", "NDMA", "SACHET", "GDACS", "position.js", `template "app_head"`,
		"manifest", "serviceWorker", "tel:", `href="/alerts"`, `href="/profile`, `href="/settings`)

	names := dm13Scripts(page)
	// Amended 2026-12-09 (quick 261208-wsz, owner: "yes build both"): account-menu.js loads before app-bar.js for the
	// person menu.
	// Amended 2026-12-09 (quick 261208-wsz plan 03): updates.js loads after app-bar.js, the bell's script.
	// Amended 2026-12-09 (quick 261209-2jt plan 03): demo-tour.js loads immediately
	// after demo.js; official-alerts.js stays after it.
	want := []string{"api-base.js", "account-menu.js", "app-bar.js", "updates.js", "demo.js", "demo-tour.js", "official-alerts.js"}
	var local []string
	for _, n := range names {
		if n != "theme.js" {
			local = append(local, n)
		}
	}
	if strings.Join(local, ",") != strings.Join(want, ",") {
		t.Errorf("the Demo alerts page loads %v, want %v in this order", local, want)
	}
	if dm13Index(names, "api-base.js") > dm13Index(names, "official-alerts.js") {
		t.Errorf("api-base.js must load before official-alerts.js: %v", names)
	}
	p13MustContain(t, "demo alerts page", page, "/static/css/official.css", "/static/css/demo.css")

	// The sentence is written by the page, and the renderer leaves it alone.
	script := dm13Code(p13ReadStatic(t, "static/js/official-alerts.js"))
	p13MustNotContain(t, "official-alerts.js code", script, "official-attribution")
}

// TestDemoBannerOnDemoPage pins the sample banner on the Demo's Nearby (plan
// 05-19, D-05, D-07, UI-SPEC 2a In the Demo): the same banner link and inner
// spans as the real page, pointing at the Demo's Official alerts for this
// visit, with the Demo tag right after the level icon, drawn by the real banner
// script, which loads after api-base.js and app.js. The tag is optional for the
// script, so the real page, which has none, keeps drawing its banner.
func TestDemoBannerOnDemoPage(t *testing.T) {
	page := p13ReadTemplate(t, "demo.html.tmpl")
	real := p13ReadTemplate(t, "index.html.tmpl")

	open := regexp.MustCompile(`<a class="alert-banner" id="alert-banner" href="\{\{\.AlertsHref\}\}" hidden>`)
	if !open.MatchString(page) {
		t.Fatal(`demo.html.tmpl has no <a class="alert-banner" id="alert-banner" href="{{.AlertsHref}}" hidden>`)
	}
	// Every id the real banner holds is in the Demo's banner, in the same order.
	var last int
	for _, id := range []string{"alert-banner-level", "alert-banner__icon", "alert-banner-demo", "alert-banner-event",
		"alert-banner__sep", "alert-banner-area", "alert-banner-more", "alert-banner-more-sr", "alert-banner__chevron"} {
		at := strings.Index(page[last:], id)
		if at == -1 {
			t.Fatalf("the Demo banner lacks %q after position %d", id, last)
		}
		last += at + len(id)
	}
	if n := strings.Count(page, "alert-banner-demo"); n != 1 {
		t.Errorf("demo.html.tmpl names alert-banner-demo %d times, want 1", n)
	}
	tag := dm13OpenTag(t, page, `id="alert-banner-demo"`)
	p13MustContain(t, "the Demo tag", tag, `class="demo-tag alert-banner__demo"`, " hidden")
	for _, id := range []string{"alert-banner-level", "alert-banner-event", "alert-banner-area", "alert-banner-more", "alert-banner-more-sr"} {
		if !strings.Contains(real, `id="`+id+`"`) {
			t.Errorf("index.html.tmpl lost #%s: the Demo copy would drift", id)
		}
	}

	// The banner sits at the top of the list pane, as on the real page.
	p13Ordered(t, page, "demo list pane", `class="pane pane--list"`, `class="sheet__handle-row"`, `id="alert-banner"`, `class="list-head"`)

	names := dm13Scripts(page)
	if n := strings.Count(page, "/static/js/official-banner.js"); n != 1 {
		t.Errorf("demo.html.tmpl loads official-banner.js %d times, want 1", n)
	}
	if i, a, b := dm13Index(names, "official-banner.js"), dm13Index(names, "api-base.js"), dm13Index(names, "app.js"); i == -1 || i < a || i < b {
		t.Errorf("official-banner.js must load after api-base.js and app.js: %v", names)
	}
	p13MustContain(t, "demo page", page, "/static/css/official.css")

	// The script finds the tag by its id and does not require it.
	script := p13ReadStatic(t, "static/js/official-banner.js")
	code := dm13Code(script)
	p13MustContain(t, "official-banner.js", code, "alert-banner-demo")
	p13MustContain(t, "official-banner.js", code, "var required = [bannerEl, levelEl, eventEl, areaEl, moreEl, moreSrEl];")
	p13MustNotContain(t, "official-banner.js", code, "innerHTML")

	// A hidden Demo tag stays hidden: the tag's own display rule must not beat
	// the hidden attribute.
	css := p13ReadStatic(t, "static/css/demo.css")
	p13MustMatch(t, "demo.css", css, `\.alert-banner__demo\[hidden\]\s*\{[^}]*display:\s*none`)
	p13MustMatch(t, "demo.css", css, `\.alert-banner__demo[^{]*\{[^}]*flex:\s*none`)
}

// TestDemoActivityPageMarkup pins the Demo's My activity page (plan 05-19, D-05,
// UI-SPEC 4c): the four parts in the real layout, each card marked Demo, the
// Demo strip first, no Updates part, no queue strip, no account, the Demo's API
// base and pretend position on the page root, and only the scripts the Demo may
// load.
func TestDemoActivityPageMarkup(t *testing.T) {
	page := p13ReadTemplate(t, "demo_activity.html.tmpl")
	real := p13ReadTemplate(t, "profile.html.tmpl")

	p13Ordered(t, page, "demo activity page",
		`<body`, `{{template "demo_strip" .}}`, `<div class="top-chrome">`, `{{template "app_topbar" .}}`,
		`class="profile-page"`, `class="activity-hub"`, `{{range .Parts}}`, `class="activity-part activity-part--{{.Key}}"`,
		`id="ended-nearby"`, `{{template "app_bottombar" .}}`)

	root := dm13OpenTag(t, page, `class="profile-page"`)
	p13MustContain(t, "main.profile-page", root,
		`data-demo="1"`, `data-visit="{{.Visit}}"`, `data-api-base="{{.APIBase}}"`, `data-fixed-lat="{{.FixedLat}}"`,
		`data-fixed-lon="{{.FixedLon}}"`, `data-part="{{.CurrentPart}}"`, `data-default-radius-km="{{.DefaultRadiusKm}}"`)

	// The real layout: the same hub row, part section, column heads, card cells
	// and empty state markup as the real page, so the same stylesheet and the
	// same scripts apply.
	for _, shape := range []string{
		`class="activity-hub__row" href="{{.Href}}" data-part-link="{{.Key}}"`,
		`class="activity-part__head"`, `class="activity-part__title"`,
		`class="activity-box"`, `class="activity-cols"`, `class="profile-report-list"`,
		`class="report-row activity-card activity-card--{{.Kind}}`, `class="activity-card__report"`,
		`class="activity-card__status"`, `class="activity-chip"`, `class="activity-card__what"`,
		`class="activity-card__when"`, `class="activity-card__distance"`,
		`class="empty-state profile-empty-state activity-empty"`, `id="ended-empty"`, `id="ended-resolved-list"`,
		`id="ended-faded-list"`, `id="ended-skeleton"`, `id="ended-error"`,
	} {
		if !strings.Contains(real, shape) {
			t.Errorf("profile.html.tmpl no longer holds %q: this check would drift", shape)
		}
		if !strings.Contains(page, shape) {
			t.Errorf("demo_activity.html.tmpl lacks the real layout piece %q", shape)
		}
	}

	// Every card is a Demo card: the tag is in the status cell, next to the chip.
	card := page[strings.Index(page, `class="report-row activity-card`):]
	card = card[:strings.Index(card, `</li>`)]
	p13MustContain(t, "a Demo activity card", card, `class="demo-tag"`, ">Demo</span>")

	// What the Demo leaves out.
	p13MustNotContain(t, "demo activity page", page,
		"data-account-id", "AccountID", ".Email", "queue-strip", ".Record",
		"profile-record", `template "app_head"`, "manifest", "serviceWorker", "tel:", `href="/profile`, `href="/alerts"`,
		`href="/settings`, "PolicyPointer", "ContactEmail", "data-resend-page", "data-review-ask", "review_ask_box")
	// Amended 2026-12-09 (quick 261208-wsz plan 03): the bans on UpdatesFailed,
	// urow, updates-rows and bell- became requirements. The Demo has the real
	// Updates part's markup (without the review box row, the moderator lines and
	// any /profile address) and its bell comes from the one app bar.
	p13MustContain(t, "demo activity page", page, "UpdatesFailed", `class="urow`, `id="updates-rows"`, `id="updates-clear"`,
		`id="updates-remove-error"`, `id="updates-empty"`, `id="updates-error"`, `class="urow__remove"`, `{{$.Nav.DemoLinks.Updates}}`)

	names := dm13Scripts(page)
	// Amended 2026-12-09 (quick 261209-2jt plan 03): demo-tour.js loads right after demo.js.
	want := []string{"api-base.js", "app.js", "votes.js", "visibility.js", "trust.js", "ended-cards.js",
		"ended-nearby.js", "activity.js", "account-menu.js", "app-bar.js", "updates.js", "demo.js", "demo-tour.js"}
	var local []string
	for _, n := range names {
		if n != "theme.js" {
			local = append(local, n)
		}
	}
	if strings.Join(local, ",") != strings.Join(want, ",") {
		t.Errorf("the Demo activity page loads %v, want %v in this order", local, want)
	}
	// Amended 2026-12-09 (quick 261208-wsz, owner: "yes build both"): account-menu.js is loaded for the person menu, so it
	// leaves this list.
	// Amended 2026-12-09 (quick 261208-wsz plan 03): updates.js leaves this list.
	for _, banned := range []string{"notify.js", "queue.js", "position.js",
		"flag.js", "mute.js", "reader.js", "settings-alerts.js"} {
		if dm13Index(names, banned) != -1 {
			t.Errorf("the Demo activity page must not load %s", banned)
		}
	}
	p13MustContain(t, "demo activity page", page, "/static/css/activity.css", "/static/css/demo.css")

	// ended-nearby.js reads the page's fixed position before any stored one.
	ended := dm13Code(p13ReadStatic(t, "static/js/ended-nearby.js"))
	p13MustContain(t, "ended-nearby.js", ended, "data-fixed-lat", "data-fixed-lon")
}

// TestDemoProfilePagesMarkup pins the Demo's own profile and its two lists
// (quick 261208-wsz, 2026-12-09, owner: "yes build both"): the real own profile
// layout without anything that acts on the real account, the exact script lists,
// and no script or form that would reach it.
func TestDemoProfilePagesMarkup(t *testing.T) {
	person := p13ReadTemplate(t, "demo_person.html.tmpl")
	real := p13ReadTemplate(t, "person.html.tmpl")
	list := p13ReadTemplate(t, "demo_people_list.html.tmpl")
	bar := p13ReadTemplate(t, "demo_bar.html.tmpl")

	p13Ordered(t, person, "demo person page",
		`<body`, `{{template "demo_strip" .}}`, `<div class="top-chrome">`, `{{template "app_topbar" .}}`,
		`id="person-page"`, `id="person-header"`, `id="person-stats"`, `id="person-reports-section"`,
		`id="report-window"`, `{{template "app_bottombar" .}}`)

	root := dm13OpenTag(t, person, `id="person-page"`)
	p13MustContain(t, "main#person-page", root,
		`data-demo="1"`, `data-visit="{{.Visit}}"`, `data-api-base="{{.APIBase}}"`,
		`data-fixed-lat="{{.FixedLat}}"`, `data-fixed-lon="{{.FixedLon}}"`, `data-self="true"`)

	// The real layout: the same header, counts, row and window pieces as the
	// real page, so the same stylesheet and person-reports.js apply.
	for _, shape := range []string{
		`id="person-disc" class="person-disc"`, `id="person-stars" class="person-stars`, `class="person-count"`,
		`id="person-tag-line" class="person-tag-line"`, `id="person-facts" class="person-facts"`,
		`class="person-report__body person-report__body--opens"`, `class="person-chip {{.ChipClass}}"`,
		`id="report-window-comments"`, `id="report-window-chip"`, `class="empty-state person-reports__state"`,
	} {
		if !strings.Contains(real, shape) {
			t.Errorf("person.html.tmpl no longer holds %q: this check would drift", shape)
		}
		if !strings.Contains(person, shape) {
			t.Errorf("demo_person.html.tmpl lacks the real layout piece %q", shape)
		}
	}

	// What the Demo leaves out, so nothing here can act on the real account.
	p13MustNotContain(t, "demo person page", person,
		"data-account-id", "AccountID", ".Email", `template "app_head"`, "manifest", "serviceWorker", "tel:",
		"person-edit", "person-more", `id="person-follow"`, "person-bell", "person-blocked", "flag_dialog",
		"comment_block_confirm", "review_ask_box", "profile_edit_windows", `href="/u/`, `href="/profile`,
		`href="/settings`, `href="/"`, `action=`, "<form")

	names := dm13Scripts(person)
	// Amended 2026-12-09 (quick 261208-wsz plan 03): updates.js, the bell's script, loads after person-reports.js.
	// Amended 2026-12-09 (quick 261209-2jt plan 03): demo-tour.js loads right after demo.js.
	want := []string{"api-base.js", "app.js", "comments.js", "account-menu.js", "app-bar.js", "person-reports.js", "updates.js", "demo.js", "demo-tour.js"}
	var local []string
	for _, n := range names {
		if n != "theme.js" {
			local = append(local, n)
		}
	}
	if strings.Join(local, ",") != strings.Join(want, ",") {
		t.Errorf("the Demo profile loads %v, want %v in this order", local, want)
	}
	for _, banned := range []string{"person.js", "position.js", "profile-edit.js", "username-check.js", "flag.js",
		"notify.js", "queue.js", "settings-alerts.js", "settings-people.js", "people-list-page.js"} {
		if dm13Index(names, banned) != -1 {
			t.Errorf("the Demo profile must not load %s", banned)
		}
	}

	// The two lists: the real shell, server drawn rows that are not links, no
	// search, no remove all and no list script.
	p13Ordered(t, list, "demo people list page",
		`<body`, `{{template "demo_strip" .}}`, `<div class="top-chrome">`, `{{template "app_topbar" .}}`,
		`id="people-page"`, `class="people-page__row"`, `{{template "app_bottombar" .}}`)
	p13MustContain(t, "demo people list", list, `class="people-page__link"`, `class="people-page__disc"`,
		`data-demo="1"`, `data-visit="{{.Visit}}"`, `data-api-base="{{.APIBase}}"`)
	p13MustNotContain(t, "demo people list", list, `<a class="people-page__link"`, "people-page__search", "remove-all",
		"people-page-more", "people-list-page.js", `template "app_head"`, "data-account-id", `href="/u/`, `action=`, "<form")
	listNames := dm13Scripts(list)
	// Amended 2026-12-09 (quick 261208-wsz plan 03): updates.js, the bell's script, loads after app-bar.js.
	// Amended 2026-12-09 (quick 261209-2jt plan 03): demo-tour.js loads right after demo.js.
	wantList := []string{"api-base.js", "account-menu.js", "app-bar.js", "updates.js", "demo.js", "demo-tour.js"}
	var listLocal []string
	for _, n := range listNames {
		if n != "theme.js" {
			listLocal = append(listLocal, n)
		}
	}
	if strings.Join(listLocal, ",") != strings.Join(wantList, ",") {
		t.Errorf("the Demo people list loads %v, want %v in this order", listLocal, wantList)
	}

	// Amended 2026-12-09 (owner: "in the demo there's 2 profile on the screen",
	// then "yeah remove that box"): the Demo has no person menu any more (it held
	// My profile, Settings and Exit demo). The corner is the gear alone, the real
	// line with only its address changed, under ShowGear, and demo.css draws it
	// on the laptop where the person button was.
	p13MustContain(t, "demo_bar.html.tmpl", bar, `{{define "demo_corner"}}`,
		`{{if .Nav.ShowGear}}`, `class="app-topbar__gear" href="{{.Nav.DemoLinks.Settings}}" aria-label="Settings"`)
	p13MustNotContain(t, "demo_bar.html.tmpl", bar, "<form", "/auth/logout", "logout-confirm", `href="/`,
		`{{define "demo_account_menu"}}`, `id="account-menu-trigger"`, `id="account-menu"`, "account-menu__item", "app-header")
	if n := strings.Count(bar, `role="menuitem"`); n != 0 {
		t.Errorf("the Demo corner holds %d menu items, want none", n)
	}
	demoCSS := p13ReadStatic(t, "static/css/demo.css")
	p13MustContain(t, "demo.css", demoCSS, "@media (min-width: 900px)", ".app-topbar__gear {")
}
