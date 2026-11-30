---
quick_id: 261201-0nu
slug: narrow-windows-keep-the-map-credit-moder
date: 2026-12-01
status: complete
subsystem: web (laptop report panel comments column, moderator message counter)
tags: [comments-column, narrow-windows, map-credit, focus, moderator, counter]
base: 119c9dc3
plan_head_before: cfb89b2fe232e9a54cb742c0fe5f63defd5162aa
plan_head_after: 46b8c2dbb710394bf5b6e31365e5609bfd33385d
commits: 2
key-files:
  modified:
    - web/static/js/map.js
    - web/static/js/report-page.js
    - web/static/css/report-panel.css
    - web/comments_resize_test.mjs
    - web/report_page_test.mjs
    - web/comments_over_contract_test.go
    - web/static/js/moderate.js
    - web/static/css/moderate.css
    - web/moderate_message_test.mjs
    - web/moderate_message_contract_test.go
decisions:
  - "data-comments-over has two values: 'true' from 1120 to 1319px (over the map, unchanged) and 'panel' from 900 to 1119px (over the report panel)"
  - "Over the panel the rest of the panel popup is visibility hidden (keeps its scroll place, leaves Tab order and the accessibility tree), not inert"
  - "Focus moves to the comments heading only for the reader's open in panel mode and for a resize into panel mode while focus sits on a covered panel control (amended in review: a moderator link in panel mode moves focus to the heading too)"
actuals:
  tasks: 2
  commits: 2
---

# Quick 261201-0nu: narrow windows keep the map credit; the moderator counter says "too many"

On laptop windows from 900 to 1119px wide, the opened comments column now covers the 520px report panel instead of the map. The whole map, its chips, zoom buttons and credit stay in view, and the pin stays in the middle. Past 280 letters, the moderator message counter now reads "N too many" in the warning look.

## Commits (branch polish-1201)

| Task | Commit | Files |
|------|--------|-------|
| 1 Column over the report panel below 1120px | 56f86eb1 | map.js, report-page.js, report-panel.css, comments_resize_test.mjs, report_page_test.mjs, comments_over_contract_test.go |
| 2 Moderator counter "N too many" | 46b8c2db | moderate.js, moderate.css, moderate_message_test.mjs, moderate_message_contract_test.go |

## What changed

**Task 1**
- `syncColumnRoom` works out the mark: none from 1320px, `'true'` from 1120px, `'panel'` below that. It returns true only when the value changes.
- `watchColumnRoom` now listens on both COLUMN_BESIDE_QUERY and COLUMN_ROOM_QUERY. When a jump crosses both widths, the second event finds the mark already set and does nothing, so there is one recentre.
- `onColumnRoomChange` hands focus to `page.focusComments()` in one case only: a resize into panel mode while focus sits on a panel control the column now covers. This uses the new `focusUnderColumn` helper. Focus outside the popup or inside the column is left alone.
- `onCommentsChange` calls `focusComments()` when the reader opens the column in panel mode. Amended in review: a moderator's link (reason `link`) in panel mode does the same.
- `onPinFocus` now acts only when the mark is `'true'`.
- columnCover, moveBesideColumn, scheduleRecentre, moveTo and columnStartsOpen are unchanged. Over the panel, the cover measures 0, so the pin centres.
- report-page.js has a new `focusComments()`. While the column is open, it gives the heading tabindex -1 and focuses it with preventScroll.
- report-panel.css:
  - The six over-the-map rule heads are re-keyed to `[data-comments-over="true"]`, with their declarations unchanged.
  - Two new rules key on `"panel"`. The host gets `left: 0; width: 520px`, and `.leaflet-popup > :not(.report-comments)` gets `visibility: hidden`.
  - It is still one `@media`, and the narrowing grid rule `:not([data-comments-over])` is unchanged.

**Task 2**
- `writeMessageCounter` reads `String(-left) + ' too many'` below 0 left, with the class `mod-message__counter mod-message__counter--over`. The class is reset on every write, including when the counter hides.
- The over band (-1) is spoken once on crossing, as in comments.js.
- In moderate.css, `.mod-message__counter.mod-message__counter--over` gets `color: var(--color-tone-bad)` on `background: var(--color-bg)`, with a small padding and radius.
- The send path and the server refusal are unchanged.

## Tests

**RED (at the plan base):**
- comments_resize_test.mjs: 16 pass, 6 fail.
- report_page_test.mjs: 42 pass, 2 fail.
- moderate_message_test.mjs: 15 pass, 2 fail.
- Go pins: TestColumnOverTheMapLook, TestColumnRoomScript, TestColumnOverThePanel and TestModeratorCounterTooMany fail.

**GREEN:** all of the above pass.

**New and amended tests:**
- Node: 0nu cases for:
  - the mark at each width (900, 1000, 1119, 1120, 1200, 1319, 1320, 1440, phone)
  - resizes 1200, 1000, 1200, 1440, 1000 with words in the box: one host, the words kept, focus kept, one recentre per crossing, a shift only at 1200
  - focus hand-off on a resize (from the covered button to the heading; never from outside the popup or with the column closed)
  - the link at 1000
  - pin focus over the panel
  - focusComments (open column only; not in the sheet, the bubble, or without comments)
  - the moderator counter in both boxes
- The nrw 1000px case is amended (`'panel'` mark, unshifted recentre, focus to the heading, the X back to the toggle). No other existing case needed a change.
- Go pins: cnrwOver now keys on `="true"`. TestColumnRoomScript is amended: both watched queries, the `'panel'` value, and a `p13MustNotContain` that keeps the old presence check out of onPinFocus. New pins: TestColumnOverThePanel and TestModeratorCounterTooMany. Each amendment notes "Amended 2026-12-01 (quick 261201-0nu)".

## Gate (worktree polish-1201 at 46b8c2db)

- `go build ./...` and `go vet ./...` pass.
- `node --test web/*.mjs`: 2067 pass, 0 fail. The baseline was 2058, plus 9 new cases.
- `go test ./... -p 1 -count=1 -v` under env -i on a fresh p9_0nu_build_gate: PASS 7433, FAIL 0, SKIP 3 (TestGeocodeLive, TestOfficialLive, TestScreeningFixture), exit 0. The log is at /private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/pol/build/go-test.log.
- `git diff --quiet 119c9dc3 -- web/templates internal web/static/js/comments.js web/static/js/trust.js web/static/css/comments.css web/static/css/phone.css web/static/css/main.css` exits 0.
- `git diff --name-only 119c9dc3 -- web` lists exactly the ten planned files.
- Plan grep gates:
  - CSS: old over head 0, `="true"` 6, `="panel"` 2, `@media` 1.
  - Test and script files: `overMark(), 'panel'` 2, focusComments in map.js 2, Amended lines 3 and 4.
  - moderate files: "too many" in code 1, the over class 1 in CSS and 2 in JS.
- All databases were dropped (p9_0nu_build_gate, p9_0nu_build_live).

## Live check (port 9049, p9_0nu_build_live with seedprofiles, Playwright 1.63 WebKit and Chromium, reduced motion, height 900, torn down)

| Width | Mark | Column | Map | Pin x = middle | Credit links (4) | Chip, zoom in | X, box, Post | Focus after Comments |
|-------|------|--------|-----|----------------|------------------|---------------|--------------|----------------------|
| 900 | panel | 0 to 520 | 520 to 900 | 710 = 710 | all hit | hit | hit | heading |
| 1000 | panel | 0 to 520 | 520 to 1000 | 760 = 760 | all hit | hit | hit | heading |
| 1119 | panel | 0 to 520 | 520 to 1119 | 820 = 820 | all hit | hit | hit | heading |
| 1120 | true | 520 to 880 | 520 to 1120 | 1000 = 1000 | 3 hit; OpenMapTiles centre lands on the credit box (see owner notes) | hit | hit | as before |
| 1200 | true | 520 to 880 | 520 to 1200 | 1040 = 1040 | all hit | hit | hit | as before |

- At 900, 1000 and 1119, the X and Escape both closed the column with focus on the Comments button and the panel back at scrollTop 120 (the same as before it opened). A second Escape closed the panel. The same results came from WebKit, Chromium, and Chromium in dark plus forced colours, where the column kept its 1px solid hairline.
- Resizing 1200, 1000, 1200, 1440, 1000 with "Water at the bridge" in the box: one `.report-comments` at each step, the words kept, focus kept in the box, and the pin at the middle of the visible map each time.
- With focus on the Comments button at 1200, a resize to 1000 moved focus to the comments heading.
- On a 390px phone the sheet opened as a dialog with focus on its heading and no over mark, and the X closed it.
- Moderator decision box (rater.one in MODERATOR_EMAILS):
  - At 281 letters it read "1 too many" with the over class and the status line said it. Contrast was 5.44:1 in light (rgb 192 57 43 on white) and 6.03:1 in dark.
  - At 280 it read "0 left" in the normal look.
- The probes saved no screenshots.
- Visibility grep (web/static/css and web/static/js): the only `visibility: visible` rules are feed.css (the Show menu check) and login-globe.css; map.js only sets and clears an inline hidden on the popup itself. Nothing inside the panel popup can show again under the column. Leaflet's own CSS uses visibility only on tiles.

## Deviations from Plan

1. **[Rule 3, test harness] Cross-realm deepEqual.** `assert.deepEqual` on the `{ preventScroll: true }` object that the vm sandbox code made failed with "same structure but not reference-equal". Both new checks compare `JSON.stringify` output instead. The fake DOM was extended, not the product code: FakeEl.focus records its options, and the fake comments module has a textarea.
2. **Small helper added.** `focusUnderColumn(host)` is a new function in map.js's comments section, so `onColumnRoomChange` stays readable. The Go pin requires it.
3. **Live check account.** The seed's rater.one was set as moderator, which makes the map read only (no comment box). The map probes used voter.a, and only the moderator probe used rater.one.

## Owner notes

- Below 1120px, a moderator's link opens the column over the report panel, since the comment is the point of the link. Focus goes to the comments heading (amended in review). The X or Escape shows the report as it was, with focus on the Comments button. From 1120px up, the link works as before.
- 261130-nrw review findings 2 and 4 (the credit and label under the column below about 1010px) are closed by this change. Finding 5 (1120 or 1000) is unchanged.
- Plan check T-0nu-02 not fully met at 1120px: the probe hit 3 of the 4 credit links. The centre of the "OpenMapTiles" link lands on the credit box itself, likely because the link wraps onto two lines in the narrow box. Whether each line can be clicked was not checked. The base 119c9dc3 was not probed, but at 1120 the mark is "true" before and after this change and the six over the map rules are byte for byte the same, so nothing at 1120 changed here. Not logged in WINDOWS.md or deferred-items.md, since this task may touch no other files.

## Known Stubs

None.

## Self-Check: PASSED

- Commits 56f86eb1 and 46b8c2db are on polish-1201, path limited, each ending with the Opus 5.5 trailer.
- All ten modified files are present. No images, STATE.md, ROADMAP.md or REQUIREMENTS.md were committed. This SUMMARY is not committed.

## Review

Two findings, both confirmed and fixed in 3d648fcd (path limited, Opus 5.5 trailer).

**1. Warning: a moderator's link below 1120px left focus on the page.** Confirmed. useCommentLink opens the column over the panel, then the popup open's card.focus() lands on a card under visibility: hidden, so focus fell to BODY and Escape did nothing.
- Fix: onCommentsChange hands focus to the comments heading for reason `link` as well as `reader`, in panel mode only. The card.focus() line is unchanged: the live check showed the heading keeps focus in both engines, so no guard was needed.
- Tests: the 0nu link case at 1000 now starts with no focus and expects the heading (tabindex -1, preventScroll), then the X back to the Comments button. A new case at 1200 shows a link over the map moves no focus. The Go pin in TestColumnOverThePanel now needs `(reason === 'reader' || reason === 'link')`. Both carry "Amended 2026-12-01 (quick 261201-0nu review fix)".
- Live check (port 9053, p9_0nu_fix_live, seedprofiles, one comment by voter.b, signed in as voter.a, Playwright 1.63, reduced motion, torn down):

| Engine | Width | Focus after the link | First Escape | Second Escape |
|--------|-------|----------------------|--------------|---------------|
| WebKit | 1024 | comments heading | column closed, Comments button, scroll 0 kept | report closed |
| Chromium | 1024 | comments heading | column closed, Comments button, scroll 0 kept | report closed |
| WebKit | 1200 | card, as before | column closed, card | report closed |
| Chromium | 1200 | card, as before | column closed, card | report closed |

No page errors. No screenshots.

**2. Nit: the moderator status line could miss a second announcement.** Confirmed. writeMessageCounter now empties the status line before its words, as comments.js speak(). Nothing is spoken on going back under 280, also as the comment box. New node case: 281, 280, 281 in both boxes writes an empty line, then "1 too many". The fake setText now keeps each write.

**Seen, not changed:** in Chromium at 1024, Shift+Tab from the column's X left the popup for the map credit, where Escape did nothing. This follows from 0nu's panel mode (reasoned from the layout, not probed further): over the map the panel stays visible, so Shift+Tab steps back into it; over the panel the rest of the popup is visibility hidden, so Shift+Tab skips it all. Outside both findings, so left alone.

**Owner choices left alone:** the 1120px OpenMapTiles credit note above.

**Gate at 3d648fcd:**
- go build and go vet pass.
- `node --test web/*.mjs`: 2069 pass, 0 fail (2067 before, plus 2 new cases).
- `go test ./... -p 1 -count=1 -v` under env -i on a fresh p9_0nu_fix_gate: PASS 7433, FAIL 0, SKIP 3 (TestGeocodeLive, TestOfficialLive, TestScreeningFixture), exit 0. Log at /private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/pol/fix/go-test.log.
- RED at 46b8c2db: the amended 1000 link case, the new 281, 280, 281 case and TestColumnOverThePanel fail. The new 1200 case passes at both, as it should.
- Databases p9_0nu_fix_live and p9_0nu_fix_gate dropped; port 9053 closed.
