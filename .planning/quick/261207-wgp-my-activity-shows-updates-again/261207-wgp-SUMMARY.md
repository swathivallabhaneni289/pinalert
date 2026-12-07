---
phase: quick-261207-wgp
plan: 01
subsystem: my-activity
tags: [activity, updates, profile, laptop-stack, back-arrow]
status: complete
requires: [quick-261117-vuf, quick-261207-td2]
provides: ["Updates as the first part of My activity (phone list row, laptop stack part)", "from=activity back arrow to My activity"]
affects: [internal/api/handlers/activity.go, internal/api/handlers/auth.go, internal/api/handlers/demo_activity.go, web/templates/profile.html.tmpl, web/static/css/updates.css]
key-files:
  modified:
    - internal/api/handlers/activity.go
    - internal/api/handlers/auth.go
    - internal/api/handlers/demo_activity.go
    - web/templates/profile.html.tmpl
    - web/static/css/updates.css
    - internal/api/handlers/activity_page_test.go
    - internal/api/handlers/activity_e2e_test.go
    - internal/api/handlers/app_bar_e2e_test.go
    - web/updates_contract_test.go
    - web/updates_test.mjs
decisions:
  - "activityShownParts returns every part (Updates first) except on the Updates screen, which stays alone"
  - "The list's Updates row opens part=updates&from=activity; activityBackHref compares the raw from value with the constant, never writes it"
  - "The Demo skips the Updates part with its own filter and keeps its three parts"
metrics:
  tasks: 2
  completed: 2026-12-07
actuals:
  tokens: 0
  tasks: 2
  commits: 2
plan_head_before: daef6d0a7000aa1d036d59927821b888c718646e
plan_head_after: 649d1efddb7edf39aa00212aee2ed5658d8f9524
---

# Phase quick-261207-wgp Plan 01: My activity shows Updates again Summary

Updates is the first row of the phone My activity list and the first part of the laptop stack again (owner, 2026-12-07: "just add the updates to my activity now"), with the bell's Updates screen unchanged and a from=activity address whose back arrow goes to My activity.

## What changed

- activity.go: `activityShownParts` returns every part in order (Updates first) on the list and the Confirmed, Disputed and Ended screens, and Updates alone on its own screen. New constants `activityFromParam`, `activityFromList`, `activityListHref`, and the pure helper `activityBackHref(part, rawFrom)`. The Updates part's Href is `/profile?part=updates&from=activity`.
- auth.go (Profile): the Updates read and `fillUpdatesPart` run on every screen; the part screen back arrow comes from `activityBackHref`; the list keeps Settings.
- demo_activity.go: the Demo no longer calls `activityShownParts`; it skips the Updates part in its Href loop and keeps Confirmed, Disputed and Ended. demo_e2e_test.go and demo_contract_test.go pass unedited.
- profile.html.tmpl: the pre vuf hub row count or `{N} new` tag is back, inside the unchanged `ne .CurrentPart "updates"` guard.
- updates.css (laptop media block): the absolute Clear all rule is scoped to `main.profile-page[data-part="updates"]`; on the stack the Updates part head is a two column grid with Clear all beside the title and the line on row 2.
- updates.js, app-bar.js, the bell, Settings, the Demo template, routes, services and migrations are untouched.

## Tests

- Task 1 commit 954ab659, Task 2 commit 649d1efd.
- New: `TestActivityBackHref` (10 rows), `TestUpdatesStackClearAll`, five `wgp:` node tests (x, Clear all, successful Clear on the stack; read mark once on the stack; no mark on a phone Confirmed screen).
- Amended with dated notes: `TestActivityPartsInOrder`, `TestActivityShownParts`, `TestActivityPartsRenderFromTheAddress`, `TestActivityUpdatesPartRenders`, `TestAppBarCurrentItem` (one added row), `TestUpdatesPartMarkup` (hub tag pin), and `TestProfileWithoutReportsRendersNoRecord` (found by the whole package run, sorting rule a: it pinned the Updates empty words out of the list and two visible empty states; now Updates words present and three visible empty states, the Posted words stay gone).
- Final gate on p11_wgp_exec: `go build ./...`, `go vet ./...`, `go test ./... -p 1 -count=1 -v` exit 0, 0 `--- FAIL`, 7596 PASS lines. Only SKIPs are the three live or fixture tests (TestGeocodeLive, TestOfficialLive, TestScreeningFixture), not DATABASE_URL skips. `node --test web/*.mjs`: 2274 pass, 0 fail. The handlers package alone: 176 s.
- The database p11_wgp_exec was created and dropped. pinalert_test was never used. No server was started.

## Deviations from Plan

None in behaviour. The one extra test amendment (`TestProfileWithoutReportsRendersNoRecord`) is the plan's sorting rule (a), as above. The updates.js file needed no change: the new node tests passed first time.

`gofmt -l` lists `place_test.go` and `places_e2e_test.go` in the handlers package; both are untouched by this plan and were already unformatted at the base (not fixed, out of scope).

## For the owner's viewing

No live layout was measured in this task. Look at:
- the phone My activity list: Updates first, with its bell tile, summary line and count or red `{N} new`;
- the laptop My activity stack: the Updates part first, its rows with the x on each, and Clear all on the same line as the Updates title;
- the Updates screen from the bell (back arrow to Nearby) and from the list row (back arrow to My activity).

## Known Stubs

None.

## Self-Check: PASSED

Both commits exist on the branch (954ab659, 649d1efd); every file listed above was changed and committed.
