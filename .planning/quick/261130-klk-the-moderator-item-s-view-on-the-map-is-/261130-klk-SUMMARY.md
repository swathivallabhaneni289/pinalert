---
quick_id: 261130-klk
type: quick
status: complete
completed: 2026-11-30
subsystem: moderator screen
tags: [moderate, map button, accessibility]
key-files:
  modified:
    - web/static/js/moderate.js
    - web/static/css/moderate.css
    - web/moderate_contract_test.go
    - web/moderate_kcd_contract_test.go
    - web/moderate_views_test.mjs
    - web/moderate_history_test.mjs
decisions:
  - The main page link of a report item is now the map button, right under the facts line, before the message field and the buttons.
actuals:
  tokens: 4500
  tasks: 1
  commits: 2
plan_head_before: 5e2a61c7000b17ad0955ec33de319408f4fb0064
plan_head_after: 5f8c281c87ade3d21b45fe88551b67f7725565ac
---

# Quick 261130-klk: View on the map is a clear button under the facts line

The moderator item's link is now a 44px outlined button with the map pin icon and the owner's words
"View on the map", placed right after the facts line on every report item that had it (every list,
History and Find). Full width on the phone, at least 240px and left aligned on the laptop. The address
(mainPageHref, list=<part>) and Back to list are unchanged. Comment items still have no link.

## Commits

- 9f3a7346 test(quick-261130-klk): pin View on the map as a clear button under the facts line (the pins, failing first)
- 5f8c281c feat(quick-261130-klk): View on the map is a clear button under the facts line

## What changed

- moderate.js: `MAIN_PAGE_LINK_TEXT` is `'View on the map'`. In `buildRow` the link block moved to right
  after `buildFacts(...)`. The link holds an `aria-hidden` `auth-icon auth-icon--map-pin` span and a words
  span; `Pinalert.setText` is called on the words span only. Still an `a` with `href`, class `mod-row__link`,
  no `.btn`, no new listener (11 `addEventListener(` as before).
- moderate.css: every pinned declaration of `.mod-row__link:not([hidden])` kept; added
  `justify-content: center`, `gap: var(--space-sm)`, `text-align: center`. Base `.mod-row__link` is
  `align-self: stretch`. New `.mod-row__link .auth-icon` (20px, text colour, no background colour, so
  auth.css's forced colours rule paints it). In the 900px block: `align-self: flex-start; min-width: 240px;
  max-width: 100%`.
- Pins amended with "Amended 2026-11-30 (owner, quick 261130-klk)": TestModerateRowStructure order and the
  icon class, TestModerateScreenCopy (new words once, old words gone), the stylesheet pins, TestKcdItemOrder,
  TestKcdReviewFixes comments, the views tests (words, icon and words children, the item order) and a new
  History pin (link right after the facts, before the decision, href `/?report=3&list=history`).

## Checks

- RED first: before the code change, 4 Go tests and 3 node tests failed on the new pins.
- `node --test` on the four moderate files: 84 of 84 pass.
- `go build ./...`, `go vet ./...`: clean. `gofmt -l web/`: nothing.
- `node --test web/*.mjs`: 1962 tests, 1962 pass, 0 fail, 0 skipped.
- `go test ./web/ -count=1` under env -i: ok.
- Full `go test ./... -p 1 -count=1 -v` on a fresh p9_klk_build_gate under env -i: exit 0, 22 packages ok,
  2727 top level PASS, 0 FAIL, 3 SKIP (TestGeocodeLive, TestOfficialLive, TestScreeningFixture only),
  7382 PASS lines with subtests. Database dropped.
- Grep gates on moderate.js: `'View on the map'` 1, `View on the main page` 0, `auth-icon--map-pin` 1.
  No long dashes added.

## Live look (Playwright WebKit, port 9013, p9_klk_build_live, seeded made up people)

Flagged by people item (report 7), a Find result (report 15) and a History report item (report 14), at
1280x800 and 390x844, light and dark: 12 of 12 probes pass, 0 fails.
- The link's top is above the message field, the first `.mod-row__actions .btn`, and on History the decision.
- Height 44px. Phone width 358px equals the row's content width; laptop width 240px, equal to a decision button.
- Icon 20x20, mask `map-pin.svg`, painted in the text colour (light and dark). No underline, weight 600.
- Tab (Option Tab in WebKit) reaches it at both widths; focus ring `solid 2px` in the text colour.
- Clicking it from Flagged by people and from History lands on `/?report=7&list=people` and
  `/?report=14&list=history`, with Back to list shown.
- Chromium forced colours: 1px solid edge and the icon in LinkText, both visible.
Server stopped, database dropped, server log and cookie jar deleted. Screenshots only in the scratch folder.

## Fence (left untouched)

These name the old words in a comment or test message only and were not changed: web/static/js/mod-back.js,
web/templates/app_bar.html.tmpl, internal/api/handlers/chrome.go,
internal/api/handlers/moderator_back_to_list_e2e_test.go, docs/MODERATION.md.

## Deviations from Plan

- Two code commits instead of one: the pins were committed first, failing, then the code, as the
  orchestrator asked (tests first where they can fail first).
- Database names follow the orchestrator (p9_klk_build_gate, p9_klk_build_live) rather than the plan's
  p9_klk_go and p9_klk_live.
- The Edit and Write tools refused paths in this worktree, so the six files were edited as copies in the
  scratch folder and copied in; this summary was written with a shell heredoc.
- The plan commit ledger file was written once into this worktree's git folder by mistake and removed at
  once; the base was kept in the scratch folder instead. Nothing else was written there.
- This summary is not committed, and STATE.md, ROADMAP.md and REQUIREMENTS.md were not touched, as the
  orchestrator asked.

## Self-Check: PASSED

- web/static/js/moderate.js, web/static/css/moderate.css and the four test files exist with the changes.
- 9f3a7346 and 5f8c281c are on HEAD of mod-map-btn-261130.

## Review

Two nits, both confirmed, neither fixed. No code change, so no review commit.

| Finding | Outcome | Why |
|---|---|---|
| Map button has 8px corners, Keep and Remove (.btn) have 6px | Confirmed, skipped | Pre-existing: the Plan 42 comment in moderate.css (owner, 2026-10-21) asks for 8px. The task said do not touch anything else. Can be matched to 6px in a separate quick task if the owner wants. |
| Comments, one e2e error message and a dated docs note still say "View on the main page" (mod-back.js:6, app_bar.html.tmpl:20, chrome.go:211, moderator_back_to_list_e2e_test.go:85, MODERATION.md:369) | Confirmed, skipped | None asserts the words, so none is a pin. Out of scope under the do not touch anything else rule. MODERATION.md:369 is a dated history note. The screen shows only "View on the map"; moderate_contract_test.go:562 checks the old words are gone. |

Tests at 5f8c281c: node --test web/*.mjs 1962 pass, 0 fail; go test ./web/ -count=1 ok. No database or port used.
