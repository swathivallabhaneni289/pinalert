// all_public_e2e_test.go pins quick 261201-jle (owner 2026-12-01, "lets make it
// public only and remove any setting which has the public/private option") on
// the real router and a real Postgres: the route that switched a profile is
// gone, and a listed moderator has no public face (no profile page, not in
// people search, not named in a Followers list), while an ordinary account
// with a password is found.
package handlers_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pinalert/internal/api"
	"pinalert/internal/service"
	sqlcgen "pinalert/internal/store/sqlc"
	"pinalert/internal/testutil"
)

// TestVisibilityRouteIsGone replaces TestVisibilityBucketWiredEverywhere
// (internal/api/ratelimits_visibility_test.go) and the two visibility e2e files
// (visibility_already_on_e2e_test.go, visibility_rate_e2e_test.go). Amended
// 2026-12-01 (owner, quick 261201-jle): every profile is public, so the switch
// route and its bucket are removed and a valid body answers 404.
func TestVisibilityRouteIsGone(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	me, _ := p907Person(t, srv, mailer, pool, "jle-route@example.com", "jle_route", true)
	for _, body := range []string{`{"profile_public":true}`, `{"profile_public":false}`} {
		status, got, _ := p907Do(t, me, http.MethodPatch, srv.URL+"/api/me/visibility", body)
		if status != http.StatusNotFound {
			t.Errorf("PATCH /api/me/visibility %s: status = %d, want 404, body %s", body, status, got)
		}
	}
}

func TestModeratorHasNoPublicProfile(t *testing.T) {
	const modEmail = "jle-mod@example.com"
	srv, mailer, pool := newE2EServerWith(t, func(d *api.Deps, _ *sqlcgen.Queries) {
		d.RateLimits.PeopleRead = e2eGenerousBucket
		d.RateLimits.PeopleAction = e2eGenerousBucket
		d.ModeratorEmails = modAllowList(t, modEmail)
	})
	viewer, viewerID := p907Person(t, srv, mailer, pool, "jle-viewer@example.com", "jle_viewer", true)
	now := time.Now().UTC()

	// The moderator: a listed email, a password (SeedPerson sets one) and a clear
	// username set by SQL, as an account that had a username before it was listed.
	mod := testutil.SeedPerson(t, pool, modEmail, "jle_keeper", true)
	testutil.MustExec(t, pool, "UPDATE accounts SET display_name = 'Jle Mod' WHERE id = $1", mod)
	// Controls: the same shape with no password, and a password with an email
	// that is not listed. Both are found.
	noPass := testutil.SeedPerson(t, pool, "jle-nopass@example.com", "jle_nopass", true)
	testutil.MustExec(t, pool, "UPDATE accounts SET password_hash = NULL WHERE id = $1", noPass)
	testutil.SeedPerson(t, pool, "jle-other@example.com", "jle_other", true)

	// An old follow row names the moderator in a Followers list.
	followee := testutil.SeedPublicReporter(t, pool, "jle-followee@example.com", "jle_followee", "sess-jle-followee", now)
	testutil.SeedFollow(t, pool, mod, followee, now.Add(-time.Hour))
	testutil.SeedFollow(t, pool, noPass, followee, now.Add(-2*time.Hour))

	var bodies []string
	get := func(path string, want int) string {
		t.Helper()
		status, body, _ := p907Do(t, viewer, http.MethodGet, srv.URL+path, "")
		if status != want {
			t.Fatalf("GET %s: status = %d, want %d, body %s", path, status, want, body)
		}
		bodies = append(bodies, body)
		return body
	}

	get("/u/jle_keeper", http.StatusNotFound)
	get("/api/people/jle_keeper", http.StatusNotFound)
	get("/u/jle_nopass", http.StatusOK)
	get("/u/jle_other", http.StatusOK)

	names, body, _ := w8xSearch(t, viewer, srv.URL, "jle_")
	bodies = append(bodies, body)
	found := map[string]bool{}
	for _, n := range names {
		found[n] = true
	}
	if found["jle_keeper"] {
		t.Errorf("search found the moderator: %v", names)
	}
	if !found["jle_nopass"] || !found["jle_other"] {
		t.Errorf("search = %v, want jle_nopass and jle_other", names)
	}

	list := get("/api/people/jle_followee/followers", http.StatusOK)
	if strings.Contains(list, "jle_keeper") || !strings.Contains(list, "jle_nopass") {
		t.Errorf("followers list = %s, want jle_nopass and not jle_keeper", list)
	}

	// Amended 2026-12-01 (merge of quick 261201-jle): the Followers and Following
	// pages of quick 261201-jma, their q search and limit, never name the
	// moderator either, by username or by name, and the moderator has no list
	// pages of its own.
	testutil.SeedFollow(t, pool, noPass, mod, now.Add(-3*time.Hour))
	for _, path := range []string{
		"/api/people/jle_followee/followers?q=jle&limit=5",
		"/api/people/jle_followee/followers?q=mod",
		"/api/people/jle_nopass/following",
		"/api/people/jle_nopass/following?q=jle",
		"/u/jle_followee/followers",
		"/u/jle_nopass/following",
	} {
		b := get(path, http.StatusOK)
		if strings.Contains(b, "jle_keeper") || strings.Contains(b, "Jle Mod") {
			t.Errorf("GET %s names the moderator: %s", path, b)
		}
	}
	if b := get("/api/people/jle_followee/followers?q=jle", http.StatusOK); !strings.Contains(b, "jle_nopass") {
		t.Errorf("followers search = %s, want jle_nopass", b)
	}
	get("/u/jle_keeper/followers", http.StatusNotFound)
	get("/u/jle_keeper/following", http.StatusNotFound)
	get("/api/people/jle_keeper/followers", http.StatusNotFound)
	get("/api/people/jle_keeper/following", http.StatusNotFound)

	// Quick 261202-fal: with no tag gate left on following, the hidden public
	// face is what keeps a listed moderator from being followed. A follow of the
	// moderator is the same not found; a follow of jle_other, a New reporter,
	// succeeds.
	if status, body, _ := p907Do(t, viewer, http.MethodPost, srv.URL+"/api/people/jle_keeper/follow", ""); status != http.StatusNotFound {
		t.Errorf("POST follow of the moderator: status = %d, want 404, body %s", status, body)
	}
	if status, body, _ := p907Do(t, viewer, http.MethodPost, srv.URL+"/api/people/jle_other/follow", ""); status != http.StatusNoContent {
		t.Errorf("POST follow of jle_other: status = %d, want 204, body %s", status, body)
	}

	// The person JSON has neither of the two removed fields.
	person := get("/api/people/jle_other", http.StatusOK)
	for _, key := range []string{`"profile_public"`, `"state_line"`} {
		if strings.Contains(person, key) {
			t.Errorf("person JSON carries %s: %s", key, person)
		}
	}
	for _, b := range bodies {
		if strings.Contains(b, modEmail) {
			t.Errorf("a response body carries the moderator email: %s", b)
		}
	}

	// A service built with no moderator list (a nil set, or no wrapper at all)
	// hides nobody, so the SQL rule is NULL safe: the listed account is found.
	ctx := context.Background()
	for name, q := range map[string]service.PeopleQuerier{
		"plain queries": sqlcgen.New(pool),
		"nil set":       service.HideModerators(sqlcgen.New(pool), nil),
	} {
		if _, err := service.NewPeopleService(q).Profile(ctx, viewerID, "jle_keeper"); err != nil {
			t.Errorf("%s: Profile of an account with a password = %v, want found", name, err)
		}
	}
	hidden := service.NewPeopleService(service.HideModerators(sqlcgen.New(pool), modAllowList(t, modEmail)))
	if _, err := hidden.Profile(ctx, viewerID, "jle_keeper"); !errors.Is(err, service.ErrPersonNotFound) {
		t.Errorf("listed set: Profile = %v, want ErrPersonNotFound", err)
	}
}

// jleFlagOff sets profile_public false for the account with this username.
//
// Amended 2026-12-01 (owner, quick 261201-jle): every account is public by
// default now and only the delete scrub sets the flag false. The tests that need
// a hidden live account beside the unknown, pending, deleted and blocking ones
// set it here; every route still hides such an account.
func jleFlagOff(t *testing.T, pool *pgxpool.Pool, username string) {
	t.Helper()
	testutil.MustExec(t, pool, "UPDATE accounts SET profile_public = false WHERE username = $1", username)
}
