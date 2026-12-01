---
quick_id: 261201-ltv
slug: the-pin-card-puts-the-reporter-beside-th
date: 2026-12-01
type: quick
base: 9a946c50
autonomous: true
files_modified:
  - web/static/js/trust.js
  - web/static/js/map.js
  - web/static/css/trust.css
  - web/static/css/phone.css
  - web/layout_rules_contract_test.go
  - web/category_pill_test.mjs
  - web/category_pill_contract_test.go
must_haves:
  truths:
    - "The report card header (laptop bubble, laptop full report panel, phone report page, Demo) draws no round category badge; the severity pill carries the category icon first, then the severity word"
    - "The icon is the same category glyph, 16px, painted in currentColor, aria-hidden; the pill's text is the category word, a comma, then the severity word (for example Flood, Medium), the category part visually hidden"
    - "The pill keeps today's severity tint on each surface; the dot is not drawn beside the icon"
    - "A poll rewrites the same three nodes inside the pill, never builds new ones"
    - "The state pill, the Being checked mark, the Demo tag, the small Flag button, the close X and the reporter line stay where they are; the meta line keeps its own category icon"
    - "Confirm and Dispute sit no lower on any surface and the card is no taller (the header row keeps its 32px floor)"
    - "Forced colours: the icon paints CanvasText (main.css .icon-glyph and the popup glyph rule) and the pill keeps its 1px CanvasText border"
  artifacts:
    - path: web/static/js/trust.js
      provides: "addCategoryIcon(label), exported; updateSeverityLabel writes the icon, the hidden category words and the severity word when the label has them"
    - path: web/static/js/map.js
      provides: "buildPopupCard builds the pill with PinalertTrust.addCategoryIcon(PinalertTrust.createSeverityLabel()) and no icon-badge; updatePopupCard has no card.glyph"
    - path: web/static/css/trust.css
      provides: ".severity-label.severity-label--icon::before content none; .popup-card__sev-icon 16px"
    - path: web/static/css/phone.css
      provides: "the dead .popup-card__pills > .icon-badge hide part and the Critical dot of the detail pane are gone"
---

# Quick 261201-ltv: one pill for the category and the severity

## Why

Owner, 2026-12-01, looking at the laptop pin card: "that symbol looks stacked can we do
something about it", then "im talking about the yellow water drop and medium". The header
shows a 32px round tinted category badge and, beside it, the severity pill: two badges that
read as stacked.

## The change

1. trust.js: `addCategoryIcon(label)` gives a severity label three children: the icon span
   (aria-hidden), a visually hidden span for the category words, and the word span. It keeps
   them on the label. `updateSeverityLabel(label, report)` keeps its plain path for every
   other caller (feed, low, queue) and, when the label has the parts, writes the icon class
   through `Pinalert.iconClass` plus `popup-card__sev-icon`, the hidden "Flood, " and the
   word, and adds `severity-label--icon`. An unknown severity still shows the icon and the
   category word, with no level class.
2. map.js buildPopupCard: the icon-badge and its glyph are removed from the pills row; the
   pill is `PinalertTrust.addCategoryIcon(PinalertTrust.createSeverityLabel())`.
   updatePopupCard drops the `card.glyph` line (the meta glyph stays).
3. trust.css: the dot is not drawn on an icon pill (pseudo only head); the icon is 16px,
   flex none, no display rule. The popup heads keep the A-rule ban on `.severity-label`.
4. phone.css: the detail pane hid the badge; that part is gone with the badge, and its
   sizeOnlyNamed entry with it. The detail pane's Critical dot rule is removed, because every
   detail pane severity label is now an icon pill (it would beat the content none rule).
5. Amend the pins that name the badge with "Amended 2026-12-01 (owner, quick 261201-ltv)".

## Tests first

- web/category_pill_test.mjs runs the real app.js and trust.js: the icon class, the hidden
  words, the word, the class list, the text "Flood, Medium", the same nodes after a poll, an
  unknown category as Other, an unknown severity, a plain label unchanged.
- web/category_pill_contract_test.go: map.js builds no icon-badge in buildPopupCard and calls
  addCategoryIcon; updatePopupCard has no card.glyph; the trust.css rules; phone.css has
  neither removed rule.

## Gate

go build, go vet, node --test web/*.mjs, go test ./web/ under env -i, then the full
go test ./... -p 1 -count=1 on a fresh p9_ltv_gate under env -i, with counts. Live look in
WebKit on port 9073 with a fresh p9_ltv_* database and the seedprofiles seed: header row
height and Confirm top before and after on the bubble, the full report panel, the phone page
and the Demo.
