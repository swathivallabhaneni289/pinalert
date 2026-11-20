---
quick_id: 261120-w7m
slug: own-report-rows-say-which-report-and-open
date: 2026-11-20
type: quick
status: complete
subsystem: updates, author's box, ended words
tags: [bell, updates, review-ask, flag, ended, map-popup]
key-files:
  created:
    - internal/service/updatesown_test.go
    - web/expired_words_test.mjs
  modified:
    - internal/service/updatesservice.go
    - internal/service/updatescopy.go
    - internal/service/reviewask.go
    - internal/store/queries/review_asks.sql
    - internal/store/sqlc/review_asks.sql.go
    - internal/api/handlers/reviewask.go
    - internal/api/handlers/activity.go
    - internal/api/handlers/updates.go
    - docs/docs.go, docs/swagger.json, docs/swagger.yaml
    - web/templates/review_ask_box.html.tmpl
    - web/templates/profile.html.tmpl
    - web/static/js/updates.js
    - web/static/css/updates.css
    - web/static/js/ended-cards.js
    - web/static/js/map.js
commits: 4
plan_head_before: e74290d22e473d8f5d47af89423d92cf45a2b32c
plan_head_after: e2cba3ea
---

# Quick 261120-w7m: rows about your own report say which report, the review row opens it, expired drops "after N hrs"

The author's bell and Updates rows now carry the report's first line and
"{Category} · {Severity} · {Area}" in every moderation state, the hidden row
says "because people flagged it" and opens an Under review box that shows the
report, and an expired report reads "Expired 21 hours ago" with no lifetime.

## What changed

1. **Own rows name the report** (`internal/service/updatesservice.go`). When the
   report exists and `reporterByReport` is the reader, the six own kinds carry
   `ReportFirstLine`, category, severity and `areaOf`, whatever the moderation
   state; the trust line stays empty. A finished Rescue report keeps no line and
   no area (for a withheld report the Rescue check resolves it as if its
   moderation were clear, so an expired or resolved Rescue report under review
   still hides its words). Another reporter (or none) keeps today's behaviour. A
   gone report reads as the one line. `OwnReviewLine` is now "Your report is
   hidden while it's reviewed, because people flagged it." The own_review row
   opens the author's box (`ReviewReportID`) while under review or removed, the
   report (`ReportID`) once it is not withheld, nothing when gone.
2. **The box answers in_review and carries the report** (`internal/service/reviewask.go`,
   `internal/api/handlers/reviewask.go`, `ReviewAskFacts` with five more report
   columns, sqlc and Swagger regenerated with the repo's own versions). GET
   answers the author of a report under review with `in_review`, no Why and no
   ask; every 200 carries `text`, `category`, `severity`, `area` (omitted when
   none) and `posted` ("Posted " plus the app's short relative time). Strangers,
   the moderator, shown and held reports still get the same 404; POST on a report
   under review is still 404.
3. **Box page** (`review_ask_box.html.tmpl`, `updates.js`, `updates.css`). Under
   the title a bordered report block: the words (`white-space: pre-line`,
   `overflow-wrap: anywhere`), the type line and the posted line, all set with
   textContent. Title Removed or Under review (both words in the template as
   `data-removed` and `data-review`). in_review shows "Hidden from others while
   a moderator reviews it." and Close only. Focus, Escape and closing are as
   before.
4. **Expired drops the lifetime** (`ended-cards.js` whenWords, `map.js`
   closedLineText). The server still sends `lifetime_text`; dated comments say
   the page no longer shows it. Resolved wording unchanged.
5. Dated amendment notes on every pin and doc comment that said these rows or
   the box never show the report's words, or that pinned "after N hrs".

## Tests

- `go build ./...` and `go vet ./...`: clean.
- `go test ./... -p 1 -count=1 -v` on the scratch database p9_w7m under `env -i`:
  every package ok, 2545 top level tests and 7075 including subtests passed,
  0 failed, 3 skipped. The skips are not database tests: TestGeocodeLive (needs
  GEOCODE_LIVE=1, calls Photon and Nominatim), TestOfficialLive (needs
  OFFICIAL_LIVE=1, calls SACHET), TestScreeningFixture (needs recorded OpenAI
  scores).
- `node --test web/*.mjs`: 1746 tests, 1746 pass, 0 fail.
- New: `TestOwnRowsCarryTheAuthorsReport` (16 kind and state cases),
  `TestOwnRowsOfAnotherReporterStayAsBefore`, `TestOwnRowsOfAFinishedRescueReport`,
  `TestOwnRowsOfAGoneReport`, the in_review cases in `TestReviewAskRules`,
  `TestReviewAskFlow` and `TestReviewHideFlow` (with the Updates screen box
  button and report line), a label case in `TestUpdateRowLabel`,
  `TestReviewAskBoxShowsTheReport` (web contract), six new box and row tests in
  `web/updates_test.mjs`, and `web/expired_words_test.mjs`, which runs the real
  whenWords and closedLineText.

## Live look

Own server on port 8785, database p9_w7m_live (migrated, seeded by
cmd/seedprofiles with made up example.com people), ENV=development, log mailer,
MODERATOR_EMAILS=rater.six@example.com. ravi.k posted a 1000 character report
(the API cap) with a long unbroken word; voter.a, voter.b and rater.one flagged
it from three places 400 m apart; it went to review. Playwright WebKit at
390x844 touch and 1280x800, light and dark (screenshots only in the scratch
folder
`/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/2574caf2-6d41-4dbd-95b5-bd3c870af095/scratchpad/w7m/shots/`):

- Bell (`review-bell-*.png`): the row reads the new line, "Water over the Benz
  Circle flyover ramp, two lanes closed." and "Flood · Low · Moghalraja Puram"
  (the background area lookup named it). Its label reads "New. Your report is
  hidden while it's reviewed, because people flagged it. Water over ... Flood,
  Low, Moghalraja Puram. 1 minute ago".
- Tapping it (`review-box-*.png`, `review-box-bottom-*.png`): title Under
  review takes focus, the whole 1000 character text, the type line, "Posted 1
  min ago", the Under review line and Close only. In all four: no sideways
  scroll in the box or the page, the box inside the screen and scrolling
  itself, Close reachable at the bottom and closing the box.
- Updates screen (`review-updates-*.png`): the row is a box button with the
  report line and type line.
- After Remove as the moderator (`removed-*.png`): the removed row shows the
  words and type line; its box shows Removed, the report block, then Why: False,
  the note and Ask for review, all reachable. Another account's GET of the box
  is still 404.
- Ended (`ended-*.png`): an expired report reads "Expired 21 hours ago" (and
  an older one "Expired 4 days ago"), no "after".
- Map pop-up: not reachable live. A link to an expired report opens its Ended
  row (`link-expired-opens-ended-*.png`), and on Nearby a pop-up open when its
  report expires closes because the feed drops it
  (`nearby-after-expiry-popup-closed-laptop-light.png`). The new pop-up line is
  proven by `web/expired_words_test.mjs`, which runs the real closedLineText
  ("Expired 21 hours ago."), and by the amended map contract pin.

Torn down: the server stopped, p9_w7m and p9_w7m_live dropped, the server log
and cookie jars deleted.

## Deviations from Plan

1. **"hours", not "hrs".** The plan's examples say "Posted 2 hrs ago" and
   "Expired 21 hrs ago", but the app's short relative time
   (`profileRelativeTime` in Go, `Pinalert.relativeTime` in JS) prints "2 hours
   ago". The plan asks for that function's words, and changing it would change
   every time in the app, so the box says "Posted 2 hours ago" and Ended says
   "Expired 21 hours ago".
2. **Hub summary kept as the one line.** `updatesHubSummary` would have turned
   an own row into "{line} · Flood" now that it carries a category; own kinds
   keep the one line as before.
3. **Box text and the Rescue rule.** The box carries the whole description, as
   the plan says, for the author only; the finished Rescue rule is applied to
   the update rows only, which is where the plan names it.
4. **Known edge, not fixed.** If the box read fails on the network from an
   own_review row, the box opens with the template title Removed and "Couldn't
   send. Try again.", as every failed read did before. Telling the two apart
   would need a new attribute on the pinned profile button markup, so it is
   recorded instead of widening the change.
5. **Report block border, not a grey fill.** The muted type and posted lines on
   the surface grey measure about 4.35 to 1, below 4.5, so the block is a
   bordered box on the dialog's own colour.
6. **Extra test file.** `web/expired_words_test.mjs` was added because no node
   test reached whenWords or closedLineText with a real lifetime.

## Known Stubs

None.

## Self-Check: PASSED

- Files exist: internal/service/updatesown_test.go, web/expired_words_test.mjs.
- Commits on the branch: 84be731f, a050f280, 099d6755, e2cba3ea.

## Review fixes

Two reviewers (server and privacy, page and layout) found no must-fix or should-fix items. Three
nits were fixed in 820e9720: dated notes on the UpdateWire comment, the List comment and the GET
/updates description (docs regenerated); the own Rescue rule worked out from the votes and expiry
directly instead of a second neutral Resolve call; the new dash guard written as escapes. Left as
is: a network failure while opening the box from the review row titles it Removed (deviation 4).
