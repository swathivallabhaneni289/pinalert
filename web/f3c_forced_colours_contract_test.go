package web

// f3c_forced_colours_contract_test.go pins quick 261124-f3c part 3 (Phase 9
// check 4.2): every mask icon has a forced colours rule. A mask icon is a
// coloured box behind a mask, and a forced colours theme replaces a background
// colour with Canvas, so an icon with no rule paints Canvas on Canvas and
// vanishes. The light and dark switch, the person button and its menu items,
// and the category icons of the profile rows did. Each rule that draws a mask
// from a url is listed below with the forced colours rule that colours it; a
// new mask icon fails here until it gets one. Helpers carry the prefix f3c.

import (
	"strings"
	"testing"
)

// f3cCover names the forced colours rule that colours an icon: the file and
// the exact head inside @media (forced-colors: active).
type f3cCover struct{ file, head string }

var (
	f3cAppIcon  = f3cCover{"app-bar.css", ".app-icon"}
	f3cAuthIcon = f3cCover{"auth.css", ".auth-icon"}
	f3cGlyph    = f3cCover{"main.css", ".icon-glyph"}
	f3cComments = ".leaflet-container .report-page .comments "
	// Amended 2026-12-02 (owner, quick 261202-pmr): the profile's glyph rule.
	f3cPersonGlyphs = ".person-bell__icon, .person-more__icon, .person-menu__item::before"
)

// f3cMaskCovers maps every mask icon head (file and head) to its cover. The
// .app-icon cover lives in app-bar.css beside the .app-icon base, so it reaches
// every page that draws an .app-icon at all.
var f3cMaskCovers = map[string]f3cCover{
	"activity.css|main.profile-page .app-icon--check-circle": f3cAppIcon,
	"activity.css|main.profile-page .app-icon--circle-x":     f3cAppIcon,
	"activity.css|main.profile-page .app-icon--history":      f3cAppIcon,
	"app-bar.css|.app-icon--map-pin":                         f3cAppIcon,
	"app-bar.css|.app-icon--megaphone":                       f3cAppIcon,
	"app-bar.css|.app-icon--user":                            f3cAppIcon,
	"app-bar.css|.app-icon--circle-plus":                     f3cAppIcon,
	"app-bar.css|.app-icon--shield-check":                    f3cAppIcon,
	"app-bar.css|.app-icon--settings":                        f3cAppIcon,
	"app-bar.css|.app-icon--plus":                            f3cAppIcon,
	"app-bar.css|.app-icon--arrow-left":                      f3cAppIcon,
	"app-bar.css|.app-icon--bell":                            f3cAppIcon,
	"app-bar.css|.app-icon--x":                               f3cAppIcon,
	"app-bar.css|.app-icon--chevron-right":                   f3cAppIcon,
	"auth.css|.auth-icon--mail":                              f3cAuthIcon,
	"auth.css|.auth-icon--lock":                              f3cAuthIcon,
	"auth.css|.auth-icon--shield-check":                      f3cAuthIcon,
	"auth.css|.auth-icon--circle-alert":                      f3cAuthIcon,
	"auth.css|.auth-icon--check-circle":                      f3cAuthIcon,
	"auth.css|.auth-icon--user":                              f3cAuthIcon,
	"auth.css|.auth-icon--settings":                          f3cAuthIcon,
	"auth.css|.auth-icon--log-out":                           f3cAuthIcon,
	"auth.css|.auth-icon--map-pin":                           f3cAuthIcon,
	// Amended 2026-11-30 (owner, quick 261130-vb9): the See the ended report
	// button's icon.
	"auth.css|.auth-icon--history": f3cAuthIcon,
	// Quick 261201-mmp: the map button glyphs of a moderator list carry
	// .auth-icon, so auth.css paints them.
	"moderate.css|.mod-map-toggle__icon--map":                                f3cAuthIcon,
	"moderate.css|.mod-map-toggle__icon--list":                               f3cAuthIcon,
	"auth.css|.auth-icon--arrow-left":                                        f3cAuthIcon,
	"auth.css|.auth-icon--sun":                                               f3cAuthIcon,
	"auth.css|.auth-icon--moon":                                              f3cAuthIcon,
	"chrome.css|.notice-strip__icon":                                         {"chrome.css", ".notice-strip__icon"},
	"chrome.css|.inline-error::before":                                       {"chrome.css", ".inline-error::before"},
	"chrome.css|.username-status--good::before":                              {"chrome.css", ".username-status--good::before, .username-status--bad::before, .username-status--warn::before"},
	"chrome.css|.username-status--bad::before":                               {"chrome.css", ".username-status--good::before, .username-status--bad::before, .username-status--warn::before"},
	"chrome.css|.username-status--warn::before":                              {"chrome.css", ".username-status--good::before, .username-status--bad::before, .username-status--warn::before"},
	"comments.css|" + f3cComments + ".comment__disc--glyph::before":          {"comments.css", f3cComments + ".comment__disc--glyph::before"},
	"comments.css|" + f3cComments + ".comment__more-icon:not([hidden])":      {"comments.css", f3cComments + ".comment__more-icon:not([hidden]), " + f3cComments + ".composer__cancel::before"},
	"comments.css|" + f3cComments + ".composer__cancel::before":              {"comments.css", f3cComments + ".comment__more-icon:not([hidden]), " + f3cComments + ".composer__cancel::before"},
	"comments.css|" + f3cComments + ".comment__like-icon:not([hidden])":      {"comments.css", f3cComments + ".comment__like-icon"},
	"comments.css|" + f3cComments + ".comment__like--on .comment__like-icon": {"comments.css", f3cComments + ".comment__like-icon"},
	// Added 2026-11-28 (owner, quick 261128-0cw): the close button of the comments column and sheet.
	"comments.css|" + f3cComments + ".comments__close-button::before":  {"comments.css", f3cComments + ".comments__close-button::before"},
	"device-guide.css|.app-icon--share":                                f3cAppIcon,
	"device-guide.css|.app-icon--ellipsis":                             f3cAppIcon,
	"device-guide.css|.app-icon--square-plus":                          f3cAppIcon,
	"feed.css|.alert-banner--extreme .alert-banner__icon":              {"feed.css", ".alert-banner--extreme .alert-banner__icon, .alert-banner--severe .alert-banner__icon"},
	"feed.css|.alert-banner--severe .alert-banner__icon":               {"feed.css", ".alert-banner--extreme .alert-banner__icon, .alert-banner--severe .alert-banner__icon"},
	"feed.css|.app-icon--chevron-down":                                 f3cAppIcon,
	"feed.css|.app-icon--check":                                        f3cAppIcon,
	"feed.css|.map-search__icon":                                       {"feed.css", `.map-chip[aria-pressed="true"]::before, .map-search__icon`},
	`feed.css|.map-chip[aria-pressed="true"]::before`:                  {"feed.css", `.map-chip[aria-pressed="true"]::before, .map-search__icon`},
	"low.css|.low-topbar__icon--reload":                                {"low.css", ".low-page__report::before, .low-topbar__icon--reload, .report-row--low .flag-control:not([hidden])::before"},
	"low.css|.low-page__report::before":                                {"low.css", ".low-page__report::before, .low-topbar__icon--reload, .report-row--low .flag-control:not([hidden])::before"},
	"low.css|.report-row--low .flag-control:not([hidden])::before":     {"low.css", ".low-page__report::before, .low-topbar__icon--reload, .report-row--low .flag-control:not([hidden])::before"},
	"main.css|.icon-glyph--flood":                                      f3cGlyph,
	"main.css|.icon-glyph--earthquake":                                 f3cGlyph,
	"main.css|.icon-glyph--fire":                                       f3cGlyph,
	"main.css|.icon-glyph--storm_cyclone":                              f3cGlyph,
	"main.css|.icon-glyph--road_blocked":                               f3cGlyph,
	"main.css|.icon-glyph--power_outage":                               f3cGlyph,
	"main.css|.icon-glyph--shelter_open":                               f3cGlyph,
	"main.css|.icon-glyph--traffic":                                    f3cGlyph,
	"main.css|.icon-glyph--rescue_needed":                              f3cGlyph,
	"main.css|.icon-glyph--other":                                      f3cGlyph,
	`modal.css|.post-window .severity-box[aria-checked="true"]::after`: {"modal.css", `.post-window .severity-box[aria-checked="true"]::after`},
	"modal.css|.app-icon--phone":                                       f3cAppIcon,
	`moderate.css|.mod-reason[aria-checked="true"]::before`:            {"moderate.css", `.mod-reason[aria-checked="true"]::before`},
	// Amended 2026-11-25 (owner, quick 261125-mds): the chevron of a moderator
	// menu row and of a moderator card takes the link colour.
	"moderate.css|.mod-chevron": {"moderate.css", ".mod-chevron"},
	// Owner 2026-12-08 (a filter by reason on the moderator's flagged lists):
	// the check of the picked reason of a filter row takes the button colour.
	`moderate.css|.mod-filter__btn[aria-pressed="true"]::before`: {"moderate.css", `.mod-filter__btn[aria-pressed="true"]::before`},
	// The official pin opts out and paints itself CanvasText with Canvas as its
	// colour; forced-color-adjust is inherited, so the glyph inside it paints
	// Canvas on the pin.
	"official-pins.css|.official-glyph--earthquake":                             {"official-pins.css", ".official-pin"},
	"official-pins.css|.official-glyph--cyclone":                                {"official-pins.css", ".official-pin"},
	"official-pins.css|.official-glyph--flood":                                  {"official-pins.css", ".official-pin"},
	"official-pins.css|.official-glyph--wildfire":                               {"official-pins.css", ".official-pin"},
	"official-pins.css|.official-glyph--volcano":                                {"official-pins.css", ".official-pin"},
	"official-pins.css|.official-card__chip--extreme .official-card__chip-icon": {"official-pins.css", ".official-card__glyph, .official-card__chip-icon"},
	"official-pins.css|.official-card__chip--severe .official-card__chip-icon":  {"official-pins.css", ".official-card__glyph, .official-card__chip-icon"},
	"official-pins.css|.official-card__chip--neutral .official-card__chip-icon": {"official-pins.css", ".official-card__glyph, .official-card__chip-icon"},
	"official.css|.official-notice__icon":                                       {"official.css", ".official-chip__icon, .official-badge__icon, .official-notice__icon, .official-row__chevron"},
	"official.css|.official-row__chevron":                                       {"official.css", ".official-chip__icon, .official-badge__icon, .official-notice__icon, .official-row__chevron"},
	"official.css|.official-chip--extreme .official-chip__icon":                 {"official.css", ".official-chip__icon, .official-badge__icon, .official-notice__icon, .official-row__chevron"},
	"official.css|.official-chip--severe .official-chip__icon":                  {"official.css", ".official-chip__icon, .official-badge__icon, .official-notice__icon, .official-row__chevron"},
	"official.css|.official-chip--neutral .official-chip__icon":                 {"official.css", ".official-chip__icon, .official-badge__icon, .official-notice__icon, .official-row__chevron"},
	"official.css|.official-badge__icon":                                        {"official.css", ".official-chip__icon, .official-badge__icon, .official-notice__icon, .official-row__chevron"},
	// Added 2026-12-02 (owner, quick 261202-ral): the glyph of the small
	// Remove all on your own Followers page carries .app-icon too.
	"people-list-page.css|.app-icon--user-minus": f3cAppIcon,
	"person.css|.person-stars__icon":             {"person.css", ".person-stars__icon"},
	// Quick 261202-sap: the No ratings star (outlined) takes GrayText.
	"person.css|.person-stars--none .person-stars__icon": {"person.css", ".person-stars--none .person-stars__icon"},
	// Amended 2026-12-02 (owner, quick 261202-pmr): the More chevron is gone;
	// the ellipsis glyph and the menu item glyphs share the bell's rule.
	"person.css|.person-more__icon":                                  {"person.css", f3cPersonGlyphs},
	"person.css|.person-menu__item--mute::before":                    {"person.css", f3cPersonGlyphs},
	`person.css|.person-menu__item--mute[data-muted="true"]::before`: {"person.css", f3cPersonGlyphs},
	"person.css|.person-menu__item--remove::before":                  {"person.css", f3cPersonGlyphs},
	"person.css|.person-menu__item--block::before":                   {"person.css", f3cPersonGlyphs},
	// Amended 2026-12-09 (quick 261209-m8f, owner: "yes", Edit profile moves into
	// More on your own page): the pencil of the Edit profile item, covered like
	// the other item glyphs.
	"person.css|.person-menu__item--edit::before":                     {"person.css", f3cPersonGlyphs},
	"person.css|.person-bell__icon":                                   {"person.css", f3cPersonGlyphs},
	`person.css|.person-bell[aria-pressed="true"] .person-bell__icon`: {"person.css", f3cPersonGlyphs},
	"phone.css|.leaflet-container .leaflet-detail-pane .leaflet-popup a.leaflet-popup-close-button:not([hidden])::before": {"trust.css", ".leaflet-container .leaflet-popup a.leaflet-popup-close-button:not([hidden])::before"},
	"report-page.css|.popup-card__actions .report-page__share:not([hidden])::before":                                      {"report-page.css", ".popup-card__actions .report-page__share:not([hidden])::before"},
	// Added 2026-11-28 (owner, quick 261128-0cw): the Comments button glyph.
	"report-page.css|.popup-card__actions .report-page__comments-toggle:not([hidden])::before":                                                           {"report-page.css", ".popup-card__actions .report-page__comments-toggle:not([hidden])::before"},
	"report-panel.css|html[data-report-panel] .leaflet-container .leaflet-detail-pane .leaflet-popup a.leaflet-popup-close-button:not([hidden])::before": {"trust.css", ".leaflet-container .leaflet-popup a.leaflet-popup-close-button:not([hidden])::before"},
	// The link glyph of Copy link carries .app-icon too.
	"share.css|.share-window__glyph--link":                                     f3cAppIcon,
	"stars.css|.stars-control__glyph":                                          {"stars.css", ".stars-control__glyph"},
	`stars.css|.stars-control__star[data-filled="true"] .stars-control__glyph`: {"stars.css", ".stars-control__glyph"},
	// Amended 2026-12-01 (owner, "instead of text it should just show the
	// stars"): the star box's rated line reuses .stars-control__glyph, so the
	// control's forced colours rule covers its filled stars.
	`stars.css|.rate-box__star[data-filled="true"]`: {"stars.css", ".stars-control__glyph"},
	"trust.css|.vote-btn__icon--check":              {"trust.css", ".vote-btn__icon"},
	"trust.css|.vote-btn__icon--ban":                {"trust.css", ".vote-btn__icon"},
	"trust.css|.vote-btn__icon--shield-check":       {"trust.css", ".vote-btn__icon"},
	"trust.css|.vote-btn__icon--rotate-ccw":         {"trust.css", ".vote-btn__icon"},
	"trust.css|.vote-error:not([hidden])::before":   {"trust.css", ".vote-error:not([hidden])::before"},
	"trust.css|.trust-block__chevron:not([hidden])": {"trust.css", ".trust-block__chevron:not([hidden])"},
	"trust.css|.trust-icon--clock":                  {"trust.css", ".trust-icon:not([hidden])"},
	"trust.css|.trust-panel__profile-chevron":       {"trust.css", ".trust-panel__profile-chevron"},
	// Added 2026-12-07 (owner, quick 261207-t68: "keep the bell also small just the button is fine ig"): the plain bell of a muted report in the full report's badge row.
	"report-page.css|.leaflet-container .leaflet-detail-pane .popup-card__pills > .mute-control[data-muted=\"true\"]:not([hidden])::before": {"report-page.css", ".leaflet-container .leaflet-detail-pane .popup-card__pills > .mute-control[data-muted=\"true\"]:not([hidden])::before"},
	// Amended 2026-12-07 (owner, quick 261207-t68: "keep no bell and flag there for these cards"): the bubble's Flag is a More menu row with no glyph; the More button's ellipsis glyph is drawn in report-page.css.
	"report-page.css|.leaflet-container .popup-card__body > .popup-card__more .popup-card__more-icon:not([hidden])": {"report-page.css", ".leaflet-container .popup-card__body > .popup-card__more .popup-card__more-icon:not([hidden])"},
	// Amended 2026-11-28 (owner, quick 261128-0cw): the full report's Flag
	// row under the trust card (phone.css and report-panel.css) is gone; Flag
	// is a small button in the badge row with its own glyph rule.
	"trust.css|.leaflet-container .leaflet-detail-pane .popup-card__pills > .flag-control:not([hidden])::before": {"trust.css", ".leaflet-container .leaflet-detail-pane .popup-card__pills > .flag-control:not([hidden])::before"},
	// Added 2026-12-07 (owner, of the More menu: "instead of text in the ... keep the symbols", then "short"): the bell and flag glyphs of the menu rows.
	"report-page.css|.leaflet-container .popup-card__body > .popup-card__menu > .mute-control[data-muted=\"true\"]:not([hidden])::before": {"report-page.css", ".leaflet-container .popup-card__body > .popup-card__menu > .mute-control[data-muted=\"true\"]:not([hidden])::before"},
	"report-page.css|.leaflet-container .popup-card__body > .popup-card__menu > .flag-control:not([hidden])::before":                      {"report-page.css", ".leaflet-container .popup-card__body > .popup-card__menu > .flag-control:not([hidden])::before"},
	// Removed 2026-12-07 (owner, on the two bubble buttons: "At the end of the day, they're both opening the same thing"): the Comments button and its glyph are gone.
	// Added 2026-12-07 (owner, of the comment count: "maybe the symbol", then "we move the comments next to the 1.8 km away"): the message glyph before the count on the category and time line.
	"report-page.css|.leaflet-container .popup-card .popup-card__meta-count .popup-card__meta-count-num::before": {"report-page.css", ".leaflet-container .popup-card .popup-card__meta-count .popup-card__meta-count-num::before"},
	// Amended 2026-12-07 (owner, quick 261207-ne9: "but showing the comments option like a symbol on this will look better"): the never built open-icon rule is gone (the Comments symbol is its own button), so the chevron rule is covered by a head of its own.
	"trust.css|.leaflet-container .popup-card__open-report .popup-card__open-chevron:not([hidden])":  {"trust.css", ".leaflet-container .popup-card__open-report .popup-card__open-chevron:not([hidden])"},
	"trust.css|.leaflet-container .leaflet-popup a.leaflet-popup-close-button:not([hidden])::before": {"trust.css", ".leaflet-container .leaflet-popup a.leaflet-popup-close-button:not([hidden])::before"},
	"updates.css|.mute-control:not([hidden])::before":                                                {"updates.css", ".mute-control:not([hidden])::before"},
	"welcome.css|.welcome .app-icon--check":                                                          f3cAppIcon,
	"welcome.css|.welcome .app-icon--circle-alert":                                                   f3cAppIcon,
}

// f3cSystemColours are the CSS system colour keywords a forced colours theme
// keeps.
var f3cSystemColours = []string{
	"Canvas", "CanvasText", "LinkText", "VisitedText", "ActiveText", "ButtonFace", "ButtonText",
	"ButtonBorder", "Field", "FieldText", "Highlight", "HighlightText", "SelectedItem",
	"SelectedItemText", "Mark", "MarkText", "GrayText", "AccentColor", "AccentColorText",
}

func f3cIsSystemColour(v string) bool {
	for _, c := range f3cSystemColours {
		if strings.EqualFold(strings.TrimSpace(v), c) {
			return true
		}
	}
	return false
}

// f3cDrawsMask reports whether a rule draws a mask from a url.
func f3cDrawsMask(decls map[string]string) bool {
	for _, prop := range []string{"mask-image", "-webkit-mask-image", "mask", "-webkit-mask"} {
		if strings.Contains(decls[prop], "url(") {
			return true
		}
	}
	return false
}

// f3cForcedRule returns the rule with this exact head inside a forced colours
// media block of the file.
func f3cForcedRule(rules []p16CSSRule, file, head string) (p16CSSRule, bool) {
	for _, r := range rules {
		if r.File == "static/css/"+file && r.Head == head && strings.Contains(r.Media, "forced-colors: active") {
			return r, true
		}
	}
	return p16CSSRule{}, false
}

func TestF3cEveryMaskIconHasAForcedColoursRule(t *testing.T) {
	rules := p16AllCSS(t)
	seen := map[string]bool{}
	for _, r := range rules {
		if strings.Contains(r.Media, "forced-colors") || !f3cDrawsMask(r.Decls) {
			continue
		}
		key := strings.TrimPrefix(r.File, "static/css/") + "|" + r.Head
		seen[key] = true
		cover, ok := f3cMaskCovers[key]
		if !ok {
			t.Errorf("%s: the mask icon %q has no forced colours rule listed here; give it one (forced-color-adjust: none and a system background colour) and list it", r.File, r.Head)
			continue
		}
		fc, ok := f3cForcedRule(rules, cover.file, cover.head)
		if !ok {
			t.Errorf("the mask icon %q (%s) names the forced colours rule %q in %s, which does not exist", r.Head, r.File, cover.head, cover.file)
			continue
		}
		bg := fc.Decls["background-color"]
		if bg == "" {
			bg = fc.Decls["background"]
		}
		if !f3cIsSystemColour(bg) {
			t.Errorf("%s: the forced colours rule %q paints %q, want a system colour", cover.file, cover.head, bg)
		}
	}
	for key := range f3cMaskCovers {
		if !seen[key] {
			t.Errorf("the list names %q, which no longer draws a mask; drop it", key)
		}
	}
}

// TestF3cNamedIconsOptOutOfForcedColours pins the rules this quick task added:
// each opts out of the adjustment and takes a system colour, the text colour,
// or the link or button colour on a link or a button, as the bell and More do.
func TestF3cNamedIconsOptOutOfForcedColours(t *testing.T) {
	rules := p16AllCSS(t)
	for _, c := range []struct{ file, head, colour string }{
		{"auth.css", ".auth-icon", "CanvasText"},
		{"auth.css", "a .auth-icon", "LinkText"},
		{"auth.css", "button .auth-icon", "ButtonText"},
		{"main.css", ".icon-glyph", "CanvasText"},
		{"main.css", "a .icon-glyph", "LinkText"},
		{"main.css", "button .icon-glyph", "ButtonText"},
		{"app-bar.css", ".app-icon", "CanvasText"},
		{"moderate.css", `.mod-reason[aria-checked="true"]::before`, "ButtonText"},
		{"report-page.css", ".popup-card__actions .report-page__share:not([hidden])::before", "ButtonText"},
		{"comments.css", f3cComments + ".comment__disc--glyph::before", "CanvasText"},
		{"comments.css", f3cComments + ".comment__more-icon:not([hidden]), " + f3cComments + ".composer__cancel::before", "ButtonText"},
	} {
		r, ok := f3cForcedRule(rules, c.file, c.head)
		if !ok {
			t.Errorf("%s: no forced colours rule %q", c.file, c.head)
			continue
		}
		if r.Decls["background-color"] != c.colour {
			t.Errorf("%s %q: background-color = %q, want %s", c.file, c.head, r.Decls["background-color"], c.colour)
		}
		if !strings.HasPrefix(c.head, "a ") && !strings.HasPrefix(c.head, "button ") && r.Decls["forced-color-adjust"] != "none" {
			t.Errorf("%s %q: forced-color-adjust = %q, want none", c.file, c.head, r.Decls["forced-color-adjust"])
		}
	}
	// The official pin's glyph relies on the pin opting out, since the property
	// is inherited.
	if r, ok := f3cForcedRule(rules, "official-pins.css", ".official-pin"); !ok || r.Decls["forced-color-adjust"] != "none" {
		t.Errorf("official-pins.css .official-pin must opt out of forced colours for its glyph: %v", r.Decls)
	}
}
