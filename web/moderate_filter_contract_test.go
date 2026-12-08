package web

// moderate_filter_contract_test.go pins the reason filter of the moderator's
// flagged lists (owner 2026-12-08: "i think we should have like a filter for
// flagged reports or comments in the moderator page", then, offered a filter
// inside a list by reason, "yeah which filters stuff and helps us finds
// reports easily"): Flagged reports and Flagged comments each hold one empty,
// hidden row named "Filter by reason" between the head and the list, with the
// line a reason that leaves nothing shows; no other part has one. moderate.js
// offers only the five flag reasons in the flag box's order, writes every word
// as text, reads one filtered set for the cards and the map, and keeps the
// counts full. The stylesheet builds the buttons on .btn with a 44px floor and
// no radius of its own, the picked one with the picked reason look and a
// forced colours rule for its check, and one look on both widths.
//
// Honest limit of this test's claim: it reads the source. The node test
// web/moderate_filter_test.mjs runs the filter, its counts, the map, the
// decisions and the reloads, and a browser shows the row itself.

import (
	"os"
	"strings"
	"testing"
)

var mfFilterParts = []struct{ part, slug, none string }{
	{"people", "people", "No flagged reports for this reason."},
	{"comments", "comments", "No flagged comments for this reason."},
}

func TestModFilterRowsInTheTwoFlaggedLists(t *testing.T) {
	tmpl := p426ReadTemplate(t)
	if n := strings.Count(tmpl, `class="mod-filter"`); n != 2 {
		t.Errorf(`class="mod-filter" occurs %d times, want 2`, n)
	}
	for _, p := range mfFilterParts {
		sec := mmpSection(t, tmpl, p.part)
		bodyAt := strings.Index(sec, `<div class="mod-section__body">`)
		if bodyAt < 0 {
			t.Fatalf("%s has no section body", p.part)
		}
		head, body := sec[:bodyAt], sec[bodyAt:]
		p426WantNone(t, p.part+" head", head, "mod-filter")
		row := `<div class="mod-filter" id="mod-filter-` + p.part + `" role="group" aria-label="Filter by reason" hidden></div>`
		if n := strings.Count(tmpl, row); n != 1 {
			t.Errorf("%s: the empty hidden filter row occurs %d times, want 1: %s", p.part, n, row)
		}
		none := `<p class="mod-empty" id="mod-filter-none-` + p.part + `" hidden>` + p.none + `</p>`
		if n := strings.Count(tmpl, none); n != 1 {
			t.Errorf("%s: the line of a reason that leaves nothing occurs %d times, want 1: %s", p.part, n, none)
		}
		// Under the head, above the list; the line sits under the list.
		p426InOrder(t, p.part+" body", body, `<div class="mod-section__body">`, `id="mod-filter-`+p.part+`"`,
			`id="mod-list-`+p.slug+`"`, `id="mod-filter-none-`+p.part+`"`, `id="mod-empty-`+p.slug+`"`)
		for _, id := range []string{"mod-filter-" + p.part, "mod-filter-none-" + p.part} {
			if n := strings.Count(tmpl, `id="`+id+`"`); n != 1 {
				t.Errorf(`id="%s" occurs %d times, want 1`, id, n)
			}
		}
	}
	for _, part := range []string{"check", "asks", "pending", "removed", "history", "find", "ratings"} {
		p426WantNone(t, part, mmpSection(t, tmpl, part), "mod-filter")
	}
}

func TestModFilterScript(t *testing.T) {
	js := p426ReadJS(t)
	// The five reasons in the flag box's order (service.FlagReasons), by slug.
	// The words come from the JSON (TestModerateUsesSetTextOnly), so the
	// script types none of the flag labels.
	p426WantAll(t, "moderate.js", js, "var FILTER_REASONS = ['spam', 'abusive', 'false', 'dangerous', 'other'];",
		"var FILTER_ALL_WORD = 'All';", "var FILTER_PARTS = ['people', 'comments'];")
	flagGo, err := os.ReadFile("../internal/service/flag.go")
	if err != nil {
		t.Fatalf("reading flag.go: %v", err)
	}
	p426WantAll(t, "flag.go", string(flagGo), "var FlagReasons = []FlagReason{FlagSpam, FlagAbusive, FlagFalse, FlagDangerous, FlagOther}",
		`FlagSpam      FlagReason = "spam"`, `FlagAbusive   FlagReason = "abusive"`, `FlagFalse     FlagReason = "false"`,
		`FlagDangerous FlagReason = "dangerous"`, `FlagOther     FlagReason = "other"`)

	// The rows are wired only when they are on the page; a page without them
	// is unchanged.
	p426WantAll(t, "moderate.js", js, "document.getElementById('mod-filter-' + part)",
		"document.getElementById('mod-filter-none-' + part)", "(part !== 'comments' || commentsUi)")

	// A reason counts from a report's flags.reasons or a comment's
	// flag_counts, with its label and a count of 1 or more.
	reasons := jsFunctionBody(t, js, "reasonsOf(part, item)")
	p426WantAll(t, "reasonsOf", reasons, "item.flag_counts", "(item.flags || {}).reasons", "typeof reason.reason === 'string'",
		"typeof reason.label === 'string'", "FILTER_REASONS.indexOf(key) !== -1", "toCount(reason.count) > 0")

	// Each button is a real toggle button with its words, a comma for a
	// screen reader and its count in its own span, all as text.
	button := jsFunctionBody(t, js, "buildFilterButton(key, words, n)")
	p426WantAll(t, "buildFilterButton", button, "makeEl('button', 'btn mod-filter__btn')", "setAttribute('type', 'button')",
		"setAttribute('data-mod-filter', key)", "Pinalert.setText(label, words)", "makeEl('span', 'visually-hidden')",
		"makeEl('span', 'mod-filter__count')", "Pinalert.setText(count, String(n))")

	// The row: All first, then the reasons any item carries, no row when none
	// does, a picked reason nobody carries falls back to All, aria-pressed on
	// every button, and the line only when the picked reason leaves nothing.
	render := jsFunctionBody(t, js, "renderFilter(part)")
	p426InOrder(t, "renderFilter", render, "allItemsOf(part).forEach(", "reasonFilter[part] = '';",
		"buildFilterButton('', FILTER_ALL_WORD, 0)", "buildFilterButton(r.key, r.words, counts[r.key])",
		"ui.row.hidden = offered.length === 0;", "setAttribute('aria-pressed'",
		"ui.none.hidden = reasonFilter[part] === '' || itemsOf(part).length > 0;")
	p426WantAll(t, "renderFilter", render, "sig !== ui.sig", "again.focus()")

	// One filtered set: itemsOf filters, and the cards, both map branches,
	// the item's place and the next item read it. The counts stay full.
	p426WantAll(t, "itemsOf", jsFunctionBody(t, js, "itemsOf(part)"), "allItemsOf(part)", "chosenReason(part)", "carries(part, item, reason)")
	list := jsFunctionBody(t, js, "renderList(list)")
	p426InOrder(t, "renderList", list, "renderFilter(list.part);", "itemsOf(list.part).forEach(")
	p426WantNone(t, "renderList", list, "listData[list.key].forEach(")
	comments := jsFunctionBody(t, js, "renderCommentCards()")
	p426InOrder(t, "renderCommentCards", comments, "renderFilter('comments');", "itemsOf('comments').forEach(")
	p426WantNone(t, "renderCommentCards", comments, "commentData.forEach(")
	pins := jsFunctionBody(t, js, "mapPins(part)")
	// Amended 2026-12-08 (owner: "i think removed comments should also be
	// placed in the removed section in the moderator and it should have a
	// dropdown for comments and reports"): the one pin per report branch also
	// serves Removed while it shows its comments, so both branches read
	// itemsOf(part), which is itemsOf('comments') on Flagged comments.
	p426WantAll(t, "mapPins", pins, "if (part === 'comments' || (part === 'removed' && showsRemovedComments())) {", "itemsOf(part).forEach(")
	if n := strings.Count(pins, "itemsOf(part).forEach("); n != 2 {
		t.Errorf("mapPins reads itemsOf(part).forEach( %d times, want 2 (the comment branch and the report branch)", n)
	}
	p426WantNone(t, "mapPins", pins, "commentData.forEach(")
	p426WantNone(t, "renderCounts", jsFunctionBody(t, js, "renderCounts()"), "itemsOf(")
	p426WantNone(t, "renderCommentCount", jsFunctionBody(t, js, "renderCommentCount()"), "itemsOf(")
	p426WantAll(t, "drawItem", jsFunctionBody(t, js, "drawItem(part, id)"), "var items = itemsOf(part);", "placeLine(at, items.length)")
	p426WantAll(t, "moveOn", jsFunctionBody(t, js, "moveOn(part, index, reloaded)"), "var items = itemsOf(part);")
	// After the picked reason's last item is decided, the list opens.
	p426WantAll(t, "actionDone", jsFunctionBody(t, js, "actionDone(entry, action, body)"),
		"var reason = chosenReason(part);", "if (still && filterRanOut(part, reason)) {", "moveOn(part, Infinity, true);")
	p426WantAll(t, "commentActionDone", jsFunctionBody(t, js, "commentActionDone(entry, action)"),
		"var reason = chosenReason('comments');", "if (still && filterRanOut('comments', reason)) {", "moveOn('comments', Infinity, true);")
	// An item the filter hides opens with the filter on All.
	p426WantAll(t, "route", jsFunctionBody(t, js, "route(mode)"), "allItemsOf(part).some(", "reasonFilter[part] = '';", "redrawPart(part);")

	// A press goes through the root's one click listener (the listener count
	// stays 12, TestModerateCommentsSection), and the map follows it.
	p426InOrder(t, "onRootClick", jsFunctionBody(t, js, "onRootClick(evt)"), "target.closest('button[data-mod-map-toggle]')",
		"target.closest('button[data-mod-filter]')", "onFilterButton(filterButton);", "target.closest('a[data-mod-item]')")
	press := jsFunctionBody(t, js, "onFilterButton(button)")
	p426WantAll(t, "onFilterButton", press, "FILTER_REASONS.indexOf(key) !== -1", "reasonFilter[part] = key === reasonFilter[part] ? '' : key;",
		"redrawPart(part);", "if (mapPart === part) {", "renderMap('part', part);")

	for name, body := range map[string]string{"reasonsOf": reasons, "buildFilterButton": button, "renderFilter": render, "onFilterButton": press} {
		p426WantNone(t, name, body, "innerHTML", "outerHTML", "insertAdjacentHTML", "createTextNode", "'href'")
	}
}

func TestModFilterStylesheet(t *testing.T) {
	css := p426ReadCSS(t)
	const laptop, phone, hover, forced = "@media (min-width: 900px)", "@media (max-width: 899.98px)", "@media (hover: hover)", "@media (forced-colors: active)"
	base := parseCSSRules(p426WithoutBlock(p426WithoutBlock(css, laptop), forced))
	rule := func(rules []cssRule, where, sel string) map[string]string {
		t.Helper()
		r, ok := p426RuleWithSelector(rules, sel)
		if !ok {
			t.Errorf("%s: no rule for %q", where, sel)
			return map[string]string{}
		}
		return declsOf(r.declBody)
	}
	want := func(rules []cssRule, where, sel string, pairs ...string) {
		t.Helper()
		d := rule(rules, where, sel)
		for i := 0; i+1 < len(pairs); i += 2 {
			if d[pairs[i]] != pairs[i+1] {
				t.Errorf("%s %s: %s = %q, want %q", where, sel, pairs[i], d[pairs[i]], pairs[i+1])
			}
		}
	}

	// The row wraps onto more lines and never scrolls sideways; the hidden
	// guard keeps an empty row hidden.
	want(base, "base", ".mod-filter:not([hidden])", "display", "flex", "flex-wrap", "wrap", "gap", "var(--space-sm)",
		"margin", "0 0 var(--space-md)")
	row := rule(base, "base", ".mod-filter:not([hidden])")
	for _, banned := range []string{"overflow", "overflow-x", "white-space"} {
		if _, has := row[banned]; has {
			t.Errorf(".mod-filter:not([hidden]) sets %s; the row wraps and never scrolls sideways", banned)
		}
	}

	// The buttons are .btn with a 44px floor, quiet at the regular weight,
	// and no radius of their own: .btn's 6px is under half the 44px height,
	// so no button is a pill (TestReadOnlyLabelsRoundedControlsNot).
	want(base, "base", ".mod-filter__btn", "min-height", "var(--touch-target-min)", "font-weight", "var(--font-weight-regular)",
		"padding", "var(--space-sm) var(--space-md)", "gap", "var(--space-sm)")
	for _, r := range parseCSSRules(css) {
		if strings.Contains(r.selectorHead, "mod-filter") {
			if _, has := declsOf(r.declBody)["border-radius"]; has {
				t.Errorf("%s sets a radius; the filter buttons keep .btn's 6px", strings.TrimSpace(r.selectorHead))
			}
		}
	}
	mainCSS, err := StaticFS.ReadFile("static/css/main.css")
	if err != nil {
		t.Fatalf("reading main.css: %v", err)
	}
	btn := rule(parseCSSRules(string(mainCSS)), "main.css", ".btn")
	if btn["border-radius"] != "6px" || btn["min-height"] != "var(--touch-target-min)" {
		t.Errorf("main.css .btn: border-radius %q, min-height %q; the filter buttons rely on 6px and the 44px floor",
			btn["border-radius"], btn["min-height"])
	}

	// The picked reason: the soft grey fill, weight 600 and the check, as a
	// picked reason of the Why remove? box. The head carries .btn, so at
	// (0,4,0) and later in the page its hover rule beats chrome.css's .btn
	// hover and the fill stays under the pointer.
	pressed := `.btn.mod-filter__btn[aria-pressed="true"]`
	want(base, "base", pressed, "background", "var(--color-surface)", "color", "var(--color-text)",
		"font-weight", "var(--font-weight-semibold)")
	if _, ok := p426RuleWithSelector(base, pressed+":hover"); !ok {
		t.Errorf("no hover rule for %s", pressed)
	}
	want(base, "base", `.mod-filter__btn[aria-pressed="true"]::before`, "content", `""`, "width", "16px", "height", "16px",
		"background-color", "currentColor", "mask-image", `url("/static/icons/check.svg")`,
		"-webkit-mask-image", `url("/static/icons/check.svg")`)
	want(base, "base", ".mod-filter__count", "font-weight", "var(--font-weight-semibold)", "font-variant-numeric", "tabular-nums")

	// One look on the phone and the laptop.
	for _, block := range []string{laptop, phone, hover} {
		if strings.Contains(p426MediaBlock(css, block), "mod-filter") {
			t.Errorf("the %s block styles the filter row; it looks the same on both widths", block)
		}
	}

	// Forced colours: the picked one keeps a mark when its fill is dropped,
	// and its check takes the button colour (TestF3cEveryMaskIconHasAForcedColoursRule).
	fc := parseCSSRules(p426MediaBlock(css, forced))
	want(fc, "forced", pressed, "border", "2px solid Highlight")
	want(fc, "forced", pressed+":hover", "border", "2px solid Highlight")
	want(fc, "forced", `.mod-filter__btn[aria-pressed="true"]::before`, "forced-color-adjust", "none", "background-color", "ButtonText")
}
