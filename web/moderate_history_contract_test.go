package web

// moderate_history_contract_test.go locks the History part of quick 261127-kn7
// (owner 2026-11-27): the menu row with no count, the view's markup in order,
// one date box, the one History address in moderate.js, history in PARTS and
// not in LIST_PARTS, and text only writers in the History functions.

import (
	"strings"
	"testing"
)

func TestKn7HistoryMarkup(t *testing.T) {
	tmpl := p426ReadTemplate(t)
	js := p426ReadJS(t)
	row := `<li><a class="mod-menu__row" href="?part=history" data-mod-part="history"><span class="mod-menu__label">History</span><span class="mod-chevron" aria-hidden="true"></span></a></li>`
	if n := strings.Count(tmpl, row); n != 1 {
		t.Errorf("the History menu row occurs %d times, want 1 with no count", n)
	}
	p426InOrder(t, "menu", tmpl, `data-mod-part="removed"`, `data-mod-part="history"`, `data-mod-part="find"`)
	p426InOrder(t, "the History view", tmpl, `data-mod-view-part="removed"`, `<div class="mod-view" data-mod-view-part="history" hidden>`,
		`<h2 id="mod-h-history">History <span class="mod-count" id="mod-count-history"></span></h2>`,
		`<div class="mod-history-day">`, `<label for="mod-history-day">Day</label>`, `<input type="date" id="mod-history-day">`,
		`id="mod-history-prev">Previous day</button>`, `id="mod-history-next">Next day</button>`,
		`<p class="inline-error" id="mod-history-error" role="alert" hidden></p>`,
		`<ol class="mod-list" id="mod-list-history" role="list" aria-labelledby="mod-h-history"></ol>`,
		`<p class="mod-empty" id="mod-empty-history" hidden>No decisions on this day.</p>`, `data-mod-view-part="find"`)
	if n := strings.Count(tmpl, `type="date"`); n != 1 {
		t.Errorf(`type="date" occurs %d times, want 1`, n)
	}
	if strings.Contains(tmpl, "mod-menu-count-history") {
		t.Error("the History row must have no count")
	}
	if n := strings.Count(js, "'/api/moderation/history'"); n != 1 {
		t.Errorf("the History address is quoted %d times in moderate.js, want 1", n)
	}
	if !strings.Contains(js, "var PARTS = ['people', 'check', 'comments', 'asks', 'pending', 'removed', 'history', 'find', 'ratings'];") {
		t.Error("PARTS lacks history after removed")
	}
	if !strings.Contains(js, "var LIST_PARTS = ['people', 'check', 'comments', 'asks', 'pending', 'removed'];") {
		t.Error("LIST_PARTS changed; history must not be a list part")
	}
	// Amended 2026-11-30 (owner, quick 261130-vb9): buildHistoryCommentRow
	// takes the Find answer of the comment's report.
	for _, f := range []string{"buildHistoryCard(d)", "buildHistoryDecision(d)", "buildHistoryRow(d)", "buildHistoryCommentRow(d, report)",
		"appendCommentReport(row, report)", "buildMapButton(href, report)", "appendMapButton(lead, href, report)",
		"renderHistoryCards()", "applyHistory(body)", "historyFailed(words)", "setHistoryDayControls()", "historyRowShell(d, names)"} {
		body := jsFunctionBody(t, js, f)
		p426WantNone(t, f, body, "innerHTML", "textContent", "insertAdjacentHTML", "outerHTML")
	}
	p426WantAll(t, "isDay", jsFunctionBody(t, js, "isDay(s)"), "DAY_PATTERN.test(s)", "Date.UTC(", "toISOString().slice(0, 10) === s")
	p426WantAll(t, "shiftDay", jsFunctionBody(t, js, "shiftDay(day, step)"), "Date.UTC(")
	css := p426ReadCSS(t)
	for _, sel := range []string{".mod-history-day:not([hidden])", ".mod-history-day input", ".mod-card__message", ".mod-history__decision:not([hidden])", ".mod-history__message"} {
		if !strings.Contains(css, sel) {
			t.Errorf("moderate.css lacks %s", sel)
		}
	}
}
