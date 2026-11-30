---
quick_id: 261130-w8x
slug: the-main-search-box-finds-people-too
status: complete
date: 2026-11-30
subsystem: people search, Nearby top bar search
tags: [search, people, combobox, privacy]
requires: [Phase 9 public profiles]
provides: [GET /api/people?q=, people in the Nearby search box]
key-files:
  created:
    - internal/service/people_search.go
    - internal/api/handlers/people_search.go
    - internal/store/people_search_test.go
    - internal/service/people_search_test.go
    - internal/api/handlers/people_search_e2e_test.go
  modified:
    - internal/store/queries/people.sql
    - internal/store/sqlc/people.sql.go
    - internal/service/people.go
    - internal/api/router.go
    - internal/api/people_gate_test.go
    - internal/api/handlers/swagger_test.go
    - internal/api/handlers/legal_e2e_test.go
    - docs/docs.go
    - docs/swagger.json
    - docs/swagger.yaml
    - web/templates/legal_body.html.tmpl
    - web/templates/place_search.html.tmpl
    - web/static/js/map-tools.js
    - web/static/css/feed.css
    - web/place_search_typing_test.mjs
    - web/map_tools_contract_test.go
    - web/search_follow_ups_contract_test.go
    - web/labels_contract_test.go
decisions:
  - "Route is GET /api/people?q= (collection path), so a person named search keeps their profile"
  - "No migration and no index: the query filters public live accounts and stops at 5"
  - "Policy date and CurrentTermsVersion stay at 23 November 2026"
actuals:
  tokens: 20500
  tasks: 2
  commits: 3
plan_head_before: db1b7dd32c5bf76213328dcbbb8abf2da13384b6
plan_head_after: 65651dde629c43dd9c529bf9bb0fcfebd3168bcd
---

# Quick 261130-w8x: the main search box finds people too

The Nearby top bar box now reads "Search places or people". It finds people with a public
profile (by username or a word of their name) through GET /api/people?q= and shows them in a
People group above Places. A text starting with @ asks people only. Choosing a person opens
/u/{username}.

## Commits

| sha | subject |
| --- | --- |
| d5796f16 | feat(quick-261130-w8x): find public profiles by name or username |
| 89918261 | feat(quick-261130-w8x): the Nearby search box finds people too |
| 65651dde | fix(quick-261130-w8x): Enter and the last place failure keep the person rows |

## What was built

- Server: `SearchPublicPeople` (public, username clear, not deleted, no block either way, exact
  username then prefix then name word, at most 5, `starts_with` and `strpos`, no LIKE);
  `PeopleService.Search` (trim, one leading @ dropped, spaces collapsed, lowercased, 2 to 40
  characters, Reliable from one batched signals read, never ends a follow); handler
  `SearchPeople` answering exactly `{people:[{username,name,reliable}]}` with no-store, 400 on
  field q, behind the gate and the people read bucket (401 signed out, 429 rate_people_read);
  swagger regenerated (only the new path and two definitions added).
- Policy: "While it is on, anyone signed in can find you by your name or username in search."
- Box: combobox (aria-expanded, aria-controls, aria-activedescendant, arrow keys across both
  groups, Enter chooses, Escape closes). Person rows: letter disc, name in semibold, @username,
  Reliable reporter chip, 44px. With no person row the list looks and reads as before.
- Low data view: it has no top bar search (only the report form's location box), so it is
  unchanged. The Demo draws no search box.

## Gate (at 65651dde, fresh p9_w8x_build_gate, dropped)

- go build ./... and go vet ./...: clean.
- node --test web/*.mjs: 2060 pass, 0 fail.
- go test ./... -p 1 -count=1 -v under env -i: exit 0; 7445 PASS lines (2754 top level),
  0 FAIL, 3 SKIP (TestGeocodeLive, TestOfficialLive, TestScreeningFixture, by design).
- sqlc diff: clean. Gates of the plan: fetch( 2, /api/geocode/place 1, /api/people?q= 1,
  profile link 1, innerHTML 0, low.html.tmpl and low.js unchanged.

## Live check (port 9043, scratch database p9_w8x_build_uat, made up seed people, torn down)

- Signed in by curl as a seeded person. `ra` gave ravi.k and anita.r (both Reliable); `@kiran`
  found new.reporter by the name Kiran Babu; the private profile (Priya Nair, private.one) never
  showed for `priya` or `private`; `a%` gave none; `r` gave 400 on q; signed out gave 401;
  Cache-Control no-store. The Nearby HTML carries the combobox input and the listbox panel.
- Not checked: the look in Mac Safari and the iPhone simulator (grouped list, active row, light
  and dark), and whether "Search places or people" is cut in the phone bar at 390 and 320 with
  and without Back to list. No screenshots were taken.

## Deviations from Plan

1. [Rule 3] Databases are named p9_w8x_build_t1, _uat and _gate (orchestrator naming); there
   was no separate t2 run, the full gate covered ./internal/api/....
2. [Rule 3] Pins amended outside the plan's file list, each with an "Amended 2026-11-30 (owner,
   quick 261130-w8x)" note: web/search_follow_ups_contract_test.go (the two place failure lines
   go through showPlaceLine, still quiet guarded), web/labels_contract_test.go (the 32px search
   disc is exempt from the control radius rule, like the comment disc), and in
   web/map_tools_contract_test.go the window.location ban now allows exactly the one profile
   open, which carries a username and never a place.
3. renderResults still builds the partial match note itself (now aria-hidden), so
   web/address_search_contract_test.go passes unchanged.
4. The disc corner is 16px, not 50%, because the map tools pin treats a 50% radius as a pill.
5. Three new node tests set the map zoom to 5 so the nothing found line is the India wide one.
6. [Rule 1] Found in review: Enter while places were still out, and the last quiet place
   failure, cleared person rows already drawn. Fixed in 65651dde with two node tests.
7. EXPLAIN: Limit, Sort, Nested Loop Anti Join over a Seq Scan on accounts (filter on public,
   not deleted, username clear and the match) and person_blocks_pkey bitmap scans. No index
   added.

## Open items

- Text typed without @ still goes to the place service as today; a name typed with @ stays
  inside Pinalert. The owner may want a Policy sentence about that.
- Policy date and terms version did not move (no test demanded it); moving them asks every
  account to agree again, the owner's call.
- Every typing pause of 2 or more letters spends one token of the per account people read
  bucket (burst 60, 1 a second), shared with profile page loads.
- `gofmt -l internal/` lists 4 files this task did not touch (place_test.go,
  places_e2e_test.go, photon.go, comments_test.go); left as they were.
- Comments that still say "Search a place" in files not touched (app_bar.html.tmpl, nav.go,
  demo_page.go, layout_rules_contract_test.go, moderate_contract_test.go) were left.
- The visual check above, not done.

## Self-Check: PASSED

Files exist; commits d5796f16, 89918261 and 65651dde are on people-search-261130.

## Review

Four findings from the live review, checked one by one. Fix commit d958081e on
people-search-261130.

| # | Finding | Outcome |
|---|---------|---------|
| 1 | draw() wiped the active row when the slower place answer landed after ArrowDown onto a person, so Enter ran a place search | Real, fixed. draw() keeps the active row by the row itself (the person and place buttons are the same nodes across redraws), so the row stays active even when its index moves. Two node tests written first and seen failing: people first, ArrowDown, then places, Enter opens /u/ravi_k; and places first, ArrowDown, then people, Enter picks the place. Typing still clears the active row (setActive(-1) runs before any redraw). |
| 2 | A NUL in q reached Postgres and answered 500 | Real, fixed. normalisePeopleSearch drops control characters other than spaces before the trim and the length check, so a tab still splits words. e2e: ra%00, @ra%00, a NUL around a full username and a BEL inside one all answer 200 with the match and no-store; %00%00 and a%00 answer 400 with the q message. The ra%00 case was seen failing first (500). |
| 3 | The route is GET /api/people?q=, not the asked GET /api/people/search?q= | Kept, owner choice. "search" is a valid username (not in the reserved word lists), so a literal /api/people/search would shadow that person's profile; TestPeopleSearchLeavesTheProfilePathAlone pins it. If the owner wants the spec path: add "search" to reservedExactWords first, then move the route and amend the swagger, gate and contract pins. |
| 4 | At 390px a long name beside the Reliable chip wraps to four lines (row 132px) | Skipped. A phone only rule putting the chip under the handle was tried and measured in WebKit (a static page loading the worktree CSS, results box 356px wide, not the live server): the long name row went 133 to 110px, but every short name Reliable row went 61 to 86px. Short names are the common case, so the change was backed out. Nothing overflows today. |

Gate on a fresh p9_w8x_fix_gate under env -i, dropped after: node --test web/*.mjs 2062 tests,
2062 pass, 0 fail; go test ./... -p 1 -count=1: 22 packages ok, 7446 tests and subtests pass,
0 fail, 3 skipped (TestGeocodeLive, TestOfficialLive, TestScreeningFixture, which need live
services or a fixture). No sqlc, swagger or migration change.
