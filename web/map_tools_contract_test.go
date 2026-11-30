package web

// Plan 03.1-11 contract tests: the tools over the map (place search and
// category chips) and the map side support for them. Like the other contract
// files these are static inspection of the embedded bytes; nothing here needs
// a database or a server, and none can prove how a browser lays a control out
// (the width pass at 320, 360, 390 and 1280 px is the orchestrator's browser
// check). Every helper and test name carries the p31m prefix where a helper
// is needed, so a later change can add its own without a clash.

import (
	"regexp"
	"strings"
	"testing"
)

// TestPlaceSearchScript pins the map side of the place search (HIST-05, D-14):
// the map can move to a searched place and back to the reader, the popup
// reserve is measured from the tools layer, and no map move or zoom ever
// reads the list again. The script side of the same test (one request, no
// type ahead) is added with map-tools.js.
func TestPlaceSearchScript(t *testing.T) {
	mapJS := p19Code(t, "static/js/map.js")

	for _, name := range []string{"moveTo(lat, lon, zoom)", "recenterOnReader()", "getCenter()", "locateReader(onFix, onFail)", "toolsReserve()"} {
		jsFunctionBody(t, mapJS, name)
	}
	p13MustContain(t, "map.js exports", mapJS,
		"moveTo: moveTo", "recenterOnReader: recenterOnReader", "getCenter: getCenter")

	// moveTo puts the target below the tools layer: the target is shifted by
	// half the measured reserve, never a literal, and it never reads the list.
	move := jsFunctionBody(t, mapJS, "moveTo(lat, lon, zoom)")
	p13MustContain(t, "moveTo", move, "toolsReserve()", "map.project(", "map.unproject(", "map.setView(")
	p13MustNotContain(t, "moveTo", move, "fetchReports", "Pinalert.setCenter", "startPolling")

	// recenterOnReader reruns the geolocation step, stores the centre with
	// the own flag, moves the map, reads the list once and resolves { own }.
	back := jsFunctionBody(t, mapJS, "recenterOnReader()")
	p13Ordered(t, back, "recenterOnReader",
		"Pinalert.setCenter(lat, lon, own)", "moveTo(lat, lon, zoom)",
		"Pinalert.fetchReports()", "resolve({ own: own })", "locateReader(")
	p13MustContain(t, "recenterOnReader", back, "new Promise(", "Pinalert.config.fallbackLat", "Pinalert.config.fallbackLon")
	// A second polling loop would double every poll.
	p13MustNotContain(t, "recenterOnReader", back, "startPolling", "boot(")

	// getCenter wraps the longitude (the map is unbounded sideways and the
	// server refuses a longitude outside 180) and answers null with no map.
	centre := jsFunctionBody(t, mapJS, "getCenter()")
	p13MustContain(t, "getCenter", centre, "map.getCenter().wrap()", "return null", "lat:", "lon:")

	// The one geolocation step is shared by the first centring and the return.
	locate := jsFunctionBody(t, mapJS, "locateReader(onFix, onFail)")
	p13MustContain(t, "locateReader", locate,
		"navigator.geolocation", "getCurrentPosition(onFix, onFail, { timeout: 8000 })", "onFail()")
	visitor := jsFunctionBody(t, mapJS, "centerOnVisitor()")
	p13MustContain(t, "centerOnVisitor", visitor, "locateReader(")
	if n := strings.Count(mapJS, "navigator.geolocation.getCurrentPosition("); n != 1 {
		t.Errorf("map.js has %d getCurrentPosition calls, want exactly 1 (locateReader)", n)
	}

	// Dragging or zooming the map never reloads the list (D-14). The only
	// reads are the first centring and the return to the reader.
	if n := strings.Count(mapJS, "Pinalert.fetchReports()"); n != 2 {
		t.Errorf("map.js calls Pinalert.fetchReports() %d times, want 2 (the first centring and the return to the reader)", n)
	}
	for _, name := range []string{"onMapMoveEnd()", "onMapResize()"} {
		p13MustNotContain(t, name, jsFunctionBody(t, mapJS, name), "fetchReports", "setCenter(")
	}
	if strings.Contains(mapJS, "'zoomend'") || strings.Contains(mapJS, "'dragend'") {
		t.Errorf("map.js listens for zoomend or dragend, a map move must never read the list (D-14)")
	}
	if n := strings.Count(mapJS, "map.on('moveend'"); n != 1 {
		t.Errorf("map.js has %d moveend listeners, want exactly 1 (the popup keep in view pan)", n)
	}

	// The popup top reserve is the larger of the existing derivation and the
	// measured bottom of the tools layer plus one small space.
	refresh := jsFunctionBody(t, mapJS, "refreshPanPadding()")
	p13MustContain(t, "refreshPanPadding", refresh, "Math.max(top, toolsReserve())")
	reserve := jsFunctionBody(t, mapJS, "toolsReserve()")
	p13MustContain(t, "toolsReserve", reserve,
		"document.querySelector('.map-tools')", "getBoundingClientRect()", "readSpaceToken('--space-sm')", "return 0;")
	p13MustNotContain(t, "toolsReserve", reserve, "112", "104")

	// The popup distance is the store's sentence (C20, C21).
	update := jsFunctionBody(t, mapJS, "updatePopupCard(card, report)")
	p13MustContain(t, "updatePopupCard", update, "Pinalert.distanceText(report)")
	p13MustNotContain(t, "updatePopupCard", update, "Pinalert.formatDistance(", "Pinalert.feedIsAroundReader()")

	// The script side of the place search is pinned by TestPlaceSearchToolsScript.
	p31mSearchScript(t)
}

// p31mTools returns map-tools.js with whole line comments removed, so a
// comment naming a call cannot change a count.
func p31mTools(t *testing.T) string {
	t.Helper()
	return p19Code(t, "static/js/map-tools.js")
}

// p31mSearchScript pins the script side of the place search (HIST-05, D-14,
// D-16): one request, nothing sent while typing, a three letter minimum, a
// stale response guard, every string through the text sink, and the pick path
// that moves the map and reads the list once.
func p31mSearchScript(t *testing.T) {
	t.Helper()
	raw := p13ReadStatic(t, "static/js/map-tools.js")
	code := p31mTools(t)

	// Exactly one request, to the reader lane route. Both counts read the raw
	// file, comments included, so no comment may name either.
	// Amended 2026-11-30 (owner, quick 261130-w8x): the box finds people too,
	// so a second request goes to the people search; each route is named once.
	if n := strings.Count(raw, "fetch("); n != 2 {
		t.Errorf("map-tools.js has %d fetch( occurrences, want exactly 2 (places and people)", n)
	}
	if n := strings.Count(raw, "/api/people?q="); n != 1 {
		t.Errorf("map-tools.js names /api/people?q= %d times, want exactly 1", n)
	}
	if n := strings.Count(raw, "/api/geocode/place"); n != 1 {
		t.Errorf("map-tools.js names /api/geocode/place %d times, want exactly 1", n)
	}
	// The request's controller comes from the shared time limit of app.js,
	// never from a construction of its own.
	if n := strings.Count(code, "new AbortController("); n != 0 {
		t.Errorf("map-tools.js has %d AbortController constructions, want 0 (the limit's controller is used)", n)
	}
	if n := strings.Count(code, "var SEARCH_TIMEOUT_MS = 8000;"); n != 1 {
		t.Errorf("map-tools.js declares SEARCH_TIMEOUT_MS = 8000 %d times, want 1", n)
	}

	// Since quick 261016-sfu a newer search ends the older one (abortSearch)
	// instead of being ignored while the older one is out. The request and its
	// body read race the page's own 8 second limit, so a search whose aborted
	// request never ends (WebKit) still fails at the limit
	// (web/place_search_typing_test.mjs runs it).
	search := jsFunctionBody(t, code, "search(query, typed)")
	p13MustContain(t, "search", search,
		"encodeURIComponent(q)", "PinalertMap.getCenter()", "'&lat='", "'&lon='",
		"Array.from(q).length < MIN_QUERY_RUNES", "mySeq !== searchSeq",
		"var limit = Pinalert.requestTimeout(SEARCH_TIMEOUT_MS, ", "controller = limit.controller;",
		"Promise.race([fetch(url, { signal: limit.signal }), limit.expired])",
		"Promise.race([res.json(), limit.expired]).catch(function () {")
	p13Ordered(t, search, "search",
		"Array.from(q).length < MIN_QUERY_RUNES", "abortSearch();", "inFlight = true;", "fetch(")

	// The three letter minimum, the status words (C27 to C32) and the ellipsis
	// written as an escape, the style app.js uses.
	p13MustContain(t, "map-tools.js", code,
		"var MIN_QUERY_RUNES = 3;",
		"'Type at least 3 letters.'",
		"'Searching\\u2026'",
		"'No matches found. Try a nearby town or landmark.'",
		"'Search unavailable. Try again in a moment.'",
		"'Too many searches. Wait a few seconds and try again.'",
		"' results.'", "'1 result.'",
		"var MAX_RESULTS = 5;", "var RESULT_NAME_MAX = 32;", "var RESULT_ZOOM = 15;")
	// Amended 2026-10-23 by plan 04-32 (owner): RESULT_ZOOM moved from 13 to 15,
	// street level, so a picked place is shown close up and not zoomed out.
	// The nothing near line joins the status words.
	p13MustContain(t, "map-tools.js", code, "var NEAR_MIN_ZOOM = 8;",
		"'No place by that name near you. Try another name.'")

	// Type ahead (quick 261016-sfu): the box is read on submit and after a
	// typing pause, pinned by TestPlaceSearchSuggestsWhileTyping. No other key
	// listener sends anything.
	p13MustNotContain(t, "map-tools.js", code,
		"addEventListener('keyup'", "addEventListener('keypress'")
	p13MustContain(t, "map-tools.js", code, "addEventListener('submit'", "evt.preventDefault()")

	// An aborted request is not an error line, and a late answer is dropped.
	p13MustContain(t, "map-tools.js", code, "'AbortError'", "controller.abort()")
	// Every dismissal cancels the request in flight (Escape and a press outside
	// the search), so a late answer never reopens the list (T-31-53).
	//
	// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-11, D-04):
	// the Close button of the old phone row is gone with the collapsed state
	// (the field in the top bar is always drawn), so its dismissal is no longer
	// listed. The Phase 3.1 and Phase 4 hands-on tests are walked on this layout
	// after Phase 3.4 is built.
	for _, dismissal := range []string{
		"if (!resultsEl.hidden || !statusEl.hidden) {\n      abortSearch();\n      closeResults();",
		"!formEl.contains(evt.target)) {\n        abortSearch();\n        closeResults();",
	} {
		if !strings.Contains(code, dismissal) {
			t.Errorf("map-tools.js lacks a dismissal that cancels the request in flight: %q", dismissal)
		}
	}

	// A refusal or a failure shows the server's sentence or the fixed one.
	p13MustContain(t, "map-tools.js", code, "body.error.message", "MESSAGE_UNAVAILABLE")

	// Every string reaches the page through the text sink, and no markup
	// parsing sink exists (T-31-49).
	if n := strings.Count(code, "Pinalert.setText("); n < 6 {
		t.Errorf("map-tools.js calls Pinalert.setText( %d times, want at least 6", n)
	}
	for _, sink := range []string{"innerHTML", "outerHTML", "insertAdjacentHTML", "document.write", "createContextualFragment"} {
		if strings.Contains(code, sink) {
			t.Errorf("map-tools.js holds the markup parsing sink %q (T-31-49)", sink)
		}
	}
	for _, m := range regexp.MustCompile(`\.textContent\s*=\s*([^;]*);`).FindAllStringSubmatch(code, -1) {
		if strings.TrimSpace(m[1]) != "''" {
			t.Errorf("map-tools.js assigns textContent %q, only the empty string is allowed (use Pinalert.setText)", m[1])
		}
	}

	// A result is at most five buttons; the name is cut and the full name is
	// a second line.
	// Amended 2026-10-23 by plan 04-32 (owner): renderResults takes a third argument,
	// near, so its signature is located with it.
	render := jsFunctionBody(t, code, "renderResults(list, matched, near)")
	p13MustContain(t, "renderResults", render,
		"MAX_RESULTS", "document.createElement('button')", "'map-search__result'",
		"map-search__result-name", "map-search__result-full", "cutName(")

	// A pick: the centre is marked as not the reader's, the place is stored,
	// the map moves to it at zoom 15 (amended 2026-10-23 by plan 04-32,
	// owner: it was 13), the place mark is drawn there and the list is read once. No second
	// network call and no write to the address.
	// Amended 2026-10-23 by plan 04-32 (owner): setPlaceMark joins the order.
	pick := jsFunctionBody(t, code, "pickResult(i)")
	p13Ordered(t, pick, "pickResult",
		"Pinalert.setCenter(pick.lat, pick.lon, false);",
		"Pinalert.setPlace(",
		"PinalertMap.moveTo(pick.lat, pick.lon, RESULT_ZOOM);",
		"PinalertMap.setPlaceMark(pick.lat, pick.lon);",
		"Pinalert.fetchReports();",
		"closeResults();")
	p13MustContain(t, "pickResult", pick, "focusSearch()")

	// Dismissal: Escape closes the results and nothing else.
	//
	// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-11, D-04):
	// there is no expanded phone row to close, so the phone query the script
	// held is gone and Escape closes the results only. The Phase 3.1 and Phase
	// 4 hands-on tests are walked on this layout after Phase 3.4 is built.
	p13MustContain(t, "map-tools.js", code, "evt.key !== 'Escape'")
	p13MustNotContain(t, "map-tools.js", code, "matchMedia", "899.98")
	closeBody := jsFunctionBody(t, code, "closeResults()")
	p13MustContain(t, "closeResults", closeBody, "resultsEl.hidden = true", "lastResults = []")

	// Nothing about the reader's area outlives the visit (D-18, T-31-52).
	// Amended 2026-11-30 (owner, quick 261130-w8x): choosing a person opens
	// their profile, the one use of window.location, which carries a username
	// and never a place.
	const openProfile = "window.location.assign('/u/' + encodeURIComponent(person.username));"
	if n := strings.Count(code, openProfile); n != 1 {
		t.Errorf("map-tools.js opens a profile %d times, want exactly 1", n)
	}
	noProfile := strings.Replace(code, openProfile, "", 1)
	for _, sink := range []string{"localStorage", "history.", "window.location", "URLSearchParams", "document.cookie"} {
		if strings.Contains(noProfile, sink) {
			t.Errorf("map-tools.js touches %q, the place and the chip are never stored or written to the address", sink)
		}
	}
	// Amended 2026-10-17 by Phase 3.4 plan 10 (D-27): sessionStorage was banned
	// outright. The first-time flow ends by leaving one session flag that holds
	// no place and no position, and map-tools.js takes it once to focus the
	// search. So sessionStorage is allowed only to read and remove that one key,
	// never to write: two uses, getItem and removeItem of FOCUS_SEARCH_KEY.
	if n := strings.Count(code, "sessionStorage"); n != 2 {
		t.Errorf("map-tools.js touches sessionStorage %d times, want exactly 2 (getItem and removeItem of the focus flag)", n)
	}
	p13MustContain(t, "map-tools.js focus flag", code,
		"var FOCUS_SEARCH_KEY = 'pinalert.focusSearch';",
		"window.sessionStorage.getItem(FOCUS_SEARCH_KEY)",
		"window.sessionStorage.removeItem(FOCUS_SEARCH_KEY)",
		"focusAfterFirstTimeFlow();")
	p13MustNotContain(t, "map-tools.js focus flag", code, "sessionStorage.setItem")

	p13MustContain(t, "map-tools.js exports", code,
		"window.PinalertMapTools = (function () {",
		"init: init", "search: search", "pickResult: pickResult", "closeResults: closeResults",
		"renderChips: renderChips", "renderPlaceLine: renderPlaceLine", "renderFilterLine: renderFilterLine")

	// app.js keeps exactly two network calls and feed.js none.
	if n := strings.Count(p13ReadStatic(t, "static/js/app.js"), "fetch("); n != 2 {
		t.Errorf("app.js has %d fetch( occurrences, want 2", n)
	}
	if n := strings.Count(p13ReadStatic(t, "static/js/feed.js"), "fetch("); n != 0 {
		t.Errorf("feed.js has %d fetch( occurrences, want 0", n)
	}
}

// TestMapChips pins the five category chips and the two context lines
// (HIST-06, D-17, D-18, C33 to C38).
//
// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-24a, D-13,
// D-14): the Rescue chip is a Traffic chip (Rescue needed is no longer a
// category people can post), in the same third place, and CHIP_LABELS names
// traffic in place of rescue_needed. The Phase 3.1 and Phase 4 hands-on tests
// are walked on this layout after Phase 3.4 is built.
func TestMapChips(t *testing.T) {
	code := p31mTools(t)
	tmpl := p13ReadTemplate(t, "index.html.tmpl")

	// Five buttons in the drawn order, All pressed by default, the other four
	// carrying the four chip categories.
	chips := regexp.MustCompile(`<button type="button" class="map-chip" data-category="([a-z_]*)" aria-pressed="(true|false)">([A-Za-z]+)</button>`)
	found := chips.FindAllStringSubmatch(tmpl, -1)
	want := [][3]string{
		{"", "true", "All"}, {"flood", "false", "Flood"}, {"traffic", "false", "Traffic"},
		{"shelter_open", "false", "Shelter"}, {"power_outage", "false", "Power"},
	}
	if len(found) != len(want) {
		t.Fatalf("template holds %d chip buttons, want %d", len(found), len(want))
	}
	for i, w := range want {
		if found[i][1] != w[0] || found[i][2] != w[1] || found[i][3] != w[2] {
			t.Errorf("chip %d is %v, want slug %q pressed %q word %q", i, found[i][1:], w[0], w[1], w[2])
		}
	}
	if strings.Contains(strings.ToLower(tmpl), "severity filter") {
		t.Errorf("template names a severity filter, there is none (D-17)")
	}

	// The chip words come from the store's table, so the line and the chips
	// cannot disagree.
	app := p13ReadStatic(t, "static/js/app.js")
	for _, slug := range []string{"flood", "traffic", "shelter_open", "power_outage"} {
		if !strings.Contains(app, slug+": '") {
			t.Errorf("app.js CHIP_LABELS lacks %q", slug)
		}
	}

	tap := jsFunctionBody(t, code, "onChipPress(evt)")
	p13Ordered(t, tap, "onChipPress",
		"Pinalert.CHIP_LABELS", "Pinalert.setCategory(", "renderChips(Pinalert.state)", "Pinalert.fetchReports()")
	p13MustContain(t, "onChipPress", tap, "=== Pinalert.state.category", "''")

	render := jsFunctionBody(t, code, "renderChips(state)")
	p13MustContain(t, "renderChips", render, "setAttribute('aria-pressed'", "state.category")

	// Rendered from the store on every notification, so the filter empty
	// block's Clear filter resets the chips too.
	p13MustContain(t, "map-tools.js", code,
		"Pinalert.subscribe(", "renderChips(state)", "renderPlaceLine(state)", "renderFilterLine(state)",
		"document.getElementById('filter-empty-clear')")

	// The two lines.
	place := jsFunctionBody(t, code, "renderPlaceLine(state)")
	p13MustContain(t, "renderPlaceLine", place,
		"'Showing reports near '", "'Back to my location'", "state.place", "locationLost", "MESSAGE_LOCATION_LOST")
	p13MustContain(t, "map-tools.js", code,
		"var MESSAGE_LOCATION_LOST = \"Your location isn't available. Showing the default area.\";")
	// Test change on purpose (03.1 review fix IN-07): the order was pinned as
	// "Pinalert.clearPlace()", "PinalertMap.recenterOnReader()", "locationLost = !".
	// The place now stays until the position (or the default area) arrives,
	// so recenterOnReader drops it in the same step as the centre, and the
	// press itself no longer clears it.
	back := jsFunctionBody(t, code, "onBackPress()")
	p13Ordered(t, back, "onBackPress", "PinalertMap.recenterOnReader()", "locationLost = !")
	p13MustNotContain(t, "onBackPress", back, "Pinalert.clearPlace()")
	recenter := jsFunctionBody(t, p19Code(t, "static/js/map.js"), "recenterOnReader()")
	p13Ordered(t, recenter, "recenterOnReader",
		"Pinalert.clearPlace();", "Pinalert.setCenter(lat, lon, own);", "Pinalert.fetchReports();", "resolve({ own: own });")
	filter := jsFunctionBody(t, code, "renderFilterLine(state)")
	p13MustContain(t, "renderFilterLine", filter,
		"'Filtered by '", "Pinalert.CHIP_LABELS", "'Clear'", "'Clear filter'", "state.category")

	// No severity filter, no rescue or critical special case.
	p13MustNotContain(t, "map-tools.js", strings.ToLower(code), "severity", "critical")
}

// TestMapToolsMarkup pins the tools layer in the template (D-26): the layer
// before the map inside the map pane, the search form with its accessible
// names, the chips, the hidden map label and the script order.
//
// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-11, D-04):
// the search form moved out of the layer into place_search.html.tmpl, which
// the top bar includes on Nearby only, so the layer holds the chips alone and
// the form's pins read that partial. The accessible name and the placeholder
// are Search a place, and the open and close controls are gone. The Phase 3.1
// and Phase 4 hands-on tests are walked on this layout after Phase 3.4 is
// built.
func TestMapToolsMarkup(t *testing.T) {
	tmpl := p13ReadTemplate(t, "index.html.tmpl")

	p13Ordered(t, tmpl, "index.html.tmpl",
		`<section class="pane pane--map">`, `class="map-tools"`, `class="map-chips"`, `id="map"`,
		// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-10):
		// the floating report button (id fab-report) that followed the map
		// label is gone; the pane now ends with the map label. The Phase 3.1
		// and Phase 4 hands-on tests are walked on this layout after Phase 3.4
		// is built.
		//
		// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-16,
		// D-17): the list pane is the phone list sheet and now carries
		// id="report-sheet" (with role, name and data-snap) on its opening tag,
		// so the pin is the opening of the tag. The Phase 3.1 and Phase 4
		// hands-on tests are walked on this layout after Phase 3.4 is built.
		`id="map-label"`, `<section class="pane pane--list" id="report-sheet"`)
	if strings.Contains(tmpl, `id="fab-report"`) {
		t.Errorf("index.html.tmpl still holds the retired floating report button")
	}

	for _, want := range []string{`aria-label="Filter by category"`, `role="group"`} {
		if !strings.Contains(tmpl, want) {
			t.Errorf("index.html.tmpl lacks %s in the tools layer", want)
		}
	}
	// The page holds no search form of its own: the top bar includes it.
	for _, banned := range []string{`id="map-search`, `<form class="map-search`, `Search for a place`, `Close search`} {
		if strings.Contains(tmpl, banned) {
			t.Errorf("index.html.tmpl still holds %q; the search is the top bar partial", banned)
		}
	}
	// The map label is hidden until plan 13 fills it.
	if !strings.Contains(tmpl, `<p class="map-label" id="map-label" hidden></p>`) {
		t.Errorf("index.html.tmpl lacks the hidden map label paragraph")
	}

	// The partial: the field, its accessible names, the status line and the
	// results panel, with the one submit button.
	search := p13ReadTemplate(t, "place_search.html.tmpl")
	for _, want := range []string{
		`<form class="map-search place-search" role="search" id="map-search">`,
		`type="search"`, `autocomplete="off"`, `autocapitalize="off"`, `spellcheck="false"`,
		`enterkeyhint="search"`, `maxlength="200"`, `name="place"`, `id="map-search-input"`,
		// Amended 2026-11-30 (owner, quick 261130-w8x): the box finds people
		// too, and is a combobox over its results listbox.
		`placeholder="Search places or people"`, `aria-label="Search places or people"`,
		`role="combobox"`, `aria-autocomplete="list"`, `aria-expanded="false"`,
		`aria-controls="map-search-results"`, `role="listbox"`,
		`id="map-search-submit"`, `id="map-search-status"`, `id="map-search-results"`,
		`role="status" aria-live="polite"`,
	} {
		if !strings.Contains(search, want) {
			t.Errorf("place_search.html.tmpl lacks %s", want)
		}
	}
	if n := strings.Count(search, `aria-label="Search places or people"`); n != 2 {
		t.Errorf("place_search.html.tmpl names Search places or people %d times, want 2 (the field and the submit button)", n)
	}
	// Every button inside the form is the one submit, so no press submits by
	// accident and no extra control exists.
	form := search[strings.Index(search, `<form`):]
	form = form[:strings.Index(form, `</form>`)]
	buttons := regexp.MustCompile(`<button[^>]*>`).FindAllString(form, -1)
	if len(buttons) != 1 || !strings.Contains(buttons[0], `type="submit"`) || !strings.Contains(buttons[0], `id="map-search-submit"`) {
		t.Errorf("the search form holds buttons %v, want only the one submit", buttons)
	}

	// map-tools.js loads deferred after map.js and feed.js.
	tag := `<script src="/static/js/map-tools.js?v={{.AssetVersion}}" defer></script>`
	if n := strings.Count(tmpl, tag); n != 1 {
		t.Fatalf("index.html.tmpl holds the map-tools.js tag %d times, want 1", n)
	}
	p13Ordered(t, tmpl, "script order",
		`/static/js/map.js?v=`, `/static/js/feed.js?v=`, `/static/js/map-tools.js?v=`)
}

// p31mRules returns every rule of one stylesheet that has head as one whole
// part of its selector list, in source order.
func p31mRules(t *testing.T, file, head string) []p16CSSRule {
	t.Helper()
	var out []p16CSSRule
	for _, r := range p16ParseCSS(file, p16ReadStatic(t, file)) {
		for _, part := range p16HeadParts(r.Head) {
			if part == head {
				out = append(out, r)
				break
			}
		}
	}
	return out
}

// p31mRule returns the effective declarations of one selector in one media
// prelude (empty means top level): every rule that lists the selector as a
// whole part of its head, later declarations winning, as the cascade does for
// rules of equal weight. It fails when no rule matches.
func p31mRule(t *testing.T, file, media, head string) p16CSSRule {
	t.Helper()
	merged := p16CSSRule{File: file, Media: media, Head: head, Decls: map[string]string{}}
	matched := false
	for _, r := range p31mRules(t, file, head) {
		if r.Media != media {
			continue
		}
		matched = true
		for prop, value := range r.Decls {
			merged.Decls[prop] = value
		}
	}
	if !matched {
		t.Fatalf("%s: no rule with head %q in media %q", file, head, media)
	}
	return merged
}

// TestMapToolsCSS pins the declared geometry and look of the tools layer
// (D-26, UI-SPEC "The map pane, over the map", Surfaces 4 and 5). The tokens
// are the scale; the allowed new literals are 320px (the cap of the laptop
// search box) and 1005 (the results list), both from UI-SPEC Spacing. No
// allow list of dimension literals exists in this package, so none was added.
func TestMapToolsCSS(t *testing.T) {
	const feed = "static/css/feed.css"
	const phone = "static/css/phone.css"
	const phoneMedia = "@media (max-width: 899.98px)"

	// The layer: absolute inside the map pane, ignoring presses of its own,
	// left of the layer clears Leaflet's zoom control. It declares no z index
	// itself: a z indexed layer would be one stacking context and would hold
	// the results list under the add button that comes later in the page.
	// Each control carries 1000 and the results list 1005 (UI-SPEC).
	layer := p31mRule(t, feed, "", ".map-tools")
	p16MustDecl(t, ".map-tools", layer, map[string]string{
		"position": "absolute",
		"top":      "0",
		// Amended 2026-10-17 by Phase 3.4 plan 29 (visual audit finding 20): the
		// zoom buttons are 44px wide now, so the chips start 64px in, which
		// keeps 8px between the zoom control and the first chip.
		"left":           "calc(var(--space-2xl) + var(--space-md))",
		"right":          "var(--space-md)",
		"height":         "var(--map-tools-height)",
		"pointer-events": "none",
	})
	if _, has := layer.Decls["z-index"]; has {
		t.Errorf(".map-tools declares a z index; the layer must not be a stacking context")
	}

	// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-11, D-04):
	// the layer holds the chips only, on one row at the top, and the search box
	// pins read the top bar field in app-bar.css (a 260px field that gives width
	// back first, a 44px bordered box with an 8px corner, the magnifier as a 44
	// by 44 submit). The Phase 3.1 and Phase 4 hands-on tests are walked on this
	// layout after Phase 3.4 is built.
	const appBar = "static/css/app-bar.css"
	p16MustDecl(t, ".map-chips", p31mRule(t, feed, "", ".map-chips"), map[string]string{
		"position":              "absolute",
		"z-index":               "1000",
		"pointer-events":        "none",
		"top":                   "var(--space-sm)",
		"overflow-x":            "auto",
		"overscroll-behavior-x": "contain",
	})
	p16MustDecl(t, "top bar search form", p31mRule(t, appBar, "", ".app-topbar > .map-search"), map[string]string{
		"position": "relative", "flex": "0 1 260px", "min-width": "0",
	})
	// Amended 2026-10-17 (visual audit): the field edge is the muted text colour, 4.8 to 1.
	p16MustDecl(t, ".map-search__field", p31mRule(t, appBar, "", ".map-search__field"), map[string]string{
		"min-height":    "var(--touch-target-min)",
		"border":        "1px solid var(--color-text-muted)",
		"border-radius": "8px",
		"background":    "var(--color-bg)",
	})
	p16MustDecl(t, ".map-search__input", p31mRule(t, appBar, "", ".map-search__input"), map[string]string{
		"min-height": "var(--touch-target-min)",
		"min-width":  "0",
		"border":     "0",
		"color":      "var(--color-text)",
		"font-size":  "var(--font-size-body)",
	})
	// The magnifier is the submit button, 44 by 44.
	submit := p31mRule(t, appBar, "", ".map-search__submit")
	for _, prop := range []string{"width", "min-width", "height", "min-height"} {
		if got := submit.Decls[prop]; got != "var(--touch-target-min)" {
			t.Errorf(".map-search__submit %s is %q, want the touch target token (44 by 44)", prop, got)
		}
	}

	// Every control of the layer is at least the touch target and has the 8px
	// corner.
	for _, head := range []string{".map-chip", ".map-search__result"} {
		r := p31mRule(t, feed, "", head)
		if got := r.Decls["min-height"]; got != "var(--touch-target-min)" {
			t.Errorf("%s min-height is %q, want the touch target token", head, got)
		}
		if head != ".map-search__result" {
			if got := r.Decls["border-radius"]; got != "8px" {
				t.Errorf("%s border-radius is %q, want 8px (no pill)", head, got)
			}
		}
	}

	// A chip at rest and a pressed chip. The ring is inset so the scroller does
	// not clip it.
	//
	// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-04): the
	// pressed chip was the inverted dark fill (--color-text with --color-bg
	// text); it is now the soft grey fill, --color-surface with --color-text
	// text and weight 600, and TestChosenChipSoftFill pins the rest. The Phase
	// 3.1 and Phase 4 hands-on tests are walked on this layout after Phase 3.4
	// is built.
	chip := p31mRule(t, feed, "", ".map-chip")
	p16MustDecl(t, ".map-chip", chip, map[string]string{
		"padding": "0 var(--space-md)", "background": "var(--color-bg)", "color": "var(--color-text)",
		"font-size": "var(--font-size-label)", "pointer-events": "auto",
	})
	on := p31mRule(t, feed, "", `.map-chip[aria-pressed="true"]`)
	p16MustDecl(t, "pressed chip", on, map[string]string{
		"background": "var(--color-surface)", "color": "var(--color-text)", "font-weight": "var(--font-weight-semibold)",
	})
	p16MustDecl(t, "chip focus", p31mRule(t, feed, "", ".map-chip:focus-visible"),
		map[string]string{"outline-offset": "-2px"})
	forced := p31mRule(t, feed, "@media (forced-colors: active)", `.map-chip[aria-pressed="true"]`)
	p16MustDecl(t, "forced colours chip", forced, map[string]string{"border": "2px solid CanvasText"})

	// The results list and its status line hang from the field in the top bar:
	// 320px wide with the menu shadow on a laptop, z-index 1030 inside the sticky
	// top chrome (1050), which puts them above the list sheet (1020) and under
	// the report detail sheet (1080).
	for _, head := range []string{".map-search__results", ".map-search__status:not(.visually-hidden)"} {
		r := p31mRule(t, feed, "", head)
		p16MustDecl(t, head, r, map[string]string{
			"z-index": "1030", "pointer-events": "auto", "width": "320px", "box-shadow": "var(--shadow-menu)",
		})
	}
	if chrome := p31mRule(t, "static/css/chrome.css", "", ".top-chrome"); chrome.Decls["z-index"] != "1050" {
		t.Errorf(".top-chrome z-index is %q, want 1050 (the results panel's local 1030 is above the sheet through it)", chrome.Decls["z-index"])
	}

	// The map label: not interactive, bottom left.
	label := p31mRule(t, feed, "", ".map-label")
	p16MustDecl(t, ".map-label", label, map[string]string{
		"position": "absolute", "left": "var(--space-md)", "bottom": "var(--space-md)",
		"background": "var(--color-bg)", "border": "1px solid var(--color-border)", "border-radius": "8px",
		"font-size": "var(--font-size-label)", "font-weight": "var(--font-weight-semibold)",
		"pointer-events": "none",
	})

	// The two context lines wrap and keep the touch target height.
	for _, head := range []string{".place-line", ".filter-line"} {
		p16MustDecl(t, head, p31mRule(t, feed, "", head), map[string]string{
			"display": "flex", "flex-wrap": "wrap", "min-height": "var(--touch-target-min)",
			"font-size": "var(--font-size-label)",
		})
	}

	// The tools height token: one row (8px, 44px, 8px) on both sizes (amended 2026-10-16 by Phase 3.4, D-11: the search left the layer).
	main := p31mRule(t, "static/css/main.css", "@media (min-width: 900px)", ".app-shell > .pane--map")
	if got := p19NoSpace(main.Decls["--map-tools-height"]); got !=
		p19NoSpace("calc(var(--space-sm) + var(--touch-target-min) + var(--space-sm))") {
		t.Errorf("laptop --map-tools-height is %q", main.Decls["--map-tools-height"])
	}
	// Amended 2026-10-17 by Phase 3.4 plan 20 (UI-SPEC 2a, D-17): the laptop list pane is 420px on the left and the map takes the rest.
	p16MustDecl(t, "laptop map pane", main, map[string]string{"grid-column": "2", "grid-row": "1"})
	narrow := p31mRule(t, phone, phoneMedia, ".app-shell > .pane--map")
	if got := p19NoSpace(narrow.Decls["--map-tools-height"]); got !=
		p19NoSpace("calc(var(--space-sm) + var(--touch-target-min) + var(--space-sm))") {
		t.Errorf("phone --map-tools-height is %q", narrow.Decls["--map-tools-height"])
	}

	// The phone: one row whose right inset clears the account button's 44px
	// slot. Review finding WR-W01 (Phase 4): the open search row used to take
	// the full width, and its Close button then sat under the account button,
	// which stays on phones. The open row now keeps the collapsed inset, so
	// no phone rule for the open state moves its right edge
	// (TestPhoneKeepsTheAccountTriggerAndDropsTheThemeToggle pins that).
	layerNarrow := p31mRule(t, phone, phoneMedia, ".pane--map > .map-tools")
	// Amended 2026-10-17 by Phase 3.4 plan 29 (visual audit finding 17): the
	// theme toggle that needed this inset left the phone long ago and the
	// account button lives in the top bar, so the chip row runs to the screen
	// edge and a chip that does not fit is cut by the screen, not mid map.
	p16MustDecl(t, "phone layer", layerNarrow, map[string]string{
		"right": "0",
	})
	// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-11, D-04):
	// the chips sit at the left of the layer with no open button before them (the
	// base rule's top is the one row), and the results hang from the top bar
	// itself: absolute against the bar, full width less 16px at each side, under
	// the bar by the small space (the base rule's 100% plus the small space),
	// scrolling inside and stopping above the bottom bar. The earlier amendments
	// (D-10, D-29, D-30, D-31) about the bar token read by the old fixed top
	// went with that rule. The Phase 3.1 and Phase 4 hands-on tests are walked on
	// this layout after Phase 3.4 is built.
	for _, r := range p16ParseCSS(phone, p16ReadStatic(t, phone)) {
		if strings.Contains(r.Head, ".map-chips") {
			t.Errorf("phone.css still holds a phone only chips rule %q; the chips are the layer's only content", r.Head)
		}
	}
	results := p31mRule(t, phone, phoneMedia, ".app-topbar > .map-search .map-search__results")
	p16MustDecl(t, "phone results", results, map[string]string{
		"left": "var(--space-md)", "right": "var(--space-md)", "width": "auto", "max-width": "none",
	})
	if !strings.Contains(results.Decls["max-height"], "100dvh") {
		t.Errorf("phone results max-height %q does not stop above the bottom bar", results.Decls["max-height"])
	}
	status := p31mRule(t, phone, phoneMedia, ".app-topbar > .map-search .map-search__status:not(.visually-hidden)")
	p16MustDecl(t, "phone status line", status, map[string]string{"left": "var(--space-md)", "right": "var(--space-md)"})
	field := p31mRule(t, phone, phoneMedia, ".app-topbar > .map-search .map-search__field")
	p16MustDecl(t, "phone search field", field, map[string]string{"border": "0", "background": "var(--color-surface)"})
	p16MustDecl(t, "phone search form", p31mRule(t, phone, phoneMedia, ".app-topbar > .map-search"),
		map[string]string{"position": "static", "flex": "1 1 auto"})
	// Muted text never sits on --color-surface: the placeholder is the text
	// colour (rule 7 of the plan).
	p16MustDecl(t, "phone placeholder", p31mRule(t, phone, phoneMedia, ".app-topbar > .map-search .map-search__input::placeholder"),
		map[string]string{"color": "var(--color-text)"})

	// No colour literal anywhere in the added rules, and nothing here
	// declares a font weight or size that is not a token.
	hex := regexp.MustCompile(`#[0-9A-Fa-f]{3,8}\b`)
	for _, r := range p16ParseCSS(feed, p16ReadStatic(t, feed)) {
		if !strings.Contains(r.Head, "map-") && !strings.Contains(r.Head, "place-line") && !strings.Contains(r.Head, "filter-line") {
			continue
		}
		for prop, value := range r.Decls {
			if hex.MatchString(value) {
				t.Errorf("%q %s: %q is a colour literal, tokens only", r.Head, prop, value)
			}
			if prop == "font-size" && !strings.HasPrefix(value, "var(--font-size-") {
				t.Errorf("%q font-size %q is not a type size token", r.Head, value)
			}
			if prop == "font-weight" && !strings.HasPrefix(value, "var(--font-weight-") {
				t.Errorf("%q font-weight %q is not a weight token", r.Head, value)
			}
			if strings.Contains(value, "999px") || strings.Contains(value, "50%") && prop == "border-radius" {
				t.Errorf("%q %s: %q is a pill shape", r.Head, prop, value)
			}
		}
	}
}

// TestMapToolsHideUnderSheet pins that the tools, the map label and the
// results step aside while the phone detail sheet is open, through the one
// existing hide rule, and that the theme toggle also steps aside while the
// phone search is open (UI-SPEC "Hidden while the phone detail sheet is open").
func TestMapToolsHideUnderSheet(t *testing.T) {
	const phoneMedia = "@media (max-width: 899.98px)"
	const sheet = `body:has(.leaflet-detail-pane .leaflet-popup[data-popup-open="true"])`
	var hide *p16CSSRule
	for _, r := range p16ParseCSS("static/css/phone.css", p16ReadStatic(t, "static/css/phone.css")) {
		if r.Media == phoneMedia && strings.Contains(r.Head, ".leaflet-control-zoom") {
			rule := r
			hide = &rule
		}
	}
	if hide == nil {
		t.Fatalf("phone.css has no sheet hide rule")
	}
	if hide.Decls["display"] != "none" {
		t.Errorf("the sheet hide rule declares display %q, want none", hide.Decls["display"])
	}
	parts := p16HeadParts(hide.Head)
	// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-08, UX-01
	// as amended): the light and dark button is in the laptop top bar and
	// hidden on every phone by .app-topbar > .theme-toggle, so the two
	// body > .theme-toggle guards of this list are gone with the floating
	// toggle they hid. The Phase 3.1 and Phase 4 hands-on tests are walked on
	// this layout after Phase 3.4 is built.
	for _, want := range []string{
		sheet + " .leaflet-control-zoom",
		sheet + " .map-tools",
		sheet + " .map-label",
		sheet + " #map-search-results",
	} {
		found := false
		for _, p := range parts {
			if p == want {
				found = true
			}
		}
		if !found {
			t.Errorf("the sheet hide rule lacks the head %q", want)
		}
	}
	// One rule, not two: the existing list was extended.
	n := 0
	for _, r := range p16ParseCSS("static/css/phone.css", p16ReadStatic(t, "static/css/phone.css")) {
		if strings.Contains(r.Head, ".leaflet-control-zoom") && r.Decls["display"] == "none" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("phone.css holds %d rules hiding the zoom control, want exactly 1", n)
	}
}

// TestSearchIconIsMasked pins the one new icon (UI-SPEC Design System): the
// file exists and is a well formed stroke glyph, it is exempt from the
// category walk through nonCategoryIcons, and feed.css masks it with the
// literal url on map-search__icon, so the exemption cannot hide an orphan.
func TestSearchIconIsMasked(t *testing.T) {
	const path = "static/icons/search.svg"
	svg := p13ReadStatic(t, path)
	for _, want := range []string{`viewBox="0 0 24 24"`, `stroke="currentColor"`, `stroke-width="2"`, "<circle", "<path"} {
		if !strings.Contains(svg, want) {
			t.Errorf("%s lacks %s", path, want)
		}
	}
	if strings.Contains(svg, "<script") || strings.Contains(svg, "href") {
		t.Errorf("%s holds a script or a link, which a mask glyph never carries (T-03-06)", path)
	}
	ref := p13ReadStatic(t, "static/icons/x.svg")
	refFirst, _, _ := strings.Cut(ref, "\n")
	first, _, _ := strings.Cut(svg, "\n")
	if first != refFirst {
		t.Errorf("%s first line %q differs from the licence line of x.svg %q", path, first, refFirst)
	}
	if !nonCategoryIcons[path] {
		t.Errorf("%s is not listed in nonCategoryIcons", path)
	}

	want := `url("/static/icons/search.svg")`
	found := false
	for _, r := range p31mRules(t, "static/css/feed.css", ".map-search__icon") {
		if r.Decls["-webkit-mask-image"] == want && r.Decls["mask-image"] == want {
			found = true
		}
	}
	if !found {
		t.Errorf("feed.css has no .map-search__icon rule declaring both mask images as %s", want)
	}
	// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-11, D-04):
	// the search has no Close button any more, so the close glyph rule that
	// masked x.svg is gone (x.svg stays in use by the bell, the post window and
	// the other closers). The Phase 3.1 and Phase 4 hands-on tests are walked on
	// this layout after Phase 3.4 is built.
	if rules := p31mRules(t, "static/css/feed.css", ".map-search__close-icon"); len(rules) != 0 {
		t.Errorf("feed.css still holds a .map-search__close-icon rule, the search has no Close button")
	}
}

// TestMapChipsContrast computes the text pairs of the tools from the shipped
// tokens in all four theme sources: a pressed chip (--color-text on
// --color-surface), a chip, the search box and the map label (--color-text on
// --color-bg), the phone search field (--color-text on --color-surface) and
// the muted second line of a result (--color-text-muted on --color-bg). All
// reach 4.5 to 1.
//
// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-11, D-04):
// the pressed chip pair was --color-bg on --color-text (the inverted dark
// fill); it is now --color-text on --color-surface, and the phone search field
// (surface fill, placeholder and magnifier in the text colour) is a new pair.
// The Phase 3.1 and Phase 4 hands-on tests are walked on this layout after
// Phase 3.4 is built.
func TestMapChipsContrast(t *testing.T) {
	needed := []string{"--color-bg", "--color-surface", "--color-text", "--color-text-muted"}
	light1, light2, dark1, dark2 := extractThemeTokens(parseCSSRules(p13ReadStatic(t, "static/css/main.css")), needed)
	sources := []struct {
		name   string
		tokens themeTokens
	}{
		{":root", light1}, {`:root[data-theme="light"]`, light2},
		{"prefers dark :root", dark1}, {`:root[data-theme="dark"]`, dark2},
	}
	pairs := []struct{ label, fg, bg string }{
		{"pressed chip", "--color-text", "--color-surface"},
		{"phone search field, placeholder and magnifier", "--color-text", "--color-surface"},
		{"chip, search box, map label", "--color-text", "--color-bg"},
		{"result second line, place line", "--color-text-muted", "--color-bg"},
	}
	for _, s := range sources {
		for _, p := range pairs {
			fg := p31Resolve(t, s.tokens, p.fg)
			bg := p31Resolve(t, s.tokens, p.bg)
			if ratio := wcagContrastRatio(t, fg, bg, s.name+" "+p.label); ratio < 4.5 {
				t.Errorf("%s: %s is %.3f:1, want at least 4.5:1", s.name, p.label, ratio)
			}
		}
	}
}

// TestChosenChipSoftFill pins D-04 and UI-SPEC 2g: a chosen chip takes the soft
// grey fill (--color-surface), weight 600 and a 16px check.svg mask before its
// word, in the text colour; it never takes the dark inverted fill or a dark
// border; an unchosen chip keeps --color-bg and its 1px border; and under
// forced colours a chosen chip keeps a 2px CanvasText border. The check is a
// pseudo element, so the chip markup stays the word alone.
func TestChosenChipSoftFill(t *testing.T) {
	const feed = "static/css/feed.css"
	rest := p31mRule(t, feed, "", ".map-chip")
	p16MustDecl(t, "unchosen chip", rest, map[string]string{
		"background": "var(--color-bg)", "border": "1px solid var(--color-border)",
	})

	on := p31mRule(t, feed, "", `.map-chip[aria-pressed="true"]`)
	p16MustDecl(t, "chosen chip", on, map[string]string{
		"background":  "var(--color-surface)",
		"color":       "var(--color-text)",
		"font-weight": "var(--font-weight-semibold)",
	})
	for _, prop := range []string{"background", "background-color", "border-color", "border"} {
		if strings.Contains(on.Decls[prop], "var(--color-text)") {
			t.Errorf("chosen chip %s is %q; the dark inverted fill and the dark border are gone (D-04)", prop, on.Decls[prop])
		}
	}

	check := p31mRule(t, feed, "", `.map-chip[aria-pressed="true"]::before`)
	p16MustDecl(t, "chosen chip check", check, map[string]string{
		"width": "16px", "height": "16px", "background-color": "currentColor",
		"-webkit-mask-image": `url("/static/icons/check.svg")`, "mask-image": `url("/static/icons/check.svg")`,
	})

	// The word alone is the markup, so the check cannot be a child element.
	tmpl := p13ReadTemplate(t, "index.html.tmpl")
	for _, b := range regexp.MustCompile(`<button type="button" class="map-chip"[^>]*>([^<]*)</button>`).FindAllStringSubmatch(tmpl, -1) {
		if strings.TrimSpace(b[1]) == "" {
			t.Errorf("a chip button has no word: %s", b[0])
		}
	}

	forced := p31mRule(t, feed, "@media (forced-colors: active)", `.map-chip[aria-pressed="true"]`)
	p16MustDecl(t, "forced colours chosen chip", forced, map[string]string{"border": "2px solid CanvasText"})
}

// TestPopupClearsTheToolsOnALaptop pins the popup max height term: from 900px
// the card scrolls inside a box that is one tools layer shorter, and the short
// screen rule still comes last so it wins (UI-SPEC "Popup top reserve").
func TestPopupClearsTheToolsOnALaptop(t *testing.T) {
	const head = ".leaflet-container .leaflet-popup-content"
	laptop := p31mRule(t, "static/css/trust.css", "@media (min-width: 900px)", head)
	flat := p19NoSpace(laptop.Decls["max-height"])
	if !strings.Contains(flat, "-var(--map-tools-height)") || !strings.Contains(flat, "100dvh") {
		t.Errorf("laptop popup max-height %q does not subtract var(--map-tools-height)", laptop.Decls["max-height"])
	}
	all := p16ParseCSS("static/css/trust.css", p16ReadStatic(t, "static/css/trust.css"))
	laptopIdx, shortIdx := -1, -1
	for _, r := range all {
		if r.Head != head {
			continue
		}
		if r.Media == "@media (min-width: 900px)" {
			laptopIdx = r.Index
		}
		if r.Media == "@media (max-height: 359px)" {
			shortIdx = r.Index
		}
	}
	if laptopIdx == -1 || shortIdx == -1 || laptopIdx >= shortIdx {
		t.Errorf("the laptop popup rule (%d) must come before the short screen rule (%d)", laptopIdx, shortIdx)
	}
}

// TestMapObserversNeverWriteLayoutInTheCallback pins plan 17 finding 4 (Phase
// 3.4 plan 21). A ResizeObserver callback that changes the size of something
// observed at the same or a shallower depth makes the browser raise
// "ResizeObserver loop completed with undelivered notifications". The two
// observers in map.js therefore only schedule their work: the map box waits for
// the layout to settle on a timer and then tells the map its size once, and the
// popup card waits for the next animation frame. Neither calls Leaflet from
// inside the callback. (The loop error itself came from theme.js, pinned in
// TestBarTokenFollowsTheRealBar; this keeps map.js from adding another.)
func TestMapObserversNeverWriteLayoutInTheCallback(t *testing.T) {
	code := p19Code(t, "static/js/map.js")
	if got := strings.Count(code, "new ResizeObserver("); got != 2 {
		t.Errorf("map.js creates %d ResizeObservers, want 2 (the map box and the popup card); a new one needs its own pin", got)
	}

	// The map box: the callback holds only the timer; the settle resize is the
	// one place that calls invalidateSize, and it still does.
	watch := jsFunctionBody(t, code, "watchMapBox(container)")
	cb := watch[strings.Index(watch, "new ResizeObserver("):]
	timerAt := strings.Index(cb, "window.setTimeout(")
	sizeAt := strings.Index(cb, "map.invalidateSize({ animate: false, pan: false })")
	if timerAt == -1 || sizeAt == -1 || sizeAt < timerAt {
		t.Errorf("watchMapBox: invalidateSize must be called from inside the settle timer, after window.setTimeout(")
	}
	if i := strings.Index(cb, "invalidateSize"); i != -1 && i < timerAt {
		t.Errorf("watchMapBox: the observer callback calls invalidateSize before the settle timer")
	}

	// The popup card: the callback only requests a frame; relayoutOpenPopup
	// (which moves the popup and pans) runs inside it.
	card := jsFunctionBody(t, code, "observePopupCard(marker, card)")
	cb = card[strings.Index(card, "new ResizeObserver("):]
	frameAt := strings.Index(cb, "window.requestAnimationFrame(")
	relayoutAt := strings.Index(cb, "relayoutOpenPopup(marker, card)")
	if frameAt == -1 || relayoutAt == -1 || relayoutAt < frameAt {
		t.Errorf("observePopupCard: relayoutOpenPopup must run inside window.requestAnimationFrame(")
	}
}

// TestPeopleInTheSearchBox pins the people half of the Nearby search box (quick
// 261130-w8x, owner 2026-11-30: "i think we should let people also use that
// search bar on the mainpage to find users also"): the words, the cap of five,
// the profile link, the combobox's active row, the person rows built through
// the text sink, and the look of a person row and of the active row.
// web/place_search_typing_test.mjs runs the behaviour.
func TestPeopleInTheSearchBox(t *testing.T) {
	code := p31mTools(t)
	p13MustContain(t, "map-tools.js", code,
		"var PEOPLE_MIN_RUNES = 2;", "var PEOPLE_MAX_RUNES = 40;", "var MAX_PEOPLE = 5;",
		"var LABEL_PEOPLE = 'People';", "var LABEL_PLACES = 'Places';",
		"var MESSAGE_NO_PEOPLE = 'No one found.';",
		"var MESSAGE_TOO_SHORT_PEOPLE = 'Type at least 2 letters.';",
		"var TAG_RELIABLE = 'Reliable reporter';",
		"'/u/' + encodeURIComponent(", "aria-activedescendant", "'aria-expanded'",
		"evt.key === 'ArrowDown'", "evt.key === 'ArrowUp'", "evt.key === 'Enter'")
	people := jsFunctionBody(t, code, "renderPeople(list)")
	p13MustContain(t, "renderPeople", people,
		"MAX_PEOPLE", "document.createElement('button')", "'map-search__person'",
		"'map-search__disc'", "'map-search__person-name'", "'map-search__person-handle'",
		"person.reliable === true", "'aria-hidden', 'true'")
	p13MustNotContain(t, "renderPeople", people, "innerHTML", "textContent =")
	pick := jsFunctionBody(t, code, "pickPerson(i)")
	p13Ordered(t, pick, "pickPerson", "abortSearch();", "closeResults();", "window.location.assign(")

	const feed = "static/css/feed.css"
	p16MustDecl(t, ".map-search__person", p31mRule(t, feed, "", ".map-search__person"),
		map[string]string{"min-height": "var(--touch-target-min)"})
	p16MustDecl(t, "the active row", p31mRule(t, feed, "", `.map-search__person[aria-selected="true"]`),
		map[string]string{"outline": "2px solid var(--color-focus-ring)", "outline-offset": "-2px"})
	p16MustDecl(t, "the active place row", p31mRule(t, feed, "", `.map-search__result[aria-selected="true"]`),
		map[string]string{"outline": "2px solid var(--color-focus-ring)"})
	p16MustDecl(t, "forced colours active row", p31mRule(t, feed, "@media (forced-colors: active)", `.map-search__person[aria-selected="true"]`),
		map[string]string{"outline": "2px solid Highlight"})
	for _, r := range p16ParseCSS(feed, p16ReadStatic(t, feed)) {
		if strings.Contains(r.Head, "map-search__") && (r.Decls["transition"] != "" || r.Decls["animation"] != "") {
			t.Errorf("%q moves (%v); the search box has no motion", r.Head, r.Decls)
		}
	}
}
