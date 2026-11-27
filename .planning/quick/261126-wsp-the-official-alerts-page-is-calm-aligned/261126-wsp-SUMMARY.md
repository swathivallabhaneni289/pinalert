---
quick_id: 261126-wsp
slug: the-official-alerts-page-is-calm-aligned
date: 2026-11-26
status: complete
subsystem: official alerts page
tags: [official-alerts, ui, wording, accessibility]
key-files:
  modified:
    - web/static/js/official-alerts.js
    - web/official_alerts_test.mjs
    - web/templates/alerts.html.tmpl
    - web/templates/demo_alerts.html.tmpl
    - web/static/css/official.css
    - web/official_alerts_contract_test.go
    - web/places_contract_test.go
    - internal/api/handlers/places_e2e_test.go
    - docs/OFFICIAL-ALERTS.md
plan_head_before: 63f5244c2470f3769060a61ce9e40cb70a0a0a72
plan_head_after: 5c17dff5ada3cf752b16a5c232c28c9f0392ad64
commits: 4
---

# Quick 261126-wsp: the Official alerts page is calm, aligned and uses few words

The page now has one left edge and even 16px spacing, and says each fact once. The owner's case (fresh,
area known, nothing listed) drops from about ten lines of mixed left and centred text to seven left
aligned lines: "Last checked 2 minutes ago", "Hazard events not checked yet", a bordered box with "No
official alerts in force for your area" over one short line, and a two line credit. The unavailable
state is an amber box that sits right under the status lines, above any GDACS rows. The GDACS
acknowledgement is drawn under GDACS rows only.

## Commits

| Commit | What |
|---|---|
| 3697027a | feat: the Official alerts page says it in fewer words (script and node tests) |
| aa95dde8 | feat: one left edge, the profile box and an amber box on Official alerts (templates, CSS, Go pins) |
| dcf67934 | docs: OFFICIAL-ALERTS.md matches the calmer page |
| 5c17dff5 | fix: a stale page with no rows keeps 16px above the credit (found in the live look) |

This SUMMARY is not committed, as the task asked.

## What changed

- **web/static/js/official-alerts.js.**
  - `renderStatus` writes only the status line and the hazard line, so the age of the last good check
    is said once.
  - In `render`, the stale branch writes the fixed notice "Could not check for new alerts.". The
    unavailable branch writes the fixed line through `showState`.
  - The no area line, the empty line, the loading words, the hazard forms and the two panel notes have
    their new words.
  - The order of `render` is unchanged: load error, then unavailable, then area unknown, then stale or
    fresh.
  - The claim "No official alerts in force for your area" is still written once, behind the one test
    (fresh, area known, no listed rows).
  - `renderGroups` ends the list with `p.official-gdacs`, built with `make` (textContent only), when a
    drawn row has `source === 'gdacs'` and the page is not the Demo. The `required` list is unchanged.
- **Both templates.**
  - `#official-unavailable` moved to right after `#official-notice`. It is now
    `official-notice official-notice--state` with the circle-alert icon, an `h2.official-notice__title`
    and a `p.official-notice__line`. It has no role and no aria-live.
  - Empty, no area and error stay where they were, with their class lists.
  - Real page: the credit is "Alerts are copied from NDMA SACHET and hazard events from GDACS. Pinalert
    is not an official channel."
  - The Demo keeps "These alerts are made up for the Demo." and still holds no GDACS, NDMA or SACHET
    word.
- **web/static/css/official.css.** Tokens only, no new colour.
  - Status line padding 16 16 0.
  - Notice margin 16 on both sizes (16 16 0 on the phone, 16 24 0 on the laptop).
  - The unavailable box text is 14px regular in the text colour, with the line 4px under the title.
  - `.official-state` copies the profile box: left aligned, padding 24 16, a 1px border, a 12px radius,
    the page fill and margin 16. Its title is 16px regular, its line 14px muted 4px under it, and Try
    again sits 8px under that. It sets no display.
  - The phone section has 0 bottom padding.
  - `.official-gdacs`: padding 8 24 under the box's hairline on the laptop; 12px under the last card on
    the phone.
  - Forced colours draw the `.official-state` border as CanvasText. The f3c icon rule head is
    unchanged.
  - In 5c17dff5: on the phone, the "As of" line drops its 12px bottom margin when no list follows.
- **docs/OFFICIAL-ALERTS.md.** The stale and unavailable rows of the state table, the hazard line
  paragraph, and "Where the credits appear" (the short credit and the GDACS line) all match the page.

## Wording, final

| Where | Before | Now |
|---|---|---|
| Status line, loading | Checking for official alerts… | Checking… |
| Status line, other states | Last checked N minutes ago, Not checked yet, Not checked | unchanged |
| Hazard line, fresh | Hazard events from GDACS: last checked 6 minutes ago | Hazard events checked 6 minutes ago (just now under a minute) |
| Hazard line, stale or unavailable with a last good check | Hazard events from GDACS could not be checked since 2:05 pm. | Hazard events not checked since 2:05 pm (planner's pick; U+00A0 before pm, a weekday when not today) |
| Hazard line, never checked | Hazard events from GDACS have not been checked yet. | Hazard events not checked yet |
| Stale notice | We could not check for alerts since 2:05 pm (2 hours ago). | Could not check for new alerts. |
| Stale notice, no last good time | We could not check for alerts for some time. | Could not check for new alerts. (planner's pick: the same sentence) |
| Unavailable title | Official alerts could not be checked | unchanged |
| Unavailable line | Pinalert could not reach the official feed since 9:10 am (7 hours ago). Check your state disaster management authority for warnings. (and the never form) | Check your state disaster management authority for warnings. |
| Empty title | No official alerts in force for your area | unchanged, word for word |
| Empty line | Nothing is in force for where you are or for your home area. Check your state disaster management authority for anything else. | Check your state disaster management authority for anything else. |
| No area title | Official alerts need your area | unchanged |
| No area line | Open Nearby and allow location, or add a home area in Settings, then come back. | Allow location in Nearby, or add a home area on your profile. |
| Error | Couldn't load official alerts, Check your connection and try again., Try again | unchanged |
| Section titles and lines | In force now N, Last known alerts N, Recently ended, Hazard events from GDACS N, As of 2:05 pm, districts | unchanged |
| Row words | N alerts like this, Issued by, Issued, Until, about, Ended, Original language, Demo | unchanged |
| Panel note, inferred end | No end time was given. | No end time given. |
| Panel note, grouped | 45 alerts like this are in force. This shows the newest. | Showing the newest of 45. |
| GDACS line (new) | none | Global Disaster Alert and Coordination System, GDACS |
| Credit, real page | Alerts are copied from NDMA SACHET. Pinalert is not an official channel. Hazard events come from the Global Disaster Alert and Coordination System, GDACS. | Alerts are copied from NDMA SACHET and hazard events from GDACS. Pinalert is not an official channel. |
| Credit, Demo | These alerts are made up for the Demo. | unchanged |
| noscript lines | unchanged | unchanged |

The credit matches the Policy line in legal_body.html.tmpl ("Official alerts are copied from NDMA
SACHET and hazard events from GDACS."), which was not edited.

## How each bullet of the plan was met

### Fixed on every state, every size
- **Bars unchanged.** No app bar, bottom bar or h1 markup was touched.
- **One left edge.** Measured in the live look: the status and credit text start at 16px on the phone
  and 24px on the laptop. The amber and neutral boxes start on the same gutter. No text inside them is
  centred; the only centred text is the label inside the Try again button.
- **Even spacing.** Measured at 390, 320 and 1280:
  - on the phone, every block is 16px under the one above (status padding, box margins, section
    padding). On the laptop the status lines keep their 8px bottom padding, so a box under them starts
    24px down and the band's hairline 8px down (corrected 2026-11-27 by the review, round 2);
  - the hazard line is 4px under the status line;
  - the credit is 16px under the last card or the GDACS line on the phone;
  - the GDACS line is 12px under the last card on the phone.
- **Reading order is DOM order.** It is pinned in both templates by the new order check in
  `TestOfficialAlertsShell`: status, (hazard), notice, unavailable, skeleton, section, empty, no area,
  error, credit.

### States (phone and laptop)
- **Empty:** 7 text lines at 390; the claim is shown only here.
- **In force:** "In force now 6" with the districts; the laptop columns line up (the head row against 7
  rows, 0 out of line). The phone card footer, the chevron and the forced colours chip icons from
  63f5244c are kept.
- **Stale with rows, stale with no rows:** the amber notice, then "Last known alerts" with "As of". "In
  force now" never shows.
- **Unavailable, never checked:** the amber box under the status lines; no SACHET row.
- **Unavailable with fresh GDACS rows:** the amber box sits above "Hazard events from GDACS 1", and the
  GDACS line is the last child of the list.
- **Recently ended:** the title only, the Ended cards, then the GDACS line.
- **No area, and no area while stale:** the neutral box, with the amber notice above it when stale.
- **Error:** "Not checked", with no hazard line; the neutral box with Try again.
- **Loading:** "Checking…" and the skeleton.
- **Demo:** no hazard line and no GDACS line (checked live and in a node test with a row marked
  gdacs).

### Locked
- "Last checked" is at the top of every drawn state.
- "In force now" keeps its count and districts.
- The laptop columns are unchanged and pinned.
- The phone cards end with Issued and Until on one line.
- The never say none rule: `CLAIMS`, `assertNoClaim` and `hasClaim` are untouched. The honesty grid,
  `TestOfficialAlertsNoClaimInTemplate` and `TestAlertsNeverSaysNoAlerts` all pass. The live look found
  the claim words only on the empty state, in 92 drawings.
- The credit still names SACHET and GDACS and says Pinalert is not an official channel.

### Honesty and safety
- **T-05-46.** The GDACS line goes in by textContent. A test draws a headline of
  `<img src=x onerror=1>` beside it and finds no element.
- **No live region.** Nothing new is a live region. The unavailable box has no role or aria-live,
  pinned in both templates.

## Tests

- **Comment free gates on official-alerts.js** (HEAD count, then now):

  | Text | HEAD | Now |
  |---|---|---|
  | No official alerts in force for your area | 1 | 1 |
  | We could not check for alerts | 2 | 0 |
  | could not reach the official feed | 1 | 0 |
  | Hazard events from GDACS: | 1 | 0 |
  | add a home area in Settings | 1 | 0 |
  | No end time was given. | 1 | 0 |
  | Global Disaster Alert and Coordination System, GDACS | 0 | 1 |
  | Could not check for new alerts. | 0 | 1 |

- **Template gates:**
  - the old GDACS credit sentence in alerts.html.tmpl: 1, now 0;
  - the new credit: 0, now 1;
  - GDACS, NDMA or SACHET in demo_alerts.html.tmpl: 0, still 0;
  - notice, then unavailable, then skeleton: real template lines 32, 37, 45; Demo lines 56, 61, 69. At
    HEAD the unavailable box came after the skeleton in both.
- **Amended node tests,** each with a dated note "Amended 2026-11-26 (owner, quick 261126-wsp)":
  - the header word list;
  - loading;
  - fresh and empty;
  - stale;
  - unavailable with a time, and never checked;
  - area unknown;
  - the hourly stale tick, which now checks the notice, "Last checked 3 hours ago" and "As of 2:05 pm";
  - the bare and full panel;
  - the hazard line cases, including the regex `/^Hazard events /`;
  - WR-T02, retargeted to the "As of" line.
- **New node tests (7):**
  - the GDACS line on a fresh answer;
  - the GDACS line under the unavailable box;
  - the GDACS line absent in seven states and on error;
  - never on the Demo;
  - markup headline next to the line is text;
  - the fixed sentences do not move over two minute ticks;
  - the honesty sweep of every new line.
- **Amended Go pins:**
  - `officialAttribution`;
  - `TestOfficialAlertsCopy` (new strings in, the old ones checked absent);
  - `TestOfficialHazardLineSitsCloseOnBothSizes`;
  - `TestOfficialAlertsShell` (the order pin and the amber unavailable box in both templates);
  - `TestAlertsNeverSaysNoAlerts`;
  - `TestAlertsPageRenders`.
- **New Go test:** `TestOfficialStateBoxesAreCalm`.
- **Full gate on the final HEAD 5c17dff5:**
  - run from the worktree root on a fresh p9_wsp_build_gate database under `env -i`, dropped after;
  - `go build ./...` and `go vet ./...` are clean;
  - `node --test web/*.mjs`: 1817 tests, 1817 pass, 0 fail, 0 skipped;
  - `go test ./... -p 1 -count=1 -v`: exit 0, 22 packages ok, 7172 PASS, 0 FAIL, and 3 SKIP
    (TestGeocodeLive, TestOfficialLive and TestScreeningFixture, which skip by design).
  - The same gate at dcf67934, before the fix, gave the same counts.
  - The log is `/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/wsp/build/go-test.log`.

## Live look

- **Setup.**
  - Server on port 8851, built from the worktree, with ENV=development and the log mailer.
  - Scratch database p9_wsp_build_look: migrated, then seeded with `go run ./cmd/seedprofiles` (made up
    example.com people).
  - Signed in as ravi.k@example.com and voter.a@example.com.
  - Each state was set in the database by the look's `state.sh`, which also moves the feeds' last
    attempt 30 days ahead so nothing is fetched.
  - Error is a 500 answer and loading is a held answer, both through `page.route`.
- **Runs.** 92 drawings, 13 states plus the Demo:
  - WebKit 390x844 touch, light and dark;
  - WebKit 320x640;
  - WebKit 1280x800, light and dark;
  - text at 200 percent, at 390 (7 states) and at 320 (3 states);
  - Chromium forced colours at 390 and 1280 (5 states and the Demo).
- **Results.**
  - No sideways scroll, no target under 44px and no overlapping blocks.
  - No page error, other than the 500 the error state asks for.
  - The rows and Try again show a 2px focus ring.
  - The laptop columns line up.
  - In forced colours, the box edges, the notice icon and the chip icons are drawn.
- **Screenshots** are in
  `/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/wsp/build/look/shots/`,
  named `<config>__<state>.png`:
  - the owner's case: `wk390-light__empty.png`, `wk390-dark__empty.png`, `wk320-light__empty.png`;
  - in force: `wk390-light__inforce.png`, `wk390-light__inforce_open.png`, `wk1280-light__inforce.png`;
  - stale: `wk390-light__stale_rows.png`, `wk390-light__stale_norows.png`;
  - unavailable: `wk390-light__unavail.png`, `wk390-light__unavail_gdacs.png`,
    `wk1280-light__unavail_gdacs.png`;
  - `wk390-light__ended.png`;
  - no area: `wk390-light__noarea.png`, `wk390-light__noarea_stale.png`;
  - error and loading: `wk390-light__error.png`, `wk390-light__loading.png`;
  - the Demo: `wk390-light__demo.png`;
  - text at 200 percent: `wk390-text200__unavail_gdacs.png`, `wk320-text200__error.png`;
  - forced colours: `cr390-forced__error.png`, `cr1280-forced__inforce.png`;
  - focus: `wk390-light__inforce__focus.png`, `wk1280-light__error__focus.png`.
- **Teardown.** The server was stopped and port 8851 is free. p9_wsp_build_look and p9_wsp_build_gate
  were dropped, and the server log was deleted. No image is in the repo.

## Deviations from the plan

1. **[Rule 1, bug] Stale with no rows had 28px above the credit, not 16px (commit 5c17dff5).** With the
   phone section's bottom padding at 0, the "As of" line's 12px margin fell through the section and
   added to the credit's 16px. A phone only rule,
   `.official-section__head:has(+ .official-list[hidden]) .place-section__line { margin-bottom: 0; }`,
   drops it when no list follows. It is pinned in `TestOfficialStateBoxesAreCalm`, and the look now
   measures 16px.
2. **The look drew states from the database, not from canned JSON.** The plan asked to route the API to
   canned JSON for every state. The states came from the scratch database instead, so the real server
   built every answer. Only these used `page.route`:
   - error (a 500);
   - loading (a held answer);
   - no area: the server's own answer with `area_known` set false and the groups emptied, because
     every seeded account has a home area inside a district.
3. **The look server read the live feeds once at startup.** The server was started before the feeds
   were frozen, so its first refresh read the live SACHET list (37 public alerts stored in the scratch
   database), and its GDACS request failed with a status error. The first `state.sh` run then deleted
   the alerts and froze both feeds. Nothing else was fetched. The scratch database is dropped.
4. **The SUMMARY is not committed,** as the task asked. The plan's Task 3 commit for it was not made.
   STATE.md, ROADMAP.md and REQUIREMENTS.md were not updated, and no plan ledger file was written.
5. **Not changed, noted:**
   - On loading, the skeleton rows' own 8px margin sits above the credit's 16px. The plan keeps the
     skeleton unchanged.
   - On the laptop, the credit sits about 56px under the band, because the band keeps its locked
     24 24 40 padding.
   - The review's question 7 (the no area line for an account whose home area is outside every
     district) still stands. The plan's words were used.

## Self-Check: PASSED

- The commits 3697027a, aa95dde8, dcf67934 and 5c17dff5 are on alerts-page-261126, after 63f5244c
  (`git rev-list --count 63f5244c..HEAD` is 4).
- Every file in key-files is changed in those commits.
- `psql -lqt` lists no p9_wsp_build database. Port 8851 is free.
- `git status --short` shows only this untracked SUMMARY.

## Review

The review ran on worktree HEAD 07e8f92c, which holds only the 261126-wsp plan. It looked at today's page, not at the redesign. The findings the plan does not cover were fixed on that page in 63f5244c. The findings marked planned are left to the plan's Tasks 1 to 3, which are not built yet. This file holds only this section until the plan's Task 3 writes the rest. Task 3 must add to this file, not overwrite it.

| # | Severity | Finding | Outcome |
|---|---|---|---|
| 1 | blocker | Phone card footer: Issued wraps and runs into Until; the chevron sits on the chip at 200 percent | **Fixed in 63f5244c.** Issued and Until now share one footer, `span.official-row__when`, a wrapping flex row with space-between and the hairline. On the laptop it is `display: contents`, so the columns are unchanged. Re-measured in WebKit with the long `Until about Sun 7:43 am` row. At 390 with 100 percent text, every footer is on one line. At 320 with 100 percent text, `Until about Sun` and `Ended Thu 11:43 pm` drop whole onto a second line, left aligned and 7px under Issued. The other rows stay on one line. The card's text area at 320 is 254px and these two need about 281px, so one line is not possible there without smaller type. At 390 and at 320 with 200 percent text, Until always drops whole, 10px under Issued, with no overlap. Issued never wraps anywhere. There is no sideways scroll. |
| 2 | warning | The chevron is not at the card's right edge and moves from card to card | **Fixed in 63f5244c.** The chevron is now the only thing in its column, with `justify-self: end`. Its right gap is 16px on every card at 320 and 390 (both text sizes) and on the Demo, and 24px on every row at 1280. It never overlaps the chip. |
| 3 | warning | In forced colours the level chip icons are white on white | **Fixed in 63f5244c.** `.official-chip .official-chip__icon { background-color: CanvasText; }` is added after the pinned rule; the f3c rule head is unchanged. In Chromium with forced colours, every chip icon is now rgb(0, 0, 0) on a white chip, at 390 and 1280. TestF3c passes. |
| 4 | warning | Left aligned and centred text mixed in the state boxes | **Skipped here, covered by plan Task 2** (`.official-state`). Not built at this HEAD, so not re-measured. |
| 5 | warning | `#official-unavailable` is drawn after the GDACS rows | **Skipped here, covered by plan Task 2** (moves after `#official-notice` as the amber box). Not built at this HEAD. |
| 6 | warning | An ended GDACS row sorts inside In force now above live rows; the laptop Until cell shows only a past time | **Part fixed.** Laptop Until cell: fixed in 63f5244c. "Ended" is no longer a clipped column word, so the laptop cell reads "Ended Thu 11:43 pm", and a node test covers it. Sort order: confirmed (`hazardEntry` ranks Red as Extreme and `sortEntries` sorts by rank only), but **not changed**. It needs a Go change in internal/official/view.go, which the plan rules out (no Go code that is not a test). **Question for the owner and planner:** sort ended rows after live ones in each group, or give them their own Recently ended group? |
| 7 | warning | The no area line tells people to add a home area they already have | **Not changed. Question for the planner.** Confirmed: `AreaKnown` is `reader != nil \|\| home != nil` (internal/official/view.go line 224), and an account with no home area is sent to /welcome?step=4. So the people who see this line have a home area outside every district. Task 1 rewrites this string and TestOfficialAlertsCopy will pin the plan's words, so changing it here would only be overwritten. Suggested words: "Your home area is outside the areas covered. Allow location in Nearby." |
| 8 | warning | Too many words; the same time is said more than once | **Skipped here, covered by plan Task 1** (the wording table). Not built at this HEAD. |
| 9 | nit | Stale with no rows shows a bare "Last known alerts" heading | **Skipped.** It is honest and claims nothing, and the plan keeps it on purpose. |
| 10 | nit | The laptop Issued by column wraps the long APSDMA name to 4 lines | **Skipped.** The column template is pinned twice (`officialLaptopColumns`, the row and the head row). Widening Issued by narrows the Alert column, which then wraps the headlines more. That trade is not clearly better, and a short issuer name would need the feed or the view to supply one. |

Checks after the fix: `node --test web/*.mjs` passed 1810 of 1810. `go build ./...`, `go vet ./web/` and `go test ./web/` passed. The handlers and official packages passed (`-run 'Alerts|Official|Demo'`) on a fresh p9_wsp_fix_gate database, which was then dropped.

Live look: a server built from 63f5244c on port 8855, database p9_wsp_fix_look (migrated, seedprofiles, feeds frozen 30 days ahead so nothing was fetched), with the look's state.sh `inforce_long` state. The server was then stopped and the database dropped. Shots are in /private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/wsp/fix/shots/:
- wk390__inforce__tall.png, wk390__card-long-until.png, wk390__card-ended.png
- wk320__inforce__tall.png, wk320__card-long-until.png, wk320__card-ended.png
- wk390-text200__inforce__tall.png, wk390-text200__card-long-until.png, wk390-text200__card-ended.png
- wk320-text200__inforce__tall.png, wk320-text200__card-long-until.png, wk320-text200__card-ended.png
- wk1280__inforce__tall.png, wk1280__card-long-until.png, wk1280__card-ended.png
- cr390-forced__first-row-closeup.png, cr1280-forced__first-row-closeup.png
- wk390-light__demo__tall.png, wk320-light__demo__tall.png

## Review, round 2 (2026-11-27)

The review ran on HEAD 5c17dff5, after the build. Both findings were confirmed by reading the code and
the 1280 shots from the live look. One commit: 88ffad50.

| # | Severity | Finding | Outcome |
|---|---|---|---|
| 1 | nit | Two node test names (web/official_alerts_test.mjs, lines 565 and 590) still say the stale sentence keeps its age in step, but the notice has no age now | **Fixed in 88ffad50.** Renamed to "stale: the status line age moves over an hour of stale answers and the notice stays the same" and "stale: the status line moves between two requests with no new ask", each with a dated note. The older note's "The words at the end of the hour are unchanged." was dropped, as it is no longer true. No other file named the old tests. |
| 2 | nit | The official.css header says every block starts 16px under the one above; on the laptop the boxes start 24px under the status line and the band's heading 32px | **Fixed as a wording fix in 88ffad50; the laptop CSS is left as is.** Confirmed in wk1280-light__unavail_gdacs.png and wk1280-light__noarea_stale.png. The header now scopes the 16px to the phone and states the laptop: the status lines keep 8px under them, so a box starts 24px down, the band's hairline 8px down and its heading 32px down. The same both sizes claim in the doc comment of TestOfficialStateBoxesAreCalm and the note in TestOfficialHazardLineSitsCloseOnBothSizes were scoped the same way, and this SUMMARY's Even spacing bullet was corrected. The CSS was not changed: the 8px matches the gap under the heading on the other places, the band's 24px top padding is locked, so the laptop could not read 16px for every block anyway, and the owner judges the phone, which was already right. docs/OFFICIAL-ALERTS.md makes no spacing claim. |

Checks on 88ffad50: `node --test web/*.mjs` 1817 of 1817 passed; `go test ./web/ -count=1` under env -i
and `go vet ./web/` passed. No database was needed and none was made. Nothing visible changed, so no
new screenshots were taken.
