package web

// demo_steps_contract_test.go pins the Demo's step line (quick 261126-x3r,
// owner 2026-11-26: "the demo should guide us on what to do"): one line under
// the Demo strip on the Demo's Nearby page only, a polite live region with a
// 44px Hide steps X, the four lines word for word, every word written as text,
// quiet token styles with a forced colours rule, no long dash, and the Demo
// strip's own words unchanged.

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// dsStepLines are the four lines of the step line, word for word.
var dsStepLines = []string{
	"Step 1 of 3: Post a practice report",
	"Step 2 of 3: Watch people nearby confirm it",
	"Step 3 of 3: Confirm or dispute a report near you",
	// Amended 2026-12-09: the closing line the owner asked for (was "That's it.
	// Look around, or exit the demo.").
	"You're ready to help. Create your account and share only what you see.",
}

// TestDemoStepsOnlyOnDemoNearby: among all templates only demo.html.tmpl holds
// the step line, and there it sits between the Demo strip and the top bar.
func TestDemoStepsOnlyOnDemoNearby(t *testing.T) {
	entries, err := fs.ReadDir(TemplatesFS, "templates")
	if err != nil {
		t.Fatalf("reading the templates: %v", err)
	}
	seen := 0
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		text := p13ReadTemplate(t, e.Name())
		if !strings.Contains(text, "demo-steps") {
			continue
		}
		if e.Name() != "demo.html.tmpl" {
			t.Errorf("%s holds demo-steps; only the Demo's Nearby page (demo.html.tmpl) draws the step line", e.Name())
		}
		seen++
	}
	if seen != 1 {
		t.Errorf("%d templates hold demo-steps, want exactly demo.html.tmpl", seen)
	}
	for _, name := range []string{"index.html.tmpl", "low.html.tmpl", "demo_strip.html.tmpl", "demo_activity.html.tmpl", "demo_alerts.html.tmpl"} {
		p13MustNotContain(t, name, p13ReadTemplate(t, name), "demo-steps", "Step 1 of 3")
	}

	page := p13ReadTemplate(t, "demo.html.tmpl")
	if n := strings.Count(page, `id="demo-steps"`); n != 1 {
		t.Errorf("demo.html.tmpl holds id=\"demo-steps\" %d times, want 1", n)
	}
	p13Ordered(t, page, "demo page", `{{template "demo_strip" .}}`, `id="demo-steps"`, `<div class="top-chrome">`)
}

// TestDemoStepsMarkup pins the line's parts: the polite live region holding
// Step 1 and only the text, and the X with its spoken name and the house icon.
func TestDemoStepsMarkup(t *testing.T) {
	page := p13ReadTemplate(t, "demo.html.tmpl")
	box := dm13OpenTag(t, page, `id="demo-steps"`)
	p13MustContain(t, "#demo-steps", box, `class="demo-steps"`, `{{if .StepsHidden}} hidden{{end}}`)

	text := dm13OpenTag(t, page, `id="demo-steps-text"`)
	p13MustContain(t, "#demo-steps-text", text, `role="status"`, `aria-live="polite"`)
	at := strings.Index(page, text) + len(text)
	if got := page[at : at+strings.Index(page[at:], "</p>")]; got != dsStepLines[0] {
		t.Errorf("#demo-steps-text says %q, want %q", got, dsStepLines[0])
	}

	hide := dm13OpenTag(t, page, `id="demo-steps-hide"`)
	p13MustContain(t, "#demo-steps-hide", hide, `<button`, `type="button"`, `aria-label="Hide steps"`)
	at = strings.Index(page, hide) + len(hide)
	inner := page[at : at+strings.Index(page[at:], "</button>")]
	p13MustContain(t, "#demo-steps-hide icon", inner, "app-icon--x", `aria-hidden="true"`)
}

// TestDemoStepsScript pins demo.js: the four lines, text only writes, no
// browser storage, and no listener on the refresh event (it fires after Mark
// resolved too, which is not a vote). Amended 2026-12-09 (quick 261208-wsz plan
// 03): demo.js may DISPATCH pinalert:updates-refresh, once, when the confirmed
// step is first seen, so the bell reads the world's one Now confirmed row at
// once. It still never listens for it.
func TestDemoStepsScript(t *testing.T) {
	src := p13ReadStatic(t, "static/js/demo.js")
	for _, line := range dsStepLines {
		if !strings.Contains(src, line) {
			t.Errorf("demo.js lacks the step line %q", line)
		}
	}
	p13MustContain(t, "demo.js", src, `"You're ready to help. Create your account and share only what you see."`, "setText(", "textContent",
		"is_own_report", "confirmed_by_people", "your_vote", "steps=off")
	code := dm13Code(src)
	p13MustNotContain(t, "demo.js code", code, "innerHTML", "outerHTML", "insertAdjacentHTML", "document.write",
		"localStorage", "sessionStorage", "indexedDB", "document.cookie",
		`addEventListener('pinalert:updates-refresh'`)
	p13MustContain(t, "demo.js code", code, `document.dispatchEvent(new CustomEvent('pinalert:updates-refresh'))`)
}

// TestDemoStepsStyles pins demo.css: the 44px row and X, the modest corner, a
// forced colours rule, and no hex colour in the new rules.
func TestDemoStepsStyles(t *testing.T) {
	css := p13ReadStatic(t, "static/css/demo.css")
	row := dm13Rule(t, css, ".demo-steps:not([hidden]) {")
	p13MustContain(t, ".demo-steps:not([hidden])", row, "display: flex", "min-height: var(--touch-target-min)")

	x := dm13Rule(t, css, ".demo-steps__hide {")
	p13MustContain(t, ".demo-steps__hide", x, "width: var(--touch-target-min)", "height: var(--touch-target-min)", "border-radius: 8px")

	hex := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b`)
	forced := false
	for _, rule := range p16ParseCSS("static/css/demo.css", css) {
		if !strings.Contains(rule.Head, ".demo-steps") {
			continue
		}
		for prop, value := range rule.Decls {
			if hex.MatchString(value) {
				t.Errorf("demo.css %q { %s: %s }: tokens only, no hex colour", rule.Head, prop, value)
			}
		}
		if strings.Contains(rule.Media, "forced-colors: active") && strings.TrimSpace(rule.Head) == ".demo-steps" {
			forced = true
		}
	}
	if !forced {
		t.Errorf("demo.css has no forced colours rule for .demo-steps")
	}
}

// TestDemoStepsNoLongDash keeps the em and en dash out of the three files.
func TestDemoStepsNoLongDash(t *testing.T) {
	files := map[string]string{
		"demo.js":        p13ReadStatic(t, "static/js/demo.js"),
		"demo.css":       p13ReadStatic(t, "static/css/demo.css"),
		"demo.html.tmpl": p13ReadTemplate(t, "demo.html.tmpl"),
	}
	for name, text := range files {
		if strings.ContainsAny(text, "\u2014\u2013") {
			t.Errorf("%s holds a long dash", name)
		}
	}
}

// TestDemoStepsStripUnchanged keeps the Demo strip's own words as they were:
// the safety words and Exit demo, and no step words in it.
func TestDemoStepsStripUnchanged(t *testing.T) {
	strip := p13ReadTemplate(t, "demo_strip.html.tmpl")
	p13MustContain(t, "demo strip", strip, "Demo. Nothing here is real.", ">Exit demo</a>")
	p13MustNotContain(t, "demo strip", strip, "Step", "demo-steps")
}
