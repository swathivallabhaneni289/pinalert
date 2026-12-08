package handlers

// demo_profile.go is the Demo's own profile (quick 261208-wsz, 2026-12-09, owner:
// "Demo, there is no profile or like the settings where the my activity thing and
// the other things are mentioned", then "yes build both"). It draws the visitor's
// practice profile like the real own profile: the header composed by the same
// service.ComposeProfile the real profile read uses, from the practice record the
// world holds in memory, and the Recent reports rows built by the same
// personReportRows. The Followers and Following lists show the pretend people.
//
// Nothing is stored and nothing reaches the real account: the pages read no
// session and no account, write no row and set no cookie, and every address on
// them is a Demo address (every report row opens in the report window, and its
// href is the Demo's own, never the real /?report= address, because a Demo report
// id names a different report in the database). The pages are reached through
// DemoRoutes, behind the per IP visit limit.

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
	"time"

	"pinalert/internal/demo"
	"pinalert/internal/service"
)

const (
	demoPersonTemplate     = "demo_person.html.tmpl"
	demoPeopleListTemplate = "demo_people_list.html.tmpl"
)

// The Demo profile's addresses, without a query.
const (
	demoProfilePath   = "/demo/profile"
	demoFollowersPath = "/demo/profile/followers"
	demoFollowingPath = "/demo/profile/following"
)

// demoPersonViewModel is exactly what demo_person.html.tmpl reads: the shared
// Demo page data, the profile header and the Recent reports rows.
type demoPersonViewModel struct {
	demoViewModel
	Profile        service.PersonProfile
	Reports        []personReportRow
	ReportsCut     bool
	ReportsCutText string
	ReportsFailed  bool
	FollowersHref  string
	FollowingHref  string
}

// DemoProfilePage handles GET /demo/profile: the visit's own practice profile.
// The visit is the one named by ?v= when it is valid and alive, else a new
// world, as for the Demo's other places.
func DemoProfilePage(tmpl *template.Template, store *demo.Store, cfg PageConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vm, world, ok := newDemoPlaceModel(w, r, store, cfg, NavProfile, navTitle(personTitleOwn))
		if !ok {
			return
		}
		if err := world.ApplyDue(r.Context()); err != nil {
			log.Printf("handlers: DemoProfilePage: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		profile, err := world.VisitorProfile(r.Context())
		if err != nil {
			log.Printf("handlers: DemoProfilePage: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		page, err := world.Reports.ProfileReports(r.Context(), demoProfileQuery(world.Now()))
		if err != nil {
			log.Printf("handlers: DemoProfilePage: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		rows := personReportRows(page.Rows, world.Now())
		for i := range rows {
			// A Demo report id names a different report in the database, so the
			// row's address is the Demo's own, never the real /?report= one.
			if rows[i].ReportID != 0 {
				rows[i].Href = vm.Nav.DemoLinks.ReportPrefix + strconv.FormatInt(rows[i].ReportID, 10)
			} else {
				rows[i].Href = ""
			}
		}
		from := demoFromWord(r)
		serveDemoPlace(w, tmpl, demoPersonTemplate, demoPersonViewModel{
			demoViewModel:  vm,
			Profile:        profile,
			Reports:        rows,
			ReportsCut:     page.Cut,
			ReportsCutText: page.CutText,
			FollowersHref:  demoPlaceHref(demoFollowersPath, vm.Visit, from),
			FollowingHref:  demoPlaceHref(demoFollowingPath, vm.Visit, from),
		})
	}
}

// demoProfileQuery is the one profile read of the Demo: the visitor's own
// reports, as the visitor, from the pretend position.
func demoProfileQuery(now time.Time) service.ProfileQuery {
	return service.ProfileQuery{
		AccountID:       demo.VisitorAccountID,
		ViewerAccountID: demo.VisitorAccountID,
		Centre:          &service.GeoPoint{Lat: demo.PretendLat, Lon: demo.PretendLon},
		Now:             now,
	}
}

// demoPeopleListViewModel is exactly what demo_people_list.html.tmpl reads.
type demoPeopleListViewModel struct {
	demoViewModel
	Kind      string
	Word      string
	Count     int
	Username  string
	Name      string
	Initial   string
	BackHref  string
	OtherHref string
	OtherWord string
	// OtherCount is the other list's count.
	OtherCount int
	People     []demoPerson
}

// demoPerson is one row of a Demo people list.
type demoPerson struct {
	Username string
	Initial  string
}

// DemoPeopleListPage handles GET /demo/profile/followers and
// /demo/profile/following, for kind "followers" or "following". The titles are
// the real list page's own words, Followers and Following.
func DemoPeopleListPage(tmpl *template.Template, store *demo.Store, cfg PageConfig, kind string) http.HandlerFunc {
	followers := kind == "followers"
	title := "Following"
	if followers {
		title = "Followers"
	}
	return func(w http.ResponseWriter, r *http.Request) {
		vm, world, ok := newDemoPlaceModel(w, r, store, cfg, NavProfile)
		if !ok {
			return
		}
		profile, err := world.VisitorProfile(r.Context())
		if err != nil {
			log.Printf("handlers: DemoPeopleListPage: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		from := demoFromWord(r)
		vm.Nav.Title = title
		vm.Nav.BackHref = vm.Nav.DemoLinks.Profile
		names := world.VisitorFollowing()
		lm := demoPeopleListViewModel{
			demoViewModel: vm,
			Kind:          "following",
			Word:          profile.FollowingWord,
			Count:         profile.FollowingCount,
			Username:      profile.Username,
			Name:          profile.Name,
			Initial:       profile.Initial,
			BackHref:      vm.Nav.DemoLinks.Profile,
			OtherHref:     demoPlaceHref(demoFollowersPath, vm.Visit, from),
			OtherWord:     profile.FollowersWord,
			OtherCount:    profile.FollowersCount,
		}
		if followers {
			names = world.VisitorFollowers()
			lm.Kind = "followers"
			lm.Word, lm.Count = profile.FollowersWord, profile.FollowersCount
			lm.OtherHref = demoPlaceHref(demoFollowingPath, vm.Visit, from)
			lm.OtherWord, lm.OtherCount = profile.FollowingWord, profile.FollowingCount
		}
		for _, n := range names {
			lm.People = append(lm.People, demoPerson{Username: n, Initial: service.InitialOf(n)})
		}
		serveDemoPlace(w, tmpl, demoPeopleListTemplate, lm)
	}
}
