// activity_e2e_test.go — 02-07: the Activity page's real trust state
// (Task 2) and its Reopen control (Task 3), driven against the real
// api.NewRouter over a real Postgres. Reuses reports_e2e_test.go's
// newE2EServer (already wires deps.Votes) and auth_e2e_test.go's/
// votes_e2e_test.go's session/report/vote helpers (newVerifiedClient,
// submitReport, submitReportGetID, postVote, decodeVoteResponse,
// floodReportBody) rather than standing up a second harness.
package handlers_test

import (
	"context"
	"encoding/json"
	"html"
	"io"
	"net/http"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pinalert/internal/api"
	sqlcgen "pinalert/internal/store/sqlc"
)

// getProfile GETs /profile using client and returns the raw body, failing
// the test on anything but 200.
func getProfile(t *testing.T, client *http.Client, baseURL string) string {
	t.Helper()
	resp, err := client.Get(baseURL + "/profile")
	if err != nil {
		t.Fatalf("GET /profile: %v", err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading /profile body: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /profile status = %d, want 200: %s", resp.StatusCode, b)
	}
	return string(b)
}

// expireReport sets reportID's expires_at to an hour in the past, directly
// against the pool. Applied only AFTER a report has already been resolved
// through the real vote route — CastVote's own expiry rejection (02-03a
// step 4) would refuse the resolve outright if the report were seeded
// expired from the start, so the order (resolve, then expire) is
// load-bearing here, not incidental.
func expireReport(t *testing.T, pool *pgxpool.Pool, reportID int64) {
	t.Helper()
	if _, err := pool.Exec(context.Background(),
		`UPDATE reports SET expires_at = $1 WHERE id = $2`,
		time.Now().Add(-1*time.Hour), reportID,
	); err != nil {
		t.Fatalf("expiring report %d: %v", reportID, err)
	}
}

// vufLoc is the point every report of these tests is posted at and voted from.
var vufLoc = map[string]any{"latitude": 12.9716, "longitude": 77.5946}

// vufVotedReport has poster post body and voter confirm it from vufLoc, and
// returns the report id and the trust the confirm response carried.
//
// Amended 2026-11-17 (quick 261117-vuf, owner on the 7.1 UAT): Posted left My
// activity (your posts are on your profile), so the page lists only the
// reports the account confirmed or disputed. The tests that read a card's
// server state now read the voter's card of someone else's report.
func vufVotedReport(t *testing.T, srvURL string, poster, voter *http.Client, body map[string]any) (int64, map[string]any) {
	t.Helper()
	id := submitReportGetID(t, poster, srvURL, body)
	return id, p15VoteTrust(t, postVote(t, voter, srvURL, id, "confirm", vufLoc))
}

// --- Task 2: the Activity page's real trust state ---

// TestProfileShowsResolvedStateForAResolvedReport proves the Activity
// page's visibility comes from the same service.Resolve every other read
// path calls: a report its reporter resolved renders the retracted state
// class and the resolved reason on the card of the account that confirmed it.
func TestProfileShowsResolvedStateForAResolvedReport(t *testing.T) {
	srv, mailer, _ := newE2EServer(t)
	poster := newVerifiedClient(t, srv, mailer, "activity-resolved-poster@example.com")
	client := newVerifiedClient(t, srv, mailer, "activity-resolved@example.com")

	reportID, _ := vufVotedReport(t, srv.URL, poster, client, floodReportBody(12.9716, 77.5946))
	resp := postVote(t, poster, srv.URL, reportID, "resolve", vufLoc)
	visibility, _ := decodeVoteResponse(t, resp)
	if visibility != "retracted" {
		t.Fatalf("resolve response visibility = %q, want %q", visibility, "retracted")
	}

	// Honest limit of this test's claim: GET /profile returns the
	// server-rendered HTML only. The "Resolved" chip text itself is built
	// by activity.js/visibility.js client-side from these attributes, which
	// a Go HTTP test cannot execute.
	row := p15ProfileRow(t, getProfile(t, client, srv.URL), reportID)
	if !strings.Contains(row, "vis-retracted") {
		t.Errorf("the card does not carry the vis-retracted state class for the resolved report: %s", row)
	}
	if !strings.Contains(row, `data-visibility="retracted"`) {
		t.Errorf("the card does not carry data-visibility=\"retracted\" for the resolved report: %s", row)
	}
	if !strings.Contains(row, `data-visibility-reason="resolved"`) {
		t.Errorf("the card does not carry data-visibility-reason=\"resolved\" for the resolved report: %s", row)
	}
}

// TestProfileShowsLiveReportsWithoutARetractedMarker proves the marker is
// a real signal, not a constant rendered on every row: an unresolved
// report's card carries a non-retracted state.
func TestProfileShowsLiveReportsWithoutARetractedMarker(t *testing.T) {
	srv, mailer, _ := newE2EServer(t)
	poster := newVerifiedClient(t, srv, mailer, "activity-live-poster@example.com")
	client := newVerifiedClient(t, srv, mailer, "activity-live@example.com")

	reportID, _ := vufVotedReport(t, srv.URL, poster, client, floodReportBody(12.9716, 77.5946))

	row := p15ProfileRow(t, getProfile(t, client, srv.URL), reportID)
	if strings.Contains(row, "vis-retracted") {
		t.Errorf("the card carries vis-retracted for a report nobody resolved: %s", row)
	}
	if v := p15Attr(t, row, "data-visibility"); v != "provisional" && v != "live" {
		t.Errorf("the card's data-visibility = %q, want provisional or live for an open report", v)
	}
}

// TestProfileNoLongerListsOwnPosts replaces TestProfileStillListsEveryReportTheAccountFiled.
// Amended 2026-11-17 (quick 261117-vuf, owner: "You'll see the post twice,
// right?"): the account's own posts, live or resolved, are on its profile and
// no longer on My activity. The page has no Posted part, ?part=posted lands on
// the list, and no card offers the poster's Reopen.
func TestProfileNoLongerListsOwnPosts(t *testing.T) {
	srv, mailer, _ := newE2EServer(t)
	client := newVerifiedClient(t, srv, mailer, "activity-multi@example.com")

	submitReport(t, client, srv, "flood", "still-live report")
	resolvedID := submitReportGetID(t, client, srv.URL, floodReportBody(13.05, 77.65))
	postVote(t, client, srv.URL, resolvedID, "resolve", map[string]any{"latitude": 13.05, "longitude": 77.65}).Body.Close()

	for _, query := range []string{"", "part=posted", "tab=posts"} {
		body := getProfileQuery(t, client, srv.URL, query)
		for _, gone := range []string{
			"still-live report", "Water rising near the bridge",
			`data-report-id="` + strconv.FormatInt(resolvedID, 10) + `"`,
			"activity-part--posted", `id="part-posted"`, "Posted by you", "Your reporter record",
			"data-can-reopen", "data-undos-used",
		} {
			if strings.Contains(body, gone) {
				t.Errorf("/profile?%s still holds %q; own posts left My activity", query, gone)
			}
		}
		if !strings.Contains(body, `data-part=""`) {
			t.Errorf("/profile?%s does not land on the list", query)
		}
	}
}

// TestProfileNoLongerPromisesVotingHistory proves the removed placeholder
// sentence ("...once voting launches.") is absent from the rendered page.
func TestProfileNoLongerPromisesVotingHistory(t *testing.T) {
	srv, mailer, _ := newE2EServer(t)
	client := newVerifiedClient(t, srv, mailer, "activity-placeholder@example.com")

	body := getProfile(t, client, srv.URL)
	if strings.Contains(body, "once voting launches") {
		t.Errorf("/profile still contains the now-false voting-history placeholder sentence: %s", body)
	}
}

// --- Task 3: Reopen ---

// TestProfileReopenIsInstantForTheReporter (D-16 amended 2026-09-15): a
// SINGLE reopen POST from the reporter, with no second account and no
// threshold met, lifts the retraction. See 02-CONTEXT.md D-16's amendment
// history: a reader who finds an older document describing a no-carve-out
// reading must not "restore" a threshold here; that reading was reversed by
// the user on 2026-09-15 and is locked.
//
// Amended 2026-11-17 (quick 261117-vuf): the poster's Reopen left My activity
// with Posted (the report's own page keeps it), so this test now reads the
// result on the card of the account that confirmed the report, which is
// retracted after the resolve and no longer after the single reopen, and never
// carries a Reopen hook.
func TestProfileReopenIsInstantForTheReporter(t *testing.T) {
	srv, mailer, _ := newE2EServer(t)
	poster := newVerifiedClient(t, srv, mailer, "activity-reopen-instant@example.com")
	voter := newVerifiedClient(t, srv, mailer, "activity-reopen-voter@example.com")

	reportID, _ := vufVotedReport(t, srv.URL, poster, voter, floodReportBody(12.9716, 77.5946))
	postVote(t, poster, srv.URL, reportID, "resolve", vufLoc).Body.Close()

	before := p15ProfileRow(t, getProfile(t, voter, srv.URL), reportID)
	if !strings.Contains(before, "vis-retracted") {
		t.Fatalf("the voter's card is not retracted after the resolve: %s", before)
	}

	resp := postVote(t, poster, srv.URL, reportID, "reopen", vufLoc)
	visibility, _ := decodeVoteResponse(t, resp)
	if visibility == "retracted" {
		t.Fatalf("after the reporter's single reopen POST: visibility = %q, want it to no longer "+
			"be retracted; no second account voted and no threshold was met (D-16 amended 2026-09-15)",
			visibility)
	}

	after := p15ProfileRow(t, getProfile(t, voter, srv.URL), reportID)
	if strings.Contains(after, "vis-retracted") {
		t.Errorf("the voter's card is still retracted after the reporter reopened it: %s", after)
	}
	for _, body := range []string{getProfile(t, poster, srv.URL), getProfile(t, voter, srv.URL)} {
		if strings.Contains(body, "data-can-reopen") {
			t.Errorf("/profile carries a Reopen hook; it left with Posted")
		}
	}
}

// --- Plan 03-15: the trust object, the expired flag and the severity word ---

// p15IdentifierKey matches any JSON key that could name an identifier.
// The Activity trust attribute must carry none (T-03-04).
var p15IdentifierKey = regexp.MustCompile("(?i)cell|account|session|email|voter")

// p15ProfileRow returns the markup of the li that carries reportID, from its
// opening tag to the closing tag, failing the test when the row is absent.
func p15ProfileRow(t *testing.T, body string, reportID int64) string {
	t.Helper()
	marker := `data-report-id="` + strconv.FormatInt(reportID, 10) + `"`
	idx := strings.Index(body, marker)
	if idx == -1 {
		t.Fatalf("/profile has no row for report %d: %s", reportID, body)
	}
	start := strings.LastIndex(body[:idx], "<li ")
	if start == -1 {
		t.Fatalf("no <li before %s", marker)
	}
	end := strings.Index(body[idx:], "</li>")
	if end == -1 {
		t.Fatalf("no </li> after %s", marker)
	}
	return body[start : idx+end+len("</li>")]
}

// p15Attr returns the unescaped value of the first attribute called name in
// row, failing the test when it is absent.
func p15Attr(t *testing.T, row, name string) string {
	t.Helper()
	re := regexp.MustCompile(`\s` + regexp.QuoteMeta(name) + `="([^"]*)"`)
	m := re.FindStringSubmatch(row)
	if m == nil {
		t.Fatalf("row has no %s attribute: %s", name, row)
	}
	return html.UnescapeString(m[1])
}

// p15HasAttr reports whether row carries an attribute called name.
func p15HasAttr(row, name string) bool {
	return regexp.MustCompile(`\s` + regexp.QuoteMeta(name) + `(=|\s|>)`).MatchString(row)
}

// p15ClassTokens returns the class tokens of the row's li element.
func p15ClassTokens(t *testing.T, row string) []string {
	t.Helper()
	return strings.Fields(p15Attr(t, row, "class"))
}

// p15ProfileTrust decodes the row's data-trust attribute.
func p15ProfileTrust(t *testing.T, row string) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal([]byte(p15Attr(t, row, "data-trust")), &out); err != nil {
		t.Fatalf("data-trust is not a JSON object: %v", err)
	}
	return out
}

// p15VoteTrust decodes the trust object of a successful vote response.
func p15VoteTrust(t *testing.T, resp *http.Response) map[string]any {
	t.Helper()
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("vote status = %d, want 200: %s", resp.StatusCode, b)
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("decoding vote response: %v", err)
	}
	trust, ok := out["trust"].(map[string]any)
	if !ok {
		t.Fatalf("vote response has no trust object: %s", b)
	}
	return trust
}

// p15WalkKeys calls visit with every object key at any depth in v.
func p15WalkKeys(v any, visit func(key string)) {
	switch x := v.(type) {
	case map[string]any:
		for k, child := range x {
			visit(k)
			p15WalkKeys(child, visit)
		}
	case []any:
		for _, child := range x {
			p15WalkKeys(child, visit)
		}
	}
}

// TestProfileRowsCarryTrustJSON proves D-20 and V-33: the Activity row's
// data-trust is the same object the vote response carries, before and after
// a Reopen, and holds no identifier (T-03-04).
func TestProfileRowsCarryTrustJSON(t *testing.T) {
	srv, mailer, _ := newE2EServer(t)
	reporterEmail := "activity-p15-reporter@example.com"
	confirmerEmail := "activity-p15-confirmer@example.com"
	reporter := newVerifiedClient(t, srv, mailer, reporterEmail)
	confirmer := newVerifiedClient(t, srv, mailer, confirmerEmail)

	loc := map[string]any{"latitude": 12.9716, "longitude": 77.5946}
	reportID := submitReportGetID(t, reporter, srv.URL, floodReportBody(12.9716, 77.5946))
	voteTrust := p15VoteTrust(t, postVote(t, confirmer, srv.URL, reportID, "confirm", loc))

	// Amended 2026-11-17 (quick 261117-vuf): the card is the confirmer's, since
	// the reporter's own post is no longer listed on My activity.
	row := p15ProfileRow(t, getProfile(t, confirmer, srv.URL), reportID)
	rowTrust := p15ProfileTrust(t, row)
	if !reflect.DeepEqual(rowTrust, voteTrust) {
		t.Fatalf("Activity data-trust differs from the vote response trust:\nrow  = %v\nvote = %v", rowTrust, voteTrust)
	}
	if rowTrust["confirmed_places"] != float64(1) || rowTrust["confirmed_text"] != "1" || rowTrust["disputed_places"] != float64(0) {
		t.Errorf("unexpected counters in data-trust: %v", rowTrust)
	}
	p15WalkKeys(rowTrust, func(key string) {
		if p15IdentifierKey.MatchString(key) {
			t.Errorf("data-trust carries an identifier-like key %q", key)
		}
	})
	raw := p15Attr(t, row, "data-trust")
	for _, forbidden := range []string{"@", reporterEmail, confirmerEmail} {
		if strings.Contains(raw, forbidden) {
			t.Errorf("data-trust contains %q: %s", forbidden, raw)
		}
	}

	// R-08: the page refresh and the Reopen response agree.
	resolveResp := postVote(t, reporter, srv.URL, reportID, "resolve", loc)
	if resolveResp.StatusCode != http.StatusOK {
		t.Fatalf("resolve status = %d, want 200", resolveResp.StatusCode)
	}
	resolveResp.Body.Close()
	reopenTrust := p15VoteTrust(t, postVote(t, reporter, srv.URL, reportID, "reopen", loc))
	reloaded := p15ProfileTrust(t, p15ProfileRow(t, getProfile(t, confirmer, srv.URL), reportID))
	if !reflect.DeepEqual(reloaded, reopenTrust) {
		t.Fatalf("reloaded data-trust differs from the Reopen response trust:\nrow    = %v\nreopen = %v", reloaded, reopenTrust)
	}
	if reloaded["confirmed_places"] != float64(1) {
		t.Errorf("confirmed_places after reopen = %v, want 1", reloaded["confirmed_places"])
	}
}

// TestProfileMarksExpiredReports proves A44 and R-08: the server decides
// expiry, writes the flag and the first paint row class, and sends no still
// current word for an expired or Retracted report.
//
// Amended 2026-11-17 (quick 261117-vuf): the three reports are another
// account's, confirmed by this one, since own posts are no longer listed.
func TestProfileMarksExpiredReports(t *testing.T) {
	srv, mailer, pool := newE2EServer(t)
	poster := newVerifiedClient(t, srv, mailer, "activity-p15-expired-poster@example.com")
	client := newVerifiedClient(t, srv, mailer, "activity-p15-expired@example.com")
	loc := vufLoc

	freshID, _ := vufVotedReport(t, srv.URL, poster, client, floodReportBody(12.9716, 77.5946))
	expiredID, _ := vufVotedReport(t, srv.URL, poster, client, floodReportBody(12.9716, 77.5946))
	resolvedID, _ := vufVotedReport(t, srv.URL, poster, client, floodReportBody(12.9716, 77.5946))
	resolveResp := postVote(t, poster, srv.URL, resolvedID, "resolve", loc)
	if resolveResp.StatusCode != http.StatusOK {
		t.Fatalf("resolve status = %d, want 200", resolveResp.StatusCode)
	}
	resolveResp.Body.Close()
	expireReport(t, pool, expiredID)
	expireReport(t, pool, resolvedID)

	body := getProfile(t, client, srv.URL)
	hasToken := func(tokens []string, want string) bool {
		for _, tok := range tokens {
			if tok == want {
				return true
			}
		}
		return false
	}
	noStillCurrent := func(name string, trust map[string]any) {
		if cur, ok := trust["currency"].(map[string]any); ok && cur["label"] != "" {
			t.Errorf("%s: currency label = %v, want empty", name, cur["label"])
		}
	}
	const expiryLine = "Expired, so it can no longer be confirmed."

	expiredRow := p15ProfileRow(t, body, expiredID)
	tokens := p15ClassTokens(t, expiredRow)
	if got := p15Attr(t, expiredRow, "data-expired"); got != "true" {
		t.Errorf("unresolved expired row: data-expired = %q, want true", got)
	}
	if !hasToken(tokens, "vis-expired") || hasToken(tokens, "vis-retracted") {
		t.Errorf("unresolved expired row class tokens = %v, want vis-expired and no vis-retracted", tokens)
	}
	if got := p15Attr(t, expiredRow, "data-visibility"); got != "provisional" {
		t.Errorf("unresolved expired row: data-visibility = %q, want provisional", got)
	}
	if p15HasAttr(expiredRow, "data-can-reopen") {
		t.Errorf("unresolved expired row carries data-can-reopen")
	}
	expiredTrust := p15ProfileTrust(t, expiredRow)
	if expiredTrust["lead_sentence"] != expiryLine {
		t.Errorf("unresolved expired row lead_sentence = %q", expiredTrust["lead_sentence"])
	}
	noStillCurrent("unresolved expired row", expiredTrust)

	resolvedRow := p15ProfileRow(t, body, resolvedID)
	tokens = p15ClassTokens(t, resolvedRow)
	if got := p15Attr(t, resolvedRow, "data-expired"); got != "true" {
		t.Errorf("resolved expired row: data-expired = %q, want true", got)
	}
	if !hasToken(tokens, "vis-retracted") || hasToken(tokens, "vis-expired") {
		t.Errorf("resolved expired row class tokens = %v, want vis-retracted and no vis-expired", tokens)
	}
	if p15HasAttr(resolvedRow, "data-can-reopen") {
		t.Errorf("resolved expired row carries data-can-reopen")
	}
	resolvedTrust := p15ProfileTrust(t, resolvedRow)
	if resolvedTrust["lead_sentence"] != "" {
		t.Errorf("resolved expired row lead_sentence = %q, want empty", resolvedTrust["lead_sentence"])
	}
	noStillCurrent("resolved expired row", resolvedTrust)

	freshRow := p15ProfileRow(t, body, freshID)
	tokens = p15ClassTokens(t, freshRow)
	if got := p15Attr(t, freshRow, "data-expired"); got != "false" {
		t.Errorf("fresh row: data-expired = %q, want false", got)
	}
	if hasToken(tokens, "vis-expired") || hasToken(tokens, "vis-retracted") {
		t.Errorf("fresh row class tokens = %v, want neither vis-expired nor vis-retracted", tokens)
	}
	if p15ProfileTrust(t, freshRow)["lead_sentence"] == expiryLine {
		t.Errorf("fresh row carries the expiry lead sentence")
	}
}

// TestProfileRendersSeverityLabel proves A26 and A58: every card carries the
// server written severity word.
//
// Departure (quick task 261013-wm5, A26 and A58): the picture's card moves the
// severity word from the start of the body into the chip on the right. The body
// now starts with the tag and then the title, and the chip's severity span holds
// the word. The sev class check is kept.
//
// Amended 2026-11-17 (quick 261117-vuf): the cards are this account's confirms
// of another account's reports, since own posts are no longer listed.
func TestProfileRendersSeverityLabel(t *testing.T) {
	srv, mailer, _ := newE2EServer(t)
	poster := newVerifiedClient(t, srv, mailer, "activity-p15-severity-poster@example.com")
	client := newVerifiedClient(t, srv, mailer, "activity-p15-severity@example.com")

	cases := []struct{ level, word string }{
		{"low", "Low"},
		{"medium", "Medium"},
		{"critical", "Critical"},
	}
	ids := make([]int64, len(cases))
	for i, c := range cases {
		body := floodReportBody(12.9716, 77.5946)
		body["severity"] = c.level
		ids[i], _ = vufVotedReport(t, srv.URL, poster, client, body)
	}

	page := getProfile(t, client, srv.URL)
	for i, c := range cases {
		row := p15ProfileRow(t, page, ids[i])
		// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-18 to
		// D-21): the Report cell starts with the title, and the severity word is
		// kept as a visually hidden word in the Status cell next to the chip
		// (the tint alone must not carry the severity). The Phase 3.1 and Phase 4
		// hands-on tests are walked on this layout after Phase 3.4 is built.
		start := regexp.MustCompile(`<div class="activity-card__report">\s*<p class="report-row__title">`)
		if !start.MatchString(row) {
			t.Errorf("%s row does not start its Report cell with the title: %s", c.level, row)
		}
		severity := regexp.MustCompile(`<span class="visually-hidden">` + c.word + ` severity\. </span><span class="activity-chip"`)
		if !severity.MatchString(row) {
			t.Errorf("%s row's Status cell does not hold the severity word %q: %s", c.level, c.word, row)
		}
		hasSev := false
		for _, tok := range p15ClassTokens(t, row) {
			if tok == "sev-"+c.level {
				hasSev = true
			}
		}
		if !hasSev {
			t.Errorf("%s row lost its sev-%s class", c.level, c.level)
		}
	}
}

// --- Quick task 261013-wm5: the reports the account voted on ---

// TestProfileListsReportsTheAccountVotedOn proves My votes and My disputes read
// the account's own votes: account A confirmed one of B's reports and disputed
// another, and each of A's cards carries exactly the trust the vote response
// sent, no identifier, and no Reopen hook. A third account's vote on a third
// report never reaches A's page.
func TestProfileListsReportsTheAccountVotedOn(t *testing.T) {
	srv, mailer, _ := newE2EServer(t)
	aEmail := "activity-wm5-voter-a@example.com"
	bEmail := "activity-wm5-poster-b@example.com"
	a := newVerifiedClient(t, srv, mailer, aEmail)
	b := newVerifiedClient(t, srv, mailer, bEmail)
	c := newVerifiedClient(t, srv, mailer, "activity-wm5-third-c@example.com")

	loc := map[string]any{"latitude": 12.9716, "longitude": 77.5946}
	confirmedID := submitReportGetID(t, b, srv.URL, floodReportBody(12.9716, 77.5946))
	disputedID := submitReportGetID(t, b, srv.URL, floodReportBody(12.9716, 77.5946))
	thirdID := submitReportGetID(t, b, srv.URL, floodReportBody(12.9716, 77.5946))

	confirmTrust := p15VoteTrust(t, postVote(t, a, srv.URL, confirmedID, "confirm", loc))
	disputeTrust := p15VoteTrust(t, postVote(t, a, srv.URL, disputedID, "dispute", loc))
	p15VoteTrust(t, postVote(t, c, srv.URL, thirdID, "confirm", loc))

	resp, err := a.Get(srv.URL + "/profile")
	if err != nil {
		t.Fatalf("GET /profile: %v", err)
	}
	defer resp.Body.Close()
	if got := resp.Header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("/profile Cache-Control = %q, want no-store", got)
	}
	raw, _ := io.ReadAll(resp.Body)
	body := string(raw)

	for _, tc := range []struct {
		id    int64
		trust map[string]any
	}{{confirmedID, confirmTrust}, {disputedID, disputeTrust}} {
		row := p15ProfileRow(t, body, tc.id)
		rowTrust := p15ProfileTrust(t, row)
		if !reflect.DeepEqual(rowTrust, tc.trust) {
			t.Errorf("report %d: data-trust differs from the vote response trust:\nrow  = %v\nvote = %v", tc.id, rowTrust, tc.trust)
		}
		p15WalkKeys(rowTrust, func(key string) {
			if p15IdentifierKey.MatchString(key) {
				t.Errorf("report %d: data-trust carries an identifier-like key %q", tc.id, key)
			}
		})
		attr := p15Attr(t, row, "data-trust")
		for _, forbidden := range []string{"@", aEmail, bEmail} {
			if strings.Contains(attr, forbidden) {
				t.Errorf("report %d: data-trust contains %q", tc.id, forbidden)
			}
		}
		if p15HasAttr(row, "data-can-reopen") {
			t.Errorf("report %d: a voted row carries data-can-reopen", tc.id)
		}
	}
	if strings.Contains(body, `data-report-id="`+strconv.FormatInt(thirdID, 10)+`"`) {
		t.Errorf("A's page lists report %d, which only a third account voted on", thirdID)
	}

	// Amended 2026-11-17 (quick 261117-vuf): B's own reports are no longer
	// listed on B's My activity (they are on B's profile), so B's page holds no
	// card for the report A confirmed.
	if bBody := getProfile(t, b, srv.URL); strings.Contains(bBody, `data-report-id="`+strconv.FormatInt(confirmedID, 10)+`"`) {
		t.Errorf("B's My activity lists B's own report %d", confirmedID)
	}
}

// TestProfileVotedRowNeverOffersReopen proves no card offers Reopen: after B
// resolves a report A confirmed, A's card shows the resolved state and no hook.
// Amended 2026-11-17 (quick 261117-vuf): B's own card, which carried the hook,
// left with Posted, so B's page holds neither the card nor the hook.
func TestProfileVotedRowNeverOffersReopen(t *testing.T) {
	srv, mailer, _ := newE2EServer(t)
	a := newVerifiedClient(t, srv, mailer, "activity-wm5-reopen-a@example.com")
	b := newVerifiedClient(t, srv, mailer, "activity-wm5-reopen-b@example.com")

	loc := map[string]any{"latitude": 12.9716, "longitude": 77.5946}
	reportID := submitReportGetID(t, b, srv.URL, floodReportBody(12.9716, 77.5946))
	p15VoteTrust(t, postVote(t, a, srv.URL, reportID, "confirm", loc))
	p15VoteTrust(t, postVote(t, b, srv.URL, reportID, "resolve", loc))

	aRow := p15ProfileRow(t, getProfile(t, a, srv.URL), reportID)
	hasRetracted := false
	for _, tok := range p15ClassTokens(t, aRow) {
		if tok == "vis-retracted" {
			hasRetracted = true
		}
	}
	if !hasRetracted {
		t.Errorf("A's card is not retracted after the reporter resolved it: %s", aRow)
	}
	if p15HasAttr(aRow, "data-can-reopen") {
		t.Errorf("A's voted card carries data-can-reopen: %s", aRow)
	}

	bBody := getProfile(t, b, srv.URL)
	if strings.Contains(bBody, `data-report-id="`+strconv.FormatInt(reportID, 10)+`"`) || strings.Contains(bBody, "data-can-reopen") {
		t.Errorf("B's My activity lists B's own resolved report or a Reopen hook; both left with Posted")
	}
}

// TestProfileVoterWithoutPostsHasNoRecord proves an account that only voted
// gets its cards and no reporter record, because the record is the account's
// own posting history.
func TestProfileVoterWithoutPostsHasNoRecord(t *testing.T) {
	srv, mailer, _ := newE2EServer(t)
	a := newVerifiedClient(t, srv, mailer, "activity-wm5-norecord-a@example.com")
	b := newVerifiedClient(t, srv, mailer, "activity-wm5-norecord-b@example.com")

	loc := map[string]any{"latitude": 12.9716, "longitude": 77.5946}
	reportID := submitReportGetID(t, b, srv.URL, floodReportBody(12.9716, 77.5946))
	p15VoteTrust(t, postVote(t, a, srv.URL, reportID, "confirm", loc))

	body := getProfile(t, a, srv.URL)
	p15ProfileRow(t, body, reportID)
	if strings.Contains(body, `class="profile-record"`) || strings.Contains(body, "Your reporter record") {
		t.Errorf("a voter with no posts got a reporter record card: %s", body)
	}
}

// --- Quick task 261013-lrw: the phone Activity page ---

// TestProfileRendersTheReporterRecord proved the record card was built from the
// account's own reporter signal and sat in the Posted by you part. Amended
// 2026-11-17 (quick 261117-vuf, owner on the 7.1 UAT): Posted and its record
// card left My activity (the profile shows your posts and your record), so an
// account with a post gets no record card here, and the page keeps the My
// activity heading with no back link and no email (T-34-32).
func TestProfileRendersTheReporterRecord(t *testing.T) {
	srv, mailer, _ := newE2EServer(t)
	client := newVerifiedClient(t, srv, mailer, "activity-record@example.com")

	reportID := submitReportGetID(t, client, srv.URL, floodReportBody(12.9716, 77.5946))
	body := getProfile(t, client, srv.URL)

	for _, gone := range []string{
		`class="profile-record"`, "Your reporter record", "activity-part--posted",
		`data-report-id="` + strconv.FormatInt(reportID, 10) + `"`,
		`class="profile-back-link"`, "activity-record@example.com", `class="profile-email"`,
	} {
		if strings.Contains(body, gone) {
			t.Errorf("/profile still holds %q: %s", gone, body)
		}
	}
	if !strings.Contains(body, `<h1 class="activity-heading">My activity</h1>`) {
		t.Errorf("/profile lost the My activity heading: %s", body)
	}
}

// TestProfileWithoutReportsRendersNoRecord proves nothing is invented for an
// account that has filed nothing: no record card, and the empty state of the
// All tab shows.
//
// Departure (quick task 261013-wm5): the visible empty state of an empty
// account is the All tab's. "No reports yet" stays as the My posts tab's own
// empty state, present in the page and hidden.
func TestProfileWithoutReportsRendersNoRecord(t *testing.T) {
	srv, mailer, _ := newE2EServer(t)
	client := newVerifiedClient(t, srv, mailer, "activity-norecord@example.com")

	body := getProfile(t, client, srv.URL)
	if strings.Contains(body, `class="profile-record"`) || strings.Contains(body, "Your reporter record") {
		t.Errorf("/profile renders a record card for an account with no reports: %s", body)
	}
	// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-18 to D-21):
	// there is no All view now; every part of an empty account shows its own
	// empty state in its box, with the UI-SPEC 3c words. The Phase 3.1 and Phase
	// 4 hands-on tests are walked on this layout after Phase 3.4 is built.
	//
	// Amended 2026-11-17 (quick 261117-vuf): the list draws Confirmed, Disputed
	// and Ended only, so the Updates and Posted empty states are not on it.
	//
	// Amended 2026-12-07 (quick 261207-wgp, owner: "just add the updates to my
	// activity now"): the list draws Updates first again, so its empty state is
	// on it; the Posted words stay gone and three row parts are visibly empty.
	//
	// Amended 2026-12-08 (owner: "everything in my activity should like updates
	// and small arrow to open"): Updates is a row with its arrow on both sizes, so
	// its summary says No updates yet and its empty state box is on the Updates
	// screen alone; two row parts are visibly empty again.
	if strings.Contains(body, "Changes on reports you posted or voted on will show here.") {
		t.Errorf("/profile still holds the Updates empty state box")
	}
	if !strings.Contains(body, `<span class="activity-hub__summary">No updates yet</span>`) {
		t.Errorf("/profile lacks the Updates row saying No updates yet")
	}
	for _, words := range []string{
		"No confirmations yet", "Reports you confirm will appear here.",
		"No disputes yet", "Reports you dispute will appear here.",
		"No ended reports nearby", "Nothing in this area was resolved or faded out in the last 7 days.",
	} {
		if !strings.Contains(body, words) {
			t.Errorf("/profile lost the empty state words %q: %s", words, body)
		}
	}
	for _, gone := range []string{"No reports yet", "Reports you post will appear here."} {
		if strings.Contains(body, gone) {
			t.Errorf("/profile still holds the empty state words %q", gone)
		}
	}
	// The row parts hold a visible empty state; the Ended one is the shell's
	// hidden empty state. Amended 2026-12-09 (owner: "i think my activity
	// should have marked resolve also"): Marked resolved is a row part too.
	visibleEmpty := regexp.MustCompile(`<div class="empty-state profile-empty-state activity-empty">`)
	if n := len(visibleEmpty.FindAllString(body, -1)); n != 3 {
		t.Errorf("/profile has %d visible empty states, want 3 (Confirmed, Disputed, Marked resolved)", n)
	}
	if strings.Contains(body, `class="profile-report-list"`) {
		t.Errorf("/profile renders a report list for an account with no reports")
	}
}

// getProfileQuery GETs /profile with the given raw query string using client and
// returns the body.
func getProfileQuery(t *testing.T, client *http.Client, baseURL, rawQuery string) string {
	t.Helper()
	resp, err := client.Get(baseURL + "/profile?" + rawQuery)
	if err != nil {
		t.Fatalf("GET /profile?%s: %v", rawQuery, err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading /profile?%s body: %v", rawQuery, err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /profile?%s status = %d, want 200: %s", rawQuery, resp.StatusCode, b)
	}
	return string(b)
}

// partSection returns the markup of one part's section, cut from its opening tag
// to the opening tag of the next section (or the end of the main element).
func partSection(t *testing.T, body, key string) string {
	t.Helper()
	marker := `<section class="activity-part activity-part--` + key + `"`
	start := strings.Index(body, marker)
	if start == -1 {
		t.Fatalf("/profile has no section for part %q: %s", key, body)
	}
	rest := body[start+len(marker):]
	end := len(rest)
	if next := strings.Index(rest, `<section class="activity-part `); next != -1 {
		end = next
	}
	if mainEnd := strings.Index(rest, `</main>`); mainEnd != -1 && mainEnd < end {
		end = mainEnd
	}
	return rest[:end]
}

// TestActivityPartsRenderFromTheAddress proves the server renders the page the
// address names (Phase 3.4, D-18 to D-21). A part address renders that part as
// the current one, with the part name as the top bar title, and the list has an
// empty data-part and a hub whose counts equal the rows in each section.
//
// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-18 to D-21):
// this replaces TestProfileTabsRenderFromTheAddress, which pinned the six tab
// page.
//
// Amended 2026-11-17 (quick 261117-lq0, owner on the 7.1 UAT): the list keeps
// the title My activity with a back arrow to /settings, and a part screen's
// back arrow goes to /settings too.
//
// Amended 2026-11-17 (quick 261117-vuf, owner on the 7.1 UAT: "can we like
// shorten those names", "You'll see the post twice, right?"): the list, its hub
// and the laptop stack hold exactly Confirmed, Disputed and Ended, in that
// order, with one word names. Account one posts two reports (one resolved) and
// votes on two of account two's, so its own posts are on no part and the
// counts are Confirmed 1 and Disputed 1. No posted or updates section is drawn
// on /profile or on a part screen, and part=posted lands on the list.
//
// Amended 2026-12-07 (quick 261207-wgp, owner: "just add the updates to my
// activity now"): Updates is the first row of the list and the first part of
// the stack again, four in all, and its row opens part=updates&from=activity.
// Posted stays gone.
func TestActivityPartsRenderFromTheAddress(t *testing.T) {
	srv, mailer, _ := newE2EServer(t)
	one := newVerifiedClient(t, srv, mailer, "activity-parts-one@example.com")
	two := newVerifiedClient(t, srv, mailer, "activity-parts-two@example.com")
	loc := vufLoc

	livePost := submitReportGetID(t, one, srv.URL, floodReportBody(12.9716, 77.5946))
	resolvedPost := submitReportGetID(t, one, srv.URL, floodReportBody(12.9716, 77.5946))
	p15VoteTrust(t, postVote(t, one, srv.URL, resolvedPost, "resolve", loc))
	confirmed := submitReportGetID(t, two, srv.URL, floodReportBody(12.9716, 77.5946))
	disputed := submitReportGetID(t, two, srv.URL, floodReportBody(12.9716, 77.5946))
	p15VoteTrust(t, postVote(t, one, srv.URL, confirmed, "confirm", loc))
	p15VoteTrust(t, postVote(t, one, srv.URL, disputed, "dispute", loc))
	// Amended 2026-12-09 (owner: "i think my activity should have marked
	// resolve also"): a report of two's that one marks resolved is in Marked
	// resolved; one's resolve of its own post (resolvedPost) is on no part.
	marked := submitReportGetID(t, two, srv.URL, floodReportBody(12.9716, 77.5946))
	p15VoteTrust(t, postVote(t, one, srv.URL, marked, "resolve", loc))

	keys := []string{"updates", "confirmed", "disputed", "resolved", "ended"}
	wantIDs := map[string][]int64{
		"updates":   nil,
		"confirmed": {confirmed},
		"disputed":  {disputed},
		"resolved":  {marked},
		"ended":     nil,
	}
	names := map[string]string{"updates": "Updates", "confirmed": "Confirmed", "disputed": "Disputed", "resolved": "Marked resolved", "ended": "Ended"}
	// Amended 2026-12-08 (owner: "everything in my activity should like updates
	// and small arrow to open"): both sizes draw the list of rows, so the list
	// draws no Updates section and the three others stay hidden behind it.
	const fourParts = "part-confirmed,part-disputed,part-resolved,part-ended"

	sectionIDs := func(body string) string {
		ids := regexp.MustCompile(`<section class="activity-part [^"]*" id="(part-[a-z]+)"`).FindAllStringSubmatch(body, -1)
		var got []string
		for _, m := range ids {
			got = append(got, m[1])
		}
		return strings.Join(got, ",")
	}

	t.Run("the list", func(t *testing.T) {
		body := getProfile(t, one, srv.URL)
		if !strings.Contains(body, `data-part=""`) {
			t.Errorf("/profile does not render an empty data-part: %s", body)
		}
		if !strings.Contains(body, `<h1 class="app-topbar__title">My activity</h1>`) || !strings.Contains(body, `<a class="app-topbar__back" href="/settings"`) {
			t.Errorf("/profile top bar must be titled My activity with a back arrow to /settings")
		}

		// The three sections, in order, and no posted section.
		if got := sectionIDs(body); got != fourParts {
			t.Errorf("section ids = %s, want %s", got, fourParts)
		}
		if strings.Contains(body, `class="activity-back"`) {
			t.Errorf("the list draws a part screen's back arrow")
		}
		for _, gone := range []string{`id="part-posted"`, "activity-part--posted"} {
			if strings.Contains(body, gone) {
				t.Errorf("/profile still draws %q", gone)
			}
		}
		if strings.Contains(body, " data-current") {
			t.Errorf("the list marks a part as current")
		}

		// The hub: four links, in order, with the counts of the rows in each
		// section. Updates is first and its row opens the Updates screen with
		// from=activity.
		hub := regexp.MustCompile(`(?s)<nav class="activity-hub" aria-label="My activity">(.*?)</nav>`).FindStringSubmatch(body)
		if hub == nil {
			t.Fatalf("/profile has no hub: %s", body)
		}
		rows := regexp.MustCompile(`(?s)<a class="activity-hub__row" href="([^"]*)" data-part-link="([^"]*)">(.*?)</a>`).FindAllStringSubmatch(hub[1], -1)
		if len(rows) != 5 {
			t.Fatalf("the hub has %d rows, want 5: %s", len(rows), hub[1])
		}
		for i, r := range rows {
			key := keys[i]
			// Amended 2026-12-08 (owner: "same thing for confirmed, disputed and
			// ended"): every row opens its part with from=activity.
			wantHref := "/profile?part=" + key + "&amp;from=activity"
			if r[2] != key || r[1] != wantHref {
				t.Errorf("hub row %d is key %q href %q, want %q and %s", i, r[2], r[1], key, wantHref)
			}
			if !strings.Contains(r[3], `activity-hub__name">`+names[key]+`</span>`) {
				t.Errorf("hub row %q does not carry the name %q: %s", key, names[key], r[3])
			}
			count := regexp.MustCompile(`activity-hub__count">(\d+)</span>`).FindStringSubmatch(r[3])
			if key == "updates" {
				// Amended 2026-12-07: Updates has no section on this screen, only
				// its rows; the Updates part test pins its count and new tag.
				continue
			}
			rowCount := strings.Count(partSection(t, body, key), `<li class="report-row`)
			if rowCount != len(wantIDs[key]) {
				t.Errorf("part %q holds %d rows, want %d", key, rowCount, len(wantIDs[key]))
			}
			switch key {
			case "updates":
				// Its count is the account's update rows, not report rows; the
				// Updates part test pins the count and the new tag.
			case "ended":
				if count != nil {
					t.Errorf("hub row %q shows a count %s, the server holds no rows for it", key, count[1])
				}
			default:
				// Amended 2026-11-18 (owner on the 7.1 UAT): a part with no
				// rows shows no count rather than 0.
				if rowCount == 0 {
					if count != nil {
						t.Errorf("hub row %q shows a count %s for no rows, want none", key, count[1])
					}
				} else if count == nil || count[1] != strconv.Itoa(rowCount) {
					t.Errorf("hub row %q count = %v, want the %d rows of its section", key, count, rowCount)
				}
			}
		}

		// Each voted report is in exactly the part its kind belongs to, and the
		// account's own posts are on no part.
		for key, ids := range wantIDs {
			if key == "updates" {
				continue
			}
			section := partSection(t, body, key)
			for _, id := range ids {
				if !strings.Contains(section, `data-report-id="`+strconv.FormatInt(id, 10)+`"`) {
					t.Errorf("part %q lacks report %d", key, id)
				}
			}
		}
		for _, id := range []int64{confirmed, disputed, marked} {
			if n := strings.Count(body, `data-report-id="`+strconv.FormatInt(id, 10)+`"`); n != 1 {
				t.Errorf("report %d is on the page %d times, want exactly once", id, n)
			}
		}
		for _, id := range []int64{livePost, resolvedPost} {
			if strings.Contains(body, `data-report-id="`+strconv.FormatInt(id, 10)+`"`) {
				t.Errorf("the account's own report %d is on My activity; it is on the profile", id)
			}
		}
	})

	t.Run("a part screen", func(t *testing.T) {
		// The three row parts; the Updates screen has its own test below.
		for _, key := range keys[1:] {
			body := getProfileQuery(t, one, srv.URL, "part="+key)
			if !strings.Contains(body, `data-part="`+key+`"`) {
				t.Errorf("part %q: data-part is not %q", key, key)
			}
			wantTitle := `<h1 class="app-topbar__title">` + names[key] + `</h1>`
			if !strings.Contains(body, wantTitle) {
				t.Errorf("part %q: the top bar title %s is missing", key, wantTitle)
			}
			if !strings.Contains(body, `<a class="app-topbar__back" href="/settings"`) {
				t.Errorf("part %q: the back arrow to /settings is missing", key)
			}
			if n := strings.Count(body, " data-current"); n != 1 {
				t.Errorf("part %q: %d sections are marked current, want 1", key, n)
			}
			if !strings.Contains(body, `data-part-key="`+key+`" data-current`) {
				t.Errorf("part %q: its own section is not marked current", key)
			}
			if got := sectionIDs(body); got != fourParts {
				t.Errorf("part %q: section ids = %s, want %s", key, got, fourParts)
			}
			if strings.Contains(body, "app-bar__item--current") || strings.Contains(body, `aria-current="page"`) {
				t.Errorf("part %q: a bar item is current", key)
			}
		}
	})

	t.Run("an unknown or removed part renders the list", func(t *testing.T) {
		for _, raw := range []string{"part=nonsense", "part=POSTED", "part=posted%20", "part=", "part=posted"} {
			body := getProfileQuery(t, one, srv.URL, raw)
			if !strings.Contains(body, `data-part=""`) {
				t.Errorf("%s did not render the list", raw)
			}
			if !strings.Contains(body, `<nav class="activity-hub"`) {
				t.Errorf("%s did not draw the hub", raw)
			}
		}
	})
}

// TestActivityUpdatesPartRenders proves the Updates part of My activity draws
// the same rows the bell reads (Phase 3.2 plan 08, D-05, UI-SPEC B1 to B3). An
// account that voted on two reports gets three rows seeded straight into the
// updates table: an unread Now confirmed, a read Now disputed and a read rolled
// up row of two more changes. The part then holds three li.urow, two of them
// links to /?report=ID and the rolled up one plain text, exactly one marked new,
// no report row markup, the hub row's "1 new" tag and the kept count of 3. Another
// account sees the empty state. TestActivityPartsRenderFromTheAddress is the
// check that a part with no rows still counts zero report rows.
func TestActivityUpdatesPartRenders(t *testing.T) {
	srv, mailer, pool := newE2EServer(t)
	viewer := newVerifiedClient(t, srv, mailer, "p32-updates-view@example.com")
	other := newVerifiedClient(t, srv, mailer, "p32-updates-other@example.com")
	poster := newVerifiedClient(t, srv, mailer, "p32-updates-poster@example.com")
	loc := map[string]any{"latitude": 12.9716, "longitude": 77.5946}

	first := submitReportGetID(t, poster, srv.URL, floodReportBody(12.9716, 77.5946))
	second := submitReportGetID(t, poster, srv.URL, floodReportBody(12.9716, 77.5946))
	p15VoteTrust(t, postVote(t, viewer, srv.URL, first, "confirm", loc))
	p15VoteTrust(t, postVote(t, viewer, srv.URL, second, "confirm", loc))
	viewerID := p25AccountID(t, pool, "p32-updates-view@example.com")

	seed := []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO updates (account_id, report_id, kind, created_at, read_at)
		  VALUES ($1, $2, 'reached_live', now() - interval '3 minutes', NULL)`, []any{viewerID, first}},
		{`INSERT INTO updates (account_id, report_id, kind, created_at, read_at)
		  VALUES ($1, $2, 'hidden', now() - interval '20 minutes', now() - interval '10 minutes')`, []any{viewerID, second}},
		{`INSERT INTO updates (account_id, kind, created_at, read_at, bucket_start, more_count)
		  VALUES ($1, 'more', now() - interval '50 minutes', now() - interval '10 minutes',
		          date_trunc('hour', now() - interval '50 minutes'), 2)`, []any{viewerID}},
	}
	for _, s := range seed {
		if _, err := pool.Exec(context.Background(), s.sql, s.args...); err != nil {
			t.Fatalf("seeding an update row: %v", err)
		}
	}

	body := getProfileQuery(t, viewer, srv.URL, "part=updates")
	section := partSection(t, body, "updates")

	// Amended 2026-11-19 (owner on the 3.2 check): the Updates screen is
	// headed and titled Updates, not My activity (activity.css hides the part
	// title there, so the word is not shown twice).
	for _, want := range []string{`<title>Pinalert: Updates</title>`, `<h1 class="activity-heading">Updates</h1>`, `data-part="updates"`} {
		if !strings.Contains(body, want) {
			t.Errorf("the Updates screen lacks %s", want)
		}
	}
	for _, gone := range []string{`<title>Pinalert: My activity</title>`, `<h1 class="activity-heading">My activity</h1>`} {
		if strings.Contains(body, gone) {
			t.Errorf("the Updates screen still holds %s", gone)
		}
	}

	if n := strings.Count(section, `<li class="urow`); n != 3 {
		t.Fatalf("the Updates part holds %d urow items, want 3: %s", n, section)
	}
	if strings.Contains(section, `<li class="report-row`) || strings.Contains(section, "profile-report-list") {
		t.Errorf("the Updates part holds report row markup, which activity.js would upgrade")
	}
	links := regexp.MustCompile(`<a class="urow__link" href="/\?report=(\d+)"`).FindAllStringSubmatch(section, -1)
	var got []string
	for _, m := range links {
		got = append(got, m[1])
	}
	want := []string{strconv.FormatInt(first, 10), strconv.FormatInt(second, 10)}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("the link rows open reports %v, want %v in newest first order", got, want)
	}
	if n := strings.Count(section, `<li class="urow urow--new`); n != 1 {
		t.Errorf("%d rows are marked new, want 1", n)
	}
	if !strings.Contains(section, `aria-label="New. Now confirmed.`) {
		t.Errorf("the new row's accessible name does not begin with New. and the event line: %s", section)
	}
	more := regexp.MustCompile(`(?s)<li class="urow urow--plain urow--more"[^>]*>(.*?)</li>`).FindStringSubmatch(section)
	if more == nil {
		t.Fatalf("the rolled up row is not drawn as a plain row: %s", section)
	}
	if !strings.Contains(more[1], "And 2 more changes") || strings.Contains(more[1], "<a ") {
		t.Errorf("the rolled up row must read And 2 more changes and not be a link: %s", more[1])
	}
	if strings.Contains(section, "urow-cut") {
		t.Errorf("the closing line shows although the list is not cut")
	}
	if !strings.Contains(section, `<span class="activity-part__count">3</span>`) {
		t.Errorf("the part title does not carry the kept count 3")
	}
	// Amended 2026-11-17 (quick 261117-vuf, owner on the 7.1 UAT): the Updates
	// screen the bell's See all updates opens draws the Updates part alone on
	// both sizes, titled Updates, with no hub and so no "1 new" tag there, and its
	// back arrow goes to Nearby, where the bell is.
	// Amended 2026-12-07 (quick 261207-wgp, owner: "just add the updates to my
	// activity now"): the list draws Updates again, as its first hub row with the
	// "1 new" tag, and every /profile screen holds the Updates rows.
	if got := regexp.MustCompile(`<section class="activity-part [^"]*" id="(part-[a-z]+)"`).FindAllStringSubmatch(body, -1); len(got) != 1 || got[0][1] != "part-updates" {
		t.Errorf("the Updates screen draws sections %v, want part-updates alone", got)
	}
	for _, gone := range []string{`<nav class="activity-hub"`, "activity-hub__new", "activity-part--confirmed", "activity-part--disputed", "activity-part--ended"} {
		if strings.Contains(body, gone) {
			t.Errorf("the Updates screen still draws %q", gone)
		}
	}
	if !strings.Contains(body, `<h1 class="app-topbar__title">Updates</h1>`) {
		t.Errorf("the Updates screen is not titled Updates")
	}
	if !strings.Contains(body, `<a class="app-topbar__back" href="/"`) || strings.Contains(body, `<a class="app-topbar__back" href="/settings"`) {
		t.Errorf("the Updates screen's back arrow does not go to Nearby (/)")
	}
	if !strings.Contains(body, `data-part="updates"`) || !strings.Contains(body, `data-part-key="updates" data-current`) {
		t.Errorf("the Updates screen is not marked as the current part")
	}
	// Amended 2026-12-08 (owner: "everything in my activity should like updates
	// and small arrow to open"): both sizes draw the list's Updates row with the
	// "1 new" tag, and the rows themselves only on the Updates screen.
	list := getProfile(t, viewer, srv.URL)
	for _, want := range []string{`data-part-link="updates"`, `<span class="activity-hub__new">1 new</span>`} {
		if !strings.Contains(list, want) {
			t.Errorf("the list lacks %q", want)
		}
	}
	for _, gone := range []string{`id="part-updates"`, `id="updates-rows"`, `id="updates-clear"`, `<li class="urow`} {
		if strings.Contains(list, gone) {
			t.Errorf("the list still draws %q; the rows are on the Updates screen alone", gone)
		}
	}
	firstRow := regexp.MustCompile(`(?s)<nav class="activity-hub"[^>]*>\s*<a class="activity-hub__row" href="([^"]*)" data-part-link="([^"]*)"`).FindStringSubmatch(list)
	if firstRow == nil || firstRow[2] != "updates" || firstRow[1] != "/profile?part=updates&amp;from=activity" {
		t.Errorf("the first hub row = %v, want Updates opening /profile?part=updates&amp;from=activity", firstRow)
	}
	// The read runs on every screen, so a part screen's Updates row carries the
	// tag too (amended 2026-12-07: the row, not the rows).
	confirmedScreen := getProfileQuery(t, viewer, srv.URL, "part=confirmed")
	if !strings.Contains(confirmedScreen, `<span class="activity-hub__new">1 new</span>`) || strings.Contains(confirmedScreen, `<li class="urow`) {
		t.Errorf("the Confirmed screen must carry the Updates row with its 1 new tag and no update rows")
	}

	// The list's Updates row opens the same screen with its back arrow to My
	// activity; any other from value changes nothing (T-wgp-01).
	fromList := getProfileQuery(t, viewer, srv.URL, "part=updates&from=activity")
	if got := regexp.MustCompile(`<section class="activity-part [^"]*" id="(part-[a-z]+)"`).FindAllStringSubmatch(fromList, -1); len(got) != 1 || got[0][1] != "part-updates" {
		t.Errorf("Updates from the list draws sections %v, want part-updates alone", got)
	}
	for _, want := range []string{`<h1 class="app-topbar__title">Updates</h1>`, `data-part="updates"`, `<a class="app-topbar__back" href="/profile"`} {
		if !strings.Contains(fromList, want) {
			t.Errorf("Updates from the list lacks %s", want)
		}
	}
	for _, raw := range []string{"part=updates&from=Activity", "part=updates&from=link", "part=updates&from=activity%20", "part=updates&from="} {
		hostile := getProfileQuery(t, viewer, srv.URL, raw)
		if !strings.Contains(hostile, `<a class="app-topbar__back" href="/"`) {
			t.Errorf("%s: the back arrow is not Nearby (/)", raw)
		}
	}
	// Amended 2026-12-08 (owner: "same thing for confirmed, disputed and
	// ended"): Confirmed opened from the list goes back to My activity too, in
	// the phone top bar and beside the laptop heading; opened any other way it
	// keeps Settings.
	confirmedFromList := getProfileQuery(t, viewer, srv.URL, "part=confirmed&from=activity")
	for _, want := range []string{`<a class="app-topbar__back" href="/profile"`, `<a class="activity-back" href="/profile" aria-label="Back">`, `<h1 class="activity-heading">Confirmed</h1>`} {
		if !strings.Contains(confirmedFromList, want) {
			t.Errorf("Confirmed from the list lacks %s", want)
		}
	}
	if plain := getProfileQuery(t, viewer, srv.URL, "part=confirmed"); !strings.Contains(plain, `<a class="app-topbar__back" href="/settings"`) || !strings.Contains(plain, `<a class="activity-back" href="/settings"`) {
		t.Errorf("Confirmed opened without from moved its back arrows off /settings")
	}

	// Another account has no updates: the shared empty state, no tag.
	empty := getProfileQuery(t, other, srv.URL, "part=updates")
	emptySection := partSection(t, empty, "updates")
	if !strings.Contains(emptySection, "<h3>No updates yet</h3>") || strings.Contains(emptySection, "urow-list") {
		t.Errorf("an account without updates does not see the empty state: %s", emptySection)
	}
	if strings.Contains(empty, "activity-hub__new") {
		t.Errorf("an account without updates sees the new tag")
	}
	// Amended 2026-12-07 (quick 261207-wgp): its list shows the Updates row with
	// the plain summary and no new tag.
	emptyList := getProfile(t, other, srv.URL)
	if !strings.Contains(emptyList, `data-part-link="updates"`) || !strings.Contains(emptyList, "No updates yet") || strings.Contains(emptyList, "activity-hub__new") {
		t.Errorf("an account without updates: its list must show the Updates row with No updates yet and no tag")
	}
}

// TestActivityTabAliases proves the old tab addresses of the six tab page still
// work as read only aliases (D-18): posts lands on Posted by you, votes on You
// confirmed, disputes on You disputed, and all, resolved and not-resolved on the
// list; an unknown or upper case tab lands on the list, and a valid part wins over
// a tab sent with it.
//
// Added 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-18 to D-21). The
// Phase 3.1 and Phase 4 hands-on tests are walked on this layout after Phase 3.4
// is built.
func TestActivityTabAliases(t *testing.T) {
	srv, mailer, _ := newE2EServer(t)
	client := newVerifiedClient(t, srv, mailer, "activity-aliases@example.com")
	submitReportGetID(t, client, srv.URL, floodReportBody(12.9716, 77.5946))

	// Amended 2026-11-17 (quick 261117-vuf): Posted left, so posts lands on the
	// list like part=posted.
	cases := []struct{ query, wantPart string }{
		{"tab=posts", ""},
		{"part=posted", ""},
		{"tab=votes", "confirmed"},
		{"tab=disputes", "disputed"},
		{"tab=all", ""},
		{"tab=resolved", ""},
		{"tab=not-resolved", ""},
		{"tab=nonsense", ""},
		{"tab=POSTS", ""},
		{"tab=", ""},
		{"part=ended&tab=posts", "ended"},
		{"part=nonsense&tab=votes", "confirmed"},
	}
	for _, c := range cases {
		body := getProfileQuery(t, client, srv.URL, c.query)
		if !strings.Contains(body, `data-part="`+c.wantPart+`"`) {
			t.Errorf("/profile?%s did not render data-part=%q", c.query, c.wantPart)
		}
	}
}

// TestProfileRendersLogoutAndBottomNav proves the page frame: the four item app
// bar with My activity the current place, and no Log out form on the page.
//
// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-18 to D-21): the
// Log out form is removed from the Activity page. Log out lives in Settings and in
// the person menu of the laptop top bar (account_header.html.tmpl), which is the
// only logout form the page carries. The name is kept so the history of the test
// reads on. The Phase 3.1 and Phase 4 hands-on tests are walked on this layout
// after Phase 3.4 is built.
//
// Amended 2026-11-17 (quick 261117-lq0): the bar's third place is Profile at
// /me, and My activity is not a main place, so no item is current on /profile.
func TestProfileRendersLogoutAndBottomNav(t *testing.T) {
	srv, mailer, _ := newE2EServer(t)
	client := newVerifiedClient(t, srv, mailer, "activity-frame@example.com")

	submitReportGetID(t, client, srv.URL, floodReportBody(12.9716, 77.5946))
	body := getProfile(t, client, srv.URL)

	if strings.Contains(body, `class="profile-logout"`) {
		t.Errorf("/profile still carries the page's own Log out form: %s", body)
	}
	// The person menu of the top bar is the one place the page logs out from.
	if n := strings.Count(body, `action="/auth/logout"`); n != 1 {
		t.Errorf("/profile has %d logout forms, want exactly the person menu's one", n)
	}
	if strings.Contains(body, "activity-frame@example.com") {
		t.Errorf("/profile prints the signed in address (T-34-32): %s", body)
	}

	if strings.Contains(body, "bottom-nav") {
		t.Errorf("/profile still carries the old two tab bottom nav")
	}
	nav := regexp.MustCompile(`(?s)<nav class="app-bar"[^>]*>(.*?)</nav>`).FindStringSubmatch(body)
	if nav == nil {
		t.Fatalf("/profile has no app bar: %s", body)
	}
	tabs := regexp.MustCompile(`<a class="app-bar__item[^"]*" href="([^"]*)"([^>]*)>.*?<span class="app-bar__label">([^<]*)</span></a>`).FindAllStringSubmatch(nav[1], -1)
	if len(tabs) != 4 {
		t.Fatalf("app bar has %d items, want 4: %s", len(tabs), nav[1])
	}
	for i, want := range []struct {
		href, label string
		current     bool
	}{{"/", "Nearby", false}, {"/alerts", "Official alerts", false}, {"/?post=1", "Report", false}, {"/me", "Profile", false}} { // Amended 2026-12-02 (owner, quick 261202-bor): Report before Profile
		got := tabs[i]
		if got[1] != want.href || got[3] != want.label || strings.Contains(got[2], "aria-current") != want.current {
			t.Errorf("item %d is href %q label %q attrs %q, want %q %q current=%v", i, got[1], got[3], got[2], want.href, want.label, want.current)
		}
	}
	if strings.Contains(nav[1], "Past") {
		t.Errorf("bottom nav names a Past tab")
	}
}

// TestActivityPageCarriesRadius proves My activity can read Ended nearby with
// Nearby's own radius and without the server knowing where the reader is (Phase
// 3.4 plan 14, D-18, T-34-60). The router copies the page config's radius into
// the auth config, the page writes it as data-default-radius-km on the main
// element, and the three scripts of the part (position.js, ended-cards.js and
// ended-nearby.js) load once each, in that order, after app.js. The page carries
// no reader position: only the browser holds it.
func TestActivityPageCarriesRadius(t *testing.T) {
	srv, mailer, _ := newE2EServerWith(t, func(d *api.Deps, _ *sqlcgen.Queries) {
		d.Page.DefaultRadiusKm = 7
	})
	client := newVerifiedClient(t, srv, mailer, "activity-radius@example.com")
	body := getProfile(t, client, srv.URL)

	if !strings.Contains(body, `data-default-radius-km="7"`) {
		t.Errorf("/profile does not carry the page radius as data-default-radius-km=\"7\": %s", body)
	}
	if n := strings.Count(body, "data-default-radius-km="); n != 1 {
		t.Errorf("/profile writes data-default-radius-km %d times, want 1", n)
	}

	last := -1
	for _, script := range []string{"app.js", "position.js", "ended-cards.js", "ended-nearby.js"} {
		src := `/static/js/` + script + `?v=`
		if n := strings.Count(body, src); n != 1 {
			t.Errorf("/profile loads %s %d times, want 1", script, n)
			continue
		}
		at := strings.Index(body, src)
		if at < last {
			t.Errorf("/profile loads %s before the script that must come first", script)
		}
		last = at
	}

	// The part's own elements are in the page, hidden or showing the skeleton, and
	// nothing says where the reader is.
	for _, want := range []string{`id="ended-nearby"`, `id="ended-skeleton"`, `id="ended-resolved-list"`, `id="ended-faded-list"`, `id="ended-hub-count" hidden`} {
		if !strings.Contains(body, want) {
			t.Errorf("/profile lacks %s", want)
		}
	}
	for _, banned := range []string{"data-reader", "reader-lat", "reader_lat"} {
		if strings.Contains(body, banned) {
			t.Errorf("/profile carries %q: the server holds no reader position", banned)
		}
	}
}
