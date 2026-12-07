---
phase: quick-261207-mbh
plan: 01
subsystem: bell (updates list)
tags: [bell, updates, dismiss, clear-all, migration-00033]
status: complete
requirements: [QUICK-261207-MBH]
plan_head_before: 0844ad2d780801a0f5ac76ce65a5c65c5436c68a
plan_head_after: 76cd32d774526b81482209d6d1d54f8c333dd373
commits: 3
actuals:
  tokens: 150000
  tasks: 3
  commits: 3
key-files:
  created:
    - internal/store/migrations/00033_add_update_dismissed_at.sql
    - internal/store/updates_dismiss_test.go
    - internal/service/updates_dismiss_test.go
    - internal/api/handlers/updates_dismiss_test.go
  modified:
    - internal/store/queries/updates.sql
    - internal/store/queries/people.sql
    - internal/store/queries/moderation.sql
    - internal/store/queries/comment_moderation.sql
    - internal/service/updatesservice.go
    - internal/api/handlers/updates.go
    - internal/api/router.go
    - internal/api/viewonly.go
    - web/templates/app_bar.html.tmpl
    - web/static/js/updates.js
    - web/static/js/app-bar.js
    - web/static/css/updates.css
    - docs/swagger.json
    - docs/swagger.yaml
    - docs/docs.go
    - docs/PUSH.md
---

# Quick 261207-mbh: remove one bell row with an x, and Clear all

Every bell row has a small x that removes just that row at once, and a Clear all button in the list head asks "Clear all updates?" (Cancel, Clear) and empties the list. A removed or cleared row is gone from the bell, its number and the Updates list of My activity. It is a soft hide (migration 00033, `updates.dismissed_at`), so no limit, first alert index or phone note changes.

## Commits

| Task | Commit | Message |
| ---- | ------ | ------- |
| 1 | 4e79da99 | feat(quick-261207-mbh): a small x on each bell row removes just that row |
| 2 | f62de3afd | feat(quick-261207-mbh): Clear on the server, and removed rows come back when raised again |
| 3 | 76cd32d7 | feat(quick-261207-mbh): Clear all in the bell, asks first; Swagger and PUSH.md |

No regression fix commits were needed.

## What was built

- Migration 00033: `dismissed_at` plus the check `updates_dismissed_is_read`.
- The seven re-raise statements now set `read_at = NULL, dismissed_at = NULL` on one line. A removed rolled up row restarts its count at 1.
- The three bell reads and the read mark leave out dismissed rows.
- `POST /api/updates/dismiss` and `POST /api/updates/clear`: 204 for every well formed body, only the caller's rows, bounded by id and by the server's own `created_at` string. Both are open to a listed moderator (viewOnlyOpenWrites, its test mirror and the router description sentence).
- `updates.js`: the x per row (optimistic, `drawFrom` gate, put back on failure with "Couldn't remove. Try again."), Clear all with the box moved to the body, focus rules (no ring after a pointer press).
- `app-bar.js`: a click inside `#bell-clear-confirm` never closes the list, and the Tab trap skips hidden controls.

## Deviations from Plan

- None in behaviour. Small notes:
  - The plan's CSS rule `.bell-list__rows > li` became `.bell-list__rows:not([hidden]) > li`, because the existing contract test requires the hidden guard on any display rule naming `bell-list__rows`.
  - The trailer on each commit is `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>` as the task's repo rules say.
  - I used one scratch database for the whole run (p11_mbh_exec, created at the start, dropped after the full gate) instead of one per verify command.
  - The `go test` runs for the first two tasks used the plan's `-run` filters; the full run came in task 3.

## Tests and results

All run on `p11_mbh_exec` (created and dropped by this run), with `env -i PATH HOME DATABASE_URL=postgres://localhost:5432/p11_mbh_exec?sslmode=disable`.

- Task 1: `go test ./internal/store/ ./internal/service/ ./internal/api/handlers/ -p 1 -count=1 -run 'Dismiss|Migration|MarkRead|UpdatesRoutesNeedAnAccount|V8nEveryGatedWrite|NewFollower|FollowAccount|Ceiling|Fading|ModeratorMessage|OwnReport|OwnComment'`: ok, ok, ok. `go test ./internal/service/ ./internal/api/ ./web/` without a database: ok.
- Task 2: same packages with `-run 'Dismiss|Clear|ReRaise|Migration|UpdatesRoutesNeedAnAccount|V8nEveryGatedWrite|Ceiling|Fading|Comment|ReliableAlert'`: ok, ok, ok.
- Task 3 full gate: `go build ./...`, `go vet ./...`, `node --test web/*.mjs` (2218 tests, 0 failures), and `go test ./... -p 1 -count=1 -timeout 60m`: exit 0, 22 packages ok.
- `sqlc generate` leaves no diff after the last commit. `docs/docs.go` is still `package docs`. The only changes in `docs/` are the two operations, their two request definitions and the changed open writes sentence.
- Mutation check: with the `seq < drawFrom` guard disabled, the node tests for the dropped answer fail; restored afterwards.
- Gate greps: no en or em dash in any touched file (router.go still 14, swagger_test.go still 3, the baseline); `fetch(` in app-bar.js is 0.

## Deploy note

Migration 00033 (and 00032 first, if the live database is still at version 31) must be applied with goose as an explicit step before this code serves traffic. The three bell reads filter `u.dismissed_at`, so on an older schema every bell poll of every signed in person answers 500.

## Accepted edge (design call 6)

A follower row that the follower rule was hiding when Clear all ran (a mute, say) is cleared as well and stays cleared after an unmute. A new follow still raises it. Rows older than the 10 drawn are cleared too, by design.

## Known Stubs

None.

## Threat Flags

None. The two new routes are scoped by the caller's account id from the gate (T-mbh-01), answer 204 alike (T-mbh-02), and are bounded by `created_at` and `up_to` (T-mbh-03).

## Self-Check: PASSED

Commits 4e79da99, f62de3afd and 76cd32d7 are ancestors of HEAD; migration 00033, the three new test files and the SUMMARY exist.

## Orchestrator checks (2026-12-07)

- Merged into main with --no-ff at 1fc0ef3d.
- Full gate on a fresh database (p11_mbh_gate, created and dropped) at 1fc0ef3d: go build and go vet clean; node --test web/*.mjs 2218 pass, 0 fail; go test ./... -p 1 -count=1 exit 0, 7560 PASS, 0 FAIL, 3 SKIP (TestGeocodeLive, TestOfficialLive, TestScreeningFixture, the usual live and fixture skips).
- The test copy's database migrated to 33 with cmd/migrate; the copy rebuilt from 1fc0ef3d.
- WebKit, dark, signed in as a test account with six bell rows, laptop 1440x900 and phone 390x844: every row shows its own x (44 by 44, named "Remove " plus the row label), and Clear all shows in the list head beside the close X.
- Owner look on the test copy, 2026-12-07: "the clear all is good", then "yeah the x works too".
- Deploy: the live database needs migrations 00032 and 00033 before this code serves traffic.
