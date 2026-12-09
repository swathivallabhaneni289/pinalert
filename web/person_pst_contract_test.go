package web

import (
	"strings"
	"testing"
)

// TestPersonStarsEllipsisAndBack pins quick 261202-pst (owner 2026-12-02): More
// sits beside the counts group in one centred row; the stars cell shows the
// count from the first rating and the New sentence hides while stars show; and
// another person's profile has a laptop Back (history back from this site, else
// Nearby) that your own profile does not.
func TestPersonStarsEllipsisAndBack(t *testing.T) {
	tmpl := p421ReadTemplate(t, "person.html.tmpl")

	rowAt := strings.Index(tmpl, `<div id="person-stats-row" class="person-stats-row">`)
	tagAt := strings.Index(tmpl, `id="person-tag-line"`)
	if rowAt < 0 || tagAt < rowAt {
		t.Fatalf("the counts row was not found before the tag line")
	}
	row := tmpl[rowAt:tagAt]
	// Amended 2026-12-09 (quick 261209-m8f, owner: "yes", Edit profile moves into
	// More on your own page): the counts row draws More on both pages; the menu's
	// own {{if not .Profile.IsSelf}} branch holds Mute, Remove follower and Block,
	// and its other branch holds the Edit profile item.
	for _, want := range []string{`id="person-stats"`, `<div class="person-more-wrap">`, `id="person-more"`, `id="person-more-menu"`, `{{if not .Profile.IsSelf}}`, `id="person-edit-item"`} {
		if !strings.Contains(row, want) {
			t.Errorf("the counts row lacks %s", want)
		}
	}
	if strings.Index(row, `id="person-more"`) < strings.Index(row, `id="person-following-button"`) {
		t.Errorf("More is not after the counts group")
	}
	actionsAt := strings.Index(tmpl, `<div id="person-actions" class="person-actions">`+"\n        <button type=\"button\" id=\"person-follow\"")
	if actionsAt < 0 {
		t.Fatalf("the other person's action row was not found")
	}
	if strings.Contains(tmpl[actionsAt:actionsAt+3000], `person-more-wrap`) {
		t.Errorf("More is still in the action row")
	}

	for _, want := range []string{
		`<span class="person-stars__word">{{if .Profile.StarsCount}}{{.Profile.StarsCount}}{{else if .Profile.StarsNumber}}Stars{{else}}No ratings{{end}}</span>`,
		`<p id="person-tag-sentence" class="person-tag-sentence"{{if not .Profile.TagSentence}} hidden{{end}}>`,
		// Amended 2026-12-07 (owner: "just keep the symbol"): Back is the arrow alone, named Back.
		`<a id="person-back" class="btn person-page__back" href="/" data-history-back aria-label="Back"><span class="app-icon app-icon--arrow-left" aria-hidden="true"></span></a>`,
	} {
		if !strings.Contains(tmpl, want) {
			t.Errorf("person.html.tmpl lacks %s", want)
		}
	}
	backAt := strings.Index(tmpl, `id="person-back"`)
	if guard := strings.LastIndex(tmpl[:backAt], `{{if not .Profile.IsSelf}}`); guard < 0 || backAt-guard > 600 {
		t.Errorf("the Back is not drawn only on another person's profile")
	}
	if headerAt := strings.Index(tmpl, `<header id="person-header"`); backAt > headerAt {
		t.Errorf("the Back is not before the header")
	}

	rules := p26Rules(t, "person.css")
	base := fkuBase(rules)
	laptop := fkuLaptop(rules)
	fkuWant(t, "counts row", base, ".person-stats-row", "display", "grid")
	fkuWant(t, "counts row", base, ".person-stats-row", "grid-template-columns", "1fr auto 1fr")
	fkuWant(t, "counts in the middle", base, ".person-stats-row > .person-stats", "grid-column", "2")
	fkuWant(t, "More to the right", base, ".person-stats-row > .person-more-wrap", "grid-column", "3")
	fkuWant(t, "More to the right", base, ".person-stats-row > .person-more-wrap", "justify-self", "start")
	fkuWant(t, "phone Back", base, ".person-page__back", "display", "none")
	fkuWant(t, "laptop Back", laptop, ".person-page__back", "display", "inline-flex")
	fkuWant(t, "laptop Back", laptop, ".person-page__back", "min-height", "var(--touch-target-min)")
	fkuWant(t, "editing", base, ".person-header--editing > .person-stats-row", "display", "none")
}
