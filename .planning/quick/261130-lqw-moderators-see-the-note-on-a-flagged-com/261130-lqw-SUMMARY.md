---
quick_id: 261130-lqw
slug: moderators-see-the-note-on-a-flagged-com
date: 2026-11-30
type: quick
status: complete
subsystem: moderation
tags: [moderation, comments, flags, privacy]
requires: [quick 261130-kns (Something else asks what it is), quick 261126-w3y (moderator names)]
provides: [flag_notes on GET /api/moderation/comments, What people wrote on the comment item]
affects: [internal/store/queries/comment_moderation.sql, internal/service/commentmoderation.go, internal/api/handlers/moderation.go, web/static/js/moderate.js]
tech-stack:
  added: []
  patterns: [one shared notes to JSON helper for report rows and comment items]
key-files:
  created:
    - internal/api/handlers/moderate_comment_notes_e2e_test.go
  modified:
    - internal/store/queries/comment_moderation.sql
    - internal/store/sqlc/comment_moderation.sql.go
    - internal/service/commentmoderation.go
    - internal/api/handlers/moderation.go
    - web/static/js/moderate.js
    - internal/store/comments_test.go
    - internal/store/moderation_test.go
    - internal/service/commentmoderation_test.go
    - internal/api/handlers/moderate_comments_e2e_test.go
    - web/moderate_views_test.mjs
    - web/flag_contract_test.go
    - docs/MODERATION.md
decisions:
  - "Comment flag notes go under a new flag_notes key beside flag_reasons, because a comment item's flags is already the count"
  - "History comment items do not change: they show no flag reasons today"
metrics:
  completed: 2026-11-30
  tasks: 2
actuals:
  tokens: 9800
  tasks: 2
  commits: 2
plan_head_before: d41878a58490614a1fec8e86fcfd581e4d99cbf3
plan_head_after: 7da28df5b5725417cb1140ae7748b8148c7afa6e
---

# Quick 261130-lqw: Moderators see the note on a flagged comment Summary

A flagged comment item on the moderator screen now shows What people wrote under its reason
labels, like a report item. GET /api/moderation/comments carries `flag_notes` on each item: the
open flags with a note, newest first, at most 20, each `{reasons: [{reason, label}], note}`,
never null and naming nobody.

## Commits

| Task | Commit | What |
| ---- | ------ | ---- |
| 1 (tracer) | 683fb290 | feat: SQL flag_notes column, sqlc, service decode, handler key with shared helper, moderate.js draw, store, e2e and node tests |
| 2 | 7da28df5 | test: service cap test, session pin entry, new moderator only e2e file, node markup and empty cases, contract order pin, MODERATION.md |

## What changed

- `CommentModerationQueue` selects `flag_notes`, copied from `FlagQueue` with `comment_flags`
  and `f.comment_id = c.id`. The inner select reads only id, reasons, note and created_at.
- `CommentModerationItem.FlagNotes` is decoded with the existing `decodeFlagNotes`.
- `modFlagNotesToJSON` is shared by `modRowToJSON` (report output unchanged, flag_note_e2e_test
  green) and `ModerationComments`.
- `buildCommentRow` appends `buildFlagNotes(item.flag_notes)` after the labels in the evidence
  block; the evidence block is added only when it has a child.
- Swagger: `swag init` moved nothing (these routes carry no swag directives).
- History comment items, the comment card and report items did not change.

## Gate (fresh p9_lqw_build_gate, env -i)

- go build ./... and go vet ./...: clean
- node --test web/*.mjs: 2030 pass, 0 fail, 0 skipped
- go test ./... -p 1 -count=1 -v: `--- PASS` 7423, `--- FAIL` 0, `--- SKIP` 3 (TestGeocodeLive,
  TestOfficialLive, TestScreeningFixture, by design), subtests included
- sqlc diff clean; plan grep gates all at their expected values

## Deviations from Plan

1. Databases were named p9_lqw_build_t1, p9_lqw_build_t2 and p9_lqw_build_gate (the run's
   prefix) in place of p9_lqw_t1 and p9_lqw_t2; all three were dropped.
2. Task 2's separate full `go test ./internal/...` on t2 was folded into the final full gate
   (a superset, run on a fresh database).
3. TestLqwCommentNotesOnlyForModerators gained a positive control: the signed in readers' comment
   lists must hold the comment words, so the no note check reads a real answer.
4. The e2e test of Task 1 moves Ben's flag back one minute before the reporter flags, so the
   newest first order does not rest on the clock.
5. Plan gate `gofmt -l` over changed Go files names internal/store/comments_test.go for one
   line that was already unformatted at 42c3d79d (line ~357, `[]int64{r3, a3};!same`). Left as
   is (not this task's line).
6. Edit and Write refused paths in this worktree (path guard), so edits were made through a
   small replace tool and copies in the scratch folder, as the task allowed.

## Open items

- Comment flags stored before quick 261130-kns may carry Something else with no note; they show
  labels only.

## Self-Check: PASSED

- internal/api/handlers/moderate_comment_notes_e2e_test.go exists
- 683fb290 and 7da28df5 are ancestors of HEAD
