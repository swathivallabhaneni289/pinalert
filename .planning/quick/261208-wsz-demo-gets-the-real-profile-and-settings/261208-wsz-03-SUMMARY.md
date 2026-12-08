---
phase: quick-261208-wsz
plan: 03
subsystem: demo
tags: [demo, bell, updates, my-activity, drift-guard]
status: complete
requirements: [ROBUST-07]
commits: 1
plan_head_before: 843c9641e1cadaad69b11859d841095e8427efef
plan_head_after: cf95b5751f0d7dfb2bc6deb9d395dab876c80466
actuals:
  tokens: 20225
  tasks: 1
  commits: 1
key-files:
  created:
    - internal/demo/updates.go
    - internal/demo/updates_test.go
    - internal/api/handlers/demo_updates.go
    - internal/api/handlers/demo_updates_e2e_test.go
  modified:
    - internal/demo/world.go
    - internal/api/handlers/demo.go
    - internal/api/handlers/demo_activity.go
    - internal/api/handlers/nav.go
    - internal/api/handlers/demo_drift_test.go
    - internal/api/handlers/demo_e2e_test.go
    - internal/api/handlers/demo_page_e2e_test.go
    - internal/api/handlers/demo_profile_e2e_test.go
    - internal/api/handlers/demo_settings_e2e_test.go
    - web/static/js/updates.js
    - web/static/js/demo.js
    - web/templates/app_bar.html.tmpl
    - web/templates/demo.html.tmpl
    - web/templates/demo_alerts.html.tmpl
    - web/templates/demo_activity.html.tmpl
    - web/templates/demo_person.html.tmpl
    - web/templates/demo_people_list.html.tmpl
    - web/templates/demo_settings.html.tmpl
    - web/templates/demo_settings_list.html.tmpl
    - web/updates_test.mjs
    - web/demo_steps_test.mjs
    - web/updates_contract_test.go
    - web/demo_contract_test.go
    - web/demo_steps_contract_test.go
    - web/places_contract_test.go
---

# Phase quick-261208-wsz Plan 03: the practice bell and the five-part My activity

The Demo now draws the real bell on every Demo page, fed by one in-memory row per practice report once the pretend neighbours confirm it, and its My activity lists the real five parts (Updates, Confirmed, Disputed, Marked resolved, Ended).

## Commits

| sha | subject |
| --- | --- |
| cf95b575 | feat(demo): the Demo gets the practice bell and the five-part My activity |

## What was built

- `internal/demo/updates.go`: the world's bell rows. One `reached_live` row per report, added in `ApplyDue` when the neighbours' votes reach the threshold, so the seeded record reports make none and a fresh bell is empty. Words come from `service.EventLine`, `service.UpdateTrustLine` and `service.ReportFirstLine`. Read, dismiss and clear use the real validation errors (`up_to`, `id`, `created_at`). Rows about ended reports leave, rows older than `service.UpdatesRetention` leave.
- `internal/api/handlers/demo_updates.go` and `demo.go`: GET `/demo/api/v/{visit}/updates` and POST `.../updates/read|dismiss|clear` (POSTs behind the visit limiter). Nothing is written to the database, no cookie is set.
- `updates.js`: on a Demo page the four addresses come from the page's `data-api-base` and a row opens under the bell's `data-report-href`, each checked against a closed pattern; either check failing starts nothing. The real defaults stay as the four `/api/updates...` literals.
- `app_bar.html.tmpl`: the bell is drawn on Demo bars. `demo.js` asks the bell to refresh once when the report becomes confirmed.
- `demo_activity.html.tmpl` and `demo_activity.go`: the Updates part and its hub row with the red new tag. A row opens its practice report in the Demo.
- All seven Demo templates load `updates.css` and `updates.js` in the real pages' order.
- Tests: six world tests, five handler end-to-end tests (`demo_updates_e2e_test.go`), two drift guards (`TestDemoActivityPartsMatchReal`, `TestDemoBellIsTheRealBell`), `TestUpdatesDemoSeam`, four node tests in `updates_test.mjs` and three in `demo_steps_test.mjs`. Both drift guards were shown to fail (mutating the bell title and cutting a part), then reverted.

## Real bell unchanged

The `/api/updates` literal appears once in updates.js, `data-poll-interval-ms="30000"` once in `app_bar.html.tmpl`, and a node test runs updates.js on a non-Demo page and checks it still calls `/api/updates`, `/api/updates/read|dismiss|clear` and opens rows at `/?report=`. `TestDemoBellIsTheRealBell` compares the real and Demo bell markup byte for byte except the two Demo-only values.

## Final gate (fresh disposable database p11_wsz_gate, dropped afterwards)

- `env -i ... go test ./... -p 1 -count=1 -v`: exit 0, 22 packages ok, 0 failed. Test lines: PASS 7733, FAIL 0, SKIP 3.
- `go vet ./...`: clean.
- `node --test web/*.mjs`: tests 2285, pass 2285, fail 0.

## WebKit look (port 8799, database p11_wsz_view, both removed afterwards; 390 and 1280 wide, light and dark)

- The bell is in the real place (before the gear or theme button and the person menu) on all 15 Demo pages checked (Nearby, Official alerts, Profile, Followers, Following, Settings and its three lists, My activity list and all five parts).
- A fresh visit's bell shows the empty line. After posting a practice report the count shows 1 about 7 seconds later; the row reads "Now confirmed", the report line, "Flood · Low", "Confirmed by 2 people at different spots.", "just now".
- The row opens the practice report in the Demo (`/demo?...&report=26`). See all updates opens the Demo Updates screen; the row's X empties it; Clear all through the confirm box empties the bell (checked in all four combinations).
- Requests: only `/demo/...` and `/static/...`; no `/api/` request, no Set-Cookie, no page errors, no link leaves the Demo except Exit demo. POSTs seen: reports and the three updates routes, all under `/demo/api/v/VISIT/`. Manifest, notify.js and sw.js were requested only from `/login` after pressing Exit demo, which is the real sign in page.
- My activity: five rows in order, Updates first. Updates opened from the list returns to the list (href), the bell's See all updates returns to Nearby (href).
- Hide steps stays hidden through bell, Updates and row links (steps=off carried on every navigation).
- Screenshots are in the scratchpad folder exec-03, not in the repo.

## Deviations from Plan

**1. [Rule 1 - Bug] box rows on Demo pages.** The first node demo test showed a row with an empty box id falling through to a generic report link. Added `carriesBox` and made such a row get no address.

**2. [Rule 3 - Blocking] extra tests amended.** The pinned old Demo shape also lived in `demo_profile_e2e_test.go` (`demoNewPageChecks` now requires the bell), `demo_settings_e2e_test.go`, `demo_steps_contract_test.go` and `nav.go` comments. All carry dated 2026-12-09 amendments; none deleted.

**3. Trailer.** The plan and the caller named `Co-Authored-By: Claude Opus 5.5`; the harness for this run named `Claude Sonnet 5.5` as the model that wrote the commit, so the commit carries the Sonnet trailer (one line, no other trailer). Plans 01 and 02 carry the Opus line. The caller can reword if wanted; nothing is pushed.

**4. app_bar mod-back whitespace.** The moderator back link line is now one line, which changes whitespace on real pages only (no markup or words changed).

**5. Honest note.** One `python3 --version` was run by accident early on (output discarded); no Python was used for any work.

## Open findings for the owner

1. **Phone back arrow loses the practice visit (existing behaviour, not changed).** `app-bar.js` goes back with `history.back()`, and `demo.js` has already stripped `v=` from the earlier page's address, so going back lands on an address with no visit and starts a new Demo world. Seen in WebKit at 390 and 1280 (Updates back to Nearby, Settings list back, My activity part back): the practice report and its bell row are gone after Back. The links' own hrefs are right. Suggested fix, not done because it was not asked: in `app-bar.js`, skip `history.back()` when the main carries `data-demo="1"` so the href with the visit is followed. Plans 01 and 02 pages have the same behaviour.
2. **Plan's named note, recommend keep:** the real bell has no row per neighbour, so the Demo shows the one "Now confirmed" row whose trust line gives the count.

## Known Stubs

None.

## Threat Flags

None. New routes are Demo-only, read the in-memory world and write nothing.

## Self-Check: PASSED

Created files exist, commit cf95b575 is in HEAD, no files left untracked except this planning folder, test databases p11_wsz_t3, p11_wsz_view and p11_wsz_gate dropped, server stopped, server.log deleted.
