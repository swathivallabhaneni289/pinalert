package web

// comments_side_contract_test.go pins quick 261128-0cw (owner, 2026-11-28 and
// 29: "i like side version and i wamt smaller ver of flag in the side ver i
// like the phone ver"): the comments open in a column beside the laptop
// report panel and full screen on a phone, from a Comments button beside an
// icon only Share. The node tests (report_page_test.mjs,
// comments_resize_test.mjs, comment_escape_test.mjs, report_view_test.mjs)
// run the behaviour; this file pins the parts a stylesheet or a careless edit
// could undo. Helpers carry the prefix c0cw.

import (
	"strings"
	"testing"
)

const c0cwPane = "html[data-report-panel] .leaflet-container .leaflet-detail-pane"

// TestCommentsColumnBesideThePanel pins the laptop column: the map narrows
// while it is open (never covered), and the column sits right beside the
// 520px panel at clamp(360px, 28vw, 400px) wide, under the top bar, the full
// height of the content region.
//
// Amended 2026-11-30 (quick 261130-nrw): the map narrows only from 1320px;
// below that the column lies over it (comments_over_contract_test.go).
func TestCommentsColumnBesideThePanel(t *testing.T) {
	const media = "min-width: 900px"
	rules := commentRules(t, "static/css/report-panel.css")
	token := p16Rule(t, rules, media, "html[data-report-panel]")
	if token.Decls["--comments-col"] != "clamp(360px, 28vw, 400px)" {
		t.Errorf("--comments-col is %q, want clamp(360px, 28vw, 400px)", token.Decls["--comments-col"])
	}
	grid := p16Rule(t, rules, media, `html[data-report-panel][data-comments-open="column"]:not([data-comments-over]) .app-shell`)
	if grid.Decls["grid-template-columns"] != "calc(520px + var(--comments-col)) minmax(0, 1fr)" {
		t.Errorf("the grid with the column open is %q; the map must give the column its room", grid.Decls["grid-template-columns"])
	}
	column := p16Rule(t, rules, media, c0cwPane+" .leaflet-popup .report-comments:not([hidden])")
	p16MustDecl(t, "the column", column, map[string]string{
		"position":       "fixed",
		"left":           "520px",
		"width":          "var(--comments-col)",
		"top":            "calc(var(--disclaimer-bar-height) + var(--app-topbar-height))",
		"height":         "calc(100dvh - var(--disclaimer-bar-height) - var(--app-topbar-height))",
		"display":        "flex",
		"flex-direction": "column",
		"border-right":   "1px solid var(--color-border)",
		"background":     "var(--color-bg)",
	})
	head := p16Rule(t, rules, media, c0cwPane+" .report-comments .report-page .comments .comments__head:not([hidden])")
	p16MustDecl(t, "the head row", head, map[string]string{
		"position": "sticky", "top": "0", "min-height": "var(--touch-target-min)",
		"border-bottom": "1px solid var(--color-border)",
	})
}

// TestCommentsHostOutsideTheScroller pins where the host lives: map.js puts
// it in the popup container as its last child, beside the scrolling wrapper,
// before the page opens, and report-page.js builds it once with the mount
// that keeps the report-page scope.
func TestCommentsHostOutsideTheScroller(t *testing.T) {
	mapJS := p13CodeLines(p13ReadStatic(t, "static/js/map.js"))
	open := jsFunctionBody(t, mapJS, "onPopupOpen(evt)")
	p13Ordered(t, open, "onPopupOpen", "cards[id].page.commentsHost", "container.lastChild !== commentsHost",
		"container.appendChild(commentsHost)", "cards[id].page.open()")
	page := p13CodeLines(p13ReadStatic(t, "static/js/report-page.js"))
	p13MustContain(t, "report-page.js", page,
		"element('div', 'report-comments')",
		"element('div', 'report-page report-page__comments')",
		"closeLabel: CLOSE_COMMENTS_LABEL",
		"toggle.setAttribute('aria-controls', host.id)",
		"COMMENTS_ATTRIBUTE = 'data-comments-open'")
	p13MustNotContain(t, "report-page.js", page, "el.appendChild(comments)", "data-escape-first")
}

// TestCommentsEscapeLevel pins P5: an open comments column or sheet closes on
// Escape after an open More menu or a held reply (their own handlers, marked
// data-escape-first), after the Being checked line and the resolve confirm,
// and before the popup itself.
func TestCommentsEscapeLevel(t *testing.T) {
	trust := p13CodeLines(p13ReadStatic(t, "static/js/trust.js"))
	body := jsFunctionBody(t, trust, "closeOneLevel()")
	p13Ordered(t, body, "closeOneLevel",
		"active.closest('[data-escape-first]')",
		"closeCheckLine()",
		"PinalertVotes.cancelResolveConfirm(owner)",
		"closeCommentsLevel(owner)",
		"return closePopupLevel(owner, focusInside || isPopupMarker(active))")
	level := jsFunctionBody(t, trust, "closeCommentsLevel(popupEl)")
	p13MustContain(t, "closeCommentsLevel", level, "'.report-comments'", "host.hidden", "'.comments__close-button'", "button.click()")
}

// TestCommentsButtonLook pins the Comments button: a 44px outlined button on
// the page colour with the message glyph, reading as on (the surface fill and
// the muted edge) while the comments are open.
func TestCommentsButtonLook(t *testing.T) {
	rules := commentRules(t, "static/css/report-page.css")
	btn := p16Rule(t, rules, "", ".popup-card__actions .report-page__comments-toggle:not([hidden])")
	p16MustDecl(t, "the Comments button", btn, map[string]string{
		"min-height": "var(--touch-target-min)", "border": "1px solid var(--color-border)",
		"border-radius": "8px", "background": "var(--color-bg)",
	})
	// Amended 2026-11-28 (owner, quick 261128-0cw), review: the on head carries
	// the generic .vote-btn hover chain, so it outranks trust.css's grey hover
	// (TestCommentsButtonOutranksGenericHover).
	on := p16Rule(t, rules, "", c0cwToggleOn)
	p16MustDecl(t, "the Comments button while open", on, map[string]string{
		"background": "var(--color-surface)", "border-color": "var(--color-text-muted)",
	})
	glyph := p16Rule(t, rules, "", ".popup-card__actions .report-page__comments-toggle:not([hidden])::before")
	if !strings.Contains(glyph.Decls["mask"], "message-square.svg") {
		t.Errorf("the Comments glyph is %q, want the message-square icon", glyph.Decls["mask"])
	}
	x := p16Rule(t, commentRules(t, "static/css/comments.css"), "", ".leaflet-container .report-page .comments .comments__close-button:not([hidden])")
	p16MustDecl(t, "the Close comments button", x, map[string]string{
		"width": "var(--touch-target-min)", "height": "var(--touch-target-min)",
	})
}

const c0cwPhonePane = ".leaflet-container .leaflet-detail-pane"

// TestCommentsSheetOnThePhone pins the phone sheet (task 2): the host covers
// the whole screen over the report (the bottom bar included), the section is
// its one scroller with the head row stuck at the top and the box stuck at
// the foot clear of the home indicator, and the floating Back, the bell and
// the gear step aside while it is open.
func TestCommentsSheetOnThePhone(t *testing.T) {
	const media = "max-width: 899.98px"
	rules := commentRules(t, "static/css/phone.css")
	sheet := p16Rule(t, rules, media, c0cwPhonePane+" .leaflet-popup .report-comments:not([hidden])")
	p16MustDecl(t, "the sheet", sheet, map[string]string{
		"position": "fixed", "top": "0", "right": "0", "bottom": "0", "left": "0",
		"display": "flex", "flex-direction": "column", "background": "var(--color-bg)",
	})
	scroller := p16Rule(t, rules, media, c0cwPhonePane+" .report-comments .report-page .comments:not([hidden])")
	p16MustDecl(t, "the sheet's scroller", scroller, map[string]string{
		"overflow-y": "auto", "overscroll-behavior": "contain", "min-height": "0",
	})
	head := p16Rule(t, rules, media, c0cwPhonePane+" .report-comments .report-page .comments .comments__head:not([hidden])")
	p16MustDecl(t, "the sheet's head row", head, map[string]string{
		"position": "sticky", "top": "0",
		"min-height": "calc(var(--touch-target-min) + var(--space-md))",
		"padding":    "env(safe-area-inset-top, 0px) var(--space-sm) 0 var(--space-md)",
	})
	box := p16Rule(t, rules, media, c0cwPhonePane+" .report-comments .report-page .comments .composer:not([hidden])")
	p16MustDecl(t, "the sheet's box", box, map[string]string{
		"position": "sticky", "bottom": "0", "margin": "auto 0 0",
		"padding": "var(--space-12) var(--space-md) calc(var(--space-md) + env(safe-area-inset-bottom, 0px))",
	})
	aside := p16Rule(t, rules, media, `html[data-comments-open="sheet"] body > .top-chrome, html[data-comments-open="sheet"] .leaflet-container .leaflet-detail-pane .leaflet-popup a.leaflet-popup-close-button`)
	p16MustDecl(t, "the top chrome and Back while the sheet is open", aside, map[string]string{"visibility": "hidden"})
}

// TestCommentsSheetDialogScript pins the sheet's dialog rules in
// report-page.js (P12) and its history entry in map.js (P11): the host is a
// modal dialog named by the heading; a close takes inert away before the
// dialog marks and before any focus move; the browser's back closes the sheet
// first; and the history rules live in the report view section, which the
// node tests cut out.
func TestCommentsSheetDialogScript(t *testing.T) {
	page := p13CodeLines(p13ReadStatic(t, "static/js/report-page.js"))
	open := jsFunctionBody(t, page, "openSheet()")
	p13MustContain(t, "openSheet", open, "setAttribute('role', 'dialog')", "setAttribute('aria-modal', 'true')",
		"setAttribute('aria-labelledby', title.id)", "sib.setAttribute('inert', '')", "followViewport()", "title.focus({ preventScroll: true })")
	closeBody := jsFunctionBody(t, page, "closeSheet()")
	p13Ordered(t, closeBody, "closeSheet", "removeAttribute('inert')", "host.removeAttribute('role')", "host.removeAttribute('aria-modal')")
	closeComments := jsFunctionBody(t, page, "closeComments(reason)")
	p13Ordered(t, closeComments, "closeComments", "closeSheet()", "clearRootMark()", "toggle.focus({ preventScroll: true })")
	p13MustContain(t, "report-page.js", page, "host.addEventListener('keydown', onSheetKey, true)")

	mapJS := p13ReadStatic(t, "static/js/map.js")
	start := strings.Index(mapJS, "// ---- The report view and its address (plan 39)")
	end := strings.Index(mapJS, "// ---- End of the report view (plan 39)")
	if start < 0 || end < start {
		t.Fatal("map.js lost its report view section markers")
	}
	view := mapJS[start:end]
	for _, want := range []string{"var SHEET_KEY = 'pinalertComments'", "function noteSheetChange(id, open, reason, close)", "window.history.go(-2)", "sheetBackPending = true"} {
		if !strings.Contains(view, want) {
			t.Errorf("the report view section has no %q", want)
		}
	}
	lines := p13CodeLines(mapJS)
	pop := jsFunctionBody(t, lines, "onReportPopState()")
	p13Ordered(t, pop, "onReportPopState", "if (sheetBackPending)", "sheet.close()", "hideReportGone(false)", "Pinalert.openReport(key)")
}

// TestSmallFlagKeepsConfirmWhereItWas pins P8 (task 3): the full report's
// Flag is a 44px outlined button at the right end of the badge row whose
// block margins take back exactly what it is taller than the row's 32px
// minimum, so the row keeps its height and Confirm sits no lower than before.
// No rule scoped to the detail pane raises the row's minimum height or its
// bottom margin.
func TestSmallFlagKeepsConfirmWhereItWas(t *testing.T) {
	trust := commentRules(t, "static/css/trust.css")
	const flagHead = ".leaflet-container .leaflet-detail-pane .popup-card__pills > .flag-control:not([hidden])"
	flag := p16Rule(t, trust, "", flagHead)
	const half = "calc((32px - var(--touch-target-min)) / 2)"
	// Amended 2026-12-01 (owner, gsd-fast, "reduce the size of the flag it
	// looks too big"): the box is 32px with label words and no block margins;
	// an invisible ::after reaches half the difference above and below, so the
	// tap area stays 44px and the row keeps its 32px.
	// Then "maybe keep a symbol": a 32px square with the glyph only; the word
	// stays as the text (font-size 0), so it is still the accessible name, and
	// the ::after reaches out on every side for a 44 by 44 tap area.
	p16MustDecl(t, "the small Flag", flag, map[string]string{
		"position":    "relative",
		"width":       "32px",
		"min-height":  "32px",
		"margin":      "0 0 0 auto",
		// Amended 2026-12-07 (owner, quick 261207-t68: "remove those boxes for comment and flag"): no outline and no fill.
		"border":      "0",
		"background":  "transparent",
		"font-size":   "0",
		"white-space": "nowrap",
	})
	hit := p16Rule(t, trust, "", flagHead+"::after")
	p16MustDecl(t, "the small Flag's tap area", hit, map[string]string{
		"position": "absolute",
		"inset":    half,
	})
	header := p16Rule(t, trust, "", ".popup-card__header:not([hidden])")
	if header.Decls["min-height"] != "32px" {
		t.Errorf("the badge row's minimum height is %q, want 32px (Flag's margins are worked out from it)", header.Decls["min-height"])
	}
	// 44px plus two margins of (32 - 44) / 2 is 32px, the row's minimum.
	const touch, row = 44, 32
	if touch+2*((row-touch)/2) != row {
		t.Errorf("the small Flag's outer height is not the badge row's minimum")
	}
	flagged := p16Rule(t, trust, "", ".leaflet-container .leaflet-detail-pane .popup-card__pills > .flag-control[aria-disabled=\"true\"]:not([hidden])")
	// Amended 2026-12-07 (owner, quick 261207-t68: "remove those boxes for comment and flag"): with no outline to drop, Flagged shows the word Flagged beside the glyph, so the states differ by more than colour.
	p16MustDecl(t, "the small Flag when flagged", flagged, map[string]string{"width": "auto", "font-size": "var(--font-size-label)", "cursor": "default"})
	pills := p16Rule(t, trust, "", ".leaflet-container .leaflet-detail-pane .popup-card__pills:not([hidden])")
	p16MustDecl(t, "the badge row in the full report", pills, map[string]string{"padding-right": "0"})
	for _, file := range []string{"static/css/trust.css", "static/css/report-panel.css", "static/css/phone.css"} {
		for _, r := range commentRules(t, file) {
			if !strings.Contains(r.Head, "leaflet-detail-pane") || !strings.Contains(r.Head, "popup-card__header") {
				continue
			}
			// Amended 2026-12-01 (owner, quick 261201-juk): the reporter's line
			// is an item of the badge row in the full report and takes back the
			// 12px it is taller with the same block margins as the small Flag,
			// so the row keeps its 32px. Its rules style the line and the
			// badges beside it, not the row.
			if strings.Contains(r.Head, "popup-card__header > a.popup-card__reporter") {
				if m, ok := r.Decls["margin"]; ok && m != half+" 0" {
					t.Errorf("%s (%q) sets the reporter line's margin to %q in the full report; want %q so Confirm stays put", file, r.Head, m, half+" 0")
				}
				for _, name := range []string{"min-height", "height", "padding"} {
					if v, ok := r.Decls[name]; ok {
						t.Errorf("%s (%q) sets the reporter line's %s to %q in the full report; Confirm would move down", file, r.Head, name, v)
					}
				}
				continue
			}
			for _, name := range []string{"min-height", "height", "margin-bottom", "margin", "padding"} {
				if v, ok := r.Decls[name]; ok {
					t.Errorf("%s (%q) sets the badge row's %s to %q in the full report; Confirm would move down", file, r.Head, name, v)
				}
			}
		}
	}
	// The old Flag row under the trust card is gone from both sizes.
	for _, file := range []string{"static/css/report-panel.css", "static/css/phone.css"} {
		if strings.Contains(p16ReadStatic(t, file), "popup-card__body > .flag-control") {
			t.Errorf("%s still draws the old Flag row under the trust card", file)
		}
	}
}

// TestIconShareAndHistoryLook pins the rest of task 3: Share is a 44px square
// with the glyph alone in the tools row, and the history row is the dot with
// the sentence and the time under it, the action word semibold, the time
// muted only in the laptop panel.
func TestIconShareAndHistoryLook(t *testing.T) {
	rules := commentRules(t, "static/css/report-page.css")
	share := p16Rule(t, rules, "", ".popup-card__actions .report-page__tools > .report-page__share:not([hidden])")
	p16MustDecl(t, "the icon Share", share, map[string]string{
		"flex": "none", "width": "var(--touch-target-min)", "height": "var(--touch-target-min)", "padding": "0",
	})
	row := p16Rule(t, rules, "", ".report-timeline__row:not([hidden])")
	p16MustDecl(t, "the history row", row, map[string]string{
		"grid-template-columns": "12px minmax(0, 1fr)",
		"grid-template-areas":   `"dot text" "dot time"`,
	})
	timeRule := p16Rule(t, rules, "", ".leaflet-container .report-page .report-timeline__time")
	p16MustDecl(t, "the history time", timeRule, map[string]string{
		"grid-area": "time", "text-align": "left", "font-size": "var(--font-size-label)", "color": "var(--color-text)",
	})
	strong := p16Rule(t, rules, "", ".leaflet-container .report-page .report-timeline__text strong")
	p16MustDecl(t, "the action word", strong, map[string]string{"font-weight": "var(--font-weight-semibold)"})
	panel := p16Rule(t, commentRules(t, "static/css/report-panel.css"), "min-width: 900px",
		"html[data-report-panel] .leaflet-container .leaflet-detail-pane .report-page .report-timeline__time")
	p16MustDecl(t, "the history time in the panel", panel, map[string]string{"color": "var(--color-text-muted)"})

	page := p13CodeLines(p13ReadStatic(t, "static/js/report-page.js"))
	p13MustContain(t, "report-page.js", page, "var ACTION_WORDS = {", "events[events.length - 1 - i]",
		"document.createTextNode(", "share.setAttribute('aria-label', SHARE_LABEL)", "share.setAttribute('title', SHARE_LABEL)")
	p13MustNotContain(t, "report-page.js", page, "Pinalert.setText(share, SHARE_LABEL)", "column-reverse", "'reversed'")
}

// c0cwVoteChain is trust.css's generic .vote-btn hover and press chain, which
// the Comments button and Share repeat so their own looks win.
const c0cwVoteChain = `:not([hidden]):not([aria-pressed="true"]):not([aria-disabled="true"]):not(:disabled):not(.vote-btn--confirm-resolve)`

// c0cwToggleOn is the head of the Comments button's on look.
const c0cwToggleOn = `.popup-card__actions .vote-btn.report-page__comments-toggle[aria-expanded="true"]` + c0cwVoteChain

// TestCommentsButtonOutranksGenericHover pins the review fix (2026-11-28,
// quick 261128-0cw): trust.css's generic .vote-btn hover and press fill a
// resting button grey at (0,7,0). The Comments button and Share are .vote-btn
// buttons whose hover keeps the page colour, and the Comments button's on
// look must hold under the mouse too. On an iPhone the hover sticks after a
// tap, so the generic grey stayed on the closed button after the sheet closed
// with the browser back. Each own head must outrank the generic one, and the
// on look must come after the hover rule at no lower specificity.
func TestCommentsButtonOutranksGenericHover(t *testing.T) {
	generic := `.vote-btn` + c0cwVoteChain + `:hover`
	trust := p16TrustRules(t)
	p16Rule(t, trust, "", generic)
	genericSpec := p11Specificity(t, generic)
	rules := commentRules(t, "static/css/report-page.css")
	above := func(a, b [3]int) bool {
		for k := range a {
			if a[k] != b[k] {
				return a[k] > b[k]
			}
		}
		return false
	}
	hoverIndex := map[string]int{}
	for _, btn := range []string{"report-page__share", "report-page__comments-toggle"} {
		base := `.popup-card__actions .vote-btn.` + btn + c0cwVoteChain
		head := base + `:hover, ` + base + `:active`
		found := -1
		for i, r := range rules {
			if r.Head == head && r.Media == "" {
				found = i
			}
		}
		if found < 0 {
			t.Fatalf("no hover and press rule with head %q", head)
		}
		hoverIndex[btn] = found
		p16MustDecl(t, btn+" hover", rules[found], map[string]string{
			"background": "var(--color-bg)", "border-color": "currentColor",
		})
		for _, part := range p16HeadParts(head) {
			if !above(p11Specificity(t, part), genericSpec) {
				t.Errorf("%q is %v, not above the generic hover %v", part, p11Specificity(t, part), genericSpec)
			}
		}
	}
	onIndex := -1
	for i, r := range rules {
		if r.Head == c0cwToggleOn && r.Media == "" {
			onIndex = i
		}
	}
	if onIndex < hoverIndex["report-page__comments-toggle"] {
		t.Errorf("the on look must come after the Comments button's hover rule")
	}
	hoverSpec := p11Specificity(t, `.popup-card__actions .vote-btn.report-page__comments-toggle`+c0cwVoteChain+`:hover`)
	if above(hoverSpec, p11Specificity(t, c0cwToggleOn)) {
		t.Errorf("the on look %v is below its own hover %v", p11Specificity(t, c0cwToggleOn), hoverSpec)
	}
	forced := p16Rule(t, rules, "forced-colors: active", c0cwToggleOn)
	if forced.Decls["border-width"] != "2px" {
		t.Errorf("in forced colours the on look is %q wide, want a 2px edge", forced.Decls["border-width"])
	}
}
