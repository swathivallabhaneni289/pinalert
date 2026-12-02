---
quick: 261202-nyr
type: quick
autonomous: true
---

# Quick 261202-nyr: no Your rating on profile pages

Owner 2026-12-02: "then we dont need stars line on the profile pages", "no need to keep the star rating on pages".

## Goal

The Your rating row (legend and five star buttons) is gone from every profile page, laptop and phone, own page and other people's, every state. Rating happens only in the star box after Yes, mark resolved (votes.js, unchanged).

## Stays exactly as it is

- The Stars cell in the counts box (quick 261202-sap), its No ratings state, its catch-up on Back and tab return.
- Follow, the bell, the ellipsis, Back, the star box after Mark resolved, stars.js and stars.css for that box.
- Every server rule. GET /api/people/{username} keeps may_rate and your_rating; the view struct keeps MayRate and YourRating. No Go server change.

## Tasks

1. Tests first (red): person_test.mjs (no createControl call and no #person-rating even when the server says may_rate true; Stars cell tests driven by the catch-up, not a star tap), person_contract_test.go, person_band_contract_test.go, view_only_contract_test.go, and an e2e in person_page_e2e_test.go (an eligible rater gets may_rate true from the JSON, yet /u/{reporter} draws no #person-rating, no Your rating and no stars.js or stars.css, and still draws #person-stars).
2. Code (green): person.html.tmpl drops the mount and the stars.css and stars.js tags (nothing else on the page uses them: the #toast rule there only places #rate-host, which this page lacks). person.js drops control, mountRating, syncRating and the rating id. person.css drops the .person-rating rules and its editing selector. main.css drops the dead read only #person-rating line.
3. Docs: amend 09-CONTEXT D-02, 09-UI-SPEC 3a and P9-C10, 09-VERIFICATION SC2 and check 1, template comments, docs/MODERATION.md, with "Amended 2026-12-02 (owner, quick 261202-nyr): no Your rating on profile pages; rating only in the star box after Mark resolved."

Keep away from the Followers page files (parallel quick 261202-ral).

## Gate

go build ./... ; go vet ./... ; node --test web/*.mjs ; go test ./web/ -count=1 under env -i ; go test ./... -p 1 -count=1 on a fresh p9_nyr_gate under env -i with TZ=UTC.
