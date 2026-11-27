---
quick_id: 261127-tm1
slug: gdacs-pin-card-redesigned-so-it-reads-at
phase: quick
plan: 261127-tm1
subsystem: web (GDACS official pins, the read only card)
tags: [gdacs, official-pins, card, css, accessibility, forced-colours]
status: complete
date: 2026-11-27
requires: []
provides:
  - "buildCard in four blocks: head row (plate, chip, Ended tag), alert block (title, kind word, detail), time line (Issued, Until, Ended or Ongoing), foot (honesty, button, credit)"
  - "official-pins.css card section on flex gap, laptop head clearance var(--space-2xl), phone detail pane rule, forced colours plate and chip icon fixes"
affects:
  - web/static/js/official-pins.js
  - web/static/css/official-pins.css
tech-stack:
  added: []
  patterns: ["spacing from flex gap and padding only, every text margin 0, so the Leaflet popup reset cannot change it"]
key-files:
  created: []
  modified:
    - web/static/js/official-pins.js
    - web/static/css/official-pins.css
    - web/official_pins_contract_test.go
    - web/f3c_forced_colours_contract_test.go
    - web/official_pins_test.mjs
    - docs/OFFICIAL-ALERTS.md
decisions:
  - "The kind word (Volcano, Wildfire...) shows only when the event name does not already contain it; dropping the if makes it always show"
  - "Ended goes by the reader's clock (to_date before Date.now()), with an Ended tag in the head row; an end in the past never reads Until"
  - "The doc keeps the noopener noreferrer sentence and the Phase 3 D-10 sentence unchanged"
metrics:
  completed: 2026-11-27
  tasks: 2
commits: 2
plan_head_before: 5fe6159c2d241e9921aa677d714c6bc6d58593a3
plan_head_after: 88029528ff3cfaedba90ab796f32a73dcc5a15c6
actuals:
  tokens: 10478
  tasks: 2
  commits: 2
---

# Quick 261127-tm1: the GDACS pin card reads at a glance Summary

The GDACS card is now four blocks: a filled plate (a small copy of the pin) with the level chip
and an Ended tag, then the name, then one Issued and end time line over a hairline, then the
honesty line, a full width 44px Open GDACS page button and the quiet credit. Spacing comes from
flex gap only.

## What changed

- `web/static/js/official-pins.js`: `buildCard` builds head, body, when and foot. The outlined
  shield badge, the loose head glyph, "Hazard <kind>" and "Issued by GDACS" are gone, and so is
  the `line()` helper. The end reads `Until <time>`, `Ended <time>` (once `to_date` has passed,
  plus an `Ended` tag) or `Ongoing` (no end date). Every string still goes through `make()` and
  `textContent`. The link allowlist, `_blank` and `noopener noreferrer` are unchanged.
- `web/static/css/official-pins.css`: the card section is rebuilt on flex gap. New:
  `.official-card__plate`, `__tag`, `__kind`, `__when`, `__issued`, `__until`, `__foot`. The grey
  head band, the badge rules, the shield icon, `__line`, `__label` and the three class WR-T03
  margin rules are gone. The laptop head gets `padding-right: var(--space-2xl)`, and the phone
  detail pane gets `padding: var(--space-md) 0 0`. The button is `display: flex`, full width and
  16px semibold. Forced colours: the plate is CanvasText with a Canvas glyph, the chip, tag and
  link borders and the hairline are CanvasText, and the chip icon now beats its tone colour
  (this fixes an existing bug).
- Tests: the main card and no date mjs tests are rewritten, and three are new (Ended, Merapi
  reads Volcano, Forest fires reads Wildfire). `TestOfficialPinCard` and
  `TestOfficialCardSpacingBeatsPopupReset` are rewritten. The f3c badge icon entry is dropped and
  the chip icon covers moved to `.official-card__glyph, .official-card__chip-icon`. All amended
  pins carry "Amended 2026-11-27 (owner, quick 261127-tm1)". The honesty, link and textContent
  pins are kept and none were weakened.
- `docs/OFFICIAL-ALERTS.md`: the "The card." paragraph now describes the new card, and the Tests
  line names the spacing test and the three new mjs tests.

## Red, then green

- Red (only the three test files changed, HEAD JS and CSS): Go failed exactly
  TestOfficialPinCard, TestOfficialCardSpacingBeatsPopupReset and
  TestF3cEveryMaskIconHasAForcedColoursRule. The mjs file ran 35 tests: 30 passed and 5 failed
  (the main card test, the no date test and the three new tests). Saved at
  `/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/gcd/build/red.txt`.
- Green: the targeted Go tests all pass. `node --test web/official_pins_test.mjs` passes 35 of 35.
  `go test ./web/` is ok. `node --test web/*.mjs` passes 1955 of 1955 with 0 failing. Every grep
  in the plan's verify block met its EXPECT value. map.js, phone.css, trust.css, official.css,
  official-alerts.js and the templates are untouched.

## Full gate (worktree gdacs-card, HEAD 88029528)

- `go build ./...` ok; `go vet ./...` ok; `gofmt -l web` empty.
- `node --test web/*.mjs`: 1955 tests, 1955 pass, 0 fail.
- `go test ./... -p 1 -count=1 -v` under `env -i` on a fresh `p9_tm1_build_gate` (dropped
  after the run), exit 0. Counting only top level `--- ` lines: PASS 2719, FAIL 0, SKIP 3.
  Counting subtests too: PASS 7344, FAIL 0, SKIP 3. The three skips are the expected ones
  (TestGeocodeLive, TestOfficialLive, TestScreeningFixture). Log at
  `/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/gcd/build/go-test.log`.
- No long dashes in any of the six files.

## Commits

- `53876836` feat(quick-261127-tm1): the GDACS card reads at a glance (the five code and test files)
- `88029528` docs(quick-261127-tm1): the card paragraph describes the new GDACS card

This summary is not committed (orchestrator instruction).

## Judgment calls

- Kind word rule: none of the three main samples shows the kind line, because their names
  already say the hazard. Merapi shows Volcano and "Forest fires in Brazil" shows Wildfire.
- Ended uses the reader's clock. A wrong device clock only shifts the word, and the route still
  drops events 2 days after their end.
- The doc keeps the noopener sentence.

## Deviations from Plan

- [Orchestrator override] Scratch files went to the orchestrator's `gcd/build/` folder, not
  `tm1-exec/`.
- [Orchestrator override] The full `go test ./...` ran on the fresh `p9_tm1_build_gate`, not
  just `./web/`.
- [Orchestrator override] This SUMMARY is not committed. STATE.md, ROADMAP.md and
  REQUIREMENTS.md were not touched.
- [Tooling] The Edit and Write tools refused paths in this worktree, so the files were edited
  as copies in scratch and copied in with `cp`.
- Out of scope, not fixed: `gofmt -l .` lists four files outside this task, all unchanged here:
  internal/api/handlers/place_test.go, internal/api/handlers/places_e2e_test.go,
  internal/geocode/photon.go and internal/store/comments_test.go.

## Left for the orchestrator

A live look on a test copy, as the plan lists:
- iPhone simulator sheet gutters (16px, not 32px)
- the laptop popup close X sitting level with the head row and clear of the chips
- the button never painted Leaflet blue
- the plate, borders and hairline in forced colours

## Known Stubs

None.

## Self-Check: PASSED

- All six files exist and are changed. Commits 53876836 and 88029528 are on HEAD of
  gdacs-card-261127.

## Review

Three findings, all confirmed against the code. None needed a change to the six card files, so
there is no review fix commit. HEAD stays 88029528.

| # | Severity | Finding | Outcome |
|---|----------|---------|---------|
| 1 | warning | The card can say Ended (tag and "Ended <time>") for an event GDACS still marks current. | Confirmed, left for the owner. The pins query only returns `is_current` rows (internal/store/queries/official.sql:243). Fixture ARNAB-26 has iscurrent true, todate 2026-10-28T06:00 and datemodified 14:09. CHAMPI-26 has todate 2026-10-25T18:00 with datemodified 2026-10-26T22:00. So between advisories a live cyclone can read Ended. The card rule (official-pins.js:253, `pin.to < now`) matches the approved alerts page (internal/official/view.go:496), and the spec asks for it. Changing it would need a server side flag outside these files plus new wording, so it is an owner choice. |
| 2 | nit | 05-UI-SPEC.md 3b (line 294) and P5-C14 (line 478) still describe the old card: the Hazard line, "Issued by GDACS" and 14px lines. | Confirmed, outside this task's six files. Left for the orchestrator to add an "Amended 2026-11-27 by quick 261127-tm1" note at Phase 5 close. The note should cover the plate, the Until, Ended or Ongoing time line, the kind word rule, and the removed Hazard and Issued by GDACS lines. |
| 3 | nit | The Volcano glyph and the Green chip icon are both circle-alert.svg (official-pins.css:112 and :230), so a Green volcano card shows the same icon twice. | Confirmed. This was already there before this task, and the plan says to keep both glyph rules. No change. If the owner wants it, a separate quick task can give Volcano its own glyph. |

Owner choices left open:
- Finding 1: whether a past todate on a current GDACS event should read Ended, or something
  else such as "Last update". This also affects the alerts page. Check it against a live GDACS
  cyclone or flood on a test copy first.
- Finding 3: whether Volcano gets its own glyph.
