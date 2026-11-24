---
quick_id: 261124-f3c
slug: comments-for-30-days-moderator-phone-bar-and-forced-colours-icons
date: 2026-11-24
status: complete
commits: 7
plan_head_before: 72db3bcedf73391f37cfc168955a905cdd978dd7
---

# Quick 261124-f3c: profile comments for 30 days, a solid phone bar on the moderator screen, icons in forced colours

A finished report on a public profile now opens with its comments, read only, for the full 30
days the profile lists it. The moderator screen and the Low data view get a solid top bar on the
phone. Every mask icon keeps a system colour in forced colours.

## 1. Comments of a finished report on a profile stay readable for 30 days

How each bullet of the plan was met:

- **The problem.** `CommentService.reportFor` answered not found past `HistoryWindow`.
  - It now has one body, `reportCheck`.
  - `reportFor` (Post, Like, Unlike, Flag) runs it as before.
  - `reportForReading` (List and ListReplies only) runs it with the viewer.
- **HistoryWindow is unchanged.** Focus, the Past tab and Updates do not move.
- **Only the read changes.**
  - Past the 7 days, a read asks a `ProfileOpener`. When it says the report opens, the read
    answers the comments with `open: false`.
  - A write past the 7 days still returns `ErrReportNotFound` before the opener is asked. The
    route answers 404 for Post, reply, Like, Unlike and Flag, as before.
- **The same rule, not a copy.**
  - `ReportService.ReportsOnProfile(profile, query)` now holds the blocked by you refusal and calls
    `ProfileReports` for the profile's own account.
  - GET /api/people/{username}/reports and the profile page both call it. They called
    `ProfileReports` directly before.
  - `ProfileReportGate.OpensOnProfile` runs the same steps:
    - the reporter's username (`MyUsername`);
    - `PeopleService.Profile` for the viewer (unknown, private, pending, deleted, or the reporter
      blocked the viewer: not found);
    - `ReportsOnProfile` (the viewer blocked the reporter: not found; the 30 day window, the cap of
      100 and the same visibility rules);
    - a row that opens with this report's id.
  - The gate passes the comment service's clock through `ProfileQuery.Now`.
- **What stays the same.**
  - A finished Rescue report never opens on a profile (no id), so it stays not found past 7 days.
    Inside 7 days it keeps its empty hidden list (03.1 D-23).
  - A report not on a public profile keeps the 7 day rule.
  - A withheld report is refused first, before any profile read.
- **Wiring.** The router builds comments before people, and people takes the comment service. So
  `comments.SetProfileOpener(service.NewProfileReportGate(people, deps.Reports))` is set right
  after the people service is built. It is a few lines in router.go, away from v8n's areas.
- **Self case.** Your own profile always opens, so a reporter reads the comments of their own
  finished report for 30 days even while their profile is private. This is the same rule the page
  follows.
- **Write on read.** `PeopleService.Profile` ends the follows of a person who lost the Reliable tag
  when it is touched (evaluate on touch, SC5). A comments poll in the 8 to 30 day band now touches
  it too, the same write a profile open makes.
- **The window (person-reports.js).** No code change was needed. It already builds the section
  with the server's `comments_open` and keeps `gone_as_closed`. That fallback is now reached only
  when a report leaves the profile while its window is open. The comments in person-reports.js and
  comments.js that said "the read serves 7" were updated.
- **Docs.**
  - The p5w SUMMARY is left as history.
  - "Amended 2026-11-24 (owner)" notes were added in 09-CONTEXT under D-07's amendment (where the
    7 day limit was written) and D-20's amendment.
  - docs/TRUST-MODEL.md got a new dated bullet after the 2026-11-23 amendment in "Reporter
    profiles".
  - The old sentence that said the comments read serves 7 days only is struck through, in both
    the TRUST-MODEL 2026-11-23 bullet and the 09-CONTEXT D-07 amendment. Each now points at the
    new note, and says Focus still serves 7 days.
  - The ListComments swagger text ("ended too long ago gets 404") is still true and was left
    alone, so the generated docs did not change.
- **Tests.**
  - internal/service/comments_profile_window_test.go:
    - TestProfileCommentsReadableFor30Days:
      - day 8 and day 29 readable and closed, through List and ListReplies;
      - day 31 not found;
      - day 3 unchanged;
      - no opener means not found.
    - TestProfileCommentsNotFoundAtDay8:
      - a private profile (and the reporter still reads their own);
      - the reporter blocked the viewer;
      - the viewer blocked the reporter;
      - a report the profile does not list (pushed past the cap of 100);
      - a withheld report;
      - a finished Rescue report.
    - TestProfileCommentsWritesStayRefusedAtDay8: Post, a reply, Like, Unlike and Flag all answer
      `ErrReportNotFound`, and nothing new is stored.
    - TestProfileReportGateFollowsTheProfileList: the gate agrees with the profile list row by row.
  - internal/api/handlers/comments_profile_window_e2e_test.go, over the real router:
    - 404 on a private profile;
    - 200 with the comment and `comments_open` false once the profile is public;
    - Post and Like 404;
    - 404 again once private.
  - web/comments_test.mjs, "a profile window report that ended days ago shows its comments,
    closed, with no box":
    - it uses the exact report shape person-reports.js builds, which
      person_report_window_test.mjs pins;
    - the comments are listed, "Comments are closed" shows, and there is no box and no Reply.
  - TestPersonPageFinishedRowOlderThanTheCommentsRead pinned the old 404 at 13 days. It now
    expects 200 with `comments_open` false, with a dated amendment note. This is the behaviour the
    owner asked for, not a weakened test.

## 2. The phone's moderator screen gets a solid top bar

- **Measured first.** In WebKit at 390x844, the Settings, Alerts and profile phone bar is:
  - 60px (`--app-topbar-height`);
  - `--color-bg`;
  - no bottom border (phone.css sets `border-bottom: 0`);
  - no safe area inset (no page uses `viewport-fit=cover` or `safe-area-inset-top`);
  - its last control 8px in and centred.

  Before the fix, the moderator screen's `.top-chrome` was 0px tall and the person button floated
  at 16px over the page.
- **The fix** is in chrome.css, under 900px only:
  - `body > .top-chrome:has(> .app-header)` is the bar: border-box, `height:
    var(--app-topbar-height)`, `background: var(--color-bg)`.
  - `body > .top-chrome > .app-header` is the button: top and right `var(--space-sm)`, so 8px in
    and centred.
  - `html:has(...)` gets `scroll-padding-top`, so a focused button scrolls clear of the bar. A
    text field focused while under the bar can stop about 4px short in WebKit (review nit, left).
  - The wrapper was already sticky, so the page starts at 60px and scrolls behind a solid bar.
  - The `:has` head matches only the two pages that draw the account header straight in
    `.top-chrome`. Every other page wraps it in `.app-topbar`.
- **Same height, background token, hairline and safe area inset.** The height and background
  tokens are the same. The phone bar has no hairline and no safe area inset, so this bar has none
  either (see Deviations).
- **The theme switch** is already hidden under 900px on every page (chrome.css), so the phone
  follows the device.
- **/low had the same floating button.** It was 0px tall with the button at 16px, over the Back
  and Reload row and the cards when scrolled. It is fixed by the same rule. On /low the Back and
  Reload row now sits under the bar, which holds only the person button.
- **The person button** sits at the same place on both pages: x 338 to 382, y 8 to 52 at 390px
  wide. That is the slot of the gear on the other phone bars.
- **The laptop is unchanged.** At 1280 the wrapper is still 0px and the button is at 16px on both
  pages, as before.
- **Files.** chrome.css only. phone.css is not loaded by these two pages, so it could not carry
  the rule. No markup changed, and the person menu is untouched.
- **The menu** opens fully on screen under the bar (y 60 to 266 at 390px) on both pages.
- **Test.** web/f3c_phone_bar_contract_test.go:
  - checks the tokens against app-bar.css and phone.css;
  - checks there is no hairline, like the phone title bar;
  - checks the 8px slot and the scroll padding;
  - checks every rule is in the phone media only;
  - checks the laptop base `.app-header` rule is unchanged;
  - checks both templates draw the header straight in `.top-chrome` and load chrome.css.

## 3. Icons that vanish in forced colours

- **The cause.** A mask icon is a box painted `currentColor` behind a mask. Forced colours turns
  that background into Canvas, so the icon paints Canvas on Canvas. A Chromium run before the fix
  found 242 failing icon checks. The plan's three were among them:
  - the theme switch `.auth-icon--sun` and `--moon`;
  - the person button `.auth-icon--user`;
  - the category `.icon-glyph--*` on profile rows, the feed and the report window.

  Every person menu icon failed too, including shield-check and map-pin, as did the sign in mail
  and lock.
- **The fix copies the bell and More pattern**: `forced-color-adjust: none` and a system colour.
  - auth.css `.auth-icon`: CanvasText, LinkText inside a link, ButtonText inside a button. This
    covers the person button, every person menu item, the theme switch and the sign in icons.
  - main.css `.icon-glyph`: the same three. This covers the category icons everywhere, including
    the profile rows and the report window glyph.
  - The top bar's `.app-icon` already had this rule (app-bar.css).
- **The sweep.** Every rule that draws a mask from a url was listed. These had no forced colours
  rule and now have one:
  - comments.css: the user glyph on a disc (`.comment__disc--glyph::before`, CanvasText), and
    More and the reply Cancel (`.comment__more-icon`, `.composer__cancel::before`, ButtonText).
    The heads repeat the long base heads so they win.
  - person.css: `.person-report__check-glyph`, the Being checked flag on a profile row.
  - trust.css: `.check-mark__glyph`, the Being checked flag elsewhere (ButtonText on its button).
  - moderate.css: `.mod-reason[aria-checked="true"]::before`, the check of the picked removal
    reason (ButtonText).
  - report-page.css: `.popup-card__actions .report-page__share:not([hidden])::before`, the Share
    glyph (ButtonText).

  Everything else already had a rule. The official chips and the alert banner use a system colour
  without `forced-color-adjust: none`. A Chromium check showed that an author system colour is
  kept in forced colours, so they were left alone. The official pin glyphs are covered by
  `.official-pin`, whose opt out is inherited.
- **Contract test.** web/f3c_forced_colours_contract_test.go:
  - TestF3cEveryMaskIconHasAForcedColoursRule maps all 105 mask icon rules to the forced colours
    rule that colours them. It fails on a new mask icon with no rule, on a missing rule, on a
    non system colour, and on a stale entry. A mutation that removed the `.auth-icon` rule made it
    fail.
  - TestF3cNamedIconsOptOutOfForcedColours pins each new rule's colour and its opt out.
- **Playwright Chromium check** (forcedColors active, light and dark, 1280x800 and 390x844):
  - **Pages:** Nearby, the report page, /low, /moderate, Settings, Alerts, My activity, a
    profile, and /login signed out.
  - **States opened:**
    - the person menu (Nearby, /low, /moderate, profile);
    - the report window on a finished row;
    - a reply on the report page, and the Share window;
    - a picked removal reason on /moderate;
    - Post a report with a category tile picked, so the selected and unselected tile glyphs are
      drawn.
  - **Being checked.** Two of ravi.k's reports got the Being checked mark (`flag_check_at`), on
    the scratch database only. That drew both flag glyphs: `.person-report__check-glyph` on the
    profile and `.check-mark__glyph` on Nearby.
  - **Result:** 952 icon checks, 0 failing, across 62 different icons. Before the fix, a smaller
    run (without the tile and Being checked states) had 242 failing.
  - Each drawn mask icon paints a non transparent colour that differs from the colour behind it.
  - The script is forced.cjs in the scratch folder. It is not committed: the repo has no
    Playwright dependency, and CI runs `node --test web/*.mjs`.

## Tests and checks

All on HEAD d6b65e79, the last code commit. After that, only two docs sentences were struck
through, and `go test ./web/` was run again on them:
- `go build ./...` and `go vet ./...` are clean.
- `go test ./... -p 1 -count=1 -v` ran on the scratch database p9_f3c, under env -i with only
  PATH, HOME, the Go cache paths and DATABASE_URL. Every package was ok.
  - 2582 top level tests passed and 0 failed.
  - 3 were skipped. All three are live checks that run only when an environment variable is set:
    TestGeocodeLive, TestOfficialLive and TestScreeningFixture. None is a skipped database test.
- `node --test web/*.mjs`: 1772 of 1772 pass.
- The Chromium forced colours check: 952 icon checks, 0 failing (part 3).

## Live look

Own server on port 8809 with the scratch database p9_f3c_live:
- ENV=development, the log mailer, and MODERATOR_EMAILS=voter.a@example.com (a made up seeded
  address).
- Seeded with `go run ./cmd/seedprofiles` (built binary).
- On that database only, ravi.k's traffic report was moved to end 10 days ago, with two made up
  comments.

Every screenshot is in
/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/2574caf2-6d41-4dbd-95b5-bd3c870af095/scratchpad/f3c/shots/.

- **Moderator screen, phone, WebKit 390x844 touch, light and dark.**
  - A 60px bar in the page colour, with the button at 338 to 382 by 8 to 52.
  - The page starts at 60px.
  - Scrolled to 520px, the points just inside the bar's bottom edge hit only the bar.
  - Files: live-moderate-top-390-light.png, live-moderate-scrolled-390-light.png,
    live-moderate-scrolled-390-dark.png, menu-_moderate-webkit-390-dark.png (the menu open under
    the bar).
- **/low, phone.** The same bar and button.
  - Files: live-low-top-390-light.png, live-low-scrolled-390-light.png,
    live-low-scrolled-390-dark.png.
  - Before: before-_moderate-webkit-390-light-s300.png and before-_low-webkit-390-light-s300.png
    show the button floating over the page.
- **Laptop 1280x800, light and dark.** Unchanged: the wrapper is 0px and the button is at
  1220 to 1264 by 16 to 60.
  - Files: live-moderate-top-1280-light.png, live-low-scrolled-1280-dark.png.
- **The profile report that ended 10 days ago.** In WebKit, phone and laptop, light and dark, the
  window opens with both comments, "Comments are closed" and no box. The traffic glyph is drawn.
  - Files: live-profile-window-10days-390-light.png, live-profile-window-10days-1280-dark.png,
    and the 390-dark and 1280-light pair.
- **Forced colours, Chromium.**
  - Files: forced-profile-menu-1280-light.png and -dark.png (the theme switch, the person button,
    every menu icon and the row type icons), forced-profile-rows-390-dark.png,
    forced-profile-window-390-light.png, forced-moderate-menu-390-dark.png.
- **Nothing scrolls sideways.** scrollWidth equals clientWidth on every page measured, at 390 and
  1280.
- **Nothing touches.** The menu starts 8px under the button, and the content starts at the bar's
  bottom edge.
- The iPhone simulator was not driven.

## Deviations

1. **No hairline and no safe area inset on the new bar.** The plan asked for "the same height,
   background token, hairline, and safe area top inset" as the other phone pages. The phone title
   bar of Settings, Alerts and a profile measures `border-bottom: 0`, and no page uses a safe area
   inset. So copying it means no hairline and no inset. The height and background tokens match.
2. **chrome.css, not moderate.css and phone.css.** The plan preferred those two files.
   - phone.css is not loaded by the moderator screen or /low.
   - Copying the rule into moderate.css and low.css would let the two pages drift.
   - So one phone only rule went into chrome.css, which both pages load. Its `:has` head matches
     only those two pages.
3. **The button slot.** The person button sits 8px in, the slot the phone title bar gives its last
   control (the gear), on both pages. Before, it was 16px in on both. It still matches /low,
   because /low got the same fix.
4. **The Playwright forced colours check is a scratch script**, not a committed test, for the
   reason given in part 3. Its result is recorded above.
5. **An existing test changed its expectation.** TestPersonPageFinishedRowOlderThanTheCommentsRead
   now expects 200 and closed at 13 days, because the owner changed that rule. It carries a dated
   note.
6. **Housekeeping.**
   - The commit ledger and sentinel files of the executor protocol were not written. The task
     forbade writing into the worktree's git folder. The base above was recorded in the scratch
     folder instead.
   - The third commit's message was amended once before anything was pushed, to fix a count in
     its body.

## Review fixes

One finding, confirmed and fixed in dc3dadd4.

- **The finding.** For a report that ended 8 to 30 days ago, the profile's report window offered
  Flag and Block on other people's comments. The server refused both every time:
  - Flag and `BlockableAuthor` still go through `actOnComment` and `reportFor`, which keep the
    7 day rule.
  - The day 8 tests now show this: Flag answers `ErrReportNotFound` and `BlockableAuthor`
    answers `ErrCommentGone`. Over the router, both POSTs answer 404.
- **The fix.** This matches the plan, which says flagging stays refused there.
  - `CommentList.ReadOnly` and a new `read_only` member on the list answer are true only when the
    read is served past the 7 days by the profile rule.
  - comments.js hides Flag and Block when it is true. More hides with them, unless the comment is
    your own, which keeps Delete.
  - Swagger was regenerated, and the list's member set test now includes `read_only`.
  - A closed report inside the 7 days is unchanged: it still shows Flag and Block.
- **Not built (owner call).** Block is a safety action. Letting a reader block an author or flag
  a comment for the whole 30 days would mean routing Flag and `BlockableAuthor` through the
  reading path, which changes the rule. It is left for the owner to decide.
- **Tests.**
  - TestProfileCommentsReadOnlyPastTheWindow: day 8 is read only and refuses both; day 4 is
    closed, not read only, and Block and Flag work.
  - The router test checks `read_only` at day 8, with flag and block-author answering 404.
  - Two mjs tests: a read only list has no Flag, Block or empty More, and your own comment keeps
    Delete; a poll that turns read only drops them at once.
  - `go build ./...` and `go vet ./...` are clean.
  - `go test ./... -p 1 -count=1` on the scratch database p9_f3c_fix: 2583 top level tests
    passed, 0 failed, and the same 3 live checks were skipped.
  - `node --test web/*.mjs`: 1774 of 1774 pass.
- **Live check.** Server on port 8812 with p9_f3c_fix, seeded, signed in as anita.r, in WebKit at
  390x844 touch and 1280x800, light and dark.
  - ravi.k's report 5 ended 8 days ago: `read_only` true, the comment listed, no More, Flag or
    Block, "Comments are closed".
  - Report 6 ended 4 days ago: `read_only` false, and More opens with Flag and Block.
  - Nothing scrolls sideways.
  - Screenshots are in
    /private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/2574caf2-6d41-4dbd-95b5-bd3c870af095/scratchpad/f3c-fix/shots/.
  - No colour changed, so forced colours was not run again.
  - The database was dropped afterwards.

## After the merge (2026-11-25)

Two review nits were left by the fix pass and are handled on main after the merge:

- **Low data row on the phone.** `low.css` now sets the row's `padding-right` to `var(--space-md)`
  under 900px, so Reload sits at the right edge again; the person button is in the bar above.
  Pinned in TestF3cPhoneBarOnPagesWithNoAppBar.
- **Focused text field.** Not changed. The SUMMARY line above and the contract test comment now
  say a text field can stop about 4px short of the bar in WebKit.
- **Merge.** comments.js keeps both builds' checks: Flag and Block hide for a view only account
  (v8n) and for a read only list (this task).
