---
quick_id: 261207-niy
slug: bell-comment-rows-name-the-person
date: 2026-12-07
type: quick
phase: quick-261207-niy
plan: 01
wave: 1
depends_on: [261207-mbh]
autonomous: true
requirements: [QUICK-261207-NIY]
files_modified:
  - internal/store/migrations/00034_add_comment_liked_updates.sql
  - internal/store/migrations_test.go
  - internal/store/queries/updates.sql
  - internal/store/queries/comments.sql
  - internal/store/sqlc/models.go
  - internal/store/sqlc/updates.sql.go
  - internal/store/sqlc/comments.sql.go
  - internal/store/updates_named_rows_test.go
  - internal/store/updates_comment_liked_test.go
  - internal/service/updates.go
  - internal/service/updates_test.go
  - internal/service/updatescopy.go
  - internal/service/updatescopy_test.go
  - internal/service/updatesservice.go
  - internal/service/updatesservice_test.go
  - internal/service/publicface.go
  - internal/service/comments.go
  - internal/service/updates_named_rows_test.go
  - internal/service/updates_comment_liked_test.go
  - internal/service/commentupdates_test.go
  - internal/service/commentlikes_test.go
  - internal/service/pushcomments_test.go
  - internal/api/handlers/updates.go
  - internal/api/handlers/activity.go
  - internal/api/handlers/updates_named_rows_test.go
  - internal/api/handlers/activity_comment_liked_test.go
  - internal/api/handlers/swagger_test.go
  - internal/api/handlers/legal_e2e_test.go
  - web/static/js/updates.js
  - web/updates_test.mjs
  - web/updates_contract_test.go
  - web/templates/legal_body.html.tmpl
  - docs/PUSH.md
  - docs/swagger.json
  - docs/swagger.yaml
  - docs/docs.go
  - .planning/phases/08-report-page-and-comments/08-CONTEXT.md

estimate:
  tokens: 170000
  raw_tokens: 170000
  tasks: 3
  confidence: low

must_haves:
  truths:
    - "A comment row reads {username} commented on your report and a reply row reads {username} replied to your comment, where {username} is the newest person behind the row the reader may see named; with more people it reads {username} and 1 other commented on your report or {username} and N others commented on your report (the same pattern for replied); the bell, My activity's Updates list and the screen reader label all show exactly these words"
    - "The people behind a comment row are the clear, not deleted comments on that report (top level for a comment row, answering one of the reader's comments for a reply row) by other people, seen by the server after the reader last read an earlier row of that kind on that report and, for a read row, no later than its own read time; a comment that arrives after the row was read belongs to the next row, never to this one"
    - "Nobody is named or counted who is blocked either way, muted by the reader, deleted, without a clear username, or a listed moderator; when nobody behind a comment row may be named, or its report is a finished Rescue report, the row keeps today's words New comment on your report or New reply to your comment; a row whose comments are all gone still shows, with today's words, as it does today"
    - "When someone likes a comment of yours, your bell gets one row reading {username} liked your comment ({username} and 1 other liked your comment, {username} and N others liked your comment), which opens the report at that comment; a later like raises the same row again (new time, unread, no longer removed), never a second row"
    - "Your own like on your own comment writes no row; the like row shows, and counts in the red number, only while at least one current like of that still shown comment is by someone the reader may see named, so an unlike, a deleted account, a block, a mute or a removed or deleted comment takes it out of the bell and its number at once"
    - "No like row and no comment row ever reaches a phone or the push outbox, like rows never count toward the hourly change ceiling or roll into the And N more row, and the phone copy carries no username"
    - "Migration 00034 applies and rolls back cleanly on a database that holds like rows; the Policy likes bullet says the comment's writer sees the liker's username in the bell, never on the phone, and the terms version and Policy date stay 2026-12-02 and 2 December 2026"
  artifacts:
    - path: internal/store/queries/updates.sql
      provides: "BellRowPeople (the named people behind comment, reply and like rows of one page); the like row rule word for word in UpdatesForAccount, CountUpdatesForAccount and UnreadUpdateCount; UpdatesForAccount returns comment_id and comment_thread_id; comment_liked in both ceiling exclusion lists"
    - path: internal/store/migrations/00034_add_comment_liked_updates.sql
      provides: "updates.comment_id, kind comment_liked, the four arm updates_more_shape, uq_updates_comment_liked; Down deletes the like rows first"
    - path: internal/store/queries/comments.sql
      provides: "LikeComment as one statement that writes the like and, only for a like actually written, raises the one comment_liked row of the comment's writer (:one, returns the likes written)"
    - path: internal/service/updatescopy.go
      provides: "NamedCommentLine, the one home of the named words"
    - path: internal/service/updatesservice.go
      provides: "BellRowPeople on UpdatesQuerier, commentRowPeople, the named Event in List, the comment_liked branch, UpdateItem.CommentID and ThreadID"
    - path: internal/service/publicface.go
      provides: "the BellRowPeople wrapper that fills moderator_emails"
    - path: web/static/js/updates.js
      provides: "rowHref builds /?report=R&comment=C (and &thread=T) for a like row only from checked ids"
  key_links:
    - from: internal/service/updatesservice.go
      to: internal/store/queries/updates.sql
      via: "List reads UpdatesForAccount, then BellRowPeople once for the page's comment, reply and like rows; the like row rule in the three reads keeps the red number equal to the drawn rows"
    - from: internal/service/publicface.go
      to: internal/store/queries/updates.sql
      via: "the BellRowPeople wrapper sets ModeratorEmails, because the embedded *sqlcgen.Queries would pass a nil list that hides nobody"
    - from: internal/service/comments.go
      to: internal/store/queries/comments.sql
      via: "CommentService.setLike calls LikeComment; the bell row is raised inside that same statement and the notifier is never poked for a like"
    - from: internal/api/handlers/updates.go
      to: web/static/js/updates.js
      via: "UpdateWire.comment_id and thread_id (omitempty); updates.js links a comment_liked row to /?report=&comment= only after ID_PATTERN checks every id"
    - from: internal/api/handlers/activity.go
      to: web/templates/profile.html.tmpl
      via: "fillUpdatesPart sets Href to the comment address for a comment_liked row; the template is unchanged"
---

# Quick 261207-niy: bell comment rows name the person, and a bell row when someone likes your comment

<objective>
Owner, 2026-12-07, on the bell row "New comment on your report": "I think instead of saying new comment, it
should just keep it simple and maybe say this user commented. like how Instagram deals with these". Then,
the same day: "there is option, they can just like it, so it should just say liked your comment or
something."

Locked wording (orchestrator, from the owner's asks), no trailing period on any of them:
- comment_on_yours: `{username} commented on your report`
- reply_to_yours: `{username} replied to your comment`
- the new like row: `{username} liked your comment`
- more than one person behind one row: `{username} and 1 other commented on your report`, `{username} and N
  others commented on your report`, and the same pattern for replied and liked. {username} is the newest
  person behind the row the reader may see named.
- nobody behind a comment or reply row may be named: the row keeps today's words, `New comment on your
  report` or `New reply to your comment`.

Purpose: the bell reads like a person, calmly, and a like is told quietly in the bell (owner rule: few notes,
never piled up, never on a phone, never a sound).

Output: one batched read that names the people behind comment, reply and like rows; the named words in the
bell, My activity and the label; migration 00034 with the bell only like row written in the like's own
statement; the Policy likes sentence, PUSH.md, the Phase 8 D-16 amendment and Swagger.

This task lands AFTER quick 261207-mbh (remove one row with an x, and Clear all) is merged into main. It
builds on these mbh pieces, and only these:
1. Migration 00033: `updates.dismissed_at` and the CHECK `updates_dismissed_is_read`. This task's migration
   is therefore 00034, and the like row's raise clears `dismissed_at` with `read_at` in one SET line.
2. The line `AND u.dismissed_at IS NULL` that mbh put in UpdatesForAccount, CountUpdatesForAccount and
   UnreadUpdateCount right before the follower row rule of quick 261207-imq. The like row rule of this task
   is appended AFTER the follower row rule; neither earlier rule changes by one byte.
3. mbh's re-raise gate: every SET line of the query files that puts the read time back to empty also clears
   `dismissed_at` on the same line.
4. DismissUpdate, ClearUpdates, the x and Clear all, which apply to comment and like rows unchanged. A
   dismissed row is always read, so a dismissed comment row's read time bounds the people of the next row.
5. `fakeUpdatesQuerier` in internal/service/updatesservice_test.go already carrying DismissUpdate and
   ClearUpdates; this task adds BellRowPeople beside them.
6. mbh's web/static/js/updates.js (the x button, drawFrom, the Clear all box): this task touches only the
   constants block and rowHref.
7. mbh's Swagger operations and its dated PUSH.md line, which this task's regeneration and edits keep.
</objective>

<precondition_for_the_whole_task>
Before Task 1, assert mbh is merged and 00034 is free; halt and report if any check fails:
`test -f internal/store/migrations/00033_add_update_dismissed_at.sql && grep -q 'name: ClearUpdates' internal/store/queries/updates.sql && grep -q 'bell-clear-confirm' web/static/js/app-bar.js && test "$(grep -c 'u.dismissed_at IS NULL' internal/store/queries/updates.sql)" -ge 3 && ! ls internal/store/migrations/ | grep -q '^00034_'`
(Measured 2026-12-07 after mbh merged into main as 1fc0ef3d: the check passes. The bell list has no click handler
on a report link, so a like row's `/?report=R&comment=C` is a full navigation and map.js readCommentLink reads it
at start.)
</precondition_for_the_whole_task>

<design_calls>
The owner delegated the small design calls. Each one below is decided; the executor builds exactly this.

1. Names at read time, no new column for comment rows. `updates_more_shape` keeps `actor_id` NULL for the
   comment kinds, and a comment row stands for many comments anyway. One new batched read, BellRowPeople,
   answers for every comment, reply and like row of one page: the newest person who may be named, and how
   many people behind the row may be named. List calls it once, and only when the page holds such a row
   (the followNoteNames precedent), so every other list costs nothing more. It carries `moderator_emails`,
   and PublicFaceQueries gains one wrapper that fills it (the imq precedent; the router and the push worker
   already build UpdatesService over HideModerators).

2. Who is behind a comment row. The comments on the row's report that are not deleted and are clear; top
   level for comment_on_yours, answering one of the reader's own comments for reply_to_yours (exactly
   NotifyCommentVisible's split); by people other than the reader; "seen" (GREATEST of created_at and
   checked_at, the CommentPushStillHolds rule, so a held comment counts from when it cleared) after the
   largest read time of an EARLIER row of the same account, report and kind, and, when the row itself was
   read, no later than its own read time. Why not "since the row was raised": the comment is written in its
   own statement before its row (a held comment much earlier), so the comment that raised the row would be
   missed; and a read row would keep growing with comments that belong to the next row. Accepted edge: a
   comment written in the same instant as the reader's read mark can count on the older row and give the new
   row nobody to name, so the new row keeps today's words; never a wrong name. Second accepted edge: a
   comment row with no earlier row of its kind on that report has no lower bound, so comments written while
   the reader had muted the report (which wrote no row) can raise the and N others count on the first row
   after the unmute; the name is never wrong.

3. Who may be named: the shared named person rule of quick 261207-imq and PublicProfilePathsForViewer. A
   live account (profile_public), not deleted, a username that is set and clear, not a listed moderator, no
   block either way between the person and the reader, and the reader has not muted the person (mute stops
   every note from that person, Phase 9 D-12). The count counts only people who may be named, each once,
   so the line never hints at someone the reader may not see. The newest is the latest seen time, ties
   broken by the larger account id.

4. Today's words stay when nobody may be named, and the row keeps showing. The code today never hides a
   comment row when its comment is removed or deleted (CommentPushStillHolds: "The bell row is left as it
   is"), so a comment or reply row whose comments are all gone still shows, with today's words. A row on a
   report that is held, removed or gone still reads `This report is no longer available`, with no name. A
   row on a finished Rescue report keeps today's words and names nobody, because a finished Rescue report
   lists no comments (03.1 D-23), so its comments count as hidden.

5. One home for the words: `NamedCommentLine(k UpdateKind, username string, others int) string` in
   updatescopy.go. The bell, My activity (fillUpdatesPart and updatesHubSummary) and the screen reader label
   (updateRowLabel) all read `UpdateItem.Event`, so setting Event in List changes all three at once; no
   template, handler or script holds the words.

6. The phone path stays as it is. Comment notes have not reached a phone since 2026-11-03 (quick 261103-jal:
   EnqueueChangedFromUpdates is not called and a queued comment note is skipped as not_eligible), and the lock
   screen copy (pushcopy.go changeEventWords) is fixed words with no username or count (03.3 D-14). Naming
   the person there would also put a username on a lock screen. pushcopy.go, pushworker.go and push.sql are
   not touched; PUSH.md says the bell row names the person and the phone gets nothing.

7. The like row: a new kind `comment_liked` stored with the liked comment. Migration 00034 adds
   `updates.comment_id BIGINT REFERENCES comments(id)` (comments are never hard deleted; no DELETE FROM
   comments exists in any query), sets report_id to the comment's report so the existing report machinery
   works unchanged (the unavailable line, the type line, the trust line, the area, the link base), and
   keeps actor_id NULL (one row stands for many likers). `updates_more_shape` gets a fourth arm.

8. One like row per comment for its lifetime, raised in place: unique index `uq_updates_comment_liked` on
   (account_id, comment_id) where kind is comment_liked, read or unread, and every new like raises that row
   again (its created_at becomes the like's time, read and dismissed both cleared), as FollowAccount does
   since commit e14f029a. It is written inside LikeComment's own statement (a data modifying CTE, the
   FollowAccount pattern), so a like and its row can never disagree. The write skips: your own like on your
   own comment, a deleted writer, a writer who muted the report (as InsertCommentUpdate), a block either
   way, a writer who muted the liker, and a liker whose account is not live or whose username is not set
   and clear. A listed moderator's like is not skipped at write time (CommentService runs over the plain
   Queries); the read rule never names them. Accepted edge: a listed moderator's like can raise the row,
   which then names another liker or stays hidden. A re like after an unlike raises the row again, like a
   re follow; the like routes are already rate limited (LikeMiddleware).

9. The like row is shown only while it is true, by one read rule (the imq approach, no delete hooks). The
   like row rule (shared_sql) goes word for word into UpdatesForAccount, CountUpdatesForAccount and
   UnreadUpdateCount: at least one current like of that comment by someone other than the reader who may
   be named, and the comment is still the reader's, not deleted and clear. An unlike that leaves nobody to
   name, a deleted liker, a block, a mute, or the comment deleted, removed or held hides the row and its
   count at once, and they come back when it is true again. Accepted edge, as in imq and mbh: opening the
   bell marks read every row up to the newest shown id, hidden ones included.

10. The like row's names: the current likes of that comment by people other than the reader, under rule 3,
    newest by like time. In List a like row is read like a comment row (report line, type line, trust line,
    area), with Event from NamedCommentLine. If BellRowPeople gives it no name (a like taken back in the
    instant between the two reads), the row is left out of that one answer; the next poll agrees. A like
    row on a finished Rescue report reads `This report is no longer available` with no link and no name:
    there are no fallback words for a like, and that report lists no comments.

11. The like row opens the report at the liked comment: `/?report={report_id}&comment={comment_id}`, plus
    `&thread={root id}` when the liked comment is a reply. map.js already reads this address (quick
    261130-vb9, moderate.js commentHref builds the same one) and reveals the comment. The server sends
    `comment_id` and `thread_id` (omitempty) beside `report_id`; updates.js builds the address only after
    ID_PATTERN passes on each id it uses, and a like row never falls back to a bare report address.
    fillUpdatesPart builds the same address for My activity. Comment and reply rows keep linking as today.

12. Never on a phone and never in the limits. Every push enqueue query names a closed kind list and
    `push_outbox_kind_valid` refuses any other kind, so the push path needs no change; a database test after
    a dispatcher SweepOnce proves zero outbox rows. `comment_liked` is not an event kind (not in
    UpdateEventKinds or PushOnlyUpdateKinds, never passed to MayNotifyAboutReport), joins the two
    `kind NOT IN (...)` ceiling lists in AdvanceCursorAndInsertUpdate and MarkFadingAndInsertUpdate like
    new_follower, and is appended last to UpdateKinds (twenty kinds). UpdateTrustLine answers it like the
    two comment kinds. EventLine has no line for it (it always needs a name).

13. Policy. The bell names who liked your comment, which no screen showed before, so the likes bullet of
    "What Pinalert keeps" gains one sentence, locked: `When you like someone's comment, Pinalert tells them
    in the bell with your username, never on their phone.` No terms version change and no Policy date move
    (locked by the orchestrator; the precedent is quick 261127-qub and imq). The comment and reply rows name
    people whose username is already public beside their comment, so they add no Policy sentence.

14. Docs. docs/PUSH.md: amend the "Comment rows (Phase 8)" bullet and add a like bullet to "What stays in the
    bell and never reaches a phone". 08-CONTEXT D-16 ("Likes never notify") gets a dated amendment line. The
    comments.go file header ("Like, Unlike and Flag never notify anyone") gets a dated amendment.
</design_calls>

<shared_sql>
A. BellRowPeople, new in internal/store/queries/updates.sql right after UnreadUpdateCount, with a comment
header naming quick 261207-niy, the owner's words and design calls 2, 3 and 10. Task 1 writes it WITHOUT the
three parts marked "(Task 2)"; Task 2 adds them. Keep the CTE names; `rows` is avoided on purpose (a window
keyword). If sqlc cannot type a column, add an explicit cast; never move any part of the rule into Go.

```sql
-- name: BellRowPeople :many
WITH page AS (
    SELECT u.id, u.account_id, u.report_id, u.comment_id, u.kind, u.read_at,   -- u.comment_id is (Task 2)
           COALESCE((
               SELECT max(p.read_at)
               FROM updates p
               WHERE p.account_id = u.account_id
                 AND p.report_id = u.report_id
                 AND p.kind = u.kind
                 AND p.id < u.id
                 AND p.read_at IS NOT NULL
           ), '-infinity'::timestamptz) AS floor_at
    FROM updates u
    WHERE u.account_id = sqlc.arg(account_id)::bigint
      AND u.id = ANY(sqlc.arg(update_ids)::bigint[])
      AND u.kind IN ('comment_on_yours', 'reply_to_yours', 'comment_liked')   -- 'comment_liked' is (Task 2)
),
behind AS (
    SELECT pg.id AS update_id, c.account_id AS person_id,
           GREATEST(c.created_at, COALESCE(c.checked_at, c.created_at)) AS seen_at
    FROM page pg
    JOIN comments c ON c.report_id = pg.report_id
    LEFT JOIN comments t ON t.id = c.reply_to_id
    WHERE pg.kind IN ('comment_on_yours', 'reply_to_yours')
      AND c.deleted_at IS NULL
      AND c.moderation_state = 'clear'
      AND (CASE WHEN pg.kind = 'reply_to_yours'
                THEN t.account_id IS NOT DISTINCT FROM pg.account_id
                ELSE c.reply_to_id IS NULL END)
      AND GREATEST(c.created_at, COALESCE(c.checked_at, c.created_at)) > pg.floor_at
      AND (pg.read_at IS NULL OR GREATEST(c.created_at, COALESCE(c.checked_at, c.created_at)) <= pg.read_at)
    UNION ALL                                                                  -- this branch is (Task 2)
    SELECT pg.id, k.account_id, k.created_at
    FROM page pg
    JOIN comments lc ON lc.id = pg.comment_id
    JOIN comment_likes k ON k.comment_id = lc.id
    WHERE pg.kind = 'comment_liked'
      AND lc.account_id = pg.account_id
      AND lc.deleted_at IS NULL
      AND lc.moderation_state = 'clear'
),
named AS (
    SELECT b.update_id, b.person_id, a.username::text AS username, max(b.seen_at) AS seen_at
    FROM behind b
    JOIN page pg ON pg.id = b.update_id
    JOIN accounts a ON a.id = b.person_id
    WHERE b.person_id <> pg.account_id
      AND a.profile_public
      AND a.deleted_at IS NULL
      AND a.username IS NOT NULL
      AND a.username_screen = 'clear'
      AND (a.password_hash IS NOT NULL AND a.email = ANY(sqlc.arg(moderator_emails)::text[])) IS NOT TRUE
      AND NOT EXISTS (
          SELECT 1 FROM person_blocks pb
          WHERE (pb.blocker_id = pg.account_id AND pb.blocked_id = b.person_id)
             OR (pb.blocker_id = b.person_id AND pb.blocked_id = pg.account_id))
      AND NOT EXISTS (
          SELECT 1 FROM person_mutes m
          WHERE m.muter_id = pg.account_id AND m.muted_id = b.person_id)
    GROUP BY b.update_id, b.person_id, a.username
)
SELECT DISTINCT ON (n.update_id)
       n.update_id::bigint AS update_id,
       n.username::text AS username,
       (COUNT(*) OVER (PARTITION BY n.update_id))::bigint AS people
FROM named n
ORDER BY n.update_id, n.seen_at DESC, n.person_id DESC;
```

The trailing `-- ... (Task 2)` remarks above are plan markers only; do not copy them into the file. The read
is bounded: at most ActivityUpdatesListSize (50) update ids, all the reader's own; comments through
idx_comments_report (report_id, id); likes through the comment_likes primary key (comment_id, account_id);
earlier rows through idx_updates_account_created.

B. The like row rule (Task 2). Append it word for word to UpdatesForAccount, CountUpdatesForAccount and
UnreadUpdateCount, right after the closing of the follower row rule (each read already says `FROM updates u`
with qualified columns). Indentation follows each read; the tokens are identical.

```sql
  AND (u.kind <> 'comment_liked' OR EXISTS (
      SELECT 1
      FROM comment_likes k
      JOIN comments lc ON lc.id = k.comment_id
      JOIN accounts la ON la.id = k.account_id
      WHERE k.comment_id = u.comment_id
        AND lc.account_id = u.account_id
        AND lc.deleted_at IS NULL
        AND lc.moderation_state = 'clear'
        AND k.account_id <> u.account_id
        AND la.profile_public
        AND la.deleted_at IS NULL
        AND la.username IS NOT NULL
        AND la.username_screen = 'clear'
        AND (la.password_hash IS NOT NULL AND la.email = ANY(sqlc.arg(moderator_emails)::text[])) IS NOT TRUE
        AND NOT EXISTS (
            SELECT 1 FROM person_blocks b
            WHERE (b.blocker_id = u.account_id AND b.blocked_id = k.account_id)
               OR (b.blocker_id = k.account_id AND b.blocked_id = u.account_id))
        AND NOT EXISTS (
            SELECT 1 FROM person_mutes m
            WHERE m.muter_id = u.account_id AND m.muted_id = k.account_id)))
```

UpdatesForAccount (Task 2) also selects `u.comment_id, liked.parent_id AS comment_thread_id` after
`actor.username AS actor_username`, through `LEFT JOIN comments liked ON liked.id = u.comment_id` placed after
the actor join. sqlc must make both *int64.

C. LikeComment (Task 2), replacing today's statement in internal/store/queries/comments.sql. Annotation `:one`,
so the generated signature stays `(int64, error)` and LikeCommentParams keeps exactly CommentID and AccountID
(the demo memQuerier and the store tests compile unchanged). The bell row takes the like's own created_at.

```sql
-- name: LikeComment :one
WITH ins AS (
    INSERT INTO comment_likes (comment_id, account_id)
    VALUES (sqlc.arg(comment_id)::bigint, sqlc.arg(account_id)::bigint)
    ON CONFLICT (comment_id, account_id) DO NOTHING
    RETURNING comment_id, account_id, created_at
), bell AS (
    INSERT INTO updates (account_id, report_id, comment_id, kind, created_at)
    SELECT c.account_id, c.report_id, c.id, 'comment_liked', ins.created_at
    FROM ins
    JOIN comments c ON c.id = ins.comment_id
    JOIN accounts writer ON writer.id = c.account_id
    JOIN accounts liker ON liker.id = ins.account_id
    WHERE c.account_id <> ins.account_id
      AND writer.deleted_at IS NULL
      AND liker.profile_public
      AND liker.deleted_at IS NULL
      AND liker.username IS NOT NULL
      AND liker.username_screen = 'clear'
      AND NOT EXISTS (
          SELECT 1 FROM report_mutes rm
          WHERE rm.account_id = c.account_id AND rm.report_id = c.report_id)
      AND NOT EXISTS (
          SELECT 1 FROM person_blocks b
          WHERE (b.blocker_id = c.account_id AND b.blocked_id = ins.account_id)
             OR (b.blocker_id = ins.account_id AND b.blocked_id = c.account_id))
      AND NOT EXISTS (
          SELECT 1 FROM person_mutes m
          WHERE m.muter_id = c.account_id AND m.muted_id = ins.account_id)
    ON CONFLICT (account_id, comment_id) WHERE kind = 'comment_liked' DO UPDATE
    SET created_at = EXCLUDED.created_at,
        read_at = NULL, dismissed_at = NULL
)
SELECT COUNT(*)::bigint FROM ins;
```

D. Migration 00034 (Task 2), internal/store/migrations/00034_add_comment_liked_updates.sql. Kind list: the
00032 list (the newest migration that changed it; mbh's 00033 did not) with `comment_liked` appended. Up:

```sql
ALTER TABLE updates
    ADD COLUMN comment_id BIGINT REFERENCES comments(id);
ALTER TABLE updates
    DROP CONSTRAINT updates_kind_valid;
ALTER TABLE updates
    ADD CONSTRAINT updates_kind_valid CHECK (kind IN ('reached_live', 'hidden', 'resolved', 'fading', 'reliable_nearby', 'more', 'comment_on_yours', 'reply_to_yours', 'followed_posted', 'own_shown', 'own_review', 'own_kept', 'own_removed', 'own_restored', 'own_stays_removed', 'own_looked_at', 'own_comment_kept', 'own_comment_removed', 'new_follower', 'comment_liked'));
ALTER TABLE updates
    DROP CONSTRAINT updates_more_shape;
ALTER TABLE updates
    ADD CONSTRAINT updates_more_shape CHECK (
        (kind = 'more' AND report_id IS NULL AND actor_id IS NULL AND comment_id IS NULL AND bucket_start IS NOT NULL AND more_count >= 1)
        OR
        (kind = 'new_follower' AND report_id IS NULL AND actor_id IS NOT NULL AND comment_id IS NULL AND bucket_start IS NULL AND more_count = 0)
        OR
        (kind = 'comment_liked' AND report_id IS NOT NULL AND actor_id IS NULL AND comment_id IS NOT NULL AND bucket_start IS NULL AND more_count = 0)
        OR
        (kind NOT IN ('more', 'new_follower', 'comment_liked') AND report_id IS NOT NULL AND actor_id IS NULL AND comment_id IS NULL AND bucket_start IS NULL AND more_count = 0));
CREATE UNIQUE INDEX uq_updates_comment_liked
    ON updates (account_id, comment_id)
    WHERE kind = 'comment_liked';
```

Down, in this order: `DELETE FROM updates WHERE kind = 'comment_liked';`, `DROP INDEX uq_updates_comment_liked;`,
restore `updates_more_shape` exactly as 00032 Up wrote it, restore `updates_kind_valid` exactly as 00032 Up
wrote it, then `ALTER TABLE updates DROP COLUMN comment_id;`. No CONCURRENTLY anywhere (goose runs each file in
a transaction; TestMigrationsUpDown runs every Down on a database that may hold the new rows, so the DELETE
comes first).
</shared_sql>

<repo_rules>
Copied from the orchestrator and the owner's standing rules. Every one is binding on the executor.

- The executor's only database is `p11_niy_exec`: refuse if it already exists, `createdb`, use it only through
  an inline `env -i PATH="$PATH" HOME="$HOME" DATABASE_URL='postgres://localhost:5432/p11_niy_exec?sslmode=disable'`,
  `dropdb` when each run ends. Never set DATABASE_URL to `pinalert_test`, `p9_owner_uat2`, the live Supabase
  database or any database this executor did not create.
- No Python anywhere (scripts, one liners, suggestions). Use Go, shell tools or the Edit tool.
- No images in the repo. Never save screenshots.
- No long dashes (the em dash and the en dash characters) in any prose, comment, doc, test string, UI text or
  commit message. Use commas, colons or parentheses.
- UI words only from the objective's locked list and the locked Policy sentence. No hint text, no extra line.
- Commits are path limited: `git add -- <paths>` then `git commit -m "..." -- <paths>`. Never `git add -A`,
  never `git add .`. Check `git status --short` first: other sessions share the repo; commit only this task's
  paths.
- Every commit message ends with exactly this trailer line:
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`
- Never push. Do not edit `.planning/STATE.md`, `.planning/ROADMAP.md` or `.planning/REQUIREMENTS.md`.
- No server on ports 8080, 8090 or 8784. This task needs no server at all; the orchestrator does the visual
  check afterward.
- node --test on macOS has no timeout command. Run it in the background and kill it after 120 s:
  `log=$(mktemp); node --test web/*.mjs >"$log" 2>&1 & pid=$!; i=0; while kill -0 $pid 2>/dev/null && [ $i -lt 120 ]; do sleep 1; i=$((i+1)); done; if kill -0 $pid 2>/dev/null; then kill $pid; echo "node --test passed 120 s, killed"; false; else wait $pid; fi; rc=$?; tail -n 12 "$log"; test $rc -eq 0`
  (called NODE_GATE below; for one file, replace `web/*.mjs` with that file).
- An existing test that must change gets a one line dated note quoting the owner, in this form:
  `// Amended 2026-12-07 (owner: "maybe say this user commented. like how Instagram deals with these"; quick 261207-niy): <what changed>.`
  For a like test: `// Amended 2026-12-07 (owner: "it should just say liked your comment"; quick 261207-niy): <what changed>.`
- Never write the literal text of an emptied read time assignment in a SQL comment (mbh's re-raise gate reads
  every such line); describe it in words.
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
@.planning/quick/261207-mbh-bell-remove-one-row-with-x-and-clear-all/261207-mbh-PLAN.md
@internal/store/queries/updates.sql
@internal/store/queries/comments.sql
@internal/service/updatesservice.go
@internal/service/updatescopy.go
@internal/service/publicface.go
@web/static/js/updates.js
</context>

<tasks>

<task type="tracer">
  <name>Task 1: End to end, a comment row and a reply row name the newest person behind them</name>
  <files>internal/store/queries/updates.sql, internal/store/sqlc/updates.sql.go, internal/store/updates_named_rows_test.go, internal/service/updatescopy.go, internal/service/updatescopy_test.go, internal/service/updatesservice.go, internal/service/updatesservice_test.go, internal/service/publicface.go, internal/service/updates_named_rows_test.go, internal/service/commentupdates_test.go, internal/api/handlers/updates_named_rows_test.go</files>
  <precondition>mbh is merged and 00034 is free: the check in precondition_for_the_whole_task passes.</precondition>
  <read_first>
    - internal/store/queries/updates.sql UpdatesForAccount, CountUpdatesForAccount, UnreadUpdateCount (as mbh left them) and internal/store/queries/push.sql CommentPushStillHolds (the seen rule this read copies)
    - internal/store/queries/people.sql PublicProfilePathsForViewer (the named person rule) and internal/store/queries/comments.sql InsertCommentUpdate and CommentForNotify
    - internal/service/updatesservice.go List (the generic path from `if unavailable` to the end of the loop) and followNoteNames
    - internal/service/updatescopy.go EventLine, NewFollowerLine, FollowedPostedLine
    - internal/service/publicface.go (the wrapper pattern and the header list of queries that name a person)
    - internal/service/comments_test.go newCmsRig (reporter_r and alice_w clear, bobby_p pending, carol_c clear), internal/service/commentupdates_test.go TestCommentUpdateCarriesNoText, internal/service/followsweep_moderator_test.go (how a listed moderator is seeded and HideModerators is used)
    - internal/testutil/comments.go SeedComment and CommentSeed; internal/store/updates_new_follower_test.go (store test style, pgCode)
    - internal/api/handlers/moderate_comments_e2e_test.go p813Setup and postComment; internal/api/handlers/updates_e2e_test.go p32uPoll; internal/api/handlers/updates_new_follower_test.go
  </read_first>
  <action>
Build the thinnest complete path for the comment and reply rows, per the owner's words ("maybe say this user
commented. like how Instagram deals with these") and design calls 1 to 6. Write the tests first and watch
them fail, then build.

SQL. Add BellRowPeople to internal/store/queries/updates.sql right after UnreadUpdateCount, exactly as
shared_sql A WITHOUT its three Task 2 parts (no u.comment_id in page, no 'comment_liked' in page's kind list,
no UNION ALL branch). Comment header: quick 261207-niy, the owner's words, that it names the people behind
the comment and reply rows of one page (design call 2's window and why not "since the row was raised",
design call 3's rule, that the count counts only people who may be named), and that the earlier three reads
and their rules are untouched. Run `sqlc generate`; the generated row must be BellRowPeopleRow with UpdateID
int64, Username string, People int64, and the params AccountID, UpdateIds, ModeratorEmails.

Wrapper. internal/service/publicface.go: add `BellRowPeople` setting `arg.ModeratorEmails = q.moderators`
and calling through, with a one line doc ("never names a listed moderator behind a comment, reply or like
row (quick 261207-niy)"), and add the bell row names to the header comment's list of queries that name a
person.

Words. internal/service/updatescopy.go: add `NamedCommentLine(k UpdateKind, username string, others int)
string`. Verbs: UpdateCommentOnYours `commented on your report`, UpdateReplyToYours `replied to your
comment`. It returns "" for an empty username or any other kind; a negative others counts as 0; others 1
adds ` and 1 other` after the username, others 2 or more adds ` and N others` (strconv.Itoa); then a space
and the verb; no trailing period. Doc comment quoting the owner and the locked words. Amend the file header
with a dated note: the comment rows' first line may now name a person, read at read time from the comments
table, never stored. Amend the EventLine doc: the two comment lines are now the fallback when nobody behind
the row may be named.

List. internal/service/updatesservice.go:
- UpdatesQuerier gains `BellRowPeople(ctx, sqlcgen.BellRowPeopleParams) ([]sqlcgen.BellRowPeopleRow,
  error)` with a two line comment (quick 261207-niy, read once per page only when it holds such a row).
- New unexported type `rowPeople struct { Username string; People int }` and method
  `commentRowPeople(ctx, accountID int64, rows []sqlcgen.UpdatesForAccountRow) (map[int64]rowPeople,
  error)`: collect the ids of rows whose kind is UpdateCommentOnYours or UpdateReplyToYours; none means
  return nil, nil and make no call; else one BellRowPeople call, errors wrapped as "service: List: reading
  the people behind comment rows: %w". Call it in List right after followNoteNames.
- In the generic path, right after `item.Event = EventLine(kind)`: for the two comment kinds, when the
  report is not a finished Rescue report (`finishedRescue` is false) and the map has the row id, set
  item.Event to NamedCommentLine(kind, p.Username, p.People-1) when that is not empty. Nothing else about
  the row changes (report line, type line, trust line, area, link).
- Amend the List doc with a dated note (owner's words, design calls 2 to 4).

Tests:
- internal/store/updates_named_rows_test.go (package store_test, made up people at example.com, skips without
  DATABASE_URL): `TestBellRowPeopleNamesTheCommenters` with subtests: two clear commenters behind one unread
  comment row give people 2 and the newer one's name; after the row's read_at is set and a newer row of the
  same kind is inserted with a later comment, the old row keeps its two people and the new row has only the
  later commenter; each of these is neither named nor counted: the reader's own comment, a pending username,
  a deleted account, a block in each direction, a person the reader muted, a listed moderator (password set,
  email passed in moderator_emails), a removed comment, a deleted comment, a held (pending) comment; a held
  comment whose checked_at is after the floor counts from that time; for reply_to_yours only replies to the
  reader's own comments count; another account's update id and a non comment row answer no row.
- internal/service/updatescopy_test.go: `TestNamedCommentLineIsTheLockedWording` pinning, exactly:
  `carol_c commented on your report`, `carol_c and 1 other commented on your report`, `carol_c and 2 others
  commented on your report`, the three reply forms, "" for an empty username and for UpdateReachedLive, others
  -1 reading like 0, and no dash rune and no trailing period in any answer.
- internal/service/updatesservice_test.go: give fakeUpdatesQuerier `people []sqlcgen.BellRowPeopleRow` and a
  recording BellRowPeople; `TestListAsksForNamesOnlyWithCommentRows`: a page with no comment row makes no call;
  a page with one comment row and one reached_live row makes one call whose UpdateIds is just the comment row's
  id; a fake answer names the row, no answer leaves `New comment on your report`.
- internal/service/updates_named_rows_test.go (package service_test, on newCmsRig): `TestCommentRowsNameThePerson`
  with subtests: carol comments, the reporter's row reads `carol_c commented on your report`; alice comments
  while it is unread, `alice_w and 1 other commented on your report`; a third clear person (seed one, for
  example dave_d) makes `dave_d and 2 others commented on your report`; bob (pending) commenting changes
  nothing; carol replies to alice's comment and alice's row reads `carol_c replied to your comment`; a reply
  row whose only replier is bob reads `New reply to your comment`; the reporter blocks carol and mutes alice
  and the row falls back step by step to today's words; the only comment removed, or deleted, leaves the row
  showing `New comment on your report`; after MarkRead a new comment raises a new row naming only its
  writer while the old row keeps its names; a finished Rescue report's row reads `New comment on your report`;
  `TestCommentRowHidesAListedModerator`: the same data over `service.HideModerators(sqlcgen.New(pool), listed)`
  names nobody and over the plain `sqlcgen.New(pool)` names the moderator (the wrapper is what hides them).
- internal/service/commentupdates_test.go TestCommentUpdateCarriesNoText: with a dated owner note, the
  reporter's item Event is now exactly `alice_w commented on your report`; alice's item stays `New reply to
  your comment` (bobby_p is pending); the leak list drops `alice_w` (asserted instead to appear only in that
  Event) and keeps the comment words, `bobby_p` and `carol_c`.
- internal/api/handlers/updates_named_rows_test.go (package handlers_test): `TestBellCommentRowNamesTheCommenter`
  modelled on p813Setup and p32uPoll: a clear person comments on another person's report; that reporter's GET
  /api/updates row has event `{username} commented on your report` and a label starting `New. {username}
  commented on your report.`; GET /profile?part=updates holds the same words.

Commit (path limited, trailer as in repo_rules): `feat(quick-261207-niy): bell comment rows name the person`.
  </action>
  <verify>
    <automated>test -f internal/store/migrations/00033_add_update_dismissed_at.sql && grep -q 'name: ClearUpdates' internal/store/queries/updates.sql || { echo "mbh is not merged, halting"; exit 1; }; psql -lqt | cut -d'|' -f1 | grep -qw p11_niy_exec && { echo "p11_niy_exec exists, refusing"; exit 1; }; createdb p11_niy_exec && sqlc generate && go build ./... && go vet ./internal/... && env -i PATH="$PATH" HOME="$HOME" DATABASE_URL='postgres://localhost:5432/p11_niy_exec?sslmode=disable' go test ./internal/store/ ./internal/service/ ./internal/api/handlers/ -p 1 -count=1 -timeout 30m -run 'BellRowPeople|CommentRow|NamedCommentLine|CommentUpdate|ListAsksForNames|BellCommentRow|Dismiss|Clear|NewFollower' ; rc=$?; dropdb p11_niy_exec; [ $rc -eq 0 ] && env -u DATABASE_URL go test ./internal/service/ ./internal/api/handlers/ -count=1 && test "$(grep -c 'name: BellRowPeople' internal/store/queries/updates.sql)" -ge 1 && test "$(grep -c 'commented on your report' internal/service/updatescopy.go)" -ge 1 && test "$(grep -v '^[[:space:]]*//' internal/service/publicface.go | grep -c 'BellRowPeople')" -ge 1 && test "$(grep -c 'u.dismissed_at IS NULL' internal/store/queries/updates.sql)" -ge 3</automated>
    Gate baselines (measured on main e2f3a92c, 2026-12-07, before mbh): the BellRowPeople name in updates.sql [HEAD=0 EXPECT>=1]; the locked verb in updatescopy.go [HEAD=0 EXPECT>=1]; BellRowPeople in publicface.go outside comments [HEAD=0 EXPECT>=1]; mbh's removed row line in updates.sql [HEAD=0, after mbh 3, EXPECT>=3 GUARD: this task must not drop mbh's rule].
  </verify>
  <done>BellRowPeople names the newest person who may be named behind each comment and reply row of a page and counts them; GET /api/updates, My activity and the label read `{username} commented on your report`, `{username} and 1 other ...`, `{username} and N others ...` and the replied forms; nobody nameable, a finished Rescue report, or every comment gone keeps today's words; a listed moderator is never named over HideModerators; committed.</done>
</task>

<task type="auto" tdd="true">
  <name>Task 2: A bell row when someone likes your comment, raised in place, shown only while true, never pushed</name>
  <files>internal/store/migrations/00034_add_comment_liked_updates.sql, internal/store/migrations_test.go, internal/store/queries/comments.sql, internal/store/queries/updates.sql, internal/store/sqlc/models.go, internal/store/sqlc/comments.sql.go, internal/store/sqlc/updates.sql.go, internal/store/updates_comment_liked_test.go, internal/service/updates.go, internal/service/updates_test.go, internal/service/updatescopy.go, internal/service/updatescopy_test.go, internal/service/updatesservice.go, internal/service/comments.go, internal/service/updates_comment_liked_test.go, internal/service/commentlikes_test.go, internal/service/commentupdates_test.go, internal/service/pushcomments_test.go, internal/api/handlers/updates.go, internal/api/handlers/activity.go, internal/api/handlers/updates_named_rows_test.go, internal/api/handlers/activity_comment_liked_test.go, web/static/js/updates.js, web/updates_test.mjs, web/updates_contract_test.go</files>
  <read_first>
    - internal/store/migrations/00032_add_new_follower_updates.sql (comment style, the kind list and shape to extend) and 00033_add_update_dismissed_at.sql
    - internal/store/migrations_test.go TestMigration00031 (the migrate to a version, act, DownTo, Up again pattern)
    - internal/store/queries/people.sql FollowAccount (the CTE and the in place raise to mirror) and internal/store/queries/comments.sql LikeComment, UnlikeComment
    - internal/store/queries/updates.sql AdvanceCursorAndInsertUpdate and MarkFadingAndInsertUpdate (the two kind NOT IN lists)
    - internal/service/comments.go header, setLike; internal/demo/memcomments.go LikeComment (must keep compiling unchanged)
    - internal/service/updates.go the kind blocks, UpdateEventKinds, UpdateKinds, Valid; internal/service/updates_test.go TestUpdateKindsClosed
    - internal/service/commentlikes_test.go TestLikeOnePerAccount, internal/service/commentupdates_test.go TestLikesNotify, internal/service/pushcomments_test.go TestLikesNotifyNoPush and newPCRig, internal/service/followpush_test.go newFollowPushRig and internal/service/pushdispatch.go SweepOnce
    - internal/service/updates_new_follower_test.go (the shape of "goes away when it stops being true" and "never pushed" tests)
    - internal/api/handlers/updates.go UpdateWire and updateWire; internal/api/handlers/activity.go fillUpdatesPart
    - web/static/js/updates.js the constants block and rowHref; web/static/js/moderate.js commentHref; web/static/js/map.js readCommentLink; web/updates_test.mjs followerRow and its tests; web/updates_contract_test.go TestUpdatesScriptContract
  </read_first>
  <behavior>
    - Carol likes alice's comment: alice's bell has exactly one comment_liked row, unread, reading `carol_c liked your comment`, with report_id the comment's report, comment_id the comment and, for a reply, thread_id its root; counted in the red number.
    - A second clear liker while it is unread: `dave_d and 1 other liked your comment`, still one row; after alice reads it, a third like raises the same row (same id, new created_at, unread again); after alice dismisses it (mbh DismissUpdate), a new like brings it back unread.
    - Alice liking her own comment writes no row; bob (pending username) liking writes no row; a liker alice blocked, who blocked alice, or alice muted writes no row; a like on a report alice muted writes no row.
    - Unlike by the only nameable liker hides the row from List AND makes page.Unread equal the unread rows drawn; the same for the liker deleting the account, a block either way, alice muting the liker, alice's comment deleted, removed by a moderator, or held; a like back brings the same row back.
    - A listed moderator's like: over HideModerators the row is not shown and not counted; over the plain querier it shows (the wrapper is what hides it).
    - With UpdatesHourlyCeiling like rows already in the hour, AdvanceCursorAndInsertUpdate still writes a normal row, not a `more` row.
    - With alice holding a live push subscription and every alert on, after likes, a Refresh, a List and one dispatcher SweepOnce, push_outbox holds zero rows for alice and the comment notifier was never poked.
    - A like row on a report now withheld reads `This report is no longer available` with no link; on a finished Rescue report the same, with no name.
    - GET /api/updates gives kind comment_liked, event `carol_c liked your comment`, comment_id, thread_id only for a reply, label starting `New. carol_c liked your comment.`; My activity's row Href is `/?report=R&comment=C` (plus `&thread=T` for a reply).
    - In the bell script a comment_liked row links to `/?report=R&comment=C` (and `&thread=T` when thread_id passes ID_PATTERN) and carries the new mark; a non digit comment_id, a missing comment_id, `javascript:alert(1)` in any id, or available false give a plain row with no href; it never links to a bare `/?report=R`.
    - Migration 00034 Up then Down then Up passes with a like row present, and the shape check refuses a comment_liked row with no comment_id, one with an actor_id, and any other kind with a comment_id (SQLSTATE 23514); a second like row for one comment and account is SQLSTATE 23505.
  </behavior>
  <action>
Per the owner ("there is option, they can just like it, so it should just say liked your comment or
something") and design calls 7 to 12. Write the behavior tests first, see them fail, then build.

Schema. Create internal/store/migrations/00034_add_comment_liked_updates.sql exactly as shared_sql D, with goose
Up and Down markers and a plain comment header: quick 261207-niy, the owner's words, that this row holds the
liked comment's id beside its report (the comment is the news, many likers share one row, so actor_id stays
empty), one row per comment for its lifetime raised in place by each new like, never queued for a phone, and
that the kind list is 00032's with comment_liked appended. internal/store/migrations_test.go: add
`TestMigration00034` modelled on TestMigration00031: migrate to 34, write a comment_liked row with a direct
INSERT on the raw db (the file works at a goose version, not through sqlc), assert the four shape refusals and the 23505 of the behavior list, DownTo 33 (the like rows and
the column are gone, the 00032 shape and kind list are back), then Up again.

Write path. Replace LikeComment in internal/store/queries/comments.sql with shared_sql C and extend its comment
(design call 8, the skips, the raise in words only, the accepted moderator edge). Leave UnlikeComment
unchanged and say in its comment that the bell row stays stored and the read rule hides it.

Read path, internal/store/queries/updates.sql:
- Append shared_sql B to UpdatesForAccount, CountUpdatesForAccount and UnreadUpdateCount after the follower row
  rule; add the comment_id and comment_thread_id columns and the comments join to UpdatesForAccount (shared_sql
  B note). Extend the UpdatesForAccount comment (the like row rule, design call 9) and the one line notes of
  the other two reads.
- Add the three Task 2 parts of shared_sql A to BellRowPeople and amend its comment (design call 10).
- Add `'comment_liked'` to the `kind NOT IN (...)` list in AdvanceCursorAndInsertUpdate and in
  MarkFadingAndInsertUpdate, and say in their comments that like rows, like follower rows, never count toward
  the ceiling.
Run `sqlc generate`; UpdatesForAccountRow gains CommentID and CommentThreadID as *int64; LikeComment keeps
`(int64, error)` and LikeCommentParams keeps exactly CommentID and AccountID.

Service:
- internal/service/updates.go: `UpdateCommentLiked UpdateKind = "comment_liked"` in its own documented const
  block (bell only, never an event, never pushed, holds the liked comment and its report, one row per comment
  raised in place); append it LAST to UpdateKinds; the count words in the UpdateKinds and Valid comments become
  twenty.
- internal/service/updatescopy.go: NamedCommentLine gains UpdateCommentLiked with the verb `liked your comment`;
  UpdateTrustLine answers UpdateCommentLiked in the same case as the two comment kinds; EventLine's doc says the
  like row has no line of its own (it always needs a name).
- internal/service/updatesservice.go: UpdateItem gains `CommentID *int64` and `ThreadID *int64`, documented
  (set only on a comment_liked row that may be opened: the liked comment and, for a reply, its thread root; the
  row opens the report at that comment). commentRowPeople also collects UpdateCommentLiked rows. In the generic
  path, after the unavailable check: for UpdateCommentLiked, when finishedRescue is true read the row as
  unavailable (Event UnavailableLine, no report id, no name, no link, append, continue); when the map has no
  name skip the row (design call 10, a like taken back between the two reads); else it is built like a comment
  row (report id, category, severity, trust, area, report line) with Event from NamedCommentLine and CommentID
  and ThreadID from the row. Keep the order of the other branches.
- internal/service/comments.go: amend the file header ("Like, Unlike and Flag never notify anyone") and the
  Like doc with a dated note: a like now raises the writer's one bell row inside LikeComment, bell only; the
  notifier is never poked for a like and setLike is otherwise unchanged.

API:
- internal/api/handlers/updates.go: UpdateWire gains `CommentID *int64 json:"comment_id,omitempty"
  example:"88"` and `ThreadID *int64 json:"thread_id,omitempty" example:"80"`, each documented (only on a
  comment_liked row; the row opens /?report={report_id}&comment={comment_id}, with &thread={thread_id} for a
  reply); append `comment_liked` to the Kind enums tag; map both in updateWire. updateRowLabel needs no change.
- internal/api/handlers/activity.go fillUpdatesPart: for an available UpdateCommentLiked item with ReportID and
  CommentID set, Href is `/?report=R&comment=C`, plus `&thread=T` when ThreadID is set (strconv.FormatInt),
  set after the generic report Href; a dated note. updatesHubSummary already returns the event plus category
  for such a row; add a dated note to its doc only.

Bell script, web/static/js/updates.js: add `KIND_COMMENT_LIKED = 'comment_liked'` with a comment (quick
261207-niy, the address map.js reads since quick 261130-vb9). In rowHref, after the follower branch and before
the generic report branch: for a comment_liked row return the comment address only when `u.available ===
true` and ID_PATTERN passes on String(u.report_id) and String(u.comment_id), adding `&thread=` plus
String(u.thread_id) only when ID_PATTERN passes on it; otherwise the empty string, never falling through to the
bare report address. Words stay textContent only; nothing else in the file changes.

Tests:
- internal/store/updates_comment_liked_test.go (package store_test): `TestLikeCommentRaisesOneRow` (the write
  skips, one row per comment, the raise on a later like keeps the id and clears read_at and dismissed_at,
  LikeComment's count stays 1 then 0 for a repeat), `TestLikeRowRule` (each hide case of the behavior list
  through the three reads, and the count equals the drawn rows), `TestLikeRowsStayOutOfTheCeiling` mirroring
  TestUpdatesCeilingRollsUp, and `TestBellRowPeopleNamesTheLikers` (newest by like time, others counted once,
  every excluded person of design call 3).
- internal/service/updates_comment_liked_test.go (package service_test, on newCmsRig unless a case needs
  another rig): `TestCommentLikedBellRow`, `TestCommentLikedRowGoesAwayWhenItStopsBeingTrue` (one subtest per
  hide case, driven through the real service methods: Unlike, the real account delete, Block, Mute, the
  comment's Delete and a moderator Remove), `TestCommentLikedRowComesBack` (same id), 
  `TestCommentLikedRowHidesAListedModerator` over HideModerators as in Task 1, and `TestCommentLikedRowIsNeverPushed`
  (on newPCRig or newFollowPushRig with a device for the writer; the liker MUST get a clear username through
  testutil.SeedUsername, because SeedReporterAccount leaves the username empty and LikeComment writes no row
  for such a liker; assert first that the like row exists and shows unread in the writer's List, and only then
  that one dispatcher SweepOnce leaves zero outbox rows and the notifier calls unchanged, so the test can never
  pass with no row at all), plus the withheld and finished Rescue cases.
- internal/service/updatescopy_test.go: the three liked forms join TestNamedCommentLineIsTheLockedWording, and
  UpdateTrustLine answers comment_liked like comment_on_yours.
- internal/service/updates_test.go TestUpdateKindsClosed: 19 becomes 20, with a dated owner note.
- Amend with dated owner notes, changing only what the like row changes. In the cms rig alice_w and carol_c
  are clear and bobby_p is pending, so only carol's like writes a row; SeedReporterAccount gives no username, so
  a liker seeded that way writes none. commentlikes_test.go TestLikeOnePerAccount: the side rows grow by
  exactly one comment_liked row for alice (from carol; bob's pending like and alice's own like add nothing),
  zero outbox rows, notifier calls still 0. commentupdates_test.go TestLikesNotify: still no comment kind row
  and no notifier call; the side rows grow by exactly the one row from carol's like. pushcomments_test.go
  TestLikesNotifyNoPush: give the first of the ten likers a clear username with testutil.SeedUsername (the
  other nine keep none) and expect updates to grow by exactly one comment_liked row, with push_outbox and the
  pokes unchanged.
- internal/api/handlers/updates_named_rows_test.go: `TestBellLikeRowOverHTTP`: through POST /api/comments/{id}/like
  and /unlike (p813Setup style), the writer's GET /api/updates row matches the behavior list; after the unlike
  the row and its unread count are gone.
- internal/api/handlers/activity_comment_liked_test.go (package handlers, because fillUpdatesPart is
  unexported, imq's deviation 3): Href for a top level and for a reply, Summary is the event plus the category.
- web/updates_test.mjs: a `likedRow()` helper beside followerRow and tests for every script line of the
  behavior list (href, new mark, first focus, the hostile ids, available false, never a bare report link).
- web/updates_contract_test.go TestUpdatesScriptContract: with a dated note, the script must also hold
  `KIND_COMMENT_LIKED` and `'&comment='` (a row address is a checked id address, a checked profile path or a
  checked comment address, nothing else).

Commit (path limited, trailer): `feat(quick-261207-niy): a bell row when someone likes your comment`.
  </action>
  <verify>
    <automated>psql -lqt | cut -d'|' -f1 | grep -qw p11_niy_exec && { echo "p11_niy_exec exists, refusing"; exit 1; }; createdb p11_niy_exec && sqlc generate && go build ./... && go vet ./internal/... ./web/ && env -i PATH="$PATH" HOME="$HOME" DATABASE_URL='postgres://localhost:5432/p11_niy_exec?sslmode=disable' go test ./internal/store/ ./internal/service/ ./internal/api/handlers/ ./internal/demo/ -p 1 -count=1 -timeout 40m -run 'Migration|LikeComment|LikeRow|CommentLiked|BellRowPeople|BellLikeRow|ActivityUpdatesCommentLiked|Like|Ceiling|UpdateKindsClosed|NamedCommentLine|TrustLine|Dismiss|Clear|ReRaise|NewFollower' ; rc=$?; dropdb p11_niy_exec; [ $rc -eq 0 ] && env -u DATABASE_URL go test ./internal/service/ ./internal/api/handlers/ ./web/ -count=1 && log=$(mktemp) && { node --test web/updates_test.mjs >"$log" 2>&1 & pid=$!; i=0; while kill -0 $pid 2>/dev/null && [ $i -lt 120 ]; do sleep 1; i=$((i+1)); done; if kill -0 $pid 2>/dev/null; then kill $pid; echo "node --test passed 120 s, killed"; false; else wait $pid; fi; } && tail -n 8 "$log" && test "$(grep -c 'm.muted_id = k.account_id' internal/store/queries/updates.sql)" -ge 3 && test "$(grep -c "'comment_liked'" internal/store/migrations/00034_add_comment_liked_updates.sql)" -ge 3 && test "$(grep -c 'KIND_COMMENT_LIKED' web/static/js/updates.js)" -ge 2 && test "$(grep -rh 'read_at = NULL' internal/store/queries/ | grep -vc 'dismissed_at = NULL')" -eq 0 && test "$(grep -c "'new_follower', 'comment_liked')" internal/store/queries/updates.sql)" -ge 2</automated>
    Gate baselines (measured on main e2f3a92c, 2026-12-07): the mute line of the like row rule in updates.sql [HEAD=0 EXPECT>=3, one per bell read; confirm with grep -n that the three sit in UpdatesForAccount, CountUpdatesForAccount and UnreadUpdateCount]; comment_liked in the 00034 file [HEAD=absent EXPECT>=3]; KIND_COMMENT_LIKED in updates.js [HEAD=0 EXPECT>=2]; re-raise lines without the dismissed clear across the query files [HEAD=7 before mbh, 0 after mbh, EXPECT==0 GUARD: mbh's re-raise rule]; the two ceiling lists ending with new_follower and comment_liked [HEAD=0 EXPECT>=2].
  </verify>
  <done>Migration 00034 applies, refuses wrong shapes and rolls back with like rows present; a like writes the one row of the comment's writer in the like's own statement and later likes raise it in place; the row reads the named liked line, opens the report at the comment from the bell and from My activity, shows only while a nameable liker of a still shown comment remains, never counts toward the ceiling and never reaches the outbox; the kind count reads 20; the amended like tests pass; committed.</done>
</task>

<task type="auto">
  <name>Task 3: Policy sentence, PUSH.md, the Phase 8 note, Swagger, and the full gate on a fresh database</name>
  <files>web/templates/legal_body.html.tmpl, internal/api/handlers/legal_e2e_test.go, docs/PUSH.md, .planning/phases/08-report-page-and-comments/08-CONTEXT.md, docs/swagger.json, docs/swagger.yaml, docs/docs.go, internal/api/handlers/swagger_test.go</files>
  <read_first>
    - web/templates/legal_body.html.tmpl the "What Pinalert keeps" likes bullet (begins `The likes you give to comments`)
    - internal/api/handlers/legal_e2e_test.go (the Policy pins and TestTermsVersionFollowsPolicyDate)
    - docs/PUSH.md the "What stays in the bell and never reaches a phone" list and the "Comment rows (Phase 8)" bullet under Honest limits
    - .planning/phases/08-report-page-and-comments/08-CONTEXT.md D-16
    - internal/api/handlers/swagger_test.go the UpdateWire kind enum pin; git show da658570
  </read_first>
  <action>
Per design calls 6, 13 and 14 and the owner's two messages of 2026-12-07.

Policy: in web/templates/legal_body.html.tmpl append to the likes bullet of "What Pinalert keeps" (after its
last sentence) the locked sentence `When you like someone's comment, Pinalert tells them in the bell with your
username, never on their phone.` Do not touch CurrentTermsVersion (stays `2026-12-02`) or policyLastUpdated
(stays `2 December 2026`) and add no comment beside either. In internal/api/handlers/legal_e2e_test.go pin the
new sentence in the test that pins the likes bullet (or the nearest Policy pin test), with a dated owner note.

docs/PUSH.md:
- In "What stays in the bell and never reaches a phone", after the follower bullet, add: Someone liked your
  comment (quick 261207-niy, owner 2026-12-07: "it should just say liked your comment"). One row per comment,
  reading `{username} liked your comment` (with `and 1 other` or `and N others` when more people liked it),
  which opens the report at that comment. A later like brings the same row back new. It is never a phone note
  and never an outbox row, whatever the device switch says. It shows only while someone you may see named
  still likes that comment and the comment is still shown, so an unlike, a block, a mute, a deleted account or
  a removed or deleted comment takes it out of the bell and its number at once. Your own like makes no row. It
  never counts toward the hourly limit of report changes.
- In the "Comment rows (Phase 8)" bullet under Honest limits, replace the closing `A like or a flag writes
  nothing.` with `A flag writes nothing.` and add a dated sentence: Since 2026-12-07 (quick 261207-niy, owner:
  "maybe say this user commented. like how Instagram deals with these") the row names the newest person behind
  it, for example `{username} commented on your report` or `{username} and 2 others replied to your comment`,
  read at read time and never stored; when nobody behind it may be named it keeps New comment on your report or
  New reply to your comment. A phone still gets nothing about comments, and a phone note never carries a
  username.

.planning/phases/08-report-page-and-comments/08-CONTEXT.md: under D-16 add one amendment line in the file's
style: `Amended 2026-12-07 (owner, quick 261207-niy): the comment and reply rows name the newest person behind
them ("{username} commented on your report", "{username} replied to your comment", with "and N others"), read
at read time; and a like now notifies, bell only: one row per liked comment, "{username} liked your comment",
never on a phone ("there is option, they can just like it, so it should just say liked your comment or
something").`

Swagger: run `swag init -g internal/api/router.go -o docs` (the Makefile's swag target). Check the first lines
of docs/docs.go and restore `package docs` if the generator changed it (commit da658570). `git diff --stat --
docs/` must show only the UpdateWire changes (the comment_liked enum value, comment_id, thread_id); find the
cause of any other churn before committing. In internal/api/handlers/swagger_test.go append `"comment_liked"`
to the UpdateWire kind enum pin with a dated owner note, and assert comment_id and thread_id are documented as
integers.

Full gate on a fresh database: every package of the repo (no -run), the node tests and the contract tests.
Tasks 1 and 2 ran the database packages with -run, so this is the first run that can show their regressions
(for example a test elsewhere that likes a comment and then counts updates rows, a fake querier, or a demo
parity check). A failure traced to Task 1 or 2 code gets its own path limited commit, `fix(quick-261207-niy):
<what>`, with a dated owner note on each changed test, made BEFORE the docs commit and never folded into it.
Then commit the docs (path limited, trailer): `docs(quick-261207-niy): Policy, PUSH.md, Phase 8 note and
Swagger for named comment rows and likes`. After that commit `sqlc generate` must leave no diff.

Deploy note for the SUMMARY (do not act on it): migration 00034 (after 00032 and mbh's 00033, if the live
database is behind) must be applied with goose as an explicit step, never on boot, before this code serves,
because the three bell reads select and filter `u.comment_id` and LikeComment writes it: on an older schema
every bell poll of every signed in person, and every like, answers 500.
  </action>
  <verify>
    <automated>psql -lqt | cut -d'|' -f1 | grep -qw p11_niy_exec && { echo "p11_niy_exec exists, refusing"; exit 1; }; go build ./... && go vet ./... && log=$(mktemp) && { node --test web/*.mjs >"$log" 2>&1 & pid=$!; i=0; while kill -0 $pid 2>/dev/null && [ $i -lt 120 ]; do sleep 1; i=$((i+1)); done; if kill -0 $pid 2>/dev/null; then kill $pid; echo "node --test passed 120 s, killed"; false; else wait $pid; fi; } && tail -n 8 "$log" && createdb p11_niy_exec && env -i PATH="$PATH" HOME="$HOME" DATABASE_URL='postgres://localhost:5432/p11_niy_exec?sslmode=disable' go test ./... -p 1 -count=1 -timeout 60m ; rc=$?; dropdb p11_niy_exec; [ $rc -eq 0 ] && sqlc generate && git diff --exit-code -- internal/store/sqlc && test "$(head -3 docs/docs.go | grep -c '^package docs$')" -ge 1 && test "$(grep -c 'tells them in the bell with your username' web/templates/legal_body.html.tmpl)" -ge 1 && test "$(grep -c 'CurrentTermsVersion = "2026-12-02"' internal/service/profile.go)" -ge 1 && test "$(grep -c 'policyLastUpdated = "2 December 2026"' internal/api/handlers/legal.go)" -ge 1 && test "$(grep -c 'quick 261207-niy' docs/PUSH.md)" -ge 2 && test "$(grep -c 'comment_liked' docs/swagger.json)" -ge 1 && test -z "$(LC_ALL=C grep -l -e $'\xe2\x80\x93' -e $'\xe2\x80\x94' internal/store/migrations/00034_add_comment_liked_updates.sql internal/store/queries/updates.sql internal/store/queries/comments.sql internal/store/updates_named_rows_test.go internal/store/updates_comment_liked_test.go internal/service/updates.go internal/service/updates_test.go internal/service/updatescopy.go internal/service/updatescopy_test.go internal/service/updatesservice.go internal/service/updatesservice_test.go internal/service/publicface.go internal/service/comments.go internal/service/updates_named_rows_test.go internal/service/updates_comment_liked_test.go internal/service/commentupdates_test.go internal/service/commentlikes_test.go internal/service/pushcomments_test.go internal/api/handlers/updates.go internal/api/handlers/activity.go internal/api/handlers/updates_named_rows_test.go internal/api/handlers/activity_comment_liked_test.go internal/api/handlers/legal_e2e_test.go web/static/js/updates.js web/updates_test.mjs web/updates_contract_test.go web/templates/legal_body.html.tmpl docs/PUSH.md .planning/phases/08-report-page-and-comments/08-CONTEXT.md)" && test "$(LC_ALL=C grep -c -e $'\xe2\x80\x93' -e $'\xe2\x80\x94' internal/api/handlers/swagger_test.go)" -le 3</automated>
    Gate baselines (measured on main e2f3a92c, 2026-12-07; the guards hold at HEAD on purpose).
    Package docs line in docs/docs.go [HEAD=1 EXPECT>=1 GUARD MUTATION: da658570 a Swagger regeneration once rewrote the package clause]
    The locked Policy sentence in legal_body.html.tmpl [HEAD=0 EXPECT>=1]
    Terms version line in profile.go [HEAD=1 EXPECT>=1 GUARD MUTATION: a bell only Policy sentence keeps the terms version (6d050b2f, imq)]
    Policy date line in legal.go [HEAD=1 EXPECT>=1 GUARD MUTATION: the same, for the Policy date]
    Dated quick 261207-niy lines in PUSH.md [HEAD=0 EXPECT>=2]
    comment_liked in docs/swagger.json [HEAD=0 EXPECT>=1]
    Dash holding files among the touched files, all dash free on main e2f3a92c [HEAD=absent EXPECT==absent GUARD MUTATION: owner rule, no long dashes; mbh's touched files are dash free by its own gate]
    Dash lines in swagger_test.go [HEAD=3 EXPECT<=3 GUARD MUTATION: added lines must not raise the existing count]
  </verify>
  <done>The Policy likes bullet carries the locked sentence with the terms version and Policy date unchanged; PUSH.md and 08-CONTEXT say what the named comment rows and the like row are and that neither reaches a phone; Swagger documents comment_liked, comment_id and thread_id with docs.go still in package docs; the whole repo passes on p11_niy_exec, which is then dropped; the node tests pass; sqlc generate leaves no diff; committed, not pushed.</done>
</task>

</tasks>

<threat_model>
## Trust Boundaries

| Boundary | Description |
|----------|-------------|
| commenter or liker to the reader's bell | one account's comment or like makes another account's bell name them |
| server to bell script | report_id, comment_id and thread_id cross into an href in the browser |
| bell to phone channel | push enqueue queries and the outbox decide what reaches a lock screen |

## STRIDE Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation Plan |
|-----------|----------|-----------|----------|-------------|-----------------|
| T-niy-01 | Information disclosure | BellRowPeople and the like row rule | high | mitigate | Both carry moderator_emails; PublicFaceQueries fills BellRowPeople's and the three reads already go through imq's wrappers; TestCommentRowHidesAListedModerator and TestCommentLikedRowHidesAListedModerator run over HideModerators and prove the plain querier would name them |
| T-niy-02 | Information disclosure | the named words | high | mitigate | Only the public username is read (never an email, account id or comment words); the named person rule drops pending usernames, deleted accounts, blocks either way and people the reader muted, and the count counts only nameable people; store and service tests cover every case; TestCommentUpdateCarriesNoText still asserts no comment words reach the page |
| T-niy-03 | Information disclosure | rows on withheld or finished Rescue reports | medium | mitigate | A withheld report reads the unavailable line with no name; a finished Rescue report's comment row keeps today's words and its like row reads unavailable, since its comments are hidden (03.1 D-23); service tests pin both |
| T-niy-04 | Tampering | web/static/js/updates.js rowHref | medium | mitigate | The like row address is built only from ids that pass ID_PATTERN, never falls back to a bare report, and words stay textContent; node tests feed non digit and script ids; html/template escapes the My activity href |
| T-niy-05 | Information disclosure | push enqueue and push_outbox | high | mitigate | Closed kind lists in every enqueue query and push_outbox_kind_valid refuse comment_liked; pushcopy.go is untouched so no username reaches a lock screen; TestCommentLikedRowIsNeverPushed asserts zero outbox rows after SweepOnce and no notifier poke |
| T-niy-06 | Denial of service | LikeComment bell raise | medium | mitigate | One row per comment for its lifetime (uq_updates_comment_liked), raised in place, never a second row; like rows are outside the hourly ceiling so likes cannot push report changes into the rollup; the like routes keep LikeMiddleware |
| T-niy-07 | Repudiation | a like and its row | low | mitigate | Written in one statement (LikeComment CTE), so neither exists without the other |
| T-niy-08 | Information disclosure | the liker's identity | low | accept | Naming a liker to the comment's writer is the owner's explicit ask; the Policy likes bullet says so in the locked sentence; the orchestrator locked no terms version change |
| T-niy-SC | Tampering | npm/pip/cargo installs | low | accept | No package is installed or added; Go modules, npm and CDN pins are unchanged |
</threat_model>

<verification>
- `go build ./...` and `go vet ./...` pass.
- NODE_GATE over `web/*.mjs` passes within 120 s.
- `env -i PATH HOME DATABASE_URL=postgres://localhost:5432/p11_niy_exec?sslmode=disable go test ./... -p 1 -count=1`
  passes on the fresh `p11_niy_exec` only, created and dropped by the executor.
- `sqlc generate` leaves no diff after the last commit.
- No added line holds an en or em dash.
- The orchestrator runs its own full gate and the visual check of the named rows and the like row on phone and
  laptop sizes afterward.
</verification>

<success_criteria>
- A comment row reads `{username} commented on your report`, a reply row `{username} replied to your comment`,
  a like row `{username} liked your comment`, each with `and 1 other` or `and N others` when more people are
  behind it, in the bell, My activity and the screen reader label alike.
- Nobody is named or counted whom the reader may not see named; a comment or reply row with nobody to name keeps
  today's words and still shows.
- A like makes one bell row for the comment's writer, raised in place by later likes, opening the report at
  that comment, shown and counted only while true, never on a phone or in the outbox, never in the ceiling.
- Policy likes sentence, PUSH.md, the 08-CONTEXT D-16 amendment and Swagger updated; terms version and Policy
  date unchanged; docs.go keeps `package docs`.
- Three path limited commits (one more per regression fix Task 3 finds) with the exact trailer, nothing pushed,
  STATE.md, ROADMAP.md and REQUIREMENTS.md untouched.
</success_criteria>

<output>
Create `.planning/quick/261207-niy-bell-comment-rows-name-the-person/261207-niy-SUMMARY.md` when done, including
the deploy note (migration 00034, after 00032 and mbh's 00033, before this code serves traffic), the accepted
edges (design call 2: a comment written in the instant of a read mark may leave the new row unnamed, and the
first row after a report unmute may count comments written during the mute; design
call 8: a listed moderator's like can raise the row; design call 10: a like taken back between the two reads
drops the row from that one answer), and the note for the owner that the bell now tells a comment's writer who
liked it, which no screen showed before.
</output>
