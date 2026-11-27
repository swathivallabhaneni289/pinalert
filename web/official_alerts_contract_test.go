package web

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// This file pins the markup, the script and the stylesheet of the Official
// alerts page of Phase 5 plan 09 (ALERT-01, ALERT-02, ALERT-04, ROBUST-06,
// D-06 to D-10, UI-SPEC Surface 1). The behaviour of the script in every state
// is pinned by official_alerts_test.mjs; the contrast of the level chips by
// official_contrast_test.go. These tests hold what a static read can hold: the
// template carries the shell and no claim, the script builds no markup from a
// string and fetches in one place, the laptop grid is the UI-SPEC value, every
// display rule on an element that can carry hidden is guarded, and the copy has
// no long dash and promises no sound.

const (
	officialTemplate = "alerts.html.tmpl"
	officialScript   = "js/official-alerts.js"
	officialSheet    = "static/css/official.css"

	// officialLaptopColumns is the UI-SPEC "New components" value: Level, Alert,
	// Issued by, Issued, Until and a 20px chevron column.
	officialLaptopColumns = "112px minmax(0, 2.6fr) minmax(0, 1.2fr) 112px 150px 20px"

	// Amended 2026-11-26 (owner, quick 261126-wsp): one short credit, the same
	// sources as the Policy line in legal_body.html.tmpl ("Official alerts are
	// copied from NDMA SACHET and hazard events from GDACS."). The full GDACS
	// name is drawn by the script under any GDACS rows.
	officialAttribution = "Alerts are copied from NDMA SACHET and hazard events from GDACS. Pinalert is not an official channel."
	officialNoscript    = "Turn on JavaScript to see official alerts, or check your state disaster management authority."
)

// TestOfficialAlertsShell pins the markup the script fills: the ids, the empty
// state blocks all hidden, the stale notice as a status region, the retry
// button, the attribution and the noscript line, and the stylesheet and script
// order.
func TestOfficialAlertsShell(t *testing.T) {
	page := p421ReadTemplate(t, officialTemplate)
	for _, id := range []string{
		"official-page", "official-status", "official-notice", "official-notice-text", "official-section",
		"official-title", "official-districts", "official-list", "official-skeleton",
		"official-empty", "official-empty-title", "official-empty-body",
		"official-unavailable", "official-unavailable-title", "official-unavailable-body",
		"official-noarea", "official-noarea-title", "official-noarea-body",
		"official-error", "official-error-title", "official-error-body", "official-retry", "official-attribution",
	} {
		if got := strings.Count(page, `id="`+id+`"`); got != 1 {
			t.Errorf("alerts.html.tmpl has %d elements with id %q, want 1", got, id)
		}
	}

	// Every block the script shows or hides starts hidden, so the page without
	// script shows only the noscript line and the attribution.
	for _, id := range []string{
		"official-notice", "official-section", "official-skeleton", "official-empty",
		"official-unavailable", "official-noarea", "official-error",
	} {
		tag := bellTagWith(t, page, `id="`+id+`"`)
		if !strings.Contains(tag, " hidden") {
			t.Errorf("#%s does not start hidden: %s", id, tag)
		}
	}
	// Amended 2026-10-29 by the Phase 5 review fix (WR-T05, WR-B06): the stale
	// notice is no longer a status region. Its age moves once a minute, so a
	// live region there was read out every minute; the page shows it on load.
	if tag := bellTagWith(t, page, `id="official-notice"`); strings.Contains(tag, "role=") || strings.Contains(tag, "aria-live") {
		t.Errorf("the stale notice is a live region: %s", tag)
	}
	// Amended 2026-10-29 by the Phase 5 review fix (follow-up, WR-B06): the Demo
	// alerts page ships the same notice, so it gets the same check; its template
	// still carried role="status".
	demoPage := p421ReadTemplate(t, "demo_alerts.html.tmpl")
	if tag := bellTagWith(t, demoPage, `id="official-notice"`); strings.Contains(tag, "role=") || strings.Contains(tag, "aria-live") {
		t.Errorf("the Demo stale notice is a live region: %s", tag)
	}
	// Amended 2026-11-26 (owner, quick 261126-wsp): one reading order in both
	// templates, the status lines, then the amber boxes (the stale notice and
	// the unavailable box), then the skeleton, the section, the neutral state
	// boxes and the credit. The unavailable box is the amber notice look: the
	// notice class and icon, not the centred empty state, and no live region.
	for name, tmpl := range map[string]string{"alerts.html.tmpl": page, "demo_alerts.html.tmpl": demoPage} {
		order := []string{`id="official-status"`}
		if name == "alerts.html.tmpl" {
			order = append(order, `id="official-hazard-status"`)
		}
		// Amended 2026-11-27 (quick 261127-jwe): the Recently ended section
		// comes right after the main section, in both templates.
		order = append(order, `id="official-notice"`, `id="official-unavailable"`, `id="official-skeleton"`,
			`id="official-section"`, `id="official-ended"`, `id="official-empty"`, `id="official-noarea"`, `id="official-error"`,
			`id="official-attribution"`)
		p421InOrder(t, name+" block order", tmpl, order...)
		if !regexp.MustCompile(`id="official-list"></div>\s*</section>\s*<section[^>]*id="official-ended"`).MatchString(tmpl) {
			t.Errorf("%s: #official-ended does not come right after #official-section", name)
		}
		for _, id := range []string{"official-ended", "official-ended-title", "official-ended-list"} {
			if got := strings.Count(tmpl, `id="`+id+`"`); got != 1 {
				t.Errorf("%s has %d elements with id %q, want 1", name, got, id)
			}
		}
		ended := bellTagWith(t, tmpl, `id="official-ended"`)
		for _, part := range []string{" hidden", `aria-labelledby="official-ended-title"`, "official-section--ended", "place-section"} {
			if !strings.Contains(ended, part) {
				t.Errorf("%s: #official-ended lacks %q: %s", name, part, ended)
			}
		}
		if strings.Contains(ended, "role=") || strings.Contains(ended, "aria-live") {
			t.Errorf("%s: #official-ended is a live region: %s", name, ended)
		}
		tag := bellTagWith(t, tmpl, `id="official-unavailable"`)
		if !strings.Contains(tag, "official-notice") || strings.Contains(tag, "empty-state") {
			t.Errorf("%s: #official-unavailable is not the amber notice box: %s", name, tag)
		}
		if strings.Contains(tag, "role=") || strings.Contains(tag, "aria-live") {
			t.Errorf("%s: #official-unavailable is a live region: %s", name, tag)
		}
		at := strings.Index(tmpl, `id="official-unavailable"`)
		end := strings.Index(tmpl[at:], `id="official-unavailable-title"`)
		if end < 0 || !strings.Contains(tmpl[at:at+end], "official-notice__icon") {
			t.Errorf("%s: #official-unavailable does not hold the notice icon before its title", name)
		}
	}
	// The status line is plain text, not a live region (UI-SPEC 1a: no chatter).
	if tag := bellTagWith(t, page, `id="official-status"`); strings.Contains(tag, "aria-live") || strings.Contains(tag, "role=") {
		t.Errorf("the status line is a live region: %s", tag)
	}
	if tag := bellTagWith(t, page, `id="official-page"`); !strings.Contains(tag, `data-account-id="{{.AccountID}}"`) || strings.Contains(tag, "data-api-base") || strings.Contains(tag, "data-fixed") {
		t.Errorf("the page root must keep data-account-id and carry no api base or fixed point: %s", tag)
	}
	if tag := bellTagWith(t, page, `id="official-retry"`); !strings.Contains(tag, `type="button"`) || !strings.Contains(page, ">Try again</button>") {
		t.Errorf("the retry control is not a typed button named Try again: %s", tag)
	}

	p13MustContain(t, "alerts.html.tmpl", page,
		officialAttribution, officialNoscript, "<noscript>",
		`<title>Pinalert: Official alerts</title>`, `<h1 class="place-head">Official alerts</h1>`)

	p421InOrder(t, "stylesheet order", page,
		`/static/css/places.css?v={{.AssetVersion}}`,
		`/static/css/official.css?v={{.AssetVersion}}`,
		`/static/css/phone.css?v={{.AssetVersion}}`)
	p421InOrder(t, "script order", page,
		`/static/js/updates.js?v={{.AssetVersion}}`,
		`/static/js/position.js?v={{.AssetVersion}}`,
		`/static/js/official-alerts.js?v={{.AssetVersion}}`)
	if strings.Count(page, "official-alerts.js") != 1 || strings.Count(page, "official.css") != 1 {
		t.Errorf("alerts.html.tmpl must link official.css and official-alerts.js once each")
	}
	for _, tag := range []string{`official-alerts.js?v={{.AssetVersion}}" defer`, `position.js?v={{.AssetVersion}}" defer`} {
		if !strings.Contains(page, tag) {
			t.Errorf("alerts.html.tmpl lacks a deferred script %q", tag)
		}
	}
	// The list is built by the script: the template draws no list or table.
	for _, banned := range []string{"<ul", "<ol", "<table", "data-count"} {
		if strings.Contains(strings.ToLower(page), banned) {
			t.Errorf("alerts.html.tmpl holds %q; the script builds the list", banned)
		}
	}
}

// TestOfficialAlertsNoClaimInTemplate pins T-05-47: every state sentence is
// written by the script from the server's state, so the template (comments
// included) holds no phrase that says nothing is in force or when it was last
// checked.
func TestOfficialAlertsNoClaimInTemplate(t *testing.T) {
	lower := strings.ToLower(p421ReadTemplate(t, officialTemplate))
	for _, banned := range []string{
		"no" + " alerts", "no official" + " alerts", "no" + " warnings", "all" + " clear",
		"nothing in" + " force", "in" + " force", "last" + " checked", "0" + " alerts",
		"not connected", "none in" + " force", "nothing to" + " report",
	} {
		if strings.Contains(lower, banned) {
			t.Errorf("alerts.html.tmpl holds %q, a claim only the script may write from the server's state", banned)
		}
	}
	if strings.Contains(lower, "disclaimer_bar.html.tmpl") {
		t.Errorf("alerts.html.tmpl calls the notice strip partial")
	}
}

// TestOfficialAlertsScriptSinks pins T-05-46 and T-05-50: no markup is built
// from a string, there is exactly one place that fetches, and the only timer is
// the minute tick of the status line.
func TestOfficialAlertsScriptSinks(t *testing.T) {
	raw := p421ReadStatic(t, officialScript)
	code, bad := scanJSComments(raw)
	if bad {
		t.Fatalf("official-alerts.js has an unterminated string or comment, or a quote inside a regular expression")
	}
	for _, banned := range []string{"innerHTML", "insertAdjacentHTML", "outerHTML", "document.write", "eval(", "new Function", "createContextualFragment", "DOMParser"} {
		if strings.Contains(code, banned) {
			t.Errorf("official-alerts.js uses %s; feed text enters the page through textContent only (D-10)", banned)
		}
	}
	if got := strings.Count(code, "fetch("); got != 1 {
		t.Errorf("official-alerts.js calls fetch( %d times, want exactly 1 (one request per load and per Try again)", got)
	}
	if got := strings.Count(code, "setInterval("); got != 1 {
		t.Errorf("official-alerts.js calls setInterval( %d times, want exactly 1 (the minute tick)", got)
	}
	if strings.Contains(code, "setTimeout(") {
		t.Errorf("official-alerts.js uses setTimeout, which could become a refetch loop")
	}
	p13MustContain(t, "official-alerts.js", code,
		"STATUS_TICK_MS = 60000", "NEARBY_CENTRE_KEY = 'pinalert.nearbyCentre'", "PinalertApiBase",
		"/official/alerts", "PinalertPosition", "window.PinalertOfficialAlerts",
		"function areaSource", "function load", "function render", "function renderStatus",
		"function renderGroups", "function renderRow", "function toggleDetails",
		"function relativeIssued", "function untilText", "function clockText", "function langCode")
	// The honesty sentence is written in one place, behind the one state test.
	if got := strings.Count(code, "No official alerts in force for your area"); got != 1 {
		t.Errorf("the claim sentence appears %d times in official-alerts.js, want 1", got)
	}
	// Sessions of other accounts are never read (T-05-48).
	p13MustContain(t, "official-alerts.js", code, "data-account-id")
}

// officialRule returns the merged rule of one selector head in official.css.
func officialRule(t *testing.T, media, head string) p16CSSRule {
	t.Helper()
	return p31mRule(t, officialSheet, media, head)
}

// TestOfficialAlertsLaptopGridAndPhoneCard pins the arrangement: the laptop
// row is the six column grid of UI-SPEC, the phone card is a bordered 12px
// rounded card, the level chips follow the one level mapping, and every
// display rule on an element that can carry hidden is guarded.
func TestOfficialAlertsLaptopGridAndPhoneCard(t *testing.T) {
	raw := p421ReadStatic(t, "css/official.css")
	css := stripCSSComments(raw)

	// The laptop row and the column head row share the one column template.
	if got := strings.Count(css, officialLaptopColumns); got != 2 {
		t.Errorf("official.css holds the laptop column template %d times, want 2 (the row and the head row)", got)
	}
	p16MustDecl(t, ".official-row", officialRule(t, "", ".official-row"), map[string]string{
		"display": "grid", "grid-template-columns": officialLaptopColumns, "gap": "var(--space-md)", "align-items": "center",
		"padding": "var(--space-md) var(--space-lg)", "min-height": "var(--touch-target-min)",
	})
	// Amended 2026-11-27 (owner, quick 261127-lax): the column heads are the
	// 14px label size, still uppercase, so nothing on the page is under 14px.
	p16MustDecl(t, ".official-columns", officialRule(t, "", ".official-columns"), map[string]string{
		"display": "grid", "grid-template-columns": officialLaptopColumns,
		"padding": "var(--space-sm) var(--space-lg)", "font-size": "var(--font-size-label)", "text-transform": "uppercase",
	})

	const phone = "@media (max-width: 899.98px)"
	card := officialRule(t, phone, ".official-item")
	p16MustDecl(t, "phone .official-item", card, map[string]string{
		"border": "1px solid var(--color-border)", "border-radius": "12px",
	})
	p16MustDecl(t, "phone .official-card", officialRule(t, phone, ".official-row.official-card"), map[string]string{
		"padding": "var(--space-md)", "row-gap": "var(--space-12)",
	})
	// The phone card ends with Issued and Until on one line over a hairline.
	// Amended 2026-11-27 (owner, quick 261126-wsp review fix): Issued and Until
	// share one footer element, a wrapping flex row that carries the hairline,
	// so a long Until drops whole under Issued and never squeezes it; the
	// chevron keeps a column of its own at the card's right edge; on the laptop
	// the footer draws no box, so both stay cells of the row's columns.
	cardGrid := officialRule(t, phone, ".official-row.official-card")
	p16MustDecl(t, "phone .official-card columns", cardGrid, map[string]string{"grid-template-columns": "minmax(0, 1fr) auto"})
	if got, want := strings.Join(strings.Fields(cardGrid.Decls["grid-template-areas"]), " "), `"level chevron" "alert alert" "issuer issuer" "when when"`; got != want {
		t.Errorf("phone .official-card grid-template-areas = %s, want %s", got, want)
	}
	p16MustDecl(t, "phone footer", officialRule(t, phone, ".official-card .official-row__when"), map[string]string{
		"grid-area": "when", "display": "flex", "flex-wrap": "wrap", "justify-content": "space-between",
		"gap": "var(--space-xs) var(--space-sm)", "padding-top": "var(--space-12)", "border-top": "1px solid var(--color-border)",
	})
	p16MustDecl(t, "phone chevron", officialRule(t, phone, ".official-card .official-row__chevron"), map[string]string{
		"grid-area": "chevron", "justify-self": "end",
	})
	p16MustDecl(t, "laptop footer", officialRule(t, "", ".official-row__when"), map[string]string{"display": "contents"})
	for _, head := range []string{".official-card .official-row__issued", ".official-card .official-row__until"} {
		if strings.Contains(css, head+" {") {
			t.Errorf("phone %s is a cell of its own again; Issued and Until live in the footer", head)
		}
	}
	// A level icon's own colour rule outranks the pinned forced colours rule,
	// so a second, more specific rule paints the chip icons CanvasText.
	p16MustDecl(t, "forced chip icon", officialRule(t, "@media (forced-colors: active)", ".official-chip .official-chip__icon"), map[string]string{
		"background-color": "CanvasText",
	})

	// The level mapping (UI-SPEC Color).
	p16MustDecl(t, "extreme chip", officialRule(t, "", ".official-chip--extreme"), map[string]string{
		"background": "var(--color-severity-critical-bg)", "border": "1px solid var(--color-severity-critical)",
	})
	p16MustDecl(t, "severe chip", officialRule(t, "", ".official-chip--severe"), map[string]string{
		"background": "var(--color-severity-medium-bg)", "border": "1px solid var(--color-severity-medium)",
	})
	p16MustDecl(t, "neutral chip", officialRule(t, "", ".official-chip--neutral"), map[string]string{
		"background": "var(--color-surface)", "border": "1px solid var(--color-border)",
	})
	p16MustDecl(t, "extreme icon", officialRule(t, "", ".official-chip--extreme .official-chip__icon"), map[string]string{
		"background-color": "var(--color-tone-bad)", "-webkit-mask-image": `url("/static/icons/octagon-alert.svg")`, "mask-image": `url("/static/icons/octagon-alert.svg")`,
	})
	p16MustDecl(t, "severe icon", officialRule(t, "", ".official-chip--severe .official-chip__icon"), map[string]string{
		"background-color": "var(--color-tone-caution)", "-webkit-mask-image": `url("/static/icons/triangle-alert.svg")`, "mask-image": `url("/static/icons/triangle-alert.svg")`,
	})
	p16MustDecl(t, "neutral icon", officialRule(t, "", ".official-chip--neutral .official-chip__icon"), map[string]string{
		"background-color": "var(--color-text)", "-webkit-mask-image": `url("/static/icons/circle-alert.svg")`, "mask-image": `url("/static/icons/circle-alert.svg")`,
	})
	p16MustDecl(t, "badge icon", officialRule(t, "", ".official-badge__icon"), map[string]string{
		"-webkit-mask-image": `url("/static/icons/shield-check.svg")`, "mask-image": `url("/static/icons/shield-check.svg")`,
	})
	p16MustDecl(t, "chevron", officialRule(t, "", ".official-row__chevron"), map[string]string{
		"-webkit-mask-image": `url("/static/icons/chevron-down.svg")`, "mask-image": `url("/static/icons/chevron-down.svg")`,
		"width": "20px", "height": "20px",
	})
	p16MustDecl(t, "open chevron", officialRule(t, "", `.official-row[aria-expanded="true"] .official-row__chevron`), map[string]string{
		"transform": "rotate(180deg)",
	})
	p16MustDecl(t, "reduced motion chevron", officialRule(t, "@media (prefers-reduced-motion: reduce)", ".official-row__chevron"), map[string]string{
		"transition": "none",
	})
	// Amended 2026-10-29 by the Phase 5 review fix (IN-T09): the Demo tag has
	// one definition, in demo.css, which every page that can show it loads
	// after official.css. The same declarations are checked there, and no other
	// stylesheet may define .demo-tag, forced colours included.
	tagRules := map[string]p16CSSRule{
		".official-badge": officialRule(t, "", ".official-badge"),
		".demo-tag":       p31mRule(t, "static/css/demo.css", "", ".demo-tag"),
	}
	for head, rule := range tagRules {
		p16MustDecl(t, head, rule, map[string]string{
			"min-height": "24px", "border-radius": "4px", "border": "1px solid var(--color-text)", "background": "var(--color-bg)",
		})
	}
	for _, r := range p16AllCSS(t) {
		if r.File == "static/css/demo.css" {
			continue
		}
		for _, part := range p16HeadParts(r.Head) {
			if part == ".demo-tag" {
				t.Errorf("%s defines .demo-tag in %q (media %q); the one definition is in demo.css", r.File, r.Head, r.Media)
			}
		}
	}
	for _, page := range []string{"demo.html.tmpl", "demo_alerts.html.tmpl", "demo_activity.html.tmpl"} {
		if !strings.Contains(p421ReadTemplate(t, page), "/static/css/demo.css") {
			t.Errorf("%s shows the Demo tag but does not load demo.css", page)
		}
	}

	// Rows are 44px or taller on both sizes.
	if got := officialRule(t, "", ".official-row").Decls["min-height"]; got != "var(--touch-target-min)" {
		t.Errorf(".official-row min-height = %q, want the touch target token", got)
	}
	// Try again is the shared outlined button, which is already 44px.
	page := p421ReadTemplate(t, officialTemplate)
	if tag := bellTagWith(t, page, `id="official-retry"`); !strings.Contains(tag, `class="btn`) {
		t.Errorf("Try again is not the shared .btn button: %s", tag)
	}

	// Hidden guard: a rule that gives an element that can carry hidden a display
	// must say :not([hidden]), and the shared rules that would beat the hidden
	// attribute (.empty-state flex, .place-section grid) are answered by id.
	canHide := []string{".official-notice", ".official-details", ".official-skeleton", ".official-state", ".official-section", ".official-list"}
	inspected := 0
	for _, r := range p16ParseCSS(officialSheet, raw) {
		display, has := r.Decls["display"]
		if !has || display == "none" {
			continue
		}
		for _, sel := range p16HeadParts(r.Head) {
			if strings.HasSuffix(sel, "::before") || strings.HasSuffix(sel, "::after") {
				continue
			}
			for _, name := range canHide {
				if regexp.MustCompile(regexp.QuoteMeta(name) + `($|[^a-z_-])`).MatchString(sel) {
					inspected++
					if !strings.Contains(sel, ":not([hidden])") {
						t.Errorf("official.css: %q sets display: %s without :not([hidden])", sel, display)
					}
				}
			}
		}
	}
	if inspected < 3 {
		t.Errorf("inspected %d guarded display rules, want at least 3", inspected)
	}
	for _, id := range []string{"official-section", "official-empty", "official-unavailable", "official-noarea", "official-error"} {
		p16MustDecl(t, "#"+id+"[hidden]", officialRule(t, "", "#"+id+"[hidden]"), map[string]string{"display": "none"})
	}

	// Plain stylesheet hygiene.
	for _, banned := range []string{"!important", "rgb(", "rgba(", "hsl(", "999px", "opacity"} {
		if strings.Contains(css, banned) {
			t.Errorf("official.css contains %q", banned)
		}
	}
	if m := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b`).FindString(strings.ReplaceAll(css, "#official-", "")); m != "" {
		t.Errorf("official.css contains the hex colour %q", m)
	}
	sizes := map[string]bool{
		"var(--font-size-label)": true, "var(--font-size-body)": true, "var(--font-size-heading)": true,
		"var(--font-size-display)": true, "var(--font-size-caption)": true,
	}
	weights := map[string]bool{"var(--font-weight-regular)": true, "var(--font-weight-semibold)": true}
	for _, r := range parseCSSRules(raw) {
		decls := declsOf(r.declBody)
		if v, has := decls["font-size"]; has && !sizes[v] {
			t.Errorf("%q: font-size %q is not a size token", r.selectorHead, v)
		}
		if v, has := decls["font-weight"]; has && !weights[v] {
			t.Errorf("%q: font-weight %q is not a weight token", r.selectorHead, v)
		}
	}
	if !strings.Contains(css, "@media (forced-colors: active)") || !strings.Contains(css, "CanvasText") {
		t.Errorf("official.css lacks a forced colors block that keeps the chip borders as CanvasText")
	}
}

// TestOfficialAlertsCopy pins the copy of UI-SPEC P5-C2 to P5-C12 in the
// script, and the house rules on every file this plan wrote: no long dash, no
// wording that promises a sound, no underlined text link.
func TestOfficialAlertsCopy(t *testing.T) {
	script := p421ReadStatic(t, officialScript)
	code := stripJSComments(script)
	// Amended 2026-11-26 (owner, quick 261126-wsp): the shorter words. The age
	// of the last good check is said once, in the status line, so the stale
	// notice and the unavailable line are fixed sentences; the empty claim is
	// unchanged, word for word.
	p13MustContain(t, "official-alerts.js copy", code,
		"Last checked ", "Not checked yet", "Checking…", "Not checked",
		"No official alerts in force for your area",
		"Check your state disaster management authority for anything else.",
		"Could not check for new alerts.", "Last known alerts", "As of ", "In force now",
		"Official alerts could not be checked",
		"Check your state disaster management authority for warnings.",
		"Official alerts need your area",
		"Allow location in Nearby, or add a home area on your profile.",
		"Couldn't load official alerts", "Check your connection and try again.",
		"Issued by", "Issued ", "Until ", "about ", "Just now", " min ago", "1 hour ago", " hours ago",
		" alerts like this", "Showing the newest of ",
		"What it says", "What to do", "Original text", "Areas", "Source", "No end time given.",
		"Original language", "Demo", "Level", "Alert", "Issued", "Until",
		"Global Disaster Alert and Coordination System, GDACS",
		"Hazard events checked ", "Hazard events not checked since ", "Hazard events not checked yet",
	)
	for _, gone := range []string{
		"Checking for official alerts", "Nothing is in force for where you are", "We could not check for alerts",
		"Pinalert could not reach the official feed", "Pinalert has not been able to check the official feed",
		"add a home area in Settings", "No end time was given.", "alerts like this are in force",
		"Hazard events from GDACS:", "Hazard events from GDACS could not", "Hazard events from GDACS have not",
	} {
		if strings.Contains(code, gone) {
			t.Errorf("official-alerts.js still holds the old words %q", gone)
		}
	}

	files := map[string]string{
		"alerts.html.tmpl":   p421ReadTemplate(t, officialTemplate),
		"official-alerts.js": script,
		"official.css":       p421ReadStatic(t, "css/official.css"),
		"octagon-alert.svg":  p421ReadStatic(t, "icons/octagon-alert.svg"),
		"triangle-alert.svg": p421ReadStatic(t, "icons/triangle-alert.svg"),
	}
	for name, text := range files {
		for i, line := range strings.Split(text, "\n") {
			if strings.ContainsFunc(line, func(r rune) bool { return r == 0x2013 || r == 0x2014 }) {
				t.Errorf("%s:%d holds an em or en dash: %q", name, i+1, strings.TrimSpace(line))
			}
		}
	}
	// Every notification is silent; nothing on this page promises a sound.
	for _, name := range []string{"alerts.html.tmpl", "official-alerts.js"} {
		lower := strings.ToLower(stripJSComments(files[name]))
		for _, banned := range []string{"buzz", "vibrat", "sound"} {
			if strings.Contains(lower, banned) {
				t.Errorf("%s holds %q; no wording may promise a sound or a vibration", name, banned)
			}
		}
		if regexp.MustCompile(`\bring\b`).MatchString(lower) {
			t.Errorf("%s holds the word ring; no wording may promise a sound", name)
		}
	}
	if strings.Contains(stripCSSComments(files["official.css"]), "underline") {
		t.Errorf("official.css draws an underline; rows are buttons, never underlined links")
	}
	// The licence line the other icons carry.
	ref := p421ReadStatic(t, "icons/search.svg")
	refFirst, _, _ := strings.Cut(ref, "\n")
	for _, name := range []string{"octagon-alert.svg", "triangle-alert.svg"} {
		first, _, _ := strings.Cut(files[name], "\n")
		if first != refFirst {
			t.Errorf("%s first line %q differs from search.svg's licence line %q", name, first, refFirst)
		}
	}
}

// TestOfficialRowHoverKeepsMutedTextReadable pins the Phase 5 review fix
// WR-T06 (added 2026-10-29): a hovered laptop row fills with --color-surface,
// where the muted grey is 4.34 to 1 in the light theme, under 4.5. The area and
// "N alerts like this" lines take the normal text colour while the row is
// hovered, so they clear 4.5 to 1 in light and dark.
func TestOfficialRowHoverKeepsMutedTextReadable(t *testing.T) {
	const hover = "@media (hover: hover)"
	p16MustDecl(t, "hovered row", officialRule(t, hover, ".official-row:hover"), map[string]string{
		"background": "var(--color-surface)",
	})
	for _, head := range []string{".official-row:hover .official-row__area", ".official-row:hover .official-row__grouped"} {
		p16MustDecl(t, head, officialRule(t, hover, head), map[string]string{"color": "var(--color-text)"})
	}
	sheet := p16ParseCSS("static/css/main.css", p16ReadStatic(t, "static/css/main.css"))
	themes := map[string]map[string]string{
		"light": p16Rule(t, sheet, "", ":root").Decls,
		"dark":  p16Rule(t, sheet, "", `:root[data-theme="dark"]`).Decls,
	}
	for name, tok := range themes {
		if got := wcagContrastRatio(t, tok["--color-text"], tok["--color-surface"], name+" hovered row"); got < 4.5 {
			t.Errorf("%s: the hovered row's area text is %.2f to 1, want at least 4.5", name, got)
		}
	}
}

// TestOfficialHazardLineSitsCloseOnBothSizes pins the Phase 5 review fix IN-T05
// (added 2026-10-29): the GDACS hazard status line sits 4px under the first
// status line on the phone and on the laptop. On the laptop the first line's
// 8px bottom padding is dropped when the hazard line follows, so the gap is the
// hazard line's own 4px there too, not 12px.
func TestOfficialHazardLineSitsCloseOnBothSizes(t *testing.T) {
	p16MustDecl(t, "hazard line", officialRule(t, "", ".official-status.official-status--hazards:not([hidden])"),
		map[string]string{"padding-top": "var(--space-xs)"})
	// Amended 2026-11-26 (owner, quick 261126-wsp): on the phone every block
	// starts 16px under the one above, so the phone status line's top padding is
	// 16px. (Scoped to the phone 2026-11-27, review fix: the laptop status lines
	// keep their 8px bottom padding.)
	p16MustDecl(t, "phone first status line", officialRule(t, "", ".official-status"),
		map[string]string{"padding": "var(--space-md) var(--space-md) 0"})
	p16MustDecl(t, "laptop first status line before the hazard line",
		officialRule(t, "@media (min-width: 900px)", ".official-status:has(+ .official-status--hazards:not([hidden]))"),
		map[string]string{"padding-bottom": "0"})
}

// TestOfficialStateBoxesAreCalm pins quick 261126-wsp (owner, 2026-11-26:
// "this page looks all over the place with too much text stacked"): one left
// edge and even spacing. Empty, no area and error are the profile box of quick
// 261113-k9t, left aligned with a regular body size title; the stale notice
// and the unavailable box are the amber notice with a 16px top margin on both
// sizes (16px under the status lines on the phone, 24px on the laptop, where
// the status lines keep their 8px bottom padding; wording fixed 2026-11-27,
// review fix); the phone section ends at its last card so the credit sits 16px
// under it; the GDACS line is the box's last line; and forced colours draw the
// state box edge.
func TestOfficialStateBoxesAreCalm(t *testing.T) {
	const phone = "@media (max-width: 899.98px)"
	const laptop = "@media (min-width: 900px)"
	state := officialRule(t, "", ".official-state")
	p16MustDecl(t, ".official-state", state, map[string]string{
		"align-items": "flex-start", "justify-content": "flex-start", "gap": "0", "box-sizing": "border-box",
		"margin": "var(--space-md) var(--space-md) 0", "padding": "var(--space-lg) var(--space-md)",
		"border": "1px solid var(--color-border)", "border-radius": "12px", "background": "var(--color-bg)",
		"text-align": "left",
	})
	if _, has := state.Decls["display"]; has {
		t.Errorf(".official-state sets display; main.css gives the box its flex and the id rules keep it hidden")
	}
	p16MustDecl(t, ".official-state h2", officialRule(t, "", ".official-state h2"), map[string]string{
		"margin": "0", "color": "var(--color-text)", "font-size": "var(--font-size-body)",
		"line-height": "var(--line-height-body)", "font-weight": "var(--font-weight-regular)",
	})
	p16MustDecl(t, ".official-state p", officialRule(t, "", ".official-state p"), map[string]string{
		"margin": "var(--space-xs) 0 0", "color": "var(--color-text-muted)", "font-size": "var(--font-size-label)",
	})
	p16MustDecl(t, ".official-state .btn", officialRule(t, "", ".official-state .btn"), map[string]string{
		"margin-top": "var(--space-sm)",
	})
	p16MustDecl(t, "laptop .official-state", officialRule(t, laptop, ".official-state"), map[string]string{
		"margin": "var(--space-md) var(--space-lg) 0",
	})

	p16MustDecl(t, "phone notice", officialRule(t, "", ".official-notice:not([hidden])"), map[string]string{
		"margin": "var(--space-md) var(--space-md) 0", "border": "1px solid var(--color-severity-medium)",
		"border-radius": "8px", "background": "var(--color-severity-medium-bg)", "color": "var(--color-text)",
	})
	p16MustDecl(t, "laptop notice", officialRule(t, laptop, ".official-notice:not([hidden])"), map[string]string{
		"margin": "var(--space-md) var(--space-lg) 0",
	})
	// Amended 2026-11-27 (owner, quick 261127-lax): the amber box's title is
	// the state box title size (16px) and its line the state box line size
	// (14px), both regular in the text colour.
	p16MustDecl(t, ".official-notice__title", officialRule(t, "", ".official-notice__title"), map[string]string{
		"color": "var(--color-text)", "font-size": "var(--font-size-body)", "font-weight": "var(--font-weight-regular)",
	})
	p16MustDecl(t, ".official-notice__line", officialRule(t, "", ".official-notice__line"), map[string]string{
		"color": "var(--color-text)", "font-size": "var(--font-size-label)", "font-weight": "var(--font-weight-regular)",
	})
	p16MustDecl(t, ".official-notice__line", officialRule(t, "", ".official-notice__line"), map[string]string{
		"margin-top": "var(--space-xs)",
	})

	p16MustDecl(t, "phone section", officialRule(t, phone, ".official-section"), map[string]string{"padding-bottom": "0"})
	p16MustDecl(t, "phone As of line over no list", officialRule(t, phone, ".official-section__head:has(+ .official-list[hidden]) .place-section__line"),
		map[string]string{"margin-bottom": "0"})
	p16MustDecl(t, ".official-gdacs", officialRule(t, "", ".official-gdacs"), map[string]string{
		"margin": "0", "padding": "var(--space-sm) var(--space-lg)", "color": "var(--color-text-muted)",
		"font-size": "var(--font-size-label)", "line-height": "var(--line-height-label)",
	})
	p16MustDecl(t, "phone .official-gdacs", officialRule(t, phone, ".official-gdacs"), map[string]string{
		"margin": "var(--space-12) 0 0", "padding": "0",
	})
	p16MustDecl(t, "forced state box", officialRule(t, "@media (forced-colors: active)", ".official-state"), map[string]string{
		"border-color": "CanvasText",
	})

	// Nothing on the page is centred: no rule in official.css centres text.
	css := stripCSSComments(p421ReadStatic(t, "css/official.css"))
	if strings.Contains(css, "text-align: center") {
		t.Errorf("official.css centres text; the page has one left edge")
	}
}

// TestOfficialRecentlyEndedSection pins quick 261127-jwe (2026-11-27): GDACS
// events whose end has passed are drawn in their own section after the main
// one. The id scoped display none keeps the laptop grid of .place-section from
// beating hidden, and on the phone the first card sits 12px under the title,
// as the cards sit apart from each other. The section holds no words: the
// script writes the server's label into its title.
func TestOfficialRecentlyEndedSection(t *testing.T) {
	const phone = "@media (max-width: 899.98px)"
	p16MustDecl(t, "#official-ended[hidden]", officialRule(t, "", "#official-ended[hidden]"), map[string]string{"display": "none"})
	p16MustDecl(t, "phone ended list", officialRule(t, phone, ".official-section--ended .official-list"),
		map[string]string{"margin-top": "var(--space-12)"})
	for _, name := range []string{officialTemplate, "demo_alerts.html.tmpl"} {
		tmpl := p421ReadTemplate(t, name)
		start := strings.Index(tmpl, `id="official-ended"`)
		if start == -1 {
			t.Fatalf("%s: no Recently ended section", name)
		}
		end := strings.Index(tmpl[start:], "</section>")
		if end == -1 {
			t.Fatalf("%s: the Recently ended section is not closed", name)
		}
		body := tmpl[start : start+end]
		if words := regexp.MustCompile(`>\s*[^<\s][^<]*<`).FindString(body); words != "" {
			t.Errorf("%s: the Recently ended section holds words %q; the script writes its title", name, words)
		}
	}
}

// TestOfficialAlertsTextIsLarger pins quick 261127-lax (owner, 2026-11-27,
// looking at the redesigned page: "i see the alerts now and looks good but can
// you increase the size of the text"). The page moves onto the scale of the
// app's most readable screens: the card headline is 16px semibold (it was the
// 18px list card title size until the owner asked on 2026-11-27 to "reduce the
// size a little"), the body lines (area, issuer, the details labels and text,
// the stale notice and the unavailable box title) are 16px, and the secondary
// lines stay at 14px, the floor for everything on the page, because the phone
// footer must keep Issued and Until on one line and the laptop columns are
// pinned widths. Every size comes with its paired line height, and the 12px
// caption size is gone from official.css.
func TestOfficialAlertsTextIsLarger(t *testing.T) {
	// 1. The token sizes, read from main.css at a 16px root.
	root := p16Rule(t, p16ParseCSS("static/css/main.css", p16ReadStatic(t, "static/css/main.css")), "", ":root").Decls
	tokenPx := map[string]float64{}
	for _, name := range []string{"caption", "label", "body", "heading", "display"} {
		raw := root["--font-size-"+name]
		rem, err := strconv.ParseFloat(strings.TrimSuffix(raw, "rem"), 64)
		if err != nil || !strings.HasSuffix(raw, "rem") {
			t.Fatalf("main.css --font-size-%s is %q, want a rem value", name, raw)
		}
		tokenPx[name] = rem * 16
	}
	sizeToken := regexp.MustCompile(`^var\(--font-size-([a-z]+)\)$`)
	px := func(label, value string) (string, float64) {
		t.Helper()
		m := sizeToken.FindStringSubmatch(value)
		if m == nil {
			t.Errorf("%s: font-size %q is not one of the five size tokens", label, value)
			return "", 0
		}
		size, ok := tokenPx[m[1]]
		if !ok {
			t.Errorf("%s: font-size %q is not one of the five size tokens", label, value)
			return "", 0
		}
		return m[1], size
	}

	// 2. The exact sizes of the lines that grew.
	type pin struct {
		head, size, weight string
	}
	for _, p := range []pin{
		// Amended 2026-11-27 (owner, "reduce the size a little"): the card
		// headline is 16px semibold, no longer the 18px heading size.
		{".official-row__headline", "body", "semibold"},
		{".official-row__area", "body", ""},
		{".official-row__issuer", "body", ""},
		{".official-detail__label", "body", "semibold"},
		{".official-detail__text", "body", ""},
		{".official-notice:not([hidden])", "body", ""},
		{".official-notice__title", "body", "regular"},
		{".official-notice__line", "label", "regular"},
		{".official-columns", "label", "semibold"},
	} {
		want := map[string]string{
			"font-size":   "var(--font-size-" + p.size + ")",
			"line-height": "var(--line-height-" + p.size + ")",
		}
		if p.weight != "" {
			want["font-weight"] = "var(--font-weight-" + p.weight + ")"
		}
		p16MustDecl(t, p.head, officialRule(t, "", p.head), want)
	}
	p16MustDecl(t, ".official-columns", officialRule(t, "", ".official-columns"), map[string]string{
		"text-transform": "uppercase", "letter-spacing": "0.04em",
	})
	p16MustDecl(t, ".official-detail + .official-detail", officialRule(t, "", ".official-detail + .official-detail"),
		map[string]string{"margin-top": "var(--space-md)"})
	// Review fix: the 20px notice icon is centred on the first body line.
	p16MustDecl(t, ".official-notice__icon", officialRule(t, "", ".official-notice__icon"), map[string]string{
		"width": "20px", "height": "20px",
		"margin-top": "calc((var(--font-size-body) * var(--line-height-body) - 20px) / 2)",
	})
	// The phone card's area line keeps the text colour and takes the base size.
	p16MustDecl(t, "phone .official-card .official-row__area",
		officialRule(t, "@media (max-width: 899.98px)", ".official-card .official-row__area"),
		map[string]string{"color": "var(--color-text)"})

	// 3. The floors hold in every rule that names the element, at top level and
	// in every media block, descendant heads such as the phone card's
	// ".official-card .official-row__area" included.
	rules := p16ParseCSS(officialSheet, p16ReadStatic(t, officialSheet))
	// Amended 2026-11-27 (owner, "reduce the size a little"): the headline
	// floor is 16px, as for the body lines.
	floors := map[string]float64{
		".official-row__headline": 16,
	}
	for _, head := range []string{".official-row__area", ".official-row__issuer", ".official-detail__label",
		".official-detail__text", ".official-notice:not([hidden])", ".official-notice__title", ".official-state h2"} {
		floors[head] = 16
	}
	for _, head := range []string{".official-status", ".official-row__issued", ".official-row__until",
		".official-row__grouped", ".official-chip", ".official-badge", ".official-tag", ".official-group__label",
		".official-detail__note", ".official-gdacs", ".official-attribution", ".official-notice__line",
		".official-state p", ".official-columns"} {
		floors[head] = 14
	}
	for head, floor := range floors {
		matched := 0
		for _, r := range rules {
			names := false
			for _, part := range p16HeadParts(r.Head) {
				if part == head || strings.HasSuffix(part, " "+head) {
					names = true
					break
				}
			}
			if !names {
				continue
			}
			matched++
			value, has := r.Decls["font-size"]
			if !has {
				continue
			}
			label := r.Head
			if r.Media != "" {
				label = r.Media + " " + r.Head
			}
			if _, size := px(label, value); size < floor {
				t.Errorf("%s: font-size %s is %.0fpx, want at least %.0fpx for %s", label, value, size, floor, head)
			}
		}
		if matched == 0 {
			t.Errorf("official.css: no rule names %q", head)
		}
	}
	demoTag := p31mRule(t, "static/css/demo.css", "", ".demo-tag")
	if _, size := px("demo.css .demo-tag", demoTag.Decls["font-size"]); size < 14 {
		t.Errorf("demo.css .demo-tag: font-size is %.0fpx, want at least 14px", size)
	}

	// 4. The whole sheet: nothing under 14px, and every size with its paired
	// line height.
	sized := 0
	for _, r := range rules {
		value, has := r.Decls["font-size"]
		if !has {
			continue
		}
		sized++
		label := r.Head
		if r.Media != "" {
			label = r.Media + " " + r.Head
		}
		name, size := px(label, value)
		if name == "" {
			continue
		}
		if size < 14 {
			t.Errorf("%s: font-size %s is %.0fpx, nothing on the page is under 14px", label, value, size)
		}
		if got, want := r.Decls["line-height"], "var(--line-height-"+name+")"; got != want {
			t.Errorf("%s: line-height is %q, want %q to pair with %s", label, got, want, value)
		}
	}
	if sized < 10 {
		t.Errorf("official.css: %d rules set a font-size, want at least 10", sized)
	}

	// 5. The 12px caption size is not used anywhere in official.css.
	if strings.Contains(stripCSSComments(p16ReadStatic(t, officialSheet)), "--font-size-caption") {
		t.Errorf("official.css uses the 12px caption size; nothing on the page is under 14px")
	}
}
