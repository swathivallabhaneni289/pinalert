---
quick_id: 261127-lax
slug: official-alerts-text-is-larger-and-easy-
date: 2026-11-27
status: complete
subsystem: official alerts page
tags: [official-alerts, typography, ui]
key-files:
  modified:
    - web/static/css/official.css
    - web/official_alerts_contract_test.go
plan_head_before: 24500eb115bcb5411f9943c28b14666cefc5ded5
plan_head_after: eee2d5c8589b96a14cab17f7ba479f597e8e9369
commits: 1
actuals:
  tasks: 2
  commits: 1
---

# Quick 261127-lax: the text on Official alerts is larger and easy to read

The owner asked (2026-11-27): "i see the alerts now and looks good but can you increase the size of
the text". The headline is now 18px semibold, the body lines are 16px, and nothing on the page is
under 14px. The approved layout is unchanged. Every size comes from the main.css tokens. The Demo's
alerts page loads the same sheet, so it gets the same change with no file of its own.

## Commits

| Sha | What |
|---|---|
| eee2d5c8 | `fix(quick-261127-lax): Official alerts text is larger and easy to read` (official.css and its contract test) |

The plan itself was committed earlier by the planner: a7b8f406 and 24500eb1.

## What changed

| Text | Before | Now |
|---|---|---|
| Card and row headline (`.official-row__headline`) | 16px, inherited, semibold | 18px heading token, heading line height, semibold |
| Area line (`.official-row__area`) | 14px on the laptop, 16px on the phone | 16px on both. Muted on the laptop, text colour on the phone, as before |
| Issuer line (`.official-row__issuer`) | 14px | 16px. The Official badge keeps its own 14px |
| Details labels (`.official-detail__label`) | 14px semibold | 16px semibold |
| Details text (`.official-detail__text`) | 16px, inherited | 16px, declared on the element |
| Stale notice sentence (`.official-notice:not([hidden])`) | 14px | 16px |
| Unavailable box title (`.official-notice__title`) | 14px regular | 16px regular |
| Unavailable box line (`.official-notice__line`) | 14px | 14px, unchanged |
| Laptop column heads (`.official-columns`) | 12px caption, uppercase | 14px label, still uppercase, semibold, 0.04em |
| Gap between two details parts | 12px | 16px |
| Issued, Until, level chip, badge and tags, status lines, group label, "N alerts like this", details notes, GDACS line, credit | 14px | 14px, unchanged |

How it was done in official.css:
- The shared area and "N alerts like this" rule is split into two rules. The hover rule that turns
  both to the text colour (WR-T06) is unchanged.
- The shared notice title and line rule is split into two rules.
- The phone `.official-card .official-row__area` keeps only its text colour, since the base rule now
  carries the 16px size.
- A dated paragraph in the header comment explains the change. No grid template, padding, min-height,
  colour, icon, forced colours rule or media block changed.

## Planner's picks

1. The stale notice sentence and the unavailable box title went to 16px, the size of the other boxes'
   titles. The box line stays at 14px.
2. The column heads stay uppercase at 14px, the approved look.
3. The Demo needs no file of its own: demo_alerts.html.tmpl loads official.css.
4. main.css is not edited. Its type comment lists the Official alerts column heads among the places
   allowed to use the 12px caption size. That list says where the size may appear, not where it must,
   so it is still true. The 03.4 UI-SPEC is not edited either.

## Tests

New: `TestOfficialAlertsTextIsLarger` in web/official_alerts_contract_test.go. It:
- reads the five size tokens from main.css;
- pins the exact new sizes, line heights and weights, and the 16px gap between details parts;
- checks the floors (18px headline, 16px body lines, 14px secondary lines) in every rule that names
  each element, in every media block, phone descendant rules included;
- checks the Demo tag is at least 14px;
- checks every size rule in official.css is at least 14px with its paired line height;
- checks the 12px caption size is gone from the sheet.

It failed at 24500eb1 on the headline, area, issuer, details, notice and column head sizes, and it
passes now.

Amended, each with "Amended 2026-11-27 (owner, quick 261127-lax)":
- `TestOfficialAlertsLaptopGridAndPhoneCard`: the column heads are the 14px label size.
- `TestOfficialStateBoxesAreCalm`: the shared title and line pin is now two pins. The title is
  16px and the line 14px.

No other test pinned these sizes.

## Gate

Run in the worktree on a fresh database, p9_lax_build_gate, which has since been dropped.

- `go build ./...` and `go vet ./...`: clean.
- `node --test web/*.mjs`: exit 0. 1875 tests, 1875 pass, 0 fail, 0 skipped.
- `go test ./... -p 1 -count=1 -v`, under env -i: exit 0. 22 packages ok and 5 with no test files.
  - 7209 PASS lines in all, 2628 of them top-level tests.
  - 0 FAIL.
  - 3 SKIP, the three skipped by design: TestGeocodeLive, TestOfficialLive and TestScreeningFixture.
- The p9_lax_build_gate database is dropped, and `psql -lqt | grep -c p9_lax_` prints 0.

Logs:
- /private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/lax/build/go-test.log
- /private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/lax/build/node.log

## Deviations from plan

There were no changes of substance.
- The Edit tool refused the worktree path, as the task expected. The edits were made with a small Go
  replace tool kept in the scratch folder.
- The new test also pins the text colour of the phone card's area line, a little beyond the plan's
  list.
- Port 8921 was given but not used. The plan has no live server step and leaves the look checks to
  the orchestrator. Issued and Until stay at 14px, so the locked footer rule is not affected by this
  change.

## For the look

Check each item on the real page and the Demo at WebKit 390, WebKit 320 and WebKit 1280, with text at
200 percent at 390 and 320, and in Chromium forced colours:
1. The long Until row (`Until about Sun 7:43 am`) at 390 with 100 percent text: Issued and Until on
   one line. At 320, Until drops whole under Issued, and Issued never wraps.
2. The laptop columns: the head row lines up with every row, none out of line. Check the Issued by
   column with the long APSDMA name at 16px (it wrapped to 4 lines at 14px, wsp finding 10).
3. The headline and the area line: about 10px apart, not touching, at 390 and 1280.
4. The opened details panel: 16px between parts, nothing crowded.
5. The amber notice and the unavailable box: the 20px icon beside a 16px first line.
6. No sideways scroll at 320, no text cut, every row and Try again at least 44px tall, and forced
   colours drawing the box edges and icons.
7. The computed sizes in the browser: the headline 18px; the area, issuer and details 16px; and the
   Issued, Until, status, credit and chips 14px.
8. The card headline is now the same 18px semibold as the section title ("In force now 2"). Check
   that they still read as a section and its cards, not as two headings of equal weight.



## Self-Check: PASSED

- web/static/css/official.css and web/official_alerts_contract_test.go are present.
- eee2d5c8 is on HEAD. There is 1 commit from 24500eb1 to HEAD.
- The grep gates:
  - `font-size-caption` occurs 0 times in official.css.
  - `var(--font-size-heading)` occurs 1 time.
  - The new test function is declared once.
  - There are 2 dated amendment notes.
  - Templates, JS, demo.css, main.css, places.css and docs are unchanged.

## Review

Three findings. One fixed, one confirmed and parked, one needs no change.

| # | Finding | Outcome |
|---|---|---|
| 1 | Laptop column heads at 14px uppercase spill out of the Issued by cell below about 1045px | Confirmed. Not changed. Parked for the owner's viewing |
| 2 | The 20px amber notice icon sits about 2px high beside the 24px first line | Confirmed. Fixed in aef07d2c |
| 3 | On the phone the text grows only a little | Confirmed as a fact. No change, within the brief |

**1. Column heads at narrow laptop widths.** The reviewer measured this in headless Chromium. At
1024 the Issued by head cell is 48px wide. "ISSUED" is 55px at 14px uppercase, so it runs 7px into
the gap; at 12px it fitted exactly. At 1040 the cell is 53px against 55px of text. At 1100 the cell
is 72px and the text fits. At 960 the text runs 11px into the Issued column, where the old 12px ran
4px. So the point where the heads stop fitting moved from about 1020px to about 1045px. Below about
1020 the spill was already there before this task. Above 1100, which covers the owner's Mac Safari
window and the 1280 check, everything lines up and nothing is cut.
Kept as it is because the uppercase heads are the look the owner approved (261126-wsp), and the
13px option is not a main.css token. The grid template is not touched.
The option to show the owner: `text-transform: none; letter-spacing: normal` on `.official-columns`
(14px "Issued by" in normal case, allowed by the brief). That fits 48px at 1024 and spills 17px at
960, less than the old 20px. It is a visible change, so it is a question for the owner, not a fix
made here. Todo to park: the laptop table between 900 and about 1045px.

**2. Notice icon.** `.official-notice__icon` now has
`margin-top: calc((var(--font-size-body) * var(--line-height-body) - 20px) / 2)`. That is 2px at the
normal size and grows with the text, so the icon stays centred on the first line at 200 percent. It
is the same pattern as `.trust-fact__glyph` in trust.css. 20px is the icon's own size. The only other
rule naming the icon is the forced colours rule, which sets only its colour. Both alerts.html.tmpl
and demo_alerts.html.tmpl use the same markup, so the Demo gets the fix too. TestOfficialAlertsTextIsLarger
pins the icon's width, height and margin. It fails on eee2d5c8's sheet ("missing declaration
margin-top") and passes now.

**3. The phone change is small.** Measured by the reviewer in WebKit at 390:

| Text on the phone | Before | Now |
|---|---|---|
| Headline | 16px | 18px semibold |
| Issuer | 14px | 16px |
| Details labels | 14px | 16px semibold |
| Area, details text | 16px | 16px |
| Issued, Until, chip words, status lines | 14px | 14px |

For comparison at 390, the report page title is 24px and its body 16px. Settings section titles are
16px semibold, row labels 16px and sub lines 14px. So the page reads at least as large as Settings
and matches the report page's body text. If the owner wants more on the phone, the next step would
be the headline at 24px and the secondary lines at 16px.

**Gate after the fix,** on a fresh database p9_lax_fix_gate, now dropped (`psql -lqt | grep -c
p9_lax_` prints 0):
- Migrations ran. `go build ./...` and `go vet ./...` are clean.
- `go test ./... -p 1 -count=1 -v` under env -i: exit 0. 22 packages ok. 7209 PASS lines, 2628 of
  them top-level tests. 0 FAIL. 3 SKIP by design (TestGeocodeLive, TestOfficialLive, TestScreeningFixture).
- `node --test web/*.mjs`: 1875 pass, 0 fail.
- Logs: /private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/lax/fix/go-test.log
  and node.log in the same folder.
