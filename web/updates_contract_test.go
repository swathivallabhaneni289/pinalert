package web

// Phase 3.2 plan 08: the bell's count and list, the Updates rows of My
// activity and the one stylesheet of the phase. These tests read the shipped
// templates, stylesheet and script from the embedded trees, never a copy, so
// they can only drift with the product.

import (
	"regexp"
	"strings"
	"testing"
)

// updatesCSS returns the comment stripped text of updates.css.
func updatesCSS(t *testing.T) string {
	t.Helper()
	return stripCSSComments(p421ReadStatic(t, "css/updates.css"))
}

// updatesCSSRules parses updates.css into rules with their media preludes.
func updatesCSSRules(t *testing.T) []p16CSSRule {
	t.Helper()
	return p16ParseCSS("static/css/updates.css", p421ReadStatic(t, "css/updates.css"))
}

// TestBellCountMarkup pins UI-SPEC A1 and A4: the bell holds a hidden count
// span that is not announced, the poll interval is a literal on the button, and
// the list holds its body (loading, error, stale line, rows, the empty line)
// between the head and the footer, each once and in that order.
func TestBellCountMarkup(t *testing.T) {
	bar := p421ReadTemplate(t, "app_bar.html.tmpl")

	trigger := bellTagWith(t, bar, `id="bell-trigger"`)
	if !strings.Contains(trigger, `data-poll-interval-ms="30000"`) {
		t.Errorf("the bell button %s lacks data-poll-interval-ms=\"30000\"", trigger)
	}
	if n := strings.Count(bar, `data-poll-interval-ms="30000"`); n != 1 {
		t.Errorf("the poll interval literal appears %d times, want 1", n)
	}
	if !strings.Contains(trigger, `aria-label="Updates"`) {
		t.Errorf("the bell button keeps aria-label=\"Updates\" as its first name: %s", trigger)
	}
	count := bellTagWith(t, bar, `id="bell-count"`)
	for _, want := range []string{`<span`, `class="app-topbar__count"`, `aria-hidden="true"`, ` hidden>`} {
		if !strings.Contains(count, want) {
			t.Errorf("the count %s lacks %s", count, want)
		}
	}
	if strings.Contains(bar, "aria-live") || strings.Contains(bar, `role="status"`) {
		t.Errorf("the bell carries a live region; the number is in the button name only (Pitfall 11)")
	}
	p421InOrder(t, "the count sits inside the bell button", bar,
		`id="bell-trigger"`, `app-icon--bell`, `id="bell-count"`, `</button>`, `id="bell-list"`)

	p421InOrder(t, "bell list body", bar,
		`id="bell-list"`, `bell-list__head`,
		// Amended 2026-12-07 (owner, quick 261207-mbh: "both"): Clear all sits in
		// the head between the title and the Close control.
		`id="bell-clear"`, `aria-label="Close"`,
		// Amended 2026-12-07 (owner, quick 261207-mbh: "both"): the line a failed
		// x shows sits between the head and the body.
		`id="bell-remove-error"`,
		`id="bell-body" class="bell-list__body"`,
		`id="bell-loading" class="bell-list__loading" hidden`,
		`id="bell-error" class="bell-list__state" hidden`,
		`Couldn't load updates`, `Check your connection and try again.`, `class="bell-list__retry"`,
		`id="bell-stale" class="bell-list__stale" hidden`, `Couldn't refresh. Showing the last list.`, `class="bell-list__retry"`,
		`id="bell-rows" class="bell-list__rows" hidden`,
		`class="bell-list__empty">No updates yet`,
		`class="bell-list__all"`, `See all updates`,
		// Amended 2026-12-07 (owner, quick 261207-mbh: "both"): the Clear all box,
		// in the Log out box style, comes after the list.
		`id="bell-clear-confirm"`, `Clear all updates?`, `id="bell-clear-cancel"`, `id="bell-clear-yes"`)
	if n := strings.Count(bar, `class="skeleton-row"`); n != 3 {
		t.Errorf("the loading block holds %d skeleton rows, want 3", n)
	}
	if n := strings.Count(bar, `class="bell-list__retry"`); n != 2 {
		t.Errorf("the list has %d Try again buttons, want 2 (error and stale)", n)
	}
	// Amended 2026-12-07 (owner, quick 261207-mbh: "both"): the failed x line
	// says Couldn't remove. Try again. and the failed Clear line says Couldn't
	// clear. Try again., a third and a fourth place for the words.
	if n := strings.Count(bar, "Try again"); n != 4 {
		t.Errorf("Try again appears %d times in the bar, want 4", n)
	}
	for _, dash := range []string{"\u2013", "\u2014"} {
		if strings.Contains(bar, dash) {
			t.Errorf("app_bar.html.tmpl holds the dash %q", dash)
		}
	}
}

// updatesHiddenCapable are the classes of elements that carry the hidden
// attribute at some point, so any display rule naming them needs the guard.
// Amended 2026-12-07 (owner, quick 261207-mbh: "both"): bell-list__error, the
// failed x line, carries hidden; so does bell-list__clear, the Clear all button.
//
// Amended 2026-12-07 (owner, quick 261207-td2: "but the updates doesnt have
// clear all or x"): urow-list (hidden when the page has no rows) and urow-clear
// (the page's Clear all) carry hidden too.
var updatesHiddenCapable = []string{
	"bell-list__loading", "bell-list__state", "bell-list__stale", "bell-list__rows", "bell-list__empty",
	"app-topbar__count", "mute-control", "muted-row", "activity-hub__new", "bell-list__error", "bell-list__clear",
	"urow-list", "urow-clear",
}

// updatesAlertFillHeads are the only heads allowed to paint --color-alert-fill:
// the bell count, the unread dot and the hub tag (UI-SPEC Color, accent list).
var updatesAlertFillHeads = map[string]bool{
	".app-topbar__count:not([hidden])": true,
	".urow--new .urow__dot":            true,
	".activity-hub__new:not([hidden])": true,
}

// TestUpdatesCSSTokensOnly holds updates.css to the house rules: no dash, no
// important flag, no raw colour, no pill radius, font sizes and weights from
// the tokens, system colours only in the forced colours block, the hidden guard
// on every display rule that can meet a hidden element, and the alert fill on
// its three heads only.
func TestUpdatesCSSTokensOnly(t *testing.T) {
	raw := p421ReadStatic(t, "css/updates.css")
	for _, dash := range []string{"\u2014", "\u2013"} {
		if strings.Contains(raw, dash) {
			t.Errorf("updates.css contains a dash character %q", dash)
		}
	}
	text := stripCSSComments(raw)
	for _, banned := range []string{"!important", "rgb(", "rgba(", "hsl(", "999px", "opacity"} {
		if strings.Contains(text, banned) {
			t.Errorf("updates.css contains %q", banned)
		}
	}
	if m := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b`).FindString(text); m != "" {
		t.Errorf("updates.css contains the hex colour %q", m)
	}

	sizes := map[string]bool{
		"var(--font-size-caption)": true, "var(--font-size-label)": true,
		"var(--font-size-body)": true, "var(--font-size-heading)": true, "var(--font-size-display)": true,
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

	// System colour keywords belong inside the forced colors block only.
	outside := text
	spans := p408MediaSpans(text, "(forced-colors: active)")
	if len(spans) != 1 {
		t.Errorf("updates.css holds %d forced colors blocks, want 1", len(spans))
	}
	for i := len(spans) - 1; i >= 0; i-- {
		outside = outside[:spans[i][0]] + outside[spans[i][2]:]
	}
	if m := regexp.MustCompile(`\b(CanvasText|LinkText|GrayText|ButtonFace|ButtonText|Canvas|Highlight)\b`).FindString(outside); m != "" {
		t.Errorf("system colour %s appears outside a forced colors block", m)
	}

	for _, r := range updatesCSSRules(t) {
		for _, part := range p16HeadParts(r.Head) {
			if _, has := r.Decls["display"]; has {
				for _, class := range updatesHiddenCapable {
					// A class name followed by a name character is another class
					// (.muted-row__title is not .muted-row).
					named := regexp.MustCompile(`\.` + regexp.QuoteMeta(class) + `($|[^A-Za-z0-9_-])`).MatchString(part)
					if named && !strings.Contains(part, ":not([hidden])") {
						t.Errorf("%q declares display without :not([hidden]) but %s can carry hidden", r.Head, class)
					}
				}
			}
			if v := r.Decls["background"]; strings.Contains(v, "--color-alert-fill") && !updatesAlertFillHeads[part] {
				t.Errorf("%q paints --color-alert-fill; only the bell count, the unread dot and the hub tag may (UI-SPEC Color)", part)
			}
		}
	}
	for head := range updatesAlertFillHeads {
		found := false
		for _, r := range updatesCSSRules(t) {
			for _, part := range p16HeadParts(r.Head) {
				if part == head && strings.Contains(r.Decls["background"], "--color-alert-fill") {
					found = true
				}
			}
		}
		if !found {
			t.Errorf("no rule %q paints the alert fill", head)
		}
	}
}

// TestUpdatesStackClearAll pins quick 261207-wgp (owner, 2026-12-07: "just add
// the updates to my activity now"): the absolute Clear all belongs to the
// Updates screen alone, so it never floats against the page on the laptop
// stack, where Clear all sits in the Updates part head on the title's line.
//
// Amended 2026-12-07 (owner, of the laptop stack: "Just like keep it as like,
// updates and an arrow"): the stack draws Updates as one row with its arrow,
// so it has no Updates head and no Clear all; Clear all stays on the Updates
// screen alone, and no rule styles a stacked Updates part.
func TestUpdatesStackClearAll(t *testing.T) {
	const stack = `main.profile-page:not([data-part="updates"]) .activity-part--updates`
	var sawAbsolute bool
	for _, r := range updatesCSSRules(t) {
		for _, part := range p16HeadParts(r.Head) {
			if strings.Contains(part, "urow-clear") && strings.Contains(r.Decls["position"], "absolute") {
				sawAbsolute = true
				if !strings.Contains(part, `[data-part="updates"]`) || strings.Contains(part, `:not([data-part="updates"])`) {
					t.Errorf("%q positions Clear all absolutely but is not scoped to the Updates screen", part)
				}
			}
			if strings.HasPrefix(part, stack) {
				t.Errorf("%q styles a stacked Updates part, which the laptop no longer draws", part)
			}
		}
	}
	if !sawAbsolute {
		t.Errorf("updates.css lacks the absolute Clear all scoped to the Updates screen")
	}
}

// updatesTouchControls are the controls of this plan and the ones it styles for
// later plans; each must reach 44px through a rule of updates.css that names it.
// Amended 2026-12-07 (owner, quick 261207-mbh: "both"): .bell-row__remove, the
// x on each row, is 44px, and so is .bell-list__clear, the Clear all button.
//
// Amended 2026-12-07 (owner, quick 261207-td2: "but the updates doesnt have
// clear all or x"): .urow__remove and .urow-clear, the same two controls on the
// Updates page, are 44px too.
var updatesTouchControls = []string{
	".bell-row", ".bell-list__retry", ".urow__link", ".mute-control", ".place-select", ".bell-row__remove", ".bell-list__clear",
	".urow__remove", ".urow-clear",
}

// TestUpdatesControlsMeetTouchTarget pins UI-SPEC Spacing: every row that is a
// link or control, the mute control and the select are at least 44px high.
func TestUpdatesControlsMeetTouchTarget(t *testing.T) {
	rules := updatesCSSRules(t)
	tokens := layoutLengthTokens(t)
	for _, control := range updatesTouchControls {
		best := 0.0
		named := 0
		for _, r := range rules {
			if strings.Contains(r.Media, "forced-colors") {
				continue
			}
			for _, raw := range p16HeadParts(r.Head) {
				compound, ok := layoutLastCompound(raw)
				if !ok || !touchRuleNames(compound, control) {
					continue
				}
				named++
				for _, prop := range []string{"min-height", "height"} {
					if value, has := r.Decls[prop]; has {
						if px := touchValue(value, tokens); px > best {
							best = px
						}
					}
				}
			}
		}
		if named == 0 {
			t.Errorf("%s: no rule of updates.css names this control", control)
			continue
		}
		if best < 44 {
			t.Errorf("%s: the largest height or min-height declared is %.0fpx, want 44px or more", control, best)
		}
	}
	// The head and the footer of the bell list are 48px.
	for _, head := range []string{".bell-list__head", ".bell-list__all"} {
		found := false
		for _, r := range rules {
			if r.Head == head && touchValue(r.Decls["min-height"], tokens) >= 48 {
				found = true
			}
		}
		if !found {
			t.Errorf("%s has no min-height of 48px in updates.css (UI-SPEC D12)", head)
		}
	}
}

// updatesBellPages are the four templates that draw the top bar.
var updatesBellPages = []string{"index.html.tmpl", "profile.html.tmpl", "settings.html.tmpl", "alerts.html.tmpl"}

// TestUpdatesLoadedOnTheFourBellPages pins the page wiring: each page links the
// stylesheet once before phone.css and loads the script once, after app-bar.js,
// so the click listener that reads the open state runs after the one that opens.
func TestUpdatesLoadedOnTheFourBellPages(t *testing.T) {
	for _, name := range updatesBellPages {
		tmpl := p421ReadTemplate(t, name)
		if n := strings.Count(tmpl, "/static/css/updates.css"); n != 1 {
			t.Errorf("%s links updates.css %d times, want 1", name, n)
		}
		if n := strings.Count(tmpl, "/static/js/updates.js"); n != 1 {
			t.Errorf("%s loads updates.js %d times, want 1", name, n)
		}
		p421InOrder(t, name+" stylesheet order", tmpl,
			`/static/css/updates.css?v={{.AssetVersion}}`, `/static/css/phone.css?v={{.AssetVersion}}`)
		p421InOrder(t, name+" script order", tmpl,
			`/static/js/app-bar.js?v={{.AssetVersion}}" defer`, `/static/js/updates.js?v={{.AssetVersion}}" defer`)
	}
}

// TestUpdatesPartMarkup pins UI-SPEC B1 to B3 on the My activity template: the
// Updates branch of the part body draws urow rows (never report rows, which
// activity.js would upgrade), the error block, the cut line and the hub row's
// red tag, with every word written once.
func TestUpdatesPartMarkup(t *testing.T) {
	tmpl := p421ReadTemplate(t, "profile.html.tmpl")

	start := strings.Index(tmpl, `{{else if and (eq .Key "updates") .UpdatesFailed}}`)
	end := strings.Index(tmpl, `<div class="empty-state profile-empty-state activity-empty">`)
	if start == -1 || end == -1 || end < start {
		t.Fatal("profile.html.tmpl has no Updates branch between the report rows and the shared empty state")
	}
	branch := tmpl[start:end]

	p421InOrder(t, "the Updates branch", branch,
		`id="updates-error"`, `Couldn't load updates`, `>Check your connection and try again.`, `class="activity-retry" href="/profile?part=updates"`, `Try again`,
		`{{else if and (eq .Key "updates") .Updates}}`,
		`<ul class="urow-list" id="updates-rows">`, `{{range .Updates}}`, `<li class="urow`, `data-update-id="{{.ID}}"`,
		`class="urow__link"`, `class="urow__dot"`, `class="urow__text"`, `class="urow__event">{{.Event}}`,
		`{{if .ReportLine}}`, `class="urow__line"`, `{{if .Category}}`, `class="urow__what"`, `urow__sev {{.SeverityClass}}`,
		`{{if .Trust}}`, `class="urow__trust"`, `class="urow__when">{{.When}}`,
		`</ul>`, `{{if .UpdatesCut}}`, `class="urow-cut">Showing the newest 50.`)
	for _, want := range []string{`urow--new`, `urow--plain`, `{{if .Href}}<a class="urow__link" href="{{.Href}}" aria-label="{{.Label}}">`} {
		if !strings.Contains(branch, want) {
			t.Errorf("the Updates branch lacks %q", want)
		}
	}
	for _, banned := range []string{`report-row`, `profile-report-list`, `activity-card`, `data-report-id`, `data-trust`} {
		if strings.Contains(branch, banned) {
			t.Errorf("the Updates branch holds %q; update rows are not report rows (activity.js upgrades those)", banned)
		}
	}
	if n := strings.Count(tmpl, `id="updates-rows"`); n != 1 {
		t.Errorf("the template writes id=\"updates-rows\" %d times, want 1", n)
	}
	// The hub row: the red tag stood in for the count while anything was unread.
	// Amended 2026-11-17 (quick 261117-vuf, owner on the 7.1 UAT): Updates is no
	// hub row now, only the screen the bell's See all updates opens, so the hub
	// writes no new tag and the hub is not drawn on that screen.
	//
	// Amended 2026-12-07 (quick 261207-wgp, owner: "just add the updates to my
	// activity now"): Updates is the first hub row again, so the hub writes the
	// new tag once, in place of the count while anything is unread. The hub is
	// still not drawn on the Updates screen.
	//
	// Amended 2026-12-08 (owner: "everything in my activity should like updates
	// and small arrow to open"): the laptop draws the same list, so the hub row is
	// still the one place the tag is written, and the Updates section is drawn on
	// the Updates screen alone.
	if n := strings.Count(tmpl, "activity-hub__new"); n != 1 {
		t.Errorf("the template writes activity-hub__new %d times, want 1 (the hub row)", n)
	}
	p421InOrder(t, "the Updates section on its screen alone", tmpl,
		`{{if or (ne .Key "updates") (eq $.CurrentPart "updates")}}`, `<section class="activity-part activity-part--{{.Key}}"`)
	p421InOrder(t, "the hub row tag", tmpl,
		`{{if ne .CurrentPart "updates"}}`, `<nav class="activity-hub"`,
		`{{if .ShowCount}}{{if and (eq .Key "updates") .NewCount}}`, `<span class="activity-hub__new">{{.NewCount}} new</span>`,
		`{{else}}<span class="activity-hub__count">{{.Count}}</span>{{end}}`)
	// The shared empty state is still written once for the row parts.
	if n := strings.Count(tmpl, `<h3>{{.EmptyTitle}}</h3>`); n != 2 {
		t.Errorf("the empty title is written %d times, want 2 (row parts and Ended nearby)", n)
	}
	for _, dash := range []string{"\u2013", "\u2014"} {
		if strings.Contains(tmpl, dash) {
			t.Errorf("profile.html.tmpl holds the dash %q", dash)
		}
	}
}

// TestUpdatesScriptContract pins D-04 and the boundary rules of the bell
// script on its comment stripped code: one request call here, two in app.js and
// none in app-bar.js; the two addresses, the refresh event and the page events;
// text written only with textContent; no markup parsing sink; no use of the
// Pinalert global; no live region; no dash anywhere.
func TestUpdatesScriptContract(t *testing.T) {
	raw := p421ReadStatic(t, "js/updates.js")
	code, bad := scanJSComments(raw)
	if bad {
		t.Fatal("updates.js holds an unterminated string, template or comment, or a regular expression with a quote")
	}
	if n := strings.Count(code, "fetch("); n != 1 {
		t.Errorf("updates.js holds %d request calls, want exactly 1 (one helper, both addresses)", n)
	}
	if n := strings.Count(stripJSComments(p421ReadStatic(t, "js/app.js")), "fetch("); n != 2 {
		t.Errorf("app.js holds %d fetch( calls, want exactly 2 (D-04: the bell does not touch it)", n)
	}
	if n := strings.Count(stripJSComments(p421ReadStatic(t, "js/app-bar.js")), "fetch("); n != 0 {
		t.Errorf("app-bar.js holds %d fetch( calls, want none", n)
	}
	// Amended 2026-12-07 (owner, quick 261207-mbh: "both"): the x sends
	// POST /api/updates/dismiss through the same one helper, and Clear all sends
	// POST /api/updates/clear through it too.
	for _, want := range []string{
		"/api/updates", "/api/updates/read", "/api/updates/dismiss", "/api/updates/clear", "pinalert:updates-refresh", "textContent",
		"visibilitychange", "pageshow", "data-poll-interval-ms", "setAttribute", "createElement",
	} {
		if !strings.Contains(code, want) {
			t.Errorf("updates.js lacks %q", want)
		}
	}
	for _, banned := range []string{
		"innerHTML", "outerHTML", "insertAdjacentHTML", "document.write", "DOMParser", "createContextualFragment",
		"eval(", "new Function",
		"aria-live", "aria-atomic", `role="status"`, `role="alert"`,
		"location.href", "location.assign", "location.replace", "window.open",
	} {
		if strings.Contains(code, banned) {
			t.Errorf("updates.js uses %q", banned)
		}
	}
	if regexp.MustCompile(`\bPinalert\b`).MatchString(code) {
		t.Errorf("updates.js uses the Pinalert global; it must work on pages where app.js does not run")
	}
	for _, dash := range []string{"\u2013", "\u2014"} {
		if strings.Contains(raw, dash) {
			t.Errorf("updates.js holds the dash %q", dash)
		}
	}
	// A row address is the fixed path plus a checked id and nothing else.
	if !strings.Contains(code, `'/?report='`) || !strings.Contains(code, "ID_PATTERN") {
		t.Errorf("updates.js must build the row address from '/?report=' and the checked id")
	}
	// Amended 2026-12-07 (quick 261207-imq): the follower row opens a profile, so
	// a row address is a checked id or a checked profile path, nothing else.
	if !strings.Contains(code, "PROFILE_PATH") {
		t.Errorf("updates.js must check a follower row's profile path against PROFILE_PATH")
	}
	// Amended 2026-12-07 (owner: "it should just say liked your comment"; quick
	// 261207-niy): the like row opens a comment address, so a row address is a
	// checked id address, a checked profile path or a checked comment address,
	// nothing else.
	if !strings.Contains(code, "KIND_COMMENT_LIKED") || !strings.Contains(code, `'&comment='`) {
		t.Errorf("updates.js must build a like row's address from KIND_COMMENT_LIKED and '&comment=' with checked ids")
	}
}

// TestUpdatesPageControlsMarkup pins the x and Clear all on the Updates page of
// My activity (quick 261207-td2, owner 2026-12-07: "but the updates doesnt have
// clear all or x"): each li carries the created_at the script sends back, the x
// is the li's last child after the row element, never inside the link, and the
// page's failure line, cut line and hidden empty state each exist once.
func TestUpdatesPageControlsMarkup(t *testing.T) {
	tmpl := p421ReadTemplate(t, "profile.html.tmpl")

	start := strings.Index(tmpl, `{{else if and (eq .Key "updates") .Updates}}`)
	end := strings.Index(tmpl, `<div class="empty-state profile-empty-state activity-empty">`)
	if start == -1 || end == -1 || end < start {
		t.Fatal("profile.html.tmpl has no Updates branch between the report rows and the shared empty state")
	}
	branch := tmpl[start:end]

	p421InOrder(t, "the page row and its x", branch,
		`data-update-id="{{.ID}}" data-created-at="{{.CreatedAt}}"`,
		`{{if .Href}}</a>{{else if .ReviewReportID}}</button>{{else}}</div>{{end}}`,
		`<button type="button" class="urow__remove" data-remove="{{.ID}}" aria-label="{{.RemoveLabel}}">`,
		`</li>`)
	for _, once := range []string{`id="updates-remove-error"`, `id="updates-empty"`, `id="updates-cut"`, `id="updates-empty-title"`} {
		if n := strings.Count(branch, once); n != 1 {
			t.Errorf("the Updates branch writes %s %d times, want 1", once, n)
		}
	}
	// The script reads the line and the empty state by these ids and words.
	p421InOrder(t, "the failure line before the list", branch,
		`id="updates-remove-error"`, `data-failed="Couldn't remove. Try again."`, `data-failed-clear="Couldn't clear. Try again."`, ` hidden>`,
		`<ul class="urow-list" id="updates-rows">`)
	if !strings.Contains(branch, `<div class="empty-state profile-empty-state activity-empty" id="updates-empty" hidden>`) {
		t.Errorf("the Updates branch lacks the hidden updates-empty block")
	}
	// A listed moderator uses both controls as in the bell, so no read only
	// condition wraps them (design call 11).
	if strings.Contains(branch, "ViewOnly") {
		t.Errorf("the Updates branch holds ViewOnly; the x and Clear all stay open to a listed moderator")
	}

	// Clear all: once, in the Updates head, only while the part has rows.
	// Amended 2026-12-09 (owner: "you can remove lines - Reports you said are
	// true. and similar ones"): the part line before it is gone.
	if n := strings.Count(tmpl, `id="updates-clear"`); n != 1 {
		t.Errorf("the template writes id=\"updates-clear\" %d times, want 1", n)
	}
	p421InOrder(t, "Clear all in the head", tmpl,
		`class="activity-part__head"`,
		`{{if and (eq .Key "updates") .Updates}}<button type="button" class="urow-clear" id="updates-clear">Clear all</button>{{end}}`,
		`class="activity-part__body"`)

	// No read only rule of main.css names either control.
	mainCSS := p421ReadStatic(t, "css/main.css")
	for _, line := range strings.Split(mainCSS, "\n") {
		if strings.Contains(line, "data-read-only") && (strings.Contains(line, "urow__remove") || strings.Contains(line, "urow-clear")) {
			t.Errorf("main.css hides a page control in the read only view: %s", strings.TrimSpace(line))
		}
	}
}

// TestUpdatesDemoSeam pins the Demo wiring of the bell (quick 261208-wsz plan
// 03, 2026-12-09, owner: "yes build both"). The four real addresses and the real
// report prefix stay as the declared defaults, so a real page is unchanged; on a
// page that says data-demo="1" the script reads its addresses from the page's
// Demo API base and the bell's data-report-href, each checked against a closed
// pattern, and it starts nothing when either check fails. Every Demo template
// loads the bell's stylesheet and script in the real pages' order.
func TestUpdatesDemoSeam(t *testing.T) {
	code := stripJSComments(p421ReadStatic(t, "js/updates.js"))
	for _, want := range []string{
		"var LIST_URL = '/api/updates';", "var READ_URL = '/api/updates/read';",
		"var DISMISS_URL = '/api/updates/dismiss';", "var CLEAR_URL = '/api/updates/clear';",
		"var REPORT_HREF = '/?report=';",
		`/^\/demo\/api\/v\/[A-Za-z0-9_-]{22}$/`,
		`/^\/demo\?(?:[A-Za-z0-9_-]+=[A-Za-z0-9_-]*&)*report=$/`,
		"data-api-base", "data-report-href", "data-demo", "PinalertApiBase",
		"'/updates'", "'/updates/read'", "'/updates/dismiss'", "'/updates/clear'",
		"if (!demoPageOk)", "plainOnly",
	} {
		if !strings.Contains(code, want) {
			t.Errorf("updates.js lacks %q", want)
		}
	}
	// The row address is built from REPORT_HREF only: no second '/?report=' literal.
	if n := strings.Count(code, `'/?report='`); n != 1 {
		t.Errorf("updates.js holds the '/?report=' literal %d times, want 1 (the REPORT_HREF default)", n)
	}
	for _, name := range []string{"demo.html.tmpl", "demo_alerts.html.tmpl", "demo_activity.html.tmpl",
		"demo_person.html.tmpl", "demo_people_list.html.tmpl", "demo_settings.html.tmpl", "demo_settings_list.html.tmpl"} {
		tmpl := p421ReadTemplate(t, name)
		if n := strings.Count(tmpl, "/static/css/updates.css"); n != 1 {
			t.Errorf("%s links updates.css %d times, want 1", name, n)
		}
		if n := strings.Count(tmpl, "/static/js/updates.js"); n != 1 {
			t.Errorf("%s loads updates.js %d times, want 1", name, n)
		}
		p421InOrder(t, name+" stylesheet order", tmpl,
			`/static/css/updates.css?v={{.AssetVersion}}`, `/static/css/phone.css?v={{.AssetVersion}}`)
		p421InOrder(t, name+" script order", tmpl,
			`/static/js/app-bar.js?v={{.AssetVersion}}" defer`, `/static/js/updates.js?v={{.AssetVersion}}" defer`, `/static/js/demo.js?v={{.AssetVersion}}" defer`)
	}
}
