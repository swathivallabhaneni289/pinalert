package web

// review_ask_card_contract_test.go pins the owner's 2026-12-08 change to the
// review box (the owner, on the Under review window's small summary: "i think
// this should whatever the details are there while its posted", then "yes" to
// showing the report the way it looks on the map): in the Under review and the
// Removed windows the report block holds the report as its map card, built by
// updates.js with text only and drawn by updates.css with the map card's own
// sizes and tokens, on every page that has the window, the same on the phone
// and the laptop. The Node harness (updates_test.mjs) runs the real script.

import (
	"regexp"
	"sort"
	"strings"
	"testing"
)

// TestReviewAskCardMarkupAndWiring: the block is empty in the template, every
// id updates.js reads for the box is still in the template (a missing one
// would turn the whole box off on every page), and the header comment carries
// the dated amendment with the owner's words.
func TestReviewAskCardMarkupAndWiring(t *testing.T) {
	box := p421ReadTemplate(t, "review_ask_box.html.tmpl")
	parts := strings.SplitN(box, "*/}}", 2)
	head, markup := parts[0], parts[1]
	for _, want := range []string{
		"Amended 2026-12-08",
		`"i
  think this should whatever the details are there while its posted"`,
		`"yes" to showing the report the way it looks on the map`,
	} {
		if !strings.Contains(head, want) {
			t.Errorf("the header comment lacks %q", want)
		}
	}
	if !strings.Contains(markup, `<div class="review-ask__report" id="review-ask-report" hidden></div>`) {
		t.Error("the report block is not the empty host the script fills")
	}
	for _, gone := range []string{"review-ask-text", "review-ask-what", "review-ask-posted"} {
		if strings.Contains(markup, gone) {
			t.Errorf("the box still holds %q", gone)
		}
	}

	code := stripJSComments(p421ReadStatic(t, "js/updates.js"))
	ids := regexp.MustCompile(`getElementById\('(review-ask-[a-z-]+)'\)`).FindAllStringSubmatch(code, -1)
	if len(ids) < 10 {
		t.Fatalf("updates.js reads %d box ids, want the whole box", len(ids))
	}
	for _, m := range ids {
		if !strings.Contains(markup, `id="`+m[1]+`"`) {
			t.Errorf("updates.js reads #%s, which the box does not have", m[1])
		}
	}
}

// TestReviewAskCardScript: the card is built in updates.js, which needs no
// trust.js or map.js, from fixed classes and text nodes only; the severity and
// the icon reach a class only through closed lists, the icon list is the
// app's own category list, and the card holds no link, button or focus stop.
func TestReviewAskCardScript(t *testing.T) {
	code := stripJSComments(p421ReadStatic(t, "js/updates.js"))
	card := jsFunctionBody(t, code, "buildReportCard(")
	for _, want := range []string{
		"cardPart('div', 'review-ask__reporter')", "cardPart('span', 'review-ask__disc', initialOf(username))",
		"cardPart('span', 'review-ask__name'", "cardPart('span', 'review-ask__handle', '@' + username)",
		"'review-ask__severity review-ask__severity--' + level", "cardPart('p', 'review-ask__title', words)",
		"'icon-badge icon-badge--sm'", "'icon-glyph icon-glyph--' + key", "cardPart('p', 'review-ask__meta-line', line)",
		"document.createTextNode(' confirmed')", "document.createTextNode(' disputed')",
		"SEVERITY_CLASS[level]", "CARD_CATEGORIES.indexOf(body.category_key) === -1 ? 'other'",
		"body.confirmed_text", "body.disputed_text", "body.when", "body.username", "body.name",
	} {
		if !strings.Contains(card, want) {
			t.Errorf("buildReportCard lacks %q", want)
		}
	}
	// The card's top line comes first and the counts last, as in the bubble.
	p421InOrder(t, "buildReportCard", card,
		"'review-ask__reporter'", "'review-ask__pills'", "'review-ask__title'", "'review-ask__meta'", "'review-ask__trust'")
	for _, banned := range []string{
		"innerHTML", "insertAdjacentHTML", "outerHTML", "'href'", "tabindex", "createElement('a')",
		"createElement('button')", "'button'", "body.area", "PinalertTrust", "PinalertVotes", "Pinalert.",
	} {
		if strings.Contains(card, banned) {
			t.Errorf("buildReportCard holds %q", banned)
		}
	}
	part := jsFunctionBody(t, code, "cardPart(")
	if !strings.Contains(part, "el.setAttribute('class', className)") || !strings.Contains(part, "el.textContent = words") {
		t.Error("cardPart does not set a fixed class and text only")
	}
	if strings.Contains(code, "innerHTML") {
		t.Error("updates.js holds innerHTML")
	}

	// The icon list holds exactly app.js's KNOWN_CATEGORIES: CATEGORIES and
	// RETIRED_CATEGORIES.
	app := stripJSComments(p421ReadStatic(t, "js/app.js"))
	listOf := func(src, name string) []string {
		m := regexp.MustCompile(`var ` + name + ` = \[([^\]]*)\]`).FindStringSubmatch(src)
		if m == nil {
			t.Fatalf("no list %s", name)
		}
		var out []string
		for _, q := range regexp.MustCompile(`'([a-z_]+)'`).FindAllStringSubmatch(m[1], -1) {
			out = append(out, q[1])
		}
		sort.Strings(out)
		return out
	}
	want := append(listOf(app, "CATEGORIES"), listOf(app, "RETIRED_CATEGORIES")...)
	sort.Strings(want)
	if got := listOf(code, "CARD_CATEGORIES"); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("CARD_CATEGORIES = %v, want app.js's %v", got, want)
	}
}

// rcDecls returns the declarations of a rule body as a set of trimmed lines.
func rcDecls(body string) map[string]bool {
	out := map[string]bool{}
	for _, line := range strings.Split(body, "\n") {
		if d := strings.TrimSpace(line); d != "" {
			out[d] = true
		}
	}
	return out
}

// rcTopDecls merges the declarations of every top level rule of css whose
// selector line is exactly selector (alone, or the last line of a selector
// list), and fails when there is none. A rule inside a media block is
// indented and never matches.
func rcTopDecls(t *testing.T, file, css, selector string) map[string]bool {
	t.Helper()
	found := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(selector) + ` \{([^}]*)\}`).FindAllStringSubmatch(css, -1)
	if len(found) == 0 {
		t.Fatalf("%s has no rule for %q", file, selector)
	}
	var all strings.Builder
	for _, m := range found {
		all.WriteString(m[1])
		all.WriteString("\n")
	}
	return rcDecls(all.String())
}

// TestReviewAskCardLooksLikeTheMapCard: every card rule sits in updates.css,
// which every page with the window loads after main.css, and copies the map
// card's own declarations from trust.css for the parts the owner named: the
// reporter disc and name lines, the severity tag and its three fills, the
// title, the category line with its 32px disc and 20px glyph, and the counts.
// No new colour: only the app's colour tokens and, in forced colours, the
// system ones.
func TestReviewAskCardLooksLikeTheMapCard(t *testing.T) {
	css := stripCSSComments(p421ReadStatic(t, "css/updates.css"))
	trust := stripCSSComments(p421ReadStatic(t, "css/trust.css"))
	pairs := []struct {
		ours, theirs string
		shared       []string
	}{
		{".review-ask__card", ".popup-card:not([hidden])", []string{
			"border-left: 4px solid var(--severity-current, var(--color-border));", "background: var(--color-bg);", "color: var(--color-text);"}},
		{".review-ask__card", ".popup-card__body", []string{"padding: var(--space-md);"}},
		{".review-ask__reporter", ".popup-card a.popup-card__reporter:not([hidden])", []string{
			"display: grid;", "grid-template-rows: auto auto;", "column-gap: var(--space-sm);", "min-height: var(--touch-target-min);", "padding: 0 var(--space-xs);"}},
		{".review-ask__disc", ".popup-card__reporter-disc:not([hidden])", []string{
			"width: 32px;", "height: 32px;", "border: 1px solid var(--color-border);", "border-radius: 16px;",
			"background: var(--color-surface);", "font-size: var(--font-size-label);", "font-weight: var(--font-weight-semibold);"}},
		{".review-ask__name", ".popup-card__reporter-name", []string{
			"font-size: var(--font-size-label);", "line-height: var(--line-height-label);", "font-weight: var(--font-weight-semibold);"}},
		{".review-ask__handle", ".popup-card__reporter-handle", []string{
			"color: var(--color-text-muted);", "font-size: var(--font-size-caption);", "line-height: var(--line-height-caption);"}},
		{".review-ask__severity", ".severity-label:not([hidden])", []string{
			"display: inline-flex;", "min-height: 24px;", "padding: 0 var(--space-sm);", "border: 1px solid transparent;",
			"border-radius: 12px;", "font-size: var(--font-size-label);", "font-weight: var(--font-weight-semibold);"}},
		{".review-ask__severity--critical", ".severity-label.severity-label--critical", []string{
			"background: var(--color-severity-critical-bg);", "color: var(--color-severity-critical);"}},
		{".review-ask__severity--medium", ".severity-label.severity-label--medium", []string{"background: var(--color-severity-medium-bg);"}},
		{".review-ask__severity--low", ".severity-label.severity-label--low", []string{"background: var(--color-severity-low-bg);"}},
		{".review-ask__severity--low::before", ".severity-label.severity-label--low::before", []string{
			"width: 8px;", "height: 8px;", "border-radius: 50%;", "background-color: var(--severity-current);"}},
		{".review-ask__title", ".leaflet-container .popup-card .popup-card__title:not([hidden])", []string{
			"margin: var(--space-sm) 0 0;", "padding: 0 var(--space-xs);", "font-size: var(--font-size-heading);",
			"line-height: var(--line-height-heading);", "font-weight: var(--font-weight-semibold);"}},
		{".review-ask__meta", ".popup-card__meta:not([hidden])", []string{
			"display: flex;", "gap: var(--space-sm);", "margin-top: var(--space-xs);", "color: var(--color-text-muted);"}},
		{".review-ask__meta > .icon-badge", ".popup-card__meta > .icon-badge", []string{
			"margin: -2px 0 calc((calc(var(--font-size-label) * var(--line-height-label)) - 32px) / 2);"}},
		{".review-ask__meta .icon-badge .icon-glyph", ".leaflet-container .popup-card .icon-badge .icon-glyph", []string{"width: 20px;", "height: 20px;"}},
		{".review-ask__trust", ".trust-card:not([hidden])", []string{
			"margin-top: var(--space-md);", "border: 1px solid var(--color-border);", "border-radius: 12px;"}},
		{".review-ask__counts", ".trust-card__counts", []string{"font-size: var(--font-size-body);", "line-height: var(--line-height-body);"}},
		{".review-ask__num", ".trust-num", []string{"font-weight: var(--font-weight-semibold);", "color: var(--color-text);"}},
	}
	for _, p := range pairs {
		ours := rcTopDecls(t, "updates.css", css, p.ours)
		theirs := rcTopDecls(t, "trust.css", trust, p.theirs)
		for _, d := range p.shared {
			if !theirs[d] {
				t.Errorf("trust.css %s no longer has %q; look again at the map card", p.theirs, d)
			}
			if !ours[d] {
				t.Errorf("updates.css %s lacks the map card's %q", p.ours, d)
			}
		}
	}
	// The block never shrinks in the scrolling window body, and the words are
	// not cut at four lines.
	block := rcDecls(uoeRuleBody(t, "updates.css", css, ".review-ask__report:not([hidden])"))
	for _, d := range []string{"flex: none;", "overflow: hidden;", "border-radius: 12px;", "overflow-wrap: anywhere;"} {
		if !block[d] {
			t.Errorf("the report block lacks %q", d)
		}
	}
	if strings.Contains(uoeRuleBody(t, "updates.css", css, ".review-ask__title"), "line-clamp") {
		t.Error("the card's words are cut")
	}

	// No new colour in any card rule, and the forced colours block keeps the
	// bar, the edges, the tag and the dot.
	var cardRules strings.Builder
	for _, m := range regexp.MustCompile(`(?m)^\s*(\.review-ask__(?:card|reporter|disc|who|name|handle|pills|severity|title|meta|trust|count|num)[^{]*)\{([^}]*)\}`).FindAllStringSubmatch(css, -1) {
		cardRules.WriteString(m[2])
	}
	if cardRules.Len() == 0 {
		t.Fatal("found no card rules in updates.css")
	}
	values := regexp.MustCompile(`white-space: [a-z]+;`).ReplaceAllString(cardRules.String(), "")
	if regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b|rgba?\(|hsla?\(|\b(?:red|white|black|gray|grey|purple)\b`).MatchString(values) {
		t.Error("a card rule sets its own colour; use the app's tokens")
	}
	forced := ""
	for _, span := range p408MediaSpans(css, "(forced-colors: active)") {
		forced += css[span[1]:span[2]]
	}
	for _, want := range []string{".review-ask__card {", "border-left-color: CanvasText;", ".review-ask__severity {", ".review-ask__severity--low::before", ".review-ask__disc,"} {
		if !strings.Contains(forced, want) {
			t.Errorf("the forced colours block lacks %q", want)
		}
	}

	// Every page with the window loads main.css and updates.css, so the card
	// looks the same on all of them.
	for _, page := range []string{"index.html.tmpl", "profile.html.tmpl", "settings.html.tmpl", "alerts.html.tmpl", "person.html.tmpl", "people_list_page.html.tmpl"} {
		tmpl := p421ReadTemplate(t, page)
		if !strings.Contains(tmpl, `{{template "review_ask_box.html.tmpl" .}}`) {
			continue
		}
		p421InOrder(t, page+" stylesheets", tmpl, `/static/css/main.css?v={{.AssetVersion}}`, `/static/css/updates.css?v={{.AssetVersion}}`)
	}
}

// TestReviewAskCardNoDashes: no en or em dash in any file the change touched.
func TestReviewAskCardNoDashes(t *testing.T) {
	for _, path := range []string{
		"templates/review_ask_box.html.tmpl", "static/js/updates.js", "static/css/updates.css", "updates_test.mjs",
		"review_ask_card_contract_test.go",
		"../internal/store/queries/review_asks.sql", "../internal/service/reviewask.go",
		"../internal/service/review_ask_test.go", "../internal/api/handlers/reviewask.go",
		"../internal/api/handlers/review_ask_e2e_test.go",
	} {
		text := rzReadRepo(t, path)
		for _, dash := range []string{string(rune(0x2013)), string(rune(0x2014))} {
			if strings.Contains(text, dash) {
				t.Errorf("%s holds a dash %q", path, dash)
			}
		}
	}
}
