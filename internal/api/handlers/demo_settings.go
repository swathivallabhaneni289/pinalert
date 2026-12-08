package handlers

// demo_settings.go is the Demo's own Settings (quick 261208-wsz, 2026-12-09,
// owner: "Demo, there is no profile or like the settings where the my activity
// thing and the other things are mentioned", then "yes build both"). It draws
// the real Settings sections in the real order with the real words, from a
// template copied from settings.html.tmpl, and its three People and reports
// lists, empty, with the words of settingsListKinds.
//
// Nothing here acts on an account: the pages read no session and no account,
// write no row and set no cookie. The Notifications switch and distance select
// have no script, so a change stays on screen. No settings script, install
// script or push script loads, and every address on the pages is a Demo one
// (Exit demo is the one way out). The pages are reached through DemoRoutes,
// behind the per IP visit limit.

import (
	"html/template"
	"net/http"

	"pinalert/internal/demo"
	"pinalert/internal/service"
)

const (
	demoSettingsTemplate     = "demo_settings.html.tmpl"
	demoSettingsListTemplate = "demo_settings_list.html.tmpl"
)

// The Demo Settings addresses, without a query. The three list paths end in the
// real list kinds, so they read like the real /settings/<kind> addresses.
const (
	demoSettingsPath         = "/demo/settings"
	demoSettingsListBasePath = demoSettingsPath + "/"
)

// demoSettingsViewModel is exactly what demo_settings.html.tmpl reads: the
// shared Demo page data, the distances of the How far row, the three list
// addresses and the legal text of the reader window.
type demoSettingsViewModel struct {
	demoViewModel
	AlertRadii       []int
	AlertRadiusKm    int
	MutedReportsHref string
	MutedPeopleHref  string
	BlockedHref      string
	Legal            LegalText
}

// DemoSettingsPage handles GET /demo/settings: the Settings of the Demo. The
// visit is the one named by ?v= when it is valid and alive, else a new world,
// as for the Demo's other places.
func DemoSettingsPage(tmpl *template.Template, store *demo.Store, cfg PageConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vm, _, ok := newDemoPlaceModel(w, r, store, cfg, NavSettings, navTitle("Settings"))
		if !ok {
			return
		}
		// The real page mirrors this with navBack("/"): its back arrow goes to Nearby.
		vm.Nav.BackHref = vm.Nav.DemoLinks.Nearby
		from := demoFromWord(r)
		serveDemoPlace(w, tmpl, demoSettingsTemplate, demoSettingsViewModel{
			demoViewModel:    vm,
			AlertRadii:       service.AlertRadii,
			AlertRadiusKm:    service.DefaultAlertRadiusKm,
			MutedReportsHref: demoPlaceHref(demoSettingsListBasePath+SettingsListMutedReports, vm.Visit, from),
			MutedPeopleHref:  demoPlaceHref(demoSettingsListBasePath+SettingsListMutedPeople, vm.Visit, from),
			BlockedHref:      demoPlaceHref(demoSettingsListBasePath+SettingsListBlocked, vm.Visit, from),
			Legal:            legalTextFor(vm.Chrome),
		})
	}
}

// demoSettingsListViewModel is exactly what demo_settings_list.html.tmpl reads.
type demoSettingsListViewModel struct {
	demoViewModel
	Kind  string
	Words settingsListWords
}

// DemoSettingsListPage handles GET /demo/settings/muted-reports, /muted-people
// and /blocked for kind SettingsListMutedReports, SettingsListMutedPeople and
// SettingsListBlocked. Each is the real list page's shell with its empty state,
// in the words of settingsListKinds; the Demo has nobody muted or blocked.
func DemoSettingsListPage(tmpl *template.Template, store *demo.Store, cfg PageConfig, kind string) http.HandlerFunc {
	words, ok := settingsListKinds[kind]
	if !ok {
		panic("handlers: DemoSettingsListPage: unknown kind " + kind)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		vm, _, ok := newDemoPlaceModel(w, r, store, cfg, NavSettings, navTitle(words.Title))
		if !ok {
			return
		}
		// The real list page goes back to /settings, here the Demo Settings.
		vm.Nav.BackHref = vm.Nav.DemoLinks.Settings
		serveDemoPlace(w, tmpl, demoSettingsListTemplate, demoSettingsListViewModel{
			demoViewModel: vm,
			Kind:          kind,
			Words:         words,
		})
	}
}
