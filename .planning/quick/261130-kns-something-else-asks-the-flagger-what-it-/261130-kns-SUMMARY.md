---
quick_id: 261130-kns
phase: quick
plan: 261130-kns
subsystem: flags
tags: [flag, moderation, accessibility, api]
status: complete
provides:
  - "FlagNoteNeededMessage and FlagReason.NeedsNote (internal/service/flag.go)"
  - "ValidateFlagInput refuses reason other with an empty or blank note (400 on note)"
  - "Flag box: What is it? label, aria-required and the needed line when Something else is ticked"
affects: [report flags, comment flags, Low data view, person page, API reference]
key-files:
  modified:
    - internal/service/flag.go
    - internal/service/comments.go
    - internal/api/handlers/flag.go
    - internal/api/handlers/comments.go
    - docs/docs.go
    - docs/swagger.json
    - docs/swagger.yaml
    - web/templates/flag_dialog.html.tmpl
    - web/static/js/flag.js
    - docs/MODERATION.md
    - internal/service/flag_test.go
    - internal/service/comments_test.go
    - internal/api/handlers/flag_note_e2e_test.go
    - internal/api/handlers/flag_e2e_test.go
    - internal/api/handlers/comments_e2e_test.go
    - web/flag_dialog_test.mjs
    - web/flag_contract_test.go
decisions:
  - "The rule lives in ValidateFlagInput, so report and comment flags share it and a hand made request is refused the same way"
  - "The needs note check runs after the reasons and length checks and before the position check"
  - "flag.js finds Something else through the data-needs-note hook, never by its value or words"
  - "Unticking Something else hides only the needed line; a server refusal of the words stays"
completed: 2026-11-30
actuals:
  tokens: 11600
  tasks: 2
  commits: 2
plan_head_before: d87641f0
plan_head_after: 3cd29aa0c22177ef8e905ef5023d7a186b08b827
---

# Quick 261130-kns: Something else asks the flagger what it is

Ticking Something else in the one Flag box turns the note into a required "What is it?" field.
Send with no words shows "Tell the moderators what it is." under the box and sends nothing. The
server refuses such a flag on reports and comments with 400 on `note`.

## Commits

| Task | Commit | What |
|------|--------|------|
| 1 (tracer) | 7be82bd9 | The server rule, its tests and the API reference |
| 2 | 3cd29aa0 | The Flag box asks What is it?, the contract pins and MODERATION.md |

## What changed

- **Server:** `ValidateFlagInput` refuses reason other with an empty or blank note, returning
  `ValidationError{Field: "note", Message: FlagNoteNeededMessage}`. This happens before the report
  is read, before the text check and before any write. The old single `reason` field with other is
  refused the same way. Other with words is stored and still screened, so a hateful note still gets
  422. The other four reasons need no note. Both handlers already turn this error into 400, so no
  handler code changed.
- **Flag box:**
  - The Something else box carries `data-needs-note`, and the note label has
    `id="flag-dialog-text-label"`.
  - flag.js `syncNoteNeeded()` sets the label ("What is it?" or the optional words) and
    `aria-required`. It runs on every tick change, on every open and at Send.
  - `onSendClick` checks `noteNeeded()` after the no reason check and before the wait check.
  - The needed line uses the existing `showTextError`: role alert, aria-invalid, aria-describedby
    and focus on the box. The ticks and the text stay.
  - Typing hides the line, and so does unticking Something else.
- **Surfaces:** the main page, the Low data view, the person page and comments (`openForComment`)
  all use the one partial and flag.js, so all follow the rule. The Low data view has no form post
  and no flag path that works without script. The Low data byte budget test passes.
- **API reference:** both flag routes and `FlagRequest.note` say the note is needed with other.
  Regenerated with swag v1.16.4, and only the flag lines moved.
- **Policy:** unchanged. It never says the note is always optional.
- **MODERATION.md:** one dated amendment for report flags and one for comment flags, plus a line
  saying comment flag notes are not yet shown to moderators.

## Moderator screen (item 3, read only)

- **Report items:** `GET /api/moderation/queue` sends `flags.notes`, and moderate.js
  `buildFlagNotes` draws each note under the reason chips with its reason labels, Something else
  included. `TestFlagReasonsAndNoteEndToEnd` now pins a note sent with all five reasons (Something
  else among them) as the newest item, labelled Something else. So the words of every new
  Something else flag on a report show there.
- **Comment items:** they show no flag notes today. `GET /api/moderation/comments` has no notes
  field, and `buildCommentFlags` draws labels only. The note is stored in `comment_flags.note`.
  moderate.js and moderate.css were not touched.

## Deviations from Plan

1. **Database names:** the run used `p9_kns_build_t1` and `p9_kns_build_gate`, as the orchestrator
   asked, instead of the plan's `p9_kns_t1` and `p9_kns_t2`. Both are dropped.
2. **Note field comment wording:** the `FlagRequest.Note` field comment becomes the swagger
   property description. It reads "Note is for the moderators only. It is needed when the reasons
   include other." with no task id, so the public API docs carry none. gofmt realigned the Note
   and Reason fields.
3. **Template comment:** the clause added to the top comment does not name `data-needs-note`, so
   the plan's gate count of 1 holds.
4. **Comment service subtest placement:** the new subtest sits just before the last "writes no
   update" subtest, so that subtest still runs after every flag.
5. **One extra node test:** unticking Something else keeps a server refusal of the words. It pins
   the plan's own `syncNoteNeeded` rule.
6. **Editing route:** the Edit and Write tools refused paths in this worktree. Files were edited as
   copies in the scratch folder and copied in, as the orchestrator allowed.

## Gate

- `go build ./...` and `go vet ./...` pass.
- `node --test web/*.mjs`: 1972 pass, 0 fail.
- Full `go test ./... -p 1 -count=1 -v` on a fresh `p9_kns_build_gate` under env -i:
  - 22 packages ok, 0 packages FAIL, no panic.
  - Top-level tests: 2729 PASS, 0 FAIL, 3 SKIP.
  - Subtests: 4673 PASS, 0 FAIL, 0 SKIP.
  - The 3 skips are by design: TestGeocodeLive, TestOfficialLive and TestScreeningFixture.
- Plan greps:
  - `FlagNoteNeededMessage` outside comments in flag.go: 2.
  - The sentence in flag.go: 1.
  - "optional note of at most 300" in the handlers and swagger.yaml: 0.
  - `data-needs-note` in the template: 1.
  - The label id: 1.
  - The optional label text: 1.
  - `aria-required` in flag.js: 2.
  - `'What is it?'`: 1.
  - Other tasks' files changed: none.

## Open items

- **Comment flag notes are never shown on the moderator screen.** Proposed follow up quick task,
  after the moderator View on the map task merges: add notes to the comment item on
  `GET /api/moderation/comments`, with reasons and labels, newest first and at most 20 as for
  reports. Then draw them with the existing `buildFlagNotes` in moderate.js.
- **Older flags keep no note.** Flags stored before this change keep none, such as the
  "Something else 1" the owner saw.

## Threat Flags

None. There is no new route, field or stored data. The note still goes through `ScreenAbuse`, is
shown to moderators only, and reaches the page only through setText.

## Self-Check: PASSED

- Commits 7be82bd9 and 3cd29aa0 are ancestors of HEAD.
- All 10 key source and doc files exist.

## Review

Five findings, two pairs of duplicates. Fix commit: 86f3be4f.

| Finding | Verdict | Outcome |
|---------|---------|---------|
| 1 and 3 (warning): a comment flag's Something else note is stored but no moderator can read it | Real, confirmed: `CommentModerationQueue` selects no note and `modCommentJSON` has no notes field | Not fixed here. It needs `moderate.js`, which this task may not touch, so a server only half would show nothing. Follow up quick task after the View on the map task merges: notes on each comment item of `GET /api/moderation/comments` (reasons, labels, newest first, at most 20), drawn by the existing `buildFlagNotes`. Until then the owner's request works for reports but not for comments. |
| 2 and 4 (nit): a note of only invisible characters passes with Something else | Real | Fixed. With a reason that needs a note, the note must hold at least one letter, number, punctuation mark or symbol (`flagNoteHasWords` in flag.go, `/[\p{L}\p{N}\p{P}\p{S}]/u` in flag.js). Zero width spaces, joiners, U+2060, U+FEFF and a lone accent are refused with 400 on note; Telugu words and emoji pass. One validator covers the report, comment and Low data paths. Notes with other reasons are kept as before. One line added to docs/MODERATION.md. |
| 5 (nit): Send keeps its grey hover fill after a refused tap on a phone | Real, old behaviour in chrome.css | Skipped: outside this task's files and the rule is to fix only what is asked. Todo if wanted: wrap `.btn--primary:hover` in `@media (hover: hover)`. |

Tests first: the new service, handler (report and comment) and dialog cases failed before the fix (3 service subtests, 1 dialog test) and pass after.

Gate on a fresh p9_kns_fix_gate (dropped after):
- `node --test web/*.mjs`: 1973 tests, 1973 pass, 0 fail.
- `go test ./... -p 1 -count=1` under env -i: 22 packages ok, 0 fail; 7409 tests and subtests pass (2729 top level), 3 skips by design (TestGeocodeLive, TestOfficialLive, TestScreeningFixture).
