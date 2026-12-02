# Quick 261202-rub: no Remove my rating on Your rating

Owner decision 2026-12-02, profile page Your rating: "i dont want to see [Remove my
rating] maybe a small undo button and that should be only there for the 1st time
rating. or it should not show".

## Finding: a small Undo cannot work without a server change

- `ClearRating` (internal/store/queries/ratings.sql) needs `updated_at` at least 24
  hours old, and a first rating stamps `updated_at = now`.
- `TestRatingClear` (internal/service/ratings_db_test.go) pins it: Clear one hour
  after Rate is `ErrRatingTooSoon`, 409 "You can change this rating again tomorrow."
- So an Undo right after a first rating would always show that line. A server change
  is out of scope here (task: no server change; trust rule, Rule 4).

## Built: the owner's "or it should not show"

1. stars.js: the Remove my rating button, its call and its words are gone. The row is
   the five stars only, rated or not. Stars change a rating as today.
2. stars.css: the `.stars-control__remove` rule goes.
3. The star box after Yes, mark resolved: unchanged.
4. The server route `POST /api/people/{username}/rating/clear` stays as it is.

## Tests first

- web/stars_test.mjs, web/person_test.mjs: the row holds exactly five buttons, rated
  or not, and no tap sends `/rating/clear`. Remove tests go.
- Go contract lists drop `.stars-control__remove` (layout rules, person contract).

## Docs

- Phase 9 UI-SPEC lines naming Remove my rating (Surface 3a, P9-C10, P9-C22, check
  12) and the stars.js header: "Amended 2026-12-02 (owner, quick 261202-rub)".

## Open question for the owner

Undo needs a server change: a short window where a first rating can be taken back and
rated again. Recommendation: keep no button for now.

## Gate

go build ./... ; go vet ./... ; node --test web/*.mjs ; go test ./web/ -count=1 under
env -i ; go test ./... -p 1 -count=1 on a fresh p9_rub_gate under env -i.
