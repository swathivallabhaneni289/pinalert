---
quick_id: 261124-m4l
slug: moderator-account-opens-the-moderator-screen
date: 2026-11-24
status: complete
commits: 2
plan_head_before: c3b2ba6202a49176559cd2f6d0fb0c55bb68eaf5
---

# Quick 261124-m4l: the moderator account opens the moderator screen

A listed moderator now lands on /moderate at password sign in and has a Moderator screen item in
the person menu, with Nearby in its place on the moderator screen. Nobody else sees anything new.

## What changed

- **One rule.** `service.IsModerator(allowed, email, hasPassword)` in internal/service/moderation.go.
  - `requireModerator` calls it in place of its two inline checks. It still answers the plain not
    found, with no redirect, no 401 and no new log line.
  - `requireVerifiedAccount` takes the MODERATOR_EMAILS set. It stores `ListedModerator` on the
    context account, built through the new shared `accountFromRow`.
  - `moderatorSignInHome` (internal/api/moderator.go) reads the fresh session's row. It applies the
    same rule plus `onboarded`.
- **Sign in.** `handlers.SignIn` takes the `moderatorHome` closure.
  - It answers `/moderate` (`handlers.ModeratePath`) only for a listed moderator who has finished
    the first time flow and agreed to the current terms.
  - This wins over a remembered Low data choice.
  - Every other case keeps `signedInNext` (`/` or `/low`). The sign up code confirm, /welcome and
    `/` are untouched.
  - A miss or a database error falls back to today's answer.
  - No swagger change was needed, because the wire type and its example are unchanged.
- **Person menu.**
  - The menu draws `{{with .Chrome.MenuExtra}}` between Settings and Log out. Chrome is the struct
    every view model already shares.
  - `withDefaults` clears it. Each gated page handler sets it with `withMenuFor(acc)`: index,
    alerts, settings, the person page, My activity and Low data.
  - The moderator screen sets `withMenuBackToMap()`, the Nearby item read from `mainNavItems`.
  - The words and the address come from Go constants, so a non moderator's HTML holds neither.
  - The icons are the existing `auth-icon--shield-check` and a new `auth-icon--map-pin` mask rule.
  - The Demo pages never draw the menu and keep a nil value.
  - Every page that can show the item already sends `Cache-Control: no-store`. sw.js caches no
    pages.
- **auth.js.** `NEXT_PATHS` is `['/', '/low', '/moderate']`.
- **Docs.** Dated "Amended 2026-11-24 (owner, quick 261124-m4l)" notes were added to D-08 in
  04-CONTEXT.md, to docs/MODERATION.md (the old "bookmark, no link" sentence is struck through) and
  to README step 6.

## Tests

- `go build ./...` and `go vet ./...` are clean.
- `go test ./... -p 1 -count=1 -v` on the scratch database p9_m4l, under env -i: every package ok.
  - 2574 top level tests passed, 0 failed.
  - 3 were skipped. All three are live checks that only run when an environment variable is set:
    TestGeocodeLive, TestOfficialLive and TestScreeningFixture. None is a skipped database test.
- `node --test web/*.mjs`: 1771 of 1771 pass.
- New tests:
  - internal/api/handlers/moderator_menu_e2e_test.go:
    - TestIsModeratorRule.
    - TestModeratorSignInLandsOnModerate. Covers not agreed, an older terms version, flow not
      finished, finished and agreed, a Low data device, an account that is not listed, a query
      naming /moderate, and the sign up confirm staying at /.
    - TestModeratorSignInEmptyList.
    - TestModeratorGateAndSignInAgree.
    - TestModeratorMenuOnEveryPage. Checks /, /alerts, /settings, /profile, the Updates part,
      /u/{self}, /u/{other}, /low, /moderate and the three Demo pages, as a moderator, as an
      account that is not listed and signed out.
  - internal/api/moderator_signin_test.go: TestModeratorSignInHome. Covers a listed account with no
    password, nil store, empty list, unknown session, and agreement with IsModerator on the same
    row.
  - web/auth_flow_test.mjs: sign in goes to /moderate, and an unknown next still goes to /.
- Amended with dated notes:
  - web/moderate_contract_test.go TestModerateNotLinkedAnywhere. auth.js may hold '/moderate' only
    once, in NEXT_PATHS. The menu template may name the moderator screen only inside comments, and
    draws `.Chrome.MenuExtra` once.
  - web/places_contract_test.go TestPersonMenuItems. The template holds 4 items: 3 for everyone
    and 1 inside the MenuExtra block before Log out.
- The existing requireModerator tests are unchanged and green.

## Live look

- **Setup.**
  - Own server on port 8801 with the scratch database p9_m4l_live, ENV=development (log mailer)
    and MODERATOR_EMAILS=m4l-mod@example.com.
  - Seeded with `go run ./cmd/seedprofiles`.
  - The moderator was made through the app's own API: sign up, the code, consent, profile and
    first-run-done.
- **Run.** Playwright WebKit at 390x844 (touch) and 1280x800, light and dark: 100 checks, 100 pass.
- **Results.**
  - Moderator sign in lands on /moderate.
  - The menu on /moderate reads My profile, Settings, Nearby, Log out. Nearby opens the map.
  - On the laptop map the menu reads My profile, Settings, Moderator screen, Log out, and the item
    opens the screen.
  - On the phone the same item shows in the /low menu and opens the screen.
  - The seed account ravi.k lands on the map with no item and no /moderate in its HTML.
  - The seed account and a signed out visitor get the plain not found at /moderate, byte for byte
    the unknown page.
  - Nothing scrolls sideways. Menu items do not touch, are all 44px tall and sit inside the screen.
- **Screenshots** (scratchpad, not the repo), in
  /private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/2574caf2-6d41-4dbd-95b5-bd3c870af095/scratchpad/m4l/look/:
  - phone-light and phone-dark: -1-moderate, -2-moderate-menu, -3-map, -4-low-menu, -5-seed-map.
  - laptop-light and laptop-dark: -1-moderate, -2-moderate-menu, -3-map, -4-map-menu,
    -5-seed-map, -6-seed-menu.
- **Teardown.** The server was stopped, p9_m4l and p9_m4l_live were dropped, and the server log
  holding codes was deleted.

## Deviations

1. **The phone map page draws no person menu, so a phone moderator has no menu way back to the
   moderator screen from the map.**
   - phone.css hides `.app-topbar > .app-header` on every app bar page, and the gear takes its
     place. This was true before this task. The plan's live look step "the menu on the map page
     shows Moderator screen" can only hold on the laptop.
   - On the phone the item is in the server's markup on the map page but not shown. It is visible
     and works in the menus of /low and /moderate.
   - On the phone, sign in still lands on the screen, and Nearby leads back to the map.
   - Not built: changing the phone top bar or adding a Settings row would be a redesign, which
     "Fix only this" rules out.
   - Recommendation for the owner: a Moderator screen row in Settings, drawn for moderators only.
     The phone already reaches Log out through Settings.
2. **GSD bookkeeping was skipped.** No GSD state, roadmap or requirements steps were run, and the
   commit ledger file was not written. The task forbids staging STATE, ROADMAP and REQUIREMENTS and
   writing into the worktree's git folder. The commit count was measured with
   `git rev-list --count c3b2ba62..HEAD`.

## Commits

- 487500c4 feat(quick-261124-m4l): the moderator account opens the moderator screen
- f5cdd61c docs(quick-261124-m4l): the moderator screen opens at sign in and from the person menu
- this SUMMARY

## Self-Check: PASSED

## Review fixes

One finding, confirmed real and fixed in 4badfe2c. The owner said "yes build it" to the suggested
shape.

- **Finding.** On the phone a moderator had no menu way to the moderator screen from the map,
  Settings, a profile or Official alerts. phone.css hides the person menu on the app bar pages and
  the gear takes its place. This closes Deviation 1.
- **Fix.** Settings draws a Moderator screen row under My activity, from the same
  `.Chrome.MenuExtra` the menu reads. The Settings handler already sets it through `withMenuFor`,
  for a listed moderator only, so nobody else's page holds the row or the address. The row is in
  the first section, so it shows on the phone without scrolling. The Account section was the
  other choice, but it is last on the page and its line names only signing out and deleting. The
  same row shows on the laptop. phone.css and the top bar are unchanged.
- **Tests.**
  - TestModeratorMenuOnEveryPage: a moderator's /settings has exactly one row, in the Activity box
    under My activity. The other two subtests already scan every whole page for any trace.
  - Amended with dated notes:
    - TestModerateNotLinkedAnywhere. settings.html.tmpl follows the menu template's rule: no
      moderator word outside comments, and `.Chrome.MenuExtra` drawn once. A count makes sure both
      templates were checked.
    - TestSettingsShowsOnlyExistingRows: 13 chevrons in the source.
  - Docs: the dated notes in D-08, docs/MODERATION.md and README step 6 now name the row.
- **Suites** (scratch database p9_m4l_fix, env -i):
  - `go build ./...` and `go vet ./...` clean.
  - `go test ./... -p 1 -count=1 -v`: every package ok, 2574 top level tests passed, 0 failed.
    The same 3 live only skips as before.
  - `node --test web/*.mjs`: 1771 of 1771 pass.
- **Live look.**
  - Setup: port 8804, the scratch database seeded with seedprofiles, MODERATOR_EMAILS set to the
    made up fix-mod@example.com, the moderator made through the app's own API.
  - Run: WebKit at 390x844 touch and 1280x800, light and dark. 94 of 94 checks pass.
  - The moderator lands on /moderate. The row is 44px or taller, shows without scrolling, looks
    like My activity and nothing covers it.
  - On the phone: from /, /alerts, /u/ravi.k and /profile, the gear is drawn, opens Settings, and
    the row opens /moderate. On the laptop the row opens it too.
  - The seed account ravi.k: Settings holds no row and no /moderate, and /moderate is a 404.
  - Nothing scrolls sideways.
  - Screenshots in
    /private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/2574caf2-6d41-4dbd-95b5-bd3c870af095/scratchpad/m4l-fix/:
    phone and laptop, light and dark, -1-settings and -2-seed-settings.
- **Teardown.** The server was stopped, p9_m4l_fix was dropped, and the server log and cookie jar
  were deleted.
