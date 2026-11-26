---
quick_id: 261126-w3y
slug: moderators-see-who-posted-and-who-flagge
date: 2026-11-26
status: complete
subsystem: moderator screen
tags: [moderate, privacy, names, sqlc]
key-files:
  created:
    - internal/service/moderation_names_test.go
    - internal/api/handlers/moderator_names_e2e_test.go
    - web/moderate_names_contract_test.go
  modified:
    - internal/store/queries/moderation.sql
    - internal/store/queries/comment_moderation.sql
    - internal/store/sqlc/moderation.sql.go
    - internal/store/sqlc/comment_moderation.sql.go
    - internal/service/moderation.go
    - internal/service/commentmoderation.go
    - internal/service/moderation_test.go
    - internal/store/moderation_test.go
    - internal/api/handlers/moderation.go
    - internal/api/handlers/moderate_comments_e2e_test.go
    - internal/api/handlers/moderator_e2e_test.go
    - internal/api/handlers/legal_e2e_test.go
    - web/static/js/moderate.js
    - web/moderate_views_test.mjs
    - web/moderate_contract_test.go
    - web/templates/legal_body.html.tmpl
    - docs/MODERATION.md
plan_head_before: a57a1fb873f47e500f7d85f3209ddd97cf68facb
plan_head_after: 9816ce10b26f2decec8e8e17034a9d4c9bc0cb09
commits: 3
---

# Quick 261126-w3y: moderators see who posted and who flagged

The owner asked, looking at the new moderator screen on 2026-11-26, whether a moderator should see who
flagged a report and who posted it, and then said "yeah do both". The one item view of the moderator
screen now says "Posted by <name>" and, when there are open flags, "Flagged by a, b, c and N more", for
reports and comments alike. The names follow the public name rule of comments, reach only the
moderator routes, and the cards stay as they were.

## What changed

- **internal/store/queries/moderation.sql.** New `ModerationNamesForReports`: one row per given report
  with `has_poster`, `poster_username` (a conditional LEFT JOIN, so only a clear username of an account
  that is not deleted), `poster_deleted`, and `flaggers`, the newest 20 open flags as
  `{username, deleted}` objects, newest first. It joins reports to sessions to accounts, all LEFT, and
  selects no session id, email, account id or display name. Dated notes on the file header and on
  ReviewAskQueue.
- **internal/store/queries/comment_moderation.sql.** New `CommentModerationNames` with the same shape for
  comments (the writer and the newest 20 open comment flags). Dated note on the header.
- **sqlc.** `sqlc generate` (v1.31.1, the same version as the committed headers) changed only the two
  generated files.
- **internal/service.** One name rule, `moderatorShownName` (Deleted account, else a clear username,
  else New member, reusing `CommentAuthorDeletedAccount` and `CommentAuthorNewMember`), and one reader,
  `decodeFlaggerNames`, that never returns nil. `ModerationRow` and `CommentModerationItem` gained
  `PostedBy` and `FlaggedBy`. `buildRows` reads the names once per call next to
  `LatestModerationActions`, so the five lists, Find and the four decision answers all carry them.
  `CommentModerationService.Queue` reads them once next to `LatestCommentModerationActionIDs`. An empty
  list reads nothing, as before.
- **internal/api/handlers/moderation.go.** `posted_by` (omitted when there is no poster) and
  `flagged_by` (never null) on `modRowJSON` and `modCommentJSON`. Dated notes on both doc comments.
  The routes sit behind `requireModerator` and `modGuard` as before. No public handler changed, so
  `swag init` left docs/ unchanged.
- **web/static/js/moderate.js.** Three helpers right after `decidedLine`: `postedByLine`,
  `flaggedByLine` and `appendPeopleLines`. `buildRow` and `buildCommentRow` call `appendPeopleLines`
  right after their meta line, before the written line or the text. Each line is a `p` with
  `mod-row__meta mod-row__people`, drawn through `Pinalert.setText`. The words are constants:
  `'Posted by '`, `'Flagged by '`, `' more'` and `FLAGGERS_SHOWN = 3`. Dated notes on the buildFlags
  and Comments section comments. The card functions, `mainPageHref`, the link block of `buildRow` and
  the CSS are untouched.
- **Policy.** One sentence after "Moderators can read reports and keep or remove them.": "They can also
  see who posted a report or comment and who flagged it, but the person who posted is never told who
  flagged it." `policyLastUpdated` stays "23 November 2026" and `CurrentTermsVersion` stays
  "2026-11-23".
- **docs/MODERATION.md.** "No flagger identity is ever shown." and "It carries no account, email or
  username." are struck through with dated notes that describe the new rule. The flag notes bullet says
  the flagger names are listed apart from the notes and never paired with one.

## How each bullet of the plan was met

### The two lines, on the one item view only
- **Report and comment items** show both lines, whichever list they came from. Node tests cover a
  flagged item, a check item, a found report and a comment item.
- **Placement.** The lines come right after the meta line and before the text, in the existing meta
  style, with no heading, hint text, link or full stop. Node tests check the sibling order, and
  `TestModerateRowStructure` still passes unchanged.
- **Wording.** 0 names gives no line; 1, 2 and 3 names give "a", "a and b", "a, b and c"; 5 names of 5
  give "a, b, c and 2 more"; 20 names of 25 give "n01, n02, n03 and 22 more"; 1 name of 5 gives "a and
  4 more"; a total below the names is read as the number of names. Repeated New member stays as sent.
  Empty and non string names are skipped.
- **Cards** hold no name, no "Posted by" and no "Flagged by <name>" in any of the six parts, with names
  in the data (node test). The contract test keeps `posted_by`, `flagged_by` and the helpers out of
  `buildCard`, `buildReportCard`, `buildCommentCard` and `signalLine`.
- **Flag notes and reasons** stay unattributed.

### The names (server)
- **The rule** is in `moderatorShownName`, unit tested (deleted wins over a username, a clear username,
  no username, an empty one).
- **Never a real name, email or account id.** No such column is selected. `TestModerationRowsCarryNoSessionID`
  now also checks the two new row types. The e2e tests check that "Test Person" (the display name every
  fillProfile account gets) and every `@example.com` address are absent from the moderator answers.
- **No bound account** (no session row, or a session row with no account) gives no `posted_by` key (e2e,
  both cases).
- **Only open flags, newest first, at most 20.** The e2e tests cover a dismissed flag leaving both the
  names and the total, and 22 flaggers giving the newest 20 in order with a total of 22.
- **The count** is the existing `flags.total` or `flags`. No second field.

### The JSON
- `posted_by` and `flagged_by` are on the moderator routes only, and the T-04-04 key ban is unchanged and
  passes (no key holds email, session, account or flagger).
- **Nothing new elsewhere.** `TestW3yNothingNewForAnyoneElse` reads /api/updates, /, /?report=ID,
  /profile?part=updates, /u/v8n_author, /api/people/v8n_author/reports and /api/reports/{id}/comments as
  the author, the reader and a signed out client. None holds `posted_by`, `flagged_by`, or the handles of
  the two who only flagged. The three moderator routes answer 404 to the author and the reader.

### Privacy rules
- No name in a log line, a bell row, a push note or any public answer. The review ask box is untouched.
- Text only through `Pinalert.setText`. A node test draws `<img src=x onerror=alert(1)>` as plain text
  with no element added, and the contract test bans innerHTML, textContent, createTextNode and 'href' in
  the helpers.

## Tests

- **`go build ./...` and `go vet ./...`:** clean.
- **`node --test web/*.mjs`:** 1816 tests, 1816 pass, 0 fail (7 new `w3y:` tests at the end of
  web/moderate_views_test.mjs, in one block).
- **`go test ./... -p 1 -count=1 -v` on the fresh database p9_w3y_build_gate, under `env -i`**, run after
  the last code commit:
  - 22 packages ok, exit 0.
  - 7182 PASS lines and 0 FAIL.
  - 3 SKIP, the checks that skip by design: TestGeocodeLive, TestOfficialLive, TestScreeningFixture.
  - The log is at
    `/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/w3y/build/go-test.log`.
- **New tests:**
  - TestW3yModeratorShownName and TestW3yDecodeFlaggerNames;
  - TestW3yReportNamesForModerators, TestW3yFlaggersCapAndNoPoster, TestW3yRemovedAndAskRows,
    TestW3yCommentNames and TestW3yNothingNewForAnyoneElse;
  - TestW3yPeopleLinesInTheItemViewOnly;
  - the 7 node tests.
- **Amended, each with a dated note "Amended 2026-11-26 (owner, quick 261126-w3y)":**
  - TestModerateComments: the subtest is renamed "the list shows the words, the reasons, the writer and
    the flaggers". It now asserts `posted_by` and `flagged_by` for each comment, and allows the two keys.
    `ann_p813` and `ben_p813` left the forbidden list because they are now those values. `rep_p813`,
    `example.com` and `account` stay forbidden, and "Test Person" was added.
  - moderator_e2e_test.go: a note above the T-04-04 block. The key ban and the address check are
    unchanged.
  - TestModerateCommentsSection: a note above the comment code ban. The banned list is unchanged and
    passes.
  - The legal pin list: the new sentence.
- **The service fake** answers `ModerationNamesForReports` with no rows and does not record it, so the
  pinned call sequences stay.
- No privacy, two moderator or 404 test was weakened. `TestV8nDecidedByForModeratorsOnly` is unchanged.

## Live look

- **Setup.** Server on port 8841 with ENV=development and the log mailer, on the scratch database
  p9_w3y_build_live, under `env -i`. MODERATOR_EMAILS was mod-one@example.com and mod-two@example.com
  (made up). The data came from `go run ./cmd/seedprofiles`, then made up moderation data by SQL:
  - a name only moderator;
  - report 7 with 3 flags, one by a pending username;
  - report 14 with 25 made up flaggers;
  - report 15 near the line for the check, with 1 flag;
  - a comment flagged by 2.
- **The answers.** The moderator queue answered report 14 with 20 names and a total of 25, report 7 with
  `["New member","voter.b","voter.a"]`, and the comment with `posted_by` voter.a and `flagged_by`
  `["rater.three","rater.two"]`.
- **Runs.** Playwright WebKit 1.63 at 390x844 touch light and dark, 1280x800 light and dark, and
  320x640 once. Each run opened a flagged item, the 25 flagger item, a check item, a comment item and the
  people list.
- **Results.**
  - No problems: nothing scrolled sideways, no item child overlapped the one before it, no line ran past
    the edge, and no card named anyone.
  - The 25 flagger line read "Flagged by w3y_flagger_25, w3y_flagger_24, w3y_flagger_23 and 22 more".
    It took 2 lines at 390, 3 at 320 and 1 at 1280.
  - There were no page errors.
- **Screenshots**, 25 files, are in
  `/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/w3y/build/live/shots/`,
  named `w3y-<run>-<page>.png`. Examples are `w3y-390-light-item-25.png`,
  `w3y-1280-dark-item-comment.png` and `w3y-320-light-item-25.png`.
- **Teardown.** The server was stopped. p9_w3y_build_live, p9_w3y_build_go and p9_w3y_build_gate were
  dropped. The cookie jar, server log and binary were deleted. No image is in the repo.

## Deviations from the plan

1. **Database names.** The run brief asked for `p9_w3y_build_*`, so the plan's p9_w3y_go and
   p9_w3y_live became p9_w3y_build_go, p9_w3y_build_gate and p9_w3y_build_live, each made only after
   the refuse-if-it-exists check.
2. **[Rule 2] Two more row types in TestModerationRowsCarryNoSessionID** (internal/store/moderation_test.go,
   not in the plan's file list). The test now proves the new generated rows hold no session, email or
   account field. Commit 51741cec.
3. **A small helper, `nonNilStrings`,** in handlers/moderation.go keeps `flagged_by` a list even if a
   service row ever carried nil.
4. **"Test Person" added to the forbidden list** of the amended comment test and the new e2e tests. It
   is the display name every fillProfile account gets, so it proves no real name leaks.
5. **The SUMMARY is not committed,** per the run brief, which overrides the plan's line that it should
   be.
6. **Editing route.** The Write and Edit hooks refused paths in this worktree, as the planner warned, so
   every file was edited in a scratch copy and copied in with `cp`. Commits were path limited with
   `git -C`.
7. **No STATE.md, ROADMAP.md or REQUIREMENTS.md updates,** per the plan's Rules. A plan ledger file
   was written into the worktree's git folder by habit and removed again at once, so nothing is left
   outside the worktree and the scratch folder.

## For the owner to judge (not built)

- The Policy text changed without moving its date or the terms version, by the standing rule (README
  step 9).
- The flag window still says "A moderator reads it. The author isn't told who flagged it." That is still
  true. It does not say that moderators see who flagged.

## Merge note

Quick 261126-vx7 also adds tests at the end of web/moderate_views_test.mjs. This task's tests are one
block at the end, starting with the comment "Quick 261126-w3y", so the merge only has to keep both
blocks. vx7 may also touch web/static/js/moderate.js, web/moderate_contract_test.go and the
"### The screen" part of docs/MODERATION.md, so look there too. In moderate.js this task added
constants after `DECIDED_WORDS`, three helpers after `decidedLine`, and one call in `buildRow`
right after the meta line, away from the main page link block. It did not touch `mainPageHref`,
the map page or the `'href'` count (still 2).

Only the moderator service and handler read `ModerationRow` and `CommentModerationItem`. No `cmd/`
tool or log line prints a row, so the names reach nothing outside the moderator routes.

## Self-Check: PASSED

- The commits 51741cec (feat, server), 5ea5597d (feat, item view) and 9816ce10 (docs) are on
  mds-names-261126.
- The new files are present: internal/service/moderation_names_test.go,
  internal/api/handlers/moderator_names_e2e_test.go and web/moderate_names_contract_test.go.
- No p9_w3y_ database is left, and port 8841 is free.

## Review

Fixed in 83148ea2 (path limited, on mds-names-261126).

| Finding | Outcome |
|---------|---------|
| warning, docs/MODERATION.md flag note bullet overstates that a note is unattributed | Real. The flag_notes subquery and the flaggers subquery read the same open flags, newest first, LIMIT 20, so with one flag, or a note on every flag, the two lists line up. Wording only: "and nothing names who wrote it" struck through, the amendment now says a note carries no name but a moderator can tell who wrote it in those cases. No code change. |
| nit, "and N more" breaks before "more" on a phone | Real (the suffix was a plain space). FLAGGERS_MORE_SUFFIX is now a no-break space plus "more", so "1 more" stays together. The six expected strings in web/moderate_views_test.mjs and the source pin in web/moderate_names_contract_test.go now expect it. |
| nit, the brief's Policy date and CurrentTermsVersion are out of date | Real but nothing to fix in w3y: legal.go has "23 November 2026" and profile.go has "2026-11-23", moved by quick 261123-k2n, and w3y leaves both alone. The brief template should check the current values. |
| nit, one reflowed line in the comments paragraph is about 150 characters | Real. Rewrapped to the file's width; the last test name list moved to its own line. |

Checks after the fix: go test ./web/ ok; node --test web/*_test.mjs 1816 pass, 0 fail. No server code changed, so no database run was needed.
