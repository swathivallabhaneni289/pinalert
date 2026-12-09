// person_page_e2e_test.go proves the Phase 9 plan 08 profile page end to end over
// the real router and a real Postgres: the header and its action row for your
// own page and for anyone else's (D-04, D-13), the one uniform not found
// (research Pitfall 9, T-09-30), /me (D-04) and the You blocked state (T-09-32).
// It reuses the 09-07 helpers by name. Every package level identifier added here
// carries the p908 prefix.
package handlers_test

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"pinalert/internal/account"
	"pinalert/internal/api"
	"pinalert/internal/api/handlers"
	"pinalert/internal/service"
	sqlcgen "pinalert/internal/store/sqlc"
	"pinalert/internal/testutil"
)

// p908NoRedirect is a copy of a signed in client that reports a redirect
// instead of following it.
func p908NoRedirect(client *http.Client) *http.Client {
	c := *client
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &c
}

// p908Tag returns the opening tag of the element with this id.
func p908Tag(body, id string) (string, bool) {
	re := regexp.MustCompile(`<[a-z0-9]+ [^>]*id="` + regexp.QuoteMeta(id) + `"[^>]*>`)
	tag := re.FindString(body)
	return tag, tag != ""
}

// p908Shown is true when the element with this id is on the page and has no
// hidden attribute.
func p908Shown(body, id string) bool {
	tag, ok := p908Tag(body, id)
	return ok && !strings.Contains(tag, " hidden")
}

// TestPersonPage is V9 for the page: another person's page shows the h1
// username, the tag word and Follow; your own page shows Edit profile, its edit
// panel with the three rows, the three windows and no Follow, and no state line for
// a public profile (quick 261113-t4y); both are no-store and noindex.
// Amended 2026-12-09 (quick 261209-m8f, owner: "yes", Edit profile moves into More
// on your own page): Edit profile is the item of More on your own page, no longer
// a button, and the item is never drawn on another person's page.
func TestPersonPage(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	viewer, _ := p907Person(t, srv, mailer, pool, "p908-page-viewer@example.com", "page_viewer", false)
	owner, _ := p907Reporter(t, srv, mailer, pool, "p908-page-owner@example.com", "page_owner")

	status, body, header := p907Do(t, viewer, http.MethodGet, srv.URL+"/u/page_owner", "")
	if status != http.StatusOK {
		t.Fatalf("GET /u/page_owner: status = %d, want 200, body %s", status, body)
	}
	for _, want := range []string{
		`<h1 id="person-username" class="person-username">page_owner</h1>`,
		`id="person-tag"`, "Reliable reporter",
		`<meta name="robots" content="noindex">`,
		"<title>Pinalert: page_owner</title>",
		`data-username="page_owner"`, `data-self="false"`,
		"Member since", "Followers", "Following",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("another person's page lacks %q", want)
		}
	}
	if !p908Shown(body, "person-follow") {
		t.Errorf("a Reliable reporter you do not follow must show Follow")
	}
	if p908Shown(body, "person-unfollow") {
		t.Errorf("Following must be hidden before you follow")
	}
	if !p908Shown(body, "person-more") {
		t.Errorf("More must be on another person's page")
	}
	// Quick 261113-t4y: nor the edit panel, the three edit windows or their scripts.
	for _, banned := range []string{
		`id="person-edit"`, `id="person-edit-item"`, `id="person-state-line"`, `id="person-edit-panel"`,
		`id="settings-username-window"`, `id="settings-name-window"`, `id="settings-home-window"`,
		"/static/js/profile-edit.js", "/static/js/username-check.js", ">Edit profile<",
	} {
		if strings.Contains(body, banned) {
			t.Errorf("another person's page must not draw the own page controls, it holds %q", banned)
		}
	}
	if got := header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	if got := header.Get("X-Robots-Tag"); got != "noindex" {
		t.Errorf("X-Robots-Tag = %q, want noindex", got)
	}

	// After following, the same page shows Following and not Follow.
	p907Post(t, viewer, srv, "/api/people/page_owner/follow", http.StatusNoContent)
	_, followed, _ := p907Do(t, viewer, http.MethodGet, srv.URL+"/u/page_owner", "")
	if p908Shown(followed, "person-follow") || !p908Shown(followed, "person-unfollow") {
		t.Errorf("after following, the page must show Following and hide Follow")
	}

	// Your own page.
	status, own, ownHeader := p907Do(t, owner, http.MethodGet, srv.URL+"/u/page_owner", "")
	if status != http.StatusOK {
		t.Fatalf("GET own /u/page_owner: status = %d, want 200, body %s", status, own)
	}
	for _, want := range []string{
		">Edit profile</button>", `id="person-edit-panel"`, `data-self="true"`,
		`id="settings-username-row"`, `id="settings-name-row"`, `id="settings-home-row"`, ">Done</button>",
		`id="settings-username-window"`, `id="settings-name-window"`, `id="settings-home-window"`,
		`/static/js/username-check.js`, `/static/js/profile-edit.js`,
	} {
		if !strings.Contains(own, want) {
			t.Errorf("your own page lacks %q", want)
		}
	}
	// A public profile has no state line, and the follow sentences are gone.
	for _, gone := range []string{`id="person-state-line"`, "People can follow you", "Edit in Settings"} {
		if strings.Contains(own, gone) {
			t.Errorf("your own page still draws %q", gone)
		}
	}
	// Amended 2026-12-09 (quick 261209-m8f, owner: "yes", Edit profile moves into
	// More on your own page): More is drawn on your own page, with Edit profile as
	// its item; Follow still is not.
	for _, banned := range []string{`id="person-follow"`} {
		if strings.Contains(own, banned) {
			t.Errorf("your own page must not draw %s", banned)
		}
	}
	if !p908Shown(own, "person-more") {
		t.Errorf("More must be on your own page")
	}
	if ownHeader.Get("Cache-Control") != "no-store" || ownHeader.Get("X-Robots-Tag") != "noindex" {
		t.Errorf("your own page headers = %v, want no-store and noindex", ownHeader)
	}
}

// TestPersonPageEditProfile pins quick 261113-t4y (owner decision 2026-11-13, the
// compact profile) on the server side: Edit profile, its panel and the three
// windows are drawn on your own page only, with the rename wait written into the
// Username window; your own page draws no private line; someone else's page draws no part of the editing.
func TestPersonPageEditProfile(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	// p907Person seeds an account with a name; every account is public now.
	owner, _ := p907Person(t, srv, mailer, pool, "t4y-owner@example.com", "t4y_owner", false)

	_, own, _ := p907Do(t, owner, http.MethodGet, srv.URL+"/u/t4y_owner", "")
	// Amended 2026-12-01 (owner, quick 261201-jle): every profile is public, so
	// your own page never shows a private line.
	if strings.Contains(own, "person-state-line") || strings.Contains(own, "Only you can see this page.") {
		t.Errorf("your own page shows a private line")
	}
	// The name and the home area line are drawn for you and hidden while empty.
	for _, want := range []string{
		`id="person-name" class="person-name">Person t4y_owner</p>`,
		`id="person-home-area" class="person-meta person-meta--area" hidden></span>`,
		`id="person-facts-dot" class="person-facts__dot" aria-hidden="true" hidden>`,
		`data-value="Person t4y_owner"`,
		`id="settings-home-value">Not set</span>`,
	} {
		if !strings.Contains(own, want) {
			t.Errorf("your own page lacks %q", want)
		}
	}
	// No recent rename: the Username window carries no wait.
	if tag := regexp.MustCompile(`<div[^>]*id="settings-username-window"[^>]*>`).FindString(own); tag == "" || strings.Contains(tag, "data-wait") {
		t.Errorf("the Username window of a fresh account is %q, want one with no data-wait-until", tag)
	}
	// A rename starts the wait, and the window carries its end.
	meWant(t, "PATCH username", meSend(t, owner, http.MethodPatch, srv.URL+"/api/me/profile", `{"username":"t4y_owner2"}`), http.StatusOK)
	_, own, _ = p907Do(t, owner, http.MethodGet, srv.URL+"/u/t4y_owner2", "")
	if tag := regexp.MustCompile(`<div[^>]*id="settings-username-window"[^>]*>`).FindString(own); !strings.Contains(tag, `data-wait-until="`) {
		t.Errorf("the Username window after a rename is %q, want data-wait-until", tag)
	}

}

// TestPersonPageNotFoundIsUniform is T-09-30: an unknown, private, pending,
// deleted and blocking profile each answer 404 with byte equal bodies, and the
// body carries nothing from the request.
func TestPersonPageNotFoundIsUniform(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	viewer, viewerID := p907Person(t, srv, mailer, pool, "p908-uni-viewer@example.com", "p8_viewer", false)

	testutil.SeedPerson(t, pool, "p908-uni-private@example.com", "p8_private", false)
	// Amended 2026-12-01 (owner, quick 261201-jle): the flag is set false by hand, see jleFlagOff.
	jleFlagOff(t, pool, "p8_private")
	pendingID := testutil.SeedPerson(t, pool, "p908-uni-pending@example.com", "p8_pending", true)
	testutil.SeedUsername(t, pool, pendingID, "p8_pending", "pending")
	deletedID := testutil.SeedPerson(t, pool, "p908-uni-deleted@example.com", "p8_deleted", true)
	if _, err := pool.Exec(context.Background(), "UPDATE accounts SET deleted_at = now() WHERE id = $1", deletedID); err != nil {
		t.Fatalf("deleting the account: %v", err)
	}
	blockerID := testutil.SeedPerson(t, pool, "p908-uni-blocker@example.com", "p8_blocker", true)
	testutil.SeedBlock(t, pool, blockerID, viewerID)

	want := ""
	for _, name := range []string{"p8_nobody", "p8_private", "p8_pending", "p8_deleted", "p8_blocker", "no%20such"} {
		status, body, header := p907Do(t, viewer, http.MethodGet, srv.URL+"/u/"+name, "")
		if status != http.StatusNotFound {
			t.Fatalf("GET /u/%s: status = %d, want 404", name, status)
		}
		if want == "" {
			want = body
		}
		if body != want {
			t.Fatalf("GET /u/%s: the body differs from the uniform 404", name)
		}
		if strings.Contains(body, name) {
			t.Errorf("the not found body echoes %q", name)
		}
		if header.Get("Cache-Control") != "no-store" || header.Get("X-Robots-Tag") != "noindex" {
			t.Errorf("GET /u/%s headers = %v, want no-store and noindex", name, header)
		}
	}
	for _, text := range []string{
		// Amended 2026-12-01 (owner, quick 261201-jle): every profile is public.
		"Profile not found", "There is no profile with this username.", "Go to Nearby",
		"<title>Pinalert: Profile not found</title>",
	} {
		if !strings.Contains(want, text) {
			t.Errorf("the not found page lacks %q", text)
		}
	}
	if strings.Contains(want, "data-username") {
		t.Errorf("the not found page must not carry data-username")
	}
}

// TestMyProfileRedirect is D-04: /me answers 303 to /u/{your username}.
func TestMyProfileRedirect(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	me, _ := p907Person(t, srv, mailer, pool, "p908-me@example.com", "me_user", false)

	resp := meSend(t, p908NoRedirect(me), http.MethodGet, srv.URL+"/me", "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("GET /me: status = %d, want 303", resp.StatusCode)
	}
	if got := resp.Header.Get("Location"); got != "/u/me_user" {
		t.Errorf("GET /me: Location = %q, want /u/me_user", got)
	}
	if resp.Header.Get("Cache-Control") != "no-store" || resp.Header.Get("X-Robots-Tag") != "noindex" {
		t.Errorf("GET /me headers = %v, want no-store and noindex", resp.Header)
	}
}

// TestPersonPageBlockedByYou is T-09-32: a person you blocked shows only the
// You blocked box with Unblock, and Unblock brings the profile back.
func TestPersonPageBlockedByYou(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	viewer, viewerID := p907Person(t, srv, mailer, pool, "p908-blk-viewer@example.com", "blk_viewer", false)
	other := testutil.SeedPerson(t, pool, "p908-blk-other@example.com", "blk_other", true)
	testutil.SeedBlock(t, pool, viewerID, other)

	status, body, _ := p907Do(t, viewer, http.MethodGet, srv.URL+"/u/blk_other", "")
	if status != http.StatusOK {
		t.Fatalf("GET /u/blk_other: status = %d, want 200", status)
	}
	for _, want := range []string{
		"You blocked blk_other",
		// Amended 2026-12-09 (owner: "If we blocked it, just keep it hidden. We
		// don't have to see it."): a block hides their reports from you, so the
		// line no longer says they still show in the feed.
		"They can't see your profile or follow you. You won't see their reports.",
		`id="person-unblock"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the blocked page lacks %q", want)
		}
	}
	for _, banned := range []string{`id="person-header"`, `id="person-follow"`, `id="person-reports-section"`} {
		if strings.Contains(body, banned) {
			t.Errorf("the blocked page must not draw %s", banned)
		}
	}
	if !p908Shown(body, "person-blocked") {
		t.Errorf("the blocked box must be shown")
	}

	p907Post(t, viewer, srv, "/api/people/blk_other/unblock", http.StatusNoContent)
	status, again, _ := p907Do(t, viewer, http.MethodGet, srv.URL+"/u/blk_other", "")
	if status != http.StatusOK || !strings.Contains(again, `id="person-header"`) {
		t.Errorf("after Unblock the page must draw the profile again (status %d)", status)
	}
}

// TestPersonPageBlockedBoxSitsOutsideTheReports pins a fix from 2026-12-07
// (owner, after tapping Block: a page with only Back on it): the Recent
// reports section is closed before the hidden You blocked box, so hiding the
// reports after a Block does not hide the box with them.
func TestPersonPageBlockedBoxSitsOutsideTheReports(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	viewer, _ := p907Person(t, srv, mailer, pool, "p908-blkbox-viewer@example.com", "blkbox_viewer", false)
	p907Reporter(t, srv, mailer, pool, "p908-blkbox-owner@example.com", "blkbox_owner")

	status, body, _ := p907Do(t, viewer, http.MethodGet, srv.URL+"/u/blkbox_owner", "")
	if status != http.StatusOK {
		t.Fatalf("GET /u/blkbox_owner: status = %d, want 200", status)
	}
	start := strings.Index(body, `<section id="person-reports-section"`)
	box := strings.Index(body, `<section id="person-blocked"`)
	if start < 0 || box < 0 || box < start {
		t.Fatalf("want the reports section, then the blocked box (at %d and %d)", start, box)
	}
	between := body[start:box]
	if opened, closed := strings.Count(between, "<section"), strings.Count(between, "</section>"); closed != opened {
		t.Errorf("between the reports section and the blocked box: %d section tags opened, %d closed; want the reports section closed first", opened, closed)
	}
}

// p911RowPattern matches the li elements of the Recent reports list.
var p911RowPattern = regexp.MustCompile(`(?s)<li class="person-report [^"]*">.*?</li>`)

// p911Setup seeds one public reporter (six finished reports from
// SeedPublicReporter), one live report nobody has voted on, one live report
// three people dispute, and one report 40 days old that is out of the window.
// It returns the live ids, the old id and the signed in viewer's page body.
func p911Setup(t *testing.T) (body string, liveID, disputedID, oldID int64) {
	t.Helper()
	srv, mailer, pool := p907Server(t)
	viewer, _ := p907Person(t, srv, mailer, pool, "p911-viewer@example.com", "p911_viewer", false)
	now := time.Now().UTC()
	testutil.SeedPublicReporter(t, pool, "p911-owner@example.com", "p911_owner", "sess-p911-owner", now)

	liveID = testutil.SeedHistoryReport(t, pool, "sess-p911-owner", "medium", "flood", now.Add(2*time.Hour))
	disputedID = testutil.SeedHistoryReport(t, pool, "sess-p911-owner", "low", "flood", now.Add(3*time.Hour))
	p911Dispute(t, pool, disputedID, now)
	oldID = testutil.SeedHistoryReport(t, pool, "sess-p911-owner", "low", "flood", now.Add(-40*24*time.Hour))

	status, page, _ := p907Do(t, viewer, http.MethodGet, srv.URL+"/u/p911_owner", "")
	if status != http.StatusOK {
		t.Fatalf("GET /u/p911_owner: status = %d, want 200", status)
	}
	return page, liveID, disputedID, oldID
}

// p911Dispute adds three disputes from three voters in three cells.
func p911Dispute(t *testing.T, pool *pgxpool.Pool, reportID int64, now time.Time) {
	t.Helper()
	cells := []string{"tdr1v8y", "tdr1vc3", "tdr1vd2"}
	for i, cell := range cells {
		voter := testutil.SeedReporterAccount(t, pool, "p911-disputer-"+strconv.Itoa(i)+"@example.com")
		if _, err := pool.Exec(context.Background(),
			`INSERT INTO votes (report_id, account_id, kind, value, geohash_cell, created_at)
			 VALUES ($1, $2, 'content', 'dispute', $3, $4)`,
			reportID, voter, cell, now.Add(-30*time.Minute),
		); err != nil {
			t.Fatalf("seeding a dispute on report %d: %v", reportID, err)
		}
	}
}

// TestPersonPageRecentReports is V10 for the page: a live report carries the
// Phase 8 report link, a disputed one is listed with its line and its word,
// the finished ones are listed, and a report older than 30 days is absent.
//
// Amended 2026-11-23 (owner, Phase 9 check 1: "they should also open right?"):
// every row is a button that opens the report window, live and finished
// alike; a live row's report link is the window's Show on map address
// (data-map-href), and a finished row has none.
func TestPersonPageRecentReports(t *testing.T) {
	body, liveID, disputedID, _ := p911Setup(t)
	rows := p911RowPattern.FindAllString(body, -1)

	var live, finished int
	var sawLive, sawDisputed bool
	for _, row := range rows {
		if !strings.Contains(row, `<button type="button" class="person-report__body person-report__body--opens" aria-haspopup="dialog" data-report-id="`) {
			t.Errorf("a row does not open the report window: %s", row)
		}
		switch {
		case strings.Contains(row, "person-report--live"):
			live++
			if !strings.Contains(row, `data-live="true" data-map-href="/?report=`) || !strings.Contains(row, `data-comments-open="true"`) {
				t.Errorf("a live row lacks its report link for Show on map or its open comments: %s", row)
			}
			if strings.Contains(row, `data-map-href="/?report=`+strconv.FormatInt(liveID, 10)+`"`) {
				sawLive = true
				if !strings.Contains(row, "Not confirmed yet") || !strings.Contains(row, "Posted ") {
					t.Errorf("the live row lacks its status word or its time: %s", row)
				}
				// Review fix IN-T04, 2026-10-30: the hidden prefix names the
				// state, so the chip is skipped by a screen reader.
				if !strings.Contains(row, `<span class="visually-hidden">Not confirmed yet. </span>`) ||
					!strings.Contains(row, `person-chip--neutral" aria-hidden="true">Not confirmed yet<`) {
					t.Errorf("the not confirmed row must read its state once: hidden prefix, chip aria-hidden: %s", row)
				}
			}
			if strings.Contains(row, `data-map-href="/?report=`+strconv.FormatInt(disputedID, 10)+`"`) {
				sawDisputed = true
				// Amended 2026-10-30 by the review fix IN-T04: the chip now
				// carries aria-hidden, and so does the visible line, because
				// the hidden prefix already says Disputed, may not be true.
				if !strings.Contains(row, `<span class="person-report__disputed" aria-hidden="true">Disputed: may not be true</span>`) ||
					!strings.Contains(row, `person-chip--grey" aria-hidden="true">Disputed<`) ||
					!strings.Contains(row, `<span class="visually-hidden">Disputed, may not be true. </span>`) {
					t.Errorf("the disputed row must read its state once, with its line and its chip hidden from a screen reader: %s", row)
				}
			}
		case strings.Contains(row, "person-report--finished"):
			finished++
			if strings.Contains(row, "data-map-href") || !strings.Contains(row, `data-live="false"`) || !strings.Contains(row, `data-comments-open="false"`) {
				t.Errorf("a finished row offers Show on map or open comments: %s", row)
			}
		default:
			t.Errorf("a row is neither live nor finished: %s", row)
		}
	}
	if !sawLive || !sawDisputed {
		t.Errorf("live row listed = %v, disputed row listed = %v, want both", sawLive, sawDisputed)
	}
	if live != 2 {
		t.Errorf("live rows = %d, want 2", live)
	}
	// SeedPublicReporter files six finished reports; the 40 day old one is not
	// among the rows, so the list holds six finished rows and no more.
	if finished != 6 {
		t.Errorf("finished rows = %d, want 6 (the report from 40 days ago must be absent)", finished)
	}
	// Amended 2026-11-09 (quick 261109-n25, fewer words): the line under the title
	// is cut, a Distance cell starts empty, and a finished row's foot starts hidden.
	for _, want := range []string{"Recent reports", ">Report<", ">Status<", ">When<", ">Distance<"} {
		if !strings.Contains(body, want) {
			t.Errorf("the section lacks %q", want)
		}
	}
	for _, banned := range []string{"Reports from the last 30 days, newest first.", "person-reports__line", ">Unknown<"} {
		if strings.Contains(body, banned) {
			t.Errorf("the section still holds %q", banned)
		}
	}
	// Amended 2026-11-23 (quick 261123-p5w): a foot starts hidden exactly for a
	// row that does not open (it has no chevron); every row here opens.
	for _, row := range rows {
		plainRow := !strings.Contains(row, "person-report__body--opens")
		hiddenFoot := strings.Contains(row, `<span class="person-report__foot" hidden>`)
		if plainRow != hiddenFoot {
			t.Errorf("a row's foot starts hidden exactly for a row that does not open (plain %v, hidden %v): %s", plainRow, hiddenFoot, row)
		}
	}
	// The short counts line under every title (owner: "these many people
	// approved it and these many people disaaproved it. by again not making it
	// too wordy").
	counts := regexp.MustCompile(`<span class="person-report__counts">[A-Za-z/ ]+ · (Low|Medium|Critical) · [0-9]+\+? confirmed · [0-9]+\+? disputed</span>`)
	if got := len(counts.FindAllString(body, -1)); got != len(rows) || got == 0 {
		t.Errorf("%d rows carry the counts line, want every one of the %d rows", got, len(rows))
	}
	// The report window and what its comments need are on the page.
	for _, want := range []string{`id="report-window"`, `id="report-window-comments"`, `id="flag-dialog"`, `id="comment-delete-confirm"`, `id="comment-block-confirm"`, `/static/js/comments.js`, `/static/js/app.js`} {
		if !strings.Contains(body, want) {
			t.Errorf("the page lacks %q for the report window", want)
		}
	}
}

// TestPersonPageFewerWords pins quick 261109-n25 (owner decision 2026-11-09,
// fewer words) on the page and the JSON route: a New reporter reads "Not rated yet."
// alone (the shared trust sentence is untouched), the empty state keeps its
// heading and nothing else, and the line under Recent reports is gone.
// Amended 2026-12-02 (owner, quick 261202-sap): the Stars cell says No ratings
// on every profile without a shown value, so "Not rated yet." is gone.
func TestPersonPageFewerWords(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	own, _ := p907Person(t, srv, mailer, pool, "n25-own@example.com", "n25_own", false)
	viewer, _ := p907Person(t, srv, mailer, pool, "n25-viewer@example.com", "n25_viewer", false)
	p907Person(t, srv, mailer, pool, "n25-other@example.com", "n25_other", true)

	status, page, _ := p907Do(t, own, http.MethodGet, srv.URL+"/u/n25_own", "")
	if status != http.StatusOK {
		t.Fatalf("GET own /u/n25_own: status = %d, body %s", status, page)
	}
	// Amended 2026-12-01 (owner, quick 261201-jle): every profile is public, so
	// the private line is gone from your own page and from the JSON route.
	// Amended 2026-12-02 (owner, quick 261202-sap): the Stars cell is on every
	// profile and says No ratings here, so "Not rated yet." is not drawn.
	for _, want := range []string{
		`<p id="person-tag-sentence" class="person-tag-sentence" hidden></p>`,
		`<div id="person-stars" class="person-stars person-stars--none" role="group" aria-label="No ratings yet.">`,
		`<span class="person-stars__number" hidden></span> <span class="person-stars__word">No ratings</span>`,
		`<h3>No reports in the last 30 days</h3>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("your own page lacks %q", want)
		}
	}
	for _, banned := range []string{
		"Only you can see this page.", "person-state-line", "Turn on Let others follow me", "It needs", "Reports you post will show here.",
		"Reports from the last 30 days", "person-reports__line", "person-stars-from",
		"Not rated yet.",
	} {
		if strings.Contains(page, banned) {
			t.Errorf("your own page still holds %q", banned)
		}
	}
	empty := page[strings.Index(page, `id="person-reports-empty"`):]
	empty = empty[:strings.Index(empty, "</div>")]
	if strings.Contains(empty, "<p") {
		t.Errorf("the empty state holds a paragraph: %s", empty)
	}

	// The JSON route carries the same short lines, and the fields it always had.
	status, raw, _ := p907Do(t, own, http.MethodGet, srv.URL+"/api/people/n25_own", "")
	if status != http.StatusOK {
		t.Fatalf("GET /api/people/n25_own: status = %d, body %s", status, raw)
	}
	var wire map[string]any
	if err := json.Unmarshal([]byte(raw), &wire); err != nil {
		t.Fatalf("decoding the profile: %v: %s", err, raw)
	}
	// Amended 2026-12-02 (owner, quick 261202-sap): the JSON route feeds the page,
	// so a New reporter's tag_sentence is empty and stars_number stays empty.
	if _, ok := wire["state_line"]; ok || wire["tag_sentence"] != "" || wire["stars_number"] != "" {
		t.Errorf("JSON state_line %v, tag_sentence %q and stars_number %q, want no state_line and both empty", wire["state_line"], wire["tag_sentence"], wire["stars_number"])
	}
	for _, key := range []string{"stars_from_reports", "stars_from_ratings", "tag_sentence", "stars_label"} {
		if _, ok := wire[key]; !ok {
			t.Errorf("the JSON route lost the field %q", key)
		}
	}

	// Someone else's page with no reports: the heading alone, no sentence naming them.
	status, other, _ := p907Do(t, viewer, http.MethodGet, srv.URL+"/u/n25_other", "")
	if status != http.StatusOK {
		t.Fatalf("GET /u/n25_other: status = %d, body %s", status, other)
	}
	if !strings.Contains(other, `<h3>No reports in the last 30 days</h3>`) || strings.Contains(other, "Nothing from n25_other") {
		t.Errorf("another person's empty state must hold the heading alone")
	}
	// Quick 261202-sap: another person's page draws the same No ratings cell.
	if !strings.Contains(other, `aria-label="No ratings yet."`) || !strings.Contains(other, `<span class="person-stars__word">No ratings</span>`) || strings.Contains(other, "Not rated yet.") {
		t.Errorf("another person's page lacks the No ratings cell or still says Not rated yet.")
	}
}

// TestPersonPageFinishedRowsAreCoarse is T-09-40 and D-20 for the page: a
// finished row is not a link and holds no time of day; its coordinates are the
// precision 5 cell centre, never the stored point, and its When text is the
// word Ended and a date.
//
// Amended 2026-11-23 (owner, Phase 9 check 1: "they should also open right?"):
// a finished row is now a button that opens the report window, so it carries
// its id, its words and the chevron, with closed comments and no Show on map
// address. It still carries no link, no time and no exact point.
func TestPersonPageFinishedRowsAreCoarse(t *testing.T) {
	body, _, _, _ := p911Setup(t)
	storedLat, storedLon := 12.9716, 77.5946
	wantLat, wantLon, _ := service.CoarsePointAt(storedLat, storedLon, service.ProfileCoarsePrecision)
	if wantLat == storedLat || wantLon == storedLon {
		t.Fatalf("the coarse centre %v, %v equals the stored point: the test proves nothing", wantLat, wantLon)
	}

	latRe := regexp.MustCompile(`data-lat="([^"]+)" data-lon="([^"]+)" data-approx="([^"]+)"`)
	whenRe := regexp.MustCompile(`<span class="person-report__when">([^<]*)</span>`)
	dateRe := regexp.MustCompile(`^Ended [0-9]{1,2} [A-Z][a-z]+ [0-9]{4}$`)
	seen := 0
	for _, row := range p911RowPattern.FindAllString(body, -1) {
		if !strings.Contains(row, "person-report--finished") {
			continue
		}
		seen++
		for _, banned := range []string{"<a ", "href=", "tabindex", "data-map-href"} {
			if strings.Contains(row, banned) {
				t.Errorf("a finished row holds %q: %s", banned, row)
			}
		}
		for _, want := range []string{`data-report-id="`, "seeded history report", "app-icon--chevron-right", `data-comments-open="false"`} {
			if !strings.Contains(row, want) {
				t.Errorf("a finished row that opens lacks %q: %s", want, row)
			}
		}
		for _, banned := range []string{"12.9716", "77.5946"} {
			if strings.Contains(row, banned) {
				t.Errorf("a finished row holds the stored point %q: %s", banned, row)
			}
		}
		m := latRe.FindStringSubmatch(row)
		if m == nil {
			t.Fatalf("a finished row has no coordinates: %s", row)
		}
		lat, _ := strconv.ParseFloat(m[1], 64)
		lon, _ := strconv.ParseFloat(m[2], 64)
		if math.Abs(lat-wantLat) > 1e-9 || math.Abs(lon-wantLon) > 1e-9 || m[3] != "true" {
			t.Errorf("a finished row has %v, %v approx %s; want the cell centre %v, %v and true", lat, lon, m[3], wantLat, wantLon)
		}
		w := whenRe.FindStringSubmatch(row)
		if w == nil || !dateRe.MatchString(w[1]) {
			t.Errorf("a finished row's When text = %q, want Ended and a date with no time", w)
		}
		if strings.Contains(row, " ago") || regexp.MustCompile(`[0-9]:[0-9]{2}`).MatchString(row) || strings.Contains(row, "datetime") {
			t.Errorf("a finished row carries a relative time or a time of day: %s", row)
		}
		if !strings.Contains(row, "Ended.") {
			t.Errorf("a finished row's name must start with Ended.: %s", row)
		}
	}
	if seen == 0 {
		t.Fatal("no finished row was listed, so nothing was checked")
	}
}

// p908FailingPeople fails the one read the profile page starts with, so the
// page's server error state can be proved without breaking the database.
type p908FailingPeople struct{ service.PeopleQuerier }

func (p908FailingPeople) GetPersonByUsername(context.Context, sqlcgen.GetPersonByUsernameParams) (sqlcgen.GetPersonByUsernameRow, error) {
	return sqlcgen.GetPersonByUsernameRow{}, errors.New("p908: the read failed")
}

// TestPersonPageServerErrorIsAFramedState is review fix IN-T05 (2026-10-30,
// UI-SPEC Surface 6 and P9-C12): a profile read that fails answers 500 with the
// page frame and the state box "Couldn't load this profile", its line and a Try
// again link to the same address, never a bare text line. The box carries no
// profile, no stored text and no reader data, and the page stays no-store and
// noindex.
func TestPersonPageServerErrorIsAFramedState(t *testing.T) {
	tmpl, err := handlers.ParsePageTemplate()
	if err != nil {
		t.Fatalf("ParsePageTemplate: %v", err)
	}
	people := service.NewPeopleService(p908FailingPeople{})
	h := handlers.PersonPage(tmpl, people, nil, nil, handlers.PageConfig{AssetVersion: "test"})

	req := httptest.NewRequest(http.MethodGet, "/u/someone", nil)
	rc := chi.NewRouteContext()
	rc.URLParams.Add("username", "someone")
	ctx := context.WithValue(req.Context(), chi.RouteCtxKey, rc)
	ctx = account.WithAccount(ctx, account.Account{ID: 1, Email: "p908-failing@example.com"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req.WithContext(ctx))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("Content-Type = %q, want text/html", ct)
	}
	if rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("X-Robots-Tag") != "noindex" {
		t.Errorf("the error page must be no-store and noindex, got %q and %q", rec.Header().Get("Cache-Control"), rec.Header().Get("X-Robots-Tag"))
	}
	body := rec.Body.String()
	for _, want := range []string{
		`id="person-load-failed"`,
		"Couldn't load this profile",
		"Check your connection and try again.",
		`>Try again</a>`,
		`href="/u/someone"`,
		`app-topbar`,
		`name="robots" content="noindex"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the error page lacks %q", want)
		}
	}
	for _, banned := range []string{`id="person-header"`, `id="person-not-found"`, `data-username=`, `id="person-confirm"`, "internal server error"} {
		if strings.Contains(body, banned) {
			t.Errorf("the error page holds %q", banned)
		}
	}
}

// TestPersonPageCentred pins quick 261113-k9t (owner decision 2026-11-13, the
// centred profile). Amended 2026-11-13: it replaces TestPersonPageBand of quick
// 261108-fku and 261108-hm7, whose band wrapper, record wrapper and "the markup
// keeps the phone's reading order, the grid moves the parts" note are gone. The
// header now holds, as direct reading order, the letter, the username, the name,
// the action row, the counts row (the stars, Followers, Following, the reporter
// cell), the details line, then the state line on your own page or Your rating
// on someone else's, then the action error line, and nothing else. Amended
// 2026-12-02 (owner, quick 261202-sap): the stars cell is on every profile,
// first in the counts row, so both reading orders require it. Amended 2026-12-02
// (owner, quick 261202-nyr): no Your rating on profile pages; rating only in the
// star box after Mark resolved.
func TestPersonPageCentred(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	viewer, _ := p907Person(t, srv, mailer, pool, "ctr-viewer@example.com", "ctr_viewer", false)
	owner, _ := p907Reporter(t, srv, mailer, pool, "ctr-owner@example.com", "ctr_owner")

	header := func(body string) string {
		open := strings.Index(body, `<header id="person-header"`)
		if open < 0 {
			t.Fatalf("the page has no header block")
		}
		end := strings.Index(body[open:], "</header>")
		if end < 0 {
			t.Fatalf("the page header is never closed")
		}
		return body[open : open+end]
	}
	inOrder := func(label, block string, ids ...string) {
		t.Helper()
		last := -1
		for _, id := range ids {
			at := strings.Index(block, id)
			if at < 0 || at < last {
				t.Errorf("%s: %s is missing or out of the reading order", label, id)
			}
			last = at
		}
	}

	status, other, _ := p907Do(t, viewer, http.MethodGet, srv.URL+"/u/ctr_owner", "")
	if status != http.StatusOK {
		t.Fatalf("GET /u/ctr_owner: status = %d, body %s", status, other)
	}
	block := header(other)
	// Amended 2026-11-13 by quick 261113-t4y (owner decision 2026-11-13, the compact
	// profile): the counts group comes first, then the tag line, the details line and
	// the action row, so the reading order is the drawing order.
	inOrder("someone else's page", block,
		`id="person-disc"`, `<h1 id="person-username"`, `id="person-stats"`, `id="person-stars"`, `id="person-followers-button"`,
		`id="person-following-button"`, `id="person-more-menu"`, `id="person-tag"`, `id="person-tag-sentence"`,
		`class="person-facts"`, `id="person-member-since"`, `id="person-actions"`, `id="person-follow"`,
		`id="person-action-error"`)
	// Amended 2026-12-02 (quick 261202-pst): More and its menu sit beside the
	// counts group, and the laptop Back comes before the header.
	if b, h := strings.Index(other, `id="person-back"`), strings.Index(other, `id="person-header"`); b < 0 || b > h {
		t.Errorf("someone else's page has no Back before the header")
	}
	if strings.Contains(other, `id="person-state-line"`) {
		t.Errorf("someone else's page draws the state line")
	}
	// The counts row holds the cells in order: the stars group, Followers,
	// Following, the reporter cell. Amended 2026-12-02 (owner, quick 261202-sap):
	// the stars group is always there and always first.
	statsAt := strings.Index(block, `id="person-stats"`)
	tagLineAt := strings.Index(block, `id="person-tag-line"`)
	if statsAt < 0 || tagLineAt < statsAt {
		t.Fatalf("someone else's page: the counts row or the tag line is missing")
	}
	stats := block[statsAt:tagLineAt]
	last := -1
	for _, id := range []string{`id="person-stars"`, `id="person-followers-button"`, `id="person-following-button"`} {
		at := strings.Index(stats, id)
		if at < 0 || at < last {
			t.Errorf("someone else's page: the counts row lacks %s or has it out of order", id)
		}
		last = at
	}
	if at := strings.Index(stats, `id="person-stars"`); at < 0 || at > strings.Index(stats, `id="person-followers-button"`) {
		t.Errorf("someone else's page: the stars group is missing or not the first cell of the counts row")
	}
	for _, id := range []string{"person-band", "person-record"} {
		if strings.Contains(other, `id="`+id+`"`) {
			t.Errorf("the page still draws %s", id)
		}
	}

	status, own, _ := p907Do(t, owner, http.MethodGet, srv.URL+"/u/ctr_owner", "")
	if status != http.StatusOK {
		t.Fatalf("GET own /u/ctr_owner: status = %d, body %s", status, own)
	}
	block = header(own)
	// Your own page: the edit panel sits right after the name, and a public profile
	// draws no state line.
	inOrder("your own page", block,
		`id="person-disc"`, `<h1 id="person-username"`, `id="person-name"`, `id="person-edit-panel"`,
		`id="person-stats"`, `id="person-stars"`, `id="person-followers-button"`, `id="person-following-button"`,
		`id="person-more-menu"`, `id="person-edit-item"`,
		`id="person-tag"`, `id="person-tag-sentence"`, `class="person-facts"`,
		`id="person-member-since"`, `id="person-action-error"`)
	if strings.Contains(own, `id="person-state-line"`) {
		t.Errorf("a public profile draws the state line, want none")
	}
	// Quick 261202-pst: your own profile is a main tab, so no Back.
	// Amended 2026-12-09 (quick 261209-m8f, owner: "yes", Edit profile moves into
	// More on your own page): it draws More now, holding Edit profile, and no
	// action row.
	if strings.Contains(own, `id="person-back"`) {
		t.Errorf("your own page draws a Back")
	}
	if strings.Contains(own, `id="person-actions"`) {
		t.Errorf("your own page draws an action row")
	}
	if strings.Contains(block, `id="person-rating"`) {
		t.Errorf("your own page draws the rating box")
	}
}

// TestPersonPageFinishedRowOlderThanTheCommentsRead pins the review fix of quick
// 261123-p5w (2026-11-23). A profile lists finished reports for 30 days
// (ProfileReportsWindow) while the comments read serves a finished report for 7
// (HistoryWindow, the Focus rule the timeline and Share follow). A finished row
// that ended 13 days ago still opens the report window, and its comments read
// answers 404, which the window (person-reports.js, gone_as_closed) shows as
// "Comments are closed" instead of an empty column. A row that ended 4 days ago
// reads its comments, closed.
//
// Amended 2026-11-24 (owner, quick 261124-f3c: "yes for the comments"): the
// comments read now serves a finished report for as long as its reporter's
// profile lists it for the viewer, so the row that ended 13 days ago reads its
// comments too, closed (200 with comments_open false), like the 4 day one.
// gone_as_closed stays in the window for a report that leaves the profile
// while the window is open.
func TestPersonPageFinishedRowOlderThanTheCommentsRead(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	viewer, _ := p907Person(t, srv, mailer, pool, "p5w-viewer@example.com", "p5w_viewer", false)
	now := time.Now().UTC()
	testutil.SeedPublicReporter(t, pool, "p5w-owner@example.com", "p5w_owner", "sess-p5w-owner", now)
	oldID := testutil.SeedHistoryReport(t, pool, "sess-p5w-owner", "low", "flood", now.Add(-13*24*time.Hour))
	recentID := testutil.SeedHistoryReport(t, pool, "sess-p5w-owner", "low", "flood", now.Add(-4*24*time.Hour))

	status, body, _ := p907Do(t, viewer, http.MethodGet, srv.URL+"/u/p5w_owner", "")
	if status != http.StatusOK {
		t.Fatalf("GET /u/p5w_owner: status = %d, want 200", status)
	}
	for _, id := range []int64{oldID, recentID} {
		var row string
		for _, r := range p911RowPattern.FindAllString(body, -1) {
			if strings.Contains(r, `data-report-id="`+strconv.FormatInt(id, 10)+`"`) {
				row = r
			}
		}
		if row == "" {
			t.Fatalf("the finished report %d is not listed as a row that opens:\n%s", id, body)
		}
		if !strings.Contains(row, "person-report__body--opens") || !strings.Contains(row, `data-comments-open="false"`) {
			t.Errorf("the finished row %d does not open with closed comments: %s", id, row)
		}
	}

	for _, c := range []struct {
		id    int64
		label string
	}{{oldID, "13 days ago"}, {recentID, "4 days ago"}} {
		status, raw, _ := p907Do(t, viewer, http.MethodGet, srv.URL+"/api/reports/"+strconv.FormatInt(c.id, 10)+"/comments", "")
		if status != http.StatusOK {
			t.Fatalf("comments of a report that ended %s: status = %d, want 200: %s", c.label, status, raw)
		}
		var list struct {
			CommentsOpen *bool `json:"comments_open"`
		}
		if err := json.Unmarshal([]byte(raw), &list); err != nil || list.CommentsOpen == nil || *list.CommentsOpen {
			t.Errorf("comments of a report that ended %s: comments_open = %v (err %v), want false", c.label, list.CommentsOpen, err)
		}
	}
}

// TestPersonPageNoYourRating pins quick 261202-nyr (owner 2026-12-02: "no need
// to keep the star rating on pages"): no Your rating on profile pages; rating
// only in the star box after Mark resolved. A reader the server lets rate (a
// confirm on one of the reporter's reports) still reads may_rate true from the
// JSON route, which keeps the field, yet the profile page draws no rating box,
// no Your rating and no star control script or sheet. The Stars cell stays.
func TestPersonPageNoYourRating(t *testing.T) {
	srv, mailer, pool := newE2EServerWith(t, func(d *api.Deps, _ *sqlcgen.Queries) {
		d.RateLimits.PeopleRead = e2eGenerousBucket
		d.RateLimits.PeopleAction = e2eGenerousBucket
		d.RateLimits.Rate = e2eGenerousBucket
	})
	reporter, _ := p907Reporter(t, srv, mailer, pool, "nyr-reporter@example.com", "nyr.reporter")
	report := testutil.SeedHistoryReport(t, pool, "sess-nyr.reporter", "low", "flood", time.Now().UTC().Add(time.Hour))
	rater := newVerifiedClient(t, srv, mailer, "nyr-rater@example.com")
	if status, raw, err := p07PostVoteRaw(rater, srv.URL, report, "confirm", p07ReportLat, p07ReportLon); err != nil || status != http.StatusOK {
		t.Fatalf("the rater's confirm: status %d, err %v, body %s", status, err, raw)
	}
	if may, yours := p914rProfile(t, rater, srv, "nyr.reporter"); !may || yours != 0 {
		t.Fatalf("the JSON route: may_rate %v your_rating %d, want true and 0", may, yours)
	}
	if status, raw := p914rRate(t, rater, srv, "nyr.reporter", `{"stars":4}`); status != http.StatusNoContent {
		t.Fatalf("rating 4: status %d, body %s", status, raw)
	}
	if may, yours := p914rProfile(t, rater, srv, "nyr.reporter"); !may || yours != 4 {
		t.Fatalf("the JSON route after rating: may_rate %v your_rating %d, want true and 4", may, yours)
	}

	for _, c := range []struct {
		label  string
		client *http.Client
	}{{"a reader who may rate", rater}, {"the reporter's own page", reporter}} {
		status, body, _ := p907Do(t, c.client, http.MethodGet, srv.URL+"/u/nyr.reporter", "")
		if status != http.StatusOK {
			t.Fatalf("%s: GET /u/nyr.reporter: status = %d, body %s", c.label, status, body)
		}
		for _, gone := range []string{`id="person-rating"`, "Your rating", "data-your-rating", "/static/js/stars.js", "/static/css/stars.css", "stars-control"} {
			if strings.Contains(body, gone) {
				t.Errorf("%s: the profile page still holds %q", c.label, gone)
			}
		}
		if !strings.Contains(body, `id="person-stars"`) {
			t.Errorf("%s: the Stars cell is gone, want it kept", c.label)
		}
	}
}
