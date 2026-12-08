-- +goose Up
-- Owner 2026-12-08, asked whether a mistaken comment Remove should be undone
-- from the moderator's Removed part: "yes". A moderator may Restore a comment
-- another moderator (or they) removed, as a removed report is restored.
--
-- The audit row of a Restore has the action restore. It carries no reason:
-- comment_moderation_actions_reason_valid (00030) already allows a NULL reason
-- for every action and a reason only on a remove, so it stays as it is.
ALTER TABLE comment_moderation_actions
    DROP CONSTRAINT comment_moderation_actions_action_valid;
ALTER TABLE comment_moderation_actions
    ADD CONSTRAINT comment_moderation_actions_action_valid CHECK (action IN ('keep', 'remove', 'restore'));

-- The writer's own bell row about it, own_comment_restored. Like
-- own_comment_kept and own_comment_removed it holds a kind and a report id
-- only, so it takes the last arm of updates_more_shape (00034) unchanged. The
-- kind list is the list of 00034 with own_comment_restored appended.
ALTER TABLE updates
    DROP CONSTRAINT updates_kind_valid;
ALTER TABLE updates
    ADD CONSTRAINT updates_kind_valid CHECK (kind IN ('reached_live', 'hidden', 'resolved', 'fading', 'reliable_nearby', 'more', 'comment_on_yours', 'reply_to_yours', 'followed_posted', 'own_shown', 'own_review', 'own_kept', 'own_removed', 'own_restored', 'own_stays_removed', 'own_looked_at', 'own_comment_kept', 'own_comment_removed', 'new_follower', 'comment_liked', 'own_comment_restored'));

-- Still one row per account, report and kind for every own kind, now ten.
DROP INDEX uq_updates_own_report;
CREATE UNIQUE INDEX uq_updates_own_report
    ON updates (account_id, report_id, kind)
    WHERE kind IN ('own_shown', 'own_review', 'own_kept', 'own_removed', 'own_restored', 'own_stays_removed', 'own_looked_at', 'own_comment_kept', 'own_comment_removed', 'own_comment_restored');

-- +goose Down
-- The restored rows are deleted first, because the old checks do not allow
-- them: the bell rows, then the messages of the restore audit rows and the
-- audit rows. The comments stay as they are. Then the old own index and both
-- old checks come back exactly as 00029 and 00034 left them.
DROP INDEX uq_updates_own_report;
DELETE FROM updates WHERE kind = 'own_comment_restored';
DELETE FROM comment_moderation_action_messages
WHERE action_id IN (SELECT id FROM comment_moderation_actions WHERE action = 'restore');
DELETE FROM comment_moderation_actions WHERE action = 'restore';
ALTER TABLE updates
    DROP CONSTRAINT updates_kind_valid;
ALTER TABLE updates
    ADD CONSTRAINT updates_kind_valid CHECK (kind IN ('reached_live', 'hidden', 'resolved', 'fading', 'reliable_nearby', 'more', 'comment_on_yours', 'reply_to_yours', 'followed_posted', 'own_shown', 'own_review', 'own_kept', 'own_removed', 'own_restored', 'own_stays_removed', 'own_looked_at', 'own_comment_kept', 'own_comment_removed', 'new_follower', 'comment_liked'));
CREATE UNIQUE INDEX uq_updates_own_report
    ON updates (account_id, report_id, kind)
    WHERE kind IN ('own_shown', 'own_review', 'own_kept', 'own_removed', 'own_restored', 'own_stays_removed', 'own_looked_at', 'own_comment_kept', 'own_comment_removed');
ALTER TABLE comment_moderation_actions
    DROP CONSTRAINT comment_moderation_actions_action_valid;
ALTER TABLE comment_moderation_actions
    ADD CONSTRAINT comment_moderation_actions_action_valid CHECK (action IN ('keep', 'remove'));
