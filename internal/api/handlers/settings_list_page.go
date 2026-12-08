package handlers

import (
	"html/template"
	"log"
	"net/http"

	"pinalert/internal/account"
)

// settingsListTemplateName is the file SettingsListPage executes.
const settingsListTemplateName = "settings_list_page.html.tmpl"

// The kinds of the Settings list pages and their addresses (owner 2026-12-08,
// of the People and reports rows Muted reports, Muted people and Blocked
// people: "all these should open in a new page instead of pop ups").
const (
	SettingsListMutedReports = "muted-reports"
	SettingsListMutedPeople  = "muted-people"
	SettingsListBlocked      = "blocked"
)

// settingsListWords are the fixed words of one list page: the row's label as
// the title, and the words of its empty and error states, exactly as the
// window of that list said them.
type settingsListWords struct {
	Title      string
	EmptyTitle string
	EmptyLine  string
	ErrorTitle string
}

// settingsListKinds holds the words of each kind. No request value reaches
// the page: the kind is fixed when the route is built.
var settingsListKinds = map[string]settingsListWords{
	SettingsListMutedReports: {
		Title:      "Muted reports",
		EmptyTitle: "No muted reports",
		EmptyLine:  "Reports you mute show here, with a way to turn them back on.",
		ErrorTitle: "Couldn't load muted reports",
	},
	SettingsListMutedPeople: {
		Title:      "Muted people",
		EmptyTitle: "No muted people",
		EmptyLine:  "People you mute show here, with a way to unmute them.",
		ErrorTitle: "Couldn't load this list",
	},
	SettingsListBlocked: {
		Title:      "Blocked people",
		EmptyTitle: "No blocked people",
		EmptyLine:  "People you block show here, with a way to unblock them.",
		ErrorTitle: "Couldn't load this list",
	},
}

// settingsListViewModel is exactly what settings_list_page.html.tmpl reads.
// The rows are not here: settings-list-page.js reads them from the list API.
type settingsListViewModel struct {
	AssetVersion string
	Chrome       Chrome
	Nav          NavView
	PageTitle    string
	Kind         string
	// Words are the title and the empty and error words of this kind.
	Words settingsListWords
}

// SettingsListPage handles GET /settings/muted-reports, GET
// /settings/muted-people and GET /settings/blocked (owner 2026-12-08: "i think
// the blocked page should open in like a new page instead of pop up", then of
// all three People and reports rows: "all these should open in a new page
// instead of pop ups"). Each list that a Settings row opened in a window is its
// own page: the row's label as the title, a Back to Settings, and the same
// rows, buttons, words, empty, loading and error states the window had. The
// server writes only the page; the script reads the rows from the list API.
//
// It is only reached through the gated r.Group, like SettingsPage, so a missing
// account in the context is a routing bug, logged and answered with a 500. The
// page is no-store and noindex like the other people pages.
//
// Deliberately carries no swag annotation: it serves text/html and lives
// outside @BasePath /api.
func SettingsListPage(tmpl *template.Template, cfg PageConfig, kind string) http.HandlerFunc {
	words, ok := settingsListKinds[kind]
	if !ok {
		panic("handlers: SettingsListPage: unknown kind " + kind)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		acc, ok := account.FromContext(r.Context())
		if !ok {
			log.Printf("handlers: SettingsListPage: no verified account in request context: the gate should have made this impossible")
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		writePeoplePage(w, tmpl, settingsListTemplateName, http.StatusOK, settingsListViewModel{
			AssetVersion: cfg.AssetVersion,
			Chrome:       cfg.Chrome.withDefaults().withMenuFor(acc),
			Nav:          navFor(NavSettings, navTitle(words.Title), navBack("/settings")),
			PageTitle:    "Pinalert: " + words.Title,
			Kind:         kind,
			Words:        words,
		})
	}
}
