---
quick_id: 261201-bfl
slug: the-big-category-icon-moves-to-the-flood-line
date: 2026-12-01
status: complete
base: 368797e6
plan_head_before: 368797e6
plan_head_after: 25c37d25
commits: 7
key-files:
  modified:
    - web/static/js/map.js
    - web/static/css/trust.css
    - web/static/css/phone.css
    - web/popup_contract_test.go
    - web/trust_topzone_contract_test.go
    - web/trust_facts_contract_test.go
    - web/layout_rules_contract_test.go
  created:
    - web/flood_line_badge_contract_test.go
    - web/flood_line_badge_test.mjs
---

# Quick 261201-bfl: the big category icon moves to the Flood line

The 32px round category badge (same tint) now starts the "Flood · 5 hours ago" line in place
of the small glyph. The severity and state pills share one row. The title sits 8px higher.
This is the owner's pick B ("b and keep the text like the picture, keep it a little up").

## Commits

- 14128cb1 plan
- 7febad43 tests first (they failed on the base: badge in the pills, meta glyph, state line, 16px)
- b76885ef the change and the amended pins
- cceb93ef review fix tests first (they failed until the state class existed)
- 65897987 review fix: the reporter keeps its width while the state pill shows

## How

- map.js buildPopupCard builds the badge (aria-hidden) as the first child of the meta line.
  The meta glyph is not built. The state pill goes into the pills row right after the
  severity pill, with a space text node between them. Then come the Being checked mark and
  the Demo tag. No popup state line is built. updatePopupCard still writes `card.glyph` on
  every refresh. The tint comes from the popup's sev/age classes, as before. updatePopupCard
  also sets `popup-card__header--state` on the header while the state pill shows.
- trust.css:
  - The header margin-bottom is `var(--space-sm)`, so the title is 8px higher.
  - `.popup-card__meta > .icon-badge` has margin `-2px 0 calc((L - 32px) / 2)`, and the
    lines after it get `padding-top: calc(14px - L / 2)`, where L is the label line,
    19.6px. The badge is centred on the first line (measured centre difference 0.0) and
    sits 2px under the title box. The meta grows from 20 to 23.8px.
  - The popup state line rules and the dead `.popup-card__meta .icon-glyph` rule are gone.
  - In the full report, `.popup-card__header--state` gives the reporter `flex-basis: auto`.
    This applies only while the state pill shows.
- phone.css: the phone page still draws no badge. Its hide rule now names the meta line, and
  the lines' padding goes back to 0 there. This was my call. The phone picture never drew
  the badge, and the change moves the badge rather than adding it to new places.
- Pins amended with "Amended 2026-12-01 (owner, quick 261201-bfl)" in popup_contract_test.go,
  trust_topzone_contract_test.go (the stateline CSS pin and the :has count 3 to 2),
  trust_facts_contract_test.go and layout_rules_contract_test.go (sizeOnlyNamed).

## Review fix (65897987)

With the state pill on the pills row, the phone report page at about 400 to 475px fit Low,
Unconfirmed and Flag beside the reporter. That clipped `@anita.r`, which showed whole at
base (414 and 430px). While the state pill shows, the reporter now starts from its own width,
so the pills wrap under it when the row is too narrow. The base header always had two rows
in that case (64px). The wrapped header is 68px and the title rose 8px, so the card is
still shorter. With no state pill, the reporter keeps the juk rule.

## Measured (WebKit, port 9083, fresh p9_bfl_look, seedprofiles seed, voter.b)

Card height and Confirm top (page px), base then now (HEAD 65897987):

| surface | card | Confirm top | title from card top | header |
|---------|------|-------------|---------------------|--------|
| laptop bubble #7 Flood Medium | 841.3 / 837.1 | 811.3 / 807.1 | 108 / 100 | 32 / 32 |
| laptop panel #7 | 1080.1 / 1075.9 | 345.4 / 341.2 | 48 / 40 | 32 / 32 |
| phone page #7 (390) | 1081.5 / 1073.5 | 340.8 / 332.8 | 64 / 56 | 32 / 32 |
| laptop bubble #14 Road blocked Low, Unconfirmed | 738.3 / 702.2 | 708.0 / 672.0 | 140 / 100 | 64 / 32 |
| laptop panel #14 | 699.0 / 662.8 | 354.0 / 317.8 | 80 / 40 | 64 / 32 |
| phone page #14 (390) | 723.8 / 719.8 | 372.8 / 368.8 | 96 / 92 | 64 / 68 |
| Demo laptop bubble | 661.3 / 653.5 | 725.0 / 718.0 | 96 / 84 | 64 / 60 |
| Demo phone | 744.5 / 712.5 | 492.6 / 460.6 | 88 / 56 | 56 / 32 |

- Sweep of every live report (#7, #14, #15, #16), each plain and with the Being checked
  mark shown, on the panel at 1280 and 1000 and the phone page at 25 widths from 320 to
  480 (412, 414 and 428 included): 216 cases. None has Confirm lower, none has a taller
  card, and none has a new clipped reporter word. Confirm moved by -0.2 to -40px. The base
  clipped the name or handle in 24 cases and now in 10. All 10 were already clipped at
  base, all report #7 at 390px and narrower.
- The bubble pills (#14: Low at 699 to 760, Unconfirmed at 768 to 874) end before the close X
  (972). On the panel, reporter | Low Unconfirmed (226 to 401) | Flag (409 to 495) stay on one
  row for #14, #15 and #16. On the Demo laptop bubble the Demo tag wraps to a second pills
  row because the row is too narrow. It ends at 777, clear of the close X.
- Dark (WebKit): Flood badge rgb(229,169,59) with glyph rgb(11,13,16); Low badge tint with
  glyph rgb(243,244,246).
- Forced colours (Chromium 1243, light and dark): the badge has a 1px CanvasText outline and
  the glyph paints CanvasText with forced-color-adjust none (rgb(0,0,0) on white,
  rgb(255,255,255) on black).
- The phone page draws no badge (display none) in light, dark and forced colours.

## Notes

- On the phone page under about 470px, a report with a state pill puts Low, Unconfirmed and
  Flag on a row under the reporter. Before, Low and Flag sat beside the reporter and
  Unconfirmed sat under them.
  - The reporter's 44px box and Flag's 44px box overlap by about 8px of layout box, because
    both use -6px block margins. Their drawn content does not touch.
  - The base already had the same overlap with the Being checked mark (for example
    report #7 at 390 with the mark). It is not new to this change.
- The state pill keeps its global 4px top margin, so it sits 2px lower than the severity
  pill, the same as in the picture. A popup rule cannot name `.visibility-tag` (the
  TestPopupCardSurfaceAndGeometry ownership ban), so this was left as it is.
- The plan did not name the node test, web/flood_line_badge_test.mjs. It runs the real
  buildPopupCard and updatePopupCard with fake nodes.

## Gate (HEAD 65897987)

- go build ./... OK; go vet ./... OK
- node --test web/*.mjs: 2111 tests, 2111 pass, 0 fail
- go test ./web/ -count=1 under env -i: ok
- go test ./... -p 1 -count=1 -v on a fresh p9_bfl_gate2 under env -i, TZ=UTC: exit 0,
  PASS 7464 (2780 top level), FAIL 0, SKIP 3 (TestGeocodeLive, TestOfficialLive,
  TestScreeningFixture). p9_bfl_gate2 dropped. The first gate at b76885ef on p9_bfl_gate
  gave the same counts, and that database was dropped too.
- Torn down: the 9083 server is stopped, p9_bfl_look is dropped and server.log is deleted.
  No p9_bfl database is left.

## Self-Check: PASSED

The commits 14128cb1, 7febad43, b76885ef, cceb93ef and 65897987 are on glyph-flood-261201.
Both new test files exist.

## Review round 2 (2bd56cc6 tests, 25c37d25 fix)

Finding: in the full report (panel and phone page), when the state pill shows and the header
wraps, the reporter grew to the whole first row and Flag sat mid row on row two, its 44px
box 8px into the reporter's (phone 14, 15, 16, 18, 19, 20, 21; panel 20, 21).

Fix (trust.css only), while `popup-card__header--state` is on the header:

- the reporter is `flex: 1000 1 auto; max-width: calc(100% - 8rem)`;
- the pills row is `flex: 1 1 auto`.

On one row the reporter still takes the free space, so nothing moves (0.3px at most).
Wrapped, the pills row fills row two and Flag's auto margin puts it at the row end, at the
same x as on a Confirmed report. The reporter stops 8rem short of that end, which clears
the widest label (Flagged, 114.9px). The contract test pins both rules.

Not done:

- Flag is still on row two when the header wraps (phone Unconfirmed reports). Keeping it
  on row one beside the reporter while the pills row stays reporter, pills, Flag on one
  row is not possible in CSS with this DOM. It needs a JS wrap check or a DOM change.
  Open question for the owner: does the one row of pills apply on the phone?
- The title still rises 4px, not 8px, in wrapped cases (header 68 vs base 64).
- The 2px state pill offset (nit) is left as drawn in withflood.png.

Measured in WebKit on port 9087, fresh p9_bfl_fix_look (seedprofiles, 5 posted reports 17
to 21, Being checked on 20 and 21). Base, HEAD 65897987 and the fix were measured on the
same database:

- 1280 and 1680 bubble and panel, phone 375 and 390, reports 7 and 14 to 21: no overlap
  anywhere. Only wrapped cases changed against HEAD (reporter 128px narrower, Flag at the
  row end). No card taller, Confirm no lower against HEAD or base. Panel 21 is 679.2 vs
  base 679.4.
- Phone at 414, 430, 460, 480, 600 and 820 (7, 15, 17, 20): same heights as HEAD, no
  overlap, no new clip.
- Flagged (14 and 21, flagged by voter.b): no overlap and the same heights as HEAD. At
  base, phone 375 report 21 had a reporter x Flag overlap, and it is gone.

Gate at 25c37d25:

- node --test web/*.mjs: 2111 pass, 0 fail.
- go test ./... -p 1 -count=1 on a fresh p9_bfl_fix_gate under env -i, TZ=UTC: exit 0,
  22 packages ok, 7464 pass, 0 fail, 3 skip.

Both p9_bfl_fix databases are dropped and the 9087 server is stopped.

Self-check round 2: PASSED (2bd56cc6 and 25c37d25 are on glyph-flood-261201).
