---
quick: 261202-rub
status: complete
plan_head_before: b1cb67af
commits: 4
plan_head_after: 5c0340bb
---

# Quick 261202-rub: no Remove my rating on Your rating

The profile's Your rating row is the five stars only. The asked small Undo after a
first rating was not built: the server refuses it.

## Why no Undo

- `ClearRating` needs the rating's `updated_at` 24 hours old; a first rating stamps it
  now. `TestRatingClear` pins Clear one hour after Rate as `ErrRatingTooSoon`, 409
  "You can change this rating again tomorrow."
- A clear also stamps `updated_at`, so even a server allowed Undo would lock rating
  that person again for 24 hours.
- The task forbids a server change, and the rule is the trust mechanic (Rule 4). So
  the owner's other option, "or it should not show", was built.

## Changes

| File | Change |
|------|--------|
| web/static/js/stars.js | remove button, clear call and its words gone; header amended |
| web/static/css/stars.css | `.stars-control__remove` rule gone |
| web/stars_test.mjs, web/person_test.mjs | five stars only, rated or not; no tap sends `/clear` (red first) |
| web/layout_rules_contract_test.go, web/person_contract_test.go | selector dropped, absence pinned |
| 09-UI-SPEC.md | Surface 3a, Saving, P9-C8, P9-C10, P9-C13, P9-C22, check 12 amended |

Star box after Yes, mark resolved: unchanged. Server route
`POST /api/people/{username}/rating/clear`: unchanged, now unused by the page.

## Review fixes (commit 5ac0a7c7)

docs/MODERATION.md and docs/TRUST-MODEL.md describe the clear in server terms;
person_contract_test.go WR-T04 pins the new sentence; 09-VERIFICATION.md check 12
amended.

## Left as is

Server comments (ratings.go, ratings.sql, sqlc) name Remove my rating: no server
change. person.js:240 comment: the parallel 261202-sap build owns that file.
stars.js tidy nits: file not touched again.

## Open question for the owner

Undo needs a server change: a short window where a first rating can be taken back
and rated again. Recommendation: keep no button for now.

## Gate

go build and go vet clean. node --test web/*.mjs: 2176 pass, 0 fail. go test ./web/ under env -i: 799 pass, 0 fail. go test ./... -p 1 -count=1 on fresh p9_rub_gate under env -i, TZ=UTC: 22 packages ok, 7485 pass, 0 fail, 3 skip (live network tests), database dropped. No server started.
