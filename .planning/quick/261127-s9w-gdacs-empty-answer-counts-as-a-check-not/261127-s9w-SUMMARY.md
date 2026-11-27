---
quick_id: 261127-s9w
slug: gdacs-empty-answer-counts-as-a-check-not
date: 2026-11-27
status: complete
subsystem: official feeds (GDACS)
tags: [gdacs, official-alerts, http-status]
key-files:
  modified:
    - internal/official/gdacs.go
    - internal/official/gdacs_test.go
    - internal/official/gdacs_db_test.go
    - docs/OFFICIAL-ALERTS.md
decisions:
  - "A GDACS 204 No Content is a search that found nothing: zero hazards, no error, no body read"
  - "An empty 200 body stays a parse failure; every other status but 200 and 204 stays a status failure"
  - "SACHET left unchanged: no documented or observed 204"
actuals:
  tasks: 1
  commits: 1
  tokens: 3600
plan_head_before: a8efd5cd00301bec5870b0ec268d8c62843c8b79
plan_head_after: 1ad98582e4696fcfdca34844168e7377e44e7f46
---

# Quick 261127-s9w: an empty GDACS answer is a check, not a failure

GDACS answers a SEARCH that finds no events with 204 No Content. `GdacsClient.Search` now reads that as zero hazards and no error, so a refresh where request A is empty succeeds, stores what request B found and records a success for the gdacs feed.

## What changed

- `internal/official/gdacs.go`, `Search`: a `resp.StatusCode == http.StatusNoContent` branch before the not 200 check returns `[]Hazard{}`, nil and reads no body. Timeout, redirect refusal and the 2 MB cap are unchanged; every other status is still class `status`. The `Search` and `FetchHazards` comments and a dated file header note are updated.
- `internal/official/gdacs_test.go`: fake modes `noContentA`, `noContentB`, `noContent`, `emptyA`; `TestGdacsNoContent` (5 subtests); `TestGdacsOtherStatusesStillFail` (guard: 202, 206, 404, 429, 500, 503 class status, an empty 200 body class parse).
- `internal/official/gdacs_db_test.go`: `TestGdacsRefreshNoContentA`, `TestGdacsRefreshAllNoContent`, `TestGdacsNoContentLikeEmptyList`.
- `docs/OFFICIAL-ALERTS.md`: one sentence in "What is fetched."

## What a zero hazard success from request A does to stored hazards

Read from `FetchHazards`, `gdacsFetcher.Fetch`, `Refresher.run` and `internal/store/queries/official.sql`, and pinned by `TestGdacsNoContentLikeEmptyList` (table and status snapshots equal): exactly what a 200 with an empty features list does.
- `a` is empty, so `Ended` is empty and no row is ended by A.
- No query deletes from `official_hazards`.
- A row only A returned (TC 1001338 in the fixtures) is not touched: it stays `is_current` and its `last_seen_at` stays at the earlier refresh. It leaves the map by `CurrentOfficialHazards` once `COALESCE(to_date, last_seen_at)` is older than now minus 48 hours.
- Rows B returns are upserted and their `last_seen_at` moves to now.
- `MarkFeedSuccess` sets `last_success_at`, clears the error and failure count, stores `items_seen`.
- Unchanged: if both requests come back empty after a success that saw 10 or more features, the anomaly rule records `anomaly`, the same as two empty 200 lists today.

## SACHET

`SachetClient.get` treats 304 as not modified and fails every other status but 200. No doc, research file or observed answer shows a SACHET 204, so `sachet.go` and its tests are unchanged. No SACHET request was made.

## Verification

- Red at a8efd5cd with only the new tests (scratchpad `s9w/build/red.txt`): all five TestGdacsNoContent subtests, TestGdacsRefreshNoContentA, TestGdacsRefreshAllNoContent and TestGdacsNoContentLikeEmptyList failed with `official: gdacs status 204 (class status)`; TestGdacsOtherStatusesStillFail passed; 0 SKIP lines.
- Green: targeted run and the whole `internal/official` package pass.
- Gate at 1ad98582: `go build ./...`, `go vet ./...`, gofmt clean; `node --test web/*.mjs` 1946 pass, 0 fail; `go test ./... -p 1 -count=1 -v` on a fresh p9_s9w_build_gate: PASS 7336, FAIL 0, SKIP 3 (TestGeocodeLive, TestOfficialLive, TestScreeningFixture, by design), 22 packages ok.
- Databases p9_s9w_build_red and p9_s9w_build_gate dropped; none left.
- Fixture literals confirmed against the existing TestGdacsFilters and TestGdacsEndedA pins; none differed.

## Deviations from Plan

- Scratch folder `s9w/build/` and databases `p9_s9w_build_red` and `p9_s9w_build_gate`, as the task asked, instead of the plan's `s9w-exec/` and `p9_s9w_exec`.
- No live GDACS request was made; the plan already records the live 204.
- STATE.md, ROADMAP.md and REQUIREMENTS.md are not touched (orchestrator owns them).

## Self-Check: PASSED

- The four files are in commit 1ad98582; `git show --stat` lists only those four.
- 1ad98582 is HEAD of gdacs-empty-261127.

## Review

Two nits, both confirmed. Fix commit: cb947423 (only `internal/official/gdacs_test.go`).

| Finding | Outcome |
|---------|---------|
| No test for one search answering 204 while the other fails | Fixed. The fake GDACS server has two new modes, `noContentAFailB` (A 204, B 500) and `failANoContentB` (A 500, B 204). `TestGdacsNoContent` now checks, for both, that the fetcher fails with class status and stores and ends nothing. The code was already right, so this is a guard: it passes before and after 1ad98582. A mutation in `FetchHazards` (fail the run only when something was found) turned both new cases red while `TestGdacsFetcher` failB and every other test stayed green; the mutation was reverted with `git checkout -- internal/official/gdacs.go`. |
| Two 204 answers after a run that saw 10 or more items count as an anomaly | Confirmed, no change. This is the generic guard in `refresher.go`, unchanged by this task and identical to two empty 200 lists. Search B (any level, worldwide, 3 days) makes it rare. The rule is written in the SACHET part of docs/OFFICIAL-ALERTS.md ("How alerts are fetched": "Anomaly means the list parsed to zero items after a success that saw 10 or more"). The GDACS line was optional and is left out, so this task keeps to its one doc sentence; it can be added later if wanted. |

Verification after the fix: gofmt and go vet clean; `go test ./internal/official/` passed on a fresh database p9_s9w_fix_1 (no GDACS test skipped), which was dropped afterwards.
