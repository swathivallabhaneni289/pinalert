---
phase: quick-261207-sz9
plan: 01
subsystem: bell (updates list)
tags: [bell, updates, ended-report, read-time-hide, trust-02]
status: complete
requirements: [QUICK-261207-SZ9]
plan_head_before: 111e423077d2e6d03eebd6e9238e9545c15a7648
plan_head_after: 33be1268
commits: 3
actuals:
  tokens: 90000
  tasks: 3
  commits: 3
key-files:
  created:
    - internal/api/handlers/updates_ended_e2e_test.go
    - internal/store/updates_ended_test.go
    - internal/service/updates_ended_test.go
    - internal/service/updates_ended_fake_test.go
  modified:
    - internal/store/queries/updates.sql
    - internal/store/sqlc/updates.sql.go
    - internal/service/updatesservice.go
    - internal/service/updatescopy.go
    - internal/service/updatesservice_test.go
    - internal/service/updatesfollow_test.go
    - internal/store/updates_test.go
    - internal/store/updates_dismiss_test.go
    - internal/api/handlers/updates.go
    - docs/swagger.json
    - docs/swagger.yaml
    - docs/docs.go
    - docs/PUSH.md
    - .planning/phases/03.2-in-app-updates-and-trusted-reporter-alerts/03.2-CONTEXT.md
---

# Quick 261207-sz9: bell rows about a report that has ended drop out

Owner, 2026-12-07, about a "Fades in about an hour" row on a report that had expired: "i think the notifications if they're no longer available they should disappear". A bell row about a report that has faded, been resolved, held, removed or gone is now left out of the bell list, the red number and My activity's Updates list. It is a read time hide, never a delete, so an Undo, a restore or a passed check brings the rows back.

## Commits

| Task | Commit | Message |
| ---- | ------ | ------- |
| 1 | d085230c | feat(quick-261207-sz9): bell rows about an ended report leave the bell |
| 2 | 1032e495 | test(quick-261207-sz9): every kind and every way a report ends, with the counts |
| 3 | 33be1268 | docs(quick-261207-sz9): Swagger, PUSH.md and the 3.2 note for bell rows about ended reports |

No fix commits were needed.

## What was built

- `BellReportsToCheck` (updates.sql): the reports behind the account's rows of the 7 day window, newest row first, capped at 200, through `idx_updates_account_created` and `reports_pkey`. Expiry is the only time test in SQL (fed with List's own now); a resolved row keeps its expired report as a candidate.
- The ended report rule, word for word in `UpdatesForAccount`, `CountUpdatesForAccount` and `UnreadUpdateCount`, right after the removed row line: a row passes when it has no report, is one of the nine own report or comment kinds, names a report in `live_report_ids`, or is a resolved row naming a report in `resolved_report_ids`.
- `List` (updatesservice.go) asks `bellReportStates`, which resolves each candidate with `Resolve` (moderation state set in the function's own body) and `ViewOf` exactly as the feed does: Active or Disputed goes to live, Resolved to resolved, held, removed, past and missing to neither. Both lists are non nil and go unchanged to the three reads. `bellReportFacts` reads each report once per request; the page's own reports only add a second round for reports round 1 did not cover. The render loop is unchanged.
- No SQL decides a report's visibility (TRUST-02), no DELETE or UPDATE was added, no JavaScript or CSS changed, no migration.
- Swagger text for `GET /api/updates`, one sentence in PUSH.md (line 98) and an amendment under Q1 in the Phase 3.2 CONTEXT.

## Per kind result (decision 4)

| Kind | Line it shows | After its report ends |
|------|---------------|-----------------------|
| reached_live | Now confirmed | drops |
| hidden | Now disputed | drops (deliberate change: its news is about a live report, since a disputed report is still in the feed) |
| resolved | Marked resolved | stays while the report is resolved (any expiry) or open again; drops when held, removed or gone, or faded after an Undo |
| fading | Fades in about an hour | drops (the owner's case) |
| reliable_nearby | Reported nearby by a Reliable reporter. | drops |
| followed_posted | {username} posted a report. | drops |
| comment_on_yours, reply_to_yours | New comment / reply | drops |
| comment_liked (niy) | liked your comment | drops automatically, not on the kept list |
| own_shown, own_review, own_kept, own_removed, own_restored, own_stays_removed, own_looked_at | own report lines | stay |
| own_comment_kept, own_comment_removed | own comment lines | stay |
| new_follower, more | no report | unaffected |

## Tests

- Tracer `TestBellRowAboutAnEndedReportLeaves` (HTTP): the fading and reached_live rows leave the answer, the red number and My activity when the report fades, return when it is live again, and b's stored rows never change.
- `TestEndedReportRuleInTheThreeReads`, `TestBellReportsToCheck` (store, real database): the rule per kind and per list, nil lists, counts equal the drawn rows, the candidate read's order, cap, window, dismissed rows and account scoping.
- `TestBellRowsLeaveWhenTheReportEnds` (service, real database, real Resolve): faded and live again, resolved then Undo, resolved then faded, faded after an Undo, removed then restored, resolved then removed, held low, held critical (still shown), disputed. Total and Unread equal the drawn rows at every step. The comment_liked subtest skips until quick 261207-niy adds the kind.
- Fake tests: one resolution feeds all three reads with non nil lists, each report is read once, the candidate read error is wrapped, and a source pin keeps every own kind on the kept list (built on the Go lists, never on a count of dropped kinds).

## Old tests amended (dated owner notes in each)

- `internal/store/updates_dismiss_test.go`, `dismissRows` and `dismissCounts`: now pass the live list from `BellReportsToCheck`, because the reads show a report row only when the caller names its report live.
- `internal/store/updates_test.go`, `TestUnreadCountCapped`: the four reads pass the one report as live.
- `internal/service/updatesfollow_test.go`, `TestFollowBellFinishedReportDropsName`: the two follow notes no longer read as gone, they leave the list; Unread and Total are each two lower.

The full gate found no other old test needing a change.

## Gate (fresh p11_sz9_exec, dropped afterwards)

- `go build ./...` and `go vet ./...`: clean.
- `node --test web/*.mjs`: 2222 pass, 0 fail, about 2.4 s.
- `go test ./... -p 1 -count=1`: 22 packages ok, 0 failures.
- `sqlc generate`: no diff. `swag init`: only the GetUpdates description changed in the three docs files, `package docs` kept. No long dashes in any touched file.

## Accepted edges (decision 9)

- Opening the bell marks every row up to the newest shown id read, hidden ones included, and Clear all clears hidden ones too: a row hidden at that moment comes back read after an Undo or restore, or stays cleared.
- A row written by another request between `BellReportsToCheck` and the three reads is missing from that one answer and shows on the next poll.
- Beyond 200 distinct reports behind one account's rows in the window, rows about the oldest unchecked reports are left out (fail closed); the counts still agree.
- The rolled up "And N more" row has no report and stays even if every change it counts was about an ended report.
- Each poll's batched report reads now cover up to 200 candidate reports instead of about 10 page reports.
- The `UpdateWire.Available` field comment (updates.go) still names held, removed or gone reports. Left as is on purpose, to keep clear of niy's UpdateWire edits.

## Out of scope (decision 10)

A followed_posted row on a report that is still live, whose follow has ended or whose person can no longer be named, keeps reading "This report is no longer available". That is the follow rule, not the report ending; a follow up quick task can move it into the reads the imq way.

## Merge notes for quick 261207-niy

Hunks stayed where `rebase_with_niy` puts them. updates.sql: header paragraph in UpdatesForAccount between the "from the report's current facts at read time." line and the imq paragraph; five line rule after each `u.dismissed_at IS NULL` line of the three reads; `BellReportsToCheck` before `ReportsForUpdates`. updatesservice.go: const after `updatesCeilingWindow`, interface line after `ReporterAccountsForReports`, the type and methods after `timePtr`. Never hand merge `internal/store/sqlc/updates.sql.go` or the docs files: resolve updates.sql, run `sqlc generate`, then `swag init -g internal/api/router.go -o docs` (check `package docs`). The `comment_liked` subtest of `TestBellRowsLeaveWhenTheReportEnds` inserts a row with only account, report, kind and time; if niy's like row needs more columns the subtest skips with a message, so check it ran once niy has merged.

## Deploy note

No migration. The live database needs 00032 and 00033 (imq and mbh) before this code serves, as before; this task adds nothing to that.

## Deviations from Plan

None. The plan's line numbers were off by a few lines against this tree, so anchors were found by their quoted text, as the plan allows.

## Self-Check: PASSED

Files created exist, the three commits are ancestors of HEAD, p11_sz9_exec is dropped.

## Orchestrator checks (2026-12-07)

- sz9 merged at 3293639d on top of quick 261207-niy (conflicts in the fake querier's fields and in internal/store/sqlc/updates.sql.go; the fake keeps both, sqlc generate and swag init were rerun on the merged sources, docs.go still package docs). Four niy tests assumed rows about finished or withheld reports still show; fixed in c71f00fa (the like rule store test passes the live reports; the finished Rescue comment row and the like rows on withheld and finished reports now want no row; the like case of TestBellRowsLeaveWhenTheReportEnds moved to the like test, which has a real comment and liker).
- td2 merged at 56bc2a73 with no conflicts.
- Full gate on a fresh database (p11_td2_gate, created and dropped) at 56bc2a73: go build and go vet clean; node --test web/*.mjs 2241 pass, 0 fail; go test ./... -p 1 -count=1 exit 0, 7634 PASS, 0 FAIL, 3 SKIP (the usual live and fixture skips).
- The test copy runs 56bc2a73. A test account whose rows were all about faded reports now gets an empty bell answer; its stored rows are untouched.
- Owner look on the test copy: asked for, not yet answered.
