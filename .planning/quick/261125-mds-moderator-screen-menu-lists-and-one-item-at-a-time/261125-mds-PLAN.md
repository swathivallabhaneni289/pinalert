---
quick_id: 261125-mds
slug: moderator-screen-menu-lists-and-one-item-at-a-time
date: 2026-11-25
type: quick
---

# The moderator screen: a menu, one list at a time, and one item at a time

## Why

Owner on 2026-11-25, after landing on the moderator screen for the first time:

- "the reports are like kind of stacked beside each other. I think we should like make sure it's
  like given a particular space to each and every other report, because the reports are
  important ... as an admin you are supposed to look at each and everything and then decide"
- "I see like all these comments and these things stacked after one another, think we should only
  have like the reports on the page, and then we have to have like one menu kind of a section where
  we'll be able to select all these things. Then we'll be seeing them in a particular page"
- "I don't want to see like a lot of text and lot of options. What if you have like 50 reports
  that are flagged, and we have to scroll through all of this to get under one particular thing?"
- "Don't forget about the designing rules. I want you to finish it fast, but like be accurate"

Today /moderate stacks everything on one page:
- the head and Refresh lists;
- Find a report;
- the lists Review asks, Flagged by the automatic check, Flagged by people, Text check not
  finished, Removed and Comments, each row with its full text, scores, flags, notes and buttons;
- the Ratings tool.

## The new shape

One page, /moderate, with three views. The address carries the view, so the browser's Back and
Forward and a reload all work.

### 1. The menu

- **Rows.** One row per part, built like the Settings rows (`.place-row` in places.css: a label,
  a value on the right, a chevron, a 44px or taller target, a hairline between rows). In this
  order:
  1. Flagged by people, with its count;
  2. Flagged by the check, with its count (today's "Flagged by the automatic check");
  3. Comments, with its count;
  4. Review asks, with its count;
  5. Text check not finished, with its count;
  6. Removed, with its count;
  7. Find a report;
  8. Ratings.
- **Counts.** A count shows only when above 0. A part with 0 still opens and shows its empty
  line.
- **Refresh lists** sits with the menu and updates every count and list.
- **The heading.** The page h1 stays "Moderator screen". Drop the line "Only moderators can open
  this page." (the owner asked for less text).
- **Laptop (900px and wider).**
  - The menu is a column on the left, about 280px wide. It stays in view while the right side
    changes. The open part is marked with `aria-current="page"` and a quiet highlight, never a
    pill.
  - The right side uses the rest of the screen, as quick 261123-q7r asked ("Use the whole
    screen").
  - On first open, the right side shows the first part in menu order that has items. If every
    list is empty, it shows Flagged by people.
- **Phone (under 900px).** The menu is the first view. Tapping a row opens that part as its own
  view.

### 2. A list (one part at a time)

- **The head.** The part's heading with its count, and at most one short line saying what is in
  it. Shorten today's lines; for example "Hidden by flags first, then most flags." On the phone, a
  Back button goes to the menu. Use the house Back button: the arrow icon button of the app top bar
  (`app-topbar__back` with `app-icon--arrow-left`) or the same look.
- **The items.** Each item is one card with its own space:
  - padding var(--space-md);
  - a gap between cards;
  - a hairline border and the house card radius;
  - the whole card one link, with a 44px minimum and a visible focus ring.
- **On each card:**
  - Line 1: the category with its icon (the same category icons the feed uses), the severity
    label, and the age, for example "Flood · Critical · 2 h ago".
  - Line 2: the report text (or, for Comments, the comment text), cut to two lines with an
    ellipsis.
  - Line 3: the one signal that put the item in this list:
    - Flagged by people: "5 flags", with the top reason, for example "5 flags · mostly False".
    - Flagged by the check: the top score word, as today's score line.
    - Text check not finished: the waiting time.
    - Review asks: "Asked for review".
    - Removed: the reason and who decided, for example "Spam · by Asha". It is shown to
      moderators only, as now.
    - Comments: the flag count.

    If an item is hidden from the public (moderation review, held), add a short "Hidden" mark.
  - A chevron at the right.
- **No buttons on a card.** No Keep, Remove, Restore, scores block or notes in the list.
- **Many items.** Fifty items must scan quickly: each card stays about three lines tall.
  - Keep the server's order and its cap of 100.
  - Say "Showing the first 100." when a list is at the cap.

### 3. One item (its own view)

- **Top row.** Back, which returns to the same list at the same scroll position, and the place
  in the list, for example "3 of 12".
- **The whole item,** with what today's row shows, laid out with space:
  - the id line;
  - category, severity and age;
  - the written line;
  - the full text;
  - the why blocks (the flags with counts per reason and the notes people wrote, the check scores,
    the unfinished line, the author's note on a review ask);
  - the decided line ("Removed by <name>", moderators only, as quick 261124-v8n built);
  - the link to open the report on the map.

  For Comments: the comment, its author line as today, the report it belongs to (the category and
  a short line), and its flags.
- **The actions,** the same ones today's row has for that list, as real buttons at the end of the
  item, 44px targets:
  - Keep and Remove;
  - Restore and Keep removed on a review ask;
  - Restore on Removed;
  - Keep and Remove on a comment.

  Remove still opens the existing "Why remove?" box, unchanged. Keep today's "does" line under the
  buttons only if it is one short sentence. Otherwise shorten it.
- **After a decision:**
  - the toast says what happened, as today;
  - the item leaves its list and every count updates;
  - the view moves straight to the next item of the same list, so a moderator can work through 50
    in a row without going back;
  - that move replaces the address (replaceState), never adds to it, so after 50 decisions Back
    lands on the list, not on 50 handled items;
  - when there is no next item, it goes back to the list, which shows its empty line;
  - focus goes to the new item's heading.
- **Another moderator acted first** (409, "Already handled."):
  - show "Already handled." as today;
  - reload the lists;
  - then move to the next item, or back to the list. This move also uses replaceState.
- **Find a report** is a view with today's form. A found report opens straight in the one item
  view, with the actions today's Find result has. Back returns to the Find view.
- **Ratings** is a view holding today's Ratings tool, unchanged inside (form, list, Remove one,
  Remove all and its box).

### 4. The address

- **Forms.** The view lives in the query string of /moderate:
  - `?part=people`, `?part=check`, `?part=comments`, `?part=asks`, `?part=pending`,
    `?part=removed`, `?part=find`, `?part=ratings`;
  - plus `&item=<id>` for one item.

  Use pushState when the moderator opens a part or an item, and handle popstate.
  - Moving to the next item after a decision or a 409 uses replaceState (section 3).
  - When the laptop opens a part by default on a bare /moderate, it writes that part into the
    address with replaceState, so a reload keeps the same part.
  - A reload on `?part=people&item=123` loads the lists and opens that item.
- **Validation.** Only the known part words are accepted. The item must be a positive whole
  number that is in the loaded list.
  - An unknown part shows the default view.
  - An item not in the list (handled or gone) shows the list with the short line "That item is no
    longer in this list.".
  - Never put any value from the address into the page as HTML.
- **No server change.** The server keeps serving /moderate the same way. Check that a query
  string does not change its answer, the cache headers or the 404 for everyone else.

### 5. What stays the same

- Every API call, its body and its answers.
- The two-moderator handling.
- The Remove reasons box.
- The Ratings tool's behaviour.
- The toasts.
- The phone top bar from quick 261124-f3c, and the person menu (Nearby, Settings, Log out).
- The laptop theme switch; the phone follows the device.
- The page is still reachable only by a listed moderator, and the plain 404 for everyone else is
  unchanged.
- No server, SQL or migration change.

## Design rules (the owner said "Don't forget about the designing rules")

- **Tokens only.** Use the house tokens for colour, space, type and radius. No new colours.
- **No vibe coded look.** No pill buttons, purple gradients, emoji icons or hero text. No scroll
  animations or fake numbers.
- **Buttons, not links, for actions.** Actions are real buttons, never underlined text links. A
  card and a menu row are links (they navigate), styled as cards and rows, not underlined.
- **Few words.** Cut lines that only describe the screen.
- **Same features on phone and laptop.** Only the placement differs.
- **Targets.** 44px minimum targets, visible focus, nothing touching, and nothing scrolling
  sideways at 320, 390 and 1280.
- **Themes and contrast.** Light and dark both. Forced colours: every new icon (chevrons, category
  icons, the arrow) gets a forced colours rule, as quick 261124-f3c set up. Extend
  TestF3cEveryMaskIconHasAForcedColoursRule's map if it needs the new classes.
- **Accessibility.**
  - Focus moves to the new view's heading (tabindex="-1") on every view change, and back to the
    card or row the moderator came from on Back.
  - The menu is a nav with a label.
  - The count is read with its label, for example "Flagged by people, 5".
- **No dashes.** No em or en dashes in code comments, copy or commits.

## Tests

- **Amend tests that pinned the old one page layout,** with a dated note: "Amended 2026-11-25
  (owner, quick 261125-mds): ...". Among them:
  - web/moderate_contract_test.go;
  - moderate_ratings_contract_test.go;
  - moderate_remove_test.mjs;
  - moderate_ratings_test.mjs;
  - view_only_contract_test.go;
  - the handler e2e tests that read the page.

  Never weaken a two-moderator, privacy or 404 test.
- **New node tests:**
  - the menu builds with counts, and hides a count of 0;
  - opening a part shows only that list, as cards with no action buttons;
  - opening an item shows its full content and its actions;
  - Back returns to the list and to the card;
  - after Keep or Remove, the next item opens; after the last, the list with its empty line;
  - after two decisions in a row, Back lands on the list;
  - a 409 reloads and moves on;
  - address parsing: unknown part, unknown item, a non number item, a reload on an item;
  - the Find view opens the found report as an item;
  - the Ratings view still works;
  - cards show "Showing the first 100." at the cap.
- **Go:**
  - /moderate with any query string answers the same for a moderator and the same 404 for
    everyone else;
  - a contract test for the menu order, labels and the view containers.
- **Run the suites.** Run `go build ./...`, `go vet ./...`, `node --test web/*.mjs` and
  `go test ./... -p 1 -count=1` with your own scratch database (createdb, migrate the way the
  repo's tests do, drop it after), under `env -i` with only the variables the tests need.

## Live look

- **Server.** Run your own server on your own port with your own scratch database,
  ENV=development, the log mailer, MODERATOR_EMAILS set to two made up example.com addresses.
  Seed with `go run ./cmd/seedprofiles`.
- **Data.** Make the lists full on your scratch database through the app's own APIs or SQL there:
  - at least 50 reports flagged by people;
  - a few in every other list, including Comments, a Review ask and Removed.
- **Checks.** In Playwright WebKit (NODE_PATH=/Users/swathivallabhaneni/.npm/_npx/e41f203b7505f1fb/node_modules)
  at 390x844 touch and 1280x800, light and dark:
  - the menu;
  - each part;
  - an item of each kind;
  - Remove through the box;
  - Keep moving to the next item;
  - working through several in a row;
  - Back and Forward;
  - a reload on an item;
  - Find a report;
  - Ratings;
  - two moderators on the same item ("Already handled.").
- **Also:** 320px wide on the phone, and forced colours in Chromium.
- **Rules.** Nothing may scroll sideways, and nothing may touch. Screenshots go only in your own
  scratchpad subfolder. Do not drive the iPhone simulator.

## Rules

- **Fix only this.** Do not change other pages, the person menu items, the phone top bar rules,
  any API, SQL or migration, or any write route.
- **Wording.** Keep all wording neutral, as the owner's wording rule asks. Never run python or
  python3, not even --version.
- **Commits.**
  - Path limited (`git commit -- <paths>`; for a new file, `git add -- <path>` first), each ending
    with the trailer `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
  - Never stage .planning/STATE.md, ROADMAP.md or REQUIREMENTS.md.
  - Do not edit UAT files.
- **Ports.** Never use ports 8080, 8090, 8776, 8778, 8781, 8782, 8787, 8788, 8789, 8791, 8793,
  8794, 8797 or 8805 to 8812.
- **Databases.** Never touch the databases pinalert_test, pinalert, p31_4_uat, p34_uat, p3_view,
  p4_uat or p9_view. Never run a migration on any database but your own scratch ones.
- **Addresses.** Made up example.com addresses only. Never use any real person's address.
- **Summary.** Write 261125-mds-SUMMARY.md in this folder when done and commit it. It covers:
  - what changed;
  - the test counts;
  - the live look with screenshot paths;
  - any deviation;
  - how each bullet of this plan was met.
