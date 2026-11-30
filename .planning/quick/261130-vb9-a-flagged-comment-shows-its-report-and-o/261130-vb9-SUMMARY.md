---
quick_id: 261130-vb9
slug: a-flagged-comment-shows-its-report-and-o
status: complete
date: 2026-11-30
subsystem: moderation
tags: [moderator-screen, comments, report-page, map, ended]
key-files:
  created:
    - internal/api/handlers/moderate_comment_report_e2e_test.go
    - internal/api/handlers/moderate_remove_other_e2e_test.go
  modified:
    - internal/store/queries/comment_moderation.sql
    - internal/store/sqlc/comment_moderation.sql.go
    - internal/service/moderation.go
    - internal/service/commentmoderation.go
    - internal/service/modmessage.go
    - internal/api/handlers/moderation.go
    - internal/api/router.go
    - web/static/js/moderate.js
    - web/static/js/map.js
    - web/static/js/report-page.js
    - web/static/js/comments.js
    - web/static/js/ended-nearby.js
    - web/static/css/moderate.css
    - web/static/css/comments.css
    - web/static/css/auth.css
    - web/templates/moderate.html.tmpl
commits: 4
plan_head_before: e5f5c386
plan_head_after: 9ad51420
---

# Quick 261130-vb9: a flagged comment shows its report and opens it; decisions ask in a box; Other needs a message

A flagged comment item now shows the report it is on, with a button that opens that report on the map with the comment marked. Every decision now opens a small box for the optional message, and choosing Other in Why remove? requires a message.

## Commits

| Sha | What |
|---|---|
| 24f8bf08 | Task 1 half A: server `report` and `thread_id`, the On the report block, buildMapButton, See the ended report |
| 32a4843b | Task 1 half B: map.js comment link, revealComment, comments.js reveal and mark, Ended with no location block for a moderator link |
| 461ddb39 | Task 2: no item field; Keep report, Keep comment, Restore and Keep removed open #mod-decide-confirm |
| 9ad51420 | Task 3: Other needs a message (client and server) |

## Gate (at 9ad51420, on the fresh database p9_vb9_build_gate, under env -i)

- go build ./..., go vet ./..., sqlc diff: clean
- node --test web/*.mjs: 2058 pass, 0 fail
- go test ./... -p 1 -count=1 -v: 7431 PASS, 0 FAIL, 3 SKIP (TestGeocodeLive, TestOfficialLive, TestScreeningFixture, by design), every package ok
- No long dashes or ellipsis characters in the diff
- Databases p9_vb9_build_t1, p9_vb9_build_t3 and p9_vb9_build_gate were dropped; no p9_vb9 database is left

## Deviations

1. **D-12: a 409 closes the box (owner to confirm).** The task says the box stays open on a 409, "as the Why remove? box does today". In fact the Why remove? box closes on a 404 or 409 and says Already handled (pinned by kn7). The decision box copies that. Only a refused message or another failure keeps a box open.
2. **No scrollIntoView fallback in comments.js reveal.** The comments contract pin forbids scrollIntoView, because the comments scroll only their own scroller. Without a scroller, the comment is marked but nothing scrolls.
3. **Pins amended outside the plan's file list (Rule 3):**
   - web/popup_footer_test.mjs: the enterPanel caller count goes from 2 to 3 (the comment link).
   - web/f3c_forced_colours_contract_test.go: lists `.auth-icon--history`.
   - web/moderate_ratings_contract_test.go: the template's Cancel count goes from 2 to 3.
4. **History comment items wait for the Find read.** Opening a History comment card now reads its report first, as a report card does. A failed read or a 404 still opens the item, with no report block. The kn7 test "a comment card opens with no request" was renamed to match.
5. **Each box checks only its own busy state.** A decision on its way in the Why remove? box does not block opening the decision box, which is what happened before for a Restore sent while a Remove was in flight.
6. **Task 3 node tests live in web/moderate_message_test.mjs, not web/moderate_remove_test.mjs.** Only the message harness builds the box field and its label, which those tests need.
7. **The map.js link tests run on their own.** They evaluate the comment link part of map.js with the map faked (report_view_test.mjs vb9 cases), and a source pin covers the onPopupOpen and onCommentsChange wiring. No rig runs the full Leaflet panel.
8. **Port 9037 was not used.** No server was started; every check is a test.
9. **This SUMMARY is not committed, as the task asks.** The plan says to commit it.

## Pins amended (each with "Amended 2026-11-30 (owner, quick 261130-vb9)")

- **moderate_views_test.mjs:**
  - the View on the map case (ended reads See the ended report);
  - the kcd item order (no mod-message);
  - every Keep or Keep comment click now presses the box's button.
- **moderate_history_test.mjs:**
  - the kn7 comment card and the qub comment Remove (both read Find first);
  - the kn7 review Forward case and the kn7 report card Remove (words are typed in the boxes).
- **moderate_remove_test.mjs:** every Restore and Keep removed click now presses the box's button.
- **moderate_message_test.mjs:** the kn7 and qub tests that pinned an item field were replaced by vb9 cases covering:
  - no field on any item;
  - each box title and button;
  - the old body or the message;
  - the counter;
  - Cancel and Escape focus;
  - busy, 422, 200, 409 and offline;
  - the Why remove? box opening empty;
  - a page without the box.
  The qub 422/409/offline test is kept, with one line amended.
- **moderate_contract_test.go:**
  - TestModerateUsesSetTextOnly;
  - TestModerateRemoveIsConfirmed (shared box helpers, cancelBox);
  - TestModerateRowStructure;
  - TestModerateTransportAndNoPolling and TestModerateCommentsSection (12 listeners);
  - TestModeratePageAssets (12 headings);
  - TestModerateScreenCopy (10 new screen words).
- **moderate_kcd_contract_test.go:** TestKcdItemOrder.
- **moderate_history_contract_test.go:** TestKn7HistoryMarkup.
- **moderate_message_contract_test.go:** TestKn7MessageFieldMarkup (label twice, the decision box markup in order, no item field).
- **moderate_comments_e2e_test.go:** the p813 key allowlist.
- **moderator_message_e2e_test.go:** the Remove with no message case uses Spam.

## Threat surface

There is no new surface beyond the plan's threat model:
- The `report` and `thread_id` fields sit behind modGuard and requireModerator, with no-store, and are pinned by TestVb9CommentReportOnlyForModerators.
- The comment and thread address values must be plain digits, are used once and stripped, and are never written as markup.

## Known Stubs

None.

## Self-Check: PASSED

- The four commits are on HEAD (24f8bf08, 32a4843b, 461ddb39, 9ad51420).
- The two new e2e files exist.

## Review

Fixed in 2166c801 (`fix(quick-261130-vb9): review fixes, decision box buttons on one line and the moderation doc`), path limited to web/static/css/moderate.css and docs/MODERATION.md.

1. **Decision box buttons wrap (warning): fixed.** Confirmed with the worktree's real CSS in WebKit: at 1280 and 390, Keep comment and Keep removed wrapped to 54px (go 151 / 150 wide), Keep report and Restore stayed 44px; at 320 Keep report wrapped too. The reviewer's first idea, `white-space: nowrap`, was measured and rejected: at 320px with 200 percent text Keep comment runs out of the box (go 269 wide in a 288 box, box scrolls sideways). The fix is `#mod-decide-confirm .logout-confirm__actions .btn { flex: 1 1 auto; }` in moderate.css, so the Log out and Why remove? boxes keep their equal halves. After: at 1280 and 390 all four titles are one 44px row (Keep comment 182 / Cancel 120 at 1280, 181 / 119 at 390); at 320 the longer three stack at full width, each 44px, Restore stays side by side; at 200 percent text nothing leaves the box. Measured with /private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/crl/fix/measure.mjs (before.txt, after.txt beside it).
2. **The box closes on a 404 or 409 (warning): owner choice, left alone.** Confirmed: the base 50005eb9 sendAction already closed the Why remove? box on 404 or 409 (`leaveBox(true)`), so the task's "stays open on a 409, as the Why remove? box does today" was not how it worked; the new decision box behaves the same, and a refused message (280 letters, word check) keeps the box open with the line under the field. Question for the owner: when someone else already handled the item, should the box stay open with "Already handled." under the field, or close as today with the toast and the item's line?
3. **MODERATION.md out of date (warning): fixed.** It now said every item has a message field, which this task made false. Amended in the doc's own style ("Amended 2026-11-30 (owner, quick 261130-vb9)"): the message bullet (field only in the Why remove? box and the new decision box, how the box behaves), a new "Other needs words" bullet (400 on `message`, "Write why you removed it."), the History item view, and the Flagged comments paragraph (`report` and `thread_id` for moderators only, On the report:, the map link with `&comment` and `&thread`, removed or hidden reports, See the ended report). Swagger needs nothing: the moderation routes are left out of the public API reference (0 entries in docs/swagger.json).
4. **Counter reads "-1 left" (nit): skipped.** Present at base 50005eb9 (`var words = left + ' left';`), not from this diff. A later quick task could reuse the comment box's "N too many" wording.

Gate after the fixes, on the fresh database p9_vb9_fix_gate under env -i (dropped after): node --test web/*.mjs 2058 pass, 0 fail; go test ./... -p 1 -count=1 -v 7431 PASS, 0 FAIL, 3 SKIP (TestGeocodeLive, TestOfficialLive, TestScreeningFixture, by design), every package ok. No SQL changed, so sqlc needs nothing.
