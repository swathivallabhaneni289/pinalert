package handlers_test

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"pinalert/internal/api/handlers"
)

// demo_settings_e2e_test.go (quick 261208-wsz plan 02, 2026-12-09, owner: "yes
// build both"): the Demo's Settings and its three People and reports lists run
// through demoNewPageChecks with no exception, and the behaviour list of the
// plan. The drift guard against the real Settings is demo_drift_test.go.

var (
	demoSectionTitleRe = regexp.MustCompile(`class="place-section__title"[^>]*>([^<]*)<`)
	demoRowLabelRe     = regexp.MustCompile(`class="place-row__label[^"]*">([^<]*)<`)
	demoScriptSrcRe    = regexp.MustCompile(`<script[^>]*\bsrc="([^"?]*)`)
)

// demoSettingsListWords are the title and the empty state words of each Demo
// list page, as settingsListKinds in settings_list_page.go gives them.
var demoSettingsListWords = map[string][3]string{
	"muted-reports": {"Muted reports", "No muted reports", "Reports you mute show here, with a way to turn them back on."},
	"muted-people":  {"Muted people", "No muted people", "People you mute show here, with a way to unmute them."},
	"blocked":       {"Blocked people", "No blocked people", "People you block show here, with a way to unblock them."},
}

func TestDemoSettingsPages(t *testing.T) {
	srv := demoPageServer(t, handlers.DemoLimit{})
	client := &http.Client{}
	visit := demoStartVisit(t, client, srv.URL)

	for _, from := range []bool{false, true} {
		query := "?v=" + visit
		if from {
			query += "&from=welcome"
		}
		exit := `href="/login"`
		if from {
			exit = `href="/welcome"`
		}

		path := "/demo/settings" + query
		resp, body := demoPageGet(t, client, srv.URL+path)
		demoNewPageChecks(t, path, visit, resp, body)
		demoLinksCarryFrom(t, path, body, from)

		var titles []string
		for _, m := range demoSectionTitleRe.FindAllStringSubmatch(body, -1) {
			titles = append(titles, m[1])
		}
		if got, want := strings.Join(titles, "|"), "Activity|Notifications|People and reports|About Pinalert|Account"; got != want {
			t.Errorf("GET %s: the section titles are %q, want %q", path, got, want)
		}
		// The Account section holds exactly one row, Exit demo.
		account := body[strings.Index(body, `id="settings-account-title"`):]
		account = account[:strings.Index(account, "</section>")]
		if labels := demoRowLabelRe.FindAllStringSubmatch(account, -1); len(labels) != 1 || labels[0][1] != "Exit demo" {
			t.Errorf("GET %s: the Account rows are %v, want exactly Exit demo", path, labels)
		}
		if !strings.Contains(account, exit) {
			t.Errorf("GET %s: Exit demo does not go to %s", path, exit)
		}
		for _, banned := range []string{"Log out", "Delete my account", `action="/auth/`, `place-row__label">Low data view`, `href="/low`, "Add to Dock", "Install app", "settings-device-install", "settings-device-blocked", "settings-device-unsupported", "settings-radius-nohome"} {
			if strings.Contains(body, banned) {
				t.Errorf("GET %s: the Demo Settings must not hold %q", path, banned)
			}
		}

		// The People and reports rows show 0 and open the three Demo lists.
		for kind, row := range map[string]string{"muted-reports": "settings-muted-row", "muted-people": "settings-muted-people-row", "blocked": "settings-blocked-row"} {
			want := `id="` + row + `" href="/demo/settings/` + kind + `?v=` + visit
			if from {
				want += `&amp;from=welcome`
			}
			if !strings.Contains(body, want+`"`) {
				t.Errorf("GET %s: the %s row does not open the Demo list: want %s", path, kind, want)
			}
		}
		if n := strings.Count(body, `class="place-row__value" id="settings-`); n != 3 || strings.Count(body, `-value">0</span>`) != 3 {
			t.Errorf("GET %s: the three People and reports rows do not all show 0", path)
		}
		// The Activity row opens the Demo My activity, v= and from= kept.
		if want := `href="/demo/activity?v=` + visit; !strings.Contains(body, want) {
			t.Errorf("GET %s: the My activity row does not open the Demo My activity: want %s", path, want)
		}
		// The switch is off with no script, the select holds the real distances.
		for _, want := range []string{`role="switch" id="settings-device-switch"`, `<option value="5" selected>5 km</option>`, `<option value="1">1 km</option>`, `<option value="10">10 km</option>`} {
			if !strings.Contains(body, want) {
				t.Errorf("GET %s: the Notifications box lacks %s", path, want)
			}
		}
		// Disclaimer and Policy are buttons that open the reader in place.
		for _, part := range []string{"disclaimer", "policy"} {
			if !strings.Contains(body, `<button type="button" class="place-row" data-open-reader="`+part+`" aria-haspopup="dialog">`) {
				t.Errorf("GET %s: the %s row is not a reader button", path, part)
			}
		}
		// No account script, no push script, no install script.
		for _, m := range demoScriptSrcRe.FindAllStringSubmatch(body, -1) {
			switch m[1] {
			// Amended 2026-12-09 (quick 261208-wsz plan 03): updates.js is the
			// bell's script, which the Demo bars draw now; it takes its addresses
			// from the page's Demo base.
			// Amended 2026-12-09 (quick 261209-2jt plan 03): demo-tour.js, the guided
			// tour, loads right after demo.js on every Demo page; it sends no request.
			case "/static/js/theme.js", "/static/js/api-base.js", "/static/js/account-menu.js", "/static/js/app-bar.js", "/static/js/updates.js", "/static/js/reader.js", "/static/js/demo.js", "/static/js/demo-tour.js":
			default:
				t.Errorf("GET %s: the page loads %s, which is not on the Demo Settings list", path, m[1])
			}
		}
		// The gear is not drawn on the Settings screen itself, as on the real page.
		if strings.Contains(body, "app-topbar__gear") {
			t.Errorf("GET %s: the gear is drawn on the Settings screen", path)
		}
		// The phone back arrow goes to Nearby, as the real one goes to "/".
		if want := `class="app-topbar__back" href="/demo?v=` + visit; !strings.Contains(body, want) {
			t.Errorf("GET %s: the back arrow does not go to the Demo Nearby", path)
		}
		// The legal text has the real Call button and contact address, and no other link.
		if !strings.Contains(body, `href="tel:`) {
			t.Errorf("GET %s: the reader lacks the legal text's Call button", path)
		}

		// The three lists.
		for kind, words := range demoSettingsListWords {
			lp := "/demo/settings/" + kind + query
			resp, body := demoPageGet(t, client, srv.URL+lp)
			demoNewPageChecks(t, lp, visit, resp, body)
			demoLinksCarryFrom(t, lp, body, from)
			if want := `<h1 id="settings-list-title" class="settings-list__title">` + words[0] + `</h1>`; !strings.Contains(body, want) {
				t.Errorf("GET %s: the title is not %q", lp, words[0])
			}
			if want := `<h1 class="app-topbar__title">` + words[0] + `</h1>`; !strings.Contains(body, want) {
				t.Errorf("GET %s: the phone title is not %q", lp, words[0])
			}
			for _, want := range []string{words[1], words[2]} {
				if !strings.Contains(body, want) {
					t.Errorf("GET %s: the empty state lacks %q", lp, want)
				}
			}
			back := `id="settings-list-back" class="btn people-page__back" href="/demo/settings?v=` + visit
			if !strings.Contains(body, back) {
				t.Errorf("GET %s: back does not go to the Demo Settings", lp)
			}
			if !strings.Contains(body, `class="app-topbar__back" href="/demo/settings?v=`+visit) {
				t.Errorf("GET %s: the phone back arrow does not go to the Demo Settings", lp)
			}
			for _, banned := range []string{"Remove all", "settings-list-page.js", "people-page__list"} {
				if strings.Contains(body, banned) {
					t.Errorf("GET %s: the Demo list page must not hold %q", lp, banned)
				}
			}
			// Amended 2026-12-09 (quick 261208-wsz plan 03): the old ban on
			// skeleton-row stood for the list's own loading rows. The bell now
			// draws its three, so the page holds exactly those and no more.
			if n := strings.Count(body, "skeleton-row"); n != 3 {
				t.Errorf("GET %s: the Demo list page holds %d skeleton rows, want only the bell's 3", lp, n)
			}
		}
	}
}

// TestDemoSettingsChrome pins the gear and the person menu: the phone gear and
// the laptop menu's Settings item open the Demo Settings, on the other Demo
// pages (the gear is not drawn on the Settings screen itself).
func TestDemoSettingsChrome(t *testing.T) {
	srv := demoPageServer(t, handlers.DemoLimit{})
	client := &http.Client{}
	visit := demoStartVisit(t, client, srv.URL)
	for _, from := range []bool{false, true} {
		query := "?v=" + visit
		gear := `class="app-topbar__gear" href="/demo/settings?v=` + visit
		item := `class="account-menu__item" href="/demo/settings?v=` + visit
		if from {
			query += "&from=welcome"
			gear += `&amp;from=welcome`
			item += `&amp;from=welcome`
		}
		// The Settings screens (the page and its lists) draw no gear, as the real
		// ones do (NavView.ShowGear), but their menu has the Settings item.
		for _, place := range []string{"/demo", "/demo/alerts", "/demo/activity", "/demo/profile", "/demo/profile/followers", "/demo/settings/muted-reports", "/demo/settings"} {
			resp, body := demoPageGet(t, client, srv.URL+place+query)
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("GET %s%s = %d", place, query, resp.StatusCode)
			}
			onSettings := strings.HasPrefix(place, "/demo/settings")
			if has := strings.Contains(body, gear+`" aria-label="Settings"`); has == onSettings {
				t.Errorf("GET %s%s: the gear opens the Demo Settings = %v, want %v", place, query, has, !onSettings)
			}
			if !strings.Contains(body, item+`"`) {
				t.Errorf("GET %s%s: the person menu has no Settings item for the Demo Settings", place, query)
			}
			menu := body[strings.Index(body, `id="account-menu"`):]
			menu = menu[:strings.Index(menu, "</div>")]
			var labels []string
			for _, a := range demoAnchorRe.FindAllStringSubmatch(menu, -1) {
				labels = append(labels, strings.Join(strings.Fields(regexp.MustCompile(`<[^>]*>`).ReplaceAllString(a[2], "")), " "))
			}
			if got := strings.Join(labels, "|"); got != "My profile|Settings|Exit demo" {
				t.Errorf("GET %s%s: the person menu reads %q, want My profile|Settings|Exit demo", place, query, got)
			}
		}
	}
}

// TestDemoActivityBackArrows pins the My activity back arrows (2026-12-09): the
// list goes to the Demo Settings, a part opened from the list carries back=list
// and goes back to the list, and a part opened without it goes to the Demo
// Settings; the value is compared exactly and never echoed.
func TestDemoActivityBackArrows(t *testing.T) {
	srv := demoPageServer(t, handlers.DemoLimit{})
	client := &http.Client{}
	visit := demoStartVisit(t, client, srv.URL)
	listHref := `/demo/activity?v=` + visit
	settingsHref := `/demo/settings?v=` + visit

	_, list := demoPageGet(t, client, srv.URL+listHref)
	if want := `class="app-topbar__back" href="` + settingsHref + `"`; !strings.Contains(list, want) {
		t.Errorf("the My activity list's back arrow does not go to the Demo Settings")
	}
	if want := `<h1 class="app-topbar__title">My activity</h1>`; !strings.Contains(list, want) {
		t.Errorf("the My activity list's phone title is not My activity")
	}
	for _, key := range []string{"confirmed", "disputed", "resolved", "ended"} {
		want := `href="` + listHref + `&amp;part=` + key + `&amp;back=list"`
		if !strings.Contains(list, want) {
			t.Errorf("the list lacks the part link %s", want)
		}
		_, fromList := demoPageGet(t, client, srv.URL+listHref+"&part="+key+"&back=list")
		if want := `class="app-topbar__back" href="` + listHref + `"`; !strings.Contains(fromList, want) {
			t.Errorf("part %s opened from the list does not go back to the list", key)
		}
		if want := `class="activity-back" href="` + listHref + `"`; !strings.Contains(fromList, want) {
			t.Errorf("part %s opened from the list: the laptop back arrow does not go to the list", key)
		}
		_, bare := demoPageGet(t, client, srv.URL+listHref+"&part="+key)
		if want := `class="app-topbar__back" href="` + settingsHref + `"`; !strings.Contains(bare, want) {
			t.Errorf("part %s opened without back=list does not go to the Demo Settings", key)
		}
	}
	// Only the exact word counts, and it is never written into the page.
	_, odd := demoPageGet(t, client, srv.URL+listHref+"&part=confirmed&back=LIST%22%3Cb%3E")
	if strings.Contains(odd, "LIST") || !strings.Contains(odd, `class="app-topbar__back" href="`+settingsHref+`"`) {
		t.Errorf("back with another value changed the arrow or was echoed")
	}
}
