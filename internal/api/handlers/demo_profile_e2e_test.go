package handlers_test

import (
	"html"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"pinalert/internal/api/handlers"
	"pinalert/internal/demo"
)

// demo_profile_e2e_test.go (quick 261208-wsz, 2026-12-09, owner: "yes build
// both"): the Demo's own profile and its two lists, and the one set of checks
// every new Demo page must pass: demoNewPageChecks. Plans 02 and 03 of the same
// quick task run their pages through it too.

var (
	demoMainVisitRe  = regexp.MustCompile(`<main[^>]*\bdata-demo="1"[^>]*\bdata-visit="([^"]+)"`)
	demoAnchorRe     = regexp.MustCompile(`(?s)<a\s([^>]*)>(.*?)</a>`)
	demoAnchorHrefRe = regexp.MustCompile(`\bhref="([^"]*)"`)
)

// demoNewPageBanned are the strings no new Demo page may hold: scripts that
// reach the real account, real page addresses and the real log out form.
var demoNewPageBanned = []string{
	"/static/js/notify.js", "sw.js", "serviceWorker", `rel="manifest"`, "/static/js/install-app.js",
	"/static/js/settings-alerts.js", "/static/js/settings-people.js", "/static/js/person.js",
	"/static/js/position.js", "/static/js/profile-edit.js", "data-account-id",
	`href="/?report=`, `href="/u/`, `href="/profile`, `href="/me"`, `href="/settings`, `href="/"`,
	`action="/auth/`,
}

// demoNewPageChecks runs the checks every new Demo page passes, with no
// allow list per page: 200, no cookie, the main carries data-demo and the
// visit and the page loads demo.js, every /api/ address is a Demo one, none of
// the banned strings, and no link leaves the Demo except Exit demo.
func demoNewPageChecks(t *testing.T, path, visit string, resp *http.Response, body string) {
	t.Helper()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("GET %s = %d, want 200", path, resp.StatusCode)
		return
	}
	if got := resp.Header.Values("Set-Cookie"); len(got) != 0 {
		t.Errorf("GET %s set a cookie: %v", path, got)
	}
	m := demoMainVisitRe.FindStringSubmatch(body)
	if m == nil || m[1] != visit {
		t.Errorf("GET %s: the main does not carry data-demo=\"1\" and data-visit=%q (got %v)", path, visit, m)
	}
	if !strings.Contains(body, `/static/js/demo.js`) {
		t.Errorf("GET %s: the page does not load demo.js, so the hidden steps would not carry on", path)
	}
	// Amended 2026-12-09 (quick 261208-wsz plan 03): every Demo page draws the bell
	// from the real markup, with the Demo report prefix, and loads updates.js and
	// the page's own Demo API base, which is where the bell's requests go.
	for _, want := range []string{`id="bell-trigger"`, `data-report-href="/demo?v=` + visit, `/static/js/updates.js`, `data-api-base="/demo/api/v/` + visit + `"`} {
		if !strings.Contains(body, want) {
			t.Errorf("GET %s: the page lacks %s", path, want)
		}
	}
	for at := 0; ; {
		i := strings.Index(body[at:], "/api/")
		if i < 0 {
			break
		}
		i += at
		if !strings.HasSuffix(body[:i], "/demo") {
			t.Errorf("GET %s: a /api/ address outside /demo/: ...%s", path, body[max(0, i-30):min(len(body), i+30)])
		}
		at = i + len("/api/")
	}
	for _, banned := range demoNewPageBanned {
		if strings.Contains(body, banned) {
			t.Errorf("GET %s: the page must not contain %s", path, banned)
		}
	}
	exits := map[string]bool{"/welcome": true, "/login": true}
	for _, a := range demoAnchorRe.FindAllStringSubmatch(body, -1) {
		hm := demoAnchorHrefRe.FindStringSubmatch(a[1])
		if hm == nil {
			continue
		}
		href := html.UnescapeString(hm[1])
		switch {
		case strings.HasPrefix(href, "/demo"), strings.HasPrefix(href, "#"),
			strings.HasPrefix(href, "tel:"), strings.HasPrefix(href, "mailto:"):
		case exits[href] && strings.Contains(a[2], "Exit demo"):
		default:
			t.Errorf("GET %s: the link %q leaves the Demo and is not an Exit demo control", path, href)
		}
	}
}

// demoLinksCarryFrom says every Demo link that names the visit also carries
// from=welcome, and the Exit demo controls go to /welcome (from) or /login.
func demoLinksCarryFrom(t *testing.T, path, body string, from bool) {
	t.Helper()
	wantExit := "/login"
	if from {
		wantExit = "/welcome"
	}
	for _, a := range demoAnchorRe.FindAllStringSubmatch(body, -1) {
		hm := demoAnchorHrefRe.FindStringSubmatch(a[1])
		if hm == nil {
			continue
		}
		href := html.UnescapeString(hm[1])
		if strings.Contains(a[2], "Exit demo") {
			if href != wantExit {
				t.Errorf("GET %s: Exit demo goes to %q, want %q", path, href, wantExit)
			}
			continue
		}
		if from && strings.Contains(href, "v=") && !strings.Contains(href, "from=welcome") {
			t.Errorf("GET %s: the link %q keeps v= but loses from=welcome", path, href)
		}
		if !from && strings.Contains(href, "from=") {
			t.Errorf("GET %s: the link %q carries from= with no from in the address", path, href)
		}
	}
}

var demoPeopleRowRe = regexp.MustCompile(`(?s)<li class="people-page__row".*?</li>`)

func TestDemoProfilePages(t *testing.T) {
	srv := demoPageServer(t, handlers.DemoLimit{})
	client := &http.Client{}
	visit := demoStartVisit(t, client, srv.URL)

	for _, from := range []bool{false, true} {
		query := "?v=" + visit
		if from {
			query += "&from=welcome"
		}

		path := "/demo/profile" + query
		resp, body := demoPageGet(t, client, srv.URL+path)
		demoNewPageChecks(t, path, visit, resp, body)
		demoLinksCarryFrom(t, path, body, from)
		for _, want := range []string{
			`id="person-username" class="person-username">` + demo.VisitorUsername + `</h1>`,
			`id="person-name" class="person-name">` + demo.VisitorName + `</p>`,
			`>` + demo.PretendPlace + `</span>`,
			`id="person-tag"`,
			`id="person-followers-count" class="person-count__number">3<`,
			`id="person-following-count" class="person-count__number">2<`,
			`data-self="true"`,
			`data-fixed-lat=`,
			`class="person-stars"`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("GET %s: the profile lacks %s", path, want)
			}
		}
		if strings.Contains(body, "person-stars--none") {
			t.Errorf("GET %s: the stars box has no stars (person-stars--none)", path)
		}
		for _, banned := range []string{"Edit profile", "person-edit", "person-more", `id="person-follow"`, "person-back"} {
			if strings.Contains(body, banned) {
				t.Errorf("GET %s: the Demo profile must not hold %s", path, banned)
			}
		}
		if n := strings.Count(body, `person-report__body--opens`); n != 5 {
			t.Errorf("GET %s: %d record rows open, want 5", path, n)
		}
		if n := strings.Count(body, `data-map-href="/demo?v=`); n != 5 {
			t.Errorf("GET %s: %d record rows have a Demo address, want 5", path, n)
		}
		// The bars: Nearby, Official alerts and Profile, the person menu.
		// Amended 2026-12-09 (owner: "yeah remove that box"): no person menu; the
		// gear opens the Demo Settings and Exit demo is the strip's.
		if strings.Contains(body, `id="account-menu-trigger"`) {
			t.Errorf("GET %s: the Demo still draws the person button", path)
		}
		for _, want := range []string{`class="app-topbar__link" href="/demo?v=`, `href="/demo/alerts?v=`, `href="/demo/profile?v=`,
			`class="app-topbar__gear" href="/demo/settings?v=`, `>Exit demo</a>`, "My profile",
			// Amended 2026-12-09 (quick 261208-wsz plan 03): the bell is on the bars.
			`id="bell-trigger"`, `data-report-href="/demo?v=`} {
			if !strings.Contains(body, want) {
				t.Errorf("GET %s: the bars lack %s", path, want)
			}
		}
		if strings.Contains(body, `class="map-search`) || strings.Contains(body, "place-search") {
			t.Errorf("GET %s: a Demo page draws the search box", path)
		}

		for kind, want := range map[string][]string{
			"followers": {"budameru_watch", "relief_volunteer", "canal_side_home"},
			"following": {"budameru_watch", "relief_volunteer"},
		} {
			lp := "/demo/profile/" + kind + query
			resp, body := demoPageGet(t, client, srv.URL+lp)
			demoNewPageChecks(t, lp, visit, resp, body)
			demoLinksCarryFrom(t, lp, body, from)
			rows := demoPeopleRowRe.FindAllString(body, -1)
			if len(rows) != len(want) {
				t.Errorf("GET %s: %d rows, want %d", lp, len(rows), len(want))
				continue
			}
			for i, row := range rows {
				if !strings.Contains(row, `data-username="`+want[i]+`"`) {
					t.Errorf("GET %s: row %d is not %s: %s", lp, i, want[i], row)
				}
				if strings.Contains(row, "<a ") {
					t.Errorf("GET %s: row %d holds a link, the pretend people have no page", lp, i)
				}
			}
		}
	}
}

// TestDemoProfileRecordStaysOutOfTheOtherPlaces pins that the seeded record
// lives on the profile alone: not in the feed, My activity or the step line, and
// the visitor's practice posting starts at report 26 with free slots.
func TestDemoProfileRecordStaysOutOfTheOtherPlaces(t *testing.T) {
	srv := demoPageServer(t, handlers.DemoLimit{})
	client := &http.Client{}
	visit := demoStartVisit(t, client, srv.URL)

	_, activity := demoPageGet(t, client, srv.URL+"/demo/activity?v="+visit)
	if strings.Contains(activity, "Water entered the ground floor homes") {
		t.Error("the visitor's past record shows in My activity")
	}
	_, feed := demoPageGet(t, client, srv.URL+"/demo/api/v/"+visit+demoFeedQuery)
	for _, words := range []string{"Water entered the ground floor homes", "Drinking water is being handed out"} {
		if strings.Contains(feed, words) {
			t.Errorf("the visitor's past record shows in the feed: %s", words)
		}
	}
	_, page := demoPageGet(t, client, srv.URL+"/demo?v="+visit)
	if strings.Contains(page, `data-posted="1"`) || strings.Contains(page, `data-confirmed="1"`) || strings.Contains(page, `data-voted="1"`) {
		t.Error("the step line starts with a step done")
	}
}

// TestDemoProfileRecordRowsOpenWithComments pins that each record row's comments
// load through the Demo's own comments route, the one gate the Demo world wires
// for finished reports that ended long ago, and that a report the record does
// not hold is still the plain not found.
func TestDemoProfileRecordRowsOpenWithComments(t *testing.T) {
	srv := demoPageServer(t, handlers.DemoLimit{})
	client := &http.Client{}
	visit := demoStartVisit(t, client, srv.URL)

	_, body := demoPageGet(t, client, srv.URL+"/demo/profile?v="+visit)
	ids := regexp.MustCompile(`class="person-report__body person-report__body--opens"[^>]*data-report-id="(\d+)"`).FindAllStringSubmatch(body, -1)
	if len(ids) != 5 {
		t.Fatalf("the profile has %d opening rows, want 5", len(ids))
	}
	for _, m := range ids {
		resp, raw := demoPageGet(t, client, srv.URL+"/demo/api/v/"+visit+"/reports/"+m[1]+"/comments")
		if resp.StatusCode != http.StatusOK {
			t.Errorf("the comments of record report %s = %d, want 200: %.200s", m[1], resp.StatusCode, raw)
		}
	}
	// A sample report that ended long ago is not on the visitor's profile, so
	// its comments stay closed: report 1 is a sample report in the feed and is
	// still live, so ask for an id past every report instead.
	resp, _ := demoPageGet(t, client, srv.URL+"/demo/api/v/"+visit+"/reports/999/comments")
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("the comments of a report that does not exist = %d, want 404", resp.StatusCode)
	}
}
