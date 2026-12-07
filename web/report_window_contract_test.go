package web

import (
	"strings"
	"testing"
)

// Quick 261123-p5w (owner, Phase 9 check 1, 2026-11-23: "they should also open
// right?", "the comments section should beside the report like how instagram
// shows"): the contracts of the report window a profile row opens, the parts
// person_report_window_test.mjs cannot see in the script: the markup, the two
// arrangements in person.css and the comments the page loads.

// TestReportWindowMarkup pins the window in person.html.tmpl: the app's one
// window with a head that holds the title and the X and no Cancel, the report
// half with its parts in reading order and Show on map, and the comments mount
// inside the two host classes comments.css scopes its rules to. The Flag
// window, the comment Delete and Block boxes and the toast sit at the body
// level with it, and the page loads comments.css and the scripts comments.js
// needs, before person-reports.js.
func TestReportWindowMarkup(t *testing.T) {
	tmpl := p421ReadTemplate(t, "person.html.tmpl")
	at := strings.Index(tmpl, `<div class="app-window report-window" id="report-window" hidden>`)
	if at == -1 {
		t.Fatal("person.html.tmpl has no report window")
	}
	win := tmpl[at:]
	win = win[:strings.Index(win, `{{template "flag_dialog.html.tmpl" .}}`)]
	p421InOrder(t, "the report window", win,
		`role="dialog" aria-modal="true" aria-labelledby="report-window-title"`,
		`<h2 class="app-window__title report-window__title" id="report-window-title" tabindex="-1">Report</h2>`,
		`<button type="button" class="app-window__close" id="report-window-close" aria-label="Close">`,
		`<article class="report-window__report" id="report-window-report" aria-labelledby="report-window-words">`,
		`id="report-window-disc" aria-hidden="true"`,
		`id="report-window-chip"`,
		`id="report-window-words"`,
		`id="report-window-counts"`,
		`id="report-window-disputed" hidden`,
		`id="report-window-when"`,
		`id="report-window-area" hidden`,
		`<a class="btn report-window__map" id="report-window-map" href="/" hidden>Show on map</a>`,
		`<div class="report-window__comments leaflet-container"><div class="report-page" id="report-window-comments"></div></div>`,
	)
	for _, banned := range []string{">Cancel<", ">Done<", "innerHTML"} {
		if strings.Contains(win, banned) {
			t.Errorf("the report window holds %q; its one way out is the X (and Escape)", banned)
		}
	}
	p421InOrder(t, "the boxes the comments use, after the window", tmpl,
		`id="report-window"`,
		`{{template "flag_dialog.html.tmpl" .}}`,
		`{{template "comment_delete_confirm"}}`,
		`{{template "comment_block_confirm"}}`,
		`<div id="toast" role="status" aria-live="polite" hidden></div>`,
	)
	p421InOrder(t, "the stylesheets", tmpl,
		`/static/css/chrome.css`, `/static/css/modal.css`, `/static/css/comments.css`, `/static/css/window.css`, `/static/css/phone.css`, `/static/css/person.css`)
	p421InOrder(t, "the scripts", tmpl,
		`/static/js/app.js`, `/static/js/comments.js`, `/static/js/flag.js`, `/static/js/position.js`, `/static/js/person-reports.js`)
}

// TestReportWindowArrangements pins the two arrangements in person.css: on a
// phone one column that scrolls as a whole, the report on top and the comments
// under it, the box sticking to the bottom; from 900px a window at most 1040px
// wide and 90% tall, two columns with a hairline between, each scrolling on
// its own, the Comments head at the top of its column and the box at the
// bottom.
func TestReportWindowArrangements(t *testing.T) {
	rules := commentRules(t, "static/css/person.css")
	p16MustDecl(t, ".report-window", p16Rule(t, rules, "", ".report-window"), map[string]string{"--app-window-width": "1040px"})
	p16MustDecl(t, "phone main", p16Rule(t, rules, "", ".report-window__main"), map[string]string{
		"display": "flex", "flex-direction": "column", "overflow-y": "auto", "min-height": "0",
	})
	p16MustDecl(t, "phone comments", p16Rule(t, rules, "", ".report-window__comments"), map[string]string{
		"display": "flex", "flex-direction": "column", "flex": "1 0 auto",
	})
	box := ".report-window .leaflet-container .report-page .comments .composer:not([hidden])"
	p16MustDecl(t, "phone box", p16Rule(t, rules, "", box), map[string]string{"position": "sticky", "bottom": "0", "background": "var(--color-bg)"})

	const laptop = "min-width: 900px"
	p16MustDecl(t, "laptop panel", p16Rule(t, rules, laptop, ".report-window .app-window__panel"), map[string]string{
		"height": "min(720px, 90%)", "max-height": "90%",
	})
	main := p16Rule(t, rules, laptop, ".report-window__main")
	p16MustDecl(t, "laptop main", main, map[string]string{"display": "grid", "overflow": "hidden"})
	if cols := strings.Fields(strings.NewReplacer(", ", ",").Replace(main.Decls["grid-template-columns"])); len(cols) != 2 {
		t.Errorf("the laptop window has %d columns (%q), want 2: the report and its comments side by side", len(cols), main.Decls["grid-template-columns"])
	}
	p16MustDecl(t, "laptop report", p16Rule(t, rules, laptop, ".report-window__report"), map[string]string{"overflow-y": "auto", "border-bottom": "0"})
	p16MustDecl(t, "laptop comments", p16Rule(t, rules, laptop, ".report-window__comments"), map[string]string{
		"overflow-y": "auto", "border-left": "1px solid var(--color-border)",
	})
	p16MustDecl(t, "laptop head", p16Rule(t, rules, laptop, ".report-window .leaflet-container .report-page .comments .comments__heading"), map[string]string{
		"position": "sticky", "top": "0", "background": "var(--color-bg)",
	})
	// The window's own rules never use a fixed position, which iPhone Safari
	// clips inside a scroller.
	for _, r := range rules {
		if strings.Contains(r.Head, "report-window") && r.Decls["position"] == "fixed" {
			t.Errorf("%q is position fixed; the window pins with sticky inside its own scroller", r.Head)
		}
	}
}

// TestCommentMenuLook pins the More menu of a comment in comments.css: the
// More button is a 44px control at the end of the line under the words, its
// menu hangs from it on the page colour and opens above when there is no room
// below, and the thumbs up sits in its own column at the right end.
func TestCommentMenuLook(t *testing.T) {
	rules := commentRules(t, "static/css/comments.css")
	const c = ".leaflet-container .report-page .comments "
	p16MustDecl(t, "the row", p16Rule(t, rules, "", c+".comment__row:not([hidden])"), map[string]string{
		"grid-template-columns": "var(--comment-disc) minmax(0, 1fr) auto",
	})
	// Amended 2026-12-07 (owner: "i think we should make how comments look
	// better"): the thumbs up sits beside the name line, not mid height.
	p16MustDecl(t, "the side", p16Rule(t, rules, "", c+".comment__side:not([hidden])"), map[string]string{
		"min-width": "var(--touch-target-min)", "align-self": "start",
	})
	// Amended 2026-12-07 (owner: "this is not aligned properly"): More sits
	// right after Reply, not at the far right of the line.
	p16MustDecl(t, "the More wrap", p16Rule(t, rules, "", c+".comment__more-wrap:not([hidden])"), map[string]string{
		"position": "relative", "margin-left": "0",
	})
	p16MustDecl(t, "the menu", p16Rule(t, rules, "", c+".comment__menu:not([hidden])"), map[string]string{
		"position": "absolute", "top": "100%", "right": "0", "background": "var(--color-bg)",
	})
	p16MustDecl(t, "the menu above", p16Rule(t, rules, "", c+".comment__menu[data-above]:not([hidden])"), map[string]string{
		"top": "auto", "bottom": "100%",
	})
	if !strings.Contains(p16ReadStatic(t, "static/css/comments.css"), `mask-image: url("/static/icons/ellipsis.svg");`) {
		t.Error("the More button does not draw the shipped ellipsis icon")
	}
	// The phone report page draws the same arrangement: the phone line order
	// that put the time beside the username is gone.
	for _, r := range commentRules(t, "static/css/phone.css") {
		if strings.Contains(r.Head, "comment__time--head") || (strings.Contains(r.Head, ".comment__head") && r.Decls["display"] != "") {
			t.Errorf("phone.css still rearranges a comment's lines: %q", r.Head)
		}
	}
}
