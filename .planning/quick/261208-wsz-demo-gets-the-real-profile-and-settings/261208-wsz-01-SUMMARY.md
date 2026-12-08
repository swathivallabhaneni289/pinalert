---
phase: quick-261208-wsz
plan: 01
subsystem: demo
tags: [demo, profile, app-bar, person-menu, twin]
status: complete
requirements: [ROBUST-07]
commits: 2
plan_head_before: b26ce5a4e85fe86b963c31fb0c11fa0d561d12e6
plan_head_after: 5ba05a1deb3b92ec8d91c7fbec8208860a61d865
actuals:
  tokens: 0
  tasks: 1
  commits: 2
key-files:
  created:
    - internal/demo/record.go
    - internal/demo/record_test.go
    - internal/service/personprofile_compose_test.go
    - internal/api/handlers/demo_profile.go
    - internal/api/handlers/demo_profile_e2e_test.go
    - web/templates/demo_bar.html.tmpl
    - web/templates/demo_person.html.tmpl
    - web/templates/demo_people_list.html.tmpl
  modified:
    - internal/service/personprofile.go
    - internal/demo/memquerier.go
    - internal/demo/world.go
    - internal/demo/seed.go
    - internal/api/handlers/nav.go
    - internal/api/handlers/demo.go
    - web/templates/app_bar.html.tmpl
    - web/static/js/person-reports.js
---

# Phase quick-261208-wsz Plan 01: the Demo gets the real Profile Summary

The Demo now has its own profile at /demo/profile, drawn with the real own profile layout from a past record of five reports held only in the practice world's memory, with the real bars (Nearby, Official alerts, Profile) and a laptop person menu (My profile, Exit demo).

## Commits

| sha | subject |
| --- | --- |
| d207ddf5 | feat(demo): the visitor's past record, the twin's profile read and a shared profile composer |
| 5ba05a1d | feat(demo): the Demo gets the real Profile, its bars and person menu |

## What was built

- `service.ComposeProfile`, `ProfileFacts` and `OutcomeStars`: the one pure composition `PeopleService.Profile` and the Demo share. `Profile` now builds facts and calls it; its existing tests pass untouched.
- The twin (`memQuerier`) has `ProfileReportCandidates` (mirrors profile_reports.sql, with stored area names via `setAreaName`). A parity test runs it against the real SQL.
- `internal/demo/record.go`: `SeedVisitorRecord` (five reports at 9, 12, 16, 20 and 24 days, written through `SubmitChecked` and `CastVote`, never planned, never in Activity or the step line), `VisitorProfile`, the follower and following lists, and `visitorProfileOpener`, wired into the world's `CommentService`. `SeedSetup` calls `Seed` then `SeedVisitorRecord`; `Seed` is untouched.
- Handlers: `DemoProfilePage`, `DemoPeopleListPage` (followers and following), registered on the limited `pages` group. `NavView.DemoLinks` (filled only by `demoNavFor`) holds every Demo address with v= and from=. Report rows open in the report window and their addresses are Demo ones.
- Templates: `demo_bar.html.tmpl` (demo_corner, demo_account_menu with the real ids and classes, no log out form or box), `demo_person.html.tmpl`, `demo_people_list.html.tmpl`. `app_bar.html.tmpl` got an `{{else}}` branch only; every real line is byte identical. `account-menu.js` now loads on every Demo page (it was already null safe, no change needed).
- `person-reports.js` fills distance cells from `data-fixed-lat` and `data-fixed-lon` on #person-page when no position was kept, with a node test.
- Tests: `demoNewPageChecks` and `demoLinksCarryFrom` (shared helpers for plans 02 and 03), `TestDemoProfilePages`, record rows open with comments, `TestDemoProfileRecordStaysOutOfTheOtherPlaces`, `TestDemoProfilePagesMarkup`, `TestDemoPlacesWriteNothing` extended to the three pages.

## Final suite counts

Run as `env -i PATH HOME TZ=UTC DATABASE_URL=.../p11_wsz_t1 go test ./... -p 1 -count=1 -v` at 5ba05a1d (database dropped afterwards):

- Packages: 22 ok, 0 failed (rc=0).
- Top level tests: PASS 2924, FAIL 0, SKIP 3 (TestGeocodeLive, TestOfficialLive, TestScreeningFixture, the live network ones).
- Including subtests: PASS 7712, FAIL 0, SKIP 3.
- `go vet ./...`: clean.
- `node --test web/*.mjs`: tests 2278, pass 2278, fail 0.

## WebKit look

Playwright WebKit on a throwaway server (port 8799, database p11_wsz_view, torn down and dropped), at 390 and 1280 wide, light and dark. Screenshots stayed in the scratch folder.

- Bars match the real ones: laptop Nearby, Official alerts, Profile with Profile current, Post a report, theme button, person button; phone shows the bottom bar Nearby, Official alerts, Report, Profile and no person button (the real phone CSS hides it; the gear arrives in plan 02).
- The profile reads like the real own profile: D disc, demo_visitor, Demo visitor, 3.8 stars, Followers 3, Following 2, "Reliable reporter" with its sentence, member since and Singh Nagar, five Expired rows.
- Person menu (laptop) opens with My profile and Exit demo.
- Tapping a record row opens the report window; the comments area loads with no error and reads "Comments are closed" (the real rule for an ended report).
- Followers and Following lists show the three and two pretend people as non-link rows.
- Every request from the profile and list pages stayed under /demo, /static and /icons (the Nearby page loaded for the visit id adds the map hosts and a blob worker URL). No real /api/ address, no Set-Cookie, no page or console errors.

## Deviations from Plan

1. Two commits instead of one, as the run's constraints asked (record, twin and composer first; bars, pages and tests second).
2. The Followers and Following pages use `NavProfile` (marks Profile current), not `navPerson`: the real list handler uses `NavProfile` for your own lists and the plan said to follow the real handler. Titles are the real ones, Followers and Following.
3. [Rule 3] New exported `service.InitialOf`, a one line wrapper of `initialOf`, so the Demo lists draw the same letter. Not in the plan.
4. Test files amended that were not in the plan's file list, each with a dated 2026-12-09 note: `web/chrome_contract_test.go` (new pages open "demo+top"), `web/pwa_contract_test.go` (the two new pages exempt from app_head), `web/phone_markup_contract_test.go` (expands demo_corner and demo_account_menu). `appBarPlaceLabels` in `web/app_bar_contract_test.go` changed from "My activity" to "Profile" because nav.go no longer writes "My activity" at all.
5. `TestDemoAPIShapesMatchReal` amended (the plan's conditional amendment): the Demo visitor now has a reporter score where the real test reporter has none, so the score reads as a value on both sides.
6. `web/app_bar_contract_test.go` needed no DemoLinks field: its fake `searchBarNav` never renders with `Demo` true (it is false for every case), so the Demo branch is never evaluated there.
7. `DemoLinks.Settings` and `DemoLinks.Updates` are filled but point at routes that do not exist yet (plans 02 and 03). No page draws them.
8. Not done by design: no STATE, ROADMAP or docs commit (the orchestrator does that).

## Known small points

- `record_test.go` asserts at least 10 free report slots, weaker than the stated 15; the 15 holds (20 seed plus 5 record).
- After a window opens, `person-reports.js` sets the hidden "Show on map" link to `href="/"`. It is hidden, and all record rows are finished so it never shows; no Demo link leaves /demo in practice.
- The Demo page templates for the profile carry no stubs.

## Notes for the owner

- The practice report now shows the reporter tag and stars earned by the seeded past record ("Reliable reporter", 3.8 stars). Recommend keeping it: the Demo profile explains where it comes from, and a brand new practice reporter would look odd next to a profile with a record.
- Five past reports were enough for the stars, so no sixth report was added.
- Tapping a past report opens its window with the comments area empty and "Comments are closed". That is the real rule for an ended report and it loads without error. Question: do you want one or two sample comments on those past reports so the window looks fuller? Recommend no for now; it is easy to add later.

## Threat Flags

None new. The new pages add no real endpoints, no cookies and no database writes; every address stays under /demo.

## Self-Check: PASSED

- Both commits exist on quick-261208-wsz (d207ddf5, 5ba05a1d); created files exist; working tree clean outside .planning.
