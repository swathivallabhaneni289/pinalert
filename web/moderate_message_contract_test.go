package web

// moderate_message_contract_test.go locks the shipped files of quick
// 261127-kn7 (owner 2026-11-27, a message on every decision): the message
// field's label in the template and the script, the Why remove? box order, no
// placeholder and no length cap, the field built before the buttons in each
// builder, the one prefix shared by the server, updates.js and the full
// updates list, text only writers, and the owner's list names.

import (
	"os"
	"strings"
	"testing"

	"pinalert/internal/service"
)

func TestKn7MessageFieldMarkup(t *testing.T) {
	tmpl := p426ReadTemplate(t)
	js := p426ReadJS(t)
	const label = "Message to the author (optional)"
	// Amended 2026-11-30 (owner, quick 261130-vb9: "we don't have to see it
	// like particularly open all the time"): the field sits in the two boxes,
	// Why remove? and the decision box, and on no item.
	if n := strings.Count(tmpl, label); n != 2 {
		t.Errorf("the label appears %d times in the template, want 2 (the two boxes)", n)
	}
	if n := strings.Count(js, "'"+label+"'"); n != 1 {
		t.Errorf("the label is quoted %d times in moderate.js, want 1", n)
	}
	if n := strings.Count(js, label); n != 1 {
		t.Errorf("the label appears %d times in moderate.js, want only its constant", n)
	}
	p426InOrder(t, "the Why remove? box", tmpl, `id="mod-remove-confirm"`, `id="mod-remove-reasons"`,
		`<label for="mod-remove-message">`+label+`</label>`,
		`<textarea id="mod-remove-message" data-mod-message rows="3" autocomplete="off" autocapitalize="sentences"></textarea>`,
		`id="mod-remove-message-counter" hidden`, `id="mod-remove-message-status" role="status"`,
		`id="mod-remove-error" role="alert" hidden`, `id="mod-remove-cancel"`, `id="mod-remove-go"`)
	area := findTagWindow(t, tmpl, `id="mod-remove-message"`)
	p426WantNone(t, "the box textarea", area, "placeholder", "maxlength")
	// Quick 261130-vb9: the decision box, in the Why remove? box's order.
	p426InOrder(t, "the decision box", tmpl, `id="mod-remove-go"`,
		`<dialog id="mod-decide-confirm" class="logout-confirm" aria-labelledby="mod-decide-title">`,
		`<h2 class="logout-confirm__title" id="mod-decide-title" tabindex="-1"></h2>`,
		`<label for="mod-decide-message">`+label+`</label>`,
		`<textarea id="mod-decide-message" data-mod-message rows="3" autocomplete="off" autocapitalize="sentences"></textarea>`,
		`id="mod-decide-message-counter" hidden`, `id="mod-decide-message-status" role="status"`,
		`id="mod-decide-error" role="alert" hidden`,
		`<button type="button" class="btn" id="mod-decide-cancel" data-mod-decide-box="cancel">Cancel</button>`,
		`<button type="button" class="btn btn--primary" id="mod-decide-go" data-mod-decide-box="go"></button>`, "</main>")
	p426WantNone(t, "the decision box textarea", findTagWindow(t, tmpl, `id="mod-decide-message"`), "placeholder", "maxlength")
	// No item builds a field any more (amended 2026-11-30, quick 261130-vb9).
	if strings.Contains(js, "buildMessageField(") || strings.Contains(js, "entry.messageField") {
		t.Error("moderate.js still builds a message field on an item")
	}
	for _, f := range []string{"writeMessageCounter(field)", "messageLeft(words)", "onRootInput(evt)", "messageErrorOf(res)",
		"withMessage(payload, entry)", "messageRefused(entry, action, words, box)", "sendFailed(entry, action, words, box)",
		"setBoxBusy(box, entry)", "showBoxError(box, words, target)", "cancelBox(box)", "openDecideConfirm(entry, action)",
		"showBox(box)"} {
		p426WantNone(t, f, jsFunctionBody(t, js, f), "innerHTML", "textContent", "insertAdjacentHTML")
	}
	p426WantAll(t, "messageLeft", jsFunctionBody(t, js, "messageLeft(words)"), "Array.from(")
	p426WantAll(t, "openDecideConfirm", jsFunctionBody(t, js, "openDecideConfirm(entry, action)"),
		"DECIDE_TITLES", "Pinalert.setText(decideBox.title", "showBox(decideBox)")
	p426WantAll(t, "onRootClick", jsFunctionBody(t, js, "onRootClick(evt)"), "target.closest('#mod-decide-confirm')")
	p426InOrder(t, "onRootClick", jsFunctionBody(t, js, "onRootClick(evt)"), "#mod-decide-confirm", "button[data-mod-comment-action]")
	if !strings.Contains(js, "decideBox.box.addEventListener('cancel', onDecideBoxCancel)") {
		t.Error("moderate.js lacks the decision box's cancel listener")
	}
	if !strings.Contains(js, "root.addEventListener('input', onRootInput)") {
		t.Error("moderate.js lacks the delegated input listener")
	}
	css := p426ReadCSS(t)
	for _, sel := range []string{".mod-message:not([hidden])", ".mod-message textarea", ".mod-message__counter"} {
		if !strings.Contains(css, sel) {
			t.Errorf("moderate.css lacks %s", sel)
		}
	}
}

// TestModeratorCounterTooMany pins quick 261201-0nu: past 280 letters the
// moderator message counter reads "N too many" in the warning look, as the
// comment box since quick 261127-lp0 (TestComposerOverLimitColour).
func TestModeratorCounterTooMany(t *testing.T) {
	js := p426ReadJS(t)
	for _, want := range []string{"var MESSAGE_OVER_WORDS = ' too many';", "var MESSAGE_COUNTER_OVER = -1;"} {
		if !strings.Contains(js, want) {
			t.Errorf("moderate.js lacks %s", want)
		}
	}
	p426WantAll(t, "writeMessageCounter", jsFunctionBody(t, js, "writeMessageCounter(field)"),
		"'mod-message__counter mod-message__counter--over'", "MESSAGE_OVER_WORDS", "MESSAGE_COUNTER_OVER", "Pinalert.setText(field.counter")
	css := p426ReadCSS(t)
	head := ".mod-message__counter.mod-message__counter--over {"
	at := strings.Index(css, head)
	if at == -1 {
		t.Fatalf("moderate.css lacks %s", head)
	}
	end := strings.Index(css[at:], "}")
	rule := css[at : at+end]
	for _, decl := range []string{"color: var(--color-tone-bad);", "background: var(--color-bg);"} {
		if !strings.Contains(rule, decl) {
			t.Errorf("the over counter rule lacks %s", decl)
		}
	}
}

func TestKn7PrefixIsOneLiteral(t *testing.T) {
	read := func(p string) string {
		t.Helper()
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("reading %s: %v", p, err)
		}
		return string(b)
	}
	updates := read("static/js/updates.js")
	if n := strings.Count(updates, "'"+service.ModeratorMessagePrefix+"'"); n != 1 {
		t.Errorf("updates.js quotes the prefix %d times, want 1", n)
	}
	profile := read("templates/profile.html.tmpl")
	if !strings.Contains(profile, `<span class="urow__message">`+service.ModeratorMessagePrefix+`{{.ModeratorMessage}}</span>`) {
		t.Error("profile.html.tmpl does not mark the message with the server's prefix")
	}
	// Amended 2026-11-27 (owner, quick 261127-qub): a removed comment's why line
	// comes right before the message line, as text.
	p426InOrder(t, "profile.html.tmpl", profile, `{{if .Why}}<span class="urow__why">{{.Why}}</span>{{end}}`, `<span class="urow__message">`)
	box := read("templates/review_ask_box.html.tmpl")
	p426InOrder(t, "the review ask box", box, `id="review-ask-why"`, `<p class="review-ask__message" id="review-ask-message" hidden></p>`, `id="review-ask-form"`)
	p426WantNone(t, "renderAsk", jsFunctionBody(t, updates, "renderAsk(body)"), "innerHTML")
}

func TestKn7OwnerListNames(t *testing.T) {
	tmpl := p426ReadTemplate(t)
	for _, name := range []string{"Flagged reports", "Flagged by word check", "Flagged comments", "Review",
		"Not checked yet", "Removed", "Find a report", "Ratings"} {
		if n := p426CountTemplateText(tmpl, name); n != 2 {
			t.Errorf("%q appears %d times as text, want 2 (its menu row and its heading)", name, n)
		}
	}
	// Amended 2026-12-08 (owner: "i think removed comments should also be
	// placed in the removed section in the moderator and it should have a
	// dropdown for comments and reports"): the Removed part's Show select has
	// an option Comments. It is no list name, so that one option is taken out
	// before the old names are looked for, and only once.
	const removedOption = `<option value="comments">Comments</option>`
	if n := strings.Count(tmpl, removedOption); n != 1 {
		t.Errorf("the Removed select's Comments option occurs %d times, want 1", n)
	}
	withoutOption := strings.Replace(tmpl, removedOption, "", 1)
	for _, old := range []string{">Review asks", ">Text check not finished", ">Flagged by the check", ">Comments",
		"No review asks.", "No unfinished checks.", "No comments to review.", "No reports flagged by the check."} {
		if strings.Contains(withoutOption, old) {
			t.Errorf("the template still reads %q", old)
		}
	}
	for _, line := range []string{"No reports flagged by word check.", "No flagged comments.", "No asks to look again.", "No reports waiting for a check."} {
		if n := p426CountTemplateText(tmpl, line); n != 1 {
			t.Errorf("%q appears %d times, want 1", line, n)
		}
	}
}
