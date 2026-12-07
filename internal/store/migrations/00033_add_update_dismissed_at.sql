-- +goose Up
-- Quick 261207-mbh (owner, 2026-12-07): about the bell, "i think we should have
-- a clear notifications as a small button in the bell?", then "or like small x
-- beside all the notifications", then, offered both, "both". Every bell row
-- gets a small x and the list head gets Clear all.
--
-- A removed row is hidden, never deleted. Deleting would let the first alert
-- index (uq_updates_first_alert) and the follower index (uq_updates_new_follower)
-- allow a second row for the same report or pair, and would let a removal make
-- room under the hourly ceiling. A hidden row keeps counting everywhere it
-- counted before; only the three bell reads and the read mark leave it out.
ALTER TABLE updates
    ADD COLUMN dismissed_at TIMESTAMPTZ;

-- A dismissed row is always read. Two reasons: it can never raise the red
-- number, and uq_updates_comment_unread covers unread comment rows only, so a
-- dismissed but unread comment row would silently block every later comment
-- row on that report. The check also makes any future statement that raises a
-- row (puts its read time back to empty) without clearing dismissed_at fail
-- loudly (SQLSTATE 23514) instead of leaving a hidden row hidden.
ALTER TABLE updates
    ADD CONSTRAINT updates_dismissed_is_read CHECK (dismissed_at IS NULL OR read_at IS NOT NULL);

-- +goose Down
-- Dropping the column shows dismissed rows again, read (they never raise the
-- badge, because the check made every one of them read).
ALTER TABLE updates
    DROP CONSTRAINT updates_dismissed_is_read;
ALTER TABLE updates
    DROP COLUMN dismissed_at;
