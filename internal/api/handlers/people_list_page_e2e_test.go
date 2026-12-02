// people_list_page_e2e_test.go proves quick 261201-jma end to end over the real
// router and a real Postgres. The owner, 2026-12-01, after following ravi.k:
// "I just checked my following list, and that opens like a small pop-up. What if
// I have like 100 people that I'm following? ... I think we should make sure it
// does something which will be easy to see." The Followers and Following lists
// now open as their own pages, /u/{username}/followers and
// /u/{username}/following, and the list API gains limit, q and richer rows.
// Every person here is seeded with a public profile, so nothing depends on the
// private flag (quick 261201-jle removes it). Every package level identifier
// added here carries the jma prefix.
package handlers_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"pinalert/internal/api"
	sqlcgen "pinalert/internal/store/sqlc"
	"pinalert/internal/testutil"
)

// jmaEntries returns the entries of a list answer as objects.
func jmaEntries(t *testing.T, obj map[string]any) []map[string]any {
	t.Helper()
	raw, ok := obj["entries"].([]any)
	if !ok {
		t.Fatalf("entries is not a list: %v", obj["entries"])
	}
	out := make([]map[string]any, 0, len(raw))
	for _, e := range raw {
		out = append(out, e.(map[string]any))
	}
	return out
}

// jmaNames returns the usernames of a list answer, in order.
func jmaNames(t *testing.T, obj map[string]any) []string {
	t.Helper()
	var out []string
	for _, e := range jmaEntries(t, obj) {
		out = append(out, e["username"].(string))
	}
	return out
}

// TestFollowListAPI: the rows carry the name, the tag and the reader's follow
// state; q filters by username or a word of the name; limit pages; blocked
// people never show.
func TestFollowListAPI(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	viewer, viewerID := p907Person(t, srv, mailer, pool, "jma-api-viewer@example.com", "jl_viewer", true)
	now := time.Now().UTC()

	owner := testutil.SeedPublicReporter(t, pool, "jma-api-owner@example.com", "jl_owner", "sess-jl-owner", now)
	followed := testutil.SeedPublicReporter(t, pool, "jma-api-ravi@example.com", "ravi_a", "sess-ravi-a", now)
	reliable := testutil.SeedPublicReporter(t, pool, "jma-api-rani@example.com", "rani_b", "sess-rani-b", now)
	if _, err := pool.Exec(context.Background(), "UPDATE accounts SET display_name = 'Sita Kumari' WHERE id = $1", reliable); err != nil {
		t.Fatalf("naming rani_b: %v", err)
	}
	plain := testutil.SeedPerson(t, pool, "jma-api-plain@example.com", "jl_plain", true)
	if _, err := pool.Exec(context.Background(), "UPDATE accounts SET display_name = 'Person jl_plain' WHERE id = $1", plain); err != nil {
		t.Fatalf("naming jl_plain: %v", err)
	}
	blockedByViewer := testutil.SeedPerson(t, pool, "jma-api-blocked@example.com", "ra_blocked", true)
	blockerOfViewer := testutil.SeedPerson(t, pool, "jma-api-blocker@example.com", "ra_blocker", true)
	testutil.SeedBlock(t, pool, viewerID, blockedByViewer)
	testutil.SeedBlock(t, pool, blockerOfViewer, viewerID)
	testutil.SeedFollow(t, pool, viewerID, followed, now.Add(-10*time.Hour))
	for i, id := range []int64{followed, reliable, plain, viewerID, blockedByViewer, blockerOfViewer} {
		testutil.SeedFollow(t, pool, id, owner, now.Add(-time.Duration(i+1)*time.Hour))
	}

	// Rich rows, newest follow first.
	body, list := p907Get(t, viewer, srv, "/api/people/jl_owner/followers", http.StatusOK)
	got := jmaEntries(t, list)
	if names := jmaNames(t, list); strings.Join(names, ",") != "ravi_a,rani_b,jl_plain,jl_viewer" {
		t.Fatalf("followers = %v, want ravi_a, rani_b, jl_plain, jl_viewer", names)
	}
	want := []map[string]any{
		{"username": "ravi_a", "name": "ravi_a", "reliable": true, "following": true, "can_follow": false, "is_you": false},
		{"username": "rani_b", "name": "Sita Kumari", "reliable": true, "following": false, "can_follow": true, "is_you": false},
		// Amended 2026-12-02 (owner, quick 261202-fal): a New reporter can be followed.
		{"username": "jl_plain", "name": "Person jl_plain", "reliable": false, "following": false, "can_follow": true, "is_you": false},
		{"username": "jl_viewer", "name": "Person jl_viewer", "reliable": false, "following": false, "can_follow": false, "is_you": true},
	}
	for i, w := range want {
		for k, v := range w {
			if got[i][k] != v {
				t.Errorf("row %d %s = %v, want %v", i, k, got[i][k], v)
			}
		}
		if len(got[i]) != len(w) {
			t.Errorf("row %d has keys %v, want exactly %d", i, got[i], len(w))
		}
	}
	if strings.Contains(body, `"id"`) {
		t.Errorf("the list carries an id key: %s", body)
	}
	p907WalkKeys(t, "followers", any(list))

	// q: a username prefix, with the people search normalising.
	for _, q := range []string{"ra", "@RA", "  ra "} {
		_, l := p907Get(t, viewer, srv, "/api/people/jl_owner/followers?q="+url.QueryEscape(q), http.StatusOK)
		if names := jmaNames(t, l); strings.Join(names, ",") != "ravi_a,rani_b" {
			t.Errorf("q %q = %v, want ravi_a, rani_b (never a blocked person)", q, names)
		}
		if l["others_count"] != float64(0) || l["others_text"] != "" {
			t.Errorf("q %q: others = %v %v, want 0 and empty", q, l["others_count"], l["others_text"])
		}
	}
	// q: a word of the name.
	_, l := p907Get(t, viewer, srv, "/api/people/jl_owner/followers?q=kumari", http.StatusOK)
	if names := jmaNames(t, l); strings.Join(names, ",") != "rani_b" {
		t.Errorf("q kumari = %v, want rani_b", names)
	}
	// q: the blocked people never match, whatever the text.
	for _, q := range []string{"ra_bl", "ra_blocked", "ra_blocker"} {
		_, l := p907Get(t, viewer, srv, "/api/people/jl_owner/followers?q="+q, http.StatusOK)
		if names := jmaNames(t, l); len(names) != 0 {
			t.Errorf("q %q = %v, want nobody", q, names)
		}
	}
	// q: nothing matches.
	_, l = p907Get(t, viewer, srv, "/api/people/jl_owner/followers?q=zz", http.StatusOK)
	if len(jmaEntries(t, l)) != 0 || l["others_count"] != float64(0) || l["others_text"] != "" || l["next"] != "" {
		t.Errorf("q zz = %v, want no entries, no others and no next", l)
	}
	// q: only spaces is no filter.
	_, l = p907Get(t, viewer, srv, "/api/people/jl_owner/followers?q=%20%20%20", http.StatusOK)
	if len(jmaEntries(t, l)) != 4 {
		t.Errorf("q of spaces = %v, want the 4 unfiltered rows", jmaNames(t, l))
	}
	// q: 41 characters is refused on field q; 40 passes.
	status, errBody, _ := p907Do(t, viewer, http.MethodGet, srv.URL+"/api/people/jl_owner/followers?q="+strings.Repeat("a", 41), "")
	if status != http.StatusBadRequest {
		t.Fatalf("q of 41: status = %d, want 400, body %s", status, errBody)
	}
	if field, msg := p907ErrorOf(t, errBody); field != "q" || msg != "Search text must be 40 characters or fewer." {
		t.Errorf("q of 41: %q %q, want q and the sentence", field, msg)
	}
	p907Get(t, viewer, srv, "/api/people/jl_owner/followers?q="+strings.Repeat("a", 40), http.StatusOK)

	// Following: the viewer follows ravi_a and jl_owner; rav finds ravi_a only,
	// a row the reader follows.
	_, l = p907Get(t, viewer, srv, "/api/people/jl_viewer/following?q=rav", http.StatusOK)
	if e := jmaEntries(t, l); len(e) != 1 || e[0]["username"] != "ravi_a" || e[0]["following"] != true || e[0]["can_follow"] != false {
		t.Errorf("following q rav = %v, want ravi_a with following true", e)
	}

	// limit and paging: 35 followers come as 30 then 5, with no overlap and in
	// today's order (newest follow first).
	big := testutil.SeedPublicReporter(t, pool, "jma-api-big@example.com", "jl_big", "sess-jl-big", now)
	for i := 0; i < 35; i++ {
		id := testutil.SeedPerson(t, pool, fmt.Sprintf("jma-fan-%02d@example.com", i), fmt.Sprintf("jfan_%02d", i), true)
		testutil.SeedFollow(t, pool, id, big, now.Add(-time.Duration(i+1)*time.Minute))
	}
	_, first := p907Get(t, viewer, srv, "/api/people/jl_big/followers?limit=30", http.StatusOK)
	next, _ := first["next"].(string)
	firstNames := jmaNames(t, first)
	if len(firstNames) != 30 || next == "" {
		t.Fatalf("limit 30: %d rows, next %q, want 30 and a cursor", len(firstNames), next)
	}
	_, second := p907Get(t, viewer, srv, "/api/people/jl_big/followers?limit=30&after="+url.QueryEscape(next), http.StatusOK)
	secondNames := jmaNames(t, second)
	if len(secondNames) != 5 || second["next"] != "" {
		t.Fatalf("the second page: %d rows, next %v, want 5 and no cursor", len(secondNames), second["next"])
	}
	all := append(append([]string{}, firstNames...), secondNames...)
	for i, name := range all {
		if want := fmt.Sprintf("jfan_%02d", i); name != want {
			t.Fatalf("row %d = %s, want %s (newest follow first, no overlap)", i, name, want)
		}
	}
	for _, bad := range []string{"0", "51", "-1", "abc", "3.5", "%20"} {
		status, body, _ := p907Do(t, viewer, http.MethodGet, srv.URL+"/api/people/jl_big/followers?limit="+bad, "")
		if status != http.StatusBadRequest {
			t.Fatalf("limit %q: status = %d, want 400, body %s", bad, status, body)
		}
		if field, msg := p907ErrorOf(t, body); field != "limit" || msg != "Limit must be a whole number from 1 to 50." {
			t.Errorf("limit %q: %q %q, want limit and the sentence", bad, field, msg)
		}
	}
	for _, okLimit := range []int{1, 50} {
		_, l := p907Get(t, viewer, srv, fmt.Sprintf("/api/people/jl_big/followers?limit=%d", okLimit), http.StatusOK)
		if want := min(okLimit, 35); len(jmaEntries(t, l)) != want {
			t.Errorf("limit %d gave %d rows, want %d", okLimit, len(jmaEntries(t, l)), want)
		}
	}

	// q with Show more continues within the filtered set: jfan_1 matches
	// jfan_10 to jfan_19, read 4 at a time.
	var filtered []string
	after := ""
	for page := 0; page < 5; page++ {
		path := "/api/people/jl_big/followers?limit=4&q=jfan_1"
		if after != "" {
			path += "&after=" + url.QueryEscape(after)
		}
		_, l := p907Get(t, viewer, srv, path, http.StatusOK)
		filtered = append(filtered, jmaNames(t, l)...)
		after, _ = l["next"].(string)
		if after == "" {
			break
		}
	}
	if len(filtered) != 10 {
		t.Fatalf("q with Show more read %v, want the 10 jfan_1x", filtered)
	}
	for i, name := range filtered {
		if want := fmt.Sprintf("jfan_1%d", i); name != want {
			t.Errorf("filtered row %d = %s, want %s", i, name, want)
		}
	}
}

// jmaPage reads a page without following a redirect.
func jmaPage(t *testing.T, client *http.Client, base, path string) (int, string, http.Header) {
	t.Helper()
	return p907Do(t, p908NoRedirect(client), http.MethodGet, base+path, "")
}

// TestPeopleListPage: both pages, on someone else's profile and your own, the
// heading with the profile's count, the Back link, the search box, Remove all
// followers on your own Followers page only, the profile's 404 bytes for every
// not found cause, and the signed out answer of the profile. Amended
// 2026-12-01 (owner, quick 261201-ppd): the head also names whose list and
// shows both counts with the server's singular or plural words.
func TestPeopleListPage(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	viewer, viewerID := p907Person(t, srv, mailer, pool, "jma-page-viewer@example.com", "jp_viewer", true)
	now := time.Now().UTC()
	rep := testutil.SeedPublicReporter(t, pool, "jma-page-rep@example.com", "jp_rep", "sess-jp-rep", now)
	var fan int64
	for i := 0; i < 12; i++ {
		id := testutil.SeedPerson(t, pool, fmt.Sprintf("jma-pfan-%02d@example.com", i), fmt.Sprintf("jp_fan_%02d", i), true)
		testutil.SeedFollow(t, pool, id, rep, now.Add(-time.Duration(i+1)*time.Minute))
		if i == 0 {
			fan = id
		}
	}
	testutil.SeedFollow(t, pool, rep, viewerID, now.Add(-time.Hour))
	if _, err := pool.Exec(context.Background(), "UPDATE accounts SET display_name = 'Jaya Rao' WHERE id = $1", rep); err != nil {
		t.Fatalf("naming jp_rep: %v", err)
	}
	// Amended 2026-12-01 (owner, quick 261201-ppd: "i think you can show the
	// number of people following better instead of just writing it following
	// 1"): jp_one has exactly one follower, so its cell reads 1 Follower, never
	// 1 Followers, while the title and the top bar keep the list's name.
	one := testutil.SeedPublicReporter(t, pool, "jma-page-one@example.com", "jp_one", "sess-jp-one", now)
	testutil.SeedFollow(t, pool, fan, one, now.Add(-time.Hour))

	// name, initial, otherCount, otherWord and otherKind are the head of the
	// page (quick 261201-ppd): whose list, and the other list's cell, a link.
	type pageCase struct {
		path, kind, word, count, username, self string
		removeAll                               bool
		listWord, name, initial                 string
		otherCount, otherWord, otherKind        string
	}
	for _, c := range []pageCase{
		{"/u/jp_rep/followers", "followers", "Followers", "12", "jp_rep", "false", false, "Followers", "Jaya Rao", "J", "1", "Following", "following"},
		{"/u/jp_rep/following", "following", "Following", "1", "jp_rep", "false", false, "Following", "Jaya Rao", "J", "12", "Followers", "followers"},
		// Amended 2026-12-02 (owner, quick 261202-fal): the viewer reads New, and
		// a profile read no longer ends a follow for that, so jp_rep still follows
		// the viewer and the count is 1, as on the profile.
		{"/u/jp_viewer/followers", "followers", "Follower", "1", "jp_viewer", "true", true, "Followers", "Person jp_viewer", "J", "0", "Following", "following"},
		{"/u/jp_viewer/following", "following", "Following", "0", "jp_viewer", "true", false, "Following", "Person jp_viewer", "J", "1", "Follower", "followers"},
		{"/u/jp_one/followers", "followers", "Follower", "1", "jp_one", "false", false, "Followers", "jp_one", "J", "0", "Following", "following"},
		{"/u/jp_one/following", "following", "Following", "0", "jp_one", "false", false, "Following", "jp_one", "J", "1", "Follower", "followers"},
	} {
		status, body, header := jmaPage(t, viewer, srv.URL, c.path)
		if status != http.StatusOK {
			t.Fatalf("GET %s: status = %d, want 200", c.path, status)
		}
		if ct := header.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
			t.Errorf("GET %s: content type %q", c.path, ct)
		}
		if header.Get("Cache-Control") != "no-store" || header.Get("X-Robots-Tag") != "noindex" {
			t.Errorf("GET %s: headers %v, want no-store and noindex", c.path, header)
		}
		main, ok := p908Tag(body, "people-page")
		if !ok {
			t.Fatalf("GET %s: no main #people-page", c.path)
		}
		for _, want := range []string{`data-kind="` + c.kind + `"`, `data-username="` + c.username + `"`, `data-self="` + c.self + `"`} {
			if !strings.Contains(main, want) {
				t.Errorf("GET %s: the main %s lacks %s", c.path, main, want)
			}
		}
		for _, want := range []string{
			`<span id="people-page-word">` + c.word + `</span>`,
			`<span id="people-page-count">` + c.count + `</span>`,
			`<label for="people-page-search" class="visually-hidden">Search this list</label>`,
			`maxlength="40"`, `aria-label="Clear search"`,
			"No one matches", "Show more",
			`src="/static/js/people-list-page.js?v=`,
			`href="/static/css/people-list-page.css?v=`,
			`<title>Pinalert: ` + c.username + `, ` + c.listWord + `</title>`,
			// Amended 2026-12-01 (owner, quick 261201-ppd): the head says whose
			// list on every page, your own too, and the other list is a link
			// cell with its own count and word, both written by the server.
			`<span class="people-page__disc" aria-hidden="true">` + c.initial + `</span>`,
			`<span class="people-page__who-name">` + c.name + `</span>`,
			`<span class="people-page__who-handle">@` + c.username + `</span>`,
			`<span id="people-page-count">` + c.count + `</span> <span id="people-page-word">` + c.word + `</span>`,
			`href="/u/` + c.username + `/` + c.otherKind + `"`,
			`<span id="people-page-other-count">` + c.otherCount + `</span> <span id="people-page-other-word">` + c.otherWord + `</span>`,
			`<h1 class="app-topbar__title">` + c.listWord + `</h1>`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("GET %s: the page lacks %s", c.path, want)
			}
		}
		// Followers is always the left cell and Following the right one.
		followersAt := strings.Index(body, `data-word-one="Follower"`)
		followingAt := strings.Index(body, `data-word-one="Following"`)
		if followersAt < 0 || followingAt < 0 || followersAt > followingAt {
			t.Errorf("GET %s: the Followers cell (%d) is not before the Following cell (%d)", c.path, followersAt, followingAt)
		}
		if strings.Contains(body, "1 Followers") || strings.Contains(body, ">1</span> <span id=\"people-page-word\">Followers<") {
			t.Errorf("GET %s: the page says 1 Followers", c.path)
		}
		back, _ := p908Tag(body, "people-page-back")
		if !strings.Contains(back, `href="/u/`+c.username+`"`) {
			t.Errorf("GET %s: the Back link %q does not go to the profile", c.path, back)
		}
		for _, id := range []string{"people-page-remove-all", "people-page-confirm"} {
			if strings.Contains(body, `id="`+id+`"`) != c.removeAll {
				t.Errorf("GET %s: %s present, want %v", c.path, id, c.removeAll)
			}
		}
		// Amended 2026-12-02 (owner, quick 261202-ral review): someone follows
		// jp_viewer, so the server draws Remove all held (its place kept, unseen)
		// rather than hidden, and the search does not move when it shows.
		if tag, ok := p908Tag(body, "people-page-remove-all"); ok && (!strings.Contains(tag, `class="people-page__remove-all is-held"`) || !p908Shown(body, "people-page-remove-all")) {
			t.Errorf("GET %s: Remove all is %q, want held and not hidden", c.path, tag)
		}
		if strings.Contains(body, `id="people-list-window"`) {
			t.Errorf("GET %s: the page holds the old list window", c.path)
		}
	}

	// Not found: every cause is the profile's 404 bytes for the same reader,
	// and a person you blocked is not found here too.
	blocker := testutil.SeedPerson(t, pool, "jma-page-blocker@example.com", "jp_blocker", true)
	testutil.SeedBlock(t, pool, blocker, viewerID)
	blocked := testutil.SeedPerson(t, pool, "jma-page-blocked@example.com", "jp_blocked", true)
	testutil.SeedBlock(t, pool, viewerID, blocked)
	deleted := testutil.SeedPerson(t, pool, "jma-page-deleted@example.com", "jp_deleted", true)
	if _, err := pool.Exec(context.Background(), "UPDATE accounts SET deleted_at = now() WHERE id = $1", deleted); err != nil {
		t.Fatalf("deleting: %v", err)
	}
	pending := testutil.SeedPerson(t, pool, "jma-page-pending@example.com", "jp_pending", true)
	testutil.SeedUsername(t, pool, pending, "jp_pending", "pending")

	status, want, _ := jmaPage(t, viewer, srv.URL, "/u/jp_nobody")
	if status != http.StatusNotFound {
		t.Fatalf("GET /u/jp_nobody: status = %d, want 404", status)
	}
	for _, name := range []string{"jp_nobody", "jp_blocker", "jp_blocked", "jp_deleted", "jp_pending", "no%20such"} {
		for _, kind := range []string{"followers", "following"} {
			path := "/u/" + name + "/" + kind
			status, body, header := jmaPage(t, viewer, srv.URL, path)
			if status != http.StatusNotFound {
				t.Fatalf("GET %s: status = %d, want 404", path, status)
			}
			if body != want {
				t.Fatalf("GET %s: the body differs from the profile's not found page", path)
			}
			if header.Get("Cache-Control") != "no-store" || header.Get("X-Robots-Tag") != "noindex" {
				t.Errorf("GET %s: headers %v", path, header)
			}
		}
	}

	// Signed out: the same answer as a signed out profile.
	anon := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	profileStatus, _, profileHeader := p907Do(t, anon, http.MethodGet, srv.URL+"/u/jp_rep", "")
	for _, kind := range []string{"followers", "following"} {
		status, _, header := p907Do(t, anon, http.MethodGet, srv.URL+"/u/jp_rep/"+kind, "")
		if status != profileStatus || header.Get("Location") != profileHeader.Get("Location") {
			t.Errorf("signed out %s: %d %q, want %d %q like the profile", kind, status, header.Get("Location"), profileStatus, profileHeader.Get("Location"))
		}
	}
}

// TestPeopleListPageUsesThePeopleReadBucket: the two pages take a token from
// the per account people read bucket like /u/{username} (router WR-E01), and a
// refusal is the same 429 page.
func TestPeopleListPageUsesThePeopleReadBucket(t *testing.T) {
	srv, mailer, pool := newE2EServerWith(t, func(d *api.Deps, _ *sqlcgen.Queries) {
		d.RateLimits.PeopleRead = api.BucketLimit{Every: time.Hour, Burst: 2}
		d.RateLimits.PeopleAction = e2eGenerousBucket
	})
	a, _ := p907Person(t, srv, mailer, pool, "jma-rl-a@example.com", "jrl_a", true)
	testutil.SeedPublicReporter(t, pool, "jma-rl-rep@example.com", "jrl_rep", "sess-jrl-rep", time.Now().UTC())

	for _, path := range []string{"/u/jrl_rep/followers", "/u/jrl_rep/following"} {
		if status, body, _ := jmaPage(t, a, srv.URL, path); status != http.StatusOK {
			t.Fatalf("GET %s: status = %d, want 200, body %s", path, status, body)
		}
	}
	for _, path := range []string{"/u/jrl_rep/followers", "/u/jrl_rep/following", "/u/jrl_rep"} {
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
}

// TestPersonPageCountsLinkToListPages: the two counts of a profile are links to
// the list pages, and the profile no longer holds the list window.
func TestPersonPageCountsLinkToListPages(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	viewer, _ := p907Person(t, srv, mailer, pool, "jma-link-viewer@example.com", "jk_viewer", true)
	testutil.SeedPublicReporter(t, pool, "jma-link-rep@example.com", "jk_rep", "sess-jk-rep", time.Now().UTC())

	for _, name := range []string{"jk_rep", "jk_viewer"} {
		_, body, _ := jmaPage(t, viewer, srv.URL, "/u/"+name)
		for kind, id := range map[string]string{"followers": "person-followers-button", "following": "person-following-button"} {
			tag, ok := p908Tag(body, id)
			if !ok {
				t.Fatalf("/u/%s: no #%s", name, id)
			}
			if !strings.HasPrefix(tag, `<a id="`+id+`"`) || !strings.Contains(tag, `href="/u/`+name+`/`+kind+`"`) {
				t.Errorf("/u/%s: #%s = %s, want a link to /u/%s/%s", name, id, tag, name, kind)
			}
			if strings.Contains(tag, "aria-haspopup") {
				t.Errorf("/u/%s: #%s still says it opens a window", name, id)
			}
		}
		if strings.Contains(body, `id="people-list-window"`) || strings.Contains(body, "/static/js/people-list.js") {
			t.Errorf("/u/%s: the profile still holds the list window or its script", name)
		}
	}
}
