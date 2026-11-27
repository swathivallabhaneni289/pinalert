---
quick_id: 261127-jwe
slug: an-ended-hazard-is-never-listed-or-count
date: 2026-11-27
type: quick
---

# An ended hazard is never listed under In force now

## Why

The owner asked for the Official alerts page to be redesigned (quick 261126-wsp). While that page
was being checked live, with alerts in force for the reader's area, the list read "In force now 6",
and the second row was "Tropical Cyclone MONTHA-26" with the Ended tag and "Ended <time>".

The cause is in internal/official/view.go:
- `hazardEntry` ranks a Red GDACS event as Extreme, and `sortEntries` sorts a group by rank first,
  so a Red event sits near the top of its group whether or not it has ended.
- An ended GDACS row (`Row.Ended`) stays in its area group ("Where you are", "Your home area").
- `Count` already leaves ended rows out (WR-S04 of the Phase 5 review). 05-CONTEXT D-12 keeps ended
  GDACS events listed.

Listing an ended event under "In force now" says it is in force. That is untrue, and this is a trust
product. Finding 6 of the 261126-wsp review left this open ("sort ended rows after live ones in each
group, or give them their own Recently ended group?"). This task settles it.

## What to build (fixed)

- An ended row never appears inside the "In force now" groups.
- Ended rows are listed after all live groups, in one section titled "Recently ended". That is the
  title the page already uses when only ended rows exist.
- The cards and rows look the same as today. The newest end comes first. This holds on the phone and
  the laptop, and on the real page and the Demo alike.
- "In force now", its count, the districts line and the group labels hold only live rows.
- If every row is ended, the page behaves as it does today: the title is "Recently ended", with no
  count, no districts line and no claim either way.
- The stale and unavailable rules are unchanged. The page never says nothing is in force when the
  feed is down.

## The design

### Server (internal/official/view.go)

- A new group kind, `GroupEnded = "ended"`, with the label `"Recently ended"`.
- In `BuildView`, the hazard loop finds each hazard's area section as today. A hazard that is not on
  the reader's or the home district is still dropped.
- A placed hazard whose entry is `Ended` goes to a separate ended list. It never goes into
  `hazardRows`. The split happens before the "no rows, skip" check of each area section, so an area
  group whose only rows were ended disappears with its label.
- After the ordered area sections (reader, home, states, unplaced), the ended list becomes one last
  `Group{Kind: GroupEnded, Label: "Recently ended"}`. It is sorted by `ExpiresAt` (the end), latest
  first, then by ID, highest first.
- `Count`, `DistrictsLine` and `Banner` do not change for the same input:
  - ended rows are never counted;
  - hazards never feed `districtNames`;
  - `pickBanner` already skips every hazard.
- Only GDACS rows can be ended: an expired SACHET alert is dropped by its own expiry. The ended
  group therefore only ever holds GDACS rows.
- It is built in every state that lists hazards today (SACHET fresh, stale or unavailable), and only
  while the GDACS feed is fresh, exactly as today.
- The Demo's `SampleView` passes no hazards, so the Demo answer never carries an ended group. The
  page still handles one the same way on the Demo.

### Page (official-alerts.js and both templates)

- A second section in both templates, right after `#official-section`:
  - `<section class="place-section official-section official-section--ended" id="official-ended"
    aria-labelledby="official-ended-title" hidden>`;
  - inside it, `div.official-section__head` holding an empty `h2.place-section__title
    #official-ended-title`;
  - then an empty `div.place-box.official-list#official-ended-list`.
  - No words in the template. No GDACS, NDMA or SACHET word (the Demo template pin bans them).
- The script splits the answer by group kind:
  - groups whose kind is `ended` are drawn in `#official-ended-list`;
  - every other group is drawn in `#official-list`, as today.
  - The section title is the ended group's server label, `String(label || '')`, written with
    textContent. Placement and labels stay server authored (D-06).
- The Recently ended list is one flat list, in the order the server sent:
  - it has the laptop column head row of its own;
  - one `div.official-group` holds every row, with no h3 label, because the section's h2 already
    says it;
  - the same `renderRow`, so the card, chip, Ended tag and "Ended <time>" cell are unchanged.
- The GDACS acknowledgement line (`p.official-gdacs`) is drawn once per answer, never on the Demo.
  It is the last child of the last list drawn that holds a GDACS row: the ended list when it is
  drawn, otherwise the main list.
- `#official-ended` is hidden with every other block:
  - by `hideBlocks` (so loading and the load error hide it);
  - by `clearList`, which empties both lists and `rowButtons`;
  - it joins `shownTitle`'s list right after `#official-section`, for the focus fallback.

### What each state shows

| SACHET state | Live rows | Ended rows | `#official-section` | `#official-ended` |
|---|---|---|---|---|
| fresh | some | some | "In force now N", districts line, live groups | shown, after it |
| fresh | none | some | hidden | shown alone: title "Recently ended", no count, no districts line, no claim |
| fresh | some | none | as today | hidden |
| fresh | none | none | hidden; the one empty claim box, as today | hidden |
| stale | any | some | "Last known alerts N" and "As of", shown even with no live rows (list hidden then), as today | shown, after it |
| stale | any | none | as today | hidden |
| unavailable, GDACS fresh | live GDACS | some | "Hazard events from GDACS N" under the amber box | shown, after it |
| unavailable, GDACS fresh | none | some | hidden | shown under the amber box |
| unavailable, GDACS not fresh | none drawn | none drawn | hidden, as today | hidden |
| no area, load error, loading | none drawn | none drawn | hidden | hidden |

The empty claim test does not change: it is still fresh, area known, and `countListed(view) === 0`
over every group, the ended group included. So a page with only ended rows never says nothing is
in force.

### Planner's picks (the fixed text left these open)

1. **No area label in Recently ended, also when every row is ended.** Today the all ended page
   shows "Where you are: <district>" over the cards. The fixed text asks for one section, newest end
   first, and area groups would break that order. So the label goes.
2. **Unavailable with only ended GDACS rows.** Today it shows "Hazard events from GDACS" with no
   number. Now it shows only "Recently ended" under the amber box. A bare "Hazard events from GDACS"
   title with nothing under it would say nothing useful.
3. **Phone gap.** On the phone, the first Recently ended card sits 12px under the title
   (`.official-section--ended .official-list { margin-top: var(--space-12); }`, inside the phone
   media block). That is the 12px the cards keep between them. The laptop needs nothing new: the
   band grid puts the box beside the title, and each section is its own band with its hairline.
4. **Row keys stay `kind:source:id`.** When a live GDACS row ends while the page is open, the next
   answer moves it to the ended group with a new key. Its open panel closes, and focus goes to the
   shown title, as for any row that left the answer. This is accepted, not changed.
5. **The script routes by group kind only.** The server authors placement. `countRows` keeps its
   own `ended !== true` guard as the second line of defence for the count.

## Files

Task 1 (server):
- `internal/official/view.go`
- `internal/official/view_test.go`
- `internal/official/gdacs_db_test.go`
- `internal/api/handlers/official.go` (doc comments and the `enums` tag only)
- `docs/docs.go`, `docs/swagger.json`, `docs/swagger.yaml` (regenerated by `make swag`, never
  hand edited)

Task 2 (page):
- `web/static/js/official-alerts.js`
- `web/official_alerts_test.mjs`
- `web/templates/alerts.html.tmpl`
- `web/templates/demo_alerts.html.tmpl`
- `web/static/css/official.css`
- `web/official_alerts_contract_test.go`
- `docs/OFFICIAL-ALERTS.md` (one line)

## Tasks

### Task 1: ended hazards go to one Recently ended group after the live ones (tdd)

**Files:** listed above under Task 1.

**Behavior (write these tests first and watch them fail, then build):**
- New test `TestBuildViewEndedHazardsAfterLiveGroups` in `internal/official/view_test.go`. The
  input:
  - SACHET fresh, GDACS fresh, reader Ntr (749), home Guntur (506);
  - a live Severe SACHET alert on 749 (Severe, so the banner exists and the banner comparison
    below proves something);
  - a live Orange hazard on 749 (`ToDate` in the future);
  - a Red hazard on 749 that ended 2 hours ago;
  - a Green hazard on 506 that ended 30 minutes ago;
  - a Red hazard on 749 that ended 5 hours ago.

  Expect:
  - the group kinds are exactly `reader,ended`. The home group is gone, because its only row had
    ended;
  - the reader group holds only the SACHET alert and the live Orange hazard, none of them `Ended`;
  - the ended group's label is `Recently ended`;
  - its rows are ordered by end, latest first: 30 minutes, then 2 hours, then 5 hours. Every one is
    `Ended`, and no ended row sits in any other group;
  - `Count`, `DistrictsLine` and `Banner` are the same as for the same input with the three ended
    hazards removed.
- Subtests:
  - two ended hazards with the same end come highest ID first;
  - every hazard ended: the groups are exactly `ended`, and `Count` is 0;
  - SACHET stale with GDACS fresh: the ended group is still the last group;
  - SACHET unavailable with GDACS fresh: the groups are the reader group (the live hazard only) and
    then `ended`;
  - GDACS not fresh: no ended group at all.
- `TestBuildViewEndedHazardListedNotCounted` keeps its checks. Add that hazard 1 is in the ended
  group and hazards 2 and 3 are in the reader group.

**Do:**
- **view.go.**
  - Add `GroupEnded = "ended"` to the group kinds block, and an `endedLabel = "Recently ended"`
    constant. Update the comment over the kinds ("in the order the page draws them").
  - In the hazard loop, an entry whose `row.Ended` is true goes to the ended list. A non ended
    entry goes to `hazardRows[target]`, as today.
  - After the `ordered` loop, if the ended list is not empty, sort it with a new `sortEnded`
    (`ExpiresAt` latest first, then ID highest first). Append it as the last `Group`.
  - Do not add its rows to `Count`. Keep the existing `!r.Ended` guard in the count loop.
  - Leave `districtNames`, `pickBanner`, `groupRows` and `sortEntries` unchanged.
  - Update the doc comments of `Group` (Kind is reader, home, state, unplaced or ended) and
    `Row.Ended` (listed in the Recently ended group after every live group, per D-12; left out of
    Count per WR-S04). Name this task (quick 261127-jwe) in a comment where the split happens.
- **Amend pinned Go tests,** each with the note "Amended 2026-11-27 (quick 261127-jwe)" and a
  short reason. `testHazard` defaults `ToDate` to an hour ago, so its hazards are ended:
  - `TestBuildViewHazardRows` pins placement by district and the sort by level. Give its hazards a
    future `ToDate` in their mut funcs, so it keeps pinning that (kinds `reader,home`, the IDs
    `[1 3]` and `[2]`, and `[21 1 22 3]` in the sort subtest). Change its `Count` check to the live
    row count, and keep one assertion that an ended hazard is in the ended group. Fix the
    subtest "a hazard in the home district is the reader's row when they match" the same way.
  - `internal/official/gdacs_db_test.go`, `TestAlertsListHazardsFromTheDatabase`: hazard 1 ended
    an hour ago. Expect exactly one group, kind `GroupEnded` and label `Recently ended`, holding the
    one Red row, marked `Ended`. The pins part is unchanged.
  - Run `grep -rn --include='*_test.go' -E 'GroupReader|Kind != "reader"|groupKinds' internal` and
    amend any other test the split breaks in the same way. At HEAD the known ones are the two above.
    `TestHazardsNeverRaiseBanner` and `TestOfficialAlertsCarryHazardState` should pass unchanged.
- **internal/api/handlers/official.go.**
  - `OfficialGroupResponse.Kind`: `enums:"reader,home,state,unplaced,ended"`.
  - The `Groups` comment: drawn in the order reader, home, state, unplaced, then ended (GDACS
    events whose end has passed, latest end first).
  - The `Count` comment: the rows in force; a grouped row counts once, and an ended row is not
    counted.
  - Then run `make swag` from the worktree root. The swag v1.16.4 on PATH reproduces the committed
    docs byte for byte at HEAD (checked while planning), so the diff is only these comments and the
    enum.
- **Commit** (path limited, the 7 files above):
  `fix(quick-261127-jwe): an ended hazard goes to one Recently ended group after the live ones`.

**Verify** (from the worktree root; WT=/Users/swathivallabhaneni/code/pinalert/.claude/worktrees/alerts-ended):

    cd "$WT"
    test -z "$(gofmt -l internal/official internal/api/handlers)"
    go vet ./internal/official/ ./internal/api/handlers/
    env -i PATH="$PATH" HOME="$HOME" TZ=UTC go test ./internal/official/ ./internal/demo/ -count=1 -run 'TestBuildView|TestHazards|TestSampleView'
    psql -lqt | cut -d'|' -f1 | grep -qw p9_jwe_t1 && { echo "p9_jwe_t1 exists, refusing"; exit 1; }
    createdb p9_jwe_t1
    env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL='postgres://localhost:5432/p9_jwe_t1?sslmode=disable' \
      go test ./internal/official/ ./internal/api/handlers/ -p 1 -count=1 -v -run 'Hazard|Official|BuildView|Swagger' > "$SCRATCH/t1.log" 2>&1; echo "exit=$?"
    grep -c -- '--- PASS: TestAlertsListHazardsFromTheDatabase' "$SCRATCH/t1.log"   # 1: it ran, it did not skip
    grep -c -- '--- FAIL' "$SCRATCH/t1.log"                                         # 0
    dropdb p9_jwe_t1

`$SCRATCH` is your own scratch subfolder (for example `scratchpad/jwe-exec/`).

Grep gates, comment lines left out:
- `grep -v '^[[:space:]]*//' internal/official/view.go | grep -c '"Recently ended"'` [HEAD=0 EXPECT==1]
- `grep -c 'GroupEnded' internal/official/view.go` [HEAD=0 EXPECT>=2]
- `grep -c 'enums:"reader,home,state,unplaced,ended"' internal/api/handlers/official.go` [HEAD=0 EXPECT==1]
- After the Task 1 commit, `git show --name-only --format= HEAD -- docs/` lists only
  `docs/docs.go`, `docs/swagger.json` and `docs/swagger.yaml`.

**Done:**
- In every state that lists hazards, an ended hazard is only in the last group, kind `ended`,
  label "Recently ended", latest end first.
- No area group is left with only ended rows.
- `Count`, `DistrictsLine` and `Banner` are the same as without the ended hazards.
- The amended tests carry the dated note.
- p9_jwe_t1 is dropped. One commit.

### Task 2: the page draws Recently ended as its own section, the doc line and the full gate

**Files:** listed above under Task 2.

**Behavior (node tests in `web/official_alerts_test.mjs`, one per cell of the state table):**
- Use a helper `endedGroup(rows)`, which is `group('ended', 'Recently ended', rows)`, and a helper
  `endedRowsOf(page)`, which reads `official-row` in `official-ended-list`.
- **Fresh, mixed.**
  - The title is "In force now 1". The districts line is shown.
  - `#official-list` holds only the live row, and no row in it says Ended.
  - `#official-ended` is shown after it, its title is "Recently ended", and it holds the ended rows
    in the order sent, each saying Ended.
  - The visible text of `#official-section` has no "Ended" and no "Recently ended".
  - `assertNoClaim` passes.
- **Fresh, all ended.**
  - `#official-section` is hidden, and `hasInForce` is false.
  - `#official-ended` is shown with the title "Recently ended". "Recently ended" appears exactly
    once in the visible text.
  - `assertNoClaim` passes.
- **Stale.**
  - Mixed: "Last known alerts 1" and "As of" are shown, then Recently ended.
  - All ended: "Last known alerts" and "As of" are still shown with the list hidden, then Recently
    ended.
  - Neither says In force now. `assertNoClaim` passes.
- **Unavailable with fresh GDACS.**
  - Live and ended: "Hazard events from GDACS 1", then Recently ended.
  - Only ended: `#official-section` is hidden, and Recently ended is shown under the amber box.
  - No SACHET row is drawn in either case. `assertNoClaim` passes.
  - With GDACS not fresh, both sections are hidden, even with an ended group in the answer.
- **Demo page** (`demoShell()`) with an ended group: it is drawn the same way, and no GDACS line.
- **GDACS line.**
  - Exactly one per answer.
  - It is the last child of `#official-ended-list` when Recently ended is drawn.
  - It is still the last child of `#official-list` when no ended row is drawn.
- **Column head.** Each drawn list has its own `.official-columns` row: two when both are drawn.
- **Hiding.**
  - After a mixed answer, a load error or a new loading state hides `#official-ended` and empties
    its list.
  - An answer with no ended group hides it again.

**Do:**
- **official-alerts.js.**
  - Read `#official-ended`, `#official-ended-title` and `#official-ended-list`, and add them to
    `required`.
  - Add `#official-ended` to `hideBlocks`, and `[endedEl, endedTitleEl]` to `shownTitle` right
    after the main section.
  - `clearList` empties both lists and `rowButtons`.
  - Move the `clearList()` call out of `renderGroups`. `render` already clears first, and a second
    `renderGroups` call must not throw away the first list's row buttons.
  - `renderGroups` takes the target list and a flat flag. Flat means one `div.official-group` with
    no h3. It reports whether it drew a GDACS row.
  - `gdacsOnly` keeps each group's `kind`, so the ended group is still known under the unavailable
    box.
  - Follow the state table above, branch by branch. Keep the order and words of `render`:
    unavailable, then area unknown, then stale or fresh.
  - The old `rows === 0` branch that titled the main section "Recently ended" is replaced by the
    "main hidden, Recently ended shown" row of the table.
  - All text goes in with textContent (T-05-46).
  - Update the header and nearby comments to say ended rows have their own section (quick
    261127-jwe).
- **Templates.**
  - Add the section from the design to both templates, right after `#official-section` and before
    `#official-empty`. Same markup in both, with no text in it.
- **official.css.**
  - Add `#official-ended[hidden]` to the id scoped `display: none` list at the top. Without it,
    `.place-section`'s laptop grid beats `hidden`.
  - Add the phone rule from planner's pick 3.
  - Tokens only, and a short comment naming this task.
- **Amend pinned tests,** each with "Amended 2026-11-27 (quick 261127-jwe)":
  - the node harness: `ids`, `parentOf` (both new children under `official-ended`) and
    `startHidden` (`official-ended`). Without them the script finds a required element missing and
    returns early, and every test fails;
  - "WR-S04-browser: an ended GDACS row is listed, marked Ended and not counted in In force now":
    send the ended row in an ended group, and check it is in `#official-ended-list` and not in
    `#official-list`;
  - "WR-S04-browser: with only ended rows ...": the title is on `#official-ended-title`, and
    `#official-section` is hidden;
  - any GDACS line test whose answer now draws Recently ended.
  - Tests that send `gdacs()` inside a reader group to check how a row looks (for example the
    "Issued and Until share one footer" test) may stay as they are. They draw what they are sent.
- **web/official_alerts_contract_test.go**, `TestOfficialAlertsShell`:
  - the three new ids, each once, in both templates;
  - `official-ended` starts hidden;
  - in both templates' block order, `id="official-ended"` comes right after `id="official-section"`.
  - Add a small pin, in that test or a new `TestOfficialRecentlyEndedSection`:
    - the `#official-ended[hidden]` rule;
    - the phone `.official-section--ended .official-list` rule with `var(--space-12)`;
    - `aria-labelledby="official-ended-title"` on the section.
- **docs/OFFICIAL-ALERTS.md, one line.** At the end of the "Groups on Official alerts, in order:
  ..." paragraph (line 88 at HEAD), add: "A GDACS event whose end has passed is in none of these
  groups: it is listed after them in its own section, Recently ended, latest end first, and never
  counted as in force." Nothing else in the file changes.
- **Commit** (path limited, the 7 files above):
  `fix(quick-261127-jwe): Recently ended is its own section on Official alerts`.
- **SUMMARY.** Write `261127-jwe-SUMMARY.md` in this folder. Include:
  - what changed;
  - the planner's picks;
  - the test counts;
  - the gate log path.

  Leave it uncommitted for the orchestrator, as in 261126-wsp.
- **No live server in this task.** No port was given. The orchestrator's own look checks the phone
  and laptop spacing.

**Verify** (from the worktree root):

    cd "$WT"
    node --test web/official_alerts_test.mjs
    go vet ./web/ && env -i PATH="$PATH" HOME="$HOME" TZ=UTC go test ./web/ -count=1 -run 'Official|Demo|Alerts'
    psql -lqt | cut -d'|' -f1 | grep -qw p9_jwe_gate && { echo "p9_jwe_gate exists, refusing"; exit 1; }
    createdb p9_jwe_gate
    go build ./... && go vet ./...
    node --test web/*.mjs
    env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL='postgres://localhost:5432/p9_jwe_gate?sslmode=disable' \
      go test ./... -p 1 -count=1 > "$SCRATCH/gate.log" 2>&1; echo "exit=$?"
    dropdb p9_jwe_gate
    psql -lqt | cut -d'|' -f1 | grep -c 'p9_jwe_'    # 0

internal/testutil applies the migrations itself.

Grep gates, comment lines left out:
- `grep -v '^[[:space:]]*//' web/static/js/official-alerts.js | grep -c "'Recently ended'"` [HEAD=1 EXPECT==0] (the title now comes from the server's label)
- `grep -c 'id="official-ended' web/templates/alerts.html.tmpl` [HEAD=0 EXPECT==3]
- `grep -c 'id="official-ended' web/templates/demo_alerts.html.tmpl` [HEAD=0 EXPECT==3]
- `grep -c '#official-ended\[hidden\]' web/static/css/official.css` [HEAD=0 EXPECT==1]
- `grep -c 'Recently ended' docs/OFFICIAL-ALERTS.md` [HEAD=0 EXPECT==1]
- `git -C "$WT" status --short` shows only the uncommitted SUMMARY.

**Done:**
- On the real page and the Demo, ended rows are drawn only in `#official-ended`, after every live
  group, in the server's order.
- "In force now", its count and the districts line cover only live rows.
- With only ended rows, the page shows Recently ended alone and no claim.
- Stale and unavailable keep their boxes and titles.
- Every new and amended test passes. The full gate on p9_jwe_gate exits 0, and the database is
  dropped.
- One commit for this task (two for the whole task), and the SUMMARY is written.

## Honesty and safety (keep them true)

- **T-34-17 and T-05-47.**
  - "No official alerts in force for your area" is still written in one place only: fresh, area
    known, and no listed row in any group, ended rows included.
  - No template holds a claim phrase.
  - The node honesty grid (`CLAIMS`, `assertNoClaim`, `hasClaim`, the CR-B01 tests) and
    `TestOfficialAlertsNoClaimInTemplate` and `TestAlertsNeverSaysNoAlerts` run unweakened.
- **WR-S04 and D-12.** An ended event stays listed and is never counted.
- **D-12 and ROBUST-06.** A GDACS row never reaches the banner or a phone note. Nothing in
  `pickBanner` or the push code changes.
- **IN-S05.** Under the unavailable box only fresh GDACS rows are drawn, never a SACHET row.
- **T-05-46.** Every label, title and feed text goes in with textContent. No markup is built from a
  string.
- **No live region.** The new section has no role and no aria-live.

## Tests that must keep passing

- `TestBuildViewGroupsAndOrder`, `TestBuildViewHomeGroup`, `TestBuildViewBannerRule`,
  `TestBuildViewStaleAndUnavailable`, `TestHazardsNeverRaiseBanner`,
  `TestBuildViewHazardsByTheirOwnFreshness`.
- `TestOfficialAlertsCarryHazardState`, `TestSwaggerSpecCoversRoutes`, `TestDemoAlertsPageMarkup`,
  `TestAlertsPageRenders`, and the `internal/demo` SampleView tests.
- `TestOfficialAlertsCopy`, `TestOfficialStateBoxesAreCalm`,
  `TestOfficialAlertsLaptopGridAndPhoneCard`, the f3c forced colours map,
  `TestCheckMarkPolicyAndNoDashes`, `TestNoPillShapedControls`.

## Rules

- **Fix only this.**
  - No other page, and no shared stylesheet beyond official.css.
  - No SQL, migration or store change.
  - No change to the banner, the pins or the phone notes.
  - Nothing in moderator files.
- **Wording.**
  - Plain everyday words, and no long dashes (em or en) in code, comments, docs or commits.
  - Neutral wording only, as the owner's wording rule asks.
  - Never run python or python3.
- **Worktree.**
  - Work only in `/Users/swathivallabhaneni/code/pinalert/.claude/worktrees/alerts-ended`, using
    absolute paths or `(cd <worktree> && ...)`.
  - If Write or Edit refuses a path there, edit a copy in your scratch subfolder and `cp` it in.
  - Never touch the main checkout, another worktree or any `.git` folder.
  - Never push, merge, rebase or stash.
- **Commits.**
  - Path limited: `git -C <worktree> add -- <paths>`, then
    `git -C <worktree> commit -F <msgfile> -- <paths>`. Keep the message file in your scratch
    subfolder.
  - The subject is as given, with a short body. The last line is exactly
    `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
  - Never commit STATE.md, ROADMAP.md, REQUIREMENTS.md, images or scratchpad files.
- **Databases.**
  - Only your own fresh `p9_jwe_*` databases (`p9_jwe_t1`, `p9_jwe_gate`). Refuse if one exists,
    and drop each at the end.
  - Tests and migrations run under `env -i` as shown.
  - Never connect to pinalert_test, pinalert, p9_owner_uat, p9_owner_uat2 or any database that is
    not local.
- **Ports.** None in this task. Never 8080, 8090, 8784, 8792 or 8831 to 8885.
- **People.** Made up only, at example.com.
