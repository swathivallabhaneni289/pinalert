---
quick: 261202-pmr
type: quick
autonomous: true
files_modified:
  - web/templates/person.html.tmpl
  - web/static/css/person.css
  - web/static/js/person.js
  - web/static/icons/user-minus.svg
  - web/person_more_sheet_test.mjs
  - web/person_contract_test.go
  - web/person_band_contract_test.go
  - web/f3c_forced_colours_contract_test.go
  - web/review34_part3_contract_test.go
  - web/layout_rules_contract_test.go
  - web/css_contract_test.go
---

# Quick 261202-pmr: the profile More as a small icon menu

Owner 2026-12-02, on another person's profile: "i dont like how more is set up. its
looking very stacked can you do something which makes it look simple with no too much
text".

## Goal

More becomes a small outlined ellipsis button on the Follow and bell row. Its items are an
icon and one word. The laptop shows a small popover under the button. A phone shows a
bottom sheet. Nothing else on the profile moves.

## Tasks

1. Tests first (they fail on the current code)
   - New `web/person_more_sheet_test.mjs`, run against the real person.js:
     - phone width: opening moves the menu to body level as a sheet, shows the dim layer
       and Cancel, and locks page scroll. Escape, Cancel, a tap on the dim layer and Tab
       each close it, unlock, put the menu back and focus More. Crossing 900px closes it.
     - laptop width (and no matchMedia): no sheet, Cancel stays hidden, and the arrows
       skip it.
   - Go contract pins amended, each with "Amended 2026-12-02 (owner, quick 261202-pmr)":
     - the icon only button: aria-label More, a title, the ellipsis glyph, no chevron
     - Remove shown as one word, with the name kept as Remove follower
     - menu min-width
     - the forced colours glyph rule
     - the 44px target list
     - the icon register (user-minus.svg)

2. Build
   - Template: the button gets `aria-label="More"`, `title="More"` and one ellipsis
     glyph span. A `.person-more-wrap` anchors the popover to the button. Cancel is
     drawn hidden. Remove reads `Remove<span class="visually-hidden"> follower</span>`.
     Ids and menu roles do not change.
   - CSS:
     - the button has the bell's look (44px on phone, 32px on laptop with a 44px hit area)
     - the popover: right aligned under the button, 160px, the menu shadow
     - item icons drawn as `::before` masks: bell-off or bell, user-minus, ban
     - Block in the critical colour
     - the sheet: fixed, full width, sitting above the bottom bar, 56px rows, dim layer,
       no animation, `.app-content` scroll lock
     - forced colours rules
   - JS: phone mode is `!matchMedia('(min-width: 900px)').matches`. A missing matchMedia
     counts as laptop. In phone mode the menu and the dim layer move to body while open.
     Laptop behaviour stays as it is.
   - Icon: user-minus.svg (lucide-static 1.41.0, ISC), in the same form as user.svg.

3. Gate (on a fresh p9_pmr_gate database, under env -i)
   - go build, go vet
   - node --test web/*.mjs
   - go test ./web/
   - full go test -p 1
   - a look on scratch port 9133: laptop in Safari, phone in the iPhone simulator

## Out of scope

The confirm boxes, Mute behaviour, every other part of the profile.
