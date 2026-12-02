---
quick_id: 261201-mmp
slug: a-map-of-each-moderator-list
date: 2026-12-01
type: quick
base: 4551a868
autonomous: true
files_modified:
  - internal/store/queries/moderation.sql
  - internal/store/queries/reports.sql
  - internal/store/queries/comment_moderation.sql
  - internal/store/sqlc/*.go (regenerated)
  - internal/service/moderation.go
  - internal/api/handlers/moderation.go
  - internal/api/handlers/moderator_map_e2e_test.go
  - docs/MODERATION.md
  - web/templates/moderate.html.tmpl
  - web/static/js/moderate.js
  - web/static/js/mod-map.js
  - web/static/css/moderate.css
  - web/static/icons/map.svg
  - web/static/icons/list.svg
  - web/moderate_map_test.mjs
  - web/moderate_map_contract_test.go
must_haves:
  truths:
    - "Each of the six report list parts (Flagged by people, Flagged by word check, Flagged comments, Asked to look again, Not checked yet, Removed) has a 44px map button in its head, named and titled Show on the map; History, Find a report and Ratings have none; the button is hidden while its list is empty"
    - "Pressing it shows a map of that list in place of the list, and the button becomes a list button named Show the list; the choice is in the address (&show=map), so reload and Back keep it, and Back from an item opened from the map lands on the map"
    - "The map is Leaflet with the MapLibre OpenFreeMap basemap and the OpenStreetMap raster fallback, loaded from the same URLs and SRI hashes as the main page, and only when the button is first pressed"
    - "One pin per report in list order, built like the main map's pin (the category glyph on the severity colour, 44px); People shows the flag total and Comments the number of flagged comments on the report as a small badge; pins at the same spot are shifted in pixels so each stays tappable"
    - "A pin's one line label shows on hover and focus; click, tap or Enter opens that report's item (Comments: the first flagged comment on that report), the same item view a card opens, with Keep and Remove; Tab walks the pins in list order"
    - "The map fits every pin with padding, without animation, never closer than street level; a list with no place to show says so in one line"
    - "Light and dark follow the page tokens (the main page has no dark basemap, so neither does this map); forced colours keep a visible pin edge and focus ring; reduced motion turns off every map animation"
    - "The moderator answers carry lat and lon for each report (and approximate for a blurred one), only on the moderator routes, which still answer 404 to everyone else"
  artifacts:
    - path: internal/service/moderation.go
      provides: "ModerationRow.Latitude, Longitude, Approximate, set in buildRows through CoarsenFinishedRescue"
    - path: web/static/js/mod-map.js
      provides: "window.PinalertModMap: show(holder, pins, onOpen), hide(); lazy loads the map stack"
---

# Quick 261201-mmp: a map of each moderator list

## Why

Owner, 2026-12-01, on the moderator screen: "i think we should add like map option on the
moderator page. if you click the symbol all the flagged reports will be shown there", then
"build it". Today's screen stays as it is; the map is one more way to look at a list.

## The place rule (privacy)

Superseded by commit d7bf8601 and the review fixes in 261201-mmp-SUMMARY.md: a report in no view, and any report past the 7 day Ended window, takes the about 1 km cell centre for every category.

The moderator's View on the map today opens the main page (`/?report=`) for a live report,
which shows the stored point, and the past view (`view=past`) for an ended one, which goes
through `buildFinishedView` and `CoarsenFinishedRescue`: a finished Rescue report sits at the
centre of its precision 6 geohash cell (about 1 km) and every other category stays exact.
A removed, held or hidden report has no View on the map at all.

So `buildRows` gives each row the stored point, then calls the existing
`CoarsenFinishedRescue` with finished set to "not live" (view is neither active nor
disputed). That is the past view's own blur for a finished Rescue report, and the same blur,
never an exact point, for a withheld Rescue report the moderator could not open on the map
before. Every other report keeps its stored point, which the moderator already sees on the
main map when it is live. The blur is not re-derived anywhere. `approximate: true` marks a
blurred row. The comment list's report object takes the same fields from the same builder.

`lat`, `lon` and `approximate` are pointers with omitempty, so a path that does not fill them
sends nothing rather than 0,0. The moderator routes stay behind `requireModerator` and
`modGuard` (404 for anyone else). The moderator routes are not in the public Swagger spec
(no `@Router` on them, `docs/swagger.json` names none), so the fields are documented in the
struct comments and in docs/MODERATION.md; `swag init` into scratch must still match `docs/`.

## Tasks

1. Server (tests first): add `r.latitude, r.longitude` to ReviewQueue, FlagQueue,
   PendingQueue, ReviewAskQueue, RemovedQueue, ReportForModeration and
   CommentReportsForModeration; `sqlc generate`; carry them through `moderationRecord` and
   `buildRows`; add `lat`, `lon`, `approximate` to `modRowJSON` and `modCommentReportJSON`.
   E2E test: the flagged row, Find and the comment's report carry the stored point; a
   finished (and a removed) Rescue report carries `CoarsePoint` and approximate; the author
   and a reader get 404 on the three moderator routes.
2. Client (tests first): the map button in the six heads (template), `mod-map.js` (lazy
   loader with the main page's URLs and SRI as data attributes, pins, labels, keyboard),
   moderate.js wiring (`show=map` in the address through viewHref, readAddress,
   writeAddress, rememberList, goBack and moveOn; button state; pins from the loaded
   list; a pin opens the item with push), moderate.css (map box, pin badge, button,
   forced colours, reduced motion). Two lucide icons, map and list, in the house format.
   Node test with a fake Leaflet: the switch, the address, pins in list order, the counts,
   the same spot shift, pin to item and Back to the map, the empty line. Go contract test:
   the six buttons and no others, the SRI copies match index.html, the CSS rules.

## Comments

A pin is one report; its badge counts the flagged comments on it. Opening it opens the first
of those comments in list order, because a comment item is what the Comments part keeps or
removes; the item view's "1 of N" and its next item after a decision walk the rest.

## Gate

go build ./... ; go vet ./... ; sqlc diff ; swag init into scratch and diff docs/ ;
node --test web/*.mjs ; go test ./web/ -count=1 under env -i ; go test ./... -p 1 -count=1 on
a fresh p9_mmp_gate under env -i with TZ=UTC, then drop it.
