// people_list_page_contract_test.go pins the Followers and Following page of
// quick 261201-jma. The owner, 2026-12-01: "I just checked my following list,
// and that opens like a small pop-up. What if I have like 100 people that I'm
// following? ... I think we should make sure it does something which will be
// easy to see." Every pin here carries that reason.
package web

import (
	"regexp"
	"strings"
	"testing"
)

// TestPeopleListPageTemplate pins the words and controls of the page shell.
func TestPeopleListPageTemplate(t *testing.T) {
	tmpl := p421ReadTemplate(t, "people_list_page.html.tmpl")
	for _, want := range []string{
		`<label for="people-page-search" class="visually-hidden">Search this list</label>`,
		`type="search" id="people-page-search"`, `maxlength="40"`,
		`id="people-page-search-clear"`, `aria-label="Clear search"`,
		`>No one matches</p>`, `>Show more</button>`,
		`<a id="people-page-back" class="btn people-page__back" href="/u/{{.Username}}">`,
		`<h1 id="people-page-title"`, `<span id="people-page-word">{{.Word}}</span>`,
		`<span id="people-page-count">{{.Count}}</span>`,
		`src="/static/js/people-list-page.js?v={{.AssetVersion}}"`,
		`href="/static/css/people-list-page.css?v={{.AssetVersion}}"`,
	} {
		if !strings.Contains(tmpl, want) {
			t.Errorf("people_list_page.html.tmpl lacks %s", want)
		}
	}
	// Remove all followers and its box are drawn only on your own Followers page.
	guard := `{{if and .IsSelf (eq .Kind "followers")}}`
	if strings.Count(tmpl, guard) != 2 {
		t.Fatalf("want the own Followers guard twice (the button and the box), got %d", strings.Count(tmpl, guard))
	}
	box := tmpl[strings.LastIndex(tmpl, guard):]
	for _, want := range []string{`<dialog id="people-page-confirm" class="logout-confirm"`, "Remove all followers?", `id="people-page-confirm-error"`, `id="people-page-confirm-cancel"`, `id="people-page-confirm-go"`} {
		if !strings.Contains(box, want) {
			t.Errorf("the guarded confirm box lacks %s", want)
		}
	}
	if !strings.Contains(tmpl[strings.Index(tmpl, guard):], `id="people-page-remove-all"`) {
		t.Errorf("Remove all followers is not inside the own Followers guard")
	}
	for _, banned := range []string{"—", "–"} {
		if strings.Contains(tmpl, banned) {
			t.Errorf("people_list_page.html.tmpl holds a long dash")
		}
	}
}

// TestPeopleListPageCSS pins the look: the 640px laptop column with its Back
// button, the full width phone column without it, 44px controls, focus rings,
// the dark and forced colours blocks, no motion and no underline.
func TestPeopleListPageCSS(t *testing.T) {
	css := p421ReadStatic(t, "css/people-list-page.css")
	laptopAt := strings.Index(css, "@media (min-width: 900px)")
	if laptopAt < 0 {
		t.Fatal("no 900px block")
	}
	laptop := css[laptopAt:]
	if end := strings.Index(laptop[1:], "\n@media"); end > 0 {
		laptop = laptop[:end+1]
	}
	for _, want := range []string{"max-width: 640px;", "margin-inline: auto;", ".people-page__back {\n    display: inline-flex;"} {
		if !strings.Contains(laptop, want) {
			t.Errorf("the 900px block lacks %q", want)
		}
	}
	phone := css[:laptopAt]
	for _, want := range []string{".people-page__back {\n  display: none;\n}", "width: 100%;"} {
		if !strings.Contains(phone, want) {
			t.Errorf("the phone rules lack %q", want)
		}
	}
	for _, sel := range []string{".people-page__link {", ".people-page__clear {", ".people-page__input {"} {
		at := strings.Index(css, sel)
		if at < 0 {
			t.Errorf("no rule %s", sel)
			continue
		}
		rule := css[at : at+strings.Index(css[at:], "}")]
		if !strings.Contains(rule, "min-height: var(--touch-target-min);") {
			t.Errorf("%s does not reach the 44px touch target", sel)
		}
	}
	for _, sel := range []string{".people-page__link:focus-visible", ".people-page__clear:focus-visible", ".people-page__input:focus-visible"} {
		if !strings.Contains(css, sel+" {") {
			t.Errorf("no focus ring rule %s", sel)
		}
	}
	for _, want := range []string{"@media (prefers-color-scheme: dark)", "@media (forced-colors: active)"} {
		if !strings.Contains(css, want) {
			t.Errorf("people-list-page.css lacks %s", want)
		}
	}
	if regexp.MustCompile(`(?m)^\s*(animation|transition)\s*:`).MatchString(css) && !strings.Contains(css, "prefers-reduced-motion") {
		t.Errorf("people-list-page.css moves without a reduced motion guard")
	}
	if strings.Contains(css, "text-decoration: underline") {
		t.Errorf("people-list-page.css underlines something")
	}
}

// TestPeopleListPageReviewCSS pins the review fixes. Amended 2026-12-01
// (owner, quick 261201-jma): "I think we should make sure it does something
// which will be easy to see."
//   - Under 900px the Reliable reporter tag goes under the name and @username,
//     so the name keeps the row width less the letter and the button (the tag
//     and the button beside the name left it 0px wide at 320px).
//   - Safari's own clear button is hidden, so the box has one clear button.
//   - The search box follows the theme chosen on the laptop toggle, not only
//     the device setting.
func TestPeopleListPageReviewCSS(t *testing.T) {
	css := p421ReadStatic(t, "css/people-list-page.css")
	phoneAt := strings.Index(css, "@media not all and (min-width: 900px) {")
	if phoneAt < 0 {
		t.Fatal("no phone block for the row")
	}
	phone := css[phoneAt:]
	if end := strings.Index(phone[1:], "\n@media"); end > 0 {
		phone = phone[:end+1]
	}
	for _, want := range []string{
		".people-page__link {\n    display: grid;",
		"grid-template-columns: 40px minmax(0, 1fr);",
		".people-page__tag {\n    grid-column: 2;",
		"max-width: 100%;",
	} {
		if !strings.Contains(phone, want) {
			t.Errorf("the phone row block lacks %q", want)
		}
	}
	for _, want := range []string{
		".people-page__input::-webkit-search-cancel-button,\n.people-page__input::-webkit-search-decoration {",
		"-webkit-appearance: none;",
		"@media (prefers-color-scheme: dark) {\n  :root:not([data-theme=\"light\"]) .people-page__input {",
		":root[data-theme=\"dark\"] .people-page__input {",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("people-list-page.css lacks %q", want)
		}
	}
}
