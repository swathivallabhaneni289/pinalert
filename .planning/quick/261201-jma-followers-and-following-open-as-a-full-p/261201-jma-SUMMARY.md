---
quick_id: 261201-jma
slug: followers-and-following-open-as-a-full-p
date: 2026-12-01
status: complete
subsystem: people
tags: [followers, following, list-page, search, phase-9]
key-files:
  created:
    - internal/api/handlers/people_list_page.go
    - internal/api/handlers/people_list_page_e2e_test.go
    - web/templates/people_list_page.html.tmpl
    - web/static/js/people-list-page.js
    - web/static/css/people-list-page.css
    - web/people_list_page_test.mjs
    - web/people_list_page_contract_test.go
  modified:
    - internal/store/queries/people.sql
    - internal/store/sqlc/people.sql.go
    - internal/service/people.go
    - internal/api/handlers/people.go
    - internal/api/router.go
    - internal/api/handlers/swagger_test.go
    - docs/docs.go, docs/swagger.json, docs/swagger.yaml
    - web/templates/person.html.tmpl
    - web/static/js/person.js
    - web/static/css/person.css
    - web/person_contract_test.go, web/person_test.mjs
    - web/chrome_contract_test.go, web/labels_contract_test.go
    - web/layout_rules_contract_test.go, web/noise_words_contract_test.go
commits: 2
plan_head_before: 84a6d918
plan_head_after: bdaf5421
actuals:
  tasks: 2
  commits: 2
---

# Quick 261201-jma: Followers and Following open as their own page

The Followers and Following lists are now full pages, /u/{username}/followers and
/u/{username}/following. Each has a heading with the count, a Back to the profile, and a
Search this list box that searches the whole list on the server. Rows load 30 at a time with
a Show more button, and each row has its own Follow or Following button.

## Commits

- dbb5d821 feat(quick-261201-jma): followers and following open as their own page
- bdaf5421 feat(quick-261201-jma): search, show more and follow on the people list page

## What changed

- **API.** GET /api/people/{username}/followers and /following take `limit` and `q`.
  - `limit` is 1 to 50, and 50 when absent. Anything else, 0 included, is a 400 on field
    limit.
  - `q` is normalised like the people search and capped at 40 characters (a 400 on field q
    past that). It matches a username prefix or a word of the name, and while it is set the
    others line is 0.
  - Each row is a FollowListEntryResponse: username, name, reliable, following, can_follow,
    is_you. No id is sent.
  - The Reliable tag comes from one batched LoadReporterSignals call per page.
  - Followers and Following stay as thin wrappers, so the existing callers and tests are
    unchanged.
  - Swagger is regenerated; only these two routes and the new definition changed.
- **Pages.** Both pages are rate gated with PeopleReadPageMiddleware and read the head
  through people.Profile.
  - Every not found cause, including a person you blocked, renders the profile's 404, byte
    for byte.
  - Signed out, they answer the same as the profile.
  - The laptop gets a 640px column with its own Back button, which goes history.back() when
    you came from that profile. The phone is full screen, with the top bar arrow as the
    Back.
- **Profile.** The two count cells are now links with the same ids. A rename rewrites both
  hrefs. openList is removed.
- **Kept, unchanged byte for byte:** people_list_window.html.tmpl and people-list.js.
  Settings still opens Muted people and Blocked people in that window. Their followers and
  following kinds now have no opener.

## Gate

- go build ./... and go vet ./...: clean.
- node --test web/*_test.mjs: 2106 pass, 0 fail.
- Full `go test ./... -p 1 -count=1 -v` on a fresh p9_jma_build_gate: 7461 PASS, 0 FAIL,
  3 SKIP (TestGeocodeLive, TestOfficialLive, TestScreeningFixture, all by design). Log:
  scratchpad ppg/build/go-test.log.
- The databases p9_jma_build_t1 and p9_jma_build_gate were dropped.

## Deviations from Plan

1. **[Rule 1] Database names.** The plan said p9_jma_t1. The orchestrator's names were used
   instead: p9_jma_build_t1 and p9_jma_build_gate.
2. **[Rule 1] Test expectation.** Your own Followers page shows 0, not 1, in TestPeopleListPage.
   The seeded viewer reads New, so the profile's evaluate on touch ends the follow it
   received. The page shows the same count the profile does.
3. **[Rule 3] Contract lists.** Contract lists beyond the planned ones needed entries, each
   with an Amended 2026-12-01 note:
   - chrome_contract_test.go: the new page carries the top bar.
   - labels_contract_test.go: the 40px letter disc is a drawing, not a control.
   - layout_rules_contract_test.go sizeOnlyNamed: .people-page__back is laptop only, with
     one Back at each size.
4. **API order.** The service checks limit and q before it reads the owner. A bad limit on
   an unknown username is therefore a 400, not a 404, which leaks nothing.
5. **Remove all followers.** The button is hidden while a search is set, because it acts
   on the whole list.
6. **Phone heading.** Under 900px the top bar title reads "Followers" and the page heading
   reads "Followers 12". Both are kept, because the count lives only in the page heading.

## Open items

- **Stale wording after the merge with quick 261201-jle.** The confirm box copied into
  people_list_page.html.tmpl still says "Your profile stays on.". Give it whatever wording
  jle gives the window's box.
- **The merge with jle.** If internal/store/queries/people.sql conflicts, merge the .sql by
  hand: keep jle's private flag lines and this task's added lines. Then rerun sqlc generate.
  Never hand resolve people.sql.go. The private flag lines, listOwner and publicFace were
  left byte identical.
- **Owner live check, not run here.** On the laptop in Safari and in the iPhone simulator, as
  voter.b:
  - open Following from the profile and search ravi;
  - use Show more on a long list;
  - follow and unfollow from a row;
  - on your own Followers page, use Remove all followers;
  - check Back at both sizes, and the browser Back.

## Known Stubs

None.

## Threat Flags

None beyond the plan's threat register. T-jma-01 to 04 are mitigated and tested; T-jma-05 is
accepted.

## Self-Check: PASSED

Both commits are on people-pages-261201, and every created file exists.

## Review

Fix commits: 9c5776f5 fix(quick-261201-jma): review fixes, phone rows keep the name, Back keeps
your place; then 55e7e8be, where Back focuses the opened row with a plain focus. The first commit changes four files: the page CSS, the page script, the node test and the
contract test. Tests were written first and failed first: 6 node tests and 1 contract test.

| # | Finding | Outcome |
|---|---------|---------|
| 1 | Blocker: on the phone the tag and the button squeeze the name | Fixed. Under 900px the link is a grid and the tag goes under the name and @username. It wraps when it must. Measured in WebKit on the anita.r row: at 390 the name box is 183px with Follow and 160px with Following; at 320 it is 113px and 90px, against 0px before. The tag's right edge is before the button, and scrollWidth equals the viewport. The laptop row stays 56px. |
| 2 | Safari shows two clear buttons | Fixed. ::-webkit-search-cancel-button and ::-webkit-search-decoration are hidden. type="search" is kept. A WebKit screenshot shows one X. |
| 3 | Back from a profile loses your place | Fixed. A row click replaces this history entry's state with q, the rows loaded, the person and the scroll. No new entry is added. On load the page reads the same rows again, 50 a call, at most 200 rows. It then puts the search back, restores the scroll and focuses the opened row. scrollRestoration is manual. In WebKit and Chromium, with 72 rows and made.up65 opened, Back gives 72 rows, scrollY 3616 and focus on made.up65. After searching lakshmi, Back gives "lakshmi" in the box and 1 row. The no-store header is left alone, because the profile shares it. |
| 4 | The dark box follows only the device | Fixed with the three-part pattern from person.css. WebKit, all four combinations: the light theme gives white on white; the dark theme gives rgb(22,24,28) on rgb(11,13,16). |
| 5 | aria-pressed with changing words | Fixed. aria-pressed is gone. The state is kept in data-following, so unfollow still works. |
| 6 | "Your profile stays on." | Left for the merge with 261201-jle. It is still true on this branch. Use jle's wording for the window's box. |
| 7 | "@" alone counts as a search | Fixed. The client now normalises the box as the server does: drop control characters, trim, drop one leading @, collapse spaces, lower case. "@" sends nothing and keeps the others line. |

Gate on fresh p9_jma_fix_gate under env -i:
- node --test web/*.mjs: 2110 pass, 0 fail.
- go test ./... -p 1 -count=1: 7462 PASS, 0 FAIL, 3 SKIP (the same three live and fixture
  skips).

p9_jma_fix_look and p9_jma_fix_gate were dropped. The scratch server on 9065 was stopped.

Still open:
- The iPhone simulator check was not run. Driving simulator Safari needs safaridriver on a
  second port, and this run was limited to one port. Checking ravi.k's Followers and your own
  Following at phone width in the simulator stays in the owner's live check. Playwright WebKit
  at 390 and 320 is the only evidence so far.
- 55e7e8be drops `preventScroll` from the focus on Back. The focus now scrolls only when the
  opened row is out of view. On this page the window scrolls on the phone too: no phone.css
  scroller applies to .app-content. After that commit, node --test web/*.mjs gave 2110 pass,
  0 fail, and go test ./web/ passed. The full Go gate above ran before the commit.
