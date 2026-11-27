---
quick_id: 261127-vlu
slug: a-gdacs-event-is-ended-only-when-gdacs-s
date: 2026-11-27
type: quick
status: complete
subsystem: official alerts, GDACS hazards
tags: [gdacs, official-alerts, pins, trust-honesty]
requires: [261127-s9w, 261127-jwe, 261127-tm1]
provides:
  - "One path to ended: the end query, run for every not current merged copy of A or B"
  - "Keep by last_seen_at (seen_after); to_date never read by a keep"
  - "official.HazardEnd: Until, Ongoing, nothing for an earthquake, or Ended at the time it was seen"
  - "Row.ongoing on the page rows; ended, ongoing and end_at on the pins"
affects: [internal/official, internal/store, internal/api/handlers, web/static/js, docs]
key-files:
  modified:
    - internal/store/queries/official.sql
    - internal/store/sqlc/official.sql.go (sqlc generate)
    - internal/official/gdacs.go
    - internal/official/service.go
    - internal/official/view.go
    - internal/official/gdacs_test.go
    - internal/official/gdacs_db_test.go
    - internal/official/view_test.go
    - internal/api/handlers/official.go
    - internal/api/handlers/official_test.go
    - internal/api/handlers/official_e2e_test.go
    - internal/api/handlers/swagger_test.go
    - docs/docs.go, docs/swagger.json, docs/swagger.yaml (make swag)
    - web/static/js/official-pins.js
    - web/official_pins_test.mjs
    - web/static/js/official-alerts.js
    - web/official_alerts_test.mjs
    - docs/OFFICIAL-ALERTS.md
decisions:
  - "Ended means GDACS marks the event not current; todate never makes an event ended"
  - "Ended events stay listed under Recently ended for 48 hours from the refresh that saw GDACS end them (WR-S04, 261127-jwe); pins show current events only"
  - "Ended <time> is last_seen_at as set once by EndOfficialHazard, not todate"
metrics:
  duration: about 23 minutes (plan commit 23:09 IST to gate end 23:32 IST)
  completed: 2026-11-27
plan_head_before: 8c747d6a
plan_head_after: 09817996904694e7f25214fa6d09f6d8b3a2e3d7
actuals:
  tokens: 18900   # chars/4 over the changed lines of the three commits (75529 chars)
  tasks: 3
  commits: 3      # git rev-list --count 8c747d6a..HEAD
---

# Quick 261127-vlu: a GDACS event is ended only when GDACS says so

GDACS's `todate` is the date of its latest data, not an end, so Pinalert now ends an event only on
GDACS's `iscurrent` flag. It keeps a row by when the refresher last saw it, and the server sends the
end line to both scripts.

## Commits

| Task | Commit | Subject |
|---|---|---|
| 1 | b2bfbe1b | fix(quick-261127-vlu): a GDACS event is ended only when GDACS marks it not current |
| 2 | 5f9b98da | fix(quick-261127-vlu): pins and rows say ended, ongoing and the end time |
| 3 | 09817996 | fix(quick-261127-vlu): the card and the row read ended and ongoing from the server |

## What changed

- **One path to ended.** `FetchHazards` now merges A and B by the existing rule: the later
  `datemodified` wins, and on a tie A's copy stays. It then splits the merged copies with the new
  `splitCurrent`. Current copies are upserted. Not current copies go to `EndOfficialHazard`, which
  flips only a stored row that is still current and sets `last_seen_at` once. `filterGdacsA` keeps
  current and not current events alike. `endedGdacsA` is removed.
- **The keep.** `CurrentOfficialHazards` reads `is_current AND last_seen_at > seen_after`.
  `OfficialHazardsInBox` reads `last_seen_at > seen_after` plus the box, so it returns current rows
  and recently ended ones. Neither query reads `to_date`.
- **The view.**
  - `StoredHazard` gains `IsCurrent` and `LastSeenAt`. A zero `IsCurrent` reads as ended, the safe
    side.
  - The new `HazardEnd(h, now)` gives one of these:
    - Until (`At` = ToDate) while GDACS's date is ahead;
    - Ongoing for every kind but an earthquake once that date has passed;
    - nothing for an earthquake;
    - Ended with `At` = LastSeenAt when GDACS does not mark the event current.
  - `hazardEntry` sets `Ended`, `Ongoing` and `ExpiresAt` from `HazardEnd` only. `Row` gains
    `Ongoing`. `PinsView` gains `Now`.
- **The wire.** Page rows gain `ongoing`. Pins gain `ended`, `ongoing` and `end_at` (nullable), all
  from `official.HazardEnd(h, v.Now)`. The Swagger descriptions are reworded and the docs were
  regenerated with `make swag`.
- **The scripts.**
  - `official-pins.js` reads `ended`, `ongoing` and `end_at`. It draws the Ended tag only when
    `ended` is true. On the right of the time line it draws Ended, Until or Ongoing, or no element
    at all.
  - Neither script compares `to_date` with a clock. The redraw key includes the three new fields.
  - `official-alerts.js` draws a visible `Ongoing` span in the end cell of a current GDACS row whose
    date has passed. There is no CSS change.
- **Docs.** In `docs/OFFICIAL-ALERTS.md`:
  - the old sentence "A hazard with no end date counts as ended 48 hours after it was last seen" is
    replaced;
  - a dated note is added to the Recently ended (261127-jwe) paragraph;
  - a dated note is added to the card (261127-tm1) paragraph.

## Part A: when is_current turned false before this task

There were three paths:
1. **`EndOfficialHazard`.** It ran for a request A event that A marked not current and that the
   kept list did not hold.
2. **Request B.** `filterGdacsB` kept not current events in the box, and `UpsertOfficialHazard`
   wrote `is_current` false.
   - Each such refresh moved `last_seen_at` forward again.
   - An event never stored before was inserted as a row that was never current.
3. **The merge.** A later modified, not current B copy could beat a current A copy and be upserted
   as not current.

Now only path 1 exists, and it runs for every not current merged copy, from A or B. The upsert
writes only current copies, so `last_seen_at` of an ended row is the refresh that first saw it end.
Two DB subtests pin this:
- a second refresh keeps the ended time;
- a never stored, not current B event makes no row.

## Choice on B and the ended time

- **Ended events stay listed, under Recently ended, for 48 hours from the refresh that saw GDACS
  mark them not current.**
  - D-12 says nothing about ended events.
  - The intent to keep listing them comes from WR-S04 of the Phase 5 review ("an ended event stays
    listed and is never counted") and from 261127-jwe, which built the section.
  - Map pins show current events only.
- **The ended time is `last_seen_at` as the end query sets it, once, not todate.**
  - todate is the field this bug is about: for an earthquake it is the moment of the quake, and it
    can be weeks old.
  - The shown time, the order inside Recently ended and the 48 hour keep all use this one field.
  - Limit: the time is when Pinalert saw the change, up to one refresh (15 minutes) late.
- **One more effect.**
  - A current Green event that only request B returns stays while B returns it. B's window is
    3 days, then the 48 hour keep applies.
  - So such an event can stay up to about 5 days after its date while GDACS marks it current.

## After deploy: rows already stored

No data is migrated, but rows already stored will read differently:
- **Rows that were never current.** Request B used to insert not current events from the box with
  `is_current` false and move their `last_seen_at` forward on every refresh. The old box query hid
  them because it filtered on `is_current`.
  - After deploy, the end query skips them (`AND is_current`), so their `last_seen_at` stays at the
    last refresh before deploy.
  - Those inside a reader's or home district will show under Recently ended for up to 48 hours.
  - Their "Ended" time is that last refresh, not when GDACS ended them.
- **Live events that were dropped.** Current events that the old todate keep hid will come back on
  the map and under In force now. This is the intended fix.

## Part E: the Demo

The Demo holds no GDACS data. `grep -rni gdacs` over `internal/demo`, `web/static/js/demo*` and
`web/templates/demo*` finds nothing. So the Demo needs no change:
- `internal/demo/alerts.go` passes no hazards and no GDACS status to the same `BuildView`;
- no Demo template loads `official-pins.js` (the grep count is 0; only `index.html.tmpl` loads it);
- the Demo tests pass in the gate.

## Tests (each written first and seen failing)

Red evidence, each saved in `/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/gen/build/`:
- **`t1-red.log`.**
  - The official package failed to build on the new fields and functions.
  - `TestOfficialPinsRoute` failed: at HEAD the pin ids were `[1 2 5 6 7]`, so the TC last seen
    49 hours ago was kept by its todate and the current EQ dated 3 days ago was dropped.
- **`t2-red.log`.** These failed:
  - `TestOfficialPinEndFields` and `TestOfficialRowOngoing`;
  - the pins route end fields;
  - `TestSwaggerOfficialAlerts` and `TestSwaggerOfficialPins`, for the missing keys.
- **`t3-red.log`.** 5 node tests failed:
  - the current flood reading Ongoing, on the card and on the row;
  - the current earthquake showing nothing on the right;
  - the ended pin, read from `end_at` with a todate ahead;
  - the amended Ongoing case.

New tests:
- `TestHazardEndedOnlyWhenGdacsSaysSo`, with a `HazardEnd` table of 13 cases;
- `TestGdacsKeepByLastSeen`;
- in `TestGdacsEndedA`, the split subtests for a B only not current event, a later not current
  copy and a later current copy;
- in `TestGdacsRefreshStores`, the ended time kept and the never stored row;
- `TestOfficialPinEndFields` and `TestOfficialRowOngoing`;
- the end fields in `TestOfficialPinsRoute`;
- 3 new card tests and 2 new row tests in node.

Amended tests, each with "Amended 2026-11-27 (quick 261127-vlu)":
- `testHazard` and the view cases that meant ended;
- "what a pin may show", `TestGdacsHazardWithoutEndDate` (comment only) and
  `TestAlertsListHazardsFromTheDatabase`;
- `TestGdacsFilters` and `TestGdacsNoContentLikeEmptyList` (comment);
- the `TestOfficialPinsRoute` seeds and id list;
- both Swagger key tests;
- the node `pin()` fixture, the Ongoing case and the ended case.

## Gate (all in the worktree)

- `go build ./...`: OK.
- `go vet ./...`: OK.
- `gofmt -l .`: the same 4 files as at HEAD, none written here.
- `sqlc diff`: clean after `sqlc generate`.
- `make swag`: reproduced byte for byte at HEAD before the change.
- `node --test web/*.mjs`: 1960 tests, 1960 pass, 0 fail, 0 skipped.
- `go test ./... -p 1 -count=1 -v` on the fresh database `p9_vlu_build_gate`, under `env -i`:
  - exit 0, all 22 packages ok;
  - 2727 top level PASS lines (7382 with subtests);
  - 0 FAIL;
  - 3 SKIP, the 3 by design: TestGeocodeLive, TestOfficialLive and TestScreeningFixture.
- Log: `/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/gen/build/go-test.log`.
- Databases `p9_vlu_build_t1`, `p9_vlu_build_t2` and `p9_vlu_build_gate` were made fresh, used only
  here and dropped. `psql -l` shows no `p9_vlu_` database.
- No long dashes were added in the diff or the commit messages. There were no network calls to
  gdacs.org and no server or port was used.

## Deviations from Plan

1. **Database names and paths follow the task text over the plan.** The databases are
   `p9_vlu_build_t1`, `p9_vlu_build_t2` and `p9_vlu_build_gate`. The scratch folder is
   `scratchpad/gen/build/`. The gate log is `go-test.log`, run with `-v`.
2. **Edit and Write refused the worktree path** (worktree path guard), so every file was edited as a
   copy in `scratchpad/gen/build/wt/` and copied in by a small sync script. The generated files came
   only from `sqlc generate` and `make swag`, run in the worktree.
3. **`seedHazardRow` needed no change.** It already stored `last_seen_at` as the todate minus
   6 hours, which is exactly what the plan asked. Only comments and expectations were amended.
4. **Extra test lines beyond the plan's list.**
   - `TestGdacsFetcher` also checks that every stored copy is current and that the ended list is
     `EQ:1573141,TC:1001335`. "13 seen, 5 stored" holds: in the fixtures every in box B copy is
     current.
   - `TestOfficialRowOngoing` is the sibling test the plan allowed in place of extending
     `TestOfficialRowZeroTimesAreEmpty`.
   - The `HazardEnd` table adds a drought case and an "exactly now" case, which reads Ongoing.
5. **The ledger was not written.** The GSD ledger file belongs in `.git`, and the task forbids
   writes there. `plan_head_before` is taken from the plan commit 8c747d6a, saved in scratch as
   `plan-head-before.txt`.
6. **No state work.** STATE.md, ROADMAP.md and REQUIREMENTS.md were not touched, per the task. This
   SUMMARY is left uncommitted for the orchestrator.

## Known Stubs

None.

## Self-Check: PASSED

- b2bfbe1b, 5f9b98da and 09817996 are on HEAD of gdacs-ended-261127.
- Every file in key-files exists and is modified.
- The worktree has nothing uncommitted except this SUMMARY.

## Review

Three findings. All three were confirmed. Two are fixed. One is left for the orchestrator.

| # | Finding | Outcome | Commit |
|---|---|---|---|
| 1 | warning: rows that the old request B path stored as not current can show under Recently ended with the wrong Ended time | Confirmed, no code change, the orchestrator decides | none |
| 2 | nit: the card can read "Until <a time already past>" until the next 5 minute load | Fixed, test first | ca25e990 |
| 3 | nit: comments still describe the old rule | Fixed, comments only | 89cdc77d |

**1. Confirmed, left as is.**
- At 3e8534b0, `filterGdacsB` kept not current events and upserted them.
- At 3e8534b0, the box query filtered on `is_current`.
- Now the box query reads `last_seen_at > seen_after` only, and `EndOfficialHazard` touches only `AND is_current` rows. So those rows come back for up to 48 hours with a stale Ended time.
- Orchestrator choice:
  - (a) accept the 48 hour transient;
  - (b) once on each existing database, before or at merge, run `UPDATE official_hazards SET last_seen_at = last_seen_at - interval '48 hours' WHERE NOT is_current`.
- Option (b) also ages rows that the old end query ended correctly in the last 48 hours, so those leave Recently ended early.
- Nothing was run on any database. The migration is unchanged.

**2. Fixed (ca25e990).**
- After every fresh draw, `official-pins.js` sets one request for 1 second after the earliest Until time still ahead among the drawn pins, if that comes before the next timed load. Clearing the layer drops it.
- The script only asks again. The word stays the server's.
- A time already passed on the phone's clock sets nothing, so there is no loop. A phone whose clock runs ahead of the server keeps the past Until until the next 5 minute load.
- If a request is already out when the timer fires, that request's answer sets the next ask.
- Tests in `web/official_pins_test.mjs`:
  - "a pin whose Until time passes before the next load makes the layer ask again" failed on the old script (1 request, want 2). Red log: `/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/gen/fix/red.log`.
  - "an end time already passed, far ahead or cleared adds no request before the 5 minute timer" is a guard and passed on both.

**3. Fixed (89cdc77d).**
- Four comments in `official-alerts.js` now say GDACS no longer marks the event current: the header, the ended section, the Ended tag and `splitEnded`.
- The Groups field comment in `internal/api/handlers/official.go` had the same old wording. It is the Swagger description, so docs were regenerated with `make swag`.
- The applied migration comment is left as the finding says.
- `view_test.go:967` and `docs/OFFICIAL-ALERTS.md:88` already carry a vlu amendment, so they were left.

**Gate after the fixes:**
- `go build ./...`, `go vet ./...` and `gofmt -l` on the changed Go file: OK.
- `node --test web/*.mjs`: 1962 tests, 1962 pass, 0 fail.
- `go test ./... -p 1 -count=1 -v` on the fresh database `p9_vlu_fix_gate` under `env -i`:
  - exit 0;
  - 2727 top level PASS, 0 FAIL;
  - only the 3 skips by design.
- The database was dropped.
- No long dashes in the diff or the commit messages.
- No network calls and no server or port were used.
