package handlers

import (
	"strings"

	"pinalert/internal/demo"
)

// The main places of the app (Phase 3.4, D-01, D-10, D-12). One ordered list
// is rendered twice by web/templates/app_bar.html.tmpl, once into the phone
// bottom bar and once into the laptop top bar, so both sizes reach the same
// places under the same names. A place added or renamed here appears on both
// sizes; no label is written anywhere else in Go or in a template.

// The keys of the places a page can mark as the current one. NavSettings is
// not a main place: it has no entry in mainNavItems, so on the Settings screen
// no item is current.
//
// Amended 2026-11-17 (quick 261117-lq0, owner on the 7.1 UAT: "yes build it"):
// the third main place is Profile (NavProfile, your own profile at /me). My
// activity is no longer a main place: its parts open from Settings, so on
// /profile no item is current. NavActivity stays as the Demo's third place,
// which was the Demo's third place until 2026-12-09, when the Demo got a Profile
// too (quick 261208-wsz); it stays a Demo page.
const (
	NavNearby   = "nearby"
	NavAlerts   = "alerts"
	NavProfile  = "profile"
	NavActivity = "activity"
	NavSettings = "settings"
)

// NavItem is one main place.
type NavItem struct {
	// Key is the stable name of the place, one of the Nav constants.
	Key string
	// Label is the words shown in both bars.
	Label string
	// Href is the real, linkable address of the place. Every place works
	// without script.
	Href string
	// Icon is the name of the glyph under /static/icons without .svg, drawn by a mask
	// rule named app-icon--<name> in app-bar.css. It is a constant of this list and never
	// a request value.
	Icon string
	// Current marks the place the page is. At most one item is current.
	Current bool
}

// NavView is what the app bar partial reads.
type NavView struct {
	// Items are the main places in order, with Current set on at most one.
	Items []NavItem
	// Current is the key of the page, which may be NavSettings.
	Current string
	// Title is the words in the phone top bar.
	Title string
	// BackHref is the address of the phone back arrow. Empty means the page
	// draws no back arrow (D-11).
	BackHref string
	// Demo is true on the Demo's pages (plan 05-13). The bars then draw no
	// Search a place field and no moderator back link, draw the Demo's own
	// person menu, gear and bell (amended 2026-12-09, quick 261208-wsz), and the
	// wordmark and the Post a report links point at the Demo.
	Demo bool
	// DemoLinks are the Demo's own addresses, filled only by demoNavFor (quick
	// 261208-wsz, 2026-12-09). The Demo person menu and the Demo pages read them,
	// so no Demo link names a real page. It is the zero value on every real page.
	DemoLinks DemoNavLinks
}

// DemoNavLinks are the addresses a Demo page links to, each already carrying
// the visit (v=) and from=welcome when the visitor came from the first-time flow.
// Settings is drawn by the gear and the person menu, Updates by the bell's See
// all updates link (quick 261208-wsz). ReportPrefix ends in "report=", so the
// page adds a decimal id.
type DemoNavLinks struct {
	Nearby       string
	Profile      string
	Settings     string
	Activity     string
	Updates      string
	ReportPrefix string
	Exit         string
}

// ShowGear reports whether the phone top bar draws the Settings gear. The gear
// is hidden on the Settings screen itself (UI-SPEC 1b). The receiver is a value
// because templates call methods on a copy of the view model.
func (v NavView) ShowGear() bool {
	return v.Current != NavSettings
}

// The phone bottom bar draws Report among the places (quick 261202-bor, owner
// 2026-12-02: "move the report to where profile is and keep profile to the
// corner"). With three or more places the last one, the personal place (Profile,
// in the Demo too), goes after Report in the corner; with fewer,
// Report goes last. The template ranges the two halves around the Report link,
// so the DOM order is the visual order and Tab follows it. The laptop top bar
// still ranges Items whole. Both halves are slices of Items, so Current carries
// through and no word is written here.

// reportAt is the index in Items where the bottom bar draws Report.
func (v NavView) reportAt() int {
	if n := len(v.Items); n >= 3 {
		return n - 1
	}
	return len(v.Items)
}

// PlacesBeforeReport are the places the phone bottom bar draws before Report.
func (v NavView) PlacesBeforeReport() []NavItem {
	return v.Items[:v.reportAt()]
}

// PlacesAfterReport are the places the phone bottom bar draws after Report:
// the personal place in the corner, or none when there are fewer than three.
func (v NavView) PlacesAfterReport() []NavItem {
	return v.Items[v.reportAt():]
}

// mainNavItems is the one ordered list of the main places. It is copied by
// navFor and never changed, so a request cannot alter it. Amended 2026-11-17
// (quick 261117-lq0): the third place is Profile, your own profile; /me goes on
// to /u/<username>.
var mainNavItems = []NavItem{
	{Key: NavNearby, Label: "Nearby", Href: "/", Icon: "map-pin"},
	{Key: NavAlerts, Label: "Official alerts", Href: "/alerts", Icon: "megaphone"},
	{Key: NavProfile, Label: "Profile", Href: "/me", Icon: "user"},
}

// demoNavItems is the Demo's list of places. Amended 2026-12-09 (quick
// 261208-wsz, owner: "yes build both"): the Demo has a Profile now, so its three
// places are the real list's, Nearby, Official alerts and Profile (quick
// 261117-lq0 gave it My activity as the third place). demoNavFor rewrites each
// address to the Demo's own page. My activity is still a Demo page, reached from
// the Demo profile's menu in a later plan.
var demoNavItems = []NavItem{
	mainNavItems[0],
	mainNavItems[1],
	mainNavItems[2],
}

// navOption changes a NavView built by navFor.
type navOption func(*NavView)

// navBack gives the phone top bar a back arrow to href.
func navBack(href string) navOption {
	return func(v *NavView) { v.BackHref = href }
}

// navFor builds the bar data for a page. current is one of the Nav constants;
// the matching main place is marked current, and NavSettings (or any other
// key) marks none. The title is the label of the current main place, or the
// words the page passes through navTitle. T-34-13: every word comes from this
// file's constants, so no request value reaches either bar.
func navFor(current string, opts ...navOption) NavView {
	return navFrom(mainNavItems, current, opts...)
}

// navFrom builds the bar data from one list of places: the real list for navFor
// and the Demo's list for demoNavFor. The list is copied, never changed.
func navFrom(list []NavItem, current string, opts ...navOption) NavView {
	items := make([]NavItem, len(list))
	copy(items, list)
	v := NavView{Items: items, Current: current}
	for i := range v.Items {
		if v.Items[i].Key == current {
			v.Items[i].Current = true
			v.Title = v.Items[i].Label
		}
	}
	for _, opt := range opts {
		opt(&v)
	}
	return v
}

// navTitle sets the phone top bar title for a page that is not one of the
// main places, such as Settings.
func navTitle(title string) navOption {
	return func(v *NavView) { v.Title = title }
}

// demoNavHrefs are the addresses of the main places inside the Demo (plan
// 05-13, D-05). The Demo has its own page for each place, so a visitor never
// leaves the sandbox through the bar. Plan 05-19 built the pages for
// /demo/alerts and /demo/activity.
var demoNavHrefs = map[string]string{
	NavNearby:   "/demo",
	NavAlerts:   "/demo/alerts",
	NavProfile:  "/demo/profile",
	NavActivity: "/demo/activity",
}

// The two query parameters of a Demo place address. v carries the visit, so the
// three places of one visit show the same world; from carries the one word that
// sends Exit demo to the first-time flow (UI-SPEC 4a).
const (
	demoVisitParam = "v"
	demoFromParam  = "from"
)

// demoPlaceHref is the address of a Demo place for one visit: the place's path,
// then ?v=<visit>, then &from=welcome when the visitor came from the first-time
// flow. An empty visit gives the bare path (a missing visit starts a new world,
// as a reload does). The visit is a base64url id the store handed out and from
// is the constant demoFromWelcome or empty, so neither needs escaping; a visit
// of any other shape is left out rather than written (T-05-102).
func demoPlaceHref(path, visit, from string) string {
	if !demo.ValidVisitID(visit) {
		return path
	}
	href := path + "?" + demoVisitParam + "=" + visit
	if from == demoFromWelcome {
		href += "&" + demoFromParam + "=" + demoFromWelcome
	}
	return href
}

// demoNavFor builds the bar data for a Demo page. The places and their order
// are the real list (mainNavItems), so a place added or renamed there appears
// in the Demo too; only the addresses change. Demo is true, which makes
// app_bar.html.tmpl leave out the Search a place field and draw the bell (with
// Demo addresses) and the gear,
// draw the Demo's own person menu (demo_bar.html.tmpl), and point the wordmark
// and the Post a report links at the Demo. Each place's address carries the
// visit (and from=welcome when the visitor came from the first-time flow), so
// Nearby, Official alerts and Profile show one world in one visit. Every word
// and address comes from this file's constants and the validated visit
// (T-34-13). Amended 2026-12-09 (quick 261208-wsz): the places are the real
// list's three, so the Demo bar reads Profile where it read My activity (quick
// 261117-lq0), and DemoLinks holds the Demo's own addresses for the person menu
// and the Demo pages.
func demoNavFor(current, visit, from string, opts ...navOption) NavView {
	v := navFrom(demoNavItems, current, opts...)
	v.Demo = true
	for i := range v.Items {
		if href, ok := demoNavHrefs[v.Items[i].Key]; ok {
			v.Items[i].Href = demoPlaceHref(href, visit, from)
		}
	}
	v.DemoLinks = demoLinksFor(visit, from)
	return v
}

// demoLinksFor builds the Demo's own addresses for one visit. Every one is a
// path under /demo (or the Exit constant) with the visit and from carried, so a
// Demo link never reaches a real page or a real report id (quick 261208-wsz).
func demoLinksFor(visit, from string) DemoNavLinks {
	nearby := demoPlaceHref("/demo", visit, from)
	activity := demoPlaceHref(demoNavHrefs[NavActivity], visit, from)
	return DemoNavLinks{
		Nearby:       nearby,
		Profile:      demoPlaceHref(demoNavHrefs[NavProfile], visit, from),
		Settings:     demoPlaceHref("/demo/settings", visit, from),
		Activity:     activity,
		Updates:      demoQueryJoin(activity) + "part=updates",
		ReportPrefix: demoQueryJoin(nearby) + "report=",
		Exit:         demoExitHref(from),
	}
}

// demoQueryJoin ends an address so a query pair can follow: with "&" when it
// has a query already, else with "?".
func demoQueryJoin(href string) string {
	if strings.Contains(href, "?") {
		return href + "&"
	}
	return href + "?"
}
