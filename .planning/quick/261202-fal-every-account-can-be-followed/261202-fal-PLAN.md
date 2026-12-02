---
quick_id: 261202-fal
slug: every-account-can-be-followed
date: 2026-12-02
type: quick
autonomous: true
requirements: [QUICK-261202-FAL]
---

# Quick 261202-fal: every account can be followed

Owner decision 2026-12-02: on a New reporter's profile there was no Follow button. The owner
said "no it should be there" and "everything should be there for all accounts". So every live
account can be followed by any other signed in account, whatever its reporter tag. Still not
yourself, not a listed moderator (hidden by HideModerators), not across a block either way, not a
deleted or pending account. The Reliable reporter tag is still shown as it is.

## Where the rule lives and what changes

1. `internal/service/people.go` Follow: drop the tag read and the ErrCannotFollow refusal for a
   person without the tag. FollowList: CanFollow is `!Following && !IsYou`.
2. `internal/service/personprofile.go` Profile: drop evaluate on touch (the tag_lost end); CanFollow
   is `!following`. Profile becomes a pure read again.
3. `internal/service/followsweep.go`: the sweep no longer ends follows for tag_lost; it still ends
   them for unavailable and for a block. It reads no tag any more.
4. `internal/service/ratings.go`: a rating write or a moderator removal no longer ends follows, and
   the tag_lost restore is no longer called, so follows already ended stay ended (owner: do not
   resurrect). The SQL query stays, unused, so sqlc does not churn.
5. Follow notes: `updatesfollow.go` (bell) and `pushworker.go` followHolds (send time) stop checking
   the tag. The Reliable nearby kind (`updatesalerts.go`) is a different kind and keeps its tag.
6. `web/static/js/people-list-page.js`: after an unfollow the Follow button always comes back.
7. No migration: the tag is computed, never stored, and the end_reason check keeps tag_lost valid
   for the old rows, so nothing in the schema needs 00032.
8. Docs: 09-CONTEXT (D-01, D-12, D-21, D-24), REQUIREMENTS (PROF-01, PROF-03), PROJECT, ROADMAP,
   docs/TRUST-MODEL.md, PUSH.md, MODERATION.md, Swagger annotations and generated docs, comments.
   Each gets "Amended 2026-12-02 (owner, quick 261202-fal)".
9. Policy: the sentence "People can follow you only while you hold the Reliable reporter tag."
   changes, so policyLastUpdated moves to 2 December 2026 and CurrentTermsVersion to 2026-12-02
   (repo rule D-27).

## Tests first

Service: following a New reporter succeeds; the profile and the lists say CanFollow; a post by a
followed New reporter makes the bell note and the send time check holds; the tag falling (time,
rating or touch) no longer ends a follow; a moderator removal restores nothing. E2E: POST follow of
a New reporter succeeds, the profile and list JSON say can_follow true. JS: unfollow keeps the
button.

## Gate

go build, go vet, sqlc diff, swag regen check, node --test web/*.mjs, go test ./web/ under env -i,
full go test ./... -p 1 -count=1 on a fresh p9_fal_gate database under env -i with TZ=UTC.
