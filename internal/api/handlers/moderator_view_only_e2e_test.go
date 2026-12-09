package handlers_test

// moderator_view_only_e2e_test.go is quick 261124-v8n (owner 2026-11-24: "this
// is going to strictly be an admin account to look at all the flags", "i think
// it should just ask for name", "if we have more than 1 admin we should still be
// able make sure everything is working smooth"). A moderator account (a
// password and an address in MODERATOR_EMAILS) needs a name only, sees three
// first time steps, lands on the moderator screen, may open every page without
// a username or a home area, and is view only: the server refuses every write
// of the gated group but the few open ones. Two moderator screens acting on one
// item make one change, and the author is told once. Since 2026-12-02 (quick
// 261202-one) MODERATOR_EMAILS holds one address, so the two test moderator
// accounts stand in for two stale screens of that one account. Helpers are prefixed v8n so they
// cannot collide with another plan's. Every address is a made up example.com
// one.

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"pinalert/internal/api"
	"pinalert/internal/api/handlers"
	"pinalert/internal/service"
	sqlcgen "pinalert/internal/store/sqlc"
)

const (
	v8nModOneEmail  = "v8n-mod-one@example.com"
	v8nModTwoEmail  = "v8n-mod-two@example.com"
	v8nAuthorEmail  = "v8n-author@example.com"
	v8nReaderEmail  = "v8n-reader@example.com"
	v8nWalkerEmail  = "v8n-walker@example.com"
	v8nTargetEmail  = "v8n-target@example.com"
	v8nModOneName   = "Asha Mod"
	v8nModTwoName   = "Ravi Mod"
	v8nAuthorHandle = "v8n_author"
	v8nReaderHandle = "v8n_reader"
	v8nWalkerHandle = "v8n_walker"
	v8nTargetHandle = "v8n_target"
)

// v8nEnv is one server, with the onboarding gate on and both test moderators
// in its allowed set (v8nTwoModerators), the clients and one report of the
// author with one comment.
type v8nEnv struct {
	srv     *httptest.Server
	mailer  *recordingMailer
	pool    *pgxpool.Pool
	mod1    *http.Client
	mod2    *http.Client
	author  *http.Client
	reader  *http.Client
	walker  *http.Client
	target  *http.Client
	report  int64
	comment int64
}

// v8nServer builds the e2e router as main.go does: the onboarding gate on, the
// moderator list set to list, the comment service and the comment moderation
// transaction.
func v8nServer(t *testing.T, list string) (*httptest.Server, *recordingMailer, *pgxpool.Pool) {
	t.Helper()
	return v8nServerSet(t, modAllowList(t, list))
}

// v8nTwoModerators is the allowed set with both test moderators. It is built
// as a map on purpose and never goes through MODERATOR_EMAILS, which holds one
// address since 2026-12-02 (quick 261202-one). The two accounts stand in for
// two stale screens: the 409 guard and the "by <name>" lines still matter for
// one moderator account on two devices.
func v8nTwoModerators() map[string]struct{} {
	return map[string]struct{}{v8nModOneEmail: {}, v8nModTwoEmail: {}}
}

// v8nServerSet is v8nServer with the allowed set given directly.
func v8nServerSet(t *testing.T, set map[string]struct{}) (*httptest.Server, *recordingMailer, *pgxpool.Pool) {
	t.Helper()
	scr := &p812Screener{outcome: "clear"}
	var pool *pgxpool.Pool
	tx := func(ctx context.Context, fn func(q service.CommentModerationQuerier) error) error {
		return service.PgxCommentModerationTx(pool)(ctx, fn)
	}
	tweak := p20Tweak(newP20Clock(), func(d *api.Deps) {
		d.ModeratorEmails = set
		d.CommentModerationTx = tx
		d.OnboardingGate = true
	})
	srv, mailer, p := newE2EServerWith(t, func(d *api.Deps, q *sqlcgen.Queries) {
		tweak(d, q)
		d.Comments = service.NewCommentService(q, service.WithCommentScreener(scr))
	})
	pool = p
	return srv, mailer, pool
}

// v8nModeratorDone puts a moderator account where a finished name only
// moderator is: the current terms, the flow finished, a name, and no username
// and no home area.
func v8nModeratorDone(t *testing.T, pool *pgxpool.Pool, email, name string) {
	t.Helper()
	mustExecV8n(t, pool, `UPDATE accounts SET terms_version = $2, terms_agreed_at = now(), first_run_done_at = now(),
		display_name = $3, username = NULL, username_screen = NULL, home_area_name = NULL, home_area_cell = NULL WHERE email = $1`,
		email, service.CurrentTermsVersion, name)
}

// v8nNormalDone finishes the flow of a normal account that already holds a
// username, a name and a home area (fillProfile).
func v8nNormalDone(t *testing.T, client *http.Client, base string) {
	t.Helper()
	meWant(t, "consent", meSend(t, client, http.MethodPost, base+"/api/me/consent", ""), http.StatusNoContent)
	meWant(t, "first run done", meSend(t, client, http.MethodPost, base+"/api/me/first-run-done", ""), http.StatusNoContent)
}

func mustExecV8n(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("exec %q: %v", sql, err)
	}
}

func v8nCount(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatalf("counting %q: %v", sql, err)
	}
	return n
}

// v8nSetup builds the whole fixture: two test moderators (standing in for two
// screens of the one moderator account) done with a name only,
// four normal accounts done, one report of the author and one comment of the
// reader on it.
func v8nSetup(t *testing.T) *v8nEnv {
	t.Helper()
	srv, mailer, pool := v8nServerSet(t, v8nTwoModerators())
	e := &v8nEnv{srv: srv, mailer: mailer, pool: pool}
	e.mod1 = newVerifiedClient(t, srv, mailer, v8nModOneEmail)
	e.mod2 = newVerifiedClient(t, srv, mailer, v8nModTwoEmail)
	v8nModeratorDone(t, pool, v8nModOneEmail, v8nModOneName)
	v8nModeratorDone(t, pool, v8nModTwoEmail, v8nModTwoName)
	for _, a := range []struct {
		client **http.Client
		email  string
		handle string
	}{
		{&e.author, v8nAuthorEmail, v8nAuthorHandle},
		{&e.reader, v8nReaderEmail, v8nReaderHandle},
		{&e.walker, v8nWalkerEmail, v8nWalkerHandle},
		{&e.target, v8nTargetEmail, v8nTargetHandle},
	} {
		*a.client = newVerifiedClient(t, srv, mailer, a.email)
		fillProfile(t, *a.client, srv, a.handle)
		v8nNormalDone(t, *a.client, srv.URL)
	}
	for _, c := range []*http.Client{e.mod1, e.mod2, e.author, e.reader, e.walker, e.target} {
		c.CheckRedirect = modNoFollow
	}
	mustExecV8n(t, pool, `UPDATE accounts SET profile_public = true, profile_public_at = now() WHERE email = $1`, v8nAuthorEmail)
	e.report = submitReportGetID(t, e.author, srv.URL, p20Body("flood", "low"))
	raw := p20Status(t, "reader comment", p812Send(t, e.reader, http.MethodPost,
		srv.URL+"/api/reports/"+strconv.FormatInt(e.report, 10)+"/comments", `{"words":"The water is knee deep here"}`), http.StatusCreated)
	var c handlers.CommentResponse
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatalf("decoding the comment %s: %v", raw, err)
	}
	e.comment = c.ID
	return e
}

// v8nDo sends method path with body (JSON when not empty) and returns the
// status and the body.
func v8nDo(t *testing.T, client *http.Client, base, method, path, body string) (int, string) {
	t.Helper()
	resp := p812Send(t, client, method, base+path, body)
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading %s %s: %v", method, path, err)
	}
	return resp.StatusCode, string(raw)
}

// v8nIsViewOnly says whether an answer is the one view only refusal.
func v8nIsViewOnly(status int, body string) bool {
	if status != http.StatusForbidden {
		return false
	}
	var out handlers.ErrorResponse
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		return false
	}
	return out.Error.Field == handlers.ViewOnlyField && out.Error.Message == handlers.ViewOnlyMessage
}

// TestV8nNoLoopForANameOnlyModerator: a moderator account with a name only is
// done, and one that lacks the name is not; a normal account with a name only
// is not done either (the rule for everyone else is unchanged).
func TestV8nNoLoopForANameOnlyModerator(t *testing.T) {
	e := v8nSetup(t)

	// Sign in again: the answer names the moderator screen.
	if next, _ := m4lSignIn(t, e.srv, v8nModOneEmail, false); next != handlers.ModeratePath {
		t.Fatalf("a name only moderator's sign in answered %q, want %q", next, handlers.ModeratePath)
	}
	// No loop: / opens, /welcome sends on to the moderator screen (not back to /),
	// and /moderate opens.
	if status, body := v8nDo(t, e.mod1, e.srv.URL, http.MethodGet, "/", ""); status != http.StatusOK {
		t.Fatalf("GET / as a name only moderator: %d %s, want 200", status, body)
	}
	resp := p812Send(t, e.mod1, http.MethodGet, e.srv.URL+"/welcome", "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != handlers.ModeratePath {
		t.Fatalf("GET /welcome as a done moderator: %d to %q, want 303 to %q", resp.StatusCode, resp.Header.Get("Location"), handlers.ModeratePath)
	}
	if status, _ := v8nDo(t, e.mod1, e.srv.URL, http.MethodGet, handlers.ModeratePath, ""); status != http.StatusOK {
		t.Fatalf("GET /moderate: %d, want 200", status)
	}

	// Without the name the moderator is sent to /welcome, and /welcome draws the
	// flow (200), never a redirect back: still no loop.
	mustExecV8n(t, e.pool, `UPDATE accounts SET display_name = NULL WHERE email = $1`, v8nModOneEmail)
	resp = p812Send(t, e.mod1, http.MethodGet, e.srv.URL+"/", "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != api.WelcomePath {
		t.Fatalf("GET / as a moderator with no name: %d to %q, want 302 to /welcome", resp.StatusCode, resp.Header.Get("Location"))
	}
	if status, _ := v8nDo(t, e.mod1, e.srv.URL, http.MethodGet, "/welcome", ""); status != http.StatusOK {
		t.Fatalf("GET /welcome as a moderator with no name: %d, want 200", status)
	}
	if next, _ := m4lSignIn(t, e.srv, v8nModOneEmail, false); next == handlers.ModeratePath {
		t.Fatalf("a moderator with no name must meet /welcome first, sign in answered %q", next)
	}

	// A normal account with a name only is not done: it meets /welcome.
	mustExecV8n(t, e.pool, `UPDATE accounts SET username = NULL, username_screen = NULL, home_area_name = NULL, home_area_cell = NULL WHERE email = $1`, v8nReaderEmail)
	resp = p812Send(t, e.reader, http.MethodGet, e.srv.URL+"/", "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != api.WelcomePath {
		t.Fatalf("GET / as a normal account with a name only: %d to %q, want 302 to /welcome", resp.StatusCode, resp.Header.Get("Location"))
	}
}

// TestV8nWelcomeStepsForBothKinds renders /welcome for a moderator account and
// a normal account part way through, and pins the steps and the ending.
func TestV8nWelcomeStepsForBothKinds(t *testing.T) {
	srv, mailer, pool := v8nServer(t, v8nModOneEmail)
	mod := newVerifiedClient(t, srv, mailer, v8nModOneEmail)
	normal := newVerifiedClient(t, srv, mailer, v8nReaderEmail)
	mod.CheckRedirect = modNoFollow
	normal.CheckRedirect = modNoFollow

	// A new moderator account: three steps from step 1, Name only.
	status, body := v8nDo(t, mod, srv.URL, http.MethodGet, "/welcome", "")
	if status != http.StatusOK {
		t.Fatalf("GET /welcome as a new moderator: %d", status)
	}
	for _, want := range []string{
		`data-start-step="1"`, `data-after-terms-step="3"`, `data-about-step="3"`, `data-land-on="/moderate"`,
		`data-moderator="true"`, `data-push-key=""`,
		`<p class="welcome__label">Step 1 of 3</p>`, `<p class="welcome__label">Step 2 of 3</p>`,
		`<p class="welcome__label">Step 3 of 3</p>`, `id="welcome-step-3-title" tabindex="-1">About you</h1>`,
		`id="welcome-back-3"`, `id="welcome-name-input"`, `Shown only to other moderators.`,
		`<span class="welcome__steps-name">Welcome</span>`, `<span class="welcome__steps-name">Disclaimer and policy</span>`,
		`<span class="welcome__steps-name">About you</span>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("a moderator's /welcome lacks %q", want)
		}
	}
	for _, gone := range []string{
		`id="welcome-step-4"`, " of 4", `id="welcome-username-input"`, `id="welcome-home-input"`,
		`id="welcome-allow-location"`, "Your location", "All three are needed", "Show what is happening near you",
	} {
		if strings.Contains(body, gone) {
			t.Errorf("a moderator's /welcome still holds %q", gone)
		}
	}

	// The owner's half finished sign up: agreed, flow not finished. The page
	// starts on the Name step whatever the address said (?step=4 is past the
	// last step, which welcome.js refuses and falls back to data-start-step).
	mustExecV8n(t, pool, `UPDATE accounts SET terms_version = $2, terms_agreed_at = now() WHERE email = $1`, v8nModOneEmail, service.CurrentTermsVersion)
	status, body = v8nDo(t, mod, srv.URL, http.MethodGet, "/welcome?step=4", "")
	if status != http.StatusOK || !strings.Contains(body, `data-start-step="3"`) || !strings.Contains(body, `<section class="welcome__step" id="welcome-step-3" aria-labelledby="welcome-step-3-title">`) {
		t.Errorf("an agreed moderator part way through: %d, want 200 starting on step 3 (About you) shown", status)
	}

	// A normal account part way through: the four steps as before.
	status, body = v8nDo(t, normal, srv.URL, http.MethodGet, "/welcome", "")
	if status != http.StatusOK {
		t.Fatalf("GET /welcome as a normal account: %d", status)
	}
	for _, want := range []string{
		`data-about-step="4"`, `data-land-on="/"`, `<p class="welcome__label">Step 4 of 4</p>`, `id="welcome-step-4"`,
		`id="welcome-username-input"`, `id="welcome-home-input"`, `id="welcome-allow-location"`,
		"All three are needed to finish signing up.", "Shown on your profile.", // Amended 2026-12-01 (owner, quick 261201-jle): every profile is public.
	} {
		if !strings.Contains(body, want) {
			t.Errorf("a normal account's /welcome lacks %q", want)
		}
	}
	if strings.Contains(body, `data-moderator`) || strings.Contains(body, "Shown only to other moderators.") {
		t.Errorf("a normal account's /welcome names moderators")
	}
}

// TestV8nFinishSubmitForBothKinds pins the finish step's server check: a
// moderator finishes with a name alone and may not set a username or a home
// area; everyone else still needs all three.
func TestV8nFinishSubmitForBothKinds(t *testing.T) {
	srv, mailer, pool := v8nServer(t, v8nModOneEmail)
	mod := newVerifiedClient(t, srv, mailer, v8nModOneEmail)
	normal := newVerifiedClient(t, srv, mailer, v8nReaderEmail)
	mod.CheckRedirect = modNoFollow
	normal.CheckRedirect = modNoFollow
	base := srv.URL

	meWant(t, "moderator consent", meSend(t, mod, http.MethodPost, base+"/api/me/consent", ""), http.StatusNoContent)
	// Not yet a name: 409 with the moderator's own sentence.
	resp := meSend(t, mod, http.MethodPost, base+"/api/me/first-run-done", "")
	if field, msg := decodeErrorResponse(t, resp); resp.StatusCode != http.StatusConflict || field != "profile" || msg != service.ModeratorProfileIncompleteMessage {
		t.Fatalf("moderator first-run-done with no name: %d %s %q, want 409 profile %q", resp.StatusCode, field, msg, service.ModeratorProfileIncompleteMessage)
	}
	// A username or a home area is refused whole, with the view only answer,
	// and nothing is saved.
	for _, body := range []string{
		`{"username":"v8n_mod"}`,
		`{"display_name":"Asha","username":"v8n_mod"}`,
		`{"home_area":{"name":"Indiranagar, Bengaluru","lat":12.9784,"lon":77.6408}}`,
		`{"home_area":null}`,
		`{"username":null}`,
		`{"display_name":"Asha","username":null}`,
	} {
		status, raw := v8nDo(t, mod, base, http.MethodPatch, "/api/me/profile", body)
		if !v8nIsViewOnly(status, raw) {
			t.Errorf("moderator PATCH %s: %d %s, want the view only 403", body, status, raw)
		}
	}
	if n := v8nCount(t, pool, `SELECT count(*) FROM accounts WHERE email = $1 AND (username IS NOT NULL OR home_area_name IS NOT NULL OR display_name IS NOT NULL)`, v8nModOneEmail); n != 0 {
		t.Fatalf("a refused moderator profile write saved something")
	}
	// The name alone is saved and finishes the flow.
	// Amended 2026-12-01 (owner, quick 261201-jle): every other account is public
	// now and its Name is checked, but a listed moderator has no public face, so
	// "Asha Mod" (the reserved word mod) still saves.
	meWant(t, "moderator name", meSend(t, mod, http.MethodPatch, base+"/api/me/profile", `{"display_name":"Asha Mod"}`), http.StatusOK)
	meWant(t, "moderator first run done", meSend(t, mod, http.MethodPost, base+"/api/me/first-run-done", ""), http.StatusNoContent)
	if status, _ := v8nDo(t, mod, base, http.MethodGet, "/", ""); status != http.StatusOK {
		t.Fatalf("GET / after the moderator finished: %d, want 200", status)
	}

	// A normal account with a name only is refused with the old sentence.
	meWant(t, "normal consent", meSend(t, normal, http.MethodPost, base+"/api/me/consent", ""), http.StatusNoContent)
	meWant(t, "normal name", meSend(t, normal, http.MethodPatch, base+"/api/me/profile", `{"display_name":"Ravi"}`), http.StatusOK)
	resp = meSend(t, normal, http.MethodPost, base+"/api/me/first-run-done", "")
	if field, msg := decodeErrorResponse(t, resp); resp.StatusCode != http.StatusConflict || field != "profile" || msg != service.ProfileIncompleteMessage {
		t.Fatalf("normal first-run-done with a name only: %d %s %q, want 409 profile %q", resp.StatusCode, field, msg, service.ProfileIncompleteMessage)
	}
	// It may still set its username and home area, and then finish.
	fillProfile(t, normal, srv, "v8n_reader")
	meWant(t, "normal first run done", meSend(t, normal, http.MethodPost, base+"/api/me/first-run-done", ""), http.StatusNoContent)
}

// TestV8nEveryPageRendersForANoUsernameModerator opens every page and read a
// moderator account can reach, as a moderator with a name, no username, no
// home area and no saved location, and wants no 500 anywhere.
func TestV8nEveryPageRendersForANoUsernameModerator(t *testing.T) {
	e := v8nSetup(t)
	id := strconv.FormatInt(e.report, 10)
	pages := []struct {
		path string
		want int
	}{
		{"/", http.StatusOK},
		{"/?report=" + id, http.StatusOK},
		{"/alerts", http.StatusOK},
		{"/settings", http.StatusOK},
		{"/profile", http.StatusOK},
		{"/profile?part=updates", http.StatusOK},
		{"/me", http.StatusSeeOther},
		{"/u/" + v8nAuthorHandle, http.StatusOK},
		// Amended 2026-12-01 (owner, quick 261201-jle): every profile is public, so
		// the reader's page opens like any other.
		{"/u/" + v8nReaderHandle, http.StatusOK},
		{"/u/nobody_here", http.StatusNotFound},
		{handlers.ModeratePath, http.StatusOK},
		{"/welcome", http.StatusSeeOther},
		{"/disclaimer", http.StatusOK},
		{"/policy", http.StatusOK},
		{"/api/updates", http.StatusOK},
		{"/api/reports?lat=" + strconv.FormatFloat(p20Lat, 'f', -1, 64) + "&lon=" + strconv.FormatFloat(p20Lon, 'f', -1, 64), http.StatusOK},
		{"/api/reports/" + id + "/comments", http.StatusOK},
		{"/api/reports/" + id + "/timeline", http.StatusOK},
		{"/api/me/muted-reports", http.StatusOK},
		{"/api/me/blocked", http.StatusOK},
		{"/api/me/muted-people", http.StatusOK},
		{"/api/people/" + v8nAuthorHandle, http.StatusOK},
		{"/api/people/" + v8nAuthorHandle + "/reports", http.StatusOK},
		{"/api/moderation/queue", http.StatusOK},
		{"/api/moderation/comments", http.StatusOK},
		// Amended 2026-11-27 (owner, quick 261127-kn7): History opens for a no
		// username moderator too.
		{"/api/moderation/history", http.StatusOK},
		{"/api/moderation/reports/" + id, http.StatusOK},
		// The Low data view is last: it makes the browser remember it.
		{"/low", http.StatusOK},
	}
	for _, p := range pages {
		status, body := v8nDo(t, e.mod1, e.srv.URL, http.MethodGet, p.path, "")
		if status >= 500 || status != p.want {
			t.Errorf("GET %s as a no username moderator: %d, want %d: %.200s", p.path, status, p.want, body)
		}
	}
	// /me has no profile to go to, so it is Settings.
	resp := p812Send(t, e.mod1, http.MethodGet, e.srv.URL+"/me", "")
	resp.Body.Close()
	if loc := resp.Header.Get("Location"); loc != "/settings" {
		t.Errorf("GET /me as a moderator went to %q, want /settings", loc)
	}
}

// TestV8nMenuAndSettingsForAModerator pins the person menu and the Settings
// page of a moderator account, and that a normal account's are as before.
func TestV8nMenuAndSettingsForAModerator(t *testing.T) {
	e := v8nSetup(t)
	for _, path := range []string{"/", "/alerts", "/settings", "/profile", "/u/" + v8nAuthorHandle} {
		status, body := v8nDo(t, e.mod1, e.srv.URL, http.MethodGet, path, "")
		if status != http.StatusOK {
			t.Fatalf("GET %s: %d", path, status)
		}
		if got := m4lMenuText(m4lMenu(t, path, body)); got != "Moderator screen Settings Log out" {
			t.Errorf("GET %s: moderator menu %q, want %q", path, got, "Moderator screen Settings Log out")
		}
		if !strings.Contains(body, `<html lang="en" data-read-only>`) {
			t.Errorf("GET %s: a moderator's page is not marked data-read-only", path)
		}
	}
	_, body := v8nDo(t, e.mod1, e.srv.URL, http.MethodGet, handlers.ModeratePath, "")
	if got := m4lMenuText(m4lMenu(t, handlers.ModeratePath, body)); got != "Nearby Settings Log out" {
		t.Errorf("GET /moderate: menu %q, want %q", got, "Nearby Settings Log out")
	}

	_, settings := v8nDo(t, e.mod1, e.srv.URL, http.MethodGet, "/settings", "")
	for _, want := range []string{
		`id="settings-name-row"`, `<span class="place-row__value" id="settings-name-value">` + v8nModOneName + `</span>`,
		`id="settings-name-window"`, `/static/js/settings-name.js`, `<a class="place-row" href="/moderate">`,
		`href="/low"`, `action="/auth/logout"`, `id="settings-delete-row"`,
	} {
		if !strings.Contains(settings, want) {
			t.Errorf("a moderator's Settings lacks %q", want)
		}
	}

	// A normal account: My profile first, no read only mark, no Name row.
	// Amended 2026-12-09 (owner, quick 261209-kdj: "wait we have 2 profiles in our project?", then "i think the log out should be there"): on the top bar
	// pages the menu opens from the gear and has no My profile, as Profile in
	// the bar is the one way to the profile.
	for _, path := range []string{"/", "/settings"} {
		_, body := v8nDo(t, e.reader, e.srv.URL, http.MethodGet, path, "")
		if got := m4lMenuText(m4lMenu(t, path, body)); got != "Settings Log out" {
			t.Errorf("GET %s as a normal account: menu %q", path, got)
		}
		for _, gone := range []string{"data-read-only", `id="settings-name-row"`, "settings-name.js", "/moderate"} {
			if strings.Contains(body, gone) {
				t.Errorf("GET %s as a normal account holds %q", path, gone)
			}
		}
	}
}

// v8nOpenWrites mirrors api.viewOnlyOpenWrites: the writes of the gated group
// a moderator account may still make.
// Amended 2026-12-07 (owner, quick 261207-mbh: "both"): /api/updates/dismiss
// joins the list, removing one of the bell's own rows, and so does
// /api/updates/clear (Clear all).
var v8nOpenWrites = map[string]bool{
	"/api/me/consent": true, "/api/me/first-run-done": true, "/api/me/profile": true,
	"/auth/logout": true, "/api/me/logout-all": true, "/api/me/delete": true,
	"/api/updates/read": true, "/api/me/push/status": true, "/api/me/push/unsubscribe": true,
	"/api/updates/dismiss": true, "/api/updates/clear": true,
}

// v8nEndsSession are the open writes that end the session (Log out, Log out of
// all devices) or may delete the account.
var v8nEndsSession = map[string]bool{"/auth/logout": true, "/api/me/logout-all": true, "/api/me/delete": true}

// v8nNotGated are the route prefixes outside the gated group: sign in and up,
// the login page, the internal refresh door, the moderator group, the Demo, the
// files and the API reference.
var v8nNotGated = []string{"/api/auth/", "/login", "/internal/", "/api/moderation/", handlers.ModeratePath, "/demo", "/static/", "/swagger/"}

type v8nRoute struct{ method, pattern string }

// v8nWrites walks the real router and returns every write route of the gated
// group, sorted.
func v8nWrites(t *testing.T, srv *httptest.Server) []v8nRoute {
	t.Helper()
	routes, ok := srv.Config.Handler.(chi.Routes)
	if !ok {
		t.Fatalf("the server's handler is not a chi router")
	}
	seen := map[v8nRoute]bool{}
	err := chi.Walk(routes, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions ||
			method == http.MethodTrace || method == http.MethodConnect {
			return nil
		}
		for _, p := range v8nNotGated {
			if strings.HasPrefix(route, p) {
				return nil
			}
		}
		seen[v8nRoute{method, route}] = true
		return nil
	})
	if err != nil {
		t.Fatalf("walking the router: %v", err)
	}
	out := make([]v8nRoute, 0, len(seen))
	for r := range seen {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].pattern != out[j].pattern {
			return out[i].pattern < out[j].pattern
		}
		return out[i].method < out[j].method
	})
	return out
}

// v8nPath fills the route parameters with the fixture's ids.
func (e *v8nEnv) v8nPath(pattern string) string {
	r := strings.NewReplacer("{username}", v8nTargetHandle)
	path := r.Replace(pattern)
	if strings.HasPrefix(path, "/api/comments/") {
		return strings.Replace(path, "{id}", strconv.FormatInt(e.comment, 10), 1)
	}
	return strings.Replace(path, "{id}", strconv.FormatInt(e.report, 10), 1)
}

// TestV8nEveryGatedWriteRefusedForAModerator walks every write route of the
// gated group: each one that is not open answers the one view only 403 to a
// moderator account and writes nothing, and none of them answers it to a normal
// account. The open ones pass the gate for a moderator.
func TestV8nEveryGatedWriteRefusedForAModerator(t *testing.T) {
	e := v8nSetup(t)
	writes := v8nWrites(t, e.srv)
	// Amended 2026-12-01 (owner, quick 261201-jle): PATCH /api/me/visibility is
	// gone, so the floor is 39.
	if len(writes) < 39 {
		t.Fatalf("the walk found %d write routes in the gated group, want at least 39: %v", len(writes), writes)
	}
	got := map[string]bool{}
	for _, w := range writes {
		got[w.method+" "+w.pattern] = true
	}
	// The plan's list, every one of which must be a gated write the walk saw.
	for _, must := range []string{
		"POST /api/reports", "POST /api/reports/{id}/confirm", "POST /api/reports/{id}/dispute",
		"POST /api/reports/{id}/resolve", "POST /api/reports/{id}/unresolve", "POST /api/reports/{id}/reopen",
		"POST /api/reports/{id}/flag", "POST /api/reports/{id}/review-ask", "POST /api/reports/{id}/share",
		"POST /api/reports/{id}/comments", "POST /api/comments/{id}/like", "POST /api/comments/{id}/unlike",
		"POST /api/comments/{id}/delete", "POST /api/comments/{id}/flag", "POST /api/comments/{id}/block-author",
		"POST /api/people/{username}/follow", "POST /api/people/{username}/unfollow", "POST /api/people/{username}/block",
		"POST /api/people/{username}/mute", "POST /api/people/{username}/notify", "POST /api/people/{username}/rating",
		// Amended 2026-12-01 (owner, quick 261201-jle): PATCH /api/me/visibility is
		// gone with the profile switch.
		"PATCH /api/me/profile", "PATCH /api/me/alerts", "POST /api/me/push/subscription",
		"POST /api/reports/{id}/mute", "POST /api/reports/{id}/unmute",
	} {
		if !got[must] {
			t.Errorf("the walk did not find the gated write %s", must)
		}
	}

	var modID int64
	if err := e.pool.QueryRow(context.Background(), `SELECT id FROM accounts WHERE email = $1`, v8nModOneEmail).Scan(&modID); err != nil {
		t.Fatalf("reading the moderator id: %v", err)
	}
	countWrites := func() int {
		return v8nCount(t, e.pool, `SELECT (SELECT count(*) FROM reports) + (SELECT count(*) FROM votes) + (SELECT count(*) FROM comments)
			+ (SELECT count(*) FROM report_flags) + (SELECT count(*) FROM comment_flags) + (SELECT count(*) FROM comment_likes)
			+ (SELECT count(*) FROM account_follows) + (SELECT count(*) FROM person_blocks) + (SELECT count(*) FROM person_mutes)
			+ (SELECT count(*) FROM profile_ratings) + (SELECT count(*) FROM push_subscriptions) + (SELECT count(*) FROM report_mutes)
			+ (SELECT count(*) FROM report_review_asks)`)
	}
	before := countWrites()
	refused := 0
	for _, w := range writes {
		path := e.v8nPath(w.pattern)
		if v8nEndsSession[w.pattern] {
			// Checked once at the end, so the walk keeps its session.
			continue
		}
		status, body := v8nDo(t, e.mod1, e.srv.URL, w.method, path, "{}")
		if v8nOpenWrites[w.pattern] {
			if v8nIsViewOnly(status, body) && w.pattern != "/api/me/profile" {
				t.Errorf("%s %s is open to a moderator but answered the view only 403", w.method, path)
			}
			continue
		}
		if !v8nIsViewOnly(status, body) {
			t.Errorf("%s %s as a moderator: %d %s, want the view only 403", w.method, path, status, body)
			continue
		}
		refused++
	}
	if after := countWrites(); after != before {
		t.Errorf("the refused moderator writes changed the tables: %d rows before, %d after", before, after)
	}
	if refused < 30 {
		t.Errorf("%d writes were refused for the moderator, want at least 30", refused)
	}

	// A normal account never meets the refusal on any of them. The open ones are
	// skipped: Log out and Delete would end the walker's own session.
	for _, w := range writes {
		if v8nOpenWrites[w.pattern] {
			continue
		}
		path := e.v8nPath(w.pattern)
		if status, body := v8nDo(t, e.walker, e.srv.URL, w.method, path, "{}"); v8nIsViewOnly(status, body) {
			t.Errorf("%s %s as a normal account answered the view only 403", w.method, path)
		}
	}

	// The open writes really pass for a moderator: consent is a 204, the name
	// saves, delete without confirm is the body's own 400, and Log out works.
	if status, raw := v8nDo(t, e.mod1, e.srv.URL, http.MethodPost, "/api/me/consent", ""); status != http.StatusNoContent {
		t.Errorf("moderator consent: %d %s", status, raw)
	}
	if status, raw := v8nDo(t, e.mod1, e.srv.URL, http.MethodPatch, "/api/me/profile", `{"display_name":"Asha M"}`); status != http.StatusOK {
		t.Errorf("moderator name: %d %s", status, raw)
	}
	if status, raw := v8nDo(t, e.mod1, e.srv.URL, http.MethodPost, "/api/me/delete", `{}`); status != http.StatusBadRequest {
		t.Errorf("moderator delete without confirm: %d %s, want the 400 of the body", status, raw)
	}
	if status, raw := v8nDo(t, e.mod1, e.srv.URL, http.MethodPost, "/auth/logout", ""); status >= 400 {
		t.Errorf("moderator log out: %d %s", status, raw)
	}
}

// TestV8nNormalAccountStillWrites: a normal account still posts, confirms,
// disputes, flags and comments exactly as before, and the vote counting is
// the same.
func TestV8nNormalAccountStillWrites(t *testing.T) {
	e := v8nSetup(t)
	id := submitReportGetID(t, e.author, e.srv.URL, p20Body("flood", "low"))
	if id == 0 {
		t.Fatalf("the author could not post")
	}
	near := map[string]any{"latitude": p20Lat, "longitude": p20Lon}
	resp := postVote(t, e.reader, e.srv.URL, id, "confirm", near)
	if vis, _ := decodeVoteResponse(t, resp); vis == "" {
		t.Fatalf("the reader's confirm answered no visibility")
	}
	resp = postVote(t, e.walker, e.srv.URL, id, "dispute", near)
	decodeVoteResponse(t, resp)
	if n := countVotesForReport(t, e.pool, id); n != 2 {
		t.Errorf("votes on the report = %d, want 2 (one confirm, one dispute)", n)
	}
	if status := modFlag(t, e.target, e.srv.URL, id, "spam"); status != http.StatusCreated {
		t.Errorf("the target's flag: %d, want 201", status)
	}
	p20Status(t, "reader comment", p812Send(t, e.reader, http.MethodPost,
		e.srv.URL+"/api/reports/"+strconv.FormatInt(id, 10)+"/comments", `{"words":"Still flooded at noon"}`), http.StatusCreated)

	// The moderator's confirm on the same report is refused and counts nothing.
	resp = postVote(t, e.mod1, e.srv.URL, id, "confirm", near)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !v8nIsViewOnly(resp.StatusCode, string(raw)) {
		t.Errorf("a moderator's confirm: %d %s, want the view only 403", resp.StatusCode, raw)
	}
	if n := countVotesForReport(t, e.pool, id); n != 2 {
		t.Errorf("votes after the moderator's refused confirm = %d, want 2", n)
	}
}

// v8nReportRemove sends a Remove with a reason and, when seen is not negative,
// the seen decision id, and returns the status.
func v8nReportAct(t *testing.T, client *http.Client, base string, id int64, action string, seen int64) int {
	t.Helper()
	body := map[string]any{}
	if action == "remove" {
		body["reason"] = "spam"
	}
	if seen >= 0 {
		body["seen_action"] = seen
	}
	raw, _ := json.Marshal(body)
	status, _ := v8nDo(t, client, base, http.MethodPost, "/api/moderation/reports/"+strconv.FormatInt(id, 10)+"/"+action, string(raw))
	return status
}

func v8nLatestAction(t *testing.T, pool *pgxpool.Pool, id int64) int64 {
	t.Helper()
	var n int64
	if err := pool.QueryRow(context.Background(), `SELECT COALESCE(max(id), 0) FROM moderation_actions WHERE report_id = $1`, id).Scan(&n); err != nil {
		t.Fatalf("reading the latest action: %v", err)
	}
	return n
}

func v8nOwnNotices(t *testing.T, pool *pgxpool.Pool, id int64) int {
	t.Helper()
	return v8nCount(t, pool, `SELECT count(*) FROM updates WHERE report_id = $1 AND kind LIKE 'own_%'`, id)
}

// TestV8nTwoModeratorsOneReport: two moderator screens acting on one report
// make one change and the author gets one notice, whether they act at the same instant
// or one acts from a screen drawn before the other's decision.
func TestV8nTwoModeratorsOneReport(t *testing.T) {
	e := v8nSetup(t)

	t.Run("two Removes at the same instant", func(t *testing.T) {
		id := submitReportGetID(t, e.author, e.srv.URL, p20Body("flood", "low"))
		var wg sync.WaitGroup
		statuses := make([]int, 2)
		for i, c := range []*http.Client{e.mod1, e.mod2} {
			wg.Add(1)
			go func(i int, c *http.Client) {
				defer wg.Done()
				statuses[i] = v8nReportAct(t, c, e.srv.URL, id, "remove", 0)
			}(i, c)
		}
		wg.Wait()
		sort.Ints(statuses)
		if statuses[0] != http.StatusOK || statuses[1] != http.StatusConflict {
			t.Fatalf("two Removes answered %v, want one 200 and one 409", statuses)
		}
		if n := v8nCount(t, e.pool, `SELECT count(*) FROM moderation_actions WHERE report_id = $1`, id); n != 1 {
			t.Errorf("audit rows = %d, want 1", n)
		}
		if n := v8nOwnNotices(t, e.pool, id); n != 1 {
			t.Errorf("author notices = %d, want 1", n)
		}
	})

	t.Run("a Remove from a screen drawn before the other's Keep", func(t *testing.T) {
		id := submitReportGetID(t, e.author, e.srv.URL, p20Body("flood", "low"))
		if status := modFlag(t, e.reader, e.srv.URL, id, "spam"); status != http.StatusCreated {
			t.Fatalf("flag: %d", status)
		}
		// Hidden for review, so a Keep tells the author (own_kept).
		mustExecV8n(t, e.pool, `UPDATE reports SET moderation_state = 'review' WHERE id = $1`, id)
		seen := v8nLatestAction(t, e.pool, id)
		if status := v8nReportAct(t, e.mod1, e.srv.URL, id, "keep", seen); status != http.StatusOK {
			t.Fatalf("first moderator's Keep: %d", status)
		}
		if status := v8nReportAct(t, e.mod2, e.srv.URL, id, "remove", seen); status != http.StatusConflict {
			t.Fatalf("second moderator's stale Remove: %d, want 409", status)
		}
		if n := v8nCount(t, e.pool, `SELECT count(*) FROM reports WHERE id = $1 AND moderation_state = 'removed'`, id); n != 0 {
			t.Errorf("the stale Remove removed the report")
		}
		if n := v8nOwnNotices(t, e.pool, id); n != 1 {
			t.Errorf("author notices = %d, want 1", n)
		}
		// From a screen drawn after the Keep, a Remove is a decision of its own.
		if status := v8nReportAct(t, e.mod2, e.srv.URL, id, "remove", v8nLatestAction(t, e.pool, id)); status != http.StatusOK {
			t.Errorf("a Remove from a fresh screen: %d, want 200", status)
		}
	})

	t.Run("Keep removed and a stale Restore of one review ask", func(t *testing.T) {
		id := submitReportGetID(t, e.author, e.srv.URL, p20Body("flood", "low"))
		if status := v8nReportAct(t, e.mod1, e.srv.URL, id, "remove", 0); status != http.StatusOK {
			t.Fatalf("Remove: %d", status)
		}
		p20Status(t, "ask for review", p812Send(t, e.author, http.MethodPost,
			e.srv.URL+"/api/reports/"+strconv.FormatInt(id, 10)+"/review-ask", `{}`), http.StatusCreated)
		before := v8nOwnNotices(t, e.pool, id)
		seen := v8nLatestAction(t, e.pool, id)
		var wg sync.WaitGroup
		statuses := make([]int, 2)
		for i, a := range []struct {
			c      *http.Client
			action string
		}{{e.mod1, "keep-removed"}, {e.mod2, "restore"}} {
			wg.Add(1)
			go func(i int, c *http.Client, action string) {
				defer wg.Done()
				statuses[i] = v8nReportAct(t, c, e.srv.URL, id, action, seen)
			}(i, a.c, a.action)
		}
		wg.Wait()
		sort.Ints(statuses)
		if statuses[0] != http.StatusOK || statuses[1] != http.StatusConflict {
			t.Fatalf("Keep removed and Restore answered %v, want one 200 and one 409", statuses)
		}
		if n := v8nOwnNotices(t, e.pool, id) - before; n != 1 {
			t.Errorf("author notices for the answer = %d, want 1", n)
		}
	})

	t.Run("an old page with no seen_action is unchanged", func(t *testing.T) {
		id := submitReportGetID(t, e.author, e.srv.URL, p20Body("flood", "low"))
		if status := v8nReportAct(t, e.mod1, e.srv.URL, id, "remove", -1); status != http.StatusOK {
			t.Fatalf("Remove without seen_action: %d", status)
		}
		if status := v8nReportAct(t, e.mod2, e.srv.URL, id, "remove", -1); status != http.StatusConflict {
			t.Errorf("a second Remove without seen_action: %d, want 409", status)
		}
	})
}

// TestV8nTwoModeratorsOneComment: the same for comment Keep and Remove.
func TestV8nTwoModeratorsOneComment(t *testing.T) {
	e := v8nSetup(t)
	flagComment := func(id int64) {
		p20Status(t, "comment flag", p812Send(t, e.target, http.MethodPost,
			e.srv.URL+"/api/comments/"+strconv.FormatInt(id, 10)+"/flag", `{"reasons":["spam"]}`), http.StatusCreated)
	}
	act := func(c *http.Client, id int64, action string, seen int64) int {
		// Amended 2026-11-27 (owner, quick 261127-qub): a comment Remove needs one
		// of the five reasons, so a Remove sends one and still reaches the 200 or
		// 409 pinned here; a Keep sends none, its route refuses the key.
		reason := ""
		if action == "remove" {
			reason = `"reason":"spam",`
		}
		status, _ := v8nDo(t, c, e.srv.URL, http.MethodPost, "/api/moderation/comments/"+strconv.FormatInt(id, 10)+"/"+action,
			`{`+reason+`"seen_action":`+strconv.FormatInt(seen, 10)+`}`)
		return status
	}
	flagComment(e.comment)
	if status := act(e.mod1, e.comment, "keep", 0); status != http.StatusOK {
		t.Fatalf("Keep: %d", status)
	}
	if status := act(e.mod2, e.comment, "remove", 0); status != http.StatusConflict {
		t.Errorf("a stale Remove after the other's Keep: %d, want 409", status)
	}
	if n := v8nCount(t, e.pool, `SELECT count(*) FROM comments WHERE id = $1 AND moderation_state = 'removed'`, e.comment); n != 0 {
		t.Errorf("the stale Remove removed the comment")
	}

	// Two Removes at the same instant on a newly flagged comment.
	raw := p20Status(t, "second comment", p812Send(t, e.reader, http.MethodPost,
		e.srv.URL+"/api/reports/"+strconv.FormatInt(e.report, 10)+"/comments", `{"words":"Road is shut both ways"}`), http.StatusCreated)
	var c handlers.CommentResponse
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatalf("decoding: %v", err)
	}
	flagComment(c.ID)
	var wg sync.WaitGroup
	statuses := make([]int, 2)
	for i, client := range []*http.Client{e.mod1, e.mod2} {
		wg.Add(1)
		go func(i int, client *http.Client) {
			defer wg.Done()
			statuses[i] = act(client, c.ID, "remove", 0)
		}(i, client)
	}
	wg.Wait()
	sort.Ints(statuses)
	if statuses[0] != http.StatusOK || statuses[1] != http.StatusConflict {
		t.Fatalf("two comment Removes answered %v, want one 200 and one 409", statuses)
	}
	if n := v8nCount(t, e.pool, `SELECT count(*) FROM comment_moderation_actions WHERE comment_id = $1`, c.ID); n != 1 {
		t.Errorf("comment audit rows = %d, want 1", n)
	}
	// Amended 2026-11-27 (owner, quick 261127-qub): every comment Remove now
	// tells its writer, so the two Removes give the reader exactly one
	// own_comment_removed row on the report, and nobody else any.
	if n := v8nCount(t, e.pool, `SELECT count(*) FROM updates u JOIN accounts a ON a.id = u.account_id WHERE u.kind = 'own_comment_removed' AND u.report_id = $1 AND a.email = $2`, e.report, v8nReaderEmail); n != 1 {
		t.Errorf("the writer's own_comment_removed rows = %d, want 1", n)
	}
	if n := v8nCount(t, e.pool, `SELECT count(*) FROM updates WHERE kind = 'own_comment_removed'`); n != 1 {
		t.Errorf("own_comment_removed rows = %d, want 1 (the writer's only)", n)
	}
}

// TestV8nDecidedByForModeratorsOnly: the moderator screen names who decided,
// on the Removed list and the Find a report result; the author's notices and
// every other page never name a moderator.
func TestV8nDecidedByForModeratorsOnly(t *testing.T) {
	e := v8nSetup(t)
	if status := v8nReportAct(t, e.mod1, e.srv.URL, e.report, "remove", 0); status != http.StatusOK {
		t.Fatalf("Remove: %d", status)
	}
	_, queue := v8nDo(t, e.mod2, e.srv.URL, http.MethodGet, "/api/moderation/queue", "")
	var q struct {
		Removed []map[string]any `json:"removed"`
	}
	if err := json.Unmarshal([]byte(queue), &q); err != nil {
		t.Fatalf("decoding the queue: %v", err)
	}
	found := false
	for _, row := range q.Removed {
		if int64(row["id"].(float64)) == e.report {
			found = true
			if row["decided_by"] != v8nModOneName || row["decided_action"] != "remove" {
				t.Errorf("removed row decided %v by %v, want remove by %q", row["decided_action"], row["decided_by"], v8nModOneName)
			}
			if id, _ := row["last_action_id"].(float64); int64(id) != v8nLatestAction(t, e.pool, e.report) {
				t.Errorf("removed row last_action_id = %v", row["last_action_id"])
			}
		}
	}
	if !found {
		t.Fatalf("the removed report is not on the Removed list: %s", queue)
	}
	_, find := v8nDo(t, e.mod2, e.srv.URL, http.MethodGet, "/api/moderation/reports/"+strconv.FormatInt(e.report, 10), "")
	if !strings.Contains(find, `"decided_by":"`+v8nModOneName+`"`) {
		t.Errorf("the Find result does not name the moderator: %s", find)
	}
	// The author's bell and pages, and a reader's, never name the moderator.
	for _, c := range []*http.Client{e.author, e.reader} {
		for _, path := range []string{"/api/updates", "/", "/profile?part=updates", "/u/" + v8nAuthorHandle, "/api/people/" + v8nAuthorHandle + "/reports"} {
			_, body := v8nDo(t, c, e.srv.URL, http.MethodGet, path, "")
			if strings.Contains(body, v8nModOneName) || strings.Contains(body, "decided_by") {
				t.Errorf("GET %s by a non moderator names the moderator", path)
			}
		}
	}
	if n := v8nOwnNotices(t, e.pool, e.report); n != 1 {
		t.Errorf("author notices = %d, want 1", n)
	}
}

// TestV8nEveryListedModeratorWorksTheSame: both addresses in the test's allowed
// set sign in to the moderator screen, are view only and may decide. The set is
// built as a map; MODERATOR_EMAILS itself holds one address (quick 261202-one).
func TestV8nEveryListedModeratorWorksTheSame(t *testing.T) {
	e := v8nSetup(t)
	for _, email := range []string{v8nModOneEmail, v8nModTwoEmail} {
		next, client := m4lSignIn(t, e.srv, email, false)
		if next != handlers.ModeratePath {
			t.Errorf("%s: sign in answered %q, want /moderate", email, next)
		}
		if status, _ := m4lGet(t, client, e.srv.URL, "/api/moderation/queue"); status != http.StatusOK {
			t.Errorf("%s: queue %d, want 200", email, status)
		}
		status, raw := v8nDo(t, client, e.srv.URL, http.MethodPost, "/api/reports", `{}`)
		if !v8nIsViewOnly(status, raw) {
			t.Errorf("%s: POST /api/reports %d %s, want the view only 403", email, status, raw)
		}
	}
}

// TestV8nEmailTakenOffTheList: an account that was a moderator, with a name
// only, becomes a normal account when its address leaves MODERATOR_EMAILS (the
// list is read at startup, so the server here starts without it). Its next page
// sends it to /welcome for the username and the home area, with no 500, and its
// writes are no longer refused as view only. Adding a normal account's address
// to the list makes it view only.
func TestV8nEmailTakenOffTheList(t *testing.T) {
	srv, mailer, pool := v8nServer(t, v8nModTwoEmail)
	former := newVerifiedClient(t, srv, mailer, v8nModOneEmail)
	former.CheckRedirect = modNoFollow
	v8nModeratorDone(t, pool, v8nModOneEmail, v8nModOneName)

	resp := p812Send(t, former, http.MethodGet, srv.URL+"/", "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != api.WelcomePath {
		t.Fatalf("GET / as a former moderator: %d to %q, want 302 to /welcome", resp.StatusCode, resp.Header.Get("Location"))
	}
	status, body := v8nDo(t, former, srv.URL, http.MethodGet, "/welcome", "")
	if status != http.StatusOK {
		t.Fatalf("GET /welcome as a former moderator: %d", status)
	}
	for _, want := range []string{`data-start-step="4"`, `id="welcome-username-input"`, `id="welcome-home-input"`, `value="` + v8nModOneName + `"`, `data-land-on="/"`} {
		if !strings.Contains(body, want) {
			t.Errorf("a former moderator's /welcome lacks %q", want)
		}
	}
	if status, _ := v8nDo(t, former, srv.URL, http.MethodGet, handlers.ModeratePath, ""); status != http.StatusNotFound {
		t.Errorf("GET /moderate as a former moderator: %d, want 404", status)
	}
	if status, raw := v8nDo(t, former, srv.URL, http.MethodPost, "/api/reports", `{}`); v8nIsViewOnly(status, raw) {
		t.Errorf("a former moderator's write is still refused as view only")
	}
	// It fills the missing fields and finishes like anyone.
	fillProfile(t, former, srv, "v8n_former")
	meWant(t, "former first run", meSend(t, former, http.MethodPost, srv.URL+"/api/me/first-run-done", ""), http.StatusNoContent)
	if status, _ := v8nDo(t, former, srv.URL, http.MethodGet, "/", ""); status != http.StatusOK {
		t.Errorf("GET / after the former moderator finished: %d", status)
	}

	// A normal account whose address is on the list: view only.
	listed := newVerifiedClient(t, srv, mailer, v8nModTwoEmail)
	listed.CheckRedirect = modNoFollow
	if status, raw := v8nDo(t, listed, srv.URL, http.MethodPost, "/api/reports", `{}`); !v8nIsViewOnly(status, raw) {
		t.Errorf("a listed account's write: %d %s, want the view only 403", status, raw)
	}
}
