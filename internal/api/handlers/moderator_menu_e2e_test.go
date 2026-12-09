package handlers_test

// moderator_menu_e2e_test.go is quick 261124-m4l (owner 2026-11-24, "yes build
// it"): a listed moderator lands on the moderator screen at sign in and sees a
// Moderator screen item in the person menu; on the moderator screen the item is
// Nearby, the way back to the map. Nobody else sees anything new. Helpers are
// prefixed m4l so they cannot collide with another plan's. Every address is a
// made up example.com one.

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"pinalert/internal/api"
	"pinalert/internal/api/handlers"
	"pinalert/internal/service"
	sqlcgen "pinalert/internal/store/sqlc"
	"pinalert/internal/testutil"
)

const (
	m4lModEmail    = "m4l-mod@example.com"
	m4lReaderEmail = "m4l-reader@example.com"
)

// m4lServer builds the e2e router with the onboarding gate on, as main.go does,
// and MODERATOR_EMAILS set to raw.
func m4lServer(t *testing.T, raw string) (*httptest.Server, *recordingMailer, *pgxpool.Pool) {
	t.Helper()
	srv, mailer, pool := newE2EServerWith(t, func(d *api.Deps, _ *sqlcgen.Queries) {
		d.OnboardingGate = true
		d.ModeratorEmails = modAllowList(t, raw)
	})
	return srv, mailer, pool
}

// m4lOnboard puts the account behind email through the whole first time flow:
// the current terms, a finished flow, a clear username, a name and a home area.
// terms "" leaves the terms unagreed; done false leaves the flow unfinished.
func m4lOnboard(t *testing.T, pool *pgxpool.Pool, email, username, terms string, done bool) {
	t.Helper()
	var termsArg any
	if terms != "" {
		termsArg = terms
	}
	testutil.MustExec(t, pool,
		`UPDATE accounts
		 SET terms_version = $2,
		     terms_agreed_at = CASE WHEN $2::text IS NULL THEN NULL ELSE now() END,
		     first_run_done_at = CASE WHEN $3 THEN now() ELSE NULL END,
		     username = $4, username_screen = 'clear', profile_public = true, profile_public_at = now(),
		     display_name = 'M4l Person', home_area_name = 'Benz Circle', home_area_cell = 'tdr1v'
		 WHERE email = $1`, email, termsArg, done, username)
}

// m4lCreate makes the account behind email through the real sign up API and
// returns the next page the code confirm answered. A sign up confirm never
// names the moderator screen: a new account still has its steps ahead.
func m4lCreate(t *testing.T, srv *httptest.Server, mailer *recordingMailer, email string) string {
	t.Helper()
	client := newJarClient(t)
	status, body, _ := signInOrSignUp(t, client, srv, mailer, email)
	if status != http.StatusOK {
		t.Fatalf("creating %s: status %d body %s", email, status, body)
	}
	return m4lNext(t, []byte(body))
}

// m4lNext reads the next page out of a SignedInResponse body.
func m4lNext(t *testing.T, raw []byte) string {
	t.Helper()
	var out handlers.SignedInResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decoding the sign in answer %s: %v", raw, err)
	}
	return out.Next
}

// m4lSignIn signs a fresh browser in as email with the password and returns the
// next page the server answered and the signed in client, which does not follow
// redirects. With low true the browser remembers the Low data view first.
func m4lSignIn(t *testing.T, srv *httptest.Server, email string, low bool) (string, *http.Client) {
	t.Helper()
	client := newJarClient(t)
	client.CheckRedirect = modNoFollow
	if low {
		u, err := url.Parse(srv.URL)
		if err != nil {
			t.Fatalf("parsing %s: %v", srv.URL, err)
		}
		client.Jar.SetCookies(u, []*http.Cookie{{Name: handlers.LowDataCookie, Value: "1", Path: "/"}})
	}
	status, raw, _ := postAuthJSON(t, client, srv, "/api/auth/sign-in", map[string]string{"email": email, "password": e2eTestPassword})
	if status != http.StatusOK {
		t.Fatalf("signing in %s: status %d body %s", email, status, raw)
	}
	return m4lNext(t, raw), client
}

// m4lGet GETs path and returns the status and the body.
func m4lGet(t *testing.T, client *http.Client, base, path string) (int, string) {
	t.Helper()
	resp, err := client.Get(base + path)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading GET %s: %v", path, err)
	}
	return resp.StatusCode, string(raw)
}

// m4lMenu cuts the person menu panel out of a page.
func m4lMenu(t *testing.T, path, body string) string {
	t.Helper()
	start := strings.Index(body, `<div id="account-menu"`)
	if start == -1 {
		t.Fatalf("GET %s: the page has no person menu", path)
	}
	end := strings.Index(body[start:], "</div>")
	if end == -1 {
		t.Fatalf("GET %s: the person menu is not closed", path)
	}
	return body[start : start+end]
}

// m4lTriggerGlyph checks the glyph of the button that opens the menu: the gear
// in the top bar, the person on the pages with no top bar (owner, quick
// 261209-kdj, 2026-12-09: "wait we have 2 profiles in our project?", then "i
// think the log out should be there").
func m4lTriggerGlyph(t *testing.T, path, body string, person bool) {
	t.Helper()
	start := strings.Index(body, `id="account-menu-trigger"`)
	if start == -1 {
		t.Fatalf("GET %s: the page has no menu button", path)
	}
	end := strings.Index(body[start:], "</button>")
	if end == -1 {
		t.Fatalf("GET %s: the menu button is not closed", path)
	}
	button := body[start : start+end]
	want, banned := `<span class="app-icon app-icon--settings" aria-hidden="true">`, "auth-icon--user"
	if person {
		want, banned = `<span class="auth-icon auth-icon--user" aria-hidden="true">`, "app-icon--settings"
	}
	if !strings.Contains(button, want) || strings.Contains(button, banned) {
		t.Errorf("GET %s: the menu button is %s, want the glyph %s", path, button, want)
	}
}

// m4lMenuText is the menu's words in order, one space apart.
func m4lMenuText(menu string) string {
	var words []string
	inTag := false
	var cur strings.Builder
	for _, r := range menu {
		switch {
		case r == '<':
			inTag = true
			words = append(words, cur.String())
			cur.Reset()
		case r == '>':
			inTag = false
		case !inTag:
			cur.WriteRune(r)
		}
	}
	words = append(words, cur.String())
	return strings.Join(strings.Fields(strings.Join(words, " ")), " ")
}

// TestIsModeratorRule pins the one rule both gates and the menu call.
func TestIsModeratorRule(t *testing.T) {
	set := modAllowList(t, m4lModEmail)
	cases := []struct {
		name        string
		allowed     map[string]struct{}
		email       string
		hasPassword bool
		want        bool
	}{
		{"listed with a password", set, m4lModEmail, true, true},
		{"listed with no password", set, m4lModEmail, false, false},
		{"not listed", set, m4lReaderEmail, true, false},
		{"empty list", map[string]struct{}{}, m4lModEmail, true, false},
		{"nil list", nil, m4lModEmail, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := service.IsModerator(tc.allowed, tc.email, tc.hasPassword); got != tc.want {
				t.Errorf("IsModerator = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestModeratorSignInLandsOnModerate is the sign in answer of quick 261124-m4l.
func TestModeratorSignInLandsOnModerate(t *testing.T) {
	srv, mailer, pool := m4lServer(t, m4lModEmail)

	// The sign up code confirm is left alone: a listed address that just made
	// its account gets today's answer, because its steps are still ahead.
	if next := m4lCreate(t, srv, mailer, m4lModEmail); next != "/" {
		t.Errorf("sign up confirm of a listed address answered %q, want /", next)
	}
	if next := m4lCreate(t, srv, mailer, m4lReaderEmail); next != "/" {
		t.Errorf("sign up confirm answered %q, want /", next)
	}

	t.Run("not agreed to the current terms", func(t *testing.T) {
		m4lOnboard(t, pool, m4lModEmail, "m4lmod", "", true)
		if next, _ := m4lSignIn(t, srv, m4lModEmail, false); next != "/" {
			t.Errorf("next = %q, want /", next)
		}
		m4lOnboard(t, pool, m4lModEmail, "m4lmod", "2026-01-01", true)
		if next, _ := m4lSignIn(t, srv, m4lModEmail, false); next != "/" {
			t.Errorf("an older terms version: next = %q, want /", next)
		}
	})

	t.Run("not finished the first time flow", func(t *testing.T) {
		m4lOnboard(t, pool, m4lModEmail, "m4lmod", service.CurrentTermsVersion, false)
		if next, _ := m4lSignIn(t, srv, m4lModEmail, false); next != "/" {
			t.Errorf("next = %q, want /", next)
		}
		if next, _ := m4lSignIn(t, srv, m4lModEmail, true); next != handlers.LowDataPath {
			t.Errorf("on a Low data device: next = %q, want %q", next, handlers.LowDataPath)
		}
	})

	t.Run("finished and agreed", func(t *testing.T) {
		m4lOnboard(t, pool, m4lModEmail, "m4lmod", service.CurrentTermsVersion, true)
		next, client := m4lSignIn(t, srv, m4lModEmail, false)
		if next != handlers.ModeratePath {
			t.Fatalf("next = %q, want %q", next, handlers.ModeratePath)
		}
		if status, _ := m4lGet(t, client, srv.URL, next); status != http.StatusOK {
			t.Errorf("GET %s after the sign in: status %d, want 200", next, status)
		}
		// The map stays open to a moderator: / is not redirected.
		if status, _ := m4lGet(t, client, srv.URL, "/"); status != http.StatusOK {
			t.Errorf("GET / as the moderator: status %d, want 200", status)
		}
	})

	t.Run("on a Low data device the moderator screen still wins", func(t *testing.T) {
		if next, _ := m4lSignIn(t, srv, m4lModEmail, true); next != handlers.ModeratePath {
			t.Errorf("next = %q, want %q", next, handlers.ModeratePath)
		}
	})

	t.Run("an account that is not listed", func(t *testing.T) {
		m4lOnboard(t, pool, m4lReaderEmail, "m4lreader", service.CurrentTermsVersion, true)
		if next, _ := m4lSignIn(t, srv, m4lReaderEmail, false); next != "/" {
			t.Errorf("next = %q, want /", next)
		}
		if next, _ := m4lSignIn(t, srv, m4lReaderEmail, true); next != handlers.LowDataPath {
			t.Errorf("on a Low data device: next = %q, want %q", next, handlers.LowDataPath)
		}
	})

	t.Run("the request cannot choose the page", func(t *testing.T) {
		client := newJarClient(t)
		status, raw, _ := postAuthJSON(t, client, srv, "/api/auth/sign-in?next=/moderate", map[string]string{"email": m4lReaderEmail, "password": e2eTestPassword})
		if status != http.StatusOK || m4lNext(t, raw) != "/" {
			t.Errorf("a query naming /moderate: status %d body %s, want 200 and /", status, raw)
		}
	})
}

// TestModeratorSignInEmptyList: with MODERATOR_EMAILS empty nobody lands on the
// moderator screen, the finished and agreed account included.
func TestModeratorSignInEmptyList(t *testing.T) {
	srv, mailer, pool := m4lServer(t, "")
	m4lCreate(t, srv, mailer, m4lModEmail)
	m4lOnboard(t, pool, m4lModEmail, "m4lmod", service.CurrentTermsVersion, true)
	if next, _ := m4lSignIn(t, srv, m4lModEmail, false); next != "/" {
		t.Errorf("next = %q, want /", next)
	}
	if next, _ := m4lSignIn(t, srv, m4lModEmail, true); next != handlers.LowDataPath {
		t.Errorf("on a Low data device: next = %q, want %q", next, handlers.LowDataPath)
	}
}

// TestModeratorGateAndSignInAgree: across a listed account, an account that is
// not listed and an empty list, every one of them finished and agreed, the sign
// in answers /moderate exactly when the gate opens /moderate for that browser.
// Both read the one rule, service.IsModerator.
func TestModeratorGateAndSignInAgree(t *testing.T) {
	for _, list := range []string{m4lModEmail, ""} {
		srv, mailer, pool := m4lServer(t, list)
		for i, email := range []string{m4lModEmail, m4lReaderEmail} {
			m4lCreate(t, srv, mailer, email)
			m4lOnboard(t, pool, email, []string{"m4lmod", "m4lreader"}[i], service.CurrentTermsVersion, true)
			next, client := m4lSignIn(t, srv, email, false)
			status, _ := m4lGet(t, client, srv.URL, handlers.ModeratePath)
			landed := next == handlers.ModeratePath
			opened := status == http.StatusOK
			if landed != opened {
				t.Errorf("list %q, %s: sign in answered %q but GET /moderate is %d", list, email, next, status)
			}
			if want := list != "" && email == m4lModEmail; landed != want {
				t.Errorf("list %q, %s: landed on /moderate = %v, want %v", list, email, landed, want)
			}
		}
	}
}

// TestModeratorMenuOnEveryPage renders every page that draws the person menu as
// a moderator, an account that is not listed and a signed out visitor.
func TestModeratorMenuOnEveryPage(t *testing.T) {
	srv, mailer, pool := m4lServer(t, m4lModEmail)
	m4lCreate(t, srv, mailer, m4lModEmail)
	m4lCreate(t, srv, mailer, m4lReaderEmail)
	m4lOnboard(t, pool, m4lModEmail, "m4lmod", service.CurrentTermsVersion, true)
	m4lOnboard(t, pool, m4lReaderEmail, "m4lreader", service.CurrentTermsVersion, true)

	// /low is last because it makes the browser remember the Low data view,
	// after which / would redirect there.
	// Amended 2026-12-01 (owner, quick 261201-jle): a listed moderator has no
	// public profile, so /u/m4lmod is 404 for everyone (checked below) and is not
	// one of the pages that draw the menu.
	pages := []string{"/", "/alerts", "/settings", "/profile", "/profile?part=updates", "/u/m4lreader", "/low"}
	// Amended 2026-11-24 (owner, quick 261124-v8n): a moderator account has no
	// profile, so its menu has no My profile and the extra item comes first.
	const moderatorMenu = "Moderator screen Settings Log out"
	const plainMenu = "My profile Settings Log out"
	// Amended 2026-12-09 (owner, quick 261209-kdj: "wait we have 2 profiles in
	// our project?", then "i think the log out should be there"): the top bar's
	// menu opens from the gear and has no My profile, as Profile in the bar is
	// the one way to the profile, so an account that is not listed reads
	// topBarMenu there. The Low data view keeps the root header's menu, with the
	// person glyph and plainMenu. A moderator's menu had no My profile already,
	// so it reads moderatorMenu on every page, as before.
	const topBarMenu = "Settings Log out"

	t.Run("moderator", func(t *testing.T) {
		_, client := m4lSignIn(t, srv, m4lModEmail, false)
		if status, _ := m4lGet(t, client, srv.URL, "/u/m4lmod"); status != http.StatusNotFound {
			t.Errorf("GET /u/m4lmod as the moderator: status %d, want 404 (a moderator has no public profile)", status)
		}
		for _, path := range pages {
			status, body := m4lGet(t, client, srv.URL, path)
			if status != http.StatusOK {
				t.Errorf("GET %s: status %d, want 200", path, status)
				continue
			}
			menu := m4lMenu(t, path, body)
			if got := m4lMenuText(menu); got != moderatorMenu {
				t.Errorf("GET %s: menu %q, want %q", path, got, moderatorMenu)
			}
			m4lTriggerGlyph(t, path, body, path == "/low")
			if !strings.Contains(menu, `<a role="menuitem" class="account-menu__item" href="/moderate">`) ||
				!strings.Contains(menu, "auth-icon--shield-check") {
				t.Errorf("GET %s: the Moderator screen item is not a menu link to /moderate with the shield icon", path)
			}
		}
		// Review fix (owner 2026-11-24, "yes build it"): the phone draws no
		// person menu on the app bar pages, so Settings carries the same item
		// as one row under My activity, outside the menu. The not listed and
		// signed out subtests scan every whole page, Settings included, for any
		// trace of it.
		status, body := m4lGet(t, client, srv.URL, "/settings")
		if status != http.StatusOK {
			t.Fatalf("GET /settings: status %d, want 200", status)
		}
		const settingsRow = `<a class="place-row" href="/moderate">`
		if n := strings.Count(body, settingsRow); n != 1 {
			t.Errorf("GET /settings: %d Moderator screen rows, want 1", n)
		}
		activity := body[strings.Index(body, `id="settings-activity-box"`):]
		activity = activity[:strings.Index(activity, "</section>")]
		if !strings.Contains(activity, settingsRow) || strings.Index(activity, `href="/profile"`) > strings.Index(activity, settingsRow) ||
			!strings.Contains(activity, `<span class="place-row__label">Moderator screen</span>`) {
			t.Errorf("GET /settings: the Moderator screen row is not in the Activity box under My activity: %s", activity)
		}
		status, body = m4lGet(t, client, srv.URL, handlers.ModeratePath)
		if status != http.StatusOK {
			t.Fatalf("GET /moderate: status %d, want 200", status)
		}
		menu := m4lMenu(t, handlers.ModeratePath, body)
		if got, want := m4lMenuText(menu), "Nearby Settings Log out"; got != want {
			t.Errorf("GET /moderate: menu %q, want %q", got, want)
		}
		m4lTriggerGlyph(t, handlers.ModeratePath, body, true)
		if !strings.Contains(menu, `<a role="menuitem" class="account-menu__item" href="/">`) ||
			!strings.Contains(menu, "auth-icon--map-pin") || strings.Contains(menu, "Moderator screen") {
			t.Errorf("GET /moderate: the menu has no Nearby link to / with the pin icon, or still shows Moderator screen: %s", menu)
		}
		// The Demo pages never read a session. Amended 2026-12-09 (quick
		// 261208-wsz, owner: "yes build both"): they used to draw no person menu;
		// they draw one now (My profile, Exit demo), which names no moderator
		// screen, and the Demo profile joins the pages checked.
		for _, path := range []string{"/demo", "/demo/alerts", "/demo/activity", "/demo/profile"} {
			status, body := m4lGet(t, client, srv.URL, path)
			if status != http.StatusOK {
				t.Errorf("GET %s: status %d, want 200", path, status)
			}
			if strings.Contains(body, "Moderator screen") || strings.Contains(body, "/moderate") {
				t.Errorf("GET %s: the Demo page names the moderator screen", path)
			}
		}
	})

	t.Run("not listed", func(t *testing.T) {
		_, client := m4lSignIn(t, srv, m4lReaderEmail, false)
		if status, _ := m4lGet(t, client, srv.URL, "/u/m4lmod"); status != http.StatusNotFound {
			t.Errorf("GET /u/m4lmod as another account: status %d, want 404 (a moderator has no public profile)", status)
		}
		for _, path := range append(pages, "/demo", "/demo/alerts", "/demo/activity") {
			status, body := m4lGet(t, client, srv.URL, path)
			if status != http.StatusOK {
				t.Errorf("GET %s: status %d, want 200", path, status)
				continue
			}
			if strings.Contains(body, "Moderator screen") || strings.Contains(body, "/moderate") {
				t.Errorf("GET %s: a page of an account that is not listed names the moderator screen", path)
			}
			if !strings.HasPrefix(path, "/demo") {
				want := topBarMenu
				if path == "/low" {
					want = plainMenu
				}
				if got := m4lMenuText(m4lMenu(t, path, body)); got != want {
					t.Errorf("GET %s: menu %q, want %q", path, got, want)
				}
				m4lTriggerGlyph(t, path, body, path == "/low")
				// One Log out box per page, so the Settings row and the menu ask
				// first with the same box.
				if n := strings.Count(body, `id="logout-confirm"`); n != 1 {
					t.Errorf("GET %s: %d Log out boxes, want 1", path, n)
				}
			}
		}
		modSameAsUnknown(t, client, srv.URL, http.MethodGet, handlers.ModeratePath, "/no-such-page")
	})

	t.Run("signed out", func(t *testing.T) {
		client := newJarClient(t)
		client.CheckRedirect = modNoFollow
		for _, path := range append(pages, "/login") {
			status, body := m4lGet(t, client, srv.URL, path)
			if status >= 500 {
				t.Errorf("GET %s signed out: status %d", path, status)
			}
			if strings.Contains(body, "Moderator screen") || strings.Contains(body, "/moderate") {
				t.Errorf("GET %s signed out: the answer names the moderator screen", path)
			}
		}
		modSameAsUnknown(t, client, srv.URL, http.MethodGet, handlers.ModeratePath, "/no-such-page")
	})
}
