---
quick_id: 261130-nrw
slug: the-comments-column-covers-the-map-on-na
date: 2026-11-30
type: quick
base: 42c3d79d
must_haves:
  truths:
    - "Laptop 1320px and wider: the comments column opens beside the 520px panel and the map narrows, exactly as at 42c3d79d (the map is at least 430px wide there)"
    - "Laptop 900 to 1319px: with the column open the map keeps its full width beside the panel; the column lies over the map's left part with a hairline and a soft shadow on its right edge; the zoom buttons, the chips row and the Disputed or Past label move to the right of the column; from 1120px up the map credit wraps inside the part of the map still visible"
    - "The report's pin is recentred in the middle of the map part right of the column whenever the column opens with the report, the reader opens or closes it, or the window crosses 1320px with it open; the pin never lies under the column"
    - "Under 1120px (less than 240px of map would show beside the column) the column starts closed every time the full report opens, and the Comments button opens it over the map; this rule is asked only when a report opens, never on a resize"
    - "Resizing across 1120px and 1320px both ways leaves the column open or closed as the reader had it, with one host and focus where it was; crossing 900px closes the report as at 42c3d79d"
    - "The open column paints above the map's zoom buttons, chips, label and credit, and below the top bar, its menus and the boxes"
    - "Escape, Back, the X, the Comments button, focus moves and the phone sheet behave exactly as at 42c3d79d"
  artifacts:
    - path: web/static/js/map.js
      provides: "COLUMN_BESIDE_QUERY, COLUMN_ROOM_QUERY, the data-comments-over root mark (syncColumnRoom, watchColumnRoom, onColumnRoomChange), columnStartsOpen, columnCover, moveBesideColumn, the recentre through it"
    - path: web/static/js/report-page.js
      provides: "hooks.columnStartsOpen, asked only where the column opens with the report"
    - path: web/static/css/report-panel.css
      provides: "the narrowing grid only without data-comments-over; the over rules: stacking, shadow, the moved zoom, chips and label, the wrapped credit"
    - path: web/static/css/main.css
      provides: "the --shadow-column token"
    - path: web/comments_over_contract_test.go
      provides: "the width arithmetic, the over look and the script order, pinned"
  key_links:
    - from: web/static/js/map.js
      to: web/static/css/report-panel.css
      via: "syncColumnRoom sets html[data-comments-over] below 1320px while the panel is open; every over rule and the narrowing grid key on it together with data-comments-open=column"
    - from: web/static/js/map.js
      to: web/static/js/report-page.js
      via: "buildPopupCard passes hooks.columnStartsOpen (mediaMatches(COLUMN_ROOM_QUERY)); open, setHosted and setCommentsMode ask it before the column opens with the report"
    - from: web/static/js/map.js
      to: web/static/js/map.js
      via: "scheduleRecentre calls moveBesideColumn, which measures columnCover and calls the unchanged moveTo(lat, lon, zoom) on a spot half the cover to the left of the pin"
---

# The comments column lies over the map on narrow laptop windows

## Why

Quick 261128-0cw put the comments in a column beside the 520px laptop report panel. The map
narrows to make room for it. Review measured the map with the column open: about 20px wide at
900px, 80 at 960, 144 at 1024, 220 at 1100 and under 400 below 1280. The filter chips are cut off.
The map credit links (Leaflet, OpenFreeMap, OpenMapTiles, OpenStreetMap) slide under the column,
and the credit is a licence matter. The owner leaves the polish to us. The orchestrator's design:
keep the map at least 400px wide with its controls and credit visible. Below that, the column
lies over the map instead of narrowing it. Where even that leaves too little map, the column
starts closed.

The widths. Let W be the window width and c the column width, clamp(360, 0.28W, 400). c is 360
for every W under 1286.

- **Beside (today):** the map is W - 520 - c. It is 400 at exactly 1280. This plan keeps the
  brief's 1320, where the map is 430. From 1280 to 1319 the column lies over the map instead, which
  costs nothing.
- **Over:** the map keeps W - 520, and the column covers c of it. So the part still visible is
  W - 880. That is no wider than beside. What over buys is that the zoom buttons, the chips, the
  label and the credit move into that visible part and are not squeezed by the grid. The map's
  size also stays still while the column opens and closes.
- **Starts closed:** W - 880 is under 240 for every W under **1120**. The brief's own rule ("under
  about 240px of visible map") lands at 1120. Its aside ("900 to about 1000px") does not. This plan
  follows the rule. To follow the aside instead, change the single constant COLUMN_ROOM_QUERY to
  1000 and its Go pin. Say this in the SUMMARY.

## Base and baseline

- Worktree /Users/swathivallabhaneni/code/pinalert/.claude/worktrees/column-narrow, branch
  column-narrow-261130, base 42c3d79d. Before editing, record `git rev-parse HEAD` in your own
  scratch subfolder `nrw/`. Anchor every edit by function names and strings, never by line numbers.
- Baseline at 42c3d79d:
  - `node --test web/*.mjs`: 2028 pass, 0 fail.
  - `env -i PATH="$PATH" HOME="$HOME" TZ=UTC go test ./web/ -count=1`: ok, and it needs no
    database.
- Before each task, write the new and amended node cases first, run them, and record which fail at
  HEAD.
- Another task is running in another worktree. Never edit moderate.js, moderate.css,
  comment_moderation.sql or moderation.go.
- Databases: only fresh ones named p9_nrw_*. Refuse a name that already exists, and drop each one
  at the end.
- Ports: only the one the orchestrator gives. Never 8080, 8090, 8784, 8792, or 8831 to 9023.
- No Python. No images in the repo.

## Pinned design

**N1. The width rules (map.js).** Everything new goes between the existing markers
`// ---- The comments beside the report (quick 261128-0cw) ----` and its End line, so
comments_resize_test.mjs cuts it with the rest.

- The constants:
  - `var COLUMN_BESIDE_QUERY = '(min-width: 1320px)';`
  - `var COLUMN_ROOM_QUERY = '(min-width: 1120px)';`
  - `var COLUMN_OVER_ATTRIBUTE = 'data-comments-over';`
  - Above them, a comment with the arithmetic from Why.
- Both rules read the **viewport** through `mediaMatches`, never the map's width. The mode changes
  the map's width, so reading the map would flip the mode back and forth.
- `columnStartsOpen()` returns `mediaMatches(COLUMN_ROOM_QUERY)`.
- `syncColumnRoom()`:
  - over is `panelOpen && !phoneDetail() && !mediaMatches(COLUMN_BESIDE_QUERY)`;
  - it sets `data-comments-over="true"` on `document.documentElement`, or removes it;
  - it returns true only when the mark changed;
  - the mark does not depend on the column being open. Every CSS rule keyed on it also needs
    `data-comments-open="column"`.
- Callers of `syncColumnRoom()`:
  - `enterPanel`: right after the line that sets PANEL_ATTRIBUTE, and before
    `replaceAllPlacements()`, so the page opens with the mark already right;
  - `exitPanel`: right after the line that removes PANEL_ATTRIBUTE;
  - guard both calls with `typeof syncColumnRoom === 'function'`. This is the precedent of
    `typeof noteSheetChange` in onCommentsChange. popup_footer_test.mjs and
    official_card_panel_test.mjs cut the panel functions without this section.
- `watchColumnRoom()`:
  - called once from `init()`, on the line after `watchMapBox(container);`;
  - it takes `window.matchMedia(COLUMN_BESIDE_QUERY)` and listens for change with
    `addEventListener('change', ...)`, or `addListener` when that is missing (the feed.js and
    theme.js pattern). With no matchMedia it does nothing.
- `onColumnRoomChange()`: when `syncColumnRoom()` returns true and the active report's page has its
  column open (`page.commentsOpen()` while panelOpen), call `scheduleRecentre()`.
  - Crossing 1120px changes no layout, so there is no listener for COLUMN_ROOM_QUERY.

**N2. The recentre clear of the column (map.js, same section).**

- `columnCover(host)`:
  - 0 when there is no map, no host, or the host is hidden;
  - otherwise `Math.max(0, Math.round(host.getBoundingClientRect().right -
    map.getContainer().getBoundingClientRect().left))`;
  - measured, never a literal (the toolsReserve precedent). Beside, it is 0.
- `moveBesideColumn(at, zoom, host)`:
  - cover 0: call `moveTo(at.lat, at.lng, zoom)`, exactly as today;
  - otherwise: the spot is `map.unproject(map.project(at, zoom).subtract([cover / 2, 0]), zoom)`,
    then `moveTo(spot.lat, spot.lng, zoom)`;
  - moveTo still adds its own tools shift. So the pin lands in the middle of the map part right of
    the column and below the chips, with moveTo's reduced motion rule.
- **Do not change `moveTo(lat, lon, zoom)`**, neither its signature nor its body.
  TestPlaceSearchScript looks it up by that exact text, and two node preambles stub it.
- `scheduleRecentre`:
  - replace `moveTo(at.lat, at.lng, map.getZoom())` with `moveBesideColumn(at, map.getZoom(),
    host)`, where host is `cards[id].page.commentsHost` when present, else null;
  - `invalidateSize({ animate: false, pan: false })` stays first;
  - its guards stay. onCommentsChange's triggers stay: an open with reason 'report', and an open
    or close with reason 'reader'.

**N3. The column starts closed (report-page.js).**

- `create(report, hooks)`: `hooks.columnStartsOpen` is an optional function. Without it the column
  opens as today, so the profile's report window and the existing tests are unchanged.
- Add a local `startsOpen()`. It returns false only when `hooksIn.columnStartsOpen` is a function
  that returns false.
- The column opens with reason 'report' in three places. Each opens only when `startsOpen()`:
  - `open()`. Otherwise it takes its existing close-with-'report' branch;
  - `setHosted(on)`, when hosted while opened;
  - `setCommentsMode(next)`, on a change to 'column'.
- It is asked nowhere else: not on a placement that keeps the mode, not on a resize, not on the
  button, the X, Escape or the browser back. So a resize never opens or closes a column.
- map.js `buildPopupCard` passes `columnStartsOpen: columnStartsOpen` next to onCommentsChange in
  the hooks of `PinalertReportPage.create`.

**N4. Over the map (report-panel.css, inside the one min-width 900px block, after the column
rules).**

Let O be the head prefix `html[data-report-panel][data-comments-open="column"][data-comments-over]`.

- The grid rule's head becomes
  `html[data-report-panel][data-comments-open="column"]:not([data-comments-over]) .app-shell`. Its
  value stays.
- `O .leaflet-container.report-view-host > .leaflet-detail-pane { z-index: 1040; }`
  - Why: Leaflet 1.9.4 gives every pane z-index 400. The map's control corners, the chips and the
    label all sit at 1000 in the page's stacking, so they would paint over the column. (On the
    map page the theme toggle is in the top bar, laid out by app-bar.css, not floating over the
    map, and the laptop notice card lives in the list pane, which the panel hides.)
  - 1040 is above all of them, and under the top chrome (1050), the menus (1060, 1070) and the
    boxes (1100 and up).
  - First confirm in the browser that `.app-shell`, `.pane--map` and `#map` make no stacking
    context of their own: computed z-index auto, no transform, no isolation. If one does, fix it
    there instead and say so in the SUMMARY.
- `O .leaflet-container .leaflet-detail-pane .leaflet-popup .report-comments:not([hidden]) {
  box-shadow: var(--shadow-column); }`. The hairline (`border-right`) is already on the column.
- `O .pane--map .leaflet-left { left: var(--comments-col); }` moves the zoom buttons.
- `O .pane--map > .map-tools { left: calc(var(--comments-col) + var(--space-2xl) +
  var(--space-md)); }`. This is feed.css's own inset plus the column.
- `O .pane--map > .map-label { left: calc(var(--comments-col) + var(--space-md)); max-width:
  calc(100% - var(--comments-col) - var(--space-md) - var(--space-md)); }`
- `O .pane--map .leaflet-bottom.leaflet-right { max-width: max(calc(240px - var(--space-md)),
  calc(100% - var(--comments-col) - var(--space-md))); }`
  - From 1120px up, the credit wraps inside the visible part.
  - Below 1120 it keeps a 224px box (N5).
  - First confirm in the browser which element draws the credit. The expected one is Leaflet's
    `.leaflet-control-attribution` in that corner. If MapLibre draws its own control, cap that one
    the same way.
- main.css, light `:root`, right after `--shadow-window`:
  - add `--shadow-column: 2px 0 12px rgb(0 0 0 / 14%);` with a one line comment. It is theme
    independent like its neighbours: the sheet's shadow, falling to the right.
  - Why here: TestReportPanelHasNoPhoneRules bans `rgb(`, a second `@media` and `(max-` in
    report-panel.css. That is why the shadow is a token and the mode is a root mark.
- Amend the comment above `--comments-col`, which says the map "gives the column its room rather
  than being covered by it". Add "Amended 2026-11-30 (quick 261130-nrw): ..." with the three widths
  in plain words.
- Add no `!important`, no `rgb(` and no second `@media`. Every rule that sets display keeps
  `:not([hidden])`.

**N5. Below 1120 with a column the reader opened.**

- The column covers its 360px, and the strip left visible can be narrower than the zoom buttons
  and the credit.
- This is accepted:
  - the reader opened the column there;
  - the X, the button and Escape close it;
  - every report opens there with the column closed, so the map, its controls and its credit are
    whole.
- Say this in the SUMMARY.

**N6. Unchanged.** All of these stay as at 42c3d79d:

- the Escape order (trust.js), Back, the focus moves and the X;
- the Comments button, aria-expanded and the count;
- the phone sheet and its history entry;
- the 900px close on a resize;
- `moveTo`, watchMapBox, arrangeCard and applyPopupPlacement;
- the profile's report window, the share page and the moderator screen.

Add no visible words.

## Task 1 (tracer): the column lies over the map below 1320px, end to end

- **Change:** N1 without `columnStartsOpen` being passed yet, plus N2 and N4. Define
  `columnStartsOpen()` now; Task 2 wires it.
- **Files:**
  - web/static/js/map.js
  - web/static/css/report-panel.css, web/static/css/main.css
  - web/comments_resize_test.mjs, web/comments_side_contract_test.go, and a new
    web/comments_over_contract_test.go
- **Harness additions** to comments_resize_test.mjs. Mark each "Added 2026-11-30 (quick
  261130-nrw)":
  - `state.width`: 1440 when wide, 390 when narrow.
  - A preamble `function mediaMatches(q)` that evaluates `(min-width: Npx)` against state.width.
  - `t.setWidth(n)`:
    - sets the width, and `wide = n >= 900`;
    - runs `onMapResize()` only when 900 is crossed;
    - then runs `onColumnRoomChange()`, standing in for the media listener.
  - FakeEl `getBoundingClientRect()` from a small model of the CSS:
    - the host is `{ left: 520, right: 880 }` when shown, and all zeros when hidden;
    - `env.map.getContainer()` returns its own FakeEl for the map;
    - its left is 880 while the column is open and the root has no data-comments-over, else 520;
    - its right is the width.
  - `env.map.project` returns a point `{ x, y, subtract([dx, dy]) }` on a fixed 1000 per degree
    scale, and `unproject` reverses it. The moveTo stub stays as it is.
- **Node cases to add** (comments_resize_test.mjs, prefix "nrw:"):
  - At 1440: enterPanel opens the column beside the panel. There is no over mark, and one recentre
    runs on the pin with no shift. The log is `moveTo 16.5,80.6 z15`.
  - At 1200: enterPanel opens the column with the over mark "true" and the root mark 'column'. One
    recentre runs on a spot 180px left of the pin: the logged longitude is the pin's less 0.18,
    within 1e-9.
  - Resizes with the column open:
    - 1440 to 1200: the mark is set, the column stays open, and there is one shifted recentre;
    - 1200 to 1440: the mark is removed, the column stays open, and there is one unshifted
      recentre;
    - 1440 to 1400, and 1200 to 1150: nothing recentres.
  - With the column closed by the X, crossing 1320 either way moves nothing.
  - Back (the popup closes and the panel exits) leaves no over mark. A resize to 390 leaves none
    either.
  - Every existing 0cw case passes unchanged.
- **Go:**
  - Amend TestCommentsColumnBesideThePanel to the new grid head, with the note "Amended 2026-11-30
    (quick 261130-nrw): the map narrows only from 1320px; below that the column lies over it."
  - New web/comments_over_contract_test.go. Give its helpers the prefix `cnrw`.
  - TestColumnRoomWidths:
    - read 520 from the `html[data-report-panel] .app-shell` grid, the clamp from `--comments-col`,
      and both widths from the map.js constants;
    - assert that W - 520 - c(W) >= 400 at the beside width;
    - assert that it is >= 240 at the room width and < 240 one pixel below it.
  - TestColumnOverTheMapLook:
    - every N4 head and declaration under min-width 900px;
    - `--shadow-column` declared once, on main.css's light `:root`, with its value;
    - report-panel.css still has exactly one `@media`.
  - TestColumnRoomScript:
    - in enterPanel: "panelOpen = true", then "syncColumnRoom()", then "replaceAllPlacements()";
    - in exitPanel: "panelOpen = false", then "syncColumnRoom()";
    - `init()` calls `watchColumnRoom()`;
    - watchColumnRoom names COLUMN_BESIDE_QUERY and both listener APIs;
    - scheduleRecentre calls `moveBesideColumn(`;
    - moveBesideColumn calls `columnCover(` and `moveTo(`;
    - the moveTo body names no columnCover.
  - Any other existing pin that trips (a stylesheet wide scan of `.map-tools`, `.leaflet-left`
    or z-index heads, for example) is amended with the same dated note "Amended 2026-11-30
    (quick 261130-nrw)" and listed in the SUMMARY. It is not a blocker.
- **Verify:**
  - `cd /Users/swathivallabhaneni/code/pinalert/.claude/worktrees/column-narrow && node --test web/*.mjs`
    shows 0 fail. Record the count.
  - `env -i PATH="$PATH" HOME="$HOME" TZ=UTC go test ./web/ -count=1` is ok.
  - `go build ./... && go vet ./web/...` is clean.
  - `grep -c "data-comments-over" web/static/css/report-panel.css` [HEAD=0 EXPECT>=7]
  - `grep -c "@media" web/static/css/report-panel.css` [HEAD=1 EXPECT=1]
  - `grep -c "var(--shadow-column)" web/static/css/report-panel.css` [HEAD=0 EXPECT=1]
  - `grep -c -- "--shadow-column: 2px 0 12px rgb(0 0 0 / 14%);" web/static/css/main.css` [HEAD=0 EXPECT=1]
  - `grep -c "COLUMN_BESIDE_QUERY = '(min-width: 1320px)'" web/static/js/map.js` [HEAD=0 EXPECT=1]
  - `grep -c "function moveTo(lat, lon, zoom) {" web/static/js/map.js` [HEAD=1 EXPECT=1]
- **Done:**
  - At 1200, the open column lies over the map with its shadow. The zoom buttons, the chips and
    the credit sit to its right, and the pin sits in the middle of what is visible.
  - At 1320 and up, nothing changed.
  - Commit, path limited: "feat(quick-261130-nrw): the comments column lies over the map below
    1320px".

## Task 2: the column starts closed where under 240px of map would show

- **Change:** N3, and map.js passes `columnStartsOpen` in buildPopupCard. Then run the live check
  below for both tasks.
- **Files:**
  - web/static/js/report-page.js, web/static/js/map.js
  - web/report_page_test.mjs, web/comments_resize_test.mjs, web/comments_over_contract_test.go
- **Node cases to add:**
  - report_page_test.mjs (prefix "nrw:"):
    - With `columnStartsOpen: () => false`, the column stays closed through `open()`, through
      `setHosted(false)` then `setHosted(true)` while opened, and through a mode change to
      'column'. The host stays hidden, aria-expanded is 'false', there is no root mark and no hook
      call. The button then opens it, with the hook getting (true, 'column', 'reader').
    - The rule is asked only when the report opens. Count the calls:
      - a placement that keeps the mode, the button and the X add none;
      - flipping the answer and then repeating a placement neither opens nor closes the column.
    - Without the hook, or with it returning true, the column opens as before.
  - comments_resize_test.mjs (prefix "nrw:"). The harness pages pass
    `columnStartsOpen() { return sandbox.columnStartsOpen(); }`, so the real map.js rule runs:
    - At 1000, enterPanel leaves the column closed. There is no root mark, the host is hidden, and
      nothing recentres, but the over mark is set. The button opens it over the map with one
      shifted recentre. The X closes it with one unshifted recentre.
    - At 1000, a switch to another pin starts closed again. At 1200 a switch opens it.
    - With the column open, 1200 to 1000 to 1440 keeps it open. With it closed at 1000, 1000 to
      1440 keeps it closed: the rule is never asked on a resize.
- **Go:** TestColumnRoomScript adds:
  - buildPopupCard passes `columnStartsOpen: columnStartsOpen`;
  - report-page.js names `hooksIn.columnStartsOpen` only in the `startsOpen` helper;
  - `startsOpen()` appears in the bodies of `open()`, `setHosted(on)` and `setCommentsMode(next)`.
- **Verify:**
  - Rerun everything from Task 1.
  - `grep -c "columnStartsOpen" web/static/js/report-page.js` [HEAD=0 EXPECT>=1]
  - `grep -c "columnStartsOpen: columnStartsOpen" web/static/js/map.js` [HEAD=0 EXPECT=1]
  - `git diff --quiet 42c3d79d -- web/static/js/moderate.js web/static/css/moderate.css web/static/js/trust.js web/static/js/comments.js web/static/css/phone.css web/templates internal`
    exits 0.
- **Done:**
  - At 1000 the full report opens with the column closed. The Comments button opens it over the
    map, with the pin in the visible strip.
  - Commit, path limited: "feat(quick-261130-nrw): the comments column starts closed on narrow
    laptop windows".

## Live check (after Task 2)

**Setup:**

- Use the port the orchestrator assigns and a fresh p9_nrw_live database.
- Seed it the way 0cw did: seedprofiles, plus comments, a reply, likes and votes through curl.
- Probe with Playwright, in WebKit and Chromium.
- Shots go only to the scratch folder.
- Tear the server and the database down at the end.

**Widths:** 900, 1000, 1024, 1100, 1119, 1120, 1200, 1280, 1319, 1320 and 1440.

**Record at each width, with the full report open:**

- the map's rect;
- the column's rect;
- whether the root has data-comments-over;
- whether the column started open.

**Checks:**

- **From 1120 up, with the column open:**
  - The zoom control's left, the chips layer's left and the credit corner's left are each at or
    right of the column's right edge.
  - elementFromPoint at the zoom in button, at the first chip and at each credit link returns that
    element.
  - The wrapped credit's rect overlaps no other fixed control on the page. Confirm that the theme
    toggle is in the top bar on this page, not floating at the bottom right.
- **At every width, with the column open:** elementFromPoint at the column's X, the box field and
  Post returns them.
- **Pin position:** after every recentre, the pin's screen x lies between the column's right edge
  and the map's right edge.
- **Resizes with the column open**, focus in the box: 1440, 1200, 1000, 1440, then back down.
  - The column stays open, with one `.report-comments`.
  - Focus stays in the box.
  - The pin is visible after each crossing of 1320.
- **At 1000:**
  - The report opens with the column closed, and Comments opens it.
  - Escape closes the column, then the panel.
  - Back works as before.
- **Looks:** light, dark, forced colours (Chromium), and reduced motion (the recentre does not
  animate).
- **Other pages:**
  - 390: the phone sheet opens and closes as before.
  - /demo: check at 1200 and 1000.

**Gate:** `go test ./... -p 1 -count=1` under env -i on a fresh p9_nrw_gate database, dropped
after.

## Threat model

| Threat ID | Category | Component | Severity | Disposition | Mitigation Plan |
|-----------|----------|-----------|----------|-------------|-----------------|
| T-261130-nrw-01 | Information disclosure | report-panel.css, map.js layout | low | accept | Layout only: no new input, request, storage or words. The map credit stays visible whenever a report opens (N4, N5). |
| T-261130-nrw-SC | Tampering | package installs | low | accept | No package is installed. |

## SUMMARY notes to include

- The 240px rule lands at 1120px, not at "900 to about 1000px". COLUMN_ROOM_QUERY and its Go pin
  move it.
- From 1280 to 1319 the side by side layout would also have fit (a 400 to 429px map). 1320 follows
  the brief.
- While the column lies over the map, keyboard focus on a pin under it is hidden until the column
  closes.
- Below 1120, a column the reader opens covers part of the credit.
- List every existing test pin amended beyond the ones named here.
- Record the map and column numbers for each width from the live check.
