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
	p426WantAll(t, "buildRow", jsFunctionBody(t, js, "buildRow(report, listKey, lists)"),
		"name: buildName('mod-' + slug + '-' + report.id + '-name', 'Report ' + report.id)")
	p426WantAll(t, "buildCommentRow", jsFunctionBody(t, js, "buildCommentRow(item)"),
		"name: buildName('mod-comment-' + id + '-name', 'Comment ' + id)")
}

// TestKcdItemOrder: the source order of both row builders is the drawn order:
// the lead group with the words first, then who, the evidence, the facts, the
// buttons and, for a report, the main page link.
func TestKcdItemOrder(t *testing.T) {
	js := p426ReadJS(t)
	p426InOrder(t, "buildRow", jsFunctionBody(t, js, "buildRow(report, listKey, lists)"),
		"'mod-row__lead'", "'mod-row__text'", "'mod-row__who'", "'mod-row__evidence'", "buildFacts(",
		"'mod-row__actions'", "MAIN_PAGE_LINK_TEXT")
	comment := jsFunctionBody(t, js, "buildCommentRow(item)")
	p426InOrder(t, "buildCommentRow", comment,
		"'mod-row__lead'", "'mod-row__text mod-row__text--comment'", "'mod-row__who'", "'mod-row__evidence'",
		"buildFacts(", "'mod-row__actions'")
	p426WantNone(t, "buildCommentRow", comment, "MAIN_PAGE_LINK_TEXT", "'href'")
	facts := jsFunctionBody(t, js, "buildFacts(words, state, keepNote)")
	p426InOrder(t, "buildFacts", facts, "'mod-row__facts'", "'mod-row__meta'", "'visually-hidden'",
		"'mod-row__state'", "KEEP_NOTE")
	p426WantAll(t, "buildRow", jsFunctionBody(t, js, "buildRow(report, listKey, lists)"),
		"hasKeep && report.moderation === 'review'")
	tags := jsFunctionBody(t, js, "buildTags(name, tags)")
	p426InOrder(t, "buildTags", tags, "makeEl('ul', 'mod-tags')", "setAttribute('aria-label', name)",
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
