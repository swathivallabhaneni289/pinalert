---
quick: 261202-sap
status: complete
completed: 2026-12-02
commits: [b0461e67, 933bdc1f, b2adfcc7, c496b31f]
---

# Quick 261202-sap: the Stars cell on every profile

Owner 2026-12-02: "the star line should be under all profiles", "i think it show their
rating also on their profile".

## What changed
- `web/templates/person.html.tmpl`: `#person-stars` is always drawn, first cell of the
  counts group. No shown value: class `person-stars--none`, name "No ratings yet.", the
  number span hidden and empty, the word "No ratings". Not a link, no tabindex.
- `web/static/css/person.css`: the none state is one column, the outlined `star.svg`
  in `--color-text-muted`, centred; forced colours paints it GrayText.
- `web/static/js/person.js`: `drawStars` never removes the cell; it switches the class,
  name, number and word between the two states (rating saved, changed, removed; the
  Back and tab catch-up go through the same `refresh()` and `draw()`).
- `internal/service/personprofile.go`: a New reporter's profile tag sentence is empty,
  so "Not rated yet." is never drawn (the cell says it). `ProfileNewSentence` removed.
  The shared trust sentence elsewhere is unchanged.

## JSON note
`tag_sentence` for a New reporter with no stars now reads "" (was "Not rated yet."),
since the route feeds the page. No field added; `stars_number`, `stars_label`,
`stars_count` keep their values (empty with no ratings).

## Tests
- New `web/person_sap_contract_test.go` (template, CSS, script).
- `web/person_test.mjs`: toggle both ways after a rating, Back catch-up both ways, a
  page without the cell builds it in the none state (harness gained `pageshow`).
- Service: New reporter has no sentence. e2e: own and other page draw No ratings, no
  "Not rated yet.", JSON tag_sentence and stars_number empty.
- Updated pins: person_contract, person_pst_contract, person_band_contract, f3c forced
  colours list.

## Docs
09-CONTEXT D-02, 09-UI-SPEC 1c, docs/TRUST-MODEL.md (two places): "Amended 2026-12-02
(owner, quick 261202-sap)".

## Look check (port 9191, scratch p9_sap_view, dropped)
Chromium and WebKit, 320, 390, 1280, light and dark: the cell is the same height as
Followers, star centred over "No ratings", muted colour, More beside the box, no
sideways scroll. At 375 it is one line; at 320 "No ratings" wraps to two lines, as "2 ratings" already does.

## Gate (env -i, TZ=UTC)
go build ok, go vet ok, node --test web/*.mjs 2180/2180, go test ./web/ ok, full go test ./... -p 1 on fresh p9_sap_gate (dropped): 22 ok, 0 FAIL, 7486 PASS, 0 test FAIL, 3 SKIP (live only: geocode, official, moderation fixture).

Red first: node and the Go contract test were seen failing before the fix; the service and e2e assertions went in with the fix.

## Deviations
- Removed the unused `ProfileNewSentence` constant.
- `justify-self: center` on the none icon, found by the probe.

## Review fixes (c496b31f)
- Stale spec lines: 09-UI-SPEC rows 3, P9-C3, the header state list and Stars note 4 carry the sap amendment. Done.
- e2e pin: `TestPersonPageCentred` requires `person-stars` first on both pages; seen failing with the cell id renamed. Done.
- tag_sentence: doc comment on `TagSentence` (empty for a New reporter), swagger regenerated. The contract change itself waits for an owner or orchestrator yes; if no, keep "Not rated yet." in the JSON and hide it in the template and `drawTag` while `stars_number` is empty.
- Word line: `.person-stars--none` keeps the number's row height. Playwright WebKit, light, 320, 390, 1280: No ratings, Followers and Following words share one top (delta 0), cell 50 = Followers 50, no sideways scroll. Dark not rechecked (row height only).
- Centring (optional): skipped. A shared min-width would widen the rated cell (item 1 says it stays as is); `minmax(0,1fr)` side tracks push More into the gutter at 390 and past the screen at 320. The 6px offset stays on other people's phone pages with No ratings.
- Remove within 24h answers 409: existing behaviour, nothing to do.

## Gate after the review fixes (env -i, TZ=UTC, fresh p9_sap_fix_gate, dropped)
go vet ok, node --test web/*.mjs 2180/2180, go test ./... -p 1: 22 ok, 0 FAIL, 7486 PASS, 0 test FAIL, 3 SKIP (live only). Look server on 9195 stopped, p9_sap_fix_look dropped.
