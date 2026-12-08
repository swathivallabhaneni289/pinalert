---
phase: quick-261208-wsz
plan: 02
subsystem: demo
tags: [demo, settings, drift-guard, person-menu, gear]
status: complete
requirements: [ROBUST-07]
commits: 1
plan_head_before: 5ba05a1deb3b92ec8d91c7fbec8208860a61d865
plan_head_after: 843c9641e1cadaad69b11859d841095e8427efef
actuals:
  tokens: 0
  tasks: 1
  commits: 1
key-files:
  created:
    - internal/api/handlers/demo_settings.go
    - internal/api/handlers/demo_settings_e2e_test.go
    - internal/api/handlers/demo_drift_test.go
    - web/templates/demo_settings.html.tmpl
    - web/templates/demo_settings_list.html.tmpl
  modified:
    - internal/api/handlers/demo.go
    - internal/api/handlers/demo_activity.go
    - internal/api/handlers/demo_e2e_test.go
    - internal/api/handlers/demo_page_e2e_test.go
    - web/templates/demo_bar.html.tmpl
    - web/demo_contract_test.go
    - web/chrome_contract_test.go
    - web/pwa_contract_test.go
    - web/reader_contract_test.go
    - web/moderate_contract_test.go
---

# Phase quick-261208-wsz Plan 02: the Demo gets the real Settings

The Demo now has its own Settings at /demo/settings with its three empty People and reports lists, the phone gear and the person menu's Settings item to open it, My activity back arrows that follow the real rule, and drift guards that fail when the real Settings or the real person menu change.

## Commits

| sha | subject |
| --- | --- |
| 843c9641 | feat(demo): the Demo gets the real Settings and its lists |

## What was built

- `DemoSettingsPage` and `DemoSettingsListPage` (internal/api/handlers/demo_settings.go), registered on the limited `pages` group: `/settings`, `/settings/muted-reports`, `/settings/muted-people`, `/settings/blocked`. The list words come from `settingsListKinds`; an unknown kind panics at route set up, as the real page does. The Settings back arrow goes to Demo Nearby (the real one goes to "/"), a list's back goes to the Demo Settings.
- `demo_settings.html.tmpl`: the five non moderator sections of the real page in the real order with the real ids, classes, titles, lines and labels. Account holds one row, Exit demo (the real Log out row's classes, an `a` element to /welcome or /login). Notifications holds the switch (off) and the distance select (5 km), with no script. People and reports show 0 and open the Demo lists. Disclaimer and Policy are `button` elements with `data-open-reader`. The legal text is the real reader dialog. Scripts: api-base, account-menu, app-bar, reader, demo (plus theme.js in the head). No account id, no push key, no app head.
- `demo_settings_list.html.tmpl`: the real list shell with the empty state shown, no list script, no Remove all.
- `demo_bar.html.tmpl`: `demo_corner` gains the gear (real line, Demo address, under the same ShowGear condition, so the Settings screens hide it as the real ones do); the person menu reads My profile, Settings, Exit demo.
- `demo_activity.go`: `demoBackParam`/`demoBackList`; parts open with `&back=list`; the phone title on the list is "My activity"; back rule: back=list goes to the list, the list and every other part go to the Demo Settings, a part Updates (dead until plan 03) goes to Demo Nearby. The value is compared exactly and never echoed.
- Drift guards (`demo_drift_test.go`, package handlers): `TestDemoSettingsMatchesRealSettings` renders the real `settings.html.tmpl` through `ParsePageTemplate` with a plain `settingsViewModel` and compares section titles, section lines and row labels with GET /demo/settings; pins the two About Pinalert lines and the Account rows on both sides; compares the list page titles and empty words with `settingsListKinds`. `TestDemoPersonMenuMatchesReal` compares the menu trigger byte for byte, the container, the item roles and classes and the labels.
- E2E (`demo_settings_e2e_test.go`): `TestDemoSettingsPages` (all four pages through `demoNewPageChecks`, titles, Account rows, rows with 0 and their links, script list, no Low data row, reader buttons, from= kept), `TestDemoSettingsChrome` (gear and menu on six Demo pages, gear absent on the Settings screens), `TestDemoActivityBackArrows`.

## Drift guards shown to fail

Scratch edits of the real templates, each reverted (git diff of settings.html.tmpl and account_header.html.tmpl is empty):

- a real section title changed ("People and reports" to "People and posts"): failed "the Demo title is ..., the real one is ...".
- a real Account row added ("Export data"): failed "the real Account rows are [...]: the Demo's Exit demo row must be reconsidered".
- the real menu item "Settings" renamed: `TestDemoPersonMenuMatchesReal` failed.

## Final suite counts

Run as `env -i PATH HOME TZ=UTC DATABASE_URL=.../p11_wsz_t2 go test ./... -p 1 -count=1 -v` at 843c9641 (database dropped afterwards):

- Packages: 22 ok, 0 failed (rc=0).
- Top level tests: PASS 2929, FAIL 0, SKIP 3 (the same three live network tests as plan 01).
- Including subtests: PASS 7719, FAIL 0, SKIP 3.
- `go vet ./...`: clean.
- `node --test web/*.mjs`: tests 2278, pass 2278, fail 0.
- Plan verify greps: `"/settings` in demo.go (comments excluded) = 1 (expect at least 1); settings-alerts, settings-people, install-app, settings-list-page script tags in the two new templates = 0; `a` elements to /low, /disclaimer, /policy in demo_settings.html.tmpl = 0.

## WebKit look

Playwright WebKit on a throwaway server (port 8799, database p11_wsz_view, stopped and dropped), at 390 and 1280 wide, light and dark. Screenshots stayed in the scratch folder.

- Phone: the gear on the Profile page opens /demo/settings. Laptop: the person menu reads My profile, Settings, Exit demo, and its Settings item opens it. The laptop top bar and the phone bottom bar match the other Demo places; the gear is not drawn on the Settings screen itself.
- The five sections read in the real order and look like the real Settings (grouped boxes, hairlines, chevrons, laptop two column layout). Account holds Exit demo alone, drawn like the real Log out row.
- The switch turned on and the select changed to 10 km: no request of any kind was sent (zero requests after the toggles).
- Disclaimer and Policy open the reader window in place, the address unchanged.
- The three lists show their real empty words; back (phone top bar arrow, laptop arrow) returns to /demo/settings.
- My activity from Settings: the phone list's top bar arrow goes to the Demo Settings; a part opened from the list goes back to the list; the laptop list has no top bar arrow, as on the real page.
- Across all four runs: no real /api/ request, no non GET request, no Set-Cookie, no page or console error. The only request outside /demo, /static and /icons was a map blob worker URL on the Demo Nearby page (made by the map, not by the new pages; confirmed by visiting each page alone).

## Deviations from Plan

1. [Rule 3] Contract tests outside the plan's file list needed dated 2026-12-09 amendments, none deleted: `web/chrome_contract_test.go` (the two new templates open "demo+top"), `web/pwa_contract_test.go` (exempt from app_head, as the other Demo pages), `web/reader_contract_test.go` (demo_settings.html.tmpl may include the reader dialog), `web/moderate_contract_test.go` (its suffix match `settings.html.tmpl` also caught `demo_settings.html.tmpl`; it now reads `/settings.html.tmpl`, so the real page is still checked exactly as before).
2. In `demo_page_e2e_test.go` the `app-topbar__gear` ban became a requirement of `class="app-topbar__gear" href="/demo/settings?v=` (as the plan said). In `web/demo_contract_test.go` `TestDemoNavHidesBellGearSearch` keeps the real gear under the not Demo guard and now also pins the gear in `demo_corner`; the Demo profile markup test counts three menu items.
3. `app_bar.html.tmpl` is untouched; its dated comment still says the gear comes in a later plan, which is now slightly out of date (the gear is drawn by `demo_corner`). Left alone to keep that real file byte identical.
4. The plan said no migration, none added. No STATE, ROADMAP or docs commit, as instructed.
5. The updates part of the back rule in `demo_activity.go` is dead code until plan 03 (the Demo reads part=updates as the list today).

## Notes for the owner

Settings rows the Demo leaves out, and why:

- Install app and Add to Dock: the Demo is not installed, so there is nothing to install.
- Low data view: its choice sets a cookie and it leaves the Demo. The Demo sign in page keeps its own Low data view button. The About Pinalert line loses its clause about the lighter version for the same reason.
- Alerts on this device variants for a blocked browser, an unsupported browser and a missing home screen install: the Demo switch does nothing real, so there is no browser state to describe.
- How far from my home area, the "Add a home area first" variant: the Demo visitor always has a home area (Singh Nagar).
- Account rows Log out, Log out of all devices and Delete my account: the Demo visitor has no account; they are replaced by one row, Exit demo. Their boxes and windows are left out too.
- Settings moderator parts (About you, Moderator screen row): not shown to a normal account on the real page either.

The legal text in the Disclaimer and Policy reader keeps the real Call button (the emergency number) and the contact email address. Both are real tel: and mailto: links, not page links. Recommend keep: it is the real wording, and a Demo visitor reading the Disclaimer should see the same safety text.

## Known Stubs

None. The Demo Settings switch and select deliberately do nothing but change on screen; that is the plan, not a stub waiting for data.

## Threat Flags

None new. The pages add no real endpoint, no cookie and no write; every link is under /demo except the Exit demo controls and the legal text's tel: and mailto:. T-wsz-06, T-wsz-07 and T-wsz-08 are mitigated and checked by the e2e tests and the extended `TestDemoPlacesWriteNothing`.

## Self-Check: PASSED

- Commit 843c9641 exists on quick-261208-wsz; the five created files exist; the working tree is clean outside .planning.
