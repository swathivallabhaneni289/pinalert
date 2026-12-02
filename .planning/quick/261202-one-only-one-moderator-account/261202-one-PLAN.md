---
quick: 261202-one
title: Only one moderator account
date: 2026-12-02
---

# Quick 261202-one: only one moderator account

Owner, 2026-12-02: "only one account should be there for the moderator".

## Rule

- `MODERATOR_EMAILS` (name unchanged) holds at most one address.
- `service.ParseModeratorEmails` errors on a second non empty item, even the same
  address again (simpler, and the setting visibly holds one value).
- Error text: only one moderator account is allowed. No address, no position.
- Empty stays allowed: nobody moderates, the existing warning.
- A malformed single entry keeps its position error.
- IsModerator, the gate, the sign in home: unchanged.

## Tasks

1. Unit tests first (`internal/service/moderation_test.go`): one, empty,
   whitespace and case, blank items, two different (error), same twice (error),
   no address in the error. Run red.
2. Parser change and doc comments (`moderation.go`, `cmd/server/main.go`).
3. The two e2e setups that pass two addresses through the parser
   (`moderator_view_only_e2e_test.go`, `moderator_message_e2e_test.go`) build the
   set as a map directly, with a comment. Their two moderator cases stay.
4. Docs: README.md, docs/MODERATION.md, docs/TRUST-MODEL.md, 04-CONTEXT.md D-08
   (the note that calls it a list; 05 and 09 do not), each "Amended 2026-12-02
   (owner, quick 261202-one)". No .env.example exists. Swagger untouched.

## Gate

go build, go vet, node --test web/*.mjs, go test ./web/, full go test ./... -p 1
on a fresh p9_one_gate, all under env -i with TZ=UTC.
