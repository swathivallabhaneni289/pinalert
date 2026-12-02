package web

// moderate_kcd_contract_test.go pins quick 261127-kcd (owner 2026-11-27, on
// the moderator screen, phone and laptop: "can you make the complain in bold
// and that should be the first thing to be seen clearly and then who reported
// it and who flagged and i think we can display it better without using too
// much text", and "all the text in the moderator page is like too small with
// no designing rules. i think we can design it better by making it more
// accessible") in the source of moderate.js and the page template. The drawing
// itself runs in web/moderate_views_test.mjs (the kcd tests).
//
// Honest limit of these tests' claim: static inspection proves the shapes and
// their order in the source; it cannot prove how the screen looks, which the
// live look of the quick task does.

import (
	"strings"
	"testing"
)

// TestKcdTemplateNameSlot: the item's top row holds Back, then the name slot,
// then the place in the list, then the item.
func TestKcdTemplateNameSlot(t *testing.T) {
	tmpl := p426ReadTemplate(t)
	const slot = `<div class="mod-item__name" id="mod-item-name"></div>`
	if n := strings.Count(tmpl, slot); n != 1 {
		t.Fatalf("the name slot occurs %d times, want 1", n)
	}
	p426InOrder(t, "item top row", tmpl, `<div class="mod-item__top">`,
		`<button type="button" class="mod-back" data-mod-back aria-label="Back">`, slot,
		`<p class="mod-item__place" id="mod-item-place"></p>`, `<div class="mod-item" id="mod-item"></div>`)
}

// TestKcdDrawItemFillsTheSlot: drawItem empties the slot before it builds, on
// every draw, puts the entry's name in it and answers it as the heading; a
// view that is not an item empties the slot too.
func TestKcdDrawItemFillsTheSlot(t *testing.T) {
	js := p426ReadJS(t)
	p426WantAll(t, "moderate.js", js, "var itemName = document.getElementById('mod-item-name');", "!itemName ||")
	draw := jsFunctionBody(t, js, "drawItem(part, id)")
	p426InOrder(t, "drawItem", draw, "clearChildren(itemName);", "clearChildren(itemBox);", "return null;",
		"itemName.appendChild(entry.name);", "itemBox.appendChild(entry.row);", "document.getElementById(")
	p426WantAll(t, "render", jsFunctionBody(t, js, "render(part, item, opts)"), "if (mode !== 'item') {",
		"clearChildren(itemName);")
	name := jsFunctionBody(t, js, "buildName(id, words)")
	p426WantAll(t, "buildName", name, "makeEl('h2', 'mod-row__id')", "setAttribute('tabindex', '-1')",
		"Pinalert.setText(name, words)")
	// Amended 2026-11-27 (owner, quick 261127-kn7): buildRow takes opts.
	p426WantAll(t, "buildRow", jsFunctionBody(t, js, "buildRow(report, listKey, lists, opts)"),
		"name: buildName('mod-' + slug + '-' + report.id + '-name', 'Report ' + report.id)")
	p426WantAll(t, "buildCommentRow", jsFunctionBody(t, js, "buildCommentRow(item)"),
		"name: buildName('mod-comment-' + id + '-name', 'Comment ' + id)")
}

// TestKcdItemOrder: the source order of both row builders is the drawn order:
// the lead group with the words first, then who, the evidence, the facts, the
// map button for a report, then the buttons. Amended 2026-11-30 (owner, quick
// 261130-klk): the map button moved up from the end to right after the facts.
func TestKcdItemOrder(t *testing.T) {
	js := p426ReadJS(t)
	// Amended 2026-11-30 (owner, quick 261130-vb9: "but these complaints
	// doesnt let me see the main report"): both builders draw the button with
	// buildMapButton; a comment item draws the report it is on and its button
	// (appendCommentReport) right after its facts, before Keep and Remove. The
	// link and its 'href' are made only in buildMapButton.
	// Amended 2026-12-01 (owner, quick 261201-mbu: "can we move that view on
	// the map to somewhere up?"): every item draws the map button with
	// appendMapButton, in the lead right under its words and before who; the
	// comment's report block (appendCommentReport) has no button any more.
	p426InOrder(t, "buildRow", jsFunctionBody(t, js, "buildRow(report, listKey, lists, opts)"),
		"'mod-row__lead'", "'mod-row__text'", "appendMapButton(", "'mod-row__who'", "'mod-row__evidence'", "buildFacts(",
		"'mod-row__actions'")
	// Amended 2026-12-02 (owner, quick 261202-mci: "i really cant tell what the
	// complaint is and why is it reported and what was that comment"): a comment
	// item is three labelled parts, Comment (the quote, then the who group),
	// Why it's here and On the report, whose part draws the map button under
	// the report's words, then the buttons.
	comment := jsFunctionBody(t, js, "buildCommentRow(item)")
	p426InOrder(t, "buildCommentRow", comment,
		"commentHref(", "'mod-row__lead mod-part'", "COMMENT_WORD", "'mod-row__text mod-row__text--comment'", "'mod-row__who'",
		"buildCommentFlags(item)", "buildWhyPart(", "buildOnReportPart(", "'mod-row__actions'")
	p426InOrder(t, "buildOnReportPart", jsFunctionBody(t, js, "buildOnReportPart(report, href, id)"),
		"PART_REPORT_WORD", "report.description", "Pinalert.categoryLabel(report.category)", "severityWord(report.severity)",
		"REPORT_REMOVED_LINE", "REPORT_HIDDEN_LINE", "appendMapButton(part, href, report)")
	p426WantNone(t, "buildCommentRow", comment, "'href'")
	report := jsFunctionBody(t, js, "appendCommentReport(row, report)")
	p426InOrder(t, "appendCommentReport", report,
		"ON_REPORT_WORD", "report.description", "Pinalert.categoryLabel(report.category)", "severityWord(report.severity)",
		"REPORT_REMOVED_LINE", "REPORT_HIDDEN_LINE")
	p426WantNone(t, "appendCommentReport", report, "buildMapButton(", "href")
	p426InOrder(t, "buildHistoryCommentRow", jsFunctionBody(t, js, "buildHistoryCommentRow(d, report)"),
		"appendMapButton(shell.lead, ", "appendCommentReport(row, report)", "buildHistoryDecision(d)")
	facts := jsFunctionBody(t, js, "buildFacts(words, state, keepNote)")
	p426InOrder(t, "buildFacts", facts, "'mod-row__facts'", "'mod-row__meta'", "'visually-hidden'",
		"'mod-row__state'", "KEEP_NOTE")
	p426WantAll(t, "buildRow", jsFunctionBody(t, js, "buildRow(report, listKey, lists, opts)"),
		"hasKeep && report.moderation === 'review'")
	tags := jsFunctionBody(t, js, "buildTags(name, tags)")
	// Amended 2026-11-27 (owner, quick 261127-kcd review): the list states its
	// role, which Safari drops from a list with no bullets, before its name.
	p426InOrder(t, "buildTags", tags, "makeEl('ul', 'mod-tags')", "setAttribute('role', 'list')", "setAttribute('aria-label', name)",
		"makeEl('li', 'mod-tag')", "'mod-tag__words'", "'visually-hidden'", "'mod-tag__count'")
	p426WantNone(t, "the item builders", tags+facts+comment, "innerHTML", "textContent", "createTextNode")
	// The severity label of the shared trust module left the item; severity is
	// a word in the facts line. trust.js stays loaded and guarded.
	p426WantNone(t, "moderate.js", js, "createSeverityLabel", "updateSeverityLabel")
	p426WantAll(t, "moderate.js", js, "!window.PinalertTrust")
}

// TestKcdWordCheck: the built in word check is matched by its model prefix,
// shows its words with no number, and its card says Swearing.
func TestKcdWordCheck(t *testing.T) {
	js := p426ReadJS(t)
	p426WantAll(t, "moderate.js", js, "var WORD_CHECK_PREFIX = 'pinalert-wordlist-';")
	if n := strings.Count(js, "'profanity': 'Swearing'"); n != 1 {
		t.Errorf("'profanity': 'Swearing' occurs %d times, want 1", n)
	}
	p426WantAll(t, "isWordCheck", jsFunctionBody(t, js, "isWordCheck(report)"), "report.model",
		"indexOf(WORD_CHECK_PREFIX) === 0")
	p426WantAll(t, "buildScores", jsFunctionBody(t, js, "buildScores(report)"), "isWordCheck(report)",
		"if (wordCheck || items.length === 0)")
	p426WantAll(t, "signalLine", jsFunctionBody(t, js, "signalLine(list, report)"),
		"isWordCheck(report) ? scoreWord(scores[0].key) : scoreLine(scores[0])")
}

// TestKcdMainPageLinkReadsTheState: the link test reads the moderation state,
// never the chip words.
func TestKcdMainPageLinkReadsTheState(t *testing.T) {
	js := p426ReadJS(t)
	href := jsFunctionBody(t, js, "mainPageHref(report, part)")
	p426WantAll(t, "mainPageHref", href, "hiddenFromPublic(report)", "report.moderation === 'removed'")
	p426WantNone(t, "mainPageHref", href, "moderationWord(", "stateWord(")
	p426WantAll(t, "stateWord", jsFunctionBody(t, js, "stateWord(report)"), "moderationWord(report)",
		"STILL_SHOWING_WORD", "typeof visibility === 'string'")
	p426WantAll(t, "moderate.js", js, "var REMOVED_WORD = RATING_REMOVED_WORD;", "var HELD_WORD = 'Hidden until checked';")
	if strings.Index(js, "var REMOVED_WORD = RATING_REMOVED_WORD;") < strings.Index(js, "var RATING_REMOVED_WORD = 'Removed';") {
		t.Error("REMOVED_WORD must be declared after RATING_REMOVED_WORD")
	}
}

// kcdHeadParts returns the trimmed selectors of a rule head, after any at-rule
// preamble up to the last open brace.
func kcdHeadParts(head string) []string {
	if i := strings.LastIndex(head, "{"); i >= 0 {
		head = head[i+1:]
	}
	var out []string
	for _, part := range strings.Split(head, ",") {
		out = append(out, strings.TrimSpace(part))
	}
	return out
}

// kcdLabelSelectors are the only parts of the screen at label size: four,
// and since quick 261202-mci (owner, 2026-12-02) the part labels.
var kcdLabelSelectors = map[string]bool{
	".mod-row__meta":                true,
	".mod-row__state:not([hidden])": true,
	".mod-flag-note__reasons":       true,
	".mod-card__meta":               true,
	// Amended 2026-12-02 (owner, quick 261202-mci): the small label over each
	// part of an item is a fifth quiet part.
	".mod-part__label": true,
}

// TestKcdTypeFloor: every font-size in moderate.css, media blocks included, is
// body, heading or display, except the four exact label selectors, each of
// which exists at label size; caption size never appears.
func TestKcdTypeFloor(t *testing.T) {
	css := p426ReadCSS(t)
	if strings.Contains(css, "font-size-caption") {
		t.Error("moderate.css uses the caption size")
	}
	seen := map[string]bool{}
	for _, r := range parseCSSRules(css) {
		size, ok := declsOf(r.declBody)["font-size"]
		if !ok {
			continue
		}
		parts := kcdHeadParts(r.selectorHead)
		switch size {
		case "var(--font-size-body)", "var(--font-size-heading)", "var(--font-size-display)":
		case "var(--font-size-label)":
			for _, p := range parts {
				if !kcdLabelSelectors[p] {
					t.Errorf("%s sets the label size; only the quiet parts may", p)
				}
				seen[p] = true
			}
		default:
			t.Errorf("%v: font-size %q is below the floor or not a token", parts, size)
		}
	}
	for sel := range kcdLabelSelectors {
		if !seen[sel] {
			t.Errorf("%s is no longer at the label size", sel)
		}
	}
}

// TestKcdTypeOfTheParts: the words, the lines that were 14px and the card
// lines read at the agreed sizes and weights.
func TestKcdTypeOfTheParts(t *testing.T) {
	css := p426ReadCSS(t)
	const laptop = "@media (min-width: 900px)"
	laptopBlock := p426MediaBlock(css, laptop)
	if laptopBlock == "" {
		t.Fatal("moderate.css has no 900px block")
	}
	base := parseCSSRules(p426WithoutBlock(p426WithoutBlock(css, laptop), "@media (forced-colors: active)"))
	want := func(sel string, pairs ...string) {
		t.Helper()
		r, ok := p426RuleWithSelector(base, sel)
		if !ok {
			t.Errorf("no rule for %q", sel)
			return
		}
		d := declsOf(r.declBody)
		for i := 0; i+1 < len(pairs); i += 2 {
			if d[pairs[i]] != pairs[i+1] {
				t.Errorf("%s: %s = %q, want %q", sel, pairs[i], d[pairs[i]], pairs[i+1])
			}
		}
	}
	want(".mod-row__text", "font-size", "var(--font-size-heading)", "line-height", "var(--line-height-body)",
		"font-weight", "var(--font-weight-semibold)", "overflow-wrap", "anywhere")
	for _, r := range parseCSSRules(laptopBlock) {
		for _, p := range kcdHeadParts(r.selectorHead) {
			if strings.Contains(p, ".mod-row__text") && declsOf(r.declBody)["font-size"] != "" {
				t.Errorf("the 900px block sets a font-size on %s; the words are one size on both widths", p)
			}
		}
	}
	want(".mod-page .inline-note:not([hidden])", "font-size", "var(--font-size-body)")
	// Amended 2026-11-27 (owner, quick 261127-kcd review): the Find help line
	// left (TestKcdReviewFixes).
	for _, sel := range []string{".mod-section__line", ".mod-card__signal", ".mod-cap", ".mod-gone",
		".mod-find__status", ".mod-item__place", "#mod-ratings-list .mod-row__id", ".mod-row__people", ".mod-row__by",
		".mod-row__keep-note", ".mod-tag", ".mod-scores", ".mod-item__top .mod-row__id"} {
		want(sel, "font-size", "var(--font-size-body)")
	}
	want(".mod-card__text", "font-weight", "var(--font-weight-semibold)")
	want(".mod-card__meta", "font-weight", "var(--font-weight-regular)")
	want(".mod-find label", "font-weight", "var(--font-weight-semibold)")
}

// TestKcdItemLayout: the item has no frame and shares one left edge, its
// groups sit on the spacing scale, and the laptop holds it at 640px with two
// buttons of at most 240px.
func TestKcdItemLayout(t *testing.T) {
	css := p426ReadCSS(t)
	const laptop = "@media (min-width: 900px)"
	base := parseCSSRules(p426WithoutBlock(p426WithoutBlock(css, laptop), "@media (forced-colors: active)"))
	laptopRules := parseCSSRules(p426MediaBlock(css, laptop))
	check := func(rules []cssRule, where, sel string, pairs ...string) {
		t.Helper()
		r, ok := p426RuleWithSelector(rules, sel)
		if !ok {
			t.Errorf("%s: no rule for %q", where, sel)
			return
		}
		d := declsOf(r.declBody)
		for i := 0; i+1 < len(pairs); i += 2 {
			if d[pairs[i]] != pairs[i+1] {
				t.Errorf("%s %s: %s = %q, want %q", where, sel, pairs[i], d[pairs[i]], pairs[i+1])
			}
		}
	}
	check(base, "base", ".mod-item > .mod-row", "border", "0", "padding", "0", "background", "none", "gap", "var(--space-lg)")
	check(base, "base", ".mod-item__top", "margin-bottom", "var(--space-lg)")
	check(base, "base", ".mod-item__top:not([hidden])", "display", "flex", "flex-wrap", "wrap")
	check(base, "base", ".mod-row__lead:not([hidden])", "display", "flex", "gap", "var(--space-12)")
	check(base, "base", ".mod-row__who:not([hidden])", "display", "flex", "gap", "var(--space-xs)")
	check(base, "base", ".mod-row__evidence:not([hidden])", "display", "flex", "gap", "var(--space-12)")
	check(base, "base", ".mod-row__facts:not([hidden])", "display", "flex", "gap", "var(--space-xs)")
	check(base, "base", ".mod-tags:not([hidden])", "display", "flex", "flex-wrap", "wrap", "gap", "var(--space-sm)",
		"list-style", "none")
	check(laptopRules, "900px", ".mod-item", "max-width", "640px")
	check(laptopRules, "900px", ".mod-row__actions:not([hidden])", "grid-template-columns", "repeat(2, minmax(0, 240px))",
		"gap", "var(--space-12)")
	if _, ok := p426RuleWithSelector(laptopRules, ".mod-item .mod-row__id"); ok {
		t.Error("the 900px block still sizes the item's name; it is body size on both widths")
	}
}

// TestKcdLabelsAndTargets: a label is a soft tag that never reads as a button,
// counts use even figures, every target is 44px, and nothing moves.
func TestKcdLabelsAndTargets(t *testing.T) {
	css := p426ReadCSS(t)
	rules := parseCSSRules(p426WithoutBlock(css, "@media (forced-colors: active)"))
	tag, ok := p426RuleWithSelector(rules, ".mod-tag")
	if !ok {
		t.Fatal("no rule for .mod-tag")
	}
	d := declsOf(tag.declBody)
	for name, want := range map[string]string{"border-radius": "6px", "background": "var(--color-surface)",
		"color": "var(--color-text)", "border": "0"} {
		if d[name] != want {
			t.Errorf(".mod-tag: %s = %q, want %q", name, d[name], want)
		}
	}
	if _, has := d["cursor"]; has {
		t.Error(".mod-tag sets a cursor; a label must not read as a button")
	}
	if strings.Contains(css, ".mod-tag:hover") {
		t.Error("a label has a hover look; it must not read as a button")
	}
	for _, sel := range []string{".mod-tag__count", ".mod-menu__count"} {
		r, ok := p426RuleWithSelector(rules, sel)
		if !ok || declsOf(r.declBody)["font-variant-numeric"] != "tabular-nums" {
			t.Errorf("%s does not use tabular-nums", sel)
		}
	}
	for _, sel := range []string{".mod-row__all-scores summary", ".mod-row__link:not([hidden])", ".mod-find input"} {
		r, ok := p426RuleWithSelector(rules, sel)
		if !ok || declsOf(r.declBody)["min-height"] != "var(--touch-target-min)" {
			t.Errorf("%s is not at least the 44px target", sel)
		}
	}
	if r, ok := p426RuleWithSelector(rules, ".mod-find input"); ok {
		if got := declsOf(r.declBody)["border"]; got != "1px solid var(--color-text-muted)" {
			t.Errorf(".mod-find input: border = %q, want the muted field edge", got)
		}
	}
	for _, banned := range []string{"transition", "animation", "prefers-reduced-motion"} {
		if strings.Contains(css, banned) {
			t.Errorf("moderate.css holds %q; this screen adds no motion", banned)
		}
	}
}

// TestKcdReviewFixes pins the review fixes of quick 261127-kcd (owner
// 2026-11-27: "i think we can design it better by making it more
// accessible"): one left edge in a part on the phone, edges of this screen's
// own parts at 3 to 1, the item's place apart from its name, room inside View
// on the map, dashed labels in forced colours, no Find help line, no
// name on a card, and a reason label wherever a removed report is shown.
// Amended 2026-11-30 (owner, quick 261130-klk): the map button's words are
// View on the map.
func TestKcdReviewFixes(t *testing.T) {
	css := p426ReadCSS(t)
	const laptop, forcedQ = "@media (min-width: 900px)", "@media (forced-colors: active)"
	base := parseCSSRules(p426WithoutBlock(p426WithoutBlock(css, laptop), forcedQ))
	want := func(rules []cssRule, sel string, pairs ...string) {
		t.Helper()
		r, ok := p426RuleWithSelector(rules, sel)
		if !ok {
			t.Errorf("no rule for %q", sel)
			return
		}
		d := declsOf(r.declBody)
		for i := 0; i+1 < len(pairs); i += 2 {
			if d[pairs[i]] != pairs[i+1] {
				t.Errorf("%s: %s = %q, want %q", sel, pairs[i], d[pairs[i]], pairs[i+1])
			}
		}
	}
	// One left edge: the line under a part's heading spans both columns, and
	// its rule comes after the column 2 rule it overrides.
	want(base, ".mod-section__head > .mod-section__line", "grid-column", "1 / -1")
	p426InOrder(t, "moderate.css", css, ".mod-section__head > :not(.mod-back) {", ".mod-section__head > .mod-section__line {")
	// Edges this screen owns pass 3 to 1 with the muted colour.
	want(base, ".mod-card", "border", "1px solid var(--color-text-muted)")
	want(base, ".mod-menu__rows:not([hidden])", "border", "1px solid var(--color-text-muted)")
	want(base, ".mod-row__state:not([hidden])", "border", "1px solid var(--color-text-muted)")
	// The place reads apart from the name, at body size.
	want(base, ".mod-item__place", "font-size", "var(--font-size-body)", "color", "var(--color-text-muted)")
	want(base, ".mod-item__name + .mod-item__place", "margin-left", "var(--space-sm)")
	// View on the map keeps room when its words wrap. Amended 2026-11-30
	// (owner, quick 261130-klk): the owner's words.
	want(base, ".mod-row__link:not([hidden])", "padding", "var(--space-sm) var(--space-md)",
		"min-height", "var(--touch-target-min)")
	// Labels are dashed in forced colours.
	want(parseCSSRules(p426MediaBlock(css, forcedQ)), ".mod-tag", "border", "1px dashed CanvasText")
	// No Find help line.
	tmpl := p426ReadTemplate(t)
	p426WantNone(t, "template", tmpl, "mod-find-help", "mod-find__help")
	p426WantNone(t, "find input", findTagWindow(t, tmpl, `id="mod-find"`), "aria-describedby")
	p426WantNone(t, "moderate.css", css, "mod-find__help", `"help ."`)
	// Cards hold no names: a removed card shows only the reason.
	js := p426ReadJS(t)
	p426WantNone(t, "signalLine", jsFunctionBody(t, js, "signalLine(list, report)"), "decided_by", "'by '")
	// A removed report always shows its reason label, No reason given when
	// the server sends none, in its list item and in a Find result.
	p426WantAll(t, "buildReasonTag", jsFunctionBody(t, js, "buildReasonTag(report)"),
		"buildTags(REMOVED_WHY_NAME", "REMOVED_LINE")
	p426WantAll(t, "buildAnswerEvidence", jsFunctionBody(t, js, "buildAnswerEvidence(report, list)"),
		"buildReasonTag(report)")
	// Amended 2026-12-02 (owner, quick 261202-mci): the reasons of a list that
	// decides go in the labelled Why it's here part.
	p426InOrder(t, "buildRow", jsFunctionBody(t, js, "buildRow(report, listKey, lists, opts)"),
		"buildWhy(listKey, report, entry.lists)", "buildWhyPart(", "'mod-row__evidence'", "isFind && report.moderation === 'removed'",
		"buildReasonTag(report)", "evidence.appendChild(block)")
}
