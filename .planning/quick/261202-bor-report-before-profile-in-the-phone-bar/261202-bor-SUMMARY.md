---
quick_id: 261202-bor
slug: report-before-profile-in-the-phone-bar
date: 2026-12-02
status: complete
plan_head_before: fee87fc2
commits: 2
key-files:
  modified:
    - internal/api/handlers/nav.go
    - web/templates/app_bar.html.tmpl
    - internal/api/handlers/page_test.go
    - internal/api/handlers/app_bar_e2e_test.go
    - internal/api/handlers/activity_e2e_test.go
    - web/app_bar_contract_test.go
    - web/phone_layout_contract_test.go
    - web/phone_markup_contract_test.go
    - web/view_strip_contract_test.go
---

# Quick 261202-bor: Report before Profile in the phone bar Summary

The phone bottom bar now reads Nearby, Official alerts, Report, Profile (Demo: Nearby,
Official alerts, Report, My activity), with the personal place in the corner and the DOM
order equal to the visual order.

## What changed

- `nav.go`: `NavView.PlacesBeforeReport` and `NavView.PlacesAfterReport` split `Items`
  around Report. With three or more places the last one goes after Report; with fewer,
  Report goes last as before. Both are slices of `Items`, so Current and the Demo
  addresses carry through and no word is written in Go outside `mainNavItems`.
- `app_bar.html.tmpl`: `app_bottombar` ranges the places before Report, then the
  unchanged Report link (same class, address expression and data-open-report), then the
  places after it. The place anchor (unchanged markup, aria-current from the list) moved
  into one `app_bar_item` block that both halves call. The laptop top bar is unchanged.
  No CSS changed: four equal items and the 380px rule stay as they were.

## Tests

- New `TestNavViewSplitsAroundReport` (page_test.go): the real bar on Profile and on
  Nearby, the Demo bar on My activity with its addresses, two places, none, four places.
- Amended with "Amended 2026-12-02 (owner, quick 261202-bor)": app_bar_contract_test.go
  (range counts, item anchors, the app_bar_item calls, no `order` on a bar rule),
  phone_layout_contract_test.go (before, Report, after in DOM order; aria-current in the
  item block), phone_markup_contract_test.go (expands the app_bar_item call),
  view_strip_contract_test.go (comment), app_bar_e2e_test.go and activity_e2e_test.go
  (rendered order: Report third, Profile last).

## Deviations

- phone_markup_contract_test.go was not in the named list; its template expander had to
  learn the new app_bar_item call, so it carries the same amendment line.

## Gate

- go build ./... and go vet ./...: clean
- node --test web/*.mjs: 2113 pass, 0 fail, 0 skipped
- go test ./web/ ./internal/api/handlers/ under env -i, TZ=UTC, fresh p9_bor_gate: 2112 pass,
  0 fail, 0 skip
- go test ./... -p 1 -count=1 under env -i, TZ=UTC, freshly recreated p9_bor_gate: exit 0,
  7467 pass, 0 fail, 3 skip (TestGeocodeLive, TestOfficialLive, TestScreeningFixture, the
  usual live or fixture ones)
- p9_bor_gate dropped after; no server was started

## Commits

- 4a3d903a fix(quick-261202-bor): plan, Report before Profile in the phone bar
- e3ec7b43 fix(quick-261202-bor): the phone bar puts Report before Profile

## Self-Check: PASSED
