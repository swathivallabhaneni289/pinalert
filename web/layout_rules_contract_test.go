package web

import (
	"io/fs"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// This file guards the owner's rules for the app layout across every screen
// (Phase 3.4, plan 16, 03.4-CONTEXT D-01 to D-09 and the three mockup
// overrides D-29, O-1 and O-2). The per screen contract tests pin what each
// screen draws; the tests here walk every stylesheet, template and script, so
// a later change on any screen trips the same rule.
//
// Every guard reads the embedded trees (StaticFS and TemplatesFS) and finds
// rules by selector, never by line position or by grid columns, so a layout
// rearrangement (the laptop Nearby columns of plan 20) cannot trip them. Each
// exception is an entry in a named allow list, and every entry carries a
// written reason. The only way past a guard is a new entry with a reason.
//
// Honest limit of these claims: they prove the declared CSS and the shipped
// bytes. They cannot prove how a screen looks in a browser; the owner's
// viewing session and the phase hands-on tests do that.

// layoutAllow is one allow list entry: the stylesheet, one whole part of a
// selector list, and the written reason the rule is allowed. The reason names
// the owner decision or the UI-SPEC line behind it.
type layoutAllow struct {
	file   string
	head   string
	reason string
}

// layoutAllowed reports whether a rule part is on a list.
func layoutAllowed(list []layoutAllow, file, part string) bool {
	for _, a := range list {
		if a.file == file && a.head == part {
			return true
		}
	}
	return false
}

// layoutCheckReasons fails when an entry has no written reason, so an allow
// list cannot hold a bare exception.
func layoutCheckReasons(t *testing.T, name string, list []layoutAllow) {
	t.Helper()
	for _, a := range list {
		if strings.TrimSpace(a.reason) == "" || a.file == "" || a.head == "" {
			t.Errorf("%s: allow list entry %q in %q has no written reason", name, a.head, a.file)
		}
	}
}

// layoutStylesheets returns every stylesheet under static/css, in name order.
func layoutStylesheets(t *testing.T) []string {
	t.Helper()
	files, err := fs.Glob(StaticFS, "static/css/*.css")
	if err != nil || len(files) < 10 {
		t.Fatalf("expected the embedded stylesheets under static/css, got %d (%v)", len(files), err)
	}
	sort.Strings(files)
	return files
}

// layoutRules parses every stylesheet into rules with the shared parser.
func layoutRules(t *testing.T) []p16CSSRule {
	t.Helper()
	var all []p16CSSRule
	for _, file := range layoutStylesheets(t) {
		all = append(all, p16ParseCSS(file, p16ReadStatic(t, file))...)
	}
	return all
}

// layoutWalk calls fn for every embedded file under root with one of the
// wanted suffixes.
func layoutWalk(t *testing.T, fsys fs.FS, root string, suffixes []string, fn func(path, content string)) {
	t.Helper()
	err := fs.WalkDir(fsys, root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		for _, suffix := range suffixes {
			if strings.HasSuffix(path, suffix) {
				raw, readErr := fs.ReadFile(fsys, path)
				if readErr != nil {
					return readErr
				}
				fn(path, string(raw))
				return nil
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking %s: %v", root, err)
	}
}

// layoutStripNot removes every :not( ... ) group from a selector part, with
// balanced parentheses, so a rule that EXCLUDES a state is not read as a rule
// for that state.
func layoutStripNot(part string) string {
	for {
		i := strings.Index(part, ":not(")
		if i == -1 {
			return part
		}
		depth := 0
		end := -1
		for j := i + len(":not"); j < len(part); j++ {
			switch part[j] {
			case '(':
				depth++
			case ')':
				depth--
				if depth == 0 {
					end = j
				}
			}
			if end != -1 {
				break
			}
		}
		if end == -1 {
			return part[:i]
		}
		part = part[:i] + part[end+1:]
	}
}

// ---------------------------------------------------------------------------
// D-07: no opacity on text, rows, cards or pins
// ---------------------------------------------------------------------------

// opacityAllowed lists the only rules that may declare an opacity other than 1
// outside an animation keyframe. A faded element is never text, a row, a card,
// a chip or a pin.
var opacityAllowed = []layoutAllow{
	// Amended 2026-10-29 by plan 05-07 (D-13, owner 2026-10-17): the entry moved
	// from auth.css .globe-bg (a flat mask picture at 35%) to login-globe.css
	// .globe-bg, the wrapper of the NASA Blue Marble globe, dimmed through
	// --globe-dim: 0.5 in light and 0.4 in dark. Still one wrapper, still no text.
	// Amended 2026-10-29 by quick 261029-47j (owner): the Earth shows at full strength, --globe-dim is 1 in both themes; the wrapper keeps the opacity so a later dim is one token change.
	{"static/css/login-globe.css", ".globe-bg",
		"the decorative NASA Blue Marble Earth behind the login screen: a canvas picture with no text, shown at full strength (--globe-dim is 1 in both themes since the owner's change of 2026-10-29) and kept on the wrapper so a later dim is one token change. The credit line is a sibling outside the wrapper and is not faded. It is not text, a row, a card or a pin."},
}

// TestNoOpacityText pins D-07 and UI-SPEC R7: nothing is faded. No rule
// declares an opacity between 0 and 1 and none declares 0 outside a keyframe
// (a hidden element uses the hidden attribute), the filter opacity() function
// is not used, no template styles opacity inline and no script writes it.
func TestNoOpacityText(t *testing.T) {
	layoutCheckReasons(t, "opacityAllowed", opacityAllowed)

	checked := 0
	for _, r := range layoutRules(t) {
		value, ok := r.Decls["opacity"]
		if ok {
			checked++
			if strings.HasPrefix(r.Media, "@keyframes") {
				continue
			}
			number, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
			if err == nil && number == 1 {
				continue
			}
			parts := p16HeadParts(r.Head)
			allowed := len(parts) > 0
			for _, part := range parts {
				if !layoutAllowed(opacityAllowed, r.File, part) {
					allowed = false
				}
			}
			if !allowed {
				t.Errorf("%s: rule %q declares opacity %q; D-07 forbids faded text, rows, cards and pins "+
					"(mark a disputed or ended item with a grey icon and a status tag, never a fade)", r.File, r.Head, value)
			}
		}
		for prop, v := range r.Decls {
			if strings.Contains(v, "opacity(") {
				t.Errorf("%s: rule %q uses the opacity() function in %s: %q", r.File, r.Head, prop, v)
			}
		}
	}
	if checked < 3 {
		t.Fatalf("only %d opacity declarations were seen; the walk may have stopped reading the stylesheets", checked)
	}

	layoutWalk(t, TemplatesFS, "templates", []string{".tmpl"}, func(path, content string) {
		if strings.Contains(content, "opacity") {
			t.Errorf("%s names opacity; no template may fade anything", path)
		}
	})

	codeOpacity := regexp.MustCompile(`(?i)style\.opacity|setProperty\(\s*['"]opacity|['"]opacity['"]\s*:`)
	layoutWalk(t, StaticFS, "static/js", []string{".js"}, func(path, content string) {
		for i, line := range strings.Split(content, "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "*") || strings.HasPrefix(trimmed, "/*") {
				continue
			}
			if codeOpacity.MatchString(line) {
				t.Errorf("%s:%d writes opacity from script: %q", path, i+1, trimmed)
			}
		}
	})
}

// ---------------------------------------------------------------------------
// D-04: a chosen option never gets a dark box, a dark outline or a heavy border
// ---------------------------------------------------------------------------

// chosenStateMarkers are the selector fragments that name a chosen, pressed,
// selected or current state. A :not( ... ) group is removed first, so a rule
// for the OTHER state is not read as a chosen rule.
var chosenStateMarkers = []string{
	`[aria-pressed="true"]`, `[aria-checked="true"]`, `[aria-selected="true"]`,
	`[aria-current`, `--selected`, `--chosen`, `:checked`, `map-pin--chosen`,
}

// chosenDarkAllowed lists the chosen rules that keep a dark look, each with its
// reason. D-04 is about chosen options (filters, tiles, cards, picks, boxes and
// pins); these are the rules that are not that.
var chosenDarkAllowed = []layoutAllow{
	{"static/css/main.css", ".category-tile--selected",
		"the Low data view's own chosen tile keeps its built dark look: that screen is kept as built and does not carry .post-window (UI-SPEC 5e, post_window_contract_test.go TestPostWindowChosenTileSoftFill). The Post a report window draws the soft grey fill."},
	{"static/css/app-bar.css", ".app-topbar__link[aria-current=\"page\"]",
		"the laptop top bar's current place is a short bottom underline in the text colour on a bar, not a box or an outline around an option (UI-SPEC 1c)."},
	{"static/css/phone.css", "body > .app-bar > .app-bar__item[aria-current=\"page\"]::before",
		"Allowed 2026-10-17 (plan 03.4-16): the phone bottom bar's current place is a 4px bar drawn above the item, in the text colour, never a box or a ring around it (UI-SPEC 1b). Forced colours draws it as CanvasText."},
	{"static/css/trust.css", ".vote-btn--confirm[aria-pressed=\"true\"]",
		"Allowed 2026-10-17 (plan 03.4-16): the Confirm button's pressed state is the Phase 3 inverted neutral fill (03-UI-SPEC A13). The report popup and detail sheet are kept as built in 3.4 (UI-SPEC: Not designed here); the owner has not asked to change the vote buttons. Open owner question: should a pressed vote also be a soft fill, like every other chosen item?"},
	{"static/css/trust.css", ".vote-btn--dispute[aria-pressed=\"true\"]",
		"Allowed 2026-10-17 (plan 03.4-16): the Dispute button's pressed state, identical to Confirm (03-UI-SPEC A13); same reason as the Confirm entry."},
	{"static/css/trust.css", ".vote-btn[aria-pressed=\"true\"]:disabled:not([hidden])",
		"Allowed 2026-10-17 (plan 03.4-16): a pressed vote button while busy keeps the inverted neutral fill of A13; same reason as the Confirm entry."},
	{"static/css/trust.css", ".vote-btn[aria-pressed=\"true\"][aria-disabled=\"true\"]:not([hidden])",
		"Allowed 2026-10-17 (plan 03.4-16): a pressed vote button that is too far keeps the inverted neutral fill of A13; same reason as the Confirm entry."},
	{"static/css/phone.css", ".leaflet-container .leaflet-detail-pane .vote-btn[aria-pressed=\"true\"]:not([hidden])",
		"Allowed 2026-10-17 (plan 03.4-16): the phone detail sheet's pressed vote button, the A13 inverted neutral fill; same reason as the Confirm entry."},
	{"static/css/modal.css", ".post-window #category-grid .category-tile--selected",
		"Allowed 2026-11-23 (owner on the Phase 4 checks: \"when we are selecting an issue can we make it somehow a little noticeable on what we selected?\"): the chosen tile in the Post a report window keeps the soft grey fill and adds a 2px outline in the text colour (the 1px border plus a 1px inset shadow), with no check, replacing O-2's fill only look."},
	{"static/css/modal.css", ".post-window .happening-pick[aria-checked=\"true\"]",
		"Allowed 2026-11-23 (owner, as the chosen tile entry): the chosen What is happening pick keeps the soft grey fill and adds the same 2px outline in the text colour."},
	// Amended 2026-11-27 (owner, quick 261127-l00): the sign in switch's chosen choice may take the main button's fill.
	{"static/css/auth.css", ".login-choice__tab[aria-selected=\"true\"]",
		"Allowed 2026-11-27 (owner, quick 261127-l00: \"i think the selection between the create account and sign in is not that clear when the user selects anything can we make it better\"): the chosen choice of the sign in switch takes the main button's inverted fill (the text colour as its fill, the page colour as its text, semibold), so it reads at a glance in light and dark, over the globe and in grey scale; the other choice stays plain; no border, outline or ring in the text colour is added, and keyboard focus keeps the 2px ring with a 2px gap."},
}

// heavyBorder is true for a border width of 2px or more in a declaration value.
var heavyBorder = regexp.MustCompile(`(^|[^0-9.])([2-9]|[1-9][0-9]+)(\.[0-9]+)?px`)

// TestNoDarkBorderOnChosenItems pins D-04 and UI-SPEC R4: no rule for a chosen
// state declares a border of 2px or more, any border, outline or shadow in the
// text colour, or the text colour as its fill. Chosen severity is a soft tint
// and every other chosen item is the soft grey fill (--color-surface).
func TestNoDarkBorderOnChosenItems(t *testing.T) {
	layoutCheckReasons(t, "chosenDarkAllowed", chosenDarkAllowed)

	seen := 0
	for _, r := range layoutRules(t) {
		// Forced colours mode replaces the app's colours with the reader's own
		// system palette and drops fills, so a chosen item can only show by a
		// border in a system colour there. The width rule is relaxed in that
		// block only; the text colour token is still refused everywhere.
		// Finding 2026-10-17: UI-SPEC says chosen items add 1px solid
		// Highlight, and feed.css draws the chosen chip as 2px solid CanvasText.
		// It is a forced colours fallback of Phase 3.1, left as built.
		forced := strings.Contains(r.Media, "forced-colors")
		for _, raw := range p16HeadParts(r.Head) {
			part := layoutStripNot(raw)
			chosen := false
			for _, marker := range chosenStateMarkers {
				if strings.Contains(part, marker) {
					chosen = true
				}
			}
			if !chosen {
				continue
			}
			seen++
			var problems []string
			for prop, value := range r.Decls {
				switch {
				case strings.HasPrefix(prop, "border") && prop != "border-radius":
					if strings.Contains(value, "var(--color-text)") {
						problems = append(problems, prop+": "+value+" (dark border)")
					}
					if !forced && heavyBorder.MatchString(value) {
						problems = append(problems, prop+": "+value+" (2px or wider border)")
					}
				case prop == "outline" || prop == "outline-color" || prop == "box-shadow":
					if strings.Contains(value, "var(--color-text)") {
						problems = append(problems, prop+": "+value+" (dark outline or ring)")
					}
				case prop == "background" || prop == "background-color":
					if strings.TrimSpace(value) == "var(--color-text)" {
						problems = append(problems, prop+": "+value+" (dark inverted fill)")
					}
				}
			}
			if len(problems) > 0 && !layoutAllowed(chosenDarkAllowed, r.File, raw) {
				sort.Strings(problems)
				t.Errorf("%s: chosen state rule %q: %s; D-04 allows only the soft grey fill or the severity tint "+
					"(or add an allow list entry with the owner's reason)", r.File, raw, strings.Join(problems, "; "))
			}
		}
	}
	if seen < 15 {
		t.Fatalf("only %d chosen state selector parts were seen; the markers or the walk may have stopped matching", seen)
	}
}

// ---------------------------------------------------------------------------
// D-03: every new control is at least 44px
// ---------------------------------------------------------------------------

// touchControls are the controls this phase added or rebuilt, as the last
// compound of their selector. Each must reach 44px in height through a rule
// that names it.
var touchControls = []string{
	// the bottom bar and the top bars
	".app-bar__item", ".app-topbar__link", ".app-topbar__post", ".app-topbar__bell",
	".app-topbar__gear", ".app-topbar__back", ".theme-toggle", ".account-trigger",
	// the bell list
	".bell-list__close",
	// Search a place and the filter chips
	".map-search__input", ".map-search__submit", ".map-chip",
	// Show and the sheet
	".show-button", ".show-menu__item", ".sheet__handle",
	// Post a report
	".post-window__close", ".category-tile", ".severity-box", ".happening-pick", ".call-box__button",
	// Amended 2026-10-29 by Phase 9 plan 12 (D-04, D-03): the Let others follow me
	// switch row, the Following, Followers and Blocked people rows and the phone View
	// my profile row are all .place-row, whose min-height is 52px, so the entry
	// below already holds them to 44px. No other entry changed.
	// Settings, the windows, the reader and the first-time flow
	".place-row", ".app-window__close", ".app-window__quiet", ".app-window__option",
	".legal-close", ".btn",
	// My activity
	".activity-hub__row",
	// Amended 2026-10-17 by Phase 3.4 plan 26 (code review part 3 IN-02): the
	// notice strip's Read the disclaimer link is a standalone link of about
	// 20px, and UI-SPEC Spacing says every link is 44px. It was missing from
	// this list, so the guard did not see it. Added; no check weakened.
	".notice-strip__link",
	// Amended 2026-10-29 by Phase 8 plan 05 (D-01, D-17, UI-SPEC P8-R4): the
	// Share button of the report page and the Try again button of its history
	// error block, each 44px through --touch-target-min in report-page.css. No
	// other entry changed.
	".report-page__share", ".report-page__retry",
	// Amended 2026-10-29 by Phase 8 plan 06 (COORD-08, UI-SPEC Interaction and
	// Accessibility): the X, the WhatsApp link, the Copy link button and the Try
	// again button of the Share window, each 44px through --touch-target-min in
	// share.css. No other entry changed.
	".share-window__close", ".share-window__whatsapp", ".share-window__copy", ".share-window__retry",
	// Amended 2026-10-29 by Phase 8 plan 07 (D-18, UI-SPEC Surface 8): the Open
	// report row of the laptop bubble, 44px through --touch-target-min in trust.css.
	// No other entry changed.
	".popup-card__open-report",
	// Removed 2026-12-07 (owner: "At the end of the day, they're both opening the same thing"): the bubble's Comments button is gone.
	// Added 2026-12-07 (owner, quick 261207-t68: "keep no bell and flag there for these cards"): the More button at the top right of the bubble (amended 2026-12-07, owner, quick 261207-t68: "those 3 dots are gonna be on the top, right? Not anywhere"), 44px through --touch-target-min in report-page.css.
	".popup-card__more",
	// Added 2026-12-07 (owner: "make that comment symbol big and i think it should open the comment section when clicked"): the comment count button at the end of the card's category and time line, 44px through --touch-target-min in report-page.css.
	".popup-card__meta-comments",
	// Amended 2026-10-29 by Phase 8 plan 16 (D-02, UI-SPEC Surface 7 and the
	// 44px list of Interaction and Accessibility): Reply, View N replies, Show
	// more comments, Post, Cancel reply and the comments Try again button, each
	// 44px through --touch-target-min in comments.css. No other entry changed.
	".comment__reply", ".comment-thread__toggle", ".comments__more", ".composer__post", ".composer__cancel", ".comments__retry",
	// Amended 2026-10-29 by Phase 8 plan 17 (D-02, D-14, UI-SPEC 7a and D4):
	// the Like, Delete and Flag buttons of a comment's meta line, each 44px
	// high and wide through --touch-target-min in comments.css. No other entry
	// changed.
	// Amended 2026-11-23 by quick 261123-p5w (owner: "i think we should show
	// the comments section how instagram does"): Delete, Flag and Block are the
	// items of one More menu now, so they share the .comment__item rule, and
	// the More button that opens it joins the list. Each is 44px through
	// --touch-target-min in comments.css. The .comment__delete, .comment__flag
	// and .comment__block entries became .comment__item and .comment__more.
	".comment__like", ".comment__item", ".comment__more",
	// Amended 2026-10-30 by quick 261030-u78 (WR-E04): the Block button beside
	// Flag, 44px through --touch-target-min in the same comments.css rule as
	// Flag. Since 2026-11-23 it is a .comment__item (above).
	// Amended 2026-10-29 by review fix round 2 (SK-01): the Show more replies
	// button of a long thread, 44px through --touch-target-min in comments.css,
	// in the same rule as Show more comments. No other entry changed.
	".comment-thread__more",
	// Phase 9 plan 08 (UI-SPEC Interaction and Accessibility): the Followers
	// and Following buttons and the items of the More menu on a profile, each
	// 44px through --touch-target-min in person.css. The Follow, Following,
	// More, Edit in Settings and Unblock buttons are .btn, listed above. No
	// other entry changed.
	".person-count", ".person-menu__item",
	// Phase 9 plan 24 (UI-SPEC 1d): the Notify me bell of a profile, 44 by 44
	// through --touch-target-min in person.css. No other entry changed.
	".person-bell",
	// Amended 2026-12-02 (owner, quick 261202-pmr): More is no longer a .btn;
	// the ellipsis button is 44 by 44 through --touch-target-min in person.css.
	// No other entry changed.
	".person-more",
	// Phase 9 plan 11 (UI-SPEC 4a, 5a and Interaction and Accessibility): the
	// row link of a Followers or Following list, the Unblock button of a
	// Blocked people row, and the live report row of Recent reports, each 44px
	// or more through --touch-target-min or a 56px row in person.css. Show more
	// and Remove all followers are .btn, listed above. No other entry changed.
	// Amended 2026-12-08 (owner: "all these should open in a new page instead
	// of pop ups"): the window is gone, so .people-row__link and
	// .people-row__action left with it; the Unblock and Unmute buttons of the
	// Settings list pages are .people-page__action, 44px through
	// --touch-target-min in people-list-page.css, listed below.
	".person-report__body",
	// Amended 2026-12-01 (owner, quick 261201-jma): the row link and the search
	// clear button of the Followers and Following page. No other entry changed.
	".people-page__link", ".people-page__clear",
	// Amended 2026-12-08: the Unblock and Unmute buttons of the Muted people
	// and Blocked people pages. No other entry changed.
	".people-page__action",
	// Amended 2026-12-01 (owner, quick 261201-ppd): the other list's cell of
	// the count switch is a link, 64px tall through --space-3xl. No other entry
	// changed.
	".people-page__cell",
	// Amended 2026-12-02 (owner, quick 261202-ral): Remove all on your own
	// Followers page is no longer a .btn but a small button in the head, 44px
	// on the phone through --touch-target-min in people-list-page.css (32px on
	// the laptop with a clear layer to 44px). No other entry changed.
	".people-page__remove-all",
	// Amended 2026-10-29 by Phase 9 plan 20 (D-12, UI-SPEC 1e, 4b and 7a): the
	// Muted people Settings row is a .place-row (52px), the Unmute button of a
	// Muted people row is the .people-row__action entry above (amended
	// 2026-12-08: now .people-page__action on its own page), and the Mute or
	// Unmute item of the More menu is the .person-menu__item entry listed under
	// plan 08, so each already reaches 44px. No entry was added or changed.
	// Phase 9 plan 16 (UI-SPEC 3a and Interaction and Accessibility): each of the
	// five star buttons of the rating control, each 44px through
	// --touch-target-min in stars.css. No other entry changed. Amended 2026-12-02
	// (owner, quick 261202-rub): the remove button and its entry are gone.
	".stars-control__star",
	// Phase 9 plan 17 (UI-SPEC 3b): the Skip button of the star box after Yes,
	// mark resolved, 44px through --touch-target-min in stars.css. The five stars
	// inside the box are the .stars-control__star entry above. No other entry
	// changed.
	".rate-box__skip",
}

// touchValue reads a height or min-height value as pixels: a px length, a
// spacing token, or a calc of those with plus and minus.
func touchValue(value string, tokens map[string]float64) float64 {
	value = strings.TrimSpace(value)
	if value == "var(--app-topbar-height)" {
		return 52
	}
	// calc( A + B ) and calc( A - B ) of px lengths and var() tokens.
	if inner, ok := strings.CutPrefix(value, "calc("); ok {
		inner = strings.TrimSuffix(inner, ")")
		sign := 1.0
		total := 0.0
		for _, field := range strings.Fields(inner) {
			switch field {
			case "+":
				sign = 1
			case "-":
				sign = -1
			default:
				total += sign * touchValue(field, tokens)
			}
		}
		return total
	}
	if name, ok := strings.CutPrefix(value, "var("); ok {
		name = strings.TrimSuffix(name, ")")
		return tokens[name]
	}
	if strings.HasSuffix(value, "px") {
		if n, err := strconv.ParseFloat(strings.TrimSuffix(value, "px"), 64); err == nil {
			return n
		}
	}
	return 0
}

// layoutLengthTokens reads the px custom properties declared on :root in
// main.css (the spacing scale and --touch-target-min).
func layoutLengthTokens(t *testing.T) map[string]float64 {
	t.Helper()
	tokens := map[string]float64{}
	for _, r := range p16ParseCSS("static/css/main.css", p16ReadStatic(t, "static/css/main.css")) {
		if r.Head != ":root" {
			continue
		}
		for name, value := range r.Decls {
			if strings.HasPrefix(name, "--space-") || name == "--touch-target-min" {
				if n, err := strconv.ParseFloat(strings.TrimSuffix(value, "px"), 64); err == nil {
					tokens[name] = n
				}
			}
		}
	}
	if tokens["--touch-target-min"] != 44 {
		t.Fatalf("--touch-target-min resolves to %v, want 44", tokens["--touch-target-min"])
	}
	return tokens
}

// layoutLastCompound is the last compound selector of one selector part, with
// pseudo elements marked as not a control box.
func layoutLastCompound(part string) (string, bool) {
	part = layoutStripNot(part)
	if strings.Contains(part, "::") {
		return "", false
	}
	cut := strings.LastIndexAny(part, " >+~")
	return part[cut+1:], true
}

// touchRuleNames is true when the last compound is the control itself or the
// control with an added class or attribute (not a hover or focus state).
func touchRuleNames(compound, control string) bool {
	if compound == control {
		return true
	}
	if !strings.HasPrefix(compound, control) {
		return false
	}
	switch compound[len(control)] {
	case '.', '[':
		return true
	}
	return false
}

// TestNewControlsMeetTouchTarget pins D-03 and UI-SPEC D8: every control the
// phase added or rebuilt declares a height or min-height of 44px or more.
func TestNewControlsMeetTouchTarget(t *testing.T) {
	rules := layoutRules(t)
	tokens := layoutLengthTokens(t)
	for _, control := range touchControls {
		best := 0.0
		named := 0
		for _, r := range rules {
			if strings.HasPrefix(r.Media, "@keyframes") || strings.Contains(r.Media, "forced-colors") {
				continue
			}
			for _, raw := range p16HeadParts(r.Head) {
				compound, ok := layoutLastCompound(raw)
				if !ok || !touchRuleNames(compound, control) {
					continue
				}
				named++
				for _, prop := range []string{"min-height", "height"} {
					if value, has := r.Decls[prop]; has {
						if px := touchValue(value, tokens); px > best {
							best = px
						}
					}
				}
			}
		}
		if named == 0 {
			t.Errorf("%s: no rule names this control; rename the entry in touchControls if the class changed", control)
			continue
		}
		if best < 44 {
			t.Errorf("%s: the largest height or min-height declared is %.0fpx, want 44px or more (D-03, use --touch-target-min)", control, best)
		}
	}
}

// ---------------------------------------------------------------------------
// House rule: plain punctuation in the phase's new scripts
// ---------------------------------------------------------------------------

// phaseScripts are the scripts this phase added.
var phaseScripts = []string{
	"app-bar.js", "profile-edit.js", "reader.js", "welcome.js", "position.js",
	"show-menu.js", "ended-cards.js", "ended-nearby.js", "sheet.js",
	// Amended 2026-10-29 by Phase 8 plan 05: the report page builder joins the
	// scripts held to the plain punctuation rule. No other entry changed.
	"report-page.js",
	// Amended 2026-10-29 by Phase 8 plan 06: the Share window script joins the
	// scripts held to the plain punctuation rule. No other entry changed.
	"share.js",
	// Amended 2026-10-29 by Phase 8 plan 16: the comments script joins the
	// scripts held to the plain punctuation rule. No other entry changed.
	"comments.js",
	// Phase 9 plan 08: the profile page script joins the scripts held to the
	// plain punctuation rule. No other entry changed.
	"person.js",
	// Phase 9 plan 11: the list window script and the distance script join the
	// scripts held to the plain punctuation rule. No other entry changed.
	// Amended 2026-12-08 (owner: "all these should open in a new page instead
	// of pop ups"): people-list.js is gone with the window; the Settings list
	// pages script takes its place.
	"settings-list-page.js", "person-reports.js",
	// Amended 2026-12-01 (owner, quick 261201-jma): the Followers and Following
	// page script joins the scripts held to the plain punctuation rule. No other
	// entry changed.
	"people-list-page.js",
	// Phase 9 plan 12: the Settings people rows script joins the scripts held to
	// the plain punctuation rule. No other entry changed.
	"settings-people.js",
	// Phase 9 plan 16: the shared star control script joins the scripts held to
	// the plain punctuation rule. No other entry changed.
	"stars.js",
	// Quick 261118-srq: the install offer script of the Settings app row joins
	// the scripts held to the plain punctuation rule. No other entry changed.
	"install-app.js",
}

// TestNewScriptsUsePlainPunctuation holds the phase's new scripts to the house
// rule: no em dash and no en dash anywhere, comments included, because a
// comment is read by the owner too. The templates are guarded whole by
// TestUserVisibleCopyUsesPlainPunctuation.
func TestNewScriptsUsePlainPunctuation(t *testing.T) {
	for _, name := range phaseScripts {
		raw, err := fs.ReadFile(StaticFS, "static/js/"+name)
		if err != nil {
			t.Errorf("static/js/%s is missing: %v", name, err)
			continue
		}
		for i, line := range strings.Split(string(raw), "\n") {
			if strings.ContainsFunc(line, func(r rune) bool { return r == 0x2013 || r == 0x2014 }) {
				t.Errorf("static/js/%s:%d holds an em or en dash: %q", name, i+1, strings.TrimSpace(line))
			}
		}
	}
}

// ---------------------------------------------------------------------------
// D-01: an element shown on one size only is named, with the owner's reason
// ---------------------------------------------------------------------------

// sizeOnlyNamed lists every selector part that the stylesheets hide on one
// size. The reason names the owner decision or UI-SPEC line that makes it size
// specific, or says why the rule is a state of one screen and not a feature
// that one size lacks (R1: the same features on both sizes, only the
// arrangement differs). A new size only element without an entry fails.
var sizeOnlyNamed = map[string]string{
	// Phone only, hidden at 900px and up (phoneBaseHideHeads and min-width rules).
	".feed-heading":       "phone only: the phone Nearby heading above the sheet list; the laptop draws its own list head (UI-SPEC 2a, D-06 laptop headings).",
	".app-bar":            "phone only: the four item bottom bar needs a phone's thumb reach; the laptop has the same places in its top bar (D-10, D-11, UI-SPEC 1b).",
	".app-topbar__title":  "phone only: the title in the phone top bar; the laptop shows the same place name in the nav and the page heading (UI-SPEC 1b).",
	".app-topbar__back":   "phone only: the back arrow of a sub screen; the laptop uses the nav links (UI-SPEC 1b).",
	".app-topbar__gear":   "phone only: the Settings gear; the laptop reaches Settings from the person menu (D-11, UI-SPEC 1b).",
	".sheet__handle-row":  "phone only: the phone list sheet and its handle; the laptop shows the list beside the map (D-16, D-17).",
	".report-view__title": "phone only: the heading Report in the top row of the phone report view; the laptop keeps its popup over the map unchanged (owner, 2026-10-19: \"the laptop ver looks good i dont want you to disturb that\").",
	".report-gone":        "phone only: the not available view in place of a report the server cannot show; the laptop keeps its toast unchanged (owner, 2026-10-19, as for the report view).",
	".welcome__progress":  "phone only: the progress line of the first-time flow; the laptop shows the same steps in the side panel (D-06 whole screen on a laptop, UI-SPEC Surface 7).",
	".welcome__steps-item[data-state=\"done\"] .welcome__dot-num": "laptop side panel detail: a finished step shows a tick in place of its number; the phone shows the same progress in its progress line.",
	".welcome__dot-tick": "the tick on a finished step of the laptop side panel, hidden until the step is done and on the phone, which draws the progress line.",

	// Amended 2026-10-21 by plan 43 (owner, "I don't see a logout option on my
	// laptop version, so I think we should add that"): the Settings Account
	// section with Log out is drawn on both sizes now, so the entry that named
	// .place-section--phone as phone only is removed with the class and its
	// laptop hide. No check changed: any part hidden on one size must still be
	// named here.

	// Amended 2026-10-29 by Phase 9 plan 12 (D-04, owner decision 2026-10-16, UI-SPEC
	// 7c): the Settings row View my profile is drawn on the phone only. No other
	// entry changed.
	// Amended 2026-11-17 (quick 261117-lq0): the View my profile row left Settings
	// (Profile is a main place in both bars now), so its phone only entry
	// .place-row.place-row--phone-only is removed with its laptop hide. No check
	// changed.

	// Laptop only, hidden under 900px.
	"main.profile-page > .activity-heading": "laptop only: the My activity page heading in the left column; the phone has the top bar title and the hub (D-06, D-19).",
	"main.profile-page > .activity-hub":     "the My activity list of rows, shown on the list screen only; amended 2026-12-08 (owner: \"everything in my activity should like updates and small arrow to open\"): the laptop draws it too, where it stacked the parts before (D-19, D-21).",
	// Added 2026-12-08 (owner: "everything in my activity should like updates and small arrow to open and same thing for confirmed, disputed and ended").
	"main.profile-page > .activity-back":                          "laptop only: the back arrow of a part screen beside its heading; the phone has the same arrow in its top bar.",
	"main.profile-page > .activity-part:not([data-current])":      "laptop My activity: a part screen draws its part alone and the list draws none, as on the phone.",
	`main.profile-page:not([data-part=""]) .activity-part__title`: "laptop part screens: the page heading names the part, so the part title would repeat it; the phone hides every part title and names the part in its top bar.",
	".place-head": "laptop only: the page heading of Settings and Official alerts in the left column; the phone has the top bar title (D-06, UI-SPEC 1b).",
	// Amended 2026-11-19 (owner on the 3.2 check): the Updates screen's page
	// heading says Updates, so its part title, which the phone already hides,
	// is hidden on the laptop too. Both sizes show the word once.
	`main.profile-page[data-part="updates"] .activity-part__title`: "hidden on the laptop Updates screen, whose page heading already says Updates; the phone hides every part title and shows Updates in the top bar (owner, 2026-11-19).",
	".welcome__side":                   "laptop only: the dark side panel of the first-time window with the steps; the phone has the progress line (D-27, UI-SPEC Surface 7).",
	"body > .theme-toggle":             "laptop only: the light and dark button; the phone follows the device setting (D-08, R8).",
	".app-topbar > .theme-toggle":      "laptop only: the light and dark button in the top bar; the phone follows the device setting (D-08, R8).",
	".app-topbar > .app-topbar__brand": "laptop only: the Pinalert name at the left of the top bar; the phone bar carries the title (UI-SPEC 1c).",
	".app-topbar > .app-topbar__nav":   "laptop only: the nav links of the top bar; the phone has the bottom bar with the same places (D-10, UI-SPEC 1c).",
	".app-topbar > .app-topbar__post":  "laptop only: the Post a report link of the top bar; the phone has Report in the bottom bar (D-10, UI-SPEC 1c).",
	".app-topbar > .app-header":        "laptop only: the person button and menu in the top bar; the phone reaches the same items through Settings (D-11, D-25, UI-SPEC 1c).",
	"body > .notice-strip":             "laptop only: the dark Unofficial strip on Nearby; the phone has no strip and no call box on its main screens (D-29, D-30).",

	// Amended 2026-10-29 by Phase 8 plan 07 (D-18 default A, UI-SPEC Size specific
	// elements and Surface 2): the three entries below name what the laptop panel
	// adds. The entries above that quote the owner's 2026-10-19 sentence stay
	// true: the laptop bubble is kept as built, and the panel opens only from its
	// Open report row (a Nearby row tap keeps the bubble, review W10). No other
	// entry changed.
	".popup-card__open-report": "laptop popup only: the Open report row of the bubble (UI-SPEC Size specific elements, D-18); on the phone the card is already the page, and the count shows in the Comments heading on both sizes.",
	// Amended 2026-10-29 by Phase 8 plan 16 (D-02, UI-SPEC 7a): a comment draws
	// its time once. The laptop arrangement puts the time at the start of the
	// meta line and the phone arrangement puts it on the top line beside the
	// username; each size hides the other copy (display none, so a reader never
	// hears it twice). The comment, its words and its controls are the same on
	// both sizes (R1). No other entry changed.
	".comment__time--head":                             "laptop arrangement of a comment: the time is in the meta line after the words (UI-SPEC 7a, laptop layout); the phone shows it on the top line (the phone entry below).",
	".comment__time--meta":                             "phone arrangement of a comment: the time is on the top line beside the username (UI-SPEC 7a, phone layout); the laptop shows it in the meta line (the laptop entry above).",
	"html[data-report-panel] .app-shell > .pane--list": "laptop panel: the Nearby list gives its column to the report panel while a report is open (UI-SPEC Surface 2a item 2); the phone does the same with html[data-popup-open] and its sheet, so the list is a state of the screen, not a feature one size lacks.",
	"html[data-report-panel] .leaflet-container .leaflet-detail-pane .leaflet-popup-tip-container": "laptop panel: a panel has no pointer tip, the same as the phone detail sheet above (UI-SPEC Surface 2b).",

	// Rules that swap one element for another on one screen, or that hide a part of
	// one phone screen while another part shows. The feature stays on both sizes.
	// Amended 2026-10-17 by Phase 3.4 plan 26 (code review part 3 WR-04): this title is no longer
	// display none on any size. app-bar.css hides it by clipping so Nearby keeps its one h1 for screen
	// readers; the entry stays so a later display none on it would still be named and explained.
	".app-topbar:has(> .map-search) > .app-topbar__title":                                "phone Nearby: Search a place takes the place of the title in the top bar (D-10, app_bar.html.tmpl); the title is clipped, not removed, so the h1 stays.",
	".app-topbar:has(> .map-search) > .app-topbar__spacer":                               "phone Nearby: the spacer is not needed when Search a place fills the bar (D-10).",
	"#map .icon-badge--pin .icon-glyph":                                                  "phone: the pin is a 20px dot without a glyph; the laptop pin is the 44px badge with it (UI-SPEC D16, pins stay the built markers).",
	"main.profile-page:not([data-part=\"\"]):not([data-part=\"posted\"]) > .queue-strip": "phone My activity: the waiting reports strip belongs to the Posted part only; the laptop stack shows it with that part (D-21).",
	"main.profile-page > .activity-part":                                                 "phone My activity: one part at a time, the hub chooses; the laptop stacks all five parts (D-19, D-21). Amended 2026-12-08: the laptop draws one part at a time too, through its own rule.",
	"main.profile-page > .activity-part .activity-part__title":                           "phone My activity: the part title repeats the top bar title on the phone (R2 nothing repeated); the laptop stack needs it to tell the parts apart (D-21).",
	"main.profile-page > .activity-part .activity-cols":                                  "phone My activity: the column head row is for the aligned laptop table; phone cards carry their own labels (D-21).",
	// Phase 9 plan 11 (UI-SPEC 5b and 5c): the column head row of the profile's
	// Recent reports is for the aligned laptop rows; the phone cards carry the
	// same words inside each card, as My activity does.
	".person-report-cols": "phone profile: the column head row is for the aligned laptop rows; phone cards carry the same facts inside each card (UI-SPEC 5b, 5c).",
	// Amended 2026-11-25 (owner, quick 261125-mds: "one menu kind of a section
	// where we'll be able to select all these things. Then we'll be seeing them
	// in a particular page"): the moderator screen shows one view at a time on
	// the phone, the menu first and then the part or item it opens; the laptop
	// keeps the menu column beside the open part. Every part, item and action is
	// on both sizes; only the placement differs.
	`.mod-page[data-mod-view="menu"] .mod-views`: "phone moderator screen: the menu is its own first view, so the part and item views wait until a row is tapped; the laptop shows the open part beside the menu (owner, quick 261125-mds).",
	// Amended 2026-11-27 (owner, quick 261127-kcd: "i think we can design it
	// better by making it more accessible"): a part or an item hides the menu
	// column but its head, and the head but its h1, which is clipped rather than
	// removed, so the phone page keeps one h1 for a screen reader. The two hide
	// rules replace the one that hid the whole column.
	`.mod-page:not([data-mod-view="menu"]) .mod-side > :not(.mod-head)`: "phone moderator screen: a part or an item is its own view with a Back button to the menu, so the menu column hides all but its head; the laptop keeps the menu column in view (owner, quick 261125-mds; quick 261127-kcd).",
	`.mod-page:not([data-mod-view="menu"]) .mod-head > :not(h1)`:        "phone moderator screen: in a part or an item the head keeps only the page h1, clipped for a screen reader; Refresh lists is on the menu view, and the laptop shows the head in its menu column (owner, quick 261125-mds; quick 261127-kcd).",
	// Added 2026-10-30 by the Phase 9 review fix IN-T02: the profile shows its
	// username once at each size. Under 900px the top bar title is the page's h1
	// and the username is a plain line; from 900px the top bar title is not drawn
	// and the username is the h1. The same words, the same place, one heading.
	"h1.person-username": "laptop profile: the username is the page's h1 from 900px; under 900px the top bar title is the h1 and the username is the plain line below (review fix IN-T02).",
	// Amended 2026-12-01 (owner, quick 261201-jma): one Back at each size on the
	// Followers and Following page.
	".settings-list__head": "laptop list page: the Back arrow and the title of the Muted reports, Muted people and Blocked people pages; under 900px the top bar carries the same Back and title (owner 2026-12-08, \"all these should open in a new page instead of pop ups\", exactly one Back and one title at each size).",
	".people-page__back":   "laptop list page: the Back button of the Followers and Following page; under 900px the top bar back arrow is the same Back (quick 261201-jma, exactly one Back at each size).",
	// Amended 2026-12-02 (owner, quick 261202-pst): one Back at each size on
	// another person's profile.
	".person-page__back":      "laptop profile: the Back button of another person's profile; under 900px the top bar back arrow is the same Back (quick 261202-pst, exactly one Back at each size).",
	".person-username--phone": "phone profile: the username as a plain line under the top bar title, which is the phone's h1; the laptop shows the same words as the h1 (review fix IN-T02).",
	".leaflet-container .leaflet-detail-pane .leaflet-popup-tip-container": "phone detail sheet: a sheet has no pointer tip; the laptop popup keeps it (kept as built, UI-SPEC Not designed here).",
	// Amended 2026-12-01 (owner, gsd-fast after quick 261201-bfl): the phone sheet draws the
	// meta badge like the laptop (option B on every surface), so its phone-only hide entry is gone.
	"body:has(.leaflet-detail-pane .leaflet-popup[data-popup-open=\"true\"]) .leaflet-control-zoom": "phone: an open detail sheet covers the map controls (R3 nothing under something floating); the laptop popup does not cover them.",
	"body:has(.leaflet-detail-pane .leaflet-popup[data-popup-open=\"true\"]) .map-tools":            "phone: an open detail sheet covers the map tools; same reason as the zoom control.",
	"body:has(.leaflet-detail-pane .leaflet-popup[data-popup-open=\"true\"]) .map-label":            "phone: an open detail sheet covers the map label; same reason as the zoom control.",
	"body:has(.leaflet-detail-pane .leaflet-popup[data-popup-open=\"true\"]) #map-search-results":   "phone: an open detail sheet covers the search results; same reason as the zoom control.",
}

// sizeMedia matches the two media preludes that split the phone from the laptop.
var sizeMedia = regexp.MustCompile(`max-width:\s*899\.98px|min-width:\s*900px`)

// TestSizeOnlyElementsAreNamed pins D-01 and UI-SPEC R1: phone and laptop are
// the same product, so an element that one size hides must be on a named list
// with the reason. It reads every stylesheet for a display none inside a size
// media block, for a base display none that a size block turns back on, and for
// the base hide list of phone.css (phoneBaseHideHeads).
func TestSizeOnlyElementsAreNamed(t *testing.T) {
	for part, reason := range sizeOnlyNamed {
		if strings.TrimSpace(reason) == "" {
			t.Errorf("sizeOnlyNamed entry %q has no written reason", part)
		}
	}

	rules := layoutRules(t)

	// Parts that a size block shows (display other than none).
	shown := map[string]bool{}
	for _, r := range rules {
		if !sizeMedia.MatchString(r.Media) {
			continue
		}
		if d, ok := r.Decls["display"]; ok && d != "none" {
			for _, part := range p16HeadParts(r.Head) {
				shown[part] = true
			}
		}
	}

	found := map[string]string{}
	for _, r := range rules {
		if r.Decls["display"] != "none" || strings.HasPrefix(r.Media, "@keyframes") {
			continue
		}
		for _, part := range p16HeadParts(r.Head) {
			if strings.Contains(part, "[hidden]") || strings.Contains(part, "visually-hidden") || strings.Contains(part, "::") {
				continue
			}
			switch {
			case sizeMedia.MatchString(r.Media):
				found[part] = r.File + " in " + r.Media
			case r.Media == "" && shown[part]:
				found[part] = r.File + " (base hide, shown by a size block)"
			}
		}
	}
	for _, head := range phoneBaseHideHeads {
		found[head] = "phone.css phoneBaseHideHeads"
	}
	if len(found) < 15 {
		t.Fatalf("only %d size specific hide rules were found; the walk may have stopped matching", len(found))
	}

	var missing []string
	for part, where := range found {
		if _, named := sizeOnlyNamed[part]; !named {
			missing = append(missing, part+"  ["+where+"]")
		}
	}
	sort.Strings(missing)
	for _, m := range missing {
		t.Errorf("%s is hidden on one size and is not named in sizeOnlyNamed; D-01 says phone and laptop "+
			"are the same product, so name the owner decision that makes it size specific", m)
	}
}

// ---------------------------------------------------------------------------
// The three mockup overrides, pinned together (D-29, O-1, O-2)
// ---------------------------------------------------------------------------

// TestMockupOverrides pins the three places where the owner's answer departs
// from the mockup, so none of them can drift back to the picture:
//  1. the notice strip is included by the Nearby template only (D-29);
//  2. the mockup's footer line under Post report (the "Not confirmed yet"
//     sentence) is in no template and no script, on either size (O-1);
//  3. the chosen category tile in the Post a report window is the soft grey fill
//     with no dark border (O-2, D-04).
func TestMockupOverrides(t *testing.T) {
	t.Run("strip only on Nearby", func(t *testing.T) {
		var including []string
		layoutWalk(t, TemplatesFS, "templates", []string{".tmpl"}, func(path, content string) {
			if strings.Contains(content, "notice_strip.html.tmpl") && path != "templates/notice_strip.html.tmpl" {
				including = append(including, path)
			}
		})
		if len(including) != 1 || including[0] != "templates/index.html.tmpl" {
			t.Errorf("templates including the strip = %v, want only templates/index.html.tmpl (D-29)", including)
		}
	})

	t.Run("no Not confirmed yet footer line", func(t *testing.T) {
		// The mockup's sentence ends "until people nearby confirm it"; the
		// tail is enough to find it in any wording around it.
		const tail = "until people nearby confirm it"
		check := func(path, content string) {
			if strings.Contains(content, tail) {
				t.Errorf("%s holds the mockup's footer line about Not confirmed yet; it is built on neither size (O-1)", path)
			}
		}
		layoutWalk(t, TemplatesFS, "templates", []string{".tmpl"}, check)
		layoutWalk(t, StaticFS, "static", []string{".js", ".css"}, check)
	})

	// Amended 2026-11-23 (owner on the Phase 4 checks: "when we are selecting
	// an issue can we make it somehow a little noticeable on what we
	// selected?"): O-2's fill only tile is replaced. The chosen tile keeps the
	// soft grey fill, never a dark fill, and adds a 2px outline in the text
	// colour drawn as the 1px border plus a 1px inset shadow.
	t.Run("chosen category tile is the soft grey fill with an outline", func(t *testing.T) {
		const head = ".post-window #category-grid .category-tile--selected"
		rule := p31mRule(t, "static/css/modal.css", "", head)
		if got := rule.Decls["background"]; got != "var(--color-surface)" {
			t.Errorf("%s background is %q, want var(--color-surface) (O-2)", head, got)
		}
		if got := rule.Decls["border-color"]; got != "var(--color-text)" {
			t.Errorf("%s border-color is %q, want var(--color-text) (2026-11-23)", head, got)
		}
		if got := rule.Decls["box-shadow"]; got != "inset 0 0 0 1px var(--color-text)" {
			t.Errorf("%s box-shadow is %q, want inset 0 0 0 1px var(--color-text) (2026-11-23)", head, got)
		}
		for prop, value := range rule.Decls {
			if strings.HasPrefix(prop, "border") && prop != "border-radius" && heavyBorder.MatchString(value) {
				t.Errorf("%s declares %s: %s; the outline is drawn without resizing the tile", head, prop, value)
			}
			if strings.HasPrefix(prop, "outline") {
				t.Errorf("%s declares %s; the focus ring stays the global one", head, prop)
			}
		}
	})
}
