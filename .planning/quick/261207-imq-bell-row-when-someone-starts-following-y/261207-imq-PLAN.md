---
quick_id: 261207-imq
slug: bell-row-when-someone-starts-following-y
date: 2026-12-07
type: quick
phase: quick-261207-imq
plan: 01
wave: 1
depends_on: []
autonomous: true
requirements: [QUICK-261207-IMQ]
files_modified:
  - internal/store/migrations/00032_add_new_follower_updates.sql
  - internal/store/queries/people.sql
  - internal/store/queries/updates.sql
  - internal/store/queries/accounts.sql
  - internal/store/sqlc/models.go
  - internal/store/sqlc/people.sql.go
  - internal/store/sqlc/updates.sql.go
  - internal/store/sqlc/accounts.sql.go
  - internal/store/updates_new_follower_test.go
  - internal/service/updates.go
  - internal/service/updatescopy.go
  - internal/service/updatesservice.go
  - internal/service/publicface.go
  - internal/service/updates_test.go
  - internal/service/updates_new_follower_test.go
  - internal/api/handlers/updates.go
  - internal/api/handlers/activity.go
  - internal/api/handlers/updates_new_follower_test.go
  - internal/api/handlers/swagger_test.go
  - internal/api/handlers/legal_e2e_test.go
  - web/static/js/updates.js
  - web/updates_test.mjs
  - web/updates_contract_test.go
  - web/templates/legal_body.html.tmpl
  - docs/swagger.json
  - docs/swagger.yaml
  - docs/docs.go
  - docs/PUSH.md
  - .planning/phases/09-followable-reporter-profiles/09-CONTEXT.md

estimate:
  tokens: 150000
  raw_tokens: 150000
  tasks: 3
  confidence: low

must_haves:
  truths:
    - "When account A follows account B, B's bell gets exactly one unread row whose line is A's public username followed by the locked words started following you, with no trailing period (for example: testingg started following you); it counts toward the red number like any row"
    - "Tapping that row opens A's profile at /u/{username}, from the bell dropdown and from the My activity Updates part; the row carries no report id, category, severity, area or trust line"
    - "The row never creates a push_outbox row and never reaches a phone, whatever B's device switch, home area or subscriptions say"
    - "One row per follower per followed person for the 7 day bell window: a repeat follow, or a re follow after an unfollow (read or unread), never adds a second row and never raises it again"
    - "The row is gone from the list AND from the unread count the moment any of these holds: A unfollowed, B removed A or all followers, either blocked the other, B muted A, A deleted the account, A's username is not clear, or A is a listed moderator; the unread count always equals the visible unread rows"
    - "Follower rows never roll into the and N more row and never count toward the hourly report change ceiling, so a burst of new followers cannot push report changes into the rollup"
    - "Migration 00032 applies and rolls back cleanly on a database that holds follower rows; the Policy follow bullet says the bell tells you, never your phone, and the terms version and Policy date stay 2026-12-02 and 2 December 2026"
  artifacts:
    - path: internal/store/migrations/00032_add_new_follower_updates.sql
      provides: "updates.actor_id, kind new_follower, the three arm updates_more_shape, uq_updates_new_follower, idx_updates_actor, and a Down that deletes the new rows first"
    - path: internal/store/queries/people.sql
      provides: "FollowAccount as one statement that writes the follow and, only when a follow row was written, the one new_follower row (:one, returns the count of follows written)"
    - path: internal/store/queries/updates.sql
      provides: "UpdatesForAccount, CountUpdatesForAccount and UnreadUpdateCount each carrying the shared follower row rule word for word; UpdatesForAccount returns actor_id and actor_username; both ceiling lists exclude new_follower"
    - path: internal/service/updatesservice.go
      provides: "UpdateItem.ProfilePath and the List branch for UpdateNewFollower"
    - path: internal/service/publicface.go
      provides: "PublicFaceQueries wrappers that fill moderator_emails on the three bell reads"
    - path: web/static/js/updates.js
      provides: "rowHref returns profile_path for a new_follower row only when it matches PROFILE_PATH"
  key_links:
    - from: internal/service/people.go
      to: internal/store/queries/people.sql
      via: "PeopleService.Follow calls FollowAccount; the bell row is written inside that same statement, so a follow without its row (or a row without its follow) cannot exist"
    - from: internal/service/updatesservice.go
      to: internal/store/queries/updates.sql
      via: "List reads UpdatesForAccount (rows plus actor_username), UnreadUpdateCount and CountUpdatesForAccount; all three apply the same follower row rule, so the red number matches the drawn rows"
    - from: internal/service/publicface.go
      to: internal/store/queries/updates.sql
      via: "the three wrappers set ModeratorEmails, because the embedded *sqlcgen.Queries would otherwise pass a nil list that hides nobody"
    - from: internal/api/handlers/updates.go
      to: web/static/js/updates.js
      via: "UpdateWire.profile_path (omitempty) is the only address a new_follower row opens; updates.js checks it against PROFILE_PATH before setting href"
    - from: internal/api/handlers/activity.go
      to: web/templates/profile.html.tmpl
      via: "fillUpdatesPart sets Href from item.ProfilePath for a new_follower row; the template is unchanged"
---

# Quick 261207-imq: a bell row when someone starts following you, bell only

<objective>
Owner decision, 2026-12-07, during a hands on check: the owner followed someone and asked "why didnt i
see someone followed you in the notifications bell". Told no such row exists, the owner said "yes add
it, bell only". Wording locked by the owner the same day: the row reads `<username> started following
you`, the follower's public username exactly, for example `testingg started following you`. No name,
no variant, no trailing period (the comment rows "New comment on your report" have none either; the
screen reader label gets its period from the existing sentence() helper, which is fine).

Purpose: following is public (Phase 9 D-03), so telling the followed person is the Instagram behaviour
the owner asked for in D-06, kept calm: few rows, never piled up, never on a phone.

Output: a new update kind `new_follower` stored with the follower's account id, written in the same
statement as the follow, shown only while it is still true, opening the follower's profile, never
pushed; Policy line, PUSH.md line, 09-CONTEXT amendment, Swagger regenerated.
</objective>

<design_calls>
The owner delegated small design calls. Each one below is decided; the executor builds exactly this.

1. Storage. A bell row today needs a report (CHECK `updates_more_shape`). Migration 00032 adds
   `updates.actor_id BIGINT REFERENCES accounts(id)` (nullable), adds `new_follower` to
   `updates_kind_valid` (the list copied from 00029, the newest migration that changed it, as the 00023
   comment instructs, with `new_follower` appended), and replaces `updates_more_shape` with three arms
   (below). Accounts are never hard deleted (no `DELETE FROM accounts` exists in any query), so the
   foreign key is safe.

2. Written once, in the follow's own statement. `FollowAccount` becomes a data modifying CTE: the
   follow insert (unchanged, plus `RETURNING follower_id, followee_id`), then an insert of the bell row
   for every follow row actually written (`ON CONFLICT (account_id, actor_id) WHERE kind =
   'new_follower' DO NOTHING`), then `SELECT COUNT(*)::bigint` of the follow rows written. Annotation
   `:one`, so the generated Go signature stays `(int64, error)` and `PeopleService.Follow`'s
   `rows == 0` meaning (already following, or refused) is untouched. Chosen over a second call in Go so
   a follow and its row can never disagree.

3. No piling up (owner rule: notes stay few, never pile up). Unique index on (account_id, actor_id)
   for kind new_follower, read or unread, with DO NOTHING: one row per follower per followed person
   for as long as the row lives (the 7 day bell window, pruned by the existing PruneUpdates). A re
   follow never raises it again, read or unread. This is calmer than the owner's minimum ("at most one
   unread row per pair") and stops follow and unfollow toggling from pinging someone. Unfollow then re
   follow, or mute then unmute, simply brings the same row back.

4. A burst of new followers stays one row each. They do NOT roll into the `more` row: its words are
   about report changes ("And N more changes") and it has no tap target. They also do NOT count toward
   the hourly report change ceiling (UpdatesHourlyCeiling, 03.2 D-16): `new_follower` joins the two
   `kind NOT IN (...)` lists in AdvanceCursorAndInsertUpdate and MarkFadingAndInsertUpdate, exactly as
   the comment rows did in Phase 8, so a burst cannot push emergency changes into the rollup. Their
   only cap is the one row per pair index; the bell already shows the newest 10 and caps the number at 99.

5. Truthfulness by one read rule, not by delete hooks. The row stays stored, and all three bell reads
   (UpdatesForAccount, CountUpdatesForAccount, UnreadUpdateCount) show a `new_follower` row only while
   the shared rule below holds. So the row and its red count vanish at once on Unfollow, Remove
   follower, Remove all followers, a block either way, B muting A (mute stops every note from that
   person, D-12), A deleting the account, A's username leaving the clear screen, or A being a listed
   moderator; and they come back if the follow comes back. No end path needs a hook, and future end
   paths are covered for free. Accepted edge: opening the bell marks every row up to the newest shown
   id read, hidden ones included, so a row that was hidden while the bell was opened comes back read.
   That is quiet by design.

6. Moderators. A listed moderator can still follow people, and naming one would break the Policy
   ("moderators ... appear only as a number, never by name") and publicface.go. The shared rule carries
   the moderator_emails argument, and PublicFaceQueries gains three wrappers that fill it on the three
   bell reads. The embedded `*sqlcgen.Queries` would otherwise compile and pass a nil list that hides
   nobody, so the moderator test MUST build its UpdatesService over `HideModerators(...)`
   (`internal/service/followsweep_moderator_test.go` is the model; the push rig's `r.q` is the plain
   `sqlcgen.New(pool)` and cannot prove this case).

7. Account deletion tidy. `DeleteAccountUpdates` (accounts.sql) also deletes rows whose `actor_id` is
   the deleted account, so the deleted person's id leaves every other bell at once (the read rule
   already hides them; this removes the stored link too). Same signature, one WHERE change.

8. Never pushed. Every push enqueue query names a closed kind list (push.sql: reliable_nearby,
   followed_posted, and the six change kinds) and `push_outbox_kind_valid` refuses any other kind, so
   no code change is needed in the push path; a database test after a dispatcher SweepOnce proves it.
   `new_follower` is not an event kind, not in UpdateEventKinds, not in PushOnlyUpdateKinds, and is
   never passed to MayNotifyAboutReport.

9. Name source. UpdatesForAccount returns the follower's username itself (LEFT JOIN accounts), so the
   list and the count are decided by one statement's rule and a second read cannot disagree mid request.
   The profile path is built as `"/u/" + username`, as feed.go does for reporter_profile_path.

10. Policy. The Policy's follow bullet gains one sentence: `When someone starts following you, Pinalert
    tells you in the bell, never on your phone.` appended after the existing bullet text, so the pinned
    substring `Anyone signed in can follow you, unless one of you blocked the other.` stays intact. No
    terms version bump and no Policy date move: it is a new bell row about an action that is already
    public, nothing new is collected, and quick 261127-qub (commit 6d050b2f) set the precedent of adding
    a bell only Policy sentence with both unchanged. The Policy has no list of what a bell row stores,
    so no stored data line becomes false.
</design_calls>

<shared_rule>
The follower row rule. Copy it word for word into UpdatesForAccount, CountUpdatesForAccount and
UnreadUpdateCount, each of which must read `FROM updates u` with every column qualified by `u.`:

```sql
AND (u.kind <> 'new_follower' OR EXISTS (
    SELECT 1
    FROM account_follows f
    JOIN accounts fa ON fa.id = f.follower_id
    WHERE f.follower_id = u.actor_id
      AND f.followee_id = u.account_id
      AND f.ended_at IS NULL
      AND fa.profile_public
      AND fa.deleted_at IS NULL
      AND fa.username IS NOT NULL
      AND fa.username_screen = 'clear'
      AND (fa.password_hash IS NOT NULL AND fa.email = ANY(sqlc.arg(moderator_emails)::text[])) IS NOT TRUE
      AND NOT EXISTS (
          SELECT 1 FROM person_blocks b
          WHERE (b.blocker_id = u.account_id AND b.blocked_id = u.actor_id)
             OR (b.blocker_id = u.actor_id AND b.blocked_id = u.account_id))
      AND NOT EXISTS (
          SELECT 1 FROM person_mutes m
          WHERE m.muter_id = u.account_id AND m.muted_id = u.actor_id)))
```

The new `updates_more_shape` (00032 Up), three arms:

```sql
(kind = 'more' AND report_id IS NULL AND actor_id IS NULL AND bucket_start IS NOT NULL AND more_count >= 1)
OR
(kind = 'new_follower' AND report_id IS NULL AND actor_id IS NOT NULL AND bucket_start IS NULL AND more_count = 0)
OR
(kind NOT IN ('more', 'new_follower') AND report_id IS NOT NULL AND actor_id IS NULL AND bucket_start IS NULL AND more_count = 0)
```

The 00032 Down restores `updates_more_shape` exactly as 00009 wrote it and `updates_kind_valid` exactly
as 00029 wrote it. Down order: delete the `new_follower` rows, drop `idx_updates_actor` and
`uq_updates_new_follower`, restore both old constraints, then drop the column. No CONCURRENTLY anywhere
(goose runs each file in a transaction; TestMigration00009 and TestMigrationsUpDown run every Down on a
database that may hold the new rows, so the DELETE must come first).
</shared_rule>

<repo_rules>
Copied from the orchestrator and the owner's standing rules. Every one is binding on the executor.

- No Python anywhere (scripts, one liners, suggestions). Use Go, shell tools or the Edit tool.
- No images in the repo. Never save screenshots.
- No long dashes (the em dash and the en dash characters) in any new prose, comment, doc, test string or
  UI text. Use commas, colons or parentheses.
- UI text in few plain words. The only new UI words are the locked row line and nothing else.
- Commits are path limited: `git add -- <paths>` then `git commit -m "..." -- <paths>`. Never
  `git add -A`, never `git add .`. Check `git status --short` first: another session may share the
  repo, so commit only this task's paths.
- Every commit message ends with exactly this trailer line:
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`
- Do not edit `.planning/STATE.md`, `.planning/ROADMAP.md` or `.planning/REQUIREMENTS.md`. Never push.
- No server on ports 8080, 8090 or 8784. This task needs no server at all.
- Database tests run ONLY against a fresh database this executor creates: `p11_imq_exec`. Refuse if it
  already exists. Never point DATABASE_URL at `pinalert_test`, `p9_owner_uat2`, the live Supabase
  database or any database this executor did not create. Drop it when the run ends.
- Any existing test that must change gets a one line dated amendment comment naming quick 261207-imq,
  for example `// Amended 2026-12-07 (quick 261207-imq): new_follower appended, 19 kinds.`
- After `swag init`, the generated `docs/docs.go` must keep `package docs` (commit da658570 fixed a
  regeneration that renamed it; check and restore by hand if needed).
</repo_rules>

<execution_context>
@~/.claude/gsd-core/workflows/execute-plan.md
@~/.claude/gsd-core/templates/summary.md
</execution_context>

<context>
@.claude/CLAUDE.md
@.planning/phases/09-followable-reporter-profiles/09-CONTEXT.md
@docs/PUSH.md
@internal/store/migrations/00029_add_moderator_messages.sql
@internal/store/migrations/00009_add_updates_and_alerts.sql
@internal/store/queries/people.sql
@internal/store/queries/updates.sql
@internal/service/updates.go
@internal/service/updatesservice.go
@internal/service/publicface.go
@web/static/js/updates.js
</context>

<tasks>

<task type="tracer">
  <name>Task 1: End to end, one follow makes one bell row that names the follower and opens their profile</name>
  <files>internal/store/migrations/00032_add_new_follower_updates.sql, internal/store/queries/people.sql, internal/store/queries/updates.sql, internal/store/sqlc/models.go, internal/store/sqlc/people.sql.go, internal/store/sqlc/updates.sql.go, internal/store/updates_new_follower_test.go, internal/service/updates.go, internal/service/updatescopy.go, internal/service/updatesservice.go, internal/service/updates_test.go, internal/service/updates_new_follower_test.go, internal/api/handlers/updates.go, internal/api/handlers/updates_new_follower_test.go, web/static/js/updates.js, web/updates_test.mjs, web/updates_contract_test.go</files>
  <read_first>
    - internal/store/migrations/00029_add_moderator_messages.sql (the kind list to copy, and the migration comment style)
    - internal/store/migrations/00009_add_updates_and_alerts.sql (the original updates_more_shape for the Down)
    - internal/store/queries/people.sql (FollowAccount) and internal/store/queries/updates.sql (InsertReliableAlert for the CTE plus ON CONFLICT predicate style; UpdatesForAccount, CountUpdatesForAccount, UnreadUpdateCount)
    - internal/service/updatesservice.go List (the UpdateMore branch, then the row.ReportID == nil branch) and the UpdateItem doc
    - internal/service/updatescopy.go FollowedPostedLine; internal/service/feed.go line 139 (how a profile path is built)
    - internal/api/handlers/updates.go UpdateWire, updateWire, updateRowLabel; internal/api/handlers/updates_e2e_test.go (how an e2e bell test is wired)
    - web/static/js/updates.js boxId, rowHref, buildRow; web/static/js/trust.js line 50 (PROFILE_PATH); web/updates_test.mjs (the sandbox harness and the row tests around line 481 and 542); web/updates_contract_test.go TestUpdatesScriptContract
    - internal/service/updatesfollow_test.go newFollowRig and internal/service/people_test.go newPeople (how tests seed people and follow)
  </read_first>
  <action>
Build the thinnest complete path, per the owner decision of 2026-12-07 and design calls 1, 2, 3, 5, 9.

Schema. Create internal/store/migrations/00032_add_new_follower_updates.sql with goose Up and Down markers
and a plain comment header naming quick 261207-imq and the owner's words ("yes add it, bell only"). Up: add
`actor_id BIGINT REFERENCES accounts(id)` to updates; drop and re add `updates_kind_valid` with the 00029
list plus `new_follower` appended last; drop and re add `updates_more_shape` as the three arms in
shared_rule; create unique index `uq_updates_new_follower` on updates (account_id, actor_id) where kind =
'new_follower'; create index `idx_updates_actor` on updates (actor_id) where actor_id IS NOT NULL. Down in
the order shared_rule gives. Say in the header comment that this row is the one kind that holds an account
id instead of a report id, and why (the person is the news).

Write path. Rewrite FollowAccount in internal/store/queries/people.sql as `:one` per design call 2: CTE
`ins` is today's insert unchanged plus `RETURNING follower_id, followee_id`; CTE `bell` inserts into
updates (account_id, actor_id, kind, created_at) the followee, the follower, 'new_follower' and
sqlc.arg(now) for each `ins` row, with `ON CONFLICT (account_id, actor_id) WHERE kind = 'new_follower' DO
NOTHING` (the index predicate word for word); the statement ends `SELECT COUNT(*)::bigint FROM ins`.
Extend its comment: the bell row is written in the same statement, once per pair (design call 3).
PeopleService.Follow needs no change; confirm the generated signature is still (int64, error).

Read path. Rewrite UpdatesForAccount, CountUpdatesForAccount and UnreadUpdateCount over `FROM updates u`
with qualified columns, each carrying the shared_rule predicate word for word. UpdatesForAccount also
selects `u.actor_id` and `actor.username AS actor_username` through `LEFT JOIN accounts actor ON actor.id =
u.actor_id`; if sqlc does not make ActorUsername a *string, use COALESCE to an empty string instead so a
NULL can never fail the scan. Run `sqlc generate`. The three Params structs gain ModeratorEmails; leave it
unset in List for now (Task 2 adds the wrappers that fill it, with the test that proves them).

Service. In internal/service/updates.go add `UpdateNewFollower UpdateKind = "new_follower"` in its own
documented const block (bell only, never an event, never pushed, holds the follower's account id and no
report), append it LAST to UpdateKinds, and update the count words in the UpdateKinds and Valid comments
to nineteen. In internal/service/updatescopy.go add `NewFollowerLine(username string) string` returning the
username, a space and `started following you`, no period, with a comment quoting the owner's locked
wording. In internal/service/updatesservice.go add `ProfilePath string` to UpdateItem (documented: set only
on a new_follower row, "/u/" plus the follower's username; amend the type doc and the List doc line that
says rows hold a kind and a report id only, with a dated note). In List, right after the UpdateMore branch
and before the `row.ReportID == nil` branch, handle UpdateNewFollower: when actor_username is empty skip the
row (the SQL rule makes this unreachable), else Available true, Event NewFollowerLine(name), ProfilePath
"/u/" + name, nothing else set, append, continue.

API. In internal/api/handlers/updates.go add `ProfilePath string` with json tag `profile_path,omitempty`,
example `/u/testingg`, and a doc comment (set only on a new_follower row, the follower's profile; the row
opens it instead of a report); append `new_follower` to the Kind enums tag; map it in updateWire.
updateRowLabel needs no change (it reads "New. testingg started following you. 5 minutes ago").

Bell script. In web/static/js/updates.js add `PROFILE_PATH`, the same regular expression trust.js line 50
uses, and `KIND_NEW_FOLLOWER = 'new_follower'`. In rowHref, after the boxId check and before the report id
check, return `u.profile_path` for a new_follower row only when `u.available === true` and
`PROFILE_PATH.test(u.profile_path)` holds, else the empty string, and never fall through to the report id
for that kind. Everything else in buildRow already works (event as text, no type line, the new mark via
isLinkRow). Words stay textContent only.

Tests (write them first, see them fail, then build):
- internal/store/updates_new_follower_test.go: `TestFollowAccountWritesOneNewFollowerRow` (new follow
  returns 1 and writes one row with actor_id = follower; a repeat returns 0; EndFollowPair then
  FollowAccount returns 1; the pair keeps exactly one row with the same id throughout, read or unread) and
  `TestNewFollowerRowShape` (SQLSTATE 23514 for a new_follower row with no actor, one with a report, and a
  hidden row with an actor; SQLSTATE 23505 for a second row for one pair).
- internal/service/updates_new_follower_test.go (package service): `TestNewFollowerBellRow`: A
  (username testingg) follows B through PeopleService.Follow; B's List has exactly one item, Kind
  UpdateNewFollower, Event exactly `testingg started following you`, ProfilePath `/u/testingg`, ReportID
  nil, Category, Trust and Area empty, Available and Unread true, and page.Unread == 1. Also a pure
  `TestNewFollowerLineIsTheLockedWording` pinning NewFollowerLine("testingg") exactly and that it holds no
  dash rune and no trailing period.
- internal/service/updates_test.go TestUpdateKindsClosed: 18 becomes 19 with a one line dated amendment.
- internal/api/handlers/updates_new_follower_test.go: an e2e test modelled on updates_e2e_test.go that
  GETs /api/updates for B after A follows and finds kind `new_follower`, event `testingg started following
  you`, profile_path `/u/testingg`, no report_id key, and a label starting `New. testingg started following
  you.`
- web/updates_test.mjs: a new_follower row with profile_path `/u/testingg` draws an anchor whose href is
  `/u/testingg`, whose event text is the locked line, carries the new mark when unread and takes the first
  focus; rows with profile_path `/u/../x`, `https://example.com/u/abc`, `javascript:alert(1)`, a missing
  profile_path, or available false draw a plain row with no href; a new_follower row carrying a report_id
  still never links to `/?report=`.
- web/updates_contract_test.go TestUpdatesScriptContract: keep the `'/?report='` and ID_PATTERN check and
  add, with a dated note, that the code holds `PROFILE_PATH` (a row address is a checked id or a checked
  profile path, nothing else).

Commit (path limited, trailer as in repo_rules): `feat(quick-261207-imq): a bell row when someone starts following you`.
  </action>
  <verify>
    <automated>psql -lqt | cut -d'|' -f1 | grep -qw p11_imq_exec && { echo "p11_imq_exec exists, refusing"; exit 1; }; createdb p11_imq_exec && sqlc generate && go build ./... && go vet ./internal/... ./web/ && env -i PATH="$PATH" HOME="$HOME" DATABASE_URL='postgres://localhost:5432/p11_imq_exec?sslmode=disable' go test ./internal/store/ ./internal/service/ ./internal/api/handlers/ -p 1 -count=1 -timeout 20m -run 'NewFollower|FollowAccount|UpdateKindsClosed|Migration' ; rc=$?; dropdb p11_imq_exec; [ $rc -eq 0 ] && env -u DATABASE_URL go test ./internal/service/ ./internal/api/handlers/ ./web/ -count=1 && node --test web/*.mjs && test "$(grep -c 'started following you' internal/service/updatescopy.go)" -ge 1 && test "$(grep -c 'm.muter_id = u.account_id AND m.muted_id = u.actor_id' internal/store/queries/updates.sql)" -ge 3 && test "$(grep -c 'PROFILE_PATH' web/static/js/updates.js)" -ge 2</automated>
    Gate baselines: grep started following you in updatescopy.go [HEAD=0 EXPECT>=1]; the mute line of the shared rule in updates.sql [HEAD=0 EXPECT>=3, one per bell read; read the three hits with grep -n to confirm they sit in UpdatesForAccount, CountUpdatesForAccount and UnreadUpdateCount]; PROFILE_PATH in updates.js [HEAD=0 EXPECT>=2].
  </verify>
  <done>A follow through PeopleService.Follow writes exactly one new_follower row in the same statement; GET /api/updates for the followed person returns it with event `testingg started following you` and profile_path `/u/testingg`; the bell script links it to that path only after the PROFILE_PATH check; migration 00032 Up and Down pass the migration tests; the kind count pin reads 19; committed.</done>
</task>

<task type="auto" tdd="true">
  <name>Task 2: The row stays true, calm and off the phone (every removal case, moderators, ceiling, push, My activity link)</name>
  <files>internal/service/publicface.go, internal/store/queries/accounts.sql, internal/store/queries/updates.sql, internal/store/sqlc/accounts.sql.go, internal/store/sqlc/updates.sql.go, internal/store/updates_new_follower_test.go, internal/service/updates_new_follower_test.go, internal/api/handlers/activity.go, internal/api/handlers/updates_new_follower_test.go</files>
  <read_first>
    - internal/service/publicface.go (the wrapper pattern and the interface assertions at the end)
    - internal/service/followsweep_moderator_test.go (how a listed moderator is seeded and HideModerators is used)
    - internal/service/followpush_test.go newFollowPushRig, device, and internal/service/pushdispatch.go SweepOnce
    - internal/service/accountdelete_test.go (how the real account delete is driven in a test)
    - internal/service/people.go Unfollow, RemoveFollower, RemoveAllFollowers, Block; internal/service/people_mute.go Mute and Unmute
    - internal/store/updates_test.go TestUpdatesCeilingRollsUp (the ceiling test to mirror)
    - internal/api/handlers/activity.go fillUpdatesPart and updatesHubSummary
  </read_first>
  <behavior>
    - Each of these hides the row from B's List AND makes page.Unread equal the number of unread rows List returns (zero here): A unfollows; B removes A; B removes all followers; A blocks B; B blocks A; B mutes A; A deletes the account (and afterwards no updates row has actor_id = A); A's username_screen is set to pending.
    - A listed moderator (password set, email in the list) who follows B: B's List over HideModerators shows no row and Unread is 0; the same data over a plain querier would show it (the test asserts the wrapper is what hides it).
    - Unfollow then re follow, and mute then unmute, show the same row again (same id); after B read it, unfollow and re follow leave Unread at 0 and still one row for the pair.
    - With UpdatesHourlyCeiling new follower rows already in the hour, AdvanceCursorAndInsertUpdate still writes a normal row, not a `more` row, and no follower row is ever a `more` row.
    - With B holding a live push subscription and alerts on that device, after A follows B, B's Refresh and List, and one dispatcher SweepOnce, push_outbox holds zero rows for B (and zero rows in total for this test's accounts).
    - fillUpdatesPart turns a new_follower item into a row whose Href is `/u/testingg`, and the hub summary is the event line itself.
  </behavior>
  <action>
Per design calls 4, 5, 6, 7 and 8, and D-12 of Phase 9 (mute stops every note from that person).

Write the behavior tests first and watch the moderator, ceiling and delete cases fail:
- internal/service/updates_new_follower_test.go (package service): `TestNewFollowerRowGoesAwayWhenItStopsBeingTrue`
  with one subtest per removal case in behavior, each starting from a fresh follow made through
  PeopleService.Follow and driving the real service method for the case (Unfollow, RemoveFollower,
  RemoveAllFollowers, Block in each direction, Mute, the real account delete, and a direct SQL update of
  username_screen for the pending case); `TestNewFollowerRowComesBackOnce`; `TestNewFollowerRowHidesAListedModerator`
  built over `HideModerators(sqlcgen.New(pool), listed)` as followsweep_moderator_test.go does;
  `TestNewFollowerRowIsNeverPushed` on newFollowPushRig with a device for B (the follow itself made through a
  PeopleService over the rig's querier).
- internal/store/updates_new_follower_test.go: `TestNewFollowerRowsStayOutOfTheCeiling` mirroring
  TestUpdatesCeilingRollsUp.
- internal/api/handlers/updates_new_follower_test.go: a pure `TestActivityUpdatesNewFollowerOpensTheProfile`
  over fillUpdatesPart (Href `/u/testingg`, Summary equal to the event line).

Then make them pass:
- internal/service/publicface.go: three wrapper methods, UpdatesForAccount, CountUpdatesForAccount and
  UnreadUpdateCount, each setting `arg.ModeratorEmails = q.moderators` and calling through, with one line
  doc comments in the file's style; extend the header comment's list of queries that name a person (the
  bell now names a follower). The existing `_ UpdatesQuerier = (*PublicFaceQueries)(nil)` assertion stays.
- internal/store/queries/updates.sql: add `'new_follower'` to the `kind NOT IN (...)` list in both
  AdvanceCursorAndInsertUpdate and MarkFadingAndInsertUpdate, and say in their comments that follower rows,
  like comment rows, never count toward the ceiling (design call 4).
- internal/store/queries/accounts.sql DeleteAccountUpdates: `WHERE account_id = sqlc.arg(account_id) OR
  actor_id = sqlc.arg(account_id)`, and amend its comment (design call 7).
- Run `sqlc generate`.
- internal/api/handlers/activity.go fillUpdatesPart: for a new_follower item with a non empty ProfilePath,
  set `row.Href = item.ProfilePath`; updatesHubSummary already returns the event for a row with no category,
  so only add a dated note to its doc. profile.html.tmpl needs no change.

Commit (path limited, trailer): `fix(quick-261207-imq): the follower row shows only while true, hides moderators, never pushed`.
  </action>
  <verify>
    <automated>psql -lqt | cut -d'|' -f1 | grep -qw p11_imq_exec && { echo "p11_imq_exec exists, refusing"; exit 1; }; createdb p11_imq_exec && sqlc generate && go build ./... && go vet ./internal/... && env -i PATH="$PATH" HOME="$HOME" DATABASE_URL='postgres://localhost:5432/p11_imq_exec?sslmode=disable' go test ./internal/store/ ./internal/service/ ./internal/api/handlers/ -p 1 -count=1 -timeout 20m -run 'NewFollower|FollowAccount|Ceiling|AccountDelete|PublicFace|Moderator' ; rc=$?; dropdb p11_imq_exec; [ $rc -eq 0 ] && test "$(grep -v '^\s*//' internal/service/publicface.go | grep -c 'UpdatesForAccount\|CountUpdatesForAccount\|UnreadUpdateCount')" -ge 3 && test "$(grep -c 'actor_id' internal/store/queries/accounts.sql)" -ge 1</automated>
    Gate baselines: wrapper names in publicface.go outside comments [HEAD=0 EXPECT>=3]; actor_id in accounts.sql [HEAD=0 EXPECT>=1].
  </verify>
  <done>Every removal case hides the row and the unread count agrees with the drawn rows; a listed moderator is never named; re follows and unmutes bring back the same single row; follower rows stay out of the hourly ceiling; no push_outbox row is ever created for them; My activity's Updates row opens /u/{username}; committed.</done>
</task>

<task type="auto">
  <name>Task 3: Policy line, PUSH.md, the Phase 9 amendment, Swagger, and the full gate on a fresh database</name>
  <files>web/templates/legal_body.html.tmpl, internal/api/handlers/legal_e2e_test.go, docs/PUSH.md, .planning/phases/09-followable-reporter-profiles/09-CONTEXT.md, docs/swagger.json, docs/swagger.yaml, docs/docs.go, internal/api/handlers/swagger_test.go</files>
  <read_first>
    - web/templates/legal_body.html.tmpl lines 133 to 143 (the Profiles, following and ratings section)
    - internal/api/handlers/legal_e2e_test.go TestPolicyNamesProfilesFollowingAndRatings and TestTermsVersionFollowsPolicyDate
    - docs/PUSH.md the "What stays in the bell and never reaches a phone" list near line 19
    - internal/api/handlers/swagger_test.go around line 585 (the UpdateWire kind enum pin)
    - git show da658570 (the docs.go package clause fix after a regeneration)
  </read_first>
  <action>
Per design call 10 and the owner decision of 2026-12-07.

Policy: in web/templates/legal_body.html.tmpl append to the follow bullet (the one that begins `Anyone signed
in can follow you, unless one of you blocked the other.`) the sentence `When someone starts following you,
Pinalert tells you in the bell, never on your phone.` Do not touch CurrentTermsVersion (stays `2026-12-02`)
or policyLastUpdated (stays `2 December 2026`), and add no comment beside either; the precedent is quick
261127-qub. In internal/api/handlers/legal_e2e_test.go TestPolicyNamesProfilesFollowingAndRatings, pin the
new sentence with a dated amendment comment.

docs/PUSH.md: add one bullet to "What stays in the bell and never reaches a phone": someone started
following you (quick 261207-imq, owner 2026-12-07, "yes add it, bell only"); one row per follower, reading
`{username} started following you`, which opens their profile; never a phone note and never an outbox row,
whatever the device switch says; shown only while that person still follows you, neither of you blocked
the other, you have not muted them and their profile can be opened, so an unfollow, Remove follower, a
block, a mute or a deleted account takes it out of the bell and its number at once; it never counts toward
the hourly limit of report changes.

.planning/phases/09-followable-reporter-profiles/09-CONTEXT.md: under D-08 add one amendment line in the
file's style: `Added 2026-12-07 (owner, quick 261207-imq: "yes add it, bell only"): the person followed is
told too, by one bell row "{username} started following you" that opens the follower's profile; never a
phone note; one row per pair for the 7 day bell window; shown only while the follow is active, neither
blocked the other, the reader has not muted the follower and the follower's profile can be opened.`

Swagger: run `swag init -g internal/api/router.go -o docs` (the Makefile's swag target). Check the first
lines of docs/docs.go and restore the package clause to `package docs` if the generator changed it (commit
da658570). `git diff --stat -- docs/` must show only the UpdateWire changes (the new enum value and
profile_path); if unrelated churn appears, find why before committing. In
internal/api/handlers/swagger_test.go append `"new_follower"` to the UpdateWire kind enum pin with a dated
comment, and assert `profile_path` is documented as a string.

Full gate on a fresh database: run every touched package whole (no -run), because the kind count, the
Swagger enum and the Policy pins live there, plus the web contract package and the node tests. Tasks 1
and 2 ran the database packages with -run, so this is the first run that can show their regressions: for
example an existing test that follows through PeopleService.Follow and then counts the followee's updates
or unread rows now sees the new follower row. A failure traced to Task 1 or Task 2 code gets its own path
limited commit, `fix(quick-261207-imq): <what>`, with a one line dated amendment comment on each changed
test, made BEFORE the docs commit and never folded into it. Then commit the docs (path limited, trailer):
`docs(quick-261207-imq): Policy, PUSH.md, Phase 9 note and Swagger for the follower row`.
After that commit, `sqlc generate` must leave no diff.

Deploy note for the SUMMARY (do not act on it): the live database is at schema 31; migration 00032 must be
applied (goose up, as an explicit step, never on boot) before this code serves traffic, because
FollowAccount writes updates.actor_id AND the three bell reads select u.actor_id, so on schema 31 every
GET /api/updates (every bell poll of every signed in person) would answer 500, not only Follow.
  </action>
  <verify>
    <automated>psql -lqt | cut -d'|' -f1 | grep -qw p11_imq_exec && { echo "p11_imq_exec exists, refusing"; exit 1; }; go build ./... && go vet ./... && createdb p11_imq_exec && env -i PATH="$PATH" HOME="$HOME" DATABASE_URL='postgres://localhost:5432/p11_imq_exec?sslmode=disable' go test ./internal/store/ ./internal/service/ ./internal/api/handlers/ ./web/ -p 1 -count=1 -timeout 40m ; rc=$?; dropdb p11_imq_exec; [ $rc -eq 0 ] && node --test web/*.mjs && sqlc generate && git diff --exit-code -- internal/store/sqlc && test "$(head -3 docs/docs.go | grep -c '^package docs$')" -ge 1 && test "$(grep -c 'started following you' web/templates/legal_body.html.tmpl)" -ge 1 && test "$(grep -c 'CurrentTermsVersion = "2026-12-02"' internal/service/profile.go)" -ge 1 && test "$(grep -c 'policyLastUpdated = "2 December 2026"' internal/api/handlers/legal.go)" -ge 1 && ls internal/store/migrations/00032_add_new_follower_updates.sql internal/store/updates_new_follower_test.go internal/service/updates_new_follower_test.go internal/api/handlers/updates_new_follower_test.go >/dev/null && test -z "$(LC_ALL=C grep -l -e $'\xe2\x80\x93' -e $'\xe2\x80\x94' internal/store/migrations/00032_add_new_follower_updates.sql internal/store/updates_new_follower_test.go internal/service/updates_new_follower_test.go internal/api/handlers/updates_new_follower_test.go internal/store/queries/people.sql internal/store/queries/updates.sql internal/service/updates.go internal/service/updatescopy.go internal/service/updatesservice.go internal/service/publicface.go internal/service/updates_test.go internal/api/handlers/updates.go internal/api/handlers/activity.go internal/api/handlers/legal_e2e_test.go web/static/js/updates.js web/updates_test.mjs web/updates_contract_test.go web/templates/legal_body.html.tmpl docs/PUSH.md .planning/phases/09-followable-reporter-profiles/09-CONTEXT.md)" && test "$(LC_ALL=C grep -c -e $'\xe2\x80\x93' -e $'\xe2\x80\x94' internal/store/queries/accounts.sql)" -le 1 && test "$(LC_ALL=C grep -c -e $'\xe2\x80\x93' -e $'\xe2\x80\x94' internal/api/handlers/swagger_test.go)" -le 3</automated>
    Gate baselines (the guards hold at HEAD on purpose: this task must not change them).
    Package docs line in docs/docs.go [HEAD=1 EXPECT>=1 GUARD MUTATION: da658570 a Swagger regeneration once rewrote the package clause]
    Started following you in legal_body.html.tmpl [HEAD=0 EXPECT>=1]
    Terms version line in profile.go [HEAD=1 EXPECT>=1 GUARD MUTATION: 6d050b2f a bell only Policy sentence keeps the terms version]
    Policy date line in legal.go [HEAD=1 EXPECT>=1 GUARD MUTATION: 6d050b2f a bell only Policy sentence keeps the Policy date]
    Dash holding files among the touched files that were dash free when measured on 2026-12-07 [HEAD=absent EXPECT==absent GUARD MUTATION: owner rule, no long dashes in new prose]
    Dash lines in accounts.sql [HEAD=1 EXPECT<=1 GUARD MUTATION: owner rule, added lines must not raise the existing count]
    Dash lines in swagger_test.go [HEAD=3 EXPECT<=3 GUARD MUTATION: owner rule, added lines must not raise the existing count]
  </verify>
  <done>The Policy, PUSH.md and 09-CONTEXT say what the row is and that it never reaches a phone, with the terms version and Policy date unchanged; Swagger documents new_follower and profile_path with docs.go still in package docs; the whole of internal/store, internal/service, internal/api/handlers and web pass on p11_imq_exec, which is then dropped; node tests pass; sqlc generate leaves no diff; committed, not pushed.</done>
</task>

</tasks>

<threat_model>
## Trust Boundaries

| Boundary | Description |
|----------|-------------|
| follower to followed person's bell | one account's action (a follow) writes a row another account reads |
| server to bell script | profile_path crosses into an href in the browser |
| bell to phone channel | push enqueue queries and the outbox decide what reaches a lock screen |

## STRIDE Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation Plan |
|-----------|----------|-----------|----------|-------------|-----------------|
| T-imq-01 | Information disclosure | UpdatesForAccount, CountUpdatesForAccount, UnreadUpdateCount | high | mitigate | Shared rule carries moderator_emails; PublicFaceQueries fills it on all three; TestNewFollowerRowHidesAListedModerator runs over HideModerators |
| T-imq-02 | Information disclosure | List and the bell count | high | mitigate | Shared rule hides the row for an ended follow, a block either way, a mute, a deleted account and a username not clear; one subtest per case asserts list and count agree |
| T-imq-03 | Tampering | web/static/js/updates.js rowHref | medium | mitigate | Server builds "/u/" plus the canonical username; the script sets href only after PROFILE_PATH matches, text only through textContent; node tests feed hostile paths; html/template escapes the Activity href |
| T-imq-04 | Denial of service | FollowAccount bell insert | medium | mitigate | Unique (account_id, actor_id) with DO NOTHING means follow and unfollow toggling never adds or raises a row; the PeopleAction rate bucket already limits follow calls; follower rows excluded from the hourly ceiling so they cannot push report changes into the rollup |
| T-imq-05 | Information disclosure | push enqueue and push_outbox | high | mitigate | Closed kind lists in every enqueue query and push_outbox_kind_valid refuse the kind; TestNewFollowerRowIsNeverPushed asserts zero outbox rows after SweepOnce |
| T-imq-06 | Repudiation | follow and its bell row | low | mitigate | Both written in one statement (FollowAccount CTE), so neither exists without the other |
| T-imq-SC | Tampering | npm/pip/cargo installs | low | accept | No package is installed or added; Go modules, npm and CDN pins are unchanged |
</threat_model>

<verification>
- `go build ./...` and `go vet ./...` pass.
- `sqlc generate` leaves no diff after the last commit.
- `node --test web/*.mjs` passes.
- `go test ./internal/store/ ./internal/service/ ./internal/api/handlers/ ./web/ -p 1 -count=1` passes against
  the fresh `p11_imq_exec` only, created and dropped by the executor.
- No added line in this task holds an en or em dash.
- The orchestrator runs the full repo gate afterward.
</verification>

<success_criteria>
- Following someone puts exactly one row in their bell, reading `{username} started following you`, counted
  in the red number, opening the follower's profile from the bell and from My activity.
- The row never reaches a phone or the push outbox.
- It never piles up, never bumps on re follows, never feeds the `more` rollup, and disappears with its count
  whenever it stops being true, moderators included.
- Policy, PUSH.md and 09-CONTEXT say so; terms version and Policy date unchanged; Swagger regenerated with
  `package docs` kept.
- Three path limited commits (one more per regression fix Task 3 finds) with the exact trailer, nothing
  pushed, STATE.md, ROADMAP.md and REQUIREMENTS.md untouched.
</success_criteria>

<output>
Create `.planning/quick/261207-imq-bell-row-when-someone-starts-following-y/261207-imq-SUMMARY.md` when done,
including the deploy note (migration 00032 before this code serves traffic) and the accepted edge of design
call 5 (a row hidden while the bell was opened comes back read).
</output>
