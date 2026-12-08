---
phase: quick-261209-bhr
plan: 01
subsystem: reads, bell and phone notes (block)
tags: [block, feed, focus, history, bell, push, d-12]
status: complete
requirements: [QUICK-261209-BHR]
plan_head_before: 906e7e426ffa328554935a608ca941bcf84460dc
plan_head_after: 5d61cb0a
commits: 3
actuals:
  tasks: 3
  commits: 3
key-files:
  created:
    - internal/service/blockhide_db_test.go
    - internal/service/blockhide_recent_db_test.go
    - internal/service/blockhide_notes_db_test.go
    - internal/api/handlers/blockhide_e2e_test.go
  modified:
    - internal/store/queries/reports.sql
    - internal/store/queries/updates.sql
    - internal/store/queries/push.sql
    - internal/store/queries/person_mutes.sql
    - internal/store/sqlc/reports.sql.go
    - internal/store/sqlc/updates.sql.go
    - internal/store/sqlc/push.sql.go
    - internal/store/sqlc/person_mutes.sql.go
    - internal/service/report.go
    - internal/service/historyread.go
    - internal/service/auth.go
    - internal/service/mutes.go
    - internal/service/comments.go
    - internal/service/updatesservice.go
    - internal/service/pushworker.go
    - internal/api/handlers/reports.go
    - internal/demo/memquerier.go
    - internal/service/viewer_state_test.go
    - internal/service/comments_block_test.go
    - internal/api/handlers/person_page_e2e_test.go
    - web/templates/person.html.tmpl
    - web/static/js/person.js
    - web/static/js/comments.js
    - web/person_contract_test.go
    - web/person_test.mjs
    - web/comments_contract_test.go
    - web/comments_test.mjs
    - docs/TRUST-MODEL.md
    - docs/PUSH.md
    - .planning/phases/09-followable-reporter-profiles/09-CONTEXT.md
    - .planning/phases/09-followable-reporter-profiles/09-RESEARCH.md
    - .planning/phases/09-followable-reporter-profiles/09-UI-SPEC.md
---

# Quick 261209-bhr: a block hides the blocked person's reports

Owner, 2026-12-09: "If we blocked it, just keep it hidden. We don't have to see it." Every report posted by someone the reader blocked is now hidden from the reader everywhere the reader would come across it, Critical reports included. It is one way, an unblock brings everything back, and nothing changes for anyone else. This reverses the block half of 09-CONTEXT D-12.

## Commits

| Task | Commit | Message |
| ---- | ------ | ------- |
| 1 | d6d6ad4e | fix(quick-261209-bhr): a block hides the blocked person's reports from the blocker |
| 2 | 5d61cb0a | fix(quick-261209-bhr): the block words say you will not see their reports |
| 3 | this commit | docs(quick-261209-bhr): D-12 amended, TRUST-MODEL, PUSH and the quick task record |

## What was built

The poster of a report is the account bound to its session (reports.session_id to sessions.account_id), the join ReporterAccountsForReports already makes; reports.request_account_id is not read. One `reporter_blocked` boolean column (an EXISTS on person_blocks with blocker_id = the reader) was added to reads that already run per reader, so no new round trip and no new Querier method: the many fakes and the Demo memquerier needed no change beyond a comment.

| Surface | How |
|---------|-----|
| Nearby, GET /api/reports, every view (map, list, Low data view) | ReportExtrasForReports.reporter_blocked; Nearby skips the report |
| Report link ?report=ID (Focus) | classify answers the none view, so Focus answers unavailable, the answer a removed report gives |
| Report history (timeline) and Share link | follow Focus already, so 404 |
| Ended nearby (History) and the empty Active tab counts | both now give the reader to the extras read (they gave 0); RecentQuery gains ViewerAccountID, filled by the handler |
| Profile list and follow note read | classify, as above (a blocked person's profile was already refused) |
| My votes (Activity) | skips the voted report |
| Muted reports list | MutedReportsForAccount.reporter_blocked; the row reads as no longer available, no words, still unmutable |
| Comments and replies of the report | ErrReportNotFound (404), from the same one extras read that gives the count |
| Bell list, total and red number | BellReportsToCheck leaves the report out, so the ended report rule drops its rows, written before the block or not; back on unblock |
| New bell rows | FollowedOpenReports.reporter_blocked; Refresh treats it as muted and writes nothing |
| Phone notes, every kind, Critical included | PushAccountHome.reporter_blocked; the worker skips the row as not_eligible at send time |
| Words | You blocked page: "You won't see their reports."; profile Block box: "You will not see their reports or comments."; comment Block box: "You will not see their reports or comments. They are not told." |

## Left alone on purpose

- The public share page /r/{token}: it never reads a session by design and shows what a stranger sees; its Sign in link leads into the app, where the link answers unavailable.
- Vote, flag, comment, like and mute writes by report id: no screen of the blocker reaches them once the report is hidden.
- Moderator screens, every trust count and every other person's view.
- The own_* bell rows (the reader's own report or comment, for example a moderator kept your comment), even when the comment sits on a blocked person's report; opening one answers not available.
- An old rolled up "more" row may still count events from before the block (it names no report).
- Mute: unchanged, a muted person's reports still show everywhere (TestMuteKeepsReportsVisible untouched).
- Side effect, intended: the comment count on Ended nearby rows now leaves out comments of people the reader blocked, the same count the feed and a report link give.

## Tests

- New, each run on the base commit 906e7e42 first and failing there: `TestBlockHidesTheirReportsFromTheBlocker`, `TestBlockLeavesTheirReportsOutOfTheRecentCounts` (compile fails on the base, new field), `TestBlockHidesBellRowsAboutTheirReports`, `TestBlockWritesNoBellRowsAboutTheirReports`, `TestBlockStopsPhoneNotesAboutTheirReports`, `TestBlockHidesTheirReportsOnTheFeedAndTheLink`.
- Amended with dated comments: `TestHistoryKeepsViewerStateFalse` (the extras read now gets the reader), `TestBlockHidesCommentsFromBlocker` (List answers not found to the blocker; the placeholder rule is still read from CommentsForReport), and the pinned words in web/person_contract_test.go, web/person_test.mjs, web/comments_contract_test.go, web/comments_test.mjs and person_page_e2e_test.go.
- Final gate at 5d61cb0a with these docs in the tree (disposable database p11_blockhide_gate): BUILD_OK, VET_OK, node pass 2274 fail 0, Go PASS 7692 FAIL 0 SKIP 3 (TestGeocodeLive, TestOfficialLive, TestScreeningFixture, the usual live and fixture skips), GATE_DONE.
- No swagger change: no wire field changed. No migration.
