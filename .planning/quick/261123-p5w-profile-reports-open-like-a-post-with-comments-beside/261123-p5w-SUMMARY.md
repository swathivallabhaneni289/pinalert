---
quick_id: 261123-p5w
slug: profile-reports-open-like-a-post-with-comments-beside
date: 2026-11-23
status: complete
plan_head_before: 27e7cccf699d0928a59bb87bcf646db4642c0e89
plan_head_after: 9ca9f855
commits: 4
# commits counts the four code commits (27e7cccf..9ca9f855); this summary adds
# two docs commits after them.
---

# Quick 261123-p5w: profile reports open like a post, with the comments beside the report

Every report on a profile now opens like an Instagram post: on the laptop a centred window with the report on
the left and its comments on the right, on the phone a full screen window with the comments under the report
and the comment box pinned at the bottom. Finished reports open too, with read only comments. Comments look
like Instagram everywhere, and the Public profile switch says what a profile shows.

## What changed

**Server** (`64667faf`)
- `internal/service/profilereports.go`:
  - A finished (resolved or expired) row keeps its report id and its words. The profile coarsener empties the
    words, so they are put back from the stored report.
  - A finished Rescue needed row keeps neither, so it does not open (03.1 D-23, the category still exists as
    `rescue_needed`).
  - Every row carries `ConfirmedCount`, `DisputedCount` and their capped numerals, plus `Opens`.
  - Live rows now carry the rough area line too, which the window shows.
  - Kept as before: the coarse point, the date only end, the 30 day window, the cap of 100 and the visibility
    rules.
- `internal/api/handlers/people.go`: the JSON row sends `id` and `description` for every row that opens, and
  `confirmed_count` and `disputed_count` for every row. Its notes and the swagger text are dated. Swagger was
  regenerated with the repo's `swag` v1.16.4.
- `internal/api/handlers/person_page.go`: the page row model has `Opens`, `ReportID`, `Category`, `Severity`,
  `CommentsOpen` and `Live`. Its second line is the counts line, `Flood · Medium · 6 confirmed · 1 disputed`.
- Docs:
  - `docs/TRUST-MODEL.md` ("Reporter profiles" and the limits list) and
    `.planning/phases/09-followable-reporter-profiles/09-CONTEXT.md` (D-07, D-20) carry an
    "Amended 2026-11-23 (owner, Phase 9 check 1)" note.
  - The note says plainly what is lost. With the id, Focus (`/?report=ID`) gives the exact point and the times,
    and comments have their own times. A profile row can now be matched to the anonymous Past row of the same
    report.
  - The coarse area and date only rule now holds on the profile surface only.

**Comments everywhere** (`8a1c643c`; report page on laptop and phone, and the new window)
- The line under a comment is `2 min ago · Reply` on both sizes, with the username and the words on one running
  line. The phone only line order in `phone.css` (time beside the username, words on their own line) is gone.
- The thumbs up and its count sit in a column at the right end of each comment. It is still a real button with
  aria-pressed and a 44px target, and still a thumbs up.
- Delete, Flag and Block moved into one More button (the shipped ellipsis icon, aria-label
  "More for this comment", aria-haspopup menu, aria-expanded, aria-controls). It sits at the right end of the
  line under the words and opens a small menu of real buttons:
  - Only the items that apply are in it: Delete for your own (and your held) comment, Flag and Block for
    others', Flag only for a New member. No More button shows when nothing applies or on a placeholder.
  - Keyboard: Enter, Space and ArrowDown open it on its first item and ArrowUp on its last. The arrows, Home and
    End move. Escape closes it and returns focus to More without closing the window or panel around it. Tab and
    a press elsewhere close it.
  - It opens above the More button when there is no room below.
  - The Flag window, the Block box and the Delete box are unchanged and return focus to More.
- Kept: View N replies folding, @username replies, the box, the held, removed and deleted lines, and the
  Reporter mark.

**Profile rows and the report window** (`5c6d974a`)
- Every row but a finished Rescue row is one button with a chevron and a visible focus ring. The second line is
  the counts line. The finished row's area line moved from the row into the window, because the row's second
  line is now the counts line. A finished Rescue row stays plain and keeps its area line in the row.
- The window (`#report-window`) is the app's one window (`window.css`), widened with
  `--app-window-width: 1040px`.
  - Laptop: up to 90% of the screen tall, two columns with a hairline between, each scrolling on its own. The
    Comments N head is pinned at the top of its column and the box at its bottom.
  - Phone: full screen, the report then the comments scrolling together, the box sticky at the bottom.
  - The report half shows:
    - the category icon in the severity colour (grey when finished) and the status chip;
    - the words at heading size and the counts line;
    - the disputed line, if any;
    - Posted N ago or Ended date, and the rough area;
    - Show on map for a live report only, following only the server's own `/?report=ID`.
  - A finished report shows "Comments are closed" and no box, as the server's `comments_open` says.
- `comments.js` is reused as is. It is mounted inside the two host classes `comments.css` scopes its rules to
  (`.leaflet-container .report-page`; no Leaflet is loaded on the page). It is created per opening and closed
  with the window, so its 30 second poll stops.
- The X and Escape close the window and return focus to the row. A press on the dim area does nothing, as in the
  windows with a typed field. Escape stands aside while a box or the Flag window is open.
- While the window is open the page behind is inert and does not scroll. The Flag window, the comment boxes, the
  toast and the status line stay usable. The scroll lock is put back after the Flag window's own unlock.
- The page now loads `app.js`, `comments.js`, `flag.js`, `comments.css` and `modal.css`, plus the Flag dialog,
  the two comment boxes and a toast, only when it has reports. The Activity page already loads `app.js` the same
  way.

**Settings** (`9ca9f855`)
- One more muted line under the Public profile switch: "Your reports from the last 30 days show on your
  profile." It uses the same `place-row__sub` style as the line above it, on phone and laptop.

## Tests

The full gate ran in an isolated scratch database (`p9_p5w`) under `env -i`.
- `go build ./...` and `go vet ./...`: clean.
- `node --test web/*.mjs`: 1765 pass, 0 fail. The baseline was 1747.
- `go test ./... -p 1 -count=1 -v`: 7079 pass, 0 fail, 3 skip. The baseline was 7075, 0 and 3. The three skips
  are the network-only live tests (`TestGeocodeLive`, `TestOfficialLive`, `TestScreeningFixture`), the same as
  the baseline.

New tests:
- `TestProfileReportsFinishedOpenWithCounts`: a finished row carries its id, words, ended state, date only and
  counts; a live row carries counts; withheld and removed reports are never listed.
- `web/person_report_window_test.mjs`, 9 tests:
  - every kind of row opens the window, with live comments open and finished ones closed;
  - Show on map appears on a live report only;
  - the X and Escape close the window and return focus to the row;
  - the inert lock spares the boxes, and Escape waits while a box is open;
  - opening a second row replaces the first;
  - a bad href or a bad id is ignored.
- `web/report_window_contract_test.go`: the markup, the two arrangements in `person.css`, and the More menu
  look.
- `web/comments_test.mjs`: 9 new More menu and layout tests.

Amended with dated notes:
- `TestProfileReportsFinishedAreCoarse` and `TestProfileReportsRescueKeepsD23`;
- `TestProfileReportsRoute`, `TestPersonPageRecentReports` and `TestPersonPageFinishedRowsAreCoarse`;
- `TestPersonReportsSection`, `TestPersonColumnHeadsAndHoverKeepContrast`, `TestCheckMarkContract`,
  `TestFlagScriptLoadOrder`, `TestCommentBlockIsAButton`, `TestNewControlsMeetTouchTarget`,
  `TestReadOnlyLabelsRoundedControlsNot`, `TestPersonProfileCompact` and `TestPanelComposerPinnedToPanelBottom`;
- `TestPeopleAndReportsSection` and `TestPeopleAndReportsRowOrder`;
- six focus and order checks in `comments_test.mjs`.

## Live look

Setup:
- Own server on port 8795, scratch database `p9_p5w_live`, `ENV=development`, the log mailer.
- Seeded with `go run ./cmd/seedprofiles`, so only made up example.com people.
- Comments, replies and likes were added through `POST /api/reports/{id}/comments` and the like routes on
  ravi.k's live report 7 and finished report 5. Report 5's end time was moved forward briefly in the scratch
  database so the real route accepted them, then put back.

Checks, in Playwright WebKit at 390x844 (touch), 1280x800 and 1440x900, light and dark: 156 of 156 checks
passed.
- The profile rows show the counts line on every row, and every row opens.
- The live and the finished row each open the window. On the laptop the comments sit beside the report
  (1040x720 window, box at the bottom of the comments column). On the phone they sit under the report (full
  screen, box at the bottom).
- The More menu holds Delete only on your own comment and Flag and Block on others'. Escape closes it with
  focus back on More, and the menu stays inside the screen.
- Liking works from the right end.
- The finished report shows "Comments are closed", with no Reply, no Like, no box and no Show on map.
- The X and Escape close the window, focus returns to the row and the page is unlocked.
- The report page comments are in their new look on the laptop panel and the phone page.
- The Settings line shows in the same colour as the line above it.
- Nothing scrolls sideways and no two controls overlap.

A second probe drove the real Flag window, Block box and Delete box from the More menu inside the report window
at 390x844 and 1280x800. All 16 checks passed:
- Flag opens above the window with focus on its title.
- Go back returns focus to More, with the window still open, the page still inert and the scroll lock still on.
- Escape then closes the window.
- Block and Delete each open their box, and Cancel returns focus to More.
- `app.js` makes no feed read on a profile.

Screenshots: `390x844-9-flag-from-menu.png` and `1280x800-10-block-box.png` in the same folder.

Two defects found in the look and fixed before commit:
- The Flag item lost its menu style after a poll (its class was rewritten).
- The More button jumped right when a comment had no likes (the like column collapsed).

Screenshots are in
`/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/2574caf2-6d41-4dbd-95b5-bd3c870af095/scratchpad/p5w/shots/`,
for example:
- `1280x800-light-2-live-window.png`
- `1440x900-dark-6-finished-window.png`
- `390x844-light-2-live-window.png`
- `390x844-dark-4-menu-other.png`
- `390x844-light-7-report-page.png`
- `1280x800-light-7-report-page.png`
- `390x844-light-8-settings.png`

## Deviations

1. **"Comments are closed" keeps its existing words.** The window reuses `comments.js`'s existing closed line,
   which reads "Comments are closed" with no full stop. The plan quoted it with one. It was kept so the report
   page and the window say the same thing.
2. **The More button sits at the right end of the line under the words, not under the like.** The thumbs up has
   its own column at the right end, centred on the comment as Instagram places its like. The More button ends
   the `2 min ago · Reply` line. Stacking both in the right column made every comment 24px taller. Both are at
   the right of the comment.
3. **The phone window pins the box with sticky, not fixed.** The phone report page keeps its box in the flow;
   the window pins it as the plan asks. It uses `position: sticky` inside the window's own scroller, because a
   fixed box inside a scroller is clipped on iPhone Safari. The comments root and host are `display: contents`
   there, so the sticky box holds. `TestPanelComposerPinnedToPanelBottom` names this one exception.
4. **A test pin changed scope instead of the CSS prefix.** `comments.css` scopes every rule to
   `.leaflet-container .report-page`. The window mounts the comments inside those two host classes rather than
   changing every head, which many tests pin.
5. **Follow up for the owner (not done here, other task's file): the privacy text is now out of date.**
   `web/templates/legal_body.html.tmpl` line 126 says "A report that has ended shows only a rough area and the
   date it ended, with no time and no link to the report." That no longer holds, because a finished report
   opens with its words and comments.
   - The file belongs to the parallel quick task 261123-k2n, so it was not touched.
   - Suggested words once k2n has merged: "A report that has ended shows its words, a rough area and the date it
     ended, and opens with its comments."
6. **Smaller comment words on the phone report page.** The comment words on the phone report page are now label
   size (14px) instead of body size (16px). The phone rule that set 16px also put the words on their own line;
   removing it puts the username and the words on one line as asked, at the laptop size. The owner did not ask
   for the size change. If 16px is wanted back on the phone, it is one rule in `phone.css`.
7. No migration was needed.

## Threat Flags

| Flag | File | Description |
|------|------|-------------|
| threat_flag: linkability | internal/service/profilereports.go | A finished report on a public profile now carries its report id and words, so a username can be matched to the anonymous Past row of the same report through Focus. Owner accepted (profiles are opt in); a finished Rescue report keeps neither. |

## Self-Check: PASSED

- Commits `64667faf`, `8a1c643c`, `5c6d974a` and `9ca9f855` are on the branch.
- The new files `web/person_report_window_test.mjs` and `web/report_window_contract_test.go` exist.

## Review fixes

Commit `76a53624`. All three findings were real. Findings 1 and 3 are the same bug, so one fix covers both.

1. **Finished rows that ended 8 to 30 days ago opened with a blank comments column (findings 1 and 3).**
   - The cause: the profile lists finished reports for 30 days, but the comments read serves them for only 7.
     On a 404, `comments.js` hid the whole section.
   - The fix: the window now passes `gone_as_closed` to `comments.js`. A 404 then shows the heading and the one
     quiet line "Comments are closed", with no list, no count and no box. This also holds after the 30 second
     poll. The report page still hides the section, as before.
   - This is the narrow option. Showing the comments of older reports (option a) would change the Focus rule
     that the timeline and Share follow, so it is left for the owner.
   - D-07 in 09-CONTEXT and `docs/TRUST-MODEL.md` now say what an older finished row shows.
   - New tests:
     - `TestPersonPageFinishedRowOlderThanTheCommentsRead`: a row that ended 13 days ago opens, and its read
       answers 404; a row that ended 4 days ago reads with `comments_open` false.
     - A `comments_test.mjs` test: hidden by default, closed when asked, the same after the poll.
2. **Tab and Escape slipped out of the report window (finding 2).**
   - Tab is now caught on the document in the capture phase. Each press moves by hand to the next or previous
     control, wrapping at either end.
   - The title and the page count as before the first control. Tab from an open comment menu moves on from its
     More button.
   - Escape is caught on the document in the bubble phase. It skips an Escape already used, and it waits while
     a box or the Flag window is open. So the menu's and the reply's own Escape still come first.
   - Escape from inside the comment box, with no reply target, still does not close the window. The box stops
     every key, as before.
   - Three new tests in `person_report_window_test.mjs`. The fake document now has capture and bubble listeners.

Skipped: nothing.

Tests:
- `go build ./...` and `go vet ./...`: clean.
- `node --test web/*.mjs`: 1769 pass, 0 fail.
- `go test ./... -p 1 -count=1 -v`: 7080 pass, 0 fail, 3 skip. The 3 skips are the same network-only tests as
  before.
- All of these ran in the scratch database `p9_p5w_fix` under `env -i`. The database was dropped afterwards.

Live look:
- Port 8798, seeded with `cmd/seedprofiles`, signed in as anita.r, on /u/ravi.k.
- Playwright WebKit at 390x844 (touch) and 1280x800, light and dark: 72 of 72 checks passed.
- Report 6 (ended 10 November, read 404) and report 5 (ended 19 November) both show "Comments are closed" with
  no box. The list is not left busy, and nothing scrolls sideways.
- 40 presses each of Tab, Option+Tab and Shift+Tab never left the window, and each reached the comment box and
  Post.
- Shift+Tab from the title stays inside. A press on the report words followed by Escape closes the window, with
  focus back on the row. The menu's Escape closes only the menu.
- Screenshots are in
  `/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/2574caf2-6d41-4dbd-95b5-bd3c870af095/scratchpad/p5w-fix/shots/`,
  for example `laptop-light-finished-6.png` and `phone-light-finished-6.png`.

Owner question left open: should a profile's finished reports show their comments for the full 30 days? That
means widening the comments read for profile rows, which changes the Focus parity rule (review W5).
