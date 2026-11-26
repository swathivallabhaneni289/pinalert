---
quick_id: 261126-vx7
slug: a-moderator-gets-a-back-to-list-button-o
date: 2026-11-26
status: complete
subsystem: moderator screen, top bar
tags: [moderate, app-bar, phone, accessibility]
key-files:
  created:
    - web/static/js/mod-back.js
    - web/mod_back_test.mjs
    - internal/api/handlers/moderator_back_to_list_e2e_test.go
  modified:
    - web/static/js/moderate.js
    - web/static/js/feed.js
    - internal/api/handlers/chrome.go
    - internal/api/handlers/page.go
    - internal/api/handlers/auth.go
    - web/templates/app_bar.html.tmpl
    - web/templates/index.html.tmpl
    - web/templates/profile.html.tmpl
    - web/static/css/app-bar.css
    - web/static/css/phone.css
    - web/moderate_contract_test.go
    - web/moderate_views_test.mjs
    - web/feed_groups_test.mjs
    - web/app_bar_back_test.mjs
    - web/phone_layout_contract_test.go
    - docs/MODERATION.md
plan_head_before: 8b6773fbb25f0dc93eb0f05a8b6b8bbf84051d51
plan_head_after: 65cb45405e0c8bbe004052f1abbaad5f2f6743b6
commits: 2
actuals:
  tasks: 3
  commits: 2
---

# Quick 261126-vx7: a moderator gets a Back to list button after View on the main page

A moderator who presses View on the main page now lands on the map page, or the ended view, with one
"Back to list" button in the top bar, just left of the bell. It opens `/moderate?part=<that list>`.
Nobody else's page holds any trace of it.

## What changed

- **moderate.js.** `mainPageHref(report, part)` adds `&list=<part>` only for a word of `PARTS`.
  `buildRow` passes `list.part` (so the check list sends `check`) or `find`. Hidden reports still get
  no link.
- **chrome.go, page.go, auth.go.** New `Chrome.BackToList`, cleared by `withDefaults`, set by
  `withBackToListFor(acc)` only for a listed moderator, and only on `Page` and `Profile`.
- **app_bar.html.tmpl.** One hidden `a.btn.app-topbar__mod-back#mod-back` before the bell, inside the
  existing not Demo guard. Words and address come from Go constants.
- **index.html.tmpl, profile.html.tmpl.** Load `mod-back.js` right after app.js, only inside
  `{{if .Chrome.BackToList}}`.
- **mod-back.js (new).** Reads `list`, accepts only an exact `PARTS` word, reads the base with
  `getAttribute('href')`, accepts only a plain path, then sets `href` and clears `hidden`. It sets a
  frozen `window.PinalertModBack = { word }`. It writes no markup and holds no moderator address.
- **feed.js.** The redirect for a report that ended in between keeps `&list=<word>` before
  `&from=link`, only when `PinalertModBack.word` matches `^[a-z]{1,10}$`. Everyone else's address is
  byte for byte as before.
- **app-bar.css.** Laptop look: `.btn` plus `flex: none`, 44px, `0 var(--space-md)`, 8px corner,
  nowrap. Forced colours gets `border: 1px solid CanvasText`. No rule sets display.
- **phone.css.** 12px sides and the 8px corner. On Nearby: page fill, menu shadow, and its own taps
  through the see through bar. It also takes its own taps with the report open and in the not
  available view. At 380px and under: 8px sides and a 20px label cap.
- **docs/MODERATION.md.** One dated line in the Moderator screen section.

## How each section of the plan was met

1. **The link carries its list.** `list`, not `from`. Pinned in `TestModerateUsesSetTextOnly` and
   `moderate_views_test.mjs` (people, check, asks, pending, find, ended, hidden).
2. **Server drawn for a listed moderator only.** `TestModeratorBackToListButton` covers three cases.
   The moderator's four pages each hold exactly one hidden button and one script tag, after the search
   and before the bell. A hostile `list` is not echoed. The moderator's /alerts, /settings, /u/ and
   /low hold none. A not listed account and a signed out visitor have no `Back to list`, `mod-back`
   or `/moderate` on the four addresses.
3. **The script shows it.** `mod_back_test.mjs`: all eight words show it. Bad values, odd bases and a
   missing button leave it hidden. Once shown it stays. Its PARTS equals moderate.js's.
4. **The redirect.** `feed_groups_test.mjs` and `app_bar_back_test.mjs`.
5. **Placement.** Measured live (below). Nothing overlaps or scrolls sideways at 320, 390, 900 or
   1280, including 320 at 200 percent text.
6. **Look and access.** Exactly "Back to list", a real `.btn`, 44px, 8px corner, no underline.
   Chromium Tab order: search submit, Back to list, bell, light and dark. Enter opens
   `/moderate?part=people` with that list shown. Forced colours: 1px solid border, no shadow.
   **Near twin:** on the laptop, the report panel's close is still "Back to the list" (back to
   Nearby). Both kept, since the owner fixed this label.
7. **What stays the same.** No API, SQL, migration or other page changed.

## Tests

- `go build ./...`, `go vet ./...`: clean.
- `node --test web/*.mjs`: 1819 tests, 1819 pass, 0 fail, 0 skipped.
- `go test ./... -p 1 -count=1 -v` on a fresh p9_vx7_build_gate (dropped), under env -i:
  **7176 PASS, 0 FAIL, 3 SKIP** (TestGeocodeLive, TestOfficialLive, TestScreeningFixture, by design),
  22 packages ok. Log: /private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/vx7/build/go-test.log.

## Live look (port 8831, p9_vx7_build_live, dropped)

Moderator vx7-mod@example.com and reader vx7-reader@example.com, both made up and signed up through
the API. Seeded people, with three reports flagged by SQL. Playwright WebKit, plus Chromium for
forced colours and Tab. Widths are in px.

| Case | Search slot | Button | Gap to report Back | Ended title |
| ---- | ----------- | ------ | ------------------ | ----------- |
| 390 | 12 to 157 | 165 to 274 | 109 | 60 to 113, not cut |
| 320 | 12 to 95 | 103 to 204 (101 wide) | 47 | 60 to 107, cut |
| 320 at 200% text | 12 to 77 | 85 to 204 (119 wide) | 29 | 60 to 89, cut |
| 1280 | 723 to 983 | 991 to 1108 | none | none |
| 900 | 343 to 603 | 611 to 728 | none | none |

- Shown at every width, light and dark, in all of these states: report open, report closed, panned
  and reloaded. `elementFromPoint` hits the button itself, and scrollWidth equals the width.
- After the report closes, the address keeps `?list=people`.
- Laptop report panel (Open full report): the button stays shown and the panel starts below the bar.
- The moderator's `/?report=7&list=bogus` and `/?report=7` give `display: none` at 320, 390 and 1280.
  The reader's `&list=people` page has no trace in its HTML.
- Screenshots: /private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/vx7/build/shots/ (for example webkit-320-dark-open.png, webkit-390-closed.png,
  webkit-1280-panel.png, webkit-320-200-ended.png, chromium-390-forced-open.png). The light
  webkit-320-open, -closed and -ended shots were taken before the 380px fallback; the dark 320 shots
  and the table show the final look.
- The live data had no item on the check list and no resolved report, so those two paths are covered
  by the node tests only. The ended view was walked live with an expired report.

## Deviations

1. **Own phone rules, not added to the three existing rules.** The floating and report open rule
   heads are pinned by `TestNearbyTopControlsFloat`. Two new rules give the button the same pointer
   events, fill and shadow. The behaviour is the same and no existing test changed.
2. **The 380px fallback was needed.** At 320 with 200 percent text, the button covered the report's
   Back (it started at 20px) and the ended view was 348px wide. With the plan's fallback (20px cap,
   8px sides) it fits. `TestPhoneRulesLiveInTheNarrowBlock` gains a second exact font-size exception,
   with a dated note. At normal text at 380px and under the button is 8px narrower.
3. **The no id redirect.** feed.js also adds the word to the redirect with no id. It already gets
   `from=link`, and the closed check is the same.
4. **Caller overrides.** Database names are p9_vx7_build_* and the port is 8831. The SUMMARY is not
   committed, and STATE.md, ROADMAP.md and REQUIREMENTS.md are not touched. The commit count is
   measured from 8b6773fb; the ledger file the executor wrote under the main checkout's .git was
   deleted.

## Self-Check: PASSED

- Commits 602b501e and 65cb4540 are on this branch. mod-back.js, mod_back_test.mjs and
  moderator_back_to_list_e2e_test.go exist.

## Review

Review fixes in f9146571, and b4cb12f7 (comments now say the 320 search field is still cut). Measured live on a scratch copy (port 8835, p9_vx7_fix_live, dropped) in WebKit and Chromium. Widths are in px.

| # | Finding | Outcome |
| - | ------- | ------- |
| 1 | Warning: on a phone the search field is squeezed (39 at 320, 101 at 390) | **Fixed at 390, better at 320.** While the button shows, the Nearby row uses 4px gaps and 8px sides. The button has 8px sides on a phone and the label size at 380 and under. The input is now 129 at 390, so "Search a place" (needs 115) fits whole. At 320 it is 67, showing "Searc". A whole placeholder at 320 would need the button moved off the row, which is left as an owner call. |
| 2 | Nit: "Ended" cut at 320 | **Fixed.** The title is 53 wide, the same as a reader's, and not cut. At 200 percent text it is still cut, as before, since the 20px cap is unchanged. |
| 3 | Nit: "Back to list" and the panel close "Back to the list" | **Skipped.** Decision 1 fixes the label. Renaming the panel close would change it for everyone, which is outside this task. |
| 4 | Nit: a moderator with no home area lands on the fallback map after closing | **Skipped.** This was there before vx7, and the button still shows and works. Raise it separately if wanted. |

- **Hidden button means no change.** With no `list`, every measured page is identical to before: same JSON at 320, 390, 320 and 390 at 200 percent, and 1280. The new rule fires only through `:has(> .app-topbar__mod-back:not([hidden]))`.
- **No overlap or sideways scroll anywhere.** With the report open, the gap from the report's Back to the button grew: 67 at 320 (was 47), and 41 at 320 with 200 percent text (was 29). The 1280 layout is unchanged.
- **Tests:**
  - New `TestModBackLeavesTheSearchItsWords` pins the rules, and checks that every `:has()` naming the button asks whether it shows (a mutation check made it fail).
  - The 380px font-size exception in `TestPhoneRulesLiveInTheNarrowBlock` was amended with a dated note.
  - `node --test web/*.mjs`: 1819 pass.
  - `go test ./... -p 1` on p9_vx7_fix_gate (dropped): 7176 PASS, 3 SKIP by design. One timing test, `TestCommentWorkerRunSweepsAtStartAndStops`, failed once in the long run. It passed 3 of 3 alone and in a fresh run of its package. It is unrelated, since this change is CSS and tests only.
