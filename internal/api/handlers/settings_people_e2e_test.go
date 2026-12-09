// settings_people_e2e_test.go proves the Phase 9 plan 12 people rows of /settings
// end to end over the real router and a real Postgres (D-04, D-12, UI-SPEC
// Surface 7): the rows in the owner's order with the right counts. Amended
// 2026-12-01 (owner, quick 261201-jle): the switch and its route are gone. It reuses
// the 09-07 helpers (p907Server, p907Person, p907Do) by name. Every package level
// identifier added here carries the p912 prefix.
package handlers_test

import (
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"pinalert/internal/testutil"
)

// p912Positions returns where each needle first appears in body, failing the
// test when one is missing, so a caller can check an order.
func p912Positions(t *testing.T, body string, needles []string) []int {
	t.Helper()
	at := make([]int, len(needles))
	for i, n := range needles {
		at[i] = strings.Index(body, n)
		if at[i] == -1 {
			t.Fatalf("/settings lacks %q", n)
		}
	}
	return at
}

// p912Value returns the text of the element with this id, which is a span that
// holds a count.
func p912Value(t *testing.T, body, id string) string {
	t.Helper()
	m := regexp.MustCompile(`id="` + id + `">([^<]*)</span>`).FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("/settings has no count element %q", id)
	}
	return m[1]
}

// TestSettingsPeopleRows is the Settings half of D-04: People and reports shows
// Let others follow me, Following, Followers, Muted reports and Blocked people in
// that order, with the counts of a seeded account that follows two people, has one
// follower and blocked one person, and the switch unchecked by default. There is
// no Someone I follow posts row (D-11), and View my profile is a link to /me.
//
// Amended 2026-11-17 (quick 261117-lq0, owner on the 7.1 UAT: "I don't think the
// followers and following list should be on the settings. Even view my profile
// in settings is unnecessary."): the rows are Public profile (with the line
// "Anyone can see your profile and follow you."), Muted reports, Muted people
// and Blocked people. Following, Followers and View my profile are gone; the
// Followers count stays on the wrapper as data-followers, which the switch
// reads before it is turned off. The seeded follows are kept so that count is
// still proven.
//
// Amended 2026-12-01 (owner, quick 261201-jle): every profile is public, so the
// page renders for an account with no switch, no turn off box and no
// data-followers; the rows are Muted reports, Muted people and Blocked people.
//
// Amended 2026-12-08 (owner: "all these should open in a new page instead of
// pop ups"): the three rows are links to /settings/muted-reports,
// /settings/muted-people and /settings/blocked with no aria-haspopup, and the
// list window and people-list.js are gone from the page.
func TestSettingsPeopleRows(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	me, meID := p907Person(t, srv, mailer, pool, "p912-rows@example.com", "rows_me", false)
	now := time.Now().UTC()

	a := testutil.SeedPublicReporter(t, pool, "p912-rows-a@example.com", "rows_a", "sess-rows-a", now)
	b := testutil.SeedPublicReporter(t, pool, "p912-rows-b@example.com", "rows_b", "sess-rows-b", now)
	fan := testutil.SeedPerson(t, pool, "p912-rows-fan@example.com", "rows_fan", true)
	foe := testutil.SeedPerson(t, pool, "p912-rows-foe@example.com", "rows_foe", true)
	testutil.SeedFollow(t, pool, meID, a, now.Add(-3*time.Hour))
	testutil.SeedFollow(t, pool, meID, b, now.Add(-2*time.Hour))
	testutil.SeedFollow(t, pool, fan, meID, now.Add(-time.Hour))
	testutil.SeedBlock(t, pool, meID, foe)
	// Amended 2026-10-29 by Phase 9 plan 20 (D-12, UI-SPEC Defaults 7): the account
	// also muted one person, so the Muted people row reads 1.
	testutil.SeedMute(t, pool, meID, fan)

	resp, body := getPlacePage(t, me, srv.URL, "/settings")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /settings status = %d, want 200: %s", resp.StatusCode, body)
	}

	// The order of the three rows.
	order := []string{
		`id="settings-muted-row"`,
		`id="settings-muted-people-row"`,
		`id="settings-blocked-row"`,
	}
	at := p912Positions(t, body, order)
	for i := 1; i < len(at); i++ {
		if at[i] <= at[i-1] {
			t.Errorf("People and reports row %d (%s) is not after row %d (%s)", i, order[i], i-1, order[i-1])
		}
	}
	for _, want := range []string{
		"Reports and people you muted or blocked.",
		"Muted reports", "Muted people", "Blocked people",
		`data-username="rows_me">`,
		`<a class="place-row" id="settings-muted-row" href="/settings/muted-reports">`,
		`<a class="place-row" id="settings-muted-people-row" href="/settings/muted-people">`,
		`<a class="place-row" id="settings-blocked-row" href="/settings/blocked">`,
		`/static/js/settings-people.js`, `/static/css/person.css`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("/settings lacks %q", want)
		}
	}

	// The counts.
	for id, want := range map[string]string{
		"settings-blocked-value": "1",
		"settings-muted-value":   "0",
		// Amended 2026-10-29 by Phase 9 plan 20 (D-12): the Muted people count.
		"settings-muted-people-value": "1",
	} {
		if got := p912Value(t, body, id); got != want {
			t.Errorf("%s = %q, want %q", id, got, want)
		}
	}

	// Amended 2026-12-01 (owner, quick 261201-jle): the page carries no switch.
	for _, gone := range []string{"settings-profile-switch", `name="profile_public"`, "settings-profile-off", "data-followers", "Turn off your public profile"} {
		if strings.Contains(body, gone) {
			t.Errorf("/settings still holds %q", gone)
		}
	}

	// The three rows that left Settings are gone, and there is no follow posts
	// switch.
	for _, gone := range []string{
		`id="settings-following-row"`, `id="settings-followers-row"`, `id="settings-view-profile-row"`,
		`id="settings-following-value"`, `id="settings-followers-value"`,
		"Let others follow me", "View my profile",
		// Amended 2026-12-08: the list window, its script and the Muted reports
		// window are gone.
		`id="people-list-window"`, `/static/js/people-list.js`, `id="settings-muted-window"`,
	} {
		if strings.Contains(body, gone) {
			t.Errorf("/settings still holds %q", gone)
		}
	}
	// Amended 2026-10-29 by Phase 9 plan 20 (D-12, UI-SPEC Defaults 7): "Muted
	// people" is drawn now and left this list; the other two stay banned.
	for _, banned := range []string{"Someone I follow posts", "follow_posts"} {
		if strings.Contains(body, banned) {
			t.Errorf("/settings holds %q", banned)
		}
	}

	// The person menu holds My profile first.
	// Amended 2026-12-09 (owner, quick 261209-kdj: "wait we have 2 profiles in our project?", then "i think the log out should be there"): the top bar's menu
	// opens from the gear and holds Settings and Log out; My profile left it, as
	// Profile in the bar is the one way to the profile.
	menu := p421Text(p421Region(t, body, `<div id="account-menu"`))
	if menu != "Settings Log out" {
		t.Errorf("person menu text = %q, want %q", menu, "Settings Log out")
	}
	if strings.Contains(body, `<a role="menuitem" class="account-menu__item" href="/me">`) {
		t.Errorf("the top bar menu still holds a My profile link to /me")
	}
}

// TestSettingsProfileSwitchSaves is replaced by TestVisibilityRouteIsGone
// (all_public_e2e_test.go). Amended 2026-12-01 (owner, quick 261201-jle): every
// profile is public and the switch route is gone, so there is nothing to save.
