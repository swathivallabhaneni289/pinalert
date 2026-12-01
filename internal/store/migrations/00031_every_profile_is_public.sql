-- +goose Up
-- Quick 261201-jle (owner 2026-12-01, "lets make it public only and remove any
-- setting which has the public/private option"): every profile is public and
-- nobody can switch it off. This reverses the opt in half of Phase 9 D-01; only
-- a Reliable reporter can be followed, as before.
--
-- The profile_public column is kept. About fifteen queries, the account delete
-- scrub and many tests read or write it, and dropping it would change all of
-- them with no change in behaviour. From now on it means "a live account": true
-- for every live account, false only after the delete scrub.

-- Every live account is public. A deleted account keeps false.
UPDATE accounts
SET profile_public = true,
    profile_public_at = COALESCE(profile_public_at, now())
WHERE deleted_at IS NULL;

-- A new account is public. Both defaults are needed: the check
-- accounts_profile_public_at_set refuses a public row with no time.
ALTER TABLE accounts
    ALTER COLUMN profile_public SET DEFAULT true,
    ALTER COLUMN profile_public_at SET DEFAULT now();

-- A follow can now end with unavailable: the followee's username is waiting
-- for its check, or the account can no longer be followed. profile_off stays in
-- the list so old rows stay valid; nothing writes it any more.
ALTER TABLE account_follows
    DROP CONSTRAINT account_follows_end_reason_valid;
ALTER TABLE account_follows
    ADD CONSTRAINT account_follows_end_reason_valid CHECK (
        end_reason IS NULL
        OR end_reason IN ('unfollowed', 'removed', 'blocked', 'profile_off', 'tag_lost', 'unavailable'));

-- +goose Down
-- The rows stay public on purpose: nobody can know who had opted in before, and
-- a public row with its time set is valid under 00030.
UPDATE account_follows
SET end_reason = 'profile_off'
WHERE end_reason = 'unavailable';

ALTER TABLE account_follows
    DROP CONSTRAINT account_follows_end_reason_valid;
ALTER TABLE account_follows
    ADD CONSTRAINT account_follows_end_reason_valid CHECK (
        end_reason IS NULL
        OR end_reason IN ('unfollowed', 'removed', 'blocked', 'profile_off', 'tag_lost'));

ALTER TABLE accounts
    ALTER COLUMN profile_public SET DEFAULT false,
    ALTER COLUMN profile_public_at DROP DEFAULT;
