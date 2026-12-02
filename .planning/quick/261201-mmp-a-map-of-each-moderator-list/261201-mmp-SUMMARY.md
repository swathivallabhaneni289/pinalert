---
quick_id: 261201-mmp
slug: a-map-of-each-moderator-list
status: complete
base: 4551a868
commits: [00e416e2, 66cc3ee8, d7bf8601, 2da48d8c, 650d3843, fbb28578, f5ce3b66, 3ac35bb9, a19b109f]
completed: 2026-12-02
---

# Quick 261201-mmp: a map of each moderator list

Each of the six report lists on /moderate (Flagged by people, Flagged by word check, Flagged
comments, Asked to look again, Not checked yet, Removed) has a 44px map button in its head. It
shows that list as main map pins in place of the list (`show=map` in the address), and a pin
opens the report's item with Keep and Remove. Phone and laptop alike.

## Commits

- 00e416e2 plan
- 66cc3ee8 moderator rows carry the report's place (first build agent, cut off after this)
- d7bf8601 the place rule from the review: a report nobody can see gives only its 1 km place;
  absent keys; e2e over review, pending, asks, removed and a Keep answer
- 2da48d8c the client: button, mod-map.js, pins, labels, dashed approximate edge, no place
  line, CSS, node and contract tests, docs/MODERATION.md
- 650d3843 the pin focus ring sits 5px out, clear of the dashed edge
- fbb28578 three older moderator tests allow lat, lon and approximate (they failed since 66cc3ee8)
- f5ce3b66 pins named and opening on Enter from the first draw; first in the list on top
- 3ac35bb9 map ink in dark mode, border box badge, no empty box on a failed map, hover only
  where a pointer hovers
- a19b109f an ended report past the 7 day Ended window gives only its 1 km place

## The place rule

- live (active, disputed): the stored point, as View on the map shows it
- ended and still public (resolved, past) inside the 7 day window of See the ended report:
  the past view's point, Rescue blurred to about 1 km
- view none (held, hidden by flags, removed), expired 7 days ago or more, or resolved with a
  closure that old (Focus's two cuts), and any other view slug: `CoarsePoint` centre for
  every category, `approximate: true`
- `HasPlace` false sends no `lat`, `lon` or `approximate` key, never 0,0

## Review fixes (continuation 2026-12-02)

1. Privacy: view none is now coarse for every category. Pinned by a held flood report e2e,
   which failed first with the exact point and then passed.
2. The e2e reads lat and lon from review, pending, asks, removed and a Keep answer. The fixtures
   have different lat and lon (17.3851, 78.4867 and 19.0760, 72.8777), and the coarse guard
   checks each coordinate.
3. `HasPlace` is on the record and the row. An internal handler test marshals a row without a
   place and finds no key. Under the map the client shows "1 report has no place." or
   "N reports have no place.", and "No places to show." in place of an empty map.

## Review fixes, round 2 (2026-12-02, after the live look at fbb28578)

1. First draw (important): `draw()` now fits the view before any pin goes on, and the name,
   `data-mod-map-pin`, keys and focus label go on in the marker's `add` event, so they attach
   whenever Leaflet adds the pin. `focusPin` reads `getElement()` when called. The node fake
   Leaflet now adds no marker before a view, like the real one; three older tests and two new
   ones (first show and lazy load, Enter and Space) failed first.
2. Stacking (medium): each pin's `zIndexOffset` is `(total - rank) * 1000` and `riseOffset`
   `(total + 1) * 1000`, so the first in the list is on top and a hovered pin over all.
   Live: pin 17 is on top at its centre at 1440, 1100 and on the phone, where a tap at its
   spot opens report 17. Pins 21, 20 and 7 are still under 17 at the fitted zoom (they share
   its cell centre or sit within a pin of it); grouping on zoomend was not built.
3. Dark mode (medium): new fixed token `--color-map-ink: #1A1D21` in main.css (beside
   `--color-pin-edge`, the basemap is light in both themes) for the dashed approximate edge and
   the pin focus ring. No halo: a rounded halo trips the no fully rounded control rule and
   a box shadow on the badge would wipe the pin shadow. Forced colours rules unchanged.
4. Failed map (nit): `onMapState('failed')` hides the canvas; `renderMap` shows it again on
   the next show. The line is now "Couldn't load the map." (no Try again, there is no retry
   control; the map button retries).
5. Sticky hover (nit): `.mod-map-toggle:hover` sits in `@media (hover: hover)`.
6. Privacy (important): `moderationPlace` takes `expiresAt`, `closureAt` and `now` and copies
   Focus's cuts (expired at or before now minus `HistoryWindow`; resolved with
   `ClosureOf(...).At` not after it), read from the votes `buildRows` already loads, only for
   view resolved. The switch is explicit with a coarse default. `TestMmpEndedPastTheWindow`
   (ended 1 hour ago exact, 8 days ago coarse; resolved 1 hour ago exact, closure 8 days old
   coarse; flagged row and Find) failed first with the exact point.
7. Stale text (nit): the e2e header states the current rule; the plan's place rule has one
   line pointing here.
8. Forced colours anchor (nit): `.mod-map__badge` is `box-sizing: border-box` (live: 44px).

## Deviations

- The first build agent's 66cc3ee8 broke three older handler tests (key allow lists, and a ban on
  "map.js" that matched mod-map.js). The full gate found them; fbb28578 amends them.
- The round2 docs contract forbids the name `CoarsenFinishedRescue` in docs/MODERATION.md, so
  the doc says "the past view's own blur" (d7bf8601 alone fails that web test; 2da48d8c fixes it).
- Swagger: the moderator routes are not in the public spec, so the fields are documented on
  `modPlaceJSON` and in docs/MODERATION.md. `swag init` into scratch matches docs/ (docs.go
  differs only in the scratch folder's package name).

## Gate (at fbb28578)

go build, go vet, sqlc diff clean; swag regen matches; node --test web/*.mjs 2128 pass 0 fail;
go test ./web/ ok; go test ./... -p 1 -count=1 on a fresh p9_mmp_gate under env -i, TZ=UTC:
7473 pass, 0 fail, 3 skip (TestGeocodeLive, TestOfficialLive, TestScreeningFixture, the network
ones), exit 0. p9_mmp_e2e and p9_mmp_gate dropped. No server started.

## Gate (at a19b109f)

node --test web/*.mjs: 2131 pass, 0 fail. go test ./... -p 1 -count=1 on a fresh
p9_mmp_fix_gate under env -i, TZ=UTC: 7474 pass, 0 fail, 3 skip (TestGeocodeLive,
TestOfficialLive, TestScreeningFixture), exit 0. Live check on port 9117 against a seeded
p9_mmp_fix_live (WebKit 1440 light, 1100 dark, Chromium 1440 dark, WebKit phone 390 dark with
touch, Chromium with Leaflet aborted): 19 of 19 checks pass, no page errors. Server stopped;
p9_mmp_fix_red, p9_mmp_fix_live and p9_mmp_fix_gate dropped. Script:
/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/mmp/fix/live.js

## Not done

- The phone was checked in Playwright WebKit only, not the iPhone simulator, which has
  differed before. The forced colours 44px anchor is pinned by contract, not looked at live
  in forced mode. The owner's visual check is still to do.
- Pins 21, 20 and 7 still sit under pin 17 at the fitted zoom, and keyboard focus does not
  raise a pin (hover does). Cheap follow up: on focus `marker.setZIndexOffset((total + 1) *
  Z_STEP)`, on blur back to the rank value. Grouping pins on zoomend was not built.
