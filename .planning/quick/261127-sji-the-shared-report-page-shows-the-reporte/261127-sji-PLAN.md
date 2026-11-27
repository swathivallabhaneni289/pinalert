---
quick_id: 261127-sji
slug: the-shared-report-page-shows-the-reporte
date: 2026-11-27
type: quick
must_haves:
  truths:
    - "Signed out, /r/{token} of a shown report (Active, Disputed, Resolved or Ended) shows the reporter's words as one paragraph. It is the same text the signed in report page shows, escaped by html/template. The title, the chip, the status box, Sign in to see more, the legal line, Disclaimer and Policy stay as they are"
    - "The words show only where the signed in report page shows them to any signed in reader. A removed report (410), a held one (pending), one hidden for review, a too old, unknown or malformed link and the rate limited page show none. A finished Rescue report shows none, as its signed in card does. A report whose author deleted their account keeps its words, as on the signed in page"
    - "The link preview is unchanged: og:title and the title tag are the title line, og:description is the fixed line, the head holds none of the words and no count, and no Twitter or description meta tag is added"
    - "noindex, no-store, no-referrer, no cookie, the rate limit, the gate exemption and the access log token masking are unchanged. The page still shows no name, comment, coordinate, distance or map"
    - "Long words wrap on the phone and the laptop. On the laptop the words start the right column, level with the title, and stop at a 72ch reading width"
    - "08-CONTEXT D-06 carries the dated note. The Policy, the README and TRUST-MODEL say the page shows the words and the preview does not. policyLastUpdated stays 23 November 2026 and CurrentTermsVersion stays 2026-11-23"
  artifacts:
    - path: internal/service/share.go
      provides: "PublicStatus.Words, taken from the Focus view's Description in the four shown states"
    - path: internal/api/handlers/public_status.go
      provides: "publicStatusViewModel.Words, copied only in the shown branch"
    - path: web/templates/share_status.html.tmpl
      provides: "the words paragraph, first child of .public-main, body only"
    - path: web/static/css/public.css
      provides: "the .public-words rule"
    - path: internal/service/share_test.go
      provides: "TestSjiPublicWordsMatchSignedInReader and the amended assertNoPrivateFields"
    - path: internal/api/handlers/public_status_e2e_test.go
      provides: "TestSjiSharePageShowsTheWordsEscaped, TestSjiSharePageWordsByState and the amended pins"
    - path: web/public_page_contract_test.go
      provides: "TestSjiPublicPageWordsInBodyOnly"
  key_links:
    - from: internal/service/share.go
      to: internal/service/historyread.go
      via: "ReportService.Focus with viewer 0. buildFinishedView runs CoarsenFinishedRescue, which blanks a finished Rescue report's Description, and a withheld report never reaches FocusOK"
    - from: internal/api/handlers/public_status.go
      to: web/templates/share_status.html.tmpl
      via: "publicStatusViewModel.Words, read once as {{.Words}} after </head>"
---

# The shared report page shows the reporter's words

## Why

On 2026-11-27 the owner did the Phase 8 Share check. They opened `/r/{token}` signed out, in a
private window, and said: "it open fine but i think it show what the issue is". The page showed the
title "Storm/Cyclone damage report near Krishna Lanka", the Active chip, the box with "Not confirmed
yet.", Severity Medium and Posted 6 hours ago, then Sign in to see more and the footer. It did not
show what the reporter wrote.

This reverses one part of Phase 8 D-06, which was Claude's discretion: "the reporter's own words are
not shown, matching the lock screen rule (03.3 D-14)". The owner now wants the words on the page.
The link preview stays word free, so a chat forward never copies the words without the status
beside them. The lock screen rule for phone notes (03.3 D-14) does not change.

## What to build (decided)

- **Where the words come from.** Add one field, `Words string`, to `service.PublicStatus`. Set it
  from `focus.View.Description` in the four shown branches of `PublicStatus` (Active, Disputed,
  Resolved, Ended). That is the same Focus view the signed in report page reads, so the rules come
  with it:
  - `buildFinishedView` runs `CoarsenFinishedRescue`, which blanks a finished Rescue report's
    Description;
  - a held, review hidden or removed report never reaches FocusOK.

  Add no column to `ReportShareFacts` or `ReportByShareToken`, so `sqlc generate` is not needed.
  The removed and unavailable returns stay as they are, so they never carry words.
- **The handler** copies `st.Words` into a new `publicStatusViewModel.Words string` in the
  `default:` branch only. It is a plain string, never `template.HTML`, so html/template escapes it.
- **The template.** Insert `{{if .Words}}<p class="public-words">{{.Words}}</p>` and a newline
  before `{{end}}` as the first child of `<div class="public-main">`, before the `{{if .TooMany}}`
  line. Keep everything else byte for byte, the head included. Add no meta tag.
- **The placement** (Claude's call, owner delegates polish):
  - On the phone the order is title, chip, the words, the box.
  - On the laptop the title and chip keep the 260px left column, and the words open the right
    column, level with the title, above the box.
  - Under the title in the 260px column, a report of up to 1000 letters would become a tall,
    narrow strip, and moving the chip would change what the owner said to keep. That is why the
    words go in the right column.
- **The CSS rule** `.public-words`, under a new comment "The reporter's words (quick
  261127-sji)":
  - `margin: 0 0 var(--space-md)`;
  - `max-width: 72ch`, the legal pages' reading width (legal.css);
  - `color: var(--color-text)`, `font-size: var(--font-size-heading)`,
    `line-height: var(--line-height-body)`, `font-weight: var(--font-weight-regular)`;
  - `overflow-wrap: anywhere`.

  It has no display, no opacity, no line clamp and no white-space rule. The signed in card
  (`.popup-card__title`) has no white-space rule either, so line breaks collapse the same way. On
  the laptop `.public-main` aligns to flex-start, so a short paragraph shrinks to its text and a
  long one stops at 72ch.
- **Unchanged:** the head (title tag, og tags, robots), the three privacy headers, the 429 page,
  the router, the gate exemption (`internal/api/gate_test.go`), the access log masking, share.js,
  the Share window, sharecopy.go, and every push file.

### Every state the page handles

| State | Status | Words | Why |
|-------|--------|-------|-----|
| Active, confirmed or not | 200 | shown | signed in page shows them |
| Disputed | 200 | shown | same |
| Resolved | 200 | shown | same |
| Ended (faded, inside 7 days) | 200 | shown | same |
| Being checked (serious, flagged) | 200 | shown | stays shown to everyone |
| Live Rescue needed (stored row) | 200 | shown | signed in page shows them |
| Finished Rescue needed | 200 | none | Description blanked by CoarsenFinishedRescue; the signed in card shows its fixed approximate title |
| Author deleted their account | 200 | shown | Option A (accountdelete.go, owner 2026-10-18): reports and their text stay, the signed in page still shows them; the page still shows no name |
| Removed by a moderator | 410 | none | "This report was removed" only (D-06, D-19) |
| Held by the text check (pending) | 404 | none | withheld, reads unavailable |
| Hidden for review by flags (review) | 404 | none | withheld, reads unavailable |
| Too old, unknown, malformed | 404 | none | unavailable |
| Rate limited | 429 | none | refusal page only |
| Demo | none | none | no share route under /demo and its world store is not the reports table, so no token exists |

No per report delete exists: there is no route and no deleted column on reports. "Deleted by its
author" can only mean a deleted account, which keeps its words (see "For the orchestrator").

## Files

Task 1:
- `internal/service/share.go`
- `internal/service/share_test.go`
- `internal/api/handlers/public_status.go`
- `internal/api/handlers/public_status_e2e_test.go`
- `web/templates/share_status.html.tmpl`
- `web/static/css/public.css`
- `web/public_page_contract_test.go`

Task 2:
- `web/templates/legal_body.html.tmpl` (one Policy list item)
- `README.md` (the Share paragraph)
- `docs/TRUST-MODEL.md` (the Sharing bullet)
- `.planning/phases/08-report-page-and-comments/08-CONTEXT.md` (the D-06 note)
- `web/review08_templates_fix_contract_test.go`
- `web/review08_round2_contract_test.go`
- `internal/api/share_routes_test.go` (one comment)

Not edited:
- `internal/store/queries/share.sql` and the generated sqlc code;
- `internal/service/sharecopy.go`;
- `internal/api/router.go`, `internal/api/gate_test.go`;
- `internal/api/handlers/legal.go`, `internal/service/profile.go`;
- `docs/PUSH.md`, whose "never shows" line is about the lock screen;
- every JS file;
- STATE.md, ROADMAP.md, REQUIREMENTS.md.

## Tasks

`WT=/Users/swathivallabhaneni/code/pinalert/.claude/worktrees/share-words`. Run every command with
absolute paths or `(cd "$WT" && ...)`. `$SCRATCH` is your own subfolder `sji-exec/` of the session
scratchpad. Record `git -C "$WT" rev-parse HEAD` there before editing. If the Write or Edit tool
refuses a path under `$WT`, edit a copy in `$SCRATCH` and `cp` it in. Never write into a `.git`
folder, never stash, push, merge or rebase.

Databases: only fresh local ones named `p9_sji_*`, each made with the guard
`psql -lqt | cut -d'|' -f1 | grep -qw NAME && { echo "NAME exists, refusing"; exit 1; } || createdb NAME`,
used under
`env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL='postgres://localhost:5432/NAME?sslmode=disable'`
(shown as `...` below), and dropped at the end of the task. Never pinalert_test, pinalert,
p9_owner_uat or p9_owner_uat2. No python3. No server: no port was given, so the live look is
listed for the orchestrator (see "For the look").

### Task 1 (tracer, tdd): the words reach the page, end to end

**Files:** the seven Task 1 files above.

**Behavior. Write these tests first and watch them fail at HEAD, then build.** Save the red output
in `$SCRATCH/red-t1.log`. The service package's red is a compile error ("Words undefined"), which
counts.

1. `internal/service/share_test.go`:
   - Amend `assertNoPrivateFields`. It prints a copy of the status with `Words` set to "", then
     keeps every existing ban: the words fragments "gate" and "9999912345", and the coordinates.
     So the words can live only in `Words`, and a coordinate lives nowhere. Doc comment: "Amended
     2026-11-27 (owner, quick 261127-sji): the status now carries the reporter's words in Words
     only."
   - Add `TestSjiPublicWordsMatchSignedInReader`. It builds one report per case, gives each a
     token, reads `PublicStatus`, then reads `rig.reports.Focus(ctx, service.FocusQuery{ReportID:
     id, ViewerAccountID: reader})` for a fresh signed in reader (`rig.voter`).
     - The parity rule: `st.Words` equals the Focus view's `Description` when Focus is OK, and ""
       otherwise.
     - The explicit wants: `shareSecretWords` for active, disputed, resolved (the poster's
       resolve vote), ended (expired 2h ago), a live `rescue_needed` report, and a report whose
       author deleted their account. That author is a fresh account
       (`testutil.SeedReporterAccount` with its own email and session, the report stored through
       `testutil.InsertStoredReport`) deleted with
       `service.NewAccountDeletionService(sqlcgen.New(rig.pool), nil).DeleteAccount(ctx, id)`.
     - "" for a finished `rescue_needed` report (expired 2h ago), for `pending`, `review` and
       `removed`, and for a too old one.
     - For the deleted author, the printed status holds neither that account's email nor its
       session id.
     - If Focus for a signed in reader disagrees with any explicit want, the parity rule governs.
       Say so in the SUMMARY and do not invent a hide.
   - The existing `st != want` checks for removed and unavailable stay as they are. They now also
     prove `Words` is empty there.
2. `internal/api/handlers/public_status_e2e_test.go`. Each amended spot gets a comment that starts
   "Amended 2026-11-27 (owner, quick 261127-sji):".
   - Amend the `p804Secret` comment: the words now reach the page body, never the head.
   - `TestSharePageShowsOnlyAllowedFields`:
     - remove `p804Secret` and "boat behind the school" from the banned list;
     - add: the body holds `p804Secret` exactly once, inside `<p class="public-words">`;
     - add: the head (the text before `</head>`) holds "boat behind the school" nowhere;
     - every other ban stays: the coordinates, the username, the email, "verified", `<script`,
       "comment", "km away".
   - `TestSharePageStates`: replace the loop wide words check with: a state whose status is not
     200 must not hold `p804Secret` or `class="public-words"`. The shown states are covered below.
   - `TestSharePageRateLimited`: add `p804Secret` and `public-words` to the refusal page's banned
     list.
   - Add `TestSjiSharePageShowsTheWordsEscaped`:
     - **Setup.** A flood report with area 'Benz Circle' and the words
       `sji water is <b>knee deep</b> & "Ring Road" is shut`. Do not put a `+` in it, because
       html/template escapes `+` and HTMLEscapeString does not.
     - **The paragraph.** `p804CheckHeaders` passes. The regexp
       `<p class="public-words">([^<]*)</p>` matches exactly once, and `html.UnescapeString` of the
       match equals the words exactly. The body holds no `<b>`. The paragraph's index is after
       `</head>`, after the h1 and before `class="public-box"`.
     - **The head.** It holds neither "knee deep" nor "Ring Road". og:title equals the h1 and
       "Flood report near Benz Circle". og:description equals `service.ShareFixedLine`. The title
       tag text, unescaped, equals the h1 plus " · Pinalert". og:title and og:description hold no
       digit. The page holds no `twitter:` and no `name="description"`.
   - Add `TestSjiSharePageWordsByState`, a table over `p804Make` plus the deletion call above:
     - shown, 200, `p804Secret` exactly once inside the paragraph: active, disputed, resolved,
       ended, a live `rescue_needed` report, and the deleted author's report (the page also holds
       none of that account's old email);
     - 200 with no paragraph: an ended `rescue_needed` report (h1 starts "Rescue needed report",
       chip Ended);
     - no words: removed (410, h1 `service.PublicRemovedTitle`), and `pending`, `review` and too
       old (404, h1 `service.PublicUnavailableTitle`).
3. `web/public_page_contract_test.go`:
   - Amend the comment on the banned field list in `TestPublicPageHasNoScript`: the page reads the
     words only as `.Words`, in the body. Keep every banned entry, `.Description` included.
   - Add `TestSjiPublicPageWordsInBodyOnly`:
     - **Markup.** `{{.Words}}` and `{{if .Words}}` each occur exactly once in the markup. The text
       before `</head>` holds no `.Words`. `<p class="public-words">{{.Words}}</p>` comes after
       `<div class="public-main">` and before `{{if .TooMany}}`.
     - **CSS.** Use `parseCSSRules`, `ruleBySelector` and `declsOf` on `.public-words`: the six
       declarations above, and no `display`, `opacity`, `white-space` or line clamp key.

**Action** (after the red run):
- share.go:
  - add `Words` to `PublicStatus`;
  - set `out.Words = view.Description` once, before the `switch view.View`. The `default:`
    branch returns `unavailableStatus()`, so an unlisted view still carries nothing;
  - amend the package comment and the `PublicStatus` comment with a dated line, "Amended
    2026-11-27 (owner, quick 261127-sji)". It says the words come from the Focus view the signed
    in page reads, a finished Rescue report has none, a withheld one never gets this far, and the
    share title and the fixed line still never carry them.
- public_status.go:
  - add the view model field with its comment;
  - copy it in `default:`;
  - amend the file header and the view model comment with the same dated note. Name the field,
    and say it is never in the head.
- The template and public.css, as in "What to build". Amend the template's leading comment and
  the CSS header with the dated note.
- Run `gofmt -w` on the Go files you touched.

**Verify** (database `p9_sji_t1`):
- `(cd "$WT" && go build ./... && go vet ./...)` exits 0, and `gofmt -l` on the touched Go files
  prints nothing.
- `... go test ./internal/service/ -run '^(TestPublicStatus|TestShareLink|TestSji)' -p 1 -count=1 -v | grep -c '^--- PASS: TestSjiPublicWordsMatchSignedInReader'` [HEAD=0 EXPECT=1], and the run exits 0.
- `... go test ./internal/api/handlers/ -run '^(TestSharePage|TestShareOpenGraph|TestShareLink|TestShareRateLimit|TestPublicStatus|TestSji)' -p 1 -count=1 -v | grep -c '^--- PASS: TestSji'` [HEAD=0 EXPECT=2], and the run exits 0.
- `... go test ./internal/api/ -run '^TestSharePage' -p 1 -count=1` exits 0.
- `(cd "$WT" && go test ./web/ -count=1 -v) | grep -c '^--- PASS: TestSjiPublicPageWordsInBodyOnly'` [HEAD=0 EXPECT=1], and the whole web package passes.
- `grep -cF '<p class="public-words">{{.Words}}</p>' "$WT/web/templates/share_status.html.tmpl"` [HEAD=0 EXPECT=1]
- `grep -cF '.public-words {' "$WT/web/static/css/public.css"` [HEAD=0 EXPECT=1]
- `grep -v '^[[:space:]]*//' "$WT/internal/api/handlers/public_status.go" | grep -cF 'template.HTML'` [HEAD=0 EXPECT=0] (stays; comments are filtered out, so a comment that names the type does not count)
- `grep -c 'twitter:' "$WT/web/templates/share_status.html.tmpl"` [HEAD=0 EXPECT=0] (stays)
- `dropdb p9_sji_t1`.

**Done:**
- The red log exists.
- Every command above passes.
- One path limited commit holds the seven files, with the subject
  `feat(quick-261127-sji): the shared page shows the reporter's words` and a message file in
  `$SCRATCH`.

### Task 2 (tdd): the Policy, README, TRUST-MODEL and D-06 say so

**Files:** the seven Task 2 files above.

**Behavior. Amend the pins first, watch them fail on the current docs, save the output in
`$SCRATCH/red-t2.log`, then edit the docs.** Each amended pin gets a comment that starts "Amended
2026-11-27 (owner, quick 261127-sji):".
- `TestPolicyAndReadmeSharedPageFields` (`web/review08_templates_fix_contract_test.go`):
  - **Policy.** The `r08tMust` Policy sentence becomes the new one below, and a check that the
    previous sentence (the one without the words) is gone is added.
  - **README.** The README sentence becomes the new one below, and the README must also hold
    `none of the reporter's words`.
  - **Template.** The template check also requires `{{.Words}}`.
- `TestTrustModelSharingPageFields` (`web/review08_round2_contract_test.go`):
  - every existing pin stays as it is;
  - add a check that the Sharing bullet no longer lists the reporter's words among the fields the
    page lacks;
  - add a check that it holds the dated sentence `Amended 2026-11-27 (owner, quick 261127-sji): the
    page shows the reporter's words`.

**Action:**
- **The Policy**, `web/templates/legal_body.html.tmpl`, the list item that starts "For a report you
  share". It becomes exactly:
  `<li>For a report you share: a random link code. Anyone with the link can see only the report's
  kind and severity, a rough area, the reporter's words, what is happening for a Critical report,
  its state and how many people confirmed it in one short sentence, and when. They see no
  comments, no names and no exact spot, and they need no account.</li>`
  - Do not move `policyLastUpdated` or `CurrentTermsVersion`:
    - `TestTermsVersionFollowsPolicyDate` only checks that the two are equal;
    - no test hashes the Policy text;
    - quick 261127-kn7 edited Policy lines today the same way.
  - Say this in the SUMMARY (see "For the orchestrator").
- **README.md**, the paragraph that starts "Share on a report gives a link such as".
  - The second sentence becomes: "The public page shows only the category and severity, a rough
    area, the reporter's words, what is happening for a Critical report, whether it is still
    active, disputed, resolved or ended with how many people confirmed it, and when."
  - The next sentence becomes: "It never shows an exact spot, a name or a comment, and the link
    preview says "Open to see if this is still true right now" with no count and none of the
    reporter's words, so a forward cannot go stale."
  - The `BASE_URL` sentence stays. Wrap the lines like the rest of the README.
- **docs/TRUST-MODEL.md**, Sharing, the bullet that starts "The public page shows only":
  - add "the reporter's words (none for a finished Rescue report, as on the signed in page)"
    after "the coarse area";
  - in the next sentence, drop the words item from the list after "It has no field for", so it
    starts with "a coordinate";
  - keep the rest of the bullet word for word, so the round 2 pins hold;
  - end the bullet with: "Amended 2026-11-27 (owner, quick 261127-sji): the page shows the
    reporter's words wherever the signed in report page shows them to any signed in reader, and
    never for a removed, held, hidden or too old report. The preview and the page title still
    carry none of them, so a forward never copies the words without the status beside them.
    Honest limit: the words are what the reporter typed, so they can name a street or a phone
    number; the page hides the pin's coordinates, not what someone wrote
    (`TestSjiSharePageWordsByState`)."
- **08-CONTEXT.md.** Directly under the D-06 bullet, add the sub bullet `  - Amended 2026-11-27
  (owner, quick 261127-sji): the page shows the reporter's words; the link preview still does not.`
  Leave the D-06 text itself as it is.
- **internal/api/share_routes_test.go.** Replace the comment above the `Description:` field in
  `seedSharedReport` with: "A marker. Amended 2026-11-27 (owner, quick 261127-sji): the page now
  shows the words; these tests check the cookie, the headers and the log, not the words."

**Verify** (database `p9_sji_t2` for the handler run):
- `(cd "$WT" && go test ./web/ -count=1)` exits 0.
- `(cd "$WT" && go test ./web/ -run '^(TestPolicyAndReadmeSharedPageFields|TestTrustModelSharingPageFields)$' -count=1 -v) | grep -c '^--- PASS'` [HEAD=2 EXPECT=2]. Both tests pass at HEAD with the old pins, fail in `red-t2.log` once the pins are amended, and pass again once the docs are edited.
- `... go test ./internal/api/handlers/ -run '^(TestTermsVersionFollowsPolicyDate|TestTextCheckSwitchNeedsTheTermsVersionMoved)$' -p 1 -count=1` exits 0.
- `... go test ./internal/api/ -run '^TestSharePage' -p 1 -count=1` exits 0.
- `grep -cF "a rough area, the reporter's words, what is happening for a Critical report" "$WT/web/templates/legal_body.html.tmpl"` [HEAD=0 EXPECT=1]
- `grep -cF "never shows the report's own words" "$WT/README.md"` [HEAD=1 EXPECT=0]
- `grep -cF "It has no field for the reporter's words" "$WT/docs/TRUST-MODEL.md"` [HEAD=1 EXPECT=0]
- `grep -cF "Amended 2026-11-27 (owner, quick 261127-sji)" "$WT/docs/TRUST-MODEL.md"` [HEAD=0 EXPECT=1]
- `grep -cF "Amended 2026-11-27 (owner, quick 261127-sji): the page shows the reporter's words; the link preview still does not." "$WT/.planning/phases/08-report-page-and-comments/08-CONTEXT.md"` [HEAD=0 EXPECT=1]
- `grep -cF "the reporter's own words are not shown" "$WT/.planning/phases/08-report-page-and-comments/08-CONTEXT.md"` [HEAD=1 EXPECT=1] (D-06 text kept)
- `grep -cF 'const policyLastUpdated = "23 November 2026"' "$WT/internal/api/handlers/legal.go"` [HEAD=1 EXPECT=1]
- `grep -cF 'const CurrentTermsVersion = "2026-11-23"' "$WT/internal/service/profile.go"` [HEAD=1 EXPECT=1]
- `dropdb p9_sji_t2`.

**Done:**
- The red log exists.
- Every command above passes.
- One path limited commit holds the seven files, with the subject
  `docs(quick-261127-sji): the Policy, README, TRUST-MODEL and D-06 say the shared page shows the words`.

## Final gate (after Task 2)

On a fresh `p9_sji_gate`:
- `(cd "$WT" && go build ./... && go vet ./...)`;
- `(cd "$WT" && env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL='postgres://localhost:5432/p9_sji_gate?sslmode=disable' go test ./... -p 1 -count=1) > "$SCRATCH/gate.log" 2>&1` exits 0, and `grep -c -- '--- FAIL' "$SCRATCH/gate.log"` is 0. Check that the log is complete: it ends with the last package's `ok` line;
- `(cd "$WT" && node --test web/*.mjs)` exits 0;
- `dropdb p9_sji_gate`. After that, `psql -lqt | cut -d'|' -f1 | grep -c 'p9_sji_'` is 0;
- `git -C "$WT" status --short` shows only the SUMMARY.

Write `.planning/quick/261127-sji-the-shared-report-page-shows-the-reporte/261127-sji-SUMMARY.md`. It
covers:
- what changed;
- the placement choice and why;
- the state table as built;
- the amended pins and the new tests;
- the red and green logs;
- the gate counts;
- the two items for the orchestrator below;
- the "For the look" list.

Commit it only if the orchestrator's executor brief says to. It names no image file and holds no
image.

## For the orchestrator (say these plainly in the SUMMARY)

1. **"Deleted" in the brief.** There is no way for an author to delete one report. Deleting an
   account keeps the reports and their words (Option A, owner 2026-10-18), and the signed in page
   still shows them. By the brief's own rule ("only where the signed in report page would show
   them") the shared page shows them too, with no name, and the tests pin that. If the owner wants
   a deleted account's words off the shared page, that is a new decision for the owner.
2. **The Policy date.** The share line in the Policy changes, so it says the words are shown.
   policyLastUpdated and CurrentTermsVersion do not move, as the brief asked, and no test demands
   it. The comment beside policyLastUpdated says to move the date with the text (D-27, everyone
   agrees again). Kn7 kept the date for its Policy lines today, so this follows kn7. The owner may
   want one date move for both before going public.

## For the look (orchestrator, with its own port and scratch database)

- **Phone** (iPhone simulator, 390 wide), signed out: title, chip, the words, then the box. A 280
  letter report and a 40 letter unbroken word wrap with no sideways scroll.
- **Laptop** (Mac Safari): the words open the right column, level with the h1, and stop at 72ch.
  Light and dark both read well. The muted colour is not used for the words.
- An ended Rescue needed report shows no paragraph.
- A removed report shows only "This report was removed".
- A WhatsApp or iMessage preview of the link still shows only the title and the fixed line.

## Keep them true

- **Escaping.** `Words` is a string and the template prints it with `{{.Words}}` only. No
  `template.HTML`, no new template func, no attribute holds it. The escaped test proves `<b>`
  never reaches the page as markup.
- **The preview.** The head is untouched. og:title is the title, og:description is the fixed line,
  and there is no digit, so a forward carries no count, no claim and no words (D-04, D-06).
- **Withheld stays withheld.** The words come only from a FocusOK view, so a held, review hidden,
  removed or too old report can never leak them. A finished Rescue report keeps D-23's blur.
- **D-05.** Still no names, no comments, no coordinates, no distance and no map. The honest limit
  (typed words can name a place) is written in TRUST-MODEL.
- **House rules.** No long dash in any file or commit message, plain words, no Python, and nothing
  about job applications, portfolios, recruiters, interviews or hiring.
- **Commits.** `git -C "$WT" add -- <paths>`, then `git -C "$WT" commit -F <msgfile> -- <paths>`.
  The last line is exactly `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Never
  commit STATE.md, ROADMAP.md, REQUIREMENTS.md, an image or a scratchpad file. Never push.
