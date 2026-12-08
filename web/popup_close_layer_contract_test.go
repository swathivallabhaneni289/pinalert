package web

import (
	"strconv"
	"testing"
)

// TestPopupCloseSitsAboveTheCardBody pins the fix of 2026-12-08 (owner: "why
// is x on the report [not] working"). The card body is a positioned box (quick
// 261207-t68: More sits in it) that comes after the close anchor, so without a
// stacking order of its own the anchor was painted under the body and the body
// took its clicks. The anchor's z-index must be above More's and below the open
// menu's, so the X always takes its own clicks and the open menu still covers
// it.
func TestPopupCloseSitsAboveTheCardBody(t *testing.T) {
	z := func(rules []p16CSSRule, head string) int {
		t.Helper()
		for _, r := range rules {
			if r.Media != "" {
				continue
			}
			for _, part := range p16HeadParts(r.Head) {
				if part == head {
					n, err := strconv.Atoi(r.Decls["z-index"])
					if err != nil {
						t.Fatalf("%s: z-index %q is not a number", head, r.Decls["z-index"])
					}
					return n
				}
			}
		}
		t.Fatalf("no rule for %s", head)
		return 0
	}
	trust := p16TrustRules(t)
	page := p16ParseCSS("static/css/report-page.css", p16ReadStatic(t, "static/css/report-page.css"))
	closeZ := z(trust, ".leaflet-container .leaflet-popup a.leaflet-popup-close-button:not([hidden])")
	moreZ := z(page, ".leaflet-container .popup-card__body > .popup-card__more:not([hidden])")
	menuZ := z(page, ".leaflet-container .popup-card__body > .popup-card__menu:not([hidden])")
	if !(closeZ > moreZ && closeZ < menuZ) {
		t.Errorf("the close anchor's z-index is %d; want above More (%d) and below the open menu (%d)", closeZ, moreZ, menuZ)
	}
}
