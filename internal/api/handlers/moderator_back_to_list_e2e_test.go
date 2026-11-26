package handlers_test

// moderator_back_to_list_e2e_test.go is quick 261126-vx7 (owner 2026-11-26,
// "i think we should have like have an option get me back to the list", then
// "do it but dont add too much text"): a listed moderator who presses View on
// the main page gets a hidden Back to list button in the top bar of the map
// page and the ended view, which mod-back.js shows. Nobody else's page holds a
// trace of it. It reuses the m4l helpers of moderator_menu_e2e_test.go. Every
// address is a made up example.com one.

import (
	"net/http"
	"strings"
	"testing"

	"pinalert/internal/service"
)

const (
	vx7ModEmail    = "vx7-mod@example.com"
	vx7ReaderEmail = "vx7-reader@example.com"
	vx7Button      = `<a class="btn app-topbar__mod-back" id="mod-back" href="/moderate" hidden>Back to list</a>`
	vx7Script      = `/static/js/mod-back.js?v=`
)

func TestModeratorBackToListButton(t *testing.T) {
	srv, mailer, pool := m4lServer(t, vx7ModEmail)
	m4lCreate(t, srv, mailer, vx7ModEmail)
	m4lCreate(t, srv, mailer, vx7ReaderEmail)
	m4lOnboard(t, pool, vx7ModEmail, "vx7mod", service.CurrentTermsVersion, true)
	m4lOnboard(t, pool, vx7ReaderEmail, "vx7reader", service.CurrentTermsVersion, true)

	pages := []string{"/?report=7&list=people", "/?report=7", "/profile?part=ended&report=7&list=check", "/profile?part=ended"}

	t.Run("moderator", func(t *testing.T) {
		_, client := m4lSignIn(t, srv, vx7ModEmail, false)
		for _, path := range pages {
			status, body := m4lGet(t, client, srv.URL, path)
			if status != http.StatusOK {
				t.Errorf("GET %s: status %d, want 200", path, status)
				continue
			}
			if n := strings.Count(body, `id="mod-back"`); n != 1 {
				t.Errorf("GET %s: %d mod-back elements, want 1", path, n)
			}
			if n := strings.Count(body, vx7Button); n != 1 {
				t.Errorf("GET %s: the hidden Back to list link %q is drawn %d times, want 1", path, vx7Button, n)
			}
			at, bell := strings.Index(body, vx7Button), strings.Index(body, `id="bell-trigger"`)
			if at == -1 || bell == -1 || at > bell {
				t.Errorf("GET %s: Back to list is not before the bell", path)
			}
			if strings.HasPrefix(path, "/?") {
				if search := strings.Index(body, `id="map-search"`); search == -1 || search > at {
					t.Errorf("GET %s: Back to list is not after Search a place", path)
				}
			}
			if n := strings.Count(body, vx7Script); n != 1 {
				t.Errorf("GET %s: mod-back.js is loaded %d times, want 1", path, n)
			}
		}

		// The server never reads list, so a hostile value reaches no markup.
		const hostile = "/?report=7&list=%3Cscript%3Ealert(1)%3C%2Fscript%3E"
		status, body := m4lGet(t, client, srv.URL, hostile)
		if status != http.StatusOK {
			t.Fatalf("GET %s: status %d, want 200", hostile, status)
		}
		if strings.Contains(body, "<script>alert") || strings.Contains(body, "alert(1)") {
			t.Errorf("GET %s: the page echoes the list value", hostile)
		}
		if !strings.Contains(body, vx7Button) {
			t.Errorf("GET %s: the button's address is not still /moderate", hostile)
		}

		// /low is last because it makes the browser remember the Low data
		// view, after which / would redirect there.
		for _, path := range []string{"/alerts", "/settings", "/u/vx7reader", "/low"} {
			status, body := m4lGet(t, client, srv.URL, path)
			if status != http.StatusOK {
				t.Errorf("GET %s: status %d, want 200", path, status)
				continue
			}
			if strings.Contains(body, "mod-back") {
				t.Errorf("GET %s: a page View on the main page never opens holds mod-back", path)
			}
		}
	})

	none := func(t *testing.T, client *http.Client, who string) {
		t.Helper()
		for _, path := range pages {
			status, body := m4lGet(t, client, srv.URL, path)
			if status >= 500 {
				t.Errorf("GET %s %s: status %d", path, who, status)
			}
			for _, trace := range []string{"Back to list", "mod-back", "/moderate"} {
				if strings.Contains(body, trace) {
					t.Errorf("GET %s %s: the page holds %q", path, who, trace)
				}
			}
		}
	}

	t.Run("not listed", func(t *testing.T) {
		_, client := m4lSignIn(t, srv, vx7ReaderEmail, false)
		none(t, client, "not listed")
	})

	t.Run("signed out", func(t *testing.T) {
		client := newJarClient(t)
		client.CheckRedirect = modNoFollow
		none(t, client, "signed out")
	})
}
