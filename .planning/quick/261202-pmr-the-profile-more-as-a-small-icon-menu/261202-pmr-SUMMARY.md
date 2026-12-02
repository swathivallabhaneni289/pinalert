---
quick: 261202-pmr
status: complete
completed: 2026-12-02
commits: 2
plan_head_before: fee87fc2c65bee5a3f072930b8dd43c274b81f2b
plan_head_after: e664b4729f64e038f0e19f42c4d2a04e260f0323
key-files:
  created:
    - web/person_more_sheet_test.mjs
    - web/static/icons/user-minus.svg
  modified:
    - web/templates/person.html.tmpl
    - web/static/css/person.css
    - web/static/js/person.js
    - web/person_contract_test.go
    - web/person_band_contract_test.go
    - web/f3c_forced_colours_contract_test.go
    - web/review34_part3_contract_test.go
    - web/layout_rules_contract_test.go
    - web/css_contract_test.go
---

# Quick 261202-pmr: the profile More as a small icon menu Summary

More is now a small outlined ellipsis button on the Follow and bell row. Its items are an icon
and one word: Mute or Unmute, Remove, Block (in red). The laptop shows a popover under the
button. A phone shows a bottom sheet with Cancel.

## Commits

- 166f85a5 plan
- e664b472 the change and its tests

## What changed

- Button: aria-label and title "More", the ellipsis glyph, and no chevron or word. It is 44px on
  the phone. On the laptop it is 32px like the bell, with a clear 44px layer around it.
- Laptop: a 160px popover, right aligned under the button, so it never covers it.
- Phone (under 900px):
  - person.js moves the menu to the body level beside a dim layer, so the `.app-content`
    scroller cannot clip it.
  - It sits on the bottom bar with 56px rows and a Cancel row.
  - The page behind stops scrolling: the root and `.app-content` are set to overflow hidden.
  - Escape, Cancel, a tap on the dim layer and Tab all close it and focus More.
  - Crossing 900px while it is open closes it.
- Kept as before:
  - Remove's accessible name is still "Remove follower". The words " follower" are visually
    hidden.
  - The ids, the menu roles, the confirm boxes and Mute's behaviour are unchanged.

## Deviations

- The laptop button is 32px, not 44px, so the row keeps its height ("nothing else moves"). A
  clear layer gives it a 44px target.
- The sheet sits on top of the bottom bar, which stays visible but dimmed. It does not cover the
  bar.

## Checks

- Gate (env -i, TZ=UTC):
  - go build and go vet: clean
  - node --test web/*.mjs: 2124 of 2124 pass
  - go test ./web/: ok
  - full go test ./... -p 1 on p9_pmr_gate: exit 0, 2782 top level PASS, 0 FAIL, 3 SKIP
    (TestGeocodeLive, TestOfficialLive, TestScreeningFixture: these are the live or fixture
    tests)
- Looked at on port 9133 (p9_pmr_uat, seeded):
  - WebKit: laptop and phone, light and dark, and 320px
  - Chromium: forced colours
  - The iPhone 17 Pro simulator's Safari: the sheet showed at the body level, full width, on
    the bar, with the page dimmed and the scroll position kept. Nothing was clipped.
- Clean up: the server and safaridriver are stopped, and both databases are dropped.

## Self-Check: PASSED

## Look fix (eba4a0d5)

- The laptop More target was 42x42: the clear layer sits on the padding box, inside the 1px border. The inset now starts from 30px, so it is 44x44 (measured with elementFromPoint at 1440 and 1100 in WebKit; the phone stays 44x44). Pin in web/person_band_contract_test.go amended.
- Left as is: the laptop popover in dark mode uses --color-bg like the page (pre-existing, optional).
- Gate on a fresh p9_pmr_fix_gate: node 2124 pass, 0 fail; go test -p 1 ./... 22 packages ok, 2782 top level pass, 0 fail, 3 skips (live checks and the unrecorded moderation fixture).
