package web

import (
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"
)

// This file locks the client half of the moderator screen (plan 04-26, D-08):
// moderate.js, the page template and moderate.css. Every test reads the shipped
// files out of the embedded filesystems, never a copy of their text. The
// honest limit shared by all of them: static inspection cannot run the script
// in a browser, so the human check in the plan (the V-24 script run in 04-27)
// is what proves the screen works on a phone.

// p426ReadJS returns the embedded moderate.js with its comments removed.
func p426ReadJS(t *testing.T) string {
	t.Helper()
	raw, err := StaticFS.ReadFile("static/js/moderate.js")
	if err != nil {
		t.Fatalf("reading embedded static/js/moderate.js: %v", err)
	}
	return stripJSComments(string(raw))
}

// p426ReadTemplate returns the raw moderator page template.
func p426ReadTemplate(t *testing.T) string {
	t.Helper()
	raw, err := TemplatesFS.ReadFile("templates/moderate.html.tmpl")
	if err != nil {
		t.Fatalf("reading embedded templates/moderate.html.tmpl: %v", err)
	}
	return string(raw)
}

// p426ReadCSS returns the embedded moderate.css with its comments removed.
func p426ReadCSS(t *testing.T) string {
	t.Helper()
	raw, err := StaticFS.ReadFile("static/css/moderate.css")
	if err != nil {
		t.Fatalf("reading embedded static/css/moderate.css: %v", err)
	}
	return stripCSSComments(string(raw))
}

// p426CountQuoted counts s wrapped in single quotes plus s wrapped in double
// quotes.
func p426CountQuoted(js, s string) int {
	return strings.Count(js, "'"+s+"'") + strings.Count(js, `"`+s+`"`)
}

// p426CountTemplateText counts s as the whole text of an element: a greater
// than sign, optional whitespace, s, optional whitespace and a less than sign.
func p426CountTemplateText(tmpl, s string) int {
	re := regexp.MustCompile(`>\s*` + regexp.QuoteMeta(s) + `\s*<`)
	return len(re.FindAllStringIndex(tmpl, -1))
}

// p426WantAll fails for every needle that body does not contain.
func p426WantAll(t *testing.T, where, body string, needles ...string) {
	t.Helper()
	for _, n := range needles {
		if !strings.Contains(body, n) {
			t.Errorf("%s: missing %q", where, n)
		}
	}
}

// p426WantNone fails for every needle that body contains.
func p426WantNone(t *testing.T, where, body string, needles ...string) {
	t.Helper()
	for _, n := range needles {
		if strings.Contains(body, n) {
			t.Errorf("%s: must not contain %q", where, n)
		}
	}
}

// p426InOrder fails unless the first occurrence of each anchor sits after the
// first occurrence of the one before it.
func p426InOrder(t *testing.T, where, body string, anchors ...string) {
	t.Helper()
	last := -1
	for _, a := range anchors {
		i := strings.Index(body, a)
		if i < 0 {
			t.Errorf("%s: missing %q", where, a)
			return
		}
		if i <= last {
			t.Errorf("%s: %q is out of order", where, a)
		}
		last = i
	}
}

// TestModerateUsesSetTextOnly (T-04-01, D-05): every string reaches the page
// through Pinalert.setText, the one href comes from the closed view set, and
// the words other modules own are never typed here.
//
// Honest limit of this test's claim: static inspection proves no markup
// parsing sink is present and that each writer line goes through setText; it
// cannot run the script in a browser, which the human check in Task 2 does.
func TestModerateUsesSetTextOnly(t *testing.T) {
	js := p426ReadJS(t)

	sinks := []string{"innerHTML", "outerHTML", "insertAdjacentHTML", "document.write"}
	p426WantNone(t, "sinks", js, sinks...)
	p426WantNone(t, "other writers", js, "textContent", "innerText", ".style.", "setAttribute('on",
		"setAttribute('style'", "eval(", "new Function")

	if n := strings.Count(js, "Pinalert.setText("); n < 20 {
		t.Errorf("Pinalert.setText( occurs %d times, want at least 20", n)
	} else {
		t.Logf("measured Pinalert.setText( count: %d", n)
	}

	for i, line := range strings.Split(js, "\n") {
		if strings.Contains(line, ".description") && !strings.Contains(line, "Pinalert.setText(") {
			t.Errorf("line %d reads .description without Pinalert.setText: %q", i+1, strings.TrimSpace(line))
		}
		if strings.Contains(line, ".visibility_word") || strings.Contains(line, ".label") {
			if !strings.Contains(line, "Pinalert.setText(") && !strings.Contains(line, "typeof ") &&
				!strings.Contains(line, "var ") {
				t.Errorf("line %d reads a server word without setText, a guard or a local: %q", i+1, strings.TrimSpace(line))
			}
		}
	}

	p426WantNone(t, "builder owned classes", js, "severity-label", "visibility-tag")

	// Amended 2026-11-25 (owner, quick 261125-mds): a card is a link to its
	// item, so 'href' is written twice: the main page link of buildRow from the
	// closed view words, and the card's address from viewHref, which takes only
	// a word of the closed PARTS list and a whole number. Nothing read from the
	// address reaches an href any other way.
	if n := strings.Count(js, "'href'"); n != 2 {
		t.Errorf("'href' occurs %d times, want exactly 2", n)
	}
	// Amended 2026-11-27 (owner, quick 261127-kn7): buildRow takes opts (a History
	// decision); the function is found by its new signature.
	row := jsFunctionBody(t, js, "buildRow(report, listKey, lists, opts)")
	// Amended 2026-11-26 (owner, quick 261126-vx7): buildRow passes the open
	// part, so the main page link carries the list it was opened from.
	// Amended 2026-11-27 (quick 261127-kn7): a History item passes history.
	// Amended 2026-11-30 (owner, quick 261130-vb9): the link itself, and its
	// 'href', are made in buildMapButton, which buildRow and the comment items
	// call; its href is still only mainPageHref's.
	// Amended 2026-12-01 (owner, quick 261201-mbu): buildRow hands href to
	// appendMapButton, which puts the button under the words.
	p426WantAll(t, "buildRow", row, "appendMapButton(lead, href, report)", "mainPageHref(report, history ? 'history' : (list ? list.part : 'find'))")
	p426WantAll(t, "buildMapButton", jsFunctionBody(t, js, "buildMapButton(href, report)"), "'href'")
	// Amended 2026-11-25 (review of quick 261125-mds): buildCard takes the age on
	// its own, so line 1 of a card never breaks inside it.
	p426WantAll(t, "buildCard", jsFunctionBody(t, js, "buildCard(part, id, category, metaWords, age, hidden, signal)"),
		"link.setAttribute('href', viewHref(part, id))")
	// Amended 2026-12-01 (owner, quick 261201-mmp): viewHref takes map, which
	// adds show=map on a list part; a card never passes it.
	p426WantAll(t, "viewHref", jsFunctionBody(t, js, "viewHref(part, item, map)"), "PARTS.indexOf(part) === -1",
		"isReportId(item)", "'?part=' + part", "window.location.pathname")
	p426WantAll(t, "readAddress", jsFunctionBody(t, js, "readAddress()"), "new URLSearchParams(window.location.search)",
		"ITEM_PATTERN.test(item)", "PARTS.indexOf(part) !== -1", "Number(item)")
	if n := strings.Count(js, "var ITEM_PATTERN = /^[1-9][0-9]{0,14}$/;"); n != 1 {
		t.Errorf("ITEM_PATTERN occurs %d times, want exactly 1", n)
	}
	// Amended 2026-11-26 (owner, quick 261126-vx7): mainPageHref takes the
	// open part and adds &list=<part> only for a word of the closed PARTS list.
	href := jsFunctionBody(t, js, "mainPageHref(report, part)")
	// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-13, D-14,
	// D-18): the Past tab left Nearby, so the link of a report that is active or
	// disputed is /?report=ID (All shows a disputed report in its last group)
	// and the link of a resolved or past report is /profile?part=ended&report=ID.
	// Both come from two closed lists of view words and a numeric id. The Phase
	// 3.1 and Phase 4 hands-on tests are walked on this layout after Phase 3.4
	// is built.
	// Amended 2026-11-27 (owner, quick 261127-kcd): the test reads the
	// moderation state itself (removed, or hidden from the public), not the
	// chip words, so a chip word change can never add a link.
	p426WantAll(t, "mainPageHref", href, "NEARBY_VIEWS.indexOf(report.view)", "ENDED_VIEWS.indexOf(report.view)",
		"'/?report='", "'/profile?part=ended&report='", "isReportId(report.id)",
		"report.moderation === 'removed'", "hiddenFromPublic(report)",
		"'&list='", "PARTS.indexOf(part)")
	p426WantNone(t, "mainPageHref", href, "'/?view='", "MAIN_PAGE_VIEWS")

	flagGo, err := os.ReadFile("../internal/service/flag.go")
	if err != nil {
		t.Fatalf("reading flag.go: %v", err)
	}
	labels := []string{"Spam or gibberish", "Abusive or hateful", "False or a hoax", "Dangerous or illegal", "Something else"}
	for _, l := range labels {
		if !strings.Contains(string(flagGo), l) {
			t.Errorf("flag.go no longer holds the label %q", l)
		}
		if p426CountQuoted(js, l) != 0 {
			t.Errorf("moderate.js types the flag label %q; labels come from the JSON", l)
		}
	}
	words := []string{"Showing to everyone", "Disputed", "Resolved", "Expired", "No longer in any view"}
	for _, w := range words {
		if p426CountQuoted(js, w) != 0 {
			t.Errorf("moderate.js types the visibility word %q; the server sends it", w)
		}
	}
}

// TestModerateRemoveIsConfirmed (D-08, P4-A17, P4-A5): Remove report opens a
// named confirmation first and only the confirm button sends a remove.
//
// Amended 2026-11-18 (quick 261118-rz6, owner): the inline "Remove this
// report?" confirmation with Go back and Yes, remove report is replaced by one
// Why remove? box built on the Log out box (.logout-confirm). Remove report
// opens it and sends nothing; the box picks one of five reasons as one radio
// group of real buttons; its Remove stays off until a reason is picked and is
// the only thing that sends a remove, with the reason in the body; Cancel and
// Escape send nothing and put focus back on the row's Remove report.
//
// Honest limit of this test's claim: static inspection proves the call graph
// and the DOM order; it cannot prove focus lands where the code says in a real
// browser, which the human check does.
func TestModerateRemoveIsConfirmed(t *testing.T) {
	js := p426ReadJS(t)
	tmpl := p426ReadTemplate(t)

	for _, s := range []string{"'/remove'", "'/keep'", "'/restore'", "'/keep-removed'"} {
		if n := strings.Count(js, s); n != 1 {
			t.Errorf("%s occurs %d times, want exactly 1", s, n)
		}
	}
	send := jsFunctionBody(t, js, "sendAction(entry, action, reason)")
	p426WantAll(t, "sendAction", send, "ACTION_SUFFIX[action]", "{ reason: reason }", "action === 'remove'")
	if n := strings.Count(js, "sendAction(entry, 'remove', reason)"); n != 1 {
		t.Errorf("sendAction(entry, 'remove', reason) occurs %d times, want 1", n)
	}
	if n := strings.Count(js, "sendAction(entry, 'remove'"); n != 1 {
		t.Errorf("sendAction(entry, 'remove' occurs %d times, want 1 (only the box sends a remove)", n)
	}
	// Amended 2026-11-30 (owner, quick 261130-vb9: "if you're like even
	// accepting it, you'll see that pop up"): Keep, Restore and Keep removed
	// open the decision box, whose button alone sends, through
	// sendAction(entry, decideBox.action).
	if n := strings.Count(js, "sendAction(entry, 'keep')"); n != 0 {
		t.Errorf("sendAction(entry, 'keep') occurs %d times, want 0", n)
	}
	if n := strings.Count(js, "sendAction(entry, decideBox.action)"); n != 1 {
		t.Errorf("sendAction(entry, decideBox.action) occurs %d times, want 1", n)
	}
	p426WantAll(t, "onRootClick", jsFunctionBody(t, js, "onRootClick(evt)"), "openDecideConfirm(entry, action)")

	click := jsFunctionBody(t, js, "onRootClick(evt)")
	w, okA, okT := windowAfter(click, "action === 'remove'", "}")
	if !okA || !okT {
		t.Fatalf("the remove branch of onRootClick was not found (anchor %v, terminator %v)", okA, okT)
	}
	p426WantAll(t, "remove branch", w, "openRemoveConfirm(entry)")
	p426WantNone(t, "remove branch", w, "sendAction(")

	confirm := jsFunctionBody(t, js, "confirmRemove()")
	// Amended 2026-11-27 (owner, quick 261127-kn7): confirmRemove no longer
	// closes the box before sending; the box stays open and busy, and
	// sendAction closes it on the answer.
	// Amended 2026-11-30 (owner, quick 261130-vb9): the two boxes share their
	// helpers, which take the box: setBoxBusy, closeBox and showBox.
	p426WantAll(t, "confirmRemove", confirm, "reason === ''", "setBoxBusy(removeBox, entry)", "sendAction(entry, 'remove', reason)")
	p426WantNone(t, "confirmRemove", confirm, "closeBox(")
	p426WantAll(t, "sendAction", jsFunctionBody(t, js, "sendAction(entry, action, reason)"), "closeBox(box, false)", "boxOf(entry)")
	p426InOrder(t, "confirmRemove", confirm, "reason === ''", "sendAction(")

	p426WantAll(t, "openRemoveConfirm", jsFunctionBody(t, js, "openRemoveConfirm(entry)"),
		"setRemoveReason('')", "showBox(removeBox)")
	p426WantAll(t, "showBox", jsFunctionBody(t, js, "showBox(box)"), "showModal()", "box.title.focus()")
	p426WantAll(t, "closeBox", jsFunctionBody(t, js, "closeBox(box, returnFocus)"),
		"entry.removeBtn", "starterOf(entry, box.action)", "starter.focus()")
	p426WantAll(t, "setRemoveReason", jsFunctionBody(t, js, "setRemoveReason(slug)"),
		"'aria-checked'", "'tabindex'", "setButtonOff(removeBox.go, removeBox.reason === '')")
	p426WantAll(t, "onRemoveBoxKeydown", jsFunctionBody(t, js, "onRemoveBoxKeydown(evt)"),
		"'ArrowRight'", "'ArrowLeft'", "'ArrowDown'", "'ArrowUp'", "setRemoveReason(")
	// Amended 2026-11-27 (owner, quick 261127-kn7): Escape and Cancel put the
	// box's words back first, through cancelRemoveConfirm. Amended 2026-11-30
	// (owner, quick 261130-vb9): no item has a field, so the words are dropped;
	// both boxes close through cancelBox with focus back on their button.
	p426WantAll(t, "onRemoveBoxCancel", jsFunctionBody(t, js, "onRemoveBoxCancel(evt)"),
		"evt.preventDefault()", "cancelBox(removeBox)")
	p426WantAll(t, "onDecideBoxCancel", jsFunctionBody(t, js, "onDecideBoxCancel(evt)"),
		"evt.preventDefault()", "decideBox.sending", "cancelBox(decideBox)")
	p426WantAll(t, "cancelBox", jsFunctionBody(t, js, "cancelBox(box)"), "closeBox(box, true)")

	// The box: the Log out box's classes, the title first, five reasons as one
	// radio group, then Cancel and Remove, with Remove off on load.
	box := findTagWindow(t, tmpl, `id="mod-remove-confirm"`)
	p426WantAll(t, "the box", box, `<dialog`, `class="logout-confirm"`, `aria-labelledby="mod-remove-title"`)
	p426InOrder(t, "the Why remove? box", tmpl,
		`id="mod-remove-confirm"`, `id="mod-remove-title" tabindex="-1">Why remove?</h2>`,
		`role="radiogroup" aria-labelledby="mod-remove-title"`,
		`data-mod-reason="spam">Spam</button>`, `data-mod-reason="abusive">Abusive</button>`,
		`data-mod-reason="false">False</button>`, `data-mod-reason="dangerous">Dangerous</button>`,
		`data-mod-reason="other">Other</button>`,
		`id="mod-remove-cancel" data-mod-remove-box="cancel">Cancel</button>`,
		`class="btn btn--destructive btn--off" id="mod-remove-go" data-mod-remove-box="go" aria-disabled="true">Remove</button>`)
	if n := strings.Count(tmpl, `role="radio" aria-checked="false"`); n != 5 {
		t.Errorf(`the box holds %d reason radios, want 5`, n)
	}
	for _, gone := range []string{"Remove this report?", "Yes, remove report", "Go back", "mod-confirm"} {
		if strings.Contains(js, gone) || strings.Contains(tmpl, gone) {
			t.Errorf("the old inline confirmation is still there: %q", gone)
		}
	}
}

// TestModerateFindParsesReportParam (D-08): Find takes a bare id or any pasted
// link carrying report=ID, and only digits ever reach the request path.
//
// Honest limit of this test's claim: the pattern is compiled with Go's regexp
// engine, which agrees with the JavaScript engine on this simple pattern; the
// parse function itself is checked by text, not run.
func TestModerateFindParsesReportParam(t *testing.T) {
	js := p426ReadJS(t)

	for _, line := range []string{
		`var REPORT_ID_PATTERN = /^[0-9]+$/;`,
		`var REPORT_PARAM_PATTERN = /(?:^|[?&#])report=([0-9]+)/;`,
		`var REPORT_ID_MAX_DIGITS = 15;`,
	} {
		if n := strings.Count(js, line); n != 1 {
			t.Errorf("%q occurs %d times, want exactly 1", line, n)
		}
	}
	p426WantAll(t, "parseReportId", jsFunctionBody(t, js, "parseReportId(text)"), "REPORT_ID_PATTERN.test(",
		"REPORT_PARAM_PATTERN.exec(", ".replace(/^0+/, '')", "REPORT_ID_MAX_DIGITS", "return null")

	const open, shut = "var REPORT_PARAM_PATTERN = /", "/;"
	start := strings.Index(js, open)
	if start < 0 {
		t.Fatal("REPORT_PARAM_PATTERN not found")
	}
	rest := js[start+len(open):]
	end := strings.Index(rest, shut)
	if end < 0 {
		t.Fatal("REPORT_PARAM_PATTERN has no closing slash")
	}
	param := regexp.MustCompile(rest[:end])
	table := []struct{ in, want string }{
		{"/?view=resolved&report=128", "128"},
		{"https://example.org/?report=42&view=past", "42"},
		{"report=7", "7"},
		{"#report=9", "9"},
		{"/?report=0042", "0042"},
		{"/?myreport=5", ""},
		{"/?report=", ""},
		{"abc", ""},
	}
	for _, c := range table {
		got := ""
		if m := param.FindStringSubmatch(c.in); m != nil {
			got = m[1]
		}
		if got != c.want {
			t.Errorf("param pattern on %q gave %q, want %q", c.in, got, c.want)
		}
	}
	id := regexp.MustCompile(`^[0-9]+$`)
	if !id.MatchString("128") || id.MatchString("12a") {
		t.Error("the id pattern must match 128 and reject 12a")
	}

	// Amended 2026-11-25 (owner, quick 261125-mds): the lookup moved into
	// findReport, which the form and a reload on ?part=find&item=N both use;
	// the form still parses first and sends only digits.
	f := jsFunctionBody(t, js, "onFindSubmit(evt)")
	p426WantAll(t, "onFindSubmit", f, "evt.preventDefault()", "parseReportId(", "FIND_EMPTY_MESSAGE", "findReport(id, 'push')")
	p426InOrder(t, "onFindSubmit", f, "parseReportId(", "findReport(")
	look := jsFunctionBody(t, js, "findReport(id, how)")
	p426WantAll(t, "findReport", look, "'/api/moderation/reports/' + id", "notFoundMessage(id)", "status === 404",
		"FIND_FAILED_MESSAGE", "FIND_OFFLINE_MESSAGE", "REQUEST_TIMEOUT_MS", "apiRequest(")
}

// TestModerateHeadingCountsFromServer (D-08, open item 12): the numbers in the
// three headings come from the server's counts object and are lowered only by
// dropReport, never counted from what is on screen.
//
// Honest limit of this test's claim: static inspection proves where the
// numbers are read from; it cannot prove the headings update on screen.
func TestModerateHeadingCountsFromServer(t *testing.T) {
	js := p426ReadJS(t)

	// Amended 2026-11-18 (quick 261118-rz6): applyQueue reads every list's count
	// from the server's counts object by its key, the two new lists included.
	p426WantAll(t, "applyQueue", jsFunctionBody(t, js, "applyQueue(data)"), "data.counts[list.key]", "toCount(")
	r := jsFunctionBody(t, js, "renderCounts()")
	p426WantAll(t, "renderCounts", r, "counts[", "Pinalert.setText(", "'('")
	p426WantNone(t, "renderCounts", r, ".length", "children", "childElementCount", "querySelectorAll")
	// Amended 2026-11-18 (quick 261118-rz6): Keep removed drops a report from
	// the asks list only, so dropReport takes the lists to drop it from.
	d := jsFunctionBody(t, js, "dropReport(id, extraKeys, onlyKeys)")
	p426WantAll(t, "dropReport", d, "Math.max(0, counts[", "seen[", "renderCounts()", "renderEmpties()")

	for i, line := range strings.Split(js, "\n") {
		if strings.Contains(line, "counts") && strings.Contains(line, ".length") {
			t.Errorf("line %d mixes counts and .length: %q", i+1, strings.TrimSpace(line))
		}
	}
}

// TestModerateRowStructure (D-08, P4-A8, R-01): the row has the parts of the
// moderation row in order, the why blocks say their reasons in words, and the
// busy and error states carry the right attributes.
//
// Honest limit of this test's claim: static inspection proves the parts and
// their order in the source; it cannot prove how the row looks, which the
// human check does at 320 and 360 px.
func TestModerateRowStructure(t *testing.T) {
	js := p426ReadJS(t)

	row := jsFunctionBody(t, js, "buildRow(report, listKey, lists, opts)")
	// Amended 2026-11-27 (owner, quick 261127-kcd: "can you make the complain in
	// bold and that should be the first thing to be seen clearly and then who
	// reported it and who flagged"): the row starts with its words, then who,
	// then the evidence, then one quiet facts line with at most one chip, then
	// the buttons and the main page link. The name is built apart and put in the
	// top row by drawItem, and the sentence about what the buttons do left.
	// Amended 2026-11-30 (owner, quick 261130-klk): the map button, with the
	// map pin icon, comes right after the facts line, before the buttons.
	// Amended 2026-11-30 (owner, quick 261130-vb9: the button says "View on the
	// map" but opens My activity, Ended): the button is built by
	// buildMapButton, which holds the two icons and the two words.
	// Amended 2026-12-01 (owner, quick 261201-mbu: "can we move that view on
	// the map to somewhere up?"): the map button sits right under the words,
	// before who, drawn by appendMapButton with buildMapButton.
	p426InOrder(t, "buildRow", row, "buildName(", "mainPageHref(", "'mod-row__lead'", "report.description",
		"appendMapButton(lead, href, report)", "appendPeopleLines(",
		"buildWhy(", "buildFacts(reportFacts(report), stateWord(report)",
		"'aria-haspopup', 'dialog'", "KEEP_LABEL", "REMOVE_LABEL")
	p426WantNone(t, "buildRow", row, "buildMapButton(")
	p426InOrder(t, "appendMapButton", jsFunctionBody(t, js, "appendMapButton(lead, href, report)"),
		"href !== ''", "lead.appendChild(buildMapButton(href, report))")
	// Amended 2026-11-30 (owner, quick 261130-vb9): Restore, Keep report and
	// Remove report each open a box, so each says so.
	if n := strings.Count(row, "setAttribute('aria-haspopup', 'dialog')"); n != 3 {
		t.Errorf("buildRow: aria-haspopup is set %d times, want 3 (Restore, Keep report, Remove report)", n)
	}
	p426WantAll(t, "buildRow", row, "'aria-labelledby'", "'Keep report ' + ", "'Remove report ' + ", "'data-mod-key'",
		"'Report ' + ")
	p426WantAll(t, "buildMapButton", jsFunctionBody(t, js, "buildMapButton(href, report)"), "'auth-icon auth-icon--map-pin'",
		"'auth-icon auth-icon--history'", "MAIN_PAGE_LINK_TEXT", "ENDED_LINK_TEXT", "ENDED_VIEWS", "setAttribute('aria-hidden', 'true')")
	p426WantNone(t, "buildRow", row, "'mod-row__does'", "PinalertTrust.")
	p426InOrder(t, "reportFacts", jsFunctionBody(t, js, "reportFacts(report)"), "Pinalert.categoryLabel(report.category)",
		"severityWord(report.severity)", "Pinalert.relativeTime(report.created_at)", "Pinalert.writtenLine(report)")

	p426WantAll(t, "stateWord", jsFunctionBody(t, js, "stateWord(report)"), "moderationWord(report)",
		"report.being_checked === true", "STILL_SHOWING_WORD", "report.visibility_word")
	p426WantAll(t, "moderationWord", jsFunctionBody(t, js, "moderationWord(report)"), "'removed'", "'pending'",
		"report.serious !== true", "HELD_WORD", "REMOVED_WORD")
	p426WantAll(t, "buildScores", jsFunctionBody(t, js, "buildScores(report)"), "scoreLine(", "TOP_SCORES",
		"SHOW_ALL_SCORES", "createElement('details')", "createElement('summary')", "sortedScores(",
		"isWordCheck(report)",
		// Amended 2026-12-02 (owner, quick 261202-mci): one plain line in place of
		// the bare Near the line tag.
		"WORD_CHECK_LINE", "TEXT_CHECK_LINE", "MAY_BE_RUDE_WORD")
	p426WantAll(t, "scoreLine", jsFunctionBody(t, js, "scoreLine(item)"), ".toFixed(2)")
	p426WantAll(t, "buildFlags", jsFunctionBody(t, js, "buildFlags(report)"), ".label", ".count", "FLAG_REASONS_NAME")
	p426WantNone(t, "buildFlags", jsFunctionBody(t, js, "buildFlags(report)"), "flaggedLine(", "': '")
	p426WantAll(t, "buildUnfinished", jsFunctionBody(t, js, "buildUnfinished(report)"), "CHECK_NOT_DONE_LINE",
		"waitingLine(", "'mod-why__sub'")
	p426WantAll(t, "setBusy", jsFunctionBody(t, js, "setBusy(entry, busy, action)"), "'aria-busy'", "'aria-disabled'",
		// Amended 2026-11-18 (quick 261118-rz6): with the box, the row's own
		// Remove report shows Sending while the remove is sent.
		"SENDING_LABEL", "'Sending, remove report ' + ", "'Remove report ' + ")
	p426WantAll(t, "showRowError", jsFunctionBody(t, js, "showRowError(entry, message)"), "'inline-error mod-row__error'",
		"setAttribute('role', 'alert')")
	msg := jsFunctionBody(t, js, "showFindMessage(text, look)")
	p426WantAll(t, "showFindMessage", msg, "'inline-note'", "'inline-error'")
	p426WantNone(t, "showFindMessage", msg, "'role'")

	pairs := []string{
		`'hate': 'Hate'`, `'hate/threatening': 'Hate with threats'`, `'harassment': 'Harassment'`,
		`'harassment/threatening': 'Harassment with threats'`, `'illicit': 'Illicit'`,
		`'illicit/violent': 'Illicit and violent'`, `'self-harm': 'Self harm'`, `'self-harm/intent': 'Self harm intent'`,
		`'self-harm/instructions': 'Self harm instructions'`, `'sexual': 'Sexual'`,
		`'sexual/minors': 'Sexual involving minors'`, `'violence': 'Violence'`, `'violence/graphic': 'Graphic violence'`,
		// Amended 2026-11-27 (owner, quick 261127-kcd): the built in word check
		// scores profanity, which a moderator reads as Swearing.
		`'profanity': 'Swearing'`,
	}
	p426WantAll(t, "SCORE_WORDS", js, pairs...)
}

// TestModerateTransportAndNoPolling (D-08, D-18, open item 12): one request
// call, no timer that repeats, nothing stored for later, three listeners.
//
// Honest limit of this test's claim: static inspection proves the shapes are
// absent or single; it cannot prove the network behaviour, which the offline
// step of the human check does.
func TestModerateTransportAndNoPolling(t *testing.T) {
	js := p426ReadJS(t)

	if n := strings.Count(js, "fetch("); n != 1 {
		t.Errorf("fetch( occurs %d times, want exactly 1", n)
	}
	// Amended 2026-10-29 by Phase 9 plan 15: apiRequest takes an optional fourth
	// argument, the JSON body of the one rating removal.
	api := jsFunctionBody(t, js, "apiRequest(method, path, timeoutMs, payload)")
	p426WantAll(t, "apiRequest", api, "fetch(", "credentials: 'same-origin'", "cache: 'no-store'", "timeoutMs > 0",
		"Pinalert.requestTimeout(timeoutMs, ", "Promise.race([promise, limit.expired])",
		"withinLimit(fetch(path, options))", "withinLimit(res.json())", "res.ok", "noAnswer: true")
	p426WantNone(t, "whole file", js, "setInterval", "indexedDB", "localStorage", "sessionStorage",
		"document.addEventListener")
	// Amended 2026-10-29 by Phase 9 plan 15: the Ratings form and its box add two
	// listeners (the form's submit and the box's cancel), so the count is 5.
	// Amended 2026-11-18 (quick 261118-rz6): the Why remove? box adds its cancel
	// listener, so the count is 6, and sendAction sends the reason as the body.
	// Amended 2026-11-25 (owner, quick 261125-mds): the view lives in the
	// address, so the window's popstate (Back and Forward) and the laptop width
	// query's change are listened to as well: 8. Neither sends a request on its
	// own or repeats; the one window listener is popstate.
	// Amended 2026-11-27 (owner, quick 261127-kn7): one more, the delegated
	// input listener of the message fields: 9.
	// Amended 2026-11-27 (quick 261127-kn7): and the History date box's change: 10.
	// Amended 2026-11-27 (quick 261127-kn7 review): and its blur, which puts a
	// half typed date right: 11.
	// Amended 2026-11-30 (owner, quick 261130-vb9): and the decision box's
	// cancel event (Escape), which does not bubble: 12.
	// Amended 2026-12-08 (owner: "i think removed comments should also be
	// placed in the removed section in the moderator and it should have a
	// dropdown for comments and reports"): and the change of the Show select
	// of Removed, which sends nothing on its own: 13.
	if n := strings.Count(js, "addEventListener("); n != 13 {
		t.Errorf("addEventListener( occurs %d times, want exactly 13", n)
	}
	if n := strings.Count(js, "window.addEventListener("); n != 1 || !strings.Contains(js, "window.addEventListener('popstate', onPopState)") {
		t.Errorf("window.addEventListener( occurs %d times, want exactly the one popstate listener", n)
	}
	send := jsFunctionBody(t, js, "sendAction(entry, action, reason)")
	p426WantAll(t, "sendAction", send, "apiRequest('POST', ", ", 0, payload)")
	p426WantAll(t, "loadLists", jsFunctionBody(t, js, "loadLists(manual)"),
		"apiRequest('GET', '/api/moderation/queue', REQUEST_TIMEOUT_MS)", "'aria-busy'", "REFRESHED_TOAST", "TOAST_MS")
}

// TestModerateScreenCopy (D-08): every moderator string of the UI-SPEC appears
// exactly once across the template text and the quoted strings of the script.
//
// Honest limit of this test's claim: it counts text in the source; it cannot
// prove the strings are shown in the right place, which the human check does.
func TestModerateScreenCopy(t *testing.T) {
	tmpl := p426ReadTemplate(t)
	js := p426ReadJS(t)

	// Amended 2026-11-25 (owner, quick 261125-mds: "I don't want to see like a
	// lot of text and lot of options"): the line "Only moderators can open this
	// page." and the Nothing needs a decision hint left; each part keeps at most
	// one short line; Flagged by the automatic check is now Flagged by the check;
	// the does sentences are one short sentence each. The menu repeats the name
	// of every part once, so those names are counted below, twice each.
	once := []string{
		"Moderator screen", "Refresh lists",
		"Couldn't refresh the lists. Try again.", "Report id or link",
		// Amended 2026-11-27 (owner, quick 261127-kcd review, no hint text): the
		// Find help line left; it is in the gone list below.
		"Find report",
		"Scored near the line, newest first.",
		"Hidden by flags first, then most flags.",
		"Still showing",
		"Waiting longest first.",
		// Amended 2026-11-27 (owner, quick 261127-kn7): the owner's names; the
		// empty lines follow them.
		"No reports flagged by word check.", "No reports flagged by people.", "No reports waiting for a check.",
		"That item is no longer in this list.",
		"Enter a report id or a link that includes report=.", "Couldn't look that up. Try again.",
		"No signal. Try again when you have a signal.", "Keep report", "Remove report",
		// Amended 2026-11-18 (quick 261118-rz6): Go back, Yes, remove report and
		// the Remove this report? question left with the inline confirmation.
		// Amended 2026-11-30 (owner, quick 261130-klk): the owner's words.
		"Sending", "Show all scores", "View on the map",
		"Couldn't save that. Try again.",
		// Amended 2026-11-24 (owner, quick 261124-v8n): a 404 or 409 on a
		// decision says Already handled. and the lists are read again.
		"No signal. Nothing changed. Try again.", "Already handled.",
		"Lists refreshed.",
		// Amended 2026-11-17 (quick 261117-vvb): a report flags from three places
		// hid until a moderator acts is marked in its own words.
		"Hidden by flags",
		// Amended 2026-11-18 (quick 261118-rz6): the Review asks and Removed
		// sections, their row words and the Why remove? box.
		// Review fix 2026-11-18: the two new lists carry no does sentence.
		"No asks to look again.", "No removed reports.", "Why remove?",
		"Keep removed", "Restore",
		// Quick 261125-mds: the words of the cards.
		"Hidden", "Asked for review", "Waiting under a minute",
		// Amended 2026-11-27 (owner, quick 261127-kcd: "display it better without
		// using too much text"): the one sentence left on an item, on a report
		// flags hid, the words of the labels, and the chip of a held report.
		"Once kept, flags can't hide it again.", "Near the line", "Check not finished", "Author's note",
		"Hidden until checked",
		"Flag reasons", "What people wrote", "Why it was removed",
		// Amended 2026-12-02 (owner, quick 261202-mci): the labels of an item's
		// parts and the plain words of why it is here replace the names of the
		// check and comment label lists.
		"Comment", "Why it's here", "On the report", "Word check: ", "Text check: ", "may be rude",
		"Word check did not finish",
		// Amended 2026-11-30 (owner, quick 261130-vb9: "but these complaints
		// doesnt let me see the main report"): a comment item's report block
		// and the ended report's button.
		"On the report:", "The report was removed", "The report is hidden", "See the ended report",
		// Amended 2026-11-30 (owner, quick 261130-vb9: "if you're like even
		// accepting it, you'll see that pop up"): the decision box's titles.
		"Keep this report?", "Restore this report?", "Keep it removed?", "Keep this comment?",
		// Amended 2026-11-30 (owner, quick 261130-vb9: "yes it should have a
		// written"): Other asks for the message.
		"Tell the author why", "Write why you removed it.",
	}
	for _, s := range once {
		if n := p426CountTemplateText(tmpl, s) + p426CountQuoted(js, s); n != 1 {
			t.Errorf("%q appears %d times across the template and the script, want exactly 1", s, n)
		}
	}
	// Quick 261125-mds: each part's name is a menu row and its heading.
	// Amended 2026-11-27 (owner, quick 261127-kn7): the owner's names.
	for _, s := range []string{"Flagged reports", "Flagged by word check", "Flagged comments", "Review",
		"Not checked yet", "Removed", "History", "Find a report", "Ratings"} {
		if n := p426CountTemplateText(tmpl, s); n != 2 {
			t.Errorf("%q appears %d times in the template, want 2 (its menu row and its heading)", s, n)
		}
	}
	// Amended 2026-11-30 (owner, quick 261130-klk): the map button's old words left.
	for _, gone := range []string{"Only moderators can open this page.", "Flagged by the automatic check",
		"Nothing needs a decision here.", "The report stays.", "Posted normally, but the text", "View on the main page"} {
		if strings.Contains(js, gone) || strings.Contains(tmpl, gone) {
			t.Errorf("the moderator screen still says %q", gone)
		}
	}
	// Review fix 2026-11-18: the rows of Review asks and Removed hold only the
	// report, Why, the note and the buttons the owner agreed, no does sentence.
	for _, s := range []string{"Restore shows it again", "tells the author it stays removed"} {
		if strings.Contains(js, s) || strings.Contains(tmpl, s) {
			t.Errorf("the moderator screen still says %q", s)
		}
	}
	// Amended 2026-11-27 (owner, quick 261127-kcd): the sentences that said what
	// the buttons do, the lines that introduced each why block, the held and
	// serious lines, the removed sentence and the line above the notes left, and
	// so did the counted flag sentence, the posted line and the two prefixes of
	// the asks. The chip of a held report took its new words.
	for _, gone := range []string{
		"Keep clears the flag; Remove hides it and tells the author.",
		"Keep clears the flags; Remove hides it and tells the author.",
		"Keep lets the text through; Remove hides it and tells the author.",
		"Remove hides it and tells the author.",
		"Keep shows it again and flags can't hide it again; Remove hides it and tells the author.",
		"Keep clears the flags; Remove hides the comment from everyone.",
		"The check scored this text:", "The text check hasn't finished.",
		"Held. It isn't shown to anyone until the check finishes or you keep it.",
		"Serious report, already published while the check waits.",
		"Removed after review", "What people wrote:", "Held, shown to no one",
		"'1 person flagged this.'", "' people flagged this.'", "'Posted '", "'Why: '", "'Note: '",
		// Amended 2026-11-27 (owner, quick 261127-kcd review, no hint text): the
		// Find field has no help line; its label says what to type.
		"Type the report id, or paste a link that includes report=", "mod-find-help", "mod-find__help",
	} {
		if strings.Contains(js, gone) || strings.Contains(tmpl, gone) {
			t.Errorf("the moderator screen still says %q", gone)
		}
	}
	// Quick 261118-rz6: each removal reason word is a button of the Why remove?
	// box once, and the Why line's word for the same slug once in the script.
	for slug, word := range map[string]string{"spam": "Spam", "abusive": "Abusive", "false": "False", "dangerous": "Dangerous", "other": "Other"} {
		if n := strings.Count(tmpl, `data-mod-reason="`+slug+`">`+word+`</button>`); n != 1 {
			t.Errorf("the %s reason button occurs %d times, want 1", slug, n)
		}
		if n := strings.Count(js, `'`+slug+`': '`+word+`'`); n != 1 {
			t.Errorf("REASON_WORDS holds %s as %q %d times, want 1", slug, word, n)
		}
	}
	if n := strings.Count(js, `'text_check': 'Text check'`); n != 1 {
		t.Errorf("REASON_WORDS holds text_check %d times, want 1", n)
	}

	p426WantAll(t, "composed fragments", js, `'No report found with id '`, `'. Check the id and try again.'`,
		`'Found report '`, `' kept.'`, `' removed.'`, `'Report '`)
	// Amended 2026-11-27 (owner, quick 261127-kcd): the flag count sentence and
	// the posted line left with their fragments (the gone list above).

	if n := strings.Count(tmpl, "<title>Pinalert: Moderator screen</title>"); n != 1 {
		t.Errorf("the title occurs %d times, want 1", n)
	}
	// Amended 2026-11-27 (owner, quick 261127-kcd review): the find help text
	// left, so its no full stop check went with it.

	self, err := os.ReadFile("moderate_contract_test.go")
	if err != nil {
		t.Fatalf("reading this test file: %v", err)
	}
	for name, text := range map[string]string{"template": tmpl, "moderate.js": js, "this test file": string(self)} {
		for _, r := range []rune{0x2014, 0x2013, 0x2026} {
			if strings.ContainsRune(text, r) {
				t.Errorf("%s contains %U", name, r)
			}
		}
	}
}

// TestModeratePageAssets (D-08, the recorded trust.js decision): the page
// loads the head assets and the four deferred scripts in a fixed order and
// carries every list container the script fills.
//
// Honest limit of this test's claim: it reads the template source, not the
// rendered page; 04-23's render test covers the rendered page.
func TestModeratePageAssets(t *testing.T) {
	tmpl := p426ReadTemplate(t)
	const v = "?v={{.AssetVersion}}"

	themeTag := findTagWindow(t, tmpl, "/static/js/theme.js"+v)
	if strings.Contains(themeTag, "defer") {
		t.Error("theme.js must not be deferred")
	}
	if n := strings.Count(tmpl, `<meta name="robots" content="noindex">`); n != 1 {
		t.Errorf("robots meta occurs %d times, want 1", n)
	}
	p426InOrder(t, "stylesheets", tmpl, `/static/css/main.css`+v, `/static/css/trust.css`+v, `/static/css/auth.css`+v,
		`/static/css/chrome.css`+v)
	p426WantNone(t, "template", tmpl, "feed.css", "modal.css", "modal-map.css", "low.css", "legal.css", "unpkg")

	mainEnd := strings.Index(tmpl, "</main>")
	if mainEnd < 0 {
		t.Fatal("no </main>")
	}
	scripts := []string{"app.js", "trust.js", "moderate.js", "account-menu.js"}
	last := mainEnd
	for _, s := range scripts {
		src := "/static/js/" + s + v
		if n := strings.Count(tmpl, src); n != 1 {
			t.Errorf("%s occurs %d times, want 1", src, n)
			continue
		}
		tag := findTagWindow(t, tmpl, src)
		if !strings.Contains(tag, " defer") {
			t.Errorf("%s must be deferred", s)
		}
		idx := strings.Index(tmpl, src)
		if idx <= last {
			t.Errorf("%s is out of order or before </main>", s)
		}
		last = idx
	}
	for _, s := range []string{"votes.js", "visibility.js", "feed.js", "map.js", "modal.js", "queue.js", "flag.js",
		"report-form.js", "low.js", "slow-notice.js"} {
		if strings.Contains(tmpl, "/static/js/"+s) {
			t.Errorf("the moderator page must not load %s", s)
		}
	}

	toast := findTagWindow(t, tmpl, `id="toast"`)
	p426WantAll(t, "toast", toast, `role="status"`, `aria-live="polite"`, "hidden")
	if n := strings.Count(tmpl, `id="toast"`); n != 1 {
		t.Errorf(`id="toast" occurs %d times, want 1`, n)
	}
	result := findTagWindow(t, tmpl, `id="mod-find-result"`)
	p426WantAll(t, "find result", result, `aria-live="polite"`)
	p426WantNone(t, "find result", result, "role=")
	refreshErr := findTagWindow(t, tmpl, `id="mod-refresh-error"`)
	p426WantAll(t, "refresh error", refreshErr, `class="inline-error"`, `role="alert"`, "hidden")
	input := findTagWindow(t, tmpl, `id="mod-find"`)
	// Amended 2026-11-27 (owner, quick 261127-kcd review): the input points to
	// no help line, because none is left.
	p426WantAll(t, "find input", input, `type="text"`, `autocomplete="off"`, `autocapitalize="off"`,
		`spellcheck="false"`)
	p426WantNone(t, "find input", input, "aria-describedby")
	p426WantAll(t, "refresh button", findTagWindow(t, tmpl, `id="mod-refresh"`), `type="button"`)
	p426WantAll(t, "find button", findTagWindow(t, tmpl, ">Find report<"), `type="submit"`, `class="btn btn--primary"`)

	// Amended 2026-11-27 (owner, quick 261127-kcd review): mod-find-help left.
	ids := []string{"mod-refresh", "mod-refresh-error", "mod-find-form", "mod-find", "mod-find-result",
		"mod-h-auto", "mod-h-people", "mod-h-pending"}
	for _, slug := range []string{"auto", "people", "pending"} {
		ids = append(ids, "mod-count-"+slug, "mod-list-"+slug, "mod-empty-"+slug)
	}
	for _, id := range ids {
		if n := strings.Count(tmpl, `id="`+id+`"`); n != 1 {
			t.Errorf(`id="%s" occurs %d times, want 1`, id, n)
		}
	}
	for _, slug := range []string{"auto", "people", "pending"} {
		list := findTagWindow(t, tmpl, `id="mod-list-`+slug+`"`)
		if !strings.HasPrefix(list, "<ol") {
			t.Errorf("mod-list-%s must be an ol, got %q", slug, list)
		}
		p426WantAll(t, "list "+slug, list, `class="mod-list"`, `role="list"`, `aria-labelledby="mod-h-`+slug+`"`)
		empty := findTagWindow(t, tmpl, `id="mod-empty-`+slug+`"`)
		p426WantAll(t, "empty "+slug, empty, `class="mod-empty"`, "hidden")
	}
	// Amended 2026-11-25 (owner, quick 261125-mds): the parts follow the menu
	// order, Flagged by people first.
	p426InOrder(t, "headings", tmpl, `id="mod-h-people"`, `id="mod-h-auto"`, `id="mod-h-pending"`)
	if n := strings.Count(tmpl, "<h1"); n != 1 {
		t.Errorf("<h1 occurs %d times, want 1", n)
	}
	// Amended 2026-10-29 by Phase 8 plan 18 (D-14): the Comments section is the
	// fourth heading and the fourth section; its empty line is pinned by
	// TestModerateCommentsSection. The mod-section__line count stays 3.
	// Amended 2026-10-29 by Phase 9 plan 15 (UI-SPEC P9-C30): the Ratings section
	// is the fifth section and its line the fourth mod-section__line, and the
	// title of its Remove all box is a sixth heading. TestModeratorRatingsSection
	// pins that section and box.
	// Amended 2026-11-18 (quick 261118-rz6): the Review asks section comes first
	// and the Removed section after Text check not finished, two more headings
	// and sections with no mod-section__line, and the Why remove? box title is a
	// ninth heading.
	// Amended 2026-11-25 (owner, quick 261125-mds): Find a report is a view
	// with its own heading and section, so there are ten headings and eight
	// sections, in the menu order. The lines are those of Flagged by people,
	// Flagged by the check, Text check not finished and Ratings.
	// Amended 2026-11-27 (owner, quick 261127-kn7): the History section after
	// Removed, one more heading and section.
	// Amended 2026-11-30 (owner, quick 261130-vb9): the decision box's title,
	// one more heading.
	if n := strings.Count(tmpl, "<h2"); n != 12 {
		t.Errorf("<h2 occurs %d times, want 12", n)
	}
	if n := strings.Count(tmpl, `class="mod-section"`); n != 9 {
		t.Errorf(`class="mod-section" occurs %d times, want 9`, n)
	}
	p426InOrder(t, "the sections", tmpl, `id="mod-h-people"`, `id="mod-h-auto"`, `id="mod-h-comments"`, `id="mod-h-asks"`,
		`id="mod-h-pending"`, `id="mod-h-removed"`, `id="mod-h-history"`, `id="mod-h-find"`, `id="mod-h-ratings"`, `id="mod-item-view"`)
	if n := strings.Count(tmpl, `class="mod-section__line"`); n != 4 {
		t.Errorf(`class="mod-section__line" occurs %d times, want 4`, n)
	}
}

// TestModerateViewsMarkup pins quick 261125-mds (owner 2026-11-25: "we should
// only have like the reports on the page, and then we have to have like one
// menu kind of a section where we'll be able to select all these things"):
// the menu is a nav with a label holding one row per part in the agreed order,
// each a relative link to its part with a count beside the six lists and a
// chevron; every part is a view wrapper the script shows one at a time; and
// the one item view holds Back, the place in the list and the item.
//
// Honest limit of this test's claim: it reads the template; the node test
// moderate_views_test.mjs runs the views, and the live look shows them.
func TestModerateViewsMarkup(t *testing.T) {
	tmpl := p426ReadTemplate(t)

	p426WantAll(t, "main", tmpl, `<main class="mod-page" data-mod-view="menu">`)
	nav := findTagWindow(t, tmpl, `id="mod-menu"`)
	p426WantAll(t, "menu", nav, "<nav", `aria-label="Moderator lists"`)
	order := []struct{ part, label string }{
		// Amended 2026-11-27 (owner, quick 261127-kn7): the owner's names.
		{"people", "Flagged reports"}, {"check", "Flagged by word check"}, {"comments", "Flagged comments"},
		{"asks", "Review"}, {"pending", "Not checked yet"}, {"removed", "Removed"},
		// Amended 2026-11-27 (owner, quick 261127-kn7): History after Removed, with
		// no count, like Find a report and Ratings.
		{"history", "History"},
		{"find", "Find a report"}, {"ratings", "Ratings"},
	}
	var anchors []string
	for i, o := range order {
		row := `<a class="mod-menu__row" href="?part=` + o.part + `" data-mod-part="` + o.part + `"><span class="mod-menu__label">` + o.label + `</span>`
		if n := strings.Count(tmpl, row); n != 1 {
			t.Errorf("menu row %q occurs %d times, want 1", o.part, n)
		}
		anchors = append(anchors, row)
		count := `<span class="mod-menu__count" id="mod-menu-count-` + o.part + `" hidden></span>`
		if i < 6 && !strings.Contains(tmpl, row+count+`<span class="mod-chevron" aria-hidden="true"></span></a>`) {
			t.Errorf("menu row %q lacks its hidden count and its chevron", o.part)
		}
		if i >= 6 && !strings.Contains(tmpl, row+`<span class="mod-chevron" aria-hidden="true"></span></a>`) {
			t.Errorf("menu row %q lacks its chevron", o.part)
		}
		view := `<div class="mod-view" data-mod-view-part="` + o.part + `" hidden>`
		if n := strings.Count(tmpl, view); n != 1 {
			t.Errorf("view %q occurs %d times, want 1", o.part, n)
		}
	}
	p426InOrder(t, "menu order", tmpl, anchors...)
	// Amended 2026-11-27 (owner, quick 261127-kn7): nine parts with History.
	if n := strings.Count(tmpl, `<button type="button" class="mod-back mod-back--part" data-mod-back aria-label="Back"><span class="auth-icon auth-icon--arrow-left" aria-hidden="true"></span></button>`); n != 9 {
		t.Errorf("the part Back buttons occur %d times, want 9, one per part", n)
	}
	// Amended 2026-11-27 (owner, quick 261127-kcd): the item's name has its own
	// slot in the top row, between Back and the place in the list.
	p426InOrder(t, "item view", tmpl, `<div class="mod-view mod-item-view" id="mod-item-view" hidden>`,
		`<button type="button" class="mod-back" data-mod-back aria-label="Back">`, `<div class="mod-item__name" id="mod-item-name"></div>`,
		`id="mod-item-place"`, `<div class="mod-item" id="mod-item"></div>`)
	// The page writes no address of its own (TestModerateNotLinkedAnywhere).
	p426WantNone(t, "template", tmpl, `href="/moderate`)
}

// p426MediaBlock returns the text inside the braces of the at-rule that starts
// with anchor (for example "@media (min-width: 360px)"), counting braces. It
// returns an empty string when the anchor is absent.
func p426MediaBlock(css, anchor string) string {
	start := strings.Index(css, anchor)
	if start < 0 {
		return ""
	}
	open := strings.Index(css[start:], "{")
	if open < 0 {
		return ""
	}
	begin := start + open + 1
	depth := 1
	for i := begin; i < len(css); i++ {
		switch css[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return css[begin:i]
			}
		}
	}
	return ""
}

// p426WithoutBlock removes the at-rule that starts with anchor, braces and all.
func p426WithoutBlock(css, anchor string) string {
	inner := p426MediaBlock(css, anchor)
	if inner == "" {
		return css
	}
	start := strings.Index(css, anchor)
	end := start + strings.Index(css[start:], "{") + 1 + len(inner) + 1
	return css[:start] + css[end:]
}

// p426RuleWithSelector returns the first rule whose head, after dropping any
// at-rule preamble up to the last open brace and splitting on commas, has a
// trimmed part exactly equal to sel.
func p426RuleWithSelector(rules []cssRule, sel string) (cssRule, bool) {
	for _, r := range rules {
		head := r.selectorHead
		if i := strings.LastIndex(head, "{"); i >= 0 {
			head = head[i+1:]
		}
		for _, part := range strings.Split(head, ",") {
			if strings.TrimSpace(part) == sel {
				return r, true
			}
		}
	}
	return cssRule{}, false
}

// TestModerateStylesheet (P4-A22, D-08): the page links moderate.css after
// chrome.css, and the stylesheet keeps to tokens, the 640px phone frame, neutral
// rows, the hidden guard and the two action tracks. Amended 2026-11-23 (owner on
// the moderator screen: "Use the whole screen."): it also pins the full width
// laptop bands and the card grid of the min-width 900px block.
//
// Honest limit of this test's claim: it reads declarations out of the source;
// it cannot prove how the page looks at 320 and 360 px, which the human check
// in this task does.
func TestModerateStylesheet(t *testing.T) {
	tmpl := p426ReadTemplate(t)
	const link = `<link rel="stylesheet" href="/static/css/moderate.css?v={{.AssetVersion}}">`
	if n := strings.Count(tmpl, link); n != 1 {
		t.Fatalf("the moderate.css link occurs %d times, want 1", n)
	}
	chrome := strings.Index(tmpl, `/static/css/chrome.css`)
	if at := strings.Index(tmpl, link); at < chrome || at > strings.Index(tmpl, "</head>") {
		t.Errorf("the moderate.css link must follow chrome.css inside the head")
	}

	raw, err := StaticFS.ReadFile("static/css/moderate.css")
	if err != nil {
		t.Fatalf("reading moderate.css: %v", err)
	}
	for _, r := range []rune{0x2014, 0x2013, 0x2026} {
		if strings.ContainsRune(string(raw), r) {
			t.Errorf("moderate.css contains %U", r)
		}
	}

	css := p426ReadCSS(t)
	p426WantNone(t, "moderate.css", css, "!important", "rgb(", "rgba(", "hsl(", "999px", "transition", "animation",
		"--severity", "--color-severity")

	// Amended 2026-11-23 (owner on the moderator screen: "I want each section to
	// be divided and given a proper space. I don't want everything to be stacked
	// in the middle of the page. Use the whole screen."): the laptop layout lives
	// in its own min-width 900px block. It is read on purpose and pinned below,
	// and it is left out of the phone base, so the phone pins keep reading the
	// phone rules.
	const mediaMin, mediaLaptop, mediaForced = "@media (min-width: 360px)", "@media (min-width: 900px)", "@media (forced-colors: active)"
	minBlock := p426MediaBlock(css, mediaMin)
	laptopBlock := p426MediaBlock(css, mediaLaptop)
	forcedBlock := p426MediaBlock(css, mediaForced)
	// Amended 2026-11-27 (owner, quick 261127-kcd): the 360px block left; the
	// phone stacks the buttons full width at every phone width.
	if laptopBlock == "" || forcedBlock == "" {
		t.Fatal("moderate.css needs the 900px laptop block and the forced colors block")
	}
	if strings.Contains(css, mediaMin) {
		t.Error("moderate.css still has the 360px block; the phone buttons stack full width")
	}
	outside := p426WithoutBlock(p426WithoutBlock(p426WithoutBlock(css, mediaMin), mediaLaptop), mediaForced)
	rules := parseCSSRules(outside)

	hex := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b`)
	fontSize := regexp.MustCompile(`^var\(--font-size-(label|body|heading|display)\)$`)
	fontWeight := regexp.MustCompile(`^var\(--font-weight-(regular|semibold)\)$`)
	system := regexp.MustCompile(`\b(CanvasText|Canvas|LinkText|GrayText|ButtonFace|ButtonText)\b`)
	for _, r := range parseCSSRules(css) {
		decls := declsOf(r.declBody)
		for name, value := range decls {
			if strings.HasPrefix(name, "--") {
				t.Errorf("%s declares the custom property %s", r.selectorHead, name)
			}
			if hex.MatchString(value) {
				t.Errorf("%s: %s holds a hex colour", r.selectorHead, name)
			}
			if name == "font-size" && !fontSize.MatchString(value) {
				t.Errorf("%s: font-size %q is not a token", r.selectorHead, value)
			}
			if name == "font-weight" && !fontWeight.MatchString(value) {
				t.Errorf("%s: font-weight %q is not a token", r.selectorHead, value)
			}
		}
		if display, ok := decls["display"]; ok {
			if strings.Contains(r.selectorHead, "summary") {
				t.Errorf("%s declares display on a summary", r.selectorHead)
			}
			if display != "none" && strings.Contains(r.selectorHead, ".mod-") && !strings.Contains(r.selectorHead, ":not([hidden])") {
				t.Errorf("%s declares display without :not([hidden])", r.selectorHead)
			}
		}
	}
	if system.MatchString(outside) || system.MatchString(minBlock) || system.MatchString(laptopBlock) {
		t.Error("system colour keywords belong only inside the forced colors block")
	}

	need := func(sel string) map[string]string {
		t.Helper()
		r, ok := p426RuleWithSelector(rules, sel)
		if !ok {
			t.Errorf("no rule for %q", sel)
			return map[string]string{}
		}
		return declsOf(r.declBody)
	}
	want := func(sel string, pairs ...string) map[string]string {
		t.Helper()
		d := need(sel)
		for i := 0; i+1 < len(pairs); i += 2 {
			if d[pairs[i]] != pairs[i+1] {
				t.Errorf("%s: %s = %q, want %q", sel, pairs[i], d[pairs[i]], pairs[i+1])
			}
		}
		return d
	}

	page := want(".mod-page", "max-width", "640px", "margin", "0 auto", "padding", "var(--space-md)")
	for _, token := range []string{"--space-lg", "--touch-target-min", "--space-md"} {
		if !strings.Contains(page["padding-bottom"], token) {
			t.Errorf(".mod-page padding-bottom %q lacks %s", page["padding-bottom"], token)
		}
	}
	// Amended 2026-11-25 (owner, quick 261125-mds: "it should have like a
	// perfect space for everything"): one part shows at a time, so the bands of
	// quick 261123-q7r left. Each item of a list is its own card: a link with
	// --space-md of padding, a hairline, the 8px corner and a 44px minimum, the
	// cards --space-sm apart in one column at every width; its text is cut to
	// two lines. The menu rows are the Settings rows: 52px, a hairline between,
	// one box with a 12px corner, and the open part takes the surface fill.
	want(".mod-section", "margin", "0", "padding", "0")
	need(".mod-section__line")
	// Amended 2026-11-27 (owner, quick 261127-kcd): the cards are --space-12 apart.
	want(".mod-list:not([hidden])", "display", "flex", "flex-direction", "column", "gap", "var(--space-12)")
	// Amended 2026-11-27 (owner, quick 261127-kcd review): the card's and the
	// menu box's edge is the muted colour, so it passes 3 to 1; the hairlines
	// between menu rows stay soft.
	want(".mod-card", "padding", "var(--space-md)", "border", "1px solid var(--color-text-muted)", "border-radius", "8px",
		"min-height", "var(--touch-target-min)", "text-decoration", "none", "background", "var(--color-bg)")
	want(".mod-card:not([hidden])", "display", "flex")
	want(".mod-card__text:not([hidden])", "-webkit-line-clamp", "2", "overflow", "hidden")
	want(".mod-menu__rows:not([hidden])", "border", "1px solid var(--color-text-muted)", "border-radius", "12px")
	want(".mod-menu__rows > li + li", "border-top", "1px solid var(--color-border)")
	want(".mod-menu__row", "min-height", "52px", "text-decoration", "none")
	want(`.mod-menu__row[aria-current="page"]`, "background", "var(--color-surface)", "font-weight", "var(--font-weight-semibold)")
	want(".mod-back", "width", "var(--touch-target-min)", "height", "var(--touch-target-min)", "border-radius", "8px", "border", "0")
	want(".mod-chevron", "background-color", "currentColor")
	want(".mod-row", "background", "var(--color-bg)", "border", "1px solid var(--color-border)",
		"border-radius", "8px", "padding", "var(--space-md)")
	// Amended 2026-11-23 (owner on the moderator screen: "i dont want anything
	// stacked or placed anything too closely"): the parts of a card are
	// --space-12 apart, up from --space-sm.
	want(".mod-row:not([hidden])", "display", "flex", "flex-direction", "column", "gap", "var(--space-12)")

	// Amended 2026-11-23 (owner on the moderator screen: "Use the whole
	// screen."): the laptop block pins the full width page, the Settings bands
	// (260px | 1fr, 40px apart, a hairline on top) and the card grid.
	laptopRules := parseCSSRules(laptopBlock)
	wantLaptop := func(sel string, pairs ...string) {
		t.Helper()
		r, ok := p426RuleWithSelector(laptopRules, sel)
		if !ok {
			t.Errorf("the 900px block has no rule for %q", sel)
			return
		}
		d := declsOf(r.declBody)
		for i := 0; i+1 < len(pairs); i += 2 {
			if d[pairs[i]] != pairs[i+1] {
				t.Errorf("%s at 900px: %s = %q, want %q", sel, pairs[i], d[pairs[i]], pairs[i+1])
			}
		}
	}
	// Amended 2026-11-25 (owner, quick 261125-mds): the laptop keeps the menu in
	// a column on the left that stays in view (sticky), and the open part or
	// item takes the rest of the screen. The cards stay one column: the grid of
	// cards side by side was what the owner called "stacked beside each other".
	wantLaptop(".mod-page", "max-width", "none", "margin", "0")
	wantLaptop(".mod-page:not([hidden])", "display", "grid", "grid-template-columns", "300px minmax(0, 1fr)")
	wantLaptop(".mod-side", "position", "sticky", "top", "0", "border-right", "1px solid var(--color-border)")
	wantLaptop(".mod-row", "padding", "var(--space-lg)")
	for _, r := range laptopRules {
		if d := declsOf(r.declBody); strings.Contains(r.selectorHead, ".mod-list") && d["grid-template-columns"] != "" {
			t.Errorf("%s at 900px sets grid columns %q; the cards stay one column", r.selectorHead, d["grid-template-columns"])
		}
	}
	// The right inset keeps the open part clear of the person button and the
	// light and dark button.
	if r, ok := p426RuleWithSelector(laptopRules, ".mod-views"); !ok {
		t.Error("the 900px block has no rule for .mod-views")
	} else if pad := declsOf(r.declBody)["padding"]; !strings.Contains(pad, "calc(var(--touch-target-min) + var(--space-lg) + var(--space-md))") {
		t.Errorf(".mod-views at 900px: padding %q keeps no right inset for the floating buttons", pad)
	}
	// Amended 2026-11-27 (owner, quick 261127-kcd: "can you make the complain in
	// bold"): the item's words are heading size and semibold, still never
	// clamped.
	text := want(".mod-row__text", "overflow-wrap", "anywhere", "font-size", "var(--font-size-heading)",
		"font-weight", "var(--font-weight-semibold)")
	for _, banned := range []string{"max-height", "overflow", "-webkit-line-clamp", "line-clamp"} {
		if _, has := text[banned]; has {
			t.Errorf(".mod-row__text declares %s, but the text is never clamped", banned)
		}
	}
	// Amended 2026-11-27 (owner, quick 261127-kcd): the field takes the app field look,
	// the 6px corner, and the phone buttons stack --space-12 apart.
	want(".mod-find input", "border-radius", "6px")
	want(".mod-row__actions:not([hidden])", "display", "grid", "grid-template-columns", "minmax(0, 1fr)",
		"gap", "var(--space-12)")
	// Amended 2026-11-18 (quick 261118-rz6): the inline confirmation and its
	// .mod-confirm rules left; the Why remove? box puts its five reasons two to a
	// row at every width.
	want(".mod-reasons:not([hidden])", "display", "grid", "grid-template-columns", "repeat(2, minmax(0, 1fr))")
	want(".mod-row__all-scores summary", "min-height", "var(--touch-target-min)")
	// Amended 2026-11-30 (owner, quick 261130-klk): the map button centres its
	// pin icon and words, is full width on the phone and at least 240px wide,
	// left aligned, on the laptop. The icon sets no background colour, so the
	// forced colours rule of auth.css still paints it.
	want(".mod-row__link:not([hidden])", "min-height", "var(--touch-target-min)",
		"justify-content", "center", "gap", "var(--space-sm)")
	want(".mod-row__link", "align-self", "stretch")
	if icon := want(".mod-row__link .auth-icon", "width", "20px", "height", "20px"); icon["background-color"] != "" {
		t.Errorf(".mod-row__link .auth-icon sets background-color %q; it would beat the forced colours rule", icon["background-color"])
	}
	wantLaptop(".mod-row__link", "align-self", "flex-start", "min-width", "240px")

	trustRaw, err := StaticFS.ReadFile("static/css/trust.css")
	if err != nil {
		t.Fatalf("reading trust.css: %v", err)
	}
	tag, ok := ruleBySelector(parseCSSRules(string(trustRaw)), ".visibility-tag:not([hidden])")
	if !ok || declsOf(tag.declBody)["border-radius"] == "" {
		t.Fatal("trust.css has no .visibility-tag:not([hidden]) rule with a radius")
	}
	want(".mod-row__state:not([hidden])", "border-radius", declsOf(tag.declBody)["border-radius"])

	forced := parseCSSRules(forcedBlock)
	// Amended 2026-11-25 (quick 261125-mds): a card and the menu box keep their
	// hairline in forced colours too.
	// Amended 2026-11-27 (owner, quick 261127-kcd): the labels drop their fill there,
	// so they take the edge too. Amended 2026-11-27 (owner, quick 261127-kcd
	// review): their edge is dashed, so a label never reads as a solid edged
	// button; checked below.
	for _, sel := range []string{".mod-row", ".mod-row__state:not([hidden])", ".mod-card", ".mod-menu__rows:not([hidden])"} {
		r, ok := p426RuleWithSelector(forced, sel)
		if !ok {
			t.Errorf("the forced colors block has no rule for %q", sel)
			continue
		}
		if got := declsOf(r.declBody)["border"]; got != "1px solid CanvasText" {
			t.Errorf("%s in forced colors: border = %q", sel, got)
		}
	}
	if r, ok := p426RuleWithSelector(forced, ".mod-tag"); !ok {
		t.Error("the forced colors block has no rule for .mod-tag")
	} else if got := declsOf(r.declBody)["border"]; got != "1px dashed CanvasText" {
		t.Errorf(".mod-tag in forced colors: border = %q, want 1px dashed CanvasText", got)
	}
}

// TestModerateCommentsSection pins the Comments section of Phase 8 plan 18
// (D-14, UI-SPEC P8-C19, review W12): the template holds the section, its list
// and the exact empty line in the p.mod-empty look; moderate.js reads the
// comment queue and posts Keep and Remove to the comment routes, builds rows
// through Pinalert.setText only, and adds no listener, no request call and no
// link of its own.
//
// Honest limit of this test's claim: static inspection proves the shapes in the
// source; it cannot prove how the section looks or that a moderator can act on
// a row, which the human check does.
func TestModerateCommentsSection(t *testing.T) {
	tmpl := p426ReadTemplate(t)
	js := p426ReadJS(t)

	for _, id := range []string{"mod-h-comments", "mod-count-comments", "mod-list-comments", "mod-empty-comments"} {
		if n := strings.Count(tmpl, `id="`+id+`"`); n != 1 {
			t.Errorf(`id="%s" occurs %d times, want 1`, id, n)
		}
	}
	list := findTagWindow(t, tmpl, `id="mod-list-comments"`)
	if !strings.HasPrefix(list, "<ol") {
		t.Errorf("mod-list-comments must be an ol, got %q", list)
	}
	p426WantAll(t, "comments list", list, `class="mod-list"`, `role="list"`, `aria-labelledby="mod-h-comments"`)
	empty := findTagWindow(t, tmpl, `id="mod-empty-comments"`)
	p426WantAll(t, "comments empty line", empty, `class="mod-empty"`, "hidden")
	// Amended 2026-11-27 (owner, quick 261127-kn7): the owner's names.
	if n := p426CountTemplateText(tmpl, "No flagged comments."); n != 1 {
		t.Errorf("the empty sentence occurs %d times, want exactly 1", n)
	}
	if !strings.HasPrefix(empty, "<p") {
		t.Errorf("the empty line must be a p, got %q", empty)
	}
	// Amended 2026-11-25 (owner, quick 261125-mds): Comments is the third part
	// of the menu, after the two flagged lists.
	p426InOrder(t, "sections", tmpl, `id="mod-h-auto"`, `id="mod-h-comments"`, `id="mod-h-pending"`, "</main>")
	p426WantAll(t, "heading", findTagWindow(t, tmpl, `id="mod-h-comments"`), "<h2")
	p426WantAll(t, "template", tmpl, ">Flagged comments <span")

	// The script reads the queue and posts to the two comment routes.
	p426WantAll(t, "moderate.js", js, "'/api/moderation/comments'", "'/api/moderation/comments/'")
	load := jsFunctionBody(t, js, "loadComments()")
	p426WantAll(t, "loadComments", load, "apiRequest('GET', '/api/moderation/comments', REQUEST_TIMEOUT_MS)",
		"Array.isArray(res.body.comments)", "applyComments(")
	// Amended 2026-11-27 (owner, quick 261127-qub): sendCommentAction takes the
	// reason a comment Remove picked in the Why remove? box, puts it in the
	// body of a Remove only, and closes the box on the answer as sendAction
	// does.
	send := jsFunctionBody(t, js, "sendCommentAction(entry, action, reason)")
	// Amended 2026-11-24 (owner, quick 261124-v8n): the post carries the
	// decision id the row was drawn with (seen_action), and a 404 or 409 reads
	// the lists again.
	p426WantAll(t, "sendCommentAction", send, "apiRequest('POST', '/api/moderation/comments/' + entry.id + '/' + action, 0, payload)",
		"seen_action: entry.lastAction", "refreshAfterHandled();",
		"COMMENT_HANDLED_MESSAGE", "ACTION_FAILED_MESSAGE", "ACTION_OFFLINE_MESSAGE", "404", "409",
		"if (action === 'remove') {", "payload.reason = reason;", "closeBox(box, false)", "boxOf(entry)")
	pick := jsFunctionBody(t, js, "onCommentButton(button)")
	p426WantAll(t, "onCommentButton", pick, "action === 'remove'", "action === 'keep'", "entry.busy")
	// Amended 2026-11-27 (owner, quick 261127-qub): Remove comment opens the
	// box and sends nothing; confirmRemove sends a comment's Remove.
	// Amended 2026-11-30 (owner, quick 261130-vb9): Keep comment opens the
	// decision box the same way; confirmDecide sends it.
	p426WantAll(t, "onCommentButton", pick, "openRemoveConfirm(entry)")
	p426InOrder(t, "onCommentButton", pick, "openRemoveConfirm(entry)", "openDecideConfirm(entry, 'keep')")
	p426WantNone(t, "onCommentButton", pick, "sendCommentAction(")
	// Amended 2026-12-08 (owner: "yes" to a Restore of a removed comment):
	// the box sends a comment's Keep comment or, on a removed comment, its
	// Restore, so the action is the box's.
	p426WantAll(t, "confirmDecide", jsFunctionBody(t, js, "confirmDecide()"), "entry.comment", "sendCommentAction(entry, decideBox.action)")
	p426WantAll(t, "confirmRemove", jsFunctionBody(t, js, "confirmRemove()"), "entry.comment", "sendCommentAction(entry, 'remove', reason)")
	p426WantAll(t, "onRootClick", jsFunctionBody(t, js, "onRootClick(evt)"), "button[data-mod-comment-action]",
		"onCommentButton(")
	p426WantAll(t, "loadLists", jsFunctionBody(t, js, "loadLists(manual)"), ".then(loadComments)")

	// Rows hold the words, the reasons and the report only as text nodes.
	row := jsFunctionBody(t, js, "buildCommentRow(item)")
	p426WantAll(t, "buildCommentRow", row, "Pinalert.setText(text, typeof item.words === 'string' ? item.words : '')",
		"COMMENT_KEEP_LABEL", "COMMENT_REMOVE_LABEL",
		"'mod-row__text mod-row__text--comment'", "'mod-row__actions'")
	// Amended 2026-11-27 (owner, quick 261127-kcd): the joined reasons chip and
	// the sentence about what the buttons do left the comment item; its reasons
	// are labels, and its chip says only that it is hidden until checked.
	p426WantNone(t, "buildCommentRow", row, "words.join(REASON_JOINER)", "'mod-row__does'")
	p426WantAll(t, "buildCommentRow", row, "item.held === true ? HELD_WORD : ''")
	// Amended 2026-11-25 (review of quick 261125-mds): the report words moved to
	// commentReportWords, which the comment card uses with the age on its own.
	p426WantAll(t, "commentReportWords", jsFunctionBody(t, js, "commentReportWords(item)"), "Pinalert.CATEGORY_LABELS",
		"' report '", "item.report_id")
	// Amended 2026-12-02 (owner, quick 261202-mci): commentMetaLine left; the
	// item says by and the age in its by line, and the report part names the
	// report when no report object came.
	p426WantAll(t, "buildCommentRow", row, "commentReportWords(item)")
	// Amended 2026-11-26 (owner, quick 261126-w3y): the comment row now names
	// who posted and who flagged, through appendPeopleLines from posted_by and
	// flagged_by only; the row code still reads no author field, username,
	// email or account and uses no markup sink.
	p426WantNone(t, "comment code", row+jsFunctionBody(t, js, "buildCommentFlags(item)"), "innerHTML", "textContent",
		"createTextNode", "author", "username", "email", "account", "'href'")
	p426WantAll(t, "setCommentBusy", jsFunctionBody(t, js, "setCommentBusy(entry, busy)"), "'aria-disabled'", "'btn--off'")
	p426WantAll(t, "showCommentError", jsFunctionBody(t, js, "showCommentError(entry, message)"),
		"'inline-error mod-row__error'", "setAttribute('role', 'alert')")
	// Amended 2026-11-25 (owner, quick 261125-mds): after Keep or Remove the
	// next comment opens in place (moveOn), which puts focus on its heading.
	p426WantAll(t, "commentActionDone", jsFunctionBody(t, js, "commentActionDone(entry, action)"),
		"removeChild(entry.row)", "renderCommentCount()", "moveOn('comments'", "Pinalert.showToast(")

	// The shared guards of the file still hold with the new section in it.
	if n := strings.Count(js, "fetch("); n != 1 {
		t.Errorf("fetch( occurs %d times, want exactly 1", n)
	}
	// Amended 2026-11-18 (quick 261118-rz6): 6, with the Why remove? box.
	// Amended 2026-11-25 (quick 261125-mds): 8, with popstate and the laptop
	// width query (TestModerateTransportAndNoPolling).
	// Amended 2026-11-27 (quick 261127-kn7): 9, with the message input listener.
	// And 10 with the History date box's change listener.
	// And 11 with its blur listener (quick 261127-kn7 review).
	// Amended 2026-11-30 (owner, quick 261130-vb9): 12, with the decision
	// box's cancel event.
	// Amended 2026-12-08 (owner): 13, with the Show select of Removed.
	if n := strings.Count(js, "addEventListener("); n != 13 {
		t.Errorf("addEventListener( occurs %d times, want exactly 13", n)
	}
	p426WantNone(t, "moderate.js", js, "innerHTML", "setInterval")

	css := p426ReadCSS(t)
	if !strings.Contains(css, ".mod-row__text--comment") || !strings.Contains(css, "white-space: pre-line") {
		t.Error("moderate.css must keep a comment's line breaks with .mod-row__text--comment")
	}
}

// TestModerateNotLinkedAnywhere (open item 20, T-04-06): no template and no
// script links to the moderator screen, and the account menu does not name it.
//
// Honest limit of this test's claim: it finds the written address forms; a link
// assembled from pieces at run time would not be seen, and none is written.
//
// Amended 2026-11-24 (owner, quick 261124-m4l): "so instead of typing
// /moderator we can just login and look at these reviews?", then "yes build
// it". Two written forms are now allowed, and each is pinned to exactly one
// place:
//   - auth.js lists '/moderate' once, in NEXT_PATHS, the allow list of pages a
//     sign in answer may name. It is a target the server chose, not a link the
//     page draws, so a non moderator's page still holds nothing.
//   - account_header.html.tmpl draws one extra menu item from
//     .Chrome.MenuExtra, which only the server fills, and only for a listed
//     moderator (or Nearby on the moderator screen). The template itself still
//     writes no moderator address or word outside its comments; the words come
//     from Go constants. The render tests in internal/api/handlers
//     (moderator_menu_e2e_test.go) prove a non moderator's page holds neither.
//
// Amended 2026-11-24 (owner, quick 261124-m4l review fix, "yes build it"): the
// phone draws no person menu on the app bar pages, so settings.html.tmpl draws
// the same .Chrome.MenuExtra item once more, as a row under My activity. It is
// held to the menu template's rule: no moderator address or word outside its
// comments, and .Chrome.MenuExtra drawn exactly once.
//
// Amended 2026-11-26 (owner, quick 261126-vx7): app_bar.html.tmpl draws one
// Back to list button from .Chrome.BackToList, which only the server fills,
// and only for a listed moderator on the map page and My activity. It is held
// to the same rule: no moderator address or word outside its comments, and
// .Chrome.BackToList drawn exactly once. mod-back.js, which shows it, reads
// its address from the button and holds none of its own. Three templates are
// checked now.
//
// Every other check is as it was.
func TestModerateNotLinkedAnywhere(t *testing.T) {
	templates, scripts, extraHolders := 0, 0, 0
	forbidden := []string{`href="/moderate`, `"/moderate"`, `'/moderate'`}
	const authNextPaths = `var NEXT_PATHS = ['/', '/low', '/moderate'];`
	err := fs.WalkDir(StaticFS, "static/js", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := StaticFS.ReadFile(path)
		if err != nil {
			return err
		}
		scripts++
		code := stripJSComments(string(raw))
		if path == "static/js/auth.js" {
			if n := strings.Count(code, authNextPaths); n != 1 {
				t.Errorf("%s holds the sign in allow list %q %d times, want exactly 1", path, authNextPaths, n)
			}
			code = strings.Replace(code, authNextPaths, "", 1)
		}
		for _, f := range forbidden {
			if strings.Contains(code, f) {
				t.Errorf("%s links to the moderator screen (%s)", path, f)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking static/js: %v", err)
	}
	err = fs.WalkDir(TemplatesFS, "templates", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := TemplatesFS.ReadFile(path)
		if err != nil {
			return err
		}
		templates++
		for _, f := range forbidden {
			if strings.Contains(string(raw), f) {
				t.Errorf("%s links to the moderator screen (%s)", path, f)
			}
		}
		// Amended 2026-12-09 (quick 261208-wsz plan 02): the suffix is "/settings.html.tmpl"
		// so the Demo's own demo_settings.html.tmpl, which has no moderator row, is not
		// mistaken for the real Settings.
		if strings.HasSuffix(path, "account_header.html.tmpl") || strings.HasSuffix(path, "/settings.html.tmpl") ||
			strings.HasSuffix(path, "app_bar.html.tmpl") {
			extraHolders++
			body := p427StripTemplateComments(string(raw))
			if strings.Contains(strings.ToLower(body), "moderat") {
				t.Errorf("%s names the moderator screen outside its comments", path)
			}
			field := "{{with .Chrome.MenuExtra}}"
			if strings.HasSuffix(path, "app_bar.html.tmpl") {
				field = "{{with .Chrome.BackToList}}"
			}
			// Amended 2026-12-09 (owner, quick 261209-kdj): account_header.html.tmpl
			// holds two menus, the root header's account_header_menu and the top
			// bar's topbar_account_menu, and each draws the item exactly once.
			if strings.HasSuffix(path, "account_header.html.tmpl") {
				for _, def := range []string{"account_header_menu", "topbar_account_menu"} {
					_, rest, ok := strings.Cut(body, `{{define "`+def+`"}}`)
					block, _, _ := strings.Cut(rest, "\n{{end}}\n")
					if n := strings.Count(block, field); !ok || n != 1 {
						t.Errorf("%s: %s draws %s %d times (found %v), want exactly 1", path, def, field, n, ok)
					}
				}
				if n := strings.Count(body, field); n != 2 {
					t.Errorf("%s draws %s %d times, want exactly 2 (one per menu)", path, field, n)
				}
			} else if n := strings.Count(body, field); n != 1 {
				t.Errorf("%s draws %s %d times, want exactly 1", path, field, n)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking templates: %v", err)
	}
	if extraHolders != 3 {
		t.Errorf("checked %d templates that draw .Chrome.MenuExtra or .Chrome.BackToList, want 3 (the menu, Settings and the top bar)", extraHolders)
	}
	if templates < 8 || scripts < 10 {
		t.Errorf("scanned %d templates and %d scripts, want at least 8 and 10", templates, scripts)
	}
	t.Logf("scanned %d templates and %d scripts", templates, scripts)
}

// TestModBackOnlyForModerators (quick 261126-vx7, owner 2026-11-26, "i think
// we should have like have an option get me back to the list", then "do it
// but dont add too much text"): the Back to list button and its script are
// drawn only from .Chrome.BackToList, which the server fills only for a listed
// moderator, and the button is drawn hidden and stays hidden until mod-back.js
// shows it.
//
// Honest limit of this test's claim: it reads the templates and stylesheets;
// the render tests in internal/api/handlers (moderator_back_to_list_e2e_test.go)
// prove whose pages hold it, and web/mod_back_test.mjs runs the script.
func TestModBackOnlyForModerators(t *testing.T) {
	const tag = `<script src="/static/js/mod-back.js?v={{.AssetVersion}}" defer></script>`
	const guarded = `{{if .Chrome.BackToList}}` + tag + `{{end}}`
	loaders := 0
	err := fs.WalkDir(TemplatesFS, "templates", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := TemplatesFS.ReadFile(path)
		if err != nil {
			return err
		}
		body := p427StripTemplateComments(string(raw))
		n := strings.Count(body, "mod-back.js")
		switch {
		case strings.HasSuffix(path, "/index.html.tmpl") || strings.HasSuffix(path, "/profile.html.tmpl"):
			loaders++
			if n != 1 || strings.Count(body, guarded) != 1 {
				t.Errorf("%s loads mod-back.js %d times, want exactly once, only inside {{if .Chrome.BackToList}}", path, n)
			}
			app := strings.Index(body, `<script src="/static/js/app.js?v={{.AssetVersion}}" defer></script>`)
			if at := strings.Index(body, guarded); app == -1 || at < app {
				t.Errorf("%s loads mod-back.js before app.js", path)
			}
			if feed := strings.Index(body, "/static/js/feed.js"); feed != -1 && feed < strings.Index(body, guarded) {
				t.Errorf("%s loads mod-back.js after feed.js, which reads what it sets", path)
			}
		case n != 0:
			t.Errorf("%s loads mod-back.js; only the map page and My activity may", path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking templates: %v", err)
	}
	if loaders != 2 {
		t.Errorf("checked %d templates that load mod-back.js, want 2", loaders)
	}

	bar, err := TemplatesFS.ReadFile("templates/app_bar.html.tmpl")
	if err != nil {
		t.Fatalf("reading app_bar.html.tmpl: %v", err)
	}
	const button = `{{with .Chrome.BackToList}}<a class="btn app-topbar__mod-back" id="mod-back" href="{{.Href}}" hidden>{{.Label}}</a>{{end}}`
	body := p427StripTemplateComments(string(bar))
	if n := strings.Count(body, button); n != 1 {
		t.Errorf("app_bar.html.tmpl draws the hidden Back to list button %d times, want exactly 1: %s", n, button)
	}
	if b, bell := strings.Index(body, button), strings.Index(body, `id="bell-trigger"`); b == -1 || bell == -1 || b > bell {
		t.Error("app_bar.html.tmpl must draw Back to list before the bell")
	}
	if strings.Contains(body, "Back to list") {
		t.Error("app_bar.html.tmpl types the words Back to list; they come from Go")
	}

	chrome, err := StaticFS.ReadFile("static/css/chrome.css")
	if err != nil {
		t.Fatalf("reading chrome.css: %v", err)
	}
	if !strings.Contains(string(chrome), ".btn[hidden] {\n  display: none;\n}") {
		t.Error("chrome.css must keep .btn[hidden] { display: none; }, which keeps Back to list hidden")
	}

	named := 0
	for _, file := range []string{"static/css/app-bar.css", "static/css/phone.css"} {
		raw, err := StaticFS.ReadFile(file)
		if err != nil {
			t.Fatalf("reading %s: %v", file, err)
		}
		for _, rule := range p16ParseCSS(file, string(raw)) {
			for _, sel := range strings.Split(rule.Head, ",") {
				if !strings.Contains(sel, ".app-topbar__mod-back") {
					continue
				}
				named++
				if _, ok := rule.Decls["display"]; ok && !strings.Contains(sel, ".app-topbar__mod-back:not([hidden])") {
					t.Errorf("%s: %q sets display without the :not([hidden]) guard", file, strings.TrimSpace(sel))
				}
			}
		}
	}
	if named == 0 {
		t.Error("no rule in app-bar.css or phone.css names .app-topbar__mod-back")
	}
}

// TestModBackLeavesTheSearchItsWords (quick 261126-vx7 review fix, owner
// 2026-11-26, "dont add too much text"): on a phone the Nearby row takes the
// room for Back to list from its own gaps and side padding, and only while the
// button shows, so the search field keeps "Search a place" whole at 390px and
// gets more room at 320px (39 to 67px, still cut there), and the row is
// unchanged for everyone else. At 380px and
// under the button takes the label size, which also leaves the ended view its
// whole title. Measured live in WebKit and Chromium; this test pins the rules.
func TestModBackLeavesTheSearchItsWords(t *testing.T) {
	raw, err := StaticFS.ReadFile("static/css/phone.css")
	if err != nil {
		t.Fatalf("reading phone.css: %v", err)
	}
	const shown = ":has(> .app-topbar__mod-back:not([hidden]))"
	const row = "body.has-app-bar:has(> .app-shell) > .top-chrome > .app-topbar" + shown
	var rowRule, phone, narrow bool
	for _, r := range p16ParseCSS("phone.css", string(raw)) {
		for _, sel := range strings.Split(r.Head, ",") {
			sel = strings.TrimSpace(sel)
			// Every :has() that asks about the button must ask whether it shows.
			for rest := sel; strings.Contains(rest, ":has("); {
				rest = rest[strings.Index(rest, ":has(")+len(":has("):]
				depth, end := 1, 0
				for end < len(rest) && depth > 0 {
					switch rest[end] {
					case '(':
						depth++
					case ')':
						depth--
					}
					end++
				}
				if inner := rest[:end-1]; strings.Contains(inner, "app-topbar__mod-back") && ":has("+inner+")" != shown {
					t.Errorf("phone.css %q asks about Back to list with :has(%s), want %s so it never fires while the button is hidden", sel, inner, shown)
				}
			}
		}
		head := strings.TrimSpace(r.Head)
		switch {
		case head == row:
			rowRule = true
			if r.Media != phoneBlockMedia {
				t.Errorf("%q lives in %q, want %q", head, r.Media, phoneBlockMedia)
			}
			for prop, want := range map[string]string{"gap": "var(--space-xs)", "padding-right": "var(--space-sm)", "padding-left": "var(--space-sm)"} {
				if got := r.Decls[prop]; got != want {
					t.Errorf("%q %s is %q, want %q", head, prop, got, want)
				}
			}
		case head == ".app-topbar > .app-topbar__mod-back" && r.Media == phoneBlockMedia:
			phone = true
			if got := r.Decls["padding"]; got != "0 var(--space-sm)" {
				t.Errorf("phone Back to list padding is %q, want 0 var(--space-sm)", got)
			}
		case head == ".app-topbar > .app-topbar__mod-back" && strings.Contains(r.Media, "(max-width: 380px)"):
			narrow = true
			if got := r.Decls["font-size"]; got != "min(var(--font-size-label), 20px)" {
				t.Errorf("Back to list at 380px and under has font-size %q, want min(var(--font-size-label), 20px)", got)
			}
		}
	}
	if !rowRule {
		t.Errorf("phone.css has no %q rule giving the Nearby row its tighter gaps while Back to list shows", row)
	}
	if !phone || !narrow {
		t.Errorf("phone.css is missing a Back to list rule: phone block %v, 380px and under %v", phone, narrow)
	}
}
