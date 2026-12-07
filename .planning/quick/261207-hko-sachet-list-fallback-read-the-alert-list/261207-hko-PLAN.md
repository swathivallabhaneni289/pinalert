---
quick_id: 261207-hko
slug: sachet-list-fallback-read-the-alert-list
date: 2026-12-07
type: quick
phase: quick-261207-hko
plan: 01
wave: 1
depends_on: []
autonomous: true
requirements: [QUICK-261207-HKO]
files_modified:
  - internal/official/testdata/sachet_list_page.html
  - internal/official/listpage.go
  - internal/official/listpage_test.go
  - internal/official/sachet.go
  - internal/official/rss.go
  - docs/OFFICIAL-ALERTS.md

estimate:
  tokens: 60000
  raw_tokens: 60000
  tasks: 2
  confidence: low

must_haves:
  truths:
    - "When the SACHET list address answers the HTML alert page (Content-Type text/html), FetchList returns its alerts in page order, each with the id from its FetchXMLFile link, the link text as title and the date under it, so new India alerts flow into the refresher again"
    - "When the list address answers RSS with an xml Content-Type, FetchList reads it exactly as before; sachet_test.go and every other existing test file are unchanged and pass"
    - "A list body that is neither RSS nor the HTML page, or whose Content-Type disagrees with its format, fails with an error wrapping ErrParse and ErrorClass parse; the error text holds no URL and no body text"
    - "Only FetchXMLFile links on the SACHET host (or root relative) become items; the page's header link to rss_india.xml and links to any other host or path never do; the item link is never requested, only its identifier"
    - "Reading the page is bounded: the existing 1 MiB list body cap, at most ListMaxItems (500) items, a linear time scan, and no new module dependency"
    - "An HTML item carries no issuer, so ParseCAP's existing fallback (cap.go, IssuerLabel empty means the CAP sender) names the issuer"
  artifacts:
    - path: internal/official/listpage.go
      provides: "ParseListPage, ListMaxItems, listRoot (format sniff), sachetHost"
    - path: internal/official/listpage_test.go
      provides: "Pure parser and httptest FetchList tests for both formats and the refusals"
    - path: internal/official/testdata/sachet_list_page.html
      provides: "The live page of 2026-12-07 trimmed to three alerts, verbatim"
    - path: internal/official/sachet.go
      provides: "FetchList choosing the reader from the body; get accepting html for the list request only"
  key_links:
    - from: internal/official/sachet.go
      to: internal/official/listpage.go
      via: "FetchList calls listRoot on the body, then ParseListPage for an html root or ParseRSS for an rss root"
    - from: internal/official/listpage.go
      to: internal/official/rss.go
      via: "Item, parseRSSDate and ErrParse are reused unchanged"
    - from: internal/official/listpage.go
      to: internal/official/cap.go
      via: "CleanText with HeadlineMaxRunes on the title; IssuerLabel left empty so ParseCAP falls back to the sender"
    - from: internal/official/refresher.go
      to: internal/official/sachet.go
      via: "sachetFetcher.Fetch calls FetchList unchanged; its AnomalyFloor check still turns an empty list after a full one into a failure"
---

# Quick 261207-hko: SACHET list fallback, read the alert list from RSS or the HTML page

<objective>
Since 2026-12-03 02:22 IST the SACHET list address
(https://sachet.ndma.gov.in/cap_public_website/rss/rss_india.xml) answers 200 with
`text/html;charset=UTF-8` and a styled HTML list of about 100 alerts, even when asked for RSS.
Every refresh now fails with `official: feed=sachet refresh failed class=parse`, so the live site
shows no new India alerts. The CAP files behind each alert (`/cap_public_website/FetchXMLFile?identifier=N`)
still answer CAP 1.2 as `text/xml` and parse as before; only the list changed, and the government
may switch the RSS back.

Owner decision (2026-12-07, "yes do that"): read BOTH formats. RSS as today when the body is RSS,
the HTML list when the body is that page, and a body that is neither stays ErrParse.

## ORCHESTRATOR AMENDMENT (2026-12-07, overrides every conflicting line below)

The Content-Type no longer has to agree with the format. The owner wants the list read "either
way", and the server now labels this address `text/html`, so a restored RSS feed may well arrive as
`text/html` too. The agreement guard protects nothing (both readers are bounded, and an HTML page
with no alert links gives zero items, which the refresher's AnomalyFloor already treats as a
failure after a good run). New rule for the LIST request only:
- `get` for the list accepts a Content-Type naming `xml` or `html`; any other type (JSON, plain
  text, none) is still refused with parseError("unexpected content type") before parsing. The CAP
  fetch still accepts `xml` only, unchanged.
- The body alone picks the reader: an `rss` root goes to ParseRSS, an `html` root goes to
  ParseListPage, whichever of the two accepted types labels it. Any other root (Atom `feed`,
  plain text, JSON, empty) is parseError("unknown list format").
- Tests change accordingly:
  - In TestFetchListRefusesOtherBodies drop the two "disagree" subtests (text/html with a feed root
    meaning RSS, text/xml with the HTML page). Keep: text/html `Service Unavailable` (unknown list
    format), application/json with a JSON body (unexpected content type), text/xml with an Atom
    `<feed>` root (unknown list format). Same ErrorClass, errors.Is and no URL or body text checks.
  - Add TestFetchListReadsRSSLabelledHTML: rss_head.xml served with `Content-Type: text/html`
    gives the same 5 items as the xml labelled case. Add one subtest that the HTML page fixture
    served as `text/xml` is read too (3 items).
  - sachet_test.go may change in exactly one place: the TestClientErrorClasses case "not an xml
    content type" (RSS body labelled text/html, expecting parse) no longer holds for the list.
    Change that case to serve the same RSS body as `application/json`, rename it "not an xml or
    html content type", keep the expected class "parse", and put a one line dated comment above it:
    `// Amended 2026-12-07 (quick 261207-hko, owner: read the list either way): text/html is now a list type.`
    No other line of sachet_test.go or any other existing test file changes. The Task 1 done check
    `git diff --quiet $BASE -- internal/official/sachet_test.go` is replaced by: `git diff $BASE --
    internal/official/sachet_test.go` shows only that case and its comment.
- Doc comments and the docs line say: the list may arrive as RSS or as an HTML page; the body
  picks the reader; the Content-Type must name xml or html. Drop "its content type must agree".

Purpose: restore India alerts without loosening any existing bound.
Output: a pure HTML list parser, FetchList choosing its reader from the body, tests on a verbatim
trimmed copy of the live page, and one dated docs line.
</objective>

## How the format is chosen (and why)

The body picks the reader; the Content-Type must agree with it.

- `listRoot(body)` runs the standard `encoding/xml` tokenizer over the body only until the first
  start element and returns its local name lowercased: `rss` for the RSS feed (after the
  `<?xml?>` and `<?xml-stylesheet?>` lines), `html` for the page (also after a `<!DOCTYPE html>`),
  and empty for anything else (plain text, JSON, a syntax error before any element). This was
  probed against both real fixtures on 2026-12-07: the page gives `html`, `rss_head.xml` gives `rss`,
  `this is not xml` and `{"a":1}` give nothing.
- Why the body and not the Content-Type alone: the header is exactly what broke (the server ignores
  Accept and labels the list itself), so it is not trusted to name the format.
- Why the header must still agree: it stays a second guard. An `rss` root needs a type naming `xml`
  (unchanged rule), an `html` root needs a type naming `html`. A JSON or plain text answer is refused
  before its body is read, and an RSS body labelled `text/html` stays a parse error, which the
  existing `TestClientErrorClasses` case "not an xml content type" pins and must keep passing
  unchanged. Known trade: if SACHET ever serves real RSS labelled `text/html`, it is refused as today.
- An HTML page with no alert links parses to zero items with no error, like an empty RSS channel. The
  refresher already treats an empty answer after a success of 10 or more items as a failure
  (`AnomalyFloor`, internal/official/refresher.go around line 322), so a maintenance page cannot
  quietly empty the alerts.

## Repo rules for the executor (copy into every step)

- No Python anywhere: no scripts, no one liners. Use the Edit tool, shell tools or `go run`.
- No images in the repo.
- No long dashes (em or en) in any new prose, comments, test strings or docs.
- Commits are path limited: `git add -- <paths>` then `git commit -m "<msg>" -- <paths>`. Never
  `git add -A`, never `git add .`. Every commit message ends with the exact trailer line
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
- Do not edit `.planning/STATE.md`, `.planning/ROADMAP.md` or `.planning/REQUIREMENTS.md`. Never push.
- Tests run with `env -u DATABASE_URL` so every database test skips. Never set DATABASE_URL, and
  never point it at `pinalert_test` or at any database you did not create. Do not run the full
  database gate: the orchestrator runs it afterwards on its own scratch database.
- Before Task 1, record the starting commit: `BASE=$(git rev-parse HEAD)`. The final checks diff
  against it.

<execution_context>
@~/.claude/gsd-core/workflows/execute-plan.md
@~/.claude/gsd-core/templates/summary.md
</execution_context>

<context>
@.claude/CLAUDE.md
@internal/official/rss.go
@internal/official/sachet.go
@internal/official/sachet_test.go
@internal/official/cap.go
@internal/official/testdata/rss_head.xml

Interfaces the executor builds on (all in package `official`, unchanged unless a task says so):
- rss.go: `ErrParse`, `ValidGUID(s string) bool`, `type Item struct { GUID, Title, Link, IssuerLabel string; PubDate time.Time }`, `ParseRSS(r io.Reader) ([]Item, error)`, unexported `parseRSSDate(s string) time.Time` (RFC1123 and RFC1123Z, zero time on failure).
- cap.go: `CleanText(s string, maxRunes int) string`, `HeadlineMaxRunes = 400`; ParseCAP sets `v.IssuerLabel = v.Sender` when the item's IssuerLabel is empty (around line 228).
- sachet.go: `sachetBaseURL`, `sachetRSSPath`, `sachetCAPPath = "/cap_public_website/FetchXMLFile"`, `RSSMaxBytes = 1 << 20`, unexported `get(ctx, target, timeout, maxBytes, headers)` with the xml Content-Type check at line 230, `parseError(msg)`, `FetchList(ctx, etag, lastModified) (ListResult, error)`, `FetchCAPs`.
- Test helpers already in the package: `fixture(t, name)` (cap_test.go), `testClient(base, cfg)` and `serveXML(w, body)` (sachet_test.go).
- Fixture source (outside the repo, absolute): /private/tmp/claude-501/s/262501309273/scratchpad/sachet/sachet_list_page.html, sha256 b4d759a2d0d05d8a0645a8f72cd6bdb2d514d65e08dabb78b816f327ceaa4db4. Each alert in it is a `<dd>` holding `<a href="https://sachet.ndma.gov.in/cap_public_website/FetchXMLFile?identifier=N">TITLE</a>` followed by a `<dt>` holding `<span class="comments">Mon, 07 Dec 2026 06:25:47 GMT</span>`. The page header holds a link to rss_india.xml itself.
</context>

<tasks>

<task type="tracer">
  <name>Task 1: End to end, FetchList reads the HTML alert page and its first alert's CAP message is fetched</name>
  <files>internal/official/testdata/sachet_list_page.html, internal/official/listpage.go, internal/official/sachet.go, internal/official/listpage_test.go</files>
  <precondition>The fixture source /private/tmp/claude-501/s/262501309273/scratchpad/sachet/sachet_list_page.html exists with sha256 b4d759a2d0d05d8a0645a8f72cd6bdb2d514d65e08dabb78b816f327ceaa4db4; if it is missing, stop and report.</precondition>
  <action>
Record BASE first (see Repo rules).

1. Fixture. Copy the page verbatim with `cp /private/tmp/claude-501/s/262501309273/scratchpad/sachet/sachet_list_page.html internal/official/testdata/sachet_list_page.html`. Do not edit it (the sha256 must match).

2. New file internal/official/listpage.go, pure parsing, standard library only (bytes, encoding/xml, errors or fmt, html, io, net/url, regexp, strings). Do not import the logging package: the package comment says the package never logs. Contents:
   - `const sachetHost = "sachet.ndma.gov.in"` and `const ListMaxItems = 500` with a comment: the live page holds 100 alerts; 500 leaves room and bounds the work on a hostile page.
   - `func listRoot(body []byte) string`: an encoding/xml Decoder over a bytes.Reader, calling Token until the first xml.StartElement and returning strings.ToLower of its Name.Local; any Token error (including EOF before an element) returns the empty string. It never reads past the first element.
   - `func ParseListPage(r io.Reader) ([]Item, error)`: doc comment says it reads the SACHET India list as the HTML page served since 2026-12-03, in page order, and that an item whose identifier is not a valid id is kept as read so FetchCAPs refuses and counts it, as ParseRSS does. Read the body through io.LimitReader at RSSMaxBytes plus one byte; a read error or a body over RSSMaxBytes is an error wrapping ErrParse (fixed words only, for example `list page: body too large`). If listRoot is not `html`, return an error wrapping ErrParse (`list page: not an html page`).
   - The scan: two package level regexps compiled once with the case insensitive and dot matches newline flags. The first matches an opening a tag that carries an href in double or single quotes, then the link text non greedily up to the closing a tag. The second matches a span tag whose class attribute is `comments` (double or single quotes) and captures its text up to the closing span tag. Go's regexp is RE2, linear time, so a hostile page cannot make it backtrack; say so in a comment.
   - For each anchor match in order: html.UnescapeString the href, then url.Parse; skip on error. It is an alert link only when the path equals sachetCAPPath exactly, the scheme is empty, http or https, and the host is empty (root relative) or equals sachetHost ignoring case. Every other link is ignored, including the header link to rss_india.xml and the same path on another host.
   - For an alert link build an Item: GUID is strings.TrimSpace of the url Query value `identifier` (kept even when it fails ValidGUID; never validated or rejected here). Title is the link text with any inner tags removed, html.UnescapeString applied, runs of whitespace joined to single spaces (strings.Fields then a single space join), then CleanText with HeadlineMaxRunes. Link is CleanText of the unescaped href with 300 runes (kept for the record only, never requested, same as ParseRSS). IssuerLabel stays empty: the page has no author, and ParseCAP falls back to the CAP sender. PubDate is the text of the first comments span found after the end of this alert link and before the start of the next alert link (or the end of the body), html.UnescapeString then parseRSSDate; no span in that range gives the zero time. Bounding the search this way means an alert without a date never takes the next alert's date.
   - Stop once ListMaxItems items are collected (collect one extra alert link position if needed so the last kept item's date range is still bounded correctly). Return the items in page order. A page with zero alert links gives zero items and a nil error.

3. internal/official/sachet.go:
   - Define sachetBaseURL as `"https://" + sachetHost` (the existing test still pins the full value).
   - Change get so the caller names the Content-Type words it accepts: add a final parameter (for example `types []string`); the check at line 230 passes when the lowercased Content-Type contains any of them, and otherwise returns the same parseError("unexpected content type"). fetchCAPOnce passes only `xml`, so CAP behaviour is unchanged.
   - FetchList passes `xml` and `html`, and adds an Accept entry to its headers map (get applies the map after its default, so it overrides): `application/rss+xml, application/xml, text/xml, text/html;q=0.5`, so a server that still negotiates prefers RSS while the page is honestly accepted.
   - After the existing 304 handling, choose the reader from the body: listRoot of the body; for `rss` the lowercased Content-Type must contain `xml`, then ParseRSS as today; for `html` it must contain `html`, then ParseListPage; a mismatch returns parseError("unexpected content type"); any other root returns parseError("unknown list format"). Error texts are fixed words only, never the body or a URL.
   - Update the FetchList and ListResult doc comments and the file header line about the list: the list arrives as RSS or, since 2026-12-03, as an HTML page; the body picks the reader and the Content-Type must agree; the link in either is never followed.

4. New file internal/official/listpage_test.go (package official, pure, no database), with a short comment that sachet_list_page.html is the live page of 2026-12-07 trimmed to three alerts, verbatim:
   - TestParseListPageFixture: ParseListPage on the fixture gives exactly 3 items in order with GUIDs 1796624498238028, 1796546657521014, 1796546747575011; item 0's Title equals the full Hindi link text copied byte for byte from the fixture; item 1's Title is `Avalanche with low danger level is likely to occur above 2800 metres over Chamba, Kinnaur, Kullu, Lahul and Spiti in next 24 hours.`; PubDates are 2026-12-07 06:25:47, 2026-12-06 09:37:39 and 2026-12-06 08:54:19, all UTC; every IssuerLabel is empty; no item's GUID is empty and no item's Link contains `rss_india.xml` (the header link is not an item).
   - TestFetchListReadsTheHTMLPage (the end to end path): an httptest server that, on sachetRSSPath, records the request's Accept header and serves the fixture with Content-Type `text/html;charset=UTF-8` and no ETag or Last-Modified, and on sachetCAPPath records the request URI and serves testdata/cap_cwc_flood.xml through serveXML. FetchList with empty validators gives 3 items with the fixture GUIDs in order and NotModified false. The recorded Accept starts with `application/rss+xml` and contains `text/html`. Then FetchCAPs on the first item gives one result with Err nil and Kept true, Version.GUID equal to 1796624498238028, a non empty Version.IssuerLabel (the sender fallback), and exactly one CAP request whose URI is `/cap_public_website/FetchXMLFile?identifier=1796624498238028` on the test server (the page's sachet.ndma.gov.in link was not followed).

Commit: `git add -- internal/official/testdata/sachet_list_page.html internal/official/listpage.go internal/official/listpage_test.go internal/official/sachet.go` then `git commit -m "fix(quick-261207-hko): read the SACHET alert list from the HTML page as well as RSS" -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>" -- internal/official/testdata/sachet_list_page.html internal/official/listpage.go internal/official/listpage_test.go internal/official/sachet.go`.
  </action>
  <verify>
    <automated>shasum -a 256 internal/official/testdata/sachet_list_page.html | grep -q b4d759a2d0d05d8a0645a8f72cd6bdb2d514d65e08dabb78b816f327ceaa4db4 && go build ./... && go vet ./internal/official/ && env -u DATABASE_URL go test ./internal/official/ -run 'TestParseListPageFixture|TestFetchListReadsTheHTMLPage' -count=1 -v && env -u DATABASE_URL go test ./internal/official/ -count=1</automated>
  </verify>
  <done>The two new tests pass; the whole package test run passes with database tests skipped; `grep -c 'ParseListPage(' internal/official/sachet.go` is at least 1 [HEAD=0 EXPECT>=1]; `git diff --quiet $BASE -- internal/official/sachet_test.go internal/official/cap_test.go go.mod go.sum` exits 0 (no existing test and no module file changed); the commit holds exactly the four paths.</done>
</task>

<task type="auto" tdd="true">
  <name>Task 2: Pin the edges (links elsewhere, ids, entities, dates, item cap, refusals, RSS unchanged) and add the dated docs line</name>
  <files>internal/official/listpage_test.go, internal/official/listpage.go, internal/official/sachet.go, internal/official/rss.go, docs/OFFICIAL-ALERTS.md</files>
  <behavior>
    - TestListRoot: rss_head.xml gives rss; the page fixture gives html; a body starting with a DOCTYPE line and an uppercase HTML tag gives html; plain text, JSON and an empty body give the empty string.
    - TestParseListPageLinks on a page built inline in the test, holding in this order: the header link to https://sachet.ndma.gov.in/cap_public_website/rss/rss_india.xml; the CAP path on https://evil.example with a valid identifier; https://sachet.ndma.gov.in/cap_public_website/other?identifier=1796000000000001; a javascript scheme href; an uppercase A tag with an uppercase HREF in single quotes to the CAP path on the SACHET host; a root relative /cap_public_website/FetchXMLFile?identifier=1796000000000003 link; a CAP link whose query is identifier=1796000000000004&amp;x=1 with a title holding `&amp;`, `&#39;`, a nested b tag and a line break; a CAP link with identifier=abc; a CAP link with no date span before the next alert, followed by one whose date is present. Expect only the CAP links on the SACHET host or root relative as items, in page order; the amp case gives GUID 1796000000000004 and the title `A & B's flood warning` (single spaced, tag gone); the abc item is kept with GUID abc and ValidGUID false; the dateless item has a zero PubDate and the next item keeps its own date.
    - TestParseListPageItemCap: ListMaxItems is 500; a generated page with ListMaxItems plus 5 alerts gives exactly ListMaxItems items, the first and the last kept GUIDs as expected.
    - TestParseListPageRefuses: the RSS fixture, an empty body and a body of `<html>` padded past RSSMaxBytes each give an error that errors.Is ErrParse; a page with an empty dl list gives zero items and nil error.
    - TestFetchListStillReadsRSS: rss_head.xml served by serveXML gives 5 items, the first GUID 1792916961451006 with IssuerLabel IMD Thiruvananthapuram.
    - TestFetchListRefusesOtherBodies (subtests): text/html with `Service Unavailable`; text/html with a feed root; text/xml with the HTML page fixture (format and type disagree); application/json with a JSON body; text/xml with a feed root. Each FetchList error has ErrorClass parse, errors.Is ErrParse, and its text holds neither the server URL nor any body text.
  </behavior>
  <action>
Write the behaviour above as tests in internal/official/listpage_test.go first and run them. Where one fails, fix internal/official/listpage.go (or FetchList in internal/official/sachet.go) so it holds, without changing any rule fixed in Task 1 and without touching sachet_test.go or any other existing test file. Build the inline pages and the generated cap page with strings.Builder in Go; GUIDs for the generated page are 1000000000000000 plus the index so all pass ValidGUID.

Then the words:
- internal/official/rss.go: in the package comment, change the second sentence so it names listpage.go as pure parsing too (this file, listpage.go and cap.go are pure parsing; sachet.go is the bounded HTTP client that feeds them). Keep the sentence that the package never logs and callers log closed error words only, word for word. Change nothing else in rss.go.
- docs/OFFICIAL-ALERTS.md, section "How alerts are fetched": add one dated line after the "Two steps, always." paragraph, few words, for example: Since 2026-12-03 the list address answers an HTML page instead of RSS. Pinalert reads both: the body picks the reader, its content type must agree, and the page's issuer comes from the CAP sender (quick 261207-hko, 2026-12-07). No long dashes.

Commit the paths this task changed, path limited, with the message `test(quick-261207-hko): pin the SACHET list page edges and note the HTML list in the docs` and the exact trailer line as a second -m, listing each changed path after `--` (internal/official/listpage_test.go, internal/official/rss.go, docs/OFFICIAL-ALERTS.md, plus internal/official/listpage.go and internal/official/sachet.go only if they changed).

Write .planning/quick/261207-hko-sachet-list-fallback-read-the-alert-list/261207-hko-SUMMARY.md last; do not commit it (the orchestrator commits planning docs). In it say the fixture is verbatim and trimmed, name the known trade (real RSS labelled text/html is still refused, as the existing test pins), and that no live call was made.
  </action>
  <verify>
    <automated>go build ./... && go vet ./internal/official/ && env -u DATABASE_URL go test ./internal/official/ -run 'ListRoot|ListPage|FetchList' -count=1 -v && env -u DATABASE_URL go test ./internal/official/ -count=1</automated>
  </verify>
  <done>All new tests pass and the whole package passes with database tests skipped. Gates, run from the repo root: `git diff --quiet $BASE -- internal/official/sachet_test.go internal/official/cap_test.go internal/official/refresher.go go.mod go.sum` exits 0 [HEAD=clean EXPECT=exit 0]; `grep -c 'Since 2026-12-03' docs/OFFICIAL-ALERTS.md` [HEAD=0 EXPECT==1]; `grep -c 'never logs' internal/official/rss.go` [HEAD=1 EXPECT==1]; `grep -v '^[[:space:]]*//' internal/official/listpage.go | grep -c '"log"'` [HEAD=file absent EXPECT==0]; `grep -n -e $'\xe2\x80\x94' -e $'\xe2\x80\x93' internal/official/listpage.go internal/official/listpage_test.go internal/official/sachet.go internal/official/rss.go docs/OFFICIAL-ALERTS.md` prints nothing [HEAD=0 matches in the existing files EXPECT 0 matches]; `git status --porcelain` shows no staged or modified tracked file outside this plan's paths.</done>
</task>

</tasks>

<threat_model>
## Trust Boundaries

| Boundary | Description |
|----------|-------------|
| SACHET list page to the server | Untrusted HTML from an outside host; its links, titles and dates are attacker controllable if the host or the path is compromised |
| Parsed item to the CAP request | Only the identifier crosses into a request, on the fixed host |
| Stored title to the browser | Title text is shown to readers |

## STRIDE Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation Plan |
|-----------|----------|-----------|----------|-------------|-----------------|
| T-hko-01 | Spoofing / Tampering | ParseListPage link filter | high | mitigate | Only links whose path is exactly sachetCAPPath on sachetHost (or root relative) become items; the link is never requested; fetchCAP still builds the address on the constant base from a guid that passed ValidGUID; tested in TestParseListPageLinks and the tracer's recorded CAP URI |
| T-hko-02 | Denial of service | ParseListPage scan | medium | mitigate | Body capped at RSSMaxBytes (1 MiB) in get and again in ParseListPage; RE2 regexps are linear time; at most ListMaxItems (500) items; CAPPerRun (40) still bounds CAP requests per run |
| T-hko-03 | Information disclosure | FetchList errors | low | mitigate | parseError carries fixed words only ("unexpected content type", "unknown list format"); TestFetchListRefusesOtherBodies checks the text holds no URL and no body text |
| T-hko-04 | Tampering (XSS) | Item.Title from the page | medium | mitigate | Inner tags stripped, entities decoded, then CleanText (control and direction override characters removed, 400 rune cap); the browser draws feed text with textContent only (docs/OFFICIAL-ALERTS.md) |
| T-hko-05 | Denial of service (data) | A maintenance or error HTML page | medium | mitigate | A page with no alert links gives zero items; the refresher's AnomalyFloor turns an empty list after a success of 10 or more items into a recorded failure, so alerts are not quietly emptied; a non html, non rss body is ErrParse |
| T-hko-SC | Tampering | npm/pip/cargo installs | low | accept | No package installs: standard library only, go.mod and go.sum unchanged (gated by git diff against BASE) |
</threat_model>

<verification>
From the repo root, with no DATABASE_URL in the environment:
- `go build ./...`
- `go vet ./internal/official/`
- `env -u DATABASE_URL go test ./internal/official/ -count=1` (database tests skip; parsing and httptest tests run)
- `git diff --quiet $BASE -- internal/official/sachet_test.go internal/official/cap_test.go go.mod go.sum` exits 0
- `git log --format=%B -2 | grep -c 'Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>'` is 2
The full database gate is not run here; the orchestrator runs it on its own scratch database.
</verification>

<success_criteria>
- The HTML page fixture yields 3 items with the right ids, titles (Hindi included) and UTC dates; the header rss_india.xml link is never an item.
- FetchList reads the HTML page (text/html) and RSS (xml) bodies, and refuses anything else, or a format and type that disagree, with ErrorClass parse.
- The tracer test fetches the first page alert's CAP message from the test server by identifier only, kept, with the issuer from the CAP sender.
- Every existing test file is unchanged and passes; go.mod and go.sum are unchanged; no logging import in the new file.
- docs/OFFICIAL-ALERTS.md has one dated line about the HTML list; no long dashes anywhere new.
- Two path limited commits, each ending with the exact trailer line; nothing pushed.
</success_criteria>

<output>
Create `.planning/quick/261207-hko-sachet-list-fallback-read-the-alert-list/261207-hko-SUMMARY.md` when done (not committed by the executor).
</output>
