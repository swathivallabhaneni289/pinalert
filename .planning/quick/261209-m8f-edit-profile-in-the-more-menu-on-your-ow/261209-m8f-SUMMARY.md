---
phase: quick-261209-m8f
plan: 01
subsystem: profile page (own page More menu)
tags: [person, more-menu, edit-profile, focus, phone-sheet]
status: complete
requirements: [QUICK-261209-M8F]
plan_head_before: 9d99a9af8cc85b1ce8d9f8b826124849eb3e4662
plan_head_after: f9fb0b92
commits: 4
actuals:
  tasks: 3
  commits: 4
key-files:
  created:
    - web/static/icons/pencil.svg
    - internal/api/handlers/person_edit_item_e2e_test.go
  modified:
    - web/templates/person.html.tmpl
    - web/static/js/person.js
    - web/static/js/profile-edit.js
    - web/static/css/person.css
    - web/person_more_sheet_test.mjs
    - web/profile_edit_panel_test.mjs
    - web/person_contract_test.go
    - web/person_band_contract_test.go
    - web/person_pst_contract_test.go
    - web/css_contract_test.go
    - web/f3c_forced_colours_contract_test.go
    - internal/api/handlers/person_page_e2e_test.go
---

# Quick 261209-m8f: Edit profile opens from More on your own profile

**Your own profile now has the same "..." (More) button as other people's profiles, beside the Followers and Following counts. Its menu holds Edit profile, with a pencil, and the old Edit profile button and its row are gone. On the phone it opens as the same bottom sheet, with Cancel.**

## The owner's words

"i think we should have ... in the profile page  edit profile", then "yes" to: your own profile gets the same "..." button other people's profiles have, with Edit profile inside it in place of the Edit profile button.

## Commits (path limited, one trailer each)

| sha | subject |
|-----|---------|
| 32109fe9 | feat(person): Edit profile opens from More on your own profile |
| 07b9edc1 | fix(person): the Edit profile item draws the pencil glyph, with its checks |
| a9c2bdac | docs(person): profile-edit.js comments name Edit profile in More |
| f9fb0b92 | merge: Edit profile opens from More on your own profile |

Not pushed. No migration.

## What was built

1. person.html.tmpl draws one More block on both pages. Another person's page keeps Mute, Remove follower and Block. Your own page gets one item, Edit profile (#person-edit-item), and Cancel for the phone sheet. The own page action row and the #person-edit button are gone; the edit panel is unchanged.
2. person.js: choosing Edit profile closes the menu and sends pinalert:edit-profile. On the laptop and with reduced motion it sends at once; on the phone sheet it waits for the slide to end, so focus is not lost. A More tap during the slide drops it.
3. profile-edit.js no longer needs the old button. The panel opens on the event with focus on Username. Done and Escape close it and put focus on More, after the editing class comes off so More is visible again. A tapped Done moves focus with no ring.
4. pencil.svg from lucide-static 1.41.0, fetched and kept as published, with the same header and attributes as the other icons; a mask rule in person.css (20px in the popover, 24px on the sheet), registered in the icon and forced colours contracts.
5. The Demo profile already leaves out More and Edit profile, so it is unchanged.

## Deviations

- The builder stopped on a network error after its two code commits and its full test run (go 7746 pass, 0 fail, 3 usual skips). The orchestrator committed its last comment only change (a9c2bdac), ran the look check it had written, and wrote this summary.
- The look script's made up accounts had no password, so the server treated them as signed out; the orchestrator gave them a placeholder argon2id hash in the scratch copy of the script (scratch only, not in the repo).

## Checks

- Builder's full test run on its own scratch database: go 7746 pass, 0 fail, 3 skips (TestGeocodeLive, TestOfficialLive, TestScreeningFixture).
- Playwright WebKit, 1280 and 390, light and dark: 38 of 38 pass. More sits beside the counts with the same outlined look as on another person's page; the menu reads Edit profile (and Cancel on the phone); the pencil is 20px or 24px in the text colour; Edit profile opens the panel with focus on Username and hides the counts; Done brings them back with focus on More; the laptop keyboard path (Enter on More, arrows, Enter on Edit profile, Escape back to More) works; another person's page reads Mute and Block (and Cancel on the phone) with no Edit profile.
- iPhone simulator Safari with touch taps: 9 of 9 pass. More opens the sheet with Edit profile and Cancel; Edit profile opens the panel after the sheet slides away with focus on Username; Done brings the counts back with focus on More and no ring; Cancel closes the sheet; on another person's page the sheet reads Mute, Block, Cancel, Mute still mutes and Block still asks first.
- Orchestrator gate on main after the merge: see the STATE.md row and the docs commit.
