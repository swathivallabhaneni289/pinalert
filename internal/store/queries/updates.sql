-- Phase 3.2 queries: in app updates, mutes and the trusted reporter alert
-- settings. SQL never decides visibility (TRUST-02): the Go resolver does, and
-- these queries only hand it the raw facts. No query here selects a session id,
-- a voter cell or a coordinate (T-01-02); a session id appears only inside a
-- JOIN condition. Every read and write is scoped by the account id argument,
-- which later plans pass from the sign-in gate alone.

-- name: FollowedOpenReports :many
-- The followed set (D-09, D-10), derived and never stored: unexpired reports the
-- account posted through any of its sessions (revoked sessions included, so
-- authorship never moves) plus unexpired reports it has any vote row on, of any
-- kind including unresolve, plus (Phase 8 plan 11, PAGE-02) unexpired reports
-- it has a comment on, so commenting makes the account follow the report like a
-- vote does. Only a clear, undeleted comment counts: a refused, removed, deleted
-- or still held comment does not make its author follow (review W8). This is
-- the same filter as viewer_commented behind the feed's ViewerFollows (plans
-- 08-08 and 08-10) and the push arm (plan 08-15); keep the three in step.
-- Comment update rows are not counted by the hourly ceiling reads below: the
-- kinds comment_on_yours and reply_to_yours never roll up into "more" and the
-- unread unique index is their cap. Bounded by report lifetime and by row_cap; a heavy
-- account loses the oldest. muted comes from the account's own mute row, which
-- the primary key on report_mutes allows at most once, so no report repeats.
-- Amended 2026-12-09 (owner: "If we blocked it, just keep it hidden. We don't
-- have to see it."): reporter_blocked is true when the account blocked the
-- report's poster (the account bound to its session). Refresh treats such a
-- report like a muted one and writes nothing for it, so no new bell row and no
-- change note is made about it. One way only, and the report stays followed, so
-- an unblock lets the next refresh carry on.
WITH followed AS (
    SELECT r.id AS report_id
    FROM reports r
    JOIN sessions s ON s.session_id = r.session_id
    WHERE s.account_id = sqlc.arg(account_id)::bigint
      AND r.expires_at > sqlc.arg(now)::timestamptz
    UNION
    SELECT v.report_id
    FROM votes v
    WHERE v.account_id = sqlc.arg(account_id)::bigint
    UNION
    SELECT c.report_id
    FROM comments c
    WHERE c.account_id = sqlc.arg(account_id)::bigint
      AND c.deleted_at IS NULL
      AND c.moderation_state = 'clear'
)
SELECT r.id, r.severity, r.category, r.created_at, r.expires_at, r.moderation_state,
       (m.account_id IS NOT NULL)::bool AS muted,
       EXISTS (SELECT 1 FROM sessions rs
                JOIN person_blocks pb ON pb.blocked_id = rs.account_id
                WHERE rs.session_id = r.session_id
                  AND pb.blocker_id = sqlc.arg(account_id)::bigint)::bool AS reporter_blocked
FROM followed f
JOIN reports r ON r.id = f.report_id
LEFT JOIN report_mutes m ON m.report_id = r.id AND m.account_id = sqlc.arg(account_id)::bigint
WHERE r.expires_at > sqlc.arg(now)::timestamptz
ORDER BY r.created_at DESC, r.id DESC
LIMIT sqlc.arg(row_cap)::int;

-- name: UpdateCursorsForReports :many
-- The account's cursor rows for a batch of reports (D-12, D-13). A report with
-- no row here has not been seen by a refresh yet and gets a silent baseline.
SELECT report_id, last_state, last_update_at, adopted_at, fading_for
FROM update_cursors
WHERE account_id = sqlc.arg(account_id)::bigint
  AND report_id = ANY(sqlc.arg(report_ids)::bigint[]);

-- name: InsertBaselineCursor :exec
-- The silent first look at a report (D-13): the current visibility becomes the
-- baseline and nothing is announced. A concurrent insert for the same pair is a
-- no-op.
INSERT INTO update_cursors (account_id, report_id, last_state, adopted_at)
VALUES (sqlc.arg(account_id)::bigint, sqlc.arg(report_id)::bigint, sqlc.arg(state)::text, sqlc.arg(now)::timestamptz)
ON CONFLICT (account_id, report_id) DO NOTHING;

-- name: AdoptCursorState :execrows
-- Silently adopts a new visibility (the account's own vote caused it, so it is
-- not news). Compare and swap on the old state; adopted_at always moves, so an
-- own vote settles after one poll.
UPDATE update_cursors
SET last_state = sqlc.arg(new_state)::text,
    adopted_at = sqlc.arg(now)::timestamptz
WHERE account_id = sqlc.arg(account_id)::bigint
  AND report_id = sqlc.arg(report_id)::bigint
  AND last_state = sqlc.arg(old_state)::text;

-- name: AdvanceCursorAndInsertUpdate :one
-- The exactly once event write (D-12, D-16). One statement with data modifying
-- CTEs: moved is a compare and swap on the cursor (the old state must still be
-- stored and the last update for this pair must be older than gap_edge, the one
-- per report per hour rule), so of two concurrent callers the second waits for
-- the row lock, re-reads the new state and moves nothing. recent counts the
-- account's stored updates after hour_edge, not counting the rolled up kind and
-- the Reliable reporter row, which has its own cap (WR-01, quick 261103-jal),
-- and not the follower row (quick 261207-imq): like the comment rows, a burst
-- of new followers never counts toward the ceiling, so it cannot push report
-- changes into the rollup. Quick 261207-niy: the like row (comment_liked) is
-- left out the same way, like the follower row.
-- Under the ceiling one normal row is inserted. At or over it the event is
-- rolled into one row per account per clock hour (bucket_start) whose count
-- grows and which becomes unread again, so a blocked event is never announced
-- later as a normal row. No row back means another request moved the cursor
-- first or the hour gap blocked it; both are fine and change nothing. The
-- ceiling is soft: two concurrent polls on different reports can each see
-- ceiling minus one and both insert, so one account can exceed it by one. Only
-- the per report rule is exact.
-- Quick 261207-mbh: a rolled up row the reader removed from the bell comes
-- back when it is raised again here (it also clears dismissed_at) and its
-- count restarts at 1, so it says And 1 more change, never the old total.
WITH moved AS (
    UPDATE update_cursors
    SET last_state = sqlc.arg(new_state)::text,
        last_update_at = sqlc.arg(now)::timestamptz
    WHERE account_id = sqlc.arg(account_id)::bigint
      AND report_id = sqlc.arg(report_id)::bigint
      AND last_state = sqlc.arg(old_state)::text
      AND (last_update_at IS NULL OR last_update_at <= sqlc.arg(gap_edge)::timestamptz)
    RETURNING account_id, report_id
), recent AS (
    SELECT COUNT(*)::bigint AS n
    FROM updates
    WHERE account_id = sqlc.arg(account_id)::bigint
      AND kind NOT IN ('more', 'comment_on_yours', 'reply_to_yours', 'reliable_nearby', 'new_follower', 'comment_liked')
      AND created_at > sqlc.arg(hour_edge)::timestamptz
), ins AS (
    INSERT INTO updates (account_id, report_id, kind, created_at)
    SELECT m.account_id, m.report_id, sqlc.arg(kind)::text, sqlc.arg(now)::timestamptz
    FROM moved m, recent
    WHERE recent.n < sqlc.arg(ceiling)::bigint
    RETURNING id
), more AS (
    INSERT INTO updates (account_id, report_id, kind, created_at, bucket_start, more_count)
    SELECT m.account_id, NULL::bigint, 'more', sqlc.arg(now)::timestamptz, sqlc.arg(bucket_start)::timestamptz, 1
    FROM moved m, recent
    WHERE recent.n >= sqlc.arg(ceiling)::bigint
    ON CONFLICT (account_id, bucket_start) WHERE kind = 'more' DO UPDATE
    SET more_count = CASE WHEN updates.dismissed_at IS NULL THEN updates.more_count + 1 ELSE 1 END,
        created_at = EXCLUDED.created_at,
        read_at = NULL, dismissed_at = NULL
    RETURNING id
)
SELECT id FROM ins
UNION ALL
SELECT id FROM more;

-- name: MarkFadingAndInsertUpdate :one
-- The fading event (D-14), written exactly like AdvanceCursorAndInsertUpdate
-- (same hour gap, same soft ceiling, same roll up) but keyed on the expiry that
-- was announced: fading_for must differ from expires_at, so the same expiry is
-- announced once and a changed expiry arms the event again.
--
-- Quick task 261030-64q, review WR-03 (2026-10-30): a confirmation from a new
-- spot can move the expiry later, so a report can enter its last hour more than
-- once. The bell keeps ONE fading row per account and report: when one exists,
-- the event refreshes it in place (moved to the top, unread again, the same id)
-- instead of writing another. The phone note is keyed on the update row's id
-- (EnqueueChangedFromUpdates), so the refreshed row sends no second note: the
-- "fades in about an hour" note goes out at most once per account and report.
-- The ceiling and the roll up apply to a refresh like to a new row. The count
-- behind the ceiling leaves out the follower row (quick 261207-imq) and the like
-- row (quick 261207-niy), like the
-- comment rows.
-- Quick 261207-mbh: a fading row, or a rolled up row, that the reader removed
-- from the bell comes back unread when it is refreshed or raised here (the two
-- re-raise lines also clear dismissed_at); a rolled up row that was removed
-- restarts its count at 1.
WITH moved AS (
    UPDATE update_cursors
    SET fading_for = sqlc.arg(expires_at)::timestamptz,
        last_update_at = sqlc.arg(now)::timestamptz
    WHERE account_id = sqlc.arg(account_id)::bigint
      AND report_id = sqlc.arg(report_id)::bigint
      AND fading_for IS DISTINCT FROM sqlc.arg(expires_at)::timestamptz
      AND (last_update_at IS NULL OR last_update_at <= sqlc.arg(gap_edge)::timestamptz)
    RETURNING account_id, report_id
), recent AS (
    SELECT COUNT(*)::bigint AS n
    FROM updates
    WHERE account_id = sqlc.arg(account_id)::bigint
      AND kind NOT IN ('more', 'comment_on_yours', 'reply_to_yours', 'reliable_nearby', 'new_follower', 'comment_liked')
      AND created_at > sqlc.arg(hour_edge)::timestamptz
), existing AS (
    SELECT id
    FROM updates
    WHERE account_id = sqlc.arg(account_id)::bigint
      AND report_id = sqlc.arg(report_id)::bigint
      AND kind = 'fading'
    ORDER BY id DESC
    LIMIT 1
), ins AS (
    INSERT INTO updates (account_id, report_id, kind, created_at)
    SELECT m.account_id, m.report_id, 'fading', sqlc.arg(now)::timestamptz
    FROM moved m, recent
    WHERE recent.n < sqlc.arg(ceiling)::bigint
      AND NOT EXISTS (SELECT 1 FROM existing)
    RETURNING id
), refreshed AS (
    UPDATE updates
    SET created_at = sqlc.arg(now)::timestamptz,
        read_at = NULL, dismissed_at = NULL
    WHERE id = (SELECT id FROM existing)
      AND EXISTS (SELECT 1 FROM moved m, recent WHERE recent.n < sqlc.arg(ceiling)::bigint)
    RETURNING id
), more AS (
    INSERT INTO updates (account_id, report_id, kind, created_at, bucket_start, more_count)
    SELECT m.account_id, NULL::bigint, 'more', sqlc.arg(now)::timestamptz, sqlc.arg(bucket_start)::timestamptz, 1
    FROM moved m, recent
    WHERE recent.n >= sqlc.arg(ceiling)::bigint
    ON CONFLICT (account_id, bucket_start) WHERE kind = 'more' DO UPDATE
    SET more_count = CASE WHEN updates.dismissed_at IS NULL THEN updates.more_count + 1 ELSE 1 END,
        created_at = EXCLUDED.created_at,
        read_at = NULL, dismissed_at = NULL
    RETURNING id
)
SELECT id FROM ins
UNION ALL
SELECT id FROM refreshed
UNION ALL
SELECT id FROM more;

-- name: InsertReliableAlert :one
-- A trusted reporter alert (NOTIF-05, D-26), once per account per report: the
-- partial unique index uq_updates_first_alert (shared with the follow note kind
-- of InsertFollowedPostedAlert, D-09) turns a repeat into a no-op.
-- Written only while the account is under its own hourly cap for this kind (WR-01,
-- quick 261103-jal): only reliable_nearby rows count here, and they count toward
-- no other kind's ceiling, so a busy hour of Reliable rows never stops a follow
-- note or a change row. Over the cap nothing is written and the next poll tries
-- again while the report is still unexpired.
--
-- The note counts toward the one update per report per hour (D-12, W3). In the
-- same statement, and only when the note row is actually inserted, the reader's
-- cursor for the report is seeded: last_state is the report's current
-- visibility (state, the string Refresh stores; the note is only written for a
-- Live or Provisional report, both valid cursor states), adopted_at and
-- last_update_at are now, fading_for stays NULL. An existing cursor is left
-- alone. A cursor on a report the reader does not follow is read by nothing, so
-- it has no other effect; when the reader votes later the vote is after
-- adopted_at, Refresh adopts silently and the hour gap holds. Phase 3.3 kind 3
-- reuses this step.
WITH ins AS (
    INSERT INTO updates (account_id, report_id, kind, created_at)
    SELECT sqlc.arg(account_id)::bigint, sqlc.arg(report_id)::bigint, 'reliable_nearby', sqlc.arg(now)::timestamptz
    WHERE (
        SELECT COUNT(*)
        FROM updates u
        WHERE u.account_id = sqlc.arg(account_id)::bigint
          AND u.kind = 'reliable_nearby'
          AND u.created_at > sqlc.arg(hour_edge)::timestamptz
    ) < sqlc.arg(ceiling)::bigint
    ON CONFLICT (account_id, report_id) WHERE kind IN ('reliable_nearby', 'followed_posted') DO NOTHING
    RETURNING id, account_id, report_id
), seed AS (
    INSERT INTO update_cursors (account_id, report_id, last_state, adopted_at, last_update_at)
    SELECT i.account_id, i.report_id, sqlc.arg(state)::text, sqlc.arg(now)::timestamptz, sqlc.arg(now)::timestamptz
    FROM ins i
    ON CONFLICT (account_id, report_id) DO NOTHING
)
SELECT id FROM ins;

-- name: InsertFollowedPostedAlert :one
-- The follow note (PROF-03, D-09): a person you follow with Notify me on posted
-- a report. It is the sibling of InsertReliableAlert with the same arguments,
-- the same cursor seed and kind followed_posted. Its hourly cap counts only
-- followed_posted rows (quick 261103-jal, follow up F2): a full hour of change or
-- Reliable rows never holds a follow row, because the phone note is queued only
-- from a written follow row and a held one would be lost.
-- The one first alert index uq_updates_first_alert covers both kinds, so a
-- person who already got the Reliable reporter alert for this report gets no
-- second note, and the reverse (D-09, Pitfall 5). The ON CONFLICT predicate is
-- the index predicate word for word; a mismatch fails at run time, which the
-- database test TestFirstAlertIndexSharedByBothKinds exercises. The caller
-- asks MayNotifyAboutReport(UpdateFollowedPosted, ...) first and writes only for
-- a Live or Provisional report.
WITH ins AS (
    INSERT INTO updates (account_id, report_id, kind, created_at)
    SELECT sqlc.arg(account_id)::bigint, sqlc.arg(report_id)::bigint, 'followed_posted', sqlc.arg(now)::timestamptz
    WHERE (
        SELECT COUNT(*)
        FROM updates u
        WHERE u.account_id = sqlc.arg(account_id)::bigint
          AND u.kind = 'followed_posted'
          AND u.created_at > sqlc.arg(hour_edge)::timestamptz
    ) < sqlc.arg(ceiling)::bigint
    ON CONFLICT (account_id, report_id) WHERE kind IN ('reliable_nearby', 'followed_posted') DO NOTHING
    RETURNING id, account_id, report_id
), seed AS (
    INSERT INTO update_cursors (account_id, report_id, last_state, adopted_at, last_update_at)
    SELECT i.account_id, i.report_id, sqlc.arg(state)::text, sqlc.arg(now)::timestamptz, sqlc.arg(now)::timestamptz
    FROM ins i
    ON CONFLICT (account_id, report_id) DO NOTHING
)
SELECT id FROM ins;

-- name: AlertsFromReporterInWindow :one
-- The per reporter cap (D-26) without storing the recipient to reporter link:
-- how many trusted reporter alerts the recipient got after window_start for
-- reports filed from a session bound to reporter_id. Bounded to one recipient
-- and one window; the session id is read only inside the join.
SELECT COUNT(*)::bigint
FROM updates u
JOIN reports r ON r.id = u.report_id
JOIN sessions s ON s.session_id = r.session_id
WHERE u.account_id = sqlc.arg(recipient_id)::bigint
  AND u.kind = 'reliable_nearby'
  AND s.account_id = sqlc.arg(reporter_id)::bigint
  AND u.created_at > sqlc.arg(window_start)::timestamptz;

-- name: UpdatesForAccount :many
-- The account's updates since a time, newest first (NOTIF-01, D-06). Served by
-- idx_updates_account_created. Kind and report id only: the words are written
-- from the report's current facts at read time.
-- Quick 261207-sz9 (owner, 2026-12-07: "i think the notifications if they're
-- no longer available they should disappear"): a row about a report that has
-- ended leaves the list. All three reads carry the ended report rule word for
-- word, right after the removed row line: a row with no report (the rolled up
-- row, the follower row) and the nine rows about the reader's own report or
-- comment always pass; any other row shows only while List found its report
-- live (live_report_ids), and a resolved row also while its report is resolved
-- (resolved_report_ids). List decides both lists in Go with Resolve and ViewOf,
-- exactly as the feed does, over BellReportsToCheck, so this SQL decides no
-- visibility (TRUST-02). The hide is at read time and never a delete, so a
-- report that comes back brings its rows back. No report join here: the lists
-- are a row filter on the rows the same index already selects.
-- Quick 261207-imq: a new_follower row (the bell row "started following you")
-- holds the follower's account id instead of a report id, and the list also
-- returns the follower's username so the words come from the same statement
-- that decides whether the row shows. All three bell reads (this one,
-- CountUpdatesForAccount and UnreadUpdateCount) carry the same follower row
-- rule word for word, so the red number always equals the drawn rows: the row
-- shows only while the follow is active, neither blocked the other, the reader
-- has not muted the follower, and the follower's profile can be opened (live,
-- clear username, not a listed moderator).
-- Quick 261207-mbh: a row the reader removed (the x) or cleared (Clear all)
-- never shows, in any of the three reads, so the red number still equals the
-- drawn rows. A row raised again later clears its own dismissed_at and shows.
-- Quick 261207-niy: a comment_liked row (the bell row "{username} liked your
-- comment") holds the liked comment's id beside its report, and the list also
-- returns that id and the comment's thread root, so the row can open the report
-- at that comment. All three bell reads carry the same like row rule word for
-- word, so the red number equals the drawn rows: the row shows only while at
-- least one current like of that comment is by someone other than the reader
-- who may be named (live, clear username, not a listed moderator, no block
-- either way, not muted by the reader), and the comment is still the reader's,
-- not deleted and clear. An unlike that leaves nobody to name, a deleted liker,
-- a block, a mute, or the comment deleted, removed or held hides the row and
-- its count at once, and they come back when it is true again.
SELECT u.id, u.report_id, u.kind, u.created_at, u.read_at, u.more_count,
       u.actor_id, actor.username AS actor_username,
       u.comment_id, liked.parent_id AS comment_thread_id
FROM updates u
LEFT JOIN accounts actor ON actor.id = u.actor_id
LEFT JOIN comments liked ON liked.id = u.comment_id
WHERE u.account_id = sqlc.arg(account_id)::bigint
  AND u.created_at > sqlc.arg(since)::timestamptz
  AND u.dismissed_at IS NULL
  -- Quick 261207-sz9: the ended report rule, word for word in all three reads.
  AND (u.report_id IS NULL
       OR u.kind IN ('own_shown', 'own_review', 'own_kept', 'own_removed', 'own_restored', 'own_stays_removed', 'own_looked_at', 'own_comment_kept', 'own_comment_removed', 'own_comment_restored')
       OR u.report_id = ANY(sqlc.arg(live_report_ids)::bigint[])
       OR (u.kind = 'resolved' AND u.report_id = ANY(sqlc.arg(resolved_report_ids)::bigint[])))
  AND (u.kind <> 'new_follower' OR EXISTS (
      SELECT 1
      FROM account_follows f
      JOIN accounts fa ON fa.id = f.follower_id
      WHERE f.follower_id = u.actor_id
        AND f.followee_id = u.account_id
        AND f.ended_at IS NULL
        AND fa.profile_public
        AND fa.deleted_at IS NULL
        AND fa.username IS NOT NULL
        AND fa.username_screen = 'clear'
        AND (fa.password_hash IS NOT NULL AND fa.email = ANY(sqlc.arg(moderator_emails)::text[])) IS NOT TRUE
        AND NOT EXISTS (
            SELECT 1 FROM person_blocks b
            WHERE (b.blocker_id = u.account_id AND b.blocked_id = u.actor_id)
               OR (b.blocker_id = u.actor_id AND b.blocked_id = u.account_id))
        AND NOT EXISTS (
            SELECT 1 FROM person_mutes m
            WHERE m.muter_id = u.account_id AND m.muted_id = u.actor_id)))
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
ORDER BY u.created_at DESC, u.id DESC
LIMIT sqlc.arg(row_limit)::int;

-- name: CountUpdatesForAccount :one
-- How many updates the account has since a time, for the page count. Carries
-- the follower row rule of UpdatesForAccount (quick 261207-imq) and its
-- removed row rule (quick 261207-mbh), and its like row rule (quick
-- 261207-niy).
SELECT COUNT(*)::bigint
FROM updates u
WHERE u.account_id = sqlc.arg(account_id)::bigint
  AND u.created_at > sqlc.arg(since)::timestamptz
  AND u.dismissed_at IS NULL
  -- Quick 261207-sz9: the ended report rule, word for word in all three reads.
  AND (u.report_id IS NULL
       OR u.kind IN ('own_shown', 'own_review', 'own_kept', 'own_removed', 'own_restored', 'own_stays_removed', 'own_looked_at', 'own_comment_kept', 'own_comment_removed', 'own_comment_restored')
       OR u.report_id = ANY(sqlc.arg(live_report_ids)::bigint[])
       OR (u.kind = 'resolved' AND u.report_id = ANY(sqlc.arg(resolved_report_ids)::bigint[])))
  AND (u.kind <> 'new_follower' OR EXISTS (
      SELECT 1
      FROM account_follows f
      JOIN accounts fa ON fa.id = f.follower_id
      WHERE f.follower_id = u.actor_id
        AND f.followee_id = u.account_id
        AND f.ended_at IS NULL
        AND fa.profile_public
        AND fa.deleted_at IS NULL
        AND fa.username IS NOT NULL
        AND fa.username_screen = 'clear'
        AND (fa.password_hash IS NOT NULL AND fa.email = ANY(sqlc.arg(moderator_emails)::text[])) IS NOT TRUE
        AND NOT EXISTS (
            SELECT 1 FROM person_blocks b
            WHERE (b.blocker_id = u.account_id AND b.blocked_id = u.actor_id)
               OR (b.blocker_id = u.actor_id AND b.blocked_id = u.account_id))
        AND NOT EXISTS (
            SELECT 1 FROM person_mutes m
            WHERE m.muter_id = u.account_id AND m.muted_id = u.actor_id)))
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
            WHERE m.muter_id = u.account_id AND m.muted_id = k.account_id)));

-- name: UnreadUpdateCount :one
-- The bell number (D-06). The inner LIMIT stops the count at cap, so a very
-- large backlog costs at most cap index entries. Served by
-- idx_updates_account_unread. Carries the follower row rule of
-- UpdatesForAccount (quick 261207-imq) and its removed row rule (quick
-- 261207-mbh) and its like row rule (quick 261207-niy).
SELECT COUNT(*)::bigint
FROM (
    SELECT 1
    FROM updates u
    WHERE u.account_id = sqlc.arg(account_id)::bigint
      AND u.read_at IS NULL
      AND u.created_at > sqlc.arg(since)::timestamptz
      AND u.dismissed_at IS NULL
      -- Quick 261207-sz9: the ended report rule, word for word in all three reads.
      AND (u.report_id IS NULL
           OR u.kind IN ('own_shown', 'own_review', 'own_kept', 'own_removed', 'own_restored', 'own_stays_removed', 'own_looked_at', 'own_comment_kept', 'own_comment_removed', 'own_comment_restored')
           OR u.report_id = ANY(sqlc.arg(live_report_ids)::bigint[])
           OR (u.kind = 'resolved' AND u.report_id = ANY(sqlc.arg(resolved_report_ids)::bigint[])))
      AND (u.kind <> 'new_follower' OR EXISTS (
          SELECT 1
          FROM account_follows f
          JOIN accounts fa ON fa.id = f.follower_id
          WHERE f.follower_id = u.actor_id
            AND f.followee_id = u.account_id
            AND f.ended_at IS NULL
            AND fa.profile_public
            AND fa.deleted_at IS NULL
            AND fa.username IS NOT NULL
            AND fa.username_screen = 'clear'
            AND (fa.password_hash IS NOT NULL AND fa.email = ANY(sqlc.arg(moderator_emails)::text[])) IS NOT TRUE
            AND NOT EXISTS (
                SELECT 1 FROM person_blocks b
                WHERE (b.blocker_id = u.account_id AND b.blocked_id = u.actor_id)
                   OR (b.blocker_id = u.actor_id AND b.blocked_id = u.account_id))
            AND NOT EXISTS (
                SELECT 1 FROM person_mutes m
                WHERE m.muter_id = u.account_id AND m.muted_id = u.actor_id)))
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
    LIMIT sqlc.arg(cap)::int
) AS unread;

-- name: BellRowPeople :many
-- Quick 261207-niy (owner, 2026-12-07, on the bell row "New comment on your
-- report": "I think instead of saying new comment, it should just keep it
-- simple and maybe say this user commented. like how Instagram deals with
-- these"). For each comment and reply row of one page, the newest person the
-- reader may see named behind it and how many such people stand behind it, so
-- the list can say "carol commented on your report" or "carol and 2 others
-- commented on your report". One read answers the whole page, and the list
-- calls it only when the page holds such a row. The three bell reads above
-- and their rules are untouched.
-- Who stands behind a row: the clear, not deleted comments on the row's report
-- (top level for a comment row, answering one of the reader's own comments for
-- a reply row, exactly the split of CommentPushStillHolds), by other people,
-- seen by the server (the later of written and checked, so a held comment
-- counts from when it cleared) after the largest read time of an EARLIER row of
-- the same account, report and kind, and, when the row itself was read, no
-- later than its own read time. It is not "since the row was raised", because a
-- comment is written in its own statement before its row (a held comment much
-- earlier), so the comment that raised the row would be missed, and a read row
-- would keep growing with comments that belong to the next row. Accepted edge:
-- a comment written in the same instant as a read mark can count on the older
-- row and leave the newer one with nobody to name, which then keeps its old
-- words; never a wrong name. A row with no earlier row of its kind has no lower
-- bound, so comments written while the reader had muted the report can raise the
-- count on the first row after the unmute; the name is never wrong.
-- Who may be named: the rule of PublicProfilePathsForViewer. A live account
-- with a public profile, a username that is set and clear, not a listed
-- moderator, no block either way with the reader, and not muted by the reader.
-- The count counts only people who may be named, each once, so a line never
-- hints at someone the reader may not see. The newest is the latest seen time,
-- ties broken by the larger account id. Bounded: at most the page's update ids,
-- all the reader's own; comments through idx_comments_report; earlier rows
-- through idx_updates_account_created.
-- Amended quick 261207-niy (owner, 2026-12-07: "it should just say liked your
-- comment"): it also names the people behind a like row (comment_liked). Those
-- are the current likes of the row's comment by people other than the reader,
-- under the same named person rule, newest by like time, and the comment must
-- still be the reader's, not deleted and clear. A like row has no read window:
-- one row stands for the comment's whole life, so every current like counts.
WITH page AS (
    SELECT u.id, u.account_id, u.report_id, u.comment_id, u.kind, u.read_at,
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
      AND u.kind IN ('comment_on_yours', 'reply_to_yours', 'comment_liked')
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
    UNION ALL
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

-- name: BellRowComments :many
-- Amended 2026-12-08 (owner, on the bell row "{username} replied to your
-- comment": "i think when we click the notification it shuld open the comment
-- section"). For each comment and reply row of one page, the comment the row
-- opens the report at: the newest comment the row is about that the reader's
-- comment list shows. The rows store no comment id (updates_more_shape forbids
-- one on these two kinds), so it is worked out here at read time and nothing is
-- stored. One read answers the whole page, and the list calls it only when the
-- page holds such a row.
-- Which comments a row is about: the window of BellRowPeople, word for word.
-- Top level for a comment row, answering one of the reader's own comments for a
-- reply row, seen by the server (the later of written and checked) after the
-- largest read time of an earlier row of the same account, report and kind,
-- and, when the row itself was read, no later than its own read time. So an
-- unread row opens at the newest such comment, and an older read row keeps
-- opening at the comments it stood for, not at one a newer row is about.
-- Which of them may be opened: the rule of CommentsForReport for the reader, so
-- the link never names a comment the list does not show. Not deleted and clear
-- (a held or removed comment is skipped), not the reader's own, not by someone
-- the reader blocked (the list hides only those, one way), and for a reply, its
-- thread root still listed (clear, removed or deleted, or the reader's own held
-- comment). A mute, a username that is not clear and a listed moderator change
-- only who a row names, never what the list shows, so they are not read here.
-- The newest is the latest seen time, ties broken by the larger comment id.
-- thread_id is a reply's thread root (parent_id) and NULL for a top level
-- comment. A row with no such comment has no answer row; the list then opens
-- it at the report's comments with no comment named. Bounded like
-- BellRowPeople: at most the page's update ids, all the reader's own; comments
-- through idx_comments_report; earlier rows through idx_updates_account_created.
WITH page AS (
    SELECT u.id, u.account_id, u.report_id, u.kind, u.read_at,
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
      AND u.kind IN ('comment_on_yours', 'reply_to_yours')
)
SELECT DISTINCT ON (pg.id)
       pg.id::bigint AS update_id,
       c.id::bigint AS comment_id,
       c.parent_id AS thread_id
FROM page pg
JOIN comments c ON c.report_id = pg.report_id
LEFT JOIN comments t ON t.id = c.reply_to_id
LEFT JOIN comments root ON root.id = c.parent_id
WHERE c.deleted_at IS NULL
  AND c.moderation_state = 'clear'
  AND c.account_id <> pg.account_id
  AND (CASE WHEN pg.kind = 'reply_to_yours'
            THEN t.account_id IS NOT DISTINCT FROM pg.account_id
            ELSE c.reply_to_id IS NULL END)
  AND (c.parent_id IS NULL
       OR root.deleted_at IS NOT NULL
       OR root.moderation_state IN ('clear', 'removed')
       OR (root.moderation_state = 'pending' AND root.account_id = pg.account_id))
  AND NOT EXISTS (
      SELECT 1 FROM person_blocks pb
      WHERE pb.blocker_id = pg.account_id AND pb.blocked_id = c.account_id)
  AND GREATEST(c.created_at, COALESCE(c.checked_at, c.created_at)) > pg.floor_at
  AND (pg.read_at IS NULL OR GREATEST(c.created_at, COALESCE(c.checked_at, c.created_at)) <= pg.read_at)
ORDER BY pg.id, GREATEST(c.created_at, COALESCE(c.checked_at, c.created_at)) DESC, c.id DESC;

-- name: MarkUpdatesRead :execrows
-- Marks the account's own unread updates up to and including up_to as read.
-- Scoped by account_id, so another account's rows are never touched. Returns
-- the affected count. A removed row (quick 261207-mbh) is already read and is
-- left alone.
UPDATE updates
SET read_at = sqlc.arg(now)::timestamptz
WHERE account_id = sqlc.arg(account_id)::bigint
  AND id <= sqlc.arg(up_to)::bigint
  AND read_at IS NULL
  AND dismissed_at IS NULL;

-- name: DismissUpdate :execrows
-- Quick 261207-mbh (owner, 2026-12-07: "both", the small x beside a bell row).
-- Hides one of the account's own rows from the bell, its number and My
-- activity. A soft hide, never a delete: the first alert index and the follower
-- index keep seeing the row, and the hourly limits keep counting it. The row is
-- also marked read, because a dismissed row is always read (the check
-- updates_dismissed_is_read), which keeps an unread comment row from blocking
-- the next one through uq_updates_comment_unread.
-- Only a row at or below shown_at is touched: shown_at is the created_at the
-- list showed. A row raised again in place keeps its id but gets a newer
-- created_at, so a stale tap misses it and the next poll shows it new. The
-- count is 0 for a row that is not the account's, does not exist, is already
-- removed or was raised again; the caller answers the same for all of them.
UPDATE updates
SET dismissed_at = sqlc.arg(now)::timestamptz,
    read_at = COALESCE(read_at, sqlc.arg(now)::timestamptz)
WHERE account_id = sqlc.arg(account_id)::bigint
  AND id = sqlc.arg(id)::bigint
  AND created_at <= sqlc.arg(shown_at)::timestamptz
  AND dismissed_at IS NULL;

-- name: ClearUpdates :execrows
-- Quick 261207-mbh (owner, 2026-12-07: "both", Clear all in the bell). Hides
-- every one of the account's own rows at or below both bounds, like
-- DismissUpdate for many rows: soft hide, marked read, limits unchanged.
-- up_to is the largest id the list drew and shown_at the created_at of the
-- list's first row (the newest). A row that arrived after the list was drawn
-- has a higher id; a row raised again in place keeps its id but has a newer
-- created_at; both stay. Both bounds fail safe: a mismatch leaves a row, never
-- hides one. Rows older than the 10 the bell draws are cleared too: "all"
-- means all, they are older than everything shown, and the bell would refill
-- with them otherwise. Accepted edge: a follower row the follower rule was
-- hiding at that moment (a mute, say) is cleared as well and stays cleared
-- after an unmute; a new follow still raises it.
UPDATE updates
SET dismissed_at = sqlc.arg(now)::timestamptz,
    read_at = COALESCE(read_at, sqlc.arg(now)::timestamptz)
WHERE account_id = sqlc.arg(account_id)::bigint
  AND id <= sqlc.arg(up_to)::bigint
  AND created_at <= sqlc.arg(shown_at)::timestamptz
  AND dismissed_at IS NULL;

-- name: PruneUpdates :exec
-- Deletes the account's updates created at or before edge (the 7 day window).
DELETE FROM updates
WHERE account_id = sqlc.arg(account_id)::bigint
  AND created_at <= sqlc.arg(edge)::timestamptz;

-- name: PruneCursors :exec
-- Deletes the account's cursor rows whose report expired at or before edge; an
-- expired report can never change state again.
DELETE FROM update_cursors c
USING reports r
WHERE r.id = c.report_id
  AND c.account_id = sqlc.arg(account_id)::bigint
  AND r.expires_at <= sqlc.arg(edge)::timestamptz;

-- name: BellReportsToCheck :many
-- Quick 261207-sz9 (owner, 2026-12-07: "i think the notifications if they're
-- no longer available they should disappear"). The reports behind the
-- account's bell rows that leave the bell once their report has ended: every
-- report a row of the window names, except a row already removed (the x or
-- Clear all) and the nine rows about the reader's own report or comment, which
-- always show. List resolves each one in Go exactly as the feed does and hands
-- the live ones and the resolved ones to the three bell reads, so this query
-- decides no visibility (TRUST-02); expiry is the read time predicate kept
-- apart from the resolver, fed with List's own now. An expired report is never
-- live, so it is left out here unless a resolved row names it: a report
-- resolved and then expired is still resolved. The reports of the newest rows
-- come first, so the drawn rows are always checked, and row_cap bounds the
-- answer. The rows come through idx_updates_account_created and the join
-- through reports_pkey.
-- Amended 2026-12-09 (owner: "If we blocked it, just keep it hidden. We don't
-- have to see it."): a report whose poster the account blocked is left out
-- here, so it is in neither of List's lists and its rows leave the bell, the
-- total and the red number together, rows written before the block included.
-- It is a read time hide and never a delete: an unblock brings the rows back.
-- One way only, and it decides no visibility: it is a person filter like the
-- comment block filters.
SELECT r.id
FROM updates u
JOIN reports r ON r.id = u.report_id
WHERE u.account_id = sqlc.arg(account_id)::bigint
  AND u.created_at > sqlc.arg(since)::timestamptz
  AND u.dismissed_at IS NULL
  AND u.kind NOT IN ('own_shown', 'own_review', 'own_kept', 'own_removed', 'own_restored', 'own_stays_removed', 'own_looked_at', 'own_comment_kept', 'own_comment_removed', 'own_comment_restored')
  AND (r.expires_at > sqlc.arg(now)::timestamptz OR u.kind = 'resolved')
  AND NOT EXISTS (SELECT 1 FROM sessions rs
                   JOIN person_blocks pb ON pb.blocked_id = rs.account_id
                   WHERE rs.session_id = r.session_id
                     AND pb.blocker_id = sqlc.arg(account_id)::bigint)
GROUP BY r.id
ORDER BY max(u.created_at) DESC, r.id DESC
LIMIT sqlc.arg(row_cap)::int;

-- name: ReportsForUpdates :many
-- The reports behind a page of updates, in one batch, at any expiry. The
-- columns the sentence and the resolver need; no coordinate column. Amended
-- 2026-11-19 (quick 261119-sps): the stored coarse area name for the row's type
-- line, and whether its one lookup was already tried, so a read can start the
-- lookup for a report that has neither.
SELECT r.id, r.severity, r.category, r.description, r.created_at, r.expires_at, r.moderation_state,
       r.area_name,
       (p.area_lookup_at IS NOT NULL)::boolean AS area_lookup_tried
FROM reports r
LEFT JOIN push_report_progress p ON p.report_id = r.id
WHERE r.id = ANY(sqlc.arg(report_ids)::bigint[]);

-- name: ReportPointForAreaLookup :one
-- The point of one report, read only by the background area lookup that a bell
-- or Updates read starts (quick 261119-sps). It feeds the reverse lookup and is
-- never put in a response.
SELECT latitude, longitude
FROM reports
WHERE id = sqlc.arg(report_id)::bigint;

-- name: ReportForMute :one
-- One report's identity for the mute action (D-11): enough for the caller to
-- check the report exists and is not withheld. No row means no such report.
SELECT id, severity, category, moderation_state
FROM reports
WHERE id = sqlc.arg(report_id)::bigint;

-- name: MuteReport :exec
-- Mute this report (D-11). One statement: the mute is inserted (a repeat is a
-- no-op) and the account's unread updates for that report are deleted, so a
-- muted report leaves nothing behind in the bell. Read updates stay.
WITH muted AS (
    INSERT INTO report_mutes (account_id, report_id)
    VALUES (sqlc.arg(account_id)::bigint, sqlc.arg(report_id)::bigint)
    ON CONFLICT (account_id, report_id) DO NOTHING
    RETURNING report_id
)
DELETE FROM updates
WHERE account_id = sqlc.arg(account_id)::bigint
  AND report_id = sqlc.arg(report_id)::bigint
  AND read_at IS NULL;

-- name: UnmuteReport :exec
-- Unmute (D-11). One statement: the mute row and the account's cursor row for
-- that report are deleted, so the next refresh starts a fresh silent baseline
-- and nothing from the muted time is announced late.
WITH unmuted AS (
    DELETE FROM report_mutes
    WHERE account_id = sqlc.arg(account_id)::bigint
      AND report_id = sqlc.arg(report_id)::bigint
    RETURNING report_id
)
DELETE FROM update_cursors
WHERE account_id = sqlc.arg(account_id)::bigint
  AND report_id = sqlc.arg(report_id)::bigint;

-- name: MutedReportsForAccount :many
-- The Muted reports list, newest mute first. The report's current facts come
-- from the join; no coordinate column.
-- Amended 2026-12-09 (owner: "If we blocked it, just keep it hidden. We don't
-- have to see it."): reporter_blocked is true when the account blocked the
-- report's poster; the row then reads as no longer available, with no words,
-- and can still be unmuted.
SELECT m.report_id, m.created_at AS muted_at, r.severity, r.category, r.description,
       r.expires_at, r.moderation_state,
       EXISTS (SELECT 1 FROM sessions rs
                JOIN person_blocks pb ON pb.blocked_id = rs.account_id
                WHERE rs.session_id = r.session_id
                  AND pb.blocker_id = sqlc.arg(account_id)::bigint)::bool AS reporter_blocked
FROM report_mutes m
JOIN reports r ON r.id = m.report_id
WHERE m.account_id = sqlc.arg(account_id)::bigint
ORDER BY m.created_at DESC, m.report_id DESC
LIMIT sqlc.arg(row_limit)::int;

-- name: CountMutedReports :one
SELECT COUNT(*)::bigint
FROM report_mutes
WHERE account_id = sqlc.arg(account_id)::bigint;

-- name: GetAlertSettings :one
-- The account's alert switch and distance (D-26). No row means the defaults:
-- off, 5 km. Owner decision 2026-11-03, quick 261103-jal: the switch column is
-- kept and no longer decides anything; enabled_at can still move the start of
-- the Reliable bell row later within ReliableBellLookBack (C1).
SELECT reliable_alerts_on, alert_radius_km, enabled_at
FROM account_alert_settings
WHERE account_id = sqlc.arg(account_id)::bigint;

-- name: UpsertAlertSettings :one
-- Saves the switch and the distance in one statement. enabled_at becomes now
-- when the switch goes from off (or no row) to on, stays as stored while it
-- stays on, and becomes NULL when it is off. An alert is only ever raised for a
-- report filed after enabled_at.
INSERT INTO account_alert_settings (account_id, reliable_alerts_on, alert_radius_km, enabled_at, updated_at)
VALUES (
    sqlc.arg(account_id)::bigint,
    sqlc.arg(reliable_alerts_on)::boolean,
    sqlc.arg(alert_radius_km)::smallint,
    CASE WHEN sqlc.arg(reliable_alerts_on)::boolean THEN sqlc.arg(now)::timestamptz ELSE NULL END,
    sqlc.arg(now)::timestamptz
)
ON CONFLICT (account_id) DO UPDATE
SET reliable_alerts_on = EXCLUDED.reliable_alerts_on,
    alert_radius_km = EXCLUDED.alert_radius_km,
    enabled_at = CASE
        WHEN NOT EXCLUDED.reliable_alerts_on THEN NULL
        WHEN account_alert_settings.reliable_alerts_on THEN COALESCE(account_alert_settings.enabled_at, EXCLUDED.enabled_at)
        ELSE EXCLUDED.enabled_at
    END,
    updated_at = EXCLUDED.updated_at
RETURNING reliable_alerts_on, alert_radius_km, enabled_at;

-- name: DisableReliableAlerts :exec
-- Switches the account's alerts off (for example when its home area is
-- cleared) and forgets when they were enabled.
UPDATE account_alert_settings
SET reliable_alerts_on = false,
    enabled_at = NULL,
    updated_at = sqlc.arg(now)::timestamptz
WHERE account_id = sqlc.arg(account_id)::bigint;
