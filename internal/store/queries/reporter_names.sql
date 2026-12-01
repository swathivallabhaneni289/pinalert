-- Quick 261201-juk: the reporter's display name for the report card's top line.

-- name: DisplayNamesByAccountIDs :many
-- The display name of each account in the batch that has one and is not
-- deleted. It is read only for the accounts PublicProfilePathsForViewer already
-- returned, so it adds no rule of its own: the path query stays the only gate.
SELECT id, display_name
FROM accounts
WHERE id = ANY(sqlc.arg(ids)::bigint[])
  AND deleted_at IS NULL
  AND display_name IS NOT NULL;
