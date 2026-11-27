---
quick_id: 261127-sji
slug: the-shared-report-page-shows-the-reporte
date: 2026-11-27
status: complete
subsystem: share
tags: [share, public-page, privacy, phase-8]
requires: [Phase 8 plan 04 public status page]
provides: [the reporter's words on /r/{token}]
key-files:
  modified:
    - internal/service/share.go
    - internal/service/share_test.go
    - internal/api/handlers/public_status.go
    - internal/api/handlers/public_status_e2e_test.go
    - web/templates/share_status.html.tmpl
    - web/static/css/public.css
    - web/public_page_contract_test.go
    - web/templates/legal_body.html.tmpl
    - README.md
    - docs/TRUST-MODEL.md
    - .planning/phases/08-report-page-and-comments/08-CONTEXT.md
    - web/review08_templates_fix_contract_test.go
    - web/review08_round2_contract_test.go
    - internal/api/share_routes_test.go
decisions:
  - "The shared page's words come from the same Focus view the signed in page reads (parity), so no separate hide rule exists"
  - "The words open the right column on the laptop, level with the title, at a 72ch reading width; on the phone they follow the chip"
  - "policyLastUpdated and CurrentTermsVersion are not moved, following quick 261127-kn7"
actuals:
  tasks: 2
  commits: 2
  tokens: 10200
plan_head_before: 5010a794a6e4f970f9faaf182d2168f6a64021e6
plan_head_after: 4dbbd35cc461c0c6c3aae2fedf7083199f1e917d
completed: 2026-11-27
---

# Quick 261127-sji: the shared report page shows the reporter's words

Signed out, `/r/{token}` now shows what the reporter wrote. It is one escaped
paragraph, the same text the signed in report page shows. The link preview and
the title tag do not change: they hold the title line and "Open to see if this
is still true right now", with no words and no count.

## Commits

| Sha | Subject |
|-----|---------|
| 5b639f9d | feat(quick-261127-sji): the shared page shows the reporter's words |
| 4dbbd35c | docs(quick-261127-sji): the Policy, README, TRUST-MODEL and D-06 say the shared page shows the words |

The plan commit 5010a794 came before these. This SUMMARY is not committed, as the brief asked.

## What changed

- **Service** (`internal/service/share.go`):
  - `PublicStatus` has a new field, `Words`.
  - It is set once from `focus.View.Description`, before the state switch. That switch's `default:` returns `unavailableStatus()`, so a view it does not list still carries nothing.
  - Removed and unavailable answers return before this point, so their `Words` is always "".
  - No SQL change and no sqlc run.
- **Handler** (`internal/api/handlers/public_status.go`):
  - `publicStatusViewModel.Words` is a plain string.
  - It is copied only in the shown (`default:`) branch.
  - No `template.HTML` is used.
- **Template** (`web/templates/share_status.html.tmpl`):
  - `{{if .Words}}<p class="public-words">{{.Words}}</p>{{end}}` is the first child of `<div class="public-main">`, before `{{if .TooMany}}`.
  - The head did not change.
- **CSS** (`web/static/css/public.css`): `.public-words` sets these and nothing else:
  - `margin: 0 0 var(--space-md)` and `max-width: 72ch`;
  - `color: var(--color-text)`, so the words are never in the muted colour;
  - `font-size: var(--font-size-heading)`, `line-height: var(--line-height-body)` and `font-weight: var(--font-weight-regular)`;
  - `overflow-wrap: anywhere`.

  It has no display, opacity, white-space or line clamp rule.
- **Docs:**
  - The Policy's share line now lists "the reporter's words".
  - The README Share paragraph lists the words and says the preview has "none of the reporter's words".
  - The TRUST-MODEL Sharing bullet lists the words and drops them from the "no field for" list. It ends with the dated note and an honest limit: typed words can name a street or a phone number.
  - 08-CONTEXT has a dated sub bullet under D-06. The D-06 text itself is unchanged.

Unchanged: noindex, no-store, no-referrer, no cookie, the rate limit and its 429 page, the gate exemption, the access log token masking, the router, sharecopy.go, share.js and every push file. The lock screen rule (03.3 D-14) does not change.

## Placement

- **Phone (one column):** title, chip, the words, then the box.
- **Laptop:** the title and chip keep the 260px left column, and the words open the right column, level with the h1, above the box.

Under the title in a 260px column, a report of up to 1000 letters would become a tall, narrow strip. Moving the chip would also change what the owner said to keep. On the laptop `.public-main` aligns to flex-start, so a short paragraph shrinks to its text and a long one stops at 72ch.

## Every state, as built and tested

| State | Status | Words |
|-------|--------|-------|
| Active, confirmed or not | 200 | shown |
| Disputed | 200 | shown |
| Resolved | 200 | shown |
| Ended (inside 7 days) | 200 | shown |
| Being checked (serious, flagged) | 200 | shown (no dedicated case; it is a clear report Focus shows to everyone, so parity covers it) |
| Live Rescue needed | 200 | shown |
| Author deleted their account | 200 | shown, no name or old email |
| Finished Rescue needed | 200 | none (blanked by CoarsenFinishedRescue) |
| Removed by a moderator | 410 | none |
| Held by the text check (pending) | 404 | none |
| Hidden for review | 404 | none |
| Too old, unknown, malformed | 404 | none |
| Rate limited | 429 | none |
| Demo | none | none (checked: router.go mounts GET /r/{token} once at the top level, /demo is DemoRoutes over its own world store, and nothing in internal/demo or the demo handlers reads a share token) |

The parity rule held in every case: for a fresh signed in reader, `Words` matched the Focus view's Description, and every explicit want agreed with Focus. No extra hide was needed or added.

## Tests

New:
- **`TestSjiPublicWordsMatchSignedInReader`** (service). Covers 11 cases. Each checks parity with a signed in reader's Focus, the explicit want, the state, and that the deleted author's status holds neither their email nor their session id.
- **`TestSjiSharePageShowsTheWordsEscaped`** (e2e). The words are `sji water is <b>knee deep</b> & "Ring Road" is shut`. The test checks:
  - one paragraph, which unescapes to exactly the words;
  - no `<b>` on the page;
  - the paragraph comes after `</head>` and the h1, and before the box;
  - the head holds neither "knee deep" nor "Ring Road";
  - og:title equals the h1, "Flood report near Benz Circle";
  - og:description is the fixed line, and the title tag is the h1 plus " · Pinalert";
  - no digit in either og tag, no `twitter:` and no `name="description"`.
- **`TestSjiSharePageWordsByState`** (e2e). Covers 11 states: status, h1, chip, and the words exactly once in the paragraph, or not at all. The deleted author's old email is absent.
- **`TestSjiPublicPageWordsInBodyOnly`** (web contract):
  - `{{.Words}}` and `{{if .Words}}` each appear once, and no `.Words` sits in the head;
  - the paragraph's place in the markup;
  - the seven CSS declarations, with no display, opacity, white-space or line clamp.

Amended, each with "Amended 2026-11-27 (owner, quick 261127-sji)":
- **`assertNoPrivateFields`**: it blanks `Words` before printing, so every old ban still holds.
- **`p804Secret`**: comment only.
- **`TestSharePageShowsOnlyAllowedFields`**:
  - the words left the banned list;
  - the words must now appear exactly once, inside the paragraph;
  - the head must not hold them;
  - every other ban stays.
- **`TestSharePageStates`**: a page that is not 200 must hold neither the words nor the paragraph.
- **`TestSharePageRateLimited`**: the 429 page must hold neither the words nor `public-words`.
- **`TestPublicPageHasNoScript`**: comment only. `.Description` stays banned.
- **`TestPolicyAndReadmeSharedPageFields`**:
  - the new Policy sentence, and the old one gone;
  - the new README sentence, plus "none of the reporter's words";
  - `{{.Words}}` in the template.
- **`TestTrustModelSharingPageFields`**: every old pin stays, plus two new checks. "It has no field for the reporter's words" is gone, and the dated sentence is present.
- **`internal/api/share_routes_test.go`**: the comment on the marker description.

Red and green logs, all in the scratch folder `/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/shw/build/`:
- `red-t1.log`:
  - service: a build failure, "st.Words undefined";
  - handlers: `TestSharePageShowsOnlyAllowedFields`, `TestSjiSharePageShowsTheWordsEscaped` and `TestSjiSharePageWordsByState` fail;
  - web: `TestSjiPublicPageWordsInBodyOnly` fails.
- `red-t2.log`: both doc pins fail on the old docs.
- Green: `green-t1-service.log`, `green-t1-handlers.log`, `green-t1-web.log` and `green-t2-web.log`.

## Final gate

Run at 4dbbd35c in the share-words worktree on a fresh `p9_sji_build_gate`, under `env -i`:
- `go build ./...` and `go vet ./...` both passed.
- `node --test web/*.mjs` ran 1946 tests: 1946 pass, 0 fail, 0 skipped.
- `go test ./... -p 1 -count=1 -v` exited 0. The full log is `/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/shw/build/go-test.log`.
  - **Packages:** 27 result lines (22 `ok`, the rest had no test files), matching `go list ./...`. The log ends with `ok pinalert/web`.
  - **PASS:** 2712 top level `--- PASS` lines, 7345 counting indented subtests.
  - **FAIL:** 0.
  - **SKIP:** 3, the three by design (TestGeocodeLive, TestOfficialLive, TestScreeningFixture).
- Every `p9_sji_` database was dropped afterwards, and the count is 0.

## Deviations from Plan

**Brief overrides (not code deviations):**
- The scratch folder was `shw/build/`, not `sji-exec/`.
- The databases were `p9_sji_build_t1`, `p9_sji_build_t2` and `p9_sji_build_gate`, not `p9_sji_t1` and the rest.
- The gate ran with `-v` into `go-test.log`.
- No server was started on port 8963, because nothing in the plan needed one.

**Tooling:**
- The Edit tool refused paths in this worktree, which is a different worktree from the session's own. Every file was edited as a copy in `shw/build/edit/` and copied in with `cp`.
- None to the code itself. The plan ran as written.

## For the orchestrator

1. **"Deleted" in the brief.**
   - No author can delete a single report. There is no route for it, and the reports table has no deleted column.
   - Deleting an account keeps its reports and their words (Option A, owner 2026-10-18), and the signed in page still shows them.
   - By the brief's own rule ("only where the signed in report page would show them"), the shared page shows them too, with no name. The tests pin that.
   - If the owner wants a deleted account's words off the shared page, that is a new owner decision.
2. **The Policy date.**
   - The share line in the Policy changed, so it says the words are shown.
   - `policyLastUpdated` ("23 November 2026") and `CurrentTermsVersion` ("2026-11-23") did not move, as the brief asked, and no test demands a move. `TestTermsVersionFollowsPolicyDate` and `TestTextCheckSwitchNeedsTheTermsVersionMoved` both pass.
   - The comment beside `policyLastUpdated` says to move the date with the text (D-27, everyone agrees again). Quick 261127-kn7 kept the date for its Policy lines today, and this follows kn7.
   - The owner may want one date move for both before going public.

## For the look (orchestrator, own port and scratch database)

- **Phone** (iPhone simulator, 390 wide), signed out: title, chip, the words, then the box. A 280 letter report and a 40 letter unbroken word both wrap with no sideways scroll.
- **Laptop** (Mac Safari): the words open the right column, level with the h1, and stop at 72ch. Light and dark both read well.
- An ended Rescue needed report shows no paragraph.
- A removed report shows only "This report was removed".
- A WhatsApp or iMessage preview of the link still shows only the title and the fixed line.

## Known Stubs

None.

## Threat Flags

None. No new route, header or field reaches the head. The new body field is escaped text from a FocusOK view only.

## Self-Check: PASSED

Both commits are ancestors of HEAD, every modified file exists, and the worktree shows only this SUMMARY as untracked.

## Review

Fixes in 8af0f276 (path limited, tests green on a fresh p9_sji_fix_1: internal/service, internal/api/handlers and web, full packages).

| Finding | Outcome |
|---------|---------|
| warning, Policy says only the sharer's side (legal_body.html.tmpl:170) | Owner choice, left as is. Proposed line: "Anyone signed in can share a report. The link shows its words to people without an account." If added, move policyLastUpdated and CurrentTermsVersion together on deploy day. |
| nit, Critical report waiting for the text check not pinned | Fixed: a "critical waiting for the text check" row in TestSjiSharePageWordsByState (200, Active, words shown) and TestSjiPublicWordsMatchSignedInReader (PublicActive, words). Passes on the current code, which already matched the signed in page. |
| nit, no Being checked mark on the public page | Owner choice, left as is (outside this task; the public page never had the mark). |
| nit, no Approximate guard in PublicStatus (share.go:303) | Fixed: Words is set only when the view is not approximate, matching reportViewToResponse. No new test, nothing reaches it today. |
| nit, header first sentences still said no words field | Fixed: the words part cut from share.go, public_status.go (two places) and share_status.html.tmpl; the amendment notes stay. |
