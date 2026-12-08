// settings_list_page_e2e_test.go proves the Settings list pages over the real
// router and a real Postgres. The owner, 2026-12-08: "i think the blocked page
// should open in like a new page instead of pop up", then, of the People and
// reports rows of Settings: "all these should open in a new page instead of pop
// ups". Muted reports, Muted people and Blocked people are each a page,
// /settings/muted-reports, /settings/muted-people and /settings/blocked, in the
// shell of the Followers and Following page, signed in only like /settings.
// Every package level identifier added here carries the blkp prefix.
package handlers_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"pinalert/internal/api"
	sqlcgen "pinalert/internal/store/sqlc"
)

// blkpPages is every Settings list page with the words the server writes for
// it: the title (the Settings row's label), the empty title and line, and the
// error title.
var blkpPages = []struct {
	path, kind, title, emptyTitle, emptyLine, errorTitle string
}{
	{"/settings/muted-reports", "muted-reports", "Muted reports", "No muted reports", "Reports you mute show here, with a way to turn them back on.", "Couldn&#39;t load muted reports"},
	{"/settings/muted-people", "muted-people", "Muted people", "No muted people", "People you mute show here, with a way to unmute them.", "Couldn&#39;t load this list"},
	{"/settings/blocked", "blocked", "Blocked people", "No blocked people", "People you block show here, with a way to unblock them.", "Couldn&#39;t load this list"},
}

// TestSettingsListPages: each page is 200 HTML for a signed in account, never
// stored or indexed, titled with the row's label in the tab and the top bar,
// with Back to Settings, its kind for the script, its own empty and error
// words, and the page script; signed out it gets exactly the answer /settings
// gives.
func TestSettingsListPages(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	me, _ := p907Person(t, srv, mailer, pool, "blkp-me@example.com", "blkp_me", true)

	for _, p := range blkpPages {
		status, body, header := jmaPage(t, me, srv.URL, p.path)
		if status != http.StatusOK {
			t.Fatalf("GET %s: status = %d, want 200, body %s", p.path, status, body)
		}
		if ct := header.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
			t.Errorf("GET %s: content type = %q", p.path, ct)
		}
		if header.Get("Cache-Control") != "no-store" || header.Get("X-Robots-Tag") != "noindex" {
			t.Errorf("GET %s: headers %v, want no-store and noindex", p.path, header)
		}
		for _, want := range []string{
			"<title>Pinalert: " + p.title + "</title>",
			`<h1 class="app-topbar__title">` + p.title + `</h1>`,
			`<h1 id="settings-list-title" class="settings-list__title">` + p.title + `</h1>`,
			`<main id="settings-list" class="people-page settings-list" data-kind="` + p.kind + `">`,
			`<a id="settings-list-back" class="btn people-page__back" href="/settings" aria-label="Back" data-history-back>`,
			`<h2 id="settings-list-empty-title" tabindex="-1">` + p.emptyTitle + `</h2>`,
			`<p>` + p.emptyLine + `</p>`,
			`<h2>` + p.errorTitle + `</h2>`,
			`/static/js/settings-list-page.js?v=`,
			`/static/css/people-list-page.css?v=`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("GET %s lacks %q", p.path, want)
			}
		}
		// The phone top bar's Back goes to Settings too, and the gear is not
		// drawn: this is a page of Settings.
		if !strings.Contains(body, `<a class="app-topbar__back" href="/settings" aria-label="Back">`) {
			t.Errorf("GET %s: the top bar Back is not a link to /settings", p.path)
		}
		if strings.Contains(body, "app-topbar__gear") {
			t.Errorf("GET %s draws the Settings gear", p.path)
		}
		// Only the muted reports list carries the muted rows' class.
		if got := strings.Contains(body, `class="people-page__list muted-list"`); got != (p.kind == "muted-reports") {
			t.Errorf("GET %s: muted-list class present = %v", p.path, got)
		}
		// A page, not a window.
		for _, gone := range []string{`id="people-list-window"`, "/static/js/people-list.js", `id="settings-muted-window"`} {
			if strings.Contains(body, gone) {
				t.Errorf("GET %s holds %q", p.path, gone)
			}
		}
	}

	// Signed out: the same answer as /settings.
	anon := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	wantStatus, _, wantHeader := p907Do(t, anon, http.MethodGet, srv.URL+"/settings", "")
	if wantStatus == http.StatusOK {
		t.Fatalf("signed out /settings is 200; the gate is missing")
	}
	for _, p := range blkpPages {
		status, body, header := p907Do(t, anon, http.MethodGet, srv.URL+p.path, "")
		if status != wantStatus || header.Get("Location") != wantHeader.Get("Location") {
			t.Errorf("signed out %s: %d %q, want %d %q like /settings", p.path, status, header.Get("Location"), wantStatus, wantHeader.Get("Location"))
		}
		if strings.Contains(body, "settings-list") {
			t.Errorf("signed out %s drew the page", p.path)
		}
	}

	// Only GET is routed.
	for _, p := range blkpPages {
		if status, _, _ := p907Do(t, me, http.MethodPost, srv.URL+p.path, ""); status == http.StatusOK {
			t.Errorf("POST %s: status 200, want it refused", p.path)
		}
	}
}

// TestSettingsListPagesUseThePeopleReadBucket: Muted people and Blocked people
// take a token from the per account people read bucket like the Followers and
// Following pages, and a refusal is the same 429 page. Muted reports has no
// bucket, like /settings and its list API, GET /api/me/muted-reports.
func TestSettingsListPagesUseThePeopleReadBucket(t *testing.T) {
	srv, mailer, pool := newE2EServerWith(t, func(d *api.Deps, _ *sqlcgen.Queries) {
		d.RateLimits.PeopleRead = api.BucketLimit{Every: time.Hour, Burst: 2}
		d.RateLimits.PeopleAction = e2eGenerousBucket
	})
	a, _ := p907Person(t, srv, mailer, pool, "blkp-rl-a@example.com", "blkp_rl_a", true)

	for _, path := range []string{"/settings/muted-people", "/settings/blocked"} {
		if status, body, _ := jmaPage(t, a, srv.URL, path); status != http.StatusOK {
			t.Fatalf("GET %s: status = %d, want 200, body %s", path, status, body)
		}
	}
	for _, path := range []string{"/settings/muted-people", "/settings/blocked"} {
		status, body, header := jmaPage(t, a, srv.URL, path)
		if status != http.StatusTooManyRequests {
			t.Fatalf("GET %s past the bucket: status = %d, want 429", path, status)
		}
		if ct := header.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
			t.Errorf("GET %s: the 429 content type = %q", path, ct)
		}
		if header.Get("Retry-After") == "" || !strings.Contains(body, "You can try again in") {
			t.Errorf("GET %s: the 429 lacks Retry-After or its sentence", path)
		}
	}
	// The bucket is empty, and Muted reports and Settings still open.
	for _, path := range []string{"/settings/muted-reports", "/settings"} {
		if status, body, _ := jmaPage(t, a, srv.URL, path); status != http.StatusOK {
			t.Errorf("GET %s with the people read bucket empty: status = %d, want 200, body %.200s", path, status, body)
		}
	}
}
