---
quick_id: 261201-jle
slug: every-profile-is-public-the-public-or-pr
date: 2026-12-01
type: quick
phase: quick-261201-jle
plan: 01
wave: 1
depends_on: []
autonomous: true
requirements: [QUICK-261201-JLE]
files_modified:
  - internal/store/migrations/00031_every_profile_is_public.sql
  - internal/store/migrations_test.go
  - internal/store/queries/people.sql
  - internal/store/queries/accounts.sql
  - internal/store/sqlc/people.sql.go
  - internal/store/sqlc/accounts.sql.go
  - internal/store/sqlc/models.go
  - internal/store/people_test.go
  - internal/service/people.go
  - internal/service/people_search.go
  - internal/service/people_mute.go
  - internal/service/personprofile.go
  - internal/service/profilecopy.go
  - internal/service/ratings.go
  - internal/service/followend.go
  - internal/service/followsweep.go
  - internal/service/*_test.go (the pins listed in Task 1)
  - internal/demo/memquerier.go
  - internal/api/router.go
  - internal/api/handlers/people.go
  - internal/api/handlers/people_search.go
  - internal/api/handlers/ratelimit_gate.go
  - internal/api/handlers/settings.go
  - internal/api/handlers/*_e2e_test.go (the pins listed in Tasks 1 and 2)
  - internal/api/people_gate_test.go
  - internal/api/ratelimits_visibility_test.go
  - internal/testutil/people.go
  - cmd/server/main.go
  - cmd/seedprofiles/main.go
  - cmd/seedprofiles/main_test.go
  - web/templates/settings.html.tmpl
  - web/templates/welcome.html.tmpl
  - web/templates/person.html.tmpl
  - web/templates/place_search.html.tmpl
  - web/templates/legal_body.html.tmpl
  - web/static/js/settings-people.js
  - web/static/js/person.js
  - web/static/js/people-list.js
  - web/static/js/map-tools.js
  - web/static/css/person.css
  - web/settings_rows_contract_test.go
  - web/welcome_contract_test.go
  - web/person_contract_test.go
  - web/review71_templates_fix_contract_test.go
  - internal/api/handlers/legal.go
  - internal/service/profile.go
  - internal/api/handlers/legal_e2e_test.go
  - docs/docs.go
  - docs/swagger.json
  - docs/swagger.yaml
  - docs/TRUST-MODEL.md
  - docs/MODERATION.md
  - docs/PUSH.md
  - README.md (only if it describes opt in profiles)
  - .planning/phases/09-followable-reporter-profiles/09-CONTEXT.md

must_haves:
  truths:
    - "/u/{username} opens for every account that is not deleted, has a clear username, is not blocked either way and is not a listed moderator; nobody has a switch to hide it"
    - "GET /api/people?q= finds every such account; a listed moderator (email in MODERATOR_EMAILS and a password set, the service.IsModerator rule) never appears and their /u/ page answers 404"
    - "PATCH /api/me/visibility answers 404; Settings has no Public profile row, no turn off box and no script that sends profile_public"
    - "Following still needs the Reliable reporter tag (D-01's tag half is unchanged); tag_lost and its restore are unchanged"
    - "No code writes the profile_off follow end reason any more; old rows that carry it stay valid; the sweep's not followable case writes unavailable"
    - "A brand new account and every existing live account have profile_public true; only the delete scrub sets it false"
    - "The Policy says every profile is public in few plain words; policyLastUpdated is 1 December 2026 and CurrentTermsVersion is 2026-12-01, so every account agrees again"
    - "cmd/seedprofiles runs and its read back passes with the former private person now public"
  artifacts:
    - path: internal/store/migrations/00031_every_profile_is_public.sql
      provides: "backfill to public, defaults true and now(), unavailable end reason, a correct Down"
    - path: internal/store/queries/people.sql
      provides: "moderator predicate on the queries that name a person; switch queries removed"
  key_links:
    - from: internal/api/router.go
      to: internal/service/people.go
      via: "the parsed MODERATOR_EMAILS set (deps.ModeratorEmails) reaches PeopleService and RatingsService through options"
    - from: internal/api/handlers/legal.go
      to: internal/service/profile.go
      via: "policyLastUpdated and CurrentTermsVersion move together (D-27 rule, TestTermsVersionFollowsPolicyDate)"
---

<objective>
Every account has a public profile and nobody can switch it off. The owner decided on 2026-12-01 ("lets make it public only and remove any setting which has the public/private option"), after being told that a private profile stops strangers following someone, and that the change means everyone agrees to the Policy again. This reverses Phase 9 D-01's opt in half (09-CONTEXT, owner 2026-10-16). D-01's other half stays: only a Reliable reporter can be followed.

Purpose: one rule for everyone, no setting to explain.
Output: migration 00031, the switch removed from the database queries up to the screen, a moderator exception, a new Policy text with a moved terms version, an updated seed and docs.
</objective>

## Why

The owner wants profiles public only, with no public or private option anywhere. A listed moderator account is the one exception: it has no public face, so its username is never exposed.

## The change

**Column choice: keep `profile_public` and `profile_public_at`.** About 15 queries, `publicFace`, the delete scrub (ScrubAccount sets it false) and about 30 test fixtures read or write it. Dropping it would change every one of those, and the sqlc models, without changing behaviour. Kept, it now means "a live account": true for every live account, false only after the delete scrub. Every existing reader stays correct with no edit. New migration `00031_every_profile_is_public.sql` makes this true for old and new rows:

- Up, in this order:
  1. Backfill every live account: `profile_public = true` and `profile_public_at = COALESCE(profile_public_at, now())` where `deleted_at IS NULL`.
  2. Set the column defaults to `true` and `now()`. Both are needed, because the existing check `accounts_profile_public_at_set` refuses a public row whose time is NULL. Without the second default, every `INSERT INTO accounts (email)` (sign up and many fixtures) would fail.
  3. Replace `account_follows_end_reason_valid` with the same list plus `unavailable`. `profile_off` stays in the list, so old rows stay valid.
- Down, in this order:
  1. Turn every `unavailable` row back into `profile_off`.
  2. Restore the old end reason check.
  3. Set the defaults back to `false` and no default.
  4. The rows stay public. Nobody can know who had opted in, and every public row is valid under 00030, so the Down is correct for the schema. Say this in the file's comment.

**What goes:**
- The switch queries `SetProfilePublic` and `SetProfilePublicOn`.
- `PeopleService.SetProfilePublic`.
- The route `PATCH /api/me/visibility`, with `UpdateVisibility`, `VisibilityRequest` and `VisibilityResponse`, and their swagger entries.
- The Visibility rate bucket and `AdmitVisibilityOn`.
- `OwnProfileState.ProfilePublic`, and the Settings `ProfilePublic` and `FollowersCount` view fields.
- The private line `ProfilePrivateStateLine` with `OwnStateLine`. Its only non empty answer was the private line.
- The `StateLine` field of `PersonProfile`, the `state_line` and `profile_public` fields of the person JSON (handlers/people.go), and the `{{if and .Profile.IsSelf .Profile.StateLine}}` block in person.html.tmpl. No script reads either JSON field; grep person.js and people-list.js to confirm.
- From the screens:
  - the Settings row and the turn off box;
  - the switch half of `settings-people.js`;
  - the "Shown only if your profile is public." Name line in sign up step 4;
  - "It may have been made private" on the not found page.
- The Policy sentences about opt in. The owner asked for the line "Your reports from the last 30 days show on your profile." (quick 261123-p5w). It leaves Settings with the row and moves into the Policy's profile paragraph.

**What stays:**
- `publicFace` and the Name screening code (`screenNameEdit`, `nameLandedOrRefuse`, the `name_screened` guard in UpdateAccountProfile). The column is now true for every live account, so every Name is screened at sign up and on every edit.
- Pending usernames stay hidden (07.1 D-16), and that is intended. Nothing screens them again on its own now that the switch is gone; a rename that clears its check shows them again.
- The private min rule (D-22) in `reporter.go` and `ratings.sql` is left as it is. It is now reachable only for a deleted account. `TestPrivateProfileRatingsOnlyLower` and `TestSwitchingOffNeverRaisesTag` stay. If they used the removed service method, they set the column with SQL and add a one line note that only the delete scrub sets it now.
- Block, delete, the Reliable reporter tag gate on follows, `tag_lost` and its restore, mutes, the bell and no email or home area cell shown: all unchanged.

**Moderators (owner item 3).** `service.IsModerator` needs the MODERATOR_EMAILS set from the environment, plus the email and a password set, so it cannot live in a migration. It can be known cheaply in SQL with the set passed in as an argument. Add one predicate, `(a.password_hash IS NOT NULL AND a.email = ANY(sqlc.arg(moderator_emails)::text[])) IS NOT TRUE`. It mirrors `IsModerator` exactly: listed email and has a password.

It must be written with `IS NOT TRUE`, not `NOT (...)`. pgx sends a nil `[]string` as SQL NULL, and `email = ANY(NULL)` is NULL. With `NOT (...)`, a service built without the moderators option would silently hide every account that has a password. With `IS NOT TRUE`, a NULL or empty array hides nobody.

It goes on every query that names a person to others:
- `GetPersonByUsername` (the profile page, follow, rate, mute, block, the bell);
- `SearchPublicPeople`;
- `FollowersPage` and `FollowingPage`;
- `CountNamedFollowers` and `CountNamedFollowing`;
- `PublicProfilePathsForViewer`.

The email is only ever a query argument and is never selected into a row struct. Sign up already refuses a username for a moderator (quick 261124-v8n), so this guard covers an account that had a username before it was listed.

## Files

See `files_modified` above. Each task touches more than 5 files. That is accepted here because the orchestrator fixed one plan for this quick task and the edits are one removal across layers.

## Rules for the executor (all tasks)

- **Working copy:** only `/Users/swathivallabhaneni/code/pinalert/.claude/worktrees/all-public`. Use absolute paths, or `(cd /Users/swathivallabhaneni/code/pinalert/.claude/worktrees/all-public && ...)`.
- **If Write or Edit refuse:** edit a copy in your scratch folder and `cp` it in. Never write into a `.git` folder.
- **Git:** never push, merge, rebase or stash.
- **No Python. No images.**
- **Databases:** only fresh local ones named `p9_jle_*`. Refuse if one exists, with `psql -lqt | cut -d'|' -f1 | grep -qw <db> && echo EXISTS && exit 1`, then `createdb <db>`. Drop each at the end with `dropdb <db>`. Never use pinalert_test, pinalert, p9_owner_uat, p9_owner_uat2 or any remote database.
- **Running tests:** `env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL="postgres://localhost:5432/<db>?sslmode=disable" go test ... -p 1`.
- **Ports:** no server is needed. If one is, use only the port the orchestrator gave. Never 8080, 8090, 8784, 8792 or 8831 to 9053.
- **Amending a pin:** every test that pinned private behaviour is amended in place, with the line `Amended 2026-12-01 (owner, quick 261201-jle)` and one plain sentence on what changed. Tests that pin a rule that still holds stay as they are. Those rules are blocked, deleted, pending username, a listed moderator, no email or home area cell shown, the tag gate and D-22 on a deleted account. A test whose whole subject is the removed route or bucket is replaced by the 404 test below, not deleted silently. Say in the commit which file replaced it.
- **Commits:** path limited:
  - `git -C /Users/swathivallabhaneni/code/pinalert/.claude/worktrees/all-public add -- <paths>`
  - then `git -C /Users/swathivallabhaneni/code/pinalert/.claude/worktrees/all-public commit -F <msgfile> -- <paths>`
  - The subject is like `feat(quick-261201-jle): ...`, and the last line is exactly `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
  - Never commit STATE.md, ROADMAP.md, REQUIREMENTS.md, images or scratch files.
- **Wording:** few plain words, no long dashes. Never mention job applications, portfolios, recruiters, interviews or hiring.
- **No leftover names:** do not leave the removed identifiers in comments. Where a comment explained them, say in plain words what is true now.
<!-- planner-discipline-allow: SetProfilePublic -->
<!-- planner-discipline-allow: FollowEndProfileOff -->
<!-- planner-discipline-allow: AdmitVisibilityOn -->
<!-- planner-discipline-allow: ProfilePrivateStateLine -->
<!-- planner-discipline-allow: api/me/visibility -->
<!-- planner-discipline-allow: made private -->
<!-- planner-discipline-allow: Public profile -->

<execution_context>
@~/.claude/gsd-core/workflows/execute-plan.md
@~/.claude/gsd-core/templates/summary.md
</execution_context>

<context>
@.claude/CLAUDE.md
@.planning/phases/09-followable-reporter-profiles/09-CONTEXT.md
@internal/store/migrations/00020_add_people_profiles.sql
@internal/store/queries/people.sql
@internal/service/people.go
@internal/service/personprofile.go
@internal/service/followsweep.go
@internal/service/moderation.go
@internal/api/handlers/people.go
@internal/api/router.go
</context>

<tasks>

<task type="auto" tdd="true">
  <name>Task 1: Database, queries, services and API: every live account is public, the switch route is gone, moderators have no public face</name>
  <files>internal/store/migrations/00031_every_profile_is_public.sql, internal/store/migrations_test.go, internal/store/queries/people.sql, internal/store/sqlc/*, internal/store/people_test.go, internal/service/people.go, internal/service/people_search.go, internal/service/people_mute.go, internal/service/personprofile.go, internal/service/ratings.go, internal/service/followend.go, internal/service/followsweep.go, internal/service/profile.go (comment only), internal/service/profilecopy.go, internal/service/*_test.go pins, internal/demo/memquerier.go, internal/api/router.go, internal/api/handlers/people.go, internal/api/handlers/people_search.go, internal/api/handlers/ratelimit_gate.go, internal/api/handlers/*_e2e_test.go pins (including settings_people_e2e_test.go), internal/api/people_gate_test.go, internal/api/ratelimits_visibility_test.go, internal/testutil/people.go, web/templates/person.html.tmpl (the own state line block only), cmd/seedprofiles/main.go (the switch call and optIn field only), cmd/server/main.go, docs/docs.go, docs/swagger.json, docs/swagger.yaml</files>
  <behavior>
    - TestMigration00031 (internal/store/migrations_test.go), on a fresh `p9_jle_t1`:
      - Down to 30, then insert a private live account, a private deleted account and a follow ended with profile_off.
      - Up to 31: the live account is public with its time set; the deleted one stays false; an insert with only an email is public with its time set; a follow can end with unavailable; the old profile_off row is untouched.
      - Down to 30: the defaults are false and no default, an unavailable row reads profile_off, and the check refuses unavailable.
    - The 00020 test's pin "defaults = false and NULL" migrates to the latest version, so it is amended: after a full Up the defaults are true and set.
    - TestEveryAccountIsPublic (internal/service): an account made only with its username and Name, never opted in, is found by Profile and by Search for another viewer. It is still not found by a viewer it blocked, or after it is deleted.
    - TestSweepWritesUnavailable (internal/service): a followee whose username goes pending loses its followers with end_reason unavailable, never profile_off.
    - TestModeratorHasNoPublicProfile (internal/api/handlers e2e), with a router whose ModeratorEmails holds a test address:
      - An account with that email, a password and a clear username set by SQL gets 404 on GET /u/{username} for another signed in account.
      - It is absent from GET /api/people?q= (its username prefix).
      - It is absent from a Followers list where an old follow row names it.
      - Control: the same setup with no password, or with an address that is not listed, is found.
      - Control: a PeopleService built without the moderators option (a nil set) still finds an ordinary account that has a password. This proves the predicate is NULL safe.
      - No response body contains its email, and the person JSON has no `profile_public` or `state_line` key.
    - TestVisibilityRouteIsGone (replaces TestVisibilityBucketWiredEverywhere and the two visibility_*_e2e files): PATCH /api/me/visibility with a valid body, as a verified account, answers 404.
  </behavior>
  <action>
Write the behaviour tests first. Run them and see them fail: the migration file does not exist yet, the route still answers, and a never opted in account is not found. Then make them pass.

1. Migration `internal/store/migrations/00031_every_profile_is_public.sql`, exactly as in "The change" above: the backfill, the two defaults, and the end reason check widened with `unavailable`. The Down turns unavailable rows back into profile_off, restores the 00020 check list, and sets the defaults back to false and none. The header comment, in plain words, gives:
   - the owner decision of 2026-12-01;
   - why the column is kept;
   - that the Down leaves rows public on purpose.
   Goose runs it in a transaction; no CONCURRENTLY.

2. Queries, in `internal/store/queries/people.sql`:
   - Remove the two switch queries.
   - Add the NULL safe moderator predicate, `(a.password_hash IS NOT NULL AND a.email = ANY(sqlc.arg(moderator_emails)::text[])) IS NOT TRUE`, to GetPersonByUsername, SearchPublicPeople, FollowersPage, FollowingPage, CountNamedFollowers, CountNamedFollowing and PublicProfilePathsForViewer. Use the right table alias in each query.
   - Update the header comments of those queries and of FolloweeStanding: they say opted in or D-01 opt in, and should now say every live account is public (owner 2026-12-01).
   - Leave the `a.profile_public` filters where they are. They now mean a live account.
   - In `internal/store/queries/accounts.sql`, only fix the comments that describe the switch. The scrub keeps setting the column false.
   - Run `sqlc generate`, then `sqlc diff` (exit 0).

3. Services:
   - Remove the switch method from PeopleService, and the two switch methods from the PeopleQuerier interface and from `internal/demo/memquerier.go` if it has them.
   - Add the option `WithPeopleModerators(map[string]struct{})`. It stores a sorted `[]string` that every call of the queries in step 2 passes as ModeratorEmails. The SQL is NULL safe, so a service built without the option hides nobody.
   - RatingsService calls GetPersonByUsername too (ratings.go), so give it the same kind of option.
   - In `followend.go`, add the reason `FollowEndUnavailable = "unavailable"`. The comment says: the followee's username is waiting for its check, or the account can no longer be followed.
   - Keep the old profile_off constant only if something still reads it, with the comment "old rows only; nothing writes it since 2026-12-01". Otherwise remove it.
   - In `followsweep.go`, the not followable case ends follows with unavailable. Fix its doc comment: private is no longer a cause.
   - Following still needs the Reliable reporter tag. Do not touch the tag gate, tag_lost or RestoreTagLostFollows.
   - Leave `screenNameEdit`, `nameLandedOrRefuse`, `publicFace`, `reporter.go` and `ratings.sql` logic as they are. Only fix comments that say a profile can be off. That includes the comment at `internal/service/profile.go` line 116, which names the removed switch method.
   - In `profilecopy.go`, remove `ProfilePrivateStateLine` and `OwnStateLine`.
   - In `personprofile.go`, remove the `StateLine` and `ProfilePublic` fields of `PersonProfile` and the lines that fill them. Keep the logic at line 187 as it is: it reads the person row, not the profile view.
   - In `web/templates/person.html.tmpl`, remove the own state line block (the `{{if and .Profile.IsSelf .Profile.StateLine}}` paragraph). Leave any CSS for `#person-state-line` to Task 2.
   - In `cmd/seedprofiles/main.go`, remove only the switch call and the `optIn` field, so the build stays green. The rename and the read back change belong to Task 2.

4. API:
   - In `router.go`, remove the `/api/me/visibility` route and the Visibility bucket: the field, its default, the fill line and any env parsing of it.
   - In `ratelimit_gate.go`, remove its admit function.
   - In `handlers/people.go`, remove the handler and its two request and response types. Also remove the `state_line` and `profile_public` fields from the person response type, and their mapping.
   - Pass `deps.ModeratorEmails` into PeopleService (router.go peopleOpts) and into RatingsService, wherever it is built (router.go or cmd/server/main.go; read both).
   - In `handlers/people_search.go`, the swagger description drops "with a public profile".
   - Run `swag init -g internal/api/router.go -o docs` (the Makefile swag target).

5. Pins:
   - Run the suite on `p9_jle_t1`.
   - Every test that fails because it pinned the opt in or the switch is amended per the rules above. Known ones include:
     - TestProfileOptIn and TestProfileOptInRules;
     - the visibility_*_e2e files and ratelimits_visibility_test;
     - TestSettingsProfileSwitchSaves (settings_people_e2e_test.go). It fails here as soon as the route is gone, so it is replaced in this task by TestVisibilityRouteIsGone. Task 2 adds the Settings render check;
     - any test that pins the private state line or the profile_public JSON key;
     - people_gate_test's route list;
     - the switch calls in people_test, people_notify_test, publicname_fix_test and followpush_cleanup_test;
     - followsweep_test's profile_off expectation, which becomes unavailable;
     - the 00020 defaults pin.
   - `internal/testutil/people.go` keeps its helpers. Fix only its comment: an account is public by default now and the helper stamps it the same way.
  </action>
  <verify>
    <automated>(cd /Users/swathivallabhaneni/code/pinalert/.claude/worktrees/all-public && go build ./... && go vet ./... && sqlc diff && env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL="postgres://localhost:5432/p9_jle_t1?sslmode=disable" go test ./internal/store/... ./internal/service/... ./internal/api/... ./internal/demo/... -p 1 -count=1)</automated>
    <automated>Gates, each run from the worktree root:
      grep -c 'api/me/visibility' internal/api/router.go  [HEAD=1 EXPECT==0]
      grep -rn 'SetProfilePublic' --include='*.go' cmd internal | grep -v _test.go | grep -v 'internal/store/sqlc/' | wc -l  [HEAD=18 EXPECT==0]
      grep -rn 'FollowEndProfileOff' --include='*.go' internal cmd | grep -v _test.go | grep -v followend.go | wc -l  [HEAD=2 EXPECT==0]
      grep -rn 'AdmitVisibilityOn\|l.Visibility\|Visibility: BucketLimit' --include='*.go' internal/api | grep -v _test.go | wc -l  [HEAD=11 EXPECT==0]
      grep -c 'moderator_emails' internal/store/queries/people.sql  [HEAD=0 EXPECT>=7]
      grep -c 'IS NOT TRUE' internal/store/queries/people.sql  [HEAD=0 EXPECT>=7]
      grep -rn 'ProfilePrivateStateLine' --include='*.go' internal | grep -v _test.go | wc -l  [HEAD=4 EXPECT==0]
      grep -c 'json:"profile_public"' internal/api/handlers/people.go  [HEAD=3 EXPECT==0]
      ls internal/store/migrations/00031_every_profile_is_public.sql  [HEAD=missing EXPECT=exists]</automated>
  </verify>
  <done>The four new tests and TestMigration00031 pass. Every amended pin carries the Amended line. The build, vet and sqlc diff are clean. Swagger no longer lists the visibility route. All gates are at their EXPECT values. The task is committed path limited with subject "feat(quick-261201-jle): every live account is public, the switch route is gone, moderators stay hidden".</done>
</task>

<task type="auto" tdd="true">
  <name>Task 2: Screens and seed: no public or private option anywhere, and the seed's former private person is public</name>
  <files>web/templates/settings.html.tmpl, web/static/js/settings-people.js, internal/api/handlers/settings.go, internal/service/personprofile.go, web/templates/welcome.html.tmpl, web/templates/person.html.tmpl, web/templates/place_search.html.tmpl, web/static/js/person.js, web/static/js/people-list.js, web/static/js/map-tools.js, web/static/css/person.css, web/settings_rows_contract_test.go, web/welcome_contract_test.go, web/person_contract_test.go, internal/api/handlers/settings_people_e2e_test.go, internal/api/handlers/person_page_e2e_test.go, cmd/seedprofiles/main.go, cmd/seedprofiles/main_test.go</files>
  <behavior>
    - TestSettingsHasNoProfileSwitch, in web/settings_rows_contract_test.go:
      - settings.html.tmpl has no `settings-profile-switch`, no `name="profile_public"`, no `settings-profile-off` dialog and no `data-followers`;
      - the People and reports box starts with Muted reports;
      - settings-people.js sends no `profile_public`.
    - Settings e2e: the page renders for an account and carries no switch. Amend TestSettingsProfileSwitchSaves into this.
    - Welcome step 4 contract: the Name help line reads "Shown on your profile."
    - Person contract and e2e: the not found line reads "There is no profile with this username. The username may have changed."; your own page never shows a private line.
    - cmd/seedprofiles main_test: the former private person is found by another viewer, and the read back passes.
  </behavior>
  <action>
Amend the contract and e2e pins first so they fail against the current screens. Then change the screens.

1. Settings:
   - In `settings.html.tmpl`, remove the Public profile row with both its lines, and the turn off confirm box at body level with its comment.
   - Remove `data-followers` from `#settings-people-wrap`; keep `data-username` if the lists still read it.
   - The section intro line becomes "Reports and people you muted or blocked."
   - Update the row order comment: Muted reports, Muted people, Blocked people.
   - In `settings-people.js`, remove the switch half: the constants for the off message and the off question, the PATCH call, the confirm box wiring and the header comment lines about it. The Muted people and Blocked people list window code stays as it is.
   - Remove any CSS that only the removed row or box used. Check with grep before removing a selector. Shared `.place-switch` and `.logout-confirm` styles stay.
   - In `internal/api/handlers/settings.go`, remove the ProfilePublic and FollowersCount view fields and their reads, unless FollowersCount is read elsewhere on the page (grep the template).
   - In `personprofile.go`, remove `OwnProfileState.ProfilePublic` together with the settings.go read of it. The private state line itself was removed in Task 1.
   - Remove any `#person-state-line` or `.person-state-line` CSS in person.css that nothing uses any more (grep first).

2. Sign up step 4: in `welcome.html.tmpl`, the Name help becomes "Shown on your profile." Check that no first time step or profile edit step asks public or private (grep welcome.html.tmpl, person.html.tmpl and person.js for profile_public and Public profile). Remove any that does.

3. Person page:
   - The not found line becomes "There is no profile with this username. The username may have changed."
   - Fix the comments in `person.js` (the not found redraw), `people-list.js` (a muted person who went private), `place_search.html.tmpl`, `map-tools.js` and `person.css` that describe a private profile or a private line. Comments only, in plain words.

4. Seed, in `cmd/seedprofiles/main.go`:
   - The optIn field and the switch call were already removed in Task 1. Every seeded account is public by default.
   - Rename the seeded username `private.one` to `priya.nair` (Name Priya Nair). Update every reference to it: grep `private.one` in cmd, internal and docs; the known one outside the seed is internal/service/people_comment_block_test.go.
   - The read back now expects `people.Profile` for another viewer to succeed. The printed line says "/u/priya.nair  public profile, one live report".
   - Update the header comment list.
   - Amend cmd/seedprofiles/main_test.go to match, with the Amended line.
   - Run the seed only against a fresh `p9_jle_seed` database, the way its main_test or README says, then drop it.
  </action>
  <verify>
    <automated>(cd /Users/swathivallabhaneni/code/pinalert/.claude/worktrees/all-public && go build ./... && go vet ./... && env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL="postgres://localhost:5432/p9_jle_t2?sslmode=disable" go test ./web/... ./cmd/seedprofiles/... ./internal/api/handlers/... -p 1 -count=1)</automated>
    <automated>Gates, each run from the worktree root:
      grep -c 'settings-profile-switch' web/templates/settings.html.tmpl  [HEAD=2 EXPECT==0]
      grep -c 'profile_public' web/static/js/settings-people.js  [HEAD=2 EXPECT==0]
      grep -c 'Shown only if your profile is public' web/templates/welcome.html.tmpl  [HEAD=1 EXPECT==0]
      grep -c 'made private' web/templates/person.html.tmpl  [HEAD=1 EXPECT==0]
      grep -rn 'private\.one' --include='*.go' cmd internal | wc -l  [HEAD=7 EXPECT==0]</automated>
  </verify>
  <done>Settings shows Muted reports, Muted people and Blocked people only, and its script sends no profile switch. Sign up and the person page never mention a private profile. The seed runs on a fresh database and its read back passes. The pins are amended. The task is committed path limited with subject "feat(quick-261201-jle): settings and sign up have no public or private option, the seed person is public".</done>
</task>

<task type="auto">
  <name>Task 3: Policy, terms version, docs and the final gate</name>
  <files>web/templates/legal_body.html.tmpl, internal/api/handlers/legal.go, internal/service/profile.go, internal/api/handlers/legal_e2e_test.go, web/review71_templates_fix_contract_test.go, docs/TRUST-MODEL.md, docs/MODERATION.md, docs/PUSH.md, README.md, .planning/phases/09-followable-reporter-profiles/09-CONTEXT.md</files>
  <action>
1. Policy, in `legal_body.html.tmpl`. Amend the Policy pins in legal_e2e_test.go and review71_templates_fix_contract_test.go first, with the Amended line, then change the text. Use few plain words.
   - Lines 113 and 117 become "When you set or change your name, it is checked by the same service." and "When you set or change your name, it is checked the same way." Keep the rest of each paragraph.
   - Line 134 becomes "Every profile is public. It shows your name, username, home area, stars, finished reports, followers and following, and anyone signed in can find you in search. Your reports from the last 30 days show on your profile." The last sentence moves here from Settings (owner, quick 261123-p5w).
   - Line 141: drop the sentence "While your profile is off, ratings can only lower your stars."
   - Line 155: "...is also shown on your profile."
   - Line 167:
     - the reason list becomes "(unfollowed, removed, blocked, could not be followed, or tag lost)";
     - "Follows are public on a profile that is switched on." becomes "Follows are public.";
     - keep "Blocks, mutes and ended follows are private."

2. Terms, per the D-27 rule:
   - In `internal/api/handlers/legal.go`, `policyLastUpdated = "1 December 2026"`.
   - In `internal/service/profile.go`, `CurrentTermsVersion = "2026-12-01"`.
   - Add a dated line to each comment: "Moved 2026-12-01 (owner, quick 261201-jle): every profile is public, so every account agrees once more."
   - TestTermsVersionFollowsPolicyDate must pass. Amend any test that pins the literal old version.

3. Docs:
   - `docs/TRUST-MODEL.md`:
     - the "Opt in." paragraph of Reporter profiles gets an "Amended 2026-12-01 (owner, quick 261201-jle)" lead saying every profile is public, there is no switch, and a listed moderator has no public profile;
     - the private min rule paragraph gets a dated note that it now applies only to a deleted account;
     - fix the lines that call profiles opt in (around 403, 742, 837, 922 and 936) with dated notes, without rewriting history.
   - `docs/MODERATION.md` around line 789: Names are screened at sign up and on every edit.
   - `docs/PUSH.md` step 7: drop "has Public profile on".
   - README: grep for profile, opt in and private. Change only a line that describes opt in profiles; if none, leave it.
   - `.planning/phases/09-followable-reporter-profiles/09-CONTEXT.md`: under D-01, add one dated line. "Amended 2026-12-01 (owner, quick 261201-jle): profiles are public only, with no switch; a listed moderator has no public profile; following still needs the Reliable reporter tag."

4. Final gate, on a fresh `p9_jle_gate`:
   - Run `go build ./...`, `go vet ./...`, `sqlc diff`, and `swag init -g internal/api/router.go -o docs` followed by `git diff --exit-code docs/docs.go docs/swagger.json docs/swagger.yaml`, which proves Task 1's regeneration is current.
   - Then run the full suite, `go test ./... -p 1 -count=1`.
   - Drop every `p9_jle_*` database you made.
   - Commit path limited with subject "docs(quick-261201-jle): the Policy says every profile is public, terms move to 2026-12-01".
  </action>
  <verify>
    <automated>(cd /Users/swathivallabhaneni/code/pinalert/.claude/worktrees/all-public && go build ./... && go vet ./... && sqlc diff && env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL="postgres://localhost:5432/p9_jle_gate?sslmode=disable" go test ./... -p 1 -count=1)</automated>
    <automated>Gates, each run from the worktree root:
      grep -c 'Public profile' web/templates/legal_body.html.tmpl  [HEAD=4 EXPECT==0]
      grep -c '1 December 2026' internal/api/handlers/legal.go  [HEAD=0 EXPECT>=1]
      grep -c '"2026-12-01"' internal/service/profile.go  [HEAD=0 EXPECT==1]
      grep -c '261201-jle' .planning/phases/09-followable-reporter-profiles/09-CONTEXT.md  [HEAD=0 EXPECT>=1]</automated>
  </verify>
  <done>The Policy describes public only profiles in few words. The date and the terms version moved together. The docs and 09-CONTEXT carry dated lines. The full suite is green on a fresh p9_jle_gate. The scratch databases are dropped. Three commits exist on the branch, none touching STATE.md, ROADMAP.md or REQUIREMENTS.md.</done>
</task>

</tasks>

<threat_model>
## Trust Boundaries

| Boundary | Description |
|----------|-------------|
| other reader to /u/{username}, /api/people, lists | names, usernames and counts of other people cross here |
| server environment to SQL | MODERATOR_EMAILS reaches queries as an argument |
| Policy to account | a changed Policy must be agreed again before use |

## STRIDE Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation Plan |
|-----------|----------|-----------|----------|-------------|-----------------|
| T-jle-01 | Information disclosure | moderator username on profile, search, lists, report paths | high | mitigate | one NULL safe predicate (IS NOT TRUE) mirroring service.IsModerator on the seven queries; TestModeratorHasNoPublicProfile with a not listed, a no password and a nil option control |
| T-jle-02 | Information disclosure | Names typed while a profile was off were never screened, and the 00031 backfill makes them public | medium | accept (owner call) | SQL cannot run the word check. Every new or edited Name is screened from now on, because the column is true. Before deploy day only local made up accounts exist. If a live database with real accounts exists before this ships, the orchestrator raises it with the owner first. |
| T-jle-03 | Elevation | an old client sends PATCH /api/me/visibility to go private | low | mitigate | route removed; TestVisibilityRouteIsGone answers 404 |
| T-jle-04 | Information disclosure | email leaking through the moderator filter | medium | mitigate | the email is only a query argument, never selected; the e2e test asserts no body carries it |
| T-jle-05 | Repudiation | Policy changed without consent | medium | mitigate | CurrentTermsVersion moves with policyLastUpdated; TestTermsVersionFollowsPolicyDate |
| T-jle-SC | Tampering | package installs | low | accept | no new packages; sqlc and swag are already installed tools |
</threat_model>

<verification>
- `go build ./...`, `go vet ./...` and `sqlc diff` are clean. Swagger regenerated output is committed.
- The full suite is green on a fresh `p9_jle_gate` database. TestMigration00031 covers Up and Down.
- Every grep gate in the three tasks is at its EXPECT value.
- No `p9_jle_*` database remains. Nothing outside the worktree changed.
</verification>

<success_criteria>
- Every live account with a clear username has a public profile, found in search, followable when Reliable.
- No setting, route, script or text offers public or private.
- A listed moderator has no public face.
- The Policy and the terms version moved together to 2026-12-01.
- The seed and docs match.
</success_criteria>

<output>
Create `.planning/quick/261201-jle-every-profile-is-public-the-public-or-pr/261201-jle-SUMMARY.md` when done. State the column choice and T-jle-02 for the owner.
</output>
