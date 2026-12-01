---
quick_id: 261201-bfl
slug: the-big-category-icon-moves-to-the-flood-line
date: 2026-12-01
type: quick
base: 368797e6
autonomous: true
files_modified:
  - web/static/js/map.js
  - web/static/css/trust.css
  - web/static/css/phone.css
  - web/popup_contract_test.go
  - web/trust_topzone_contract_test.go
  - web/trust_facts_contract_test.go
  - web/layout_rules_contract_test.go
  - web/comments_side_contract_test.go
  - web/flood_line_badge_contract_test.go
must_haves:
  truths:
    - "The round category badge (32px, severity tint, aria-hidden) is the first child of the meta line, in place of the small meta glyph; the small glyph is gone"
    - "The badge is centred on the first meta line and takes only that line's height (negative block margins), so the Written, shelter and privacy lines stay readable under the first line"
    - "updatePopupCard writes the badge glyph class on every refresh; the tint follows the card's severity class as before"
    - "The severity pill, the state pill, the Being checked mark and the Demo tag share one pills row, in that order, wrapping only when narrow; no popup stateline is built"
    - "The header's bottom margin is var(--space-sm), so the title sits 8px higher on every surface"
    - "The reporter line, the close X and the small Flag do not move; nothing overlaps Flag or the close X"
    - "Confirm sits no lower and the card is no taller than at base on the bubble, the panel, the phone page and the Demo"
    - "The phone page keeps not drawing the badge (its hide rule now names the meta line)"
---

# Quick 261201-bfl: the big category icon moves to the Flood line

## Why

Owner, 2026-12-01, picking B from pictures of the live laptop bubble: "b and keep the text
like the picture, keep it a little up". B puts the big round icon at the start of the
"Flood · 5 hours ago" line and the severity and state pills on one row.

## The change

1. map.js buildPopupCard: the badge (`icon-badge icon-badge--sm`, aria-hidden) is built
   into the meta line as its first child; the meta glyph is not built. The state pill joins
   the pills row right after the severity pill (a space text node between), then the Being
   checked mark and the Demo tag. No `popup-card__stateline` is built. updatePopupCard drops
   the meta glyph line and keeps writing the badge glyph.
2. trust.css: the header's bottom margin becomes `var(--space-sm)`. The meta line's badge
   gets negative block margins of half the line height minus 32px, so it is centred on the
   first line and the meta keeps a one line height. The dead `.popup-card__meta .icon-glyph`
   rule goes.
3. phone.css: the phone hide rule names `.popup-card__meta > .icon-badge` (the phone picture
   never drew the badge); the dead meta glyph part goes.
4. Amend the pins with "Amended 2026-12-01 (owner, quick 261201-bfl)".

## Tests first

- web/flood_line_badge_contract_test.go: buildPopupCard puts the badge in the meta, builds
  no meta glyph and no stateline, puts the tag after the severity; updatePopupCard writes
  card.glyph and has no metaGlyph; the trust.css and phone.css rules.
- The existing pins that name the old places are amended.

## Gate

go build, go vet, node --test web/*.mjs, go test ./web/ under env -i, then go test ./...
-p 1 -count=1 on a fresh p9_bfl_gate under env -i with TZ=UTC, with counts. Live look in
WebKit on port 9083 (fresh p9_bfl_look, seedprofiles seed, voter.b): card height, title
offset and Confirm top before and after on the bubble, the panel, the phone page and the
Demo, a phone width sweep from 320 to 390, dark and forced colours.
