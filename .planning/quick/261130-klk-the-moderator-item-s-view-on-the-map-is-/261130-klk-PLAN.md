---
quick_id: 261130-klk
slug: the-moderator-item-s-view-on-the-map-is-
date: 2026-11-30
type: quick
---

# View on the map is a clear button under the facts line

## Why

The owner, 2026-11-30, on the moderator screen of the test copy (laptop):

> "can you make the view the map option more significant like a real option so i can look at it easily"

Today, on a report item:
- The link is the last thing in the item: an outlined 205x44 `a.mod-row__link`.
- It sits under the message field and under the Keep report and Remove report buttons.
- Its words are the `MAIN_PAGE_LINK_TEXT` value, `'View on the main page'` (moderate.js line 188).
- It is built at the end of `buildRow` (moderate.js about line 1330) with `mainPageHref(report, part)`.
- That gives `/?report=ID&list=<part>` for an active or disputed report and
  `/profile?part=ended&report=ID&list=<part>` for an ended one.
- The page it opens draws Back to list (quick 261126-vx7).

A moderator looks at the report before deciding, so the way to see it on the map belongs right
under the facts line, before the message field and the buttons.

## The change (fixed, do not reopen)

**Place.**
- On every report item that has the link today, the link comes directly after the facts line
  (`buildFacts(...)`). That means before the message field, before the buttons and, on a History
  item, before the History decision block.
- This covers every list, History items and Find results, all through the one code path in
  `buildRow`.
- Comment items still have no link.

**Look.**
- A 44px outlined button with the map pin icon and the owner's words `View on the map`, semibold.
- It keeps the app's outlined look (page colour, 1px hairline, 8px corners), so it is plainly a
  button. Keep and Remove are plain outlined `.btn` too, so it is never louder than them.
- Phone (under 900px): full width.
- Laptop (900px and wider): left aligned, at least 240px wide, the width of one decision button.

**Behaviour.**
- It stays an `a` with an `href`, and it navigates.
- `mainPageHref`, the address and the `list=` word are exactly as today.
- No underline.
- No `aria-label`: its name is its words, and the icon is `aria-hidden`.

**Fence.**
- These name the old words in a comment or a test message but are not moderator screen files, and
  another task runs at the same time: `web/static/js/mod-back.js`, `web/templates/app_bar.html.tmpl`,
  `internal/api/handlers/chrome.go`, `internal/api/handlers/moderator_back_to_list_e2e_test.go` and
  `docs/MODERATION.md`.
- Leave them untouched, and say so in the summary.
- Touch nothing else.

## Files

- web/static/js/moderate.js
- web/static/css/moderate.css
- web/moderate_contract_test.go
- web/moderate_kcd_contract_test.go
- web/moderate_views_test.mjs
- web/moderate_history_test.mjs
- .planning/quick/261130-klk-the-moderator-item-s-view-on-the-map-is-/261130-klk-SUMMARY.md (at the end)

## Task 1: the map button, its pins and the checks

### Step 1: moderate.js

- **The words.** Keep the identifier `MAIN_PAGE_LINK_TEXT`, because the pins name it, and set its
  value to `'View on the map'`.
  - Add the comment line `Amended 2026-11-30 (owner, quick 261130-klk): the owner's words.`
  - In moderate.js, comments must say "the main page link" or "the map button". They must never
    quote the old words, because a gone check (Step 3) reads the whole file.
- **The place.** In `buildRow`, move the whole `href` and link block (the `var href =
  mainPageHref(...)` line and its `if`) up to directly after
  `row.appendChild(buildFacts(reportFacts(report), stateWord(report), ...));` and before
  `if (history) { row.appendChild(buildHistoryDecision(history)); }`.
  - Keep the `mainPageHref` argument exactly: `history ? 'history' : (list ? list.part : 'find')`.
  - Keep the Quick 261126-vx7 comment with it, and add
    `Amended 2026-11-30 (owner, quick 261130-klk): right under the facts line, before the message field and the buttons.`
  - No comment inside `buildRow` may name `MAIN_PAGE_LINK_TEXT`, `KEEP_LABEL` or `buildFacts(`. The
    order pins use the first match of each in the body.
- **The build.** `Pinalert.setText` sets `textContent`, which wipes the children in a real browser.
  The node fake only sets text and keeps the children, so the tests cannot catch this. Build the
  link in this order:
  1. `var link = makeEl('a', 'mod-row__link');` (class unchanged; `mod-row__link` must stay the
     first class, and do NOT add `.btn`).
  2. `link.setAttribute('href', href);`
  3. `var mapIcon = makeEl('span', 'auth-icon auth-icon--map-pin');`, then
     `mapIcon.setAttribute('aria-hidden', 'true');` and `link.appendChild(mapIcon);`
  4. `var mapWords = makeEl('span', '');`, then `Pinalert.setText(mapWords, MAIN_PAGE_LINK_TEXT);`
     and `link.appendChild(mapWords);`
  5. `row.appendChild(link);`

  Never call `Pinalert.setText` on the link itself.
  - The icon uses auth.css's `.auth-icon` mask and its `.auth-icon--map-pin` (map-pin.svg).
    moderate.html.tmpl loads auth.css; it does not load app-bar.css.
  - auth.css's forced colours rule `a .auth-icon { background-color: LinkText }` then paints it in
    forced colours.
- **The comment above `function buildRow`.** It lists the drawn order ("... one quiet line with at
  most one chip; the buttons; the main page link"). Amend it to read: the facts line, then the map
  button for a report the public can see, then the message field and the buttons, with
  `Amended 2026-11-30 (owner, quick 261130-klk)`.
- Nothing else in moderate.js changes: no new listener, and the `addEventListener(` count stays 11.

### Step 2: moderate.css

- **Keep these declarations of `.mod-row__link:not([hidden])` byte for byte:**
  - `display: inline-flex`
  - `align-items: center`
  - `box-sizing: border-box`
  - `min-height: var(--touch-target-min)`
  - `padding: var(--space-sm) var(--space-md)`
  - `border: 1px solid var(--color-border)`
  - `border-radius: 8px`
  - `background: var(--color-bg)`
  - `color: var(--color-text)`
  - `text-decoration: none`
  - the body font size and line height
  - `font-weight: var(--font-weight-semibold)`

  They are pinned by no_underline_contract_test.go and the kcd and contract tests. Add
  `justify-content: center`, `gap: var(--space-sm)` and `text-align: center` to the same rule.
- **The hover rule.** Keep it as it is.
- **The base `.mod-row__link` rule** (today `align-self: flex-start`, "as wide as its words") becomes
  `align-self: stretch`, so the button is full width on the phone. Amend its comment with
  `Amended 2026-11-30 (owner, quick 261130-klk)`.
- **The icon.** Add `.mod-row__link .auth-icon` with `width: 20px; height: 20px; color: var(--color-text);`.
  - Do not set `background-color`, `display` or `flex` there. auth.css gives the mask and
    `flex-shrink: 0`.
  - A `background-color` at this weight would beat auth.css's forced colours `LinkText`.
- **The 900px block.** Inside `@media (min-width: 900px)`, right after the
  `.mod-row__actions:not([hidden])` rule, add `.mod-row__link` with `align-self: flex-start;
  min-width: 240px; max-width: 100%;`. The comment says it is at least as wide as one decision
  button. Set no font-size in that block.
- **The comments.**
  - Header near line 75: "The buttons and View on the main page keep ..." becomes "The buttons and
    View on the map keep ...".
  - The comment above the link rule gets one amended line: the map button sits under the facts
    line, with the pin icon, full width on the phone and at least 240px on the laptop.
  - 240px and 20px are already named values in the header, so no header length list changes.
- **The file rules** (TestModerateCSS):
  - Do not write the words transition or animation anywhere, comments included.
  - Use no hex, rgb or system colours outside the forced colours block.
  - Use no long dashes.
  - Any rule that sets a display on a mod class carries `:not([hidden])`.

### Step 3: the pins, each with `Amended 2026-11-30 (owner, quick 261130-klk)`

**web/moderate_contract_test.go**
- **TestModerateRowStructure** (about line 399).
  - The `p426InOrder` for buildRow becomes: `"buildName("`, `"'mod-row__lead'"`,
    `"report.description"`, `"appendPeopleLines("`, `"buildWhy("`,
    `"buildFacts(reportFacts(report), stateWord(report)"`, `"MAIN_PAGE_LINK_TEXT"`,
    `"KEEP_LABEL"`, `"'aria-haspopup', 'dialog'"`.
  - Add `"'auth-icon auth-icon--map-pin'"` to its `p426WantAll`.
  - Amend the comment above it: the map button comes right after the facts line.
- **TestModerateScreenCopy.**
  - In the `once` list, `"View on the main page"` becomes `"View on the map"`.
  - Add `"View on the main page"` to the first `gone` list, with a one line amended comment.
- **The CSS test** (next to `want(".mod-row__link:not([hidden])", "min-height", ...)`, about line 1076):
  - Extend that `want` with `"justify-content", "center", "gap", "var(--space-sm)"`.
  - Add `want(".mod-row__link", "align-self", "stretch")`.
  - Add `want(".mod-row__link .auth-icon", "width", "20px", "height", "20px")`, plus a check that
    this rule has no `background-color` key.
  - Add `wantLaptop(".mod-row__link", "align-self", "flex-start", "min-width", "240px")`. Use the
    `wantLaptop` helper already defined above in the same function.

**web/moderate_kcd_contract_test.go**
- **TestKcdItemOrder.** The buildRow `p426InOrder` becomes `"'mod-row__lead'"`, `"'mod-row__text'"`,
  `"'mod-row__who'"`, `"'mod-row__evidence'"`, `"buildFacts("`, `"MAIN_PAGE_LINK_TEXT"`,
  `"'mod-row__actions'"`. Amend the doc comment so the order reads words, who, evidence, facts, the
  map button for a report, then the buttons.
- **TestKcdReviewFixes.** In the doc comment and the line 338 comment, "View on the main page"
  becomes "View on the map". Its padding and min-height pin stays as it is.

**web/moderate_views_test.mjs**
- **The comment at line 747 and the test at line 751.**
  - Rename the test to `'View on the map carries the open list, check for the check list'`.
  - `link.textContent` must equal `'View on the map'`.
  - Add: `link.tagName === 'A'`; `link.children.length === 2`;
    `link.children[0].className === 'auth-icon auth-icon--map-pin'`;
    `link.children[0].getAttribute('aria-hidden') === 'true'`; and
    `link.children[1].textContent === 'View on the map'`.
- **The comment at line 923 and the `full` array at line 977.** The array becomes
  `['mod-row__lead', 'mod-row__evidence', 'mod-row__facts', 'mod-row__link', 'mod-message', 'mod-row__actions']`.
  Retitle that test to say the link comes after the facts.
- **The test at line 1196.** Rename it to `'kcd: View on the map shows only for a report the public can see'`.

**web/moderate_history_test.mjs**
- History has no link pin today, and the owner named History.
- In the test `'kn7: a report card reads Find, pushes the item, ...'` (about line 580), right after
  `const item = env.item();`:
  - Let `parts = item.children.map((c) => c.className.split(' ')[0])`.
  - Assert that `parts.indexOf('mod-row__link') === parts.indexOf('mod-row__facts') + 1`.
  - Assert that `parts.indexOf('mod-row__link') < parts.indexOf('mod-history__decision')`.
  - `item.querySelector('a.mod-row__link')` has the href `'/?report=3&list=history'` and the
    textContent `'View on the map'`.

### Step 4: commit the code and the pins

Commit path limited:
- `git -C /Users/swathivallabhaneni/code/pinalert/.claude/worktrees/mod-map-btn add -- <the six files>`
- `git -C /Users/swathivallabhaneni/code/pinalert/.claude/worktrees/mod-map-btn commit -F <msgfile> -- <the six files>`

The message:
- Subject: `feat(quick-261130-klk): View on the map is a clear button under the facts line`
- A two line body.
- Last line exactly: `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`

### Verify

All commands run from `/Users/swathivallabhaneni/code/pinalert/.claude/worktrees/mod-map-btn`.

1. `node --test web/moderate_views_test.mjs web/moderate_history_test.mjs web/moderate_remove_test.mjs web/moderate_message_test.mjs`
   [HEAD=84 pass EXPECT all pass, 84 or more]
2. `node --test web/*.mjs` (all pass)
3. `env -i PATH="$PATH" HOME="$HOME" TZ=UTC go test ./web/ -count=1` (ok)
4. `gofmt -l web/` (prints nothing) and `go vet ./web/`
5. **Grep gates on web/static/js/moderate.js:**
   - `grep -c "'View on the map'" web/static/js/moderate.js` [HEAD=0 EXPECT=1]
   - `grep -c "View on the main page" web/static/js/moderate.js` [HEAD=1 EXPECT=0]
   - `grep -c "auth-icon--map-pin" web/static/js/moderate.js` [HEAD=0 EXPECT=1]
6. **No long dashes** in what this run added:
   `git diff a81e9c82 -- . ':!.planning' | grep '^+' | grep -c -e $'\xe2\x80\x93' -e $'\xe2\x80\x94'` [EXPECT=0]
7. **The full suite** on a fresh database, once, after the code commit:
   1. Create the database with the guard:
      `psql -lqt | cut -d'|' -f1 | grep -qw p9_klk_go && { echo "p9_klk_go exists, refusing"; exit 1; } || createdb p9_klk_go`
   2. Run `env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL='postgres://localhost:5432/p9_klk_go?sslmode=disable' go test ./... -p 1 -count=1`
      - Only TestGeocodeLive, TestOfficialLive and TestScreeningFixture may skip.
   3. Then `dropdb p9_klk_go`.
8. **A focused live look,** capped at about 25 browser steps.
   - **Server.**
     - Use only the one port the orchestrator gives the executor. Never 8080, 8090, 8784, 8792, or
       8831 to 9011.
     - Use a fresh guarded database, `p9_klk_live`, under `env -i` with ENV=development, the log
       mailer, and MODERATOR_EMAILS set to two made up example.com addresses.
     - Migrate, then `go run ./cmd/seedprofiles`.
     - Add by SQL one active report flagged by people, plus one History decision on an active
       report.
   - **Playwright WebKit** (NODE_PATH=/Users/swathivallabhaneni/.npm/_npx/e41f203b7505f1fb/node_modules,
     as quick 261125-mds used) at 1280x800 and 390x844, light and dark. Open a Flagged by people
     item, a Find result and a History report item. Probe in the page:
     - the link's top is above the message field's top and above the top of the first
       `.mod-row__actions .btn` (a History item and some Find results have no Keep, so never
       compare against Keep by name);
     - its height is at least 44px;
     - on the phone, its width equals the row's width;
     - on the laptop, its width is at least the first `.mod-row__actions .btn`'s width and at
       least 240px;
     - the icon span has a nonzero width and height, and a computed mask image that names
       map-pin.svg (read `maskImage || webkitMaskImage`, since WebKit may give only the prefixed one);
     - `text-decoration-line` is none;
     - Tab reaches it, and it shows the focus ring;
     - clicking it opens `/?report=ID&list=<part>`, and Back to list shows there.
   - **Forced colours,** once in Chromium: the icon and the edge stay visible.
   - Screenshots go only in your own scratchpad subfolder, never in the repo.
   - Stop the server, then `dropdb p9_klk_live`.

### Done

- The link is a 44px outlined button with the pin icon and "View on the map", directly under the
  facts line on every report item that had it: every list, History and Find.
- It is full width on the phone, and at least 240px and left aligned on the laptop. The address is
  unchanged.
- All the verify steps pass.
- Both databases are dropped and the server is stopped.
- Write `261130-klk-SUMMARY.md` in this folder: what changed, test counts, probe results, the fence
  files left untouched, and any deviation.
- Commit the summary path limited: `docs(quick-261130-klk): summary, View on the map is a clear button`,
  with the same last line.

## Rules

- **Where.**
  - Work only in /Users/swathivallabhaneni/code/pinalert/.claude/worktrees/mod-map-btn (branch
    mod-map-btn-261130). Use absolute paths, or `(cd ... && ...)`.
  - If the Write or Edit tool refuses a path there, edit a copy in your scratch folder and cp it in.
  - Never touch the main checkout or another worktree (comments-up runs at the same time), and never
    write into a .git folder.
  - Never push, merge, rebase or stash.
- **Databases.**
  - Only fresh local databases named `p9_klk_*`; refuse a name that exists, and drop each at the end.
  - Never use pinalert_test, pinalert, p9_owner_uat or p9_owner_uat2.
  - Tests run under `env -i`.
- **No Python** at all.
- **People.** Made up people only, with example.com addresses.
- **Wording.** Plain words, no long dashes, and nothing about the project's purpose.
- **Commits.**
  - Path limited only.
  - Never commit STATE.md, ROADMAP.md, REQUIREMENTS.md, images or scratchpad files.
  - No images in the repo.
