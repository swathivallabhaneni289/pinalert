package web

import (
	"fmt"
	"io/fs"
	"math"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// stripCSSComments removes every /* ... */ block comment from a CSS source
// string. It works by repeatedly locating the next comment-open delimiter
// and the matching comment-close delimiter that follows it, then dropping
// that span. If a comment is left unterminated (no closing "*/"), the
// remainder of the string from the comment-open delimiter onward is
// dropped, since anything after an unterminated comment is unparseable
// anyway.
func stripCSSComments(css string) string {
	var b strings.Builder
	rest := css
	for {
		before, afterOpen, foundOpen := strings.Cut(rest, "/*")
		b.WriteString(before)
		if !foundOpen {
			break
		}
		_, afterClose, foundClose := strings.Cut(afterOpen, "*/")
		if !foundClose {
			// Unterminated comment — drop the remainder entirely.
			break
		}
		rest = afterClose
	}
	return b.String()
}

// TestModalBackdropHiddenGuard guards the UAT Test 1 blocker: an unguarded
// `display` declaration on the full-viewport `.modal-backdrop` scrim makes
// the entire primary map UI unreachable on load, because the browser's
// native `[hidden] { display: none }` rule is user-agent-origin and loses to
// an author-origin `display` declaration at equal specificity. This test
// fails the build if any shipped stylesheet ever sets `display` on the
// modal backdrop selector without a `:not([hidden])` guard.
func TestModalBackdropHiddenGuard(t *testing.T) {
	const backdropSelector = ".modal-backdrop"
	const guard = ":not([hidden])"

	var sawGuardedBackdropInMainCSS bool

	err := fs.WalkDir(StaticFS, "static/css", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".css") {
			return nil
		}

		raw, err := fs.ReadFile(StaticFS, path)
		if err != nil {
			return err
		}

		// Strip comments first so a rule's own explanatory comment can
		// mention the selector name without tripping the check below.
		text := stripCSSComments(string(raw))

		// Split on the closing-brace character to get one chunk per rule.
		for chunk := range strings.SplitSeq(text, "}") {
			// Take everything after the LAST opening-brace character as the
			// declaration body, and everything before it as the selector
			// head. Splitting on the last brace (not the first) keeps a
			// rule nested inside an at-rule (e.g. a media query) parsing
			// correctly instead of mistaking the at-rule preamble for the
			// selector.
			lastOpen := strings.LastIndex(chunk, "{")
			if lastOpen == -1 {
				continue
			}
			selectorHead := chunk[:lastOpen]
			declBody := chunk[lastOpen+1:]

			if !strings.Contains(selectorHead, backdropSelector) {
				continue
			}
			if !strings.Contains(declBody, "display") {
				continue
			}

			if strings.Contains(selectorHead, guard) {
				if path == "static/css/main.css" {
					sawGuardedBackdropInMainCSS = true
				}
				continue
			}

			t.Errorf(
				"%s: found a rule setting `display` on the modal backdrop selector without a %q guard — selector head: %q",
				path, guard, strings.TrimSpace(selectorHead),
			)
		}

		return nil
	})
	if err != nil {
		t.Fatalf("failed to walk embedded static/css: %v", err)
	}

	if !sawGuardedBackdropInMainCSS {
		t.Fatalf("expected static/css/main.css to contain at least one guarded %s%s selector — found none (the rule may have been deleted outright)", backdropSelector, guard)
	}
}

// TestAccountMenuHiddenGuard is TestModalBackdropHiddenGuard's own
// machinery one selector over: plan 01.1-06's account menu panel
// (#account-menu, web/templates/account_header.html.tmpl) ships `hidden`
// in the template and is only ever revealed by account-menu.js clearing
// that attribute — exactly the shape that bit the modal backdrop in
// Phase 1 (a live UAT blocker), because the browser's native
// `[hidden] { display: none }` rule is user-agent-origin and loses to any
// author-origin `display` declaration at equal specificity. It matters
// more here than it did for the modal: once 01.1-07 lands, this panel
// renders on every gated page, so an unguarded rule would ship the menu
// stuck open — covering the map — everywhere at once, with a green build
// and no other signal.
func TestAccountMenuHiddenGuard(t *testing.T) {
	const panelSelector = "#account-menu"
	const guard = ":not([hidden])"

	var sawGuardedPanelInAuthCSS bool

	err := fs.WalkDir(StaticFS, "static/css", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".css") {
			return nil
		}

		raw, err := fs.ReadFile(StaticFS, path)
		if err != nil {
			return err
		}

		text := stripCSSComments(string(raw))

		for chunk := range strings.SplitSeq(text, "}") {
			lastOpen := strings.LastIndex(chunk, "{")
			if lastOpen == -1 {
				continue
			}
			selectorHead := chunk[:lastOpen]
			declBody := chunk[lastOpen+1:]

			if !strings.Contains(selectorHead, panelSelector) {
				continue
			}
			if !strings.Contains(declBody, "display") {
				continue
			}

			if strings.Contains(selectorHead, guard) {
				if path == "static/css/auth.css" {
					sawGuardedPanelInAuthCSS = true
				}
				continue
			}

			t.Errorf(
				"%s: found a rule setting `display` on the account menu panel selector without a %q guard — selector head: %q",
				path, guard, strings.TrimSpace(selectorHead),
			)
		}

		return nil
	})
	if err != nil {
		t.Fatalf("failed to walk embedded static/css: %v", err)
	}

	if !sawGuardedPanelInAuthCSS {
		t.Fatalf("expected static/css/auth.css to contain at least one guarded %s%s selector — found none (the rule may have been deleted outright)", panelSelector, guard)
	}
}

// TestPrimaryMapHasResolvedHeight guards the UAT Test 1 retest blocker: the
// primary Leaflet map container (the div index.html.tmpl gives id="map")
// had no height rule anywhere in the shipped CSS, so it collapsed to 0px and
// Leaflet painted no tiles at all. This test fails the build if the shipped
// CSS ever loses a height-establishing rule on that container.
//
// Honest limit of this test's claim: static inspection of the shipped CSS
// can prove a height-establishing rule exists on the right selector, but it
// cannot prove the resulting computed height is non-zero in a real
// browser's layout — a percentage-based ancestor chain, an unrelated
// overriding rule loaded later, or a browser bug could all still produce a
// zero computed height despite this test passing. That gap is exactly what
// this plan's human-check verify step covers; the two are complementary,
// not redundant. This test also intentionally does not universally forbid a
// parent-relative height: a percentage height is perfectly legitimate when
// every ancestor up to a definitely-sized box has a definite height. It
// encodes this fix's chosen strategy — a height the container resolves by
// itself, in a viewport unit — because that is the specific property this
// plan is locking in. A developer who deliberately builds a definite
// percentage chain instead should update this test alongside it, not fight
// it.
func TestPrimaryMapHasResolvedHeight(t *testing.T) {
	const primaryMapIDSelector = "#map"

	var matchingRulesInMainCSS int
	var selfResolvingValueFound bool

	err := fs.WalkDir(StaticFS, "static/css", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".css") {
			return nil
		}

		raw, err := fs.ReadFile(StaticFS, path)
		if err != nil {
			return err
		}

		text := stripCSSComments(string(raw))

		for chunk := range strings.SplitSeq(text, "}") {
			// Split on the LAST opening brace (not the first) so a rule
			// nested inside a media query still parses correctly instead of
			// mistaking the at-rule preamble for the selector.
			lastOpen := strings.LastIndex(chunk, "{")
			if lastOpen == -1 {
				continue
			}
			selectorHead := chunk[:lastOpen]
			declBody := chunk[lastOpen+1:]

			// A selector head can list multiple comma-separated selectors;
			// treat the rule as targeting the primary map container only if
			// one of those selectors' LAST whitespace-separated field
			// equals the primary map id exactly. Matching the last field
			// (rather than a plain substring search) lets a descendant-
			// qualified form like ".pane--map #map" still match, while
			// preventing a false positive on "#modal-map" — a different
			// element, inside the report modal, that this test must not
			// police.
			var targetsPrimaryMap bool
			for _, sel := range strings.Split(selectorHead, ",") {
				fields := strings.Fields(sel)
				if len(fields) == 0 {
					continue
				}
				if fields[len(fields)-1] == primaryMapIDSelector {
					targetsPrimaryMap = true
					break
				}
			}
			if !targetsPrimaryMap {
				continue
			}

			if path == "static/css/main.css" {
				matchingRulesInMainCSS++
			}

			for _, decl := range strings.Split(declBody, ";") {
				name, value, hasColon := strings.Cut(decl, ":")
				if !hasColon {
					continue
				}
				name = strings.TrimSpace(name)
				value = strings.TrimSpace(value)
				if name != "height" && name != "min-height" {
					continue
				}

				// A viewport-height unit suffix ("vh") also covers the
				// dynamic ("dvh"), small ("svh") and large ("lvh")
				// variants, since each of those strings contains "vh" as a
				// substring — no need to enumerate all four separately. An
				// absolute length (px, cm, mm, in, pt, pc, q) resolves
				// without depending on any ancestor either, so it counts as
				// self-resolving too. A bare percentage or a keyword like
				// "auto" does not.
				if path != "static/css/main.css" {
					continue
				}
				if strings.Contains(value, "vh") ||
					strings.HasSuffix(value, "px") ||
					strings.HasSuffix(value, "cm") ||
					strings.HasSuffix(value, "mm") ||
					strings.HasSuffix(value, "in") ||
					strings.HasSuffix(value, "pt") ||
					strings.HasSuffix(value, "pc") ||
					strings.HasSuffix(value, "q") {
					selfResolvingValueFound = true
				}
			}
		}

		return nil
	})
	if err != nil {
		t.Fatalf("failed to walk embedded static/css: %v", err)
	}

	if matchingRulesInMainCSS == 0 {
		t.Fatalf(
			"static/css/main.css has no rule targeting the primary map container (%s) — "+
				"this is exactly the UAT Test 1 blocker: Leaflet's L.map(container) in map.js's "+
				"init() measures a zero-height container and paints no tiles at all",
			primaryMapIDSelector,
		)
	}

	if !selfResolvingValueFound {
		t.Fatalf(
			"the primary map container (%s) has a height/min-height declaration, but none of "+
				"them carry a viewport-height or absolute-length unit — this test locks in this "+
				"fix's specific strategy (a height the container resolves by itself), not an "+
				"absolute rule of CSS: a parent-relative height is legitimate when every ancestor "+
				"up to a definitely-sized box has a definite height, which is not guaranteed here; "+
				"if you deliberately built that chain, update this test alongside it",
			primaryMapIDSelector,
		)
	}
}

// extractCategoryList returns every single-quoted string found between the
// first occurrence of anchor in js (for example "var CATEGORIES = [") and the
// next "]" that follows it. The anchor names the list, so reading the form
// list can never pick up the retired list by accident. Used by
// TestCategoryGlyphMaskRulesCoverEveryCategory and
// TestTrafficReplacesRescueInTheForm to read app.js's declared category lists
// without hand-maintaining a second copy of them in the tests.
// Fails loudly (via t.Fatalf) if the array's own brackets cannot be located
// at all — a parse that silently finds nothing would make every assertion
// downstream of it vacuously true.
func extractCategoryList(t *testing.T, js string, anchor string) []string {
	t.Helper()

	idx := strings.Index(js, anchor)
	if idx == -1 {
		t.Fatalf("could not find %q in app.js — cannot locate the category allowlist to check against", anchor)
	}
	rest := js[idx+len(anchor):]
	end := strings.Index(rest, "]")
	if end == -1 {
		t.Fatalf("found %q in app.js but no closing bracket for that category array", anchor)
	}
	body := rest[:end]

	var categories []string
	for {
		start := strings.Index(body, "'")
		if start == -1 {
			break
		}
		body = body[start+1:]
		closeIdx := strings.Index(body, "'")
		if closeIdx == -1 {
			break
		}
		categories = append(categories, body[:closeIdx])
		body = body[closeIdx+1:]
	}
	return categories
}

// takeIdentRun returns the leading run of CSS-identifier characters
// (letters, digits, underscore) in s. Used to read a category suffix off a
// selector immediately following the ".icon-glyph--" prefix — this
// project's categories (e.g. "storm_cyclone", "road_blocked") use
// underscores, so the identifier character set must include it.
func takeIdentRun(s string) string {
	for i, r := range s {
		if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_') {
			return s[:i]
		}
	}
	return s
}

// extractMaskURLPath returns the path inside a CSS value of the form
// `url("/static/icons/flood.svg")` (quotes optional), or "" if the value is
// not a url(...) expression at all.
func extractMaskURLPath(value string) string {
	const open = "url("
	start := strings.Index(value, open)
	if start == -1 {
		return ""
	}
	rest := value[start+len(open):]
	end := strings.Index(rest, ")")
	if end == -1 {
		return ""
	}
	return strings.Trim(strings.TrimSpace(rest[:end]), `"'`)
}

// glyphMaskRule records one parsed ".icon-glyph--{category}" rule: which
// stylesheet it came from, the category suffix on its selector, and the
// resolved path from its unprefixed mask-image declaration.
type glyphMaskRule struct {
	path       string
	category   string
	maskSource string
}

// collectGlyphMaskRules walks every shipped stylesheet and returns one
// glyphMaskRule per rule whose selector head contains the per-category
// glyph class prefix ".icon-glyph--". Reused by
// TestCategoryGlyphMaskRulesCoverEveryCategory; kept separate so the walk
// itself stays easy to read apart from the assertions built on top of it.
func collectGlyphMaskRules(t *testing.T) []glyphMaskRule {
	t.Helper()

	const glyphPrefix = ".icon-glyph--"
	var rules []glyphMaskRule

	err := fs.WalkDir(StaticFS, "static/css", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".css") {
			return nil
		}

		raw, err := fs.ReadFile(StaticFS, path)
		if err != nil {
			return err
		}
		text := stripCSSComments(string(raw))

		for chunk := range strings.SplitSeq(text, "}") {
			lastOpen := strings.LastIndex(chunk, "{")
			if lastOpen == -1 {
				continue
			}
			selectorHead := chunk[:lastOpen]
			declBody := chunk[lastOpen+1:]

			idx := strings.Index(selectorHead, glyphPrefix)
			if idx == -1 {
				continue
			}
			category := takeIdentRun(selectorHead[idx+len(glyphPrefix):])
			if category == "" {
				continue
			}

			var maskSource string
			for _, decl := range strings.Split(declBody, ";") {
				name, value, hasColon := strings.Cut(decl, ":")
				if !hasColon {
					continue
				}
				// Compare the trimmed property NAME for equality, not
				// substring containment: "mask-image" is a substring of
				// "-webkit-mask-image", so a containment check would
				// conflate the prefixed and unprefixed declarations.
				if strings.TrimSpace(name) == "mask-image" {
					maskSource = extractMaskURLPath(strings.TrimSpace(value))
				}
			}

			rules = append(rules, glyphMaskRule{path: path, category: category, maskSource: maskSource})
		}

		return nil
	})
	if err != nil {
		t.Fatalf("failed to walk embedded static/css: %v", err)
	}

	return rules
}

// assertBaseGlyphRule locates the exact ".icon-glyph" base rule (not a
// per-category ".icon-glyph--{category}" rule) in the shipped CSS and
// asserts it declares `background-color: currentColor` — the entire color
// mechanism the whole fix depends on — plus the mask-size, mask-repeat and
// mask-position longhands in BOTH -webkit- prefixed and unprefixed form.
// The cross-engine guarantee is the whole reason the "which engine
// implements the unprefixed spelling" question did not need resolving, so
// it must be enforced here, not assumed.
func assertBaseGlyphRule(t *testing.T) {
	t.Helper()

	var foundRule bool
	var hasCurrentColorBg bool
	var hasWebkitMaskSize, hasMaskSize bool
	var hasWebkitMaskRepeat, hasMaskRepeat bool
	var hasWebkitMaskPosition, hasMaskPosition bool

	err := fs.WalkDir(StaticFS, "static/css", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".css") {
			return nil
		}

		raw, err := fs.ReadFile(StaticFS, path)
		if err != nil {
			return err
		}
		text := stripCSSComments(string(raw))

		for chunk := range strings.SplitSeq(text, "}") {
			lastOpen := strings.LastIndex(chunk, "{")
			if lastOpen == -1 {
				continue
			}
			selectorHead := strings.TrimSpace(chunk[:lastOpen])
			if selectorHead != ".icon-glyph" {
				continue
			}
			foundRule = true
			declBody := chunk[lastOpen+1:]

			for _, decl := range strings.Split(declBody, ";") {
				name, value, hasColon := strings.Cut(decl, ":")
				if !hasColon {
					continue
				}
				name = strings.TrimSpace(name)
				value = strings.TrimSpace(value)
				switch name {
				case "background-color":
					if value == "currentColor" {
						hasCurrentColorBg = true
					}
				case "-webkit-mask-size":
					hasWebkitMaskSize = true
				case "mask-size":
					hasMaskSize = true
				case "-webkit-mask-repeat":
					hasWebkitMaskRepeat = true
				case "mask-repeat":
					hasMaskRepeat = true
				case "-webkit-mask-position":
					hasWebkitMaskPosition = true
				case "mask-position":
					hasMaskPosition = true
				}
			}
		}

		return nil
	})
	if err != nil {
		t.Fatalf("failed to walk embedded static/css while looking for the base .icon-glyph rule: %v", err)
	}

	if !foundRule {
		t.Fatalf("no exact %q selector found in any shipped stylesheet — the base glyph rule may have been deleted or renamed", ".icon-glyph")
	}
	if !hasCurrentColorBg {
		t.Errorf(".icon-glyph base rule is missing `background-color: currentColor` — this is the entire color mechanism every one of the six theme/context combinations resolves from")
	}
	if !hasWebkitMaskSize || !hasMaskSize {
		t.Errorf(".icon-glyph base rule must declare mask-size in BOTH prefixed and unprefixed form (found -webkit-mask-size=%v, mask-size=%v)", hasWebkitMaskSize, hasMaskSize)
	}
	if !hasWebkitMaskRepeat || !hasMaskRepeat {
		t.Errorf(".icon-glyph base rule must declare mask-repeat in BOTH prefixed and unprefixed form (found -webkit-mask-repeat=%v, mask-repeat=%v) — omitting either lets that engine's mask tile, producing repeated ghost glyphs", hasWebkitMaskRepeat, hasMaskRepeat)
	}
	if !hasWebkitMaskPosition || !hasMaskPosition {
		t.Errorf(".icon-glyph base rule must declare mask-position in BOTH prefixed and unprefixed form (found -webkit-mask-position=%v, mask-position=%v)", hasWebkitMaskPosition, hasMaskPosition)
	}
}

// assertGlyphSizingAndNoOrphanedImageSelectors asserts two complementary
// things about each of the three shipped stylesheets that touch an icon:
// (a) each contains at least one rule whose selector head names the glyph
// class and whose body declares a width — Task 1's per-file sizing
// checklist, made mechanical; and (b) no rule anywhere in any shipped
// stylesheet still targets a REPLACED element (<img>) or a BARE VECTOR
// element (<svg>) nested inside the badge class or the category-tile
// class. (b) exists because an executor who appends the glyph selector to
// an existing image or vector-element selector, instead of replacing it,
// would still pass (a) while leaving dead CSS behind that documents the
// removed mechanism just as misleadingly as a stale comment would. The
// bare-vector-element half of this check (the trailing "svg" field) closes
// 01-REVIEW.md's WR-01: main.css's badge-child sizing rule shipped from
// 01-13 with a second, comma-separated ".icon-badge svg" selector that this
// function's earlier "img"-only check never caught, because every renderer
// appends a glyph <span> and no <svg> element ever actually lived inside
// the badge — the selector was dead from day one, and only a check that
// also looks for a trailing bare "svg" field can flag that shape.
func assertGlyphSizingAndNoOrphanedImageSelectors(t *testing.T) {
	t.Helper()

	sizingSeen := map[string]bool{
		"static/css/main.css":  false,
		"static/css/feed.css":  false,
		"static/css/modal.css": false,
	}

	err := fs.WalkDir(StaticFS, "static/css", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".css") {
			return nil
		}

		raw, err := fs.ReadFile(StaticFS, path)
		if err != nil {
			return err
		}
		text := stripCSSComments(string(raw))

		for chunk := range strings.SplitSeq(text, "}") {
			lastOpen := strings.LastIndex(chunk, "{")
			if lastOpen == -1 {
				continue
			}
			selectorHead := chunk[:lastOpen]
			declBody := chunk[lastOpen+1:]

			if _, tracked := sizingSeen[path]; tracked {
				if strings.Contains(selectorHead, "icon-glyph") && strings.Contains(declBody, "width") {
					sizingSeen[path] = true
				}
			}

			// No rule may target an <img> (replaced-element) or a bare
			// <svg> (vector-element) selector nested inside .icon-badge or
			// .category-tile. Matched on whitespace-separated selector
			// fields — the last field is the element type, an earlier
			// field names the badge/tile class — rather than a raw
			// substring search, so an unrelated image or svg rule
			// elsewhere in the sheet (e.g. .view-toggle's own vector icon)
			// is not policed by this check.
			for _, sel := range strings.Split(selectorHead, ",") {
				fields := strings.Fields(sel)
				if len(fields) < 2 {
					continue
				}
				trailing := fields[len(fields)-1]
				if trailing != "img" && trailing != "svg" {
					continue
				}
				for _, field := range fields[:len(fields)-1] {
					if strings.Contains(field, ".icon-badge") || strings.Contains(field, ".category-tile") {
						t.Errorf(
							"%s: found an orphaned %s selector %q — Task 1 requires each of the "+
								"three icon-sizing selectors to REPLACE its image/vector-element half, "+
								"not keep it alongside the new glyph selector",
							path, trailing, strings.TrimSpace(sel),
						)
					}
				}
			}
		}

		return nil
	})
	if err != nil {
		t.Fatalf("failed to walk embedded static/css: %v", err)
	}

	for path, ok := range sizingSeen {
		if !ok {
			t.Errorf("%s: expected at least one rule targeting the glyph class with a width declaration — this is Task 1's per-file sizing checklist", path)
		}
	}
}

// nonCategoryIcons names icon files under static/icons that are
// deliberately not category glyphs — plan 01.1-01's login/auth surface
// (01.1-UI-SPEC.md "New Icons") commits its own Lucide glyphs to the same
// directory, styled through auth.css's distinct .auth-icon-- prefix rather
// than .icon-glyph--. The category contract this test enforces governs only
// the Pinalert.CATEGORIES form glyphs and the RETIRED_CATEGORIES glyph; an
// entry here is exempt from the
// "claimed by a mask rule" reverse-walk check below and nothing else — the
// forward direction (every category entry has a rule) and the
// rule-points-at-a-real-category check are both untouched by this map.
var nonCategoryIcons = map[string]bool{
	"static/icons/mail.svg":         true,
	"static/icons/circle-alert.svg": true,
	"static/icons/check-circle.svg": true,
	// Plan 01.1-06 (D-12): the account menu's trigger and logout glyphs,
	// styled through auth.css's .auth-icon-- prefix, same exemption
	// reasoning as the three entries above.
	// Plan 03-23 (A76) removed the user glyph from the trust block; the
	// account menu still uses it through the auth icon prefix.
	"static/icons/user.svg":    true,
	"static/icons/log-out.svg": true,
	// Activity page back control (quick task 260921-mf2): an auth-surface
	// glyph styled through the .auth-icon-- prefix, same exemption reasoning.
	"static/icons/arrow-left.svg": true,
	// Account menu theme toggle (quick task 260923-qwi): two more
	// auth-surface glyphs styled through the .auth-icon-- prefix, same
	// exemption reasoning.
	"static/icons/sun.svg":  true,
	"static/icons/moon.svg": true,
	// Phase 3 vote button glyphs (plan 03-11, 03-UI-SPEC A12 and A39): styled
	// through the vote button icon modifier classes in trust.css rather than
	// the category glyph prefix, same exemption reasoning as the auth glyphs
	// above. TestPhase3TrustGlyphMasksReferenceEveryExemptIcon proves each
	// one is masked by a literal url.
	"static/icons/check.svg":        true,
	"static/icons/ban.svg":          true,
	"static/icons/shield-check.svg": true,
	"static/icons/rotate-ccw.svg":   true,
	// Phase 3 trust block glyph (plan 03-13, A39): the still current clock,
	// styled through the trust-icon prefix in trust.css, same exemption
	// reasoning as the vote button glyphs above.
	"static/icons/clock.svg": true,
	// Phase 3 popup close glyph (plan 03-17, A39): the X drawn on Leaflet's
	// close anchor through the close button rule in trust.css, same
	// exemption reasoning as the glyphs above.
	"static/icons/x.svg": true,
	// Phase 3 trust toggle cue (plan 03-22, A78): the chevron that says the
	// block opens, styled through the trust block chevron rule in trust.css,
	// same exemption reasoning as the glyphs above.
	"static/icons/chevron-down.svg": true,
	// Your dispute icon of the six tab Activity page (quick task
	// 261013-wm5): the chat bubble drawn by the .activity-glyph--dispute mask
	// rule in activity.css, same exemption reasoning as the glyphs above.
	"static/icons/message-square.svg": true,
	// Place search on the map (plan 03.1-11, UI-SPEC Design System): the
	// magnifier drawn by the .map-search__icon mask rule in feed.css, same
	// exemption reasoning as the glyphs above. TestSearchIconIsMasked proves
	// the rule and the file line up, so the exemption cannot hide an orphan.
	"static/icons/search.svg": true,
	// Phase 3.4 app layout (plan 03.4-03, UI-SPEC Design System): ten Lucide
	// outline glyphs copied from the mockup, each drawn by a literal
	// url("/static/icons/<name>") mask rule, same exemption reasoning as
	// search.svg. TestNewIconsAreRegisteredAndUsed proves the files exist and
	// that every glyph a plan has started to mask is referenced by a literal
	// url, so the exemption cannot hide an orphan.
	// bell: the bell button and the bell list (plan 04).
	"static/icons/bell.svg": true,
	// settings: the phone top bar gear and the person menu row (plan 03, 04).
	"static/icons/settings.svg": true,
	// circle-plus: the phone bottom bar Report item (plan 03).
	"static/icons/circle-plus.svg": true,
	// circle-x: the ended reports and Not true marks of My activity (plan 07).
	"static/icons/circle-x.svg": true,
	// history: the Ended nearby row of My activity (plan 07).
	"static/icons/history.svg": true,
	// megaphone: the Official alerts bottom bar item (plan 03).
	"static/icons/megaphone.svg": true,
	// map-pin: the Nearby bottom bar item (plan 03).
	"static/icons/map-pin.svg": true,
	// phone: the Call 112 buttons (plan 12).
	"static/icons/phone.svg": true,
	// plus: the laptop Post a report button (plan 03).
	"static/icons/plus.svg": true,
	// chevron-right: the hub rows and the bell list rows (plan 04).
	"static/icons/chevron-right.svg": true,
	// Plan 04-30 (owner, 2026-10-22): bell-off, the glyph of the Stop updates
	// about this report row of an opened report, drawn by a literal
	// url("/static/icons/bell-off.svg") mask rule in updates.css, same
	// exemption reasoning as search.svg. TestNewIconsAreRegisteredAndUsed
	// checks it through laterIcons.
	"static/icons/bell-off.svg": true,
	// Phase 3.3 install guide (plan 03.3-06, UI-SPEC Surface 4): share and
	// square-plus, the glyphs of the first two steps of device_guide.html.tmpl,
	// drawn by literal url("/static/icons/<name>") mask rules in
	// device-guide.css, same exemption reasoning as search.svg.
	// TestPhase33IconsRegisteredAndUsed proves the files and the rules line up.
	"static/icons/share.svg":       true,
	"static/icons/square-plus.svg": true,
	// Amended 2026-11-17 by quick 261117-kqy: ellipsis, the Lucide three dots,
	// the glyph of step 1 of the install guide on iPhone Safari 26, where Share
	// sits in the Menu. Drawn by a literal url("/static/icons/ellipsis.svg")
	// mask rule in device-guide.css, same exemption reasoning as search.svg.
	// TestNewIconsAreRegisteredAndUsed checks it through laterIcons.
	"static/icons/ellipsis.svg": true,
	// Phase 5 plan 09 (D-07, UI-SPEC Design System): octagon-alert and
	// triangle-alert, the shapes of the Extreme and Severe level chips of the
	// Official alerts page, drawn by literal url("/static/icons/<name>") mask
	// rules in official.css, same exemption reasoning as search.svg.
	// TestPhase5IconsRegisteredAndUsed proves the files and the rules line up.
	"static/icons/octagon-alert.svg":  true,
	"static/icons/triangle-alert.svg": true,
	// Phase 7.1 plan 11 (UI-SPEC Design System, the one new icon file): lock,
	// the glyph at the left of every password field of the sign in card, drawn
	// by the .auth-icon--lock mask rule in auth.css through a literal
	// url("/static/icons/lock.svg"), same exemption reasoning as search.svg.
	// TestLoginCardLockIcon proves the file and the rule line up, so the
	// exemption cannot hide an orphan. Amended 2026-10-29 by Phase 7.1 plan 11.
	"static/icons/lock.svg": true,
	// Amended 2026-10-29 by Phase 8 plan 05 (UI-SPEC Design System): share-2,
	// the Lucide glyph before the word on the report page's Share button, drawn
	// by a literal url("/static/icons/share-2.svg") mask rule in
	// report-page.css, same exemption reasoning as search.svg. share.svg (the
	// install guide's iOS glyph) stays as it is. TestNewIconsAreRegisteredAndUsed
	// checks it through laterIcons, so the exemption cannot hide an orphan.
	"static/icons/share-2.svg": true,
	// Amended 2026-10-29 by Phase 8 plan 06 (UI-SPEC Design System): link, the
	// Lucide glyph before the words of the Copy link button of the Share window,
	// drawn by a literal url("/static/icons/link.svg") mask rule in share.css,
	// same exemption reasoning as search.svg. TestNewIconsAreRegisteredAndUsed
	// checks it through laterIcons, so the exemption cannot hide an orphan.
	"static/icons/link.svg": true,
	// Amended 2026-10-29 by Phase 8 plan 17 (UI-SPEC Design System, D-02):
	// thumbs-up, the outline glyph of an unliked comment, drawn by a literal
	// url("/static/icons/thumbs-up.svg") mask rule in comments.css, same
	// exemption reasoning as search.svg. TestNewIconsAreRegisteredAndUsed
	// checks it through laterIcons, so the exemption cannot hide an orphan.
	"static/icons/thumbs-up.svg": true,
	// Amended 2026-10-29 by Phase 8 plan 17: thumbs-up-filled, the filled twin
	// of thumbs-up.svg that a liked comment draws (the state is never colour
	// alone). It carries a solid fill, so the stroke only glyph rule of
	// laterIcons does not fit it; TestThumbsUpIconsRegistered
	// (comments_contract_test.go) checks the file, its licence line and the
	// literal mask url in comments.css instead.
	"static/icons/thumbs-up-filled.svg": true,
	// Phase 9 plan 08 (UI-SPEC Design System): star-filled, the Lucide star
	// with its fill kept, the glyph before the stars total of a profile header,
	// drawn by a literal url("/static/icons/star-filled.svg") mask rule in
	// person.css, same exemption reasoning as search.svg.
	// TestNewIconsAreRegisteredAndUsed checks it through laterIcons, so the
	// exemption cannot hide an orphan. Its fill does not break the stroke rules
	// of that check: it keeps the same stroke attributes as every other glyph.
	"static/icons/star-filled.svg": true,
	// Phase 9 plan 16 (UI-SPEC Design System, Surface 3a): star, the Lucide
	// star outline, the unchosen star of the rating control, drawn by a literal
	// url("/static/icons/star.svg") mask rule in stars.css, same exemption
	// reasoning as search.svg. TestNewIconsAreRegisteredAndUsed checks it
	// through laterIcons, so the exemption cannot hide an orphan.
	"static/icons/star.svg": true,
	// Amended 2026-11-18 by quick 261118-saj (owner): flag, the Lucide flag,
	// the glyph of the Being checked mark beside a flagged Critical report's
	// tag, drawn by a literal url("/static/icons/flag.svg") mask rule in
	// trust.css, same exemption reasoning as search.svg.
	// TestNewIconsAreRegisteredAndUsed checks it through laterIcons, so the
	// exemption cannot hide an orphan.
	"static/icons/flag.svg": true,
	// Amended 2026-12-02 (owner, quick 261202-pmr): user-minus, the Lucide glyph
	// of the Remove item of a profile's More menu, drawn by a literal
	// url("/static/icons/user-minus.svg") mask rule in person.css, same
	// exemption reasoning as search.svg. TestNewIconsAreRegisteredAndUsed checks
	// it through laterIcons, so the exemption cannot hide an orphan.
	"static/icons/user-minus.svg": true,
	// Amended 2026-12-09 (quick 261209-m8f, owner: "yes", Edit profile moves into
	// More on your own page): pencil, the Lucide glyph of the Edit profile item of
	// your own More menu, drawn by a literal url("/static/icons/pencil.svg") mask
	// rule in person.css, same exemption reasoning as user-minus.svg.
	// TestNewIconsAreRegisteredAndUsed checks it through laterIcons, so the
	// exemption cannot hide an orphan.
	"static/icons/pencil.svg": true,
	// Quick 261201-mmp (owner 2026-12-01): map and list, the two faces of the
	// map button of a moderator list, masked by moderate.css with the auth
	// icon base.
	"static/icons/map.svg":  true,
	"static/icons/list.svg": true,
}

// laterIcons lists the glyphs added after Phase 3.4 (plan 04-30: bell-off).
// TestNewIconsAreRegisteredAndUsed holds them to the same rules as the ten
// Phase 3.4 glyphs: registered, the licence line, a plain stroke glyph, and
// drawn by a literal mask url in some stylesheet.
//
// Amended 2026-10-29 by Phase 8 plan 05 (D-04): share-2.svg joins the list,
// masked by report-page.css for the Share button. No other assertion changed.
//
// Amended 2026-10-29 by Phase 8 plan 06 (COORD-08): link.svg joins the list,
// masked by share.css for the Copy link button. No other assertion changed.
//
// Amended 2026-10-29 by Phase 8 plan 17 (D-02): thumbs-up.svg joins the list,
// masked by comments.css for the Like button. No other assertion changed.
//
// Phase 9 plan 08 (UI-SPEC Design System): star-filled.svg joins the list,
// masked by person.css for the stars total of a profile header. No other
// assertion changed.
//
// Phase 9 plan 16 (UI-SPEC Design System): star.svg joins the list, masked by
// stars.css for the unchosen star of the rating control. No other assertion
// changed.
//
// Quick 261117-kqy: ellipsis.svg joins the list, masked by device-guide.css for
// step 1 of the install guide on iPhone Safari 26. No other assertion changed.
//
// Quick 261118-saj: flag.svg joins the list, masked by trust.css for the Being
// checked mark. No other assertion changed.
//
// Quick 261201-mmp: map.svg and list.svg join the list, masked by moderate.css
// for the map button of each moderator list. Quick 261202-pmr: user-minus.svg,
// masked by person.css. No other assertion changed.
//
// Amended 2026-12-09 (quick 261209-m8f, owner: "yes", Edit profile moves into
// More on your own page): pencil.svg joins the list, masked by person.css for
// the Edit profile item of your own More menu. No other assertion changed.
var laterIcons = []string{"bell-off.svg", "share-2.svg", "link.svg", "thumbs-up.svg", "star-filled.svg", "star.svg", "ellipsis.svg", "flag.svg", "user-minus.svg", "map.svg", "list.svg", "pencil.svg"}

// phase34Icons lists the ten Phase 3.4 glyph files, all exempted through
// nonCategoryIcons above.
var phase34Icons = []string{
	"bell.svg", "settings.svg", "circle-plus.svg", "circle-x.svg", "history.svg",
	"megaphone.svg", "map-pin.svg", "phone.svg", "plus.svg", "chevron-right.svg",
}

// phase34IconsInUse lists the Phase 3.4 glyphs whose mask rule exists in a
// shipped stylesheet. Each plan appends the icons it masks, in the same commit
// as the rule:
//   - plan 03.4-03 appends map-pin, megaphone, circle-plus, settings and plus
//     (the app bars) in its second task.
//   - plan 04 appends bell and chevron-right, plan 07 appends history and
//     circle-x, plan 12 appends phone.
//
// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-19): plan
// 03.4-07 appends circle-x and history, masked in activity.css for the My
// activity hub rows (check-circle is an older glyph that auth.css already
// masks). The Phase 3.1 and Phase 4 hands-on tests are walked on this layout
// after Phase 3.4 is built.
//
// Amended 2026-10-17 by Phase 3.4 plan 12 (03.4-CONTEXT D-24a): phone.svg is
// appended in the same commit as its mask rule in modal.css, the disc of the
// Call 112 box that shows for Critical only.
var phase34IconsInUse = []string{"map-pin.svg", "megaphone.svg", "circle-plus.svg", "settings.svg", "plus.svg", "bell.svg", "chevron-right.svg", "circle-x.svg", "history.svg", "phone.svg"}

// TestNewIconsAreRegisteredAndUsed (plan 03.4-03) has two parts. First every
// one of the ten Phase 3.4 glyph files exists, is registered in
// nonCategoryIcons and is a plain stroke glyph with the licence line of the
// existing glyphs. Second every glyph in phase34IconsInUse is drawn by a
// literal url("/static/icons/<name>") in some stylesheet, so the exemption
// cannot hide an orphan.
func TestNewIconsAreRegisteredAndUsed(t *testing.T) {
	if len(phase34Icons) != 10 {
		t.Fatalf("phase34Icons holds %d names, want the ten of UI-SPEC Design System", len(phase34Icons))
	}
	ref, err := fs.ReadFile(StaticFS, "static/icons/search.svg")
	if err != nil {
		t.Fatalf("reading the reference glyph static/icons/search.svg: %v", err)
	}
	refFirst, _, _ := strings.Cut(string(ref), "\n")
	// Amended 2026-10-22 by plan 04-30 (owner): the glyphs of laterIcons
	// (bell-off) are checked by the same rules as the ten Phase 3.4 glyphs.
	checked := append(append([]string{}, phase34Icons...), laterIcons...)
	for _, name := range checked {
		path := "static/icons/" + name
		raw, err := fs.ReadFile(StaticFS, path)
		if err != nil {
			t.Errorf("%s is missing from the embedded tree: %v", path, err)
			continue
		}
		if !nonCategoryIcons[path] {
			t.Errorf("%s is not registered in nonCategoryIcons", path)
		}
		text := string(raw)
		first, _, _ := strings.Cut(text, "\n")
		if first != refFirst {
			t.Errorf("%s first line %q differs from search.svg's licence line %q", path, first, refFirst)
		}
		for _, want := range []string{`viewBox="0 0 24 24"`, `stroke="currentColor"`, `stroke-width="2"`} {
			if !strings.Contains(text, want) {
				t.Errorf("%s lacks %s", path, want)
			}
		}
		if strings.Contains(text, "<script") || strings.Contains(text, "href") {
			t.Errorf("%s holds a script or a link, which a mask glyph never carries (T-03-06)", path)
		}
	}

	inAll := map[string]bool{}
	for _, name := range checked {
		inAll[name] = true
	}
	var sheets []string
	err = fs.WalkDir(StaticFS, "static/css", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(path, ".css") {
			raw, readErr := fs.ReadFile(StaticFS, path)
			if readErr != nil {
				return readErr
			}
			sheets = append(sheets, string(raw))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking static/css: %v", err)
	}
	for _, name := range append(append([]string{}, phase34IconsInUse...), laterIcons...) {
		if !inAll[name] {
			t.Errorf("phase34IconsInUse names %q, which is not one of the ten Phase 3.4 glyphs", name)
			continue
		}
		want := `url("/static/icons/` + name + `")`
		found := false
		for _, css := range sheets {
			if strings.Contains(css, want) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("no stylesheet masks %s with the literal %s", name, want)
		}
	}
}

// phase33Icons lists the two glyph files Phase 3.3 adds for the iPhone install
// guide (plan 03.3-06, UI-SPEC Surface 4), both exempted through
// nonCategoryIcons above.
var phase33Icons = []string{"share.svg", "square-plus.svg"}

// TestPhase33IconsRegisteredAndUsed (plan 03.3-06) holds the two install guide
// glyphs to the rules of TestNewIconsAreRegisteredAndUsed: each file exists, is
// registered in nonCategoryIcons, has the licence line of search.svg, is a plain
// stroke glyph and is drawn by a literal url("/static/icons/<name>") mask rule
// in some stylesheet, so the exemption cannot hide an orphan.
func TestPhase33IconsRegisteredAndUsed(t *testing.T) {
	if len(phase33Icons) != 2 {
		t.Fatalf("phase33Icons holds %d names, want share and square-plus", len(phase33Icons))
	}
	ref, err := fs.ReadFile(StaticFS, "static/icons/search.svg")
	if err != nil {
		t.Fatalf("reading the reference glyph static/icons/search.svg: %v", err)
	}
	refFirst, _, _ := strings.Cut(string(ref), "\n")
	var sheets []string
	err = fs.WalkDir(StaticFS, "static/css", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(path, ".css") {
			raw, readErr := fs.ReadFile(StaticFS, path)
			if readErr != nil {
				return readErr
			}
			sheets = append(sheets, string(raw))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking static/css: %v", err)
	}
	for _, name := range phase33Icons {
		path := "static/icons/" + name
		raw, err := fs.ReadFile(StaticFS, path)
		if err != nil {
			t.Errorf("%s is missing from the embedded tree: %v", path, err)
			continue
		}
		if !nonCategoryIcons[path] {
			t.Errorf("%s is not registered in nonCategoryIcons", path)
		}
		text := string(raw)
		first, _, _ := strings.Cut(text, "\n")
		if first != refFirst {
			t.Errorf("%s first line %q differs from search.svg's licence line %q", path, first, refFirst)
		}
		for _, want := range []string{`viewBox="0 0 24 24"`, `stroke="currentColor"`, `stroke-width="2"`} {
			if !strings.Contains(text, want) {
				t.Errorf("%s lacks %s", path, want)
			}
		}
		if strings.Contains(text, "<script") || strings.Contains(text, "href") || strings.Contains(text, "<text") {
			t.Errorf("%s holds a script, a link or text, which a mask glyph never carries (T-03-06)", path)
		}
		want := `url("/static/icons/` + name + `")`
		found := false
		for _, css := range sheets {
			if strings.Contains(css, want) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("no stylesheet masks %s with the literal %s", name, want)
		}
	}
}

// phase5Icons lists the two glyph files Phase 5 plan 09 adds for the level
// chips of the Official alerts page (UI-SPEC Design System: Extreme is
// octagon-alert, Severe is triangle-alert), both exempted through
// nonCategoryIcons above.
var phase5Icons = []string{"octagon-alert.svg", "triangle-alert.svg"}

// TestPhase5IconsRegisteredAndUsed (plan 05-09) holds the two level chip glyphs
// to the rules of TestPhase33IconsRegisteredAndUsed: each file exists, is
// registered in nonCategoryIcons, has the licence line of search.svg, is a plain
// stroke glyph and is drawn by a literal url("/static/icons/<name>") mask rule
// in official.css, so the exemption cannot hide an orphan.
func TestPhase5IconsRegisteredAndUsed(t *testing.T) {
	if len(phase5Icons) != 2 {
		t.Fatalf("phase5Icons holds %d names, want octagon-alert and triangle-alert", len(phase5Icons))
	}
	ref, err := fs.ReadFile(StaticFS, "static/icons/search.svg")
	if err != nil {
		t.Fatalf("reading the reference glyph static/icons/search.svg: %v", err)
	}
	refFirst, _, _ := strings.Cut(string(ref), "\n")
	sheet, err := fs.ReadFile(StaticFS, "static/css/official.css")
	if err != nil {
		t.Fatalf("reading static/css/official.css: %v", err)
	}
	for _, name := range phase5Icons {
		path := "static/icons/" + name
		raw, err := fs.ReadFile(StaticFS, path)
		if err != nil {
			t.Errorf("%s is missing from the embedded tree: %v", path, err)
			continue
		}
		if !nonCategoryIcons[path] {
			t.Errorf("%s is not registered in nonCategoryIcons", path)
		}
		text := string(raw)
		first, _, _ := strings.Cut(text, "\n")
		if first != refFirst {
			t.Errorf("%s first line %q differs from search.svg's licence line %q", path, first, refFirst)
		}
		for _, want := range []string{`viewBox="0 0 24 24"`, `stroke="currentColor"`, `stroke-width="2"`, `fill="none"`} {
			if !strings.Contains(text, want) {
				t.Errorf("%s lacks %s", path, want)
			}
		}
		if strings.Contains(text, "<script") || strings.Contains(text, "href") || strings.Contains(text, "<text") {
			t.Errorf("%s holds a script, a link or text, which a mask glyph never carries (T-03-06)", path)
		}
		want := `url("/static/icons/` + name + `")`
		if !strings.Contains(string(sheet), want) {
			t.Errorf("official.css does not mask %s with the literal %s", name, want)
		}
	}
}

// TestPhase34DesignTokensDeclaredOnce (plan 03.4-03, UI-SPEC Color and
// Typography) pins the new design tokens: each is declared exactly once on
// the light :root block of main.css with the contract value, and none is
// repeated in a dark source. The colour and shadow tokens are theme
// independent, the --shadow-popup precedent: the mockup draws them in the same
// fixed colours in both themes.
func TestPhase34DesignTokensDeclaredOnce(t *testing.T) {
	rules := parseCSSRules(p408ReadStatic(t, "static/css/main.css"))
	want := map[string]string{
		// 12px joins the spacing scale for card padding and the phone bar edge.
		"--space-12": "12px",
		// The 12px caption is limited to the closed list in UI-SPEC Typography.
		// Amended 2026-10-17 by Phase 3.4 plan 29 (visual audit finding 14): the
		// five sizes are rem, the same 12, 14, 16, 18 and 24px at the default
		// 16px, so the browser's text size setting scales the app.
		"--font-size-caption":   "0.75rem",
		"--font-size-label":     "0.875rem",
		"--font-size-body":      "1rem",
		"--font-size-heading":   "1.125rem",
		"--font-size-display":   "1.5rem",
		"--line-height-caption": "1.3",
		// The alert fill: bell badge, N new tag, unread dot, Call 112 buttons.
		"--color-alert-fill":    "#C0392B",
		"--color-on-alert-fill": "#FFFFFF",
		// The dark strip and the first time side panel, dark in both themes.
		"--color-notice-bg":      "#1A1D21",
		"--color-notice-text":    "#FFFFFF",
		"--color-notice-sub":     "#C9CDD1",
		"--color-notice-dim":     "#9CA3AF",
		"--color-notice-outline": "#4B4F55",
		"--color-notice-icon":    "#F5C451",
		// Phone sheet top edge, menus and bell list, windows.
		"--shadow-sheet":  "0 -2px 12px rgb(0 0 0 / 14%)",
		"--shadow-menu":   "0 4px 16px rgb(0 0 0 / 18%)",
		"--shadow-window": "0 12px 40px rgb(0 0 0 / 30%)",
	}
	counts := map[string]int{}
	values := map[string]string{}
	var darkDeclared []string
	for _, r := range rules {
		decls := declsOf(r.declBody)
		for name := range want {
			v, ok := decls[name]
			if !ok {
				continue
			}
			head := strings.TrimSpace(r.selectorHead)
			if head == ":root" && !isDarkMediaRootHead(r.selectorHead) {
				counts[name]++
				values[name] = v
			} else {
				darkDeclared = append(darkDeclared, name+" in "+head)
			}
		}
	}
	for name, v := range want {
		if counts[name] != 1 {
			t.Errorf("main.css declares %s %d times on :root, want exactly 1", name, counts[name])
			continue
		}
		if values[name] != v {
			t.Errorf("%s is %q, want %q", name, values[name], v)
		}
	}
	for _, d := range darkDeclared {
		t.Errorf("%s: a theme independent Phase 3.4 token must not be repeated in another source", d)
	}
	// The two bar heights are lengths declared on :root and in the 900px tier.
	for _, name := range []string{"--app-topbar-height", "--app-bottombar-height"} {
		n := 0
		for _, r := range rules {
			if _, ok := declsOf(r.declBody)[name]; ok {
				n++
			}
		}
		if n != 2 {
			t.Errorf("main.css declares %s %d times, want the phone value and the 900px value", name, n)
		}
	}
}

// phase3TrustGlyphIcons lists the Phase 3 glyph files exempted from the
// category walk through nonCategoryIcons. Plan 03-13 appends clock.svg and
// plan 03-17 appends x.svg and plan 03-22 appends chevron-down.svg, each
// together with its nonCategoryIcons entry.
// The exemption skips only the reverse walk in
// TestCategoryGlyphMaskRulesCoverEveryCategory, so an orphan or a typo in a
// mask path could hide behind it; TestPhase3TrustGlyphMasksReferenceEveryExemptIcon
// closes that gap.
var phase3TrustGlyphIcons = []string{"check.svg", "ban.svg", "shield-check.svg", "rotate-ccw.svg", "clock.svg", "x.svg", "chevron-down.svg"}

// TestCategoryGlyphMaskRulesCoverEveryCategory guards the 01-13 fix's own
// core claim: every category in Pinalert.CATEGORIES (the form list) and in
// Pinalert.RETIRED_CATEGORIES (rescue_needed, still carried by old stored
// reports) has exactly one CSS mask rule pointing at a real, committed icon
// file. Ten hand-written
// mask-source paths mean a single typo produces exactly one silently
// invisible glyph on the report modal's 3x3 grid — a defect a human
// visually scanning that grid would plausibly miss, and a test that only
// asserted "a rule exists per category" would pass right through it. This
// test resolves every mask source against the embedded icon tree and
// asserts set equality in both directions at every step, so neither a
// missing rule, an extra rule for a deleted category, an orphaned icon
// file, nor a rule pointing at a mistyped filename can pass silently.
//
// Honest limit of this test's claim, in the same spirit as this package's
// other CSS contract tests: static inspection proves the rules and files
// line up, but cannot prove a real browser paints a legible glyph in any of
// the six context/theme combinations this fix's objective describes — that
// is exactly what this plan's human-check verify step covers, and the two
// are complementary, not redundant.
func TestCategoryGlyphMaskRulesCoverEveryCategory(t *testing.T) {
	appJS, err := fs.ReadFile(StaticFS, "static/js/app.js")
	if err != nil {
		t.Fatalf("failed to read embedded static/js/app.js: %v", err)
	}

	formCategories := extractCategoryList(t, string(appJS), "var CATEGORIES = [")
	retiredCategories := extractCategoryList(t, string(appJS), "var RETIRED_CATEGORIES = [")
	if len(retiredCategories) == 0 {
		t.Fatalf("extracted zero retired categories from app.js's RETIRED_CATEGORIES array: stored " +
			"rescue_needed reports still render their glyph, so the retired list may not be empty")
	}
	// The two lists never share a slug: a category is either offered by the
	// form or retired for new reports, never both.
	inForm := map[string]bool{}
	for _, c := range formCategories {
		inForm[c] = true
	}
	for _, c := range retiredCategories {
		if inForm[c] {
			t.Errorf("category %q is in both CATEGORIES and RETIRED_CATEGORIES in app.js", c)
		}
	}
	// Old stored rows still render a retired glyph, so its rule must stay:
	// the set checked below is the union of the form list and the retired list.
	categories := append(append([]string{}, formCategories...), retiredCategories...)
	if len(categories) == 0 {
		t.Fatalf("extracted zero categories from app.js's CATEGORIES array — a parse that finds " +
			"nothing would make every assertion below vacuously true, which is the classic way a " +
			"contract test rots into decoration")
	}

	rules := collectGlyphMaskRules(t)

	// Set equality between the category list and the rule suffixes, in
	// BOTH directions: every category has a rule, and every rule names a
	// real category. A one-directional check would pass with a rule for a
	// category that no longer exists.
	categorySet := map[string]bool{}
	for _, c := range categories {
		categorySet[c] = true
	}
	ruleCategorySet := map[string]bool{}
	for _, r := range rules {
		ruleCategorySet[r.category] = true
	}
	for c := range categorySet {
		if !ruleCategorySet[c] {
			t.Errorf("category %q is declared in app.js's CATEGORIES array but has no "+
				".icon-glyph--%s mask rule in any shipped stylesheet", c, c)
		}
	}
	for c := range ruleCategorySet {
		if !categorySet[c] {
			t.Errorf("found a .icon-glyph--%s mask rule for a category that does not exist in "+
				"app.js's CATEGORIES array — a rule for a deleted category would otherwise ship as "+
				"dead weight forever", c)
		}
	}

	// Resolve every rule's mask source against the embedded icon tree, in
	// BOTH directions: every rule resolves to a file, and every icon file
	// in the tree is claimed by some rule. This is the assertion that
	// earns the test its keep — nine hand-written file paths means a
	// single typo produces exactly one silently invisible glyph.
	claimedIcons := map[string]bool{}
	for _, r := range rules {
		if r.maskSource == "" {
			t.Errorf("%s: .icon-glyph--%s rule has no unprefixed mask-image declaration to resolve",
				r.path, r.category)
			continue
		}
		iconPath := strings.TrimPrefix(r.maskSource, "/")
		if _, statErr := fs.Stat(StaticFS, iconPath); statErr != nil {
			t.Errorf("%s: .icon-glyph--%s rule's mask source %q does not resolve to a real file in "+
				"the embedded static tree — this is exactly how a single mistyped path yields one "+
				"silently invisible glyph on the 3x3 grid, which a human doing the visual check would "+
				"plausibly miss", r.path, r.category, r.maskSource)
			continue
		}
		claimedIcons[iconPath] = true
	}

	err = fs.WalkDir(StaticFS, "static/icons", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if nonCategoryIcons[path] {
			return nil
		}
		if !claimedIcons[path] {
			t.Errorf("%s: icon file exists in the embedded tree but is not claimed by any "+
				".icon-glyph--{category} mask rule", path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("failed to walk embedded static/icons: %v", err)
	}

	assertBaseGlyphRule(t)
	assertGlyphSizingAndNoOrphanedImageSelectors(t)
}

// TestPhase3TrustGlyphMasksReferenceEveryExemptIcon (A39, A12) proves each
// Phase 3 glyph file exempted from the category walk is a well formed Lucide
// file and is masked by a literal url pair in trust.css. The exemption skips
// only the reverse walk above, which is why this test exists: without it a
// typo in a mask path, or an orphaned file, would hide behind the exemption.
//
// Honest limit of this test's claim, in this file's style: static inspection
// proves the files and the rules line up, not that a browser paints them.
func TestPhase3TrustGlyphMasksReferenceEveryExemptIcon(t *testing.T) {
	if len(phase3TrustGlyphIcons) == 0 {
		t.Fatalf("phase3TrustGlyphIcons is empty, so every assertion below would pass vacuously")
	}

	refRaw, err := fs.ReadFile(StaticFS, "static/icons/circle-alert.svg")
	if err != nil {
		t.Fatalf("failed to read the reference glyph static/icons/circle-alert.svg: %v", err)
	}
	refFirstLine, _, _ := strings.Cut(string(refRaw), "\n")

	trustRaw, err := fs.ReadFile(StaticFS, "static/css/trust.css")
	if err != nil {
		t.Fatalf("failed to read embedded static/css/trust.css: %v", err)
	}
	trustRules := parseCSSRules(string(trustRaw))

	for _, name := range phase3TrustGlyphIcons {
		path := "static/icons/" + name
		raw, err := fs.ReadFile(StaticFS, path)
		if err != nil {
			t.Errorf("%s: listed in phase3TrustGlyphIcons but missing from the embedded tree: %v", path, err)
			continue
		}
		if !nonCategoryIcons[path] {
			t.Errorf("%s: listed in phase3TrustGlyphIcons but absent from nonCategoryIcons, so the "+
				"category walk would report it as an orphan", path)
		}
		text := string(raw)
		firstLine, _, _ := strings.Cut(text, "\n")
		if firstLine != refFirstLine {
			t.Errorf("%s: first line %q differs from circle-alert.svg's licence line %q", path, firstLine, refFirstLine)
		}
		if !strings.Contains(text, `viewBox="0 0 24 24"`) {
			t.Errorf("%s: missing viewBox=\"0 0 24 24\"", path)
		}
		if !strings.Contains(text, `stroke="currentColor"`) {
			t.Errorf("%s: missing stroke=\"currentColor\"", path)
		}
		if strings.Contains(text, "<script") || strings.Contains(text, "href") {
			t.Errorf("%s: contains <script or href, which a mask glyph must never carry (T-03-06)", path)
		}

		want := `url("/static/icons/` + name + `")`
		found := false
		for _, r := range trustRules {
			if strings.Contains(r.selectorHead, ".icon-glyph--") {
				continue
			}
			decls := declsOf(r.declBody)
			if decls["-webkit-mask-image"] == want && decls["mask-image"] == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%s: no rule in trust.css declares both -webkit-mask-image and mask-image as %s", path, want)
		}
	}
}

// ---------------------------------------------------------------------------
// TestBadgeGlyphContrastAcrossAgeStagesAndThemes (01-14 Task 2) and its
// resolver helpers.
// ---------------------------------------------------------------------------

// bareVarName parses a CSS value of the exact shape `var(--name)` and
// returns "--name". Returns ok=false for any other shape, including a
// var() with a fallback (see parseColorVarShape for that two-argument
// shape, used only by the glyph-foreground parser).
func bareVarName(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if !strings.HasPrefix(value, "var(") || !strings.HasSuffix(value, ")") {
		return "", false
	}
	inner := strings.TrimSpace(value[len("var(") : len(value)-1])
	if !strings.HasPrefix(inner, "--") {
		return "", false
	}
	return inner, true
}

// parseColorVarShape parses a `.icon-badge` `color` property value and
// accepts exactly the two shapes 01-14 Task 2 allows: a bare `var(--token)`
// (overrideName returned as ""), or `var(--override, var(--token))`. Any
// other shape returns ok=false. The override name is read out of the CSS
// here rather than hardcoded, so this test tracks a rename of the property
// instead of silently falling back to a stale name.
func parseColorVarShape(value string) (overrideName, baseTokenName string, ok bool) {
	value = strings.TrimSpace(value)
	if !strings.HasPrefix(value, "var(") || !strings.HasSuffix(value, ")") {
		return "", "", false
	}
	inner := value[len("var(") : len(value)-1]

	commaIdx := strings.Index(inner, ",")
	if commaIdx == -1 {
		name := strings.TrimSpace(inner)
		if !strings.HasPrefix(name, "--") {
			return "", "", false
		}
		return "", name, true
	}

	overrideName = strings.TrimSpace(inner[:commaIdx])
	if !strings.HasPrefix(overrideName, "--") {
		return "", "", false
	}
	fallback := strings.TrimSpace(inner[commaIdx+1:])
	if !strings.HasPrefix(fallback, "var(") || !strings.HasSuffix(fallback, ")") {
		return "", "", false
	}
	baseTokenName = strings.TrimSpace(fallback[len("var(") : len(fallback)-1])
	if !strings.HasPrefix(baseTokenName, "--") {
		return "", "", false
	}
	return overrideName, baseTokenName, true
}

// splitColorStop splits one `color-mix()` argument of the form
// " var(--x) 50%" into ("var(--x)", 50.0, true).
func splitColorStop(s string) (string, float64, bool) {
	fields := strings.Fields(s)
	if len(fields) != 2 {
		return "", 0, false
	}
	if !strings.HasSuffix(fields[1], "%") {
		return "", 0, false
	}
	pct, err := strconv.ParseFloat(strings.TrimSuffix(fields[1], "%"), 64)
	if err != nil {
		return "", 0, false
	}
	return fields[0], pct, true
}

// parseColorMixStops parses a `color-mix(in srgb, A P%, B Q%)` value into
// its two (colorRef, percent) stops. Returns ok=false for any other shape —
// the caller must t.Fatalf per this test's "any fourth form must fail
// loudly" contract, rather than silently deleting the pairing.
func parseColorMixStops(value string) (ref1 string, pct1 float64, ref2 string, pct2 float64, ok bool) {
	value = strings.TrimSpace(value)
	const prefix = "color-mix(in srgb,"
	if !strings.HasPrefix(value, prefix) || !strings.HasSuffix(value, ")") {
		return "", 0, "", 0, false
	}
	inner := value[len(prefix) : len(value)-1]
	parts := strings.SplitN(inner, ",", 2)
	if len(parts) != 2 {
		return "", 0, "", 0, false
	}
	ref1, pct1, ok1 := splitColorStop(strings.TrimSpace(parts[0]))
	ref2, pct2, ok2 := splitColorStop(strings.TrimSpace(parts[1]))
	if !ok1 || !ok2 {
		return "", 0, "", 0, false
	}
	return ref1, pct1, ref2, pct2, true
}

func parseHexRGB(t *testing.T, hex, context string) (int, int, int) {
	t.Helper()
	hex = strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(hex) != 6 {
		t.Fatalf("%s: color value %q is not a 6-digit hex color", context, hex)
	}
	r, err1 := strconv.ParseInt(hex[0:2], 16, 32)
	g, err2 := strconv.ParseInt(hex[2:4], 16, 32)
	b, err3 := strconv.ParseInt(hex[4:6], 16, 32)
	if err1 != nil || err2 != nil || err3 != nil {
		t.Fatalf("%s: color value %q could not be parsed as hex RGB", context, hex)
	}
	return int(r), int(g), int(b)
}

// mixHexSRGB implements `color-mix(in srgb, hex1 pct1%, hex2 pct2%)` as a
// weighted per-channel average of the gamma-encoded sRGB bytes — what
// `in srgb` interpolation means. It does NOT linearize first.
func mixHexSRGB(t *testing.T, hex1 string, pct1 float64, hex2 string, pct2 float64, context string) string {
	t.Helper()
	r1, g1, b1 := parseHexRGB(t, hex1, context)
	r2, g2, b2 := parseHexRGB(t, hex2, context)
	total := pct1 + pct2
	w1 := pct1 / total
	w2 := pct2 / total
	r := int(math.Round(float64(r1)*w1 + float64(r2)*w2))
	g := int(math.Round(float64(g1)*w1 + float64(g2)*w2))
	b := int(math.Round(float64(b1)*w1 + float64(b2)*w2))
	return fmt.Sprintf("#%02X%02X%02X", r, g, b)
}

// themeTokens maps a custom-property name (e.g. "--color-bg") to its hex
// value string as declared for one resolved theme.
type themeTokens map[string]string

// resolveColorRefHex resolves a color-mix() stop reference (a bare
// var(--name)) against either the current severity's --severity-base hex or
// the theme's token table.
func resolveColorRefHex(t *testing.T, ref, severityBaseHex string, tokens themeTokens, context string) string {
	t.Helper()
	name, ok := bareVarName(ref)
	if !ok {
		t.Fatalf("%s: color-mix() stop %q is not a bare var() reference", context, ref)
	}
	if name == "--severity-base" {
		return severityBaseHex
	}
	if hex, found := tokens[name]; found {
		return hex
	}
	t.Fatalf("%s: color-mix() stop references unknown token %q", context, name)
	return ""
}

// resolveSeverityCurrentHex resolves one .age-{stage}'s `--severity-current`
// declaration value to a final hex, supporting exactly the three forms this
// codebase's .age-* rules use: a passthrough of --severity-base, a
// passthrough of a token (e.g. --color-age-stale), or a two-stop
// `color-mix(in srgb, A P%, B Q%)`. Any fourth form is a t.Fatalf naming the
// value, per this test's "extend the resolver, don't delete the pairing"
// contract.
func resolveSeverityCurrentHex(t *testing.T, ageDeclValue, severityBaseHex string, tokens themeTokens, context string) string {
	t.Helper()
	value := strings.TrimSpace(ageDeclValue)

	if name, ok := bareVarName(value); ok {
		if name == "--severity-base" {
			return severityBaseHex
		}
		if hex, found := tokens[name]; found {
			return hex
		}
		t.Fatalf("%s: --severity-current references unknown token %q", context, name)
	}

	if strings.HasPrefix(value, "color-mix(") {
		ref1, pct1, ref2, pct2, ok := parseColorMixStops(value)
		if !ok {
			t.Fatalf("%s: --severity-current is a color-mix() but not in the recognized "+
				"`color-mix(in srgb, A P%%, B Q%%)` shape: %q", context, value)
		}
		hex1 := resolveColorRefHex(t, ref1, severityBaseHex, tokens, context)
		hex2 := resolveColorRefHex(t, ref2, severityBaseHex, tokens, context)
		return mixHexSRGB(t, hex1, pct1, hex2, pct2, context)
	}

	t.Fatalf("%s: --severity-current value %q is not one of the three recognized forms "+
		"(passthrough of --severity-base, passthrough of a token, or a color-mix()) — extend the "+
		"resolver rather than deleting this pairing", context, value)
	return ""
}

// resolveForegroundValueHex resolves a `.age-{stage}` override declaration's
// value (or, when no override exists for that stage, the base token's own
// value) to a hex. Accepts a literal hex or a bare var() reference.
func resolveForegroundValueHex(t *testing.T, value string, tokens themeTokens, context string) string {
	t.Helper()
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "#") {
		return value
	}
	if name, ok := bareVarName(value); ok {
		if hex, found := tokens[name]; found {
			return hex
		}
		t.Fatalf("%s: foreground value references unknown token %q", context, name)
	}
	t.Fatalf("%s: foreground value %q is neither a hex literal nor a bare var() reference", context, value)
	return ""
}

func srgbChannelToLinear(c float64) float64 {
	if c <= 0.03928 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

func relativeLuminance(t *testing.T, hex, context string) float64 {
	t.Helper()
	r, g, b := parseHexRGB(t, hex, context)
	rl := srgbChannelToLinear(float64(r) / 255.0)
	gl := srgbChannelToLinear(float64(g) / 255.0)
	bl := srgbChannelToLinear(float64(b) / 255.0)
	return 0.2126*rl + 0.7152*gl + 0.0722*bl
}

// wcagContrastRatio computes the standard WCAG relative-luminance contrast
// ratio (lighter+0.05)/(darker+0.05) between two hex colors.
func wcagContrastRatio(t *testing.T, hexA, hexB, context string) float64 {
	t.Helper()
	la := relativeLuminance(t, hexA, context)
	lb := relativeLuminance(t, hexB, context)
	lighter, darker := la, lb
	if lb > la {
		lighter, darker = lb, la
	}
	return (lighter + 0.05) / (darker + 0.05)
}

// isDarkMediaRootHead reports whether a rule's trimmed selector head is the
// `@media (prefers-color-scheme: dark) { :root` compound produced when
// splitting CSS text on its LAST opening brace: the media block's own open
// brace and :root's open brace both precede the declaration body, so the
// head retains the full "@media ... {" preamble followed by ":root". This
// is identified by its @media PREFIX and its trailing ":root" FIELD, not by
// a substring search for the word "dark" — both `prefers-color-scheme: dark`
// and `[data-theme="dark"]` contain that substring, and so would a stripped
// comment mentioning it, so a naive Contains check would misidentify a
// rule.
func isDarkMediaRootHead(head string) bool {
	trimmed := strings.TrimSpace(head)
	if !strings.HasPrefix(trimmed, "@media") {
		return false
	}
	fields := strings.Fields(trimmed)
	if len(fields) == 0 {
		return false
	}
	return fields[len(fields)-1] == ":root"
}

// extractThemeTokens walks every rule in mainCSSRules and buckets each
// needed custom property's value into one of the four theme SOURCES this
// codebase actually ships (not two): the base :root block and
// :root[data-theme="light"] both carry light values; the
// @media (prefers-color-scheme: dark) :root block and :root[data-theme="dark"]
// both carry dark values. Editing one member of a pair and not the other
// ships a fix that works for OS-preference users and not explicit-toggle
// users (or vice versa) — this is why both sources of each theme are kept
// separate here rather than merged, so the caller can assert pairwise
// equality.
func extractThemeTokens(rules []cssRule, needed []string) (light1, light2, dark1, dark2 themeTokens) {
	light1 = themeTokens{}
	light2 = themeTokens{}
	dark1 = themeTokens{}
	dark2 = themeTokens{}

	for _, r := range rules {
		var target *themeTokens
		switch {
		case r.selectorHead == ":root":
			target = &light1
		case r.selectorHead == `:root[data-theme="light"]`:
			target = &light2
		case r.selectorHead == `:root[data-theme="dark"]`:
			target = &dark2
		case isDarkMediaRootHead(r.selectorHead):
			target = &dark1
		default:
			continue
		}
		decls := declsOf(r.declBody)
		for _, name := range needed {
			if v, ok := decls[name]; ok {
				(*target)[name] = v
			}
		}
	}
	return
}

// cssRule is one parsed CSS rule: its trimmed selector head and its raw
// (untrimmed) declaration body.
type cssRule struct {
	selectorHead string
	declBody     string
}

// parseCSSRules splits raw CSS text (already comment-stripped) into one
// cssRule per rule, using this package's established split-on-last-brace
// idiom so a rule nested inside an at-rule (e.g. a media query) still
// parses with its at-rule preamble retained in the selector head rather
// than mistaken for part of the declaration body.
func parseCSSRules(raw string) []cssRule {
	text := stripCSSComments(raw)
	var rules []cssRule
	for chunk := range strings.SplitSeq(text, "}") {
		lastOpen := strings.LastIndex(chunk, "{")
		if lastOpen == -1 {
			continue
		}
		rules = append(rules, cssRule{
			selectorHead: strings.TrimSpace(chunk[:lastOpen]),
			declBody:     chunk[lastOpen+1:],
		})
	}
	return rules
}

// declsOf splits one rule's declaration body into a name->value map, keyed
// by the trimmed property name. Splitting on ";" is safe here because none
// of this package's parsed CSS values contain a literal semicolon.
func declsOf(declBody string) map[string]string {
	m := map[string]string{}
	for _, decl := range strings.Split(declBody, ";") {
		name, value, hasColon := strings.Cut(decl, ":")
		if !hasColon {
			continue
		}
		m[strings.TrimSpace(name)] = strings.TrimSpace(value)
	}
	return m
}

// ruleBySelector returns the first rule in rules whose trimmed selector
// head equals exactly want, or ok=false if none matches. Exact-head
// matching (never a substring search) is load-bearing for this test's
// glyph-foreground resolution: a wrongly-shaped fix that uses a compound
// selector (e.g. ".icon-badge.age-stale") or a descendant selector
// (e.g. ".report-row.age-stale .icon-badge") would satisfy a substring
// search for "age-stale" while covering only one of the two badge contexts
// (map.js:144 puts the age class on the badge itself; feed.js:169 puts it
// on the row ancestor) — with an exact-head match, those wrongly-shaped
// fixes leave the bare `.age-stale` rule undeclared, the resolver falls
// through to the base token, and the failing ratios this test exists to
// catch reappear as they should. A future reader must not "simplify" this
// into a strings.Contains call.
func ruleBySelector(rules []cssRule, want string) (cssRule, bool) {
	for _, r := range rules {
		if r.selectorHead == want {
			return r, true
		}
	}
	return cssRule{}, false
}

// TestBadgeGlyphContrastAcrossAgeStagesAndThemes closes 01-14 Mechanism 2:
// `.icon-badge` paints its glyph foreground against a `--severity-current`
// fill that the age ramp rewrites, without the foreground ever adapting —
// producing a genuine WCAG 1.4.11 point-contrast failure once a report
// desaturates (see .planning/debug/category-glyph-legibility.md). This test
// resolves both sides of every one of the 3 severities x 3 age stages x 2
// themes = 18 pairings statically from the shipped CSS and asserts each
// clears the 3.0:1 graphical-object floor.
//
// The resolution is built in five layers: (1) theme token tables, asserted
// pairwise-equal across each theme's two sources; (2) badge fill per
// severity/age stage, resolved from the shipped .sev-* and .age-* rules
// rather than hardcoding the ramp; (3) glyph foreground per age stage,
// parsed from .icon-badge's own `color` declaration and each .age-{stage}
// rule's EXACT selector head (see ruleBySelector's doc comment for why this
// must never become a substring search); (4) standard WCAG contrast;
// (5) the 18-pairing matrix itself.
//
// Honest limit of this test's claim, in the same spirit as this package's
// other CSS contract tests: point contrast is a NECESSARY condition for a
// readable glyph, not a SUFFICIENT one — it says nothing about whether the
// glyph's shape is identifiable at a glance. 01-14 also shipped
// TestCategoryGlyphInkCoverageAcrossRenderContexts, a stroke-width floor,
// on the theory that hairline-thin stroke art was the dominant legibility
// factor (Mechanism 1). A follow-up UAT retest (see
// .planning/phases/01-foundation-report-map/01-UAT.md) found the thicker
// stroke alone did not fix the modal category grid's reported illegibility
// — what fixed it was raising the unselected tile glyph's color from
// --color-text-muted to --color-text (a direct, un-gated fix; see
// .category-tile .icon-glyph in static/css/main.css). The icons were
// reverted to their original stroke-width (2) since the thicker stroke
// was an unwanted, unrequested side effect on the map-pin/feed-row badge
// contexts, and TestCategoryGlyphInkCoverageAcrossRenderContexts was
// removed with it — it asserted a floor this project deliberately reverted
// below, and 01-REVIEW.md's WR-05 had already found its per-context
// assertions added little independent verification. Shape identifiability
// at a glance remains covered only by 01-14 Task 3's human-check.
func TestBadgeGlyphContrastAcrossAgeStagesAndThemes(t *testing.T) {
	mainRaw, err := fs.ReadFile(StaticFS, "static/css/main.css")
	if err != nil {
		t.Fatalf("failed to read embedded static/css/main.css: %v", err)
	}
	rules := parseCSSRules(string(mainRaw))

	// --- Layer 1: token tables ---
	neededTokens := []string{
		"--color-bg",
		"--color-text",
		"--color-severity-low",
		"--color-severity-medium",
		"--color-severity-critical",
		"--color-age-stale",
	}
	light1, light2, dark1, dark2 := extractThemeTokens(rules, neededTokens)

	for _, name := range neededTokens {
		v1, ok1 := light1[name]
		v2, ok2 := light2[name]
		if !ok1 || !ok2 {
			t.Fatalf("token %s not declared in both light sources (:root=%v present, "+
				":root[data-theme=light]=%v present)", name, ok1, ok2)
		}
		if v1 != v2 {
			t.Errorf("token %s mismatched between :root (%s) and :root[data-theme=\"light\"] (%s) — "+
				"a half-applied theme edit works for one light-mode entry path and not the other",
				name, v1, v2)
		}

		d1, dok1 := dark1[name]
		d2, dok2 := dark2[name]
		if !dok1 || !dok2 {
			t.Fatalf("token %s not declared in both dark sources (media block=%v present, "+
				":root[data-theme=dark]=%v present)", name, dok1, dok2)
		}
		if d1 != d2 {
			t.Errorf("token %s mismatched between the dark media block (%s) and "+
				":root[data-theme=\"dark\"] (%s) — a half-applied theme edit works for OS-preference "+
				"users and not explicit-toggle users, or vice versa", name, d1, d2)
		}
	}

	lightTokens := light1
	darkTokens := dark1

	// --- Layer 2 setup: --severity-base per severity ---
	severities := []string{"low", "medium", "critical"}
	severityBaseTokenName := map[string]string{}
	for _, sev := range severities {
		selector := ".sev-" + sev
		r, ok := ruleBySelector(rules, selector)
		if !ok {
			t.Fatalf("no exact %q rule found in static/css/main.css", selector)
		}
		decls := declsOf(r.declBody)
		val, ok := decls["--severity-base"]
		if !ok {
			t.Fatalf("%s: rule declares no --severity-base", selector)
		}
		name, ok := bareVarName(val)
		if !ok {
			t.Fatalf("%s: --severity-base value %q is not a bare var() reference", selector, val)
		}
		severityBaseTokenName[sev] = name
	}

	// --- Layer 3 setup: glyph foreground shape from .icon-badge ---
	badgeRule, ok := ruleBySelector(rules, ".icon-badge")
	if !ok {
		t.Fatalf("no exact %q rule found in static/css/main.css", ".icon-badge")
	}
	badgeDecls := declsOf(badgeRule.declBody)
	colorVal, ok := badgeDecls["color"]
	if !ok {
		t.Fatalf(".icon-badge declares no `color` property")
	}
	overrideName, baseTokenName, ok := parseColorVarShape(colorVal)
	if !ok {
		t.Fatalf(".icon-badge `color: %s` is not one of the two recognized shapes "+
			"(bare var(--token), or var(--override, var(--token)))", colorVal)
	}
	if overrideName == "" {
		t.Fatalf(".icon-badge `color: %s` is a bare var() with no override — Task 2 requires the "+
			"var(--override, var(--token)) shape so the age ramp can override the foreground per stage",
			colorVal)
	}

	ageStages := []string{"fresh", "aging", "stale"}
	ageSeverityCurrentValue := map[string]string{}
	ageOverrideValue := map[string]string{} // stage -> override decl value; absent if not declared
	for _, stage := range ageStages {
		selector := ".age-" + stage
		r, ok := ruleBySelector(rules, selector)
		if !ok {
			t.Fatalf("no exact %q rule found in static/css/main.css", selector)
		}
		decls := declsOf(r.declBody)
		sc, ok := decls["--severity-current"]
		if !ok {
			t.Fatalf("%s: rule declares no --severity-current", selector)
		}
		ageSeverityCurrentValue[stage] = sc

		if v, ok := decls[overrideName]; ok {
			ageOverrideValue[stage] = v
		}
		// Deliberately no else: a stage that declares no override
		// property is the intended fall-through-to-base-token case (this
		// is exactly .age-fresh's expected shape), not a parse failure.
	}

	// --- Layers 4-5: resolve and assert the 18-pairing matrix ---
	themes := []struct {
		name   string
		tokens themeTokens
	}{
		{"light", lightTokens},
		{"dark", darkTokens},
	}

	var ran int
	t.Logf("severity | stage | theme | fill | fg | ratio")
	for _, sev := range severities {
		baseTokenNameForSev := severityBaseTokenName[sev]
		for _, stage := range ageStages {
			for _, th := range themes {
				context := fmt.Sprintf("severity=%s stage=%s theme=%s", sev, stage, th.name)

				severityBaseHex, found := th.tokens[baseTokenNameForSev]
				if !found {
					t.Fatalf("%s: severity base token %q not found in %s token table",
						context, baseTokenNameForSev, th.name)
				}

				fillHex := resolveSeverityCurrentHex(t, ageSeverityCurrentValue[stage], severityBaseHex, th.tokens, context)

				var fgHex string
				if overrideVal, ok := ageOverrideValue[stage]; ok {
					fgHex = resolveForegroundValueHex(t, overrideVal, th.tokens, context)
				} else {
					baseHex, found := th.tokens[baseTokenName]
					if !found {
						t.Fatalf("%s: base foreground token %q not found in %s token table",
							context, baseTokenName, th.name)
					}
					fgHex = baseHex
				}

				ratio := wcagContrastRatio(t, fillHex, fgHex, context)
				ran++
				t.Logf("%-8s | %-6s | %-5s | %s | %s | %.2f:1", sev, stage, th.name, fillHex, fgHex, ratio)

				if ratio < 3.0 {
					t.Errorf("%s: badge glyph foreground %s against fill %s computes to %.2f:1, "+
						"below WCAG 1.4.11's 3.0:1 graphical-object floor", context, fgHex, fillHex, ratio)
				}
			}
		}
	}

	if ran != 18 {
		t.Fatalf("expected to evaluate exactly 18 severity x age-stage x theme pairings, evaluated %d — "+
			"the matrix loop's own bounds may have changed", ran)
	}

	// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-14, D-17,
	// UI-SPEC 2e): the disputed pin is the grey --color-age-stale fill with a
	// --color-text glyph on the laptop badge (the rule is pinned by
	// TestDisputedPinGrey in sheet_contract_test.go), so that pair is resolved
	// in both themes and held to the same 3.0:1 graphical-object floor. The
	// Phase 3.1 and Phase 4 hands-on tests are walked on this layout after Phase
	// 3.4 is built.
	for _, th := range themes {
		context := fmt.Sprintf("disputed pin theme=%s", th.name)
		fillHex, fillOK := th.tokens["--color-age-stale"]
		fgHex, fgOK := th.tokens["--color-text"]
		if !fillOK || !fgOK {
			t.Fatalf("%s: --color-age-stale or --color-text missing from the %s token table", context, th.name)
		}
		ratio := wcagContrastRatio(t, fillHex, fgHex, context)
		t.Logf("disputed | - | %-5s | %s | %s | %.2f:1", th.name, fillHex, fgHex, ratio)
		if ratio < 3.0 {
			t.Errorf("%s: glyph %s against the grey fill %s computes to %.2f:1, below the 3.0:1 floor",
				context, fgHex, fillHex, ratio)
		}
	}
}

// ---------------------------------------------------------------------------
// TestProvisionalDimmingIsPerceptiblyDistinctFromLive (gap-closure plan
// 02-13, UAT Test 5) and its own chroma helper.
// ---------------------------------------------------------------------------

// chromaOf returns a hex color's chroma as the difference between its
// largest and smallest sRGB channel (0-255 scale). This is the primary
// perceptual-distance measure below: it is theme-symmetric, unlike WCAG
// luminance (which light mode's near-white stale token defeats — see the
// luminance assertion's own comment for why), and it is the direct numeric
// expression of "desaturated", the word both D-09 and 02-UI-SPEC.md use for
// this treatment.
func chromaOf(t *testing.T, hex, context string) float64 {
	t.Helper()
	r, g, b := parseHexRGB(t, hex, context)
	maxC, minC := r, r
	if g > maxC {
		maxC = g
	}
	if b > maxC {
		maxC = b
	}
	if g < minC {
		minC = g
	}
	if b < minC {
		minC = b
	}
	return float64(maxC - minC)
}

// TestProvisionalDimmingIsPerceptiblyDistinctFromLive closes the coverage
// gap .planning/debug/provisional-dimming-not-perceptible.md's diagnosis
// names directly: the only prior guard on .vis-provisional's strength,
// TestVisibilityCascadeOverridesAgeRamp, asserted the value stayed
// string-equal to .age-aging's own value, never that either was far enough
// from the undimmed baseline to see. A human reported (UAT Test 5,
// 2026-09-21) that the Provisional dimming was imperceptible on both the
// feed row and the map pin badge, in dark mode.
//
// Root cause, per the diagnosis: nothing was broken. applyVisibilityClass
// reached the right element on both surfaces with the right cascade order
// the whole time — the shipped 50/50 color-mix() simply produced too small
// a perceptual delta (WCAG luminance ratio ~1.9-2.0:1 in dark mode, ~1.46:1
// in light mode) against the undimmed severity color, worse than half the
// strength of this app's own strongest existing desaturation step
// (Fresh-to-Stale, ~4.29:1 dark). This test guards the strength directly so
// that gap cannot silently reopen.
//
// Honest limit, in the same spirit as this package's other CSS contract
// tests: static resolution of the shipped stylesheet proves the declared
// colours are far enough apart by two independent measures; it cannot prove
// a person perceives the difference on their own screen, which is what the
// human check in 02-13-PLAN.md exists for. It also says nothing about the
// Leaflet popup box, which carries no severity-coloured element at all by
// design (the diagnosis's own popup-ambiguity finding).
func TestProvisionalDimmingIsPerceptiblyDistinctFromLive(t *testing.T) {
	mainRaw, err := fs.ReadFile(StaticFS, "static/css/main.css")
	if err != nil {
		t.Fatalf("failed to read embedded static/css/main.css: %v", err)
	}
	mainRules := parseCSSRules(string(mainRaw))

	trustRaw, err := fs.ReadFile(StaticFS, "static/css/trust.css")
	if err != nil {
		t.Fatalf("failed to read embedded static/css/trust.css: %v", err)
	}
	trustRules := parseCSSRules(string(trustRaw))

	// --- Layer 1: token tables, asserted pairwise-equal exactly as
	// TestBadgeGlyphContrastAcrossAgeStagesAndThemes does and for the same
	// documented reason: editing one member of a theme pair and not the
	// other ships a fix for half the readers.
	neededTokens := []string{
		"--color-severity-low",
		"--color-severity-medium",
		"--color-severity-critical",
		"--color-age-stale",
		"--color-surface",
		"--color-text",
		"--color-bg",
		"--color-border",
	}
	light1, light2, dark1, dark2 := extractThemeTokens(mainRules, neededTokens)
	for _, name := range neededTokens {
		v1, ok1 := light1[name]
		v2, ok2 := light2[name]
		if !ok1 || !ok2 {
			t.Fatalf("token %s not declared in both light sources (:root=%v present, "+
				":root[data-theme=light]=%v present)", name, ok1, ok2)
		}
		if v1 != v2 {
			t.Errorf("token %s mismatched between :root (%s) and :root[data-theme=\"light\"] (%s) — "+
				"a half-applied theme edit works for one light-mode entry path and not the other",
				name, v1, v2)
		}

		d1, dok1 := dark1[name]
		d2, dok2 := dark2[name]
		if !dok1 || !dok2 {
			t.Fatalf("token %s not declared in both dark sources (media block=%v present, "+
				":root[data-theme=dark]=%v present)", name, dok1, dok2)
		}
		if d1 != d2 {
			t.Errorf("token %s mismatched between the dark media block (%s) and "+
				":root[data-theme=\"dark\"] (%s) — a half-applied theme edit works for OS-preference "+
				"users and not explicit-toggle users, or vice versa", name, d1, d2)
		}
	}
	lightTokens := light1
	darkTokens := dark1

	// --- Layer 2: --severity-base per severity, same lookup
	// TestBadgeGlyphContrastAcrossAgeStagesAndThemes uses.
	severities := []string{"low", "medium", "critical"}
	severityBaseTokenName := map[string]string{}
	for _, sev := range severities {
		selector := ".sev-" + sev
		r, ok := ruleBySelector(mainRules, selector)
		if !ok {
			t.Fatalf("no exact %q rule found in static/css/main.css", selector)
		}
		val, ok := declsOf(r.declBody)["--severity-base"]
		if !ok {
			t.Fatalf("%s: rule declares no --severity-base", selector)
		}
		name, ok := bareVarName(val)
		if !ok {
			t.Fatalf("%s: --severity-base value %q is not a bare var() reference", selector, val)
		}
		severityBaseTokenName[sev] = name
	}

	// --- Layer 3: undimmed baseline (.age-fresh, main.css) and dimmed fill
	// (.vis-provisional, trust.css), both resolved with the same
	// resolveSeverityCurrentHex the 18-pairing matrix above uses.
	ageFreshRule, ok := ruleBySelector(mainRules, ".age-fresh")
	if !ok {
		t.Fatalf("no exact %q rule found in static/css/main.css", ".age-fresh")
	}
	undimmedValue, ok := declsOf(ageFreshRule.declBody)["--severity-current"]
	if !ok {
		t.Fatalf(".age-fresh declares no --severity-current")
	}

	provisionalRule, ok := ruleBySelector(trustRules, ".vis-provisional")
	if !ok {
		t.Fatalf("no exact %q rule found in static/css/trust.css", ".vis-provisional")
	}
	provisionalDecls := declsOf(provisionalRule.declBody)
	dimmedValue, ok := provisionalDecls["--severity-current"]
	if !ok {
		t.Fatalf(".vis-provisional declares no --severity-current")
	}

	hiddenRule, ok := ruleBySelector(trustRules, ".vis-hidden")
	if !ok {
		t.Fatalf("no exact %q rule found in static/css/trust.css", ".vis-hidden")
	}
	hiddenSeverityCurrentValue, ok := declsOf(hiddenRule.declBody)["--severity-current"]
	if !ok {
		t.Fatalf(".vis-hidden declares no --severity-current")
	}

	// --- Layer 3b: glyph-foreground resolution shape, mirrors
	// TestBadgeGlyphContrastAcrossAgeStagesAndThemes's own setup by reading
	// .icon-badge's own `color` declaration for the override/fallback token
	// names. Before this test, nothing guarded the glyph against a change
	// to the Provisional fill specifically: the 18-pairing matrix above
	// covers severities crossed with age stages only, and .vis-provisional
	// is outside that matrix entirely.
	badgeRule, ok := ruleBySelector(mainRules, ".icon-badge")
	if !ok {
		t.Fatalf("no exact %q rule found in static/css/main.css", ".icon-badge")
	}
	badgeColorVal, ok := declsOf(badgeRule.declBody)["color"]
	if !ok {
		t.Fatalf(".icon-badge declares no `color` property")
	}
	glyphOverrideName, glyphBaseTokenName, ok := parseColorVarShape(badgeColorVal)
	if !ok || glyphOverrideName == "" {
		t.Fatalf(".icon-badge `color: %s` is not the recognized var(--override, var(--token)) shape",
			badgeColorVal)
	}

	themes := []struct {
		name     string
		tokens   themeTokens
		lumFloor float64
	}{
		{"dark", darkTokens, 2.8},
		{"light", lightTokens, 1.65},
	}

	var ranChroma, ranLum, ranGlyph, ranDistinct int
	for _, sev := range severities {
		baseTokenNameForSev := severityBaseTokenName[sev]
		for _, th := range themes {
			context := fmt.Sprintf("severity=%s theme=%s", sev, th.name)

			severityBaseHex, found := th.tokens[baseTokenNameForSev]
			if !found {
				t.Fatalf("%s: severity base token %q not found in %s token table",
					context, baseTokenNameForSev, th.name)
			}

			undimmedHex := resolveSeverityCurrentHex(t, undimmedValue, severityBaseHex, th.tokens, context)
			dimmedHex := resolveSeverityCurrentHex(t, dimmedValue, severityBaseHex, th.tokens, context)

			// --- Assertion A (primary): colourfulness drop. Theme-symmetric
			// and the direct numeric expression of "desaturated" — see this
			// test's own doc comment.
			undimmedChroma := chromaOf(t, undimmedHex, context)
			dimmedChroma := chromaOf(t, dimmedHex, context)
			ranChroma++
			if undimmedChroma == 0 {
				t.Fatalf("%s: undimmed fill %s has zero chroma — cannot compute a ratio", context, undimmedHex)
			}
			chromaRatio := dimmedChroma / undimmedChroma
			if chromaRatio > 0.30 {
				t.Errorf("%s: Provisional fill %s retains %.2f of undimmed fill %s's chroma "+
					"(dimmed chroma %.1f vs undimmed chroma %.1f) — exceeds the 0.30 ceiling. A "+
					"Provisional badge must read as visibly drained of colour, not merely computably "+
					"different (UAT Test 5, 2026-09-21)",
					context, dimmedHex, chromaRatio, undimmedHex, dimmedChroma, undimmedChroma)
			}

			// --- Assertion C: glyph legibility against the dimmed fill —
			// the regression this change could cause.
			var fgHex string
			if overrideVal, ok := provisionalDecls[glyphOverrideName]; ok {
				fgHex = resolveForegroundValueHex(t, overrideVal, th.tokens, context)
			} else {
				baseHex, found := th.tokens[glyphBaseTokenName]
				if !found {
					t.Fatalf("%s: glyph base foreground token %q not found in %s token table",
						context, glyphBaseTokenName, th.name)
				}
				fgHex = baseHex
			}
			ranGlyph++
			glyphRatio := wcagContrastRatio(t, dimmedHex, fgHex, context)
			if glyphRatio < 3.0 {
				t.Errorf("%s: badge glyph foreground %s against Provisional fill %s computes to "+
					"%.2f:1, below WCAG 1.4.11's 3.0:1 graphical-object floor", context, fgHex, dimmedHex, glyphRatio)
			}

			// --- Assertion D: Provisional stays distinguishable from
			// Hidden. UAT Test 2 confirmed the Hidden outline treatment
			// correct on both surfaces, and a fix that made Provisional
			// indistinguishable from Hidden would trade one closed gap for
			// one reopened.
			hiddenHex := resolveSeverityCurrentHex(t, hiddenSeverityCurrentValue, severityBaseHex, th.tokens, context)
			hiddenChroma := chromaOf(t, hiddenHex, context)
			ranDistinct++
			if dimmedChroma <= hiddenChroma {
				t.Errorf("%s: Provisional fill %s (chroma %.1f) is not strictly more colourful than "+
					"Hidden fill %s (chroma %.1f)", context, dimmedHex, dimmedChroma, hiddenHex, hiddenChroma)
			}

			// --- Assertion B (supporting): luminance distance, honest
			// per-theme floors, low and medium severities only. A critical
			// or rescue-needed report can never be Provisional (D-06's
			// bypass rung sits above the dispute and confirmation rungs in
			// internal/service/visibility.go's Resolve()), so a Provisional
			// critical badge is not a renderable state and holding it to a
			// floor would constrain a colour nobody can see.
			//
			// The two floors differ because the palette itself is
			// asymmetric, not because the claim is weaker in light mode: in
			// light mode --color-age-stale is a near-white grey, so mixing
			// toward it RAISES luminance while the severity colour is
			// mid-dark — even a 100% mix reaches only about 2:1 there, so a
			// 3:1 floor is not achievable in light mode with the tokens
			// this app ships, and writing one would be a test that can only
			// be satisfied by inventing a token this file forbids. These
			// floors sit just below what the chosen mix ratio actually
			// achieves, so they catch a weakening without pretending to a
			// standard the palette cannot meet — Assertion A (chroma) is
			// what actually carries the perceptual claim in light mode.
			// Reference point: this app's own strongest existing
			// desaturation step, Fresh-to-Stale at a full mix, measures
			// about 4.3:1 in dark mode; this test does not claim that step
			// was ever independently confirmed as perceptible, only that it
			// is this app's own in-app comparison point, not a validated
			// standard.
			if sev == "low" || sev == "medium" {
				ranLum++
				lumRatio := wcagContrastRatio(t, undimmedHex, dimmedHex, context)
				if lumRatio < th.lumFloor {
					t.Errorf("%s: undimmed fill %s vs Provisional fill %s computes to %.2f:1 "+
						"luminance contrast, below the %.2f:1 floor for %s mode",
						context, undimmedHex, dimmedHex, lumRatio, th.lumFloor, th.name)
				}
			}
		}
	}

	if ranChroma != 6 {
		t.Fatalf("expected to evaluate exactly 6 severity x theme chroma pairings (3 severities x "+
			"2 themes), evaluated %d — the matrix loop's own bounds may have changed", ranChroma)
	}
	if ranLum != 4 {
		t.Fatalf("expected to evaluate exactly 4 severity x theme luminance pairings (2 severities "+
			"x 2 themes), evaluated %d — the matrix loop's own bounds may have changed", ranLum)
	}
	if ranGlyph != 6 {
		t.Fatalf("expected to evaluate exactly 6 severity x theme glyph pairings, evaluated %d", ranGlyph)
	}
	if ranDistinct != 6 {
		t.Fatalf("expected to evaluate exactly 6 severity x theme Hidden-distinctness pairings, "+
			"evaluated %d", ranDistinct)
	}

	// --- Assertion D (tint half): .vis-provisional's --severity-tint must
	// never be the literal "transparent" .vis-hidden declares — collapsing
	// the two would regress a Hidden behaviour UAT Test 2 confirmed
	// correct. Checked only if declared: before this plan's Task 2,
	// .vis-provisional declares no --severity-tint at all, which is a
	// different state from declaring it exactly "transparent" (and is
	// itself the feed-row-only confound the diagnosis named — the row's
	// background wash stays a full-strength severity tint while the border
	// dims, which Task 2 fixes by declaring a neutral, non-transparent
	// value here).
	if tintVal, ok := provisionalDecls["--severity-tint"]; ok && strings.TrimSpace(tintVal) == "transparent" {
		t.Errorf(".vis-provisional's --severity-tint must not be the literal \"transparent\" value "+
			".vis-hidden declares — that would make a Provisional row's background indistinguishable "+
			"from a Hidden row's, found %q", tintVal)
	}
}

// TestLocationSearchHiddenGuards is TestModalBackdropHiddenGuard's own
// machinery two selectors over (plan 07-02): the location search dropdown
// (#location-search-results) and its inline status line
// (#location-search-status) both ship `hidden` in index.html.tmpl and are
// only ever revealed by plan 07-04's JavaScript clearing that attribute —
// exactly the shape that bit the modal backdrop in Phase 1 (a live UAT
// blocker), because the browser's native `[hidden] { display: none }` rule
// is user-agent origin and loses to any author-origin `display` declaration
// at equal specificity. Without a `:not([hidden])` guard on every rule that
// sets `display` on either selector, that element ships permanently
// visible.
func TestLocationSearchHiddenGuards(t *testing.T) {
	const guard = ":not([hidden])"
	selectors := []string{"#location-search-results", "#location-search-status"}
	sawGuarded := map[string]bool{}

	err := fs.WalkDir(StaticFS, "static/css", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".css") {
			return nil
		}

		raw, err := fs.ReadFile(StaticFS, path)
		if err != nil {
			return err
		}

		text := stripCSSComments(string(raw))

		for chunk := range strings.SplitSeq(text, "}") {
			lastOpen := strings.LastIndex(chunk, "{")
			if lastOpen == -1 {
				continue
			}
			selectorHead := chunk[:lastOpen]
			declBody := chunk[lastOpen+1:]

			for _, sel := range selectors {
				if !strings.Contains(selectorHead, sel) {
					continue
				}
				if !strings.Contains(declBody, "display") {
					continue
				}

				if strings.Contains(selectorHead, guard) {
					if path == "static/css/modal.css" {
						sawGuarded[sel] = true
					}
					continue
				}

				t.Errorf(
					"%s: found a rule setting `display` on %s without a %q guard — selector head: %q",
					path, sel, guard, strings.TrimSpace(selectorHead),
				)
			}
		}

		return nil
	})
	if err != nil {
		t.Fatalf("failed to walk embedded static/css: %v", err)
	}

	for _, sel := range selectors {
		if !sawGuarded[sel] {
			t.Fatalf("expected static/css/modal.css to contain at least one guarded %s%s selector — found none (the rule may have been deleted outright)", sel, guard)
		}
	}
}

// TestLocationSearchDropdownStacking asserts the location search dropdown
// clears Leaflet's own maximum pane z-index (1000), and that the discard
// confirmation overlay always paints above the dropdown — so an open
// suggestion list can never obscure the "Discard this report?" question
// (plan 07-02).
func TestLocationSearchDropdownStacking(t *testing.T) {
	raw, err := fs.ReadFile(StaticFS, "static/css/modal.css")
	if err != nil {
		t.Fatalf("failed to read embedded static/css/modal.css: %v", err)
	}
	rules := parseCSSRules(string(raw))

	dropdownRule, ok := ruleBySelector(rules, "#location-search-results:not([hidden])")
	if !ok {
		t.Fatalf("no exact %q rule found in static/css/modal.css", "#location-search-results:not([hidden])")
	}
	discardRule, ok := ruleBySelector(rules, "#discard-confirm:not([hidden])")
	if !ok {
		t.Fatalf("no exact %q rule found in static/css/modal.css", "#discard-confirm:not([hidden])")
	}

	dropdownDecls := declsOf(dropdownRule.declBody)
	discardDecls := declsOf(discardRule.declBody)

	dropdownZStr, ok := dropdownDecls["z-index"]
	if !ok {
		t.Fatalf("#location-search-results:not([hidden]) declares no z-index")
	}
	discardZStr, ok := discardDecls["z-index"]
	if !ok {
		t.Fatalf("#discard-confirm:not([hidden]) declares no z-index")
	}

	dropdownZ, err := strconv.Atoi(dropdownZStr)
	if err != nil {
		t.Fatalf("could not parse dropdown z-index %q as an integer: %v", dropdownZStr, err)
	}
	discardZ, err := strconv.Atoi(discardZStr)
	if err != nil {
		t.Fatalf("could not parse discard overlay z-index %q as an integer: %v", discardZStr, err)
	}

	const leafletMaxPaneZIndex = 1000
	if dropdownZ <= leafletMaxPaneZIndex {
		t.Errorf("#location-search-results:not([hidden]) z-index = %d, want strictly greater than "+
			"Leaflet's own maximum pane z-index (%d) so the dropdown is never painted under the modal map",
			dropdownZ, leafletMaxPaneZIndex)
	}
	if discardZ <= dropdownZ {
		t.Errorf("#discard-confirm:not([hidden]) z-index = %d, want strictly greater than the dropdown's "+
			"z-index (%d) so a confirmation dialog is never obscured by a suggestion list", discardZ, dropdownZ)
	}
}
