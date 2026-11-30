---
quick_id: 261130-kns
slug: something-else-asks-the-flagger-what-it-
date: 2026-11-30
type: quick
must_haves:
  truths:
    - "In the one Flag box (reports on the main page, the Low data view and the person page, and comments), ticking Something else changes the note label to What is it? and marks the note box aria-required; unticking it puts back Tell the moderators more (optional) and drops aria-required; a fresh open always starts optional"
    - "Send with Something else ticked and an empty or blank note sends nothing and shows Tell the moderators what it is. under the box, tied to it by aria-describedby, with role alert, aria-invalid and focus on the box; the ticks and the text stay; typing hides the line"
    - "Every other reason, alone or together, still sends with no note"
    - "The server refuses reason other with an empty or blank note, for reports and comments, with 400 on field note and the same sentence, before anything is read or written and without a text check call; the old single reason field with other is refused the same way"
    - "Reason other with a note is stored as before, and the note still goes through the text check (a refused note is still 422 and stores nothing)"
    - "On the moderator screen, a report's Something else note shows in the What people wrote list under the reason chips, with Something else on the note's reason line; comment items show no flag notes at all today, and this task does not change that (moderate.js is another task's file)"
    - "The API reference says the note is needed with other; the Policy does not change"
  artifacts:
    - path: internal/service/flag.go
      provides: "FlagNoteNeededMessage, FlagReason.NeedsNote, and the rule inside ValidateFlagInput"
    - path: web/templates/flag_dialog.html.tmpl
      provides: "data-needs-note on the Something else box and an id on the note label"
    - path: web/static/js/flag.js
      provides: "noteNeeded, syncNoteNeeded and the check in onSendClick"
    - path: docs/swagger.yaml
      provides: "regenerated flag route descriptions"
  key_links:
    - from: internal/service/flag.go
      to: internal/service/comments.go
      via: "CommentService.Flag calls ValidateFlagInput first, so one rule covers both"
    - from: internal/api/handlers/flag.go
      to: internal/service/flag.go
      via: "FlagReport maps ValidationError to 400 on ve.Field (unchanged)"
    - from: internal/api/handlers/comments.go
      to: internal/service/flag.go
      via: "writeCommentError maps ValidationError to 400 on ve.Field (unchanged)"
    - from: web/static/js/flag.js
      to: web/templates/flag_dialog.html.tmpl
      via: "the data-needs-note box and #flag-dialog-text-label"
    - from: web/static/js/flag.js
      to: internal/api/handlers/flag.go
      via: "handleAnswer sends a 400 on field note to showTextError (unchanged)"
---

# Something else asks the flagger what it is

## Why

Owner on 2026-11-30, looking at a flagged report on the moderator screen that showed the chips
"False or a hoax 4" and "Something else 1" with nothing to say what the something else was: "i
think if they pick somethis else. they should answer what it is".

Today the note is optional for every reason, so a Something else flag can arrive with no words.
After this task the Flag box asks "What is it?" when Something else is ticked and will not send
without an answer, and the server refuses such a flag too. Flags already stored stay as they are.

## Today (checked 2026-11-30 on flag-other-note-261130 at a81e9c82)

- One rule function: `ValidateFlagInput` (internal/service/flag.go) is step 1 of both
  `FlagService.Flag` (reports) and `CommentService.Flag` (internal/service/comments.go, line ~848).
  It checks reasons, trims the note, checks 300 characters and the position. The note then goes
  through `ScreenAbuse` only when it is not empty.
- Handlers: `FlagReport` (internal/api/handlers/flag.go) and `FlagComment`
  (internal/api/handlers/comments.go, `writeCommentError`) both already turn a
  `service.ValidationError` into 400 with `ve.Field` and `ve.Message`. No handler code change is
  needed, only their swag text.
- Dialog: web/templates/flag_dialog.html.tmpl, the five tick boxes, then
  `<label for="flag-dialog-text" class="flag-dialog__text-label">Tell the moderators more (optional)</label>`
  (no id), the textarea, `#flag-dialog-count`, `#flag-dialog-text-error` (hidden).
- flag.js: `handleAnswer` already sends a 400 or 422 on field note to `showTextError`, which sets
  the text, role alert, aria-invalid, aria-describedby flag-dialog-text-error and focuses the box.
  `refs.reasons` has a change listener (`hideChooseReason`). `showDialog` clears ticks and text.
- Pins that shape the client (keep them, do not amend them away):
  - web/flag_contract_test.go `TestFlagDialogCopy`: flag.js (comments stripped) must hold no reason
    label and no quoted reason slug. So flag.js finds the Something else box through a markup
    hook, never by its value or words.
  - `TestFlagDialogMatchesServerReasons`: the textarea tag holds no `required` (which would also
    match `aria-required`), and the ordered pin starts the label with `<label for="flag-dialog-text"`.
    So aria-required is set from JS only, and the new id goes after `for`.
  - `TestFlagDialogCopy` pins `>Tell the moderators more (optional)</label>` in the template, so
    the template keeps that text; JS swaps it.
  - `TestFlagSendOutcomes` pins the order in `onSendClick`: `if (sending)`, `checkedReasons(`,
    `showChooseReason(`, `flagWait`, `waitMessageNow(`, `return`, `sendFlag(reasons, refs.text.value)`.
    The new check goes after `showChooseReason(` and before `flagWait`.
- Low data view: web/templates/low.html.tmpl line 109 includes the same partial and line 117 loads
  flag.js; low.js mounts `PinalertFlag.createFlagControl` (line ~457). There is no form post and
  no no-script flag path; internal/api/handlers/low.go has no flag route. So the Low data view
  follows the rule with no extra work. Size budget: measured total 752410 of 779264 bytes, about
  27 KB of room, so no re-measure.
- Person page (person.html.tmpl line 241, person-reports.js) and comments (comments.js
  `PinalertFlag.openForComment`) use the same dialog and script.
- Moderator screen (item 3, read only, moderate.js and moderate.css are another task's files):
  - Reports: `GET /api/moderation/queue` sends `flags.notes` (open flags with a note, newest
    first, at most 20, each with its reasons and labels). moderate.js `buildFlags` draws the reason
    chips, then `buildFlagNotes` draws the What people wrote list: each item is a line of its
    reason labels (so "Something else") and the note text, through setText. Pinned by
    internal/api/handlers/flag_note_e2e_test.go (wantNotes holds an other note with the label
    Something else) and web/flag_contract_test.go `TestModerateShowsFlagNotesAsText`. So once a
    note is required, every new Something else flag on a report shows its words there.
  - Comments: `GET /api/moderation/comments` sends `flag_reasons` (labels only).
    `CommentModerationItem` has no notes, internal/store/queries/comment_moderation.sql selects no
    note, and moderate.js `buildCommentFlags` draws labels only. docs/MODERATION.md says a comment
    row shows "the flag reasons and the count". So a comment flag note, Something else or not, is
    stored in `comment_flags.note` but never shown to a moderator. Showing it needs a server field
    and a moderate.js change. That is out of bounds here: report it as an open item and propose a
    follow up quick task after the moderator View on the map task merges.
- Swagger: the @Description of both flag routes and their @Param say the note is optional;
  `FlagRequest` doc comment too. docs/ regenerated with local swag v1.16.4 at HEAD is byte for
  byte the same as the committed docs/ (checked), so a regeneration moves only what this task
  changes.
- Policy (web/templates/legal_body.html.tmpl lines 158 and 164): "Flags you send, and their
  reasons." and "with any note you add". Neither says the note is always optional, so the Policy
  does not change and `policyLastUpdated` does not move.
- docs/MODERATION.md line 378 ("an optional ... box") and line 674 ("the same optional note") call
  the note optional: one dated amendment each.
- No port was given for this run: start no server. Every check here is a test.

## Rules for every task

- Work only in /Users/swathivallabhaneni/code/pinalert/.claude/worktrees/flag-other-note (absolute
  paths, or `(cd ... && ...)`). If Write or Edit refuse a path there, edit a copy in your scratch
  folder and `cp` it in. Never touch the main checkout or another worktree, never write into a
  .git folder, never push, merge, rebase or stash.
- Do not edit comments.js, map.js, report-page.js, moderate.js or moderate.css (other tasks run
  in other worktrees). Touch only the files listed in each task.
- Databases: only your own fresh local ones named `p9_kns_*`. Before creating one, refuse if it
  exists: `psql -h localhost -d postgres -Atc "SELECT 1 FROM pg_database WHERE datname='p9_kns_t1'"`
  must print nothing; then `createdb -h localhost p9_kns_t1`. Drop it at the end
  (`dropdb -h localhost p9_kns_t1`). Never pinalert_test, pinalert, p9_owner_uat, p9_owner_uat2 or
  any database that is not local.
- Every `go test` runs under env -i, so no database setting leaks in from a shell. With a
  database: `env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL='postgres://localhost:5432/p9_kns_t1?sslmode=disable' go test -p 1 ...`.
  Without one (database tests then skip): `env -i PATH="$PATH" HOME="$HOME" TZ=UTC go test ...`.
- No Python at all. Go, shell tools and node only. No images in the repo.
- Wording: no long dashes (U+2014, U+2013) or ellipsis characters anywhere, few plain words, the
  owner's words exactly: label "What is it?", line "Tell the moderators what it is.". Keep
  wording neutral about the project's purpose (the orchestrator's word list).
- Every pinned test you change keeps its meaning and gets a note
  "Amended 2026-11-30 (owner, quick 261130-kns): ..." saying why. When an old test sends reason
  other with no note, add a note to its body so it still reaches the status it expects (201, 404
  or 409); never change an expected status to 400.
- New Go comments name the quick task and the owner's words, as earlier quick tasks do.
- Commits are path limited: `git -C <wt> add -- <paths>` then
  `git -C <wt> commit -F <msgfile> -- <paths>`, subject `feat(quick-261130-kns): ...` (or
  `test(...)`, `docs(...)`), a short body, last line exactly
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Never commit STATE.md, ROADMAP.md,
  REQUIREMENTS.md, images or scratchpad files.

## Task 1 (tracer): the server refuses Something else without a note, end to end

The one path: a flag with reason other and no words reaches `ValidateFlagInput` through either
route, is refused with 400 on note, and the dialog's existing `handleAnswer` shows that sentence
under the note box. Tests first: write the new cases, run them, see them fail, then change the
code.

Files:
- internal/service/flag.go
- internal/service/comments.go (the doc comment of `CommentService.Flag` step 1 only)
- internal/api/handlers/flag.go (swag text and the `FlagRequest` doc comment only)
- internal/api/handlers/comments.go (swag text of `FlagComment` only)
- docs/docs.go, docs/swagger.json, docs/swagger.yaml (generated)
- internal/service/flag_test.go
- internal/service/comments_test.go
- internal/api/handlers/flag_note_e2e_test.go
- internal/api/handlers/flag_e2e_test.go
- internal/api/handlers/comments_e2e_test.go
- web/flag_dialog_test.mjs (one new test only, see step 7)

Steps:

1. Tests first (service, no DB), internal/service/flag_test.go:
   - `TestServerCopyFlag`: add `FlagNoteNeededMessage` = "Tell the moderators what it is." with
     `assertServerCopy`. Add a check that `r.NeedsNote()` is true for `service.FlagOther` and false
     for the other four (loop over `service.FlagReasons`).
   - New `TestFlagOtherNeedsNote` on `ValidateFlagInput`: other alone with no note, other with a
     blank note (spaces, tab, newline), and other plus spam with no note each give
     `ValidationError{Field: "note", Message: FlagNoteNeededMessage}`; other with a note returns the
     trimmed note; each of spam, abusive, false, dangerous alone with no note passes; other with a
     301 character note gives `FlagNoteTooLongMessage` (not the needed line); an unknown reason
     with other and no note gives the reasons error first (`FlagReasonsBadMessage`).
   - New `TestFlagServiceOtherNeedsNote` on `FlagService.Flag` with `fakeFlagQuerier` and
     `fakeTextScreener`: other with no note makes no querier call (`q.calls` empty), no screener
     call, no insert, and returns the note ValidationError; other with a note is screened once and
     stored trimmed with reasons ["other"]; other with a hateful note is `FlagNoteRejectedError`
     and inserts nothing (the text check still runs); spam with no note is stored with a NULL note
     and no screener call.
   - Amend (dated note) the cases that send other with no note today: in `TestValidateFlagInput`
     "one reason", "set is put in dialog order" and "all five" get a note and the matching
     `wantNote`; in `TestFlagServiceRules` give the case struct a `note` field passed into
     `FlagInput`, and set a note on "zero moderation value reads as clear" (it keeps FlagOther);
     in `TestFlagServiceNote` change the reasons sent from other and false to false and dangerous
     (want ["false","dangerous"]), so its no note and blank note cases keep testing a NULL note.
   - Run `env -i PATH="$PATH" HOME="$HOME" TZ=UTC go test ./internal/service/ -run 'ServerCopyFlag|FlagOtherNeedsNote|FlagServiceOtherNeedsNote|ValidateFlagInput|FlagServiceRules|FlagServiceNote'`
     and see the new cases fail (FlagNoteNeededMessage and NeedsNote do not exist yet, so a
     compile failure is the expected red).
2. internal/service/flag.go:
   - `FlagNoteNeededMessage = "Tell the moderators what it is."` in the message block, with a
     comment: answers reason other with no note (owner 2026-11-30, quick 261130-kns: "if they pick
     something else they should answer what it is").
   - `func (r FlagReason) NeedsNote() bool`, true only for `FlagOther`.
   - In `ValidateFlagInput`, after the 300 character check and before the position check: if any
     ordered reason `NeedsNote()` and the trimmed note is empty, return
     `ValidationError{Field: "note", Message: FlagNoteNeededMessage}`.
   - Amend the doc comments that call the note optional: the file header, `FlagInput`,
     `ValidateFlagInput` (list the new rule) and `Flag` step 1. Same for `CommentService.Flag`
     step 1 in comments.go. No other code in comments.go changes.
3. Comment service test (DB), internal/service/comments_test.go `TestCommentFlag`: add a subtest
   at the end on a new comment by alice (so earlier row counts stay): bob with other and no note
   and with other and a blank note each get the note ValidationError with
   `FlagNoteNeededMessage` and store no row; bob with other and a note is stored with the trimmed
   note; carol with spam and no note is stored with a NULL note.
4. Handler tests (DB):
   - internal/api/handlers/flag_note_e2e_test.go `TestFlagReasonsAndNoteEndToEnd`: in the
     refusals block (reader d, before `stored()` must be empty) add `{"reasons":["other"]}`,
     `{"reasons":["other"],"note":"   "}`, `{"reasons":["other","spam"]}` and `{"reason":"other"}`,
     each 400 on note with `service.FlagNoteNeededMessage`, and other with the hateful note built
     like the existing `p431HatefulNote` refusal, 422 on note (the text check still runs).
     Amend (dated note) the all five body on line ~136 to carry a short plain note; update the
     stored `want` string and `wantNotes` (that note is now the newest noted flag, so it comes
     first, with all five reasons and labels). Keep the other expected counts as they come out.
   - internal/api/handlers/flag_e2e_test.go: add a sibling helper next to `p20Flag`, for example
     `p20FlagNote(t, client, baseURL, reportID, reason, note, ip)` that sends reason and note; leave
     `p20Flag` as it is. Use it with a short note at line ~433 ("flag after a dismissal", stays
     409), in the five reason loop at lines ~701-702 (every reason gets a note; the loop checks
     feed objects and report rows, which a note does not change) and at line ~798 ("B flags r2",
     stays 201). Dated notes at each.
   - internal/api/handlers/comments_e2e_test.go `TestCommentFlagRoutes`: a new subtest on a second
     comment by ann: ben `{"reasons":["other"]}` and `{"reasons":["other"],"note":"  "}` each 400 on
     note with `service.FlagNoteNeededMessage` and no comment_flags row; ben
     `{"reasons":["other"],"note":"It is an advert."}` 201; cat `{"reasons":["spam"]}` 201.
5. Swag text (no handler logic changes): in flag.go and comments.go change the @Description words
   that call the note optional to say there is a note of at most 300 characters that only
   moderators see, needed when the reasons include other (400 on note without one); the @Param
   text of both routes says the note is needed with other; the `FlagRequest` doc comment and the
   `Note` field comment say the same. Keep the lines short and plain.
6. `swag init -g internal/api/router.go -o docs` (local swag v1.16.4). `git diff --stat -- docs/`
   must name only docs.go, swagger.json and swagger.yaml, and their changed lines must be only the
   flag route descriptions, their body param description and FlagRequest text. If anything else
   moves, stop and report it rather than commit it.
7. One node test, web/flag_dialog_test.mjs, that proves the tracer reaches the screen: a report
   flag answered `400 {error:{field:'note', message:'Tell the moderators what it is.'}}` shows that
   sentence in `#flag-dialog-text-error` with role alert, aria-invalid on the box and focus on it,
   and keeps the ticks and the text. (This passes with today's flag.js; it pins the path.)
8. Commit: `feat(quick-261130-kns): the server asks what Something else is`.

Verify:
- `go build ./... && go vet ./...`; `gofmt -l $(git diff --name-only a81e9c82 -- '*.go')` prints
  nothing.
- No DB, under env -i: `go test ./internal/service/ -run 'ServerCopyFlag|FlagOtherNeedsNote|FlagServiceOtherNeedsNote|ValidateFlagInput|FlagServiceRules|FlagServiceNote|ScreenAbuse'` passes.
- On p9_kns_t1 under env -i: first
  `go test -p 1 ./internal/service/ ./internal/api/... -run 'CommentFlag|FlagReasonsAndNote|Flag|Swagger'`,
  then the full `go test -p 1 ./internal/...` passes.
- `node --test web/*.mjs` and, under env -i, `go test ./web/...` pass.
- Gates:
  `grep -v '^[[:space:]]*//' internal/service/flag.go | grep -c FlagNoteNeededMessage` [HEAD=0 EXPECT>=2];
  `grep -c 'Tell the moderators what it is.' internal/service/flag.go` [HEAD=0 EXPECT>=1];
  `grep -c 'optional note of at most 300' internal/api/handlers/flag.go` [HEAD=1 EXPECT=0];
  `grep -c 'optional note of at most 300' internal/api/handlers/comments.go` [HEAD=1 EXPECT=0];
  `grep -c 'optional note of at most 300' docs/swagger.yaml` [HEAD=2 EXPECT=0].

Done: a flag with reason other and no words is refused on both routes with 400 on note and the
owner's sentence, nothing is written and no text check is called; other with words is stored and
still screened; every other reason still needs no note; the API reference says so; and the dialog
shows the server's sentence under the note box.

## Task 2: the Flag box asks "What is it?" before it sends

Files:
- web/templates/flag_dialog.html.tmpl
- web/static/js/flag.js
- web/flag_dialog_test.mjs
- web/flag_contract_test.go
- docs/MODERATION.md (dated amendments only)

Steps:

1. Tests first, web/flag_dialog_test.mjs (node). In `load()`: build a label element with id
   `flag-dialog-text-label` and the text "Tell the moderators more (optional)" right before the
   textarea, and give the Something else fake box `setAttribute('data-needs-note', '')` (the fifth
   box). Return the label from `load()`. New tests:
   - Opening: the label reads the optional words and the box has no aria-required.
   - Ticking Something else (`checked = true` then `fire('change')` on the box, which bubbles to
     the group listener) sets the label to "What is it?" and aria-required "true" on the box;
     unticking puts the optional words back and removes aria-required. With Spam and Something
     else ticked, unticking Something else makes it optional again.
   - Send with Something else ticked and an empty note, and again with a note of spaces: no
     request, `#flag-dialog-text-error` shows "Tell the moderators what it is." with role alert,
     the box has aria-invalid "true" and aria-describedby "flag-dialog-text-error", focus is on the
     box, ticks and text stay. Typing hides the line; Send with words then makes one request whose
     body is the reasons and the note as typed.
   - The check reads the ticks at Send: Something else ticked without a change event and an empty
     note still sends nothing.
   - Unticking Something else while the line shows hides the line.
   - Spam alone with an empty note sends one request (other reasons stay optional).
   - Go back and open again: label optional, no aria-required, no line.
   - Comment mode (`openForComment`): the same rule, no request, same line.
   Run `node --test web/flag_dialog_test.mjs` and see the new tests fail.
2. Contract pins, web/flag_contract_test.go (dated notes on each amended test):
   - `TestFlagDialogMatchesServerReasons`: each tick box carries `data-needs-note` exactly when
     `reason.NeedsNote()` (so the template follows the server rule), and the label tag holds
     `for="flag-dialog-text"` then `id="flag-dialog-text-label"`. Keep the textarea pin that it
     holds no placeholder, aria-describedby or required.
   - `TestFlagDialogCopy`: flag.js holds `'What is it?'`, `'Tell the moderators more (optional)'`
     and the quoted `service.FlagNoteNeededMessage`; the template still holds
     `>Tell the moderators more (optional)</label>`. The existing ban on reason labels and quoted
     slugs in flag.js stays as it is.
   - `TestFlagSendOutcomes`: extend the `onSendClick` ordered pin with `noteNeeded()` and
     `showTextError(NOTE_NEEDED_MESSAGE)` between `showChooseReason(` and `flagWait`; pin
     `noteNeeded()` reads `hasAttribute('data-needs-note')` and `.checked`; pin `syncNoteNeeded()`
     holds `setAttribute('aria-required', 'true')`, `removeAttribute('aria-required')`,
     `NOTE_LABEL_NEEDED` and `NOTE_LABEL_OPTIONAL`; pin that `showDialog(r)` calls
     `syncNoteNeeded()` after it clears the ticks, and that the group change listener in
     `dialogRefs()` calls it.
3. Template: on the Something else box add `data-needs-note` (keep `type="checkbox"`,
   `name="flag-reason"` and `value` as they are, no `checked`, no aria-describedby). On the note
   label add `id="flag-dialog-text-label"` after `for="flag-dialog-text"`; its text stays
   "Tell the moderators more (optional)". Amend the template's top comment by one short clause
   naming the rule and the quick task. No CSS change: the label and the error line keep their
   styles.
4. flag.js (it must stay free of reason slugs and labels):
   - Constants: `NOTE_LABEL_OPTIONAL = 'Tell the moderators more (optional)'`,
     `NOTE_LABEL_NEEDED = 'What is it?'`, `NOTE_NEEDED_MESSAGE = 'Tell the moderators what it is.'`
     (the same words as the server's FlagNoteNeededMessage; the contract pin ties them).
   - `dialogRefs()`: `textLabel: document.getElementById('flag-dialog-text-label')`; the group
     change listener calls `hideChooseReason()` and `syncNoteNeeded()`. Guard every use of
     `refs.textLabel` against null (other tests and pages load flag.js too).
   - `noteNeeded()`: true when any ticked box has `data-needs-note`.
   - `syncNoteNeeded()`: when needed, label text NOTE_LABEL_NEEDED and aria-required "true" on
     the box; when not, NOTE_LABEL_OPTIONAL, remove aria-required, and if the text error shows
     NOTE_NEEDED_MESSAGE, `hideTextError()` (a server refusal of the note's words stays).
     Text goes through `Pinalert.setText` only.
   - `showDialog(r)`: call `syncNoteNeeded()` after the ticks and text are cleared, so a new open
     is optional.
   - `onSendClick()`: right after the no reason check, call `syncNoteNeeded()` (so the label
     matches ticks set without a change event), then if `noteNeeded()` and the trimmed note is
     empty, `showTextError(NOTE_NEEDED_MESSAGE)` and return; then the wait check, then
     `sendFlag(reasons, refs.text.value)` as today.
   - Amend the header comment by one sentence naming the rule and the quick task.
5. docs/MODERATION.md: one dated amendment at line ~378 (with Something else ticked the box asks
   "What is it?" and a note is needed; the server answers 400 on note without one) and one at
   line ~674 for comment flags (the same rule). Add one sentence near the comment list
   description (line ~681) that comment flag notes are stored but not yet shown on the moderator
   screen.
6. Commit: `feat(quick-261130-kns): the Flag box asks what Something else is`.

Verify:
- `node --test web/*.mjs` and, under env -i, `go test ./web/...` pass (the Low data byte budget
  test included).
- On p9_kns_t2 under env -i, the full `go test -p 1 ./internal/...` still passes.
- Gates:
  `grep -c 'data-needs-note' web/templates/flag_dialog.html.tmpl` [HEAD=0 EXPECT=1];
  `grep -c 'id="flag-dialog-text-label"' web/templates/flag_dialog.html.tmpl` [HEAD=0 EXPECT=1];
  `grep -c '>Tell the moderators more (optional)</label>' web/templates/flag_dialog.html.tmpl` [HEAD=1 EXPECT=1];
  `grep -v '^[[:space:]]*//' web/static/js/flag.js | grep -c aria-required` [HEAD=0 EXPECT>=2];
  `grep -c "'What is it?'" web/static/js/flag.js` [HEAD=0 EXPECT=1];
  `git diff --name-only a81e9c82 -- web/static/js/moderate.js web/static/css/moderate.css web/static/js/comments.js web/static/js/map.js web/static/js/report-page.js`
  prints nothing.
- Drop p9_kns_t1 and p9_kns_t2; `psql -h localhost -d postgres -Atc "SELECT datname FROM pg_database WHERE datname LIKE 'p9_kns%'"`
  prints nothing.

Done: in the Flag box on every surface (main page, Low data view, person page, comments),
ticking Something else turns the note into a required "What is it?" field, Send without words
shows the owner's line under the box with focus there and sends nothing, and unticking makes the
note optional again.

## Threats

- Client to API is the trust boundary. The rule lives in `ValidateFlagInput`, so a hand made
  request that skips the dialog is refused the same way (T-kns-01, tampering, low, mitigate:
  server rule plus handler tests on both routes).
- The note is free text from a stranger. It still goes through `ScreenAbuse`, stays moderator
  only and reaches the page only through setText (T-kns-02, information or abuse, low, mitigate:
  the 422 test with other and a hateful note; no change to who can read a note).
- No new data is stored, no new field reaches readers or authors, no install.

## Open items to report in the SUMMARY (do not build here)

- Comment flag notes are never shown on the moderator screen (no notes field on
  `GET /api/moderation/comments`, labels only in `buildCommentFlags`). Proposed follow up quick
  task, after the moderator View on the map task merges: add the notes (with reasons and labels,
  newest first, at most 20, as for reports) to the comment item on the server, and draw them with
  the existing `buildFlagNotes` in moderate.js.
- Flags stored before this change (such as the "Something else 1" the owner saw) keep no note.
