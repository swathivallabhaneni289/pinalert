package web

import (
	"strings"
	"testing"
)

// Quick 261201-bfl (owner, 2026-12-01, "b and keep the text like the picture,
// keep it a little up"): the big round category badge leaves the header and
// starts the meta line ("Flood · 5 hours ago") in place of the small glyph,
// the severity and state pills share one row, and the title sits 8px higher.
// These are static checks of the embedded bytes; the heights were measured
// live in WebKit (261201-bfl-SUMMARY.md).

const bflMetaLine = "calc(var(--font-size-label) * var(--line-height-label))"

func TestBflBadgeStartsTheMetaLine(t *testing.T) {
	mapJS := p23CodeOf(t, "static/js/map.js")
	build := jsFunctionBody(t, mapJS, "buildPopupCard(report)")

	p13Ordered(t, build, "map.js buildPopupCard (pills row)",
		"pills.className = 'popup-card__pills'",
		"pills.appendChild(severity)",
		"pills.appendChild(document.createTextNode(' '))",
		"pills.appendChild(tag)",
		"pills.appendChild(check.el)",
		"pills.appendChild(demoTag)",
		"header.appendChild(pills)",
	)
	p13Ordered(t, build, "map.js buildPopupCard (meta line)",
		"meta.className = 'popup-card__meta'",
		"badge.className = 'icon-badge icon-badge--sm'",
		"badge.setAttribute('aria-hidden', 'true')",
		"meta.appendChild(badge)",
		"meta.appendChild(metaLines)",
	)
	p13MustNotContain(t, "map.js buildPopupCard", build,
		"pills.appendChild(badge)", "metaGlyph", "createStateLine(", "popup-card__stateline")
	p13MustContain(t, "map.js buildPopupCard", build, "glyph: glyph")

	update := jsFunctionBody(t, mapJS, "updatePopupCard(card, report)")
	p13MustContain(t, "map.js updatePopupCard", update, "card.glyph.className = Pinalert.iconClass(report.category)",
		"card.header.classList.toggle('popup-card__header--state', !card.tag.hasAttribute('hidden'))")
	p13MustNotContain(t, "map.js updatePopupCard", update, "metaGlyph")
	if strings.Contains(mapJS, "popup-card__stateline") {
		t.Errorf("map.js still names popup-card__stateline; the state pill sits in the pills row")
	}
}

func TestBflBadgeCSS(t *testing.T) {
	raw := p13ReadStatic(t, "static/css/trust.css")
	rules := p13ParseCSS(raw)
	decl := func(r p13CSSRule, prop, want string) {
		t.Helper()
		if got := r.Decls[prop]; got != want {
			t.Errorf("%q %s = %q, want %q", r.Head, prop, got, want)
		}
	}

	header, _ := p13Rule(t, rules, "", ".popup-card__header:not([hidden])")
	decl(header, "margin-bottom", "var(--space-sm)")

	// Review fix: in the full report the reporter keeps its whole width while
	// the state pill shows, so the pills wrap under it instead of clipping the
	// @username; with no state pill it keeps its no-width basis.
	// Review round 2: when the pills wrap under the reporter, Flag stays at the
	// row end and their 44px boxes never meet. On one row the reporter still
	// takes the free space (1000 to 1), so the pills keep their place by Flag;
	// alone on its row it stops 8rem short of the end, past the widest Flag
	// (Flagged); the pills row alone on its row takes the whole width, so Flag's
	// auto margin puts it at the end.
	state, _ := p13Rule(t, rules, "", ".leaflet-container .leaflet-detail-pane .popup-card__header.popup-card__header--state > a.popup-card__reporter:not([hidden])")
	decl(state, "flex", "1000 1 auto")
	decl(state, "max-width", "calc(100% - 8rem)")
	if len(state.Decls) != 2 {
		t.Errorf("%q declares %v, want flex and max-width alone", state.Head, state.Decls)
	}
	statePills, _ := p13Rule(t, rules, "", ".leaflet-container .leaflet-detail-pane .popup-card__header.popup-card__header--state > a.popup-card__reporter:not([hidden]) ~ .popup-card__pills:not([hidden])")
	decl(statePills, "flex", "1 1 auto")
	if len(statePills.Decls) != 1 {
		t.Errorf("%q declares %v, want flex alone", statePills.Head, statePills.Decls)
	}

	badge, _ := p13Rule(t, rules, "", ".popup-card__meta > .icon-badge")
	decl(badge, "flex", "none")
	decl(badge, "margin", "-2px 0 calc(("+bflMetaLine+" - 32px) / 2)")
	lines, _ := p13Rule(t, rules, "", ".popup-card__meta > .icon-badge + .popup-card__meta-lines")
	decl(lines, "padding-top", "calc(14px - "+bflMetaLine+" / 2)")

	for _, r := range rules {
		if r.Head == ".popup-card__meta .icon-glyph" {
			t.Errorf("trust.css keeps the small meta glyph rule; the badge took its place")
		}
		if strings.Contains(r.Head, "popup-card__stateline") {
			t.Errorf("trust.css keeps %q; the popup builds no state line", r.Head)
		}
	}

	phone := p13ParseCSS(p13ReadStatic(t, "static/css/phone.css"))
	hide, _ := p13Rule(t, phone, "max-width: 899.98px", ".leaflet-container .leaflet-detail-pane .popup-card__meta > .icon-badge")
	decl(hide, "display", "none")
	reset, _ := p13Rule(t, phone, "max-width: 899.98px", ".leaflet-container .leaflet-detail-pane .popup-card__meta > .icon-badge + .popup-card__meta-lines")
	decl(reset, "padding-top", "0")
	for _, r := range phone {
		if strings.Contains(r.Head, ".popup-card__pills > .icon-badge") || strings.Contains(r.Head, ".popup-card__meta > .icon-glyph") {
			t.Errorf("phone.css keeps %q; the badge left the pills and the meta glyph is gone", r.Head)
		}
	}
}

// The badge's margins and the lines' padding: the badge is centred on the
// first meta line and the meta grows by no more than the 8px the title rose.
func TestBflBadgeArithmetic(t *testing.T) {
	const line = 19.6 // 14px at 1.4
	const top = -2.0
	bottom := (line - 32) / 2
	pad := 14 - line/2
	if c, l := top+16, pad+line/2; c-l > 0.01 || l-c > 0.01 {
		t.Errorf("badge centre %v and first line centre %v differ", c, l)
	}
	metaBox := top + 32 + bottom
	if lines := pad + line; metaBox > lines+0.01 {
		t.Errorf("the badge adds %v to the meta, more than its lines' %v", metaBox, lines)
	}
	if grow := pad + line - 20; grow > 8 {
		t.Errorf("the meta grows %vpx, more than the 8px the title rose", grow)
	}
}
