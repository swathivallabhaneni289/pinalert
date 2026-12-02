package web

import (
	"strings"
	"testing"
)

// TestPersonStarsOnEveryProfile pins quick 261202-sap (owner 2026-12-02, "the
// star line should be under all profiles"): the Stars cell is drawn on every
// profile, the first cell of the counts group. With no shown value it keeps its
// place and reads No ratings beside an outlined muted star, never a 0 or a dash,
// named "No ratings yet." and not a link. person.js switches the two states.
func TestPersonStarsOnEveryProfile(t *testing.T) {
	tmpl := p421ReadTemplate(t, "person.html.tmpl")
	statsAt := strings.Index(tmpl, `<div id="person-stats" class="person-stats">`)
	cellAt := strings.Index(tmpl, `<div id="person-stars"`)
	if statsAt < 0 || cellAt < statsAt {
		t.Fatalf("the Stars cell was not found in the counts group")
	}
	between := tmpl[statsAt:cellAt]
	if strings.Contains(between, "{{if") {
		t.Errorf("the Stars cell is still drawn under a condition: %s", between)
	}
	cell := tmpl[cellAt:]
	cell = cell[:strings.Index(cell, "</div>")]
	for _, want := range []string{
		`class="person-stars{{if not .Profile.StarsNumber}} person-stars--none{{end}}"`,
		`role="group"`,
		`aria-label="{{if .Profile.StarsNumber}}{{.Profile.StarsLabel}}{{else}}No ratings yet.{{end}}"`,
		`<span class="person-stars__icon" aria-hidden="true"></span>`,
		`<span class="person-stars__number"{{if not .Profile.StarsNumber}} hidden{{end}}>{{.Profile.StarsNumber}}</span>`,
		`<span class="person-stars__word">{{if .Profile.StarsCount}}{{.Profile.StarsCount}}{{else if .Profile.StarsNumber}}Stars{{else}}No ratings{{end}}</span>`,
	} {
		if !strings.Contains(cell, want) {
			t.Errorf("the Stars cell lacks %s", want)
		}
	}
	for _, banned := range []string{"<a ", "<button", "href=", "tabindex", ">0<", ">-<"} {
		if strings.Contains(cell, banned) {
			t.Errorf("the Stars cell holds %q, want a plain group", banned)
		}
	}

	rules := p26Rules(t, "person.css")
	base := fkuBase(rules)
	fkuWant(t, "No ratings, one column", base, ".person-stars--none:not([hidden])", "grid-template-columns", "auto")
	fkuWant(t, "No ratings star", base, ".person-stars--none .person-stars__icon", "background-color", "var(--color-text-muted)")
	fkuWant(t, "No ratings star centred", base, ".person-stars--none .person-stars__icon", "justify-self", "center")
	fkuWant(t, "No ratings star", base, ".person-stars--none .person-stars__icon", "mask-image", `url("/static/icons/star.svg")`)
	fkuWant(t, "No ratings star", base, ".person-stars--none .person-stars__icon", "-webkit-mask-image", `url("/static/icons/star.svg")`)

	forced := fkuForced(rules)
	fkuWant(t, "No ratings star, forced colours", forced, ".person-stars--none .person-stars__icon", "background-color", "GrayText")

	script := p421ReadStatic(t, "js/person.js")
	for _, want := range []string{"person-stars--none'", "'No ratings'", "'No ratings yet.'"} {
		if !strings.Contains(script, want) {
			t.Errorf("person.js lacks %s", want)
		}
	}
	if strings.Contains(script, "group.parentNode.removeChild(group)") {
		t.Errorf("person.js still takes the Stars cell out")
	}
}
