-- +goose Up
-- Quick 261207-niy (owner, 2026-12-07, on the bell: "there is option, they can
-- just like it, so it should just say liked your comment or something"). When
-- someone likes a comment of yours, one bell row says so.
--
-- The row holds the liked comment's id beside its report: the comment is the
-- news, and many people can like it, so actor_id stays empty and the words
-- ("{username} liked your comment", "and N others") are built at read time from
-- the people who currently like the comment. The row is never queued for a
-- phone.
--
-- One row per comment for its lifetime (the 7 day bell window), read or unread:
-- a later like raises the same row again in place, with the new time, unread,
-- never a second row.
ALTER TABLE updates
    ADD COLUMN comment_id BIGINT REFERENCES comments(id);

-- The kind list is the list of 00032 (the newest migration that changed it)
-- with comment_liked appended.
ALTER TABLE updates
    DROP CONSTRAINT updates_kind_valid;
ALTER TABLE updates
    ADD CONSTRAINT updates_kind_valid CHECK (kind IN ('reached_live', 'hidden', 'resolved', 'fading', 'reliable_nearby', 'more', 'comment_on_yours', 'reply_to_yours', 'followed_posted', 'own_shown', 'own_review', 'own_kept', 'own_removed', 'own_restored', 'own_stays_removed', 'own_looked_at', 'own_comment_kept', 'own_comment_removed', 'new_follower', 'comment_liked'));

-- Four shapes now: the rolled up marker, the follower row (an actor and no
-- report), the like row (a report and a comment, no actor) and every other row
-- (a report and nothing else).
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

-- +goose Down
-- The like rows are deleted first, because the old checks do not allow them;
-- then the index goes, both old constraints come back exactly as 00032 wrote
-- them, and the column goes.
DELETE FROM updates WHERE kind = 'comment_liked';
DROP INDEX uq_updates_comment_liked;
ALTER TABLE updates
    DROP CONSTRAINT updates_more_shape;
ALTER TABLE updates
    ADD CONSTRAINT updates_more_shape CHECK (
        (kind = 'more' AND report_id IS NULL AND actor_id IS NULL AND bucket_start IS NOT NULL AND more_count >= 1)
        OR
        (kind = 'new_follower' AND report_id IS NULL AND actor_id IS NOT NULL AND bucket_start IS NULL AND more_count = 0)
        OR
        (kind NOT IN ('more', 'new_follower') AND report_id IS NOT NULL AND actor_id IS NULL AND bucket_start IS NULL AND more_count = 0));
ALTER TABLE updates
    DROP CONSTRAINT updates_kind_valid;
ALTER TABLE updates
    ADD CONSTRAINT updates_kind_valid CHECK (kind IN ('reached_live', 'hidden', 'resolved', 'fading', 'reliable_nearby', 'more', 'comment_on_yours', 'reply_to_yours', 'followed_posted', 'own_shown', 'own_review', 'own_kept', 'own_removed', 'own_restored', 'own_stays_removed', 'own_looked_at', 'own_comment_kept', 'own_comment_removed', 'new_follower'));
ALTER TABLE updates
    DROP COLUMN comment_id;
