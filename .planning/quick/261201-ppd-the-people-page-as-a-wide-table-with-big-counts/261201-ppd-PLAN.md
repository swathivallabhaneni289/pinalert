---
quick_id: 261201-ppd
slug: the-people-page-as-a-wide-table-with-big-counts
date: 2026-12-01
type: quick
must_haves:
  truths:
    - "Laptop: the Followers and Following page uses the full content width with the profile page margins; one header row holds Back, the person (initial circle, name, @username), a two cell count switch and Search this list at the right end, with a line under the row"
    - "Each switch cell is a big number over a small word; Followers is always the left cell and Following the right; the current cell is the page h1 (visible) with a bar under it and a bold word; the other cell is a real link to the other list"
    - "The handler writes the name, the initial, both counts and the server's singular or plural words (1 Follower, never 1 Followers); nothing is fetched to fill the head"
    - "On your own page Follow, Unfollow and Remove all update both cells, numbers and words"
    - "The list is one bordered card with rows about 60px; there is no Rating heading and no column header row; the Reliable reporter tag sits right after the name on the name line and wraps under it only when the line is too narrow"
    - "Long names end in an ellipsis at 900 to 1100px and the search drops to its own line before anything overflows"
    - "Phone: the whole screen layout stays; the person line and the two count cells (full width halves) sit above the search"
    - "Show more, Remove all followers (own Followers only), the empty and error states, the search clear button and Back keep working; forced colours draw the current cell's bar as a real border"
  artifacts:
    - path: internal/api/handlers/people_list_page.go
      provides: "Name, Initial, both counts and words, the other list's kind"
    - path: web/templates/people_list_page.html.tmpl
      provides: "head row, switch with the h1 cell, card around the rows"
    - path: web/static/js/people-list-page.js
      provides: "name line with the tag, both counts redrawn"
    - path: web/static/css/people-list-page.css
      provides: "wide table layout, switch, phone stack, dark, forced colours; old 640px column, .people-page__title and .people-page__whose dropped"
---

# Quick 261201-ppd: the people page as a wide table with big counts

Owner decision 2026-12-01 on the laptop Followers and Following page (quick 261201-jma):
"instead of keeping it only in the middle of the page can you design it better", "i think you
can show the number of people following better instead of just writing it following 1".
Of three live prototypes the owner picked A, the wide table, and said: "A looks good but
rating is looking off". So A is built for real with the Rating column removed: the
Reliable reporter tag sits on the name line.

## Tasks

1. Tests first (they fail against today's code)
   - e2e `TestPeopleListPage`: the other cell (number, word, href), the name and initial,
     @username on your own page too, and a subject with exactly one follower showing
     `Follower` while the title and top bar still say Followers.
   - node `people_list_page_test.mjs`: the tag is inside the name line; on your own
     Followers page a Follow redraws the other cell's number and word; Remove all writes
     the plural word for 0.
   - Go contract pins amended with "Amended 2026-12-01 (owner, quick 261201-ppd)": the full
     width laptop page, the switch and the h1 cell, the forced colours bar, the name line;
     the 640px column, the phone tag grid, `.people-page__title` and `.people-page__whose`
     pins dropped.
2. Handler: pass Name (falls back to the username), Initial, FollowersCount,
   FollowingCount, the words from service.FollowersWord, the singular and plural words for
   the script, and the other list's kind. `.Word` is the count word of this page's cell;
   the page title and top bar keep the list name.
3. Template: head row (Back, person, switch, search), the card around loading, rows, No one
   matches and the others line. Ids `#people-page-title`, `#people-page-word`,
   `#people-page-count` stay on the current cell; the other cell has
   `#people-page-other-count` and `#people-page-other-word`.
4. JS: the name line holds the name and the tag; redrawCount writes both cells from the
   server's words; Remove all sets 0 with the plural word.
5. CSS: as the prototype d2.css, without the Rating column and column header row.
6. Live check on a scratch copy (port 9103, p9_ppd_* database): 1440, 1100, 1000, 900, 390,
   320; light, dark, forced colours; measured overflow, not eyeballed.

## Gate

go build ./... ; go vet ./... ; node --test web/*.mjs ; env -i go test ./web/ -count=1 ;
env -i go test ./... -p 1 -count=1 -v on a fresh p9_ppd_gate database with pass, fail and
skip counts.
