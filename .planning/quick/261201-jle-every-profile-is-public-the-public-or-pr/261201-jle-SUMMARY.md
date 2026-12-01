---
phase: quick-261201-jle
plan: 01
subsystem: people profiles
status: complete
tags: [profiles, privacy, moderators, policy, migration]
requires: [Phase 9 people profiles, quick 261130-w8x people search, quick 261124-v8n moderator accounts]
provides: [public only profiles, moderator public face filter, migration 00031, Policy and terms 2026-12-01]
affects: [settings, sign up step 4, person page, people search, follow sweep, Policy, seedprofiles]
tech-stack:
  added: []
  patterns: [a Queries decorator (service.HideModerators) that fills one SQL argument for every service that names people]
key-files:
  created:
    - internal/store/migrations/00031_every_profile_is_public.sql
    - internal/service/publicface.go
    - internal/api/handlers/all_public_e2e_test.go
  modified:
    - internal/store/queries/people.sql
    - internal/service/people.go
    - internal/service/personprofile.go
    - internal/service/followsweep.go
    - internal/service/followend.go
    - internal/api/router.go
    - internal/api/handlers/people.go
    - internal/api/handlers/settings.go
    - cmd/server/main.go
    - cmd/seedprofiles/main.go
    - web/templates/settings.html.tmpl
    - web/static/js/settings-people.js
    - web/templates/legal_body.html.tmpl
    - internal/api/handlers/legal.go
    - internal/service/profile.go
  deleted:
    - internal/api/ratelimits_visibility_test.go
    - internal/api/handlers/visibility_already_on_e2e_test.go
    - internal/api/handlers/visibility_rate_e2e_test.go
decisions:
  - "Keep profile_public and profile_public_at; 00031 sets every live account public and makes true and now() the defaults. The column now means a live account; only the delete scrub sets it false."
  - "A listed moderator is hidden by one NULL safe SQL check on seven queries, filled in by service.HideModerators, which wraps the queries for every service that names people."
  - "The follow sweep ends a follow with the new reason unavailable; old profile_off rows stay valid."
metrics:
  duration: "about 50 minutes"
  completed: 2026-12-01
actuals:
  tokens: 94000
  tasks: 3
  commits: 3
plan_head_before: 754cfc9f
plan_head_after: d2d3a1065c7bb1f5c7f3abbdf7d38d2049c800c1
---

# Quick 261201-jle: every profile is public Summary

Every live account has a public profile and there is no switch anywhere. A listed moderator has no public face. The Policy says so, and the terms version moved to 2026-12-01.

## Commits

| Task | Commit | What |
|------|--------|------|
| 1 | 8c0cb4d3 | migration 00031; the switch queries and route are removed; moderator filter; the sweep writes unavailable; swagger |
| 2 | 90527053 | Settings row and script; sign up Name line; not found line; seed person priya.nair (see Review fix 2: the username stays private.one); MODERATION.md rate row |
| 3 | d2d3a106 | Policy text; policyLastUpdated 1 December 2026; CurrentTermsVersion 2026-12-01; dated notes in the docs |

## Column choice

`profile_public` and `profile_public_at` are kept. About 15 queries, `publicFace`, the delete scrub and many test setups read or write them. Dropping them would change all of those with no change in behaviour.

Migration 00031:
- **Up:**
  - backfills every live account to public, with its time filled in;
  - sets the defaults to true and now(); both are needed for `accounts_profile_public_at_set`;
  - adds `unavailable` to the end reason list.
- **Down:**
  - turns `unavailable` rows into `profile_off`;
  - brings back the old check and defaults;
  - leaves rows public on purpose, since nobody can know who had opted in.

`TestMigration00031` covers Up and Down.

## Gate

Run in the worktree:
- `go build ./...`, `go vet ./...` and `sqlc diff` are clean.
- `swag init` followed by `git diff --exit-code docs/` is clean.
- `node --test web/*.mjs`: 2073 pass, 0 fail.
- Full `go test ./... -p 1 -count=1 -v` on a fresh p9_jle_build_gate under env -i: 7445 PASS lines (2762 top level), 0 FAIL, 3 SKIP. The skips are the by-design TestGeocodeLive, TestOfficialLive and TestScreeningFixture.
- `cmd/seedprofiles` on a fresh p9_jle_seed exits 0, and its read back lists /u/priya.nair as a public profile (see Review fix 2: the username stays private.one).
- Every p9_jle_* database is dropped.
- All plan grep gates are at EXPECT, except g4 (see deviation 6).

## Deviations from Plan

**1. [Rule 2 - Security] One decorator instead of a moderator option on each service**
- **Found during:** Task 1.
- **Issue:** the plan added `WithPeopleModerators` and a ratings option. But `PublicProfilePathsForViewer` is also called by:
  - the feed (loadProfilePaths in AuthService, and ReportService history and live reads);
  - UpdatesService (follow notes);
  - VotingService (the rate prompt).
  With only the two options, those paths would still print `/u/<moderator>` links.
- **Fix:** `service.HideModerators(q, set)` returns `*PublicFaceQueries`. It embeds `*sqlcgen.Queries` and fills `ModeratorEmails` on the seven queries.
  - `cmd/server/main.go` passes it to RatingService, ReportService, VotingService, AuthService and the push UpdatesService.
  - The router passes it to PeopleService and UpdatesService.
  - No option was added to any service.
- **Tests:**
  - `TestModeratorHasNoPublicProfile` goes through the router. It covers /u/, /api/people/, search and a Followers list, with a nil set control. It also checks that no body holds the moderator's email and that the person JSON has no profile_public or state_line key.
  - `TestModeratorHasNoProfileLink` covers the report path through ReportService.
- **Limit:** a `*Queries` taken from a transaction is not wrapped. None of the seven queries runs inside a transaction today.

**2. [Rule 1 - Bug] The MODERATION.md Visibility rate row went in Task 2, not Task 3.** Task 1 removed the bucket, so two doc pins failed: `TestModerationDocNamesTheVisibilityBucketAndTheProfilePage` and `TestModerationDocSaysWhatTheVisibilityBucketCharges`. Their replacements are `TestModerationDocNamesTheProfilePage` and `TestModerationDocHasNoVisibilityBucket`. The doc row and its paragraph were removed in the Task 2 commit, so each commit stays green.

**3. Two unused sentences removed.** `PublicNameRefusedMessage` and `PublicUsernameRefusedMessage` were used only by the switch. Both are gone, and so is their pin.

**4. Databases and ledger.** Per the orchestrator, I used `p9_jle_build_t1`, `p9_jle_build_t2`, `p9_jle_build_gate` and `p9_jle_seed` instead of the plan's names. No commit ledger was written into `.git`, per the orchestrator rule. Commits are counted from 754cfc9f.

**5. Pins.** Every pin that asserted private behaviour carries "Amended 2026-12-01 (owner, quick 261201-jle)".
- Some tests needed a hidden live account beside the pending, deleted and blocking ones. They now either:
  - set `profile_public = false` by SQL, through the helpers `seedFlagOffPerson` and `jleFlagOff`; or
  - use a listed moderator (the store tests for search, lists and paths).
- Tests whose whole subject was the switch were replaced, never quietly deleted:

| Old test | Replaced by |
|----------|-------------|
| TestProfileOptInRules, TestOptOutEndsFollowers | TestEveryAccountIsPublic |
| TestFollowSweepEndsOnPrivate | TestSweepWritesUnavailable |
| TestFollowEndsOnSwitchOff | TestFollowEndsOnUnavailable |
| TestSwitchOnRefusesWhenTheNameChangedDuringTheScreen | TestEveryNameEditIsScreened |
| TestProfileOptIn | TestProfileOpensWithoutOptIn |
| TestSettingsProfileSwitchSaves | TestVisibilityRouteIsGone, plus the no switch check in TestSettingsPeopleRows |
| the three visibility files | TestVisibilityRouteIsGone |

**6. Grep gate g4** (`AdmitVisibilityOn|l.Visibility|Visibility: BucketLimit`) still counts 6 lines. The regex `l.Visibility` matches the unrelated `profileVisibilityStateClassPrefix` in `internal/api/handlers/auth.go`. The real targets are at 0.

## For the owner

- **T-jle-02 (owner call):** a Name typed while a profile was private was never word checked, and 00031 makes those profiles public. A migration cannot run the check. Every new or edited Name is checked from now on. Accept this only if no live database with real accounts exists yet.
- (Superseded, see Review fix 1.) **Moderator names are now word checked too.** Every account is public, so a moderator who names themselves "Asha Mod" is refused because "mod" is a reserved word. The refusal sentence talks about a public profile. The test now uses "Asha Rao". Fix this only if you want it.
- **A moderator's own /u/ page answers 404 too**, the same as for everyone else.
- **Old comments stay readable longer.** For every reporter, a finished report's comments now stay readable for the 30 day profile window (the quick 261124-f3c rule), not only for reporters who had opted in.
- **What the moderator filter does not cover:** usernames printed outside the seven queries. Examples:
  - comment authors (`CommentsForReport`);
  - `UsernamesByAccountIDs`;
  - your own Blocked and Muted lists.
  Moderators are view only, so a moderator's username can show only on content from before the account was listed.

## Known Stubs

None.

## Existing bug noticed (not fixed)

`TestMigration00020` closes its database before its cleanup runs. Its rows stay behind, so a second run on the same database fails. The full suite runs it once on a fresh database.

## Self-Check: PASSED

- The files exist: 00031_every_profile_is_public.sql, publicface.go, all_public_e2e_test.go.
- Commits 8c0cb4d3, 90527053 and d2d3a106 are on HEAD.

## Review

Five findings were checked: four fixed, one left as is.

| # | Finding | Outcome | Commit |
|---|---------|---------|--------|
| 1 | A moderator's Name went through the public Name screen, so "Asha Mod" was refused | Fixed. `UpdateProfileAs(ctx, id, u, moderator)` skips the screen for a listed moderator; the handler passes the gate's `ListedModerator`. The Name is written as screened, because an unscreened write never lands now that every live account is public. The "Asha Mod" pin is back, and the new `TestModeratorNameIsNotScreened` shows the same Name is refused for anyone else. Seen red first. | e2e6751c |
| 2 | The seed renamed private.one to priya.nair, so a re-run on an older seed failed | Fixed. The username stays private.one; only the note and the printed line say "public profile, one live report". A fresh database seeded twice exits 0 both times. | 38094dee, a4aa3130 |
| 3 | The Follow API doc said "who turned on a public profile" | Fixed. Reworded; `swag init` changes only that line in docs/. | 156ab28d |
| 4 | Leftover private wording | Fixed. The people_search.go header, dated notes at TRUST-MODEL "Public lists" and the 30 day comments bullets, and "a missing profile" in the Block paragraph. The Policy keeps "profile switched off before December 2026" in the reason list, because those ended follows are still stored. Its pin is amended. | 156ab28d |
| 5 | Comment authors show a username with no moderator check | Not changed, as the finding says. It is outside the task's scope (profile page and search) and only touches comments written before an account was listed. | none |

For the owner:
- A moderator's Name is not word checked. If that account is later taken off MODERATOR_EMAILS, its Name becomes public unchecked. This is the same kind of gap as T-jle-02.
- Profile rows open their report, and the id plus Focus gives the exact point and the times. That can be linked to the anonymous Past row. This trade was accepted only while profiles were opt in, and it now covers every reporter. Keeping or tightening it is the owner's call; nothing here changes it.
- Finding 5 is left as is.

Gate at 156ab28d:
- `go build`, `go vet`, `sqlc diff` and `swag init` are clean.
- `node --test web/*.mjs`: 2073 pass, 0 fail.
- `go test ./... -p 1 -count=1 -v` on a fresh p9_jle_fix_gate under env -i: 7446 PASS lines (2763 top level), 0 FAIL, 3 SKIP (TestGeocodeLive, TestOfficialLive, TestScreeningFixture).
- Every p9_jle_fix_* database is dropped.
- 38094dee is red on its own: TestSeedBuildsViewingData still read priya.nair until a4aa3130. Not rewritten, since rebase is not allowed.
- The frontmatter (commits 3, plan_head_after) is the build's record; the review commits are listed in the table above.
