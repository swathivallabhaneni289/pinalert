---
quick: 261202-nyr
status: complete
completed: 2026-12-02
plan_head_before: 9cfe67f39271fd825ddb6337e2905a9f9a33786e
plan_head_after: 9fd2f86366f8c6217abac3a644da411f206bb09f
actuals:
  tokens: 18700
  tasks: 3
  commits: 4
---

# Quick 261202-nyr: no Your rating on profile pages Summary

The Your rating row is gone from every profile page, laptop and phone; rating happens only in the star box after Yes, mark resolved.

## Commits

| sha | what |
|-----|------|
| 37123cfa | plan |
| 4253a677 | tests first (red) |
| e3fe44ad | code (green) |
| 9fd2f863 | docs |

## What changed

- person.html.tmpl: no #person-rating mount, no stars.css, no stars.js. Nothing else on the page used them (its only stars.css rule touching #toast places #rate-host, which this page lacks).
- person.js: control, mountRating, syncRating, the rating id and the init mount gone. refresh, the Stars cell, the tag, Follow, the catch-up kept.
- person.css: .person-rating rules and the editing selector gone. main.css: the dead read only #person-rating line gone.
- Server: no change. GET /api/people/{username} keeps may_rate and your_rating; ProfileView keeps MayRate and YourRating.
- Unchanged: the Stars cell, Follow, the bell, the ellipsis, Back, votes.js star box, stars.js, stars.css.

## Tests

- person_test.mjs: new red test (a spy createControl is never called, no #person-rating, with may_rate true on init, Follow and Back). The Stars cell tests now refetch through Back or Follow instead of a star tap; every Stars cell assertion kept. The Your rating tests are gone.
- person_contract_test.go, person_band_contract_test.go, view_only_contract_test.go: pin the absence.
- person_page_e2e_test.go TestPersonPageNoYourRating: an eligible rater reads may_rate true (and your_rating 4 after rating) from the JSON, yet /u/{reporter} has no rating box, no stars.js or stars.css, and keeps #person-stars; same on the reporter's own page.

## Docs

"Amended 2026-12-02 (owner, quick 261202-nyr): no Your rating on profile pages; rating only in the star box after Mark resolved." in 09-CONTEXT D-02, 09-UI-SPEC 3a (plus 3b, P9-C10, the state table, Check at, item 12), 09-VERIFICATION SC2 and item 12, the template, person.js and person.css comments. docs/MODERATION.md read only list drops Your rating.

## Gate

- go build ./... ok; go vet ./... ok
- node --test web/*.mjs: 2167 pass, 0 fail
- go test ./web/ -count=1 (env -i, TZ=UTC): ok, 768 top level pass
- go test ./... -p 1 -count=1 on fresh p9_nyr_gate (env -i, TZ=UTC): exit 0, 22 packages ok, 2803 top level pass, 0 fail, 3 skip (TestGeocodeLive, TestOfficialLive, TestScreeningFixture, all pre-existing). p9_nyr_red, p9_nyr_green, p9_nyr_gate dropped.

## Deviations

- docs/MODERATION.md also named Your rating on the read only list; amended.
- Live look (WebKit, port 9223, p9_nyr_look, both dropped or stopped after): profile 114/114 in each of 1440x900 and 390x844, light and dark. Six states checked: may rate not rated, rated, no ratings, own page, not eligible, rated Reliable. There is no #person-rating, no star buttons, no Your rating text and no stars.js or stars.css. The Stars cell matches the JSON. The header ends 16px plus a 1px line under the action row, and the header height is the same for eligible and baseline readers. The Alt+Tab order is Followers, Following, More, Follow. Follow and the catch-up redraw with no row and no errors. The star box after Yes, mark resolved shows and saves (11/11 per combo), and the profile then counts the new rating with no row.

## Review fixes (a81e11ce)

- stars.js header and set() note, stars.css header: the 261202-nyr amendment line. No code change.
- person.js drawStars comment: "after a refetch".
- person_test.mjs: RATE_ROUTE is PROFILE_ROUTE (no POST branch), AFTER_RATING is REFETCHED. Same tests.
- Skipped: trimming stars.js set() and the default legend (optional; the brief keeps stars.js as is).
- Gate: node 2167 pass, 0 fail; go test ./... -p 1 on fresh p9_nyr_fix_gate (env -i, TZ=UTC): 22 packages ok, 2803 top level pass, 0 fail, 3 skip (pre-existing). p9_nyr_fix_gate dropped.

## Self-Check: PASSED
