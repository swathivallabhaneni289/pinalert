// This file holds the one emergency numbers setting of D-22 and the shared
// page chrome data of D-21 and D-24. Every number the unofficial bar and the
// later legal pages print comes from EmergencyNumbers, read once at startup,
// so a number is never typed into a template.

package handlers

import (
	"html/template"
	"strings"

	"pinalert/internal/account"
)

// Environment variable names for the emergency numbers setting (D-22).
const (
	// EmergencyPrimaryEnv names the one number the bar tells people to call.
	EmergencyPrimaryEnv = "EMERGENCY_PRIMARY"
	// EmergencyOlderEnv names the comma list of older numbers. Set but empty
	// means none, so the bar drops the whole parenthetical.
	EmergencyOlderEnv = "EMERGENCY_OLDER"
	// EmergencyStateLinesEnv names the comma pair of state and district
	// helplines. Set but empty drops both.
	EmergencyStateLinesEnv = "EMERGENCY_STATE_LINES"
)

const (
	defaultEmergencyPrimary  = "112"
	defaultEmergencyStateRow = "1070"
	defaultEmergencyDistrict = "1077"
)

// EmergencyNumbers is the one numbers setting. Every method has a value
// receiver because templates call them on a value copy of the view model, and
// a pointer receiver method fails at execute time.
type EmergencyNumbers struct {
	Primary          string
	Older            []string
	StateHelpline    string
	DistrictHelpline string
}

// OlderList joins the older numbers with a comma and one space.
func (n EmergencyNumbers) OlderList() string {
	return strings.Join(n.Older, ", ")
}

// HasOlder reports whether any older number is configured.
func (n EmergencyNumbers) HasOlder() bool {
	return len(n.Older) > 0
}

// HasStateLines is true only when both helplines are set, so a half pair
// never renders half a sentence on the Disclaimer page.
func (n EmergencyNumbers) HasStateLines() bool {
	return n.StateHelpline != "" && n.DistrictHelpline != ""
}

// TelHref returns the telephone link target for the primary number. The type
// is template.URL because html/template rewrites a plain string carrying the
// telephone scheme in a URL attribute to #ZgotmplZ, while the typed value
// renders as written. That is safe here: the scheme is a fixed literal and
// Primary holds only digits (isEmergencyNumber in LoadEmergencyNumbers), and
// html/template still escapes the value for the attribute. The Disclaimer page
// uses it for its one tap to call link; the bar never does.
func (n EmergencyNumbers) TelHref() template.URL {
	return template.URL("tel:" + n.Primary)
}

// DefaultEmergencyNumbers returns the shipped numbers. Older is a new slice on
// every call so one caller appending to it never changes the next.
func DefaultEmergencyNumbers() EmergencyNumbers {
	return EmergencyNumbers{
		Primary:          defaultEmergencyPrimary,
		Older:            []string{"100", "101", "108"},
		StateHelpline:    defaultEmergencyStateRow,
		DistrictHelpline: defaultEmergencyDistrict,
	}
}

// isEmergencyNumber accepts 2 to 15 ASCII digits and nothing else.
func isEmergencyNumber(s string) bool {
	if len(s) < 2 || len(s) > 15 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// validNumberList splits a comma list, trims each item and keeps the valid
// ones.
func validNumberList(raw string) []string {
	var out []string
	for _, item := range strings.Split(raw, ",") {
		item = strings.TrimSpace(item)
		if isEmergencyNumber(item) {
			out = append(out, item)
		}
	}
	return out
}

// LoadEmergencyNumbers reads the three settings through lookup (os.LookupEnv
// in main.go). A variable that is unset keeps its default; a variable that is
// set but empty clears its list; invalid items are dropped; an invalid or
// empty primary falls back to 112.
func LoadEmergencyNumbers(lookup func(string) (string, bool)) EmergencyNumbers {
	n := DefaultEmergencyNumbers()

	if raw, ok := lookup(EmergencyPrimaryEnv); ok {
		raw = strings.TrimSpace(raw)
		if isEmergencyNumber(raw) {
			n.Primary = raw
		}
	}

	if raw, ok := lookup(EmergencyOlderEnv); ok {
		n.Older = validNumberList(raw)
	}

	if raw, ok := lookup(EmergencyStateLinesEnv); ok {
		lines := validNumberList(raw)
		n.StateHelpline = ""
		n.DistrictHelpline = ""
		if len(lines) > 0 {
			n.StateHelpline = lines[0]
		}
		if len(lines) > 1 {
			n.DistrictHelpline = lines[1]
		}
	}

	return n
}

// Chrome is the data every full page shares for the laptop notice strip and
// the legal pages. It is one value built by main.go from env and passed
// through api.Deps.Chrome. LowDataPage is set only by the Low data page
// (04-18). The field that marked the Disclaimer page as current went with the
// bar it served (Phase 3.4, 03.4-05).
// The Demo page marks itself with its own Demo field, not with Chrome (IN-S01
// of the Phase 5 review removed the unused DemoPage flag).
type Chrome struct {
	Numbers      EmergencyNumbers
	ContactEmail string
	LowDataPage  bool
	// OpenAITextCheck is true when OPENAI_API_KEY is set and OpenAI's
	// moderation service checks texts, and false when the built in word
	// check does, so the Policy describes the check that really runs
	// (quick 261123-k2n). main.go sets it from the screener it built.
	OpenAITextCheck bool
	// MenuExtra is the one item the person menu draws between Settings and
	// Log out (quick 261124-m4l, owner 2026-11-24): Moderator screen for a
	// listed moderator, and Nearby on the moderator screen itself. Nil, which
	// is what every other account and every page that does not set it gets,
	// draws nothing, so the page holds no trace of the moderator screen. It is
	// set per request by withMenuFor or withMenuBackToMap, never from config:
	// withDefaults clears it.
	MenuExtra *NavItem
	// ViewOnly is true when the page is drawn for a moderator account (quick
	// 261124-v8n, owner 2026-11-24): the account is view only, so the page
	// carries data-read-only on its root element, and main.css hides the
	// controls the server refuses for it (Report, Confirm and Dispute, Flag,
	// the comment box, Reply, Like, the comment menu, Follow and Share), and the
	// person menu has no My profile. Set per request by withMenuFor or withMenuBackToMap from the
	// gate's own lookup, never from config: withDefaults clears it.
	ViewOnly bool
	// BackToList is the one Back to list button of the top bar (quick
	// 261126-vx7, owner 2026-11-26): a listed moderator who pressed View on the
	// main page gets it on the map page and the ended view, and mod-back.js
	// shows it only when the address names a list of the moderator screen.
	// Nil, which every other account and every other page gets, draws nothing,
	// so the page holds no trace of it. It is set per request by
	// withBackToListFor, never from config: withDefaults clears it.
	BackToList *NavItem
}

// withDefaults returns a copy whose Numbers is the default set when the
// primary number is empty, so a zero Chrome (any Deps literal or direct handler
// call in a test) still renders the exact default sentence. It mirrors the
// zero value defaults in router.go. LoadEmergencyNumbers
// always sets Primary, so a cleared older list is never refilled here.
//
// Amended 2026-11-24 (quick 261124-m4l): it also clears MenuExtra, so only a
// page handler that judged the request's own account can draw the item.
func (c Chrome) withDefaults() Chrome {
	if c.Numbers.Primary == "" {
		c.Numbers = DefaultEmergencyNumbers()
	}
	c.MenuExtra = nil
	c.ViewOnly = false
	c.BackToList = nil
	return c
}

// moderatorMenuItem is the person menu's link to the moderator screen. Its
// words and address are constants of this package, never request values.
var moderatorMenuItem = NavItem{Key: "moderate", Label: "Moderator screen", Href: ModeratePath, Icon: "shield-check"}

// moderatorBackToListItem is the top bar's Back to list button. Its words and
// address are constants of this package, never request values; mod-back.js
// adds only ?part= and one word of the moderator screen's closed list.
var moderatorBackToListItem = NavItem{Key: "back-to-list", Label: "Back to list", Href: ModeratePath}

// withBackToListFor returns a copy whose top bar draws the hidden Back to list
// button when acc is a listed moderator, and nothing otherwise (quick
// 261126-vx7). Only the two pages View on the main page opens call it: the
// map page (Page) and My activity, which holds the ended view (Profile).
func (c Chrome) withBackToListFor(acc account.Account) Chrome {
	c.BackToList = nil
	if acc.ListedModerator {
		item := moderatorBackToListItem
		c.BackToList = &item
	}
	return c
}

// withMenuFor returns a copy whose person menu draws Moderator screen when acc
// is a listed moderator (account.Account.ListedModerator, which the gate set
// from service.IsModerator), and nothing extra otherwise.
//
// Amended 2026-11-24 (quick 261124-v8n): it also sets ViewOnly for a listed
// moderator, so the page hides the write controls and the menu's My profile.
func (c Chrome) withMenuFor(acc account.Account) Chrome {
	c.MenuExtra = nil
	c.ViewOnly = acc.ListedModerator
	if acc.ListedModerator {
		item := moderatorMenuItem
		c.MenuExtra = &item
	}
	return c
}

// withMenuBackToMap returns a copy whose person menu draws the main page's own
// nav item, Nearby, read from mainNavItems so the label is never typed twice.
// The moderator screen uses it: it is the first page after a moderator signs
// in and has no app bar, so this is its way back to the map.
//
// Amended 2026-11-24 (quick 261124-v8n): only a moderator account reaches the
// moderator screen, so it sets ViewOnly too: the menu reads Nearby, Settings,
// Log out, with no My profile.
func (c Chrome) withMenuBackToMap() Chrome {
	c.MenuExtra = nil
	c.ViewOnly = true
	for _, it := range mainNavItems {
		if it.Key == NavNearby {
			item := it
			item.Current = false
			c.MenuExtra = &item
		}
	}
	return c
}
