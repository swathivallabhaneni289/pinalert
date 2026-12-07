---
quick_id: 261207-hko
slug: sachet-list-fallback-read-the-alert-list
status: complete
date: 2026-12-07
commits: 2
plan_head_before: 5e6e4b4b4ad244f73e63ae030b6d2a6b7e70a426
plan_head_after: 880db8f9
actuals:
  tasks: 2
  commits: 2
---

# Quick 261207-hko: SACHET list fallback, read the alert list from RSS or the HTML page

## What changed

Since 2026-12-03 the SACHET list address answers an HTML page instead of RSS, so every refresh failed with a parse error and no new India alerts came in. Pinalert now reads the list either way. The body picks the reader: an `rss` root goes to the old RSS reader, an `html` root goes to a new page reader, and any other body is a parse error ("unknown list format"). Only the content type is checked first: for the list it must name xml or html, so JSON or plain text is refused before the body is read. The CAP request still accepts xml only.

## Commits

- 4c5b652e fix(quick-261207-hko): read the SACHET alert list from the HTML page as well as RSS
- 880db8f9 test(quick-261207-hko): pin the SACHET list page edges and note the HTML list in the docs

## Files

- internal/official/listpage.go (new): `listRoot`, `ParseListPage`, `ListMaxItems` (500), `sachetHost`. Standard library only, no logging.
- internal/official/sachet.go: `get` takes the accepted content type words; `FetchList` sends an Accept that prefers RSS and picks the reader from the body; `sachetBaseURL` is built from `sachetHost`.
- internal/official/listpage_test.go (new): fixture parse, the end to end path (list page, then the first alert's CAP message fetched by identifier only on the test server), root sniffing, link filtering, item cap, refusals, RSS unchanged, RSS labelled html, page labelled xml.
- internal/official/testdata/sachet_list_page.html (new): the live page of 2026-12-07 trimmed to three alerts, copied verbatim (sha256 b4d759a2...a4db4 checked after the copy).
- internal/official/rss.go: package comment names listpage.go as pure parsing too. Nothing else.
- docs/OFFICIAL-ALERTS.md: one dated line about the HTML list.
- internal/official/sachet_test.go: one amended case, see below.

## How the page is read

Alert links are only `FetchXMLFile` links on the SACHET host (or root relative). The header link to rss_india.xml and links to other hosts or paths are ignored. The link is never requested, only its identifier is used, and the CAP address is still built on the constant base from an id that passed `ValidGUID`. Each alert takes the first date span after its link and before the next alert link, so an alert with no date has a zero date and never takes the next one's. The title has inner tags removed, entities decoded and spaces joined, then the usual `CleanText`. The page has no issuer, so the CAP sender names it. The body is capped at 1 MiB and 500 items, and the scan uses RE2 patterns, which run in linear time.

## Deviations from Plan

The orchestrator amendment of 2026-12-07 was followed instead of the conflicting plan lines:

- The content type does not have to agree with the body. The list accepts a type naming xml or html, and the body alone picks the reader.
- TestFetchListRefusesOtherBodies has three cases (html text, JSON, Atom feed) instead of five. Added TestFetchListReadsRSSLabelledHTML.
- sachet_test.go changed in exactly one place: the case "not an xml content type" is now "not an xml or html content type", serves the same RSS body as `application/json` and still expects `parse`, with the dated comment line above it. This change went into the first commit, because the old case no longer holds once html is a list type and the package would fail otherwise.
- The Task 2 gate `git diff --quiet ... sachet_test.go` was replaced by reading that diff, as the amendment says.
- Auto-fixed issues: none. No test needed a code fix after it was written.

## Known trade and limits

- A body that is neither RSS nor the page is refused, and an HTML page with no alert links gives zero items. The refresher's existing `AnomalyFloor` already turns an empty list after a good run into a recorded failure, so a maintenance page cannot quietly empty the alerts.
- No live call was made to the SACHET host. Everything ran against the recorded fixtures and httptest servers.
- The old note that real RSS labelled text/html is refused no longer applies: the amendment accepts it. The reverse trade is that a type check no longer cross checks the body, which is safe because both readers are bounded.

## Known Stubs

None.

## Tests run

- `go build ./...` ok
- `go vet ./internal/official/` ok
- `env -u DATABASE_URL go test ./internal/official/ -count=1` ok (database tests skip)
- The full database gate was not run here.

## Self-Check: PASSED

Created files exist, both commits are on the branch, cap_test.go, refresher.go, go.mod and go.sum are unchanged against the base, no long dashes in new text.

## Orchestrator checks (2026-12-07)

- Full gate on the branch head 880db8f9, fresh database p11_merge27_gate (dropped after): go build and go vet ok, node --test web/*.mjs exit 0, go test ./... -p 1 with TZ=UTC: 7518 PASS, 0 FAIL, 3 SKIP (TestGeocodeLive, TestOfficialLive, TestScreeningFixture, the known three).
- Live check against the real SACHET host: OFFICIAL_LIVE=1 TestOfficialLive passed, 100 items read from the HTML page, the newest CAP message parsed and kept.
- Merged into main with --no-ff as 8b295238. Not pushed.
