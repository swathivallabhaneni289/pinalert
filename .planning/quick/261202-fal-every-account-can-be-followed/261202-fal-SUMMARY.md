---
quick_id: 261202-fal
slug: every-account-can-be-followed
date: 2026-12-02
status: complete
subsystem: people, follows, follow notes
tags: [phase-9, follow, trust-tag, policy]
key-files:
  modified:
    - internal/service/people.go
    - internal/service/personprofile.go
    - internal/service/followsweep.go
    - internal/service/followend.go
    - internal/service/ratings.go
    - internal/service/updatesfollow.go
    - internal/service/pushworker.go
    - internal/service/pushdispatch.go
    - internal/service/profile.go
    - internal/api/handlers/people.go
    - internal/api/handlers/legal.go
    - cmd/server/main.go
    - cmd/seedprofiles/main.go
    - web/static/js/people-list-page.js
    - web/templates/legal_body.html.tmpl
    - docs/docs.go, docs/swagger.json, docs/swagger.yaml
    - docs/TRUST-MODEL.md, docs/PUSH.md, docs/MODERATION.md
    - .planning/phases/09-followable-reporter-profiles/09-CONTEXT.md
    - .planning/REQUIREMENTS.md, .planning/PROJECT.md, .planning/ROADMAP.md
decisions:
  - Every live account can be followed by any other signed in account, whatever its reporter tag (owner 2026-12-02)
  - The tag falling ends no follow; nothing writes tag_lost; old tag_lost follows stay ended and are never restored
  - No migration: the tag is computed on read, and the end_reason check already allows tag_lost
  - The Policy sentence changed, so policyLastUpdated is 2 December 2026 and CurrentTermsVersion is 2026-12-02
actuals:
  tasks: 4
  commits: 6
plan_head_before: fee87fc2c65bee5a3f072930b8dd43c274b81f2b
plan_head_after: 4ab9f3304a6f452699c31c3276f9a90a0b75adfc
---

# Quick 261202-fal: every account can be followed Summary

Every live account can now be followed by any other signed in account, whatever its reporter tag;
the tag no longer gates Follow, CanFollow, the bell note or its send time check, and the tag falling
no longer ends a follow. The Reliable reporter tag is still shown exactly as before.

## Where the rule lived (all changed)

| Place | What it did | Now |
|---|---|---|
| `internal/service/people.go` Follow | read the tag, ErrCannotFollow when not Reliable | no tag read; refuses only yourself or a person you blocked |
| `internal/service/people.go` list (FollowList) | `CanFollow = Reliable && !Following && !IsYou` | `!Following && !IsYou` |
| `internal/service/personprofile.go` Profile | `CanFollow = reliable && !following`; evaluate on touch ended follows with tag_lost | `CanFollow = !following`; the read writes nothing |
| `internal/service/followsweep.go` | ended follows with tag_lost when the tag fell | ends only unavailable (pending or deleted) and blocked pairs; reads no tag |
| `internal/service/ratings.go` | Rate, Clear, ModeratorRemove, ModeratorRemoveRater ended follows with tag_lost or restored tag_lost follows | none of them touches a follow |
| `internal/service/updatesfollow.go` | bell note needed the tag Reliable | no tag check |
| `internal/service/pushworker.go` followHolds | send time check needed the tag Reliable | no tag check |
| `cmd/server/main.go` | WithFollowSweepSignals, WithPushWorkerSignals | removed with the options |
| `web/static/js/people-list-page.js` | unfollowing a non Reliable person removed the button | the button stays and reads Follow |
| `internal/api/handlers/people.go` Swagger | "a person who holds the Reliable reporter tag" | "whatever their reporter tag"; docs regenerated |
| `web/templates/legal_body.html.tmpl` Policy | "People can follow you only while you hold the Reliable reporter tag." | "Anyone signed in can follow you, unless one of you blocked the other." |
| docs and planning | TRUST-MODEL, PUSH, MODERATION, 09-CONTEXT D-01 D-12 D-21 D-24, PROF-01 PROF-03, PROJECT, ROADMAP | amended "Amended 2026-12-02 (owner, quick 261202-fal)" |

Unchanged on purpose: the Reliable nearby bell row (`updatesalerts.go`), a different kind that still
needs the tag; the moderator hiding (HideModerators), block, deleted and pending rules.

## Left in place on purpose

- The `RestoreTagLostFollows` and `RemovedRatingsByRater` SQL queries and generated code (now unused
  by the service), so sqlc does not churn; the `idx_account_follows_tag_lost` index; the
  `FollowEndTagLost` constant, documented as no longer written.
- No migration: nothing in the schema stores the tag, and old tag_lost rows stay valid.
- The stale comment at `web/static/js/person.js:241` was fixed in the review round below (it sits
  far above the More menu hunks of 261202-pmr, which start near line 666).

## Tests first

RED commit c91be6c8 (all failed for the right reason before the code change), GREEN in ce5eb282.
New or flipped: TestFollowRules/follows_a_person_without_the_tag, TestPeopleListsSplit,
TestProfileTagFallKeepsFollows, TestProfileNewReporterCanBeFollowed,
TestFollowSweepKeepsFollowsAfterDecay, TestFollowSweepPagesBatches, TestRatingWriteKeepsFollows,
TestModeratorRemovalRestoresNothing, TestRatingChangeAndRemovalKeepFollows,
TestModeratorRemovalRetryKeepsFollows, TestModeratorRemoveRaterRetryKeepsFollows,
TestBellStaysWhenTheTagFalls, TestFollowCleanupOnEveryEndPath (tag paths leave notes),
TestFollowBellSkipsMutedAndGone, TestFollowBellSkipsOwnAndMuted, TestFollowPushSentAfterTheTagFell,
TestFollowPushSentAfterARatingDrop, TestFollowPushFromANewReporter, TestFollowPushConfirmedInPlace
(the replacement check now uses a mute), TestFollowRoutes (e2e: profile can_follow true, POST
follow 204 for a New reporter), TestFollowListAPI (jl_plain can_follow true), TestPeopleListPage,
TestModeratorHasNoPublicProfile (POST follow of a listed moderator stays 404), the people list
page JS test (unfollow keeps the button), the legal pin of the new Policy sentence.

## Deviations from Plan

1. [Rule 3] The plan commit 9dd97712 has the subject prefix `docs(` and not `fix(`; history was not
   rewritten.
2. [Rule 1] ce5eb282 carried docs/docs.go with `package swag` (generated into a folder named swag);
   da658570 put back `package docs`. Only the follow description differs from fee87fc2.
3. [Rule 2] With the tag gate gone, the hidden public face is the only guard that keeps a listed
   moderator from being followed, so TestModeratorHasNoPublicProfile now pins POST follow = 404.
4. No server was started on port 9143; the httptest e2e tests cover the HTTP path.

## For the owner

- The Policy sentence is new wording: "Anyone signed in can follow you, unless one of you blocked
  the other." The terms version moved to 2026-12-02 by the repo rule (D-27), so every account is
  asked to agree again, the second time in two days.
- Follows that ended with tag_lost before today stay ended. People can follow again with one tap.

## Gate

Run at da658570 (the last commit, 4ab9f330, only adds the moderator follow pin and a comment; that test was run alone and passed):

- go build ./... ok; go vet ./... ok; sqlc diff clean (no query changed); swag init to a scratch folder matches docs/ byte for byte
- node --test web/*.mjs: 2113 tests, 2113 pass, 0 fail
- go test ./web/ under env -i: ok
- go test ./... -p 1 -count=1 on a fresh p9_fal_gate under env -i TZ=UTC: 22 packages ok, 0 FAIL, 5 with no tests; 2785 top level PASS, 0 FAIL, 3 SKIP (live only: TestGeocodeLive, TestOfficialLive, TestScreeningFixture); 4682 subtests PASS, 0 FAIL
- Databases p9_fal_red and p9_fal_gate dropped; no server started

## Review round (fixes)

- Listed moderator (low, pre existing, made wider): `FolloweeStanding` takes `moderator_emails`
  (same NULL safe rule as the profile), `HideModerators` fills it, and the follow sweep and the push
  worker are built over `faces` in `cmd/server/main.go`. An account added to MODERATOR_EMAILS after
  it had followers now has those follows ended as unavailable, and its posts make no bell or phone
  follow note. No migration. Pinned by `TestFollowSweepEndsAListedModeratorsFollows` (failed first)
  and `TestFolloweeStanding` (listed, no list, empty list, listed email with no password).
  TRUST-MODEL "Following" paragraph says so.
- `internal/service/pushworker.go` comment above `followHolds` reworded; no tag claim.
- `web/static/js/person.js:241` comment: a rating changes the total and the tag; no follow claim.
- Policy: "tag lost before 2 December 2026" (same day as the 2026-12-02 terms version, no bump);
  `TestPolicyNamesProfilesFollowingAndRatings` pins the new wording.
- Commit 9dd97712 uses the subject `docs(quick-261202-fal): ...` rather than `fix(...)`. Left as is,
  history is not rewritten.

Commits 7a0f2f9f (test first), 4b9c1ffc (moderator fix), b0b347a2 (comment and Policy),
f7c45a3c (Policy test).

Gate on fresh p9_fal_fix_gate (env -i, TZ=UTC): go test ./... 7468 pass, 0 fail, 3 skip (the live
network tests), 22 packages ok; node --test web/*.mjs 2113 pass, 0 fail. p9_fal_fix_red and
p9_fal_fix_gate dropped; no server started.

## Self-Check: PASSED

Commits 9dd97712, c91be6c8, ce5eb282, 4830cdb4, da658570, 4ab9f330, 7a0f2f9f, 4b9c1ffc, b0b347a2
and f7c45a3c are on follow-all-261202 (each checked with git merge-base --is-ancestor). Order
note: b0b347a2 landed before 4b9c1ffc, and TestPolicyNamesProfilesFollowingAndRatings fails
between b0b347a2 and f7c45a3c; 7a0f2f9f fails on purpose (test first). HEAD is green.
