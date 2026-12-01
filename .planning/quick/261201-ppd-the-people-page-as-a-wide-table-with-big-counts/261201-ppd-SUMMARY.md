---
quick_id: 261201-ppd
slug: the-people-page-as-a-wide-table-with-big-counts
date: 2026-12-01
status: complete
branch: people-table-261201
plan_head_before: 73990279
plan_head_after: 711f1205
actuals:
  tasks: 6
  commits: 3
commit_list:
  - 0b499ee9 plan
  - d509fbe3 tests (failing first)
  - 711f1205 the build
key-files:
  modified:
    - internal/api/handlers/people_list_page.go
    - web/templates/people_list_page.html.tmpl
    - web/static/css/people-list-page.css
    - web/static/js/people-list-page.js
    - internal/api/handlers/people_list_page_e2e_test.go
    - web/people_list_page_test.mjs
    - web/people_list_page_contract_test.go
    - web/layout_rules_contract_test.go
---

# Quick 261201-ppd: the people page as a wide table with big counts

The owner picked prototype A for the laptop Followers and Following page and said "A looks
good but rating is looking off". A is built for real without the Rating column: the
Reliable reporter tag sits right after the name.

## What changed

- **Head row (laptop):** Back, whose list (initial circle, name, @username), the two cell
  count switch, and Search this list at the right end, with a line under the row. The page
  uses the full content width with the profile margins (20px top, 24px sides).
- **Count switch:** Followers is always the left cell and Following the right one. Each cell
  is a big number over a small word, 64px tall, in one 10px box. The current cell is the
  page h1 (`#people-page-title`, visible) with a 3px bar under it and a bold word. The other
  cell (`#people-page-other`) is a real link to the other list. The two cells are written
  once each (`people_page_current_cell`, `people_page_other_cell`) and placed by the switch.
  The pinned spans are styled by position (`> :first-child`, `> :last-child`).
- **Words:** the handler passes Name (or the username), Initial, both counts and the
  profile's own words, so 1 follower reads "1 Follower". Each cell carries its singular and
  plural word as `data-word-one` and `data-word-many`. The page title and top bar keep the
  list name ("Followers").
- **Redraw:** on your own page, Follow and Unfollow redraw both cells from the server's
  counts and words. Remove all sets the Followers cell to 0 with the plural word.
- **Rows:** one bordered card with 12px corners and 60px rows. There is no column header row
  and no Rating column. The name line holds the name, then the tag, and wraps the tag under
  the name only when the line is too narrow. The card is not drawn for the empty and error
  states, which sit in their own box.
- **Phone:** the whole screen layout stays. The person line and the two cells (full width
  halves) sit above the search. The tag's words may wrap inside the chip under 900px.
- **Dropped:** the 640px column, `.people-page__title`, `.people-page__whose` and the phone
  grid that put the tag under @username, each with its pin.

## Deviations

- **[Rule 1, bug] html/template reads `data-one` as an event attribute.** It strips the
  `data-` prefix, sees `one`, which starts with "on", and JSON-quotes the value
  (`data-one="&#34;Follower&#34;"`). The e2e order check caught it. The attributes are now
  `data-word-one` and `data-word-many`. Fixed before the build commit.
- **Head circle:** reuses `.people-page__disc` with a size rule (`.people-page__who
  .people-page__disc`) that has no radius of its own, so the existing 50 percent disc
  exemption in labels_contract_test.go covers it. No new exemption was needed.
- **Column header row dropped (my call, as allowed):** with Rating gone it would hold only
  the word "Person".
- **Pins amended** with "Amended 2026-12-01 (owner, quick 261201-ppd)":
  TestPeopleListPageTemplate, TestPeopleListPageCSS and TestPeopleListPageReviewCSS. New
  pins: TestPeopleListPageSwitchTemplate and TestPeopleListPageSwitchCSS.
  `.people-page__cell` was added to the 44px touch list (64px tall).
- Not done: the ledger file in .git and the state, roadmap and requirements verbs. The
  task forbids touching any .git folder, and a quick task has no plan count.

## Live check (scratch copy, port 9103, database p9_ppd_live, made up people)

WebKit, measured:

- **No overflow** (document and head) at 1440, 1100, 1000, 900, 390 and 320.
- **Long head name** (43 characters): ends in an ellipsis at 900, 1000 and 1100. The search
  wraps to its own line at 900 and 1000, and stays on the row at 1100.
- **Short head name:** the search stays on the row from 900.
- **Tag:** 8px after the name on the same line at laptop widths, and wraps under the name only
  when a long name fills the line (seen at 900px with a 55 character name, the row then 87px
  tall, light and dark). On the phone it wraps under a long name only.
- **Cells:** 120 by 64 on the laptop; full width halves on the phone (178 and 179 at 390,
  143 and 144 at 320).
- **Dark and forced colours:** checked. In forced colours the current bar is CanvasText and
  the other cell's bars are Canvas, so only one bar shows.
- **As ravi.k on the own Followers page:** start "11 Followers | 1 Following". Unfollow gives
  "0 Following". Follow gives "1 Following". Remove all gives "0 Followers | 1 Following",
  shows the empty state and hides the card.

- **Phone headings (not new):** the phone still shows two h1s, the top bar's "Followers"
  and the cell's "11 Followers". The old page had the same pair, and the task asks for a
  visible h1 cell, so this is not a regression.

## Gate (at 711f1205)

- `go build ./...` ok; `go vet ./...` ok.
- `sqlc diff`: not run, because no query changed.
- `node --test web/*.mjs`: 2113 tests, 2113 pass, 0 fail, 0 skipped.
- `env -i TZ=UTC go test ./web/ -count=1`: ok.
- Full suite: `env -i TZ=UTC go test ./... -p 1 -count=1 -v` on a fresh p9_ppd_gate
  database, exit 0.
  - 22 packages ok, 0 failed.
  - 2782 top level PASS, 0 FAIL (7466 PASS including subtests, 0 FAIL).
  - 3 SKIP, all by design: TestGeocodeLive, TestOfficialLive, TestScreeningFixture.
  - No database test skipped.
- Torn down: the 9103 server is stopped; p9_ppd_red, p9_ppd_live and p9_ppd_gate are
  dropped; the server log and cookie jar are deleted.
