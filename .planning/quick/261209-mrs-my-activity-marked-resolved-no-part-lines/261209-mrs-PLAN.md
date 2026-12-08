---
phase: quick-261209-mrs
plan: 01
type: quick
autonomous: true
---

# Quick 261209-mrs: My activity gets Marked resolved, and the part lines go

Owner, 2026-12-09, on the test copy: "it works and i think my activity should have marked resolve also
and [the Confirmed screen] you can remove lines - Reports you said are true. and similar ones".

## Tasks

1. **Marked resolved part.** `ActivityPageForAccount` reads `VotedReportsByAccount` a second time with the
   resolution kind and keeps the rows whose newest resolution vote is `resolve` (a mark taken back with
   `unresolve`, or a `reopen`, is not listed). Own posts stay off, as for votes. `buildActivityPage` places a
   resolve card in a new part `resolved`, named "Marked resolved", icon `shield-check` (the Mark resolved
   button's icon), after Disputed, with its own hub summary, count and empty state. A report the account
   confirmed and then marked resolved has one card in each part. The Demo keeps its three parts.
2. **No part lines.** The one line under each part's title (`activityPartSpec.Line`, the
   `activity-part__line` paragraph and its styles) is removed on the real page and the Demo. On a laptop part
   screen the empty left column goes (the part is one column); on the phone the head keeps the top gap.
3. **Tests.** Fake querier answers the resolution read separately; call list tests amended with a dated
   note; new service test for the standing resolve marks; new handler test for the part; template contract
   tests drop the line and assert it is gone.

## Verify

Gate on a disposable p11_* database (never pinalert_test, never p9_owner_uat2), plus a WebKit look at
the list and the part screens at 1280 and 390 wide on a throwaway server (port 8797, database
p11_myact_view, a copy of made up test data).
