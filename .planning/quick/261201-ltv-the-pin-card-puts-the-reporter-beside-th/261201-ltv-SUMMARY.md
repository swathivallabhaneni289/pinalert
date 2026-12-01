---
quick_id: 261201-ltv
date: 2026-12-01
status: complete
base: 9a946c50
plan_head_before: 9a946c50
plan_head_after: ef93d371
commits: 5
key-files:
  created:
    - web/category_pill_test.mjs
    - web/category_pill_contract_test.go
  modified:
    - web/static/js/trust.js
    - web/static/js/map.js
    - web/static/css/trust.css
    - web/static/css/phone.css
    - web/trust_topzone_contract_test.go
    - web/layout_rules_contract_test.go
---

# Quick 261201-ltv: one pill for the category and the severity

The report card header now draws one pill: the category icon (16px, currentColor) and then the
severity word, on the tint the pill already had. The round category badge is gone on every
surface: the laptop bubble, the laptop full report panel, the phone report page and the Demo.
The pill reads "Flood, Medium" to a screen reader. The category part is visually hidden and
the icon is aria-hidden.

## Commits

| sha | what |
|-----|------|
| a51a139d | plan (docs prefix, see Deviations) |
| 54dae4cf | tests first: category_pill_test.mjs (4 of 5 failed) and category_pill_contract_test.go (both failed) |
| bee41669 | trust.js addCategoryIcon and the icon branch of updateSeverityLabel; map.js drops the badge; trust.css no dot and the 16px icon; phone.css drops the dead badge hide part and the Critical dot; two pins amended |
| 16cab769 | the badge row keeps its 32px floor on the laptop; the phone sheet keeps none |
| ef93d371 | review fix: the icon pill is as wide as the dot pill was (4px pad, 16px icon, 4px gap) |

## How

- `PinalertTrust.addCategoryIcon(label)` gives a label three nodes: the icon, a visually
  hidden category node and the word node. `updateSeverityLabel` writes into those nodes, so a
  poll keeps the same three nodes. Every other caller (feed, low, queue) takes the old plain
  path unchanged. An unknown severity still shows the icon and the category word.
- `.severity-label.severity-label--icon::before { content: none }` comes after the dot rule,
  which has the same weight. `.popup-card__sev-icon` is 16px. The popup heads still name
  no `.severity-label`.
- The meta line keeps its own category icon. The state pill, the Being checked mark, the Demo
  tag, the small Flag, the close X and the reporter line did not move.
- Forced colours: the existing `.leaflet-container .popup-card .icon-glyph` rule paints the
  icon CanvasText, and the label keeps its 1px CanvasText border.

## Measured (WebKit, port 9073, fresh p9_ltv_look with the seedprofiles seed, voter.b)

Header height, card height and Confirm top. Base first, then now:

| surface | header | card | Confirm top |
|---------|--------|------|-------------|
| laptop bubble #7 Flood Medium | 32 / 32 | 841 / 841 | 811 / 811 |
| laptop panel #7 | 32 / 32 | 1080 / 1080 | 345 / 345 |
| laptop bubble #14 Road blocked Low | 64 / 64 | 738 / 738 | 708 / 708 |
| laptop panel #14 | 64 / 64 | 699 / 699 | 354 / 354 |
| phone page #7 | 32 / 32 | 1082 / 1082 | 341 / 341 |
| phone page #14 | 64 / 64 | 724 / 724 | 373 / 373 |
| Demo laptop | 64 / 64 | 661 / 661 | 725 / 725 |
| Demo phone | 56 / 56 | 745 / 745 | 493 / 493 |

- Pill at 16cab769: Medium 88x24 became 96x24 (the 16px icon replaces the 8px dot). Low went
  from 61x24 to 69x24. The review fix ef93d371 brings both back to the base widths.
  The pill and the state line do not overlap the close X on any surface.
- Dark: icon rgb(243,244,246) on the Medium tint rgb(58,44,16) and the Low tint
  rgb(18,53,36); on the phone sheet it sits on the page colour.
- Forced colours (Chromium, forcedColors active, laptop and phone): icon rgb(0,0,0) with
  forced-color-adjust none, border 1px solid rgb(0,0,0).
- No seeded voteable report was Critical, so a Critical pill was not seen live. The node test
  covers its class and words.

## Deviations from Plan

1. [Rule 1] Removing the 32px badge first dropped the laptop badge row to 24px. Confirm went
   up 8px, but on the Demo laptop bubble the state line slid under the close X. Fixed in
   16cab769: the pills row gets `min-height: 32px`. The phone sheet never drew the badge, so
   phone.css sets `min-height: 0` there. Without that, the Demo phone grew 8px. Every number
   above now equals the base. Both rules are pinned in category_pill_contract_test.go.
2. The plan commit uses the `docs(` prefix, not `fix(`. It was not rewritten. The code
   commits use `fix(quick-261201-ltv)`.
3. layout_rules_contract_test.go: the sizeOnlyNamed entry for the badge hide part is gone,
   with a note. gofmt realigned one neighbouring line.

## Review fix (ef93d371)

The live look found the pill 8px wider than the dot pill it replaced (Medium 88 to 96px,
Critical 82 to 90px). On the phone page under 390px that moved the point where the pill and
Flag wrap under the reporter: at 320 to 327px (and 350 to 359px with Being checked) the card
grew 36px and Confirm dropped 36px, and at 360px `@anita.r` was clipped. Fix:
`.severity-label.severity-label--icon:not([hidden]) { gap: var(--space-xs); padding-left: var(--space-xs); }`
in trust.css, so 4px pad, 16px icon and 4px gap equal the old 8px pad, 8px dot and 8px gap.
The reviewer proved this exact rule live by injecting it on 16cab769: Medium 88.0px on the
phone and in the bubble, and in 66 sweep cases (320 to 390, plain and Being checked) plus 15
reporter clip cases every number equals base. Pinned in category_pill_contract_test.go. No
other rule sets the pill's padding or gap inside a card (phone.css only sets its background
and border), so the built rule behaves as the injected one. Not re-measured live after the
commit.

## Gate (HEAD ef93d371)

- node --test web/*.mjs: 2111 tests, 2111 pass, 0 fail
- go test ./... -p 1 -count=1 on a fresh p9_ltv_fix_gate under env -i, TZ=UTC: exit 0,
  PASS 7463 (2779 top level), FAIL 0, SKIP 3 (TestGeocodeLive, TestOfficialLive,
  TestScreeningFixture). p9_ltv_fix_gate dropped; no p9_ltv database left.

## Gate (HEAD 16cab769)

- go build ./... OK; go vet ./... OK
- node --test web/*.mjs: 2111 tests, 2111 pass, 0 fail
- go test ./web/ -count=1 under env -i: ok
- go test ./... -p 1 -count=1 -v on a fresh p9_ltv_gate under env -i, TZ=UTC: exit 0,
  PASS 7463, FAIL 0, SKIP 3 (TestGeocodeLive, TestOfficialLive, TestScreeningFixture).
- Torn down: server stopped, p9_ltv_gate and p9_ltv_look dropped, server.log deleted.

## Self-Check: PASSED
