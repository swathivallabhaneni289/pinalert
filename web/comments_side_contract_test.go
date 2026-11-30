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
func TestCommentsColumnBesideThePanel(t *testing.T) {
	const media = "min-width: 900px"
	rules := commentRules(t, "static/css/report-panel.css")
	token := p16Rule(t, rules, media, "html[data-report-panel]")
	if token.Decls["--comments-col"] != "clamp(360px, 28vw, 400px)" {
		t.Errorf("--comments-col is %q, want clamp(360px, 28vw, 400px)", token.Decls["--comments-col"])
	}
	grid := p16Rule(t, rules, media, `html[data-report-panel][data-comments-open="column"] .app-shell`)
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
	on := p16Rule(t, rules, "", `.popup-card__actions .report-page__comments-toggle[aria-expanded="true"]:not([hidden])`)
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
