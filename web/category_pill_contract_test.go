package web

import (
	"strings"
	"testing"
)

// Quick 261201-ltv (owner 2026-12-01, the laptop pin card: "that symbol looks
// stacked can we do something about it", "im talking about the yellow water
// drop and medium"): the report card header draws one pill, the category icon
// then the severity word, in place of a round category badge beside the
// severity pill. The laptop bubble, the laptop full report panel, the phone
// report page and the Demo all build the card in map.js, so these pins hold
// for every surface. web/category_pill_test.mjs runs the pill itself.

func TestCardHeaderHasOnePill(t *testing.T) {
	mapJS := p17ReadStatic(t, "static/js/map.js")

	build := jsFunctionBody(t, mapJS, "buildPopupCard(report)")
	if !strings.Contains(build, "PinalertTrust.addCategoryIcon(PinalertTrust.createSeverityLabel())") {
		t.Errorf("buildPopupCard must build the severity pill with the category icon inside it")
	}
	for _, banned := range []string{"icon-badge", "badge.appendChild(", "pills.appendChild(badge)", "glyph: glyph"} {
		if strings.Contains(build, banned) {
			t.Errorf("buildPopupCard still holds %q; the header has no round category badge", banned)
		}
	}
	update := jsFunctionBody(t, mapJS, "updatePopupCard(card, report)")
	if strings.Contains(update, "card.glyph") {
		t.Errorf("updatePopupCard still writes card.glyph; the pill's icon is written by updateSeverityLabel")
	}
	// The meta line keeps its own category icon.
	if !strings.Contains(update, "card.metaGlyph.className = Pinalert.iconClass(report.category)") {
		t.Errorf("updatePopupCard must keep the meta line's category icon")
	}

	trustJS := p17ReadStatic(t, "static/js/trust.js")
	for _, want := range []string{
		"addCategoryIcon: addCategoryIcon",
		"icon.setAttribute('aria-hidden', 'true')",
		"name.className = 'visually-hidden'",
		"Pinalert.iconClass(report && report.category) + ' popup-card__sev-icon'",
		"' severity-label--icon'",
	} {
		if !strings.Contains(trustJS, want) {
			t.Errorf("trust.js lacks %q", want)
		}
	}
}

func TestCardPillStyles(t *testing.T) {
	trust := parseCSSRules(p17ReadStatic(t, "static/css/trust.css"))
	p17MustRule(t, "trust.css", trust, ".popup-card__sev-icon", map[string]string{
		"flex": "none", "width": "16px", "height": "16px",
	})
	// The dot is not drawn beside the icon. It must come after the dot rule,
	// which has the same weight.
	none := p17MustRule(t, "trust.css", trust, ".severity-label.severity-label--icon::before", map[string]string{"content": "none"})
	dotAt := -1
	noneAt := -1
	for i, r := range trust {
		head := strings.TrimSpace(r.selectorHead)
		if head == ".severity-label.severity-label--medium::before,\n.severity-label.severity-label--low::before" ||
			strings.Join(strings.Fields(head), " ") == ".severity-label.severity-label--medium::before, .severity-label.severity-label--low::before" {
			if dotAt == -1 {
				dotAt = i
			}
		}
		if r.selectorHead == none.selectorHead && noneAt == -1 {
			noneAt = i
		}
	}
	if dotAt == -1 || noneAt <= dotAt {
		t.Errorf("the icon pill's content none rule must come after the dot rule (dot %d, none %d)", dotAt, noneAt)
	}

	// Forced colours: the icon paints CanvasText inside a popup card and the
	// pill keeps its border.
	forced := p17MediaRules(p17ReadStatic(t, "static/css/trust.css"), "(forced-colors: active)")
	p17MustRule(t, "forced colors", forced, ".leaflet-container .popup-card .icon-glyph", map[string]string{
		"forced-color-adjust": "none", "background-color": "CanvasText",
	})

	// The badge gave the row its 32px; the row keeps that floor itself on the
	// laptop, so the state line stays clear of the close X and nothing moves.
	// The phone sheet never drew the badge, so it keeps no floor there.
	p17MustRule(t, "trust.css", trust, ".popup-card__pills:not([hidden])", map[string]string{"min-height": "32px"})

	// The icon pill is exactly as wide as the dot pill was (4px pad, 16px
	// icon, 4px gap against 8px pad, 8px dot, 8px gap), so the phone reporter
	// line does not wrap sooner under 390px and Confirm does not drop.
	p17MustRule(t, "trust.css", trust, ".severity-label.severity-label--icon:not([hidden])", map[string]string{
		"gap": "var(--space-xs)", "padding-left": "var(--space-xs)",
	})

	phone := p17ReadStatic(t, "static/css/phone.css")
	if !strings.Contains(phone, ".leaflet-container .leaflet-detail-pane .popup-card__pills:not([hidden]) {\n    min-height: 0;\n    padding-right: 0;") {
		t.Errorf("phone.css: the detail sheet pills row must keep no 32px floor")
	}
	for _, gone := range []string{
		".popup-card__pills > .icon-badge",
		".leaflet-container .leaflet-detail-pane .severity-label.severity-label--critical::before",
	} {
		if strings.Contains(phone, gone) {
			t.Errorf("phone.css still holds %q; the card has no badge and the pill draws no dot", gone)
		}
	}
}
