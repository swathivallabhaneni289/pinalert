// people_list_page_contract_test.go pins the Followers and Following page of
// quick 261201-jma. The owner, 2026-12-01: "I just checked my following list,
// and that opens like a small pop-up. What if I have like 100 people that I'm
// following? ... I think we should make sure it does something which will be
// easy to see." Every pin here carries that reason.
//
// Amended 2026-12-01 (owner, quick 261201-ppd): "instead of keeping it only in
// the middle of the page can you design it better" and "i think you can show
// the number of people following better instead of just writing it following
// 1". Of three prototypes the owner picked A, the wide table, and said "A
// looks good but rating is looking off". The 640px column, the separate
// whose line (.people-page__whose), the plain title (.people-page__title) and
// the phone grid that put the tag under the name are gone with their pins.
package web

import (
	"regexp"
	"strings"
	"testing"
)

// TestPeopleListPageTemplate pins the words and controls of the page shell.
// Amended 2026-12-01 (owner, quick 261201-ppd): the head row holds Back, whose
// list, the count switch and the search; the rows sit in one card.
func TestPeopleListPageTemplate(t *testing.T) {
	tmpl := p421ReadTemplate(t, "people_list_page.html.tmpl")
	for _, want := range []string{
		`<label for="people-page-search" class="visually-hidden">Search this list</label>`,
		`type="search" id="people-page-search"`, `maxlength="40"`,
		`id="people-page-search-clear"`, `aria-label="Clear search"`,
		`>No one matches</p>`, `>Show more</button>`,
		// Amended 2026-12-07 (owner: "just keep the symbol"): Back is the arrow alone, named Back.
		`<a id="people-page-back" class="btn people-page__back" href="/u/{{.Username}}" aria-label="Back"><span class="app-icon app-icon--arrow-left" aria-hidden="true"></span></a>`,
		`<h1 id="people-page-title"`, `<span id="people-page-word">{{.Word}}</span>`,
		`<span id="people-page-count">{{.Count}}</span>`,
		`src="/static/js/people-list-page.js?v={{.AssetVersion}}"`,
		`href="/static/css/people-list-page.css?v={{.AssetVersion}}"`,
		// Amended 2026-12-01 (owner, quick 261201-ppd).
		`<div class="people-page__head">`,
		`<span class="people-page__disc" aria-hidden="true">{{.Initial}}</span>`,
		`<span class="people-page__who-name">{{.Name}}</span>`,
		`<span class="people-page__who-handle">@{{.Username}}</span>`,
		`<div class="people-page__switch">`,
		`<div class="people-page__card">`,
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
	// Amended 2026-12-02 (owner, quick 261202-ral): the button's guard is now
	// in the head, before the box's, so the first guard holds it. Amended
	// again (quick 261202-ral review): the button holds its own {{end}}s for
	// held or hidden, so the guard must open right before it.
	if first := tmpl[strings.Index(tmpl, guard):]; !strings.HasPrefix(first, guard+`<button type="button" class="people-page__remove-all`) || !strings.Contains(first[:strings.Index(first, "</button>")], `id="people-page-remove-all"`) {
		t.Errorf("Remove all followers is not inside the own Followers guard")
	}
	for _, banned := range []string{"—", "–", "people-page__whose", "people-page__title", "people-page__cols", "Rating"} {
		if strings.Contains(tmpl, banned) {
			t.Errorf("people_list_page.html.tmpl holds %q", banned)
		}
	}
	// The card holds the loading rows, the list, No one matches and the others
	// line, so it is not drawn for the empty and the error state.
	cardAt := strings.Index(tmpl, `<div class="people-page__card">`)
	if cardAt < 0 {
		t.Fatal("no people-page__card")
	}
	card := tmpl[cardAt:]
	if end := strings.Index(card, `<div class="people-page__actions">`); end > 0 {
		card = card[:end]
	}
	for _, id := range []string{"people-page-loading", "people-page-rows", "people-page-none", "people-page-others"} {
		if !strings.Contains(card, `id="`+id+`"`) {
			t.Errorf("the card lacks #%s", id)
		}
	}
}

// TestPeopleListPageRemoveAllInHead pins quick 261202-ral (owner 2026-12-02:
// "can you place remove all followers somewhere else and keep it small").
// Remove all leaves the row under the card for the head: it sits after the
// search in one row with it, outside the search landmark, on your own
// Followers page only. It is a small outlined button, not a .btn: the
// user-minus glyph and the word Remove all in red, named Remove all followers.
// Show more stays under the card.
func TestPeopleListPageRemoveAllInHead(t *testing.T) {
	tmpl := p421ReadTemplate(t, "people_list_page.html.tmpl")
	if !strings.Contains(tmpl, "Amended 2026-12-02 (owner, quick 261202-ral)") {
		t.Errorf("the template comment lacks the 261202-ral amendment")
	}
	headAt := strings.Index(tmpl, `<div class="people-page__head">`)
	headEnd := strings.Index(tmpl, `<p class="inline-error" id="people-page-error"`)
	if headAt < 0 || headEnd < headAt {
		t.Fatal("no head")
	}
	head := tmpl[headAt:headEnd]
	// Amended 2026-12-02 (quick 261202-ral review): with someone following you
	// the server draws it held (its place kept, unseen) so the search never
	// moves; with no one it is hidden.
	button := `{{if and .IsSelf (eq .Kind "followers")}}<button type="button" class="people-page__remove-all{{if gt .Count 0}} is-held{{end}}" id="people-page-remove-all" aria-label="Remove all followers"{{if le .Count 0}} hidden{{end}}><span class="app-icon app-icon--user-minus" aria-hidden="true"></span><span>Remove all</span></button>{{end}}`
	if !strings.Contains(head, button) {
		t.Errorf("the head lacks the guarded small Remove all %s", button)
	}
	toolsAt := strings.Index(head, `<div class="people-page__tools">`)
	searchAt := strings.Index(head, `<div class="people-page__search" role="search">`)
	buttonAt := strings.Index(head, `id="people-page-remove-all"`)
	if toolsAt < 0 || searchAt < toolsAt || buttonAt < searchAt {
		t.Errorf("want the tools row, then the search, then Remove all (tools %d, search %d, button %d)", toolsAt, searchAt, buttonAt)
	}
	if searchAt >= 0 {
		search := head[searchAt:]
		search = search[:strings.Index(search, "</div>")]
		if strings.Contains(search, "people-page-remove-all") {
			t.Errorf("Remove all sits inside the search landmark")
		}
	}
	if strings.Count(tmpl, `id="people-page-remove-all"`) != 1 {
		t.Errorf("Remove all is drawn %d times, want once", strings.Count(tmpl, `id="people-page-remove-all"`))
	}
	actionsAt := strings.Index(tmpl, `<div class="people-page__actions">`)
	if actionsAt < 0 {
		t.Fatal("no actions row for Show more")
	}
	actions := tmpl[actionsAt:]
	actions = actions[:strings.Index(actions, "</div>")]
	if !strings.Contains(actions, `id="people-page-more"`) || strings.Contains(actions, "people-page-remove-all") {
		t.Errorf("the row under the card should hold Show more only: %q", actions)
	}
	if strings.Contains(tmpl, `class="btn" id="people-page-remove-all"`) || strings.Contains(tmpl, ">Remove all followers</button>") {
		t.Errorf("the old full size Remove all followers button is still drawn")
	}

	css := p421ReadStatic(t, "css/people-list-page.css")
	for _, want := range []string{
		".people-page__tools {\n  display: flex;\n  flex-wrap: wrap;\n  align-items: center;\n  justify-content: flex-end;",
		".people-page__remove-all:not([hidden]) {\n  position: relative;\n  display: inline-flex;\n  flex: none;",
		"border: 1px solid var(--color-border);\n  border-radius: 8px;\n  background: var(--color-bg);\n  color: var(--color-text);",
		".people-page__remove-all:not([hidden]):hover {\n  background: var(--color-surface);\n}",
		".people-page__remove-all:focus-visible {\n  outline: 2px solid var(--color-focus-ring);",
		// Held: its place kept while the list loads or a search is typed, unseen
		// and out of the tab order (quick 261202-ral review).
		".people-page__remove-all.is-held {\n  visibility: hidden;\n}",
		".app-icon--user-minus {\n  -webkit-mask-image: url(\"/static/icons/user-minus.svg\");\n  mask-image: url(\"/static/icons/user-minus.svg\");\n}",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("people-list-page.css lacks %q", want)
		}
	}
	at := strings.Index(css, ".people-page__remove-all:not([hidden]) {")
	if at >= 0 {
		rule := css[at : at+strings.Index(css[at:], "}")]
		if !strings.Contains(rule, "min-height: var(--touch-target-min);") {
			t.Errorf("Remove all does not reach 44px on the phone")
		}
	}
	laptopAt := strings.Index(css, "@media (min-width: 900px)")
	if laptopAt < 0 {
		t.Fatal("no 900px block")
	}
	laptop := css[laptopAt:]
	for _, want := range []string{
		".people-page__remove-all:not([hidden]) {\n    height: 32px;\n    min-height: 32px;\n  }",
		".people-page__remove-all:not([hidden])::after {\n    content: \"\";\n    position: absolute;\n    inset: calc((30px - var(--touch-target-min)) / 2) 0;\n  }",
	} {
		if !strings.Contains(laptop, want) {
			t.Errorf("the 900px block lacks %q", want)
		}
	}
	forcedAt := strings.Index(css, "@media (forced-colors: active)")
	if forcedAt < 0 {
		t.Fatal("no forced colours block")
	}
	forced := css[forcedAt:]
	for _, want := range []string{
		".people-page__remove-all {\n    border-color: ButtonText;\n  }",
		".people-page__remove-all:focus-visible",
		".people-page__remove-all .app-icon",
	} {
		if !strings.Contains(forced, want) {
			t.Errorf("the forced colours block lacks %q", want)
		}
	}
	if strings.Contains(css, "#people-page-remove-all") {
		t.Errorf("people-list-page.css still places Remove all under the card")
	}
}

// TestPeopleListPageSwitchTemplate pins the count switch (quick 261201-ppd,
// owner 2026-12-01: "i think you can show the number of people following
// better instead of just writing it following 1"). Each cell is written once,
// the number then the word with the server's singular and plural word on it;
// the current cell is the page h1 and the other cell a link to the other list;
// Followers is the left cell on both pages.
func TestPeopleListPageSwitchTemplate(t *testing.T) {
	tmpl := p421ReadTemplate(t, "people_list_page.html.tmpl")
	for _, want := range []string{
		`{{if eq .Kind "followers"}}{{template "people_page_current_cell" .}}{{template "people_page_other_cell" .}}{{else}}{{template "people_page_other_cell" .}}{{template "people_page_current_cell" .}}{{end}}`,
		`{{define "people_page_current_cell"}}<h1 id="people-page-title" class="people-page__cell" tabindex="-1" data-word-one="{{.WordOne}}" data-word-many="{{.WordMany}}"><span id="people-page-count">{{.Count}}</span> <span id="people-page-word">{{.Word}}</span></h1>`,
		`{{define "people_page_other_cell"}}<a id="people-page-other" class="people-page__cell" href="/u/{{.Username}}/{{.OtherKind}}" data-word-one="{{.OtherWordOne}}" data-word-many="{{.OtherWordMany}}"><span id="people-page-other-count">{{.OtherCount}}</span> <span id="people-page-other-word">{{.OtherWord}}</span></a>`,
	} {
		if !strings.Contains(tmpl, want) {
			t.Errorf("people_list_page.html.tmpl lacks %s", want)
		}
	}
	for _, id := range []string{`id="people-page-title"`, `id="people-page-count"`, `id="people-page-word"`, `id="people-page-other"`} {
		if strings.Count(tmpl, id) != 1 {
			t.Errorf("%s is written %d times, want once", id, strings.Count(tmpl, id))
		}
	}
	// The h1 is seen: the switch cell is the page heading, never clipped.
	css := p421ReadStatic(t, "css/people-list-page.css")
	if strings.Contains(css, "clip: rect(") {
		t.Errorf("people-list-page.css clips something; the h1 cell must stay visible")
	}
}

// TestPeopleListPageCSS pins the look. Amended 2026-12-01 (owner, quick
// 261201-ppd: "instead of keeping it only in the middle of the page can you
// design it better"): from 900px the page takes the full content width with
// the profile's margins, one header row over one bordered card; under 900px
// the phone column has no Back of its own and the switch is the full width.
// 44px controls, focus rings, the dark and forced colours blocks, no motion
// and no underline as before.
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
	for _, want := range []string{
		"padding: calc(var(--space-md) + var(--space-xs)) var(--space-lg) var(--space-lg);",
		".people-page__head {\n    flex-direction: row;\n    flex-wrap: wrap;",
		"border-bottom: 1px solid var(--color-border);",
		".people-page__back {\n    display: inline-flex;",
		// Amended 2026-12-02 (owner, quick 261202-ral): the search and Remove
		// all share one row, so the row takes the search's old place at the end.
		".people-page__tools {\n    flex: 1 1 auto;\n    flex-wrap: nowrap;",
		".people-page__search {\n    flex: 1 1 auto;\n    width: 170px;\n    max-width: 320px;",
		".people-page__who {\n    flex: 0 1 auto;\n    max-width: 320px;",
		".people-page__card {\n    box-sizing: border-box;\n    border: 1px solid var(--color-border);\n    border-radius: 12px;",
		"min-height: 60px;",
	} {
		if !strings.Contains(laptop, want) {
			t.Errorf("the 900px block lacks %q", want)
		}
	}
	for _, gone := range []string{"max-width: 640px;", "margin-inline: auto;", ".people-page__title", ".people-page__whose", ".people-page__cols", "--pp-rating"} {
		if strings.Contains(css, gone) {
			t.Errorf("people-list-page.css still holds %q (quick 261201-ppd dropped it)", gone)
		}
	}
	phone := css[:laptopAt]
	for _, want := range []string{".people-page__back {\n  display: none;\n}", "width: 100%;", ".people-page__switch {\n  display: flex;\n  box-sizing: border-box;\n  width: 100%;"} {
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
	for _, sel := range []string{".people-page__link:focus-visible", ".people-page__clear:focus-visible", ".people-page__input:focus-visible", "a.people-page__cell:focus-visible"} {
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

// TestPeopleListPageSwitchCSS pins the count switch (quick 261201-ppd): two
// cells in one 10px box, never a pill, each 64px tall with the number over
// the word, styled by position (the first child is the number, the last the
// word) so the pinned ids carry no classes; the h1 cell has a bar under it and
// a bold word; in forced colours the unused bars take Canvas and the current
// bar is a real CanvasText border.
func TestPeopleListPageSwitchCSS(t *testing.T) {
	css := p421ReadStatic(t, "css/people-list-page.css")
	for _, want := range []string{
		"border-radius: 10px;\n  overflow: hidden;",
		".people-page__cell {\n  display: flex;\n  flex: 1 1 0;\n  flex-direction: column;",
		"min-height: var(--space-3xl);",
		"border-bottom: 3px solid transparent;",
		".people-page__cell > :first-child {",
		"font-size: var(--font-size-display);",
		".people-page__cell > :last-child {",
		"h1.people-page__cell {\n  border-bottom-color: var(--color-text);\n}",
		"h1.people-page__cell > :last-child {\n  color: var(--color-text);\n  font-weight: var(--font-weight-semibold);\n}",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("people-list-page.css lacks %q", want)
		}
	}
	forcedAt := strings.Index(css, "@media (forced-colors: active)")
	if forcedAt < 0 {
		t.Fatal("no forced colours block")
	}
	forced := css[forcedAt:]
	for _, want := range []string{
		".people-page__cell {\n    border-top-color: Canvas;\n    border-bottom-color: Canvas;\n  }",
		"h1.people-page__cell {\n    border-bottom-color: CanvasText;\n  }",
		".people-page__cell + .people-page__cell {\n    border-left-color: CanvasText;\n  }",
	} {
		if !strings.Contains(forced, want) {
			t.Errorf("the forced colours block lacks %q", want)
		}
	}
	if strings.Contains(css, "999px") || strings.Contains(css, "border-radius: 9999") {
		t.Errorf("people-list-page.css draws a pill")
	}
}

// TestPeopleListPageReviewCSS pins the review fixes. Amended 2026-12-01
// (owner, quick 261201-jma): "I think we should make sure it does something
// which will be easy to see."
//   - Safari's own clear button is hidden, so the box has one clear button.
//   - The search box follows the theme chosen on the laptop toggle, not only
//     the device setting.
//
// Amended 2026-12-01 (owner, quick 261201-ppd: "A looks good but rating is
// looking off"): the Reliable reporter tag sits right after the name on the
// name line, which wraps it under the name only when the line is too narrow;
// the name keeps the line and ends in an ellipsis. Under 900px the tag's words
// may wrap inside the chip, so at 320px with the button the name is never
// squeezed to nothing. This replaces the phone grid that put the tag under
// @username.
func TestPeopleListPageReviewCSS(t *testing.T) {
	css := p421ReadStatic(t, "css/people-list-page.css")
	for _, want := range []string{
		".people-page__line {\n  display: flex;\n  flex-wrap: wrap;",
		".people-page__name {\n  min-width: 0;\n  max-width: 100%;",
		".people-page__tag {\n  flex: none;\n  box-sizing: border-box;\n  max-width: 100%;",
		".people-page__input::-webkit-search-cancel-button,\n.people-page__input::-webkit-search-decoration {",
		"-webkit-appearance: none;",
		"@media (prefers-color-scheme: dark) {\n  :root:not([data-theme=\"light\"]) .people-page__input {",
		":root[data-theme=\"dark\"] .people-page__input {",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("people-list-page.css lacks %q", want)
		}
	}
	phoneAt := strings.Index(css, "@media not all and (min-width: 900px) {")
	if phoneAt < 0 {
		t.Fatal("no phone block for the tag")
	}
	phone := css[phoneAt:]
	if end := strings.Index(phone[1:], "\n@media"); end > 0 {
		phone = phone[:end+1]
	}
	if !strings.Contains(phone, ".people-page__tag {\n    white-space: normal;") {
		t.Errorf("under 900px the tag's words do not wrap inside the chip")
	}
	if strings.Contains(phone, "grid-row: 2") || strings.Contains(css, "grid-column: 3") {
		t.Errorf("the tag is placed in a row or a column of its own; it belongs on the name line")
	}
}
