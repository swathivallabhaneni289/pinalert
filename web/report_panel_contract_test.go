package web

import (
	"regexp"
	"strings"
	"testing"
)

// Phase 8 plan 07 (D-18 default A, UI-SPEC Surface 2b and Surface 8): the
// laptop report panel and the Open report row of the laptop bubble. These
// tests pin the parts a node test cannot see: the stylesheets.

// TestPopupFooterOpenReportRow pins the Open report row (SC4, D-03, T-08-30):
// its rule is a full width 44px button through --touch-target-min, its count
// uses tabular numbers, and map.js writes the count words from the server's
// comment_count alone, with no number literal next to the words.
func TestPopupFooterOpenReportRow(t *testing.T) {
	trust := p16TrustRules(t)
	row := p16Rule(t, trust, "", ".leaflet-container .popup-card__open-report:not([hidden])")
	if got := row.Decls["min-height"]; got != "var(--touch-target-min)" {
		t.Errorf("the Open report row min-height is %q, want var(--touch-target-min)", got)
	}
	for prop, want := range map[string]string{
		"display":         "flex",
		"text-decoration": "none",
		"background":      "var(--color-bg)",
		"color":           "var(--color-text)",
	} {
		if got := row.Decls[prop]; got != want {
			t.Errorf("the Open report row %s is %q, want %q", prop, got, want)
		}
	}
	// Amended 2026-12-07 (owner, quick 261207-ne9: "but showing the comments option like a symbol on this will look better"): the Open report row has no line of its own any more (the bottom row carries the one line).
	if got := row.Decls["border"]; got != "0" {
		t.Errorf("the Open report row border is %q, want 0 (the end row carries the line)", got)
	}
	endRow := p16Rule(t, trust, "", ".leaflet-container .popup-card__end-row:not([hidden])")
	if got := endRow.Decls["display"]; got != "flex" {
		t.Errorf("the bottom row display is %q, want flex", got)
	}
	if got := endRow.Decls["margin-top"]; got != "var(--space-sm)" {
		t.Errorf("the middle row margin-top is %q, want var(--space-sm)", got)
	}
	// Amended 2026-12-07 (owner: "middle"): the row sits in the middle of the
	// card, then at its end under Mark resolved, with a small gap and no line.
	if got, ok := endRow.Decls["border-top"]; ok {
		t.Errorf("the middle row border-top is %q, want none", got)
	}
	// Amended 2026-12-07 (owner, quick 261207-ne9: "but showing the comments option like a symbol on this will look better"): the tabular numbers moved from the Open report count to the Comments symbol's count.
	// Amended 2026-12-07 (owner, quick 261207-t68: "i think the comments thing should be more visible", "remove those boxes for comment and flag", and the bubble's bottom is one row): the Comments button is the left end of the bottom row, drawn in report-page.css with no box and no hover fill, so the count rule is read from there.
	page := p16ParseCSS("static/css/report-page.css", p16ReadStatic(t, "static/css/report-page.css"))
	// Amended 2026-12-07 (owner, on the two bubble buttons: "At the end of the
	// day, they're both opening the same thing"): the Comments button is gone;
	// Open full report is the one full width button, drawn like Mark resolved,
	// and the count words sit in it with tabular numbers.
	// Amended 2026-12-07 (owner: "we move the comments next to the 1.8 km
	// away"): the count moved to the end of the category and time line.
	count := p16Rule(t, page, "", ".leaflet-container .popup-card .popup-card__meta-count .popup-card__meta-count-num")
	if got := count.Decls["font-variant-numeric"]; got != "tabular-nums" {
		t.Errorf("the count font-variant-numeric is %q, want tabular-nums (UI-SPEC Surface 8)", got)
	}
	for _, r := range page {
		if strings.Contains(r.Head, "popup-card__comments") {
			t.Errorf("report-page.css still draws the bubble Comments button: %q", r.Head)
		}
	}
	openBtn := p16Rule(t, page, "", ".leaflet-container .popup-card__end-row > .popup-card__open-report:not([hidden])")
	for prop, want := range map[string]string{
		"border": "1px solid var(--color-border)", "background": "var(--color-surface)", "justify-content": "center", "flex": "1 1 0",
	} {
		if got := openBtn.Decls[prop]; got != want {
			t.Errorf("the Open full report button %s is %q, want %q", prop, got, want)
		}
	}
	for _, r := range trust {
		if strings.Contains(r.Head, "popup-card__comments") {
			t.Errorf("trust.css still draws the Comments button: %q", r.Head)
		}
	}
	for _, r := range trust {
		if !strings.Contains(r.Head, "popup-card__open") && !strings.Contains(r.Head, "popup-card__end-row") {
			continue
		}
		for name, value := range r.Decls {
			if strings.Contains(value, "!important") || strings.Contains(value, "rgb(") || strings.Contains(value, "#") && !strings.Contains(value, "url(") {
				t.Errorf("%q %s: %q uses !important or a raw colour", r.Head, name, value)
			}
		}
		if _, hasDisplay := r.Decls["display"]; hasDisplay {
			for _, part := range p16HeadParts(r.Head) {
				if !strings.Contains(part, ":not([hidden])") {
					t.Errorf("%q declares display but %q lacks :not([hidden])", r.Head, part)
				}
			}
		}
	}

	code := p13CodeLines(p13ReadStatic(t, "static/js/map.js"))
	if n := strings.Count(code, "report.comment_count"); n < 2 {
		t.Errorf("map.js reads report.comment_count %d times, want the row's count and name to read it", n)
	}
	if regexp.MustCompile(`comment_count\s*(\|\||\?\?|\?)`).MatchString(code) {
		t.Errorf("map.js gives comment_count a fallback; the row shows the server's number or nothing (T-08-30)")
	}
	if regexp.MustCompile(`[0-9]\s*comment`).MatchString(code) || regexp.MustCompile(`comments?['"]?\s*[+:]\s*[0-9]`).MatchString(code) {
		t.Errorf("map.js has a number literal next to the comment words (T-08-30)")
	}
	if strings.Contains(code, "popup-card__footer") || strings.Contains(code, "-footer") {
		t.Errorf("map.js names a class with footer in it")
	}
}

// TestReportPanelGeometry pins UI-SPEC Surface 2b: the panel is 520px, the
// wrapper is the only scroll box (overflow-y auto, min-height 0, overscroll
// contain), the Back anchor is 44px high, and all of it sits behind the
// data-report-panel attribute inside the one min-width 900px block.
func TestReportPanelGeometry(t *testing.T) {
	css := p16ReadStatic(t, "static/css/report-panel.css")
	rules := p16ParseCSS("static/css/report-panel.css", css)
	if len(rules) < 8 {
		t.Fatalf("only %d rules parsed from report-panel.css", len(rules))
	}
	byHead := map[string]p16CSSRule{}
	for _, r := range rules {
		if !strings.Contains(r.Media, "min-width: 900px") {
			t.Errorf("%q is outside the min-width 900px block (%q)", r.Head, r.Media)
		}
		if !strings.Contains(r.Head, "data-report-panel") {
			t.Errorf("%q does not start from html[data-report-panel]", r.Head)
		}
		byHead[r.Head] = r
	}
	popup, ok := byHead["html[data-report-panel] .leaflet-container .leaflet-detail-pane .leaflet-popup"]
	if !ok {
		t.Fatalf("no rule for the panel's popup")
	}
	for prop, want := range map[string]string{
		"position": "fixed",
		"width":    "520px",
		"left":     "0",
		"top":      "calc(var(--disclaimer-bar-height) + var(--app-topbar-height))",
		"height":   "calc(100dvh - var(--disclaimer-bar-height) - var(--app-topbar-height))",
	} {
		if got := popup.Decls[prop]; got != want {
			t.Errorf("the panel %s is %q, want %q", prop, got, want)
		}
	}
	if !strings.Contains(popup.Decls["border-right"], "var(--color-border)") {
		t.Errorf("the panel border-right is %q, want the border token hairline", popup.Decls["border-right"])
	}
	wrapper, ok := byHead["html[data-report-panel] .leaflet-container .leaflet-detail-pane .leaflet-popup-content-wrapper"]
	if !ok {
		t.Fatalf("no rule for the panel's scroll box")
	}
	for prop, want := range map[string]string{
		"overflow-y":          "auto",
		"min-height":          "0",
		"overscroll-behavior": "contain",
		"padding":             "var(--space-md) var(--space-lg) 0",
	} {
		if got := wrapper.Decls[prop]; got != want {
			t.Errorf("the panel scroll box %s is %q, want %q", prop, got, want)
		}
	}
	content, ok := byHead["html[data-report-panel] .leaflet-container .leaflet-detail-pane .leaflet-popup-content"]
	if !ok {
		t.Fatalf("no rule for the panel's content")
	}
	if content.Decls["min-width"] != "100%" || content.Decls["max-width"] != "100%" || content.Decls["max-height"] != "none" {
		t.Errorf("the panel content must state min-width 100%%, max-width 100%% and max-height none (they beat Leaflet's inline width): %v", content.Decls)
	}
	back := byHead["html[data-report-panel] .leaflet-container .leaflet-detail-pane .leaflet-popup a.leaflet-popup-close-button:not([hidden])"]
	if back.Decls["height"] != "var(--touch-target-min)" || back.Decls["position"] != "absolute" {
		t.Errorf("the Back anchor must be an absolute 44px high row at the top left: %v", back.Decls)
	}
	// Amended 2026-12-07 (owner: "remove the back keep the arrow only"): the arrow alone, no word, in a 44px square.
	if strings.Contains(css, `content: "Back"`) || !strings.Contains(css, "arrow-left.svg") {
		t.Errorf("the Back anchor must draw the arrow-left glyph and no word")
	}
	if back.Decls["width"] != "var(--touch-target-min)" || back.Decls["justify-content"] != "center" {
		t.Errorf("the Back anchor must be a 44px square with the arrow in its middle: %v", back.Decls)
	}
	shell := byHead["html[data-report-panel] .app-shell"]
	if shell.Decls["grid-template-columns"] != "520px minmax(0, 1fr)" {
		t.Errorf("the shell columns while the panel is open are %q, want 520px minmax(0, 1fr)", shell.Decls["grid-template-columns"])
	}
	list := byHead["html[data-report-panel] .app-shell > .pane--list"]
	if list.Decls["display"] != "none" {
		t.Errorf("the Nearby list is not hidden while the panel is open: %v", list.Decls)
	}
}

// TestReportPanelHasNoPhoneRules pins that report-panel.css is the laptop's
// alone: one media block, min-width 900px, no narrow screen query, no
// important flag (Leaflet's inline styles are beaten by stated sizes and by
// map.js, never by the flag).
func TestReportPanelHasNoPhoneRules(t *testing.T) {
	css := p16ReadStatic(t, "static/css/report-panel.css")
	if n := strings.Count(css, "@media"); n != 1 {
		t.Errorf("report-panel.css has %d @media blocks, want exactly 1 (min-width: 900px)", n)
	}
	if !strings.Contains(css, "@media (min-width: 900px)") {
		t.Errorf("report-panel.css lacks its @media (min-width: 900px) block")
	}
	for _, banned := range []string{"max-width: 899", "max-width:899", "max-width: 7", "(max-", "!important", "rgb(", "rgba(", "hsl(", "999px"} {
		if strings.Contains(css, banned) {
			t.Errorf("report-panel.css contains %q", banned)
		}
	}
	for _, r := range p16ParseCSS("static/css/report-panel.css", css) {
		if _, hasDisplay := r.Decls["display"]; hasDisplay && r.Decls["display"] != "none" {
			for _, part := range p16HeadParts(r.Head) {
				if !strings.Contains(part, ":not([hidden])") {
					t.Errorf("%q declares display but %q lacks :not([hidden])", r.Head, part)
				}
			}
		}
	}
	// The panel never reaches the phone: the phone's sheet heads stay in
	// phone.css, and this file names no phone variable.
	for _, banned := range []string{"--sheet-top", "--app-bottombar-height", "data-popup-open]"} {
		if strings.Contains(css, banned) {
			t.Errorf("report-panel.css names the phone's %q", banned)
		}
	}
}

// TestPopupMoreMenuLook pins the laptop bubble's More menu (quick 261207-t68,
// owner, 2026-12-07: "keep no bell and flag there for these cards", then
// "those 3 dots are gonna be on the top, right? Not anywhere"): More is a 44px
// button at the top right of the card, 48px in from the right edge so it sits
// just left of the 44px close button, the menu hangs below it above the other
// controls with the shared menu shadow, its items are 44px rows in the regular
// weight, and trust.css (counted by the Low data view) no longer carries a
// Flag rule for the bottom row.
func TestPopupMoreMenuLook(t *testing.T) {
	page := p16ParseCSS("static/css/report-page.css", p16ReadStatic(t, "static/css/report-page.css"))
	more := p16Rule(t, page, "", ".leaflet-container .popup-card__body > .popup-card__more:not([hidden])")
	for _, prop := range []string{"width", "height"} {
		if got := more.Decls[prop]; got != "var(--touch-target-min)" {
			t.Errorf("More %s is %q, want var(--touch-target-min)", prop, got)
		}
	}
	for prop, want := range map[string]string{"position": "absolute", "top": "var(--space-sm)", "right": "var(--space-2xl)"} {
		if got := more.Decls[prop]; got != want {
			t.Errorf("More %s is %q, want %q", prop, got, want)
		}
	}
	menu := p16Rule(t, page, "", ".leaflet-container .popup-card__body > .popup-card__menu:not([hidden])")
	for prop, want := range map[string]string{
		"position":   "absolute",
		"right":      "var(--space-2xl)",
		"z-index":    "30",
		"box-shadow": "var(--shadow-menu)",
	} {
		if got := menu.Decls[prop]; got != want {
			t.Errorf("the More menu %s is %q, want %q", prop, got, want)
		}
	}
	item := p16Rule(t, page, "", ".leaflet-container .popup-card__body > .popup-card__menu > .mute-control:not([hidden]), .leaflet-container .popup-card__body > .popup-card__menu > .flag-control:not([hidden])")
	if got := item.Decls["min-height"]; got != "var(--touch-target-min)" {
		t.Errorf("the More menu item min-height is %q, want var(--touch-target-min)", got)
	}
	if got := item.Decls["font-weight"]; got != "var(--font-weight-regular)" {
		t.Errorf("the More menu item font-weight is %q, want var(--font-weight-regular)", got)
	}
	for _, r := range p16TrustRules(t) {
		if strings.Contains(r.Head, "popup-card__end-row > .flag-control") {
			t.Errorf("trust.css still has a Flag rule for the bottom row: %q", r.Head)
		}
	}
}
