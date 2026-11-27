-- +goose Up
-- Quick 261127-qub (owner, 2026-11-27, on the moderator screen): "when i
-- remove it should give me a text box for the moderator to explain why or like
-- maybe multiple choice of why i removed that".
--
-- A moderator's comment Remove now carries one of the five reasons a report
-- Remove carries (quick 261118-rz6): spam, abusive, false, dangerous or other.
-- The audit row gains the reason, under the rule of moderation_actions in
-- 00027: only a Remove carries one. Remove rows written before this migration
-- have none and stay empty.
ALTER TABLE comment_moderation_actions
    ADD COLUMN reason TEXT;
ALTER TABLE comment_moderation_actions
    ADD CONSTRAINT comment_moderation_actions_reason_valid CHECK (
        reason IS NULL OR (action = 'remove' AND reason IN ('spam', 'abusive', 'false', 'dangerous', 'other')));

-- removed_reason is the reason of the comment's removal. Comments have no
-- Restore, so it is set once by a moderator's Remove and nothing clears it. A
-- removal by the late text check (the comment worker) is not a moderator
-- decision and keeps it empty, as does every comment removed before this
-- migration.
ALTER TABLE comments
    ADD COLUMN removed_reason TEXT;
ALTER TABLE comments
    ADD CONSTRAINT comments_removed_reason_valid CHECK (
        removed_reason IS NULL
        OR removed_reason IN ('spam', 'abusive', 'false', 'dangerous', 'other'));
ALTER TABLE comments
    ADD CONSTRAINT comments_removed_reason_shape CHECK (
        moderation_state = 'removed' OR removed_reason IS NULL);

-- +goose Down
-- The stored reasons are lost: the checks go first, then the two columns.
ALTER TABLE comments
    DROP CONSTRAINT comments_removed_reason_shape;
ALTER TABLE comments
    DROP CONSTRAINT comments_removed_reason_valid;
ALTER TABLE comments
    DROP COLUMN removed_reason;
ALTER TABLE comment_moderation_actions
    DROP CONSTRAINT comment_moderation_actions_reason_valid;
ALTER TABLE comment_moderation_actions
    DROP COLUMN reason;
