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
		"display":         "flex",
		"box-sizing":      "border-box",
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

	js := p13ReadStatic(t, "static/js/trust.js")
	p13MustContain(t, "trust.js", js, "setReporterHead: setReporterHead")
	body := jsFunctionBody(t, js, "setReporterHead(target, path, name)")
	p13MustContain(t, "setReporterHead", body, "PROFILE_PATH.test(path)", "Pinalert.setText(", "insertBefore(")
	p13MustNotContain(t, "setReporterHead", body, "innerHTML", "insertAdjacentHTML", "textContent =", "Reliable")

	p13MustContain(t, "map.js", p13ReadStatic(t, "static/js/map.js"),
		"PinalertTrust.setReporterHead(card, report.reporter_profile_path, report.reporter_name)")
}
