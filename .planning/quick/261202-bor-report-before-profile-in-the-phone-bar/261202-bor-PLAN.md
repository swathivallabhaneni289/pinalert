---
quick_id: 261202-bor
slug: report-before-profile-in-the-phone-bar
date: 2026-12-02
type: quick
must_haves:
  truths:
    - "The phone bottom bar reads Nearby, Official alerts, Report, Profile; in the Demo it reads Nearby, Official alerts, Report, My activity"
    - "The DOM order is the visual order (no CSS order rule), so Tab goes Nearby, Official alerts, Report, then the personal place"
    - "With fewer than three places Report goes last, as before"
    - "Each place keeps its item markup and aria-current marking; Report keeps its class, its address expression and data-open-report; it is never current"
    - "Four equal items and the 380px rule are unchanged; the laptop top bar is unchanged"
  artifacts:
    - path: internal/api/handlers/nav.go
      provides: "NavView.PlacesBeforeReport and NavView.PlacesAfterReport, the split of .Nav.Items around Report"
    - path: web/templates/app_bar.html.tmpl
      provides: "app_bottombar ranges the two halves around the Report link; one app_bar_item block holds the place anchor"
---

# Quick 261202-bor: Report before Profile in the phone bar

Owner 2026-12-02, on the phone: "i think on the phone you should move the report to where
profile is and keep profile to the corner".

## Task 1: split the places around Report

- `internal/api/handlers/nav.go`: two value receiver methods on NavView. `PlacesBeforeReport`
  returns every place but the last when there are three or more, else every place;
  `PlacesAfterReport` returns the rest (the last place, or none). Both return slices of
  `Items`, so Current carries through and no label is written.
- `web/templates/app_bar.html.tmpl`: a small `app_bar_item` block holds the one place anchor
  (unchanged markup). `app_bottombar` ranges `.Nav.PlacesBeforeReport`, then the unchanged
  Report link, then ranges `.Nav.PlacesAfterReport`. The top bar keeps its range over
  `.Nav.Items`.
- Go test `TestNavViewSplitsAroundReport` in `internal/api/handlers/page_test.go`: the real
  list, the Demo list with its addresses, two places, none, Current carried through.

## Task 2: amend the pins

"Amended 2026-12-02 (owner, quick 261202-bor)" on: `web/app_bar_contract_test.go` (range
count, item anchors), `web/phone_layout_contract_test.go` (bottom bar markup),
`web/view_strip_contract_test.go` (comment), `internal/api/handlers/app_bar_e2e_test.go` and
`internal/api/handlers/activity_e2e_test.go` (rendered order).

## Gate

go build, go vet, node --test web/*.mjs, the web and handlers packages, then the full suite
with -p 1 on a fresh p9_bor_gate database under env -i with TZ=UTC; database dropped after.
