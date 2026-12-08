package web

// check_mark_contract_test.go pins the words and the wiring of quick
// 261118-saj (owner, 2026-11-18): flags from three places on a Critical report
// add the Being checked mark instead of hiding it. The behaviour of the mark
// is in check_mark_test.mjs; this file holds the copy, the Policy sentence,
// the places the mark is drawn and the stylesheet rules.
//
// Amended 2026-12-08 (owner, of the flag beside the Critical tag: "keep the
// wording only"): the mark is the words "Being checked" written on the card
// and the profile row, in place of the flag whose line opened on hover or a
// tap. Nothing opens, so there is no button, tooltip, Escape level or outside
// press listener for it.

import (
	"io/fs"
	"strings"
	"testing"
)

func cmRead(t *testing.T, fsys fs.FS, name string) string {
	t.Helper()
	raw, err := fs.ReadFile(fsys, name)
	if err != nil {
		t.Fatalf("reading %s: %v", name, err)
	}
	return string(raw)
}

// TestCheckMarkContract pins the mark's words and where it is drawn.
func TestCheckMarkContract(t *testing.T) {
	trust := cmRead(t, StaticFS, "static/js/trust.js")
	// The words, written once by textContent, and nothing else said.
	for _, want := range []string{"var CHECK_WORDS = 'Being checked';", "Pinalert.setText(el, CHECK_WORDS)",
		"el.className = 'check-mark';", "report.being_checked === true"} {
		if !strings.Contains(trust, want) {
			t.Errorf("trust.js lacks %q", want)
		}
	}
	if n := strings.Count(trust, "'Being checked"); n != 1 {
		t.Errorf("trust.js writes the Being checked words %d times, want once", n)
	}
	for _, gone := range []string{"CHECK_NAME", "check-mark__button", "check-mark__tip", "check-mark__glyph", "closeCheckLine", "showCheckLine", "onCheckOutside"} {
		if strings.Contains(trust, gone) {
			t.Errorf("trust.js still has %q of the old flag", gone)
		}
	}
	// Every surface that draws the severity tag of a report a reader sees
	// draws the mark right after it and refreshes it with the tag.
	for _, file := range []string{"static/js/feed.js", "static/js/map.js", "static/js/low.js"} {
		src := cmRead(t, StaticFS, file)
		if strings.Count(src, "PinalertTrust.createCheckMark()") != 1 || strings.Count(src, "PinalertTrust.updateCheckMark(") != 1 {
			t.Errorf("%s does not build and refresh the mark exactly once", file)
		}
		create := strings.Index(src, "PinalertTrust.createSeverityLabel()")
		mark := strings.Index(src, "PinalertTrust.createCheckMark()")
		if create < 0 || mark < create {
			t.Errorf("%s builds the mark before the severity tag", file)
		}
		update := strings.Index(src, "PinalertTrust.updateSeverityLabel(")
		refresh := strings.Index(src, "PinalertTrust.updateCheckMark(")
		if update < 0 || refresh < update {
			t.Errorf("%s refreshes the mark before the severity tag", file)
		}
	}
	// The moderator's tag.
	mod := cmRead(t, StaticFS, "static/js/moderate.js")
	for _, want := range []string{"var STILL_SHOWING_WORD = 'Still showing';", "report.being_checked === true"} {
		if !strings.Contains(mod, want) {
			t.Errorf("moderate.js lacks %q", want)
		}
	}
	// The stylesheet: the words at the label size, never broken across lines,
	// and no flag; the feed row's dot moved from the tag to the mark so the
	// two read as one part.
	css := cmRead(t, StaticFS, "static/css/trust.css")
	rules := p16ParseCSS("static/css/trust.css", css)
	found := false
	for _, r := range rules {
		if r.Media == "" && r.Head == ".check-mark:not([hidden])" {
			found = true
			// Amended 2026-12-08 (owner: "add being checked like how critical
			// is looking"): the severity tag's shape and size, grey.
			for prop, want := range map[string]string{"font-size": "var(--font-size-label)", "font-weight": "var(--font-weight-semibold)", "white-space": "nowrap", "color": "var(--color-text)",
				"min-height": "24px", "border-radius": "12px", "padding": "0 var(--space-sm)", "background": "var(--color-surface)"} {
				if r.Decls[prop] != want {
					t.Errorf("trust.css .check-mark %s = %q, want %q", prop, r.Decls[prop], want)
				}
			}
		}
	}
	if !found {
		t.Error("trust.css has no .check-mark:not([hidden]) rule")
	}
	if strings.Contains(css, "check-mark__") {
		t.Error("trust.css still styles a part of the old flag")
	}
	feed := cmRead(t, StaticFS, "static/css/feed.css")
	if strings.Contains(feed, ".check-mark:not([hidden])::after") {
		t.Error("feed.css still puts a dot after the words, which a wrap leaves at a line end")
	}
	for _, want := range []string{"#report-list .report-row .severity-label:not([hidden]):has(+ .check-mark:not([hidden]))::after",
		"#report-list .report-row .report-row__body:has(> .check-mark:not([hidden]))::after"} {
		if !strings.Contains(feed, want) {
			t.Errorf("feed.css lacks %q", want)
		}
	}
	// The profile's live row: the mark sits in the label line inside the row's
	// one control, never a second control. Amended 2026-11-23 (quick
	// 261123-p5w, owner, Phase 9 check 1): the row is a button that opens the
	// report window, and the label line is the short counts line in its own
	// span; the mark still follows it once. Amended 2026-12-08: the words alone.
	person := cmRead(t, TemplatesFS, "templates/person.html.tmpl")
	const personMark = `<span class="person-report__label"><span class="person-report__counts">{{.LabelLine}}</span>{{if .BeingChecked}} <span class="person-report__check">Being checked</span>{{end}}</span>`
	if strings.Count(person, personMark) != 1 {
		t.Error("person.html.tmpl does not draw the mark once in the live row's label line")
	}
	if strings.Contains(person, `class="person-report__check"><button`) || strings.Contains(person, `data-check-mark><button`) {
		t.Error("the profile row's mark must not be a button inside the row")
	}
	personCSS := cmRead(t, StaticFS, "static/css/person.css")
	if !strings.Contains(personCSS, ".person-report__check {") || strings.Contains(personCSS, "person-report__check-") {
		t.Error("person.css must style the profile row's words and nothing of the old flag")
	}
	personJS := cmRead(t, StaticFS, "static/js/person-reports.js")
	for _, gone := range []string{"data-check-mark", "wireCheckMarks", "person-report__check"} {
		if strings.Contains(personJS, gone) {
			t.Errorf("person-reports.js still has %q of the old flag", gone)
		}
	}

	low := cmRead(t, StaticFS, "static/css/low.css")
	if strings.Count(low, ".report-row--low .report-row__body > .check-mark:not([hidden])") != 2 {
		t.Error("low.css does not place the mark on the laptop and the phone card")
	}
}

// TestCheckMarkPolicyAndNoDashes pins the one amended Policy sentence and
// that none of the new words carry an em or en dash.
func TestCheckMarkPolicyAndNoDashes(t *testing.T) {
	policy := cmRead(t, TemplatesFS, "templates/legal_body.html.tmpl")
	const sentence = "A Critical report flagged this way stays visible, marked as being checked, and sends no alerts until a moderator looks."
	if n := strings.Count(policy, sentence); n != 1 {
		t.Errorf("the Policy holds the Being checked sentence %d times, want 1", n)
	}
	if !strings.Contains(policy, "it is hidden until a moderator keeps or removes it. "+sentence+" Its author is told in the bell") {
		t.Error("the Being checked sentence is not right after the hide sentence of the moderation part")
	}
	// Older lines of these files are not this task's; the new code is checked
	// whole where it is one block, and line by line where it is spread out.
	const dashes = "—–"
	trust := cmRead(t, StaticFS, "static/js/trust.js")
	start := strings.Index(trust, "---- The Being checked words")
	end := strings.Index(trust, "The one capture phase key listener for the whole page")
	if start < 0 || end < start {
		t.Fatal("trust.js lacks the Being checked section")
	}
	blocks := map[string]string{
		"trust.js mark section": trust[start:end],
		"flag.svg":              cmRead(t, StaticFS, "static/icons/flag.svg"),
	}
	for _, css := range []string{"static/css/trust.css", "static/css/feed.css"} {
		src := cmRead(t, StaticFS, css)
		at := strings.Index(src, "261118-saj")
		if at < 0 {
			t.Fatalf("%s lacks the Being checked block", css)
		}
		blocks[css+" mark block"] = src[at:]
	}
	for name, block := range blocks {
		if strings.ContainsAny(block, dashes) {
			t.Errorf("%s carries an em or en dash", name)
		}
	}
	marks := []string{"261118-saj", "check-mark", "CheckMark", "Being checked", "being checked", "Still showing", "STILL_SHOWING", "being_checked"}
	for _, f := range []struct {
		fsys fs.FS
		name string
	}{
		{TemplatesFS, "templates/legal_body.html.tmpl"}, {TemplatesFS, "templates/moderate.html.tmpl"},
		{StaticFS, "static/js/moderate.js"}, {StaticFS, "static/js/feed.js"}, {StaticFS, "static/js/map.js"},
		{StaticFS, "static/js/low.js"}, {StaticFS, "static/css/low.css"},
		{TemplatesFS, "templates/person.html.tmpl"}, {StaticFS, "static/css/person.css"},
		{StaticFS, "static/js/person-reports.js"},
	} {
		for i, line := range strings.Split(cmRead(t, f.fsys, f.name), "\n") {
			for _, m := range marks {
				if strings.Contains(line, m) && strings.ContainsAny(line, dashes) {
					t.Errorf("%s line %d carries an em or en dash", f.name, i+1)
					break
				}
			}
		}
	}
}
