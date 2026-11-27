---
quick_id: 261127-qub
slug: removing-a-comment-asks-why-like-a-repor
date: 2026-11-27
type: quick
must_haves:
  truths:
    - "Remove comment, on a Flagged comments item and on a History item of a kept comment, opens the same Why remove? box a report Remove opens: the five choices Spam, Abusive, False, Dangerous, Other, one of which must be picked, and the optional message field holding the words typed on the item; Cancel and Escape put the words back; nothing is sent until Remove in the box"
    - "The comment remove route needs one of the five reasons, with the same field name and the same 400 Pick a reason. answer as the report route, and changes nothing without one; Busy, the refusal lines (word check, 280 letters) and 409 Already handled behave as on the report path"
    - "The reason is stored on the comment's audit row (only a Remove carries one) and as the comment's current removal reason; rows written before stay empty"
    - "Every comment Remove tells its writer in the bell, with the reason as Why: Spam (the words the report review box uses) and, when there is one, From a moderator: and the message; the bell row, its accessible name and /profile?part=updates all show it; nobody else, no public page and no phone note ever carries it, and no moderator or flagger name reaches the writer"
    - "A comment Remove card and item in History show its reason under Why it was removed, as report Remove cards do"
    - "The Policy says a removed comment's writer is told why; policyLastUpdated and CurrentTermsVersion do not move"
    - "Reports behave exactly as before"
  artifacts:
    - path: internal/store/migrations/00030_add_comment_removal_reasons.sql
      provides: "comment_moderation_actions.reason and comments.removed_reason with their checks, Up and Down"
    - path: internal/service/commentmoderation.go
      provides: "Remove and RemoveWithMessage take a RemovalReason; CommentRemoveTellsWriterWithoutMessage is true"
    - path: internal/api/handlers/moderation.go
      provides: "the comment remove route reads reason, seen_action and message like the report route"
    - path: internal/service/updatesservice.go
      provides: "UpdateItem.Why on the writer's own_comment_removed row"
    - path: web/static/js/moderate.js
      provides: "Remove comment opens the Why remove? box and its Remove sends the comment remove with the reason"
  key_links:
    - from: web/static/js/moderate.js
      to: internal/api/handlers/moderation.go
      via: "POST /api/moderation/comments/{id}/remove with reason, seen_action and message"
    - from: internal/service/commentmoderation.go
      to: internal/store/queries/comment_moderation.sql
      via: "RemoveComment stores removed_reason; InsertCommentModerationAction stores reason; InsertOwnCommentUpdate on every Remove"
    - from: internal/service/updatesservice.go
      to: internal/store/queries/comment_moderation.sql
      via: "CommentModeratorMessagesForAccount selects a.reason; the own_comment_removed row takes RemovalWhyLine of the matching decision"
    - from: web/static/js/updates.js
      to: internal/api/handlers/updates.go
      via: "UpdateWire.why"
---

# Removing a comment asks why, like a report, and always tells its writer

## Why

Owner on 2026-11-27, on the moderator screen, after quick 261127-kn7: "yes and when i remove it
should give me a text box for the moderator to explain why or like maybe multiple choice of why i
removed that".

- The "yes" answers kn7's open choice: should a comment's writer get a bell note when a moderator
  removes their comment without writing a message? Yes.
- The "text box ... or multiple choice": a report Remove already opens the Why remove? box with
  five choices and an optional message (quick 261118-rz6 and kn7). A comment Remove today sends at
  once, with no reason and no box. Comments get the same box.
- The owner delegates design polish, and the rule is fix only what is asked: reports keep their
  behaviour exactly, and nothing else moves. Same on phone and laptop.

## Today (checked 2026-11-27 on comment-why-261127 at 330bfc28)

- Migrations end at 00029_add_moderator_messages.sql here and in every other worktree (no 0003x
  file anywhere), so **00030 is the next free number**.
- `comment_moderation_actions` (00018): id, comment_id, moderator_account_id, action (keep,
  remove), created_at. No reason column. `comments.moderation_state` is clear, pending or removed;
  no reason column. Messages live in `comment_moderation_action_messages` (00029).
- **Comments cannot be restored.** `KeepComment` and `RemoveComment` never touch a removed
  comment and `CommentModerationService.act` answers ErrAlreadyHandled for one. So the new
  `comments.removed_reason` is set once and never cleared; do not invent a Restore.
- The comment worker (`internal/service/commentworker.go`, `FinishCommentCheck`) also sets
  `removed` on a reject verdict, with no reason. It stays untouched: its removed comments keep an
  empty reason, which the new checks allow.
- Reports: `RemovalReason`, `RemovalReasons` (spam, abusive, false, dangerous, other),
  `ModeratorValid`, `RemovalReasonLabel`, `RemovalWhyLine` ("Why: Spam"),
  `ErrRemovalReasonMissing` and `RemovalReasonMessage` ("Pick a reason.") in
  internal/service/moderation.go. `ModerationService.RemoveWithMessage` checks the reason first,
  then screens the message, then acts.
- The handlers (internal/api/handlers/moderation.go): `modRemoveReason` reads the report Remove
  body `{reason, seen_action, message}` with `DisallowUnknownFields`, answers 400 on field body
  ("Request body is missing or malformed.") for a missing or malformed body and 400 on field
  reason (`RemovalReasonMessage`) for a reason that is not one of the five. `modCommentAct` reads
  both comment routes through `modDecision` (`{seen_action, message}`, unknown keys refused), so
  today a `reason` key on comment remove is a 400. Order in both: `modGuard` (404 for everyone but
  a moderator), then the id, then the body. The comment routes carry no swag directives.
- `CommentModerationService.Remove(ctx, moderatorID, commentID)` and
  `RemoveWithMessage(ctx, moderatorID, commentID, message)`. `ownCommentUpdateFor` gives
  own_comment_removed only with a message unless `CommentRemoveTellsWriterWithoutMessage` (false)
  is true. [HEAD: `grep -c 'CommentRemoveTellsWriterWithoutMessage = false'
  internal/service/commentmoderation.go` = 1]
- The writer's row: `UpdatesService.List`, the `kind.IsOwnComment()` branch, sets Event
  (`OwnCommentLine`) and `ModeratorMessage` from `pickRowMessage(commentDecisions, ...)`;
  `moderatorMessagesForPage` reads `CommentModeratorMessagesForAccount` (report_id, action,
  created_at, message). `pickRowMessage` is pinned by `TestKn7PickRowMessage`.
  `UpdateWire` (internal/api/handlers/updates.go) has `moderator_message` and no `why`
  [HEAD: `grep -c 'json:"why' internal/api/handlers/updates.go` = 0]; `updateRowLabel` puts the
  message sentence after the category sentence and before the trust and time. The review ask box
  answer already uses `why` (`ReviewAskResponse.Why`, example "Why: False").
- The bell row (web/static/js/updates.js, the row builder): event, report line, `bell-row__what`,
  `bell-row__message` ("From a moderator: " + words), trust, when. The full list
  (web/templates/profile.html.tmpl, `urow__...`) is filled by `fillUpdatesPart` in
  internal/api/handlers/activity.go from `activityUpdateRow`. Styles in web/static/css/updates.css
  (`.bell-row__message`, `.urow__message`).
- Phone notes: `EnqueueChangedFromUpdates` (internal/store/queries/push.sql) queues a fixed kind
  list with no own kind. [HEAD: `grep -c own_comment internal/store/queries/push.sql` = 0]
- History: `CommentDecisionHistory` (internal/store/queries/decision_history.sql) selects no
  reason [HEAD: `grep -c 'a.reason' internal/store/queries/decision_history.sql` = 1, the report
  query]; `decisionhistory.go` maps `Reason` for reports only. `modDecisionJSON` already has
  `reason,omitempty`. In moderate.js `decisionReasonWord`, `historyDecisionLine` and
  `buildHistoryDecision` (label `REMOVED_WHY_NAME`, "Why it was removed") already read `d.reason`
  for both kinds, so **History needs no JS change**: the server sending the reason is enough.
- The screen (web/static/js/moderate.js): one box, `#mod-remove-confirm` in
  web/templates/moderate.html.tmpl [HEAD: `grep -c 'id="mod-remove-confirm"'
  web/templates/moderate.html.tmpl` = 1, `grep -c '<dialog' web/templates/moderate.html.tmpl` =
  2]. `openRemoveConfirm(entry)` puts `entry.messageField` words in the box, `cancelRemoveConfirm`
  puts them back, `closeRemoveConfirm` returns focus to `entry.removeBtn`, `confirmRemove` sets
  `setRemoveBoxBusy(entry)` and calls `sendAction(entry, 'remove', reason)` (reports only).
  `sendAction` keeps the box open until the answer (`inBox`, `leaveBox`), and `messageRefused` and
  `sendFailed` show lines in the box but clear busy with the report `setBusy`. Comment entries are
  built by `buildCommentRow` (Flagged comments) and `buildHistoryCommentRow` (History), both with
  `messageField` and `removeBtn` and both in `commentEntries`; `onCommentButton` sends keep and
  remove at once through `sendCommentAction(entry, action)`, which has no box handling and uses
  `setCommentBusy`. `onRootClick` checks comment buttons before the box.
- The Policy, web/templates/legal_body.html.tmpl, "What moderators can do", first paragraph, ends
  "...It reaches that person in the bell, never on their phone. Moderators keep a record of their
  decisions.</p>". Pins: internal/api/handlers/legal_e2e_test.go (one string holding the four kn7
  sentences) and web/review_ask_contract_test.go `p421InOrder` (the text before "Moderators may
  add" and the closing "Moderators keep a record of their decisions.</p>").
  `policyLastUpdated = "23 November 2026"` [HEAD=1] and `CurrentTermsVersion = "2026-11-23"`
  [HEAD=1]; kn7 changed the Policy without moving either.
- No port was given for this run: **start no server**. Every check here is a test.

## Rules for every task

- Work only in /Users/swathivallabhaneni/code/pinalert/.claude/worktrees/comment-why (absolute
  paths, or `(cd ... && ...)`). If Write or Edit refuse a path there, edit a copy in your scratch
  folder and `cp` it in. Never touch the main checkout or another worktree, never write into a
  .git folder, never push, merge, rebase or stash. No `rm -r` outside your scratch folder.
- Databases: only your own fresh local ones named `p9_qub_*`. Before creating one, refuse if it
  exists: `psql -h localhost -d postgres -Atc "SELECT 1 FROM pg_database WHERE datname='p9_qub_t1'"`
  must print nothing; then `createdb -h localhost p9_qub_t1`. Drop it at the end of the task
  (`dropdb -h localhost p9_qub_t1`). Never pinalert_test, pinalert, p9_owner_uat, p9_owner_uat2 or
  any database that is not local. Every test run under env -i, for example
  `env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL='postgres://localhost:5432/p9_qub_t1?sslmode=disable' go test -p 1 ./internal/...`.
- No Python at all. Go, shell tools and node only.
- Wording: no long dashes (U+2014, U+2013) in any file, comment, test name or commit; few plain
  words on screens; neutral wording about the project's purpose (the orchestrator's word list).
  No moderator name and no flagger name ever reaches a writer.
- Every pinned test you change keeps its meaning and gets a note "Amended 2026-11-27 (owner, quick
  261127-qub): ..." that says why. Never weaken a privacy, two moderator, 404 or audit pin: when an
  old test posts a comment remove with no reason, add a valid reason to its body so it still
  reaches the status it expects (200, 404 or 409); never change an expected status to 400.
- New Go and SQL comments name the quick task and the owner's words, the way kn7's do.
- Commits are path limited: `git -C <wt> add -- <paths>` then `git -C <wt> commit -F <msgfile> --
  <paths>`, subject `feat(quick-261127-qub): ...` (or `test(...)`, `docs(...)`), a short body,
  last line exactly `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Never commit
  STATE.md, ROADMAP.md, REQUIREMENTS.md, images or scratchpad files.

## Task 1 (tracer): a comment Remove asks why, end to end

The one path: Remove comment on the screen opens the box, the reason goes to the server, is
checked, stored on the audit row and the comment, and shows in History. The route change and its
only client land in **one commit**: once the route needs a reason, today's moderate.js would get
400, and today's route refuses a `reason` key.

Files:
- internal/store/migrations/00030_add_comment_removal_reasons.sql (new)
- internal/store/migrations_test.go
- internal/store/queries/comment_moderation.sql, internal/store/queries/decision_history.sql
- internal/store/sqlc/ (generated: comment_moderation.sql.go, decision_history.sql.go, models.go)
- internal/service/commentmoderation.go, internal/service/decisionhistory.go
- internal/api/handlers/moderation.go
- web/static/js/moderate.js
- tests: internal/service/commentmoderation_test.go, internal/service/modmessage_db_test.go,
  internal/service/commentworker_test.go, internal/api/handlers/comment_remove_reason_e2e_test.go
  (new), internal/api/handlers/moderate_comments_e2e_test.go,
  internal/api/handlers/moderator_view_only_e2e_test.go,
  internal/api/handlers/moderation_history_e2e_test.go,
  internal/api/handlers/moderator_message_e2e_test.go, web/moderate_message_test.mjs,
  web/moderate_history_test.mjs, web/moderate_contract_test.go (only the pins that move)

Steps:

1. **Migration 00030** (`00030_add_comment_removal_reasons.sql`). Header comment with the owner's
   words. Up: `comment_moderation_actions` gains `reason TEXT` with check
   `comment_moderation_actions_reason_valid`: NULL, or action = 'remove' and reason one of spam,
   abusive, false, dangerous, other (the 00027 rule for `moderation_actions`). `comments` gains
   `removed_reason TEXT` with `comments_removed_reason_valid` (NULL or one of the five; no
   text_check, the worker stores none) and `comments_removed_reason_shape`
   (moderation_state = 'removed' OR removed_reason IS NULL). No backfill: rows before stay NULL.
   Say in a comment that comments have no Restore, so nothing clears the column, and that a
   removal by the late text check keeps it NULL. No ON DELETE, no CONCURRENTLY (goose runs it in a
   transaction). Down: drop the three constraints and the two columns, in reverse order; a comment
   says the stored reasons are lost.
2. **Queries, then `sqlc generate`.** `RemoveComment` also sets
   `removed_reason = sqlc.arg(removed_reason)::text` (as `RemoveReport` does), so it takes a
   params struct. `InsertCommentModerationAction` inserts `reason` from `sqlc.narg(reason)` (as
   `InsertModerationAction` does); the message part is unchanged. `CommentDecisionHistory` selects
   `a.reason` after `a.action`. Update the comments above each query with a dated note. Run
   `sqlc generate`, then `sqlc diff` must exit 0.
3. **Service** (internal/service/commentmoderation.go). `CommentModerationQuerier.RemoveComment`
   takes the generated params. `act` gains `reason RemovalReason`: a Remove passes it to
   `RemoveComment` and to the audit row (a pointer), a Keep passes nil. New signatures, mirroring
   the report service: `Remove(ctx, moderatorID, commentID int64, reason RemovalReason) error` and
   `RemoveWithMessage(ctx, moderatorID, commentID int64, reason RemovalReason, message string)
   error`. `RemoveWithMessage` checks `reason.ModeratorValid()` first and returns
   `ErrRemovalReasonMissing` before the screener runs and before any read or write, then screens
   the message, then acts. Keep, KeepWithMessage and the writer's bell rule are unchanged in this
   task. Update the type's doc comment and the method comments with dated notes.
   internal/service/decisionhistory.go: the comment mapping sets
   `Reason: RemovalReason(derefString(c.Reason))`.
4. **Handler** (internal/api/handlers/moderation.go). `modCommentAct` gains a `withReason` flag,
   like `modAct`: with it the body is read by `modRemoveReason` (same 400 answers on body and
   reason, same field names, same size cap), else by `modDecision` as today. The act it calls
   takes the reason too; `ModerationCommentKeep` adapts `KeepWithMessage` (reason ignored, as
   `noReason` does for reports) and `ModerationCommentRemove` passes `svc.RemoveWithMessage`. Map
   `ErrRemovalReasonMissing` to 400 on field reason. Keep the order: guard (404), id, body, then
   the service. Fix the doc comments of `modRemoveRequest` (now also the comment Remove body) and
   `modDecisionRequest` (no longer the comment Remove) with dated notes. The comment Keep body
   still refuses a `reason` key.
5. **Screen** (web/static/js/moderate.js). Mark both comment entries (`buildCommentRow` and
   `buildHistoryCommentRow`) with `comment: true`. `onCommentButton`: Keep is unchanged (sends at
   once with the field's words); Remove calls `openRemoveConfirm(entry)` and sends nothing.
   `confirmRemove`: a comment entry goes to `sendCommentAction(entry, 'remove', reason)`, a report
   entry to `sendAction(entry, 'remove', reason)` exactly as today (keep that literal: a contract
   pin reads it). `sendCommentAction` takes the reason and puts it in the body for remove (with
   `seen_action` and the message as today, same URL expression), and gets the box handling
   `sendAction` has: `inBox` when `removeBox.sending === entry`; on 200 the box closes and
   `commentActionDone` runs; on 404 and 409 the box closes and the item says Already handled and
   the lists are read again as today; a refused message keeps the box open with the server's
   line, the words kept and focus on the box's textarea; any other failure or offline keeps it
   open with the line and focus on Remove. Make `messageRefused` and `sendFailed` (or comment twins
   of them) clear busy with `setCommentBusy` for a comment entry and `setBusy` for a report entry,
   so the report path does exactly what it does today. Add no event listener (the count is
   pinned) and no second dialog. The box label "Message to the author (optional)" stays.
6. **Existing tests that move.** Add a valid reason to every comment remove that has none, keeping
   the status it expects: moderate_comments_e2e_test.go (the Remove and the 409 "remove again"),
   the `act` helper of `TestV8nTwoModeratorsOneComment` in moderator_view_only_e2e_test.go (both
   the stale Remove 409 and the two at once, one 200 and one 409), moderation_history_e2e_test.go
   (the comment Remove), moderator_message_e2e_test.go (the three Removes in
   `TestKn7CommentMessagesReachTheWriter`, and the 281 letters body in `TestKn7CommentMessageRules`,
   which without a reason would answer on field reason instead of message). Service callers:
   commentmoderation_test.go (each `m.svc.Remove` with a valid reason, so the gone and 409 checks
   still reach those paths), modmessage_db_test.go (`RemoveWithMessage`), commentworker_test.go
   (the direct `RemoveComment` call takes the params). `TestMigration00029` compares the audit
   columns twice: after a full Up (now with 00030, so `comment_moderation_actions.reason` comes
   after `comment_moderation_actions.created_at`, the query orders by position) and after
   `goose.DownTo(version-1)` (00030's Down has run, so no reason column, today's list). Give the
   after Up comparison its own want string with the reason and keep today's `wantAudit` for the
   after Down one, with a dated note (a closed slug, not free text). Grep the migration tests for any other column pin on
   `comments` or `comment_moderation_actions`. node: the comment Remove in "kn7: with words every
   decision sends them as message" (and "kn7: with an empty field every decision sends exactly
   the old body" if it presses comment Remove) now opens the box, picks a reason and presses
   Remove; the History comment Remove in moderate_history_test.mjs ("kn7: a comment card opens
   with no request...") now opens the box first. Contract pins in web/moderate_contract_test.go
   that find `sendCommentAction(entry, action)` or `onCommentButton` by text are amended to the new
   text with dated notes; the `confirmRemove` pin keeps passing as written.
7. **New tests.**
   - store, `TestMigration00030` in migrations_test.go, shaped like `TestMigration00029` (the
     database closed in the cleanup, not deferred): Up holds the columns and the three constraint
     names, Down drops them, no CONCURRENTLY, no ON DELETE; on the database: a keep row with a
     reason, a remove row with text_check and a clear comment with a removed_reason are refused; a
     remove row with spam and a removed comment with spam are accepted; a removed comment with no
     reason is accepted (the worker's case); down to 29 removes both columns, up again restores
     them.
   - service, in commentmoderation_test.go: `RemoveWithMessage` with "", "text_check" and "Spam"
     returns `ErrRemovalReasonMissing`, the screener is never called, and no audit row, message
     row, state change, flag dismissal or update row exists; with "abusive" the audit row's reason
     and the comment's removed_reason are abusive; a Keep's audit row has no reason.
   - e2e, internal/api/handlers/comment_remove_reason_e2e_test.go (reuse the kn7 and v8n helpers):
     on a flagged comment, an empty body is 400 on body; `{}`, `{"reason":"text_check"}` and
     `{"reason":"Spam"}` are 400 on field reason with "Pick a reason."; an unknown key is 400;
     after them nothing changed (no audit row, still clear, flag open, no update row); a
     non moderator with a valid reason gets 404; `{"reason":"abusive","message":...}` is 200 and
     stores abusive on both; a stale `seen_action` with a valid reason is 409 and writes nothing;
     History for that day lists the comment Remove with `"reason":"abusive"` and a comment Keep
     with no reason key. The report remove route answers as before (one report Remove with a
     reason still 200, one without still 400 on reason).
   - node, web/moderate_message_test.mjs (its harness has a comment item and the box): Remove
     comment opens the box with the item's words, nothing picked, Remove off and no request; a
     picked reason and Remove send one POST to `/api/moderation/comments/<id>/remove` with
     `{reason, message}` (and `seen_action` when the item has one); the box reads Sending and its
     buttons do nothing until the answer; 200 closes it, toasts "Comment N removed." and moves on;
     Cancel and Escape put edited words back in the comment's field, focus back on Remove comment,
     nothing sent; a 422 keeps the box open with the line and focus on its textarea; a 409 closes
     it and the item says Already handled.; offline keeps it open with the offline line and focus
     on Remove; Keep comment still sends at once with no box. web/moderate_history_test.mjs: from a
     History item of a kept comment, Remove comment opens the box and sends the comment remove
     with the reason and the item's `seen_action`; a History decision `{item:'comment',
     action:'remove', reason:'abusive'}` shows Abusive on its card line and under Why it was
     removed on its item.
8. Commit once: `feat(quick-261127-qub): removing a comment asks why, on the server and the moderator screen`.

Verify:
- `(cd <wt> && sqlc generate && sqlc diff)` exits 0; `go build ./... && go vet ./...` pass;
  after the commit, `gofmt -l $(git diff --name-only 330bfc28 -- '*.go')` prints nothing (four
  files elsewhere are unformatted at 330bfc28: place_test.go, places_e2e_test.go, photon.go,
  comments_test.go; leave them; never run gofmt -l with an empty file list, it reads stdin).
- On p9_qub_t1 under env -i: `go test -p 1 ./internal/store/... ./internal/service/...
  ./internal/api/...` passes (run the new tests first with
  `-run 'Qub|Migration0003|Migration00029|Kn7Comment|V8nTwoModeratorsOneComment|ModerateComments|Kn7History|CommentRemove'`).
- `node --test web/*.mjs` and `go test ./web/...` pass.
- `ls internal/store/migrations/00030_*.sql | wc -l` [HEAD=0 EXPECT=1];
  `grep -c 'a.reason' internal/store/queries/decision_history.sql` [HEAD=1 EXPECT=2];
  `grep -c 'removed_reason' internal/store/queries/comment_moderation.sql` [HEAD=0 EXPECT>=1];
  `grep -c '<dialog' web/templates/moderate.html.tmpl` [HEAD=2 EXPECT=2];
  `git diff --stat 330bfc28 -- web/templates/moderate.html.tmpl` is empty.

Done: a moderator cannot remove a comment without picking a reason; the reason is stored on the
audit row and the comment; History shows it; the box behaves for comments as it does for reports;
reports are unchanged; one commit; p9_qub_t1 dropped.

## Task 2: the writer is always told, with the reason

Files:
- internal/service/commentmoderation.go, internal/service/modmessage.go,
  internal/service/updatesservice.go
- internal/store/queries/comment_moderation.sql and internal/store/sqlc/ (generated)
- internal/api/handlers/updates.go, internal/api/handlers/activity.go
- web/templates/profile.html.tmpl, web/static/js/updates.js, web/static/css/updates.css
- docs/docs.go, docs/swagger.json, docs/swagger.yaml (generated)
- tests: internal/service/modmessage_db_test.go, internal/service/modmessage_test.go,
  internal/service/updatesservice_test.go, internal/api/handlers/moderator_message_e2e_test.go,
  internal/api/handlers/comment_remove_reason_e2e_test.go, web/updates_test.mjs, and the template
  pin that fits (web/moderate_message_contract_test.go already pins the urow__message span)

Steps:

1. Set `CommentRemoveTellsWriterWithoutMessage` to true and rewrite its comment and the type's
   doc paragraph with a dated note: every comment Remove tells the writer, with the reason; a Keep
   still tells the writer only with a message; the Policy says so (Task 3).
2. `CommentModeratorMessagesForAccount` also selects `a.reason`; `sqlc generate`, `sqlc diff` 0.
   `decisionMessage` gains `Reason RemovalReason`; add `pickRowDecision(rows, reportID, action,
   at) (decisionMessage, bool)` with the same match rule, and keep `pickRowMessage` returning its
   message so its pin stands. `moderatorMessagesForPage` fills Reason for comment decisions only
   (the report read is unchanged).
3. `UpdateItem` gains `Why string`, documented: set only on the reader's own own_comment_removed
   row, `RemovalWhyLine` of the matching decision's reason ("Why: Spam"), "" when that decision
   has no known reason (a removal before 00030). The `IsOwnComment` branch takes the decision with
   `pickRowDecision`, sets `ModeratorMessage` from it as today and, for own_comment_removed, Why.
   Report rows and own_comment_kept never carry Why.
4. `UpdateWire` gains `Why string json:"why,omitempty" example:"Why: Spam"` with a doc comment in
   the style of `ModeratorMessage` (only to the writer, never a moderator's name, never in a phone
   note); `updateWire` maps it; `updateRowLabel` adds `sentence(item.Why)` after the category
   sentence and before the message sentence, so the name reads "...Category, Severity, Area. Why:
   Spam. From a moderator: words. 2 minutes ago". `activityUpdateRow` gains Why, filled in
   `fillUpdatesPart`.
5. Pages: web/templates/profile.html.tmpl, right before the urow__message span:
   `{{if .Why}}<span class="urow__why">{{.Why}}</span>{{end}}`. web/static/js/updates.js row
   builder: when `u.why` has words, `span('bell-row__why', u.why)` right after the type line and
   before the message line (as text, never markup). The kn7 node test that pins the message right
   after the type line uses a row with no why, so it stands. web/static/css/updates.css:
   `.bell-row__why` and `.urow__why` styled like the message lines (body size, text colour,
   `overflow-wrap: anywhere`), so the type floor tests pass.
6. `swag init -g internal/api/router.go -o docs` (local swag v1.16.4); `git diff --stat -- docs/`
   names only the three docs files and their added lines are the `why` field only. If more moves,
   stop and report it rather than commit it.
7. Tests:
   - The flip changes update counts beyond the two kn7 tests: `v8nOwnNotices`
     (moderator_view_only_e2e_test.go) counts `kind LIKE 'own_%'` per report, so it now includes
     own_comment_removed. Grep the test files for `FROM updates` and `own_%` counts that run after
     a comment Remove, and amend each to exactly one own_comment_removed row for the writer and
     none for anyone else, with a dated note. Never narrow the shared helper: report pins use it.
   - modmessage_db_test.go: rename `TestKn7CommentDecisionsTellTheWriterOnlyWithAMessage` to
     `TestKn7CommentDecisionsTellTheWriter` with a dated note; fixed expectations instead of the
     branch on the constant: a Keep with no message gives no row; a Remove with no message gives
     one own_comment_removed row with `Why` from its reason and no message; a Remove with a
     message carries both.
   - modmessage_test.go: `pickRowDecision` returns the reason and the message of the match, and
     false for no match. updatesservice_test.go: an own_comment_removed row whose decision has
     reason spam and no message reads Why "Why: Spam" and no message; own_comment_kept and a
     report own_removed row carry no Why.
   - moderator_message_e2e_test.go, `TestKn7CommentMessagesReachTheWriter` (dated note): the
     Remove with no message now gives the target exactly one own_comment_removed row with its
     `why` and no `moderator_message` key; the Removes with a message carry `why` too, and the
     label holds the why sentence before the message.
   - comment_remove_reason_e2e_test.go, a writer test: first assert no page holds "Why:
     Dangerous" yet, so the test can fail; the reader's comment is removed with reason dangerous
     and no message; the reader's /api/updates row own_comment_removed has event
     `service.OwnCommentRemovedLine`, why "Why: Dangerous", no moderator_message, a label holding
     "Why: Dangerous."; /profile?part=updates shows "Why: Dangerous"; neither holds a moderator's
     name (`v8nModOneName`, `v8nModTwoName`) nor the flagger's handle. Then
     `kn7NoOtherSees(t, e, "Why: Dangerous", ...)` with the author, the walker, the target and a
     signed out client, the reader as `kn7PublicOnly`, and for each of the others /api/updates
     holds no `"why"` key. A reply removed with a reason tells the reply's writer only, never the
     person replied to. No push_outbox row for the writers.
   - web/updates_test.mjs: a row with `why` draws `bell-row__why` with the words as text, after
     `bell-row__what`, before `bell-row__message` and `bell-row__when`; a row without it draws no
     such line. A contract pin that the profile template holds the urow__why span before the
     urow__message span.
8. Commit: `feat(quick-261127-qub): a removed comment's writer is always told why`.

Verify:
- `sqlc diff` exits 0; `go build ./... && go vet ./...`; after the commit
  `gofmt -l $(git diff --name-only 330bfc28 -- '*.go')` empty.
- On p9_qub_t2 under env -i: `go test -p 1 ./internal/service/... ./internal/api/...` passes
  (first `-run 'Qub|Kn7|PickRow|UpdatesService|OwnComment|Swagger'`).
- `node --test web/*.mjs` and `go test ./web/...` pass.
- `grep -c 'CommentRemoveTellsWriterWithoutMessage = true' internal/service/commentmoderation.go`
  [HEAD=0 EXPECT=1]; `grep -c 'CommentRemoveTellsWriterWithoutMessage = false'
  internal/service/commentmoderation.go` [HEAD=1 EXPECT=0];
  `grep -c 'json:"why' internal/api/handlers/updates.go` [HEAD=0 EXPECT=1];
  `grep -c own_comment internal/store/queries/push.sql` [HEAD=0 EXPECT=0].

Done: every comment Remove gives the writer one bell row with Why and any message, in the bell,
its accessible name and the full list; nobody else sees it; no phone note; docs regenerated with
only the new field; p9_qub_t2 dropped.

## Task 3: the Policy, the moderation notes and the final gate

Files: web/templates/legal_body.html.tmpl, internal/api/handlers/legal_e2e_test.go,
web/review_ask_contract_test.go, docs/MODERATION.md

Steps:

1. Policy, "What moderators can do", first paragraph: after "Moderators keep a record of their
   decisions." add exactly " When a moderator removes a comment, the bell tells its writer why."
   inside the same paragraph. Nothing else in the Policy moves. Do not touch `policyLastUpdated`
   or `CurrentTermsVersion`.
2. legal_e2e_test.go: add the new sentence to the list of wanted Policy strings with a dated note.
   web/review_ask_contract_test.go: the `p421InOrder` closing string becomes "Moderators keep a
   record of their decisions. When a moderator removes a comment, the bell tells its writer
   why.</p>", with a dated note. Every other Policy pin stays as it is.
3. docs/MODERATION.md: only the lines that became false, each with a dated note: the bell table
   row for `own_comment_removed` (every Remove now, with "Why: ..." and any message); the "Three
   new bell rows" bullet (own_comment_removed on every Remove); the line naming
   `CommentRemoveTellsWriterWithoutMessage` as the open switch (now on); the kn7 comment bullet in
   the comments section ("only then is the writer told"); and one sentence that a comment Remove
   needs one of the five reasons, stored on the audit row and the comment. Leave other lines
   alone.
4. Commit: `docs(quick-261127-qub): Policy and notes, a removed comment's writer is told why`.
5. **Final gate** on a fresh p9_qub_final under env -i: `go build ./...`, `go vet ./...`,
   `gofmt -l $(git diff --name-only 330bfc28 -- '*.go')` empty, `sqlc diff` 0, `swag init -g internal/api/router.go -o docs` leaves
   `git status --short docs/` empty, `node --test web/*.mjs`, then `go test -p 1 ./...` all pass.
   No long dash in any file this quick task changed:
   `git diff --name-only 330bfc28 | xargs grep -l -e "$(printf '\342\200\224')" -e "$(printf '\342\200\223')"`
   prints nothing [HEAD=0].
   No neutral wording slip: `git diff 330bfc28 -- . ':!.planning'` grepped case blind for the
   purpose words in the orchestrator's list prints nothing. `git status --short` shows nothing uncommitted outside the SUMMARY. Drop
   p9_qub_final.

Verify: the final gate above passes; `grep -c 'When a moderator removes a comment, the bell
tells its writer why.' web/templates/legal_body.html.tmpl` [HEAD=0 EXPECT=1];
`grep -c 'policyLastUpdated = "23 November 2026"' internal/api/handlers/legal.go` [HEAD=1
EXPECT=1]; `grep -c 'CurrentTermsVersion = "2026-11-23"' internal/service/profile.go` [HEAD=1
EXPECT=1].

Done: the Policy and the notes match the build, the whole suite is green on a fresh database, and
no p9_qub database is left.

## Privacy rules

- The reason and the message reach only the comment's writer (their own bell row, its accessible
  name and their full updates list) and moderators (History). Never the report's author, the
  person replied to, a flagger, a signed out reader, a public page, a log line or a phone note.
- Nothing the writer sees names a moderator or a flagger.
- Reports keep every rule they have today.

## For the owner to judge (do not build)

- The box keeps its label "Message to the author (optional)" for a comment too, so the report
  box does not change; for a comment the author is the comment's writer.
- The five choices are the report ones, False included, as asked.
- A comment removed before this build has no stored reason, so its writer's row shows no Why
  line.
- The comment worker's own removals (the late word check) still tell the writer nothing, as
  before: only a moderator's Remove is a decision.
- No live look this run (no port was given); the box and the bell row were checked by the node
  and e2e tests only.

## Coverage of the brief

| Brief item | Where |
|------------|-------|
| 1. Comment Remove (list and History) opens the same box, five choices, one required, message carried in and back, its Remove sends the comment remove; Busy, refusals, 409 as reports | Task 1 steps 5 and 7 (node) |
| 2. Route takes the reason, same list, field and 400 answer; migration 00030 on the audit row and the comment, Up and Down; sqlc; swag if the docs change; Truncate (no new table, unchanged) | Task 1 steps 1 to 4 and 7; Task 2 step 6 |
| 3. Writer always told; tests renamed or amended; Why line and message in bell, label and full list; push list unchanged; no names | Task 2 |
| 4. History shows a comment Remove reason | Task 1 steps 2, 3 and 7 (the JS already reads it) |
| 5. Policy sentence, date and terms version unchanged | Task 3 steps 1 and 2 |
| 6. Go service, e2e (reason required, stored, writer only, kn7NoOtherSees), node tests, amended contract pins | Tasks 1 and 2 |
| Reports unchanged | Task 1 step 5 and the e2e report checks |

## Summary

Write 261127-qub-SUMMARY.md in this quick folder when done: what changed, the HEAD and final value
of each gate, the test counts, the deviations and how each brief item was met. Commit it only if
the orchestrator asks.
