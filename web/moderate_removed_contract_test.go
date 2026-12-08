package web

// moderate_removed_contract_test.go pins the Show select of the moderator's
// Removed part (owner 2026-12-08: "i think removed comments should also be
// placed in the removed section in the moderator and it should have a
// dropdown for comments and reports"). The part's body starts with one
// labelled native select, Reports (the default) then Comments, above the
// list, with an empty line for each choice; no other part has one. The
// select looks like the History day box on both widths, never fully rounded,
// with a forced colours edge. moderate.js offers the two values, starts on
// Reports whatever the browser put back, draws a removed comment's item with
// no button, writes every word as text, keeps the list an item came from in
// its history entry, and counts both lists in the menu row. Amended
// 2026-12-08 (owner, asked whether a mistaken comment Remove should be
// undone: "yes"): the removed comment's item has one button, Restore, which
// asks first in the decision box and is answered as a report Restore.
//
// Honest limit of this test's claim: it reads the source. The node test
// web/moderate_removed_test.mjs runs the choice, its counts, the map, Back
// and Forward and the reloads, and a browser shows the row itself.

import (
	"strings"
	"testing"
)

func TestRemovedOfTemplate(t *testing.T) {
	tmpl := p426ReadTemplate(t)
	row := `<div class="mod-removed-of">
              <label for="mod-removed-of">Show</label>
              <select id="mod-removed-of" autocomplete="off">
                <option value="reports" selected>Reports</option>
                <option value="comments">Comments</option>
              </select>
            </div>`
	if n := strings.Count(tmpl, row); n != 1 {
		t.Fatalf("the Show row of Removed occurs %d times, want exactly 1:\n%s", n, row)
	}
	for _, s := range []string{"mod-removed-of", "<select", "<option", "No removed comments.", "mod-empty-removed-comments"} {
		want := 1
		switch s {
		case "mod-removed-of":
			want = 3 // the row's class, the label's for and the select's id
		case "<option":
			want = 2
		}
		if n := strings.Count(tmpl, s); n != want {
			t.Errorf("the template holds %q %d times, want %d", s, n, want)
		}
	}
	// It sits in the Removed part, first in its body, before the list and
	// the two empty lines.
	start := strings.Index(tmpl, `data-mod-view-part="removed"`)
	if start < 0 {
		t.Fatal("no Removed part")
	}
	part := tmpl[start:]
	part = part[:strings.Index(part, "</section>")]
	p426InOrder(t, "the Removed part", part, `<div class="mod-section__body">`, `<div class="mod-removed-of">`,
		`id="mod-list-removed"`, `<p class="mod-empty" id="mod-empty-removed" hidden>No removed reports.</p>`,
		`<p class="mod-empty" id="mod-empty-removed-comments" hidden>No removed comments.</p>`)
	if !strings.Contains(part, row) {
		t.Error("the Show row is not in the Removed part")
	}
	// Few words: no hint line under the select.
	after := part[strings.Index(part, "</select>"):]
	if i := strings.Index(after, "<ol"); i < 0 || strings.Contains(after[:i], "<p") {
		t.Error("nothing but the closing of the row may come between the select and the list")
	}
}

func TestRemovedOfStylesheet(t *testing.T) {
	css := p426ReadCSS(t)
	const laptop, forced = "@media (min-width: 900px)", "@media (forced-colors: active)"
	base := parseCSSRules(p426WithoutBlock(p426WithoutBlock(css, laptop), forced))
	want := func(sel string, pairs ...string) map[string]string {
		t.Helper()
		r, ok := p426RuleWithSelector(base, sel)
		if !ok {
			t.Errorf("no rule for %q", sel)
			return map[string]string{}
		}
		d := declsOf(r.declBody)
		for i := 0; i+1 < len(pairs); i += 2 {
			if d[pairs[i]] != pairs[i+1] {
				t.Errorf("%s: %s = %q, want %q", sel, pairs[i], d[pairs[i]], pairs[i+1])
			}
		}
		return d
	}
	want(".mod-removed-of:not([hidden])", "display", "flex", "flex-wrap", "wrap", "gap", "var(--space-sm)",
		"margin", "0 0 var(--space-md)")
	want(".mod-removed-of label", "flex", "1 0 100%", "font-weight", "var(--font-weight-semibold)")
	sel := want(".mod-removed-of select", "flex", "1 0 100%", "max-width", "100%", "min-height", "var(--touch-target-min)",
		"border", "1px solid var(--color-text-muted)", "border-radius", "6px", "background", "var(--color-bg)",
		"color", "var(--color-text)", "font-family", "var(--font-family)", "font-size", "var(--font-size-body)")
	// The same look as the History day box, so the two fields of the page
	// match.
	day := want(".mod-history-day input")
	for _, p := range []string{"min-height", "padding", "border", "border-radius", "background", "color", "font-family", "font-size", "line-height"} {
		if sel[p] != day[p] {
			t.Errorf(".mod-removed-of select %s = %q, the History day box has %q", p, sel[p], day[p])
		}
	}
	// Grey only: no colour of its own.
	for _, v := range sel {
		if strings.Contains(v, "#") || strings.Contains(v, "rgb") || strings.Contains(v, "accent") {
			t.Errorf(".mod-removed-of select uses %q; the select is grey like the day box", v)
		}
	}
	// One look on both widths.
	if lap := p426MediaBlock(css, laptop); strings.Contains(lap, "mod-removed-of") {
		t.Error("the laptop block styles the Show row; it looks the same on both widths")
	}
	if fc := p426MediaBlock(css, forced); !strings.Contains(fc, ".mod-removed-of select,") {
		t.Error("the forced colours block must give the select its CanvasText edge")
	}
}

func TestRemovedOfScript(t *testing.T) {
	js := p426ReadJS(t)
	p426WantAll(t, "moderate.js", js, "var REMOVED_OF = ['reports', 'comments'];", "var removedOf = REMOVED_OF[0];",
		"getElementById('mod-removed-of')", "getElementById('mod-empty-removed-comments')",
		"removedUi.select.addEventListener('change', onRemovedOf);")
	// The select starts on Reports whatever the browser put back.
	if !strings.Contains(js, "select.value = removedOf;") {
		t.Error("moderate.js must set the select to Reports when the page loads")
	}
	// A removed comment's item has no button and no markup sink; its words
	// are text. Amended 2026-12-08 (owner, asked whether a mistaken comment
	// Remove should be undone: "yes"): it has one button, Restore, last, made
	// by makeCommentButton like Keep comment and Remove comment and opening
	// the decision box; its entry is in commentEntries, marked removed, with
	// the Remove's id as lastAction.
	row := jsFunctionBody(t, js, "buildRemovedCommentRow(item)")
	p426InOrder(t, "buildRemovedCommentRow", row, "'data-mod-comment-key'", "commentEntries[String(id)] = entry;",
		"'mod-row__lead mod-part'", "'mod-row__text mod-row__text--comment'", "'mod-row__who'", "removalLine(item)",
		"buildReasonTag(item)", "buildCommentReportPart(", "'mod-row__actions'",
		"makeCommentButton('restore', RESTORE_LABEL, 'Restore comment ' + id)", "'aria-haspopup', 'dialog'")
	p426WantAll(t, "buildRemovedCommentRow", row, "Pinalert.setText(text, typeof item.words === 'string' ? item.words : '')",
		"removed: true", "lastAction: typeof item.last_action_id === 'number' ? item.last_action_id : null")
	if n := strings.Count(row, "makeCommentButton("); n != 1 {
		t.Errorf("buildRemovedCommentRow makes %d buttons, want only Restore", n)
	}
	for _, f := range []string{"buildRemovedCommentRow(item)", "buildRemovedCommentCard(item)", "removalLine(item)", "applyRemovedComments(items, total)", "buildCommentReportPart(item, href, id)", "restoredCommentDone(entry)"} {
		body := jsFunctionBody(t, js, f)
		p426WantNone(t, f, body, "innerHTML", "outerHTML", "insertAdjacentHTML", "textContent", "createTextNode",
			"'button'", "data-mod-action")
	}
	for _, f := range []string{"buildRemovedCommentCard(item)", "removalLine(item)", "applyRemovedComments(items, total)", "buildCommentReportPart(item, href, id)"} {
		p426WantNone(t, f, jsFunctionBody(t, js, f), "data-mod-comment-action", "RESTORE")
	}
	// Restore asks first in the decision box with its own title and the
	// Restore words, sends through the comment route, and a done Restore
	// takes the comment off Removed and moves on there.
	p426WantAll(t, "moderate.js", js, "'comment-restore': 'Restore this comment?'")
	p426WantAll(t, "onCommentButton", jsFunctionBody(t, js, "onCommentButton(button)"),
		"action === 'restore' && entry.removed", "openDecideConfirm(entry, 'restore')")
	p426WantAll(t, "openDecideConfirm", jsFunctionBody(t, js, "openDecideConfirm(entry, action)"),
		"action === 'restore' ? RESTORE_LABEL : (entry.comment ? COMMENT_KEEP_LABEL :")
	p426WantAll(t, "setCommentBusy", jsFunctionBody(t, js, "setCommentBusy(entry, busy)"), "entry.restoreBtn")
	p426WantAll(t, "commentActionDone", jsFunctionBody(t, js, "commentActionDone(entry, action)"),
		"if (action === 'restore') {", "restoredCommentDone(entry);")
	p426InOrder(t, "restoredCommentDone", jsFunctionBody(t, js, "restoredCommentDone(entry)"),
		"itemIndex('removed', entry.id)", "delete commentEntries[String(entry.id)];", "removedCommentTotal - 1",
		"renderCounts();", "' restored.'", "moveOn('removed',")
	p426WantAll(t, "sendCommentAction", jsFunctionBody(t, js, "sendCommentAction(entry, action, reason)"),
		"noteHandled(entry.removed ? 'removed' : 'comments', entry.id);")
	// The heading counts the list chosen; the menu row counts both.
	counts := jsFunctionBody(t, js, "renderCounts()")
	p426WantAll(t, "renderCounts", counts, "showsRemovedComments() ? removedCommentTotal : counts.removed",
		"counts.removed + removedCommentTotal")
	// An item of Removed keeps the list it came from in its history entry,
	// and route opens it from that list.
	p426WantAll(t, "writeAddress", jsFunctionBody(t, js, "writeAddress(part, item, how)"), "state.removedOf = removedOf;")
	p426WantAll(t, "route", jsFunctionBody(t, js, "route(mode)"), "REMOVED_OF.indexOf(state.removedOf) !== -1",
		"setRemovedOf(state.removedOf);")
	// The map names the comment list in its key, since a comment and a
	// report may share an id.
	p426WantAll(t, "renderMap", jsFunctionBody(t, js, "renderMap(mode, part)"), "'removed-comments'")
}
