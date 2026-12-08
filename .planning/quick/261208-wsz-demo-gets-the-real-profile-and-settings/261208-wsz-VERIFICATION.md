---
phase: quick-261208-wsz
verified: 2026-12-09T00:00:00Z
status: human_needed
score: 17/17 must-have groups verified in code; 0 gaps; visual look left to a human
behavior_unverified: 0
human_verification:
  - test: "Open every Demo page on a phone width and a laptop width (Profile, Followers, Following, Settings, the three lists, My activity and its parts, the bell open with and without a row)"
    expected: "Bars, gear, bell, stars box and back arrows look like the real app; tapping a back arrow keeps the practice report and the steps choice"
    why_human: "Layout and look cannot be checked by grep or in memory tests; the plans name a WebKit look as the last gate"
---

# Quick 261208-wsz Verification Report

Goal: the Demo gets the real Profile and Settings, the bars, the bell and the five part My activity, with no real /api/ call, no database write and no cookie from any Demo page.

Evidence level: code read plus these checks run by me (in memory only, no database, no server): `go test ./internal/api/handlers -run 'TestDemoSettings|TestDemoPersonMenu|TestDemoActivity|TestDemoBell|TestDemoProfile'`, `go test ./internal/demo`, `go test ./internal/service -run 'Compose|Stars'`, `go test ./web -run 'Demo|Updates|Bar|Places|Chrome|Pwa|Phone'`, and `node` on web/updates_test.mjs (110 pass), demo_steps_test.mjs (35), app_bar_back_test.mjs (8), person_reports_test.mjs (13). All passed. I did not run the full suite and did not touch any database. The database parity test in internal/demo (parity_db_test.go) needs a database and was not exercised by me.

## Observable truths

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | Bars: Nearby, Official alerts, Profile; Post a report; theme; person menu; phone bottom bar; no search | VERIFIED | `demoNavItems` is the real three; `app_bar.html.tmpl` draws `demo_corner`; page checks assert no `map-search` or `place-search` |
| 2 | /demo/profile is the practice profile, stars, 3 and 2 counts, five openable record rows, no Edit profile | VERIFIED | `DemoProfilePage`, `world.VisitorProfile` through `service.ComposeProfile`; TestDemoProfilePages asserts stars box without `person-stars--none`, counts, 5 `person-report__body--opens`, banned strings absent |
| 3 | Followers and Following lists, not links | VERIFIED | `DemoPeopleListPage`; test checks names in order and no `<a ` inside rows |
| 4 | Record only in memory, out of feed, Past, My activity, step line, 15 free slots | VERIFIED | `internal/demo/record.go`, `memquerier.go`; TestDemoProfileRecordStaysOutOfTheOtherPlaces passes |
| 5 | Settings real sections in order, Exit demo only in Account, Low data view row absent | VERIFIED | TestDemoSettingsPages and TestDemoSettingsMatchesRealSettings (renders the real settings.html.tmpl and compares) |
| 6 | Switch and select on screen only | VERIFIED | Template has no form, no action, no settings script; banned script list enforced in `demoNewPageChecks` |
| 7 | People and reports rows open three empty Demo lists, words from `settingsListKinds`, back to Demo Settings | VERIFIED | `DemoSettingsListPage` reads `settingsListKinds`; drift test checks titles and empty words; back is `DemoLinks.Settings` |
| 8 | Gear and menu Settings item open Demo Settings; menu reads My profile, Settings, Exit demo | VERIFIED | `demo_bar.html.tmpl` lines 20, 33, 37, 41; TestDemoPersonMenuMatchesReal |
| 9 | My activity back arrows match real `activityBackHref` | VERIFIED | `demo_activity.go` mirrors it: back=list goes to the list, Updates goes to Nearby, others to Settings; TestDemoActivityBackArrows passes |
| 10 | Bell on every Demo page, same markup as the real bell | VERIFIED | `app_bar.html.tmpl` has two Demo only branches; every page check asserts `bell-trigger`, `data-report-href="/demo?v=`, updates.js, Demo `data-api-base` |
| 11 | Bell row after neighbours confirm, read, remove, Clear all in memory; fresh bell empty | VERIFIED | `internal/demo/updates.go`, `demo_updates.go`, TestDemoBellFreshVisitIsEmpty and TestDemoBellRowAfterTheNeighboursConfirm pass |
| 12 | See all updates opens Demo Updates screen, back to Demo Nearby | VERIFIED | `DemoLinks.Updates`; back rule above |
| 13 | My activity has five parts in order, /demo/activity still valid | VERIFIED | `fillUpdatesPart` plus `activityShownParts` over `view.Parts`; TestDemoActivityPartsMatchReal |
| 14 | No Demo page or script calls a real /api/ address, sets a cookie or writes the database | VERIFIED | See below |
| 15 | Real pages still use /api/updates | VERIFIED | `LIST_URL`, `READ_URL`, `DISMISS_URL`, `CLEAR_URL` keep the `/api/updates...` defaults in updates.js; they are replaced only when `data-demo="1"` is on the page; updates_test.mjs 110 pass |
| 16 | Drift guards compare against real source | VERIFIED | The four guards in demo_drift_test.go render the real settings template, real bell and real activity specs, not copies |
| 17 | Phone back arrow on Demo pages follows its own link (2e7aae8a) | VERIFIED | `app-bar.js` `inDemo()` returns early in `onBack`; real pages have no `data-demo` so history back is unchanged; app_bar_back_test.mjs passes |

## Targeted checks asked for

- Real /api/ from Demo templates or scripts: the only `/api/` text in the Demo templates is a comment in demo_person.html.tmpl. Every Demo page carries `data-demo="1"` and a `/demo/api/v/{visit}` base. updates.js, comments.js, app.js and ended-nearby.js build addresses from that base and fail closed (updates.js returns without starting anything when the base or report prefix fails its closed pattern; comments.js `apiBase()` returns null on a Demo page without a safe base). Settings loads only reader.js, account-menu.js, app-bar.js, updates.js, demo.js and api-base.js; none has a real address. Page level test `demoNewPageChecks` rejects any `/api/` not under `/demo` and the banned push, install, settings, person and position scripts. Review box rows and follower rows are drawn plain on a Demo page (`plainOnly`), so no `/api/reports/{id}/review-ask` request and no `/u/` link.
- v= on links: every Demo link is built by `demoPlaceHref` or `demoLinksFor` with the validated visit (Nearby, Profile, Settings, Activity, Updates, ReportPrefix), by `listHref` plus the part and `back=list`, or by `DemoLinks` for each back arrow (profile lists, settings lists, My activity). Exit demo is the one deliberate exception. The shared test helper only requires the `/demo` prefix and from carry, not v= on every link, so this rests on code reading, not on a test (see warning 2).
- Cookies and database: no `SetCookie` or database type in demo_profile.go, demo_settings.go, demo_updates.go or demo_activity.go; `demoNewPageChecks` asserts no `Set-Cookie`; TestDemoPackageHasNoDatabase passes.
- Dashes in the diff `b26ce5a4..HEAD`: zero em dash and zero en dash in added lines and in the five commit messages.
- Hiring, portfolio, recruiter, job application wording in added lines and commit messages: none.
- Python: no .py file added and no Python mentioned in the added lines.
- The shared composer: `PeopleService.Profile` now calls `ComposeProfile`; the extraction keeps the same fields and the same star rules.

## Warnings (not blockers)

1. Show on map in the Demo report window never appears for a live practice report on the Demo profile. `person-reports.js` accepts only `/^\/\?report=\d+$/`, and Demo rows carry a `/demo?v=...&report=N` address, so the link stays hidden and fails closed (its href is set to the real `/`, hidden). This is disclosed in 261208-wsz-01-SUMMARY.md and the five seeded rows are finished so they never show it. Practical effect: a feature gap only, not a leak.
2. v= on every link is not pinned by a test. `demoNewPageChecks` accepts any `/demo` prefix. A future link written as a bare `/demo/profile` would pass the tests but would start a fresh world and lose the practice report. Consider a test that every non Exit Demo anchor carries `v=`.
3. internal/demo `parity_db_test.go` was not exercised here (needs a database); the orchestrator's own gate should run it.
4. The SUMMARY and PLAN files in the task directory are untracked in git (the orchestrator commits them).

## Gaps

None. Status is human_needed only because the plans end with a visual WebKit look and the owner judges layout by looking at the finished build.
