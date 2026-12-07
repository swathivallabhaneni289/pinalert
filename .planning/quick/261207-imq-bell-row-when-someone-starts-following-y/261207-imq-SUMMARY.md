---
quick_id: 261207-imq
slug: bell-row-when-someone-starts-following-y
date: 2026-12-07
status: complete
commits: 3
plan_head_before: c58a599d6cb1ef35444b4c5cbe05b8e6867eb818
plan_head_after: bf4c2484411b5bc9049e2bb6723b65467a8e55e9
actuals:
  tokens: 60000
  tasks: 3
  commits: 3
---

# Quick 261207-imq: a bell row when someone starts following you

One new bell row, "{username} started following you" (for example "testingg started following you"), bell only, never on a phone. The owner asked for it on 2026-12-07 ("yes add it, bell only").

## What was built

- Migration 00032 adds `updates.actor_id`, the kind `new_follower`, the three arm `updates_more_shape`, `uq_updates_new_follower` (one row per follower per followed person, read or unread) and `idx_updates_actor`. Down deletes the new rows first, then restores 00009's shape and 00029's kind list.
- `FollowAccount` is now one statement (a data modifying CTE): the follow and, only for a follow row actually written, the bell row. It still returns the count written, so `PeopleService.Follow` is unchanged.
- `UpdatesForAccount`, `CountUpdatesForAccount` and `UnreadUpdateCount` carry the same follower rule word for word: the row shows only while the follow is active, neither blocked the other, the reader has not muted the follower, and the follower's profile can be opened (live, clear username, not a listed moderator). The list and the red number always agree.
- `PublicFaceQueries` has three new wrappers that fill `moderator_emails` on those reads. The router and the push worker already build the updates service over `HideModerators`.
- Follower rows are excluded from the hourly ceiling lists in `AdvanceCursorAndInsertUpdate` and `MarkFadingAndInsertUpdate`, so they never become the "And N more" row and never push report changes into it.
- `DeleteAccountUpdates` also removes rows whose `actor_id` is the deleted account.
- Service: `UpdateNewFollower` (nineteenth kind), `NewFollowerLine`, `UpdateItem.ProfilePath`, and the List branch. The row carries no report id, category, severity, area or trust line, and no report line (matches 8d5bd520: no line 2).
- API: `UpdateWire.profile_path` (omitempty) and the new enum value. Swagger regenerated, `docs/docs.go` still `package docs`, diff limited to `UpdateWire`.
- Bell script: a follower row links to `profile_path` only when `available` is true and it matches `PROFILE_PATH`; it never falls through to a report address. My activity opens `/u/{username}` through `fillUpdatesPart`.
- Policy follow bullet gained: "When someone starts following you, Pinalert tells you in the bell, never on your phone." The terms version stays 2026-12-02 and the Policy date stays 2 December 2026. `docs/PUSH.md` and the Phase 9 CONTEXT (under D-08) say the same.
- Push: no change needed. The enqueue queries name closed kind lists and `push_outbox_kind_valid` refuses the kind; `TestNewFollowerRowIsNeverPushed` proves zero outbox rows after a dispatcher sweep, with a device and every alert on.

## Commits (base c58a599d)

| Sha | Message |
|-----|---------|
| 252167eb | feat(quick-261207-imq): a bell row when someone starts following you |
| a9c7e360 | fix(quick-261207-imq): My activity opens a follower row at the follower profile |
| bf4c2484 | docs(quick-261207-imq): Policy, PUSH.md, Phase 9 note and Swagger for the follower row |

Migration file: `internal/store/migrations/00032_add_new_follower_updates.sql`.

## Deviations from Plan

1. **A plan gate that cannot pass as written (not a regression).** Task 3's gate and baseline require `grep -c 'started following you' web/templates/legal_body.html.tmpl` to be at least 1. Design call 10 fixes the Policy sentence as "When someone **starts** following you, ...", so that grep returns 0 by construction. The sentence was kept exactly as the plan locks it. The check that holds is `grep -c 'starts following you' web/templates/legal_body.html.tmpl`, which returns 1, and the pin in `legal_e2e_test.go` passes. An orchestrator that re-runs the gate literally will see that one sub check fail for this reason only.
2. **Commit grouping differs from the plan's tasks.** Most of Task 2 landed in the first commit (252167eb): the `publicface.go` wrappers, the `accounts.sql` delete change, the ceiling exclusion in `updates.sql` and all the Task 2 service and store tests. They share files and generated code with Task 1 and the single test file holds the moderator and delete cases, which would have failed in an earlier commit. The second commit (a9c7e360) holds only the My activity link and its test, under a different message than the plan's Task 2 message. The third commit is the Task 3 docs commit. No history was rewritten.
3. **One extra file.** `internal/api/handlers/activity_new_follower_test.go` is not in the plan's file list. The `fillUpdatesPart` test has to be in package `handlers` to reach the unexported function, while `updates_new_follower_test.go` is in `handlers_test`.
4. Task 3's full gate found no regression in earlier tasks, so there is no extra `fix` commit.

## Tests and checks

All database runs were against `p11_imq_exec`, created and dropped by this run (refused if it existed; dropped and recreated once before the final gate; dropped at the end). `DATABASE_URL` was set only inline through `env -i`.

- `env -i PATH HOME DATABASE_URL=postgres://localhost:5432/p11_imq_exec?sslmode=disable go test ./internal/store/ ./internal/service/ ./internal/api/handlers/ ./web/ -p 1 -count=1 -timeout 40m` on a fresh database: store ok (20.8s), service ok (35.5s), handlers ok (175.6s), web ok (1.7s). The same run passed before the docs commit as well.
- `env -u DATABASE_URL go test ./internal/service/ ./internal/api/handlers/ ./web/ -count=1`: all three ok (database tests skip cleanly).
- `node --test web/*.mjs`: 2190 tests, 2190 pass, 0 fail.
- `go build ./...` and `go vet ./...`: clean.
- `sqlc generate` after the last change: no diff in `internal/store/sqlc`.
- `docs/docs.go` first lines read `package docs`; `git diff --stat -- docs/` showed only the `UpdateWire` change (new enum value and `profile_path`).
- Other gate guards: terms version line and Policy date line each count 1; the mute line of the shared rule counts 3 in `updates.sql`; no long dash in any touched file (`accounts.sql` holds its 1 existing one, `swagger_test.go` its 3 existing ones).
- New tests: `TestFollowAccountWritesOneNewFollowerRow`, `TestNewFollowerRowShape`, `TestNewFollowerRowsStayOutOfTheCeiling` (store); `TestNewFollowerLineIsTheLockedWording`, `TestNewFollowerBellRow`, `TestNewFollowerRowGoesAwayWhenItStopsBeingTrue` (nine cases: unfollow, remove follower, remove all followers, block both ways, a block row beside an active follow, mute, account delete, username not clear), `TestNewFollowerRowComesBackOnce`, `TestNewFollowerRowHidesAListedModerator` (shows the plain querier would show the row), `TestNewFollowerRowIsNeverPushed` (service); `TestBellShowsANewFollowerRow`, `TestActivityUpdatesNewFollowerOpensTheProfile` (handlers); three follower row tests in `web/updates_test.mjs`. Amended with dated notes: `TestUpdateKindsClosed` (18 to 19), the Swagger enum pin, the Policy pin, `TestUpdatesScriptContract`.

## Deploy note

The live database is at schema 31. Migration 00032 must be applied (goose up, as an explicit step, never on boot) before this code serves traffic. `FollowAccount` writes `updates.actor_id` and the three bell reads select `u.actor_id`, so on schema 31 every `GET /api/updates` (every bell poll of every signed in person) would answer 500, not only Follow.

## Accepted edge

Opening the bell marks every row up to the newest shown id read, hidden ones included. A follower row that was hidden when the bell was opened (for example during a mute) comes back read when the follow or mute ends. That is quiet by design.

## Known Stubs

None.

## Threat Flags

None beyond the plan's threat model. All mitigations (T-imq-01 to T-imq-06) are implemented and tested.

## Self-Check: PASSED

- Migration, store test, service test, handler tests and this summary exist.
- Commits 252167eb, a9c7e360 and bf4c2484 are ancestors of HEAD.

## Orchestrator checks (2026-12-07)

- Merged into main as 7891c9a0 (no fast forward). main had moved to a5f7c848 since the base; both sides changed internal/store/queries/people.sql in separate places (FollowAccount here, SearchPublicPeople on main), and the merge was clean. `sqlc generate` after the merge left no diff.
- Full gate on the merge, fresh database p11_imq_gate (dropped after): go build and go vet clean, node --test 2190 pass 0 fail, go test ./... -p 1: 7539 PASS, 0 FAIL, 3 SKIP (TestGeocodeLive, TestOfficialLive, TestScreeningFixture, the usual three).
- Test copy (port 8784, database p9_owner_uat2) migrated to 32 and restarted on the merge. In WebKit the bell row for ravi.k reads "voter.a started following you" and is a link to /u/voter.a; a click on the laptop size and a tap on the phone size both open that profile.
- The owner saw the row and asked for it to go away without a reload after an unfollow; that is a separate change to the open bell.
- Deploy order: migrate the live database to 32 before this code serves there.
