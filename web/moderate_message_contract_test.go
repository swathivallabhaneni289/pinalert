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
	if n := strings.Count(tmpl, label); n != 1 {
		t.Errorf("the label appears %d times in the template, want 1 (the box)", n)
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
	field := jsFunctionBody(t, js, "buildMessageField(idBase)")
	p426WantAll(t, "buildMessageField", field, "Pinalert.setText(label, MESSAGE_LABEL)", "'data-mod-message'",
		"'rows', '3'", "'autocomplete', 'off'", "'autocapitalize', 'sentences'", "'role', 'status'")
	p426WantNone(t, "buildMessageField", field, "placeholder", "maxlength", "innerHTML")
	for _, f := range []string{"writeMessageCounter(field)", "messageLeft(words)", "onRootInput(evt)", "messageErrorOf(res)",
		"withMessage(payload, entry)", "messageRefused(entry, action, words, inBox)", "sendFailed(entry, action, words, inBox)",
		"setRemoveBoxBusy(entry)", "showRemoveBoxError(words, target)", "cancelRemoveConfirm()"} {
		p426WantNone(t, f, jsFunctionBody(t, js, f), "innerHTML", "textContent", "insertAdjacentHTML")
	}
	p426WantAll(t, "messageLeft", jsFunctionBody(t, js, "messageLeft(words)"), "Array.from(")
	// The field is built before entry.actions in each builder.
	for _, b := range []string{"buildRow(report, listKey, lists, opts)", "buildAnswerParts(entry, report, list)", "buildCommentRow(item)"} {
		p426InOrder(t, b, jsFunctionBody(t, js, b), "buildMessageField(", "entry.actions = actions")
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
	for _, name := range []string{"Flagged by people", "Flagged by word check", "Flagged comments", "Asked to look again",
		"Not checked yet", "Removed", "Find a report", "Ratings"} {
		if n := p426CountTemplateText(tmpl, name); n != 2 {
			t.Errorf("%q appears %d times as text, want 2 (its menu row and its heading)", name, n)
		}
	}
	for _, old := range []string{">Review asks", ">Text check not finished", ">Flagged by the check", ">Comments",
		"No review asks.", "No unfinished checks.", "No comments to review.", "No reports flagged by the check."} {
		if strings.Contains(tmpl, old) {
			t.Errorf("the template still reads %q", old)
		}
	}
	for _, line := range []string{"No reports flagged by word check.", "No flagged comments.", "No asks to look again.", "No reports waiting for a check."} {
		if n := p426CountTemplateText(tmpl, line); n != 1 {
			t.Errorf("%q appears %d times, want 1", line, n)
		}
	}
}
