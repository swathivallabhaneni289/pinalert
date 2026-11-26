---
quick_id: 261126-wsp
slug: the-official-alerts-page-is-calm-aligned
date: 2026-11-26
type: quick
---

# The Official alerts page is calm, aligned and uses few words

## Why

Owner on 2026-11-26, looking at Official alerts in the iPhone simulator as a normal account whose
home area has no alert in force:

- "this page looks all over the place with too much text stacked can you design it better and
  rearrange stuff"

What the screenshot shows, top to bottom:
- the app bar "Official alerts" with the bell and the gear;
- two grey status lines, left aligned: "Last checked 2 minutes ago" and "Hazard events from GDACS
  have not been checked yet.";
- a centred bold heading, "No official alerts in force for your area", over a centred three line
  grey paragraph;
- a left aligned three line grey credit;
- then a big empty space and the bottom bar.

Left and centred text are mixed, and about ten lines of text say what fits in seven.

The design below is fixed. It was chosen by a design judge over two proposals: P2, which reuses the
app's own looks, plus four grafts from P1. Build it as written.

Note: the judge's text reached this planner cut off at the end of the laptop section (it stops at
"The sa"). Everything below comes from the part that arrived. Two words the cut text did not give
are chosen here, and marked "planner's pick" in the wording table:
- the stale form of the hazard line;
- the never checked form of the stale notice.

## The design

### Fixed on every state, every size

- **No change to the bars.** The app bar (bell and gear) and the bottom bar stay as they are. On
  the phone there is no h1; the app bar title carries it.
- **One left edge.** It sits at the 16px gutter on the phone and the 24px gutter on the laptop.
  Nothing is centred anywhere on the page.
- **Even spacing.** Every block starts 16px under the one above. The one exception is the hazard
  line, which sits 4px under the status line.
- **Reading order is DOM order:**
  1. status line;
  2. hazard line;
  3. amber notice (stale) or amber unavailable box;
  4. skeleton;
  5. section;
  6. neutral state box (empty, no area or error);
  7. credit.

  Only `#official-unavailable` moves in the DOM: from after `#official-empty` to right after
  `#official-notice`, in both templates.
- **The parts:**
  - **Status line** (`#official-status`): 14px muted. Phone padding 16 16 0; today it is 12 on top.
  - **Hazard line** (`#official-hazard-status`): 14px muted, 4px under the status line.
    Unchanged.
  - **Amber box.** The `.official-notice` look:
    - the circle-alert icon;
    - an 8px radius;
    - the `--color-severity-medium` border and the `--color-severity-medium-bg` fill;
    - all text 14px regular in `--color-text`, never muted;
    - margin 16 16 0 on the phone, 16 24 0 on the laptop (today it is 12).

    It is used twice:
    - by the stale notice `#official-notice`;
    - by `#official-unavailable`, which becomes an amber box: icon, then an h2 and a line, both
      14px regular in the text colour, the line 4px under the h2.
  - **Neutral state box.** The profile box of quick 261113-k9t (`.person-reports__state` in
    person.css), copied into official.css as `.official-state`, because person.css is not loaded
    here:
    - margin 16 16 0 on the phone, 16 24 0 on the laptop;
    - padding 24 16;
    - a 1px `--color-border` edge, a 12px radius, the `--color-bg` fill;
    - left aligned;
    - the h2 16px regular in the text colour (the Settings row label type);
    - the optional line 4px under it, 14px muted (the Settings row sub line type);
    - on the error box, the shared `.btn` "Try again" (44px, 6px radius) left aligned, 8px under
      the line.

    It is used by `#official-empty`, `#official-noarea` and `#official-error`.
  - **Credit** (`#official-attribution`): 14px muted, padding 16. It runs two lines at 390px. The
    CSS is unchanged; only the words change.
  - **GDACS line (new).** "Global Disaster Alert and Coordination System, GDACS".
    - It is drawn by the script as the last child of `#official-list`, only when a drawn row has
      `source === 'gdacs'`, and never on the Demo.
    - Phone: 14px muted, 12px under the last card.
    - Laptop: padding 8 24, 14px muted, with the box's own hairline above it (from
      `.place-box > * + *`).

    This keeps the acknowledgement GDACS asks for wherever its events are shown
    (internal/official/gdacs.go lines 21 and 22).

### Phone (390px), state by state

**EMPTY** (the owner's case: fresh, area known, nothing listed). About 7 text lines, down from
about 10:
1. "Last checked 2 minutes ago"
2. "Hazard events not checked yet" (or "Hazard events checked 6 minutes ago")
3. Neutral box:
   - "No official alerts in force for your area"
   - "Check your state disaster management authority for anything else."
4. Credit: "Alerts are copied from NDMA SACHET and hazard events from GDACS. Pinalert is not an
   official channel."

**IN FORCE** (fresh with rows, locked):
1. The status line, then the hazard line.
2. The section, padding 16 16 0:
   - "In force now 3" (18px semibold, the count muted and regular);
   - the districts line, e.g. "Krishna, NTR and 2 more", 14px muted.
3. The uppercase group label, e.g. "WHERE YOU ARE: KRISHNA DISTRICT".
4. The cards, unchanged:
   - the level chip (and the Demo tag in the Demo), with the chevron on the right;
   - the semibold headline, then the tags, the area and "N alerts like this";
   - Issued by, with the badge and the issuer;
   - a hairline, then "Issued 6 min ago" on the left and "Until 8:35 pm" or "Until about 8:35 pm"
     on the right.
5. Only when a drawn row is from GDACS: the GDACS line.
6. The credit, 16px under.

**A CARD OPENED.** The details panel inside the card is unchanged:
- What it says, What to do, Original text (Telugu), Areas, Source;
- the notes "No end time given." and "Showing the newest of 45.".

**STALE WITH ROWS:**
1. "Last checked 2 hours ago", then the hazard line.
2. Amber box: "Could not check for new alerts."
3. The section "Last known alerts 2", with "As of 2:05 pm" under it, then the cards.
4. The GDACS line, if GDACS rows are drawn.
5. The credit.

"In force now" never shows.

**STALE, NO ROWS:**
- the status line and the hazard line;
- the amber box;
- "Last known alerts" with "As of 2:05 pm" and no list;
- the credit.

Nothing reassuring is shown.

**UNAVAILABLE:**
1. "Last checked 7 hours ago" (or "Not checked yet"), then the hazard line.
2. Amber box:
   - h2 "Official alerts could not be checked";
   - "Check your state disaster management authority for warnings."
3. The credit.

No SACHET row is ever drawn.

**UNAVAILABLE WITH FRESH GDACS ROWS:**
1. The status line, then "Hazard events checked 6 minutes ago".
2. The amber unavailable box, now above the rows.
3. The section "Hazard events from GDACS 1", with no districts line, then the GDACS cards.
4. The GDACS line.
5. The credit.

**RECENTLY ENDED** (fresh, only ended GDACS rows):
- the status line and the hazard line;
- the section "Recently ended" (no count, no line);
- cards tagged Ended, which end "Ended 3:10 pm";
- the GDACS line;
- the credit.

**NO AREA:**
1. The status line, then the hazard line.
2. The amber "Could not check for new alerts." box, only if the feed is also stale.
3. Neutral box:
   - "Official alerts need your area"
   - "Allow location in Nearby, or add a home area on your profile."
4. The credit.

The home area moved to the profile in quick 261113-t4y.

**ERROR:**
1. "Not checked", with no hazard line.
2. Neutral box:
   - "Couldn't load official alerts"
   - "Check your connection and try again."
   - "Try again".
3. The credit.

**LOADING:**
- "Checking…", with no hazard line;
- four skeleton rows (padding 16 16 0);
- the credit.

**NOSCRIPT.** The credit, then the existing noscript line in the same style. Unchanged.

**DEMO.** The same structure, with these differences:
- no hazard line, and never the GDACS line;
- the Demo strip on top;
- the credit stays "These alerts are made up for the Demo.".

### Laptop (900px and up)

The same blocks and words as the phone, with one left edge at 24px.

1. **The h1** `.place-head` "Official alerts", unchanged (display size, padding 24 24 8).
2. **The status line** (padding 0 24 8) and the hazard line 4px under it, kept by the existing
   `:has()` rule. Both unchanged.
3. **The amber box** (stale notice or unavailable): full width, margin 16 24 0 (today it is 12).
4. **The neutral state box** (empty, no area, error):
   - full width between the 24px gutters;
   - margin 16 24 0, padding 24 16;
   - the same words as the phone;
   - Try again under the line, left aligned.
5. **The section band,** unchanged and locked:
   - a hairline on top, the 260px by 1fr grid with a 40px gap, padding 24 24 40;
   - the left column holds the title with its muted count, and the muted line (the districts, or
     "As of 2:05 pm");
   - the right column holds the bordered 12px `.place-box`: the uppercase column head row (Level,
     Alert, Issued by, Issued, Until), the group labels and the six column rows;
   - a row's details open under it;
   - when GDACS rows are drawn, the box's last child is the GDACS line (padding 8 24, 14px muted),
     with the box's hairline above it.
6. **The skeleton,** padding 16 24 0. Unchanged.
7. **The credit,** one line, padding 16 24 24. Unchanged, and no extra hairline.

### Locked (keep, from 05-CONTEXT D-06 and 03.4 T-34-17)

- "Last checked" stays visible at the top.
- The in force list keeps "In force now" with the count and the districts.
- Laptop rows line up in columns (Level, Alert, Issued by, Issued, Until).
- Phone cards end with Issued and Until on one line.
- The page never says that no alert is in force when the feed is down or not connected:
  - the empty claim stays word for word: "No official alerts in force for your area";
  - it is written in one place in the script, behind the one test (fresh, area known, no rows);
  - stale, unavailable and no area never show it.
- The credit still says that:
  - alerts come from NDMA SACHET;
  - hazard events come from GDACS;
  - Pinalert is not an official channel.

  It mirrors the Policy line in web/templates/legal_body.html.tmpl (line 189: "Official alerts are
  copied from NDMA SACHET and hazard events from GDACS."). Do not edit the Policy page: changing
  its text means moving its date and terms version.

## Wording

| Where | Today | New |
|---|---|---|
| Status line, loading | "Checking for official alerts…" | "Checking…" (keep the one character ellipsis) |
| Status line, other states | "Last checked N minutes ago", "Not checked yet", "Not checked" | unchanged |
| Hazard line, fresh | "Hazard events from GDACS: last checked 6 minutes ago" | "Hazard events checked 6 minutes ago" ("checked just now" under a minute) |
| Hazard line, stale or unavailable with a last good check | "Hazard events from GDACS could not be checked since 2:05 pm." | "Hazard events not checked since 2:05 pm" (planner's pick; the clock keeps its U+00A0 no break space before pm, and a weekday when not today: "not checked since Wed 2:05 pm") |
| Hazard line, never checked | "Hazard events from GDACS have not been checked yet." | "Hazard events not checked yet" |
| Stale notice (amber) | "We could not check for alerts since 2:05 pm (2 hours ago)." | "Could not check for new alerts." |
| Stale notice, no last good time | "We could not check for alerts for some time." | "Could not check for new alerts." (planner's pick: the same constant; the time is in "Last checked" and "As of") |
| Unavailable title | "Official alerts could not be checked" | unchanged |
| Unavailable line | "Pinalert could not reach the official feed since 9:10 am (7 hours ago). Check your state disaster management authority for warnings." and the never form "Pinalert has not been able to check the official feed yet. Check ..." | "Check your state disaster management authority for warnings." (both; the status line carries "Last checked 7 hours ago" or "Not checked yet") |
| Empty title | "No official alerts in force for your area" | unchanged, word for word (hasClaim and CLAIMS depend on it) |
| Empty line | "Nothing is in force for where you are or for your home area. Check your state disaster management authority for anything else." | "Check your state disaster management authority for anything else." |
| No area title | "Official alerts need your area" | unchanged |
| No area line | "Open Nearby and allow location, or add a home area in Settings, then come back." | "Allow location in Nearby, or add a home area on your profile." |
| Error | "Couldn't load official alerts", "Check your connection and try again.", "Try again" | unchanged |
| Section titles and lines | "In force now N", "Last known alerts N", "Recently ended", "Hazard events from GDACS N", "As of 2:05 pm", the districts line | unchanged |
| Row | "N alerts like this", "Issued by", "Issued", "Until", "about", "Ended", "Original language", "Demo" | unchanged |
| Panel note, inferred end | "No end time was given." | "No end time given." |
| Panel note, grouped | "45 alerts like this are in force. This shows the newest." | "Showing the newest of 45." |
| GDACS line (new) | none | "Global Disaster Alert and Coordination System, GDACS" |
| Credit, real page | "Alerts are copied from NDMA SACHET. Pinalert is not an official channel. Hazard events come from the Global Disaster Alert and Coordination System, GDACS." | "Alerts are copied from NDMA SACHET and hazard events from GDACS. Pinalert is not an official channel." |
| Credit, Demo | "These alerts are made up for the Demo." | unchanged |
| noscript lines (real and Demo) | unchanged | unchanged |

The time stays honest without the "since 2:05 pm (2 hours ago)" tails:
- "Last checked" is at the top of every state;
- "As of 2:05 pm" heads the stale list.

## Files

Change only these:
- `web/static/js/official-alerts.js`
- `web/templates/alerts.html.tmpl`
- `web/templates/demo_alerts.html.tmpl`
- `web/static/css/official.css`
- `docs/OFFICIAL-ALERTS.md`
- tests:
  - `web/official_alerts_test.mjs`
  - `web/official_alerts_contract_test.go`
  - `web/places_contract_test.go`
  - `internal/api/handlers/places_e2e_test.go`
- `.planning/quick/261126-wsp-the-official-alerts-page-is-calm-aligned/261126-wsp-SUMMARY.md`
  (new, at the end)

Do NOT touch any of these:
- `web/static/css/places.css` and `web/static/css/phone.css` (shared with other worktrees; leave
  the dead `.place-empty` rules there);
- `web/static/css/person.css`, `web/static/css/main.css`;
- `web/templates/legal_body.html.tmpl`;
- any moderator file;
- any Go code that is not a test, any API, SQL or migration.

## Tasks

### Task 1: the script's words, states and GDACS line, with the node tests

**Files:**
- `web/static/js/official-alerts.js`
- `web/official_alerts_test.mjs`

**Do:**
- **Every string of the wording table.** All are written with textContent, as today.
  - `showLoading`: status "Checking…".
  - `renderHazardLine`: the three new hazard forms. Build the stale form from `clockWithDay`, so
    the U+00A0 stays.
  - `renderStatus`: writes only the status line and the hazard line. It no longer writes the
    notice text or the unavailable line.
  - `render`:
    - the stale branch writes the notice text, the constant "Could not check for new alerts.";
    - the unavailable branch writes the constant unavailable line;
    - the no area line and the empty line get their new words.

    Keep the order of `render` exactly:
    1. load error;
    2. unavailable (with the gdacsOnly rows when the hazards are fresh);
    3. area unknown;
    4. stale or fresh.

    Keep the one claim site: fresh, area known, no listed rows.
  - `buildDetails`: "No end time given." and "Showing the newest of " + grouped_count + ".".
- **The GDACS line.**
  - At the end of `renderGroups`, after the groups, append `p.official-gdacs` with the text
    "Global Disaster Alert and Coordination System, GDACS". Use `make`, so it is textContent only.
  - Append it only when `demoPage` is false and at least one drawn row has `source === 'gdacs'`.
  - It needs no new template id, so the `required` list does not change. Adding an id there would
    make the script leave silently on every page and in the node harness.
- **Comments.**
  - Update the header and the comment above the notice live region removal: the notice no longer
    carries a moving age. Keep the `removeAttribute('role')` and `removeAttribute('aria-live')`
    calls.
  - No long dashes, and no word that promises a sound.
- **Amend `web/official_alerts_test.mjs`.** Add a dated note at each place: "Amended 2026-11-26
  (owner, quick 261126-wsp): ...".
  - the header comment's word list;
  - loading (about line 360): "Checking…";
  - fresh and empty (about 405): the new line, with the title unchanged;
  - stale (about 415): the notice is "Could not check for new alerts.";
  - unavailable with a last time (about 439) and never checked (about 449): the new line. The
    status line asserts stay;
  - area unknown (about 458): the new line;
  - the hourly stale tick (about 557): it pinned the old notice. Assert instead:
    - the notice stays "Could not check for new alerts.";
    - the status line reads "Last checked 3 hours ago";
    - `official-districts` reads "As of 2:05 pm".
  - the bare panel absent list (about 734): "No end time given." and "Showing the newest", so the
    test does not go vacuous;
  - the full panel (about 757 and 758): the new notes;
  - the hazard line tests (about 879 to 934): the new words. The regex `/^Hazard events from
    GDACS/` becomes `/^Hazard events /`;
  - WR-T02 (about 1152): it looked for pm in the notice, which has no clock now. Retarget it to
    `official-districts` ("As of 2:05 pm") and check the U+00A0 there. Keep the page wide "no
    plain space before am or pm" check and the untilText check.
- **Keep `CLAIMS`, `assertNoClaim` and `hasClaim` exactly as they are.** Every state test that
  calls `assertNoClaim` keeps calling it, so the never say none when down rule still bites.
- **New node tests:**
  - the GDACS line shows, as the last child of `official-list`, when:
    - a fresh answer draws a GDACS row;
    - an unavailable answer draws fresh GDACS rows (IN-S05).
  - the GDACS line is absent:
    - with only SACHET rows;
    - on the empty, stale with no rows, unavailable with no GDACS rows, no area and error states;
    - on a Demo page (`demo: true`), even when a row says `source: 'gdacs'`.
  - a headline of `<img src=x onerror=1>` next to the GDACS line is still text;
  - the stale notice and the unavailable line stay the same after two minute ticks, while the
    status line moves;
  - an honesty sweep: each new line (the notice, the unavailable line, the no area line, the GDACS
    line, the hazard forms) holds none of the CLAIMS.

**Verify** (from the worktree root):
- `node --test web/official_alerts_test.mjs`
- Comment free gates on `web/static/js/official-alerts.js`, each run as
  `grep -v '^\s*//' web/static/js/official-alerts.js | grep -cF '<text>'`:

  | Text | HEAD | Expect |
  |---|---|---|
  | "No official alerts in force for your area" | 1 | exactly 1 |
  | "We could not check for alerts" | 2 | 0 |
  | "could not reach the official feed" | 1 | 0 |
  | "Hazard events from GDACS:" | 1 | 0 |
  | "add a home area in Settings" | 1 | 0 |
  | "No end time was given." | 1 | 0 |
  | "Global Disaster Alert and Coordination System, GDACS" | 0 | at least 1 |
  | "Could not check for new alerts." | 0 | 1 |

**Done:**
- Every state draws the new words.
- The claim is still written in one place.
- The GDACS line follows the rule above.
- `node --test web/official_alerts_test.mjs` passes.
- Commit: `feat(quick-261126-wsp): the Official alerts page says it in fewer words`.

### Task 2: the templates, the stylesheet and the Go pins

**Files:**
- `web/templates/alerts.html.tmpl`
- `web/templates/demo_alerts.html.tmpl`
- `web/static/css/official.css`
- `web/official_alerts_contract_test.go`
- `web/places_contract_test.go`
- `internal/api/handlers/places_e2e_test.go`

**Do:**
- **Both templates.**
  - Move `#official-unavailable` to right after `#official-notice`, so it comes before
    `#official-skeleton`.
  - Make it the amber box:
    - `<div class="official-notice official-notice--state" id="official-unavailable" hidden>`;
    - then `<span class="official-notice__icon" aria-hidden="true"></span>`;
    - then a `<div class="official-notice__text">` holding `<h2 class="official-notice__title"
      id="official-unavailable-title"></h2>` and `<p class="official-notice__line"
      id="official-unavailable-body"></p>`.
  - Give it no role and no aria-live.
  - Leave `#official-empty`, `#official-noarea` and `#official-error` where they are, with their
    class lists (`empty-state place-empty official-state`) unchanged.
  - Real page only: the credit becomes "Alerts are copied from NDMA SACHET and hazard events from
    GDACS. Pinalert is not an official channel."
  - The Demo keeps its own credit and noscript line.
- **Template traps.**
  - TestOfficialAlertsNoClaimInTemplate and TestAlertsNeverSaysNoAlerts lowercase the whole
    template, comments included. No comment may hold "in force", "last checked", "no alerts",
    "no official alerts", "no warnings", "all clear", "0 alerts", "not connected" or "nothing to
    report".
  - TestDemoAlertsPageMarkup bans "GDACS", "NDMA" and "SACHET" anywhere in
    `demo_alerts.html.tmpl`, comments included. Its baseline count of those words is 0, and it
    must stay 0.
- **official.css.** Tokens only, with no new colour.
  - `.official-status`: padding `var(--space-md) var(--space-md) 0`. The laptop rule stays.
  - `.official-notice:not([hidden])`: margin `var(--space-md) var(--space-md) 0`. The laptop margin
    becomes `var(--space-md) var(--space-lg) 0`.
  - New rules for the unavailable box text:
    - `.official-notice__title` and `.official-notice__line`: margin 0, `--font-size-label`,
      `--line-height-label`, `--font-weight-regular`, `--color-text`;
    - `.official-notice__line`: margin-top `var(--space-xs)`.
  - New `.official-state`, which copies the profile box and overrides main.css `.empty-state`:
    - align-items flex-start, justify-content flex-start, gap 0;
    - box-sizing border-box;
    - margin `var(--space-md) var(--space-md) 0`, padding `var(--space-lg) var(--space-md)`;
    - border `1px solid var(--color-border)`, border-radius 12px, background `var(--color-bg)`;
    - text-align left.

    The rules inside it:
    - `.official-state h2`: margin 0, `--font-size-body`, `--line-height-body`,
      `--font-weight-regular`, `--color-text`;
    - `.official-state p`: margin `var(--space-xs) 0 0`, `--font-size-label`,
      `--line-height-label`, `--color-text-muted`;
    - `.official-state .btn`: margin-top `var(--space-sm)`.

    On the laptop, `.official-state` takes margin `var(--space-md) var(--space-lg) 0`.

    Set no `display` on `.official-state`. main.css gives it flex. Any display rule on it would
    need `:not([hidden])`.
  - The phone block: `.official-section` padding-bottom 0, so the section is 16 16 0 and the
    credit sits 16px under the last card. Put it in the phone block only; the laptop band keeps
    24 24 40 from places.css.
  - New `.official-gdacs`:
    - base (laptop): margin 0, padding `var(--space-sm) var(--space-lg)`,
      `--color-text-muted`, `--font-size-label`, `--line-height-label`;
    - the phone block: margin `var(--space-12) 0 0`, padding 0.
  - Forced colours: add `.official-state` to the existing border list
    (`.official-chip, .official-badge, .official-tag, .official-notice, .official-item`).
  - Do NOT change the icon rule head `.official-chip__icon, .official-badge__icon,
    .official-notice__icon, .official-row__chevron`. The f3c map pins it. The unavailable box reuses
    `.official-notice__icon`, so the f3c map needs no new entry.
  - Keep all five `#official-...[hidden] { display: none; }` rules.
  - Banned in this file:
    - "999px", "opacity", "!important", "rgb(", "rgba(", "hsl(", hex colours;
    - any font-size or font-weight that is not a token;
    - "underline".
- **Amend the Go tests,** each with a dated note "Amended 2026-11-26 (owner, quick 261126-wsp):
  ...":
  - `web/official_alerts_contract_test.go`:
    - `officialAttribution` takes the new credit.
    - `TestOfficialAlertsCopy` takes the new strings and drops the old ones:
      - "Checking…";
      - "Check your state disaster management authority for anything else.";
      - "Could not check for new alerts.";
      - "Check your state disaster management authority for warnings.";
      - "Allow location in Nearby, or add a home area on your profile.";
      - "No end time given.";
      - "Showing the newest of ";
      - "Global Disaster Alert and Coordination System, GDACS";
      - "Hazard events checked ";
      - "Hazard events not checked since ";
      - "Hazard events not checked yet".

      Keep "No official alerts in force for your area" and every unchanged string. Keep the dash,
      sound and underline checks.
    - `TestOfficialHazardLineSitsCloseOnBothSizes`: the phone status padding is now
      `var(--space-md) var(--space-md) 0`.
    - `TestOfficialAlertsShell` gets an order pin in both templates: `id="official-status"`, then
      `id="official-notice"`, `id="official-unavailable"`, `id="official-skeleton"`,
      `id="official-section"`, `id="official-empty"`, `id="official-noarea"`,
      `id="official-error"`, `id="official-attribution"`. In the real template,
      `official-hazard-status` sits between the status and the notice.
    - `TestOfficialAlertsShell` also checks that `#official-unavailable`:
      - carries `official-notice` and not `empty-state`;
      - holds `official-notice__icon`;
      - has no role or aria-live.
    - A new `TestOfficialStateBoxesAreCalm` pins:
      - the `.official-state` box declarations above;
      - its h2 at `--font-size-body` regular;
      - the notice margins on both sizes;
      - the phone `.official-section` padding-bottom 0;
      - the `.official-gdacs` rules;
      - the forced colours border for `.official-state`.
  - `web/places_contract_test.go` (about line 182) and `internal/api/handlers/places_e2e_test.go`
    (about line 60): the new credit. Every ban stays as it is.

**Verify** (from the worktree root):
- `go build ./... && go vet ./...`
- `env -i PATH="$PATH" HOME="$HOME" TZ=UTC go test ./web/ -count=1 -run 'TestOfficial|TestAlertsNeverSaysNoAlerts|TestDemoAlertsPageMarkup|TestF3c|TestNoPillShapedControls|TestCheckMarkPolicyAndNoDashes'`
- Gates (the HEAD value is today's count):
  - `grep -cF 'Hazard events come from the Global Disaster Alert' web/templates/alerts.html.tmpl`
    [HEAD=1 EXPECT==0]
  - `grep -cF 'Alerts are copied from NDMA SACHET and hazard events from GDACS. Pinalert is not an official channel.' web/templates/alerts.html.tmpl`
    [HEAD=0 EXPECT==1]
  - `grep -ciE 'GDACS|NDMA|SACHET' web/templates/demo_alerts.html.tmpl` [HEAD=0 EXPECT==0]
  - `grep -n 'id="official-notice"\|id="official-unavailable"\|id="official-skeleton"' web/templates/alerts.html.tmpl web/templates/demo_alerts.html.tmpl`
    lists, in each file, notice, then unavailable, then skeleton [HEAD: unavailable is after the
    skeleton in both (real 32, 37, 57; Demo 56, 61, 81) EXPECT: notice < unavailable < skeleton]

**Done:**
- Both templates have the new order and the amber unavailable box.
- official.css draws the design on both sizes.
- The Go pins pass.
- Commit: `feat(quick-261126-wsp): one left edge, the profile box and an amber box on Official alerts`.

### Task 3: the docs, the full gate, the live look and the summary

**Files:**
- `docs/OFFICIAL-ALERTS.md`
- `.planning/quick/261126-wsp-the-official-alerts-page-is-calm-aligned/261126-wsp-SUMMARY.md`

**Do:**
- **docs/OFFICIAL-ALERTS.md.** No test pins this file's text.
  - The state table (about lines 55 and 56):
    - stale: an amber notice that new alerts could not be checked, then the last known alerts
      under Last known alerts with "As of" and the last good time;
    - unavailable: an amber box that says official alerts could not be checked. The last good
      check is in the status line ("Last checked 7 hours ago" or "Not checked yet"). No SACHET
      row is drawn, and fresh GDACS rows may still be listed under it.
  - The hazard line paragraph (about line 158): the new words.
  - "Where the credits appear" (about line 16): add that Official alerts carries one short credit
    line (SACHET, GDACS, not an official channel), and the GDACS acknowledgement under any GDACS
    rows.
  - No long dashes.
- **Full gate.** Run from the worktree root. Refuse if the database exists, and drop it at the
  end.

      psql -lqt | cut -d'|' -f1 | grep -qw p9_wsp_gate && { echo "p9_wsp_gate exists, refusing"; exit 1; }
      createdb p9_wsp_gate
      go build ./... && go vet ./...
      node --test web/*.mjs
      env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL='postgres://localhost:5432/p9_wsp_gate?sslmode=disable' go test ./... -p 1 -count=1
      dropdb p9_wsp_gate

  internal/testutil applies the migrations itself. The handler e2e
  (`TestAlertsPageRenders`) runs in that go test.
- **Live look.**
  - **Server.** Run it on the one port the orchestrator assigns. Never 8080, 8090, 8784, 8792,
    8831, 8833, 8835, 8841, 8843 or 8845.
    - Use a fresh database p9_wsp_look: refuse if it exists; migrate it with
      `env -i ... DATABASE_URL=... go run ./cmd/migrate`; drop it at the end.
    - Use ENV=development and the log mailer.
    - Seed made up example.com people with `go run ./cmd/seedprofiles`.
    - Log in as one of them.
  - **Drawing each state.** In Playwright, route `**/api/official/alerts*` to canned JSON shaped
    like the node test's `view()`. Draw each state:
    - empty;
    - in force with SACHET and GDACS rows (one card opened);
    - stale with rows;
    - stale with no rows;
    - unavailable;
    - unavailable with fresh GDACS rows;
    - recently ended;
    - no area, and no area while stale;
    - error (answer 500);
    - loading (hold the answer).

    Also open the Demo alerts page (`/demo`, then Official alerts) once.
  - **Where to look.** Playwright WebKit
    (NODE_PATH=/Users/swathivallabhaneni/.npm/_npx/e41f203b7505f1fb/node_modules):
    - 390x844 touch, light and dark;
    - 320 wide;
    - 1280x800, light and dark;
    - text at 200 percent;
    - forced colours in Chromium.
  - **What to check:**
    - one left edge and nothing centred;
    - 16px between blocks, and 4px under the status line;
    - no sideways scroll, and nothing touching;
    - every target 44px or taller, with a visible focus ring on the rows and Try again;
    - screen reader order is DOM order;
    - forced colours draw the box edges.
  - **Rules.**
    - Screenshots go only in your own scratchpad subfolder (for example `scratchpad/wsp-exec/`),
      never in the repo.
    - Do not drive the iPhone simulator; the owner is using it.
    - Stop the server and drop p9_wsp_look at the end.
- **Summary.** Write 261126-wsp-SUMMARY.md in this folder:
  - what changed;
  - the test counts;
  - the live look, with the screenshot paths;
  - the two planner's picks in the wording table;
  - any deviation;
  - how each bullet of this plan was met.

**Verify:**
- The gate block above exits 0.
- `psql -lqt | cut -d'|' -f1 | grep -cw 'p9_wsp_gate\|p9_wsp_look'` prints 0 at the end.
- `git -C /Users/swathivallabhaneni/code/pinalert/.claude/worktrees/alerts-page status --short`
  shows nothing left over.

**Done:**
- The docs match the page.
- The full suites pass on p9_wsp_gate.
- The live look is done at 390, 320 and 1280.
- The SUMMARY is committed.
- Commits:
  - `docs(quick-261126-wsp): OFFICIAL-ALERTS.md matches the calmer page`;
  - `docs(quick-261126-wsp): summary of the calm Official alerts page`.

## Honesty and safety (unchanged, keep them true)

- **T-34-17 and T-05-47.**
  - The claim "No official alerts in force for your area" is written by the script in one place
    only (fresh, area known, no listed rows). It is never written in the template.
  - Stale, unavailable, no area, error and loading never show it.
  - The node honesty grid and both template ban tests keep running unweakened.
- **T-05-46.** Feed text, and the new GDACS line, go in with textContent only. No markup is built
  from a string.
- **No live region.** Nothing new is a live region. The status line and the notice stay quiet.

## Tests that must keep passing

- The node honesty grid: `CLAIMS`, `assertNoClaim`, `hasClaim` and the CR-B01 tests.
- `TestOfficialAlertsNoClaimInTemplate` and `TestAlertsNeverSaysNoAlerts`.
- The dash checks: `TestOfficialAlertsCopy` and `TestCheckMarkPolicyAndNoDashes`.
- The pill rule: `TestNoPillShapedControls` in `web/design_rules_contract_test.go`.
- The f3c forced colours map.
- `TestDemoAlertsPageMarkup`.
- `TestAlertsPageRenders`.

## Rules

- **Fix only this.** No other page, no shared stylesheet beyond official.css, no API, SQL,
  migration or Go code that is not a test. Nothing in moderator files.
- **Wording.** Plain everyday words. No em or en dashes in code, comments, copy, docs or commits.
  Keep all wording neutral, as the owner's wording rule asks. Never run python or python3, not
  even --version.
- **Worktree.** Work only in `/Users/swathivallabhaneni/code/pinalert/.claude/worktrees/alerts-page`.
  Never touch the main checkout or another worktree. Never push, merge, rebase or stash.
- **Commits.**
  - Path limited: `git -C <worktree> add -- <paths>`, then
    `git -C <worktree> commit -F <msgfile> -- <paths>`. Keep the message file in your scratch
    subfolder.
  - Subject like "feat(quick-261126-wsp): ...", with a short body. The last line is exactly
    `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
  - Never commit STATE.md, ROADMAP.md, REQUIREMENTS.md, images or scratchpad files.
- **Databases.** Only your own fresh p9_wsp_* databases, dropped at the end. Never connect to
  pinalert_test, pinalert, p9_owner_uat or any database that is not local.
- **People.** Made up only, at example.com.
