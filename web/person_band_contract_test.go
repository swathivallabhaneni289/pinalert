package web

// Quick 261108-fku (owner decision 2026-11-08, testing on the laptop) drew the
// profile page header as one band across the top from 900px. Amended
// 2026-11-13 by quick 261113-k9t (owner decision 2026-11-13, the centred
// profile): the band is replaced on both sizes by the centred header. Amended
// again 2026-11-13 by quick 261113-t4y (the compact profile): the centred header
// keeps its shape and takes about half the height, and the pins below describe
// that. These tests read the shipped template and
// stylesheet from the embedded trees, never a copy. How the header looks in a
// forced colours theme is pinned here by the declared rules only, because
// WebKit cannot emulate forced colours.

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// fkuBase keeps the rules that sit at the top level of the sheet (the phone).
func fkuBase(rules []p16CSSRule) []p16CSSRule {
	var out []p16CSSRule
	for _, r := range rules {
		if r.Media == "" {
			out = append(out, r)
		}
	}
	return out
}

// fkuLaptop keeps the rules inside a min-width: 900px block.
func fkuLaptop(rules []p16CSSRule) []p16CSSRule {
	var out []p16CSSRule
	for _, r := range rules {
		if strings.Contains(r.Media, "min-width: 900px") {
			out = append(out, r)
		}
	}
	return out
}

// fkuForced keeps the rules inside a forced-colors block (review fix IN-05), so
// the three forced colours pins below cannot be met by a rule in the base or the
// laptop block.
func fkuForced(rules []p16CSSRule) []p16CSSRule {
	var out []p16CSSRule
	for _, r := range rules {
		if strings.Contains(r.Media, "forced-colors") {
			out = append(out, r)
		}
	}
	return out
}

// fkuDecl returns the value of prop in the first rule of rules whose head has
// the exact selector part, with every run of white space collapsed to one
// space, and whether it was declared.
func fkuDecl(rules []p16CSSRule, part, prop string) (string, bool) {
	for _, r := range p26Find(rules, "", part) {
		if v, ok := r.Decls[prop]; ok {
			return strings.Join(strings.Fields(v), " "), true
		}
	}
	return "", false
}

func fkuWant(t *testing.T, label string, rules []p16CSSRule, part, prop, want string) {
	t.Helper()
	got, ok := fkuDecl(rules, part, prop)
	if !ok {
		t.Errorf("%s: no rule for %s declares %s", label, part, prop)
		return
	}
	if got != want {
		t.Errorf("%s: %s %s is %q, want %q", label, part, prop, got, want)
	}
}

// fkuIDs reads, in order, the first occurrence of each marker.
func fkuIDs(t *testing.T, label, text string, parts ...string) {
	t.Helper()
	p421InOrder(t, label, text, parts...)
}

// fkuPhoneOnly keeps the rules inside the phone only block (below 900px).
func fkuPhoneOnly(rules []p16CSSRule) []p16CSSRule {
	var out []p16CSSRule
	for _, r := range rules {
		if strings.Contains(r.Media, "not all and (min-width: 900px)") {
			out = append(out, r)
		}
	}
	return out
}

// TestPersonProfileCompact pins quick 261113-t4y (owner decision 2026-11-13,
// the compact profile, mockup profile-compact: "instead of taking more than
// half of the page for just personal info we can reduce it"). It replaces the
// TestPersonProfileCentred pins of quick 261113-k9t: the header stays one
// centred column on the laptop and on the phone, but it is about half as tall:
// a 64px letter, a 20px username, one bordered group of three counts, the
// reporter tag and its sentence on one line under it, Member since and the home
// area on one line joined by a dot, and the action row last. Amended
// 2026-11-13 by that decision.
func TestPersonProfileCompact(t *testing.T) {
	tmpl := p421ReadTemplate(t, "person.html.tmpl")
	// The DOM order is the reading order: the letter, the username, the name, the
	// edit panel (your own page), the counts group, the tag line, the details line,
	// the action row, then the action error line. Amended 2026-12-01
	// (owner, quick 261201-jle): every profile is public, so the private line is
	// gone. Amended 2026-12-02 (owner, quick 261202-nyr): no Your rating on
	// profile pages; rating only in the star box after Mark resolved.
	// Amended 2026-12-09 (quick 261209-m8f, owner: "yes", Edit profile moves into
	// More on your own page): the Edit profile button is gone from the action row;
	// the item id="person-edit-item" sits in the More menu, right after it.
	fkuIDs(t, "the header order", tmpl,
		`id="person-header"`,
		`id="person-disc"`,
		`<h1 id="person-username"`,
		`class="person-username person-username--phone"`,
		`id="person-name"`,
		`id="person-edit-panel"`,
		`id="person-stats-row" class="person-stats-row"`,
		`id="person-stats" class="person-stats"`,
		`id="person-stars"`,
		`id="person-followers-button"`,
		`id="person-following-button"`,
		`id="person-more"`,
		`id="person-more-menu"`,
		`id="person-edit-item"`,
		`id="person-tag-line" class="person-tag-line"`,
		`id="person-tag"`,
		`id="person-tag-sentence"`,
		`id="person-facts" class="person-facts"`,
		`id="person-member-since"`,
		`id="person-home-area"`,
		`id="person-actions"`,
		`id="person-follow"`,
		`id="person-unfollow"`,
		`id="person-bell"`,
		`id="person-action-error"`,
		`</header>`,
	)
	// The counts group holds the stars group (on every profile since quick 261202-sap) and the two count
	// buttons, and nothing else: the reporter tag has its own line under it.
	statsAt := strings.Index(tmpl, `id="person-stats"`)
	tagLineAt := strings.Index(tmpl, `id="person-tag-line"`)
	if statsAt < 0 || tagLineAt < statsAt {
		t.Fatalf("the counts group or the tag line was not found")
	}
	stats := tmpl[statsAt:tagLineAt]
	for _, id := range []string{"person-stars", "person-followers-button", "person-following-button"} {
		if strings.Count(stats, `id="`+id+`"`) != 1 {
			t.Errorf("the counts group draws %s %d times, want once", id, strings.Count(stats, `id="`+id+`"`))
		}
	}
	if strings.Contains(stats, `id="person-tag"`) {
		t.Errorf("the reporter tag is inside the counts group, want its own line under it")
	}
	// The details line joins the two facts by a dot and draws no icon.
	factsAt := strings.Index(tmpl, `id="person-facts"`)
	factsEnd := strings.Index(tmpl[factsAt:], "</p>")
	if factsAt < 0 || factsEnd < 0 {
		t.Fatalf("the details line was not found")
	}
	facts := tmpl[factsAt : factsAt+factsEnd]
	for _, want := range []string{`id="person-member-since"`, `id="person-facts-dot"`, `id="person-home-area"`, "·"} {
		if !strings.Contains(facts, want) {
			t.Errorf("the details line lacks %q", want)
		}
	}
	if strings.Contains(facts, "app-icon") {
		t.Errorf("the details line draws an icon, want none (the mockup has none)")
	}
	if !strings.Contains(facts, `id="person-facts-dot" class="person-facts__dot" aria-hidden="true"`) {
		t.Errorf("the dot between the two facts is not aria-hidden")
	}
	// No wrapper of the earlier layouts is left in the markup or the stylesheet.
	css := stripCSSComments(p421ReadStatic(t, "css/person.css"))
	for _, gone := range []string{"person-band", "person-record", "person-ident", "person-counts", "person-tag-group", "person-meta__icon"} {
		if strings.Contains(tmpl, gone) {
			t.Errorf("person.html.tmpl still names %s", gone)
		}
		if strings.Contains(css, gone) {
			t.Errorf("person.css still names %s", gone)
		}
	}

	rules := p26Rules(t, "person.css")
	base := fkuBase(rules)
	laptop := fkuLaptop(rules)
	forced := fkuForced(rules)
	if len(laptop) == 0 {
		t.Fatalf("person.css has no min-width: 900px block")
	}

	// The page: still a full width column (03.4 R6), never a grid. 20px above the
	// letter, 16px between the header's line and Recent reports.
	if v, ok := fkuDecl(laptop, ".person-page", "grid-template-columns"); ok {
		t.Errorf("the laptop .person-page declares grid-template-columns %q (one full width column, 03.4 R6)", v)
	}
	if v, _ := fkuDecl(laptop, ".person-page", "display"); v == "grid" {
		t.Errorf("the laptop .person-page is a grid")
	}
	fkuWant(t, "phone page", base, ".person-page", "display", "flex")
	fkuWant(t, "phone page", base, ".person-page", "flex-direction", "column")
	fkuWant(t, "page gap", base, ".person-page", "gap", "var(--space-md)")
	fkuWant(t, "phone page", base, ".person-page", "padding", "calc(var(--space-md) + var(--space-xs)) var(--space-md) var(--space-md)")
	fkuWant(t, "laptop page", laptop, ".person-page", "padding", "calc(var(--space-md) + var(--space-xs)) var(--space-lg) var(--space-lg)")
	if v, ok := fkuDecl(laptop, ".person-page", "gap"); ok {
		t.Errorf("the laptop .person-page declares gap %q, the gap is the same on both sizes", v)
	}

	// The header is a centred column on both sizes, with a line under it that runs
	// to the page edges (negative side margins equal to the page padding).
	fkuWant(t, "header", base, ".person-header:not([hidden])", "display", "flex")
	fkuWant(t, "header", base, ".person-header:not([hidden])", "flex-direction", "column")
	fkuWant(t, "header", base, ".person-header:not([hidden])", "align-items", "center")
	fkuWant(t, "header", base, ".person-header:not([hidden])", "text-align", "center")
	fkuWant(t, "header", base, ".person-header:not([hidden])", "border-bottom", "1px solid var(--color-border)")
	fkuWant(t, "header", base, ".person-header:not([hidden])", "padding", "0 var(--space-md) var(--space-md)")
	fkuWant(t, "header", base, ".person-header:not([hidden])", "margin", "0 calc(var(--space-md) * -1)")
	fkuWant(t, "laptop header", laptop, ".person-header:not([hidden])", "padding", "0 var(--space-lg) var(--space-md)")
	fkuWant(t, "laptop header", laptop, ".person-header:not([hidden])", "margin", "0 calc(var(--space-lg) * -1)")
	// The letter is 64px with 8px under it on both sizes; the username is 20px.
	fkuWant(t, "letter", base, ".person-disc", "width", "var(--space-3xl)")
	fkuWant(t, "letter", base, ".person-disc", "height", "var(--space-3xl)")
	fkuWant(t, "letter", base, ".person-disc", "margin-bottom", "var(--space-sm)")
	for _, prop := range []string{"width", "height"} {
		if v, ok := fkuDecl(laptop, ".person-disc", prop); ok {
			t.Errorf("the laptop letter declares %s %q, the letter is 64px on both sizes", prop, v)
		}
	}
	fkuWant(t, "username", base, ".person-username", "font-size", "1.25rem")
	fkuWant(t, "username", base, ".person-username", "font-weight", "var(--font-weight-semibold)")
	if v, ok := fkuDecl(laptop, "h1.person-username", "font-size"); ok {
		t.Errorf("the laptop h1 declares font-size %q, the username is 20px on both sizes", v)
	}
	fkuWant(t, "laptop username", laptop, "h1.person-username", "display", "block")
	fkuWant(t, "phone h1", base, "h1.person-username", "display", "none")
	fkuWant(t, "laptop phone line", laptop, ".person-username--phone", "display", "none")
	fkuWant(t, "name", base, ".person-name", "color", "var(--color-text-muted)")

	// The action row is centred; the laptop buttons are small (quick 261109-n25
	// stays: 32px, the label font size, the radius of .btn left alone) and the
	// phone buttons keep the 44px of .btn and the bell.
	fkuWant(t, "action row", base, ".person-actions", "justify-content", "center")
	fkuWant(t, "action row", base, ".person-actions", "margin-top", "var(--space-12)")
	fkuWant(t, "small buttons", laptop, ".person-header .person-actions .btn", "min-height", "32px")
	fkuWant(t, "small buttons", laptop, ".person-header .person-actions .btn", "padding", "0 var(--space-12)")
	fkuWant(t, "small buttons", laptop, ".person-header .person-actions .btn", "font-size", "var(--font-size-label)")
	if v, ok := fkuDecl(laptop, ".person-header .person-actions .btn", "border-radius"); ok {
		t.Errorf("the small buttons change the radius: %s", v)
	}
	fkuWant(t, "small done", laptop, ".person-header .person-edit__done", "min-height", "32px")
	for _, prop := range []string{"width", "height", "min-width", "min-height"} {
		fkuWant(t, "small bell", laptop, ".person-header .person-bell:not([hidden])", prop, "32px")
		fkuWant(t, "phone bell", base, ".person-bell:not([hidden])", prop, "var(--touch-target-min)")
	}
	// The More menu hangs from the right edge of the row, under More, on both
	// sizes, so it stays inside the viewport at 320px.
	// Amended 2026-12-02 (owner, quick 261202-pmr): it hangs from the right edge
	// of the ellipsis button's wrapper, 160px wide; under 900px person.js marks
	// it data-sheet and it is a full width bottom sheet on the bottom bar with
	// 56px rows. The ellipsis button is 44px on the phone and 32px with a 44px
	// clear layer on the laptop, as the bell is.
	fkuWant(t, "menu", base, ".person-menu:not([hidden])", "right", "0")
	fkuWant(t, "menu", base, ".person-menu:not([hidden])", "left", "auto")
	fkuWant(t, "menu", base, ".person-menu:not([hidden])", "min-width", "160px")
	fkuWant(t, "menu anchor", base, ".person-more-wrap", "position", "relative")
	for _, prop := range []string{"width", "height", "min-width", "min-height"} {
		fkuWant(t, "phone more", base, ".person-more:not([hidden])", prop, "var(--touch-target-min)")
		fkuWant(t, "small more", laptop, ".person-header .person-more:not([hidden])", prop, "32px")
	}
	// Amended 2026-12-02 (owner, quick 261202-pmr): 30px, the layer sits inside the 1px border.
	fkuWant(t, "small more target", laptop, ".person-header .person-more:not([hidden])::after", "inset", "calc((30px - var(--touch-target-min)) / 2)")
	fkuWant(t, "sheet", base, ".person-menu[data-sheet]:not([hidden])", "position", "fixed")
	fkuWant(t, "sheet", base, ".person-menu[data-sheet]:not([hidden])", "left", "0")
	fkuWant(t, "sheet", base, ".person-menu[data-sheet]:not([hidden])", "right", "0")
	// Amended 2026-12-02 (owner, quick 261202-shs): "the sheet looks off, can you
	// make the placement more smooth". The sheet reaches the bottom edge of the
	// screen over the bottom bar, with the safe area as padding; it has 16px top
	// corners, a handle, rounded rows and an outlined Cancel; it slides up and
	// the dim fades in, and with reduced motion it just shows. A tap open puts
	// focus on the sheet, which draws no ring.
	fkuWant(t, "sheet", base, ".person-menu[data-sheet]:not([hidden])", "bottom", "0")
	fkuWant(t, "sheet", base, ".person-menu[data-sheet]:not([hidden])", "padding", "var(--space-sm) var(--space-12) calc(var(--space-sm) + env(safe-area-inset-bottom))")
	fkuWant(t, "sheet", base, ".person-menu[data-sheet]:not([hidden])", "border-radius", "16px 16px 0 0")
	fkuWant(t, "sheet edge", base, ".person-menu[data-sheet]:not([hidden])", "border-top", "1px solid var(--color-border)")
	fkuWant(t, "sheet", base, ".person-menu[data-sheet]:not([hidden])", "transform", "none")
	fkuWant(t, "sheet", base, ".person-menu[data-sheet]:not([hidden])", "transition", "transform 240ms cubic-bezier(0.2, 0.8, 0.2, 1)")
	fkuWant(t, "sheet away", base, ".person-menu[data-sheet][data-sheet-away]:not([hidden])", "transform", "translateY(calc(100% + 16px))")
	fkuWant(t, "sheet away", base, ".person-menu[data-sheet][data-sheet-away]:not([hidden])", "pointer-events", "none")
	fkuWant(t, "sheet focus", base, ".person-menu[data-sheet]:focus", "outline", "none")
	fkuWant(t, "sheet handle", base, ".person-menu[data-sheet]:not([hidden])::before", "content", `""`)
	fkuWant(t, "sheet handle", base, ".person-menu[data-sheet]:not([hidden])::before", "width", "40px")
	fkuWant(t, "sheet handle", base, ".person-menu[data-sheet]:not([hidden])::before", "height", "4px")
	fkuWant(t, "sheet rows", base, ".person-menu[data-sheet] .person-menu__item:not([hidden])", "min-height", "56px")
	fkuWant(t, "sheet rows", base, ".person-menu[data-sheet] .person-menu__item:not([hidden])", "border-radius", "12px")
	fkuWant(t, "sheet press", base, ".person-menu[data-sheet] .person-menu__item:active", "background", "var(--color-surface)")
	fkuWant(t, "sheet cancel", base, ".person-menu[data-sheet] .person-menu__cancel:not([hidden])", "border", "1px solid var(--color-border)")
	fkuWant(t, "sheet cancel", base, ".person-menu[data-sheet] .person-menu__cancel:not([hidden])", "justify-content", "center")
	fkuWant(t, "sheet cancel", base, ".person-menu[data-sheet] .person-menu__cancel:not([hidden])", "margin-top", "var(--space-sm)")
	fkuWant(t, "sheet dim", base, ".person-sheet-dim:not([hidden])", "position", "fixed")
	fkuWant(t, "sheet dim", base, ".person-sheet-dim:not([hidden])", "inset", "0")
	fkuWant(t, "sheet dim", base, ".person-sheet-dim:not([hidden])", "transition", "background-color 240ms ease-out")
	fkuWant(t, "sheet dim away", base, ".person-sheet-dim[data-sheet-away]:not([hidden])", "background-color", "rgb(0 0 0 / 0%)")
	fkuWant(t, "sheet lock", base, "html[data-person-sheet] body > .app-content", "overflow", "hidden")
	// Over the phone bottom bar in stacking order: both layers outrank the bar's
	// z-index in phone.css.
	barZ := shsZ(t, p26Rules(t, "phone.css"), "body > .app-bar")
	for _, part := range []string{".person-menu[data-sheet]:not([hidden])", ".person-sheet-dim:not([hidden])"} {
		if z := shsZ(t, base, part); z <= barZ {
			t.Errorf("%s z-index %d is not above the bottom bar's %d", part, z, barZ)
		}
	}
	// Reduced motion: no slide and no fade, the sheet just shows.
	var motion []p16CSSRule
	for _, r := range rules {
		if strings.Contains(r.Media, "prefers-reduced-motion: reduce") {
			motion = append(motion, r)
		}
	}
	fkuWant(t, "sheet reduced motion", motion, ".person-menu[data-sheet]:not([hidden])", "transition", "none")
	fkuWant(t, "sheet reduced motion", motion, ".person-sheet-dim:not([hidden])", "transition", "none")
	// Forced colours: the handle and Cancel's outline stay visible.
	fkuWant(t, "forced handle", forced, ".person-menu[data-sheet]:not([hidden])::before", "background-color", "CanvasText")
	fkuWant(t, "forced cancel", forced, ".person-menu[data-sheet] .person-menu__cancel:not([hidden])", "border-color", "ButtonText")
	fkuWant(t, "block colour", base, ".person-menu__item--block:not([hidden])", "color", "var(--color-severity-critical)")

	// The counts group: one bordered group of three cells (a 10px radius, never a
	// pill), each at least 44px tall, a 1px line between the cells, the number
	// above its word, the whole group centred.
	fkuWant(t, "counts group", base, ".person-stats", "display", "inline-flex")
	fkuWant(t, "counts group", base, ".person-stats", "align-self", "center")
	fkuWant(t, "counts group", base, ".person-stats", "border", "1px solid var(--color-border)")
	fkuWant(t, "counts group", base, ".person-stats", "border-radius", "10px")
	fkuWant(t, "counts group", base, ".person-stats", "margin-top", "var(--space-12)")
	fkuWant(t, "cell line", base, ".person-stats > * + *", "border-left", "1px solid var(--color-border)")
	fkuWant(t, "cell", base, ".person-stats > *", "flex-direction", "column")
	fkuWant(t, "cell", base, ".person-stats > *", "align-items", "center")
	fkuWant(t, "cell", base, ".person-stats > *", "min-height", "var(--touch-target-min)")
	fkuWant(t, "count button", base, ".person-count", "min-height", "var(--touch-target-min)")
	fkuWant(t, "count button", base, ".person-count", "border", "0")
	fkuWant(t, "count button", base, ".person-count", "background", "transparent")
	fkuWant(t, "count button focus", base, ".person-count:focus-visible", "outline-offset", "-2px")
	fkuWant(t, "count number", base, ".person-count__number", "font-weight", "var(--font-weight-semibold)")
	fkuWant(t, "count word", base, ".person-count__word", "color", "var(--color-text-muted)")
	if v, ok := fkuDecl(laptop, ".person-count", "min-height"); ok {
		t.Errorf("the laptop shrinks the counts' hit area: %s", v)
	}
	// The stars cell draws the star and the number with Stars under them.
	fkuWant(t, "stars cell", base, ".person-stars:not([hidden])", "display", "grid")
	fkuWant(t, "stars word", base, ".person-stars__word", "grid-column", "1 / -1")
	// The tag line: the chip and its sentence, 10px under the counts group. The
	// sentence wraps under the chip on the phone and sits beside it on the laptop.
	fkuWant(t, "tag line", base, ".person-tag-line", "margin-top", "10px")
	fkuWant(t, "tag sentence", base, ".person-tag-sentence", "color", "var(--color-text-muted)")
	fkuWant(t, "tag chip", base, ".person-tag", "overflow-wrap", "anywhere")
	fkuWant(t, "laptop tag chip", laptop, ".person-tag", "white-space", "nowrap")
	fkuWant(t, "laptop tag sentence", laptop, ".person-tag-sentence:not([hidden])", "display", "inline")

	// The details line: one muted line, 10px under the tag line, no icons.
	fkuWant(t, "details", base, ".person-facts", "color", "var(--color-text-muted)")
	fkuWant(t, "details", base, ".person-facts", "margin", "10px 0 0")
	// Amended 2026-12-01 (owner, quick 261201-jle): the private state line and its
	// rule are gone. Amended 2026-12-02 (owner, quick 261202-nyr): no Your rating
	// on profile pages, so its .person-rating rules are gone too.
	if _, ok := fkuDecl(base, ".person-state-line", "color"); ok {
		t.Errorf("person.css still styles the removed .person-state-line")
	}
	for _, gone := range []string{".person-rating", ".person-rating .stars-control", ".person-rating .stars-control__legend", ".person-rating .stars-control__row", ".person-header--editing > .person-rating"} {
		if len(p26Find(base, "", gone)) > 0 {
			t.Errorf("person.css still styles the removed %s", gone)
		}
	}

	// The edit panel: a bordered list of three rows and Done, 480px at most, and
	// while it is open the counts, the tag line, the details and the action row
	// are not drawn.
	fkuWant(t, "edit panel", base, ".person-edit:not([hidden])", "display", "flex")
	fkuWant(t, "edit panel", base, ".person-edit:not([hidden])", "flex-direction", "column")
	fkuWant(t, "edit box", base, ".person-edit__box", "max-width", "480px")
	fkuWant(t, "edit row", base, ".person-edit .place-row", "min-height", "48px")
	fkuWant(t, "edit row line", base, ".person-edit .place-box > * + *", "border-top", "1px solid var(--color-border)")
	for _, part := range []string{".person-stats-row", ".person-tag-line", ".person-facts", ".person-actions"} {
		fkuWant(t, "editing", base, ".person-header--editing > "+part, "display", "none")
	}

	// Recent reports: its heading stays left aligned, the rows box is unchanged,
	// and the empty and the error state sit in a bordered box on both sizes.
	if v, ok := fkuDecl(base, ".person-reports__title", "text-align"); ok {
		t.Errorf("the Recent reports heading declares text-align %s, it stays left aligned", v)
	}
	fkuWant(t, "state box", base, ".person-reports__state", "border", "1px solid var(--color-border)")
	fkuWant(t, "state box", base, ".person-reports__state", "border-radius", "12px")
	fkuWant(t, "state box", base, ".person-reports__state", "padding", "var(--space-lg) var(--space-md)")
	fkuWant(t, "state box", base, ".person-reports__state", "text-align", "left")
	fkuWant(t, "state box", base, ".person-reports__state", "align-items", "flex-start")
	fkuWant(t, "state heading", base, ".person-reports__state h3", "color", "var(--color-text-muted)")
	fkuWant(t, "state heading", base, ".person-reports__state h3", "font-size", "var(--font-size-body)")
	fkuWant(t, "state heading", base, ".person-reports__state h3", "font-weight", "var(--font-weight-regular)")
	for _, prop := range []string{"border", "border-radius", "padding", "text-align"} {
		if v, ok := fkuDecl(laptop, ".person-reports__state", prop); ok {
			t.Errorf("the laptop .person-reports__state declares %s: %s (the box is the same on both sizes)", prop, v)
		}
	}
	fkuWant(t, "rows box", laptop, ".person-report-box", "border", "1px solid var(--color-border)")
	fkuWant(t, "rows box", laptop, ".person-report-box", "border-radius", "12px")

	// Forced colours keeps the lines between the cells, the group edge, the box
	// edge and the button borders.
	if len(forced) == 0 {
		t.Errorf("person.css has no forced-colors block")
	}
	fkuWant(t, "forced cell line", forced, ".person-stats > * + *", "border-left", "1px solid CanvasText")
	fkuWant(t, "forced group edge", forced, ".person-stats", "border-color", "CanvasText")
	fkuWant(t, "forced header line", forced, ".person-header:not([hidden])", "border-color", "CanvasText")
	fkuWant(t, "forced state box", forced, ".person-reports__state", "border", "1px solid CanvasText")
	fkuWant(t, "forced buttons", forced, ".person-actions .btn", "border", "1px solid ButtonText")
	fkuWant(t, "forced bell", forced, ".person-bell", "border", "1px solid ButtonText")

	// Whole file: no CSS order property, no hex colour outside the chip tint
	// block, no new custom property. A property is matched by its exact name,
	// never by substring, because border: contains order.
	hex := regexp.MustCompile(`#[0-9A-Fa-f]{3,8}\b`)
	for _, r := range rules {
		if _, ok := r.Decls["order"]; ok {
			t.Errorf("rule %q declares the order property", r.Head)
		}
		named := strings.Contains(r.Head, ".person-stats") || strings.Contains(r.Head, ".person-facts") || strings.Contains(r.Head, ".person-header")
		for prop, v := range r.Decls {
			if named && hex.MatchString(v) {
				t.Errorf("rule %q holds a hex colour in %s", r.Head, prop)
			}
			if named && strings.HasPrefix(prop, "--") {
				t.Errorf("rule %q defines the custom property %s", r.Head, prop)
			}
		}
	}
	// The only custom properties person.css defines are the six chip tints that
	// were there before. Amended 2026-11-23 (quick 261123-p5w): it also sets
	// --app-window-width, the hook window.css reads to widen the one window
	// ("A page can widen it by setting --app-window-width on .app-window"), for
	// the report window. That is window.css's own property, not a new one.
	for _, m := range regexp.MustCompile(`(?m)^\s*(--[a-z0-9-]+)\s*:`).FindAllStringSubmatch(css, -1) {
		if m[1] == "--app-window-width" {
			continue
		}
		if !strings.HasPrefix(m[1], "--p-chip-") {
			t.Errorf("person.css defines the new custom property %s", m[1])
		}
	}
}

// shsZ returns the highest z-index any rule in rules declares for the exact
// selector part (quick 261202-shs), and fails when none does.
func shsZ(t *testing.T, rules []p16CSSRule, part string) int {
	t.Helper()
	best, found := 0, false
	for _, r := range p26Find(rules, "", part) {
		v, ok := r.Decls["z-index"]
		if !ok {
			continue
		}
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			continue
		}
		if !found || n > best {
			best, found = n, true
		}
	}
	if !found {
		t.Fatalf("no rule for %s declares a number z-index", part)
	}
	return best
}
