package web

// review_ask_buttons_contract_test.go pinned quick 261118-uoe (owner
// 2026-11-18, labels "not just clumped up together"): in the author's box for
// a removed report, Close and Ask for review stacked full width at every width.
//
// Amended 2026-11-20 (quick 261120-b4k, owner on the Phase 4 flag check: "maybe
// we should make the box bigger and instead of close maybe we should have a
// symbol"): the box takes the Settings window look of window.css. The Close
// button is gone; the X in the window head closes the box. Ask for review is
// the one button, in the window's action row (full width on the phone, its own
// width on the laptop). The box stays the native .logout-confirm dialog, so
// the page lock and the backdrop of auth.css still hold it; its size is set in
// updates.css only for this box. The Log out box and every other box built on
// .logout-confirm keep their row of equal buttons.

import (
	"regexp"
	"strings"
	"testing"
)

// uoeRuleBody returns the declarations of the one rule in css whose selector
// is exactly selector, and fails when there is not exactly one.
func uoeRuleBody(t *testing.T, file, css, selector string) string {
	t.Helper()
	re := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(selector) + ` \{([^}]*)\}`)
	found := re.FindAllStringSubmatch(css, -1)
	if len(found) != 1 {
		t.Fatalf("%s has %d rules for %q, want 1", file, len(found), selector)
	}
	return found[0][1]
}

// b4kIndentedRuleBody returns the declarations of the one rule written with
// two spaces of indent (inside a media block) whose selector is exactly
// selector, inside the given span of css.
func b4kIndentedRuleBody(t *testing.T, label, css, selector string) string {
	t.Helper()
	re := regexp.MustCompile(`(?m)^  ` + regexp.QuoteMeta(selector) + ` \{([^}]*)\}`)
	found := re.FindAllStringSubmatch(css, -1)
	if len(found) != 1 {
		t.Fatalf("%s has %d rules for %q, want 1", label, len(found), selector)
	}
	return found[0][1]
}

func b4kWantDecls(t *testing.T, label, body string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(body, want) {
			t.Errorf("%s lacks %q", label, want)
		}
	}
}

// TestReviewAskBoxIsAWindow: the head holds the title then the X, with the
// markup of the Settings windows; there is no Close button; the body holds the
// rest and ends with the one action row.
func TestReviewAskBoxIsAWindow(t *testing.T) {
	box := p421ReadTemplate(t, "review_ask_box.html.tmpl")
	markup := strings.SplitN(box, "*/}}", 2)[1]
	p421InOrder(t, "the box window", markup,
		`<dialog id="review-ask-box" class="logout-confirm review-ask" aria-labelledby="review-ask-title">`,
		`<div class="app-window__head">`,
		`<h2 class="app-window__title" data-removed="Removed" data-review="Under review" id="review-ask-title" tabindex="-1">Removed</h2>`,
		`<button type="button" class="app-window__close" id="review-ask-close" aria-label="Close"><span class="app-icon app-icon--x" aria-hidden="true"></span></button>`,
		`</div>`,
		`<div class="app-window__body review-ask__body">`,
		`id="review-ask-report" hidden>`,
		`<textarea id="review-ask-note"`,
		`id="review-ask-error"`,
		`<div class="app-window__actions review-ask__actions">`,
		`<button type="button" class="btn btn--primary" id="review-ask-send" hidden>Ask for review</button>`,
		`</div>`,
		`</div>`,
		`</dialog>`)
	if strings.Contains(markup, ">Close</button>") || strings.Contains(strings.ToLower(markup), ">close<") {
		t.Error("the box still holds a Close button; the X is the one way to close it")
	}
	if n := strings.Count(markup, "<button"); n != 2 {
		t.Errorf("the box holds %d buttons, want 2 (the X and Ask for review)", n)
	}
	if strings.Contains(markup, "logout-confirm__") {
		t.Error("the box still uses the Log out box's inner parts; it takes the window head and body")
	}
	// The X is the same control as the Settings windows' X. Amended 2026-12-08
	// (owner: "all these should open in a new page instead of pop ups"): the
	// Muted reports window is a page now, so the X is read from the Log out of
	// all devices window, which has the same control.
	settings := p421ReadTemplate(t, "settings.html.tmpl")
	if !strings.Contains(settings, `class="app-window__close" id="settings-logout-all-close" aria-label="Close"><span class="app-icon app-icon--x" aria-hidden="true"></span></button>`) {
		t.Error("the Settings Log out of all devices window no longer has the X this box copies")
	}

	// The size: full screen on the phone, centred 480 wide on the laptop, the
	// head in view and the body scrolling under it.
	css := stripCSSComments(p421ReadStatic(t, "css/updates.css"))
	phone := uoeRuleBody(t, "updates.css", css, ".logout-confirm.review-ask")
	b4kWantDecls(t, "the phone box", phone,
		"inset: 0;", "width: 100%;", "height: 100%;", "max-width: none;", "max-height: none;", "margin: 0;",
		"border: 0;", "overflow: hidden;")
	if strings.Contains(phone, "vh") {
		t.Error("the box sizes with a vh unit, which the iPhone toolbar covers")
	}
	b4kWantDecls(t, "the open box", uoeRuleBody(t, "updates.css", css, ".logout-confirm.review-ask[open]"),
		"display: flex;", "flex-direction: column;")
	if regexp.MustCompile(`(?m)^\.logout-confirm\.review-ask \{[^}]*display`).MatchString(css) {
		t.Error("the shut box sets display, so it would show while closed")
	}
	b4kWantDecls(t, "the box body", uoeRuleBody(t, "updates.css", css, ".review-ask__body"),
		"min-height: 0;", "overflow-y: auto;")
	b4kWantDecls(t, "the hidden action row", uoeRuleBody(t, "updates.css", css, ".review-ask__actions:has(> .btn[hidden])"),
		"display: none;")
	laptop := ""
	for _, span := range p408MediaSpans(css, "(min-width: 900px)") {
		if strings.Contains(css[span[1]:span[2]], ".logout-confirm.review-ask {") {
			laptop = css[span[1]:span[2]]
		}
	}
	if laptop == "" {
		t.Fatal("updates.css has no laptop size for the box")
	}
	b4kWantDecls(t, "the laptop box", b4kIndentedRuleBody(t, "the laptop block", laptop, ".logout-confirm.review-ask"),
		"width: min(480px, 92%);", "height: fit-content;", "max-height: 92%;", "margin: auto;",
		"border-radius: 12px;", "box-shadow: var(--shadow-window);")

	// The old stack rules and the title gap rule are gone, and updates.css still
	// has no unscoped rule for the shared button row.
	for _, gone := range []string{".review-ask .logout-confirm__actions", ".logout-confirm__title:has(+ .review-ask__report"} {
		if strings.Contains(css, gone) {
			t.Errorf("updates.css still holds %q", gone)
		}
	}
	for _, line := range strings.Split(css, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, ".logout-confirm__actions") || strings.HasPrefix(trimmed, ".logout-confirm {") {
			t.Errorf("updates.css has an unscoped rule for the shared box: %q", trimmed)
		}
	}

	// The other boxes keep the Log out box as it was: its size, the page lock,
	// the row and its equal halves.
	auth := p421ReadStatic(t, "css/auth.css")
	b4kWantDecls(t, "auth.css's shared box", uoeRuleBody(t, "auth.css", auth, ".logout-confirm"),
		"width: min(calc(100% - 2 * var(--space-md)), 360px);", "max-height: calc(100% - 2 * var(--space-md));")
	b4kWantDecls(t, "auth.css's page lock", uoeRuleBody(t, "auth.css", auth, "html:has(.logout-confirm[open])"), "overflow: hidden;")
	shared := uoeRuleBody(t, "auth.css", auth, ".logout-confirm__actions:not([hidden])")
	b4kWantDecls(t, "auth.css's shared button row", shared, "display: flex;", "flex-wrap: wrap;", "gap: var(--space-sm);")
	if strings.Contains(shared, "column") {
		t.Error("auth.css's shared button row stacks")
	}
	if !strings.Contains(uoeRuleBody(t, "auth.css", auth, ".logout-confirm__actions .btn"), "flex: 1 1 0;") {
		t.Error("auth.css's shared buttons are no longer equal halves")
	}

	// Every page that includes the box loads window.css once, before
	// updates.css, so the head, the X and the action row look the same there.
	for _, page := range []string{"index.html.tmpl", "profile.html.tmpl", "settings.html.tmpl", "alerts.html.tmpl", "person.html.tmpl"} {
		tmpl := p421ReadTemplate(t, page)
		if n := strings.Count(tmpl, "/static/css/window.css"); n != 1 {
			t.Errorf("%s links window.css %d times, want 1", page, n)
		}
		p421InOrder(t, page+" stylesheet order", tmpl,
			`/static/css/app-bar.css?v={{.AssetVersion}}`, `/static/css/window.css?v={{.AssetVersion}}`,
			`/static/css/updates.css?v={{.AssetVersion}}`, `/static/css/phone.css?v={{.AssetVersion}}`)
	}

	for _, path := range []string{
		"static/css/updates.css", "static/js/updates.js", "templates/review_ask_box.html.tmpl",
		"templates/alerts.html.tmpl", "templates/profile.html.tmpl", "updates_test.mjs",
		"review_ask_buttons_contract_test.go",
	} {
		text := rzReadRepo(t, path)
		for _, dash := range []string{string(rune(0x2013)), string(rune(0x2014))} {
			if strings.Contains(text, dash) {
				t.Errorf("%s holds a dash %q", path, dash)
			}
		}
	}
}
