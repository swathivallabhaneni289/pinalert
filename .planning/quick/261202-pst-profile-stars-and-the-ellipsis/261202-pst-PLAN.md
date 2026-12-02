# Quick 261202-pst: profile stars, the ellipsis beside the counts, and a laptop Back

Owner decisions 2026-12-02, profile page /u/{username}.

## A. Ellipsis beside the counts
- `#person-stats` and `.person-more-wrap` share one row, `.person-stats-row`, a grid of
  `1fr auto 1fr` so the counts box stays centred and More sits just to its right.
- More keeps its popover (laptop) and sheet (phone). Follow, Following and the bell stay
  in `#person-actions`.
- The edit hide rule names the row instead of `.person-stats`.

## B. Stars
1. MayRate unchanged.
2. Your rating: the existing control already stays drawn while you may rate, your
   stars filled, Remove my rating beside them. Tests only (node and e2e).
3. Shown stars from the first rating:
   - `ReporterSignal` gains `DisplayScore` and `DisplayRaters`, filled in the
     `ReporterSignals` loop. Score, Tag, Label and ScoreSentence keep their math.
   - 0 raters: the outcome score (as today). Raters with an outcome: half and half
     (the CombinePoints math with no rater minimum). Raters with no outcome: the tapped
     average rounded to half stars.
   - The profile draws `DisplayScore`, with the count under the number: "1 rating",
     "6 ratings" (JSON `stars_count`). "Not rated yet." only while nothing is shown.
   - Docs: Phase 9 D-02 and D-21 notes, docs/ files, Swagger, each "Amended
     2026-12-02 (owner, quick 261202-pst)".

## C. Laptop Back
- Another person's profile gets `#person-back` (`.person-page__back`, the Followers
  page look) as the first child of main, laptop only; the phone keeps the top bar arrow.
- href `/`; app-bar.js goes back in history when the page before is this site.
- Not on your own profile. Named in the layout rules size-only list.

## Tests first
Service: display stars and count from one rating; tag and score unchanged with one
rating. Node: count line drawn and redrawn, tag sentence hidden, ellipsis in the row,
Back click. Go contract: row and Back. e2e: profile answer and page with one rating.

## Gate
go build, go vet, swagger check, node --test web/*.mjs, go test ./web/, full
go test ./... -p 1 on a fresh p9_pst_gate, all under env -i TZ=UTC.
