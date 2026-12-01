package web

// reporter_head_contract_test.go pins the report card's top line (quick
// 261201-juk, owner 2026-12-01): the reporter's disc, name and @username as one
// 44px link to their profile, in place of the See this reporter row.

import (
	"strings"
	"testing"
)

func TestReporterHeadContract(t *testing.T) {
	rules := p13ParseCSS(p13ReadStatic(t, "static/css/trust.css"))

	line, _ := p13Rule(t, rules, "", ".popup-card a.popup-card__reporter:not([hidden])")
	for prop, want := range map[string]string{
		"min-height":      "var(--touch-target-min)",
		"text-decoration": "none",
		"margin":          "0 var(--space-2xl) 0 0",
		// Amended 2026-12-01 (owner, quick 261201-juk, review): a grid, the
		// name over the @username and the Reliable tag.
		"display":    "grid",
		"box-sizing": "border-box",
	} {
		if got := line.Decls[prop]; got != want {
			t.Errorf("a.popup-card__reporter %s = %q, want %q", prop, got, want)
		}
	}
	p13Rule(t, rules, "", ".popup-card a.popup-card__reporter:hover")
	focus, _ := p13Rule(t, rules, "", ".popup-card a.popup-card__reporter:focus-visible")
	if !strings.HasPrefix(focus.Decls["outline-offset"], "-") && focus.Decls["outline"] == "" {
		t.Errorf("the line's focus rule draws no ring: %v", focus.Decls)
	}

	disc, _ := p13Rule(t, rules, "", ".popup-card__reporter-disc:not([hidden])")
	for prop, want := range map[string]string{
		"width":         "32px",
		"height":        "32px",
		"border-radius": "16px",
		"border":        "1px solid var(--color-border)",
		"flex":          "none",
	} {
		if got := disc.Decls[prop]; got != want {
			t.Errorf("disc %s = %q, want %q", prop, got, want)
		}
	}
	forced, _ := p13Rule(t, rules, "forced-colors", ".popup-card__reporter-disc")
	if forced.Decls["border-color"] != "CanvasText" {
		t.Errorf("forced colours disc border = %q, want CanvasText", forced.Decls["border-color"])
	}

	// Amended 2026-12-01 (owner, quick 261201-juk, review): the Reliable tag
	// shows for a reliable reporter, its word in the one constant
	// REPORTER_HEAD_TAG, so the body still holds no literal Reliable.
	tag, _ := p13Rule(t, rules, "", ".popup-card__reporter-tag:not([hidden])")
	for prop, want := range map[string]string{
		"border":        "1px solid var(--color-border)",
		"border-radius": "6px",
		"white-space":   "nowrap",
	} {
		if got := tag.Decls[prop]; got != want {
			t.Errorf("tag %s = %q, want %q", prop, got, want)
		}
	}
	forcedTag, _ := p13Rule(t, rules, "forced-colors", ".popup-card__reporter-tag")
	if forcedTag.Decls["border-color"] != "CanvasText" {
		t.Errorf("forced colours tag border = %q, want CanvasText", forcedTag.Decls["border-color"])
	}

	// Amended 2026-12-01 (owner, quick 261201-juk, review): in the full report
	// the line sits in the 32px badge row, its block margins taking back the
	// 12px it is taller, with no close button margin, so Confirm stays put.
	pane, _ := p13Rule(t, rules, "", ".leaflet-container .leaflet-detail-pane .popup-card__header > a.popup-card__reporter:not([hidden])")
	for prop, want := range map[string]string{
		"flex":   "1 1 0",
		"margin": "calc((32px - var(--touch-target-min)) / 2) 0",
	} {
		if got := pane.Decls[prop]; got != want {
			t.Errorf("pane line %s = %q, want %q", prop, got, want)
		}
	}
	panePills, _ := p13Rule(t, rules, "", ".leaflet-container .leaflet-detail-pane .popup-card__header > a.popup-card__reporter:not([hidden]) ~ .popup-card__pills:not([hidden])")
	if panePills.Decls["flex"] != "0 1 auto" {
		t.Errorf("pane pills flex = %q, want 0 1 auto", panePills.Decls["flex"])
	}

	js := p13ReadStatic(t, "static/js/trust.js")
	p13MustContain(t, "trust.js", js, "setReporterHead: setReporterHead", "placeReporterHead: placeReporterHead",
		"var REPORTER_HEAD_TAG = 'Reliable';")
	body := jsFunctionBody(t, js, "setReporterHead(target, path, name, trust)")
	p13MustContain(t, "setReporterHead", body, "PROFILE_PATH.test(path)", "Pinalert.setText(", "insertBefore(", "REPORTER_HEAD_TAG")
	p13MustNotContain(t, "setReporterHead", body, "innerHTML", "insertAdjacentHTML", "textContent =", "'Reliable'")

	mapJS := p13ReadStatic(t, "static/js/map.js")
	p13MustContain(t, "map.js", mapJS,
		"PinalertTrust.setReporterHead(card, report.reporter_profile_path, report.reporter_name, report.trust)",
		"window.PinalertTrust.placeReporterHead(card, phone)")
}
