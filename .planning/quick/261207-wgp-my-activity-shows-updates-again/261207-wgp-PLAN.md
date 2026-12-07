---
quick_id: 261207-wgp
slug: my-activity-shows-updates-again
date: 2026-12-07
type: quick
phase: quick-261207-wgp
plan: 01
wave: 1
depends_on: []
autonomous: true
requirements: [QUICK-261207-WGP]
files_modified:
  - internal/api/handlers/activity.go
  - internal/api/handlers/auth.go
  - internal/api/handlers/demo_activity.go
  - web/templates/profile.html.tmpl
  - web/static/css/updates.css
  - internal/api/handlers/activity_page_test.go
  - internal/api/handlers/activity_e2e_test.go
  - internal/api/handlers/app_bar_e2e_test.go
  - web/updates_contract_test.go
  - web/updates_test.mjs

estimate:
  tokens: 90000
  raw_tokens: 90000
  tasks: 2
  confidence: low

must_haves:
  truths:
    - "On the phone, the My activity list (/profile) shows Updates as its first row, above Confirmed, Disputed and Ended, with its bell tile, its summary line (the newest update, or No updates yet) and its count, or the red {N} new tag in place of the count while anything is unread, exactly as before quick 261117-vuf"
    - "On the laptop, /profile (and any /profile?part=confirmed, disputed or ended) stacks four parts, Updates first, and the Updates part holds its rows, the x on each row and Clear all, all working as they do on the Updates screen"
    - "The Updates read (UpdatesService.List) runs on every real /profile screen, because every screen draws the Updates part"
    - "The bell's See all updates (/profile?part=updates) still opens Updates alone, titled Updates, with the phone back arrow to Nearby (/)"
    - "The Updates row of the list opens /profile?part=updates&from=activity: Updates alone, titled Updates, the same screen in every other way, with the phone back arrow to My activity (/profile)"
    - "Any from value other than exactly activity, or from on any part other than updates, changes nothing: the back arrow is / for Updates and /settings for the other part screens"
    - "On the laptop stack Clear all sits on the same line as the Updates part title, inside the Updates part head; on the Updates screen it still sits at the right end of the page heading's line"
    - "The Demo's My activity is unchanged: Confirmed, Disputed and Ended, no Updates part; demo_e2e_test.go and demo_contract_test.go pass unchanged"
  artifacts:
    - path: internal/api/handlers/activity.go
      provides: "activityShownParts (Updates alone on part=updates, else all four with Updates first), the from constants, activityListHref, the Updates hub Href with &from=activity, activityBackHref"
    - path: internal/api/handlers/auth.go
      provides: "Profile makes the Updates read on every screen and picks the part screen back arrow through activityBackHref"
    - path: internal/api/handlers/demo_activity.go
      provides: "the Demo drops the Updates part with its own filter"
    - path: web/templates/profile.html.tmpl
      provides: "the restored hub row count or {N} new tag"
    - path: web/static/css/updates.css
      provides: "the absolute Clear all rule scoped to the Updates screen, and the laptop stack head grid putting Clear all on the title line"
  key_links:
    - from: internal/api/handlers/activity.go
      to: web/templates/profile.html.tmpl
      via: "the Updates part's Href (/profile?part=updates&from=activity) is the hub row's href; NewCount drives the activity-hub__new tag"
    - from: internal/api/handlers/auth.go
      to: internal/api/handlers/activity.go
      via: "Profile reads r.URL.Query().Get(activityFromParam) and passes it to activityBackHref; the value is compared, never written"
    - from: web/static/js/updates.js
      to: web/templates/profile.html.tmpl
      via: "the x, Clear all and markPartRead find #updates-rows and #updates-clear by id, so they work wherever the Updates part is drawn"
---

# Quick 261207-wgp: My activity shows Updates again

<objective>
Owner, 2026-12-07: "just add the updates to my activity now". This reverses only the Updates half of quick
261117-vuf (whose owner words were "I don't think we need them"); Posted stays gone.

After this: Updates is the first row of the My activity list on the phone (summary and count, as before vuf) and
the first part of the laptop's My activity stack, with its rows, the x on each row and Clear all exactly as the
Updates screen has them now. The bell's See all updates still opens Updates alone (back to Nearby); the Updates
row of the list opens the same screen with its back arrow to My activity. Same on phone and laptop. The Demo is
untouched. No migration, no route, no service or JSON change.

Output: server and template changes plus their Go tests (Task 1), the laptop stack Clear all CSS, node tests and
the full gate (Task 2).
</objective>

<design_calls>
Decided here; the executor builds exactly this.

1. What each screen draws. activityShownParts(parts, current) keeps its name and signature. New rule: when current
   is activityPartUpdates it returns the Updates part alone (as now); for every other screen (the list and the
   Confirmed, Disputed and Ended screens) it returns every part in activityPartSpecs order, which already puts
   Updates first. On the phone a part screen shows only its data-current section (phone.css, unchanged); on the
   laptop every non Updates screen is the stack of four.

2. The Demo stays as it is. demo_activity.go no longer calls activityShownParts. Its existing loop that rewrites
   each part's Href skips any part whose Key is activityPartUpdates (a plain continue), so the Demo list and
   stack keep Confirmed, Disputed and Ended. It keeps mapping part=updates to the list. demo_activity.html.tmpl
   is not touched. The Demo tests must pass unchanged; that is the proof.

3. The read. In Profile (auth.go) the UpdatesService.List read and fillUpdatesPart run whenever updates is not
   nil, on every screen, because every screen now draws the Updates part (owner: "The Updates read is made
   wherever the Updates part is drawn"). areaMissing and the StartAreaLookups call after the page is written
   follow the read unchanged. This is the pre vuf behaviour.

4. Telling the two Updates screens apart. New constants in activity.go next to settingsHref and nearbyHref:
   activityFromParam = "from", activityFromList = "activity", activityListHref = "/profile". In buildActivityPage
   the Updates part's Href is activityPartHref(activityPartUpdates) + "&" + activityFromParam + "=" +
   activityFromList, so the hub row links to /profile?part=updates&from=activity; every other part's Href is
   unchanged. html/template writes the ampersand as &amp; inside href, so rendered HTML assertions look for
   href="/profile?part=updates&amp;from=activity". The bell's See all updates (app_bar.html.tmpl) and the error
   state's Try again link (href="/profile?part=updates", pinned by TestUpdatesPartMarkup) are NOT changed.

5. The back arrow. New pure helper in activity.go, activityBackHref(part, rawFrom string) string, for part
   screens only: part activityPartUpdates with rawFrom exactly equal to activityFromList gives activityListHref;
   part activityPartUpdates with any other rawFrom gives nearbyHref; any other part gives settingsHref. Exact,
   case sensitive match, like parseActivityPart (T-34-30); the raw value is only compared, never written into
   the page. Profile reads r.URL.Query().Get(activityFromParam) and, inside the existing
   `if name := view.CurrentName(); name != ""` block, replaces the inline back choice with
   navBack(activityBackHref(view.CurrentPart, rawFrom)). The list keeps navBack(settingsHref). Both Updates
   screens keep CurrentPart "updates", so data-part="updates", the title Updates, the h1 Updates, the laptop
   heading line Clear all and markPartRead behave identically on both. app-bar.js's arrivedByRedirect compares
   only the value link, so from=activity keeps the history back behaviour; app-bar.js is not touched.

6. The hub row. Restore the pre vuf hub row markup verbatim (git show b50f0df8^:web/templates/profile.html.tmpl):
   inside `{{if .ShowCount}}`, `{{if and (eq .Key "updates") .NewCount}}<span class="activity-hub__new">{{.NewCount}} new</span>{{else}}<span class="activity-hub__count">{{.Count}}</span>{{end}}`,
   then the unchanged `{{else if eq .Key "ended"}}` branch. The .activity-hub__new CSS is still in updates.css.
   Keep the `{{if ne .CurrentPart "updates"}}` guard around the hub (the Updates screen draws no list).

7. Laptop Clear all. Today the absolute rule for `.activity-part--updates .urow-clear:not([hidden])` in the
   `@media (min-width: 900px)` block of updates.css is not scoped, so on the stack it would float against the
   page. Scope that rule's selector to `main.profile-page[data-part="updates"] .activity-part--updates
   .urow-clear:not([hidden])` (the Updates screen look does not change). For the stack (same media block),
   following the owner's earlier "keep the clear all on the same line as updates": selector root
   `main.profile-page:not([data-part="updates"]) .activity-part--updates`, the head becomes a grid with columns
   minmax(0, 1fr) and auto, align-items center and a column gap of var(--space-sm); the title takes row 1
   column 1, Clear all row 1 column 2 with margin 0, and the line row 2 spanning both columns
   (grid-column 1 / -1). Token values only. The phone is not touched (on the phone the Updates section only shows
   on the Updates screen). No other CSS file changes.

8. updates.js is not expected to change: the x, Clear all and their failure line are bound by id
   (#updates-rows, #updates-clear, #updates-remove-error, #updates-empty), and markPartRead already marks on the
   laptop for any screen and on the phone only when data-part is updates (UI-SPEC B1, B2; existing node tests at
   "My activity on a laptop marks..." and "My activity on a phone marks..."). Task 2 adds node tests proving the
   x and Clear all on the laptop stack; if one fails, fix updates.js minimally and say so in the SUMMARY.

9. Dated notes. Every changed comment and every amended test assertion gets a one line note in the file's style:
   `Amended 2026-12-07 (quick 261207-wgp, owner: "just add the updates to my activity now"): <what changed>.`
   Amend only assertions that pin "Updates is not a row / not in the stack / list has no Updates / no new tag";
   leave every Posted pin of vuf as it is.
</design_calls>

<repo_rules>
Binding on the executor.

- Your only database is p11_wgp_exec. Start with:
  `psql -lqt | cut -d'|' -f1 | tr -d ' ' | grep -qx p11_wgp_exec && { echo "p11_wgp_exec exists, refusing"; exit 1; }; createdb p11_wgp_exec`
  Use it only inline: `env -i PATH="$PATH" HOME="$HOME" DATABASE_URL='postgres://localhost:5432/p11_wgp_exec?sslmode=disable' go test ...`
  (testutil.NewTestDB migrates it; write the address out in full each time). Run `dropdb p11_wgp_exec` at the very
  end. NEVER pinalert_test (the owner's dev database, which the suite truncates), never the live database, never a
  database you did not create. No server is needed; never use ports 8080 or 8090.
- Go web tests: `env -u DATABASE_URL go test ./web/ -count=1`. Script tests: `node --test web/*.mjs`, which has no
  timeout command on macOS, so run it backgrounded and kill it after 120 s, for example
  `node --test web/*.mjs > <your scratchpad>/wgp-node.log 2>&1 & NP=$!; ( sleep 120; kill $NP 2>/dev/null ) & KP=$!; wait $NP; S=$?; kill $KP 2>/dev/null; tail -n 30 <your scratchpad>/wgp-node.log; exit $S`
- No Python anywhere. No images or screenshots in the repo. No em or en dash characters in any prose, comment,
  test string, UI text or commit message. Real buttons, never underlined links.
- Static files are embedded at build time; a rebuild is needed to see CSS or JS changes in a server.
- Low data byte budget: low.html.tmpl does not link updates.css, profile.html.tmpl or updates.js. Do not raise
  the budget test and do not touch any file low.html.tmpl links.
- Check `git status --short` first; other sessions share the repo. Commits are path limited:
  `git add -- <paths>` then `git commit -m "..." -- <paths>`. Every message ends with the exact line
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Never push. Do not edit .planning/STATE.md,
  ROADMAP.md or REQUIREMENTS.md.
- Fix only this: no change to Settings, the bell markup or script, app-bar.js, the Demo template, Posted, the
  service layer, JSON, routes or migrations (next free would be 00035; none is expected).
</repo_rules>

<execution_context>
@~/.claude/gsd-core/workflows/execute-plan.md
@~/.claude/gsd-core/templates/summary.md
</execution_context>

<context>
@.claude/CLAUDE.md
@.planning/quick/261117-vuf-my-activity-becomes-one-settings-row-wit/261117-vuf-PLAN.md
@internal/api/handlers/activity.go
@web/templates/profile.html.tmpl
</context>

<tasks>

<task type="tracer">
  <name>Task 1: End to end, Updates is the first part of My activity again, with its own back arrow</name>
  <files>internal/api/handlers/activity.go, internal/api/handlers/auth.go, internal/api/handlers/demo_activity.go, web/templates/profile.html.tmpl, internal/api/handlers/activity_page_test.go, internal/api/handlers/activity_e2e_test.go, internal/api/handlers/app_bar_e2e_test.go, web/updates_contract_test.go (plus any other internal/api/handlers/*_test.go or web/*_test.go amended under the sorting rule below; list each in the SUMMARY)</files>
  <read_first>
    - internal/api/handlers/activity.go: the header comment, activityPartSpecs, the settingsHref and nearbyHref block, activityPartHref, activityShownParts, parseActivityPart, buildActivityPage
    - internal/api/handlers/auth.go lines 526 to 536 (profileViewModel Parts comment) and 786 to 857 (Profile: the read, Parts, Nav, the back choice, StartAreaLookups)
    - internal/api/handlers/demo_activity.go lines 60 to 96
    - web/templates/profile.html.tmpl lines 34 to 41 (the hub) and `git show b50f0df8^:web/templates/profile.html.tmpl` for the pre vuf hub row
    - internal/api/handlers/activity_page_test.go: the header note, the hrefs check near line 180, TestActivityShownParts
    - internal/api/handlers/activity_e2e_test.go: "the list" subtest (about lines 802 to 870) and the Updates screen test (about lines 940 to 1060), helpers getProfile, getProfileQuery, partSection
    - internal/api/handlers/app_bar_e2e_test.go: TestAppBarCurrentItem
    - web/updates_contract_test.go: TestUpdatesPartMarkup (the hub row block near line 316); `git show b50f0df8^:web/updates_contract_test.go` lines 290 to 296 for the pre vuf hub tag pin
  </read_first>
  <action>
Tests first (watch them fail), then build, per the owner's words "just add the updates to my activity now" and
design calls 1 to 6 and 9.

Go, internal/api/handlers/activity.go: add the three constants and activityBackHref of design calls 4 and 5;
change activityShownParts to design call 1; in buildActivityPage give the Updates part the from Href of design
call 4. Amend the comments that say Updates is not in the list (the header block, the activityPartSpecs comment,
the settingsHref block, the activityShownParts doc) with dated notes. parseActivityPart is not changed.

Go, internal/api/handlers/auth.go (Profile only): drop the CurrentPart condition from the read so it runs whenever
updates is not nil (design call 3); read the raw from value once with r.URL.Query().Get(activityFromParam); in the
part screen block use navBack(activityBackHref(view.CurrentPart, rawFrom)) in place of the inline back choice
(design call 5). Amend the three comments (profileViewModel Parts, the read, the back arrow) and the
StartAreaLookups comment ("only on the Updates screen" becomes wherever the Updates part is drawn). Comments must
not quote the removed condition expression.

Go, internal/api/handlers/demo_activity.go: design call 2. Amend its comments that say the Demo mirrors the real
list's three parts: the Demo keeps Confirmed, Disputed and Ended while the real page lists Updates first.

Template, web/templates/profile.html.tmpl: restore the hub row of design call 6 and amend the line 34 comment
(the list holds Updates, Confirmed, Disputed and Ended; the hub is still not drawn on the Updates screen; the
Updates row opens part=updates&from=activity). Nothing else in the template changes.

Tests (amend per design call 9; add the new ones):
- activity_page_test.go: the hrefs check wants "/profile?part=updates&from=activity" for Updates. TestActivityShownParts:
  "", confirmed, disputed and ended each draw updates, confirmed, disputed, ended; updates draws updates alone.
  New TestActivityBackHref table: (confirmed, "") /settings; (confirmed, activity) /settings; (ended, activity)
  /settings; (updates, "") /; (updates, activity) /profile; (updates, Activity) /; (updates, " activity") /;
  (updates, "activity ") /; (updates, link) /; (updates, activityx) /.
- activity_e2e_test.go "the list": section ids part-updates,part-confirmed,part-disputed,part-ended; drop the
  updates entries from the gone list (keep the posted ones); the hub has 4 rows, Updates first with href
  `/profile?part=updates&amp;from=activity` (the other three keep /profile?part=key), name Updates. The Updates
  screen test: keep every bell address assertion (Updates alone, titled Updates, back to /). Invert the block that
  says the list draws no Updates: GET /profile now holds `id="part-updates"`, `id="updates-rows"` with the 3 seeded
  urow items, `data-part-link="updates"` as the first hub row and `<span class="activity-hub__new">1 new</span>`;
  GET /profile?part=confirmed also holds the 3 urow items (the read runs there too). Add: GET
  /profile?part=updates&from=activity draws part-updates alone, `<h1 class="app-topbar__title">Updates</h1>`,
  `data-part="updates"`, and `<a class="app-topbar__back" href="/profile"`; GET /profile?part=updates&from=Activity
  and &from=link keep the back arrow at `href="/"`. The account with no updates: its list shows the Updates row
  with "No updates yet" and no activity-hub__new.
- app_bar_e2e_test.go TestAppBarCurrentItem: add {"/profile?part=updates&from=activity", "", "Updates", "/profile"};
  keep the bell row {"/profile?part=updates", "", "Updates", "/"}.
- web/updates_contract_test.go TestUpdatesPartMarkup: the hub tag pin returns to the pre vuf form,
  activity-hub__new written exactly once, and in order `{{if ne .CurrentPart "updates"}}`, `<nav class="activity-hub"`,
  `{{if .ShowCount}}{{if and (eq .Key "updates") .NewCount}}`, `<span class="activity-hub__new">{{.NewCount}} new</span>`,
  `{{else}}<span class="activity-hub__count">{{.Count}}</span>{{end}}`.
- Then run the web suite and the WHOLE handlers package below (no -run filter: every real /profile now renders
  the account's own update rows, so tests outside the Activity names, such as withheld_e2e_test.go,
  moderator_e2e_test.go, session_revocation_e2e_test.go, auth_e2e_test.go, legal_e2e_test.go,
  activity_undo_e2e_test.go and places_e2e_test.go, can change). Sorting rule for each failure:
  (a) it pins Updates out of the list or stack (a section count, an ordered part list, a gone list), or it says a
  string from the account's OWN Updates rows (an event line, "From a moderator: ...", "Why: ...") is absent from
  that same account's own /profile list or part screen: expected, amend it with the dated note;
  (b) anything else, including another account's data showing, or an absence on /api/*, the Demo, a public page
  or a different account's page: a real pin, stop and report it; do not weaken it.

Commit (path limited): `feat(quick-261207-wgp): My activity lists Updates first again, with its back arrow to My activity`.
  </action>
  <verify>
    <automated>test -z "$(gofmt -l internal/api/handlers/ web/)" && go build ./... && go vet ./internal/api/handlers/ ./web/ && env -u DATABASE_URL go test ./web/ -count=1 && env -i PATH="$PATH" HOME="$HOME" DATABASE_URL='postgres://localhost:5432/p11_wgp_exec?sslmode=disable' go test ./internal/api/handlers/ -p 1 -count=1 -timeout 40m</automated>
    <automated>grep -c 'activity-hub__new' web/templates/profile.html.tmpl [HEAD=0 EXPECT=1]; grep -v '^[[:space:]]*//' internal/api/handlers/demo_activity.go | grep -c 'activityShownParts' [HEAD=1 EXPECT=0]; grep -v '^[[:space:]]*//' internal/api/handlers/auth.go | grep -c 'view.CurrentPart == activityPartUpdates' [HEAD=2 EXPECT=0]; grep -v '^[[:space:]]*//' internal/api/handlers/activity.go | grep -c 'activityFromList' [HEAD=0 EXPECT>=2]; grep -c 'func TestActivityBackHref' internal/api/handlers/activity_page_test.go [HEAD=0 EXPECT=1]</automated>
  </verify>
  <done>/profile lists Updates first (phone row with summary and count or {N} new; laptop stack part with rows); the read runs on every real /profile screen; /profile?part=updates is Updates alone with back to /; /profile?part=updates&from=activity is the same screen with back to /profile; a wrong from changes nothing; the Demo tests pass unchanged; the commit is in.</done>
</task>

<task type="auto" tdd="true">
  <name>Task 2: Clear all on the laptop stack sits on the Updates title line; node tests; the full gate</name>
  <files>web/static/css/updates.css, web/updates_contract_test.go, web/updates_test.mjs</files>
  <read_first>
    - web/static/css/updates.css: the My activity Updates head rules (about lines 375 to 392) and the first `@media (min-width: 900px)` block (about lines 524 to 557)
    - web/static/css/activity.css lines 405 to 445 (the laptop part grid, the title, the Updates screen title rule)
    - web/updates_contract_test.go: how existing tests read updates.css and the p421 helpers
    - web/updates_test.mjs: load() and its part block (part.data, part.controls, laptop), the td2 tests and their helpers (td2List and the rest), the "My activity on a laptop marks..." test
  </read_first>
  <behavior>
    - On the laptop stack (data-part empty, laptop true, part.controls true, rows not new), an x press removes that li at once and sends one POST /api/updates/dismiss with its id and data-created-at verbatim
    - On the laptop stack, Clear all opens the bell box and Clear sends one POST /api/updates/clear with up_to the largest page id and the first li's created_at; on success the page empties and No updates yet shows
    - On the laptop stack with new rows, the read mark is sent once on load (unchanged behaviour, still passing)
    - On a phone Confirmed screen (data-part confirmed, laptop false) with new rows, no read mark is sent
    - Every absolute positioned rule naming urow-clear in updates.css is scoped to the Updates screen
  </behavior>
  <action>
Tests first, then CSS, per design calls 7 and 8.

CSS, web/static/css/updates.css, inside the first `@media (min-width: 900px)` block only: scope the existing
absolute Clear all rule's selector to the Updates screen (design call 7; its declarations and the
`main.profile-page[data-part="updates"]` position rule stay as they are). Add the stack rules of design call 7
after it, with one comment: Amended 2026-12-07 (quick 261207-wgp, owner: "just add the updates to my activity
now"): on the laptop stack Clear all sits on the Updates part title's line, as on the Updates screen. Token values
only.

Contract test, web/updates_contract_test.go: new TestUpdatesStackClearAll. Read updates.css; for every rule whose
selector names urow-clear and whose body holds `position: absolute`, the selector holds
`[data-part="updates"]`; a rule whose selector holds `:not([data-part="updates"]) .activity-part--updates .activity-part__head`
sets display grid; a rule for the stack's urow-clear sets grid-column 2. A brace scan over the file text is
enough; reuse a helper if the file has one.

Node tests, web/updates_test.mjs: one `wgp: ...` test per behavior line (the CSS line is the contract test), in one
block inserted directly before `test('a page without the bell does nothing'`, using load() with
part.data '' and laptop true and the existing td2 helpers. Existing tests stay unchanged. If a test shows
updates.js misbehaving on the stack, fix updates.js minimally (design call 8) and add it to the commit and the
SUMMARY.

Commit (path limited): `fix(quick-261207-wgp): Clear all on the laptop stack sits on the Updates title line`.

Then the full gate on p11_wgp_exec (below). If it shows a failure caused by Task 1, apply Task 1's sorting rule
and commit any amendment separately (path limited, `test(quick-261207-wgp): ...`). Then `dropdb p11_wgp_exec`. Write
.planning/quick/261207-wgp-my-activity-shows-updates-again/261207-wgp-SUMMARY.md (what changed, test counts, any
deviation, and for the owner's viewing: the phone list's Updates row, the laptop stack's Updates part with Clear
all on its title line, and both Updates screens' back arrows; no live layout was measured in this task) and commit
it path limited.
  </action>
  <verify>
    <automated>go build ./... && go vet ./... && env -u DATABASE_URL go test ./web/ -count=1 && env -i PATH="$PATH" HOME="$HOME" DATABASE_URL='postgres://localhost:5432/p11_wgp_exec?sslmode=disable' go test ./... -p 1 -count=1 -timeout 60m -v > (your scratchpad)/wgp-gate.log 2>&1; S=$?; grep -c -- '--- FAIL' (your scratchpad)/wgp-gate.log; tail -n 40 (your scratchpad)/wgp-gate.log; exit $S  [EXPECT 0 FAIL lines and exit 0; no SKIP line in the log is for an unset DATABASE_URL]</automated>
    <automated>node --test web/*.mjs (backgrounded, killed after 120 s, as in repo_rules): 0 failures</automated>
    <automated>grep -c 'main.profile-page\[data-part="updates"\] .activity-part--updates .urow-clear' web/static/css/updates.css [HEAD=0 EXPECT=1]; grep -c ':not(\[data-part="updates"\]) .activity-part--updates' web/static/css/updates.css [HEAD=0 EXPECT>=2]; grep -c 'func TestUpdatesStackClearAll' web/updates_contract_test.go [HEAD=0 EXPECT=1]; grep -c "test('wgp: " web/updates_test.mjs [HEAD=0 EXPECT>=4]; for f in internal/api/handlers/activity.go internal/api/handlers/auth.go internal/api/handlers/demo_activity.go web/templates/profile.html.tmpl web/static/css/updates.css web/updates_contract_test.go web/updates_test.mjs; do grep -c $'\xe2\x80\x93\|\xe2\x80\x94' "$f"; done [EXPECT 0 for each file changed in this plan; a file whose HEAD count is above 0 must not rise]</automated>
  </verify>
  <done>On the laptop stack Clear all is on the Updates title line and the Updates screen look is unchanged; the x and Clear all work on the stack in node tests; the full Go gate on p11_wgp_exec and every node test pass; the database is dropped; the SUMMARY is committed.</done>
</task>

</tasks>

<threat_model>
## Trust Boundaries

| Boundary | Description |
|----------|-------------|
| browser to server | the part, tab and from values of the /profile address are untrusted |
| server to page | the Updates rows of the signed in account are written into the no-store My activity page |

## STRIDE Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation Plan |
|-----------|----------|-----------|----------|-------------|-----------------|
| T-wgp-01 | Tampering | activityBackHref, Profile (from value) | medium | mitigate | the raw from value is only compared with the constant activityFromList (exact, case sensitive) and never written; the back address is always one of the constants settingsHref, nearbyHref, activityListHref; TestActivityBackHref and the e2e hostile from cases pin it |
| T-wgp-02 | Tampering | the Updates hub row href | low | mitigate | built from activityPartHref and the two constants in buildActivityPage, never from request values; html/template escapes it |
| T-wgp-03 | Information disclosure | Updates rows on the list and stack | medium | mitigate | the read stays keyed by the gate's account id (UpdatesService.List(ctx, acc.ID, ...)); the page keeps Cache-Control no-store; the Demo, which has no account, never draws the Updates part (design call 2) |
| T-wgp-04 | Denial of service | one more List read per /profile load | low | accept | the same bounded read (ActivityUpdatesListSize) the page made before vuf and the bell makes on every poll; the area lookups stay deduplicated by the tried mark |
| T-wgp-SC | Tampering | npm/pip/cargo installs | high | mitigate | this plan installs no package; any install would need the package legitimacy gate and a blocking human checkpoint |
</threat_model>

<verification>
- Go: gofmt clean, go build, go vet, `env -u DATABASE_URL go test ./web/ -count=1`, and the whole suite on p11_wgp_exec with 0 failures.
- Node: `node --test web/*.mjs` with 0 failures.
- Demo: demo_e2e_test.go and demo_contract_test.go pass with no edits.
- Grep gates above at their EXPECT values.
</verification>

<success_criteria>
- The phone My activity list shows Updates first with summary and count or {N} new; the laptop stack shows the Updates part first with rows, x and Clear all.
- The bell's See all updates opens Updates alone with back to Nearby; the list's Updates row opens Updates alone with back to My activity.
- The Updates read runs wherever the Updates part is drawn.
- The Demo's My activity is unchanged.
- Two feature commits and the SUMMARY commit, path limited, with the exact trailer; nothing pushed; p11_wgp_exec dropped.
</success_criteria>

<output>
Create `.planning/quick/261207-wgp-my-activity-shows-updates-again/261207-wgp-SUMMARY.md` when done
</output>
