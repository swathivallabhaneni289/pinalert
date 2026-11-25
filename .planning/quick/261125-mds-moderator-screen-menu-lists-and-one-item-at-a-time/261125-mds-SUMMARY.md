---
quick_id: 261125-mds
slug: moderator-screen-menu-lists-and-one-item-at-a-time
date: 2026-11-25
status: complete
subsystem: moderator screen
tags: [moderate, ui, history, accessibility]
key-files:
  modified:
    - web/templates/moderate.html.tmpl
    - web/static/js/moderate.js
    - web/static/css/moderate.css
    - web/moderate_contract_test.go
    - web/moderate_ratings_contract_test.go
    - web/moderate_remove_test.mjs
    - web/moderate_ratings_test.mjs
    - web/f3c_forced_colours_contract_test.go
    - web/layout_rules_contract_test.go
    - internal/api/handlers/moderator_e2e_test.go
  created:
    - web/moderate_views_test.mjs
plan_head_before: a82bbdc8329f2b580c9c8d25bd3f82624424ba7e
commits: 4
---

# Quick 261125-mds: the moderator screen, a menu, one list and one item at a time

The moderator screen is now one page with three views kept in the address (`?part=<word>&item=<id>`): a
menu of eight parts built like the Settings rows, one part at a time as a single column of cards with no
buttons, and one item at a time with every why block and its actions. After a decision the next item of
the same list opens in place, so fifty flagged reports can be worked through in a row, and Back still
lands on the list.

## What changed

- **web/templates/moderate.html.tmpl.** A side column holds the h1, Refresh lists and the menu (a nav
  labelled "Moderator lists", eight rows, a hidden count beside the six lists, a chevron). Each part is
  a view wrapper around its section, in menu order. Every list, count and empty line keeps its id. Find
  a report is a section with its own heading. The one item view holds Back, the place in the list and the
  item. The line "Only moderators can open this page." is gone, and each part's line is shortened. The
  menu links are relative (`?part=people`), so the template still writes no `/moderate` address.
- **web/static/js/moderate.js.** The lists are kept as data (listData, commentData) and drawn as cards.
  A router reads only the closed part words and a whole number item, then shows the menu, a part or an
  item. It uses pushState to open a part or an item, and replaceState to move on after a decision or a
  409, to put a bad address right, and for the laptop default. It handles popstate, keeps the scroll
  position and the card of a list in its history entry, and moves focus to the new view's heading and
  back to the card or menu row. Every API call, body and answer, the Why remove? box, the Ratings tool
  and the toasts are unchanged.
- **web/static/css/moderate.css.** The phone shows the menu first and each part or item as its own view.
  The laptop has a 300px sticky menu column and the open view in the rest of the screen, with the right
  inset kept clear of the person button and the light and dark button. There are card, menu row, Back,
  cap line and gone line rules, and forced colours rules for the new chevron, the card and the menu box.
  The bands and the card grid of quick 261123-q7r are gone.

## How each bullet of the plan was met

### 1. The menu
- **Rows in the plan's order**, built like `.place-row`: label, value on the right, chevron, 52px rows,
  a hairline between rows, one box with a 12px corner. The order is pinned by `TestModerateViewsMarkup`.
- **Counts only above 0.** `setMenuCount` hides a count of 0. A part with 0 still opens and shows its empty
  line (node test "a part shows only its list ...").
- **Refresh lists** sits in the menu column and updates every count, list and the open view (settleView).
- **The heading** stays "Moderator screen". The "Only moderators" line is gone.
- **Laptop.**
  - The menu is a sticky left column of 300px (see Deviations). The open part has `aria-current="page"`
    with the surface fill and weight 600, never a pill.
  - The right side uses the rest of the screen.
  - On first open it shows the first part in menu order with items, else Flagged by people, and writes
    that part with replaceState (node test "the laptop opens the first part ...").
- **Phone.** The menu is the first view, and a tap opens the part as its own view.

### 2. A list
- **The head.** The heading with its count and at most one short line ("Hidden by flags first, then most
  flags.", "Scored near the line, newest first.", "Waiting longest first."). On the phone a Back button
  built like `app-topbar__back` (44px, the arrow, 8px corners, no border) goes to the menu. It is hidden
  on the laptop, where the menu stays in view.
- **The items.** Each card is one link with `--space-md` padding, `--space-sm` between cards, a hairline,
  the 8px card corner, a 44px minimum and the global focus ring.
- **On each card:**
  - Line 1 is the feed's category icon (`icon-glyph`), category, severity word and age.
  - Line 2 is the text, cut to two lines with an ellipsis.
  - Line 3 is the signal:
    - flags: "5 flags · mostly False or a hoax"
    - check: the top score line, for example "Harassment 0.41"
    - pending: "Waiting 2 hours"
    - asks: "Asked for review"
    - removed: "Spam · by Asha"
    - comments: "2 flags"
  - A "Hidden" mark shows for a report hidden by flags or held, and for a held comment. A chevron sits
    at the right.
- **No buttons on a card** (node test checks every card).
- **Many items.** The server order and cap are kept. "Showing the first N." shows when a list holds fewer
  items than its count or reaches the cap (node test with 100 of 140).

### 3. One item
- **Top row.** Back and the place, for example "2 of 3". Back returns to the list at the same scroll
  position and puts focus on the card (node tests and the live look: scroll 1065 before and 1065 after
  the browser's Back).
- **The whole item** is today's row: the id line (now the view's h2), category and age, the written line,
  the full text, the why blocks, the "Removed by" line and View on the main page. A comment item has the
  comment, its report ("Flood report 3") and its flags.
- **Actions** are real buttons at the end of the item, 44px: Keep and Remove, Restore and Keep removed,
  Restore, and Keep and Remove on a comment. Remove still opens the unchanged Why remove? box. The does
  line is one short sentence, for example "Keep clears the flags; Remove hides it and tells the author."
- **After a decision:**
  - the toast says what happened;
  - the item leaves its list and every count updates;
  - the next item opens with replaceState and focus on its heading;
  - after the last item the view goes back to the list with its empty line, by the browser's own Back
    when the list is the entry behind, so no extra entry is left.
  - The live look made three decisions in a row with the history length unchanged, and the browser's
    Back then landed on `?part=people`.
- **Another moderator first (409).** "Already handled." shows on the row and in the toast, the lists
  are read again, then the view moves to the next item with replaceState. In the live look, two
  moderators opened the same item and the second one was moved on.
- **Find a report** is a view with today's form. A found report opens as `?part=find&item=N` with today's
  Find actions and "Found report N." as its place. Back returns to the Find view, and a reload looks the
  report up again.
- **Ratings** is a view holding the unchanged tool (its 11 node tests pass unchanged in behaviour).

### 4. The address
- **The forms** are `?part=people|check|comments|asks|pending|removed|find|ratings` and `&item=<id>`:
  - pushState to open, popstate handled, replaceState for moving on, for a 409 and for the laptop
    default;
  - a reload on an item loads the lists, then opens it.
- **Validation.**
  - Only the eight words count, and an item must match `^[1-9][0-9]{0,14}$` and be in the loaded list.
  - An unknown part shows the default view and the address is put right. An item not in the list shows
    the list with "That item is no longer in this list.". A non number item shows the list.
  - Nothing from the address is written as markup: only setText, the closed words and a Number are
    used, and a node test feeds `<img src=x>` as a part.
- **No server change.** `TestModeratorPageQueryStringChangesNothing` (new e2e test) shows that seven
  query strings, including a script tag and a negative item, give a moderator the same body and headers
  as the bare page (Cache-Control no-store), and give anonymous and unlisted visitors the same plain 404
  as an unknown page.

### 5. What stays the same
- **No API, SQL, migration, write route or server code changed.**
- **Unchanged parts:** the two-moderator handling (`seen_action`, Already handled), the Remove reasons
  box, the Ratings tool, the toasts, the phone top bar of quick 261124-f3c, the person menu, the laptop
  theme switch, and the 404 for everyone else.

### Design rules
- **Tokens only.** No new colours. Every length outside the tokens is named in the stylesheet header.
- **Nothing vibe coded.** No pill, gradient, emoji, hero text or scroll animation, and no transition or
  animation in moderate.css (pinned).
- **Buttons and links.** Actions are buttons. Cards and menu rows are links styled as cards and rows,
  never underlined.
- **Few words.** The describing lines were cut or shortened, and the hint "Nothing needs a decision
  here..." left.
- **The same features on phone and laptop.** Only the placement differs, and the two phone only hide
  rules are named in `sizeOnlyNamed`.
- **Targets.**
  - The live look found no control under 44px, no overlapping controls and no sideways scroll at 320,
    390 and 1280.
  - Light and dark were both checked.
  - Forced colours in Chromium: the chevron has its own rule, listed in
    `TestF3cEveryMaskIconHasAForcedColoursRule`. The arrow (`auth-icon` in a button) and the category icon
    (`icon-glyph` in a link) use their existing rules.
- **Accessibility.**
  - Focus goes to the new view's heading (tabindex -1, set from script) and back to the card or row on
    Back.
  - The menu is a labelled nav.
  - A count is read as "Flagged by people, 3" through a visually hidden comma.
- **No em or en dashes** in code, copy or commits (checked).

## Tests

- **`go build ./...` and `go vet ./...`:** clean.
- **`node --test web/*.mjs`:** 1804 tests, 1804 pass, 0 fail, 0 skipped (18 in the new
  moderate_views_test.mjs, 15 in moderate_remove_test.mjs, 11 in moderate_ratings_test.mjs).
- **`go test ./... -p 1 -count=1 -v` on the scratch database p9_mds, under `env -i`:**
  - 22 packages ok, exit 0.
  - 7171 PASS lines (tests and subtests) and 0 FAIL.
  - 3 SKIP, the checks that skip by design without their keys: TestGeocodeLive, TestOfficialLive and
    TestScreeningFixture. No database test skipped.
  - It was run after the last code commit; the moderator handler tests alone: 254 PASS lines.
- **Amended tests, each with a dated note "Amended 2026-11-25 (owner, quick 261125-mds)":**
  - TestModerateUsesSetTextOnly: 'href' is now written twice, and the second is pinned to viewHref and
    readAddress with their closed set checks.
  - TestModerateFindParsesReportParam: the lookup moved to findReport.
  - TestModerateTransportAndNoPolling: 8 listeners, and the one window listener is popstate.
  - TestModerateScreenCopy: the new and shortened words, and the part names twice.
  - TestModeratePageAssets: menu order, 10 headings and 8 sections.
  - TestModerateStylesheet: cards, menu rows, the laptop column and no card grid.
  - TestModerateCommentsSection.
  - TestModeratorRatingsSection: "Ratings" twice.
  - TestModeratorPageRenders (e2e): the new lines and the menu.
  - The two node harnesses: views, history and openItem.
  - The f3c map and sizeOnlyNamed.
- **New tests:** TestModerateViewsMarkup, TestModeratorPageQueryStringChangesNothing and
  web/moderate_views_test.mjs.
- **No two-moderator, privacy or 404 test was weakened.**
  - TestModerateNotLinkedAnywhere is unchanged and passes, because the menu links are relative.
  - The seen_action and Already handled tests still run, now through the item view, and the new tests
    add two more.

## Live look

- **Setup.**
  - Server on port 8813 with ENV=development and the log mailer.
  - Scratch database p9_mds_live, seeded with `go run ./cmd/seedprofiles`, then made up moderation data
    by SQL there.
  - MODERATOR_EMAILS was mod-one@example.com and mod-two@example.com (made up).
  - Data: 56, then 55 after top ups, reports flagged by people; check, pending, comments, review asks
    and removed items in every other list.
- **Runs.**
  - Playwright WebKit at 390x844 touch (with `tap()` on one full decision pass) and 1280x800, light and
    dark.
  - WebKit at 320x640.
  - Chromium forced colours at 1280 and 390.
  - Every flow pass reported no problems: no sideways scroll, no target under 44px, no overlapping
    controls, no page errors.
  - The decision passes ran at 390 light, 390 dark, 1280 light, 1280 dark and 390 light with tap. Two
    of them flagged "last item" only because the topped up data held more asks than the script
    expected, so Keep removed rightly moved on to the next ask; the tap pass reached the true last ask
    and showed the empty line.
- **Screenshots** are in
  `/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/2574caf2-6d41-4dbd-95b5-bd3c870af095/scratchpad/mds/shots/`:
  - the phone menu: `webkit-390-light-01-first.png`
  - a part: `webkit-390-light-02-part-people.png`, `webkit-390-dark-02-part-removed.png`,
    `webkit-320-light-02-part-people.png`
  - an item of each kind: `webkit-390-light-03-item-{people,check,comments,asks,pending,removed}.png`,
    `webkit-390-dark-03-item-asks.png`
  - laptop: `webkit-1280-light-01-first.png` (Flagged by people 55), `webkit-1280-dark-03-item-people.png`
  - Find: `webkit-1280-light-06-find.png`, `webkit-1280-light-07-find-item.png`
  - Ratings: `webkit-1280-light-08-ratings.png`
  - the gone line: `webkit-390-light-05-gone.png`
  - forced colours: `chromium-1280-light-forced-02-part-people.png`,
    `chromium-390-dark-forced-03-item-people.png`
  - decisions: `actions-webkit-390-light-02-why-remove.png`, `actions-webkit-390-light-01-after-keep.png`,
    `actions-webkit-390-light-04-already-handled.png`, `actions-webkit-1280-dark-01-after-keep.png`,
    `actions-webkit-390-light-tap-06-asks-empty.png`
- **Teardown.** The server was stopped, and p9_mds_live and p9_mds were dropped. No image is in the repo.

## Deviations from the plan

1. **The menu column is 300px, not about 280px.** At 280px, "Flagged by people" and "Text check not
   finished" wrapped to two lines; 300px keeps every label on one line.
2. **The comments cap is 200, not 100.** The server caps comments at 200
   (`CommentModerationQueueLimit`), so the comments list says "Showing the first 200." at its cap.
3. **The heading "Flagged by the automatic check" is now "Flagged by the check",** to match the menu
   row the plan names.
4. **The Find field's label is now "Report id or link",** because "Find a report" became the view's
   heading.
5. **The hint "Nothing needs a decision here. Use Find a report ..." was removed** (few words). Each
   part keeps its own empty line.
6. **Small choices the plan left open:**
   - a Removed card with no recorded reason says "No reason given";
   - a comment card with 0 flags shows its reason words (for example "Near the line");
   - a comment card's line 1 is "Comment · Flood report 3 · age", because a comment has no severity.
7. **A heading that takes focus from script draws no ring,** as the window titles do
   (`.logout-confirm__title`). The first load does not move focus.
8. **[Rule 1, bug] The decision id after Keep removed.** Rows are now drawn from the stored lists, so
   after Keep removed on an ask the Removed list's copy of the report would have sent a stale
   `seen_action`. actionDone now writes the new decision id into every stored copy. This is covered by the
   existing v8n node test. Commit 758a0b66.
9. **[Rule 1, bug] A late answer.** An answer that came after the moderator went Back or opened another
   item could move them, and a 409 could move them from the wrong item. The view now moves only while the
   decided item is still on screen, and Already handled keeps the item it was sent for. There are two new
   node tests. Commit 132a765d.
10. **No STATE.md, ROADMAP.md or REQUIREMENTS.md updates and no plan ledger file,** per the plan's
    Rules and the task (nothing written into the worktree's git folder).

## Not in this plan

The owner also asked about giving another person moderator access. That was not part of this plan, and
nothing was built for it. Today a person becomes a moderator when the owner adds their email to
MODERATOR_EMAILS on the server (separated by commas), and they sign in as usual.

## Self-Check: PASSED

- The commits 758a0b66 (feat), 11decd96 (test) and 132a765d (fix) are on the branch; this SUMMARY is the
  fourth commit.
- The files are present: web/templates/moderate.html.tmpl, web/static/js/moderate.js,
  web/static/css/moderate.css and web/moderate_views_test.mjs.
- The scratch databases p9_mds and p9_mds_live are dropped, and the 8813 server is stopped.
