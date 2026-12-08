package web

import (
	"regexp"
	"strings"
	"testing"
)

// Phase 8 plan 16 (PAGE-02, D-02, UI-SPEC Surface 7): the contracts of the
// comments half of the report page that the node tests cannot see in the
// source. comments_test.mjs runs the real comments.js; this file pins the
// parts that live in the stylesheets, the template and the shape of the script.

// commentRules returns the rules of a stylesheet, parsed without comments.
func commentRules(t *testing.T, file string) []p16CSSRule {
	t.Helper()
	return p16ParseCSS(file, p16ReadStatic(t, file))
}

// commentCustomProperty reads a custom property declared on the .comments root
// rule of comments.css, so a rule that says var(--name) can be resolved.
func commentCustomProperty(t *testing.T, name string) string {
	t.Helper()
	for _, r := range commentRules(t, "static/css/comments.css") {
		if v, ok := r.Decls[name]; ok {
			return v
		}
	}
	t.Fatalf("comments.css declares no %s", name)
	return ""
}

// TestComposerIsNotAPill pins UI-SPEC departure D2: the box is one rounded
// field with a 12px radius, below half its 44px height, because a 22px radius
// on a 44px field is a pill (TestNoPillShapedControls).
func TestComposerIsNotAPill(t *testing.T) {
	var field *p16CSSRule
	rules := commentRules(t, "static/css/comments.css")
	for i := range rules {
		for _, part := range p16HeadParts(rules[i].Head) {
			if strings.HasSuffix(strings.TrimSuffix(part, ":not([hidden])"), ".composer__field") && rules[i].Decls["border-radius"] != "" {
				field = &rules[i]
			}
		}
	}
	if field == nil {
		t.Fatal("comments.css has no rule for .composer__field")
	}
	radius := field.Decls["border-radius"]
	if strings.HasPrefix(radius, "var(") {
		radius = commentCustomProperty(t, strings.TrimSuffix(strings.TrimPrefix(radius, "var("), ")"))
	}
	if radius != "12px" {
		t.Errorf(".composer__field radius = %q, want 12px (UI-SPEC D2)", radius)
	}
	if min := field.Decls["min-height"]; min != "var(--touch-target-min)" {
		t.Errorf(".composer__field min-height = %q, want var(--touch-target-min), so 12px is below half the height", min)
	}
	for _, r := range rules {
		if strings.Contains(r.Head, "composer") && strings.Contains(r.Decls["border-radius"], "999") {
			t.Errorf("%s draws a pill radius: %q", r.Head, r.Decls["border-radius"])
		}
	}
}

// TestComposerCountsCodePoints pins review W2 and research Pitfall 7: the
// counter counts with Array.from, as the server counts runes, and the textarea
// carries no length attribute, because maxlength counts UTF-16 units and would
// cut Telugu or emoji text short. The UI-SPEC calls maxlength "a guard"; the
// plan, review W2 and this test win (recorded in the 08-16 SUMMARY).
func TestComposerCountsCodePoints(t *testing.T) {
	code := p13CodeLines(p13ReadStatic(t, "static/js/comments.js"))
	p13MustContain(t, "comments.js", code,
		"Array.from(", "COMMENT_MAX = 280", "COUNTER_FROM = 40", "COMMENTS_POLL_MS = 30000", "COMMENTS_TIMEOUT_MS = 10000",
		"'use strict'", "window.PinalertComments", "Pinalert.setText(", "document.createTextNode(", "stopPropagation()")
	if strings.Contains(strings.ToLower(code), "maxlength") {
		t.Errorf("comments.js names maxlength; the textarea must carry no length attribute (review W2)")
	}
	for _, sink := range []string{"innerHTML", "outerHTML", "insertAdjacentHTML", "document.write"} {
		if strings.Contains(code, sink) {
			t.Errorf("comments.js holds the markup sink %s (T-08-70)", sink)
		}
	}
	if strings.Contains(code, ".length > COMMENT_MAX") {
		t.Errorf("comments.js measures the box in UTF-16 units; count with Array.from")
	}
}

// TestCommentsHiddenGuard pins the hidden guard. Every rule that sets display
// (other than none) on a comments, comment or composer part carries
// :not([hidden]) in each selector part, in comments.css and in the host rules
// of phone.css and report-panel.css, so the hidden attribute still hides it.
func TestCommentsHiddenGuard(t *testing.T) {
	checked := 0
	for _, file := range []string{"static/css/comments.css", "static/css/phone.css", "static/css/report-panel.css"} {
		for _, r := range commentRules(t, file) {
			display, has := r.Decls["display"]
			if !has || display == "none" || strings.HasPrefix(r.Media, "@keyframes") {
				continue
			}
			for _, part := range p16HeadParts(r.Head) {
				if !strings.Contains(part, ".comment") && !strings.Contains(part, ".composer") {
					continue
				}
				checked++
				if !strings.Contains(part, ":not([hidden])") {
					t.Errorf("%s: %q sets display %s without :not([hidden])", file, part, display)
				}
			}
		}
	}
	if checked < 20 {
		t.Errorf("only %d display rules on comments parts were checked; the walk may have stopped matching", checked)
	}
}

// TestComposerPinnedOnLaptopOnly pins UI-SPEC 7c: the box is pinned to the
// bottom of the laptop panel and sits in the flow after the last comment on a
// phone. A pinned position on the composer appears only inside
// report-panel.css's min-width 900px block.
//
// Amended 2026-10-29 by the Phase 8 review fix (WR-T01): the pin is position
// fixed, not sticky, because a sticky box only held while .comments was on
// screen. TestPanelComposerPinnedToPanelBottom pins its geometry.
//
// Amended 2026-11-28 (owner, quick 261128-0cw): the phone comments open full
// screen in their own sheet, and the box is pinned (sticky) at the sheet's
// foot. That one phone.css rule, inside the narrow block and scoped to the
// sheet host .report-comments, is allowed too; a pinned box anywhere else
// (the phone report page itself, comments.css) still fails.
func TestComposerPinnedOnLaptopOnly(t *testing.T) {
	pinned := 0
	sheetPinned := 0
	for _, file := range []string{"static/css/comments.css", "static/css/phone.css", "static/css/report-panel.css"} {
		for _, r := range commentRules(t, file) {
			pos := r.Decls["position"]
			if (pos != "sticky" && pos != "fixed") || !strings.Contains(r.Head, "composer") {
				continue
			}
			if file == "static/css/phone.css" && pos == "sticky" && strings.Contains(r.Media, "max-width: 899.98px") &&
				strings.Contains(r.Head, ".report-comments ") {
				sheetPinned++
				if r.Decls["bottom"] != "0" {
					t.Errorf("the sheet's pinned box has bottom %q, want 0", r.Decls["bottom"])
				}
				continue
			}
			if file != "static/css/report-panel.css" || !strings.Contains(r.Media, "min-width: 900px") {
				t.Errorf("%s (%q) pins the box with position %s outside report-panel.css's min-width block", file, r.Head, pos)
				continue
			}
			pinned++
			if r.Decls["bottom"] != "0" {
				t.Errorf("the pinned box has bottom %q, want 0", r.Decls["bottom"])
			}
		}
	}
	if pinned == 0 {
		t.Errorf("report-panel.css pins no composer; the laptop box is pinned to the bottom of the panel (UI-SPEC 7c)")
	}
	if sheetPinned != 1 {
		t.Errorf("phone.css pins %d sheet boxes, want 1 (quick 261128-0cw)", sheetPinned)
	}
}

// TestCommentsAreLinkedInOrder pins where index.html.tmpl links the comments:
// the stylesheet once, after report-page.css and before report-panel.css and
// phone.css (the host rules win a tie by loading last), and the script once,
// deferred, after report-page.js and before map.js.
func TestCommentsAreLinkedInOrder(t *testing.T) {
	index := p13ReadTemplate(t, "index.html.tmpl")
	if n := strings.Count(index, "/static/js/comments.js"); n != 1 {
		t.Fatalf("index.html.tmpl loads comments.js %d times, want 1", n)
	}
	if n := strings.Count(index, "/static/css/comments.css"); n != 1 {
		t.Fatalf("index.html.tmpl links comments.css %d times, want 1", n)
	}
	p13MustContain(t, "comments.js tag", findTagWindow(t, index, "/static/js/comments.js"), " defer", "?v={{.AssetVersion}}")
	p13MustContain(t, "comments.css tag", findTagWindow(t, index, "/static/css/comments.css"), "?v={{.AssetVersion}}")
	p13Ordered(t, index, "index.html.tmpl scripts",
		"/static/js/report-page.js", "/static/js/comments.js", "/static/js/map.js")
	p13Ordered(t, index, "index.html.tmpl styles",
		"/static/css/report-page.css", "/static/css/comments.css", "/static/css/report-panel.css", "/static/css/phone.css")
}

// TestCommentFlagUsesCommentMode (Phase 8 plan 17, D-14, review B3): the Flag
// control of a comment calls PinalertFlag.openForComment, and flag.js exports
// it, so the two plans cannot drift apart and leave the flag path silently
// absent while every other test stays green. The control sends nothing itself.
func TestCommentFlagUsesCommentMode(t *testing.T) {
	comments := p16ReadStatic(t, "static/js/comments.js")
	flag := p16ReadStatic(t, "static/js/flag.js")
	if !strings.Contains(comments, "PinalertFlag.openForComment(") {
		t.Error("comments.js never calls PinalertFlag.openForComment, so a comment cannot be flagged (D-14)")
	}
	for _, want := range []string{"function openForComment(", "openForComment: openForComment"} {
		if !strings.Contains(flag, want) {
			t.Errorf("flag.js lacks %q, which the Flag control of a comment calls", want)
		}
	}
	if strings.Contains(comments, "/flag") {
		t.Error("comments.js names a /flag path; the dialog sends the flag, the control never does")
	}
	if strings.Contains(comments, "commentId: rec.id") == false || strings.Contains(comments, "onSent:") == false {
		t.Error("comments.js must pass commentId, opener and onSent to openForComment")
	}
}

// TestThumbsUpIconsRegistered (Phase 8 plan 17, D-02): both thumbs up glyphs
// exist with the icons' licence line and are drawn by literal mask urls in
// comments.css; the filled one carries a solid fill and the outline one a
// plain stroke.
func TestThumbsUpIconsRegistered(t *testing.T) {
	css := p16ReadStatic(t, "static/css/comments.css")
	for _, name := range []string{"thumbs-up.svg", "thumbs-up-filled.svg"} {
		raw := p16ReadStatic(t, "static/icons/"+name)
		first, _, _ := strings.Cut(raw, "\n")
		if !strings.Contains(first, "@license lucide") {
			t.Errorf("%s first line %q lacks the icons' licence line", name, first)
		}
		if !strings.Contains(raw, `viewBox="0 0 24 24"`) || !strings.Contains(raw, `stroke="currentColor"`) {
			t.Errorf("%s is not a 24 by 24 currentColor glyph", name)
		}
		if strings.Contains(raw, "<script") || strings.Contains(raw, "href") {
			t.Errorf("%s holds a script or a link, which a mask glyph never carries", name)
		}
		want := `url("/static/icons/` + name + `")`
		if !strings.Contains(css, want) {
			t.Errorf("comments.css does not draw %s with the literal %s", name, want)
		}
	}
	if !strings.Contains(p16ReadStatic(t, "static/icons/thumbs-up.svg"), `fill="none"`) {
		t.Error("thumbs-up.svg must be the outline glyph (fill none)")
	}
	if !strings.Contains(p16ReadStatic(t, "static/icons/thumbs-up-filled.svg"), `fill="currentColor"`) {
		t.Error("thumbs-up-filled.svg must be the filled glyph (fill currentColor), so a liked comment is a shape and not colour alone")
	}
}

// TestNoHeartOrEmojiLike (Phase 8 plan 17, owner 2026-10-17: a thumbs up, not
// a heart): comments.js and comments.css name no heart, and comments.js holds
// no character above U+2FFF other than the ellipsis U+2026, so no emoji can
// stand in for the icon.
func TestNoHeartOrEmojiLike(t *testing.T) {
	for _, file := range []string{"static/js/comments.js", "static/css/comments.css"} {
		text := p16ReadStatic(t, file)
		if strings.Contains(strings.ToLower(text), "heart") {
			t.Errorf("%s names a heart; a comment is liked with a thumbs up", file)
		}
		for i, r := range text {
			if r > 0x2FFF || (r >= 0x2190 && r <= 0x2BFF) {
				t.Errorf("%s holds the character %q (U+%04X) at byte %d; no emoji or symbol stands in for an icon", file, r, r, i)
				break
			}
		}
	}
}

// TestDeleteBoxReusesLogoutConfirm (Phase 8 plan 17, D-14, owner rule on
// confirm boxes, 2026-10-22): the Delete comment box is the Log out box's own
// markup, the .logout-confirm classes and the btn and btn--destructive buttons,
// with no alert class of its own, and index.html.tmpl includes it.
func TestDeleteBoxReusesLogoutConfirm(t *testing.T) {
	box := p13ReadTemplate(t, "comment_delete_confirm.html.tmpl")
	index := p13ReadTemplate(t, "index.html.tmpl")
	p13MustContain(t, "the Delete box", box,
		`<dialog id="comment-delete-confirm" class="logout-confirm"`,
		`class="logout-confirm__body"`,
		`class="logout-confirm__title" id="comment-delete-title" tabindex="-1">Delete this comment?<`,
		`class="logout-confirm__actions"`,
		`class="btn" id="comment-delete-cancel">Cancel<`,
		`class="btn btn--destructive" id="comment-delete-yes">Delete<`)
	allowed := map[string]bool{
		"logout-confirm": true, "logout-confirm__body": true, "logout-confirm__title": true,
		"logout-confirm__actions": true, "btn": true, "btn--destructive": true,
	}
	markup := box
	if _, rest, ok := strings.Cut(box, `{{define "comment_delete_confirm"}}`); ok {
		markup = rest
	}
	for _, chunk := range strings.Split(markup, `class="`)[1:] {
		classes, _, _ := strings.Cut(chunk, `"`)
		for _, name := range strings.Fields(classes) {
			if !allowed[name] {
				t.Errorf("the Delete box uses the class %q; it reuses .logout-confirm and adds no alert styling of its own", name)
			}
		}
	}
	if !strings.Contains(index, `{{template "comment_delete_confirm"}}`) {
		t.Error("index.html.tmpl does not include the Delete box")
	}
	if strings.Contains(index, "<dialog id=\"comment-delete-confirm\"") {
		t.Error("index.html.tmpl holds the Delete box itself; it lives in comment_delete_confirm.html.tmpl (TestReportFormPartialKeepsMainFormOrder keeps no bare Cancel button in the index)")
	}
}

// TestBlockBoxReusesLogoutConfirm (quick 261030-u78, WR-E04, owner rule on
// confirm boxes, 2026-10-22): the Block box beside Flag is the Log out box's own
// markup, like the Delete box, with no autofocus, and index.html.tmpl includes
// its partial and does not hold the dialog.
func TestBlockBoxReusesLogoutConfirm(t *testing.T) {
	box := p13ReadTemplate(t, "comment_block_confirm.html.tmpl")
	index := p13ReadTemplate(t, "index.html.tmpl")
	p13MustContain(t, "the Block box", box,
		`<dialog id="comment-block-confirm" class="logout-confirm" aria-labelledby="comment-block-title" aria-describedby="comment-block-text"`,
		`class="logout-confirm__body"`,
		`class="logout-confirm__title" id="comment-block-title" tabindex="-1"`,
		`class="logout-confirm__text" id="comment-block-text"`,
		`class="logout-confirm__actions"`,
		`class="btn" id="comment-block-cancel">Cancel<`,
		`class="btn btn--destructive" id="comment-block-yes">Block<`)
	allowed := map[string]bool{
		"logout-confirm": true, "logout-confirm__body": true, "logout-confirm__title": true,
		"logout-confirm__text": true, "logout-confirm__actions": true, "btn": true, "btn--destructive": true,
	}
	markup := box
	if _, rest, ok := strings.Cut(box, `{{define "comment_block_confirm"}}`); ok {
		markup = rest
	}
	if strings.Contains(markup, "autofocus") {
		t.Error("the Block box carries autofocus; the title takes focus from the script and no button looks chosen")
	}
	for _, chunk := range strings.Split(markup, `class="`)[1:] {
		classes, _, _ := strings.Cut(chunk, `"`)
		for _, name := range strings.Fields(classes) {
			if !allowed[name] {
				t.Errorf("the Block box uses the class %q; it reuses .logout-confirm and adds no alert styling of its own", name)
			}
		}
	}
	if !strings.Contains(index, `{{template "comment_block_confirm"}}`) {
		t.Error("index.html.tmpl does not include the Block box")
	}
	if strings.Contains(index, "<dialog id=\"comment-block-confirm\"") {
		t.Error("index.html.tmpl holds the Block box itself; it lives in comment_block_confirm.html.tmpl")
	}
}

// TestCommentBlockIsAButton (quick 261030-u78, WR-E04, owner 2026-10-21: an
// action is a real button, never an underlined link): comments.js builds the
// Block control as a button and never as an anchor, names the route and holds
// the box words, and both style sheets list .comment__block in the rules that
// list .comment__flag, so it has Flag's look.
func TestCommentBlockIsAButton(t *testing.T) {
	js := stripJSComments(p16ReadStatic(t, "static/js/comments.js"))
	for _, want := range []string{
		"block-author", "'Block'",
		// Amended 2026-12-09 (owner: "If we blocked it, just keep it hidden. We
		// don't have to see it."): the line names their reports too.
		"You will not see their reports or comments. They are not told.",
		"You can unblock them in Settings, Blocked people.",
		// Amended 2026-11-23 (quick 261123-p5w, owner: "i think we should show
		// the comments section how instagram does"): Block is an item of the
		// More menu, so it carries the menu item class too.
		"element('button', 'comment__block comment__item')",
		"block.setAttribute('role', 'menuitem')",
	} {
		if !strings.Contains(js, want) {
			t.Errorf("comments.js (comments stripped) lacks %q", want)
		}
	}
	// Review CR-01 (2026-10-30): Block is offered only where the name is shown,
	// so the words for a person whose name is not shown are gone.
	for _, gone := range []string{
		"Block this person", "This person is blocked.", "once their username is checked",
	} {
		if strings.Contains(js, gone) {
			t.Errorf("comments.js (comments stripped) still holds %q; a New member comment has no Block", gone)
		}
	}
	if strings.Contains(js, "element('a', 'comment__block')") || strings.Contains(js, `createElement('a')`) {
		t.Error("comments.js builds the Block control as a link; it is a button")
	}
	// Amended 2026-11-23 (quick 261123-p5w): Flag and Block share their look
	// through the one menu item class every item of the More menu carries, so
	// no rule lists .comment__flag beside .comment__block any more. Both are
	// built with the class (and Flag keeps it in both of its states), and
	// comments.css draws the class as a 44px real button. The phone sheet no
	// longer recolours them: the menu sits on the page colour.
	for _, want := range []string{
		"element('button', 'comment__flag comment__item')",
		"'comment__flag comment__flag--sent comment__item'",
		"writeClass(rec.flag, 'comment__flag comment__item')",
	} {
		if !strings.Contains(js, want) {
			t.Errorf("comments.js (comments stripped) lacks %q", want)
		}
	}
	item := p16Rule(t, commentRules(t, "static/css/comments.css"), "", ".leaflet-container .report-page .comments .comment__item:not([hidden])")
	p16MustDecl(t, ".comment__item", item, map[string]string{"min-height": "var(--touch-target-min)", "display": "flex", "cursor": "pointer"})
	for _, r := range commentRules(t, "static/css/comments.css") {
		if strings.Contains(r.Head, ".comment__block") || (strings.Contains(r.Head, ".comment__flag:not") && !strings.Contains(r.Head, "--sent")) {
			t.Errorf("comments.css: %q styles Flag or Block on its own; they share .comment__item", r.Head)
		}
	}
}

// commentInnerFunction returns the body of a function declared inside create()
// in comments.js, at four spaces, cut at the next four space function.
// jsFunctionBody cuts only at a two space function, so it would run on past
// the end of a nested one.
func commentInnerFunction(t *testing.T, text, name string) string {
	t.Helper()
	const nested = "\n    function "
	idx := strings.Index(text, nested+name)
	if idx == -1 {
		t.Fatalf("comments.js has no nested function %q", name)
	}
	rest := text[idx+1:]
	if next := strings.Index(rest, nested); next != -1 {
		return rest[:next]
	}
	return rest
}

// TestCommentEscapeFirstMarker (quick 261127-lp0) pins the Escape order inside
// the report panel. trust.js's one capture phase Escape stands aside while
// focus is inside an element marked data-escape-first, and comments.js marks
// an open More menu and the box while it holds a reply. The marker is set and
// removed in the same functions that open and close each, so it can never
// outlive its handler and leave Escape dead. An Escape on Cancel reply or on
// Post drops the reply too, since only the text field handled it before.
// comment_escape_test.mjs runs the real scripts together and checks the order.
func TestCommentEscapeFirstMarker(t *testing.T) {
	js := p13CodeLines(p16ReadStatic(t, "static/js/comments.js"))
	trust := p13CodeLines(p13ReadStatic(t, "static/js/trust.js"))

	const literal = "data-escape-first"
	p13MustContain(t, "comments.js", js, "var ESCAPE_FIRST = '"+literal+"';")
	p13MustContain(t, "trust.js", trust, "active.closest('["+literal+"]')")
	if n := strings.Count(js, "'"+literal+"'"); n != 1 {
		t.Errorf("comments.js names '%s' %d times, want once, in ESCAPE_FIRST", literal, n)
	}

	for _, c := range []struct{ fn, want string }{
		{"openMenu(rec, last)", "rec.menu.setAttribute(ESCAPE_FIRST, '')"},
		{"closeMenu(restoreFocus)", "rec.menu.removeAttribute(ESCAPE_FIRST)"},
		{"startReply(rec)", "form.setAttribute(ESCAPE_FIRST, '')"},
		{"clearReplyTarget(refocus)", "form.removeAttribute(ESCAPE_FIRST)"},
	} {
		p13MustContain(t, c.fn, commentInnerFunction(t, js, c.fn), c.want)
	}
	// The marker is written nowhere else.
	if n := strings.Count(js, "setAttribute(ESCAPE_FIRST"); n != 2 {
		t.Errorf("comments.js sets ESCAPE_FIRST %d times, want 2 (openMenu, startReply)", n)
	}
	if n := strings.Count(js, "removeAttribute(ESCAPE_FIRST"); n != 2 {
		t.Errorf("comments.js removes ESCAPE_FIRST %d times, want 2 (closeMenu, clearReplyTarget)", n)
	}
	// The menu marker is set once the menu shows, before focus moves into it.
	p13Ordered(t, commentInnerFunction(t, js, "openMenu(rec, last)"), "openMenu",
		"rec.menu.hidden = false", "rec.menu.setAttribute(ESCAPE_FIRST, '')", ".focus()")

	// Escape on Cancel reply or on Post drops the reply, and uses the key.
	const guard = "evt.key !== 'Escape' || !replyTarget || (evt.target !== cancel && evt.target !== post)"
	at := strings.Index(js, guard)
	if at == -1 {
		t.Fatalf("comments.js has no box level Escape for Cancel reply and Post (%q)", guard)
	}
	listener := js[at:]
	if end := strings.Index(listener, "});"); end != -1 {
		listener = listener[:end]
	}
	p13Ordered(t, listener, "comments.js the box's Escape", "return;", "evt.preventDefault();", "clearReplyTarget(evt.target === cancel)")
	if !strings.HasSuffix(js[:at], "form.addEventListener('keydown', function (evt) {\n      if (") {
		t.Errorf("comments.js: the box level Escape guard is not the first line of a form keydown listener")
	}
}

// TestComposerOverLimitColour (quick 261127-lp0) pins the counter past 280
// letters: it reads "N too many" (it read "-1 left"), with the over class, in
// --color-tone-bad on a small box of --color-bg. The phone sheet is severity
// tinted and no one token clears 4.5:1 on every tint in both themes, so the
// box carries the page colour, and --color-tone-bad on --color-bg must clear
// 4.5:1 in all four theme sources. The head is phone.css's counter head with
// the over class added, so it wins on the phone.
func TestComposerOverLimitColour(t *testing.T) {
	js := p13CodeLines(p16ReadStatic(t, "static/js/comments.js"))
	p13MustContain(t, "comments.js", js,
		"var OVER_WORDS = ' too many';", "var COUNTER_OVER = -1;",
		"String(-remaining) + OVER_WORDS",
		"writeClass(counter, left < COUNTER_END ? 'composer__counter composer__counter--over' : 'composer__counter')")

	const base = ".leaflet-container .report-page .comments .composer__counter:not([hidden])"
	const over = ".leaflet-container .report-page .comments .composer__counter.composer__counter--over:not([hidden])"
	rule := p16Rule(t, commentRules(t, "static/css/comments.css"), "", over)
	p16MustDecl(t, "the over limit counter", rule, map[string]string{
		"color":      "var(--color-tone-bad)",
		"background": "var(--color-bg)",
	})
	if !strings.Contains(rule.Decls["padding"], "var(--space-xs)") {
		t.Errorf("the over limit counter has padding %q, want a small box around the words", rule.Decls["padding"])
	}
	// phone.css colours the counter inside its narrow block with this head; the
	// over head is the same with one class more.
	phone := false
	for _, r := range commentRules(t, "static/css/phone.css") {
		for _, part := range p16HeadParts(r.Head) {
			if part == base && r.Decls["color"] != "" {
				phone = true
			}
		}
	}
	if !phone {
		t.Errorf("phone.css no longer colours the counter with %q; check the over rule still wins there", base)
	}
	if strings.Replace(base, ".composer__counter", ".composer__counter.composer__counter--over", 1) != over {
		t.Fatalf("the over head is not the counter head with one class more")
	}

	needed := []string{"--color-bg", "--color-tone-bad", "--color-severity-critical"}
	light1, light2, dark1, dark2 := extractThemeTokens(parseCSSRules(p408ReadStatic(t, "static/css/main.css")), needed)
	for _, src := range []struct {
		name   string
		tokens themeTokens
	}{
		{"root light", light1}, {`data-theme="light"`, light2}, {"prefers dark", dark1}, {`data-theme="dark"`, dark2},
	} {
		fg, okFg := resolveOfficialToken(src.tokens, "--color-tone-bad")
		bg, okBg := resolveOfficialToken(src.tokens, "--color-bg")
		if !okFg || !okBg {
			t.Errorf("%s: --color-tone-bad or --color-bg does not resolve", src.name)
			continue
		}
		if ratio := wcagContrastRatio(t, fg, bg, src.name+" over limit counter"); ratio < 4.5 {
			t.Errorf("%s: --color-tone-bad on --color-bg is %.2f:1, below 4.5:1", src.name, ratio)
		}
	}
}

// TestComposerRevealScrollsItsOwnBox (quick 261127-lp0) pins revealComposer:
// after Reply, a refused post or the counter's first show, the whole box is
// scrolled into view above the bottom bar and the keyboard by its own
// scroller's scrollTo, smooth unless reduced motion asks for none. It never
// scrolls the window or the page (other files pin the same, for the iPhone
// clipping) and never calls scrollIntoView. The room it keeps is the box's
// scroll-margin-bottom, and comments.css adds no position rule for it.
//
// Amended 2026-11-27 (quick 261127-lp0, review): a sticky box is pinned like a
// fixed one and left to the browser. Reply focuses plainly on every host and
// reveals two frames later (afterCaretScroll), after WebKit's caret scroll.
// While the person types, a new line in the field reveals the box at once
// (revealComposer(true)), and so does the keyboard opening. autosize holds the
// box's height while it measures, so WebKit no longer clamps a scroller at its
// end. While the keyboard covers the scroller, an empty block after the box
// gives the scroll room, and it goes on blur and close.
func TestComposerRevealScrollsItsOwnBox(t *testing.T) {
	js := p13CodeLines(p16ReadStatic(t, "static/js/comments.js"))
	reveal := commentInnerFunction(t, js, "revealComposer(instant)")
	p13MustContain(t, "revealComposer", reveal,
		"composerScroller()", "scrollTo(", "calm ? 'auto' : 'smooth'", "visualViewport", "scrollMarginBottom",
		"(prefers-reduced-motion: reduce)")
	p13MustContain(t, "composerScroller", commentInnerFunction(t, js, "composerScroller()"),
		"form.hidden", "formStyle.position === 'fixed'", "formStyle.position === 'sticky'", "n.scrollHeight > n.clientHeight", "n !== document.body")
	// The focus is plain, so a phone keeps its own lift above the keyboard,
	// and the reveal waits two frames: WebKit's caret reveal a frame after
	// the focus stopped a smooth reveal short in the live look.
	start := commentInnerFunction(t, js, "startReply(rec)")
	p13Ordered(t, start, "startReply", "input.focus();", "onInput();", "afterCaretScroll(revealComposer);")
	if strings.Contains(start, "preventScroll") {
		t.Error("startReply focuses with preventScroll; the browser must keep its own scroll and its lift above the keyboard")
	}
	p13Ordered(t, commentInnerFunction(t, js, "afterCaretScroll(fn)"), "afterCaretScroll",
		"typeof window.requestAnimationFrame !== 'function'",
		"window.requestAnimationFrame(function () {\n        window.requestAnimationFrame(function () {\n          fn();")
	p13Ordered(t, commentInnerFunction(t, js, "autosize()"), "autosize",
		"form.style.minHeight = form.offsetHeight + 'px';", "input.style.height = 'auto';", "form.style.minHeight = held;")
	p13MustContain(t, "revealComposer", reveal, "setKeyboardRoom(document.activeElement === input ?", "instant === true")
	p13MustContain(t, "setKeyboardRoom", commentInnerFunction(t, js, "setKeyboardRoom(px)"),
		"form.parentNode.insertBefore(keyboardRoom, form.nextSibling);", "keyboardRoom.setAttribute('aria-hidden', 'true');",
		"keyboardRoom.parentNode.removeChild(keyboardRoom);")
	p13MustContain(t, "watchViewport", commentInnerFunction(t, js, "watchViewport(on)"), "setKeyboardRoom(0);")
	for _, gone := range []string{"scrollIntoView", "scrollingElement"} {
		if strings.Contains(js, gone) {
			t.Errorf("comments.js calls %s; the box scrolls only its own scroller", gone)
		}
	}
	if m := regexp.MustCompile(`(window|document\.documentElement|document\.body)\.scroll`).FindString(js); m != "" {
		t.Errorf("comments.js scrolls the page (%q); revealComposer scrolls only its own scroller", m)
	}
	for _, c := range []struct{ fn, want string }{
		{"startReply(rec)", "afterCaretScroll(revealComposer)"},
		{"showComposerError(words)", "revealComposer()"},
		{"onInput()", "if (counterShown || grew) {\n        revealComposer(true);"},
		{"onViewportResize()", "revealComposer(true)"},
		{"close()", "watchViewport(false)"},
	} {
		p13MustContain(t, c.fn, commentInnerFunction(t, js, c.fn), c.want)
	}
	p13MustContain(t, "comments.js", js,
		"input.addEventListener('focus', function () {\n      watchViewport(true);",
		"input.addEventListener('blur', function () {\n      watchViewport(false);")

	composer := p16Rule(t, commentRules(t, "static/css/comments.css"), "", ".leaflet-container .report-page .comments .composer:not([hidden])")
	p16MustDecl(t, "the box", composer, map[string]string{"scroll-margin-bottom": "var(--space-md)"})
	if pos, ok := composer.Decls["position"]; ok {
		t.Errorf("the box rule in comments.css sets position %q; only report-panel.css pins it", pos)
	}
}

// TestUsernameWrapsWhole (quick 261127-lp0) pins the break chance between the
// username and the words: they run on one line, and with nothing between them
// the name and the first word made one run that overflow-wrap cut inside the
// name. A wbr between the head and the words lets the words start the next
// line whole; overflow-wrap anywhere stays only as the last resort for a name
// or a word longer than the line.
func TestUsernameWrapsWhole(t *testing.T) {
	js := p13CodeLines(p16ReadStatic(t, "static/js/comments.js"))
	p13Ordered(t, commentInnerFunction(t, js, "makeRecord(data, isReply, rootId)"), "makeRecord",
		"body.appendChild(head);", "body.appendChild(document.createElement('wbr'));", "body.appendChild(words);")
	rules := commentRules(t, "static/css/comments.css")
	for _, head := range []string{
		".leaflet-container .report-page .comments .comment__author",
		".leaflet-container .report-page .comments .comment__words:not([hidden])",
	} {
		p16MustDecl(t, head, p16Rule(t, rules, "", head), map[string]string{"overflow-wrap": "anywhere"})
	}
}
