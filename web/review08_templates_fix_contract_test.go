package web

import (
	"os"
	"strings"
	"testing"
)

// Phase 8 code review, templates part (08-REVIEW-templates.md): the pins
// added by the fix round, one test or more per finding.

// TestCommentsHeadingNoRing (WR-T03): after a keyboard Delete, focus moves to
// the Comments heading (tabindex -1, never a Tab stop), and UI-SPEC 7d says it
// draws no ring. Without the rule, :focus-visible draws one.
func TestCommentsHeadingNoRing(t *testing.T) {
	head := ".leaflet-container .report-page .comments .comments__heading:focus"
	r := p16Rule(t, commentRules(t, "static/css/comments.css"), "", head)
	p16MustDecl(t, head, r, map[string]string{"outline": "none"})
}

// TestSharePageNamesItsIcon (WR-T02): the public page names the app icon in
// its head like every other page. With no icon link a browser asks for
// /favicon.ico, a path that is not in the session skip set, and that answer
// would set a cookie the page promises not to set. /icons/app.svg skips it.
func TestSharePageNamesItsIcon(t *testing.T) {
	page := p13ReadTemplate(t, "share_status.html.tmpl")
	head := page
	if i := strings.Index(page, "</head>"); i >= 0 {
		head = page[:i]
	}
	r08tMust(t, "share_status.html.tmpl head", head, `<link rel="icon" href="/icons/app.svg" type="image/svg+xml">`)
}

// TestTrustModelSharingRemovedReport (WR-T06): the public page answers a
// removed report with "This report was removed" (D-06), so TRUST-MODEL's
// Sharing section must not say a removed report answers like an unknown one.
func TestTrustModelSharingRemovedReport(t *testing.T) {
	doc := r08tReadRepo(t, "../docs/TRUST-MODEL.md")
	if strings.Contains(doc, "held, removed or too old report answers like an unknown one") {
		t.Errorf("TRUST-MODEL.md says a removed report answers like an unknown one; it says it was removed")
	}
	r08tMust(t, "TRUST-MODEL.md", doc,
		"token for a held or too old report answers like an unknown one",
		"a removed one says it was removed (D-06)")
}

// TestPolicyCommentCheckKeptForEvery (WR-T04): every checked comment keeps
// the check's verdict, its scores and the model with it, clear or borderline,
// so the Policy must not say only a borderline one does.
//
// Amended 2026-10-29 by review fix round 2 (SK-07): a comment keeps a check
// result only when the check finished on it (comments.go writes the verdict
// only then; with no screener, or a held comment a moderator settled, nothing
// is kept), so the Policy must not say every comment keeps one.
func TestPolicyCommentCheckKeptForEvery(t *testing.T) {
	keeps := r71tPolicySection(t, "What Pinalert keeps")
	if strings.Contains(keeps, "for a borderline one the check") {
		t.Errorf("the Policy says only a borderline comment keeps its check result")
	}
	if strings.Contains(keeps, "For every comment the check's result") {
		t.Errorf("the Policy says every comment keeps a check result; only one the check finished on does")
	}
	r08tMust(t, "the Policy's keeps list", keeps,
		"A comment is checked by the same service as a report. When the check finishes on a comment, its result, its scores and which model gave them are kept with the comment.")
}

// TestPolicyAndReadmeSharedPageFields (WR-T05): the public page also shows
// the severity, the confirmation count in its sentence and, for a Critical
// report with a pick, what is happening. The Policy and SETUP.md say so.
//
// Amended 2026-12-09 (owner, quick 261210-009): the setup text moved to SETUP.md, so this points there.
func TestPolicyAndReadmeSharedPageFields(t *testing.T) {
	keeps := r71tPolicySection(t, "What Pinalert keeps")
	if strings.Contains(keeps, "only the report's kind, a rough area, its state in one short sentence and when") {
		t.Errorf("the Policy's share line still leaves out the severity, the count and the pick")
	}
	// Amended 2026-11-27 (owner, quick 261127-sji): the page now shows the
	// reporter's words, so the Policy's share line, SETUP.md and the template
	// pin say so; the link preview still carries none of them.
	if strings.Contains(keeps, "can see only the report's kind and severity, a rough area, what is happening for a Critical report") {
		t.Errorf("the Policy's share line still leaves out the reporter's words")
	}
	r08tMust(t, "the Policy's share line", keeps,
		"Anyone with the link can see only the report's kind and severity, a rough area, the reporter's words, what is happening for a Critical report, its state and how many people confirmed it in one short sentence, and when.")
	setup := strings.Join(strings.Fields(r08tReadRepo(t, "../SETUP.md")), " ")
	r08tMust(t, "SETUP.md", setup,
		"The public page shows only the category and severity, a rough area, the reporter's words, what is happening for a Critical report, whether it is still active, disputed, resolved or ended with how many people confirmed it, and when.",
		"none of the reporter's words")
	// The page itself still shows those three, and now the words, so the
	// sentences stay true.
	page := p13ReadTemplate(t, "share_status.html.tmpl")
	r08tMust(t, "share_status.html.tmpl", page, "{{.SeverityWord}}", "{{.Happening}}", "{{.Sentence}}", "{{.Words}}")
}

// TestPanelComposerPinnedToPanelBottom (WR-T01): D-02, sketch 008 and UI-SPEC
// 2b pin the laptop box to the bottom of the comments whatever the scroll.
//
// Amended 2026-11-28 (owner, quick 261128-0cw: "i wish the comments open on
// the side"): the comments open in a column beside the panel, and the box is
// pinned at the column's foot. The column's section is a flex column and its
// one scroller, so a sticky box with margin-top auto sits at the foot and
// stays there whatever the scroll (its parent is the scroller itself, which
// is always on screen). The panel content keeps no padding reserve for the
// box any more: the box is no longer over the panel.
func TestPanelComposerPinnedToPanelBottom(t *testing.T) {
	const media = "min-width: 900px"
	const pane = "html[data-report-panel] .leaflet-container .leaflet-detail-pane"
	const column = pane + " .report-comments .report-page .comments"
	rules := commentRules(t, "static/css/report-panel.css")
	popup := p16Rule(t, rules, media, pane+" .leaflet-popup")
	box := p16Rule(t, rules, media, column+" .composer:not([hidden])")
	scroller := p16Rule(t, rules, media, column+":not([hidden])")

	// A sticky composer appears only where its parent is the scroller: the
	// profile's report window (quick 261123-p5w, .comments and its host are
	// display contents there) and the laptop column (this pin). The phone
	// sheet is pinned in phone_layout_contract_test.go.
	const windowBox = ".report-window .leaflet-container .report-page .comments .composer:not([hidden])"
	for _, r := range p16AllCSS(t) {
		if strings.Contains(r.Head, "composer") && r.Decls["position"] == "sticky" {
			if r.File == "static/css/person.css" && r.Head == windowBox {
				continue
			}
			if r.File == "static/css/report-panel.css" && r.Head == column+" .composer:not([hidden])" {
				continue
			}
			if r.File == "static/css/phone.css" && strings.Contains(r.Head, ".report-comments") {
				continue
			}
			t.Errorf("%s: %q is sticky outside a scroller that holds it", r.File, r.Head)
		}
		if strings.Contains(r.Head, "composer") && r.Decls["position"] == "fixed" {
			t.Errorf("%s: %q is fixed; the box is pinned inside its own column or sheet", r.File, r.Head)
		}
	}
	personRules := commentRules(t, "static/css/person.css")
	contents := p16Rule(t, personRules, "", ".report-window__comments > .report-page, .report-window .leaflet-container .report-page .comments:not([hidden])")
	if contents.Decls["display"] != "contents" {
		t.Errorf("person.css: the window's comments host and root are display %q, want contents so the sticky box holds", contents.Decls["display"])
	}
	p16MustDecl(t, "the column box", box, map[string]string{
		"position": "sticky", "bottom": "0", "margin": "auto 0 0", "left": "auto", "width": "auto",
	})
	p16MustDecl(t, "the column scroller", scroller, map[string]string{
		"display": "flex", "flex-direction": "column", "overflow-y": "auto", "min-height": "0",
	})
	// The popup is fixed with no transform (map.js clears Leaflet's), so the
	// fixed column beside it is never trapped by it.
	if popup.Decls["position"] != "fixed" || popup.Decls["transform"] != "" {
		t.Errorf("the panel popup is position %q transform %q", popup.Decls["position"], popup.Decls["transform"])
	}
	// No reserve for a box over the panel is left behind.
	for _, r := range rules {
		if strings.Contains(r.Head, ":has(.composer") || r.Decls["--panel-composer-height"] != "" {
			t.Errorf("report-panel.css still keeps a reserve for the box: %q", r.Head)
		}
	}
}

// TestShareButtonsSideBySideAt320 (IN-T03): UI-SPEC 5a says the phone stacks
// nothing, so WhatsApp and Copy link share one row at 320 wide. Each button
// is half the 288px row less half the 8px gap, and it never shrinks below its
// words (min-width max-content). The widest words, Link copied, measured 91px
// at body size in Chromium and WebKit; with the 20px glyph, the 8px gap, the
// 1px .btn border on each side and the side padding they must fit in 140px.
func TestShareButtonsSideBySideAt320(t *testing.T) {
	const row, gap, glyph, border, words = 288, 8, 20, 1, 91
	rules := commentRules(t, "static/css/share.css")
	btn := p16Rule(t, rules, "", ".share-window__whatsapp:not([hidden]), .share-window__copy:not([hidden])")
	if btn.Decls["min-width"] != "max-content" {
		t.Fatalf("the Share buttons min-width is %q; the sum below assumes max-content", btn.Decls["min-width"])
	}
	tokens := map[string]int{"var(--space-xs)": 4, "var(--space-sm)": 8, "var(--space-12)": 12, "var(--space-md)": 16, "var(--space-lg)": 24}
	side := -1
	for _, prop := range []string{"padding-left", "padding-right"} {
		v, ok := tokens[btn.Decls[prop]]
		if !ok {
			t.Fatalf("the Share buttons %s is %q, want a space token (else .btn's 24px sides apply)", prop, btn.Decls[prop])
		}
		if v > side {
			side = v
		}
	}
	need := 2*side + 2*border + glyph + gap + words
	if half := (row - gap) / 2; need > half {
		t.Errorf("Copy link needs %dpx at 320 wide but has %dpx, so the two buttons stack", need, half)
	}
	if btn.Decls["min-height"] != "var(--touch-target-min)" {
		t.Errorf("the Share buttons lost their 44px height")
	}
}

// r08tMutedOnField names the muted lines that sit on the composer field's own
// --color-bg, not on the tinted phone sheet, so they need no phone override.
var r08tMutedOnField = map[string]string{
	".composer__input::placeholder":         "the placeholder is inside the field, on its --color-bg",
	`.composer__post[aria-disabled="true"]`: "the off Post is inside the field, on its --color-bg",
}

// r08tLastCompound returns the last compound selector of a head part, with
// :not([hidden]) dropped so a phone head and a base head compare equal.
func r08tLastCompound(part string) string {
	fields := strings.Fields(part)
	if len(fields) == 0 {
		return ""
	}
	return strings.TrimSuffix(fields[len(fields)-1], ":not([hidden])")
}

// TestPhoneSheetHasNoMutedText (WR-T07, P8-R8): the phone report sheet is
// severity tinted, and muted text sits only on --color-bg. Every comments.css
// and report-page.css line drawn in --color-text-muted therefore has a rule in
// phone.css's narrow block that switches the same element to --color-text (or
// does not draw it), unless it sits on the field's own --color-bg (r08tMutedOnField). A new muted
// line with no phone override fails here.
func TestPhoneSheetHasNoMutedText(t *testing.T) {
	overridden := map[string]bool{}
	for _, r := range commentRules(t, "static/css/phone.css") {
		// A line the phone does not draw at all (display none) needs no colour.
		if r.Media != "@media (max-width: 899.98px)" || (r.Decls["color"] != "var(--color-text)" && r.Decls["display"] != "none") {
			continue
		}
		for _, part := range p16HeadParts(r.Head) {
			if strings.Contains(part, ".report-page") {
				overridden[r08tLastCompound(part)] = true
			}
		}
	}
	checked := 0
	for _, file := range []string{"static/css/comments.css", "static/css/report-page.css"} {
		for _, r := range commentRules(t, file) {
			if r.Media != "" || r.Decls["color"] != "var(--color-text-muted)" {
				continue
			}
			for _, part := range p16HeadParts(r.Head) {
				key := r08tLastCompound(part)
				checked++
				if _, ok := r08tMutedOnField[key]; ok {
					continue
				}
				if !overridden[key] {
					t.Errorf("%s: %q is muted text with no --color-text override in phone.css's narrow block, so it renders muted on the tinted sheet", file, part)
				}
			}
		}
	}
	if checked < 10 {
		t.Errorf("only %d muted heads were checked; the walk may have stopped matching", checked)
	}
	for key := range r08tMutedOnField {
		if overridden[key] {
			t.Errorf("%s is allow listed as on the field but phone.css overrides it; drop the entry", key)
		}
	}
}

// r08tReadRepo reads a file of the repository, relative to web/.
func r08tReadRepo(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(raw)
}

// r08tMust fails when text lacks any of the needles.
func r08tMust(t *testing.T, label, text string, needles ...string) {
	t.Helper()
	for _, n := range needles {
		if !strings.Contains(text, n) {
			t.Errorf("%s lacks %q", label, n)
		}
	}
}
