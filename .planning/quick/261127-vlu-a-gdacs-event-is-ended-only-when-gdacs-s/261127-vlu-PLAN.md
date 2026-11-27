---
quick_id: 261127-vlu
slug: a-gdacs-event-is-ended-only-when-gdacs-s
date: 2026-11-27
type: quick
must_haves:
  truths:
    - "A GDACS event is ended only when GDACS marks it not current. Its todate never makes it ended."
    - "Only one path makes an event not current: the end query. It runs on any copy, from request A or B, that GDACS marks not current. Rows are only ever inserted or upserted as current."
    - "A current event is kept while a search returned it in the last 48 hours (last_seen_at). An ended event is kept for 48 hours from the refresh that saw it end. No keep reads to_date."
    - "The map draws current events only. Official alerts lists current events under In force now, and ended ones under Recently ended."
    - "For a current event, the right side of the time line reads Until <time> while GDACS's date is ahead. After that it reads Ongoing for every kind but an earthquake, which shows nothing there. A current event never shows an Ended tag."
    - "An ended event shows the Ended tag and Ended <time>. The time is when the refresher saw GDACS mark it not current."
    - "The server sends ended, ongoing and the end time on both the pins and the page rows. Neither script works out an end from a date."
  artifacts:
    - path: internal/store/queries/official.sql
      provides: "CurrentOfficialHazards and OfficialHazardsInBox keep by last_seen_at, with the argument seen_after"
    - path: internal/official/gdacs.go
      provides: "FetchHazards merges A and B, then splits the merged copies by iscurrent: current ones are upserted, not current ones are ended"
    - path: internal/official/view.go
      provides: "StoredHazard.IsCurrent and LastSeenAt, HazardEnd, Row.Ongoing, ended only from the flag"
    - path: internal/api/handlers/official.go
      provides: "row ongoing; pin ended, ongoing and end_at"
    - path: web/static/js/official-pins.js
      provides: "the card reads ended, ongoing and end_at from the server"
    - path: web/static/js/official-alerts.js
      provides: "the row draws Ongoing"
  key_links:
    - from: internal/official/service.go
      to: internal/official/view.go
      via: "storedHazard fills IsCurrent and LastSeenAt from the row; HazardEnd reads them"
    - from: internal/api/handlers/official.go
      to: internal/official/view.go
      via: "officialPinsToResponse calls HazardEnd(h, v.Now), the same rule the page rows use"
---

# A GDACS event is ended only when GDACS says so

## Why

GDACS's `todate` is not an end time. For floods, cyclones, droughts, wildfires and volcanoes it is
the date of GDACS's latest data, and it moves forward while the event lasts. For an earthquake,
`fromdate` equals `todate`: the moment it happened. GDACS's own end signal is `iscurrent`.

Evidence:
- The orchestrator's live search on 2026-11-27 (TC and FL, 14 days) found every current event with
  a todate in the past:
  - Flood in Italy: todate 2026-11-27T01:00;
  - Flood in Indonesia: todate 2026-11-25;
  - Flood in Peru: todate 2026-11-24;
  - Tropical Cyclone 03-20262027-27: todate 2026-11-24T06:00.
- One planning GET of request B's shape (EQ, TC and FL, any level, 2026-11-24 to 2026-11-27)
  returned 43 events, every one `iscurrent` true. One of them is inside the South Asia box:
  - Earthquake in Nepal, 87.95 E 27.83 N, of 2026-11-24 01:32. It is still current, but the
    current keep dropped it from the map on 2026-11-26 at 01:32.
- The fixtures ARNAB-26 (todate 2026-10-28 06:00, the test clock is 10:00) and CHAMPI-26 are both
  `iscurrent` true, and the card reads both as Ended.

Pinalert reads todate as the end in three places:
1. `internal/official/view.go` `hazardEntry` marks the row ended once todate has passed. Since
   261127-jwe, such a row moves to Recently ended and out of In force now. That is how
   "Tropical Cyclone MONTHA-26" came to show as Ended.
2. `web/static/js/official-pins.js` `buildCard` compares todate with the reader's clock and draws
   the Ended tag and "Ended <time>".
3. `internal/store/queries/official.sql`, `CurrentOfficialHazards` and `OfficialHazardsInBox`, keep
   a row for 48 hours past todate (or past last seen when there is no todate). A live event whose
   todate is over 2 days old leaves the map and the page while GDACS still lists it.

### Part A: when is_current turns false today

`is_current` turns false in three ways, not one:
- **The end query.** `EndOfficialHazard` runs for a request A event that A marks not current and
  that is not in the kept list. It flips only a stored row that is still current
  (`AND is_current`), and sets `last_seen_at` to that refresh's time once. A later refresh that
  sees the same thing changes nothing. An event that was never stored is not stored.
- **Request B.** `filterGdacsB` keeps every event inside the South Asia box, current or not, and
  `UpsertOfficialHazard` writes `is_current` false. While B keeps returning the event (its window
  is 3 days), every refresh moves `last_seen_at` forward again. An event never stored before is
  inserted as a row that was never current.
- **The merge.** `mergeHazards` keeps the copy modified later. A not current B copy can therefore
  beat a current A copy and be upserted as not current.

So `last_seen_at` is the moment the event was marked ended only on the first path. With a keep on
`last_seen_at`, the other two paths would show a Recently ended row whose "Ended <time>" moves to
about now on every refresh. They would also list events Pinalert never showed as live.

The fix closes them. Every copy GDACS marks not current goes through the end query, and nothing
else writes `is_current` false. This is the minimum part A needs. It follows the precedent of
WR-S03 in 05-REVIEW-FIX-server.md: rows that were never current are not stored.

### Choice on B: ended events stay listed, under Recently ended

- D-12 itself says nothing about ended events. It covers the pins, the card and listing an event
  that covers the reader's district.
- The intent to keep them listed comes from WR-S04 of the Phase 5 review ("an ended event stays
  listed and is never counted") and from 261127-jwe, which built the Recently ended section on it.
- So ended events stay listed, under Recently ended, for 48 hours from the refresh that saw GDACS
  mark them not current.
- The map draws current events only (today's pins rule).

### The ended time: the moment it was marked, not todate

"Ended <time>", the order inside Recently ended and the 48 hour keep all use the time the refresher
saw GDACS mark the event not current: `last_seen_at`, set once by the end query. Not todate,
because:
- todate is the field this bug is about;
- for an earthquake, todate is the moment of the quake;
- todate can be weeks old.

One field for the time shown, the order and the keep means they always agree.

Known limit, said in the doc: the time is when Pinalert saw the change, at most one refresh late.
That is 15 minutes while the host is awake. Rows are listed only while the GDACS feed is fresh.

### One more effect, stated plainly

- A current event stays while some search returned it in the last 48 hours.
- A Green event is returned only by B, whose window is 3 days by todate. A current Green
  earthquake can therefore stay up to about 5 days after it happened, while GDACS still marks it
  current.
- Orange and Red events come from A's 14 day window.
- This follows GDACS's own flag. The 48 hour keep on last seen is the orchestrator's rule (part F).

## What each part changes

| Part | Change |
|---|---|
| A | One path to ended. `FetchHazards` merges A and B by the existing rule (the later `datemodified` wins, and a tie keeps A's copy). Then it splits the merged copies: current ones are upserted, not current ones are ended. `UpsertOfficialHazard` and `EndOfficialHazard` stay as they are. |
| B | Both keep queries use `last_seen_at > seen_after` and never read `to_date`. `CurrentOfficialHazards` adds `is_current` (pins). `OfficialHazardsInBox` returns current and recently ended rows, and the view splits them. Ended events are listed (see the choice above). |
| C | One Go rule, `HazardEnd`, gives the right side of the time line for the page row and the pin card. Pins and rows carry `ended` and `ongoing` from the server, pins also `end_at`, and neither script compares todate with a clock. |
| D | In force now holds every current GDACS event for the reader's and home districts, and Recently ended holds only ended ones. Count, the districts line and the banner rules are unchanged. |
| E | The Demo needs no change. `internal/demo/alerts.go` `SampleView` passes no hazards and no GDACS status, no Demo template loads `official-pins.js`, and the Demo answer goes through the same `BuildView` and `officialViewToResponse`. The task records this evidence and runs the Demo tests. |
| F | Tests first, listed per task below. Every amended test gets the note "Amended 2026-11-27 (quick 261127-vlu)". The docs get the dated notes for jwe and tm1. |

## Rules for the whole task

- Work only in `/Users/swathivallabhaneni/code/pinalert/.claude/worktrees/gdacs-ended`
  (`WT` below), with absolute paths or `(cd "$WT" && ...)`. If Write or Edit refuses a path there,
  edit a copy in your scratch subfolder (`scratchpad/vlu-exec/`) and `cp` it in.
- Never touch the main checkout, another worktree or any `.git` folder.
- Never push, merge, rebase or stash.
- Commits are path limited:
  - `git -C "$WT" add -- <paths>`, then `git -C "$WT" commit -F <msgfile> -- <paths>`, with the
    message file in your scratch subfolder;
  - the last line is exactly `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`;
  - never commit STATE.md, ROADMAP.md, REQUIREMENTS.md, images or scratchpad files.
- Databases: only your own fresh `p9_vlu_*` ones (`p9_vlu_t1`, `p9_vlu_t2`, `p9_vlu_gate`).
  - Refuse if one exists, and drop each at the end.
  - Run every test under `env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL='postgres://localhost:5432/<db>?sslmode=disable'`.
  - Never use pinalert_test, pinalert, p9_owner_uat, p9_owner_uat2 or any database that is not
    local.
- No network in tests, and no call to gdacs.org at all in this task.
- No port: no live server runs in this task. The orchestrator does the look check.
- Never run python or python3.
- Wording:
  - no long dashes in code, comments, docs or commits;
  - few plain words on screen;
  - neutral wording only;
  - people in tests are made up, at example.com.
- Never edit an applied migration. The comment in `00012_add_official_alerts.sql` stays as it is.
- Do not touch anything else: no other page, stylesheet or template, nothing in the banner or the
  push code, no moderator files.
- Generated files:
  - `internal/store/sqlc/official.sql.go` comes only from `sqlc generate` (v1.31.1 on PATH; at
    HEAD, `sqlc diff` is clean);
  - `docs/docs.go`, `docs/swagger.json` and `docs/swagger.yaml` come only from `make swag` (swag
    v1.16.4 on PATH, checked while planning to reproduce the committed docs byte for byte);
  - never edit any of them by hand.

## Task 1: one path to ended, and the keep reads last_seen_at (tdd)

**Files:**
- `internal/store/queries/official.sql`
- `internal/store/sqlc/official.sql.go` (generated)
- `internal/official/gdacs.go`
- `internal/official/service.go`
- `internal/official/view.go`
- `internal/official/gdacs_test.go`
- `internal/official/gdacs_db_test.go`
- `internal/official/view_test.go`
- `internal/api/handlers/official_e2e_test.go` (the pin id list only)

**Behavior (write these first and watch them fail on HEAD; a compile failure counts for the new
fields):**

1. `internal/official/view_test.go`, new `TestHazardEndedOnlyWhenGdacsSaysSo`. Set the reader on
   749 and both feeds fresh. The hazards:
   - a current FL, ToDate 3 days ago;
   - a current EQ, ToDate = FromDate = 3 hours ago;
   - a current TC, ToDate tomorrow;
   - a not current FL, ToDate tomorrow, LastSeenAt 2 hours ago.

   Expect:
   - the group kinds are `reader,ended`;
   - the reader group holds the FL, the EQ and the TC, none `Ended`;
   - the FL has `Ongoing` true and a zero `ExpiresAt`;
   - the EQ has `Ongoing` false and a zero `ExpiresAt`;
   - the TC has `Ongoing` false and `ExpiresAt` equal to its ToDate;
   - the ended group holds only the not current FL, with `Ended` true, `Ongoing` false and
     `ExpiresAt` equal to its LastSeenAt (not its ToDate);
   - `Count` is 3.

   Add a table subtest over `HazardEnd`:
   - current with ToDate ahead gives At = ToDate;
   - current with ToDate passed or zero gives Ongoing for FL, TC, DR, WF and VO, and nothing for
     EQ;
   - not current gives Ended with At = LastSeenAt, whatever ToDate is;
   - a zero StoredHazard (IsCurrent false) gives Ended, the safe side.
2. `internal/official/gdacs_test.go`:
   - Amend `TestGdacsEndedA` to call the new split. The fixtures' merged copies split into current
     `TC:1001345,TC:1001338,EQ:1574196,EQ:1574148,EQ:1573845` and ended `EQ:1573141,TC:1001335`.
   - New subtests:
     - a B event in the box that B marks not current goes to ended, never to current;
     - an event current in A whose B copy is modified later and not current is ended;
     - the reverse (the later copy current) is current.
   - Amend the "A kept" line of `TestGdacsFilters`: A now keeps every non drought event, current or
     not. Fix its merged list to match.
   - `TestGdacsFetcher` keeps "13 seen, 5 stored".
3. `internal/official/gdacs_db_test.go`:
   - New `TestGdacsKeepByLastSeen`, on rows inserted by hand at `gdacsNow`:
     - a current FL with to_date 3 days ago, last seen now, is in `CurrentOfficialHazards` and in a
       box around it;
     - a current TC with to_date tomorrow, last seen 49 hours ago, is in neither;
     - a not current FL, last seen 2 hours ago, is in the box and not in `CurrentOfficialHazards`;
     - a not current FL, last seen 49 hours ago, is in neither.
   - New subtests in `TestGdacsRefreshStores`:
     - after B marks the EQs not current, a second refresh with the same answer leaves their
       `last_seen_at` at the first refresh that saw them end;
     - a B event in the box that is not current and was never stored makes no row.

     Use `e.srv` edits like the existing subtests.
   - Amend these, each with the dated note:
     - "what a pin may show": all five fixture events are current pins now. CHAMPI-26 and the EQ of
       2026-10-25 were dropped by todate before.
     - `TestGdacsHazardWithoutEndDate`: comment only. The keep is last seen for every row now.
     - `TestAlertsListHazardsFromTheDatabase`: `seedHazardRow` sets `last_seen_at` to the end
       minus 6 hours.
       - Hazard 1 is now live in the reader group: not Ended, EQ, so no right side.
       - Hazard 4 (not current, last seen 5.5 hours ago) is the one Recently ended row.
       - Hazard 3 (last seen 55 hours ago) is gone.
       - `Count` is 1.
       - The pins (1, 2, 5) are unchanged.
     - The `TestGdacsNoContentLikeEmptyList` comment: "leaves the map 48 hours after it was last
       seen".
4. `internal/api/handlers/official_e2e_test.go`, `TestOfficialPinsRoute`:
   - `seededHazard` gains `lastSeen` (zero means now);
   - the EQ "ended three days ago" is current and last seen now, so it is a pin now. Name it
     "date three days ago";
   - add a current TC last seen 49 hours ago with to_date ahead, seeded last. It is not a pin;
   - the id list is the five current ones in id order;
   - move the later index checks (the bad link pin and the no end date pin) one place on.

**Do:**

- **official.sql.**
  - `CurrentOfficialHazards`: `WHERE is_current AND last_seen_at > sqlc.arg(seen_after)::timestamptz`.
  - `OfficialHazardsInBox`: the same keep with no `is_current` condition, plus the box.
  - Rewrite both comments:
    - the keep is the refresher's last sight;
    - the box returns current and recently ended rows, and the view tells them apart by
      `is_current`;
    - to_date is GDACS's latest data date and is never read here.
  - Then run `sqlc generate`. The generated params field becomes `SeenAfter`.
- **gdacs.go.**
  - `filterGdacsA` keeps every non drought event, current or not. `filterGdacsB` is unchanged.
  - Add `splitCurrent(merged []Hazard) (current, ended []Hazard)`, which keeps order.
  - `FetchHazards` builds `merged := mergeHazards(filterGdacsA(a), filterGdacsB(b))` and returns
    `Hazards` as the current part and `Ended` as the not current part. `Seen` is unchanged.
  - Remove the A only ended helper the split replaces, and update the test that called it.
  - Update the comments in the same words:
    - the file header: A and B keep both kinds, then the split;
    - `filterGdacsB`: a not current copy is ended, never stored;
    - `GdacsResult.Ended`;
    - `Hazard`: ToDate is GDACS's latest data date, which moves on while the event lasts and is
      not an end.
  - `GdacsEndedKeep` keeps its name. Its comment becomes: how long a hazard stays after the
    refresher last saw it. That covers a current one no search returns any more, and an ended one
    after GDACS was seen marking it not current.
  - `Fetch` is unchanged: it upserts `Hazards` and ends `Ended`.
  - Add one sentence to the `pgHazards.end` comment: the end query is the only writer of
    is_current false, and it sets last_seen_at once.
- **view.go.**
  - `StoredHazard` gains `IsCurrent bool` and `LastSeenAt time.Time`. Doc comment: a zero
    `IsCurrent` reads as ended, the safe side; LastSeenAt of an ended row is when the refresher saw
    it end.
  - Add the exported type `HazardEndLine{Ended, Ongoing bool; At time.Time}` and
    `HazardEnd(h StoredHazard, now time.Time) HazardEndLine`, with the rule from Behavior 1 (per
    part C: Until while the GDACS date is ahead, then Ongoing for every kind but EQ, nothing for EQ;
    Ended with the marked time for a not current event).
  - `hazardEntry` sets `Ended`, `Ongoing` and `ExpiresAt` from `HazardEnd` and nothing else.
  - `Row` gains `Ongoing bool`, with a comment: a current GDACS event whose GDACS date has passed,
    other than an earthquake. It is false for every SACHET row.
  - Reword the `Row.Ended`, `GroupEnded` and BuildView split comments to "GDACS no longer marks it
    current", citing this task. `sortEnded` is unchanged: `ExpiresAt` of an ended row is now the
    marked time.
- **service.go.**
  - `storedHazard` fills `IsCurrent` and `LastSeenAt` (UTC) from the row.
  - `hazardsNear` passes `SeenAfter`.
  - `PinsView` gains `Now time.Time` (the server clock the answer was built at), set by `Pins`.
  - The `Pins` and `PinsView` comments: current means GDACS marks it current and a search returned
    it in the last 48 hours.
- **view_test.go amendments**, each with the dated note:
  - `testHazard` gains `IsCurrent: true` and `LastSeenAt: viewNow`, so a default hazard is a live
    event. It stays an EQ whose todate passed an hour ago, which now reads live with no right side.
  - Every case that meant "ended" by a past ToDate switches to `IsCurrent = false` with LastSeenAt
    as the end. At HEAD these are:
    - hazard 6 of `TestBuildViewHazardRows`;
    - hazard 1 of `TestBuildViewEndedHazardListedNotCounted`;
    - 11, 12 and 13 of `TestBuildViewEndedHazardsAfterLiveGroups`, with LastSeenAt 2 hours,
      30 minutes and 5 hours ago, so the order stays `[12 11 13]`;
    - 21 and 22 of its subtest, with the same LastSeenAt.
  - `TestHazardsNeverRaiseBanner`: its hazards are now live. Keep every check and fix only the
    comment.
  - Run `grep -n 'ToDate' internal/official/view_test.go` and recheck every hit.
- **Commit** (path limited, the 9 files):
  `fix(quick-261127-vlu): a GDACS event is ended only when GDACS marks it not current`.

**Verify** (from `$WT`; `SCRATCH` is your scratch subfolder):

    cd "$WT"
    sqlc diff; echo "sqlc diff exit=$?"        # 0 after generate
    git diff --name-only HEAD -- internal/store/sqlc/   # only internal/store/sqlc/official.sql.go
    # gofmt -l . is not clean at HEAD (4 files, none of them ours): check only what this task writes.
    test -z "$(gofmt -l internal/official internal/store/sqlc internal/api/handlers/official_e2e_test.go)"
    go build ./... && go vet ./internal/official/ ./internal/store/... ./internal/api/handlers/
    env -i PATH="$PATH" HOME="$HOME" TZ=UTC go test ./internal/official/ ./internal/demo/ -count=1 -run 'TestGdacs|TestBuildView|TestHazard|TestSampleView'
    psql -lqt | cut -d'|' -f1 | grep -qw p9_vlu_t1 && { echo "p9_vlu_t1 exists, refusing"; exit 1; }
    createdb p9_vlu_t1
    env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL='postgres://localhost:5432/p9_vlu_t1?sslmode=disable' \
      go test ./internal/official/ ./internal/store/ ./internal/api/handlers/ -p 1 -count=1 -v \
      -run 'Gdacs|Hazard|AlertsList|OfficialPins|OfficialQueries|BuildView' > "$SCRATCH/t1.log" 2>&1; echo "exit=$?"
    grep -c -- '--- PASS: TestGdacsKeepByLastSeen' "$SCRATCH/t1.log"              # 1
    grep -c -- '--- PASS: TestAlertsListHazardsFromTheDatabase' "$SCRATCH/t1.log" # 1
    grep -c -- '--- PASS: TestOfficialPinsRoute' "$SCRATCH/t1.log"                # 1
    grep -c -- '--- FAIL' "$SCRATCH/t1.log"                                        # 0
    dropdb p9_vlu_t1

Grep gates (comment lines left out):
- `grep -v '^--' internal/store/queries/official.sql | grep -c 'COALESCE(to_date'` [HEAD=2 EXPECT==0]
- `grep -c 'last_seen_at > sqlc.arg(seen_after)::timestamptz' internal/store/queries/official.sql` [HEAD=0 EXPECT==2]
- `grep -v '^[[:space:]]*//' internal/official/view.go | grep -c 'Ended: *!h.ToDate'` [HEAD=1 EXPECT==0]
- `grep -c 'IsCurrent' internal/official/view.go` [HEAD=0 EXPECT>=2]
- `grep -c 'func HazardEnd(' internal/official/view.go` [HEAD=0 EXPECT==1]
- `git -C "$WT" show --name-only --format= HEAD` lists exactly the 9 files above.

**Done:**
- Only the end query makes a row not current, and it runs for every not current copy of A or B.
- Neither keep reads to_date.
- The view marks a row ended only from `IsCurrent`. The Until, Ongoing or nothing rule lives in
  `HazardEnd`.
- The new and amended tests pass on p9_vlu_t1, which is dropped. One commit.

## Task 2: the wire carries ended, ongoing and the end time (tdd)

**Files:**
- `internal/api/handlers/official.go`
- `internal/api/handlers/official_test.go`
- `internal/api/handlers/official_e2e_test.go`
- `internal/api/handlers/swagger_test.go`
- `docs/docs.go`, `docs/swagger.json`, `docs/swagger.yaml` (only from `make swag`)

**Behavior (first, failing on Task 1's commit):**

1. `official_test.go`, new `TestOfficialPinEndFields` (no database). This is per part C. Pass
   `officialPinsToResponse` a fresh `PinsView` with `Now` set, holding four hazards:
   - a current TC with ToDate ahead: `ended` false, `ongoing` false, `end_at` = ToDate;
   - a current FL with ToDate 3 days ago: `ongoing` true, `end_at` null, `ended` false;
   - a current EQ: all three false or null;
   - a hand built not current FL with LastSeenAt: `ended` true, `end_at` = LastSeenAt.

   That last case only proves the mapping: `Pins` never returns such a row.

   Extend `TestOfficialRowZeroTimesAreEmpty`, or add a sibling test, so a view row with `Ongoing`
   true comes out as `"ongoing": true`.
2. `official_e2e_test.go`:
   - `pinsJSON` gains `ended`, `ongoing` and `end_at`;
   - `TestOfficialPinsRoute` asserts `ended` is false on every pin;
   - ARNAB has `end_at` equal to its to_date and `ongoing` false;
   - the Orange EQ (todate an hour ago) has `end_at` null and `ongoing` false;
   - the WF with no end date has `ongoing` true and `end_at` null;
   - the banned word loop is kept as it is.
3. `swagger_test.go`, with the dated note:
   - `TestSwaggerOfficialAlerts`: the row keys gain `ongoing`;
   - `TestSwaggerOfficialPins`: the pin keys gain `ended`, `ongoing` and `end_at`, and `end_at`
     joins the x-nullable list;
   - the pinned alerts description substring stays.

**Do:**
- `OfficialRowResponse`:
  - gains `Ongoing bool json:"ongoing" example:"false"`, with a comment: true for a current GDACS
    event whose GDACS date has passed, other than an earthquake; expires_at is then empty;
  - the `ExpiresAt` comment gains: for a GDACS row, the Until time while GDACS's date is ahead,
    the time GDACS was seen ending it for an ended row, and empty otherwise;
  - the `Ended` comment: true for a GDACS event that GDACS no longer marks current.
- `officialViewToResponse` maps `Ongoing`.
- `OfficialPinResponse`:
  - gains `Ended bool json:"ended"`, `Ongoing bool json:"ongoing"` and
    `EndAt *time.Time json:"end_at" extensions:"x-nullable"`, each with a short comment;
  - `end_at` is the time on the right of the card's time line: Until it for a current event, or
    Ended it for an ended one. Null otherwise;
  - the FromDate and ToDate comment becomes: the start, and the date of GDACS's latest data,
    which moves on while the event lasts and is not an end.
- `officialPinsToResponse` sets the three fields from `official.HazardEnd(h, v.Now)`.
- `@Description` lines:
  - alerts: "GDACS events that GDACS no longer marks current come last, in one group of kind
    ended, latest end first, and are not counted." This keeps the pinned substring;
  - pins: "Current means GDACS marks the event current and a search returned it in the last 2
    days.";
  - pins, one short line more: each pin carries ended, ongoing and end_at, so a client never works
    out an end from to_date.
- Run `make swag` from `$WT`. The doc diff is only these comments and fields.
- **Commit** (path limited, the 7 files):
  `fix(quick-261127-vlu): pins and rows say ended, ongoing and the end time`.

**Verify:**

    cd "$WT"
    test -z "$(gofmt -l internal/api/handlers/official.go internal/api/handlers/official_test.go internal/api/handlers/official_e2e_test.go internal/api/handlers/swagger_test.go docs/docs.go)" && go vet ./internal/api/...
    env -i PATH="$PATH" HOME="$HOME" TZ=UTC go test ./internal/api/handlers/ -count=1 -run 'TestOfficialPinEndFields|TestOfficialRowZeroTimes|Swagger'
    psql -lqt | cut -d'|' -f1 | grep -qw p9_vlu_t2 && { echo "p9_vlu_t2 exists, refusing"; exit 1; }
    createdb p9_vlu_t2
    env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL='postgres://localhost:5432/p9_vlu_t2?sslmode=disable' \
      go test ./internal/api/... -p 1 -count=1 -v -run 'Official|Swagger|Pins' > "$SCRATCH/t2.log" 2>&1; echo "exit=$?"
    grep -c -- '--- PASS: TestOfficialPinsRoute' "$SCRATCH/t2.log"   # 1
    grep -c -- '--- PASS: TestSwaggerOfficialPins' "$SCRATCH/t2.log" # 1
    grep -c -- '--- FAIL' "$SCRATCH/t2.log"                           # 0
    dropdb p9_vlu_t2

Grep gates:
- `grep -c 'json:"ongoing"' internal/api/handlers/official.go` [HEAD=0 EXPECT==2]
- `grep -c 'json:"end_at"' internal/api/handlers/official.go` [HEAD=0 EXPECT==1]
- `cat internal/api/handlers/official.go docs/swagger.json | grep -c 'it ended no more than 2 days ago'` [HEAD=2 EXPECT==0]
- `grep -c 'come last, in one group of kind ended, latest end first, and are not counted' internal/api/handlers/official.go` [HEAD=1 EXPECT==1]
- `git -C "$WT" show --name-only --format= HEAD -- docs/` lists only the three generated files.

**Done:**
- The pins answer and the page rows carry the server's ended, ongoing and end time.
- The spec matches, and its tests pass on p9_vlu_t2, which is dropped. One commit.

## Task 3: the card and the row read the server, the docs and the full gate

**Files:**
- `web/static/js/official-pins.js`
- `web/official_pins_test.mjs`
- `web/static/js/official-alerts.js`
- `web/official_alerts_test.mjs`
- `docs/OFFICIAL-ALERTS.md`

**Behavior (node tests first; the card cases fail on HEAD's script):**

1. `web/official_pins_test.mjs`:
   - The `pin()` fixture gains `ended: false`, `ongoing: false` and `end_at: hoursAhead(5)`, with
     the dated note, so the main card test still reads "Until".
   - New: "a current flood whose GDACS date has passed reads Ongoing and has no Ended tag". Use
     `event_type: 'FL'`, the name "Flood in Peru", `to_date: hoursAgo(72)`, `end_at: null` and
     `ongoing: true`. Expect:
     - `official-card__until` is exactly `Ongoing`;
     - no `official-card__tag`;
     - no "Ended" and no "Until" in the text.
   - New: "a current earthquake shows nothing on the right of the time line". Use
     `to_date: hoursAgo(3)`, `end_at: null` and `ongoing: false`. Expect:
     - no `official-card__until` element, no tag;
     - no Until, Ended or Ongoing;
     - Issued is still shown.
   - New: "a current cyclone with a date ahead reads Until". Use TC ARNAB-26 with `to_date` and
     `end_at` both 20 hours ahead. The until text matches the existing U+00A0 clock regex.
   - Amend "an ended event shows the Ended tag and an Ended time, never Until", keeping its name:
     - send `ended: true`, `end_at: hoursAgo(5)` and `to_date: hoursAhead(5)`;
     - the todate ahead proves the card does not read it;
     - same expectations as now.
   - Amend "Issued is left out and the end reads Ongoing when GDACS sent no date ...":
     - make it a FL with `ongoing: true` and `end_at: null`;
     - add one line that the same pin with `ongoing: false` (an EQ) has no until element.
2. `web/official_alerts_test.mjs`:
   - New: "a current GDACS row whose date has passed reads Ongoing". Send
     `gdacs({ ended: false, expires_at: '', ongoing: true })` in a reader group. Expect:
     - `.official-row__until` reads `Ongoing`;
     - no Ended tag, no "Until";
     - the row is counted ("In force now 1").
   - New: "a current earthquake row has an empty end cell". Send `ongoing: false` and
     `expires_at: ''`.
   - The existing Until, Ended and zero time cases are unchanged.

**Do:**
- **official-pins.js.**
  - `normalise` adds `ended` (`raw.ended === true`), `ongoing` (`raw.ongoing === true`) and `endAt`
    (`timeOf(raw.end_at)`).
  - `buildCard`:
    - shows the Ended tag only when `pin.ended`;
    - the right side reads:
      - `'Ended '` plus `clockWithDay(pin.endAt, now)` for an ended pin (the tag alone when
        `endAt` is null);
      - else `'Until '` plus the clock when `endAt` is set;
      - else `'Ongoing'` when `pin.ongoing`;
      - else no `official-card__until` element at all;
    - Issued keeps reading `pin.from`;
    - the card never compares to_date with the clock.
  - Add `ended`, `ongoing` and `endAt` to the redraw key in `drawPins`.
  - Update the header and `buildCard` comments: the server says ended (the map gets current events
    only), ongoing and the end time (quick 261127-vlu).
  - Keep the literals the contract test pins: `'Ended'`, `'Ended '`, `'Until '`, `'Ongoing'` and
    `official-card__tag`.
- **official-alerts.js**, in the until cell of `renderRow`:
  - the branch for a non empty end clock is unchanged;
  - else, when `row.ongoing === true` and the row is not ended, append
    `make('span', 'official-row__time', 'Ongoing')`. That is a visible span, not `prefix()`, so
    the laptop shows it under the Until column head;
  - add a comment naming this task. No CSS change.
- **docs/OFFICIAL-ALERTS.md.** <!-- planner-discipline-allow: A hazard with no end date counts as ended -->
  - Replace the sentence "A hazard with no end date counts as ended 48 hours after it was last
    seen." at the end of the "Storage and the gap" paragraph with:
    "GDACS's todate is the date of its latest data, not an end. An event is ended only when GDACS
    marks it not current: it then leaves the map at once and is listed under Recently ended for 48
    hours from the refresh that saw it. A current event stays while a search returned it in the
    last 48 hours (quick 261127-vlu)."
  - At the end of the "Groups on Official alerts" paragraph, after the jwe sentence, add:
    "Amended 2026-11-27 (quick 261127-vlu): ended means GDACS no longer marks the event current,
    never that its todate has passed; Ended and the time is when Pinalert saw that."
  - In "The card" paragraph:
    - "an Ended tag once the end has passed" becomes "an Ended tag only when GDACS no longer marks
      the event current";
    - the clause "Until and the time, Ended and the time once the end has passed by the reader's
      clock, or Ongoing when GDACS sent no end date" becomes "Until and the time while GDACS's date
      is ahead, then Ongoing, or nothing for an earthquake, which is a moment; the server sends
      which, so the card never reads an end from a date (amended 2026-11-27, quick 261127-vlu)".
  - Nothing else in the file changes.
- **Commit** (path limited, the 5 files):
  `fix(quick-261127-vlu): the card and the row read ended and ongoing from the server`.
- **SUMMARY.** Write `261127-vlu-SUMMARY.md` in this folder and leave it uncommitted for the
  orchestrator. Include:
  - what changed;
  - the part A finding;
  - the choice on B and the ended time;
  - the test counts;
  - the gate log path.

**Verify:**

    cd "$WT"
    node --test web/official_pins_test.mjs web/official_alerts_test.mjs
    go vet ./web/ && env -i PATH="$PATH" HOME="$HOME" TZ=UTC go test ./web/ -count=1 -run 'Official|Demo|Alerts|Dashes|CheckMark'
    psql -lqt | cut -d'|' -f1 | grep -qw p9_vlu_gate && { echo "p9_vlu_gate exists, refusing"; exit 1; }
    createdb p9_vlu_gate
    go build ./... && go vet ./...   # vet is clean at HEAD
    gofmt -l . | sort   # [HEAD=4 EXPECT==4] the same four files as at HEAD, none written here:
                        # internal/api/handlers/place_test.go, internal/api/handlers/places_e2e_test.go,
                        # internal/geocode/photon.go, internal/store/comments_test.go
    node --test web/*.mjs
    env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL='postgres://localhost:5432/p9_vlu_gate?sslmode=disable' \
      go test ./... -p 1 -count=1 > "$SCRATCH/gate.log" 2>&1; echo "exit=$?"   # 0
    grep -c -- '--- FAIL' "$SCRATCH/gate.log"   # 0
    dropdb p9_vlu_gate
    psql -lqt | cut -d'|' -f1 | grep -c 'p9_vlu_'   # 0
    cat web/templates/demo.html.tmpl web/templates/demo_alerts.html.tmpl | grep -c 'official-pins'   # 0 (part E)

`internal/testutil` applies the migrations itself.

Grep gates (comment lines left out):
- `grep -v '^[[:space:]]*//' web/static/js/official-pins.js | grep -cE 'pin\.to *[<>]'` [HEAD=1 EXPECT==0]
- `grep -c 'pin.ended' web/static/js/official-pins.js` [HEAD=0 EXPECT>=1]
- `grep -c "'Ongoing'" web/static/js/official-pins.js` [HEAD=1 EXPECT==1]
- `grep -c 'row.ongoing' web/static/js/official-alerts.js` [HEAD=0 EXPECT==1]
- `grep -c 'A hazard with no end date counts as ended' docs/OFFICIAL-ALERTS.md` [HEAD=1 EXPECT==0]
- `grep -c '261127-vlu' docs/OFFICIAL-ALERTS.md` [HEAD=0 EXPECT==3]
- No long dashes in what this task wrote: run
  `git -C "$WT" diff HEAD~3 -- . | grep '^+' | grep -c "$(printf '\342\200\224')\|$(printf '\342\200\223')"`
  [EXPECT==0]. Check the three commit messages the same way with `git log -3 --format=%B`.
- `git -C "$WT" status --short` shows only the uncommitted SUMMARY.

**Done:**
- A current flood or cyclone whose todate has passed reads Ongoing on the card and the row.
  - It is listed under In force now and drawn as a pin.
  - It has no Ended tag.
- A current earthquake shows no end. A current event with a date ahead reads Until.
- Only an event GDACS ended reads Ended, and it is never a pin.
- The docs say so, with the dated notes for jwe and tm1.
- The full gate on p9_vlu_gate exits 0, and the database is dropped.
- Three commits for the task. The SUMMARY is written.

## Honesty and safety (keep them true)

- **A failed or stale feed is not an answer.** Hazards are listed and drawn only while the GDACS
  feed is fresh, as today. Nothing here changes `State`, the pins state check or the page's
  unavailable and stale boxes.
- **T-34-17.** "No official alerts in force for your area" is written only when the answer is
  fresh, the area is known and no group holds a row, the ended group included. The node honesty
  grid runs unweakened.
- **D-12 and ROBUST-06.** A GDACS row never reaches the banner or a phone note. `pickBanner` and
  the push code are untouched.
- **WR-S04.** An ended row is listed and never counted.
- **T-05-46 and T-05-114.** Every new word goes in with textContent. No markup is built from a
  string.
- **WR-S03.** A row that was never current is never stored. The upsert writes only current copies.

## Tests that must keep passing

- `TestBuildViewGroupsAndOrder`, `TestBuildViewBannerRule`, `TestBuildViewStaleAndUnavailable`,
  `TestBuildViewHazardsByTheirOwnFreshness`, `TestHazardsNeverRaiseBanner`.
- `TestGdacsFetcher`, `TestGdacsNoContent`, `TestGdacsRefreshNoContentA`,
  `TestGdacsRefreshAllNoContent`, `TestGdacsNoContentLikeEmptyList`, `TestGdacsLeavesReportsAlone`,
  `TestGdacsStatusSeparate`, `TestOfficialQueries`.
- `TestOfficialPinsHiddenWhenStale`, `TestOfficialAlertsCarryHazardState`, `TestOfficialPinsGated`,
  `TestPhase5OfficialJourney`.
- `TestOfficialPinCard`, `TestOfficialPinsScriptSinks`, `TestOfficialAlertsShell`,
  `TestOfficialAlertsCopy`, `TestCheckMarkPolicyAndNoDashes`.
- The `internal/demo` SampleView tests.
