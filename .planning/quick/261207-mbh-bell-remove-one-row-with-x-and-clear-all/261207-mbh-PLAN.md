---
quick_id: 261207-mbh
slug: bell-remove-one-row-with-x-and-clear-all
date: 2026-12-07
type: quick
phase: quick-261207-mbh
plan: 01
wave: 1
depends_on: []
autonomous: true
requirements: [QUICK-261207-MBH]
files_modified:
  - internal/store/migrations/00033_add_update_dismissed_at.sql
  - internal/store/queries/updates.sql
  - internal/store/queries/people.sql
  - internal/store/queries/moderation.sql
  - internal/store/queries/comment_moderation.sql
  - internal/store/sqlc/models.go
  - internal/store/sqlc/updates.sql.go
  - internal/store/sqlc/people.sql.go
  - internal/store/sqlc/moderation.sql.go
  - internal/store/sqlc/comment_moderation.sql.go
  - internal/store/updates_dismiss_test.go
  - internal/service/updatesservice.go
  - internal/service/updatesservice_test.go
  - internal/service/updates_dismiss_test.go
  - internal/api/handlers/updates.go
  - internal/api/handlers/updates_dismiss_test.go
  - internal/api/handlers/updates_e2e_test.go
  - internal/api/handlers/moderator_view_only_e2e_test.go
  - internal/api/handlers/swagger_test.go
  - internal/api/router.go
  - internal/api/viewonly.go
  - web/templates/app_bar.html.tmpl
  - web/static/js/updates.js
  - web/static/js/app-bar.js
  - web/static/css/updates.css
  - web/updates_test.mjs
  - web/updates_contract_test.go
  - docs/swagger.json
  - docs/swagger.yaml
  - docs/docs.go
  - docs/PUSH.md

estimate:
  tokens: 120000
  raw_tokens: 120000
  tasks: 3
  confidence: low

must_haves:
  truths:
    - "Every row of the open bell list has its own small x (a separate button beside the row, named Remove plus the row's words); pressing it removes just that row at once, with no question, on phone and laptop sizes alike"
    - "A removed or cleared row is gone from the bell list, from the unread number and from the Updates list of My activity (/profile?part=updates), and stays gone after any poll or reload"
    - "While the open list has rows, a small Clear all button sits in the list head beside the close X; it asks Clear all updates? in the Log out box style (title focused, no button outlined, Cancel and Clear only, the page stays still); Clear empties the list to the built line No updates yet, Cancel changes nothing"
    - "An x or Clear all never removes a row the reader was not shown: a row that arrived, or was raised again in place, after the list was drawn stays"
    - "New rows still come after a clear, and every in place re-raise (a re follow, a fading row refreshed, the rolled up more row, an own report row, an own comment row, the moderation check row) brings a dismissed row back unread; a dismissed comment row never blocks the next comment's row; a dismissed first alert never comes back"
    - "POST /api/updates/dismiss and POST /api/updates/clear change only the caller's own rows; a row id that is not the caller's, or does not exist, answers the same 204 and changes nothing; a listed moderator may use both, like the read mark"
    - "A failed x puts the row back where it was with the line Couldn't remove. Try again.; a failed Clear keeps the box open with Couldn't clear. Try again."
  artifacts:
    - path: internal/store/migrations/00033_add_update_dismissed_at.sql
      provides: "updates.dismissed_at TIMESTAMPTZ and the CHECK updates_dismissed_is_read (a dismissed row is always read); Down drops both"
    - path: internal/store/queries/updates.sql
      provides: "DismissUpdate and ClearUpdates (:execrows); u.dismissed_at IS NULL in UpdatesForAccount, CountUpdatesForAccount, UnreadUpdateCount and MarkUpdatesRead; the three re-raise SET lines also clear dismissed_at; the more row restarts its count after a dismissal"
    - path: internal/service/updatesservice.go
      provides: "UpdatesService.Dismiss and UpdatesService.Clear, the two querier methods, RemoveIDMessage and ShownAtMessage"
    - path: internal/api/handlers/updates.go
      provides: "DismissUpdateRequest, ClearUpdatesRequest and the DismissUpdate and ClearUpdates handlers with Swagger notes"
    - path: web/static/js/updates.js
      provides: "the per row x, the optimistic remove with the drawFrom gate and the put back on failure, Clear all with its box, focus rules"
    - path: web/templates/app_bar.html.tmpl
      provides: "the Clear all button in .bell-list__head, the #bell-remove-error line, and the #bell-clear-confirm dialog"
  key_links:
    - from: internal/api/router.go
      to: internal/api/handlers/updates.go
      via: "r.Post(\"/api/updates/dismiss\") and r.Post(\"/api/updates/clear\") beside /api/updates/read in the gated group, no rate gate, like the read mark"
    - from: internal/api/viewonly.go
      to: internal/api/handlers/moderator_view_only_e2e_test.go
      via: "viewOnlyOpenWrites lists both flat paths exactly; v8nOpenWrites mirrors it"
    - from: web/static/js/updates.js
      to: internal/api/handlers/updates.go
      via: "the x sends {id, created_at} and Clear sends {up_to, created_at}, created_at being the server's own string sent back verbatim"
    - from: web/static/js/app-bar.js
      to: web/templates/app_bar.html.tmpl
      via: "onDocumentClick ignores a click inside #bell-clear-confirm, so Cancel and Clear never close the bell list behind the box"
    - from: internal/store/queries/updates.sql
      to: internal/api/handlers/activity.go
      via: "fillUpdatesPart reads UpdatesService.List, whose three reads carry u.dismissed_at IS NULL, so My activity reflects every x and Clear with no change of its own"
---

# Quick 261207-mbh: remove one bell row with an x, and Clear all

<objective>
Owner decision, 2026-12-07, about the bell (the Updates list behind the bell in the top bar): "i think we
should have a clear notifications as a small button in the bell?", then "or like small x beside all the
notifications", then, offered both, "both".

Build both: a small x on every row of the open bell list that removes just that row with no question, and
a small Clear all button in the list head that asks first in the usual system style box. A removed or
cleared row is gone from the bell, from its number and from the Updates list of My activity. New rows still
come after a clear, and a row raised again in place by a later event shows again. Same on phone and laptop.

Purpose: the bell stays few and calm (owner rule: notes stay few, never pile up), and the person decides
what they have seen.

Output: migration 00033 (a soft hide column), two POST routes, the x and Clear all in the bell script and
template, tests at every layer, Swagger regenerated, one dated PUSH.md line.
</objective>

<design_calls>
The owner delegated small design calls. Each one below is decided; the executor builds exactly this.

1. Soft hide, never delete. Migration 00033 adds `updates.dismissed_at TIMESTAMPTZ` (nullable) and the
   check `updates_dismissed_is_read CHECK (dismissed_at IS NULL OR read_at IS NOT NULL)`. Deleting rows
   would let the first alert index (uq_updates_first_alert) and the follower index allow a second alert
   for the same report or pair. The check makes any future statement that raises a row (sets read_at back
   to NULL) without also clearing dismissed_at fail loudly (SQLSTATE 23514) instead of leaving a hidden
   row hidden. Down drops the check and the column, so dismissed rows show again, read (they never raise
   the badge).

2. A dismissal also marks the row read: Dismiss and Clear set `dismissed_at = now` and
   `read_at = COALESCE(read_at, now)`. This is the care uq_updates_comment_unread needs: that index covers
   unread comment rows only (WHERE read_at IS NULL) and InsertCommentUpdate does nothing on conflict, so a
   dismissed but unread comment row would silently block every later comment row on that report until it
   is pruned. Marked read, it leaves the index and the next comment writes a fresh row.

3. One visibility rule in every bell read. `AND u.dismissed_at IS NULL` goes into UpdatesForAccount,
   CountUpdatesForAccount and UnreadUpdateCount right after the `u.created_at > since` line and BEFORE the
   follower row rule of quick 261207-imq, so that rule stays word for word the same in all three.
   MarkUpdatesRead gains `AND dismissed_at IS NULL` too. My activity reads UpdatesService.List, so it needs
   no change. The unread count therefore always equals the visible unread rows.

4. Dismissal changes visibility only, never the limits. The hourly ceiling counts (`recent` in
   AdvanceCursorAndInsertUpdate and MarkFadingAndInsertUpdate), the Reliable and follow caps, the per
   reporter cap (AlertsFromReporterInWindow), the first alert index and every push query in push.sql keep
   counting dismissed rows exactly as before. Removing a row never makes room for more notes, never recalls
   a phone note already queued or sent, and push.sql is not touched.

5. Every in place re-raise brings a dismissed row back. There are exactly seven SET lines that put
   read_at back to NULL (measured 2026-12-07): FollowAccount in people.sql; the `more` bucket of
   AdvanceCursorAndInsertUpdate, the `refreshed` CTE and the `more` bucket of MarkFadingAndInsertUpdate in
   updates.sql; FinishCheckAndSetState and InsertOwnReportUpdate in moderation.sql; InsertOwnCommentUpdate
   in comment_moderation.sql. Each becomes `read_at = NULL, dismissed_at = NULL` on one line. The `more`
   row also restarts its count when it was dismissed (shared_sql), so after a clear it says And 1 more
   change, not the old total. Rows that are never raised again stay dismissed: a dismissed reliable_nearby
   or followed_posted row never comes back, because nothing re-raises it.

6. Never remove a row the reader was not shown. The x sends the row's id and its `created_at` exactly as
   GET /api/updates sent it; Clear sends the largest drawn id (`up_to`) and the drawn first row's
   `created_at` (the list is ordered created_at DESC, id DESC, so the first row is the newest). The server
   touches only rows at or below both bounds. A row raised in place keeps its old id but gets a new
   created_at (the follower row, the fading row, the more row), so a stale tap or a stale Clear misses it
   and the next poll shows it new. A row raised with a fresh id (own report and own comment rows) or a new
   row has an id above `up_to`. Both bounds fail safe: a mismatch leaves a row, never hides one. Clear also
   hides older rows beyond the 10 drawn: "all" means all, they are older than everything shown, and the bell
   would otherwise refill with them. Accepted edge, like the read mark edge of imq: a follower row hidden at
   that moment by the follower rule (a mute, say) is cleared too and stays cleared after an unmute; a re
   follow still raises it.

7. The script never parses the time. `created_at` has microseconds and a JavaScript Date keeps
   milliseconds, so a parsed and re-sent time would be earlier than the stored one and miss the very row.
   The script sends the server's string back verbatim and never compares two times itself.

8. Flat routes, answered alike. POST /api/updates/dismiss with body `{"id": 41, "created_at": "..."}` and
   POST /api/updates/clear with body `{"up_to": 41, "created_at": "..."}`, not `/api/updates/{id}/dismiss`:
   the moderator allowlist (internal/api/viewonly.go) matches the exact path, so only a flat path can be
   listed. Both answer 204 for every well formed request whether or not a row changed, so an id that is
   not the caller's reads exactly like a missing one (no existence leak) and a repeat is harmless. A bad
   body is a 400 with the field message; no session is the gate's 401. No rate gate, like the read mark:
   each is one UPDATE scoped by the caller's account id.

9. Moderators may use both. A listed moderator account is view only, but marking its own bell rows read is
   open as part of reading (quick 261124-v8n); removing or clearing its own rows is the same kind of
   housekeeping, seen by nobody else. Both paths join viewOnlyOpenWrites, its test mirror, and the API
   description sentence in router.go that lists the open writes.

10. The x. A separate `<button type="button" class="bell-row__remove">` inside the row's `<li>`, after the
    row element (never inside the anchor or the box button), holding `<span class="app-icon app-icon--x"
    aria-hidden="true">` (the close button's icon), with `data-remove` set to the row id and
    `aria-label` set to `Remove ` plus the row's label with a leading `New. ` dropped (the event words when
    there is no label), for example `Remove testingg started following you. 5 minutes ago`. It is drawn
    only for a row whose id passes ID_PATTERN and whose created_at is a non empty string. 44 by 44 px on
    both sizes, top right of the row, muted icon colour, no border, no fill; every row is already taller
    than 44px, so no row grows. No pill, no emoji, no underline.

11. Optimistic x, guarded like the read mark. Pressing x removes the `<li>` and its entry in the last
    answer at once, then sends the POST. While any remove or clear is in flight, `drawFrom` is Infinity and
    a poll answer numbered below `drawFrom` is dropped whole (mirrors readUpTo and freshFrom), so an answer
    asked before the remove finished never draws the row back. When the last one finishes, `drawFrom`
    becomes pollSeq + 1 and the script polls, so the server's truth is drawn next, including a row raised
    again since. On failure the row goes back in its old place and the line Couldn't remove. Try again.
    shows under the list head.

12. Focus. When focus was inside the removed `<li>`, it moves to the x of the next row, else the x of the
    previous row, else the list's close X. A redraw while focus sits on an x keeps focus on the x of the
    same row (rowTarget and refocus learn the `data-remove` key). The row element stays `li.children[0]`.

13. Clear all. `<button type="button" class="bell-list__clear" id="bell-clear" hidden>Clear all</button>`
    between the title and the close X in `.bell-list__head`, shown only while the list shows rows (it
    follows showOnly). The box is a native dialog with the Log out box classes, title `Clear all updates?`,
    buttons Cancel (`btn`) and Clear (`btn btn--destructive`), no describing line. It is rendered in
    app_bar.html.tmpl right after the `#bell-list` div, inside the same `{{if not .Nav.Demo}}` block, and
    updates.js moves it to the end of the body once at start, as account-menu.js does for the Log out box
    (a hidden ancestor gives even an open modal dialog no box). The bell list stays open behind it:
    app-bar.js ignores a click inside `#bell-clear-confirm`. Opening freezes the bounds of what is drawn at
    that moment and focuses the title (no button outlined). Cancel, or Escape while idle, closes it and
    focus returns to Clear all. Clear is not optimistic (the person.js confirm pattern): both buttons are
    disabled while it is sent and Escape is held; on success the box closes, the list shows No updates yet,
    Clear all hides and focus goes to the close X, then a poll runs (any row newer than the bounds comes
    back); on failure the box stays open with Couldn't clear. Try again. inside it and the title takes
    focus. Without dialog support it asks with window.confirm, as account-menu.js does. Focus moved after
    a pointer press draws no ring (person.js focusAfter rule); a key keeps the ring. app-bar.js's Tab trap
    learns to skip hidden controls, because a hidden Clear all placed before the X would otherwise become
    the first stop of an empty list.

14. Words, all fixed: `Clear all`, `Clear all updates?`, `Cancel`, `Clear`, `Remove ` plus the row words,
    `Couldn't remove. Try again.`, `Couldn't clear. Try again.`, and the existing `No updates yet`. The two
    failure lines use the app's short error line (`.inline-error` of chrome.css, as #person-confirm-error)
    with `role="alert"` in the template only, their words in `data-failed`, set with textContent when shown
    (updates.js may not contain role or live region words).

15. No Policy change and no terms version change: the Policy does not describe the bell's lifetime or what a
    bell row stores, and nothing new is collected.
</design_calls>

<shared_sql>
The two new statements, in internal/store/queries/updates.sql after MarkUpdatesRead, each with a comment
header naming quick 261207-mbh, the owner's words ("both"), design calls 2 and 6:

```sql
-- name: DismissUpdate :execrows
UPDATE updates
SET dismissed_at = sqlc.arg(now)::timestamptz,
    read_at = COALESCE(read_at, sqlc.arg(now)::timestamptz)
WHERE account_id = sqlc.arg(account_id)::bigint
  AND id = sqlc.arg(id)::bigint
  AND created_at <= sqlc.arg(shown_at)::timestamptz
  AND dismissed_at IS NULL;

-- name: ClearUpdates :execrows
UPDATE updates
SET dismissed_at = sqlc.arg(now)::timestamptz,
    read_at = COALESCE(read_at, sqlc.arg(now)::timestamptz)
WHERE account_id = sqlc.arg(account_id)::bigint
  AND id <= sqlc.arg(up_to)::bigint
  AND created_at <= sqlc.arg(shown_at)::timestamptz
  AND dismissed_at IS NULL;
```

The `more` bucket's SET, in both AdvanceCursorAndInsertUpdate and MarkFadingAndInsertUpdate (Postgres reads
the old row on the right of every assignment, so the order of the lines does not matter):

```sql
    SET more_count = CASE WHEN updates.dismissed_at IS NULL THEN updates.more_count + 1 ELSE 1 END,
        created_at = EXCLUDED.created_at,
        read_at = NULL, dismissed_at = NULL
```

Migration 00033:

```sql
-- +goose Up
ALTER TABLE updates
    ADD COLUMN dismissed_at TIMESTAMPTZ;
ALTER TABLE updates
    ADD CONSTRAINT updates_dismissed_is_read CHECK (dismissed_at IS NULL OR read_at IS NOT NULL);

-- +goose Down
ALTER TABLE updates
    DROP CONSTRAINT updates_dismissed_is_read;
ALTER TABLE updates
    DROP COLUMN dismissed_at;
```
</shared_sql>

<repo_rules>
Copied from the orchestrator and the owner's standing rules. Every one is binding on the executor.

- The only database this executor may use is `p11_mbh_exec`: refuse if it already exists, `createdb`, use it
  through an inline `env -i ... DATABASE_URL=...` only, `dropdb` when the run ends. Never set DATABASE_URL to
  `pinalert_test`, `p9_owner_uat2`, the live Supabase database or any database this executor did not create.
- No Python anywhere (scripts, one liners, suggestions). Use Go, shell tools or the Edit tool.
- No images in the repo. Never save screenshots.
- No long dashes (the em dash and the en dash characters) in any new prose, comment, doc, test string, UI
  text or commit message. Use commas, colons or parentheses.
- UI words only from design call 14. No extra describing line in the box.
- Commits are path limited: `git add -- <paths>` then `git commit -m "..." -- <paths>`. Never `git add -A`,
  never `git add .`. Check `git status --short` first: another session shares the repo and has uncommitted
  changes in person.html.tmpl, people_list_page.html.tmpl and their CSS and tests; never stage or commit
  those.
- Every commit message ends with exactly this trailer line:
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`
- Do not edit `.planning/STATE.md`, `.planning/ROADMAP.md` or `.planning/REQUIREMENTS.md`. Never push.
- No server on ports 8080, 8090 or 8784. This task needs no server at all; the orchestrator does the visual
  check afterward.
- An existing test that must change gets a one line dated note in this form:
  `// Amended 2026-12-07 (owner, quick 261207-mbh: "both"): <what changed>.`
- Never write the literal `read_at = NULL` in a SQL comment (the re-raise gate reads every such line).
- After `swag init`, docs/docs.go must keep `package docs` (commit da658570 fixed a regeneration that renamed
  it; restore by hand if needed).
</repo_rules>

<execution_context>
@~/.claude/gsd-core/workflows/execute-plan.md
@~/.claude/gsd-core/templates/summary.md
</execution_context>

<context>
@.claude/CLAUDE.md
@.planning/quick/261207-imq-bell-row-when-someone-starts-following-y/261207-imq-PLAN.md
@.planning/quick/261207-imq-bell-row-when-someone-starts-following-y/261207-imq-SUMMARY.md
@internal/store/queries/updates.sql
@internal/service/updatesservice.go
@internal/api/handlers/updates.go
@internal/api/viewonly.go
@web/static/js/updates.js
@web/templates/app_bar.html.tmpl
</context>

<tasks>

<task type="tracer">
  <name>Task 1: End to end, the x on one bell row hides that row in the bell, its number and My activity</name>
  <files>internal/store/migrations/00033_add_update_dismissed_at.sql, internal/store/queries/updates.sql, internal/store/queries/people.sql, internal/store/queries/moderation.sql, internal/store/queries/comment_moderation.sql, internal/store/sqlc/models.go, internal/store/sqlc/updates.sql.go, internal/store/sqlc/people.sql.go, internal/store/sqlc/moderation.sql.go, internal/store/sqlc/comment_moderation.sql.go, internal/store/updates_dismiss_test.go, internal/service/updatesservice.go, internal/service/updatesservice_test.go, internal/service/updates_dismiss_test.go, internal/api/handlers/updates.go, internal/api/handlers/updates_dismiss_test.go, internal/api/handlers/updates_e2e_test.go, internal/api/handlers/moderator_view_only_e2e_test.go, internal/api/router.go, internal/api/viewonly.go, web/templates/app_bar.html.tmpl, web/static/js/updates.js, web/static/css/updates.css, web/updates_test.mjs, web/updates_contract_test.go</files>
  <read_first>
    - internal/store/migrations/00032_add_new_follower_updates.sql (comment header style) and 00019_add_comment_update_kinds.sql (uq_updates_comment_unread)
    - internal/store/queries/updates.sql UpdatesForAccount, CountUpdatesForAccount, UnreadUpdateCount, MarkUpdatesRead, and the three SET blocks at the more and refreshed CTEs
    - internal/store/queries/people.sql FollowAccount (the bell CTE), moderation.sql FinishCheckAndSetState and InsertOwnReportUpdate, comment_moderation.sql InsertOwnCommentUpdate
    - internal/store/updates_test.go helpers updRow, updReport, updCount and TestMarkUpdatesReadScoped; internal/store/updates_new_follower_test.go (pgCode, SeedPerson, FollowAccount)
    - internal/service/updatesservice.go MarkRead, UpToMessage, the UpdatesQuerier interface; internal/service/updatesservice_test.go fakeUpdatesQuerier and TestMarkReadValidates; internal/service/updates_new_follower_test.go followerScene
    - internal/api/handlers/updates.go MarkReadRequest and MarkUpdatesRead; internal/api/handlers/updates_e2e_test.go p32uPoll, p32uPost, TestUpdatesRoutesNeedAnAccount; internal/api/handlers/updates_new_follower_test.go and people_e2e_test.go p907Server, p907Person, p907Post
    - internal/api/router.go lines 1064 to 1082 and the @description block near line 507; internal/api/viewonly.go; internal/api/handlers/moderator_view_only_e2e_test.go v8nOpenWrites and TestV8nEveryGatedWriteRefusedForAModerator
    - web/static/js/updates.js buildRow, render, showOnly, rowTarget, refocus, renderOpen, onAnswer, sendRead; web/static/css/updates.css (.bell-row, .bell-list__rows, the forced colours block); web/static/css/app-bar.css .bell-list__close; web/static/css/chrome.css .inline-error
    - web/updates_test.mjs FakeEl, load(), row(), the redraw test near line 991 and the read mark race test near line 1043; web/updates_contract_test.go TestBellCountMarkup, updatesHiddenCapable, updatesTouchControls, TestUpdatesScriptContract
  </read_first>
  <action>
Build the thinnest complete path for the x, per the owner's words ("small x beside all the notifications",
then "both") and design calls 1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12 and 14. Write the tests first, see them fail,
then build.

Schema. Create internal/store/migrations/00033_add_update_dismissed_at.sql exactly as shared_sql, with a plain
comment header: quick 261207-mbh, the owner's three messages quoted, why a soft hide and not a delete (design
call 1), why a dismissed row is always read (design call 2, the unread comment index), and that Down shows
dismissed rows again, read.

Every re-raise clears it in the same statement (design call 5), done now so that no commit can trip the new
check: edit the seven SET lines so each reads `read_at = NULL, dismissed_at = NULL` on one line (people.sql
FollowAccount; updates.sql the two `more` buckets and `refreshed`; moderation.sql FinishCheckAndSetState and
InsertOwnReportUpdate; comment_moderation.sql InsertOwnCommentUpdate). Leave more_count as it is in this task
(Task 2 adds the restart). Add one sentence to each statement's comment: a row removed from the bell comes
back when it is raised again (quick 261207-mbh).

Reads. Add `AND u.dismissed_at IS NULL` to UpdatesForAccount, CountUpdatesForAccount and UnreadUpdateCount
on the line after `u.created_at > sqlc.arg(since)::timestamptz`, before the follower row rule (design call 3;
the rule's text must stay byte for byte the same in all three), and `AND dismissed_at IS NULL` to
MarkUpdatesRead. Extend the UpdatesForAccount comment: a row the reader removed or cleared never shows, in
any of the three reads, so the red number still equals the drawn rows. Add DismissUpdate as in shared_sql.
Run `sqlc generate`.

Service, internal/service/updatesservice.go. Add DismissUpdate to UpdatesQuerier (the embedded
`*sqlcgen.Queries` of PublicFaceQueries satisfies it; no wrapper is needed because the statement names no
person). Add `RemoveIDMessage = "Send the id of the update to remove."` and `ShownAtMessage = "Send
created_at exactly as the list showed it."` (API only, never on a screen). Add
`func (s *UpdatesService) Dismiss(ctx context.Context, accountID, updateID int64, shownAt time.Time) (int64,
error)`: updateID below 1 is ValidationError{Field: "id", Message: RemoveIDMessage}; a zero shownAt is
ValidationError{Field: "created_at", Message: ShownAtMessage}; else DismissUpdate with Now s.now().UTC() and
return the count. Doc comment: design calls 2 and 6, and that a count of 0 is not an error. Amend the file
header line that lists the read marks to name Dismiss too.

API, internal/api/handlers/updates.go. Add `DismissUpdateRequest` with `ID int64 json:"id" example:"41"` and
`CreatedAt time.Time json:"created_at"`, documented: the id of the row to remove and its created_at exactly
as GET /updates sent it; a row raised again since then is left. Add the DismissUpdate handler shaped like
MarkUpdatesRead (account from the context, MaxBytesReader with maxUpdatesBodyBytes, DisallowUnknownFields,
the same malformed body 400, a ValidationError as the field 400, any other error logged and 500) that answers
204 whatever the count (design call 8). Swagger notes: @Summary Remove one update from your bell;
@Description lines saying it hides one of your own rows from the bell and My activity and marks it read, that
a row raised again after it was shown is left, that an id that is not yours or no longer exists answers the
same 204 and changes nothing, that a bad id or created_at gets 400, and the usual "Requires a session
verified by email; an unverified caller receives 401." line; @Tags updates, @Accept json, @Produce json,
@Param body, @Success 204 "Removed", @Failure 400, 401, 500, @Router /updates/dismiss [post].

Routes. In internal/api/router.go add `r.Post("/api/updates/dismiss", handlers.DismissUpdate(updates))` right
after the read mark route, with a comment (quick 261207-mbh: removes one of the caller's own rows; no rate
gate, like the read mark). In the @description sentence near line 507 change "marking updates read" to
"marking updates read or removing them from your bell". In internal/api/viewonly.go add
`"/api/updates/dismiss": {},` to viewOnlyOpenWrites and one bullet to its comment (design call 9).

Template, web/templates/app_bar.html.tmpl. Between the `.bell-list__head` div and `#bell-body` add
`<p id="bell-remove-error" class="inline-error bell-list__error" role="alert" data-failed="Couldn't remove.
Try again." hidden></p>` (one line in the file). Add a short template comment naming quick 261207-mbh.

Script, web/static/js/updates.js (every word stays textContent or setAttribute; all requests go through the
existing `request` helper, so the file keeps its one request call):
- Add `DISMISS_URL = '/api/updates/dismiss'`, `removeErrorEl = document.getElementById('bell-remove-error')`,
  `drawFrom = 0` (only an answer to a poll with a number from here may change the rows) and
  `writesInFlight = 0`.
- buildRow: after appending the row element, when `ID_PATTERN.test(String(u.id))` and
  `text(u.created_at) !== ''`, append the x button of design call 10 to the `<li>`. A helper `removeLabel(u)`
  builds its name (design call 10).
- A `click` listener on rowsEl finds `closest('[data-remove]')` and calls `removeRow(id, button, evt)`.
- removeRow: find the update in `last.updates` by id (return if none); hide removeErrorEl; note whether
  `document.activeElement` is inside the `<li>`; pick the focus target before removing (next `<li>`'s x,
  else previous `<li>`'s x, else the `.bell-list__close` button of the panel); splice the update out of
  `last.updates` and keep it with its index; `rowsEl.removeChild(li)`; set `shownKey = rowsKey(last.updates)`;
  if `firstLink` sat in that `<li>`, set it to the first remaining row element that is an `A` or a `BUTTON`,
  else null; when no row is left call `showOnly('empty')`; move focus only when it was inside the `<li>`,
  with `{ focusVisible: false }` when the press was a pointer one (`evt.detail > 0`, as person.js
  focusAfter) and plain `focus()` for a key.
  Then `writesInFlight += 1; drawFrom = Infinity;` and POST `{id: Number(id), created_at: saved.created_at}`
  (the server's string, never parsed, design call 7). On done: `writesInFlight -= 1`; when the answer is not
  ok or the request failed, put the update back in `last.updates` at `min(index, length)`; when the list is
  open, take `rowTarget()` first, redraw with `render(last.updates, sessionNew)`, set
  `shownKey = rowsKey(last.updates)`, then `refocus(target)` when the target was not empty (render rebuilds
  every `<li>`, so without this the focused x is gone and focus falls to the page); show removeErrorEl with
  its `data-failed` words through textContent; when writesInFlight reaches 0, set
  `drawFrom = pollSeq + 1` and call `poll()`.
- onAnswer: right after the 401 and shape checks, `if (seq < drawFrom) { return; }` with a comment saying it
  mirrors freshFrom for the rows (design call 11).
- rowTarget: when the active element has `data-remove`, return `'remove:'` plus that id. refocus: for a
  `remove:` target focus the x whose `data-remove` matches (`li.children[1]`), else fall back as today.
- onClose hides removeErrorEl.
- Amend the header comment with a dated note: the bell now also sends POST /api/updates/dismiss, every row has
  an x, and why answers asked before a remove finished are dropped.

Style, web/static/css/updates.css (tokens only, no hex, no pill, no opacity): `.bell-list__rows > li` becomes
a flex row with `align-items: flex-start`; `.bell-list__rows > li > .bell-row` gets `flex: 1 1 auto;
min-width: 0`; `.bell-row__remove` is `display: flex; flex: none; align-items: center; justify-content:
center; width: var(--touch-target-min); height: var(--touch-target-min); margin: var(--space-xs)
var(--space-xs) 0 0; padding: 0; border: 0; border-radius: 8px; background: none; color:
var(--color-text-muted); cursor: pointer`, hover `color: var(--color-text)`, and `.bell-row__remove
.app-icon` 16 by 16 px; `.bell-list .bell-list__error:not([hidden])` gets `margin: var(--space-sm)
var(--space-12)` (three classes outrank chrome.css's `.inline-error:not([hidden])`). Each rule gets a short
comment naming quick 261207-mbh. The icon already takes ButtonText in forced colours (app-bar.css).

Tests:
- internal/store/updates_dismiss_test.go (package store_test, made up people at example.com, skips without
  DATABASE_URL): `TestDismissUpdateHidesOneRow` (three rows for one account through updRow; DismissUpdate on
  the middle one with its stored created_at returns 1; UpdatesForAccount, CountUpdatesForAccount and
  UnreadUpdateCount leave it out; its read_at is set; MarkUpdatesRead never touches it; a second call returns
  0); `TestDismissUpdateScopedAndStale` (another account's id returns 0 and leaves the row; a created_at one
  microsecond before the stored one returns 0, the raised in place case); `TestDismissedRowShape` (an UPDATE
  setting dismissed_at with read_at NULL fails with SQLSTATE 23514, read through pgCode).
- internal/service/updatesservice_test.go: add DismissUpdate to fakeUpdatesQuerier, recording the call
  (the embedded fakes inherit it); `TestDismissValidates` (id 0 and -1 give the id ValidationError, a
  zero time the created_at one, a good call passes Now, AccountID, ID and ShownAt through).
- internal/service/updates_dismiss_test.go (package service): `TestDismissHidesTheFollowerRow` on
  followerScene: after the follow, List has one unread row; Dismiss with its ID and CreatedAt; List is empty,
  Unread and Total are 0.
- internal/api/handlers/updates_dismiss_test.go (package handlers_test): `TestBellDismissOverHTTP` with
  p907Server: two followers of one person give two rows; read their ids and created_at strings from the raw
  JSON of p32uPoll; a third account POSTs the first id and gets 204 and the row stays; the owner POSTs it
  and gets 204; the next poll has one row and unread 1; `GET /profile?part=updates` for the owner no longer
  holds `data-update-id="<that id>"` but holds the other row's; bodies `{"id":0,...}`, a missing created_at,
  an unknown field and malformed JSON each get 400.
- internal/api/handlers/updates_e2e_test.go TestUpdatesRoutesNeedAnAccount: add
  `{http.MethodPost, "/api/updates/dismiss", `{"id":1,"created_at":"2026-12-07T10:00:00Z"}`}` with a dated
  note.
- internal/api/handlers/moderator_view_only_e2e_test.go: add `"/api/updates/dismiss": true` to
  v8nOpenWrites with a dated note.
- web/updates_test.mjs: give FakeEl `removeChild(node)` (splice it out, clear parentNode); build the
  `#bell-remove-error` line in load() between the close button and the body, with its `data-failed`; let
  `row()` carry `created_at: '2026-12-07T10:00:00.123456Z'` by default. New tests: every row gets one x,
  a separate button after the row element in its `<li>` (never inside the anchor or box button), with
  `data-remove`, the icon span and the name `Remove ` plus the label without `New. `; a row with no
  created_at or a bad id gets none; pressing an x removes that `<li>` at once and sends one POST to
  /api/updates/dismiss whose body is `{"id":<id>,"created_at":"2026-12-07T10:00:00.123456Z"}` byte for byte;
  focus moves to the next row's x, else the previous row's x, else the close X; a poll answer asked before the
  remove finished does not draw the row back, and after the remove answers 204 a new poll runs and its answer
  is drawn (including the same id with a newer created_at, the raised case); a 500 or a network failure puts
  the row back in place and shows the line with `Couldn't remove. Try again.`, and the next x press hides it;
  after a failed remove that had moved focus to another row's x, focus is still on an x in the list (not the
  page);
  a redraw while focus is on an x keeps focus on that row's x; removing the last row shows No updates yet.
- web/updates_contract_test.go: TestBellCountMarkup, add `id="bell-remove-error"` to the in order list after
  the Close control and change the Try again count from 2 to 3, with a dated note (the remove line's words);
  add `bell-list__error` to updatesHiddenCapable and `.bell-row__remove` to updatesTouchControls with dated
  notes; TestUpdatesScriptContract wants `/api/updates/dismiss` too (dated note).

Commit (path limited, trailer as in repo_rules):
`feat(quick-261207-mbh): a small x on each bell row removes just that row`.
  </action>
  <verify>
    <automated>psql -lqt | cut -d'|' -f1 | grep -qw p11_mbh_exec && { echo "p11_mbh_exec exists, refusing"; exit 1; }; createdb p11_mbh_exec && sqlc generate && go build ./... && go vet ./internal/... ./web/ && env -i PATH="$PATH" HOME="$HOME" DATABASE_URL='postgres://localhost:5432/p11_mbh_exec?sslmode=disable' go test ./internal/store/ ./internal/service/ ./internal/api/handlers/ -p 1 -count=1 -timeout 30m -run 'Dismiss|Migration|MarkRead|UpdatesRoutesNeedAnAccount|V8nEveryGatedWrite|NewFollower|FollowAccount|Ceiling|Fading|ModeratorMessage|OwnReport|OwnComment' ; rc=$?; dropdb p11_mbh_exec; [ $rc -eq 0 ] && env -u DATABASE_URL go test ./internal/service/ ./internal/api/ ./web/ -count=1 && node --test web/updates_test.mjs && test "$(grep -c 'dismissed_at IS NULL' internal/store/queries/updates.sql)" -ge 5 && test "$(grep -rh 'read_at = NULL' internal/store/queries/ | grep -vc 'dismissed_at = NULL')" -eq 0 && test "$(grep -rh 'dismissed_at = NULL' internal/store/queries/ | wc -l)" -ge 7 && test "$(grep -c '/api/updates/dismiss' web/static/js/updates.js)" -ge 1 && test "$(grep -c '"/api/updates/dismiss":' internal/api/viewonly.go)" -ge 1</automated>
    Gate baselines (measured 2026-12-07): dismissed_at IS NULL in updates.sql (the three reads, MarkUpdatesRead and DismissUpdate) [HEAD=0 EXPECT>=5]; lines holding read_at = NULL without dismissed_at = NULL across the query files [HEAD=7 EXPECT==0]; lines holding dismissed_at = NULL across the query files [HEAD=0 EXPECT>=7]; the dismiss address in updates.js [HEAD=0 EXPECT>=1]; the dismiss path in viewonly.go [HEAD=0 EXPECT>=1].
  </verify>
  <done>Migration 00033 applies and rolls back in the migration tests; an x press removes one row on screen at once and POST /api/updates/dismiss hides it from the bell list, its unread number and My activity; another account's id changes nothing and answers 204; a raised row is never hidden by a stale tap; a failed remove puts the row back with its line; every re-raise statement already clears dismissed_at; committed.</done>
</task>

<task type="auto" tdd="true">
  <name>Task 2: Rows come back when raised again, and Clear on the server</name>
  <files>internal/store/queries/updates.sql, internal/store/sqlc/updates.sql.go, internal/store/updates_dismiss_test.go, internal/service/updatesservice.go, internal/service/updatesservice_test.go, internal/service/updates_dismiss_test.go, internal/api/handlers/updates.go, internal/api/handlers/updates_dismiss_test.go, internal/api/handlers/updates_e2e_test.go, internal/api/handlers/moderator_view_only_e2e_test.go, internal/api/router.go, internal/api/viewonly.go</files>
  <read_first>
    - internal/store/updates_test.go TestUpdatesCeilingRollsUp and TestReliableAlertOncePerReport; internal/store/updates_fading_refresh_test.go TestFadingRefreshedInPlaceNoSecondPush
    - internal/store/moderator_message_test.go (the rig r that drives InsertOwnReportUpdate and InsertOwnCommentUpdate); internal/store/moderation_test.go (how FinishCheckAndSetState is driven with an own kind)
    - internal/store/queries/comments.sql InsertCommentUpdate (the unread index conflict)
    - internal/service/people.go Unfollow and internal/service/updates_new_follower_test.go TestNewFollowerRowComesBackOnce
  </read_first>
  <behavior>
    - For each of the seven re-raise statements, a row that was dismissed and is then raised by that statement shows again in UpdatesForAccount, unread, and counts in UnreadUpdateCount: FollowAccount after EndFollowPair (same id, new created_at), MarkFadingAndInsertUpdate refreshed (same id), the more bucket of AdvanceCursorAndInsertUpdate and of MarkFadingAndInsertUpdate (same id), FinishCheckAndSetState with an own kind, InsertOwnReportUpdate and InsertOwnCommentUpdate (fresh id each).
    - A dismissed more row that is raised again says more_count 1; a more row that was never dismissed keeps counting up.
    - A dismissed unread comment_on_yours row does not block the next one: InsertCommentUpdate returns 1 and a new unread row shows.
    - A dismissed reliable_nearby row stays hidden: InsertReliableAlert for the same report returns no row and nothing shows.
    - ClearUpdates hides every row with id at or below up_to and created_at at or below the given time; a row with a higher id stays; a row raised in place after the bound (old id, newer created_at) stays; another account's rows are untouched.
    - UpdatesService.Clear validates up_to (UpToMessage) and created_at (ShownAtMessage) like Dismiss; after Clear on followerScene the list is empty, and an Unfollow then Follow brings the follower row back unread.
    - POST /api/updates/clear answers 204 and empties the bell and My activity for the caller only; a re follow afterwards shows the row again; bad bodies get 400; no session gets 401; a moderator passes the view only gate.
  </behavior>
  <action>
Per design calls 2, 4, 5, 6, 8 and 9. Write the behavior tests first; the more row restart and everything
about Clear fail until built, the re-raise cases pass already (Task 1 edited the SET lines) and pin them.

Tests first:
- internal/store/updates_dismiss_test.go: `TestReRaiseBringsADismissedRowBack` with one subtest per statement
  in behavior (model each on the read_first rig named for it; dismiss through DismissUpdate with the row's
  stored created_at, then raise, then read UpdatesForAccount and UnreadUpdateCount);
  `TestDismissedMoreRowRestartsItsCount`; `TestDismissedCommentRowLetsTheNextCommentIn`;
  `TestDismissedFirstAlertStaysGone`; `TestClearUpdatesBounds`.
- internal/service/updatesservice_test.go: ClearUpdates on fakeUpdatesQuerier; `TestClearValidates`.
- internal/service/updates_dismiss_test.go: `TestClearThenAReFollowComesBack`.
- internal/api/handlers/updates_dismiss_test.go: `TestBellClearOverHTTP` (two follower rows; the bounds are
  the largest id and the first row's created_at string from the raw JSON; a third account's clear with the
  same bounds leaves the owner's rows; the owner's clear gives 204, the poll is empty with unread 0, and
  `GET /profile?part=updates` holds neither `data-update-id`; one follower unfollows and follows again
  through p907Post and the next poll shows that row unread; 400 bodies as for dismiss).

Then build:
- internal/store/queries/updates.sql: change the two `more` bucket SET blocks to the shared_sql form (the
  count restarts at 1 after a dismissal) and say so in both comments; add ClearUpdates as in shared_sql with
  a comment (design call 6, including why rows beyond the 10 drawn are cleared and the accepted follower row
  edge). Run `sqlc generate`.
- internal/service/updatesservice.go: ClearUpdates on UpdatesQuerier; `func (s *UpdatesService) Clear(ctx
  context.Context, accountID, upTo int64, shownAt time.Time) (int64, error)`: upTo below 1 is
  ValidationError{Field: "up_to", Message: UpToMessage}, a zero shownAt the created_at one, else ClearUpdates
  with Now s.now().UTC(). Doc comment as for Dismiss.
- internal/api/handlers/updates.go: `ClearUpdatesRequest` with `UpTo int64 json:"up_to" example:"41"` and
  `CreatedAt time.Time json:"created_at"` (the largest id shown and the newest created_at shown, the first
  row's, exactly as GET /updates sent them), and the ClearUpdates handler shaped like DismissUpdate, 204
  always for a good body. Swagger notes: @Summary Clear your bell; @Description saying it hides every one of
  your own rows at or below both values from the bell and My activity and marks them read, that a row that
  arrived or was raised again after the list was drawn is left, that it changes only your rows and answers
  204 either way, the 400 and 401 lines; @Router /updates/clear [post].
- internal/api/router.go: `r.Post("/api/updates/clear", handlers.ClearUpdates(updates))` after the dismiss
  route, with a comment. internal/api/viewonly.go: `"/api/updates/clear": {},` and its bullet.
- internal/api/handlers/updates_e2e_test.go TestUpdatesRoutesNeedAnAccount and
  internal/api/handlers/moderator_view_only_e2e_test.go v8nOpenWrites: add the clear path with dated notes.

Commit (path limited, trailer):
`feat(quick-261207-mbh): Clear on the server, and removed rows come back when raised again`.
  </action>
  <verify>
    <automated>psql -lqt | cut -d'|' -f1 | grep -qw p11_mbh_exec && { echo "p11_mbh_exec exists, refusing"; exit 1; }; createdb p11_mbh_exec && sqlc generate && go build ./... && go vet ./internal/... && env -i PATH="$PATH" HOME="$HOME" DATABASE_URL='postgres://localhost:5432/p11_mbh_exec?sslmode=disable' go test ./internal/store/ ./internal/service/ ./internal/api/handlers/ -p 1 -count=1 -timeout 30m -run 'Dismiss|Clear|ReRaise|Migration|UpdatesRoutesNeedAnAccount|V8nEveryGatedWrite|Ceiling|Fading|Comment|ReliableAlert' ; rc=$?; dropdb p11_mbh_exec; [ $rc -eq 0 ] && env -u DATABASE_URL go test ./internal/service/ ./internal/api/ -count=1 && test "$(grep -c 'name: ClearUpdates' internal/store/queries/updates.sql)" -ge 1 && test "$(grep -c 'THEN updates.more_count + 1 ELSE 1 END' internal/store/queries/updates.sql)" -ge 2 && test "$(grep -c '"/api/updates/clear":' internal/api/viewonly.go)" -ge 1 && test "$(grep -rh 'read_at = NULL' internal/store/queries/ | grep -vc 'dismissed_at = NULL')" -eq 0</automated>
    Gate baselines (measured 2026-12-07): the ClearUpdates name in updates.sql [HEAD=0 EXPECT>=1]; the more row restart in updates.sql [HEAD=0 EXPECT>=2]; the clear path in viewonly.go [HEAD=0 EXPECT>=1]; re-raise lines without the dismissed clear, held from Task 1 [HEAD=7 EXPECT==0].
  </verify>
  <done>Each of the seven re-raise statements brings a dismissed row back unread (pinned per statement); a dismissed more row restarts at 1; a dismissed comment row never blocks the next one; a dismissed first alert stays gone; POST /api/updates/clear hides only the caller's rows inside both bounds and a re follow afterwards shows again; committed.</done>
</task>

<task type="auto" tdd="true">
  <name>Task 3: Clear all in the bell with its box, Swagger, PUSH.md, and the full gate</name>
  <files>web/templates/app_bar.html.tmpl, web/static/js/updates.js, web/static/js/app-bar.js, web/static/css/updates.css, web/updates_test.mjs, web/updates_contract_test.go, internal/api/handlers/swagger_test.go, docs/swagger.json, docs/swagger.yaml, docs/docs.go, docs/PUSH.md</files>
  <read_first>
    - web/templates/account_header.html.tmpl (the Log out box markup) and web/static/js/account-menu.js lines 222 to 310 (moving the box to the body, focus back to the opener)
    - web/templates/person.html.tmpl #person-confirm and web/static/js/person.js lines 958 to 1060 and 1185 to 1220 (busy buttons, the error line inside the box, cancel held while busy)
    - web/static/css/auth.css lines 690 to 800 (.logout-confirm, the page lock, .logout-confirm .inline-error)
    - web/static/js/app-bar.js onDocumentClick; web/updates_test.mjs load(), askBox fake (showModal, close), doc.fireDoc
    - internal/api/handlers/swagger_test.go around line 955 (the update routes list); git show da658570
    - docs/PUSH.md the "What stays in the bell and never reaches a phone" list
  </read_first>
  <behavior>
    - Clear all is hidden while the list is loading, failed, empty or the bell is stopped, and shown while it shows rows (stale included).
    - Pressing Clear all opens the box with the title focused and no request; Cancel closes it, sends nothing, keeps the list open and returns focus to Clear all; Escape (the cancel event) does the same while idle.
    - A click inside the box (doc.fireDoc('click', {target: a box button})) never closes the bell list.
    - Clear sends one POST to /api/updates/clear whose body is {"up_to": the largest drawn id, "created_at": the first drawn row's created_at string verbatim}; while it is sent both buttons are disabled and the cancel event is prevented.
    - On 204 the box closes, the list shows No updates yet, Clear all hides, focus is on the close X, and a poll runs whose answer is drawn; an answer asked before the clear finished is dropped.
    - On failure the box stays open with Couldn't clear. Try again., the rows are unchanged and the title takes focus.
    - A later poll that brings a row (a new one, or one raised again) draws it and shows Clear all again.
    - The Tab trap skips a hidden Clear all: with the hidden button first in the panel's focusable list (the fake's static array), Shift+Tab on the close X wraps to the last control and Tab on the last control wraps to the close X.
    - A box opened and closed by pointer presses (click detail above 0) puts focus back with focusVisible false; one closed by a key or Escape uses plain focus.
  </behavior>
  <action>
Per design calls 13 and 14 and the owner's words ("a small button in the bell", "both"). Tests first, then
build.

Template, web/templates/app_bar.html.tmpl:
- In `.bell-list__head`, between the title and the close button:
  `<button type="button" class="bell-list__clear" id="bell-clear" hidden>Clear all</button>`.
- Right after the closing tag of `#bell-list`, still inside the `{{if not .Nav.Demo}}` block:
  `<dialog id="bell-clear-confirm" class="logout-confirm bell-clear" aria-labelledby="bell-clear-title">`
  holding `<div class="logout-confirm__body">`, `<h2 class="logout-confirm__title" id="bell-clear-title"
  tabindex="-1">Clear all updates?</h2>`, `<p class="inline-error" id="bell-clear-error" role="alert"
  data-failed="Couldn't clear. Try again." hidden></p>`, and `<div class="logout-confirm__actions">` with
  `<button type="button" class="btn" id="bell-clear-cancel">Cancel</button>` and `<button type="button"
  class="btn btn--destructive" id="bell-clear-yes">Clear</button>`.
- One template comment for both: quick 261207-mbh, the owner's words, that it is the Log out box, that
  updates.js moves it to the body, and that app-bar.js keeps the list open behind it.

Script, web/static/js/updates.js:
- Add `CLEAR_URL = '/api/updates/clear'`, the clear button (`#bell-clear`) and the box parts (by their ids;
  the box is usable only when all parts exist and `showModal` is a function), `clearBusy = false` and
  `clearBounds = null`. At start, move the box to the end of `document.body` once when `document.body`
  exists and the box is not already its child (account-menu.js does the same).
- showOnly: the clear button is shown only when `which === 'rows'`.
- openClear: no drawn row means return; freeze `clearBounds = {upTo: the largest id in last.updates,
  createdAt: last.updates[0].created_at}` (the server's string); hide and empty the box error; `showModal()`;
  focus the title. Without a usable box: `window.confirm(the title's words)`, and on yes sendClear.
- sendClear: return when busy or no bounds; set busy, disable both buttons, `writesInFlight += 1; drawFrom =
  Infinity`; POST `{up_to: clearBounds.upTo, created_at: clearBounds.createdAt}`. On ok: `last.updates = []`,
  `shownKey = rowsKey([])`, `render([], sessionNew)` (shows No updates yet and hides Clear all), un-busy,
  close the box (its close handler then focuses the close X, because Clear all is hidden). On failure:
  un-busy, show the box error with its data-failed words through textContent, focus the title (without a
  usable box, show the same words in #bell-remove-error). Either way `writesInFlight -= 1` and, at 0,
  `drawFrom = pollSeq + 1; poll()`.
- Cancel: close the box unless busy. The box `cancel` event: preventDefault while busy. The box `close`
  event: clear the bounds; focus Clear all when it is shown and the list is open, else the close X when the
  list is open, else the bell trigger. No click handler on the box itself.
- No ring after taps (owner rule, quick 261202-shs, person.js `boxByTap` and `focusAfter`): keep
  `clearByTap`, set from the Clear all press (`evt.detail > 0`) and kept only while Cancel or Clear are also
  pressed by pointer (`clearByTap = clearByTap && evt.detail > 0`); the `cancel` event (Escape) sets it
  false. The close handler focuses with `{ focusVisible: false }` when `clearByTap` is true and with plain
  `focus()` otherwise, then resets it. A key press keeps the ring.
- Amend the header comment: the bell now has Clear all, which asks first, and the two write addresses.

web/static/js/app-bar.js onDocumentClick: also return early when the target is inside
`document.getElementById('bell-clear-confirm')` (looked up at click time; null safe), with a comment: the
Clear all box sits above the list and the list stays open behind it (quick 261207-mbh). Also fix trapTab,
which the hidden Clear all would break: it wraps between the first and last match of FOCUSABLE_SELECTOR, a
selector that also matches hidden buttons, so with Clear all placed before the X a loading, failed or empty
list would make the hidden Clear all the first stop (Shift+Tab on the X would leave the list and Tab on See
all updates would focus a hidden button). Keep the DOM order and drop every candidate that is hidden or sits
inside a hidden ancestor, walking the `hidden` property up to the panel (the fake's `hidden` is a property,
not an attribute). No request is added to this file.

Style, web/static/css/updates.css: `.bell-list__clear:not([hidden])` with the declarations of
`.bell-list__retry` (outlined, 8px corners, 44px min height, label size, semibold, page colour) plus
`margin-left: auto` so it sits beside the close X, and the same hover; in the forced colours block
`.bell-list__clear` gets `border-color: ButtonText` like retry; `.logout-confirm.bell-clear
.inline-error:not([hidden])` gets `margin: 0 0 var(--space-lg)` so the line sits between the title and the
buttons. Comments name quick 261207-mbh.

Tests, web/updates_test.mjs: build in load() the clear button inside the head (hidden), and the box as a
standalone fake dialog (not a child of the panel) with its parts, `showModal`, `close` firing `close`, and a
`disabled` property on the buttons; tests for every behavior line, using `doc.fireDoc('click', {target})`
for the app-bar.js check and `box.fire('cancel')` for Escape. web/updates_contract_test.go: in
TestBellCountMarkup add `id="bell-clear"` between `bell-list__head` and `aria-label="Close"` in the in order
list, add `id="bell-clear-confirm"`, `Clear all updates?`, `id="bell-clear-cancel"` and `id="bell-clear-yes"`
after `See all updates`, and change the Try again count from 3 to 4 (dated note extending Task 1's);
`bell-list__clear` joins updatesHiddenCapable and `.bell-list__clear` joins updatesTouchControls;
TestUpdatesScriptContract wants `/api/updates/clear` (dated notes).

Swagger: run `swag init -g internal/api/router.go -o docs` (the Makefile's swag target); restore `package
docs` in docs/docs.go if the generator changed it; `git diff --stat -- docs/` must show only the two new
operations, their two request definitions and the changed open writes sentence; find the cause of any other
churn before committing. internal/api/handlers/swagger_test.go: add `{"/updates/dismiss", "post"}` and
`{"/updates/clear", "post"}` to the update routes list with a dated note.

docs/PUSH.md: one dated line after the "What stays in the bell and never reaches a phone" list: Removing rows
(quick 261207-mbh, owner 2026-12-07: "both"): each bell row has a small x that removes it, and Clear all at
the top of the list removes every row shown, after one question. A removed row leaves the bell, its number
and My activity, and never touches a phone note already queued or sent. A row raised again later (a new
follow, a report fading again, a new moderator decision, more rolled up changes) comes back new.

Full gate on a fresh database: every package of the repo (no -run), the node tests and the contract tests.
Tasks 1 and 2 ran the database packages with -run, so this is the first run that can show their
regressions (for example a test that counts updates columns, or a fake querier elsewhere). A failure traced
to Task 1 or 2 code gets its own path limited commit, `fix(quick-261207-mbh): <what>`, with a dated note on
each changed test, made BEFORE the commit below and never folded into it. Then commit (path limited,
trailer): `feat(quick-261207-mbh): Clear all in the bell, asks first; Swagger and PUSH.md`. After it,
`sqlc generate` must leave no diff.

Deploy note for the SUMMARY (do not act on it): migration 00033 (and 00032 first, if the live database is
still at 31) must be applied with goose as an explicit step before this code serves, because the three bell
reads filter `u.dismissed_at`; on an older schema every bell poll of every signed in person answers 500.
  </action>
  <verify>
    <automated>psql -lqt | cut -d'|' -f1 | grep -qw p11_mbh_exec && { echo "p11_mbh_exec exists, refusing"; exit 1; }; go build ./... && go vet ./... && node --test web/*.mjs && createdb p11_mbh_exec && env -i PATH="$PATH" HOME="$HOME" DATABASE_URL='postgres://localhost:5432/p11_mbh_exec?sslmode=disable' go test ./... -p 1 -count=1 -timeout 60m ; rc=$?; dropdb p11_mbh_exec; [ $rc -eq 0 ] && sqlc generate && git diff --exit-code -- internal/store/sqlc && test "$(head -3 docs/docs.go | grep -c '^package docs$')" -ge 1 && test "$(grep -c 'Clear all updates?' web/templates/app_bar.html.tmpl)" -ge 1 && test "$(grep -c '/api/updates/clear' web/static/js/updates.js)" -ge 1 && test "$(grep -c 'bell-clear-confirm' web/static/js/app-bar.js)" -ge 1 && test "$(grep -c '"/updates/dismiss"' docs/swagger.json)" -ge 1 && test "$(grep -c '"/updates/clear"' docs/swagger.json)" -ge 1 && test "$(grep -c 'quick 261207-mbh' docs/PUSH.md)" -ge 1 && test "$(grep -c 'fetch(' web/static/js/app-bar.js)" -eq 0 && test -z "$(LC_ALL=C grep -l -e $'\xe2\x80\x93' -e $'\xe2\x80\x94' internal/store/migrations/00033_add_update_dismissed_at.sql internal/store/queries/updates.sql internal/store/queries/people.sql internal/store/queries/moderation.sql internal/store/queries/comment_moderation.sql internal/store/updates_dismiss_test.go internal/service/updatesservice.go internal/service/updatesservice_test.go internal/service/updates_dismiss_test.go internal/api/handlers/updates.go internal/api/handlers/updates_dismiss_test.go internal/api/handlers/updates_e2e_test.go internal/api/handlers/moderator_view_only_e2e_test.go internal/api/viewonly.go web/templates/app_bar.html.tmpl web/static/js/updates.js web/static/js/app-bar.js web/static/css/updates.css web/updates_test.mjs web/updates_contract_test.go docs/PUSH.md)" && test "$(LC_ALL=C grep -c -e $'\xe2\x80\x93' -e $'\xe2\x80\x94' internal/api/router.go)" -le 14 && test "$(LC_ALL=C grep -c -e $'\xe2\x80\x93' -e $'\xe2\x80\x94' internal/api/handlers/swagger_test.go)" -le 3</automated>
    Gate baselines (measured 2026-12-07; the guards hold at HEAD on purpose).
    Package docs line in docs/docs.go [HEAD=1 EXPECT>=1 GUARD MUTATION: da658570 a Swagger regeneration once rewrote the package clause]
    The box title in app_bar.html.tmpl [HEAD=0 EXPECT>=1]
    The clear address in updates.js [HEAD=0 EXPECT>=1]
    The box id in app-bar.js [HEAD=0 EXPECT>=1]
    Each of the two new paths in docs/swagger.json [HEAD=0 EXPECT>=1]
    The PUSH.md line [HEAD=0 EXPECT>=1]
    Request calls in app-bar.js [HEAD=0 EXPECT==0 GUARD MUTATION: Phase 3.4 pins app-bar.js request free]
    Dash holding files among the touched files that were dash free on 2026-12-07 [HEAD=absent EXPECT==absent GUARD MUTATION: owner rule, no long dashes]
    Dash lines in router.go [HEAD=14 EXPECT<=14 GUARD MUTATION: added lines must not raise the existing count]
    Dash lines in swagger_test.go [HEAD=3 EXPECT<=3 GUARD MUTATION: added lines must not raise the existing count]
  </verify>
  <done>Clear all shows only with rows, asks Clear all updates? in the Log out box style, keeps the list open behind the box, empties the list to No updates yet on success and keeps the box open with its line on failure; Swagger documents both routes with docs.go still in package docs; PUSH.md has its dated line; the whole repo passes on p11_mbh_exec, which is then dropped; node tests pass; sqlc generate leaves no diff; committed, not pushed.</done>
</task>

</tasks>

<threat_model>
## Trust Boundaries

| Boundary | Description |
|----------|-------------|
| browser to API | the id, up_to and created_at in the two POST bodies are untrusted |
| account to account | one account's request must never hide or reveal another account's bell rows |
| bell to later notes | a hidden row must not stop or recall later bell rows or phone notes it should not |

## STRIDE Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation Plan |
|-----------|----------|-----------|----------|-------------|-----------------|
| T-mbh-01 | Elevation of privilege | DismissUpdate, ClearUpdates | high | mitigate | Both statements are scoped by `account_id = sqlc.arg(account_id)` taken from the gate, never from the body; TestBellDismissOverHTTP and TestBellClearOverHTTP send another account's id and bounds and assert the owner's rows stay |
| T-mbh-02 | Information disclosure | the two handlers | medium | mitigate | 204 for every well formed body whether or not a row changed, so an id that is not the caller's reads exactly like a missing one; the tests assert the same status for both |
| T-mbh-03 | Tampering | stale taps and stale clears | medium | mitigate | created_at bound on both statements plus the up_to bound on Clear; the script sends the server's string verbatim; store tests cover a raised in place row and a fresh id row surviving |
| T-mbh-04 | Denial of service | uq_updates_comment_unread and later notes | medium | mitigate | Dismiss and Clear mark the row read, and the CHECK updates_dismissed_is_read enforces it; TestDismissedCommentRowLetsTheNextCommentIn; every re-raise clears dismissed_at (gate plus one test per statement) |
| T-mbh-05 | Denial of service | the two routes | low | accept | No rate gate, like the read mark: each call is one indexed UPDATE limited to the caller's own rows in the 7 day window |
| T-mbh-06 | Elevation of privilege | viewOnlyOpenWrites | low | mitigate | Opened on purpose for the exact two paths only (own rows, nothing anyone else sees); TestV8nEveryGatedWriteRefusedForAModerator still walks every other write |
| T-mbh-07 | Tampering | web/static/js/updates.js | low | mitigate | The x and the box words are textContent or setAttribute only; the id is checked with ID_PATTERN before it is drawn or sent; the contract test keeps one request call and no markup sink |
| T-mbh-SC | Tampering | npm/pip/cargo installs | low | accept | No package is installed or added; Go modules, npm and CDN pins are unchanged |
</threat_model>

<verification>
- `go build ./...` and `go vet ./...` pass.
- `node --test web/*.mjs` passes.
- `env -i PATH HOME DATABASE_URL=postgres://localhost:5432/p11_mbh_exec?sslmode=disable go test ./... -p 1 -count=1`
  passes on the fresh `p11_mbh_exec` only, created and dropped by the executor.
- `sqlc generate` leaves no diff after the last commit.
- No added line holds an en or em dash.
- The orchestrator runs its own full gate and the visual check on phone and laptop sizes afterward.
</verification>

<success_criteria>
- Each bell row has a small x that removes just that row at once; Clear all, shown only with rows, asks
  Clear all updates? and empties the list to No updates yet.
- Removed and cleared rows are gone from the bell, its number and My activity, and never a row the reader
  was not shown.
- New rows still come; every in place re-raise brings a dismissed row back new; a dismissed comment row never
  blocks the next; a dismissed first alert stays gone; no limit or phone note changes.
- Same on phone and laptop; 44px targets; Log out box behaviour for the question.
- Three path limited commits (one more per regression fix Task 3 finds) with the exact trailer, nothing
  pushed, STATE.md, ROADMAP.md and REQUIREMENTS.md untouched.
</success_criteria>

<output>
Create `.planning/quick/261207-mbh-bell-remove-one-row-with-x-and-clear-all/261207-mbh-SUMMARY.md` when done,
including the deploy note (migration 00033, after 00032, before this code serves traffic) and the accepted
edge of design call 6 (a follower row hidden by the follower rule when Clear all ran stays cleared after an
unmute; a re follow still raises it).
</output>
