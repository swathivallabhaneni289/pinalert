-- Quick 261127-kn7 (owner 2026-11-27: "in the history we should be able to
-- change the date, day or year to check these reports", "i dont want them to be
-- clumped up together"): the moderator's History, one India day of decisions
-- at a time. Moderators only.
--
-- Built from the two audit tables only. An answer to an ask for review is
-- already a restore or keep_removed audit row; a late text check removal is not
-- a moderator decision and is not listed. The day's bounds (day_start
-- included, day_end not) are computed in Go, so no time zone is named here.
--
-- decided_by is the deciding moderator's name as quick 261124-v8n shows it, NULL
-- for a deleted moderator account. item_last_action_id is the newest decision
-- on that item now, which the screen sends back as seen_action. No email,
-- session id or account id is selected.

-- name: ReportDecisionHistory :many
-- The report decisions of one day, newest first, at most row_limit.
SELECT a.id,
       a.report_id,
       a.action,
       a.reason,
       a.created_at,
       acc.display_name AS decided_by,
       m.message,
       m.screen AS message_screen,
       r.category,
       r.severity,
       r.description,
       r.created_at AS item_at,
       r.moderation_state,
       (SELECT max(x.id) FROM moderation_actions x WHERE x.report_id = a.report_id)::bigint AS item_last_action_id
FROM moderation_actions a
JOIN reports r ON r.id = a.report_id
LEFT JOIN accounts acc ON acc.id = a.moderator_account_id
LEFT JOIN moderation_action_messages m ON m.action_id = a.id
WHERE a.created_at >= sqlc.arg(day_start)::timestamptz
  AND a.created_at < sqlc.arg(day_end)::timestamptz
ORDER BY a.created_at DESC, a.id DESC
LIMIT sqlc.arg(row_limit);

-- name: CommentDecisionHistory :many
-- The comment decisions of one day, newest first, at most row_limit. A deleted
-- comment's words are as stored (empty) and deleted says so. Amended
-- 2026-11-27 (owner, quick 261127-qub): the reason of a comment Remove, NULL
-- for a Keep and for a Remove made before 00030.
SELECT a.id,
       a.comment_id,
       c.report_id,
       a.action,
       a.reason,
       a.created_at,
       acc.display_name AS decided_by,
       m.message,
       m.screen AS message_screen,
       r.category,
       c.body,
       c.created_at AS item_at,
       c.moderation_state,
       (c.deleted_at IS NOT NULL)::bool AS deleted,
       (SELECT max(x.id) FROM comment_moderation_actions x WHERE x.comment_id = a.comment_id)::bigint AS item_last_action_id
FROM comment_moderation_actions a
JOIN comments c ON c.id = a.comment_id
JOIN reports r ON r.id = c.report_id
LEFT JOIN accounts acc ON acc.id = a.moderator_account_id
LEFT JOIN comment_moderation_action_messages m ON m.action_id = a.id
WHERE a.created_at >= sqlc.arg(day_start)::timestamptz
  AND a.created_at < sqlc.arg(day_end)::timestamptz
ORDER BY a.created_at DESC, a.id DESC
LIMIT sqlc.arg(row_limit);

-- name: DecisionHistoryCounts :one
-- How many report and comment decisions the day holds, not capped.
SELECT (SELECT count(*) FROM moderation_actions a
         WHERE a.created_at >= sqlc.arg(day_start)::timestamptz
           AND a.created_at < sqlc.arg(day_end)::timestamptz)::bigint AS report_count,
       (SELECT count(*) FROM comment_moderation_actions c
         WHERE c.created_at >= sqlc.arg(day_start)::timestamptz
           AND c.created_at < sqlc.arg(day_end)::timestamptz)::bigint AS comment_count;

-- name: DecisionHistoryFirstAt :one
-- The time of the oldest decision of either kind. has_decision is false when
-- there is none, and first_at is then now() and means nothing. It is two
-- columns, not one NULL, because a timestamptz result is read as a plain time.
SELECT (EXISTS (SELECT 1 FROM moderation_actions)
        OR EXISTS (SELECT 1 FROM comment_moderation_actions))::bool AS has_decision,
       COALESCE(LEAST((SELECT min(created_at) FROM moderation_actions),
                      (SELECT min(created_at) FROM comment_moderation_actions)), now())::timestamptz AS first_at;
