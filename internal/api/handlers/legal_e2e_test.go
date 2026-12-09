package handlers_test

import (
	"html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"pinalert/internal/account"
	"pinalert/internal/api/handlers"
	"pinalert/internal/service"
)

var (
	legalTagPattern   = regexp.MustCompile(`(?s)<[^>]*>`)
	legalSpacePattern = regexp.MustCompile(`\s+`)
	legalH2Pattern    = regexp.MustCompile(`(?s)<h2[^>]*>(.*?)</h2>`)
	legalH3Pattern    = regexp.MustCompile(`(?s)<h3[^>]*>(.*?)</h3>`)
)

// legalText removes tags, unescapes entities (html/template writes an
// apostrophe as an entity) and collapses whitespace runs to one space.
func legalText(t *testing.T, body string) string {
	t.Helper()
	text := legalTagPattern.ReplaceAllString(body, "")
	text = html.UnescapeString(text)
	return strings.TrimSpace(legalSpacePattern.ReplaceAllString(text, " "))
}

// legalRender serves one legal page through the handler.
func legalRender(t *testing.T, cfg handlers.AuthConfig, page string, r *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	tmpl, err := handlers.ParsePageTemplate()
	if err != nil {
		t.Fatalf("ParsePageTemplate: %v", err)
	}
	if r == nil {
		r = httptest.NewRequest(http.MethodGet, "/"+page, nil)
	}
	rec := httptest.NewRecorder()
	handlers.Legal(tmpl, cfg, page).ServeHTTP(rec, r)
	return rec
}

// legalH2s returns the visible h2 texts in order.
func legalH2s(t *testing.T, body string) []string {
	t.Helper()
	var out []string
	for _, m := range legalH2Pattern.FindAllStringSubmatch(body, -1) {
		out = append(out, legalText(t, m[1]))
	}
	return out
}

// legalH3s returns the visible h3 texts in order.
//
// Amended 2026-10-17 by Phase 3.4 plan 31: only the two part titles (Disclaimer,
// Policy) are h2. Every section heading inside a part is one smaller level, h3,
// each inside its own section element, and the words of every heading are
// unchanged.
func legalH3s(t *testing.T, body string) []string {
	t.Helper()
	var out []string
	for _, m := range legalH3Pattern.FindAllStringSubmatch(body, -1) {
		out = append(out, legalText(t, m[1]))
	}
	return out
}

// legalStructure pins the plan 31 structure of a rendered page: exactly two h2
// (the part titles), one section element per h3, and no heading skipped.
func legalStructure(t *testing.T, name, body string, withContact bool) {
	t.Helper()
	if got := legalH2s(t, body); !legalEqual(got, legalPartTitles) {
		t.Errorf("%s h2 sequence = %q, want only the part titles %q", name, got, legalPartTitles)
	}
	want := legalAllH3s(withContact)
	if got := legalH3s(t, body); !legalEqual(got, want) {
		t.Errorf("%s h3 sequence = %q, want %q", name, got, want)
	}
	if n := strings.Count(body, `<section class="legal-section"`); n != len(want) {
		t.Errorf("%s holds %d legal-section elements, want one per h3 (%d)", name, n, len(want))
	}
	if strings.Contains(body, `<h2 id="disclaimer" `) || strings.Contains(body, `<h2 class=`) {
		t.Errorf("%s: the part title h2 elements carry only their id", name)
	}
}

func legalEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Amended 2026-10-17 by Phase 3.4 plan 08 (03.4-CONTEXT D-31, D-06): the
// Disclaimer and the Policy are one reader, so /disclaimer and /policy both
// render the Disclaimer part and then the Policy part. The part headings
// Disclaimer and Policy open each part (the Policy one carries id policy so a
// link can land on it). The two pages differ only in the h1 and in which part
// link is the current one.
//
// Amended 2026-10-17 by Phase 3.4 plan 31: the part titles are the only h2.
// The old h2 sequence below is now the h3 sequence of the sections, with the
// same words in the same order.
var legalPartTitles = []string{"Disclaimer", "Policy"}

var legalDisclaimerH3s = []string{
	"In an emergency, call for help first",
	"Emergency numbers",
	"Reports can be wrong",
	"Reports don't last forever",
	"How to read what Pinalert shows",
}

func TestLegalPagesRender(t *testing.T) {
	cfg := handlers.AuthConfig{AssetVersion: "test"}
	rec := legalRender(t, cfg, handlers.LegalDisclaimerPage, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "private, max-age=300" {
		t.Errorf("Cache-Control = %q", got)
	}
	body := rec.Body.String()
	if n := strings.Count(body, `<h1 class="legal-reader__title">Disclaimer</h1>`); n != 1 {
		t.Errorf("h1 Disclaimer appears %d times, want 1", n)
	}
	legalStructure(t, "disclaimer page", body, false)
	for _, href := range []string{"/static/css/main.css?v=test", "/static/css/chrome.css?v=test", "/static/css/app-bar.css?v=test", "/static/js/theme.js?v=test"} {
		if n := strings.Count(body, href); n != 1 {
			t.Errorf("%s appears %d times, want 1", href, n)
		}
	}
	// Amended 2026-10-17 by Phase 3.4 plan 08 (D-31): reader.js is the second
	// script (the X goes back, /policy opens at the Policy part).
	//
	// Amended 2026-10-18 by Phase 3.3 plan 05 (UI-SPEC 5a): the shared app_head
	// partial adds a deferred notify.js, so the page has three scripts.
	if n := strings.Count(body, "<script"); n != 3 || strings.Count(body, "/static/js/reader.js?v=test") != 1 || strings.Count(body, "/static/js/notify.js?v=test") != 1 {
		t.Errorf("<script appears %d times, want 3 (notify.js, theme.js and reader.js)", n)
	}
	// Amended 2026-10-16 by Phase 3.4 (owner decision, 03.4-CONTEXT D-29, D-30,
	// D-31): the bar on every page is replaced by the laptop strip on Nearby and
	// Post a report only. Phase 4 SC7 (both legal pages linked from the bar on
	// every page) is retired as worded; Disclaimer and Policy are reached from the
	// laptop strip's Read the disclaimer link, Settings, About Pinalert, the
	// first-time flow, the login screen and the one reader. The Phase 3.1 and
	// Phase 4 hands-on tests are walked on this layout after Phase 3.4 is built.
	// Amended 2026-10-17 by Phase 3.4 plan 08 (D-31): the page carries no bar
	// and no strip. Its two part links (Disclaimer, Policy) are the only links
	// marked as current, and the X (a link named Close to "/") replaces the old
	// Back to Pinalert links.
	if strings.Contains(body, "disclaimer-bar") || strings.Contains(body, "notice-strip") {
		t.Errorf("the Disclaimer page carries no bar and no strip")
	}
	if n := strings.Count(body, `aria-current="page"`); n != 1 || !strings.Contains(body, `<a id="reader-part-disclaimer" href="#disclaimer" aria-current="page">Disclaimer</a>`) {
		t.Errorf("the Disclaimer page must mark exactly the Disclaimer part link as current")
	}
	if strings.Contains(body, "Back to Pinalert") {
		t.Errorf("the Back to Pinalert links are replaced by the X")
	}
	if n := strings.Count(body, `<a class="legal-close" id="reader-close-link" href="/" aria-label="Close"`); n != 1 {
		t.Errorf("the X link appears %d times, want 1", n)
	}
	if strings.Contains(body, "ZgotmplZ") {
		t.Errorf("page holds ZgotmplZ")
	}

	if n := strings.Count(body, "/static/css/legal.css?v=test"); n != 1 {
		t.Errorf("disclaimer legal.css appears %d times, want 1", n)
	}
	if !strings.Contains(body, `<a id="reader-part-policy" href="#policy">Policy</a>`) {
		t.Errorf("the Disclaimer page lacks the Policy part link")
	}

	bad := legalRender(t, cfg, "nope", nil)
	if bad.Code != http.StatusInternalServerError || strings.TrimSpace(bad.Body.String()) != "internal server error" {
		t.Errorf("unknown page = %d %q, want 500 internal server error", bad.Code, bad.Body.String())
	}

	// The Policy page.
	prec := legalRender(t, cfg, handlers.LegalPolicyPage, nil)
	if prec.Code != http.StatusOK {
		t.Fatalf("policy status = %d, want 200", prec.Code)
	}
	if got := prec.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("policy Content-Type = %q", got)
	}
	if got := prec.Header().Get("Cache-Control"); got != "private, max-age=300" {
		t.Errorf("policy Cache-Control = %q", got)
	}
	pb := prec.Body.String()
	if n := strings.Count(pb, `<h1 class="legal-reader__title">Policy</h1>`); n != 1 {
		t.Errorf("h1 Policy appears %d times, want 1", n)
	}
	legalStructure(t, "policy page", pb, false)
	ptext := legalText(t, pb)
	if !strings.Contains(ptext, "Rules, privacy and terms") {
		t.Errorf("policy subtitle missing")
	}
	for _, href := range []string{"/static/css/main.css?v=test", "/static/css/chrome.css?v=test", "/static/css/app-bar.css?v=test", "/static/css/legal.css?v=test", "/static/js/theme.js?v=test"} {
		if n := strings.Count(pb, href); n != 1 {
			t.Errorf("policy %s appears %d times, want 1", href, n)
		}
	}
	// Amended 2026-10-18 by Phase 3.3 plan 05 (UI-SPEC 5a): the shared app_head
	// partial adds a deferred notify.js, so the page has three scripts.
	if n := strings.Count(pb, "<script"); n != 3 {
		t.Errorf("policy <script appears %d times, want 3 (notify.js, theme.js and reader.js)", n)
	}
	// Amended 2026-10-17 by Phase 3.4 plan 08 (D-31): the Policy part link is
	// the current one on /policy and the part heading carries id policy.
	if n := strings.Count(pb, `aria-current="page"`); n != 1 || !strings.Contains(pb, `<a id="reader-part-policy" href="#policy" aria-current="page">Policy</a>`) {
		t.Errorf("the Policy page must mark exactly the Policy part link as current")
	}
	if n := strings.Count(pb, `<h2 id="policy">Policy</h2>`); n != 1 {
		t.Errorf("the Policy heading with id policy appears %d times, want 1", n)
	}
	if strings.Contains(pb, "Back to Pinalert") || strings.Contains(pb, `class="legal-links"`) {
		t.Errorf("the Policy page keeps a Back to Pinalert link or the old footer; the X replaces them")
	}
	updated := regexp.MustCompile(`(?s)<p class="legal-updated">(.*?)</p>`).FindStringSubmatch(pb)
	if updated == nil {
		t.Fatalf("policy lacks the Last updated line")
	}
	lastUpdated := regexp.MustCompile(`^Last updated [1-9][0-9]? (January|February|March|April|May|June|July|August|September|October|November|December) 20[0-9]{2}$`)
	if got := legalText(t, updated[1]); !lastUpdated.MatchString(got) {
		t.Errorf("Last updated line = %q", got)
	}
	cookies := regexp.MustCompile(`(?s)Cookies and storage on your device</h3>.*?</ul>`).FindString(pb)
	if !strings.Contains(legalText(t, cookies), "before you sign in") {
		t.Errorf("the cookie list must say the session cookie is set before you sign in")
	}
	// Amended 2026-10-17 by Phase 3.4 plan 08 (D-31): the Policy page also
	// holds the Disclaimer part, so its one tel link is the numbers block of
	// the Disclaimer. The Policy part itself still has none.
	if n := strings.Count(pb, "tel:"); n != 1 || strings.Contains(pb, "ZgotmplZ") {
		t.Errorf("policy page tel: occurrences = %d (want 1, in the Disclaimer part) or ZgotmplZ", n)
	}
	if _, policyPart, found := strings.Cut(pb, `<h2 id="policy">`); !found || strings.Contains(policyPart, "tel:") {
		t.Errorf("the Policy part must exist and hold no tel link")
	}
	for _, want := range []string{
		// D-24a, D-18: the Rescue needed category is retired, so the serious
		// report sentence names critical only and says what rescue reports
		// already posted keep.
		"If the check can't finish in time, a normal report waits, unseen, until it does. A critical report is published at once and checked afterwards. A Rescue needed report posted before that category was retired keeps this rule until it fades.",
		"For anything serious, such as a crime or a threat to someone's safety, contact the police directly. In an emergency call 112. Pinalert doesn't contact the police for you.",
		"Browsers can clear saved data: when a private window closes, when storage runs low, or in Safari after about a week without a visit. So a report waiting to send isn't guaranteed to survive. Send it as soon as you have a signal.",
		"Nothing here is deleted on a schedule yet.",
		// Review finding IN-W01 (Phase 4 web review): the three sentences
		// that now say what the background check stores and shows. A check
		// that finishes late removes the report instead of rejecting it, the
		// author then sees the same label a moderator removal shows, and the
		// worker stores verdict, scores and model for every late check.
		"Clearly hateful, harassing or sexual text is rejected, and nothing is stored.",
		"If the check finishes late, after the report was saved, and finds clearly hateful, harassing or sexual text, the report is removed. It stays stored but shows to no one.",
		"Borderline text is posted, and a moderator may look at it.",
		// Amended 2026-11-26 (owner, quick 261126-w3y): moderators see who posted
		// and who flagged.
		"Moderators can read reports and keep or remove them. They can also see who posted a report or comment and who flagged it, but the person who posted is never told who flagged it.",
		// Amended 2026-11-17 (quick 261117-vvb): the author is told in the bell,
		// and flags from three places hide a report until a moderator acts.
		"A removed report shows to no one. Its author is told in the bell, whether a moderator removed it or the late automatic check did.",
		// Amended 2026-11-18 (quick 261118-saj): a Critical report flagged this
		// way stays visible, marked, with its alerts paused.
		"One flag never hides a report. When people in three different places flag it, it is hidden until a moderator keeps or removes it. A Critical report flagged this way stays visible, marked as being checked, and sends no alerts until a moderator looks. Its author is told in the bell when it is hidden, shown again or removed, and is never told who flagged it.",
		// Amended 2026-11-18 (quick 261118-rz6): a removed report says why, and
		// its author can ask for a review from the bell, up to 3 times.
		"The bell also says why it was removed, and its author can ask for a review there, up to 3 times.",
		// Amended 2026-11-27 (owner, quick 261127-kn7): a moderator may add a
		// short message to any decision, and moderators keep a record of their
		// decisions.
		"Moderators may add a short message to any decision on a report or comment. Only the person who posted the report or comment, and moderators, can read it. It reaches that person in the bell, never on their phone. Moderators keep a record of their decisions.",
		// Amended 2026-11-27 (owner, quick 261127-qub, "yes" to telling the
		// writer): a removed comment's writer is told why in the bell.
		"Moderators keep a record of their decisions. When a moderator removes a comment, the bell tells its writer why.",
		"Flags you send, and their reasons. When the page already knows where you are, a flag also keeps a rough square about 150 metres wide, never your exact spot.",
		// Amended 2026-11-23 (owner at check 12: "yes build it", quick
		// 261123-k2n): a zero Chrome renders the built in word check, so the
		// stored item says which check gave the scores. The OpenAI wording is
		// pinned in TestPolicyNamesTheTextCheckThatRuns.
		"For borderline reports, and for reports whose check finished after they were saved: the check's result, its scores and which check gave them, without the report text.",
		// Quick 261016-pho: the place search now goes to Photon first, a
		// second third party, with the text and a position.
		"what you type, and the position of your pin or the middle of the map, go through Pinalert to Photon, a search service run by komoot. If Photon can't answer, the search goes to OpenStreetMap's Nominatim service instead. The places found come from OpenStreetMap.",
		"These services see each request the way any website does.",
	} {
		if !strings.Contains(ptext, want) {
			t.Errorf("policy text lacks %q", want)
		}
	}
	for _, banned := range []string{"threatening", "illegal", "critical or Rescue needed", "never hides it by itself. It only asks", "Its author sees"} {
		if strings.Contains(strings.ToLower(ptext), strings.ToLower(banned)) {
			t.Errorf("policy text names %q", banned)
		}
	}
	// D-18, D-24a: the Disclaimer's expiry sentence names the places that exist.
	for _, want := range []string{
		"Most reports last",
		// Amended 2026-10-30 by quick task 261030-64q (backlog 999.12): a
		// confirmation from a new spot starts the time again, up to the cap.
		"A confirmation from someone at a new spot starts that time again, but no report lasts more than 24 hours after it was posted, or 48 hours for a critical report. Disputes never make a report last longer. When the time is up, a report is marked Expired and leaves the Nearby list. Ended reports stay under Ended in My activity for 7 days.", // amended 2026-11-17 (quick 261117-vuf)
	} {
		if !strings.Contains(ptext, want) {
			t.Errorf("page text lacks %q", want)
		}
	}
	for _, gone := range []string{"leaves the Active list", "stay visible for a while under Past", "Confirmations don't make them last longer"} {
		if strings.Contains(ptext, gone) {
			t.Errorf("page text still holds the outdated %q", gone)
		}
	}
}

// legalAllH3s is the h3 sequence of both legal pages: the sections of the
// Disclaimer part, then the sections of the Policy part. withContact adds the
// two contact headings.
func legalAllH3s(withContact bool) []string {
	out := append([]string{}, legalDisclaimerH3s...)
	if withContact {
		out = append(out, "Contact")
	}
	policy := legalPolicyH3sWithoutContact
	if withContact {
		policy = append(append([]string{}, policy[:9]...), "Complaints and removal requests", "Terms", "Changes to this page")
	}
	return append(out, policy...)
}

// Amended 2026-10-30 by Phase 9 plan 27 (D-17): the Policy gained the section
// "Profiles, following and ratings" between Limits and What Pinalert keeps, so
// the sequence holds one more heading and the contact variant above cuts the
// list after Crimes and threats at 9 entries instead of 8.
var legalPolicyH3sWithoutContact = []string{
	"Rules for posting",
	"How reports are checked",
	"What moderators can do",
	"Limits",
	"Profiles, following and ratings",
	"What Pinalert keeps",
	"Other services Pinalert uses",
	"Cookies and storage on your device",
	"Crimes and threats",
	"Terms",
	"Changes to this page",
}

func TestLegalPagesContactBlockOnlyWhenSet(t *testing.T) {
	set := handlers.AuthConfig{AssetVersion: "test", Chrome: handlers.Chrome{ContactEmail: "moderation@example.org"}}
	d := legalRender(t, set, handlers.LegalDisclaimerPage, nil).Body.String()
	// Amended 2026-10-17 by Phase 3.4 plan 08 (D-31): both pages hold both parts,
	// so the Contact heading closes the Disclaimer part and the Complaints
	// heading sits inside the Policy part.
	legalStructure(t, "disclaimer page with contact", d, true)
	if !strings.Contains(legalText(t, d), "To report abuse or ask for something to be removed, write to moderation@example.org.") {
		t.Errorf("disclaimer contact sentence missing")
	}
	if !strings.Contains(d, `href="mailto:moderation@example.org"`) {
		t.Errorf("disclaimer mailto link missing")
	}
	p := legalRender(t, set, handlers.LegalPolicyPage, nil).Body.String()
	legalStructure(t, "policy page with contact", p, true)
	if !strings.Contains(legalText(t, p), "To report abuse or ask for a report to be removed, write to moderation@example.org.") {
		t.Errorf("policy contact sentence missing")
	}
	if !strings.Contains(p, `href="mailto:moderation@example.org"`) {
		t.Errorf("policy mailto link missing")
	}
	if strings.Contains(strings.ToLower(legalText(t, p)), "within") {
		t.Errorf("policy promises a time")
	}

	unset := handlers.AuthConfig{AssetVersion: "test"}
	for _, page := range []string{handlers.LegalDisclaimerPage, handlers.LegalPolicyPage} {
		b := legalRender(t, unset, page, nil).Body.String()
		for _, banned := range []string{"Contact</h2>", "Contact</h3>", "Complaints and removal requests", "To report abuse", "@", "mailto:"} {
			if strings.Contains(b, banned) {
				t.Errorf("%s page without an address holds %q", page, banned)
			}
		}
	}
}

func TestLegalPagesRenderNoAccountData(t *testing.T) {
	cfg := handlers.AuthConfig{AssetVersion: "test"}
	for _, page := range []string{handlers.LegalDisclaimerPage, handlers.LegalPolicyPage} {
		req := httptest.NewRequest(http.MethodGet, "/"+page, nil)
		req = req.WithContext(account.WithAccount(req.Context(), account.Account{ID: 7, Email: "legal-reader@example.com"}))
		body := legalRender(t, cfg, page, req).Body.String()
		for _, banned := range []string{"legal-reader@example.com", "app-header", "account-menu", "/logout", "data-account-id"} {
			if strings.Contains(body, banned) {
				t.Errorf("%s page holds %q", page, banned)
			}
		}
	}
}

func TestLegalPagesNumbersBlock(t *testing.T) {
	def := legalRender(t, handlers.AuthConfig{AssetVersion: "test"}, handlers.LegalDisclaimerPage, nil).Body.String()
	if n := strings.Count(def, `href="tel:112"`); n != 1 {
		t.Errorf("tel:112 links = %d, want 1", n)
	}
	if n := strings.Count(def, "tel:"); n != 1 {
		t.Errorf("tel: occurrences = %d, want 1", n)
	}
	if !strings.Contains(def, `aria-label="Call 112"`) {
		t.Errorf("call link needs the name Call 112")
	}
	if strings.Contains(def, "ZgotmplZ") {
		t.Errorf("page holds ZgotmplZ")
	}
	// Amended 2026-10-17 by Phase 3.4 plan 31: the numbers are a tidy card, one
	// row per number. Each row is a number cell (one element, so the number
	// reads as one thing) and its description; the first row ends in the Call
	// button, the one tel link, named by the same words as its aria-label.
	if n := strings.Count(def, `class="legal-numbers__row"`); n != 3 {
		t.Errorf("numbers card rows = %d, want 3", n)
	}
	if n := strings.Count(def, `<p class="legal-numbers__number">`); n != 3 {
		t.Errorf("numbers card number cells = %d, want one per row (3)", n)
	}
	for _, want := range []string{
		`<p class="legal-numbers__number">112</p>`,
		`<p class="legal-numbers__number">100, 101, 108</p>`,
		`<p class="legal-numbers__number">1070 and 1077</p>`,
		`<a class="btn btn--primary legal-numbers__call" href="tel:112" aria-label="Call 112">Call 112</a>`,
	} {
		if !strings.Contains(def, want) {
			t.Errorf("numbers card lacks %q", want)
		}
	}
	text := legalText(t, def)
	for _, want := range []string{
		"India's national emergency number for police, fire and ambulance.",
		// Amended 2026-10-22 by plan 04-30 (owner): the 102 note.
		"Older numbers for police (100), fire (101) and ambulance (108, or 102 in some states).",
		"Try 112 first.",
		"1070 and 1077",
		"many states use 1070 for the state disaster helpline and 1077 for the district control room.",
		"These vary by state. Check your state disaster management authority's website.",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("page text lacks %q", want)
		}
	}
	if n := strings.Count(text, "national"); n != 1 {
		t.Errorf("the word national appears %d times, want 1", n)
	}
	// The SACHET help desk link was removed on 2026-10-16: a government check that
	// day found numbers on it that differ from the states' own sites.
	if strings.Contains(def, "sachet.ndma.gov.in") {
		t.Errorf("the SACHET help desk link must stay removed")
	}

	custom := handlers.AuthConfig{AssetVersion: "test", Chrome: handlers.Chrome{Numbers: handlers.EmergencyNumbers{Primary: "999", Older: []string{"100", "101", "108"}}}}
	cb := legalRender(t, custom, handlers.LegalDisclaimerPage, nil).Body.String()
	if !strings.Contains(cb, `href="tel:999"`) || !strings.Contains(cb, `aria-label="Call 999"`) {
		t.Errorf("custom primary not used for the call link")
	}
	if !strings.Contains(legalText(t, cb), "Try 999 first.") {
		t.Errorf("older row note must end Try 999 first.")
	}
	if strings.Contains(cb, "sachet.ndma.gov.in") {
		t.Errorf("empty state lines must drop the SACHET link")
	}

	bare := handlers.AuthConfig{AssetVersion: "test", Chrome: handlers.Chrome{Numbers: handlers.EmergencyNumbers{Primary: "999"}}}
	bb := legalRender(t, bare, handlers.LegalDisclaimerPage, nil).Body.String()
	bt := legalText(t, bb)
	if strings.Contains(bt, "Try 999 first.") || strings.Contains(bt, "Older numbers") || strings.Contains(bt, "older number") {
		t.Errorf("empty older list must drop the second row")
	}
	if strings.Contains(bt, "state disaster helpline") || strings.Contains(bb, "sachet.ndma.gov.in") {
		t.Errorf("empty state lines must drop the third row and the SACHET link")
	}
}

func TestLegalPagesGlossaryUsesAppSentences(t *testing.T) {
	body := legalRender(t, handlers.AuthConfig{AssetVersion: "test"}, handlers.LegalDisclaimerPage, nil).Body.String()
	start := strings.Index(body, `<dl class="legal-glossary">`)
	if start < 0 {
		t.Fatalf("no legal-glossary list")
	}
	end := strings.Index(body[start:], "</dl>")
	if end < 0 {
		t.Fatalf("legal-glossary list never closes")
	}
	dl := body[start : start+end]

	var wantTerms, wantTexts []string
	for _, e := range service.DisclaimerGlossary() {
		wantTerms = append(wantTerms, e.Terms...)
		wantTexts = append(wantTexts, e.Text)
	}
	var gotTerms, gotTexts []string
	for _, m := range regexp.MustCompile(`(?s)<dt[^>]*>(.*?)</dt>`).FindAllStringSubmatch(dl, -1) {
		gotTerms = append(gotTerms, legalText(t, m[1]))
	}
	for _, m := range regexp.MustCompile(`(?s)<dd[^>]*>(.*?)</dd>`).FindAllStringSubmatch(dl, -1) {
		gotTexts = append(gotTexts, legalText(t, m[1]))
	}
	if !legalEqual(gotTerms, wantTerms) {
		t.Errorf("dt texts = %q, want %q", gotTerms, wantTerms)
	}
	if !legalEqual(gotTexts, wantTexts) {
		t.Errorf("dd texts = %q, want %q", gotTexts, wantTexts)
	}
	if len(gotTexts) < 2 {
		t.Fatalf("glossary has %d dd elements", len(gotTexts))
	}
	threshold := "Needs " + strconv.Itoa(service.IndependentAgreementThreshold) + " people at different spots to confirm it."
	if !strings.Contains(gotTexts[0], threshold) {
		t.Errorf("first dd %q lacks %q", gotTexts[0], threshold)
	}
	if gotTexts[1] != service.GlossaryCountsLead || strings.Contains(gotTexts[1], "Counts places") {
		t.Errorf("second dd = %q, want the counts lead alone", gotTexts[1])
	}

	text := legalText(t, body)
	if regexp.MustCompile(`(?i)confirmed by (\d|n\b)`).MatchString(text) {
		t.Errorf("page uses the older wording confirmed by N")
	}
	if service.ExpiryDuration(service.SeverityMedium) != service.ExpiryDuration(service.SeverityLow) {
		t.Fatalf("medium and low expiry differ, so Most reports is no longer true")
	}
	low := int(service.ExpiryDuration(service.SeverityLow).Hours())
	crit := int(service.ExpiryDuration(service.SeverityCritical).Hours())
	want := "Most reports last " + strconv.Itoa(low) + " hours and critical reports last " + strconv.Itoa(crit) + " hours."
	if !strings.Contains(text, want) {
		t.Errorf("page text lacks %q", want)
	}
	// Amended 2026-10-17 by Phase 3.4 plan 08 (D-31, D-24a): the page now also
	// holds the Policy part, whose new sentence says a Rescue needed report
	// posted before the category was retired keeps its rule "until it fades".
	// The stale wording is still banned in the Disclaimer part, which is the
	// text before the Policy heading.
	disclaimerPart, _, _ := strings.Cut(body, `<h2 id="policy">`)
	if strings.Contains(text, "unless re-confirmed") || strings.Contains(strings.ToLower(legalText(t, disclaimerPart)), "fade") {
		t.Errorf("the Disclaimer part uses the stale unless re-confirmed or fade wording")
	}
}

func TestLegalPagesPublicPrivateCache(t *testing.T) {
	srv, mailer, _ := newE2EServer(t)
	newClient := func() *http.Client {
		jar, err := cookiejar.New(nil)
		if err != nil {
			t.Fatalf("cookie jar: %v", err)
		}
		return &http.Client{
			Jar:           jar,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
		}
	}
	client := newClient()

	fetch := func(c *http.Client, path string) (*http.Response, string) {
		resp, err := c.Get(srv.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp, string(b)
	}

	for _, path := range []string{"/disclaimer", "/policy"} {
		// A fresh visitor per page, so the first visit sets the cookie each time.
		resp, _ := fetch(newClient(), path)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("logged out GET %s = %d, want 200", path, resp.StatusCode)
		}
		if got := resp.Header.Get("Cache-Control"); got != "private, max-age=300" {
			t.Errorf("%s Cache-Control = %q", path, got)
		}
		if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
			t.Errorf("%s Content-Type = %q", path, ct)
		}
		var sawCookie bool
		for _, c := range resp.Cookies() {
			if c.Name == "pinalert_session" {
				sawCookie = true
			}
		}
		if !sawCookie {
			t.Errorf("%s did not set the pinalert_session cookie, so the private cache rule has no reason", path)
		}
	}

	verifySession(t, client, srv, mailer, "legal-reader@example.com")
	for _, path := range []string{"/disclaimer", "/policy"} {
		resp, body := fetch(client, path)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("logged in GET %s = %d, want 200", path, resp.StatusCode)
		}
		if got := resp.Header.Get("Cache-Control"); got != "private, max-age=300" {
			t.Errorf("%s logged in Cache-Control = %q", path, got)
		}
		if strings.Contains(body, "legal-reader@example.com") || strings.Contains(body, "app-header") {
			t.Errorf("%s logged in body holds account data", path)
		}
	}
}

// TestReaderWindowRendersOnNearbyAndSettings proves D-31 end to end: Nearby and
// Settings carry the in app reader window, hidden, holding the very same legal
// text the public pages render, with the Policy anchor once, and no account
// data inside it (R-07, T-34-34, T-34-35).
func TestReaderWindowRendersOnNearbyAndSettings(t *testing.T) {
	srv, mailer, _ := newE2EServer(t)
	const email = "reader-window@example.com"
	client := newVerifiedClient(t, srv, mailer, email)

	public := legalText(t, legalRender(t, handlers.AuthConfig{AssetVersion: "test"}, handlers.LegalPolicyPage, nil).Body.String())
	// The box runs from its opening tag to the Last updated line, which closes
	// the Policy part.
	windowPattern := regexp.MustCompile(`(?s)<div class="app-window__box legal-text" id="reader-box" tabindex="0">(.*?<p class="legal-updated">.*?</p>)`)

	for _, path := range []string{"/", "/settings"} {
		resp, body := getPlacePage(t, client, srv.URL, path)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200", path, resp.StatusCode)
		}
		if n := strings.Count(body, `id="reader-window" hidden`); n != 1 {
			t.Errorf("%s holds %d hidden reader windows, want 1", path, n)
		}
		if n := strings.Count(body, `id="policy"`); n != 1 {
			t.Errorf("%s holds id=policy %d times, want 1", path, n)
		}
		if n := strings.Count(body, "/static/js/reader.js?v="); n != 1 {
			t.Errorf("%s loads reader.js %d times, want 1", path, n)
		}
		inner := windowPattern.FindStringSubmatch(body)
		if inner == nil {
			t.Fatalf("%s: the reader box was not found", path)
		}
		if strings.Contains(inner[1], email) {
			t.Errorf("%s: the reader window holds the account email", path)
		}
		// The window text is the public text: the Disclaimer and Policy bodies
		// the standalone page renders (the Last updated line is in both).
		got := legalText(t, inner[1])
		if !strings.Contains(public, got) {
			t.Errorf("%s: the reader window text is not the text of the public pages", path)
		}
	}
}

// TestTermsVersionFollowsPolicyDate pins D-27: the terms version the first-time
// flow records is the day the Policy shows as last updated, so changing the text
// (and its date) asks everyone to agree again, and changing only one of the two
// fails here. The date is read from the rendered page because the constant that
// holds it is not exported.
func TestTermsVersionFollowsPolicyDate(t *testing.T) {
	rec := legalRender(t, handlers.AuthConfig{AssetVersion: "test"}, handlers.LegalPolicyPage, nil)
	updated := regexp.MustCompile(`(?s)<p class="legal-updated">Last updated (.*?)</p>`).FindStringSubmatch(rec.Body.String())
	if updated == nil {
		t.Fatalf("the Policy page lacks the Last updated line")
	}
	shown, err := time.Parse("2 January 2006", strings.TrimSpace(updated[1]))
	if err != nil {
		t.Fatalf("the Last updated date %q does not parse: %v", updated[1], err)
	}
	version, err := time.Parse("2006-01-02", service.CurrentTermsVersion)
	if err != nil {
		t.Fatalf("CurrentTermsVersion %q is not a YYYY-MM-DD date: %v", service.CurrentTermsVersion, err)
	}
	if !shown.Equal(version) {
		t.Errorf("the Policy says last updated %s but CurrentTermsVersion is %s; change them together (D-27)",
			shown.Format("2006-01-02"), service.CurrentTermsVersion)
	}
}

// TestTextCheckSwitchNeedsTheTermsVersionMoved pins the review fix of
// 2026-11-23 (quick 261123-k2n): the Policy has one text for the built in
// word check and another for OpenAI's service, under one terms version that
// does not follow OPENAI_API_KEY. The two rendered Policies must differ (so
// they are two agreements), and SETUP.md step 7, docs/MODERATION.md and the
// comment beside service.CurrentTermsVersion must each tell the operator to
// move the version and the Policy date together when the key is switched on
// or off once accounts exist.
//
// Amended 2026-12-09 (owner, quick 261210-009): the setup text moved to SETUP.md, so this points there.
func TestTextCheckSwitchNeedsTheTermsVersionMoved(t *testing.T) {
	policyFor := func(on bool) string {
		cfg := handlers.AuthConfig{AssetVersion: "test", Chrome: handlers.Chrome{OpenAITextCheck: on}}
		rec := legalRender(t, cfg, handlers.LegalPolicyPage, nil)
		_, policy, found := strings.Cut(legalText(t, rec.Body.String()), "Policy Rules, privacy and terms")
		if !found {
			t.Fatalf("the rendered page has no Policy part")
		}
		return policy
	}
	if policyFor(false) == policyFor(true) {
		t.Fatalf("the two text checks give the same Policy; this test and SETUP.md step 7 can go")
	}
	for _, c := range []struct{ path, want string }{
		{"../../../SETUP.md", "switching `OPENAI_API_KEY` on or off changes the Policy\n   text: on that day move the Policy \"Last updated\" date and `service.CurrentTermsVersion`\n   together"},
		{"../../../docs/MODERATION.md", "switching `OPENAI_API_KEY` on or off changes the Policy text, and the Policy \"Last updated\"\n  date and `service.CurrentTermsVersion` must move together to that day"},
		{"../../service/profile.go", "switching\n// the key on or off changes the text, so move this version and the Policy\n// date together on that day"},
	} {
		raw, err := os.ReadFile(c.path)
		if err != nil {
			t.Fatalf("read %s: %v", c.path, err)
		}
		flat := func(s string) string { return strings.Join(strings.Fields(strings.ReplaceAll(s, "//", " ")), " ") }
		if !strings.Contains(flat(string(raw)), flat(c.want)) {
			t.Errorf("%s no longer says to move the terms version when the text check is switched", c.path)
		}
	}
}

// TestPolicyNamesProfilesFollowingAndRatings pins the Policy text Phase 9 plan
// 27 added (D-17): an opt in profile, what it shows, the public Followers and
// Following lists, tapped ratings with moderators able to see and remove them,
// private blocks and mutes, and what deleting an account removes. Each phrase
// must be on the rendered page exactly once, inside the Policy part.
//
// Dated note, 2026-10-30, Phase 9 plan 27: this plan does NOT move the Policy
// "Last updated" date or service.CurrentTermsVersion. The standing rule of Phases
// 7.1 and 8, written in SETUP.md step 9, keeps both at their value until the day
// of the first public deploy, when the owner moves them together; that move
// covers these Phase 9 lines too (T-09-93). TestTermsVersionFollowsPolicyDate
// above still holds them equal, so the pin here is equality and no date.
//
// Amended 2026-11-17 (quick 261117-lq0, owner: "use a different sentence or a
// word"): the switch is named Public profile, so the three sentences that named
// Let others follow me name Public profile. Nothing else in them changed.
//
// Amended 2026-11-23 (owner at check 12: "yes build it", quick 261123-k2n):
// the two sentences that name OpenAI show only when OPENAI_API_KEY is set, so
// this test renders with the OpenAI check on. The word check wording is pinned
// in TestPolicyNamesTheTextCheckThatRuns.
//
// Amended 2026-12-01 (owner, quick 261201-jle): every profile is public, so the
// sentences that named the Public profile switch say that, in few words, and the
// Policy date and the terms version moved together to 2026-12-01.
//
// Amended 2026-12-02 (owner, quick 261202-fal: "everything should be there for
// all accounts"): anyone signed in can follow anyone, whatever the reporter tag,
// so the Policy says that and no longer ties following to the Reliable reporter
// tag; the Policy date and the terms version moved together to 2026-12-02.
//
// Amended 2026-12-09 (owner, quick 261210-009): the setup text moved to SETUP.md, so this points there.
func TestPolicyNamesProfilesFollowingAndRatings(t *testing.T) {
	rec := legalRender(t, handlers.AuthConfig{AssetVersion: "test", Chrome: handlers.Chrome{OpenAITextCheck: true}}, handlers.LegalPolicyPage, nil)
	text := legalText(t, rec.Body.String())
	_, policy, found := strings.Cut(text, "Policy Rules, privacy and terms")
	if !found {
		t.Fatalf("the rendered page has no Policy part")
	}
	for _, phrase := range []string{
		"Profiles, following and ratings",
		"Every profile is public. It shows your name, username, home area, stars, the month and year you joined, finished reports, followers and following, and anyone signed in can find you in search. Your reports from the last 30 days show on your profile.",
		// Amended 2026-11-23 (owner, Phase 9 check 1): finished reports open on a profile.
		"A report that has ended shows its words, a rough area and the date it ended, and opens with its comments.",
		"moderators and people whose username is still being checked appear only as a number, never by name",
		"Anyone signed in can follow you, unless one of you blocked the other.",
		"You can turn on Notify me for someone you follow",
		// Amended 2026-12-07 (quick 261207-imq, owner: "yes add it, bell only"):
		// a new follower is told in the bell, never on the phone. The terms
		// version and the Policy date do not move (precedent: quick 261127-qub).
		"When someone starts following you, Pinalert tells you in the bell, never on your phone.",
		// Amended 2026-12-07 (owner: "it should just say liked your comment"; quick 261207-niy):
		// a like on someone's comment is told in the bell with the liker's
		// username, never on the phone. Terms version and Policy date do not move.
		"When you like someone's comment, Pinalert tells them in the bell with your username, never on their phone.",
		"give you one to five stars",
		"Moderators can see who gave which rating, by username, and remove abusive ratings.",
		"Blocks and mutes are private.",
		"your follows, blocks, mutes, Notify me choices and the ratings you gave and received are removed",
		"The ratings you give, each with the person rated, the stars and the time.",
		// Review fix WR-T03, 2026-10-30: the Name goes to OpenAI too.
		"When you set or change your name, it is checked by the same service. Only the name is sent, never your account, your sign in, your network address or your location. A name the check refuses, or cannot finish checking, is not shown.",
		"Report, comment, username and name checks: OpenAI, as described above.",
		// Review fix WR-T04, 2026-10-30: every item Phase 9 stores.
		// Amended 2026-12-01 (owner, quick 261201-jle): old profile_off rows are
		// kept, so their reason stays named.
		"When a follow ends, it is kept with the time it ended and why (unfollowed, removed, blocked, could not be followed, tag lost before 2 December 2026, or profile switched off before December 2026) until you delete your account.",
		"Follows are public. Blocks, mutes and ended follows are private.",
		"When your profile became public.",
		"When you remove your own rating it stops counting, but the rating stays stored and a moderator can still see it.",
		"If a moderator removes every rating you gave, your account can no longer rate, for good, and that is kept with the moderator and the time.",
		"The name of the area, never the square, is also shown on your profile.",
		// Amended 2026-11-17 (quick 261117-lq0 review): the name is shown while
		// the profile is public, and following needed the Reliable reporter tag then
		// (anyone since 2026-12-02), so this item does not tie the name to following.
		"Your name, which is shown on your profile.",
	} {
		if n := strings.Count(policy, phrase); n != 1 {
			t.Errorf("the Policy holds %q %d times, want exactly once", phrase, n)
		}
	}
	for _, gone := range []string{"Public profile", "profile is off", "switched on", "While it is on", "While your profile is off", "only if your profile is public", "only while you hold the Reliable reporter tag"} {
		if strings.Contains(policy, gone) {
			t.Errorf("the Policy still holds %q", gone)
		}
	}
}

// TestPolicyNamesTheTextCheckThatRuns pins the two ways the Policy describes
// the text check (quick 261123-k2n, owner at Phase 4 check 12 on 2026-11-23:
// "yes build it"). With no OPENAI_API_KEY Pinalert checks the text itself and
// says nothing is sent to another service; with the key set the OpenAI
// sentences are the ones written before, unchanged. Each state's sentences
// are on the page exactly once and the other state's are absent, and the
// rules list reads the same in both.
func TestPolicyNamesTheTextCheckThatRuns(t *testing.T) {
	wordCheck := []string{
		"Every report's description is checked automatically by Pinalert itself, against lists of abusive words. Nothing is sent to another service for this check.",
		"Comments are checked the same way before others see them. Clearly hateful, harassing or sexual text is refused, and a comment whose check can't finish waits, seen only by you, until it does. A flag on a comment never hides it by itself.",
		"Usernames are checked the same way when you choose or change one. A username the check calls clearly hateful, harassing or sexual is refused.",
		"When you set or change your name, it is checked the same way. A name the check refuses, or cannot finish checking, is not shown.",
		"A comment is checked the same way as a report. When the check finishes on a comment, its result, its scores and which check gave them are kept with the comment.",
		"the check's result, its scores and which check gave them, without the report text.",
		"Report, comment, username and name checks: no other service. Pinalert checks the text itself, as described above.",
	}
	openAI := []string{
		"Every report's description is checked automatically by OpenAI's moderation service. Only the description is sent, never your account, your sign in, your network address or your location. OpenAI documents no retention and no training use for moderation requests.",
		"Comments are checked by the same service before others see them. Only the comment is sent, never your account, your sign in, your network address or your location.",
		"Usernames are checked by the same service when you choose or change one. Only the username is sent, never your account, your sign in, your network address or your location.",
		// Amended 2026-12-01 (owner, quick 261201-jle): every profile is public, so
		// the sentence starts from setting or changing the name.
		"When you set or change your name, it is checked by the same service. Only the name is sent, never your account, your sign in, your network address or your location.",
		"A comment is checked by the same service as a report. When the check finishes on a comment, its result, its scores and which model gave them are kept with the comment.",
		"the check's result, its scores and which model gave them, without the report text.",
		"Report, comment, username and name checks: OpenAI, as described above.",
	}
	rules := []string{
		"Clearly hateful, harassing or sexual text is rejected, and nothing is stored.",
		"Text made of random characters with no real words is always rejected.",
		"Borderline text is posted, and a moderator may look at it.",
	}
	for _, c := range []struct {
		name          string
		on            bool
		want, absent  []string
		mustNotNameAI bool
	}{
		{"no key: the built in word check", false, wordCheck, openAI, true},
		{"key set: OpenAI", true, openAI, wordCheck, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			cfg := handlers.AuthConfig{AssetVersion: "test", Chrome: handlers.Chrome{OpenAITextCheck: c.on}}
			rec := legalRender(t, cfg, handlers.LegalPolicyPage, nil)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			_, policy, found := strings.Cut(legalText(t, rec.Body.String()), "Policy Rules, privacy and terms")
			if !found {
				t.Fatalf("the rendered page has no Policy part")
			}
			for _, phrase := range append(append([]string{}, c.want...), rules...) {
				if n := strings.Count(policy, phrase); n != 1 {
					t.Errorf("the Policy holds %q %d times, want exactly once", phrase, n)
				}
			}
			for _, phrase := range c.absent {
				if strings.Contains(policy, phrase) {
					t.Errorf("the Policy holds %q, which belongs to the other check", phrase)
				}
			}
			if c.mustNotNameAI && strings.Contains(policy, "OpenAI") {
				t.Errorf("with no key the Policy still names OpenAI")
			}
		})
	}
}
