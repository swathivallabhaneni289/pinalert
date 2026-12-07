-- name: InsertComment :one
-- Phase 8 plan 08 (PAGE-02, D-12): writes one comment or reply and returns the
-- new id and time. moderation_state is decided by the service from the text
-- check: clear for clear and borderline text (borderline also sets
-- needs_review and keeps the check scores), pending for text the check could
-- not finish (next_attempt_at must then be set, comments_pending_due). The
-- check columns hold scores only, never comment text. parent_id is always the
-- thread root and reply_to_id the comment actually answered; both are NULL for
-- a top level comment (comments_thread_shape).
INSERT INTO comments (
    report_id, account_id, parent_id, reply_to_id, body,
    moderation_state, needs_review, next_attempt_at, verdict, scores, model, checked_at
) VALUES (
    sqlc.arg(report_id), sqlc.arg(account_id), sqlc.narg(parent_id), sqlc.narg(reply_to_id), sqlc.arg(body),
    sqlc.arg(moderation_state), sqlc.arg(needs_review), sqlc.narg(next_attempt_at),
    sqlc.narg(verdict), sqlc.narg(scores)::jsonb, sqlc.narg(model), sqlc.narg(checked_at)
)
RETURNING id, created_at;

-- name: CommentTarget :one
-- One comment as the service needs it before it acts on it (reply, like, flag,
-- delete): which report it belongs to, who wrote it, where it sits in its
-- thread and whether it is still there, plus its author's username, username
-- screen and deleted flag so a reply can name the person answered (review W3).
-- account_id and the author fields stay inside the service: the service shows
-- the username only under the rule of CommentsForReport (screen clear, account
-- not deleted). No row means no such comment.
SELECT c.id, c.report_id, c.account_id, c.parent_id, c.reply_to_id,
       (c.deleted_at IS NOT NULL)::bool AS deleted,
       c.moderation_state,
       a.username AS author_username,
       a.username_screen AS author_username_screen,
       (a.deleted_at IS NOT NULL)::bool AS author_deleted
FROM comments c
JOIN accounts a ON a.id = c.account_id
WHERE c.id = sqlc.arg(comment_id);

-- name: CommentsForReport :many
-- The one place that decides, for one viewer, which comments of a report are
-- listed and what is shown about them (A-P8-2, D-12, D-14). Phase 9 plan 09-10
-- (D-12) added the block here and to comment_count in ReportExtrasForReports:
-- a comment written by someone the viewer blocked is never shown, a reply by
-- them drops out through the reply rule, and reply_to_author is NULL when the
-- answered author is blocked, so a blocked name never shows as a mention.
--
-- Visibility, written once in the CTE below:
--   shown       a comment is shown to the viewer when it is not deleted and it
--               is clear, or it is pending and the viewer wrote it (a held
--               comment is visible to its author only, T-08-33), and its author
--               is not someone the viewer blocked (person_blocks, D-12).
--   root        a thread root is listed when it is shown, or when it is deleted
--               or removed, or is a clear comment of a blocked author, and at
--               least one reply of it is shown. Such a row is a placeholder: it
--               carries no words, no name, no likes and no viewer flags, so
--               nothing tells who wrote it or what it said (D-14, review W4).
--               A blocked author's root with no shown reply is not listed.
--   reply       a reply is listed when it is shown and its root is listed.
--               Threads are one level deep, so a deleted reply is not listed.
--
-- Parameters: after_id lists roots with a larger id only (paging); root_cap
-- limits the number of roots, in id order; reply_cap is a bound per thread: at
-- most reply_cap replies of each listed root, oldest first (the service passes
-- CommentReplyCap). It was one total bound over every root until review WR-S02
-- (2026-10-29), which let one busy thread hide every later thread's replies.
-- reply_after lists replies with a larger id only: the page list passes 0, and
-- the reply paging of one thread (review fix round 2, SK-01) passes the last
-- reply id read, with after_id = root id - 1 and root_cap 1. shown_replies is
-- not touched by it and stays the whole thread's count.
--
-- Columns, in this order:
--   id, parent_id, reply_to_id   the thread position; parent_id is the root id
--                                for a reply and NULL for a root.
--   account_id                   service internal, used for IsOwn and CanDelete;
--                                it is 0 on a placeholder and never reaches a
--                                response.
--   body                         empty on a placeholder.
--   created_at                   when it was written.
--   gone                         '' for a shown comment, 'deleted', 'removed' or
--                                'hidden' (a clear comment of someone the viewer
--                                blocked) for a placeholder.
--   held                         true on the viewer's own pending comment.
--   author_username              NULL unless the author is the viewer, or the
--                                username screen is clear and the account is
--                                not deleted (A-P8-10, T-08-34).
--   author_kind                  'user', 'new_member', 'deleted_account', or ''
--                                for a placeholder.
--   reply_to_author              for a reply only: the username of the author of
--                                the comment it answered, and only when that
--                                comment is clear and not deleted, and its
--                                author's screen is clear and the account not
--                                deleted, and the viewer has not blocked that
--                                author; NULL otherwise (review W3, M3).
--   is_reporter                  the comment's account is the report's reporter
--                                account (reports.session_id joins
--                                sessions.session_id, as ReportVoteContext
--                                does); false on a placeholder.
--   likes, viewer_liked, viewer_flagged   0, false, false on a placeholder.
--   shown_replies                on a root (a placeholder included): the real
--                                number of its replies shown to the viewer, under
--                                the same rule as a listed reply, uncapped; 0 on
--                                a reply. It can be larger than the replies
--                                returned when the thread passes reply_cap.
--
-- The result is ordered by thread: each root, then its replies, oldest first.
-- A viewer id of 0 matches no account, so viewer 0 sees exactly the clear,
-- not deleted comments (TestCommentCountMatchesList pins this against
-- comment_count in ReportExtrasForReports).
WITH visible AS (
    SELECT c.id, c.parent_id, c.reply_to_id, c.account_id, c.body, c.created_at,
           c.deleted_at, c.moderation_state,
           EXISTS (SELECT 1 FROM person_blocks pb
                    WHERE pb.blocker_id = sqlc.arg(viewer_account_id)::bigint
                      AND pb.blocked_id = c.account_id) AS blocked,
           (c.deleted_at IS NULL
            AND (c.moderation_state = 'clear'
                 OR (c.moderation_state = 'pending' AND c.account_id = sqlc.arg(viewer_account_id)::bigint))
            AND NOT EXISTS (SELECT 1 FROM person_blocks pb
                             WHERE pb.blocker_id = sqlc.arg(viewer_account_id)::bigint
                               AND pb.blocked_id = c.account_id)) AS shown
    FROM comments c
    WHERE c.report_id = sqlc.arg(report_id)
),
roots AS (
    SELECT v.*
    FROM visible v
    WHERE v.parent_id IS NULL
      AND v.id > sqlc.arg(after_id)::bigint
      AND (v.shown
           OR ((v.deleted_at IS NOT NULL OR v.moderation_state = 'removed'
                OR (v.blocked AND v.moderation_state = 'clear'))
               AND EXISTS (SELECT 1 FROM visible r WHERE r.parent_id = v.id AND r.shown)))
    ORDER BY v.id
    LIMIT sqlc.arg(root_cap)::int
),
replies AS (
    SELECT x.id, x.parent_id, x.reply_to_id, x.account_id, x.body, x.created_at,
           x.deleted_at, x.moderation_state, x.blocked, x.shown
    FROM (
        SELECT v.*, ROW_NUMBER() OVER (PARTITION BY v.parent_id ORDER BY v.id) AS rn
        FROM visible v
        JOIN roots ON v.parent_id = roots.id
        WHERE v.shown
          AND v.id > sqlc.arg(reply_after)::bigint
    ) x
    WHERE x.rn <= sqlc.arg(reply_cap)::int
),
listed AS (
    SELECT * FROM roots
    UNION ALL
    SELECT * FROM replies
)
SELECT l.id,
       l.parent_id,
       l.reply_to_id,
       (CASE WHEN l.shown THEN l.account_id ELSE 0 END)::bigint AS account_id,
       (CASE WHEN l.shown THEN l.body ELSE '' END)::text AS body,
       l.created_at,
       (CASE WHEN l.shown THEN ''
             WHEN l.deleted_at IS NOT NULL THEN 'deleted'
             WHEN l.moderation_state = 'removed' THEN 'removed'
             ELSE 'hidden' END)::text AS gone,
       (l.shown AND l.moderation_state = 'pending')::bool AS held,
       au.username AS author_username,
       (CASE WHEN NOT l.shown THEN ''
             WHEN a.deleted_at IS NOT NULL THEN 'deleted_account'
             WHEN l.account_id = sqlc.arg(viewer_account_id)::bigint AND a.username IS NOT NULL THEN 'user'
             WHEN a.username_screen = 'clear' THEN 'user'
             ELSE 'new_member' END)::text AS author_kind,
       rn.username AS reply_to_author,
       (l.shown AND s.account_id IS NOT NULL AND s.account_id = l.account_id)::bool AS is_reporter,
       (CASE WHEN l.shown THEN (SELECT count(*) FROM comment_likes k WHERE k.comment_id = l.id) ELSE 0 END)::int AS likes,
       (l.shown AND EXISTS (SELECT 1 FROM comment_likes k
                             WHERE k.comment_id = l.id AND k.account_id = sqlc.arg(viewer_account_id)::bigint))::bool AS viewer_liked,
       (l.shown AND EXISTS (SELECT 1 FROM comment_flags f
                             WHERE f.comment_id = l.id AND f.account_id = sqlc.arg(viewer_account_id)::bigint))::bool AS viewer_flagged,
       (CASE WHEN l.parent_id IS NULL
             THEN (SELECT count(*) FROM visible r WHERE r.parent_id = l.id AND r.shown)
             ELSE 0 END)::int AS shown_replies
FROM listed l
JOIN accounts a ON a.id = l.account_id
JOIN reports rp ON rp.id = sqlc.arg(report_id)
LEFT JOIN sessions s ON s.session_id = rp.session_id
LEFT JOIN comments rt ON rt.id = l.reply_to_id
-- The two names are conditional LEFT JOINs, not CASE expressions, so sqlc types
-- them as nullable text (a CASE with a NULL branch comes out as interface{}).
-- au is the author under the A-P8-10 rule: a name only for a shown comment whose
-- account is not deleted and whose screen is clear, or the viewer's own. rn is
-- the author of the answered comment under the review W3 rule: a reply only,
-- the answered comment clear and not deleted, its author's screen clear and the
-- account not deleted, and not someone the viewer blocked (D-12, review M3).
LEFT JOIN accounts au ON au.id = l.account_id
    AND l.shown
    AND au.deleted_at IS NULL
    AND (l.account_id = sqlc.arg(viewer_account_id)::bigint OR au.username_screen = 'clear')
LEFT JOIN accounts rn ON rn.id = rt.account_id
    AND l.shown AND l.parent_id IS NOT NULL
    AND rt.deleted_at IS NULL AND rt.moderation_state = 'clear'
    AND rn.deleted_at IS NULL AND rn.username_screen = 'clear'
    AND NOT EXISTS (SELECT 1 FROM person_blocks pb
                     WHERE pb.blocker_id = sqlc.arg(viewer_account_id)::bigint
                       AND pb.blocked_id = rn.id)
ORDER BY COALESCE(l.parent_id, l.id), (l.parent_id IS NOT NULL), l.id;

-- name: MarkCommentDeleted :execrows
-- The author deletes their own comment (D-14): the words go, deleted_at is
-- stamped, and the row stays so likes, flags and replies keep their place. The
-- guard on account_id makes it author only, and the guard on deleted_at makes a
-- second call change nothing (zero rows), so it is idempotent. Zero rows means
-- not yours, not found or already gone; the service tells them apart with
-- CommentTarget.
UPDATE comments
SET body = '',
    deleted_at = sqlc.arg(now)
WHERE id = sqlc.arg(comment_id)
  AND account_id = sqlc.arg(account_id)
  AND deleted_at IS NULL;

-- name: LikeComment :one
-- One like per account per comment, by the primary key: a second call changes
-- nothing (the count is 0). A like is a personal row and is read by no trust
-- query (D-02). Returns how many likes were written, 1 or 0.
-- Quick 261207-niy (owner, 2026-12-07: "there is option, they can just like it,
-- so it should just say liked your comment or something"): in the same
-- statement, and only for a like actually written, the comment's writer gets
-- the one bell row of that comment (kind comment_liked). One row per comment
-- for its lifetime, raised in place by every new like: its time becomes the
-- like's own time, and it comes back unread and no longer removed (the plain
-- words: the read time and the removed time both go back to empty). A like and
-- its row can never disagree, because they are one statement.
-- The row is skipped when: the liker is the writer; the writer's account is
-- deleted; the writer muted the report (as InsertCommentUpdate); a block either
-- way; the writer muted the liker; the liker's account is not live or its
-- username is not set and clear. A listed moderator's like is not skipped here
-- (the service runs over the plain Queries); the bell read never names them,
-- so an accepted edge: such a like can raise the row, which then names another
-- liker or stays hidden.
-- The bell row never reaches a phone: every push enqueue query names a closed
-- kind list and push_outbox_kind_valid refuses any other kind.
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

-- name: UnlikeComment :execrows
-- Takes the viewer's like back. Zero rows when there was none. Quick
-- 261207-niy: the writer's bell row of that comment stays stored; the read rule
-- of the bell hides it while nobody who may be named still likes the comment.
DELETE FROM comment_likes
WHERE comment_id = sqlc.arg(comment_id)
  AND account_id = sqlc.arg(account_id);

-- name: CommentLikeState :one
-- How many likes a comment has and whether the viewer gave one, for the answer
-- to a like or unlike tap. Counts every like row; the service only calls it for
-- a comment the viewer may see.
SELECT (SELECT count(*) FROM comment_likes k WHERE k.comment_id = sqlc.arg(comment_id))::int AS likes,
       EXISTS (SELECT 1 FROM comment_likes k
                WHERE k.comment_id = sqlc.arg(comment_id)
                  AND k.account_id = sqlc.arg(account_id))::bool AS viewer_liked;

-- name: InsertCommentFlag :one
-- A flag on a comment. One flag per account per comment: a second call
-- conflicts and returns no row (pgx.ErrNoRows), which the service reads as
-- already flagged. A flag hides nothing by itself. reasons is the closed list
-- of report flags and note is NULL or 1 to 300 characters, both checked by the
-- table.
INSERT INTO comment_flags (comment_id, account_id, reasons, note)
VALUES (sqlc.arg(comment_id), sqlc.arg(account_id), sqlc.arg(reasons)::text[], sqlc.narg(note))
ON CONFLICT (comment_id, account_id) DO NOTHING
RETURNING id;

-- name: BlankAccountComments :execrows
-- Delete my account (A-P8-6): every comment the account wrote loses its words
-- and gets deleted_at, so it reads as a placeholder where others replied and
-- vanishes where nobody did. The rows stay, so replies, other people's likes
-- and flags and the audit trail keep their place. A comment already deleted is
-- left alone.
UPDATE comments
SET body = '',
    deleted_at = sqlc.arg(now)
WHERE account_id = sqlc.arg(account_id)
  AND deleted_at IS NULL;

-- name: DeleteAccountCommentLikes :exec
-- Delete my account: the likes the account gave are personal rows. The likes
-- other people gave to its comments stay with the comments.
DELETE FROM comment_likes WHERE account_id = sqlc.arg(account_id);

-- name: DeleteAccountCommentFlags :exec
-- Delete my account: the flags the account sent on comments are personal rows.
DELETE FROM comment_flags WHERE account_id = sqlc.arg(account_id);

-- name: CommentForNotify :one
-- Phase 8 plan 11 (D-16): what the notification step needs to know about one
-- comment, in one read: the comment's own report, author, thread position,
-- state and deleted flag, the author of the comment it answered (NULL for a top
-- level comment) and the report's reporter account (NULL when the report was
-- filed from a session with no account). The reporter is found the way
-- ReportVoteContext finds it: reports.session_id joins sessions.session_id.
-- These ids stay inside the service; none of them reaches a response or a log.
-- No row means no such comment.
SELECT c.id, c.report_id, c.account_id, c.parent_id, c.reply_to_id,
       c.moderation_state,
       (c.deleted_at IS NOT NULL)::bool AS deleted,
       rc.account_id AS reply_to_author_id,
       rs.account_id AS reporter_account_id
FROM comments c
JOIN reports r ON r.id = c.report_id
LEFT JOIN comments rc ON rc.id = c.reply_to_id
LEFT JOIN sessions rs ON rs.session_id = r.session_id
WHERE c.id = sqlc.arg(comment_id);

-- name: InsertCommentUpdate :execrows
-- The one place a comment notification is written (Phase 8 plan 11, D-16,
-- PAGE-02). It adds one update of kind comment_on_yours or reply_to_yours for
-- the recipient and returns how many rows it wrote (0 or 1). The row holds the
-- kind and the report id only: no comment words and no username are stored, the
-- sentence is written at read time (T-08-49).
--
-- It writes nothing when the recipient is the commenter (nobody is told about
-- their own comment), when the recipient muted the report (D-11), or when the
-- recipient's account is deleted. A recipient that does not exist writes
-- nothing either, because the rows come from accounts. One unread row per
-- account, report and kind: a second comment while the first is still unread
-- conflicts on uq_updates_comment_unread and does nothing, so thirty comments
-- are one row; once the person has read it, the next comment writes a new row.
-- The conflict predicate repeats the index predicate exactly, which is what
-- lets Postgres pick the partial index.
--
-- Comment rows never roll up into the "more" row and do not count toward the
-- hourly ceiling (the ceiling reads skip these kinds); the unread index is
-- their cap.
--
-- Phase 9 plan 09-10 (D-12, review M1) adds one more skip: a person_blocks row
-- from the recipient to the commenter writes nothing, so a blocked person's
-- comment or reply never reaches the blocker's bell and, because the phone note
-- is queued only from a row this insert wrote, never their phone either.
INSERT INTO updates (account_id, report_id, kind)
SELECT a.id, sqlc.arg(report_id)::bigint, sqlc.arg(kind)::text
FROM accounts a
WHERE a.id = sqlc.arg(recipient_account_id)::bigint
  AND a.id <> sqlc.arg(commenter_account_id)::bigint
  AND a.deleted_at IS NULL
  AND NOT EXISTS (
      SELECT 1
      FROM report_mutes m
      WHERE m.account_id = a.id
        AND m.report_id = sqlc.arg(report_id)::bigint
  )
  AND NOT EXISTS (
      SELECT 1
      FROM person_blocks pb
      WHERE pb.blocker_id = a.id
        AND pb.blocked_id = sqlc.arg(commenter_account_id)::bigint
  )
ON CONFLICT (account_id, report_id, kind)
    WHERE read_at IS NULL AND kind IN ('comment_on_yours', 'reply_to_yours')
    DO NOTHING;

-- name: ClaimDueCommentChecks :many
-- Phase 8 plan 14 (D-12): hands the held comments whose text check is due to
-- one claimant each. The claimed set is fixed once in a MATERIALIZED CTE and
-- then updated, rather than written as an IN (subquery), because the planner
-- may rescan an IN subquery that carries LIMIT and SKIP LOCKED and so lock and
-- return more rows than the batch limit (the same reason as
-- ClaimDueModerationChecks). SKIP LOCKED lets two workers claim different rows
-- without waiting on each other, and the lease makes a crashed claimant's row
-- claimable again once it lapses; check_attempts counts every claim. A comment
-- is never claimed when it is not held, when its author deleted it (its words
-- are already blanked, review W7), when it is not yet due, or when its report
-- has expired, was removed or is hidden for review (quick 261117-vvb: a held
-- comment on a hidden report waits for the moderator's Keep). now, the lease
-- end and the batch size come from the worker (its clock, 60 seconds, 5 rows). The only text that leaves this
-- query is the body, and only toward the screener. Postgres does not promise
-- the order of rows an UPDATE returns.
WITH due AS MATERIALIZED (
    SELECT c.id
    FROM comments c
    JOIN reports r2 ON r2.id = c.report_id
    WHERE c.moderation_state = 'pending'
      AND c.deleted_at IS NULL
      AND c.next_attempt_at <= sqlc.arg(now)::timestamptz
      AND (c.lease_until IS NULL OR c.lease_until < sqlc.arg(now)::timestamptz)
      AND r2.expires_at > sqlc.arg(now)::timestamptz
      AND r2.moderation_state NOT IN ('removed', 'review')
    ORDER BY c.next_attempt_at, c.id
    LIMIT sqlc.arg(batch_limit)::int
    FOR UPDATE OF c SKIP LOCKED
)
UPDATE comments cm
SET lease_until    = sqlc.arg(lease_until)::timestamptz,
    check_attempts = cm.check_attempts + 1
FROM due, reports r
WHERE cm.id = due.id
  AND r.id = cm.report_id
RETURNING cm.id, cm.body, cm.check_attempts, r.expires_at;

-- name: FinishCommentCheck :execrows
-- Settles a held comment with the check's answer: clear or removed, the review
-- mark for a borderline answer, the verdict, the scores and the model, with the
-- lease and the due time cleared. It changes the row only while it is still
-- pending and undeleted. That one condition is the whole guard: a moderator's
-- Keep or Remove (plan 08-13) holds the same row lock and has already moved the
-- state, so under READ COMMITTED this statement waits, re-reads the row, finds
-- it no longer pending and affects 0 rows, and an in flight check can never undo
-- the moderator's decision. The caller notifies only when exactly one row
-- changed, so the recipient is told once. Scores are numbers by category name,
-- never comment text.
UPDATE comments
SET moderation_state = sqlc.arg(moderation_state)::text,
    needs_review     = sqlc.arg(needs_review)::bool,
    verdict          = sqlc.arg(verdict)::text,
    scores           = sqlc.arg(scores)::jsonb,
    model            = sqlc.narg(model),
    checked_at       = sqlc.arg(checked_at)::timestamptz,
    next_attempt_at  = NULL,
    lease_until      = NULL,
    last_error       = NULL
WHERE id = sqlc.arg(comment_id)
  AND moderation_state = 'pending'
  AND deleted_at IS NULL;

-- name: RescheduleCommentCheck :execrows
-- Records a check that could not finish: when to try again and the error class
-- word (transient, quota or permanent; never provider text and never comment
-- text), and releases the lease. A quota or permanent error is given the
-- report's expiry as its next attempt, a time the claim never reaches. Touches
-- a row only while it is pending, so a moderator's decision stands.
UPDATE comments
SET next_attempt_at = sqlc.arg(next_attempt_at)::timestamptz,
    last_error      = sqlc.arg(last_error)::text,
    lease_until     = NULL
WHERE id = sqlc.arg(comment_id)
  AND moderation_state = 'pending';
