---
quick: 261202-pst
status: complete
branch: profile-stars-261202
base: e33fec55
---

# Quick 261202-pst: profile stars, the ellipsis beside the counts, a laptop Back

## Commits
- f0cfb521 plan
- 8a0a1554 stars from the first rating with a count (service, JSON, Swagger)
- f7aa6d78 ellipsis row, count line, laptop Back (template, CSS, JS, tests)
- 842915db docs (TRUST-MODEL, 09-CONTEXT D-02 and D-21, 09-UI-SPEC)

## What changed
- A. `#person-more` sits in `.person-stats-row` (grid 1fr auto 1fr) right of the counts
  box on laptop and phone. The counts box stays centred (laptop 640.5 of 640, phone 390
  193.5 of 195; at 320 it sits 22px left, with no overflow). Popover and sheet unchanged.
- B1. MayRate unchanged.
- B2. Your rating already stayed drawn while you may rate. Now node tests cover it.
- B3. `DisplayPoints` (stars.go) gives the shown stars from the first counted rating:
  the outcome score with no rating; the CombinePoints half and half mix (no rater
  minimum) with an outcome; the tapped average rounded to half stars for a New
  reporter. `RatingService.Tally` feeds only the profile. The tag, trust panel, follow
  and alerts still read `LoadReporterSignals` with `MinRatersForStars` and five judged
  reports, unchanged. The count is the counted raters, by distinct cell (D-21), so two
  raters in one place read "1 rating". The stars cell shows the count under the number
  ("1 rating", "6 ratings"), else "Stars". JSON `stars_count`. "Not rated yet." is
  hidden while stars show.
- C. `#person-back` (`.person-page__back`, laptop only, named in layout rules) on another
  person's profile, also on the blocked face. app-bar.js: history back from this site,
  else `/`. Not drawn on your own profile.

## Deviations
- The first try added display fields to `ReporterSignal`. Tests pin that struct as the
  outcome only signal, so the display value moved to `PeopleService.displayStars`. That
  helper uses a new `RatingReader.Tally`.
- Behaviour tests updated on purpose: four ratings, or one cell, now show mixed stars
  (personprofile_test, moderator_ratings_e2e, rated_reporter_e2e). Tag assertions are
  unchanged.
- CanFollow and following code was not touched.

## Visual check (port 9183, scratch p9_pst_view, dropped)
Chromium 1280 light, dark and forced colours, WebKit 390 and 320: More is beside the
counts, Back shows only on the laptop, and the top bar arrow shows only on the phone.
Back from Nearby goes back to `/`. The menu opens under More.

- 94e72f9a read only pages hide More (it left `#person-actions`); the laptop
  `display: inline` on the tag sentence respects `hidden`; TRUST-MODEL note.

## Notes for the owner
- The shown number can now sit outside the tag's band. For example, Reliable reporter
  can show 2.4 after one low rating, because the tag keeps its own thresholds.
- At "1 rating" anyone can work out that one person's exact stars. The half star blur
  (W5) does not cover one rater.
- The phone sheet was not opened in the probe, and the iPhone simulator check was not
  run.

## Gate
- Full gate on 842915db, all under env -i TZ=UTC, fresh p9_pst_gate (dropped): go build
  OK, go vet OK, swagger regenerated and matching, node 2136/2136, go test ./web/ ok, go
  test ./... -p 1: 2786 pass, 0 fail, 3 skip.
- On 94e72f9a (CSS, contract test, comment, doc only): go build OK, node 2136/2136, go
  test ./web/ ok, service subset ok.

## Review fix round (113ee59b)
- UI-SPEC 1c rows, lines 145, 165, 178, 460, 481 and Defaults 4 amended (stars and count
  from the first rating; More after the counts, before Follow and the bell).
- Seed comment for anitaStars and two template comments reworded.
- web/person_more_sheet_test.mjs builds More in a person-stats-row.
- Left as is: the second tally read per profile (keeps LoadReporterSignals untouched);
  popup "Not rated yet." wording, one line count, and cell count vs people are owner
  questions.
- Gate on 113ee59b, env -i TZ=UTC, fresh p9_pst_fix_gate (dropped): node 2136/2136, go
  test ./... -p 1: 2786 pass, 0 fail, 3 skip (live and fixture tests).
