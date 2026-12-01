---
quick_id: 261201-juk
slug: the-reporter-picture-and-name-sit-at-the
date: 2026-12-01
status: complete
subsystem: report card, reports API
tags: [report-card, profile-link, trust]
key-files:
  created:
    - internal/store/queries/reporter_names.sql
    - internal/store/sqlc/reporter_names.sql.go
    - internal/service/reportername.go
    - internal/service/reportername_test.go
    - internal/api/handlers/reporter_name_test.go
    - internal/demo/reportername_test.go
    - web/reporter_head_test.mjs
    - web/reporter_head_contract_test.go
  modified:
    - internal/service/report.go
    - internal/service/feed.go
    - internal/service/historyread.go
    - internal/service/feed_test.go
    - internal/demo/memquerier.go
    - internal/api/handlers/reports.go
    - docs/docs.go
    - docs/swagger.json
    - docs/swagger.yaml
    - docs/TRUST-MODEL.md
    - web/static/js/trust.js
    - web/static/js/map.js
    - web/static/css/trust.css
    - web/trust_profile_link_contract_test.go
    - web/trust_contract_test.go
    - web/labels_contract_test.go
plan_head_before: 5014e347
plan_head_after: 1196374a
actuals:
  tasks: 2
  commits: 3
---

# Quick 261201-juk: the reporter's disc and name sit at the top of the report card

The report card (laptop bubble, laptop full report panel, phone report page) no longer ends
its trust card with "See this reporter". Its first line is now the reporter's letter disc, the
name in semibold and @username quieter, one 44px link to /u/{username}. The API sends
`reporter_name` beside `reporter_profile_path`, under the same rule.

## Commits

| Task | Commit | What |
|------|--------|------|
| 1 | 43ce9682 | reports carry the reporter's name beside the profile path |
| 2 | 406e64b4 | the report card shows the reporter's name at the top |
| 2 fix | 1196374a | the reporter line stops short of the close button |

## Choices made here (can be flipped)

- No path means no line. That covers your own report, anonymous, deleted, private, pending,
  blocking and moderator only authors, every finished view and the Demo. No other name source
  was added.
- Reliable shows once, in the trust state line as today. The top line carries no Reliable
  words. To flip: show a Reliable chip in the line when `trust.reporter.tag` is reliable and
  hide that word in the card's state line only.  (Amended in Review: the line now shows a Reliable tag.)
- With no display name, the semibold part shows the username.
- The line has a right margin `var(--space-2xl)`, the same close button clearance the pills
  row uses as padding. A margin, so the hover fill, the focus ring and the tap area stop short
  of the close button too (fix commit 1196374a, after a review note). (Amended in Review: the bubble only; the full report has no right margin.)

## Gate

Run on 406e64b4 (after Task 2), on a fresh p9_juk_build_gate under env -i, dropped after.

- `go build ./...` and `go vet ./...`: ok.
- `node --test web/*.mjs`: 2093 pass, 0 fail (baseline 2087, plus the 6 new cases).
- `go test ./... -p 1 -count=1 -v`: 2767 PASS, 0 FAIL, 3 SKIP (TestGeocodeLive,
  TestOfficialLive, TestScreeningFixture, by design), 22 packages ok, no FAIL package line,
  exit 0. Log: /private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/rph/build/go-test.log
- 1196374a (CSS only) came after the full run; `go test ./web/ -count=1` and
  `node --test web/*.mjs` (2093 pass, 0 fail) were run again on it.

## Live check

Port 9067, fresh databases with the seedprofiles seed, signed in as anita.r, torn down after
(server stopped, p9_juk_build_live and p9_juk_build_live2 dropped, logs deleted).

- API: two reports carried `reporter_name`, each beside its path ("Ravi Kumar" with /u/ravi.k,
  "Kiran Babu" with /u/new.reporter); the reader's own report and one other carried neither.
- Chromium (cached Playwright 1.61.1, reduced motion), `/?report=ID` at 1280x900 (the laptop
  full report panel) and 390x844 (the phone report page): ravi.k's report has
  a.popup-card__reporter as the body's first child, 44px tall, href /u/ravi.k, words
  "Ravi Kumar" and "@ravi.k", disc 32px with a 1px border, no underline; at 1280 its right
  edge is 956px and the close button starts at 972px. Tab focus shows a 2px solid ring inset
  2px. private.one's report and the reader's own report start with the pills row, no line.
  No a.trust-panel__profile in any card.
- Not done: WebKit (not in the browser cache for this Playwright version), the pin tap
  bubble, the before and after vote block comparison, dark theme and forced colours. By the
  CSS the line is 44px with no top or bottom margin and the removed row was 44px plus a 1px
  border, so Confirm and Dispute move up 1px (wrong for the phone page and the panel, see Review). Forced colours is pinned by the Go contract.
## Deviations from Plan

1. [Rule 3] `web/labels_contract_test.go`: the no fully rounded controls pin failed on the
   new 32px disc. Added one exemption for exactly `.popup-card__reporter-disc:not([hidden])`
   in trust.css, the same pattern as the other letter discs, with an Amended 2026-12-01 note.
2. [Rule 3] `web/trust_contract_test.go`: the check that keeps `.reporter` out of map.js
   matched `report.reporter_name`. Set that one exact reference aside, as the path already is,
   with an Amended 2026-12-01 note.
3. A `trust.js` comment first said "See this reporter", which broke the one copy pin; reworded
   to "old profile row".
4. Task 1's red/green database was named p9_juk_t1 (from the plan) rather than
   p9_juk_build_*; it was fresh and is dropped.
5. The executor's commit ledger file was not written, because it lives in the .git folder,
   which the brief forbids. The base is 5014e347, measured with `git rev-list`.

No fake other than `internal/service/feed_test.go` needed the new method. The f3c forced
colours pin did not fail, so it was left alone.

## Untouched, as asked

`git diff --quiet 9aa1ceaa -- internal/store/queries/people.sql internal/store/sqlc/people.sql.go internal/service/reporterpath_test.go internal/service/auth.go web/static/js/activity.js web/trust_profile_link_test.mjs web/templates` exits 0. setProfileLink and Activity's row are unchanged.

## Merge notes for 261201-jle

- `internal/service/reportername_test.go` calls `r.person(..., public bool)`; a one line fix if
  jle changes it.
- `ReportView.ReporterName` sits right after `ReporterProfilePath` in feed.go; the comment
  above the path was not touched.
- `DisplayNamesByAccountIDs` was added to `service.Querier` in report.go.

## Known Stubs

None.

## Self-Check: PASSED

## Review

Fix commit a979e773 (path limited, on top of 1196374a).

| # | Finding | Outcome |
|---|---------|---------|
| 1 | Blocker: Confirm 44px lower on the phone page and the laptop panel | Real, fixed. In the full report the line is now the first item of the 32px badge row, with the severity pill and Flag on its right (a post head). Its block margins take back the 12px it is taller, as the small Flag's do, and it starts from no width (`flex: 1 1 0`, at least 96px). The bubble keeps the line on its own row. `placeReporterHead` (trust.js, called from arrangeCard) records the place and moves the one node only when it is not there, so polls and resizes keep focus. The earlier "Confirm moves up 1px" line above was a CSS estimate and wrong for these two surfaces; the measured numbers are below. |
| 2 | Reliable tag missing from the line | Real, fixed. A small Reliable tag (styled like the people search chip, 6px corners, CanvasText border in forced colours) follows the @username when the trust data's reporter tag is reliable with a label. The trust card's Reliable reporter row stays. The name now sits over the @username and the tag, so the whole name fits beside the badges on a 390px phone. The "Reliable" MustNotContain pin is amended: the word lives in one constant, REPORTER_HEAD_TAG. |
| 3 | private.one shows no line | Not changed. No path means the API sends no name, and sending the name of someone whose profile is off would be new data about a private account, which the brief rules out. Quick 261201-jle makes every profile public, so private.one gets the linked line after that merge. Left to the orchestrator. |
| 4 | 48px right margin in the full report | Real, fixed by finding 1: the full report rule sets the margin to the vertical half only, no right margin. The bubble keeps it for the close button. |

Measured live in WebKit (Playwright 1.63.0) on port 9071, fresh p9_juk_fix_look with the seedprofiles seed, signed in as voter.b, same pages as the review. Confirm top y, base (review) then now:

- Phone 390x844 `/?report=7` (ravi.k): 341 then 341. Line 168x44 beside Medium and Flag; name 106px wide, full "Ravi Kumar"; "@ravi.k" and Reliable under it.
- Laptop 1280 full report panel via Open report: 345 then 345. Line 221x44 beside the badges.
- Laptop bubble ravi.k: 811 then 811 (card 841 then 841). anita.r bubble: 708 then 708. `/?report=7` at 1280: 811 then 811.
- Phone anita.r and new.reporter pages: Confirm 373, name and handle in full.
- private.one: no line, as before. Demo laptop and phone: no line (the Demo sends no path), Confirm 706 and 493.
- Tapping the line on the phone and clicking it in the bubble open /u/ravi.k. Dark theme checked. Not checked live: forced colours (pinned by the Go contract only; WebKit does not emulate them) and a very long name's ellipsis.
- Judgment call: the name sits over the @username on every surface, the bubble included. On one row a 390px phone gave "Ravi Kumar" 43 of the 76px it needs and the handle 0; on two rows the whole name shows and every Confirm y matches the base.

Gate on a979e773, fresh p9_juk_fix_gate under env -i, dropped after:
- `node --test web/*.mjs`: 2097 pass, 0 fail (2093 before, plus 4 new cases).
- `go test ./... -p 1 -count=1 -v`: 2767 top level PASS, 0 FAIL, 3 SKIP (TestGeocodeLive, TestOfficialLive, TestScreeningFixture, by design), 22 packages ok, exit 0. Log: /private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/rph/fix/go-test.log
- p9_juk_fix_look and p9_juk_fix_gate dropped, the 9071 server stopped.
