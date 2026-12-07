---
quick_id: 261207-niy
slug: bell-comment-rows-name-the-person
date: 2026-12-07
type: quick
phase: quick-261207-niy
plan: 01
subsystem: bell, updates, comments
tags: [bell, comments, likes, notifications, migration-00034, swagger]
status: complete
requires: [261207-imq, 261207-mbh]
provides:
  - bell comment and reply rows that name the newest person behind them (BellRowPeople, NamedCommentLine)
  - the comment_liked bell row (migration 00034, LikeComment raising it in place)
affects: [internal/store, internal/service, internal/api/handlers, web/static/js/updates.js, docs]
key-files:
  created:
    - internal/store/migrations/00034_add_comment_liked_updates.sql
    - internal/store/updates_named_rows_test.go
    - internal/store/updates_comment_liked_test.go
    - internal/service/updates_named_rows_test.go
    - internal/service/updates_comment_liked_test.go
    - internal/api/handlers/updates_named_rows_test.go
    - internal/api/handlers/activity_comment_liked_test.go
  modified:
    - internal/store/queries/updates.sql
    - internal/store/queries/comments.sql
    - internal/service/updatesservice.go
    - internal/service/updatescopy.go
    - internal/service/publicface.go
    - internal/service/updates.go
    - internal/service/comments.go
    - internal/api/handlers/updates.go
    - internal/api/handlers/activity.go
    - web/static/js/updates.js
    - web/templates/legal_body.html.tmpl
    - docs/PUSH.md
    - docs/swagger.json
    - docs/swagger.yaml
    - docs/docs.go
decisions:
  - names are read at read time by one batched read per page (BellRowPeople), never stored
  - like row is one row per comment for its lifetime, raised in place inside LikeComment's own statement
  - like row shown only while true, by one rule repeated word for word in the three bell reads
  - no phone path touched: pushcopy.go, pushworker.go and push.sql are unchanged
plan_head_before: 003bea946f03aed2862ac94dea63529415f6466e
plan_head_after: 88c28d4188cb52ed6be99e43d80c1a85e31d50ce
commits: 3
actuals:
  tokens: 43600
  tasks: 3
  commits: 3
---

# Quick 261207-niy: bell comment rows name the person, and a like row

One line: a comment row reads "{username} commented on your report" (and replied, and liked) with
"and 1 other" or "and N others", and a like on your comment raises one bell row, bell only, shown only
while true.

## What was built

Task 1, commit 43aa0a84. `BellRowPeople` (updates.sql) answers for every comment and reply row of one
page the newest person the reader may see named and how many such people stand behind it. The window is
the comments seen after the largest read time of an earlier row of the same account, report and kind, and
not after the row's own read time. `PublicFaceQueries.BellRowPeople` fills `moderator_emails`.
`NamedCommentLine` holds the locked words; `List` sets `Event`, so the bell, My activity and the screen
reader label change together. Nobody nameable, or a finished Rescue report, keeps "New comment on your
report" and "New reply to your comment" and the row still shows.

Task 2, commit 68fa5818. Migration 00034 (`updates.comment_id`, kind `comment_liked`, four arm
`updates_more_shape`, `uq_updates_comment_liked`). `LikeComment` is now one statement: the like, and for a
like actually written the comment writer's one row, raised in place on every later like (new time, unread,
no longer removed). The like row rule is repeated word for word in `UpdatesForAccount`,
`CountUpdatesForAccount` and `UnreadUpdateCount`, so the red number equals the drawn rows. `comment_liked`
joins both ceiling exclusion lists and is the twentieth kind. The row opens
`/?report=R&comment=C` (plus `&thread=T`) from the bell and from My activity.

Task 3, commit 88c28d41. The locked Policy sentence on the likes bullet (terms version `2026-12-02` and
Policy date `2 December 2026` unchanged), PUSH.md, the Phase 8 D-16 amendment, Swagger
(`comment_liked`, `comment_id`, `thread_id`; `docs/docs.go` still `package docs`; the Swagger diff is only
the UpdateWire change).

## Gate

On a fresh database `p11_niy_exec` (created by this run, dropped after): `go build ./...`, `go vet ./...`,
`go test ./... -p 1 -count=1` all packages ok (handlers 168 s, service 37 s, store 24 s), `node --test
web/*.mjs` 2221 pass 0 fail, `go test ./web/` ok, `sqlc generate` leaves no diff, every guard grep of the
plan passes (the three mute lines of the like rule, `comment_liked` three or more times in 00034, two
`KIND_COMMENT_LIKED` in updates.js, no re-raise line without the removed-time clear, both ceiling lists,
`package docs`, the Policy sentence, the terms version and Policy date lines, no long dash in any touched
file, 3 dash lines in swagger_test.go as before). Task 1 and Task 2 DB gates also ran the whole store,
service, handlers and demo packages (not only the `-run` set) and were green before each commit, so Task 3
found no regression and needed no `fix(...)` commit.

## Deviations from Plan

**1. [Placement] The never pushed test is in `pushcomments_test.go`, not `updates_comment_liked_test.go`.**
`TestCommentLikedRowIsNeverPushed` needs `newPCRig` (package `service`, the dispatcher and a device), which
the plan's `service_test` file cannot reach. It sits beside `TestLikesNotifyNoPush`, a file the plan already
lists, so no file outside the plan was touched. It asserts first that the like row exists and shows unread
and named, then that one `SweepOnce` leaves push_outbox and the notifier pokes unchanged. The withheld and
finished Rescue cases are `TestCommentLikedRowOnWithheldAndFinishedReports` in the planned file.

**2. [Process] Tests were written with the code, not strictly before it.** The plan asked for red first.
Each test was run against the finished code and every one passed on the first or second run; the second run
fixed test setup only (a pending username fixture, a leftover block across subtests, a password hash
shape). The hide cases of the like rule are covered both at store level (every case, plus the restore) and
through the real service methods, so a missing rule line would fail them.

**3. [Rule 1 - test text] A dash escape.** A unicode escape for the en dash in
`TestNamedCommentLineIsTheLockedWording` was turned into the literal character by the editor; replaced
by `rune(0x2013)` and `rune(0x2014)` so no long dash is in the file.

No auth gates. No architectural change. `TestMigration00019`, which inserts a `comment_liked` row with no
comment id to prove an unknown kind is refused, still passes unchanged (the shape check refuses it with the
same code, 23514).

## Deploy note

Migration 00034 (after 00032 and mbh's 00033, if the live database is behind) must be applied with goose as
an explicit step, never on boot, before this code serves traffic: the three bell reads select and filter
`u.comment_id` and `LikeComment` writes it, so on an older schema every bell poll of every signed in person
and every like answers 500. Down is safe with like rows present (it deletes them first).

## Accepted edges (as planned)

- A comment written in the same instant as a read mark can count on the older row and leave the new row
  with nobody to name; it then keeps today's words, never a wrong name.
- The first comment row after a report is unmuted has no lower bound, so comments written while the report
  was muted can raise its "and N others" count; the name is never wrong.
- A listed moderator's like can raise the like row (the service writes over the plain Queries); the read
  rule never names them, so the row then names another liker or stays hidden.
- A like taken back between the list read and the names read drops that like row from that one answer; the
  next poll agrees.

## Note for the owner

The bell now tells a comment's writer who liked it, which no screen showed before. The Policy likes bullet
says so ("When you like someone's comment, Pinalert tells them in the bell with your username, never on
their phone"). It is bell only: never a phone note, never in the push outbox, never counted toward the
hourly limit of report changes.

## Known Stubs

None.

## Threat Flags

None beyond the plan's threat model (T-niy-01 to T-niy-08 are covered by the tests named in the plan).

## Self-Check: PASSED

Files and commits checked: the seven created files exist, `git merge-base --is-ancestor` finds 43aa0a84,
68fa5818 and 88c28d41 in HEAD, `p11_niy_exec` was dropped, STATE.md, ROADMAP.md and REQUIREMENTS.md are
untouched, nothing was pushed.

## Orchestrator checks (2026-12-07)

- Merged into main with --no-ff at a86472bb.
- Full gate on a fresh database (p11_niy_gate, created and dropped) at a86472bb: go build and go vet clean; node --test web/*.mjs 2225 pass, 0 fail; go test ./... -p 1 -count=1 exit 0, 7613 PASS, 0 FAIL, 3 SKIP (the usual live and fixture skips).
- The test copy's database migrated to 34 with cmd/migrate; the copy rebuilt from a86472bb. A test account's bell answer reads "testingg commented on your report" for its comment row.
- Owner look on the test copy (replied and liked rows): asked for, not yet answered.
- Deploy: the live database needs migrations 00032, 00033 and 00034 before this code serves traffic.
