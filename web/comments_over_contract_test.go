package web

// comments_over_contract_test.go pins quick 261130-nrw: on a laptop window
// under 1320px the comments column lies over the map's left part instead of
// narrowing the map, and under 1120px it starts closed when a report opens.
// The node tests (comments_resize_test.mjs, report_page_test.mjs) run the
// behaviour; this file pins the width arithmetic against the stylesheet, the
// over look and the order of the script. Helpers carry the prefix cnrw.

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Amended 2026-12-01 (quick 261201-0nu): the over the map rules key on the
// mark "true"; below 1120px the mark is "panel" (TestColumnOverThePanel).
const cnrwOver = `html[data-report-panel][data-comments-open="column"][data-comments-over="true"]`

const cnrwPanel = `html[data-report-panel][data-comments-open="column"][data-comments-over="panel"]`

// cnrwPx reads the leading whole pixel number of a value such as "520px ...".
func cnrwPx(t *testing.T, label, value string) float64 {
	t.Helper()
	m := regexp.MustCompile(`^(\d+)px`).FindStringSubmatch(strings.TrimSpace(value))
	if m == nil {
		t.Fatalf("%s: %q does not start with a pixel width", label, value)
	}
	n, _ := strconv.ParseFloat(m[1], 64)
	return n
}

// cnrwQueryWidth reads the min-width of one map.js media query constant.
func cnrwQueryWidth(t *testing.T, mapJS, name string) float64 {
	t.Helper()
	m := regexp.MustCompile(`var ` + name + ` = '\(min-width: (\d+)px\)';`).FindStringSubmatch(mapJS)
	if m == nil {
		t.Fatalf("map.js declares no %s = '(min-width: Npx)'", name)
	}
	n, _ := strconv.ParseFloat(m[1], 64)
	return n
}

// TestColumnRoomWidths checks the two widths in map.js against the panel
// width and the column clamp in report-panel.css: from the beside width the
// map keeps at least 400px next to the panel and the column, and the room
// width is the first where at least 240px of map shows beside the column.
func TestColumnRoomWidths(t *testing.T) {
	const media = "min-width: 900px"
	rules := commentRules(t, "static/css/report-panel.css")
	panel := cnrwPx(t, "the panel grid", p16Rule(t, rules, media, "html[data-report-panel] .app-shell").Decls["grid-template-columns"])
	col := p16Rule(t, rules, media, "html[data-report-panel]").Decls["--comments-col"]
	m := regexp.MustCompile(`^clamp\((\d+)px, (\d+)vw, (\d+)px\)$`).FindStringSubmatch(col)
	if m == nil {
		t.Fatalf("--comments-col is %q, want clamp(Npx, Nvw, Npx)", col)
	}
	lo, _ := strconv.ParseFloat(m[1], 64)
	vw, _ := strconv.ParseFloat(m[2], 64)
	hi, _ := strconv.ParseFloat(m[3], 64)
	column := func(w float64) float64 {
		c := vw * w / 100
		if c < lo {
			return lo
		}
		if c > hi {
			return hi
		}
		return c
	}
	shown := func(w float64) float64 { return w - panel - column(w) }

	mapJS := p13ReadStatic(t, "static/js/map.js")
	beside := cnrwQueryWidth(t, mapJS, "COLUMN_BESIDE_QUERY")
	room := cnrwQueryWidth(t, mapJS, "COLUMN_ROOM_QUERY")
	if panel != 520 {
		t.Errorf("the panel is %vpx, want 520", panel)
	}
	if got := shown(beside); got < 400 {
		t.Errorf("at %vpx the map beside the panel and the column is %vpx, want at least 400", beside, got)
	}
	if got := shown(room); got < 240 {
		t.Errorf("at %vpx the map beside the column shows %vpx, want at least 240", room, got)
	}
	if got := shown(room - 1); got >= 240 {
		t.Errorf("at %vpx the map beside the column shows %vpx; the room width should be the first with 240", room-1, got)
	}
	if room >= beside {
		t.Errorf("the room width %v must be under the beside width %v", room, beside)
	}
}

// TestColumnOverTheMapLook pins the over rules: the detail pane over the
// map's controls, the shadow, the moved zoom buttons, chips row and label,
// the wrapped credit, and the one shadow token on main.css's light root.
func TestColumnOverTheMapLook(t *testing.T) {
	const media = "min-width: 900px"
	rules := commentRules(t, "static/css/report-panel.css")
	want := map[string]map[string]string{
		cnrwOver + " .leaflet-container.report-view-host > .leaflet-detail-pane": {
			"z-index": "1040",
		},
		cnrwOver + " .leaflet-container .leaflet-detail-pane .leaflet-popup .report-comments:not([hidden])": {
			"box-shadow": "var(--shadow-column)",
		},
		cnrwOver + " .pane--map .leaflet-left": {
			"left": "var(--comments-col)",
		},
		cnrwOver + " .pane--map > .map-tools": {
			"left": "calc(var(--comments-col) + var(--space-2xl) + var(--space-md))",
		},
		// The label rises above the wrapped credit (live check, 2026-11-30).
		cnrwOver + " .pane--map > .map-label": {
			"bottom":    "calc(var(--space-md) + var(--touch-target-min))",
			"left":      "calc(var(--comments-col) + var(--space-md))",
			"max-width": "calc(100% - var(--comments-col) - var(--space-md) - var(--space-md))",
		},
		cnrwOver + " .pane--map .leaflet-bottom.leaflet-right": {
			"max-width": "max(calc(240px - var(--space-md)), calc(100% - var(--comments-col) - var(--space-md)))",
		},
	}
	for head, decls := range want {
		p16MustDecl(t, head, p16Rule(t, rules, media, head), decls)
	}

	var shadows []p16CSSRule
	for _, r := range p16AllCSS(t) {
		if _, ok := r.Decls["--shadow-column"]; ok {
			shadows = append(shadows, r)
		}
	}
	if len(shadows) != 1 {
		t.Fatalf("--shadow-column is declared %d times, want once", len(shadows))
	}
	s := shadows[0]
	if s.File != "static/css/main.css" || s.Head != ":root" || s.Media != "" {
		t.Errorf("--shadow-column is on %s %q in %q, want main.css's light :root", s.File, s.Head, s.Media)
	}
	if s.Decls["--shadow-column"] != "2px 0 12px rgb(0 0 0 / 14%)" {
		t.Errorf("--shadow-column is %q", s.Decls["--shadow-column"])
	}

	raw := p13ReadStatic(t, "static/css/report-panel.css")
	if n := strings.Count(raw, "@media"); n != 1 {
		t.Errorf("report-panel.css has %d @media, want the one min-width 900px block", n)
	}
}

// TestColumnRoomScript pins the order in map.js: the mark is set when the
// panel opens, before the report is placed in it, and cleared when it
// closes; the window is watched at 1320px; the recentre goes through
// moveBesideColumn and leaves moveTo as it was.
func TestColumnRoomScript(t *testing.T) {
	mapJS := p13CodeLines(p13ReadStatic(t, "static/js/map.js"))
	p13Ordered(t, jsFunctionBody(t, mapJS, "enterPanel(id)"), "enterPanel",
		"panelOpen = true", "syncColumnRoom()", "replaceAllPlacements()")
	p13Ordered(t, jsFunctionBody(t, mapJS, "exitPanel()"), "exitPanel",
		"panelOpen = false", "syncColumnRoom()")
	p13Ordered(t, jsFunctionBody(t, mapJS, "init()"), "init", "watchMapBox(container)", "watchColumnRoom()")
	p13MustContain(t, "watchColumnRoom", jsFunctionBody(t, mapJS, "watchColumnRoom()"),
		"window.matchMedia(COLUMN_BESIDE_QUERY)", "window.matchMedia(COLUMN_ROOM_QUERY)",
		"addEventListener('change', onColumnRoomChange)", "addListener(onColumnRoomChange)")
	// Amended 2026-12-01 (quick 261201-0nu): the mark has two values, 'true'
	// from 1120px and 'panel' below, and the window is watched at 1120px too.
	p13MustContain(t, "syncColumnRoom", jsFunctionBody(t, mapJS, "syncColumnRoom()"),
		"panelOpen", "phoneDetail()", "mediaMatches(COLUMN_BESIDE_QUERY)", "mediaMatches(COLUMN_ROOM_QUERY)",
		"'panel'", "'true'", "COLUMN_OVER_ATTRIBUTE")
	p13MustContain(t, "columnStartsOpen", jsFunctionBody(t, mapJS, "columnStartsOpen()"),
		"mediaMatches(COLUMN_ROOM_QUERY)")
	p13MustContain(t, "scheduleRecentre", jsFunctionBody(t, mapJS, "scheduleRecentre()"),
		"map.invalidateSize({ animate: false, pan: false })", "moveBesideColumn(")
	p13MustNotContain(t, "scheduleRecentre", jsFunctionBody(t, mapJS, "scheduleRecentre()"), "moveTo(")
	p13Ordered(t, jsFunctionBody(t, mapJS, "moveBesideColumn(at, zoom, host)"), "moveBesideColumn",
		"columnCover(host)", "moveTo(")
	p13MustContain(t, "columnCover", jsFunctionBody(t, mapJS, "columnCover(host)"),
		"getBoundingClientRect().right", "map.getContainer().getBoundingClientRect().left")
	p13MustNotContain(t, "moveTo", jsFunctionBody(t, mapJS, "moveTo(lat, lon, zoom)"),
		"columnCover", "moveBesideColumn")
	// Amended 2026-11-30 (quick 261130-nrw review fix): the open of the full
	// report recentres when the column starts closed, after the reopen; a
	// focused pin is moved clear of the column over the map by a capture
	// listener, at once, before Leaflet's own focus pan, and only for a
	// keyboard focus (a press focuses the pin before its click).
	p13MustContain(t, "pinKeyboardFocus", jsFunctionBody(t, mapJS, "pinKeyboardFocus(el)"), "el.matches(':focus-visible')")
	p13Ordered(t, jsFunctionBody(t, mapJS, "enterPanel(id)"), "enterPanel",
		"marker.openPopup()", "hostSwitching = false", "!opened.page.commentsOpen()", "scheduleRecentre()")
	p13Ordered(t, jsFunctionBody(t, mapJS, "init()"), "init",
		"watchColumnRoom()", "container.addEventListener('focus', onPinFocus, true)")
	p13MustContain(t, "onPinFocus", jsFunctionBody(t, mapJS, "onPinFocus(evt)"),
		"leaflet-marker-icon", "pinKeyboardFocus(el)", "getAttribute(COLUMN_OVER_ATTRIBUTE) !== 'true'", "columnCover(host)", "map.panBy([dx, dy], { animate: false })")
	// Amended 2026-12-01 (quick 261201-0nu): the pin moves only over the map.
	p13MustNotContain(t, "onPinFocus", jsFunctionBody(t, mapJS, "onPinFocus(evt)"), "hasAttribute(COLUMN_OVER_ATTRIBUTE)")

	// Task 2: the column starts closed under 1120px. map.js passes the rule
	// to every report page; report-page.js asks it in one helper, and only
	// where the column would open with the report.
	p13MustContain(t, "buildPopupCard", jsFunctionBody(t, mapJS, "buildPopupCard("),
		"columnStartsOpen: columnStartsOpen")
	page := p13CodeLines(p13ReadStatic(t, "static/js/report-page.js"))
	starts := cnrwInnerBody(t, page, "startsOpen()")
	if n := strings.Count(page, "hooksIn.columnStartsOpen"); n != strings.Count(starts, "hooksIn.columnStartsOpen") || n == 0 {
		t.Errorf("report-page.js names hooksIn.columnStartsOpen %d times; it belongs in startsOpen alone", n)
	}
	for _, name := range []string{"open()", "setHosted(on)", "setCommentsMode(next)"} {
		body := cnrwInnerBody(t, page, name)
		if !strings.Contains(body, "commentsMode === 'column' && startsOpen()") {
			t.Errorf("%s does not ask startsOpen() before the column opens with the report", name)
		}
	}
	for _, name := range []string{"openComments(reason)", "closeComments(reason)", "update(next)"} {
		if body, ok := cnrwMaybeInnerBody(page, name); ok && strings.Contains(body, "startsOpen()") {
			t.Errorf("%s asks startsOpen(); only a report opening may", name)
		}
	}
}

// cnrwInnerBody cuts one function nested one level deep (four spaces), from
// its head to its closing brace, so a pin on it cannot pass on the text of
// the functions after it.
func cnrwInnerBody(t *testing.T, text, name string) string {
	t.Helper()
	body, ok := cnrwMaybeInnerBody(text, name)
	if !ok {
		t.Fatalf("could not cut the nested function %q", name)
	}
	return body
}

// cnrwMaybeInnerBody is cnrwInnerBody without the failure.
func cnrwMaybeInnerBody(text, name string) (string, bool) {
	head := "\n    function " + name + " {"
	start := strings.Index(text, head)
	if start == -1 {
		return "", false
	}
	end := strings.Index(text[start:], "\n    }\n")
	if end == -1 {
		return "", false
	}
	return text[start : start+end+len("\n    }\n")], true
}

// TestColumnOverThePanel pins quick 261201-0nu: below 1120px the opened
// column lies over the 520px report panel, from the left edge, and the rest
// of the panel popup is hidden under it (out of the Tab order and the
// accessibility tree, its scroll place kept). The reader's open and a resize
// into that mode hand focus to the comments heading through the page's
// focusComments. Amended 2026-12-01 (quick 261201-0nu review fix): a
// moderator's link over the panel hands focus to the heading too.
func TestColumnOverThePanel(t *testing.T) {
	const media = "min-width: 900px"
	rules := commentRules(t, "static/css/report-panel.css")
	p16MustDecl(t, "the column over the panel", p16Rule(t, rules, media,
		cnrwPanel+" .leaflet-container .leaflet-detail-pane .leaflet-popup .report-comments:not([hidden])"),
		map[string]string{"left": "0", "width": "520px"})
	p16MustDecl(t, "the panel under the column", p16Rule(t, rules, media,
		cnrwPanel+" .leaflet-container .leaflet-detail-pane .leaflet-popup > :not(.report-comments)"),
		map[string]string{"visibility": "hidden"})
	raw := p13ReadStatic(t, "static/css/report-panel.css")
	if strings.Contains(raw, "visibility: visible") {
		t.Error("report-panel.css sets visibility visible; nothing under the column may show again")
	}

	mapJS := p13CodeLines(p13ReadStatic(t, "static/js/map.js"))
	p13MustContain(t, "onCommentsChange", jsFunctionBody(t, mapJS, "onCommentsChange(id, open, mode, reason)"),
		"(reason === 'reader' || reason === 'link')", "=== 'panel'", "focusComments()")
	p13MustContain(t, "onColumnRoomChange", jsFunctionBody(t, mapJS, "onColumnRoomChange()"),
		"=== 'panel'", "focusUnderColumn(", "focusComments()")
	page := p13CodeLines(p13ReadStatic(t, "static/js/report-page.js"))
	if !strings.Contains(page, "focusComments: focusComments") {
		t.Error("report-page.js does not return focusComments in the page object")
	}
	body := cnrwInnerBody(t, page, "focusComments()")
	p13MustContain(t, "focusComments", body, "commentsMode !== 'column'", "setAttribute('tabindex', '-1')", "focus({ preventScroll: true })")
}
