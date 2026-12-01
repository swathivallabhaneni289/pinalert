---
quick_id: 261201-juk
slug: the-reporter-picture-and-name-sit-at-the
date: 2026-12-01
type: quick
base: 9aa1ceaa
autonomous: true
files_modified:
  - internal/store/queries/reporter_names.sql
  - internal/store/sqlc/reporter_names.sql.go
  - internal/service/report.go
  - internal/service/feed.go
  - internal/service/historyread.go
  - internal/service/reportername.go
  - internal/service/reportername_test.go
  - internal/service/feed_test.go
  - internal/demo/memquerier.go
  - internal/demo/reportername_test.go
  - internal/api/handlers/reports.go
  - internal/api/handlers/reporter_name_test.go
  - docs/docs.go
  - docs/swagger.json
  - docs/swagger.yaml
  - docs/TRUST-MODEL.md
  - web/static/js/trust.js
  - web/static/js/map.js
  - web/static/css/trust.css
  - web/reporter_head_test.mjs
  - web/reporter_head_contract_test.go
  - web/trust_profile_link_contract_test.go
must_haves:
  truths:
    - "A live report whose reporter's profile opens for the reader (the exact cases where reporter_profile_path is sent today) also carries reporter_name: the reporter's display name, or no key when they have none"
    - "reporter_name is never sent without reporter_profile_path: not for your own report, an anonymous, deleted, private, pending, blocking or moderator only author, and never on a finished view (D-20)"
    - "The report card (laptop bubble, laptop full report panel, phone report page) no longer has the See this reporter row; the top of the card is one line: the letter disc, the name in semibold, @username quieter, and the whole line is one 44px link to /u/{username}"
    - "With no profile path the card shows no line at all, exactly where today it shows no row; the Demo cards show no line"
    - "The reliability words stay once, in the trust state line where they are today; the top line carries no Reliable words"
    - "Confirm and Dispute sit no lower than today (the line replaces the row's height, it does not add to it); the Activity page's See this reporter row is unchanged"
  artifacts:
    - path: internal/store/queries/reporter_names.sql
      provides: "DisplayNamesByAccountIDs: id and display_name for a batch of account ids, not deleted, name not null"
    - path: internal/service/reportername.go
      provides: "loadReporterNames: names only for the accounts loadProfilePaths returned"
    - path: web/static/js/trust.js
      provides: "setReporterHead(target, path, name), exported on PinalertTrust; setProfileLink kept for Activity"
    - path: web/static/js/map.js
      provides: "updatePopupCard calls setReporterHead instead of setProfileLink"
    - path: web/static/css/trust.css
      provides: "a.popup-card__reporter line, disc, name, handle; hover, focus ring, forced colours"
  key_links:
    - from: internal/service/report.go
      to: internal/service/reportername.go
      via: "the feed builder sets ReporterName beside ReporterProfilePath, only when the path is set"
    - from: internal/service/historyread.go
      to: internal/service/reportername.go
      via: "the Focus read passes names through viewInput; buildFinishedView blanks the name with the path"
    - from: internal/api/handlers/reports.go
      to: web/static/js/map.js
      via: "reporter_name, omitempty, read by updatePopupCard"
    - from: web/static/js/map.js
      to: web/static/js/trust.js
      via: "PinalertTrust.setReporterHead(card, report.reporter_profile_path, report.reporter_name)"
---

# Quick 261201-juk: the reporter's disc and name sit at the top of the report card

## Why

Owner, 2026-12-01: "for opening the reporters page it says see this reporter instead of that
maybe we can add the name of the reporter and their profile pic on the top instead having too
many boxes with too much text".

Today the report card (map.js buildPopupCard and updatePopupCard; the laptop bubble, the laptop
full report panel and the phone report page share it) ends its trust card with a "See this
reporter >" row, drawn by PinalertTrust.setProfileLink(card.trust, report.reporter_profile_path)
at map.js:1614. The server sends only the path, no name.

## The change

1. Server: send reporter_name beside reporter_profile_path, under exactly the same rule (the path
   query stays the only gate; the name is read only for the accounts it returned).
2. Card: drop the row from the card; draw one post style head line as the first thing in the
   card body, above the pills row: letter disc, name in semibold, @username quieter, the whole
   line one 44px link to /u/{username}.

Decisions made here (Claude's discretion; say so in the SUMMARY so the orchestrator can flip them):

- No path means no name is known, so no line is drawn (not a disc without a link). That is the
  "follow exactly the same data and rules the row uses today" case: anonymous, deleted, private,
  pending, blocking, moderator only, your own report and every finished view all get no path and
  so no line. Do not add any other name source.
- Reliable shows once. The trust state line keeps its reporter words exactly as today (D-20: the
  trust block reads the same everywhere); the head line carries no Reliable chip, because a
  second copy is the "too much text" the owner named.
- The name is the display name; with no display name the semibold part shows the username (the
  people search fallback in map-tools.js renderPeople).

Out of scope, do not touch: people.sql and PublicProfilePathsForViewer (quick 261201-jle owns the
people queries and the private profile flag), the followers and following pages (261201-jma),
setProfileLink itself and its Activity use (activity.js:97), the trust-panel__profile CSS, the
f3c chevron pin, the trust block, the feed rows, the My votes path (service auth.go and handlers
auth.go), the Open full report row, the pills row.

## Ground rules for the executor

- Work only in /Users/swathivallabhaneni/code/pinalert/.claude/worktrees/reporter-head (absolute
  paths, or `(cd ... && ...)`). If Write or Edit refuses a path there, edit a copy in your
  scratchpad and cp it in. Never touch the main checkout or other worktrees, never write in a
  .git folder, never push, merge, rebase or stash.
- Databases: only fresh local ones named p9_juk_* (refuse if one exists:
  `psql -lqt | cut -d'|' -f1 | grep -qw <db> && echo EXISTS`), dropped at the end. Never
  pinalert_test, pinalert, p9_owner_uat, p9_owner_uat2 or any remote database. Tests and
  migrations under env -i PATH="$PATH" HOME="$HOME" TZ=UTC
  DATABASE_URL=postgres://localhost:5432/<db>?sslmode=disable, migrations with `go run ./cmd/migrate`.
- Port: only one the orchestrator names in the execution brief. Never 8080, 8090, 8784, 8792, or
  8831 to 9065. If none is named, skip the live check and say so.
- No Python. No images in the repo. Commits path limited (`git commit -- <paths>`), subject
  `feat(quick-261201-juk): ...`, last line exactly
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Never commit STATE.md, ROADMAP.md,
  REQUIREMENTS.md or scratch files.
- Wording: no long dashes, few plain words.

## Tasks

<tasks>

<task type="auto" tdd="true">
  <name>Task 1: reporter_name rides beside reporter_profile_path, same rule</name>
  <files>internal/store/queries/reporter_names.sql, internal/store/sqlc/reporter_names.sql.go, internal/service/report.go, internal/service/feed.go, internal/service/historyread.go, internal/service/reportername.go, internal/service/reportername_test.go, internal/service/feed_test.go, internal/demo/memquerier.go, internal/demo/reportername_test.go, internal/api/handlers/reports.go, internal/api/handlers/reporter_name_test.go, docs/docs.go, docs/swagger.json, docs/swagger.yaml</files>
  <behavior>
    - DB backed (new file internal/service/reportername_test.go, reusing newRppRig, r.person and r.live from reporterpath_test.go exactly as TestReporterProfilePath calls them, without editing that file): a public clear reporter with display_name 'Ravi Kumar' (set by UPDATE accounts SET display_name) gives the viewer a live view with ReporterProfilePath "/u/ravi.k" and ReporterName "Ravi Kumar", both in the Nearby read and in the Focus read.
    - The same reporter with display_name NULL gives the path and an empty ReporterName.
    - The viewer's own report carries ReporterName "". Over every view the Nearby and Focus reads return in this test, ReporterName != "" implies ReporterProfilePath != "" (one invariant keyed on the path; do not re-test the private, pending or blocking gate here, because quick 261201-jle is changing the private case and owns reporterpath_test.go).
    - TestFinishedViewsCarryNoReporterName (sibling of TestFinishedViewsCarryNoProfilePath, in the new file): every finished view (Focus and Past) carries ReporterName "" even when the reporter has a display name.
    - handlers: reportViewToResponse with ReporterProfilePath "/u/ravi.k" and ReporterName "Ravi Kumar" marshals "reporter_name":"Ravi Kumar"; a zero ReportView marshals no reporter_name key.
    - Demo: memQuerier.DisplayNamesByAccountIDs returns no rows, so no Demo report carries a name.
  </behavior>
  <action>
Tests first: write the behaviour cases above, run them on a fresh p9_juk_t1 database and see them fail to compile or fail (ReporterName does not exist yet). Then:

Query: new file internal/store/queries/reporter_names.sql with one query, `-- name: DisplayNamesByAccountIDs :many`, selecting id and display_name from accounts where id = ANY(sqlc.arg(ids)::bigint[]) and deleted_at IS NULL and display_name IS NOT NULL. Its comment says it is read only for the accounts PublicProfilePathsForViewer already returned, so it adds no rule of its own. Do NOT edit people.sql (owned by quick 261201-jle). Run `sqlc generate` (sqlc v1.31.1 is on PATH) and check `git status` shows only the new internal/store/sqlc/reporter_names.sql.go; if any other generated file changes, stop and report.

Service: add `DisplayNamesByAccountIDs(ctx context.Context, ids []int64) ([]sqlcgen.DisplayNamesByAccountIDsRow, error)` to service.Querier (report.go:479, beside PublicProfilePathsForViewer, with a one line comment). Add a one method stub returning nil, nil to the two fakes of that interface: internal/demo/memquerier.go (comment: the Demo has no people profiles, beside its PublicProfilePathsForViewer stub) and the fake in internal/service/feed_test.go; if `go vet ./...` names another fake, stub it the same way and list the file in the SUMMARY. New file internal/service/reportername.go with loadReporterNames(ctx, q interface{ DisplayNamesByAccountIDs(...) }, paths map[int64]string) (map[int64]string, error): it asks only for the account ids that are keys of paths, returns nil when paths is empty (no query), and maps id to display name. In feed.go add `ReporterName string` to ReportView right after ReporterProfilePath, with a comment: the reporter's display name, set only beside ReporterProfilePath and under the same rule, viewer dependent like it, never inside Trust (D-04, D-12), empty on every finished view (D-20). Insert it after the ReporterProfilePath line and leave the comment above that line untouched (261201-jle may edit it).

Feed builder (report.go): after loadProfilePaths at ~1068, call loadReporterNames with that map; at ~1161 inside `if !isOwn`, set ReporterName to names[*reporterID] only when the path just set is not empty. Focus read (historyread.go ~545): inside the same live view branch, load the names after rc.profilePaths; add a ReporterNames map to viewInput beside ProfilePaths; baseView (~334) sets ReporterName from it only when profilePath is not empty; buildFinishedView (~377) blanks ReporterName on the line after `v.ReporterProfilePath = ""`. Do not touch service auth.go (My votes, Activity, out of scope).

Handler: in internal/api/handlers/reports.go add a `ReporterName string` field with json tag `reporter_name,omitempty` and example `Ravi Kumar` right after ReporterProfilePath, with a comment (same rule as the path, display only), and map it in reportViewToResponse (~390). Run `swag init -g internal/api/router.go -o docs` (the Makefile swag target) if swag is on PATH and keep the docs diff to the new field only; if swag is missing, say so in the SUMMARY and leave docs/ untouched.

Commit: `feat(quick-261201-juk): reports carry the reporter's name beside the profile path`.
  </action>
  <verify>
    <automated>createdb p9_juk_t1 (refuse if it exists); env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL=postgres://localhost:5432/p9_juk_t1?sslmode=disable go run ./cmd/migrate; the same env -i go test ./internal/service/ ./internal/api/handlers/ ./internal/demo/ -run 'ReporterName|ReporterProfilePath|FinishedViewsCarryNo|ReporterPath|Demo' -count=1 -p 1 -v passes; go build ./... and go vet ./... ok; dropdb p9_juk_t1</automated>
  </verify>
  <done>Live views with a profile path carry the display name; nothing else carries a name; finished views carry none; the JSON key is reporter_name with omitempty; `git diff --quiet 9aa1ceaa -- internal/store/queries/people.sql internal/store/sqlc/people.sql.go internal/service/reporterpath_test.go internal/service/auth.go` exits 0; one commit.</done>
</task>

<task type="auto" tdd="true">
  <name>Task 2: the card's top line replaces the See this reporter row</name>
  <files>web/static/js/trust.js, web/static/js/map.js, web/static/css/trust.css, web/reporter_head_test.mjs, web/reporter_head_contract_test.go, web/trust_profile_link_contract_test.go, docs/TRUST-MODEL.md</files>
  <behavior>
    - node (new web/reporter_head_test.mjs, copy the fake DOM and module loading harness of web/trust_profile_link_test.mjs): setReporterHead({ body }, '/u/ravi.k', 'Ravi Kumar') draws one a.popup-card__reporter as the FIRST child of body, href '/u/ravi.k', children in order: span.popup-card__reporter-disc (aria-hidden true, text 'R'), then a text span holding span.popup-card__reporter-name 'Ravi Kumar' and span.popup-card__reporter-handle '@ravi.k'.
    - The disc letter follows initialOf: '/u/_ravi.k' gives 'R', '/u/9lives' gives 'L', '/u/__1' gives '_'.
    - An empty, missing or non string name shows the username in the name span.
    - No path, an empty path or a path failing PROFILE_PATH draws nothing and removes an earlier line.
    - The same path and name again keep the same node (a poll never drops focus, as setProfileLink's WR-B02); a new name or path replaces it.
    - The line holds no reporter words (no 'Reliable'), and the module uses no markup sink (no innerHTML, insertAdjacentHTML, textContent =).
    - Go pins (new web/reporter_head_contract_test.go): trust.css has an `a.popup-card__reporter` rule with min-height var(--touch-target-min), text-decoration none, margin 0, a :focus-visible outline and a :hover rule; the disc rule is 32px round with a border; a forced-colors rule gives the disc border-color CanvasText; trust.js exports `setReporterHead: setReporterHead`; map.js contains `PinalertTrust.setReporterHead(card, report.reporter_profile_path, report.reporter_name)`.
  </behavior>
  <action>
Tests first: write web/reporter_head_test.mjs and web/reporter_head_contract_test.go, then amend the map.js pin in web/trust_profile_link_contract_test.go (lines 63 to 64): map.js must contain the setReporterHead call above and must not contain `PinalertTrust.setProfileLink(card.trust` [HEAD=1 EXPECT==0], with the comment `// Amended 2026-12-01 (owner, quick 261201-juk): the card shows the reporter as its top line; the row stays on Activity only.` Leave the activity.js pin, the trust.js setProfileLink pins and web/trust_profile_link_test.mjs unchanged. Run `node --test web/reporter_head_test.mjs` and `go test ./web/ -run 'ReporterHead|TrustProfileLink' -count=1` and see them fail.

trust.js: add setReporterHead(target, path, name) right after setProfileLink and export it on PinalertTrust. host is target.body; the node is kept on target.reporterHead. Reuse PROFILE_PATH; the username is the path without '/u/'. Add a local initialOf with the comment "the rule of service.initialOf" (first a to z letter in upper case, else the first character upper cased), the same duplicate pattern map-tools.js and people-list.js use. The link is an `a` with class popup-card__reporter and the href; the disc span is aria-hidden; the name span gets the trimmed name when it is a non empty string, else the username; the handle span gets '@' plus the username. Every word goes through Pinalert.setText. Insert with host.insertBefore(link, host.firstChild). Keep the same node when path and name match the drawn ones; otherwise remove and redraw; remove on an empty or bad path. The accessible name is the visible words (name, then @username); no extra label. Keep setProfileLink exactly as it is (Activity uses it).

map.js: keep a reference to the body on the card object built in buildPopupCard (~1531; add `body: body` if it is not there). In updatePopupCard replace `PinalertTrust.setProfileLink(card.trust, report.reporter_profile_path);` (map.js:1614) with `PinalertTrust.setReporterHead(card, report.reporter_profile_path, report.reporter_name);` and replace its comment: the reporter's disc, name and @username as the card's top line, a link to their profile, removed when a later read no longer sends the path (quick 261201-juk, owner 2026-12-01; was the See this reporter row of plan 09-09). Nothing else in map.js changes; the shared card means the bubble, the laptop panel and the phone page all get it.

trust.css, next to the `.popup-card__header:not([hidden])` rule (~1440), with a comment naming the quick task: `.popup-card a.popup-card__reporter` (two classes so Leaflet's link colour never wins) display flex, align-items center, gap var(--space-sm), box-sizing border-box, min-height var(--touch-target-min), margin 0 (the body at trust.css:1433 is plain block flow with padding, no flex gap, so margin 0 means the line adds exactly 44px while the removed row took 44px plus its 1px top border: Confirm and Dispute move up 1px), padding 0 var(--space-xs), color var(--color-text), text-decoration none, and a right inset equal to whatever keeps the pills row clear of the bubble's close button (read how the pills row clears `.leaflet-popup-close-button` and give the line the same; if the pills row needs nothing, the line needs nothing). Hover and :focus-visible copy the bodies of the `.trust-card a.trust-panel__profile:hover` and `:focus-visible` rules (~965 to 975). The disc copies `.map-search__disc` (feed.css:722: 32px, 1px var(--color-border), radius 16px, var(--color-surface), label size, semibold, line-height 1) plus flex none. The text part stays one 44px line at 320px wide: min-width 0 and ellipsis on the name and handle so a long name never makes the line taller. Name: var(--font-weight-semibold), var(--font-size-label). Handle: the muted text token the people search handle uses (feed.css .map-search__person-handle), var(--font-size-label). Forced colours: in trust.css's existing forced-colors media block add `.popup-card__reporter-disc { border-color: CanvasText; }`. If web/f3c_forced_colours_contract_test.go then fails because it enumerates bordered classes, add the one entry it asks for and list the file in the SUMMARY; otherwise leave it.

docs/TRUST-MODEL.md:745: change only the sentence about where the link shows: Activity's trust panel shows it as See this reporter, the last row; the report card shows the reporter's disc, name and @username as its top line, with reporter_name sent beside the path under the same rule (quick 261201-juk). Keep the TestFinishedViewsCarryNoProfilePath mention, and run `go test ./internal/service/ -run TrustModelDoc -count=1` (if it needs a database, use a fresh p9_juk_t2 and drop it).

Commit: `feat(quick-261201-juk): the report card shows the reporter's name at the top`.
  </action>
  <verify>
    <automated>node --test web/*.mjs (0 fail; record the pass count before and after) and go test ./web/ -count=1 (PASS)</automated>
  </verify>
  <done>The card has no See this reporter row; with a path it starts with the 44px disc, name and @username link to /u/{username}; with no path it starts with the pills row as today; Activity's row is unchanged (`git diff --quiet 9aa1ceaa -- web/static/js/activity.js web/trust_profile_link_test.mjs` exits 0); one commit.</done>
</task>

</tasks>

## Final gate (after both commits)

- `go build ./...` and `go vet ./...` ok.
- `node --test web/*.mjs`: 0 fail; pass count is the baseline plus the new cases (record both).
- `go test ./... -p 1 -count=1 -v` under env -i on a fresh p9_juk_gate database (createdb,
  `go run ./cmd/migrate`, test, dropdb): FAIL 0, only the skips by design (TestGeocodeLive,
  TestOfficialLive, TestScreeningFixture), exit 0.
- `git diff --name-only 9aa1ceaa` lists only the files_modified paths, plus any fake or the f3c
  list the compiler or a test named (each listed in the SUMMARY), plus the plan and SUMMARY.
  `git diff --quiet 9aa1ceaa -- internal/store/queries/people.sql internal/store/sqlc/people.sql.go
  web/static/js/activity.js web/templates` exits 0.
- Every p9_juk_* database dropped.

## Live check (only if the orchestrator names a port)

A scratch server on that port with a fresh p9_juk_live database, the seedprofiles seed plus one
live report by a public reporter with a display name, read by another signed in person.
Playwright WebKit and Chromium, reduced motion, probe values, no saved screenshots, torn down
after. Take the "before" probe right after Task 1's commit (the card is still the old one) and the
"after" probe after Task 2.

- Laptop 1280x900, pin tap: the bubble body's first child is a.popup-card__reporter, 44px tall,
  href /u/{username}, its right edge clear of the close button; no a.trust-panel__profile in the
  card. The vote block's top relative to the card is the same as before or higher (within 1px),
  and the bubble is no taller.
- Open full report on the laptop and the phone report page at 390x844: the same line at the top.
- Tab to the line: a visible focus ring; Enter opens /u/{username}. Dark theme and forced colours
  (Chromium emulation): the disc border and the words show.
- Your own report and a report by an author with no open profile: no line. The Demo page: no line.

## Output

Write .planning/quick/261201-juk-the-reporter-picture-and-name-sit-at-the/261201-juk-SUMMARY.md
with both commit shas, the node pass counts, the gate result, the discretion choices above, and
any extra file the compiler or a test named.
