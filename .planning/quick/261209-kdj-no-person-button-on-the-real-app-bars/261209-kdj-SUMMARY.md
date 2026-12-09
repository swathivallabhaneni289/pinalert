---
phase: quick-261209-kdj
plan: 01
subsystem: app bar (laptop person menu)
tags: [app-bar, person-menu, log-out, layout-06]
status: complete
requirements: [LAYOUT-06]
plan_head_before: c80380c37e4b652d84a78e34f5925b28df2ed171
plan_head_after: 80df2bc5a7f055dd801237204ecba0849712d098
commits: 2
actuals:
  tasks: 1
  commits: 2
key-files:
  created:
    - web/topbar_menu_contract_test.go
  modified:
    - web/templates/account_header.html.tmpl
    - web/templates/app_bar.html.tmpl
    - web/static/css/app-bar.css
    - web/chrome_contract_test.go
    - web/demo_contract_test.go
    - web/moderate_contract_test.go
    - web/phone_markup_contract_test.go
    - web/places_contract_test.go
    - web/review34_part3_contract_test.go
    - internal/api/handlers/auth_e2e_test.go
    - internal/api/handlers/demo_drift_test.go
    - internal/api/handlers/moderator_menu_e2e_test.go
    - internal/api/handlers/moderator_view_only_e2e_test.go
    - internal/api/handlers/places_e2e_test.go
    - internal/api/handlers/settings_people_e2e_test.go
    - internal/api/handlers/ways_in_e2e_test.go
---

# Quick 261209-kdj: the laptop menu opens from a gear with Settings and Log out

**On the laptop the round person button is now a gear in the bell's square. Its menu holds Settings and Log out (Moderator screen first for a listed moderator). My profile left it, as Profile in the bar is the one way to the profile.**

## The owner's words

"wait we have 2 profiles in our project?", then "yes" to removing the person button, then "so we wont have the profile in the gear?", "im asking if the gear will settings and the log out option" and "i think the log out should be there". The phone stays as it is ("i think whatever we have on the phone is nice").

## Change of direction

The plan first removed the person button and kept Log out only in Settings. The owner wanted Log out in the gear's menu, so the builder was stopped and its worktree, branch and test database were removed unmerged. The revised scope was built inline; PLAN.md carries a dated revision note.

## Commits (path limited, one trailer each)

| sha | subject |
|-----|---------|
| 51cb30bb | fix(app-bar): the laptop menu opens from a gear with Settings and Log out |
| 80df2bc5 | merge: the laptop menu opens from a gear with Settings and Log out |

Not pushed. No migration.

## What was built

1. `topbar_account_menu` in account_header.html.tmpl: the same ids, extra item, Settings, Log out form and Log out box as `account_header_menu`; the button shows the gear glyph and there is no My profile.
2. The top bar calls it inside the same `div.app-header`, so the phone still hides it and shows its own gear.
3. app-bar.css: `.app-topbar .account-trigger` takes the bell's square (8px corner, no shadow).
4. `account_header_menu` is unchanged, so the Low data view and the Moderator screen keep the round person button with My profile (or Nearby), Settings and Log out. The Demo corner keeps its gear straight to the Demo Settings.

## Tests

- New: web/topbar_menu_contract_test.go keeps the two menus' button tag, shared items and Log out box equal (a mutation proved it fails on drift).
- Amended with dated notes, intent kept: the web contract tests that named the top bar's call or pinned My profile in it, and the handler tests that read the top bar menu as "My profile Settings Log out" (now "Settings Log out", with /me banned there). TestModeratorMenuOnEveryPage pins each page's menu and button glyph. TestDemoPersonMenuMatchesReal reads the top bar menu too.

## Checks

- Gate on main at 80df2bc5 (scratch database): build and vet clean; node 2396 pass, 0 fail; go 7744 pass, 0 fail, 3 skip (the usual live network tests).
- Playwright WebKit, signed in, 1280 and 390 wide, light and dark, on /, /alerts, /profile, /me and /settings: 74 pass, 0 fail. The gear's box, glyph and colours match the bell's; order is bell, light and dark, gear; the menu reads Settings, Log out; focus and Escape behave; Log out asks first from the menu and from the Settings row; on the phone the menu button is hidden and the gear looks as before.
- iPhone simulator Safari, touch taps on /settings: 6 of 6 pass. The Log out row opens the box, a backdrop tap leaves it open, Cancel keeps the person signed in after a reload, and the box's Log out signs out.
