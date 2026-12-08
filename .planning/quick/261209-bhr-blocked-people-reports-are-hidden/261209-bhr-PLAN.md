---
quick_id: 261209-bhr
slug: blocked-people-reports-are-hidden
date: 2026-12-09
type: quick
phase: quick-261209-bhr
plan: 01
wave: 1
depends_on: []
autonomous: true
requirements: [QUICK-261209-BHR]
files_modified:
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
  - web/templates/person.html.tmpl
  - web/static/js/person.js
  - web/static/js/comments.js
  - docs/TRUST-MODEL.md
  - docs/PUSH.md
  - .planning/phases/09-followable-reporter-profiles/09-CONTEXT.md
  - .planning/phases/09-followable-reporter-profiles/09-RESEARCH.md
  - .planning/phases/09-followable-reporter-profiles/09-UI-SPEC.md
---

# Quick 261209-bhr: a block hides the blocked person's reports

## Goal

Owner, 2026-12-09: "If we blocked it, just keep it hidden. We don't have to see it." This reverses the block half of 09-CONTEXT D-12 ("their reports still show in the feed"). The owner heard the safety argument for keeping them visible and chose to hide them, Critical reports included.

For a signed in reader V, every report whose poster is someone V blocked (person_blocks, blocker_id = V) is hidden from V everywhere V would come across it. One way only. Unblocking brings everything back. Trust counts, confirmations and what everyone else sees stay the same; moderator screens are unchanged; nobody is told; the You blocked profile page stays. The server decides, never the browser.

The poster is the account bound to the report's session (reports.session_id to sessions.account_id), the same join ReporterAccountsForReports makes. reports.request_account_id is not used.

## Surfaces

1. Nearby (GET /api/reports, every view; the map, the list and the Low data view all read it): a `reporter_blocked` column on ReportExtrasForReports, and Nearby skips the report.
2. A report link (?report=ID, Focus): classify answers the none view for a flagged candidate, so Focus answers unavailable, the answer a removed report gives. Timeline and Share follow Focus already.
3. Ended nearby (History) and the empty Active tab counts (RecentHistoryCounts): both now pass the reader to the extras read (they passed 0); RecentQuery gains ViewerAccountID and the handler fills it.
4. My votes (ActivityPageForAccount): skip the flagged voted report.
5. Muted reports list: a `reporter_blocked` column on MutedReportsForAccount; the row reads as no longer available and can still be unmuted.
6. Comments of the report (List, ListReplies): ErrReportNotFound, from the same single extras read that gives the count.
7. Bell: BellReportsToCheck leaves out reports whose poster the account blocked, so the ended report rule drops their rows from the list, the total and the red number (rows written before the block included, back on unblock). FollowedOpenReports gets a `reporter_blocked` column and Refresh treats it as muted, so no new row is written.
8. Phone notes: a `reporter_blocked` column on PushAccountHome; the worker skips the row as not_eligible whatever its kind, a Critical note included.
9. Words: the You blocked page line and the two Block boxes (profile and comment) said or implied their reports still show; they now say you will not see their reports.

Left alone on purpose: the public share page /r/{token} (it never reads a session by design), vote, flag, comment and mute writes by id, moderator screens, the own_* bell rows about the reader's own comment on such a report, and mute (unchanged).

## Tests

- `TestBlockHidesTheirReportsFromTheBlocker` (service, real database): Nearby in three views, Focus live, Critical and finished, Ended nearby, My votes, the Muted row, comments, replies and history for the blocker; a third person and the blocked person unaffected, trust unchanged; unblock restores.
- `TestBlockLeavesTheirReportsOutOfTheRecentCounts` (service, real database).
- `TestBlockHidesBellRowsAboutTheirReports`, `TestBlockWritesNoBellRowsAboutTheirReports`, `TestBlockStopsPhoneNotesAboutTheirReports` (service internal, real database, real worker).
- `TestBlockHidesTheirReportsOnTheFeedAndTheLink` (handler end to end over the real router): the Block route, the feed in three views, the report link, comments and history 404, a third person, one way, Unblock.
- Amend with dated comments: TestHistoryKeepsViewerStateFalse (extras now get the reader), TestBlockHidesCommentsFromBlocker (List now answers not found to the blocker), and the pinned words in web/person_contract_test.go, web/person_test.mjs, web/comments_contract_test.go, web/comments_test.mjs and person_page_e2e_test.go.
- Every new test is run against the base commit first and fails there.
- Databases: only p11_blockhide_* databases, made and dropped here.
