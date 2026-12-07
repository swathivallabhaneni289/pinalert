-- +goose Up
-- Quick 261207-imq (owner, 2026-12-07): the owner followed someone and asked
-- why the followed person's bell shows nothing, then said "yes add it, bell
-- only". When someone starts following you, one bell row says so.
--
-- This is the one update kind that holds an account id instead of a report id:
-- the person is the news, there is no report. The row stores the follower's
-- account id in actor_id; the words ("<username> started following you") and
-- the profile address are built at read time from the follower's current
-- public username, like every other bell row. The row is never queued for a
-- phone.
--
-- One row per follower per followed person, read or unread, for as long as the
-- row lives (the 7 day bell window): a repeat follow, or a follow after an
-- unfollow, never writes a second row and never raises the first again.
ALTER TABLE updates
    ADD COLUMN actor_id BIGINT REFERENCES accounts(id);

-- The kind list is the list of 00029 (the newest migration that changed it)
-- with new_follower appended.
ALTER TABLE updates
    DROP CONSTRAINT updates_kind_valid;
ALTER TABLE updates
    ADD CONSTRAINT updates_kind_valid CHECK (kind IN ('reached_live', 'hidden', 'resolved', 'fading', 'reliable_nearby', 'more', 'comment_on_yours', 'reply_to_yours', 'followed_posted', 'own_shown', 'own_review', 'own_kept', 'own_removed', 'own_restored', 'own_stays_removed', 'own_looked_at', 'own_comment_kept', 'own_comment_removed', 'new_follower'));

-- Three shapes now: the rolled up marker, the follower row (an actor and no
-- report) and every other row (a report and no actor).
ALTER TABLE updates
    DROP CONSTRAINT updates_more_shape;
ALTER TABLE updates
    ADD CONSTRAINT updates_more_shape CHECK (
        (kind = 'more' AND report_id IS NULL AND actor_id IS NULL AND bucket_start IS NOT NULL AND more_count >= 1)
        OR
        (kind = 'new_follower' AND report_id IS NULL AND actor_id IS NOT NULL AND bucket_start IS NULL AND more_count = 0)
        OR
        (kind NOT IN ('more', 'new_follower') AND report_id IS NOT NULL AND actor_id IS NULL AND bucket_start IS NULL AND more_count = 0));

CREATE UNIQUE INDEX uq_updates_new_follower
    ON updates (account_id, actor_id)
    WHERE kind = 'new_follower';

CREATE INDEX idx_updates_actor
    ON updates (actor_id)
    WHERE actor_id IS NOT NULL;

-- +goose Down
-- The follower rows are deleted first, because the old checks do not allow
-- them; then the two indexes go, both old constraints come back (the shape of
-- 00009 and the kind list of 00029) and the column goes.
DELETE FROM updates WHERE kind = 'new_follower';
DROP INDEX idx_updates_actor;
DROP INDEX uq_updates_new_follower;
ALTER TABLE updates
    DROP CONSTRAINT updates_more_shape;
ALTER TABLE updates
    ADD CONSTRAINT updates_more_shape CHECK (
        (kind = 'more' AND report_id IS NULL AND bucket_start IS NOT NULL AND more_count >= 1)
        OR
        (kind <> 'more' AND report_id IS NOT NULL AND bucket_start IS NULL AND more_count = 0));
ALTER TABLE updates
    DROP CONSTRAINT updates_kind_valid;
ALTER TABLE updates
    ADD CONSTRAINT updates_kind_valid CHECK (kind IN ('reached_live', 'hidden', 'resolved', 'fading', 'reliable_nearby', 'more', 'comment_on_yours', 'reply_to_yours', 'followed_posted', 'own_shown', 'own_review', 'own_kept', 'own_removed', 'own_restored', 'own_stays_removed', 'own_looked_at', 'own_comment_kept', 'own_comment_removed'));
ALTER TABLE updates
    DROP COLUMN actor_id;
