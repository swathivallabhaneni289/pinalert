---
quick_id: 261127-lax
slug: official-alerts-text-is-larger-and-easy-
date: 2026-11-27
type: quick
---

# The text on Official alerts is larger and easy to read

## Why

The owner looked at the redesigned Official alerts page (quick 261126-wsp, then the Recently ended
fix 261127-jwe) with a Severe and a Moderate alert in the iPhone simulator and Mac Safari, and said:
"i see the alerts now and looks good but can you increase the size of the text".

The layout is approved and stays as it is: one left edge, the profile box empty state, the amber
notice, the cards, the laptop columns and Recently ended. Only the text gets larger.

Today most of the card is 14px (the label token). The headline is 16px, the same size as the line
under it. The laptop column heads are 12px. The app's most readable screens use a larger scale:
- a list card title is 18px bold: the feed row title (`.report-row .report-row__title` in main.css)
  and the update row headline (`.urow__event` in updates.css, raised by the owner on 2026-11-20:
  "the bold text maybe should be big");
- a Settings row label is 16px, with 14px only for its sub line;
- on the report page, the body text is 16px and only the meta and fade lines are 14px.

This task moves the alerts page onto that scale using the main.css tokens only.

## What to build (fixed)

- The card headline uses the app's title size, bold: `--font-size-heading` (18px), semibold. That is
  the list card title token named above. The report page's 24px title is for one report shown alone,
  so it is not used for a list.
- Body lines are at least 16px: the area line, the issuer line, and the details panel (the labels
  What it says and What to do, and their text).
- Secondary lines are at least 14px: Issued and Until, Last checked, the Hazard events line, the
  credit, and the words in the chips.
- Laptop column heads are at least 13px uppercase. There is no 13px token, so they use the 14px label
  token and stay uppercase.
- Every font size comes with its paired line height token.
- Spacing grows where the larger text would crowd.
- The locked rules hold:
  - Issued and Until share one line on the phone at 390. A long Until that cannot fit at 320 drops
    whole onto the next line, as today.
  - The laptop columns line up.
  - Nothing is cut, and there is no sideways scroll at 320.
  - 200 percent text works.
  - Contrast is at least 4.5 to 1.
  - Touch targets are 44px.
  - Forced colours work.
- The Demo's alerts page gets the same change.
- Pinned size tests are amended with "Amended 2026-11-27 (owner, quick 261127-lax)". A new contract
  test pins the minimum sizes.

## The sizes

Sizes are at the default 16px root. Every token is rem, so the browser's text size setting still
scales them. "lh" is the paired line height token.

| Element | Selector (official.css unless named) | Today | New |
|---|---|---|---|
| Card and row headline | `.official-row__headline` | 16px, inherited from `.official-row` (body), semibold | **`--font-size-heading` 18px**, lh heading (1.3), semibold, declared on the element |
| Area line | `.official-row__area` | laptop: label 14px, muted; phone: body 16px, text colour | **`--font-size-body` 16px**, lh body, on both sizes. The laptop keeps the muted colour; the phone keeps the text colour |
| Issuer line ("Issued by" and the name) | `.official-row__issuer` | label 14px | **`--font-size-body` 16px**, lh body. The Official badge inside it keeps its own 14px rule |
| Details labels (What it says, What to do, Original text, Areas, Source) | `.official-detail__label` | label 14px, semibold | **`--font-size-body` 16px**, lh body, semibold |
| Details text | `.official-detail__text` | 16px, inherited from `.official-details` | `--font-size-body` 16px, lh body, **declared on the element** so the test can pin it |
| Stale notice sentence | `.official-notice:not([hidden])` | label 14px | **`--font-size-body` 16px**, lh body (planner's pick 1) |
| Unavailable box title | `.official-notice__title` | label 14px, regular | **`--font-size-body` 16px**, lh body, regular (planner's pick 1) |
| Unavailable box line | `.official-notice__line` | label 14px, text colour | unchanged: label 14px, the same as the `.official-state p` line |
| Laptop column heads | `.official-columns` | caption 12px, lh caption, uppercase, semibold, 0.04em | **`--font-size-label` 14px**, lh label, still uppercase, semibold and 0.04em |
| Issued and Until | `.official-row__issued`, `.official-row__until` | label 14px | unchanged, 14px (reason 1 below) |
| Last checked and the Hazard events line | `.official-status` | label 14px, muted | unchanged, 14px |
| Level chip | `.official-chip` | label 14px, semibold | unchanged, 14px (reason 2) |
| Official badge, Original language and Ended tags | `.official-badge, .official-tag` | label 14px, semibold | unchanged, 14px (reason 3) |
| Demo tag | `.demo-tag` in demo.css | label 14px, semibold | unchanged, 14px. demo.css is not edited |
| "N alerts like this" | `.official-row__grouped` | label 14px, muted | unchanged, 14px. It gets its own rule, split from the area line |
| Group label | `.official-group__label` | label 14px, uppercase, semibold | unchanged, 14px |
| Details notes ("No end time given.", "Showing the newest of 45.") | `.official-detail__note` | label 14px | unchanged, 14px (a remark, like the report page's fade line) |
| GDACS line | `.official-gdacs` | label 14px, muted | unchanged, 14px |
| Credit | `.official-attribution` | label 14px, muted | unchanged, 14px |
| State box title and line | `.official-state h2`, `.official-state p` | body 16px, label 14px | unchanged. They are already the profile box and Settings sizes |
| Section title and districts line | `.place-section__title`, `.place-section__line` in places.css | heading 18px, label 14px | unchanged. places.css is shared with Settings and is not in this task |

Why some secondary lines stay at 14px, not larger:
1. **Issued and Until.** The 261126-wsp review measured the long `Until about Sun 7:43 am` footer at
   about 281px at 14px. The card's text area is about 324px at 390 and 254px at 320. At 16px the
   footer needs about 321px, which would break the locked one-line footer at 390. On the laptop,
   Issued and Until sit in pinned 112px and 150px columns, and "Ended Thu 11:43 pm" at 16px would
   nearly fill 150px.
2. **The level chip** sits in the pinned 112px Level column. "Moderate" with its icon is about 100px
   at 14px.
3. **The badge and tags** must match the Demo tag. Its one definition is in demo.css, which this
   task does not edit (the Phase 5 IN-T09 pin).

Spacing:
- Between two details parts (`.official-detail + .official-detail`): margin-top goes from
  `--space-12` to **`--space-md`** (16px). The labels are now the same size as the text, so the parts
  need more room between them.
- Everything else stays as it is: the card padding of 16px, the card row gap of 12px, the footer gap
  and hairline, the laptop row padding of 16px by 24px, the head row padding, and the 4px gap inside
  `.official-row__alert`.
  - The 4px gap matches the report popup's 4px from title to meta line. The taller line boxes (23.4px
    for the headline, 24px for the area) add their own room, so the headline and the area read about
    10px apart.

Planner's picks (the fixed text left these open):
1. **The stale notice sentence and the unavailable box title go to 16px.** That matches the
   `.official-state h2` title of the other boxes. The unavailable box line stays at 14px, like the
   `.official-state p` line. The notice's 20px icon is not changed, so it sits about 2px high against
   a 24px first line. No 2px literal is added, because official.css uses tokens only.
2. **The column heads stay uppercase** at 14px, the look the owner approved. The head row keeps its
   surface fill, which sets it apart from the 14px uppercase group labels under it. The fixed text
   also allows 14px in normal case, but that would change the look.
3. **The Demo needs no file of its own.** demo_alerts.html.tmpl loads official.css (pinned in
   demo_contract_test.go). The templates, official-alerts.js and demo.css are not edited.
4. **main.css is not edited.** Its type comment lists the Official alerts column heads among the
   places allowed to use the 12px token. That list says where the token may appear, not where it
   must, so it is still true. The 03.4 UI-SPEC is not edited either. The SUMMARY records this.

## Files

- `web/static/css/official.css`
- `web/official_alerts_contract_test.go`

These files are not edited:
- `web/templates/alerts.html.tmpl`
- `web/templates/demo_alerts.html.tmpl`
- `web/static/js/official-alerts.js`
- `web/static/css/demo.css`
- `web/static/css/main.css`
- `web/static/css/places.css`
- `docs/OFFICIAL-ALERTS.md` (it makes no claim about type size)

## Tasks

WT=/Users/swathivallabhaneni/code/pinalert/.claude/worktrees/alerts-text. Run every command against
it with absolute paths, or with `cd "$WT" && ...`. `$SCRATCH` is your own subfolder of the session
scratchpad, for example `scratchpad/lax-exec/`.

### Task 1: the minimum sizes are pinned, then official.css is raised to them (tdd)

**Files:** `web/static/css/official.css`, `web/official_alerts_contract_test.go`.

**Behavior. Write this test first and watch it fail at HEAD, then build.** Add
`TestOfficialAlertsTextIsLarger` to `web/official_alerts_contract_test.go`. Its doc comment names
quick 261127-lax and quotes the owner. It does five things:
1. **Token sizes from main.css.** Read the `:root` rule of `static/css/main.css`, using `p16ParseCSS`
   and `p16Rule` as `TestOfficialRowHoverKeepsMutedTextReadable` does. Turn each
   `--font-size-*` rem value into px at a 16px root (caption 12, label 14, body 16, heading 18,
   display 24). A small helper maps a `var(--font-size-X)` value to px. It fails on any value that
   is not one of the five tokens.
2. **Exact pins.** Use `officialRule(t, "", head)` and `p16MustDecl` for each row of the table that
   changes:
   - `.official-row__headline`: heading, lh heading, semibold.
   - `.official-row__area`: body, lh body.
   - `.official-row__issuer`: body, lh body.
   - `.official-detail__label`: body, lh body, semibold.
   - `.official-detail__text`: body, lh body.
   - `.official-notice:not([hidden])`: body, lh body.
   - `.official-notice__title`: body, lh body, regular.
   - `.official-notice__line`: label, lh label.
   - `.official-columns`: label, lh label, uppercase, semibold.
   - `.official-detail + .official-detail`: margin-top `var(--space-md)`.
3. **Floors in every media block, descendant heads included.** `p31mRules` matches only a head
   part that equals the selector exactly, so it misses the phone overrides
   (`.official-card .official-row__area`, `.official-card .official-row__issuer` and the like).
   Walk `p16ParseCSS(officialSheet, ...)` instead. For each head below, a rule counts when one of
   its `p16HeadParts` equals the selector, or ends in a space followed by the selector. That covers
   the base, the phone block, the laptop block, the hover rules (they set no size) and any later
   override. Each head must match at least one rule (so a typo cannot pass silently), and
   wherever such a rule sets font-size, its px must be at least the floor.
   - 18px: `.official-row__headline`.
   - 16px: `.official-row__area`, `.official-row__issuer`, `.official-detail__label`,
     `.official-detail__text`, `.official-notice:not([hidden])`, `.official-notice__title`,
     `.official-state h2`.
   - 14px: `.official-status`, `.official-row__issued`, `.official-row__until`,
     `.official-row__grouped`, `.official-chip`, `.official-badge`, `.official-tag`,
     `.official-group__label`, `.official-detail__note`, `.official-gdacs`,
     `.official-attribution`, `.official-notice__line`, `.official-state p`, `.official-columns`.
   - Also check the Demo tag's own rule, `p31mRule(t, "static/css/demo.css", "", ".demo-tag")`: its
     font-size is at least 14px.
4. **The whole sheet.** For every rule in official.css that sets font-size:
   - the size is at least 14px;
   - it sets the paired line-height, `var(--line-height-X)` for `var(--font-size-X)`.
   At HEAD every rule that sets a size also sets a line height, so only the 12px head row fails this
   part.
5. **Negative gate.** The comment-stripped official.css (`stripCSSComments`) holds no
   `--font-size-caption` at all.

Run `go test ./web/ -count=1 -run TestOfficialAlertsTextIsLarger` and see it fail at HEAD. It should
fail on the headline having no font-size, the caption head row, the area, issuer and details label
sizes, and the notice sizes.

**Do (official.css, tokens only, no new colour, no literal sizes or spacings):**
- **Header comment.** Add a short paragraph after the 261126-wsp one: quick 261127-lax (owner,
  2026-11-27: "can you increase the size of the text"). Say that the headline is the list card title
  size and that body lines are 16px. Say that secondary lines stay 14px because of the locked one-line
  footer and the pinned columns. Say that nothing on the page is under 14px. In comments, call the
  12px token "the 12px caption size". Do not write the token's custom property name in any comment.
- **`.official-columns`:** the label size and its line height, in place of the 12px ones. Keep
  uppercase, the semibold weight and the 0.04em spacing.
- **`.official-row__headline`:** add the heading size and line height. Keep the semibold weight and
  `overflow-wrap: anywhere`.
- **Split the shared `.official-row__area, .official-row__grouped` rule into two rules.**
  - `.official-row__area`: the body size and line height, muted, `overflow-wrap: anywhere`.
  - `.official-row__grouped`: the same as today (label size, muted, `overflow-wrap: anywhere`).
  - In the phone block, `.official-card .official-row__area` keeps `color: var(--color-text)` and
    drops its two size lines, since the base now carries them.
  - The hover rule that turns both lines to the text colour (WR-T06) stays exactly as it is.
- **`.official-row__issuer`:** the body size and line height. `.official-row__issuer-name` is
  unchanged. The badge keeps its own label rule.
- **`.official-detail__label`:** the body size and line height, still semibold.
- **`.official-detail__text`:** declare the body size and line height. The margin and
  `overflow-wrap` stay.
- **`.official-detail + .official-detail`:** margin-top `var(--space-md)`.
- **`.official-notice:not([hidden])`:** the body size and line height.
  - Split the shared `.official-notice__title, .official-notice__line` rule. The title gets the body
    size and line height, regular weight, text colour and margin 0. The line keeps the label size and
    line height, regular weight, text colour, margin 0, and its own existing `margin-top`.
- **Leave everything else in the file as it is.** That includes every grid template, padding,
  min-height, chip, badge, chevron, forced colours rule and media block.

**Amend the pinned tests** in `web/official_alerts_contract_test.go`. Each one gets the note
`Amended 2026-11-27 (owner, quick 261127-lax)` and a short reason:
- `TestOfficialAlertsLaptopGridAndPhoneCard`: the `.official-columns` pin (`"font-size"`, line 245
  at HEAD) now wants `var(--font-size-label)`. Reason: the column heads are 14px, still uppercase.
- `TestOfficialStateBoxesAreCalm`: the loop over `.official-notice__title` and
  `.official-notice__line` (line 582 at HEAD) becomes two pins.
  - The title: text colour, `var(--font-size-body)`, regular.
  - The line: text colour, `var(--font-size-label)`, regular.
  - Reason: the amber title matches the state box title, and its line matches the state box line.
- No other test pins these sizes at HEAD. Check that with
  `grep -n -E 'font-size-(caption|label|body)' web/*_test.go | grep -i official`. If the change breaks
  any other pin, amend it the same way and list it in the SUMMARY.

**Commit** (path limited, the 2 files), with a message file in `$SCRATCH`:
- subject: `fix(quick-261127-lax): Official alerts text is larger and easy to read`;
- the body lists the size changes in a few plain lines;
- last line, exactly: `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

    git -C "$WT" add -- web/static/css/official.css web/official_alerts_contract_test.go
    git -C "$WT" commit -F "$SCRATCH/msg1.txt" -- web/static/css/official.css web/official_alerts_contract_test.go

**Verify** (no database needed for `./web/`):

    cd "$WT"
    go vet ./web/
    test -z "$(gofmt -l web)"
    env -i PATH="$PATH" HOME="$HOME" TZ=UTC go test ./web/ -count=1 -run 'TestOfficialAlertsTextIsLarger|Official|Demo|Alerts|F3c|CSS|Phone' 2>&1 | tail -5
    node --test web/official_alerts_test.mjs 2>&1 | tail -5

Grep gates. Each shows the value at HEAD b7394281 and what is expected after the task:
- `grep -c 'font-size-caption' web/static/css/official.css` [HEAD=1 EXPECT==0]. The whole file,
  comments included.
- `grep -c 'var(--font-size-heading)' web/static/css/official.css` [HEAD=0 EXPECT==1]
- `grep -c '^func TestOfficialAlertsTextIsLarger' web/official_alerts_contract_test.go` [HEAD=0 EXPECT==1]
- `grep -c 'Amended 2026-11-27 (owner, quick 261127-lax)' web/official_alerts_contract_test.go` [HEAD=0 EXPECT>=2]
- The files that must not change show no diff:
  `git -C "$WT" diff --name-only b7394281 -- web/templates web/static/js web/static/css/demo.css web/static/css/main.css web/static/css/places.css docs`
  [HEAD=empty EXPECT=empty].

**Done:**
- The new test failed at HEAD and passes now.
- The two amended pins carry the dated note.
- The headline is 18px semibold, and the area, issuer and details lines are 16px.
- Nothing in official.css is under 14px, and every size has its paired line height.
- The templates, the JS and the other sheets are unchanged. One commit.

### Task 2: the full gate and the SUMMARY

**Files:** `.planning/quick/261127-lax-official-alerts-text-is-larger-and-easy-/261127-lax-SUMMARY.md`
(written, left uncommitted for the orchestrator, as in 261126-wsp and 261127-jwe).

**Do:**
- Run the full gate on a fresh database of your own. Refuse if it exists, and drop it after:

      cd "$WT"
      psql -lqt | cut -d'|' -f1 | grep -qw p9_lax_gate && { echo "p9_lax_gate exists, refusing"; exit 1; }
      createdb p9_lax_gate
      go build ./... && go vet ./...
      node --test web/*.mjs > "$SCRATCH/node.log" 2>&1; echo "node exit=$?"
      env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL='postgres://localhost:5432/p9_lax_gate?sslmode=disable' \
        go test ./... -p 1 -count=1 > "$SCRATCH/gate.log" 2>&1; echo "go exit=$?"
      grep -c -- '--- FAIL' "$SCRATCH/gate.log"      # 0
      dropdb p9_lax_gate
      psql -lqt | cut -d'|' -f1 | grep -c 'p9_lax_'  # 0

  internal/testutil applies the migrations itself. Never use pinalert_test or any other database.
  Do not run python3.
- **No live server in this task.** No port was given, so the orchestrator's own look checks what a
  static test cannot. Write this list into the SUMMARY under "For the look", so the look measures
  each item at WebKit 390, WebKit 320, WebKit 1280, text at 200 percent at 390 and 320, and Chromium
  forced colours, on the real page and the Demo:
  1. The long Until row (`Until about Sun 7:43 am`) at 390 with 100 percent text: Issued and Until
     on one line. At 320, Until drops whole under Issued and Issued never wraps.
  2. The laptop columns: the head row against every row, 0 out of line. The Issued by column with
     the long APSDMA name at 16px (it wrapped to 4 lines at 14px, wsp finding 10).
  3. The headline and the area line: about 10px apart, not touching, at 390 and 1280.
  4. The opened details panel: 16px between parts, no crowding.
  5. The amber notice and the unavailable box: the 20px icon beside a 16px first line.
  6. No sideways scroll at 320, no text cut, every row and Try again at least 44px tall, and forced
     colours drawing the box edges and icons.
  7. The computed sizes in the browser: the headline 18px, the area, issuer and details 16px, and
     the Issued, Until, status, credit and chips 14px.
  8. The card headline is now the same 18px semibold as the section title ("In force now 2"). Check
     that the two still read as a section and its cards, not as two headings of equal weight.
- **The SUMMARY** gives:
  - what changed (the table's new column);
  - the planner's picks, including the main.css comment note;
  - the amended tests;
  - the new test;
  - the gate counts and the log paths;
  - the "For the look" list.
  - It holds no image and names no image file in the repo.

**Verify:**
- `go exit=0` and `node exit=0`, with the counts written in the SUMMARY.
- `grep -c -- '--- FAIL' "$SCRATCH/gate.log"` is 0.
- `psql -lqt | cut -d'|' -f1 | grep -c 'p9_lax_'` is 0.
- `git -C "$WT" status --short` shows only the uncommitted SUMMARY.

**Done:**
- The full gate passed on p9_lax_gate, and the database is dropped.
- The SUMMARY is written and not committed.
- The commit from Task 1 is the only code commit of this task.

## Keep them true

- **The never say none rule is untouched.** No copy, template or script changes, so
  `TestOfficialAlertsNoClaimInTemplate`, `TestAlertsNeverSaysNoAlerts` and the node honesty grid run
  as they are.
- **Contrast.**
  - No colour changes. The muted colour still appears on `--color-bg` only.
  - The larger laptop area line keeps the hover rule that turns it to the text colour on the surface
    fill (WR-T06).
- **Forced colours.** No border or icon rule changes, and the f3c pins hold.
- **House rules.** No long dash in any file or commit message. Plain words.
- **Commits.** STATE.md, ROADMAP.md and REQUIREMENTS.md are never committed, and nothing from the
  scratchpad goes into the repo.
