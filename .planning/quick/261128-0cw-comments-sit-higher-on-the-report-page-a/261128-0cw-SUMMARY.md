---
quick_id: 261128-0cw
status: complete
date: 2026-11-30
base: f1571217
plan_head_before: a56f31357fa3a191356a6cdc954a25e338d6c28e
plan_head_after: ba2b5af02db5b511ce5ed57d6f02e00dbb93633f
commits: 4
key-files:
  modified:
    - web/static/js/report-page.js
    - web/static/js/comments.js
    - web/static/js/map.js
    - web/static/js/trust.js
    - web/static/js/flag.js
    - web/static/css/report-panel.css
    - web/static/css/report-page.css
    - web/static/css/comments.css
    - web/static/css/phone.css
    - web/static/css/trust.css
    - .planning/phases/08-report-page-and-comments/08-CONTEXT.md
---

# Quick 261128-0cw: comments beside the report, a small Flag and an icon Share

On a laptop the comments open in a column beside the 520px report panel, and the map narrows and recentres on the pin. On a phone they open full screen as a modal dialog. Flag is now a small outlined "Flag" button at the right end of the badge row. Share is a 44px button with only its icon. "What happened so far" lists the newest event first, with the action word in semibold. Stop updates is under the history.

## Commits

| Task | Commit | What |
|------|--------|------|
| 1 | 3a953db9 | The laptop column and the shared comments host (from the earlier run) |
| 2 | e72dcaf2 | The phone sheet: dialog rules, Tab wrap, inert, visual viewport, history entry |
| 3 | b64d760b | Small Flag in the badge row, icon Share, history newest first, 08-CONTEXT lines |
| fix | ba2b5af0 | Two focus bugs found in the live check (see Deviations) |

## Gate (at ba2b5af0)

- `go build ./...` and `go vet ./...` are clean.
- `node --test web/*.mjs`: 2012 pass, 0 fail. The baseline was 1962.
- `go test ./... -p 1 -count=1 -v` on a fresh p9_0cw_build_gate under env -i: PASS 7390, FAIL 0, SKIP 3. The 3 skips are by design: TestGeocodeLive, TestOfficialLive and TestScreeningFixture. The run exited 0, and the database was dropped afterwards.

## Cases that failed before the code (against report-page.js at 3a953db9)

- Task 2 sheet cases:
  - the modal dialog;
  - the Tab wrap;
  - the visual viewport;
  - the report closing under the sheet.
- "0cw: a repeat placement moves no node": failed against map.js at b64d760b.
- The X closes the sheet case passed even before the code, since nothing was inert then. It still pins the close order: focus is refused under inert.

## Amended tests (each marked "Amended 2026-11-28 (owner, quick 261128-0cw)")

- report_page_test.mjs:
  - build once: Share has no words, and is named and titled Share;
  - timeline states: newest first, and the sentence is a text node;
  - child order across a resize: Flag sits in the pills, and Stop updates comes after the page node.
- TestReportPageNodeStaysLast (report_page_contract_test.go).
- TestMuteMountedBeforeFlag (mute_contract_test.go).
- TestPhoneDetailMapScript (phone_layout_contract_test.go): the arrangeCard order now goes through put.
- TestComposerPinnedOnLaptopOnly (comments_contract_test.go): the sheet's sticky box is allowed.
- TestF3cEveryMaskIconHasAForcedColoursRule list: the two removed Flag row glyphs are gone, and the new pane Flag glyph is added.
- Added test helpers:
  - FakeEl in report_page_test.mjs: inert-aware focus, querySelectorAll, getClientRects, style, nextSibling, nodeType, createTextNode;
  - comments_resize_test.mjs: nextSibling, plus a fake history for the report view section;
  - report_view_test.mjs: go(n).

## New tests

- report_page_test.mjs:
  - sheet cases: closed on open, dialog, Tab wrap, X and close order, inert restore, viewport, report closing under it, not at the foot, focusin guard;
  - history cases: order, dot/text/time, strong word, no rewrite;
  - Share;
  - repeat placement.
- report_view_test.mjs, the sheet's history entry: push, the X going back, browser back, go(-2) in pushed mode, back in url mode, and the column never touching history.
- comments_resize_test.mjs: a resize across 900px with the sheet open ends at Nearby in one traversal; the column never touches history.
- comment_escape_test.mjs: Escape in the sheet; the Tab wrap with the real comments.js.
- comments_test.mjs: the sheet's sticky box adds no keyboard room.
- flag_dialog_test.mjs: four setFlagShort cases.
- comments_side_contract_test.go:
  - TestCommentsSheetOnThePhone;
  - TestCommentsSheetDialogScript;
  - TestSmallFlagKeepsConfirmWhereItWas (P8);
  - TestIconShareAndHistoryLook.

## Live check (port 9005, p9_0cw_build_live, seedprofiles plus curl comments, a reply, likes and votes; torn down)

- **Laptop, 1280, 1440 and 1024, light and dark, WebKit:**
  - The column sits at left 520. It is 360 wide at 1280 and 1024, and 400 wide at 1440.
  - The map is not covered, and the pin is centred horizontally in what is left.
  - Flag is 86x44 at the right of the badge row, reading "Flag" with the tooltip "Flag this report".
  - Share is 44x44.
  - The history is newest first with the bold word. The time is muted in the panel and uses the text colour on the phone.
  - Stop updates is the last row.
  - The bubble Flag still reads "Flag this report", with no tooltip, in actions.
  - There is one host and one comments section.
  - It matches the prototype pictures, with the asked changes.
- **Escape order, 1280:**
  - In the box: the column closes and focus goes to the Comments button. Enter reopens it.
  - With More open: the menu closes, then the column, then the panel.
  - With focus on Confirm: the column closes first and focus stays on Confirm. The next Escape closes the panel and the address returns to Nearby.
- **Phone, 390, WebKit:**
  - The sheet is 390x844 over the bottom bar, with role dialog, aria-modal and labelled by the heading. Focus goes to the heading.
  - The top chrome and Back are hidden while it is open, and the wrapper is inert.
  - The box is sticky at the bottom.
  - Shift+Tab from the heading wraps to Post, and Tab stays inside.
  - The browser back closes only the sheet, and focus returns to the button.
  - Escape and X work the same way.
  - Resizing to a laptop with the sheet open leaves no inert, no mark, no sheet entry, and the address at Nearby.
- **Confirm compared with the base build (srv-head, same database and report):** WebKit tops are 181 at 390, 210 at 320 and 179 at 1280 before and after, so Confirm is not lower. At 320 there is no sideways scroll, and Flag fits on the badge row.
- **Forced colours, Chromium:**
  - The Flag outline is ButtonText.
  - Every new glyph (Flag, Share, Comments, X) is ButtonText with forced-color-adjust none.
- **Reduced motion:** every probe ran with reduce. The recentre uses moveTo's own rule.
- **/demo at 1280 and 390:**
  - The column opens in the panel and the sheet opens on the phone.
  - The history shows the bold words.
  - There is no Flag and no Share, as before.
  - No page errors.
- **Not done:**
  - The iPhone simulator (the real Safari clipping of the fixed sheet, and the keyboard over the box) was not checked, because no one confirmed it was free. The sheet is built outside the scroller like Back, but only the simulator proves it.
  - The 1100px map width was not measured live.

## Narrow laptop map widths with the column open

- 900px: about 20px (computed)
- 1024px: 144px (measured)
- 1100px: about 220px (computed)
- 1280px: 400px (measured)
- 1440px: 520px (measured)

At 1280 the filter chips scroll sideways in the 400px map. This was built as the owner chose and left for the owner to decide.

## Notes for the owner

- On a laptop, leaving a report takes two Escapes while the column is open: the column first, then the panel. This follows the innermost-first rule.
- Stop updates now sits under the history, as planned. People will see this change.
- In WebKit, a Tab past the last field stops once on the page itself before coming back into the sheet. This is the browser's own stop.
- A switch to another report under an open phone sheet (from a notification) can leave one older report entry in the history. It was out of scope, and no case showed it.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Focus dropped from the Comments button when the laptop column closed**
- **Found during:** the live check, in WebKit and Chromium.
- **Issue:**
  - Closing or opening the column resizes the map, and onMapResize places the card again.
  - arrangeCard's insertBefore of the actions group, even though it was already in place, took the focus off the Comments button. Focus ended on body.
- **Fix:** arrangeCard moves a node through `put`, which moves it only when it is not already in place. The last rows are placed from the end backwards. The node order is unchanged.
- **Files:** web/static/js/map.js, plus pins in three Go contract tests.
- **Commit:** ba2b5af0

**2. [Rule 1 - Bug] Safari Tab left the sheet for the map**
- **Found during:** the live check, in WebKit.
- **Issue:** WebKit's default Tab skips buttons, so from the field it went to the map markers behind the sheet. Only the popup container's siblings are inert.
- **Fix:**
  - While the sheet is open, a focusin listener brings focus back: to the first control, or to the last after Shift+Tab.
  - A dialog element, or a page locked with data-modal-open (the Delete, Block and Flag boxes), keeps its focus.
- **Files:** web/static/js/report-page.js
- **Commit:** ba2b5af0

**3. [Rule 3 - Blocking] The word "Flag" note in flag.js names the task "quick task 0cw"**
- **Why:** TestFlagDialogCopy forbids the digits 112 in flag.js, and "261128" contains them.

### Other

- The sheet's Go pins live in comments_side_contract_test.go, not phone_layout_contract_test.go.
- The keyboard room proof is in comments_test.mjs, where the real comments.js runs.

## Known Stubs

None.

## Self-Check: PASSED

- Commits 3a953db9, e72dcaf2, b64d760b and ba2b5af0 are on comments-up-261128.
- Every file listed above exists.
- The p9_0cw databases are dropped, and port 9005 is free.

## Review

Nine findings were checked. One commit fixes the real ones: 66fcbbc4, "fix(quick-261128-0cw): review fixes, new comment in view, hover look, 44px head".

### Fixed

- **A new comment landed out of sight after Post (warning).** Confirmed in both the column and the sheet.
  - With `opts.revealPosted` (report-page.js passes it), a post that is not a reply scrolls the section so the new comment ends just above the pinned box. It never goes under the head row.
  - The scroll is smooth, or instant with reduced motion. It runs two frames after the focus returns to the field. The first live run showed why: WebKit stopped a smooth scroll started in the same frame as that focus, and left it at scrollTop 0.
  - A reply keeps its place. The profile report window passes no option, so it is unchanged.
  - Live on port 9011, the new comment sat at 673 to 765 with the box top at 765 on the phone (WebKit and Chromium), and at 605 to 721 with the box at 721 on the laptop. This held with reduced motion both on and off.
- **Grey sticky hover on the Comments button and Share (warning).** Confirmed: trust.css's generic hover was (0,7,0) and the buttons' own was (0,4,0).
  - Their hover and press heads now repeat the generic chain. The open look's head does too, and it comes after the hover rule.
  - Live with hover: the closed toggle and Share are white with a text-colour edge, and the open toggle keeps its surface fill.
  - A Go pin (TestCommentsButtonOutranksGenericHover) checks the specificity and the order. TestCommentsButtonLook is amended for the new on head.
- **Forced colours: on looked the same as off (two nits, one fix).** In forced colours the open button has a 2px edge. Live in Chromium with forced colours: 2px open, 1px closed, height 44px.
- **Laptop head row was 53px (nit).** Confirmed. The extra height came from the padding around the 44px X; border-box alone would not have helped. The vertical padding is gone, so the row is 45px: 44px plus the 1px hairline. The phone sheet head (60px) is unchanged.

### No code change

- **iPhone simulator check (warning).** The review already ran it, with shots in /private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/cup5/sim/shots:
  - 07 sheet open
  - 10 and 11 keyboard and typed box
  - 12 and 13 closed with X and with back
  - 18 reply thread and More menu
  - 19 Escape
  - 20 swipe

  The only problem it found was the sticky hover, fixed above. No shot shows a post made inside the sheet. The new scroll after Post was proven in Playwright WebKit and Chromium, not in the simulator.
- **The 'You confirmed it.' row has no bold word (nit).** This is as the brief says: the server sends kind yours with tone neutral, and timelinecopy.go stays.

### Owner choices, left alone

- **The map is narrow with the column open from 900 to about 1100px:** about 20px at 900, 80px at 960, 144px at 1024 and 220px at 1100. The chips are cut off. The map credit line slides under the column, so its links (Leaflet, OpenFreeMap, OpenMapTiles, OpenStreetMap) are covered. The credit is a licence matter, so this one is worth deciding soon. Options:
  - Let the column cover the map below about 1100px.
  - Keep a minimum map width.
  - Keep the credit inside the map.

### Gate after the fixes

- node --test web/*.mjs: 2017 tests, 2017 pass, 0 fail.
- go test ./... -p 1 -count=1 -v on a fresh p9_0cw_fix_gate under env -i: exit 0. There were 2736 top level passes and 7391 with subtests, with 0 fails. The 3 skips are the live network and fixture tests TestGeocodeLive, TestOfficialLive and TestScreeningFixture. No database test skipped.
- The p9_0cw_fix_live and p9_0cw_fix_gate databases are dropped, and port 9011 is free.
