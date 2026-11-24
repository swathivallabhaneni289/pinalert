---
quick_id: 261124-v8n
slug: moderator-accounts-are-view-only-and-ask-only-for-a-name
date: 2026-11-24
status: complete
commits: 7
plan_head_before: 0720f975ddfbd892733c84e057a7bad2e6c9a85c
---

# Quick 261124-v8n: moderator accounts are view only and ask only for a name

A moderator account (a password and an email in MODERATOR_EMAILS) now signs up with a name only,
lands on the moderator screen, can open every page without a username or a home area, and is view
only: the server refuses its writes in one place and the pages hide the controls. Two moderators
acting on one item make one change, the author is told once, and the moderator screen says who
decided.

## How each bullet of the plan was met

### 1. One onboarding rule that knows about moderators

- **The rule.** `service.OnboardingState` has a `Moderator` field. `ProfileComplete` asks a
  moderator for the name only and everyone else for all three; `OnboardingDone` (current terms,
  finished flow, `ProfileComplete`) is unchanged otherwise.
- **One function.** `handlers.OnboardingStateOf(account.Account)` is the one mapping, and it carries
  `ListedModerator`. Callers:
  - `requireOnboarded` and `onboarded` (internal/api/onboarding.go) call it.
  - `moderatorSignInHome` calls `onboarded`.
  - The /welcome page (`WelcomePage`, `welcomeOnboardingState`) calls it, for its step list and its
    ending.
  - The finish step: `AccountService.MarkFirstRunDoneAs(ctx, id, moderator)` builds the same state
    and checks `ProfileComplete`. `FirstRunDone` passes `acc.ListedModerator` from the gate, and
    answers `ProfileIncompleteMessageFor` ("Add your name." for a moderator).
  - No /api/me read or script reads onboarding state, so there was nothing else to change.
- **No loop.** `TestV8nNoLoopForANameOnlyModerator` checks a name only moderator:
  - sign in answers /moderate;
  - GET / is 200;
  - GET /welcome is 303 to /moderate;
  - with the name removed, / is 302 to /welcome and /welcome is 200, never a redirect back.

### 2. The moderator's first time flow

- **Steps.** `moderatorWelcomeSteps` is Welcome, Disclaimer and policy, About you.
  - The template draws the About you section as step `{{.AboutStep}}` of `{{.StepCount}}`, so the
    moderator's reads "Step 3 of 3", and the side list matches.
  - For a moderator it leaves out the Your location section, the Username and Home area fields and
    the "All three are needed" line. The Name help reads "Shown only to other moderators."
- **The server decides.**
  - `Moderator`, `AboutStep`, `StepCount` and `LandOn` come from `ListedModerator`.
  - The profile write refuses a username or a home area (even `null`) from a moderator with the
    view only 403 and saves nothing. It still requires all three from everyone else.
  - Tested in `TestV8nFinishSubmitForBothKinds`.
- **The ending.**
  - `data-land-on` is /moderate for a moderator and / for everyone else. welcome.js accepts it only
    in the shape of one slash and lower case letters, and the moderator path is not written in the
    script.
  - A moderator gets no alerts or install pop-up (`canAsk` and `canInstallAsk`), and the server
    sends it no push key.
  - A done moderator who opens /welcome gets a 303 to /moderate.
- **The owner's half finished sign up.**
  - The place is kept by the server, not by browser storage. `data-start-step` comes from the row
    (terms agreed, flow not finished, so step 3 for a moderator), plus the address `?step=N`.
  - welcome.js refuses an address step past the last step, so a reload of the window on `?step=4`
    shows the Name only step 3.
  - Finishing posts the name, then first-run-done, then lands on /moderate.
  - Pinned by `TestV8nWelcomeStepsForBothKinds` (`/welcome?step=4` starts on step 3) and the node
    test "a window left on ?step=4 reloads on the Name step".
  - This needs the 8782 copy rebuilt with this code and the owner's address in MODERATOR_EMAILS.

### 3. Every page works without a username

- **Render test.** `TestV8nEveryPageRendersForANoUsernameModerator` opens, as a moderator with a
  name, no username, no home area and no saved location:
  - pages: /, /?report=ID, /alerts, /settings, /profile, /profile?part=updates, /me (303 to
    /settings), two profiles (public 200, private 404 as for anyone), an unknown profile (404),
    /moderate, /welcome (303), /disclaimer, /policy and /low;
  - reads: /api/updates, /api/reports, comments, timeline, muted reports, blocked, muted people,
    /api/people/{name} and its reports, and the moderation queue, comments and Find.
  - None answered 500.
- **The grep list.**
  - /me sends a moderator to Settings.
  - My profile and the Profile place are gone for it.
  - The bell and Updates read fine.
  - The map starts where it starts for anyone with no home area and no saved place.
  - Comment author lines, the reporter mark, people lists, @mentions and Share need no username
    from the reader, and the moderator writes none.
  - The Low data view renders.
- **The person menu.**
  - Moderator screen, Settings, Log out on most pages.
  - Nearby, Settings, Log out on /moderate.
  - My profile is not drawn when `.Chrome.ViewOnly`.
- **Settings.**
  - Shown: a new About you section with a Name row and its window (settings-name.js, PATCH with
    display_name only), the Moderator screen row, About Pinalert (Disclaimer, Policy, Low data
    view), and Account (Log out, Log out of all devices, Delete my account).
  - Hidden: Notifications, People and reports, and My activity.
  - The look toggle is not in Settings, so there was nothing to keep.

### 4. View only, enforced by the server

- **One gate.**
  - `refuseViewOnlyWrites` (internal/api/viewonly.go) is one `r.Use` on the signed in group. It
    runs after the onboarding gate and before every per route rate limit, so a refused write spends
    no token.
  - It is deny by default: any write method on a path not in `viewOnlyOpenWrites` gets 403, field
    `account`, "Moderator accounts can only view.", the same on every route.
- **Open to a moderator.** Every /api/moderation route (its own group), every GET and HEAD, and
  these writes:
  - consent, the name (the profile write), first-run-done;
  - Log out, Log out of all devices, Delete account;
  - marking the bell read, push status, push unsubscribe.
- **Every route tested.** `TestV8nEveryGatedWriteRefusedForAModerator` walks the real router with
  `chi.Walk` and finds 40 write routes in the gated group.
  - It checks that each one of the plan's list is there.
  - Each of the 31 that are not open answers the view only 403 to a moderator and changes no row
    in 14 tables.
  - None answers it to a normal account.
  - The open ones pass for a moderator.
- **The page hides the controls.**
  - Each signed in page marks its root `data-read-only` for a moderator account.
  - main.css hides Report (laptop top bar, phone bottom bar, Low data view), Confirm and Dispute,
    Mark resolved and its undo, Flag, Share, the comment box, Reply, Like, the comment ⋯ menu,
    Follow, the profile bell, More and Your rating.
  - comments.js shows the like count as text, as on a closed report. flag.js keeps Flag hidden,
    and report-page.js keeps Share hidden, because popup and panel rules can out rank the
    stylesheet; the live look caught Flag.
- **Normal accounts unchanged.** `TestV8nNormalAccountStillWrites`:
  - a normal account posts, confirms and disputes (2 votes counted), flags and comments as before;
  - a moderator's confirm on the same report is refused and the count stays 2.
  - Vote counting code was not touched.

### 5. More than one moderator

- **Every listed email.** `TestV8nEveryListedModeratorWorksTheSame` (two made up moderators): both
  land on /moderate, read the queue, and are refused a write.
- **Two moderators, one item.**
  - The report writes already lock their rows and re-check state, so the same action twice was
    already a 409. A different action from a stale screen was not, and the author got two notices.
  - Now every row carries `last_action_id`, and the screen sends it back as `seen_action`. After
    the locks, inside the existing transaction, a different newest decision answers
    `ErrAlreadyHandled` (409). This covers Keep, Remove, Restore, Keep removed and the comment Keep
    and Remove.
  - A second Remove of a removed comment is now 409 too, not 404.
  - The screen shows "Already handled." on the row and in a toast, then reads the lists again.
  - Tests: `TestV8nTwoModeratorsOneReport` covers two concurrent Removes, a stale Remove after the
    other's Keep, and concurrent Keep removed and Restore on one ask: each makes one audit row and
    one notice. `TestV8nTwoModeratorsOneComment` covers comments. All five race tests passed with
    `-count=5`.
- **Who decided.**
  - `LatestModerationActions` joins the moderator account's name. The Review asks and Removed rows
    and the Find result show "Removed by Asha" (Kept, Restored, Kept removed likewise); a deleted
    moderator shows nothing.
  - `TestV8nDecidedByForModeratorsOnly` checks that the author's bell, pages and profile reads never
    hold the name or `decided_by`. No migration: two read queries per side.
- **The list can change.**
  - `TestV8nEmailTakenOffTheList`: an account taken off the list goes to /welcome at step 4 with
    the username and home area fields and its name kept. It is not view only any more, /moderate is
    404 for it, and it can finish.
  - A normal account whose email is added becomes view only.
  - Both cases are in docs/MODERATION.md.

### 6. Docs

- Dated "Amended 2026-11-24 (owner, quick 261124-v8n)" notes are on:
  - 07.1-CONTEXT D-06 and 08-CONTEXT D-08;
  - 04-CONTEXT D-08;
  - docs/MODERATION.md, a new section "Moderator accounts are view only";
  - README step 6.
- The swagger description and the profile and first-run-done annotations were updated, and swag
  was run.
- **ROADMAP.md was not edited or staged.** The owner should add a note at:
  - line 1153, Phase 8 scope note 5: "Sign up requires all three (owner, 2026-10-17)";
  - line 1159: "Step 4 requirement confirmed: Username, Name and Home area are all required".
  - line 1069, Phase 7.1 success criterion 4: "Step 4 requires Username ..., Name and Home area
    ..., with no Skip" (review nit, added 2026-11-25);
  - and REQUIREMENTS.md line 48, IDENT-07, which says every account has a username, a name and a
    home area (review nit, added 2026-11-25; not edited or staged either).
  - Suggested note: "Amended 2026-11-24 (owner, quick 261124-v8n): except a moderator account,
    which asks for the Name only and is view only."
- The Policy and the terms version were not edited.

## Policy sentences that became untrue for a moderator account

These are in web/templates/legal_body.html.tmpl, in "What Pinalert keeps". The owner decides;
changing them means everyone agrees again.

- Line 152: "Your username, which is public and shown to everyone." A moderator account has no
  username.
- Line 153: "Your name, which is shown to other people only if your profile is public." A
  moderator's name is now shown to other moderators ("by <name>") and it has no public profile.
- Line 154: "The name of your home area ... used for alerts." A moderator account has no home area.

Nothing else in the Policy is untrue. "What moderators can do" still holds.

## Tests

- `go build ./...` and `go vet ./...` are clean.
- `go test ./... -p 1 -count=1 -v` on the scratch database p9_v8n, under `env -i` with only HOME,
  PATH, the Go caches and DATABASE_URL:
  - all 22 packages ok;
  - 2591 top level tests passed and 0 failed;
  - 3 skipped, the live checks that need a key: TestGeocodeLive, TestOfficialLive and
    TestScreeningFixture.
- `node --test web/*.mjs`: 1782 of 1782.
- New tests:
  - internal/service/onboarding_state_v8n_test.go: the rule and the sentences for both kinds.
  - internal/api/handlers/welcome_step_v8n_test.go: steps, ending and state mapping.
  - internal/api/handlers/moderator_view_only_e2e_test.go: 12 end to end tests, listed above.
  - web/welcome_moderator_test.mjs: 4 tests, the three step walk to /moderate with display_name
    only and no pop-up, the ?step=4 reload, the 409, and a bad landing address.
  - web/comments_test.mjs: 2 tests, a read only page with no controls and a normal page with all.
  - web/moderate_remove_test.mjs: 5 tests, seen_action sent, none from an old row, Already handled
    plus re-read, the Removed row sending the new id after Keep removed on the asks row, and
    "Removed by" on Removed rows only.
  - web/view_only_contract_test.go: the root mark on 7 pages and every hiding rule.
- Amended with dated notes. No trust mechanic test was touched.
  - welcome_contract_test.go: the About step and the count read as 4 for everyone else, and
    postDone goes to ABOUT_STEP.
  - places_contract_test.go: the menu order, and the moderator only Settings blocks taken out
    before the checks.
  - moderate_contract_test.go: the copy and the comment post.
  - moderator_menu_e2e_test.go: the moderator menu words.
  - review_ask_e2e_test.go: a moderator's ask is 403.
  - moderate_comments_e2e_test.go and commentmoderation_test.go: last_action_id is allowed, and a
    removed comment is already handled.

## Live look

- **Setup.**
  - Own server on port 8805 with the scratch database p9_v8n_live, ENV=development (log mailer).
  - MODERATOR_EMAILS=v8n-mod-one@example.com,v8n-mod-two@example.com.
  - Seeded with `go run ./cmd/seedprofiles`.
- **Run.** Playwright WebKit at 390x844 (touch) and 1280x800, light and dark: 130 checks, 130 pass.
  - **Sign up.** Both moderators signed up through the real pages: Create account, the code from
    the log, Welcome, Disclaimer and policy (read to the end, Agree), Name only (Step 3 of 3), then
    the moderator screen. That was the phone for one and the laptop for the other.
  - **Sign in.** Signing in again lands on /moderate.
  - **Map and a report.** The popup, the laptop full report panel beside the map and the phone
    report page are readable, with no Report, vote, Flag, Share or comment controls, and no
    Profile place in either bar. A profile shows no Follow, bell, More or rating.
  - **Menu.** On /moderate it reads Nearby, Settings, Log out. On the laptop map it reads Moderator
    screen, Settings, Log out.
  - **Settings.** It shows Name, Moderator screen, Low data view, Log out and Delete, and hides the
    rest. The Name window saves.
  - **Low data view.** No Report button and no votes.
  - **Two moderators.** The second moderator, acting on a stale row after the first kept it, sees
    "Already handled." and the list re-reads without the row.
  - **A seed account.** ravi.k sees the Report button, posts (201), comments (201) and sees the
    controls on an opened report.
  - The confirm and flag checks first failed: the script had picked ravi.k's own report, answered
    403 "can't vote on your own report". On another person's report they passed (200 and 201).
  - **Overall.** Nothing scrolls sideways on any page checked. Menu items, Settings rows, the name
    step and the bars do not touch. No 403 or 5xx answer reached any page while browsing.
- **Screenshots** (scratchpad only), in
  /private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/2574caf2-6d41-4dbd-95b5-bd3c870af095/scratchpad/v8n/look/:
  - phone-light and laptop-light: -1-welcome, -2-policy, -3-name.
  - All four: -4-moderate, -5-moderate-menu, -6-map, -7-report, -7b-profile, -9-settings,
    -10-name-window, -11-low.
  - laptop: -7a-report-panel and -8-map-menu.
  - race-second-moderator, race-second-moderator-refreshed, seed-ravi-report.
- **Teardown.** The server was stopped, p9_v8n and p9_v8n_live were dropped, and the server log
  holding codes was deleted.

## Deviations and decisions

1. **The Profile place of both bars is hidden for a moderator.** The plan names the person menu.
   For a moderator the Profile place led to /me and then to Settings, which reads as a bug. "There
   is no My profile for a moderator" covers it. The phone bottom bar then holds Nearby and Official
   alerts, with Settings on the gear.
2. **Share is refused and hidden for a moderator.** It is not named in the plan's list. It is a
   write (it makes a public link), and the gate refuses by default.
3. **Open writes beyond the plan's list.** These stay open, because none adds content and the pages
   call them while reading:
   - marking the bell read;
   - asking whether this device is registered;
   - unsubscribing a device;
   - Log out of all devices.
4. **An email taken off the list goes to /welcome at step 4, not step 3.**
   - Step 4 holds Username and Home area, with the name kept. Location is not stored on the
     server, and step 3 is one Back away.
   - Starting at step 3 would change the pinned one time fill in rule for legacy accounts, which
     have the same row shape.
5. **The Settings section heading stays "Activity"** above the Moderator screen row. A contract test
   keeps every moderator word out of the Settings template for other accounts.
6. **The welcome page for a moderator still holds the alerts dialog markup.** It is unused: no push
   key, and the script never opens it. Removing it would break the pinned page structure.
7. **Left as is, per "Fix only this".**
   - The empty Nearby line "Post a report to share what you're seeing." still shows to a moderator.
   - The map of an account with no home area and no saved place starts at the app's default place.
8. **GSD bookkeeping was skipped, as in quick 261124-m4l.**
   - No STATE, ROADMAP or REQUIREMENTS step was run, and no ledger was written in the git folder.
   - Commits were counted with `git rev-list --count 0720f975..HEAD`.

## Commits

- 804b28fa feat(quick-261124-v8n): moderator accounts ask only for a name and are view only
- de47e4f1 feat(quick-261124-v8n): pages hide what a moderator account cannot use
- 1e27baa7 feat(quick-261124-v8n): two moderators on one item make one change, and decisions say who
- 683e9af0 test(quick-261124-v8n): moderator accounts end to end
- b73569f3 docs(quick-261124-v8n): moderator accounts are view only and ask only for a name
- 9938b00b fix(quick-261124-v8n): Share stays hidden for a moderator, and a kept row sends the new decision id
- this SUMMARY

## Self-Check: PASSED

## Review fixes

- **Fixed: the phone progress bar of a moderator's flow stopped at 75% on Step 3 of 3.**
  - Confirmed: welcome.css had only the four stops keyed on data-step.
  - welcome.css now has three stops keyed on data-moderator (a third, two thirds, full). The step
    rules name both attributes, so they outrank the four step stops.
  - The welcome contract test pins the three new rules. Commit e9c80cac.
- **Skipped: nothing.**
- **Checks.**
  - `go build ./...` and `go vet ./...` clean.
  - `go test ./... -p 1 -count=1 -v` on the scratch database p9_v8n_fix under `env -i`: 22
    packages ok, 2591 top level tests passed, 0 failed, the same 3 live checks skipped.
  - `node --test web/*.mjs`: 1782 of 1782.
  - Playwright WebKit on a scratch server at port 8808: 10 checks, 10 pass. A moderator at 390x844
    touch, light and dark, measures 33.3%, 66.7% and 100% on Steps 1 to 3 of 3, and 100% after a
    reload on step 3. A normal account still measures 25%, 50% and 75% on Steps 1 to 3 of 4. At
    1280x800 the bar stays hidden for a moderator.
  - The scratch database was dropped and the server stopped.

## After the merge (2026-11-25)

The review nits the fix pass left are handled on main after the merge:

- **post=1 on a view only page.** `openFromAddress` in modal.js still drops the parameter, then
  returns on a `data-read-only` page before it opens the form. Pinned in
  web/report_form_contract_test.go.
- **Stale pointer.** The fake querier comment in internal/service/moderation_test.go now names
  TestV8nTwoModeratorsOneReport and TestV8nTwoModeratorsOneComment in
  internal/api/handlers/moderator_view_only_e2e_test.go.
- **A username null from a moderator.** The profile write now reads `username` raw, as it reads
  `home_area`, so a moderator's `{"username": null}` gets the view only answer too, as the handler
  comment and the swagger text say. For everyone else a null still means unchanged and spends no
  save allowance. Pinned in moderator_view_only_e2e_test.go.
- **docs/MODERATION.md.** A "### The screen" heading now sits above the paragraphs after the view
  only part, so they no longer read as part of it.
