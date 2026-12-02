package web

// moderate_map_contract_test.go pins quick 261201-mmp (owner 2026-12-01 on the
// moderator screen: "i think we should add like map option on the moderator
// page. if you click the symbol all the flagged reports will be shown there",
// then "build it"): the six report lists have a map button in their head and
// History, Find a report and Ratings have none; the map box sits in the views;
// mod-map.js loads exactly the main page's map stack, only when asked; and the
// stylesheet gives the button its 44px, the map its height, and the pins their
// forced colours edge.
//
// Honest limit of this test's claim: it reads the source. The node test
// web/moderate_map_test.mjs runs the switch, the address and the pins, and a
// browser shows the map itself.

import (
	"regexp"
	"strings"
	"testing"
)

var mmpListParts = []struct{ part, slug string }{
	{"people", "people"}, {"check", "auto"}, {"comments", "comments"}, {"asks", "asks"}, {"pending", "pending"}, {"removed", "removed"},
}

// mmpSection is the template text of one part's view, from its wrapper to the
// next view.
func mmpSection(t *testing.T, tmpl, part string) string {
	t.Helper()
	start := strings.Index(tmpl, `data-mod-view-part="`+part+`"`)
	if start < 0 {
		t.Fatalf("no view for %s", part)
	}
	rest := tmpl[start+1:]
	end := strings.Index(rest, `<div class="mod-view`)
	if end < 0 {
		end = len(rest)
	}
	return rest[:end]
}

func TestModMapButtonsInTheSixListHeads(t *testing.T) {
	tmpl := p426ReadTemplate(t)
	if n := strings.Count(tmpl, "data-mod-map-toggle="); n != 6 {
		t.Errorf("data-mod-map-toggle occurs %d times, want 6", n)
	}
	for _, p := range mmpListParts {
		sec := mmpSection(t, tmpl, p.part)
		head := sec[strings.Index(sec, `<div class="mod-section__head`):strings.Index(sec, `<div class="mod-section__body">`)]
		p426WantAll(t, p.part+" head", head, `class="mod-section__head mod-section__head--map"`)
		button := findTagWindow(t, head, `data-mod-map-toggle="`+p.part+`"`)
		p426WantAll(t, p.part+" map button", button, `<button type="button"`, `class="mod-map-toggle"`,
			`aria-label="Show on the map"`, `title="Show on the map"`, " hidden>")
		p426InOrder(t, p.part+" head order", head, `id="mod-h-`+p.slug+`"`, `data-mod-map-toggle="`+p.part+`"`)
		p426WantAll(t, p.part+" map glyph", head, `<span class="auth-icon mod-map-toggle__icon mod-map-toggle__icon--map" aria-hidden="true"></span>`)
	}
	for _, part := range []string{"history", "find", "ratings"} {
		p426WantNone(t, part, mmpSection(t, tmpl, part), "mod-map-toggle", "mod-section__head--map")
	}
}

func TestModMapBoxAndScript(t *testing.T) {
	tmpl := p426ReadTemplate(t)
	box := findTagWindow(t, tmpl, `id="mod-map"`)
	p426WantAll(t, "map box", box, `class="mod-map"`, "hidden")
	p426InOrder(t, "map box place", tmpl, `id="mod-item-view"`, `id="mod-map"`, `id="mod-map-canvas"`, `id="mod-map-none"`,
		`id="mod-map-error"`, "</main>")
	p426WantAll(t, "canvas", findTagWindow(t, tmpl, `id="mod-map-canvas"`), `role="region"`, `aria-label="Map of the list"`)
	p426WantAll(t, "none line", tmpl, `<p class="mod-empty" id="mod-map-none" hidden>No places to show.</p>`)
	// No "Try again" (review, 2026-12-02): the line has no retry button; the
	// map button tries again.
	p426WantAll(t, "error line", tmpl, `<p class="inline-error" id="mod-map-error" role="alert" hidden>Couldn't load the map.</p>`)
	const v = "?v={{.AssetVersion}}"
	p426InOrder(t, "scripts", tmpl, "/static/js/trust.js"+v, "/static/js/mod-map.js"+v, "/static/js/moderate.js"+v)
	if !strings.Contains(findTagWindow(t, tmpl, "/static/js/mod-map.js"+v), " defer") {
		t.Error("mod-map.js must be deferred")
	}
	// The page itself names no map library: mod-map.js fetches them on the
	// first press.
	p426WantNone(t, "template", tmpl, "unpkg", "leaflet", "maplibre")
}

// TestModMapLoadsTheMainMapStack: every library address and SRI hash in
// mod-map.js is the main page's own, and it builds the map as map.js does.
func TestModMapLoadsTheMainMapStack(t *testing.T) {
	rawJS, err := StaticFS.ReadFile("static/js/mod-map.js")
	if err != nil {
		t.Fatalf("reading mod-map.js: %v", err)
	}
	js := stripJSComments(string(rawJS))
	index, err := TemplatesFS.ReadFile("templates/index.html.tmpl")
	if err != nil {
		t.Fatalf("reading index.html.tmpl: %v", err)
	}
	pair := regexp.MustCompile(`(?:href|src)="(https://unpkg\.com/[^"]+)"\s+integrity="(sha256-[^"]+)"`)
	found := pair.FindAllStringSubmatch(string(index), -1)
	if len(found) != 5 {
		t.Fatalf("index.html.tmpl has %d unpkg tags with integrity, want the 5 of the map stack", len(found))
	}
	for _, m := range found {
		want := "'" + m[1] + "', sri: '" + m[2] + "'"
		if !strings.Contains(js, want) {
			t.Errorf("mod-map.js lacks %s with its main page SRI %s", m[1], m[2])
		}
	}
	if n := strings.Count(js, "https://unpkg.com/"); n != 5 {
		t.Errorf("mod-map.js names unpkg %d times, want the 5 of the main page", n)
	}
	p426WantAll(t, "mod-map.js", js, "link.integrity = sheet.sri", "js.integrity = lib.sri", "crossOrigin = 'anonymous'",
		"L.map(canvas, {", "fadeAnimation: !reduced", "zoomAnimation: !reduced", "markerZoomAnimation: !reduced",
		"animate: false", "maxZoom: FIT_MAX_ZOOM", "keyboard: true", "Pinalert.setText(tip, pin.label)",
		"Pinalert.iconClass(pin.category)", "Pinalert.severityClass(pin)", "html: buildBadge(pin)")
	p426WantNone(t, "mod-map.js", js, "innerHTML", "outerHTML", "insertAdjacentHTML", "textContent", "fetch(", "flyTo", "setView(")
	body, _, ok := windowAfter(js, leafletMapAnchor, leafletMapConstructionEnd)
	if !ok {
		t.Fatal("mod-map.js has no bounded L.map( construction")
	}
	for _, opt := range []string{"maxZoom", "minZoom"} {
		if v, found := readOptionValue(body, opt); !found || v == "0" {
			t.Errorf("mod-map.js map %s = %q (present %v)", opt, v, found)
		}
	}
	// It is loaded by moderate.js's page and nowhere else, and moderate.js only
	// calls it.
	mod := p426ReadJS(t)
	p426WantAll(t, "moderate.js", mod, "window.PinalertModMap.show(", "window.PinalertModMap.focusPin(", "window.PinalertModMap.hide()")
	p426WantNone(t, "moderate.js", mod, "L.map(", "unpkg")
}

func TestModMapStylesheet(t *testing.T) {
	css := p426ReadCSS(t)
	const laptop, forced = "@media (min-width: 900px)", "@media (forced-colors: active)"
	base := parseCSSRules(p426WithoutBlock(p426WithoutBlock(css, laptop), forced))
	want := func(rules []cssRule, where, sel string, pairs ...string) {
		t.Helper()
		r, ok := p426RuleWithSelector(rules, sel)
		if !ok {
			t.Errorf("%s: no rule for %q", where, sel)
			return
		}
		d := declsOf(r.declBody)
		for i := 0; i+1 < len(pairs); i += 2 {
			if d[pairs[i]] != pairs[i+1] {
				t.Errorf("%s %s: %s = %q, want %q", where, sel, pairs[i], d[pairs[i]], pairs[i+1])
			}
		}
	}
	want(base, "base", ".mod-map-toggle:not([hidden])", "display", "flex")
	want(base, "base", ".mod-map-toggle", "width", "var(--touch-target-min)", "height", "var(--touch-target-min)",
		"border", "1px solid var(--color-border)", "border-radius", "8px")
	want(base, "base", ".mod-map-toggle__icon--map", "mask-image", `url("/static/icons/map.svg")`)
	want(base, "base", ".mod-map-toggle__icon--list", "mask-image", `url("/static/icons/list.svg")`)
	want(base, "base", ".mod-section__head > .mod-map-toggle", "grid-column", "3", "grid-row", "1")
	want(base, "base", ".mod-map:not([hidden])", "display", "block")
	want(base, "base", ".mod-map", "margin", "0 calc(-1 * var(--space-md))")
	want(base, "base", ".mod-map__canvas", "height", "70vh", "min-height", "320px")
	// The basemap is light in both themes, so the ring and the dashed edge
	// are the fixed map ink, never a theme token that turns near white in
	// dark mode (review, 2026-12-02).
	want(base, "base", ".mod-map__pin:focus-visible", "outline", "2px solid var(--color-map-ink)", "outline-offset", "5px")
	want(base, "base", ".mod-map__badge", "position", "relative", "box-sizing", "border-box")
	if mainCSS, err := StaticFS.ReadFile("static/css/main.css"); err != nil || !strings.Contains(string(mainCSS), "--color-map-ink: #1A1D21;") {
		t.Error("main.css lacks the fixed --color-map-ink token")
	}
	// The toggle's hover grey only where a pointer hovers, so no sticky grey
	// after a tap on the phone.
	hover := parseCSSRules(p426MediaBlock(css, "@media (hover: hover)"))
	want(hover, "hover", ".mod-map-toggle:hover", "background", "var(--color-surface)")
	if _, ok := p426RuleWithSelector(parseCSSRules(p426WithoutBlock(css, "@media (hover: hover)")), ".mod-map-toggle:hover"); ok {
		t.Error("moderate.css has .mod-map-toggle:hover outside the hover block")
	}
	want(base, "base", ".mod-map__count", "position", "absolute", "background", "var(--color-text)", "color", "var(--color-bg)")
	// An approximate place (quick 261201-mmp review, 2026-12-02) has a dashed
	// edge, in forced colours too.
	want(base, "base", ".mod-map__badge--approximate", "outline", "2px dashed var(--color-map-ink)")
	lap := parseCSSRules(p426MediaBlock(css, laptop))
	want(lap, "laptop", ".mod-section__head--map:not([hidden])", "display", "grid", "grid-template-columns", "minmax(0, max-content) max-content", "justify-content", "start") // Amended 2026-12-02 (owner): the button sits right after the heading
	want(lap, "laptop", ".mod-section__head--map > .mod-map-toggle", "grid-column", "2", "grid-row", "1")
	want(lap, "laptop", ".mod-map", "margin", "0")
	want(lap, "laptop", ".mod-map__canvas", "border", "1px solid var(--color-border)", "border-radius", "8px")
	fc := parseCSSRules(p426MediaBlock(css, forced))
	want(fc, "forced", ".mod-map-toggle", "border", "1px solid ButtonText")
	want(fc, "forced", ".mod-map__badge", "border", "2px solid CanvasText")
	want(fc, "forced", ".mod-map__badge--approximate", "border-style", "dashed", "outline", "2px dashed CanvasText")
	want(fc, "forced", ".mod-map__pin:focus-visible", "outline", "2px solid Highlight")
	for _, sel := range []string{".mod-map__count", ".leaflet-tooltip.mod-map__tip", ".mod-map__canvas"} {
		want(fc, "forced", sel, "border", "1px solid CanvasText")
	}
}
