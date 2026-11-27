-- +goose Up
-- Quick 261127-kn7 (owner, 2026-11-27): "maybe we should also add text box
-- like a comment section to this reports so the moderator can answer them.
-- and also the keep report things also should be stored somewhere", then
-- "yes do both".
--
-- A moderator may add one short message to a decision. The message is the
-- moderator's own words for the person who posted the report or wrote the
-- comment. It is never report or comment text and it is never sent to anyone
-- else. Every decision may carry one; the service decides when to write it.
-- The two audit tables still have no free text column: the message lives in
-- its own table, one row per decision that has one, keyed by the audit row.
-- screen is what the word check said about the words: clear, borderline (kept
-- and marked for moderators) or unfinished (the check did not finish).
CREATE TABLE moderation_action_messages (
    action_id BIGINT PRIMARY KEY REFERENCES moderation_actions(id),
    message   TEXT NOT NULL,
    screen    TEXT NOT NULL,
    CONSTRAINT moderation_action_messages_length CHECK (char_length(message) BETWEEN 1 AND 280),
    CONSTRAINT moderation_action_messages_screen_valid CHECK (screen IN ('clear', 'borderline', 'unfinished'))
);

CREATE TABLE comment_moderation_action_messages (
    action_id BIGINT PRIMARY KEY REFERENCES comment_moderation_actions(id),
    message   TEXT NOT NULL,
    screen    TEXT NOT NULL,
    CONSTRAINT comment_moderation_action_messages_length CHECK (char_length(message) BETWEEN 1 AND 280),
    CONSTRAINT comment_moderation_action_messages_screen_valid CHECK (screen IN ('clear', 'borderline', 'unfinished'))
);

-- The moderator's History reads one day of decisions at a time, newest
-- first, and counts them.
CREATE INDEX idx_moderation_actions_created
    ON moderation_actions (created_at DESC, id DESC);
CREATE INDEX idx_comment_moderation_actions_created
    ON comment_moderation_actions (created_at DESC, id DESC);

-- Three more bell rows written straight to the person: a moderator looked at
-- a showing report and kept it with a message (own_looked_at), and a
-- moderator kept or removed a comment with a message (own_comment_kept,
-- own_comment_removed). Like every update they hold a kind and a report id
-- only; their sentence and the message are found at read time. The kind list
-- is the list of 00027 with the three appended.
ALTER TABLE updates
    DROP CONSTRAINT updates_kind_valid;
ALTER TABLE updates
    ADD CONSTRAINT updates_kind_valid CHECK (kind IN ('reached_live', 'hidden', 'resolved', 'fading', 'reliable_nearby', 'more', 'comment_on_yours', 'reply_to_yours', 'followed_posted', 'own_shown', 'own_review', 'own_kept', 'own_removed', 'own_restored', 'own_stays_removed', 'own_looked_at', 'own_comment_kept', 'own_comment_removed'));

-- Still one row per account, report and kind for every own kind, now nine.
DROP INDEX uq_updates_own_report;
CREATE UNIQUE INDEX uq_updates_own_report
    ON updates (account_id, report_id, kind)
    WHERE kind IN ('own_shown', 'own_review', 'own_kept', 'own_removed', 'own_restored', 'own_stays_removed', 'own_looked_at', 'own_comment_kept', 'own_comment_removed');

-- +goose Down
-- The bell rows of the three new kinds are deleted, because the old check does
-- not allow them; then the old own index and kind check come back, and the
-- two indexes and the two message tables go.
DROP INDEX uq_updates_own_report;
DELETE FROM updates WHERE kind IN ('own_looked_at', 'own_comment_kept', 'own_comment_removed');
ALTER TABLE updates
    DROP CONSTRAINT updates_kind_valid;
ALTER TABLE updates
    ADD CONSTRAINT updates_kind_valid CHECK (kind IN ('reached_live', 'hidden', 'resolved', 'fading', 'reliable_nearby', 'more', 'comment_on_yours', 'reply_to_yours', 'followed_posted', 'own_shown', 'own_review', 'own_kept', 'own_removed', 'own_restored', 'own_stays_removed'));
CREATE UNIQUE INDEX uq_updates_own_report
    ON updates (account_id, report_id, kind)
    WHERE kind IN ('own_shown', 'own_review', 'own_kept', 'own_removed', 'own_restored', 'own_stays_removed');

DROP INDEX idx_comment_moderation_actions_created;
DROP INDEX idx_moderation_actions_created;
DROP TABLE comment_moderation_action_messages;
DROP TABLE moderation_action_messages;
