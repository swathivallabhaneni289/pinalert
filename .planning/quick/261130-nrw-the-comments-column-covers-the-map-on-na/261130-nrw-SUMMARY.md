---
quick_id: 261130-nrw
slug: the-comments-column-covers-the-map-on-na
status: complete
date: 2026-11-30
subsystem: web map, laptop report panel, comments column
tags: [layout, laptop, comments, map, css]
requires: [261128-0cw]
provides:
  - "From 1320px the comments column sits beside the panel and the map narrows, as before"
  - "From 900 to 1319px the column lies over the map's left part (html[data-comments-over]); the zoom buttons, the chips row, the label and the credit move to its right"
  - "The pin is recentred in the middle of the map part right of the column"
  - "Below 1120px the column starts closed when a report opens; the Comments button opens it over the map"
affects: [web/static/js/map.js, web/static/js/report-page.js, web/static/css/report-panel.css, web/static/css/main.css]
key-files:
  created:
    - web/comments_over_contract_test.go
  modified:
    - web/static/js/map.js
    - web/static/js/report-page.js
    - web/static/css/report-panel.css
    - web/static/css/main.css
    - web/comments_resize_test.mjs
    - web/report_page_test.mjs
    - web/comments_side_contract_test.go
decisions:
  - "The 240px rule lands at 1120px (W - 880 >= 240), not at the brief's aside of about 1000px; COLUMN_ROOM_QUERY and its Go pin move it"
  - "The beside width stays at the brief's 1320px (a 430px map); 1280 to 1319 would also have fit a 400 to 429px map"
  - "Both widths read the window through mediaMatches, never the map, whose width the mode changes"
plan_head_before: fc93bb74679dc4ef177aad196efceb1879c5e72b
plan_head_after: 28f238637551ed8617dc4ccb109168884ec3cd9c
actuals:
  tokens: 11150
  tasks: 2
  commits: 3
duration: 41m
completed: 2026-11-30
---

# Quick 261130-nrw: the comments column lies over the map on narrow laptop windows

The laptop comments column now has three widths. From 1320px it sits beside the 520px panel and
the map narrows (the map is at least 430px). From 900 to 1319px it lies over the left part of the
map with its hairline and a soft shadow; the map keeps its full width, and the zoom buttons, the
chips row, the Disputed or Past label and the map credit sit to the right of the column. The pin
is recentred in the middle of the part still visible. Below 1120px the column starts closed when
a report opens, and the Comments button opens it over the map.

## Commits

| Task | Commit | Subject |
|------|--------|---------|
| 1 (tracer) | a58f2f81 | feat(quick-261130-nrw): the comments column lies over the map below 1320px |
| 2 | 2eae1402 | feat(quick-261130-nrw): the comments column starts closed on narrow laptop windows |
| live check fix | 28f23863 | fix(quick-261130-nrw): the Disputed label rises above the wrapped map credit |

All three are path limited and end with the Opus 5.5 trailer. This SUMMARY is not committed.

## What changed

- **map.js** (inside the 0cw comments section): `COLUMN_BESIDE_QUERY '(min-width: 1320px)'`,
  `COLUMN_ROOM_QUERY '(min-width: 1120px)'`, `COLUMN_OVER_ATTRIBUTE`, `columnStartsOpen`,
  `syncColumnRoom` (called from enterPanel before replaceAllPlacements and from exitPanel, both
  behind a typeof guard), `watchColumnRoom` (from init after watchMapBox; addEventListener or
  addListener), `onColumnRoomChange`, `columnCover` (measured: host right minus map left) and
  `moveBesideColumn` (unproject of the pin projected and shifted left by half the cover).
  `scheduleRecentre` calls moveBesideColumn. `moveTo(lat, lon, zoom)` is unchanged.
  buildPopupCard passes `columnStartsOpen: columnStartsOpen`.
- **report-page.js**: optional `hooks.columnStartsOpen`, read only in a local `startsOpen()`,
  asked in `open()`, `setHosted(on)` and `setCommentsMode(next)` before the column opens with the
  report. Never on a resize, the button, the X or Escape.
- **report-panel.css**: the narrowing grid is now `...[data-comments-open="column"]:not([data-comments-over]) .app-shell`.
  New over rules: the detail pane at z-index 1040, the column's `box-shadow: var(--shadow-column)`,
  `.leaflet-left` at `left: var(--comments-col)`, the chips layer and the label moved (the label
  also raised by one 44px target, `bottom: calc(var(--space-md) + var(--touch-target-min))`, so it
  clears the wrapped credit), the credit
  corner capped at `max(224px, 100% - column - 16px)`. Still one `@media`, no `rgb(`, no important flag.
- **main.css**: `--shadow-column: 2px 0 12px rgb(0 0 0 / 14%);` on the light `:root`.

## Tests

- Node, written first. RED at fc93bb74: the four over cases of Task 1 (1200 open, the 1320 resizes,
  the X then 1320, Back and phone) failed and the 1440 case passed. Task 2: two report_page cases
  failed at a58f2f81; the two resize cases that start closed failed with the Task 1 report-page.js.
  - comments_resize_test.mjs: harness width, `mediaMatches`, `setWidth`, a box model of the CSS,
    a 1000 pixels per degree project; 8 nrw cases. Every 0cw case passes unchanged.
  - report_page_test.mjs: 3 nrw cases (stays closed through open, setHosted and a mode change;
    asked only on an open; without the hook or true, as before).
- Go: new comments_over_contract_test.go (TestColumnRoomWidths, TestColumnOverTheMapLook,
  TestColumnRoomScript with a four space nested function cutter). A mutation check (startsOpen
  taken out of setHosted) fails TestColumnRoomScript.
- Amended pin: TestCommentsColumnBesideThePanel (new grid head, note "Amended 2026-11-30 (quick
  261130-nrw)"). No other existing pin tripped.

## Gate (worktree at 28f23863)

- `go build ./...` ok, `go vet ./...` ok.
- `node --test web/*.mjs`: 2039 pass, 0 fail (baseline 2028).
- `go test ./... -p 1 -count=1 -v` under env -i on a fresh p9_nrw_build_gate2 (after the fix; the first run at 2eae1402 on p9_nrw_build_gate gave the same counts): PASS 7421, FAIL 0,
  SKIP 3 (TestGeocodeLive, TestOfficialLive, TestScreeningFixture, by design). Exit 0, 22 package
  lines all ok. Log: scratchpad nrw/build/go-test.log. Database dropped.

## Live check (port 9031, p9_nrw_build_live, seedprofiles plus three curl comments on report 7; torn down)

Playwright 1.63, WebKit and Chromium, reduced motion on every probe, height 900. 0 failed checks.

| Width | Started open | Over mark | Map left to right (width) | Column left to right | Pin x | Middle of visible map |
|------:|:---:|:---:|---|---|---:|---:|
| 900 | no | yes | 520 to 900 (380) | 520 to 880 | 890 | 890 |
| 1000 | no | yes | 520 to 1000 (480) | 520 to 880 | 940 | 940 |
| 1024 | no | yes | 520 to 1024 (504) | 520 to 880 | 952 | 952 |
| 1100 | no | yes | 520 to 1100 (580) | 520 to 880 | 990 | 990 |
| 1119 | no | yes | 520 to 1119 (599) | 520 to 880 | 999 | 1000 |
| 1120 | yes | yes | 520 to 1120 (600) | 520 to 880 | 1000 | 1000 |
| 1200 | yes | yes | 520 to 1200 (680) | 520 to 880 | 1040 | 1040 |
| 1280 | yes | yes | 520 to 1280 (760) | 520 to 880 | 1080 | 1080 |
| 1319 | yes | yes | 520 to 1319 (799) | 520 to 889 | 1104 | 1104 |
| 1320 | yes | no | 890 to 1320 (430) | 520 to 890 | 1104.5 | 1105 |
| 1440 | yes | no | 920 to 1440 (520) | 520 to 920 | 1180 | 1180 |

(Below 1120 the column numbers are after pressing Comments. WebKit and Chromium gave the same numbers.)

- From 1120 up with the column open: the zoom control (890), the chips (944) and the credit corner
  (896) are right of the column edge (880); elementFromPoint hits the zoom in button, the first
  chip and every credit link (Leaflet, OpenFreeMap, OpenMapTiles, OpenStreetMap). The credit is
  Leaflet's `.leaflet-control-attribution` (MapLibre draws none here). It wraps to three lines
  (top 850) from 1120 to 1199 and two (top 866) up to 1280, one line from 1319.
- The theme toggle is in the top bar (1088, 69), so the wrapped credit overlaps no other control.
- At every width the column's X, the box and Post are hit by elementFromPoint.
- Stacking: `.app-shell`, `.pane--map`, `#map` and `.report-view-host` have z-index auto, no
  transform, no isolation, opacity 1 in both engines, so the pane's 1040 wins as planned.
- Resizes 1440, 1200, 1000, 1440, 1200, 1000, 1440 with focus in the box: the column stays open,
  one `.report-comments`, focus stays in the box, the pin stays right of the column each time.
- At 1000: opens closed, Comments opens it, Escape closes it with focus on the Comments button,
  a second Escape closes the panel (no over mark left), the panel Back and the browser back close it.
- Dark: the shadow computes to `rgba(0, 0, 0, 0.14) 2px 0px 12px`. Forced colours (Chromium): the
  hairline is 1px solid system colour, the shadow is dropped by the browser, every hit check passes.
- Phone 390 (both engines): the sheet opens and closes as before, no over mark.
- /demo at 1200 (starts open, over) and 1000 (starts closed, opens from the button): same layout,
  same hit results, no page errors.

## Notes for the owner

- **1120, not about 1000:** the brief's rule "under about 240px of visible map" lands at 1120px
  (the map shows W - 880 beside the column). Its aside said 900 to about 1000. This follows the
  rule. To follow the aside instead, change COLUMN_ROOM_QUERY to 1000 and the Go pin follows.
- **1280 to 1319:** the side by side layout would also fit there (a 400 to 429px map). 1320 is the
  brief's own width.
- **Keyboard focus on a pin under the column** is hidden while the column lies over the map,
  until it closes.
- **Below 1120 with a column the reader opened** (N5): the column covers its 360px and part of the
  credit; at 900 the zoom buttons too. Accepted: every report opens there with the column closed,
  so the map, its controls and its credit are whole, and the X, the button and Escape close it.

## Deviations from Plan

- Database and port names follow the task (p9_nrw_build_live and live2, p9_nrw_build_gate and gate2, port 9031), not
  the plan's p9_nrw_live and p9_nrw_gate.
- The live seed was lighter than 0cw's: seedprofiles plus three comments, no reply, likes or votes
  through curl. The checks are about layout, so nothing hung on them.
- The live probe's first link hit test measured a wrapped link at its bounding box centre (white
  space between lines); it now measures the first line box. Probe only, no product change.
- **[Rule 1, live check] The Disputed label sat on the wrapped credit (commit 28f23863).** The
  label (bottom left, `Showing disputed reports`, opaque) and the credit corner both start at
  896 in the strip right of the column; with the credit wrapped (1120 to 1280) their boxes met by
  18 to 34px and the label hid part of the credit lines. Fix: in the over rule the label's bottom
  is `calc(var(--space-md) + var(--touch-target-min))`, pinned in TestColumnOverTheMapLook.
  Re-probed in WebKit and Chromium at 1000, 1120, 1200, 1280 and 1319: label bottom 840, credit
  top 850 or lower, no overlap; the full probe again gave 0 failed checks. The full gate was rerun
  at 28f23863.
- Pre-existing, not changed: at 1320 and 1440 (the beside layout, as at 42c3d79d) the label box
  (bottom 884) and the one-line credit box (top 883) touch by 1px. Out of scope.
- Otherwise none: the plan was executed as written.

## Known Stubs

None.

## Self-Check: PASSED

- Files exist: web/comments_over_contract_test.go, web/static/js/map.js, web/static/js/report-page.js,
  web/static/css/report-panel.css, web/static/css/main.css.
- Commits a58f2f81, 2eae1402 and 28f23863 are ancestors of HEAD; `git rev-list --count fc93bb74..HEAD` is 3.
- `git diff --quiet 42c3d79d -- moderate.js moderate.css trust.js comments.js phone.css web/templates internal` exits 0.

## Review

Five findings from the review. Two fixed in two path limited commits, one confirmed and left for a
choice, one nit left with it, one owner note left alone.

| # | Severity | Finding | Outcome |
|---|----------|---------|---------|
| 1 | blocker | Below 1120px nothing recentred the map when the full report opened, so the pin sat half under the bottom edge and the credit | Confirmed and fixed (665d4e44). `enterPanel` calls `scheduleRecentre()` after the reopen when the page's comments stayed closed. The host is hidden, so the cover is 0 and the pin goes to the middle of the map. Pressing Comments still recentres into the strip right of the column. |
| 2 | warning | Below about 1010px, once the reader opens the column, it covers the map credit (required attribution) and the chips | Confirmed, not fixed: the brief asks for two things that cannot both hold here. At 900 the strip right of the column is 20px wide, so nothing in it can show four credit links. Each fix changes the design: raising the credit above the column covers the composer and Post; a narrower panel or column changes the layout; Leaflet 1.9.4 has no folded "i" credit, so it needs new code. Dropping the 224px floor only helps from about 1010 to 1119. Listed for the orchestrator with the reviewer's options (a), (b), (c). |
| 3 | warning | With the column over the map, Tab to an off screen pin let Leaflet's focus pan put it under the column | Confirmed and fixed (665d4e44, then 0632be23). `onPinFocus`, a capture `focus` listener on the map container, runs before the pin's own Leaflet focus pan. In over mode with the column open, it moves the pin clear at once with `panBy(..., { animate: false })`: right of the column plus 16px and below the tools layer (`toolsReserve()`). Leaflet's pan then finds the pin in view and does nothing. It works on every `.leaflet-marker-icon`, the GDACS pins included, and does nothing beside the panel, with the column shut, or without the panel. Only a keyboard focus moves the pin (`:focus-visible`, the same check as `keyboardFocus` in sheet.js, 0632be23). A press focuses the pin before its click, and a live check of 665d4e44 showed that a press on the top of a pin in the tools band moved the pin 28px and sent the click to the map, closing the report. |
| 4 | nit | Below about 1050px with the column open, the Disputed label is a sliver | Confirmed, left with finding 2. It is the same narrow band, and `report-panel.css` keeps its one `@media`. A floor pushes the words past the window's right edge, and anchoring it on the right puts them under the column. |
| 5 | nit | The column starts closed below 1120px, not at the brief's aside of about 1000px | Owner note, no change. To follow the aside instead, set `COLUMN_ROOM_QUERY` to 1000 (the Go pin `TestColumnRoomWidths` follows). |

### Tests

- comments_resize_test.mjs:
  - The 1000px case is amended: the open now recentres once with no shift, and the button recentre becomes the second move.
  - Three new cases: the open recentres once at 960, 1000, 1100, 1119, 1120, 1200 and 1440; a focused pin under the column moves right of it, past the bottom on both axes, and below the tools reserve; and no move beside the panel, with the column shut, in the bubble, or for a target that is not a pin.
  - The harness gained `map.panBy`, `readSpaceToken`, `toolsReserve` and a box for test pins.
- RED against the map.js at 28f23863: 4 of 17 cases fail. The press case fails against 665d4e44. GREEN at 0632be23: 17 of 17 pass.
- comments_over_contract_test.go, TestColumnRoomScript amended ("Amended 2026-11-30 (quick 261130-nrw review fix)"):
  - In `enterPanel`, the recentre comes after the reopen and the `commentsOpen()` test.
  - In `init`, the capture listener comes after `watchColumnRoom()`.
  - `onPinFocus` checks for the marker class and the over mark, and calls `columnCover(host)` and `panBy` with `animate: false`.

### Live check (port 9035, p9_nrw_fix_live with seedprofiles, torn down)

Playwright, Chromium and WebKit, with ?report=7 then Open full report:

- **Pin on open:** at 960, 1024 (700 tall), 1100 and 1119, the column starts closed and the pin is at the map's middle (x 740, 772, 810, 820). elementFromPoint hits the pin. After Comments it is at the middle of the strip (920, 952, 990, 999 or 1000). At 1200 it is at 1040 and at 1440 at 1180, as before. Same numbers in both engines and with motion on.
- **Tab at 1200 and at 1000 with the column open:** every focused pin is right of the column (left edge 896 or more, column edge 880). The GDACS pin was under the column before; it now lands at 896,190 to 992,234, below the chips and the zoom buttons, with 4 of 5 sample points on it. This holds with motion on, so Leaflet's animated pan stays out.
- **A press on a pin in the tools band** (the pin dragged to top 162, the tools end at 182, a press on its top at y 174): at 0632be23 the pin stays put on mousedown and the panel switches to that report in both engines. At 665d4e44 it moved to 190 and the click closed the report.
- **Not this task:** a few report pins along the bottom have their lower corners under the map credit. Leaflet's own focus pan puts them there, and it does the same with no panel open.
- No page errors.

### Gate (worktree at 0632be23)

- `go build ./...` and `go vet ./...` ok.
- `node --test web/*.mjs`: 2042 pass, 0 fail (was 2039).
- `go test ./... -p 1 -count=1 -v` under env -i on a fresh p9_nrw_fix_gate2 (the same counts as the first gate at 665d4e44 on p9_nrw_fix_gate): PASS 7421, FAIL 0, SKIP 3 (TestGeocodeLive, TestOfficialLive, TestScreeningFixture, by design), exit 0, 22 packages ok. The databases are dropped.

### Left for the orchestrator or the owner

- Finding 2: choose between (a) the credit above the column, (b) a folded "i" credit, and (c) a narrower panel below about 1010px or no floor.
- Finding 4 (the label) goes with that choice.
- Finding 5: 1120 or 1000.
- Not fixed: a switch to another pin below 1120px does not recentre, while at the base every switch did. Low risk, because the tapped pin is already on screen.
