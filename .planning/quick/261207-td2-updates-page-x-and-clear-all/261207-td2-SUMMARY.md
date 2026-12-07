---
quick_id: 261207-td2
slug: updates-page-x-and-clear-all
phase: quick-261207-td2
plan: 01
subsystem: updates
tags: [updates, my-activity, bell, x, clear-all]
status: complete
requirements: [QUICK-261207-TD2]
commits: 3
plan_head_before: 5534e2d9b2ede82cd9340090fadeab2561c8a7ae
plan_head_after: 3da855ad
actuals:
  tokens: 10000
  tasks: 2
  commits: 3
key-files:
  created:
    - internal/api/handlers/updates_page_controls_test.go
  modified:
    - internal/api/handlers/activity.go
    - web/templates/profile.html.tmpl
    - web/static/css/updates.css
    - web/static/js/updates.js
    - web/updates_test.mjs
    - web/updates_contract_test.go
key-decisions:
  - "The page reads id and created_at from its own li (data-update-id, data-created-at), never from the bell's last answer"
  - "created_at is item.CreatedAt.UTC().Format(time.RFC3339Nano), the exact text JSON gives the bell"
  - "Shared writeStarted, writeEnded, sendDismiss and askClear carry the bell and the page through one path"
  - "The page li's x is found as the li's parentNode check (x.parentNode.parentNode is the list), not closest('li')"
---

# Phase quick-261207-td2 Plan 01: The x and Clear all on the Updates page Summary

Each row of the Updates page of My activity has its own small x, and the Updates head has Clear all that asks in the bell's own box, both through the bell's existing dismiss and clear endpoints with the page's own id and created_at strings.

## What was built

- Go view: `activityUpdateRow.CreatedAt` (RFC 3339 with nanoseconds, UTC, the bell's exact string) and `RemoveLabel` ("Remove " plus the row words without "New."), filled in `fillUpdatesPart`; new helper `updateRemoveLabel`.
- Template: `data-created-at` on each li, the `urow__remove` x as the li's last child after the row element (never inside the anchor or box button), `#updates-remove-error`, `#updates-cut`, the hidden `#updates-empty` with `#updates-empty-title`, and `#updates-clear` in the Updates head only while the part has rows. No ViewOnly condition, so a listed moderator has both.
- CSS: `.urow__remove` shares the `.bell-row__remove` rule, `.urow-clear` shares the `.bell-list__clear` rule, the li is a flex row, the head is a flex row on the phone and stacks on the laptop with Clear all's words aligned under the line.
- Script: `writeStarted`, `writeEnded`, `sendDismiss` and `askClear` shared by the bell and the page; a page section after `markPartRead` (`pageSync`, `pageEmptyOut`, `pageRemove`, `onPageRowsClick`, `openPageClear`); `clearForPage` branches in `sendClear` and `onClearClosed`. Page success paths never touch `last` and never draw the bell; the poll that `writeEnded` runs brings it up to date.
- Tests: `TestTd2PageRemoveOverHTTP` and `TestTd2PageClearOverHTTP` (real router, real Postgres), 16 `td2:` node tests, `TestUpdatesPageControlsMarkup`, and `urow-list`, `urow-clear`, `.urow__remove`, `.urow-clear` added to the contract lists with dated notes.

## Deviations from Plan

**1. [Process] One commit instead of two.** The x and Clear all share the script, CSS and test edits, so Task 1 and Task 2 landed in one commit (`edcca7a8`) rather than two. No behaviour differs from the plan.

**2. [Rule 3 - gofmt] `web/updates_contract_test.go` was not gofmt clean at base** (a missing space after a comma in the `/api/updates/clear` list, from an earlier quick). The plan's verify line wants `gofmt -l web/` empty, so the file was run through gofmt; the only change is that one space. `internal/api/handlers/place_test.go`, `places_e2e_test.go`, `internal/geocode/photon.go` and `internal/store/comments_test.go` are also unformatted at base and were left alone (out of scope).

**3. [Test harness] The x is located through `button.parentNode`, not `closest('li')`.** The node test fake's `closest` only understands `[attr]` selectors, and the x is a direct child of its li by design, so the page checks `x.parentNode.parentNode === pageList`.

**4. [Rule 1 - existing pin] `web/activity_page_contract_test.go` counted the part empty text twice.** The hidden Updates empty state of design call 8 writes `<p>{{.EmptyText}}</p>` a third time, so the first full gate failed `TestActivityPageTemplateMarkup`. The count is now 3 with a dated note (the title count stays 2, since the new title carries an id and a tabindex). Commit `3da855ad`. This file is not in the plan's files_modified.

## Gate results (database p11_td2_exec, dropped afterwards)

- `go build ./...` and `go vet ./...`: clean.
- `go test ./... -p 1 -count=1`: all 22 packages `ok` after the fix above (the first run, at `edcca7a8`, failed only that one web test).
- `node --test web/*.mjs`: 2241 tests, 2241 pass, 0 fail (16 of them `td2:`; every mbh test unchanged).
- Mutation check: with the two page click listeners removed, 14 node tests failed, so the new tests do exercise the page code.
- The bell's rolled up "and N more" row has a real id and created_at (service/updatesservice.go), and the bell draws an x on it, so the page x on it is the same.
- `grep` of phone.css, activity.css, main.css and chrome.css finds no `urow` or Updates head rule that could undo the flex rows.

## Known Stubs

None.

## Threat Flags

None. No server route, query or migration changed; both endpoints stay scoped by the gate's account id.

## Live look items for the orchestrator

Laptop 1440x900 and phone 390x844 on the test copy, My activity, Updates:

1. The x sits at each row's top right, 44px, muted, and the time on the laptop is left of it and not overlapped; on the phone the time stays under the text.
2. Clear all: on the phone at the right end of the part line, just above the list; on the laptop under the line, its words aligned with the line's words. Plain words, no box.
3. Pressing an x removes the row at once and a reload agrees; a bell open on another page no longer lists it.
4. Clear all asks "Clear all updates?" in the same box as the bell, Cancel keeps everything and puts focus back on Clear all, Clear empties the page to "No updates yet".
5. A moderator account sees both controls.

## Self-Check: PASSED

Files exist, commit `edcca7a8` is an ancestor of HEAD, gate results are in the final report.

## Orchestrator checks (2026-12-07)

- sz9 merged at 3293639d on top of quick 261207-niy (conflicts in the fake querier's fields and in internal/store/sqlc/updates.sql.go; the fake keeps both, sqlc generate and swag init were rerun on the merged sources, docs.go still package docs). Four niy tests assumed rows about finished or withheld reports still show; fixed in c71f00fa (the like rule store test passes the live reports; the finished Rescue comment row and the like rows on withheld and finished reports now want no row; the like case of TestBellRowsLeaveWhenTheReportEnds moved to the like test, which has a real comment and liker).
- td2 merged at 56bc2a73 with no conflicts.
- Full gate on a fresh database (p11_td2_gate, created and dropped) at 56bc2a73: go build and go vet clean; node --test web/*.mjs 2241 pass, 0 fail; go test ./... -p 1 -count=1 exit 0, 7634 PASS, 0 FAIL, 3 SKIP (the usual live and fixture skips).
- The test copy runs 56bc2a73. A test account whose rows were all about faded reports now gets an empty bell answer; its stored rows are untouched.
- Owner look on the test copy, 2026-12-07: asked for Clear all on the Updates heading line (002a37eb) and "make it little big" (64faef87, da5f7c39), then "looks good".
