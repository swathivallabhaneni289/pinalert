package handlers

import (
	"bytes"
	"errors"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"strconv"

	"github.com/go-chi/chi/v5"
	"pinalert/internal/account"
	"pinalert/internal/service"
)

// peopleListTemplateName is the file PeopleListPage executes.
const peopleListTemplateName = "people_list_page.html.tmpl"

// peopleListViewModel is exactly what people_list_page.html.tmpl reads (quick
// 261201-jma). The rows are not here: people-list-page.js reads them from the
// list API, 30 at a time.
type peopleListViewModel struct {
	AssetVersion string
	Chrome       Chrome
	Nav          NavView
	PageTitle    string
	// Kind is followers or following; Word is Followers or Following.
	Kind     string
	Word     string
	Username string
	IsSelf   bool
	// Count is the profile's own total for this list, as the profile header
	// shows it.
	Count int
}

// PeopleListPage handles GET /u/{username}/followers and
// GET /u/{username}/following (quick 261201-jma, owner 2026-12-01: "I just
// checked my following list, and that opens like a small pop-up. What if I have
// like 100 people that I'm following?"). Each list is its own page: the heading
// with the count, a Back to the profile, a search box, and rows read from the
// list API with a Show more button.
//
// The head is read through people.Profile, so the page follows the profile's
// not found rules and runs the same evaluate on touch. Every not found cause,
// and a person you blocked (whose list the API refuses too), renders
// person.html.tmpl with exactly the profile's not found view model, so the body
// is byte for byte the body of /u/{unknown} for the same reader. Any other
// failure renders the profile's Couldn't load state with Try again pointing at
// this list.
//
// Deliberately carries no swag annotation: it serves text/html and lives
// outside @BasePath /api.
func PeopleListPage(tmpl *template.Template, people *service.PeopleService, cfg PageConfig, followers bool) http.HandlerFunc {
	kind, word := "following", "Following"
	if followers {
		kind, word = "followers", "Followers"
	}
	return func(w http.ResponseWriter, r *http.Request) {
		acc, ok := account.FromContext(r.Context())
		if !ok {
			log.Printf("handlers: PeopleListPage: no verified account in request context: the gate should have made this impossible")
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		chrome := cfg.Chrome.withDefaults().withMenuFor(acc)

		profile, err := people.Profile(r.Context(), acc.ID, chi.URLParam(r, "username"))
		if err == nil && profile.BlockedByYou {
			err = service.ErrPersonNotFound
		}
		switch {
		case errors.Is(err, service.ErrPersonNotFound):
			writePeoplePage(w, tmpl, personTemplateName, http.StatusNotFound, personViewModel{
				AssetVersion: cfg.AssetVersion,
				Chrome:       chrome,
				NotFound:     true,
				PageTitle:    "Pinalert: Profile not found",
				Nav:          navFor(navPerson, navTitle(personTitleOther), navBack("/")),
			})
			return
		case err != nil:
			log.Printf("handlers: PeopleListPage: %v", err)
			writePeoplePage(w, tmpl, personTemplateName, http.StatusInternalServerError, personViewModel{
				AssetVersion: cfg.AssetVersion,
				Chrome:       chrome,
				LoadFailed:   true,
				RetryHref:    "/u/" + url.PathEscape(chi.URLParam(r, "username")) + "/" + kind,
				PageTitle:    "Pinalert: Couldn't load this profile",
				Nav:          navFor(navPerson, navTitle(personTitleOther), navBack("/")),
			})
			return
		}

		back := "/u/" + url.PathEscape(profile.Username)
		vm := peopleListViewModel{
			AssetVersion: cfg.AssetVersion,
			Chrome:       chrome,
			PageTitle:    "Pinalert: " + profile.Username + ", " + word,
			Kind:         kind,
			Word:         word,
			Username:     profile.Username,
			IsSelf:       profile.IsSelf,
			Count:        profile.FollowingCount,
		}
		if followers {
			vm.Count = profile.FollowersCount
		}
		if profile.IsSelf {
			vm.Nav = navFor(NavProfile, navTitle(word), navBack(back))
		} else {
			vm.Nav = navFor(navPerson, navTitle(word), navBack(back))
		}
		writePeoplePage(w, tmpl, peopleListTemplateName, http.StatusOK, vm)
	}
}

// writePeoplePage renders one page into a buffer and writes it once, so a
// template failure is a clean 500 and never a half written page. It sets the
// profile's no-store and noindex headers.
func writePeoplePage(w http.ResponseWriter, tmpl *template.Template, name string, status int, vm any) {
	var page bytes.Buffer
	if err := tmpl.ExecuteTemplate(&page, name, vm); err != nil {
		log.Printf("handlers: PeopleListPage: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	personPageHeaders(w)
	w.WriteHeader(status)
	if _, err := w.Write(page.Bytes()); err != nil {
		log.Printf("handlers: PeopleListPage: writing the page (status %s): %v", strconv.Itoa(status), err)
	}
}
