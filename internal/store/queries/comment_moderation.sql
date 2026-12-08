-- Comment moderation (Phase 8 plan 13, D-12, D-14). A sibling of
-- moderation.sql, not a part of it: the report side is keyed and locked by
-- report (moderation_checks), while a comment carries its own check columns,
-- so Keep and Remove lock the comment row itself.
--
-- The moderator list carries the words, because a moderator must read them to
-- decide. It names nothing about the author: no account id, no email, no
-- username (T-08-65). A flag only lists a comment; hiding one needs Remove
-- (D-14, T-08-66). Amended 2026-11-26 (owner, quick 261126-w3y: "yeah do
-- both"): CommentModerationNames, read beside this list, names who wrote and
-- who flagged each comment for moderators, under the public name rule; still
-- no account id, email or real name.
--
-- Amended 2026-11-27 (owner, quick 261127-kn7: "yes do both", and a message on
-- every decision): a comment Keep or Remove may carry the moderator's message;
-- only then is the writer told, through their own bell row
-- (InsertOwnCommentUpdate), and CommentModeratorMessagesForAccount finds the
-- words for that row.
--
-- Amended 2026-11-30 (owner, quick 261130-lqw: "they should answer what it
-- is"): CommentModerationQueue also carries flag_notes, each open flag's
-- reasons and note, for moderators only; it names nobody, and who flagged
-- stays in CommentModerationNames.
--
-- The worker of plan 08-14 and this list skip rows with deleted_at set, because
-- MarkCommentDeleted and BlankAccountComments leave needs_review and the lease
-- columns alone.

-- name: CommentModerationQueue :many
-- Every comment a moderator has yet to decide, newest first, at most
-- sqlc.arg(row_limit): a clear comment with an open flag, a borderline comment
-- (needs_review), or a held comment whose check has not finished. A deleted
-- comment and a removed one are left out, as is a clear comment whose flags are
-- all dismissed.
--
-- Columns: id, report_id, category (of the comment's report), body,
-- created_at, moderation_state, needs_review, open_flags (count of undismissed
-- flags), flag_reasons (the distinct reasons of those flags, sorted), pending
-- (the check has not finished), flag_notes. Amended 2026-11-30 (owner, quick
-- 261130-lqw: "they should answer what it is"): flag_notes holds each open
-- flag with a note, its reasons and its note, newest first, at most 20, '[]'
-- when none, the FlagQueue subquery over comment_flags. It is for moderators
-- only and names nobody; who flagged stays in CommentModerationNames.
-- Amended 2026-11-30 (owner, quick 261130-vb9: "but these complaints doesnt
-- let me see the main report"): parent_id, the thread root of a reply (null
-- for a top level comment, migration 00018), so the moderator's link can open
-- the reply's thread.
-- Amended 2026-12-02 (owner, quick 261202-mci: "i really cant tell what the
-- complaint is and why is it reported"): scores and model, the check's
-- stored result (categories with scores, never comment text), and
-- flag_counts, each reason of the open flags with how many chose it, the
-- ReviewQueue shape, '{}' when none. The service sends scores and model only
-- for a comment the check called near the line.
SELECT c.id,
       c.report_id,
       c.parent_id,
       r.category,
       c.body,
       c.created_at,
       c.moderation_state,
       c.needs_review,
       (SELECT count(*) FROM comment_flags f
         WHERE f.comment_id = c.id AND f.dismissed_at IS NULL)::int AS open_flags,
       ARRAY(SELECT DISTINCT x.reason
               FROM comment_flags f, unnest(f.reasons) AS x(reason)
              WHERE f.comment_id = c.id AND f.dismissed_at IS NULL
              ORDER BY x.reason)::text[] AS flag_reasons,
       COALESCE((SELECT jsonb_agg(jsonb_build_object('reasons', n.reasons, 'note', n.note)
                                  ORDER BY n.created_at DESC, n.id DESC)
                   FROM (SELECT f.id, f.reasons, f.note, f.created_at FROM comment_flags f
                          WHERE f.comment_id = c.id AND f.dismissed_at IS NULL AND f.note IS NOT NULL
                          ORDER BY f.created_at DESC, f.id DESC
                          LIMIT 20) n), '[]'::jsonb)::jsonb AS flag_notes,
       (c.moderation_state = 'pending')::bool AS pending,
       c.scores,
       c.model,
       COALESCE((SELECT jsonb_object_agg(x.reason, x.n)
                   FROM (SELECT fr.reason, count(*) AS n
                           FROM comment_flags f, unnest(f.reasons) AS fr(reason)
                          WHERE f.comment_id = c.id AND f.dismissed_at IS NULL
                          GROUP BY fr.reason) x), '{}'::jsonb)::jsonb AS flag_counts
FROM comments c
JOIN reports r ON r.id = c.report_id
WHERE c.deleted_at IS NULL
  AND c.moderation_state <> 'removed'
  AND (c.needs_review
       OR c.moderation_state = 'pending'
       OR EXISTS (SELECT 1 FROM comment_flags f
                   WHERE f.comment_id = c.id AND f.dismissed_at IS NULL))
ORDER BY c.created_at DESC, c.id DESC
LIMIT sqlc.arg(row_limit);

-- name: LockCommentForModeration :one
-- Takes the row lock on one comment, the first statement of the Keep and Remove
-- transaction, and reads what the decision needs: whether it is deleted, its
-- state, whether it is marked for review and how many flags are open. No row
-- means an unknown comment. A moderator and the settle step of the worker queue
-- on this row.
SELECT c.id,
       c.moderation_state,
       (c.deleted_at IS NOT NULL)::bool AS deleted,
       c.needs_review,
       (SELECT count(*) FROM comment_flags f
         WHERE f.comment_id = c.id AND f.dismissed_at IS NULL)::int AS open_flags
FROM comments c
WHERE c.id = sqlc.arg(comment_id)
FOR UPDATE OF c;

-- name: KeepComment :execrows
-- Keep: the review mark is cleared and a held comment is released into the
-- normal rules (clear, with its due time and lease cleared). A removed comment
-- is never touched, so removal stays terminal, and neither is a deleted one.
-- The service runs it inside a transaction after LockCommentForModeration.
UPDATE comments
SET needs_review    = false,
    moderation_state = CASE WHEN moderation_state = 'pending' THEN 'clear' ELSE moderation_state END,
    next_attempt_at = CASE WHEN moderation_state = 'pending' THEN NULL ELSE next_attempt_at END,
    lease_until     = NULL
WHERE id = sqlc.arg(comment_id)
  AND deleted_at IS NULL
  AND moderation_state <> 'removed';

-- name: RemoveComment :execrows
-- Remove: the comment is withdrawn for everyone (the list reads it as the
-- removed placeholder when replies are shown under it). The review mark, the
-- due time and the lease are cleared so the worker never claims it again.
-- Amended 2026-11-27 (owner, quick 261127-qub: "multiple choice of why i
-- removed that"): the moderator's reason is stored with it, as RemoveReport
-- does. Comments have no Restore, so nothing clears it. Amended 2026-12-08
-- (owner: "yes" to a Restore of a removed comment): RestoreComment clears it.
UPDATE comments
SET moderation_state = 'removed',
    removed_reason  = sqlc.arg(removed_reason)::text,
    needs_review    = false,
    next_attempt_at = NULL,
    lease_until     = NULL
WHERE id = sqlc.arg(comment_id)
  AND deleted_at IS NULL
  AND moderation_state <> 'removed';

-- name: RestoreComment :execrows
-- Owner 2026-12-08, asked whether a mistaken comment Remove should be undone
-- from the moderator's Removed part: "yes". Restore shows a removed comment
-- again, as RestoreReport shows a removed report: it moves only a removed
-- comment its writer has not deleted, on a report that is not removed, to
-- clear, and clears the reason of the removal (comments_removed_reason_shape)
-- and the review mark. One row back means this call restored it; none means
-- the comment is not removed any more, was deleted, or its report is removed,
-- and the service answers that it was already handled. The service runs it
-- inside a transaction after LockCommentForModeration.
UPDATE comments c
SET moderation_state = 'clear',
    removed_reason  = NULL,
    needs_review    = false,
    next_attempt_at = NULL,
    lease_until     = NULL
FROM reports r
WHERE c.id = sqlc.arg(comment_id)
  AND r.id = c.report_id
  AND c.deleted_at IS NULL
  AND c.moderation_state = 'removed'
  AND r.moderation_state <> 'removed';

-- name: DismissCommentFlags :execrows
-- Closes every open flag on one comment, at the moment of the decision. Keep
-- and Remove both call it, so a decided comment leaves the flagged list.
UPDATE comment_flags
SET dismissed_at = now()
WHERE comment_id = sqlc.arg(comment_id)
  AND dismissed_at IS NULL;

-- name: InsertCommentModerationAction :exec
-- One audit row per Keep or Remove. It holds the comment id, the moderator's
-- account id and the action, never the comment text. Amended 2026-11-27
-- (owner, quick 261127-kn7): when the moderator wrote a message, the same
-- statement writes it with its word check result into
-- comment_moderation_action_messages, keyed by the new audit row. Amended
-- 2026-11-27 (owner, quick 261127-qub): a Remove also stores the reason the
-- moderator picked; a Keep stores none.
WITH action AS (
    INSERT INTO comment_moderation_actions (comment_id, moderator_account_id, action, reason)
    VALUES (sqlc.arg(comment_id), sqlc.arg(moderator_account_id), sqlc.arg(action), sqlc.narg(reason))
    RETURNING id
)
INSERT INTO comment_moderation_action_messages (action_id, message, screen)
SELECT action.id, sqlc.narg(message)::text, sqlc.narg(message_screen)::text
FROM action
WHERE sqlc.narg(message)::text IS NOT NULL;

-- name: InsertOwnCommentUpdate :execrows
-- Quick 261127-kn7 (owner 2026-11-27): the writer's own bell row about a
-- moderator's decision on their comment (own_comment_kept or
-- own_comment_removed), written only when the decision carries a message
-- (amended 2026-11-27, owner, quick 261127-qub: a Remove always writes it). It
-- is written in the decision's transaction, straight to the writer, never
-- queued for a phone, and it holds the comment's report id, never the
-- comment's words. A deleted writer account gets no row. A row of the same
-- kind that is already there moves to now, unread, with a fresh id, like
-- InsertOwnReportUpdate. Quick 261207-mbh: a row the writer removed from the
-- bell comes back when it is raised again here (the upsert also clears
-- dismissed_at). Amended 2026-12-08 (owner: "yes" to a Restore of a removed
-- comment): a Restore always writes own_comment_restored too.
INSERT INTO updates (account_id, report_id, kind)
SELECT c.account_id, c.report_id, sqlc.arg(kind)::text
FROM comments c
JOIN accounts a ON a.id = c.account_id
WHERE c.id = sqlc.arg(comment_id)
  AND a.deleted_at IS NULL
ON CONFLICT (account_id, report_id, kind) WHERE kind IN ('own_shown', 'own_review', 'own_kept', 'own_removed', 'own_restored', 'own_stays_removed', 'own_looked_at', 'own_comment_kept', 'own_comment_removed', 'own_comment_restored')
DO UPDATE SET id = nextval(pg_get_serial_sequence('updates', 'id')), created_at = now(), read_at = NULL, dismissed_at = NULL;

-- name: CommentModeratorMessagesForAccount :many
-- Quick 261127-kn7: every moderator decision on the given account's own
-- comments on the given reports, with its message (NULL where none), newest
-- first per report. The bell reads it once per page for the writer's own
-- comment rows. Nobody else's comments are read, and no moderator id or name
-- is selected. Amended 2026-11-27 (owner, quick 261127-qub): the reason of a
-- Remove too, NULL for a Keep and for a Remove made before 00030.
SELECT c.report_id, a.action, a.created_at, m.message, a.reason
FROM comment_moderation_actions a
JOIN comments c ON c.id = a.comment_id
LEFT JOIN comment_moderation_action_messages m ON m.action_id = a.id
WHERE c.account_id = sqlc.arg(account_id)
  AND c.report_id = ANY(sqlc.arg(report_ids)::bigint[])
ORDER BY c.report_id, a.created_at DESC, a.id DESC;

-- name: LatestCommentModerationActionIDs :many
-- Quick 261124-v8n (owner 2026-11-24, more than one moderator): the id of the
-- newest moderator decision on each of the given comments that has one, sent
-- back with the next comment Keep or Remove so a decision made meanwhile by
-- another moderator is answered as already handled.
SELECT comment_id, max(id)::bigint AS id
FROM comment_moderation_actions
WHERE comment_id = ANY(sqlc.arg(comment_ids)::bigint[])
GROUP BY comment_id;

-- name: LatestCommentModerationActionID :one
-- Quick 261124-v8n: the id of the newest moderator decision on one comment, 0
-- when it has none, read after the comment's row lock.
SELECT COALESCE(max(id), 0)::bigint AS id
FROM comment_moderation_actions
WHERE comment_id = sqlc.arg(comment_id);

-- name: CommentModerationNames :many
-- Quick 261126-w3y (owner 2026-11-26, "yeah do both"): who wrote and who
-- flagged each of the given comments, for the moderator list only, under the
-- same name rule as ModerationNamesForReports: poster_username only when the
-- writer's account is not deleted and its screen is clear (a conditional LEFT
-- JOIN, so sqlc types it as nullable text), poster_deleted for a deleted
-- account, and flaggers the newest 20 open flags as {username, deleted},
-- newest first, '[]' when none. No account id, email or display name is
-- selected, and nothing pairs a name with a flag reason.
SELECT c.id AS comment_id,
       pn.username AS poster_username,
       (pa.deleted_at IS NOT NULL)::bool AS poster_deleted,
       COALESCE((SELECT jsonb_agg(jsonb_build_object('username', fl.username, 'deleted', fl.deleted)
                                  ORDER BY fl.created_at DESC, fl.id DESC)
                   FROM (SELECT f.id, f.created_at,
                                CASE WHEN fa.deleted_at IS NULL AND fa.username_screen = 'clear'
                                     THEN fa.username END AS username,
                                (fa.deleted_at IS NOT NULL) AS deleted
                           FROM comment_flags f
                           JOIN accounts fa ON fa.id = f.account_id
                          WHERE f.comment_id = c.id AND f.dismissed_at IS NULL
                          ORDER BY f.created_at DESC, f.id DESC
                          LIMIT 20) fl), '[]'::jsonb)::jsonb AS flaggers
FROM comments c
JOIN accounts pa ON pa.id = c.account_id
LEFT JOIN accounts pn ON pn.id = c.account_id
    AND pn.deleted_at IS NULL AND pn.username_screen = 'clear'
WHERE c.id = ANY(sqlc.arg(comment_ids)::bigint[]);

-- name: CommentReportsForModeration :many
-- Quick 261130-vb9 (owner, 2026-11-30: "but these complaints doesnt let me see
-- the main report"): the reports the comments of CommentModerationQueue are
-- on, read once for the whole list by id, so the moderator screen can show the
-- report each flagged comment answers. Moderator only (the moderation route
-- group); the columns are the report's own words and times and its moderation
-- state, and it reads no session, email or person. ModerationService builds
-- the view from them through buildRows, as for a report item.
SELECT r.id,
       r.category,
       r.severity,
       r.description,
       r.created_at,
       r.expires_at,
       r.client_written_at,
       r.moderation_state,
       r.latitude,
       r.longitude
FROM reports r
WHERE r.id = ANY(sqlc.arg(report_ids)::bigint[])
ORDER BY r.id;

-- name: RemovedCommentQueue :many
-- Owner 2026-12-08, on the moderator screen ("i think removed comments should
-- also be placed in the removed section in the moderator and it should have a
-- dropdown for comments and reports"): the comments of the Removed part,
-- mirroring RemovedQueue. A comment is listed when it is removed, not
-- deleted, and its newest decision is a moderator's Remove made in the last
-- 30 days, newest removal first, at most 100 rows. A removal by the late text
-- check writes no audit row, so it is not listed, as in History; a deleted
-- comment has no words left and is left out, as in CommentModerationQueue.
-- total is how many comments the list holds before the 100 row cap.
--
-- The flags shown are the ones the Remove closed: DismissCommentFlags closes
-- every open flag in the decision, so a removed comment has no open flag. A
-- flag a Keep closed before it carries a dismissal no later than that Keep
-- and is left out. Each flag is read as on the Flagged comments list: the
-- count, each reason with how many chose it, the notes newest first (at most
-- 20) and who flagged them, newest 20, under the name rule of
-- CommentModerationNames. decided_by is the removing moderator's name as
-- LatestModerationActions reads it, NULL for a deleted moderator account. For
-- moderators only; no account id, email or session is selected.
--
-- Amended 2026-12-08 (owner, asked whether a mistaken comment Remove should
-- be undone: "yes"): last_action_id is the id of that Remove, sent back as
-- seen_action by Restore. A flag a Restore closed, or that was closed before a
-- Restore (by the Remove it undid), is left out like one a Keep closed, so a
-- comment removed again shows only the flags its new Remove closed.
WITH removed AS (
    SELECT c.id,
           c.report_id,
           c.parent_id,
           c.account_id,
           c.body,
           c.created_at,
           c.removed_reason,
           a.created_at AS removed_at,
           a.moderator_account_id,
           a.id AS last_action_id,
           count(*) OVER () AS total
    FROM comments c
    JOIN LATERAL (SELECT x.id, x.action, x.created_at, x.moderator_account_id
                    FROM comment_moderation_actions x
                   WHERE x.comment_id = c.id
                   ORDER BY x.id DESC
                   LIMIT 1) a ON a.action = 'remove'
    WHERE c.moderation_state = 'removed'
      AND c.deleted_at IS NULL
      AND a.created_at > now() - interval '30 days'
    ORDER BY a.created_at DESC, c.id DESC
    LIMIT 100
),
closed AS (
    SELECT f.id, f.comment_id, f.account_id, f.reasons, f.note, f.created_at
    FROM comment_flags f
    JOIN removed rc ON rc.id = f.comment_id
    WHERE f.dismissed_at IS NOT NULL
      AND NOT EXISTS (SELECT 1 FROM comment_moderation_actions k
                       WHERE k.comment_id = f.comment_id
                         AND k.action IN ('keep', 'restore')
                         AND k.created_at >= f.dismissed_at)
)
SELECT rc.id,
       rc.report_id,
       rc.parent_id,
       r.category,
       rc.body,
       rc.created_at,
       rc.removed_reason,
       rc.removed_at::timestamptz AS removed_at,
       ma.display_name AS decided_by,
       pn.username AS poster_username,
       (pa.deleted_at IS NOT NULL)::bool AS poster_deleted,
       (SELECT count(*) FROM closed f WHERE f.comment_id = rc.id)::int AS flag_total,
       COALESCE((SELECT jsonb_object_agg(x.reason, x.n)
                   FROM (SELECT fr.reason, count(*) AS n
                           FROM closed f, unnest(f.reasons) AS fr(reason)
                          WHERE f.comment_id = rc.id
                          GROUP BY fr.reason) x), '{}'::jsonb)::jsonb AS flag_counts,
       COALESCE((SELECT jsonb_agg(jsonb_build_object('reasons', n.reasons, 'note', n.note)
                                  ORDER BY n.created_at DESC, n.id DESC)
                   FROM (SELECT f.id, f.reasons, f.note, f.created_at FROM closed f
                          WHERE f.comment_id = rc.id AND f.note IS NOT NULL
                          ORDER BY f.created_at DESC, f.id DESC
                          LIMIT 20) n), '[]'::jsonb)::jsonb AS flag_notes,
       COALESCE((SELECT jsonb_agg(jsonb_build_object('username', fl.username, 'deleted', fl.deleted)
                                  ORDER BY fl.created_at DESC, fl.id DESC)
                   FROM (SELECT f.id, f.created_at,
                                CASE WHEN fa.deleted_at IS NULL AND fa.username_screen = 'clear'
                                     THEN fa.username END AS username,
                                (fa.deleted_at IS NOT NULL) AS deleted
                           FROM closed f
                           JOIN accounts fa ON fa.id = f.account_id
                          WHERE f.comment_id = rc.id
                          ORDER BY f.created_at DESC, f.id DESC
                          LIMIT 20) fl), '[]'::jsonb)::jsonb AS flaggers,
       rc.last_action_id::bigint AS last_action_id,
       rc.total::bigint AS total
FROM removed rc
JOIN reports r ON r.id = rc.report_id
JOIN accounts pa ON pa.id = rc.account_id
LEFT JOIN accounts pn ON pn.id = rc.account_id
    AND pn.deleted_at IS NULL AND pn.username_screen = 'clear'
LEFT JOIN accounts ma ON ma.id = rc.moderator_account_id
ORDER BY rc.removed_at DESC, rc.id DESC;
