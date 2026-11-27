---
quick_id: 261127-kn7
slug: moderators-can-send-a-short-message-and-
date: 2026-11-27
status: complete
subsystem: moderation
tags: [moderation, messages, history, bell, policy]
key-files:
  created:
    - internal/store/migrations/00029_add_moderator_messages.sql
    - internal/store/queries/decision_history.sql
    - internal/service/modmessage.go
    - internal/service/decisionhistory.go
    - internal/store/sqlc/decision_history.sql.go
    - web/moderate_message_test.mjs
    - web/moderate_history_test.mjs
    - web/moderate_message_contract_test.go
    - web/moderate_history_contract_test.go
  modified:
    - internal/store/queries/moderation.sql
    - internal/store/queries/comment_moderation.sql
    - internal/store/queries/review_asks.sql
    - internal/service/moderation.go
    - internal/service/commentmoderation.go
    - internal/service/updates.go
    - internal/service/updatescopy.go
    - internal/service/updatesservice.go
    - internal/service/reviewask.go
    - internal/api/router.go
    - internal/api/handlers/moderation.go
    - internal/api/handlers/updates.go
    - internal/api/handlers/reviewask.go
    - internal/api/handlers/activity.go
    - web/static/js/moderate.js
    - web/static/js/mod-back.js
    - web/static/js/updates.js
    - web/static/css/moderate.css
    - web/static/css/updates.css
    - web/templates/moderate.html.tmpl
    - web/templates/review_ask_box.html.tmpl
    - web/templates/profile.html.tmpl
    - web/templates/legal_body.html.tmpl
    - docs/MODERATION.md
    - docs/swagger.json, docs/swagger.yaml, docs/docs.go (generated)
plan_head_before: 82c056b5
plan_head_after: 36fc3975
actuals:
  tasks: 4
  commits: 7
---

# Quick 261127-kn7: a moderator message on every decision, the owner's list names, and History by day

One optional message of up to 280 letters on every moderator decision (report Keep, Remove,
Restore, Keep removed; comment Keep and Remove; changes made from History), screened by the built
in word check, stored apart from the audit rows, and shown only to the person who posted, marked
"From a moderator: " in their bell, full updates list and review ask box; the menu reads the
owner's names; and a History part lists every decision of one India day with a date box, Previous
day and Next day, where a report can be removed or restored and a kept comment removed.

## Commits

| Commit | What |
|---|---|
| 3a5ef584 | feat: report decisions carry an optional message for the author (migration 00029, all server code incl. the comment side, swagger, report tests and the tracer) |
| a6a29a64 | feat: comment decisions carry an optional message for the writer (comment store, service and end to end tests) |
| 6b10b2f5 | feat: the server keeps a History of decisions by day for moderators |
| 2fca2bbe | docs: Policy and notes for the moderator's message and History |
| 184cebee | feat: the owner's list names, a message box on every decision, and the author's pages show the message |
| 6048119c | feat: the moderator screen keeps a History by day, and a decision can be changed there |
| 36fc3975 | test: the writer's no-message check follows the comment switch |

## The open owner choice (comment Remove without a message)

Built as the plan says: a comment Keep or Remove with no message tells the writer nothing, as
before. The one switch is the constant `CommentRemoveTellsWriterWithoutMessage` (false) in
`internal/service/commentmoderation.go`, read only by `ownCommentUpdateFor` there. Setting it to
true makes every comment Remove write `own_comment_removed` for the writer (with no message line
when there is none). `TestKn7CommentDecisionsTellTheWriterOnlyWithAMessage` (service) and
`TestKn7CommentMessagesReachTheWriter` (end to end) both follow the constant, so flipping it needs
no test change; the Policy would then need one sentence.

## Gates

### Task 1 and 2 (server)

All gates met: migration tail 00029; `moderator_message,omitempty` 1 in updates.go and 1 in
reviewask.go; `own_comment_removed` 1 in updates.go; `From a moderator: ` 1 in profile.html.tmpl;
`.urow__message` 1; no push file reads the message (0); push.sql names no new kind (0); the nine
kind ON CONFLICT list 2 in moderation.sql and 1 in comment_moderation.sql, the six kind list 0;
swagger.json `moderator_message` 2, `own_comment_kept` 1, `moderation` 0, the license line 1; a
second `swag init` after Task 2 left the docs unchanged; `/api/moderation/history` 1 in router.go;
`Asia/Kolkata` 2 in decisionhistory.go; both Policy sentences 1 each; `30 days` stays 1;
`CurrentTermsVersion = "2026-11-23"` and `policyLastUpdated = "23 November 2026"` 1 each;
`### Messages to the author and History (since 2026-11-27)` 1. The tracer
`TestKn7MessageReachesTheAuthor` passed first, alone (count 1).

### Task 3 kcd re-measure (start value beside the plan's HEAD value)

| Gate | Plan HEAD | Measured at start | End |
|---|---|---|---|
| label in moderate.html.tmpl | 0 | 0 | 1 |
| quoted label in moderate.js | 0 | 0 | 1 |
| `.mod-message__counter` in moderate.css | 0 | 0 | 1 |
| `>Asked to look again`, `>Not checked yet`, `>Flagged by word check`, `>Flagged comments` | 0 each | 0 each | 2 each |
| old names as text | 8 | 8 | 0 |
| old empty lines | 4 | 4 | 0 |
| `id="review-ask-message"` | 0 | 0 | 1 |
| `'From a moderator: '` in updates.js | 0 | 0 | 1 |

Anchors: every function the step names was there under its name, and the template's menu rows,
h2s, `#mod-remove-confirm`, `#mod-remove-reasons` and the Cancel and Remove row were there.

### Task 4 kcd re-measure

All Task 4 gates measured 0 at start as the plan says (the History address, the menu row, the
view, `type="date"`, the Day label, the two buttons, `mod-menu-count-history`, the count on the
row's line, `'removed', 'history', 'find'` in both files, `.mod-history__decision`). The `PARTS`
pre-image `'removed', 'find'` was 1 in moderate.js and 1 in mod-back.js. End values: 1, 1, 1, 1,
1, 2, 0, 0, 1 and 1, 1. Every named anchor was there except `whyLine`, which kcd removed (see
Deviations). No long dash was added anywhere since 82c056b5 (count 0).

### Full gate (after the last code commit, fresh database p9_kn7_go, dropped after)

Run at 6048119c. The later commit 36fc3975 changes one test assertion only; its two comment
tests and the service twin were run again on a fresh p9_kn7_t1 (pass) and it was dropped.


- `go build ./...` and `go vet ./...`: clean.
- `node --test web/*.mjs`: 1914 tests, 1914 pass, 0 fail, 0 skipped.
- `go test ./... -p 1 -count=1 -v` under `env -i`: exit 0, 22 packages ok, --- PASS 7314, --- FAIL 0, --- SKIP 3 (TestGeocodeLive, TestOfficialLive and TestScreeningFixture, by design).
- Log: /private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/kn7/build/go-test.log

## Live look (port 8941, p9_kn7_live seeded by cmd/seedprofiles, dropped after)

Playwright WebKit, 390x844 touch light, 1280x800 dark and 320x568 once, as ravi.k and anita.r
(moderators), new.reporter and private.one (authors) and voter.b (comment writer), all made up.
Decisions were made through the app's own API; one was moved to 2026-11-25 by SQL. Results:

- The menu reads Flagged by people, Flagged by word check, Flagged comments, Asked to look again,
  Not checked yet, Removed, History, Find a report, Ratings.
- An Asked to look again item and a found report show the field before the buttons; 240 typed
  shows "40 left"; Remove report opens Why remove? holding the same 240 letters with "40 left";
  "idiot" there is refused with the harassment sentence, the box stays open with focus on the
  field. At 320x568 the box fits (top 56, bottom 512) with no inner scroll needed.
- History opens on `?part=history&day=2026-11-27` with four cards (one per decision, space
  between, the message cut to one line); Previous day twice reaches 2026-11-25 with its one card;
  the date box back to today works. Items: a removed comment has no button, a kept comment offers
  Remove comment, a removed report offers Restore, a kept report offers Remove report; Back
  returns to the list on that day and Forward reopens the item.
- The author's full list and bell show "From a moderator: Thanks, we looked and it stays up." on
  the looked at row; private.one's removed row, bell and review ask box show the removal message;
  the writer's full list and bell show both comment messages.
- Nothing scrolled sideways in any shot; focus landed on the title, the field or the item name as
  designed.

Screenshots (scratch only, none in the repo):
/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/kn7/build/live/shots/

## Deviations

1. **[Rule 3] Commit split.** The plan's first commit was the report parts only, but
   updatesservice.go, handlers/moderation.go, router.go and modmessage.go carry both report and
   comment code, so a report only tree would not build. Commit 1 holds all the code plus the report
   tests; commit 2 holds the comment tests.
2. **[Rule 1] `DecisionHistoryFirstAt` returns two columns.** sqlc reads a `::timestamptz`
   result as a plain `time.Time`, which cannot take NULL, so the query returns `has_decision` and
   `first_at` (now() when there is none) instead of one NULL.
3. **[Rule 1] TestMigration00029 closes its database in the cleanup.** A deferred Close ran before
   `t.Cleanup` and left the cleanup's deletes undone, so a second run on the same database failed.
   The older migration tests keep their pattern.
4. **[Rule 3] testutil.Truncate** names the two new tables (`TestMigrationsTruncateListsEveryTable`
   pins it).
5. **kcd rewrites (Task 3 and 4 re-measure rule).** kcd's type floor
   (`TestKcdTypeFloor`) allows the label size only for its four quiet parts, so the field's label,
   the counter, the date box label and the card message are body size (the plan said label size).
   kcd's `whyLine` is gone; the History decision block shows the reason as kcd's label
   (`buildTags(REMOVED_WHY_NAME, ...)`, "Why it was removed") instead of a "Why: False" line.
6. **buildRow's signature** became `buildRow(report, listKey, lists, opts)`; the five contract
   tests that find it by signature were amended with dated notes. Other dated amendments:
   addEventListener counts 8 to 10 (the input listener and the date box change), the section,
   heading and part Back counts for History, the kcd item order (the field before the buttons),
   `TestModerateRemoveIsConfirmed` (the box closes on the answer), the Remove test of
   moderate_remove_test.mjs, the Policy order pin in review_ask_contract_test.go, the swagger kind
   enum, `TestUpdateKindsClosed`, the names pins and mod_back_test WORDS. No privacy, two
   moderator or 404 pin was weakened; `TestModeratorAuditRow` is unchanged.
7. **The review ask box message element is optional in updates.js**, so the bell still opens the
   box on a page drawn from an older template (the updates node harness gained the element with a
   dated note).
8. **The SUMMARY is not committed**, as the orchestrator asked (the plan said commit it).

## For the owner to judge

- The comment Remove choice above (`CommentRemoveTellsWriterWithoutMessage`).
- A History item of a removed report shows the newest decision line from Find ("Removed by Ravi
  Kumar" and its reason label) and then the History decision block, which for the newest decision
  repeats the same words.
- Everything listed under "For the owner to judge" in the plan stands as built.
- Two node checks of the plan are not pinned: Previous day off on the first day, and Back or
  Forward into History reading again only when the day differs or History is stale (the menu
  path is covered).
- Phone checks not done in the iPhone simulator (not cleared for this run): the native date
  picker of the Day box on iPhone Safari, and the Why remove? box with the keyboard up.

## Self-Check

All files in key-files exist and all seven commits are ancestors of HEAD (checked with
`git merge-base --is-ancestor`).

## Self-Check: PASSED

## Review

Nine findings were checked against the code. Eight are fixed in one commit, `25c1b143`
(`fix(quick-261127-kn7): review fixes, the History date box, reads in order and the refused
message line`). Findings 1, 3, 4, 6 and 7 each have a new node test that failed on the old moderate.js and passes now. Finding 5 is itself a new end to end test; it passes on unchanged server code, as it should, since nothing leaks. Findings 2 (a template comment) and 8 (a CSS rule) have no test. One finding is left as designed.

| # | Finding | Outcome |
|---|---|---|
| 1 | Date box: typing part by part is thrown away, answers land out of order, quick Previous day taps ask twice (warning) | **Confirmed live** in Chromium on the old build: typing "2" then "5" into the day part put the box back to 27 and never read 25. **Fixed.** While the box has focus, `setHistoryDayControls` and `goDay` leave a half typed or out of range value alone. A blur listener (`onHistoryDayBlur`) opens a whole day still in the box, whichever of change and blur the browser fires first, or puts the box back. `loadHistory` numbers each read (`historyAskSeq`); an earlier answer is dropped and its promise settles with the last one. Previous day, Next day and the "same day" check step from `historyTargetDay()`, the day asked for. After the fix, in Chromium "2" kept 11/02 and "5" read 25. In WebKit, change came only on leaving the box and the blur path opened the day. |
| 2 | Template note on the wrong box (nit) | **Fixed.** The sentence moved from the `#mod-ratings-confirm` comment to the `#mod-remove-confirm` comment, with a dated note. |
| 3 | Stale `historyFound` after a decision elsewhere (nit) | **Confirmed by reading.** The menu path calls `go()` and never `route`, so clearing it in `route` alone would miss the case. **Fixed in `actionDone`:** every report decision drops it, and a decision from the History item then sets its own fresh answer. |
| 4 | Back or Forward to a History item while a read runs loses the item (nit) | **Fixed.** `historyLoading` is now the read's promise. `route` waits on a read already running for that day, then routes again. `applyHistory` keeps the item from the address while `current.item` is null. |
| 5 | Cross-account check only after a Remove (nit, test gap) | **Fixed.** The loop became `kn7NoOtherSees`, with per-client modes. The new `TestKn7NobodyElseSeesAMessageOnAShowingReport` checks a report Keep and a comment Keep with messages while the report is showing. It first confirms that the public pages show the report and the comment, so a leak would be seen. The writer and the author read only the public paths for their own message. |
| 6 | A refused message line on an item sits after the buttons, often off a phone screen (warning) | **Fixed.** `showRefusedUnderField` moves the line right under the message field, gives the field focus and scrolls the line into view (`block: 'nearest'`). Other failures stay after the buttons. Measured in WebKit at 320x640 on a History item, after the scroll: field 434..524, line 568..640, button 664..708, so the line ends at the bottom edge (the probe's strict in view check still said false). Before the scroll it was at 599..671, partly below the screen. The iPhone keyboard case was not checked. |
| 7 | "N of M" stale after a decision from a History item (nit) | **Fixed.** `refreshHistoryPlace` rewrites only the place text once History is read again. The item is not drawn again, so focus and typed words stay. |
| 8 | No focus ring on the WebKit date box (nit) | **Fixed.** `.mod-history-day input:focus` gets the house 2px ring. WebKit with Shift+Tab from Previous day now shows a solid 2px ring. |
| 9 | Already handled drops the slower tab's typed words (observation) | **Left as designed.** The reviewer marked it optional, and moving on after Already handled is the agreed design. No wording was changed unasked. |

Test pins amended with dated notes: the two `addEventListener(` counts in
`web/moderate_contract_test.go` go from 10 to 11 (the date box blur). The node test
`moderate_history_test.mjs` gained four `kn7 review` tests, and `moderate_message_test.mjs`
gained one. The old reset test is unchanged and still passes: it fires change without focus.

**Comment Remove without a message (open owner choice).** This is unchanged: the writer is not told. The
one switch is still the constant `CommentRemoveTellsWriterWithoutMessage` (false) in
`internal/service/commentmoderation.go` (line 279), read only by `ownCommentUpdateFor`.

**Gate at 25c1b143.** Each run used its own fresh database, `p9_kn7_fix_e2e` or `p9_kn7_fix_live`. Both were dropped.
- `node --test web/*.mjs`: 1919 tests, 1919 pass.
- `go build ./...` and `go vet ./...`: clean.
- `go test ./web/...`: ok.
- `go test ./internal/api/... -p 1 -count=1 -v` under `env -i`: exit 0, no FAIL, no SKIP.
- The full repo suite was not run again, because no server code changed.

**Live check.** Port 8945, `p9_kn7_fix_live` seeded by cmd/seedprofiles, ravi.k as the moderator,
Playwright Chromium and WebKit. No screenshots were taken. Not checked: real Mac Safari and the iPhone
Simulator, including the iPhone keyboard covering the line.
