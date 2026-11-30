---
quick_id: 261130-lqw
slug: moderators-see-the-note-on-a-flagged-com
date: 2026-11-30
type: quick
must_haves:
  truths:
    - "GET /api/moderation/comments gives every comment item a flag_notes list, never null: the open flags on that comment that carry a note, newest first, at most 20, each entry exactly {reasons: [{reason, label}], note}, the same shape and names as a report's flags.notes"
    - "A dismissed flag, and a flag with no note, never appears in flag_notes; after Keep the old notes are gone, and a later flag shows only its own note"
    - "No flag_notes entry names anyone: no username, account id, email or session; who flagged stays only in flagged_by under the quick 261126-w3y rule, never paired with a note"
    - "The comment item on the moderator screen reads like a report item: the reason labels, then the What people wrote list with each note's reason line and its words, drawn as plain text through buildFlagNotes"
    - "Only a moderator sees a comment flag note: the comment writer, the flaggers and a signed out client never get the note text on any public answer checked, and get 404 from /api/moderation/comments"
    - "History comment items, the comment card, the report items and the API reference do not change"
  artifacts:
    - path: internal/store/queries/comment_moderation.sql
      provides: "flag_notes column on CommentModerationQueue, the FlagQueue subquery over comment_flags"
    - path: internal/store/sqlc/comment_moderation.sql.go
      provides: "CommentModerationQueueRow.FlagNotes (generated)"
    - path: internal/service/commentmoderation.go
      provides: "CommentModerationItem.FlagNotes decoded by decodeFlagNotes"
    - path: internal/api/handlers/moderation.go
      provides: "modCommentJSON flag_notes and one shared notes to JSON helper"
    - path: web/static/js/moderate.js
      provides: "buildCommentRow draws buildFlagNotes(item.flag_notes) after the reason labels"
  key_links:
    - from: internal/store/queries/comment_moderation.sql
      to: internal/service/commentmoderation.go
      via: "CommentModerationQueueRow.FlagNotes read by decodeFlagNotes (internal/service/moderation.go)"
    - from: internal/service/commentmoderation.go
      to: internal/api/handlers/moderation.go
      via: "ModerationComments copies CommentModerationItem.FlagNotes into modCommentJSON.FlagNotes"
    - from: internal/api/handlers/moderation.go
      to: web/static/js/moderate.js
      via: "the flag_notes key of each item of GET /api/moderation/comments, read by buildCommentRow"
---

# Moderators see the note on a flagged comment

## Why

Owner on 2026-11-30: "i think if they pick somethis else. they should answer what it is". Quick
261130-kns (merged at 42c3d79d) made the note required when Something else is ticked, on report
flags and comment flags. On the moderator screen only report items show those notes (What people
wrote, under the reason labels). A comment item shows reason labels only, so a comment flagger's
answer is stored in `comment_flags.note` and no moderator ever reads it. After this task a
flagged comment item shows its notes the same way a report item does.

## Today (checked 2026-11-30 at 42c3d79d)

- Report side: `ReviewQueue`, `FlagQueue`, `PendingQueue` and `ReportForModeration` select a
  `flag_notes` jsonb column: the open flags with a note, newest first, at most 20, each
  `{reasons, note}`, `'[]'` when none (internal/store/queries/moderation.sql around line 160).
  The service decodes it with `decodeFlagNotes` (internal/service/moderation.go line ~267) into
  `[]ModerationFlagNote` (Reasons as `ModerationFlagReason{Reason, Label}`, unknown reasons
  skipped). The handler `modRowToJSON` (internal/api/handlers/moderation.go line ~186) turns them
  into `[]modFlagNoteJSON` (`reasons: [{reason, label}]`, `note`) under `flags.notes`.
  moderate.js `buildFlags` calls `buildFlagNotes(flags.notes)`, which draws a `ul.mod-flag-notes`
  with role list and aria-label NOTES_NAME ("What people wrote"), one `li.mod-flag-note` per note:
  a `p.mod-flag-note__reasons` line of the labels joined by ", " and a `p.mod-flag-note__text`,
  both through `Pinalert.setText`. It returns null for a non array or when no note has text.
- Comment side: `CommentModerationQueue` (internal/store/queries/comment_moderation.sql) selects no
  note. `CommentModerationItem` (internal/service/commentmoderation.go) has `FlagReasons []string`
  (labels only). `modCommentJSON` has `flag_reasons` (labels) and `flags` (an int count), so the
  notes cannot go under `flags.notes` on a comment item. `ModerationComments` builds the items.
  moderate.js `buildCommentFlags(item)` draws the labels; `buildCommentRow(item)` appends
  `mod-row__evidence` only `if (flags)`.
- History comment items: `CommentDecisionHistory` (decision_history.sql) selects no flag data and
  `buildHistoryCommentRow` draws only the facts line and the decision, no flag reasons. The owner's
  condition "History comment items too if they show flag reasons" is false, so History does not
  change. A decision dismisses the flags anyway.
- Swagger: the comment moderation handlers carry no swag directives ("an internal surface behind
  requireModerator"); `grep -c '@Router /api/moderation' internal/api/handlers/moderation.go` is 0
  and docs/swagger.yaml names no moderation route. So the API reference does not change.
- Privacy guard already in place: the route sits behind `requireModerator`, and
  `ModerationComments` starts with `modGuard` (moderator marker, 404 for anyone else,
  `Cache-Control: no-store`). Nothing about that changes.
- Pins that touch this:
  - internal/api/handlers/moderate_comments_e2e_test.go `TestModerateComments`: `modWalkKeys`
    walks every nested key of the list body against an `allowed` set; it must gain `flag_notes`,
    `note`, `reason` and `label` (`reasons` is already in it).
  - web/moderate_contract_test.go line ~1213: `buildCommentRow` plus `buildCommentFlags` must hold
    none of `innerHTML`, `textContent`, `createTextNode`, `author`, `username`, `email`,
    `account`, `'href'`.
  - web/moderate_kcd_contract_test.go `TestKcdItemOrder`: `buildCommentRow` order is
    `'mod-row__lead'`, `'mod-row__text mod-row__text--comment'`, `'mod-row__who'`,
    `'mod-row__evidence'`, `buildFacts(`, `'mod-row__actions'`.
  - web/flag_contract_test.go `TestModerateShowsFlagNotesAsText` pins `buildFlags` and
    `buildFlagNotes`.
  - docs/MODERATION.md lines 691-692 say "A comment flag's note is stored but not yet shown on this
    list (noted 2026-11-30, quick 261130-kns)".
- moderate.css: `.mod-row__evidence` and `.mod-row__part` are both flex columns with gap
  `--space-12`, so the notes list placed straight in a comment's evidence block gets the same
  spacing as in a report's part block. No CSS change.
- Helpers that exist: `testutil.SeedPerson(t, pool, email, username, public) int64`,
  `testutil.SeedReporterAccount(t, pool, email, sessionIDs...) int64`,
  `(*CommentModerationService).Keep(ctx, moderatorID, commentID)`, `modNoFollow`,
  `modWalkKeys`, `p813Setup`, `p812Send`, `p20Status`, and `p424Ordered` in
  web/flag_contract_test.go.

## Rules for every task

- Work only in /Users/swathivallabhaneni/code/pinalert/.claude/worktrees/comment-flag-notes
  (`<wt>` below; absolute paths, or `(cd <wt> && ...)`). If Write or Edit refuse a path there,
  edit a copy in your own scratch subfolder and `cp` it in. Never touch the main checkout or
  another worktree, never write into a .git folder, never push, merge, rebase or stash.
- Do not edit web/static/css/report-panel.css, web/static/js/map.js, web/static/js/report-page.js
  or web/static/js/comments.js (another task runs in another worktree). Touch only the files each
  task lists.
- Databases: only your own fresh local ones named `p9_lqw_*`. Before creating one, refuse if it
  exists: `psql -h localhost -d postgres -Atc "SELECT 1 FROM pg_database WHERE datname='p9_lqw_t1'"`
  must print nothing; then `createdb -h localhost p9_lqw_t1`. Drop it at the end of the task with
  `dropdb -h localhost p9_lqw_t1`. Never pinalert_test, pinalert, p9_owner_uat, p9_owner_uat2 or
  any database that is not local.
- Every `go test` runs under env -i. With a database:
  `env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL='postgres://localhost:5432/p9_lqw_t1?sslmode=disable' go test -p 1 ...`.
  Without one (database tests skip): `env -i PATH="$PATH" HOME="$HOME" TZ=UTC go test ...`.
- No server is started (no port was given). Every check is a test.
- No Python. Go, shell tools and node only. No images in the repo.
- Wording: no long dashes (U+2014, U+2013) or ellipsis characters anywhere; no new screen words
  (the comment item reuses NOTES_NAME and the existing note drawing).
- Every pinned test you change keeps its meaning and gets a note
  "Amended 2026-11-30 (owner, quick 261130-lqw): ..." saying why. New Go and JS comments name the
  quick task and the owner's words, as earlier quick tasks do.
- Commits are path limited: `git -C <wt> add -- <paths>` then
  `git -C <wt> commit -F <msgfile> -- <paths>` (message file in your scratch folder), subject
  `feat(quick-261130-lqw): ...` (or `test(...)`), a short body, last line exactly
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Never commit STATE.md, ROADMAP.md,
  REQUIREMENTS.md, images or scratchpad files.

## Task 1 (tracer): a comment flag note reaches the moderator's comment item, end to end

The one path: a noted flag on a comment is read by `CommentModerationQueue`, decoded by the
service, sent as `flag_notes` on the item of GET /api/moderation/comments, and drawn in the
comment item as What people wrote under the reason labels. Tests first: write the new cases, run
them, see them fail (a compile failure counts as red), then change the code.

Files:
- internal/store/queries/comment_moderation.sql
- internal/store/sqlc/comment_moderation.sql.go (generated by `sqlc generate`, never by hand)
- internal/service/commentmoderation.go
- internal/api/handlers/moderation.go
- web/static/js/moderate.js
- internal/store/comments_test.go
- internal/api/handlers/moderate_comments_e2e_test.go
- web/moderate_views_test.mjs

Steps:

1. Store test first, internal/store/comments_test.go, new `TestCommentModerationQueueFlagNotes`
   on a `cmtNewWorld` (alice writes the comments; carol, bob and the reporter flag; insert flags
   through `pool.Exec` with explicit `created_at` values so the order is fixed):
   - one comment with three open flags: carol `{spam,false}` note "first <b>note</b>" (oldest),
     bob `{other}` with no note (an old flag from before quick 261130-kns), the reporter `{other}`
     note "It is an advert." (newest). Its row's `FlagNotes` decodes to exactly two entries, newest
     first: `{reasons:["other"], note:"It is an advert."}` then
     `{reasons:["spam","false"], note:"first <b>note</b>"}`; every entry has only the keys
     `reasons` and `note` (decode into `[]map[string]json.RawMessage` and check `len == 2`, as
     `TestReportFlagsReasonsAndNote` in moderation_test.go does).
   - a comment only marked `needs_review` with no flags has `FlagNotes` exactly `[]`.
   - dismissing the newest flag (`UPDATE comment_flags SET dismissed_at = now() WHERE ...`) leaves
     only the older note.
   Run it on p9_lqw_t1 and see it fail to compile (no `FlagNotes` field yet).
2. internal/store/queries/comment_moderation.sql, `CommentModerationQueue`: add a column
   `flag_notes` after `flag_reasons`, copied word for word from the `flag_notes` column of
   `FlagQueue` in moderation.sql (the COALESCE over `jsonb_agg(jsonb_build_object('reasons',
   n.reasons, 'note', n.note) ORDER BY n.created_at DESC, n.id DESC)` of an inner select ordered
   the same way with `LIMIT 20`, `'[]'::jsonb` when none, cast `::jsonb`), with `report_flags`
   replaced by `comment_flags` and `f.report_id = r.id` replaced by `f.comment_id = c.id`; keep
   `f.dismissed_at IS NULL AND f.note IS NOT NULL`. The inner select reads only `f.id`,
   `f.reasons`, `f.note`, `f.created_at`: no account id and no username, so no name is ever paired
   with a note. Amend the query's Columns comment and the file header with one dated sentence
   (Amended 2026-11-30, owner, quick 261130-lqw: "they should answer what it is"): flag_notes holds
   each open flag's reasons and note for moderators only and names nobody; who flagged stays in
   CommentModerationNames.
3. Run `(cd <wt> && sqlc generate)`, then `(cd <wt> && sqlc diff)` (must print nothing). Only
   internal/store/sqlc/comment_moderation.sql.go may change (`CommentModerationQueueRow` gains
   `FlagNotes []byte`); `git -C <wt> status --short -- internal/store/sqlc/` must name only that
   file.
4. internal/service/commentmoderation.go:
   - `CommentModerationItem` gains `FlagNotes []ModerationFlagNote` with a comment: the open
     flags with a note, newest first, at most 20, each with its reasons and labels; never nil; it
     names nobody (quick 261130-lqw).
   - In `Queue`, decode each row with the existing `decodeFlagNotes(r.FlagNotes)` (same package,
     internal/service/moderation.go); on error return
     `fmt.Errorf("service: decoding flag notes of comment %d: %w", r.ID, err)`, like the flaggers
     error just above it. Set `FlagNotes` on the item.
5. internal/api/handlers/moderation.go:
   - Add one helper `modFlagNotesToJSON(notes []service.ModerationFlagNote) []modFlagNoteJSON`
     holding the loop that is in `modRowToJSON` today (never nil, `make(..., 0, len(notes))`), and
     make `modRowToJSON` call it. The report output must stay byte for byte the same
     (flag_note_e2e_test pins it).
   - `modCommentJSON` gains `FlagNotes []modFlagNoteJSON` with tag `json:"flag_notes"`, placed
     after `FlagReasons`, with a comment: the key sits beside `flag_reasons` because a comment's
     `flags` is already the count; each entry is the same `{reasons:[{reason,label}], note}` as a
     report's `flags.notes`; never null; names nobody (quick 261130-lqw, owner 2026-11-30).
   - `ModerationComments` sets `FlagNotes: modFlagNotesToJSON(it.FlagNotes)`. Amend the doc
     comment of `modCommentJSON` by one dated sentence.
   - Do not add swag directives to any moderation handler.
6. web/static/js/moderate.js, `buildCommentRow(item)` only: right after
   `var flags = buildCommentFlags(item);` add `var notes = buildFlagNotes(item.flag_notes);`;
   then `evidence.appendChild(flags)` when `flags` is set, `evidence.appendChild(notes)` when
   `notes` is set, and `row.appendChild(evidence)` when `evidence.firstChild` is set (this
   replaces today's `if (flags) {...}` block). Keep the source order lead, text, who, evidence,
   `buildFacts(`, actions. Do not write any of `innerHTML`, `textContent`, `createTextNode`,
   `author`, `username`, `email`, `account` or `'href'` inside `buildCommentRow` or
   `buildCommentFlags`, not even in a comment. Amend the comment above `buildCommentRow` by one
   dated sentence (the item now shows What people wrote under the labels, like a report item).
   `buildFlagNotes`, `buildCommentFlags`, `buildCommentCard` and `buildHistoryCommentRow` do not
   change.
7. E2E, internal/api/handlers/moderate_comments_e2e_test.go:
   - `p813Item` gains `FlagNotes []map[string]any` with tag `json:"flag_notes"`.
   - In `TestModerateComments` "the list shows the words, ...": every one of the four items has a
     non nil, empty `FlagNotes` (nobody wrote a note there); add `"flag_notes": true`,
     `"note": true`, `"reason": true` and `"label": true` to `allowed`, with a dated note (the
     notes of quick 261130-lqw name nobody).
   - New `TestModerateCommentFlagNotes` on its own `p813Setup`: Ann posts a comment; Ben flags it
     `{"reasons":["spam","false"],"note":"  Looks copied.  "}`; then the reporter flags it
     `{"reasons":["other"],"note":"It is an advert."}`. The moderator's list item for that comment
     has `flag_notes` deep equal (generic decode) to
     `[{"note":"It is an advert.","reasons":[{"reason":"other","label":"Something else"}]},
     {"note":"Looks copied.","reasons":[{"reason":"spam","label":"Spam or gibberish"},{"reason":"false","label":"False or a hoax"}]}]`
     (newest first, trimmed, labels from the dialog), and `flagged_by` is still
     `["rep_p813","ben_p813"]`, newest first, under the w3y rule.
8. Node, web/moderate_views_test.mjs, new test `lqw: a comment item shows what people wrote
   under its labels` using `kcdOpen('comments', 'comments', 0, { comments: [...] })` with
   `COMMENTS[0]` plus `flag_reasons: ['Something else']` and `flag_notes: [{ note: 'It is an
   advert.', reasons: [{ reason: 'other', label: 'Something else' }] }]`:
   - the item's `.mod-row__evidence` children are, in order, the `.mod-tags` list then the
     `.mod-flag-notes` list;
   - the notes list has role list and aria-label 'What people wrote';
   - its one `li` reads `['mod-flag-note__reasons|Something else', 'mod-flag-note__text|It is an advert.']`
     (same shape as the report assertion in the kcd evidence test);
   - the item text does not contain 'What people wrote' (as for reports, the name is for a screen
     reader only).
9. Run, see green, commit `feat(quick-261130-lqw): moderators see a comment flag's note`.

Verify:
- `(cd <wt> && env -i PATH="$PATH" HOME="$HOME" TZ=UTC go build ./... && env -i PATH="$PATH" HOME="$HOME" TZ=UTC go vet ./...)`;
  `(cd <wt> && gofmt -l $(git diff --name-only 42c3d79d -- '*.go'))` prints nothing.
- `(cd <wt> && sqlc diff)` prints nothing and exits 0.
- On p9_lqw_t1 under env -i, from `<wt>`:
  `go test -p 1 ./internal/store/ ./internal/service/ ./internal/api/... -run 'CommentModeration|ModerateComment|FlagReasonsAndNote|W3y|ModerationRowsCarryNoSessionID'`
  passes, then the full `go test -p 1 ./internal/...` passes.
- `(cd <wt> && node --test web/moderate_views_test.mjs)` passes, then `node --test web/*.mjs`;
  under env -i `go test ./web/...` passes.
- Gates (run from `<wt>`):
  `grep -c 'flag_notes' internal/store/queries/comment_moderation.sql` [HEAD=0 EXPECT>=1];
  `grep -c 'FlagNotes' internal/store/sqlc/comment_moderation.sql.go` [HEAD=0 EXPECT>=1];
  `grep -v '^[[:space:]]*//' internal/service/commentmoderation.go | grep -c 'decodeFlagNotes('` [HEAD=0 EXPECT=1];
  `grep -c 'json:"flag_notes"' internal/api/handlers/moderation.go` [HEAD=0 EXPECT=1];
  `grep -v '^[[:space:]]*//' web/static/js/moderate.js | grep -c 'buildFlagNotes(item.flag_notes)'` [HEAD=0 EXPECT=1];
  `grep -v '^[[:space:]]*//' web/static/js/moderate.js | grep -c 'buildFlagNotes('` [HEAD=2 EXPECT=3];
  `awk '/-- name: CommentModerationQueue/,/LIMIT sqlc.arg\(row_limit\);/' internal/store/queries/comment_moderation.sql | grep -v '^[[:space:]]*--' | grep -c -e username -e account_id` [HEAD=0 EXPECT=0].
- Drop p9_lqw_t1.

Done: a moderator who opens a flagged comment sees, under its reason labels, What people wrote
with each noted flag's reasons and words, newest first, exactly as on a report item; the comment
list JSON carries `flag_notes` beside `flag_reasons`, never null and naming nobody.

## Task 2: pin the cap, the privacy and the plain text, and fix the docs

Files:
- internal/service/commentmoderation_test.go
- internal/store/moderation_test.go (one entry in `TestModerationRowsCarryNoSessionID`)
- internal/api/handlers/moderate_comment_notes_e2e_test.go (new)
- web/moderate_views_test.mjs
- web/flag_contract_test.go
- docs/MODERATION.md

Steps:

1. Service (DB), internal/service/commentmoderation_test.go: give the rig a sibling of `flagBy`,
   for example `flagWithNote(t, commentID, accountID, note string, at time.Time, reasons ...string)`
   that inserts `note` and `created_at` too. New `TestCommentModerationQueueNotesCap`:
   - one comment flagged by 22 accounts (seed extra accounts with
     `testutil.SeedReporterAccount`), notes "note 01" to "note 22", "note 22" the newest: the
     item's `FlagNotes` has 20 entries, "note 22" down to "note 03", and `Flags` is 22;
   - one of those flags is inserted with `ARRAY['spam','other']` (the dialog order the service
     stores): its entry's `Reasons` are
     `[{FlagSpam, "Spam or gibberish"}, {FlagOther, "Something else"}]`, and every `Label` equals
     `service.FlagReasonLabel(Reason)`. `decodeFlagNotes` keeps the stored order; do not change
     it (the report path and flag_note_e2e_test depend on it);
   - a comment with flags and no notes, and a held comment with no flags, each have a non nil,
     empty `FlagNotes`;
   - after `m.svc.Keep(ctx, m.moderator, id)` on the 22 flag comment it leaves the list; a new flag
     with a note by one more account brings it back with exactly that one note (the dismissed
     ones are gone).
2. internal/store/moderation_test.go `TestModerationRowsCarryNoSessionID`: add
   `sqlcgen.CommentModerationQueueRow{}` to the list with a dated note (its new FlagNotes field
   carries no session, email or account).
3. New e2e file internal/api/handlers/moderate_comment_notes_e2e_test.go, package
   `handlers_test`, a header comment naming quick 261130-lqw and the owner's words, every new
   package level name prefixed `lqw`. It reuses `p813Setup`, `p812Send`, `p20Status`,
   `modWalkKeys`, `modNoFollow`, `testutil.SeedPerson` and the direct insert style of
   `TestW3yFlaggersCapAndNoPoster` (moderator_names_e2e_test.go).
   - `TestLqwCommentNotesCapAndOrder`: on one comment by Ann, 22 flaggers seeded with
     `testutil.SeedPerson` and flags inserted straight into `comment_flags` with notes
     "lqw note 01" to "lqw note 22" and `created_at` `now() - make_interval(mins => 23 - i)`;
     one more noted flag ("lqw dismissed note") that is then dismissed with an UPDATE; one more
     flag with no note. The moderator's item has 20 `flag_notes`, "lqw note 22" first and
     "lqw note 03" last, and the body never holds "lqw dismissed note"; `flags` is 23 (22 noted
     plus the one without a note); each entry's keys are exactly `note` and `reasons`, each
     reason's keys exactly `reason` and `label`; no key anywhere in the body contains email,
     session, account or flagger (lower case match, as flag_note_e2e_test does). Then the
     moderator Keeps the comment (POST /api/moderation/comments/{id}/keep, 200) and it leaves the
     list.
   - `TestLqwCommentNotesOnlyForModerators`: Ann posts a comment, Ben flags it with the note
     "lqw only moderators read this". First the moderator's list holds that note (so the absence
     checks below are not on an empty fixture). Then for Ann (the writer), Ben (the flagger), the
     reporter and a signed out client (`&http.Client{CheckRedirect: modNoFollow}`): GET
     `/api/reports/{report}/comments`, `/api/updates`, `/?report={report}` and `/` each hold
     neither the note text nor `flag_notes`; and Ann, Ben and the reporter get 404 from
     GET `/api/moderation/comments`. If a public answer is found to carry the note, stop and
     report it; do not change that surface in this task.
4. Node, web/moderate_views_test.mjs:
   - In `kcd: a label or a note that looks like markup is drawn as plain text and adds no
     element`, give the comment case `flag_notes: [{ note: bad, reasons: [{ label: bad }] }]`
     and assert the comment item's `.mod-flag-note__reasons` and `.mod-flag-note__text` read
     `[bad]` and it holds no `img`, with a dated note.
   - New test `lqw: a comment item with no notes draws no notes list`: `flag_notes` missing, `[]`,
     and `[{ note: '', reasons: [] }]` each give no `.mod-flag-notes` in the item, and the labels
     read as before.
5. Contract, web/flag_contract_test.go `TestModerateShowsFlagNotesAsText`: add, with a dated
   note, `p424Ordered(t, "buildCommentRow", jsFunctionBody(t, js, "buildCommentRow(item)"), ...)`
   over `buildCommentFlags(item)`, `buildFlagNotes(item.flag_notes)`,
   `evidence.appendChild(notes)`, `buildFacts(`. Leave the existing pins as they are.
6. docs/MODERATION.md, the Flagged comments paragraph (lines ~687-698): strike
   "A comment flag's note is stored but not yet shown on this list (noted 2026-11-30, quick
   261130-kns)." with `~~` and add right after it: Amended 2026-11-30 (owner, quick 261130-lqw:
   "they should answer what it is"): each row also carries `flag_notes`, the open flags with a
   note, newest first, at most 20, each with its reasons and labels, the same as a report's
   `flags.notes`, naming nobody; the item shows them as What people wrote under the labels
   (`TestModerateCommentFlagNotes`, `TestLqwCommentNotesOnlyForModerators`). Keep it plain, no
   long dashes. No other doc changes.
7. API reference check: `(cd <wt> && swag init -g internal/api/router.go -o docs)` then
   `git -C <wt> status --short -- docs/docs.go docs/swagger.json docs/swagger.yaml` must print
   nothing (these routes have no swag directives). If anything moves, restore it with
   `git -C <wt> checkout -- docs/docs.go docs/swagger.json docs/swagger.yaml`, stop and report;
   do not commit it.
8. Commit `test(quick-261130-lqw): pin comment flag notes for moderators only`.

Verify:
- On p9_lqw_t2 under env -i, from `<wt>`:
  `go test -p 1 ./internal/store/ ./internal/service/ ./internal/api/... -run 'CommentModeration|ModerateComment|Lqw|ModerationRowsCarryNoSessionID|W3y|FlagReasonsAndNote|Swagger'`
  passes, then the full `go test -p 1 ./internal/...` passes.
- `(cd <wt> && node --test web/*.mjs)` and, under env -i, `go test ./web/...` pass.
- `go vet ./...` and `gofmt -l` on the changed Go files print nothing.
- Gates (from `<wt>`):
  `grep -c 'quick 261130-lqw' docs/MODERATION.md` [HEAD=0 EXPECT>=1];
  `grep -v '^[[:space:]]*//' web/flag_contract_test.go | grep -c 'buildFlagNotes(item.flag_notes)'` [HEAD=0 EXPECT=1];
  `git diff --name-only 42c3d79d -- docs/docs.go docs/swagger.json docs/swagger.yaml` prints nothing [HEAD=empty];
  `git diff --name-only 42c3d79d -- web/static/css/report-panel.css web/static/js/map.js web/static/js/report-page.js web/static/js/comments.js` prints nothing [HEAD=empty];
  `git diff --name-only 42c3d79d -- internal/store/queries/decision_history.sql` prints nothing (History unchanged).
- Drop p9_lqw_t2; `psql -h localhost -d postgres -Atc "SELECT datname FROM pg_database WHERE datname LIKE 'p9_lqw%'"`
  prints nothing.

Done: the cap of 20, newest first, dismissed and unnoted flags left out, nameless entries, the
moderator only reach and the plain text drawing are each pinned by a test, and the docs say
comment flag notes are shown.

## Threats

- Moderator API to browser is the trust boundary. The note is a stranger's free text. It reaches
  the page only through `buildFlagNotes`, which uses `Pinalert.setText` (T-lqw-01, tampering or
  script injection, medium, mitigate: the markup note node test and the existing contract pin
  that `buildFlagNotes` holds no `innerHTML`).
- The note is moderator only information. It is added only to GET /api/moderation/comments,
  behind `requireModerator` and `modGuard` (404 for everyone else, no-store) (T-lqw-02,
  information disclosure, high, mitigate: `TestLqwCommentNotesOnlyForModerators` checks the
  writer, the flaggers and a signed out client on the public answers and the 404).
- A note must not identify its flagger. The notes subquery selects no account id or username and
  the entries carry only reasons and note (T-lqw-03, information disclosure, medium, mitigate: the
  SQL gate, the store and e2e key checks, and `TestModerationRowsCarryNoSessionID`).
- A comment with many flags could grow the answer. The notes are capped at 20 per comment, as for
  reports, inside a list capped at 200 (T-lqw-04, denial of service, low, mitigate: the cap tests).
- No new table, no migration, no install, no new route.

## Open items to report in the SUMMARY (do not build here)

- Comment flags stored before quick 261130-kns may carry Something else with no note; they show
  labels only.
