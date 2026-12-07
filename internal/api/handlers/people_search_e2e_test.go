package handlers_test

// people_search_e2e_test.go proves GET /api/people?q= over HTTP (quick
// 261130-w8x, owner 2026-11-30: "let people also use that search bar on the
// mainpage to find users also"): only profiles the caller could open, at most
// five in a fixed order, exactly three keys per person, no-store, the text
// rules, the per account people read bucket, and that the collection path
// leaves the profile of a person named search alone.

import (
	"encoding/json"
	"net/http"
	"net/url"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"pinalert/internal/api"
	"pinalert/internal/service"
	sqlcgen "pinalert/internal/store/sqlc"
	"pinalert/internal/testutil"
)

// w8xSearch runs one search and returns the usernames, the raw body and the
// headers. It fails unless the status is 200.
func w8xSearch(t *testing.T, client *http.Client, base, q string) ([]string, string, http.Header) {
	t.Helper()
	status, body, header := p907Do(t, client, http.MethodGet, base+"/api/people?q="+url.QueryEscape(q), "")
	if status != http.StatusOK {
		t.Fatalf("GET /api/people?q=%s: status = %d, want 200, body %s", q, status, body)
	}
	var resp struct {
		People []map[string]any `json:"people"`
	}
	if err := json.Unmarshal([]byte(body), &resp); err != nil {
		t.Fatalf("decoding %s: %v", body, err)
	}
	if resp.People == nil {
		t.Fatalf("GET /api/people?q=%s: people is null or missing, body %s", q, body)
	}
	out := []string{}
	for _, p := range resp.People {
		var keys []string
		for k := range p {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		if !reflect.DeepEqual(keys, []string{"name", "reliable", "username"}) {
			t.Errorf("a person entry has keys %v, want exactly name, reliable, username", keys)
		}
		u, _ := p["username"].(string)
		out = append(out, u)
	}
	return out, body, header
}

func TestPeopleSearchAnswersPublicOnly(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	viewer, viewerID := p907Person(t, srv, mailer, pool, "w8x-viewer@example.com", "viewer_x", false)
	p907Person(t, srv, mailer, pool, "w8x-ravi-k@example.com", "ravi_k", true)
	p907Person(t, srv, mailer, pool, "w8x-ravi-p@example.com", "ravi_p", false)
	// Amended 2026-12-01 (owner, quick 261201-jle): the flag is set false by hand, see jleFlagOff.
	jleFlagOff(t, pool, "ravi_p")
	_, deleted := p907Person(t, srv, mailer, pool, "w8x-ravi-d@example.com", "ravi_d", true)
	testutil.MustExec(t, pool, `UPDATE accounts SET deleted_at = now() WHERE id = $1`, deleted)
	_, pending := p907Person(t, srv, mailer, pool, "w8x-ravi-q@example.com", "ravi_q", true)
	testutil.SeedUsername(t, pool, pending, "ravi_q", "pending")
	_, blocker := p907Person(t, srv, mailer, pool, "w8x-ravi-b@example.com", "ravi_b", true)
	testutil.SeedBlock(t, pool, blocker, viewerID)
	_, blocked := p907Person(t, srv, mailer, pool, "w8x-ravi-v@example.com", "ravi_v", true)
	testutil.SeedBlock(t, pool, viewerID, blocked)

	got, body, header := w8xSearch(t, viewer, srv.URL, "ravi")
	// Amended 2026-12-07 (owner: "i should be able to see it but it should show
	// its blocked"): the person the viewer blocked (ravi_v) is found and opens
	// on the You blocked page; the person who blocked the viewer is not.
	if !reflect.DeepEqual(got, []string{"ravi_k", "ravi_v"}) {
		t.Errorf("search ravi = %v, want ravi_k and ravi_v", got)
	}
	if status, page, _ := p907Do(t, viewer, http.MethodGet, srv.URL+"/u/ravi_v", ""); status != http.StatusOK || !strings.Contains(page, "You blocked ravi_v") {
		t.Errorf("GET /u/ravi_v: status %d, want 200 with the You blocked page", status)
	}
	if strings.Contains(body, "@example.com") {
		t.Errorf("the answer holds an email: %s", body)
	}
	var whole any
	if err := json.Unmarshal([]byte(body), &whole); err != nil {
		t.Fatalf("decoding %s: %v", body, err)
	}
	p907WalkKeys(t, "people search", whole)
	if cc := header.Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", cc)
	}
	if !strings.Contains(body, `"name":"Person ravi_k"`) || !strings.Contains(body, `"reliable":false`) {
		t.Errorf("the answer = %s, want the name and reliable false", body)
	}
}

func TestPeopleSearchOrderAndCap(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	viewer, _ := p907Person(t, srv, mailer, pool, "w8x-o-viewer@example.com", "o_viewer", false)
	for _, p := range []struct{ username, name string }{
		{"devi_r", "Devi Kiran"}, {"kiran_m", "Someone"}, {"anu_k", "Kiran Anu"}, {"kiran", "Other"},
	} {
		_, id := p907Person(t, srv, mailer, pool, "w8x-"+p.username+"@example.com", p.username, true)
		testutil.MustExec(t, pool, `UPDATE accounts SET display_name = $2 WHERE id = $1`, id, p.name)
	}
	want := []string{"kiran", "kiran_m", "anu_k", "devi_r"}
	got, _, _ := w8xSearch(t, viewer, srv.URL, "kiran")
	if !reflect.DeepEqual(got, want) {
		t.Errorf("search kiran = %v, want %v", got, want)
	}
	if at, _, _ := w8xSearch(t, viewer, srv.URL, "@Kiran"); !reflect.DeepEqual(at, got) {
		t.Errorf("search @Kiran = %v, want the answer of kiran %v", at, got)
	}

	testutil.SeedPublicReporter(t, pool, "w8x-rep@example.com", "kiran_rep", "sess-w8x-rep", time.Now().UTC())
	_, body, _ := w8xSearch(t, viewer, srv.URL, "kiran_rep")
	if !strings.Contains(body, `"username":"kiran_rep"`) || !strings.Contains(body, `"reliable":true`) {
		t.Errorf("search kiran_rep = %s, want kiran_rep with reliable true", body)
	}

	for _, u := range []string{"cap_g", "cap_c", "cap_a", "cap_f", "cap_e", "cap_b", "cap_d"} {
		p907Person(t, srv, mailer, pool, "w8x-"+u+"@example.com", u, true)
	}
	if got, _, _ := w8xSearch(t, viewer, srv.URL, "cap"); !reflect.DeepEqual(got, []string{"cap_a", "cap_b", "cap_c", "cap_d", "cap_e"}) {
		t.Errorf("search cap = %v, want cap_a to cap_e", got)
	}
}

func TestPeopleSearchRefusesBadText(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	viewer, _ := p907Person(t, srv, mailer, pool, "w8x-bad@example.com", "bad_viewer", false)
	for _, path := range []string{
		"/api/people", "/api/people?q=a", "/api/people?q=%40", "/api/people?q=" + strings.Repeat("k", 41),
		// Review fix (quick 261130-w8x): control characters are dropped before
		// the length check, so a NUL alone or beside one letter is too short.
		"/api/people?q=%00%00", "/api/people?q=a%00",
	} {
		status, body, header := p907Do(t, viewer, http.MethodGet, srv.URL+path, "")
		if status != http.StatusBadRequest {
			t.Errorf("GET %s: status = %d, want 400, body %s", path, status, body)
			continue
		}
		field, message := p907ErrorOf(t, body)
		if field != "q" || message != service.PeopleSearchTextMessage {
			t.Errorf("GET %s: error = %q %q, want q %q", path, field, message, service.PeopleSearchTextMessage)
		}
		if cc := header.Get("Cache-Control"); cc != "no-store" {
			t.Errorf("GET %s: Cache-Control = %q, want no-store", path, cc)
		}
	}
}

func TestPeopleSearchUsesThePeopleReadBucket(t *testing.T) {
	srv, mailer, pool := newE2EServerWith(t, func(d *api.Deps, _ *sqlcgen.Queries) {
		d.RateLimits.PeopleRead = api.BucketLimit{Every: time.Hour, Burst: 2}
	})
	a, _ := p907Person(t, srv, mailer, pool, "w8x-rl-a@example.com", "rl_a", true)
	b, _ := p907Person(t, srv, mailer, pool, "w8x-rl-b@example.com", "rl_b", false)

	p907Get(t, a, srv, "/api/people/rl_a", http.StatusOK)
	w8xSearch(t, a, srv.URL, "rl_a")
	status, body, header := p907Do(t, a, http.MethodGet, srv.URL+"/api/people?q=rl_a", "")
	if status != http.StatusTooManyRequests {
		t.Fatalf("the third people read: status = %d, want 429, body %s", status, body)
	}
	if field, _ := p907ErrorOf(t, body); field != "rate_people_read" {
		t.Errorf("the 429 field = %q, want rate_people_read", field)
	}
	if header.Get("Retry-After") == "" {
		t.Errorf("the 429 has no Retry-After header")
	}
	// Another account is not touched.
	w8xSearch(t, b, srv.URL, "rl_a")
}

func TestPeopleSearchLeavesTheProfilePathAlone(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	viewer, _ := p907Person(t, srv, mailer, pool, "w8x-path-viewer@example.com", "path_viewer", false)
	p907Person(t, srv, mailer, pool, "w8x-search@example.com", "search", true)
	_, obj := p907Get(t, viewer, srv, "/api/people/search", http.StatusOK)
	if obj["username"] != "search" {
		t.Errorf("GET /api/people/search = %v, want the profile of the person named search", obj)
	}
}

// A NUL in the text never reaches Postgres (review fix, quick 261130-w8x): it
// answered 500 "invalid byte sequence" before. Control characters other than
// spaces are dropped before the trim and the length check.
func TestPeopleSearchDropsControlCharacters(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	viewer, _ := p907Person(t, srv, mailer, pool, "w8x-nul-viewer@example.com", "nul_viewer", false)
	p907Person(t, srv, mailer, pool, "w8x-nul-ravi@example.com", "ravi_nul", true)
	for _, q := range []string{"ra\x00", "@ra\x00", "\x00ravi_nul\x00", "ravi\x07_nul"} {
		got, _, header := w8xSearch(t, viewer, srv.URL, q)
		if !reflect.DeepEqual(got, []string{"ravi_nul"}) {
			t.Errorf("search %q = %v, want [ravi_nul]", q, got)
		}
		if cc := header.Get("Cache-Control"); cc != "no-store" {
			t.Errorf("search %q: Cache-Control = %q, want no-store", q, cc)
		}
	}
}
