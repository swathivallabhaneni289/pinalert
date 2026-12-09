---
phase: quick-261209-kdj
plan: 01
type: execute
wave: 1
depends_on: []
files_modified:
  - web/templates/account_header.html.tmpl
  - web/templates/app_bar.html.tmpl
  - web/static/css/app-bar.css
  - web/topbar_menu_contract_test.go
  - web/chrome_contract_test.go
  - web/demo_contract_test.go
  - web/moderate_contract_test.go
  - web/phone_markup_contract_test.go
  - web/places_contract_test.go
  - web/review34_part3_contract_test.go
  - internal/api/handlers/auth_e2e_test.go
  - internal/api/handlers/demo_drift_test.go
  - internal/api/handlers/moderator_menu_e2e_test.go
  - internal/api/handlers/moderator_view_only_e2e_test.go
  - internal/api/handlers/places_e2e_test.go
  - internal/api/handlers/settings_people_e2e_test.go
  - internal/api/handlers/ways_in_e2e_test.go
autonomous: true
requirements: [LAYOUT-06, LAYOUT-09]

estimate:
  tokens: 160000
  raw_tokens: 160000
  tasks: 3
  confidence: low

must_haves:
  truths:
    - "On every signed in page with the app top bar, no person button or person menu is drawn, on the laptop or the phone"
    - "On a laptop the top bar corner reads the bell, the light and dark button, then the Settings gear (the gear is absent on Settings and its list screens, as today)"
    - "The laptop gear is the bell's box: 44 by 44, hairline border, 8px corner, page background, text colour; the phone gear looks as it does today"
    - "On Settings, on both sizes, Log out opens the Log out box; only its Log out button logs out; Cancel (or Escape) keeps the person signed in"
    - "Settings, the Low data view and the Moderator screen each draw the Log out box exactly once"
    - "A listed moderator reaches the Moderator screen through the Settings row on both sizes; an account that is not listed, and a signed out visitor, see no trace of it"
    - "The Low data view and the Moderator screen keep their person button and menu unchanged; the Demo looks and behaves as before, and its gear and the real gear share one CSS rule"
  artifacts:
    - path: web/templates/account_header.html.tmpl
      provides: "the logout_confirm define (the Log out box), called by the person menu block"
      contains: '{{define "logout_confirm"}}'
    - path: web/templates/settings.html.tmpl
      provides: "the Log out box drawn once, as a direct child of body"
      contains: '{{template "logout_confirm" .}}'
    - path: web/static/js/account-menu.js
      provides: "Log out asks first on a page with no person menu"
    - path: web/static/css/app-bar.css
      provides: "the laptop gear rule beside the bell, inside @media (min-width: 900px)"
    - path: web/logout_confirm_test.mjs
      provides: "node cases for a page with no person button"
    - path: internal/api/handlers/no_person_button_e2e_test.go
      provides: "rendered page checks: no person button on top bar pages, gear where ShowGear, one Log out box, Low data and Moderator unchanged"
  key_links:
    - from: web/templates/settings.html.tmpl
      to: web/templates/account_header.html.tmpl
      via: 'template call "logout_confirm"'
      pattern: 'template "logout_confirm"'
    - from: web/static/js/account-menu.js
      to: web/templates/account_header.html.tmpl
      via: "ids logout-confirm, logout-confirm-title, logout-confirm-cancel, logout-confirm-yes"
      pattern: "logout-confirm-yes"
    - from: web/templates/app_bar.html.tmpl
      to: web/static/css/app-bar.css
      via: "class app-topbar__gear styled at 900px and up"
      pattern: "app-topbar__gear"
    - from: internal/api/handlers/settings.go
      to: web/templates/settings.html.tmpl
      via: ".Chrome.MenuExtra set by withMenuFor for a listed moderator"
      pattern: "Chrome.MenuExtra"
---
## Revision 2026-12-09: the owner changed the direction

While this plan was being built, the owner looked at it again ("so we wont have the profile in the gear?", "im asking if the gear will settings and the log out option", then "i think the log out should be there"). The menu stays on the laptop and opens from a gear; only My profile leaves it. The builder was stopped, and its worktree and test database were removed unmerged. The orchestrator built the revised scope inline:

1. web/templates/account_header.html.tmpl: a new define, topbar_account_menu, for the laptop top bar. It has the same ids, the same server drawn extra item, Settings, Log out form and Log out box as account_header_menu; the button shows the gear (app-icon app-icon--settings, the glyph the bar's other buttons use) and there is no My profile. account_header_menu stays byte for byte for the Low data view and the Moderator screen.
2. web/templates/app_bar.html.tmpl: the top bar calls topbar_account_menu inside the same div.app-header, so the phone still hides it and shows its own gear.
3. web/static/css/app-bar.css: .app-topbar .account-trigger takes the bell's square (8px corner, no shadow).
4. Tests: web/topbar_menu_contract_test.go keeps the two menus' button tag, shared items and Log out box equal; the tests that pinned My profile in a top bar menu, or the top bar's call by its define name, were amended with dated notes; TestModeratorMenuOnEveryPage now pins each page's menu and button glyph; TestDemoPersonMenuMatchesReal reads the top bar menu too.

The phone, the Demo, the Low data view and the Moderator screen are unchanged. The tasks below are the first direction, kept for the record; they were not shipped.


<objective>
Remove the round person button from the real app's top bar (owner 2026-12-09: "wait we have 2 profiles in our
project?", then "yes"), as already done in the Demo at 87c86ec7. The laptop then matches the phone and the Demo:
the corner reads the bell, the light and dark button, then the Settings gear. Profile stays the one way to the
profile; Log out stays in Settings and still asks first; a listed moderator reaches the Moderator screen through
the Settings row.

Purpose: one way to each place, the same features on both sizes (LAYOUT-09), Settings opened from the gear on
both sizes (LAYOUT-06 as the owner now wants it).
Output: template, JS and CSS changes; one shared gear rule; amended and new tests; a WebKit look at 1280 and 390.
</objective>

<execution_context>
@~/.claude/gsd-core/workflows/execute-plan.md
@~/.claude/gsd-core/templates/summary.md
</execution_context>

<context>
@.planning/STATE.md
@.claude/CLAUDE.md

Read before editing (each once):
@web/templates/app_bar.html.tmpl
@web/templates/account_header.html.tmpl
@web/static/js/account-menu.js
@web/logout_confirm_test.mjs

Live facts found at planning time (HEAD 87c86ec7):
- app_bar.html.tmpl line 89, real branch: the div with class app-header wrapping the shared person menu call. The
  gear (line 86 to 88, under .Nav.ShowGear) is already drawn in the markup on the laptop; only CSS hides it.
- The Log out box (dialog id logout-confirm) is drawn inside the account_header_menu define in
  account_header.html.tmpl. Its callers: app_topbar (to be removed) and the file's own root header, which
  low.html.tmpl and moderate.html.tmpl include. No other template draws it.
- Forms posting to /auth/logout: settings.html.tmpl line 227 (the Settings Log out row), the menu, and
  welcome.html.tmpl (out of scope: Welcome loads no account-menu.js).
- account-menu.js returns at its top when the trigger or the panel is missing, before the LOG OUT ASKS FIRST part.
  closeMenu reads panel.hidden through isOpen(); onConfirmClose calls panel.contains(back).
- phone.css lines 20 to 31: the base hide list outside any media query includes the gear. app-bar.css line 268:
  the bell rule (no media query, no hover or focus rule for the bell anywhere in the CSS; verified by grep). The
  light and dark button has a hover rule; the bell does not, so the gear gets none.
- demo.css lines 370 to 389: the laptop gear rule and its comment. Every page drawing app_topbar (real and Demo)
  links app-bar.css before phone.css.
- map.js refreshPanPadding reads .app-header only inside the narrow (phone) branch and already null guards it
  (`if (map && header)`); the phone header was display none, so it already used the fallback. No map.js change.
- ShowGear is false where Nav.Current is NavSettings: /settings and the settings list pages (/settings/blocked,
  /settings/muted-people, /settings/muted-reports).
- Settings draws the Moderator screen row through {{with .Chrome.MenuExtra}} (line 46 area); withMenuFor sets it
  for a listed moderator only, withDefaults clears it.
- web/logout_confirm_test.mjs already exists (172 lines, load() helper with fake trigger and panel). Add cases to
  it; do not replace it.
- phoneMarkupPages (phone_markup_contract_test.go line 18) is index and profile only.
- internal/api/handlers/moderator_menu_e2e_test.go (package handlers_test) has the m4l helpers: m4lServer,
  m4lCreate, m4lOnboard, m4lSignIn(t, srv, email, low), m4lGet, m4lMenu (fatals when a page has no menu),
  m4lMenuText. The low cookie makes / redirect to /low, so /low goes last or on its own client.
- TestDemoBellIsTheRealBell (internal/api/handlers/demo_drift_test.go line 317) already renders app_topbar with
  struct{ Chrome Chrome; Nav NavView }{Chrome{}.withDefaults(), nav}; reuse that pattern, do not invent a struct.
- estimate-calibration: factor 1, 0 samples, confidence low.
</context>

<hard_rules>
- Test databases: disposable p11_* only. Create with `createdb p11_nobutton`. If that name (or p11_nobutton_look)
  already exists, STOP and report it: do not drop it, do not pick another name, and run nothing against it (it may
  be another session's, and the suite truncates). Migrate it once with
  env -i PATH="$PATH" HOME="$HOME" DATABASE_URL='postgres://localhost:5432/p11_nobutton?sslmode=disable' go run ./cmd/migrate
  NEVER pinalert_test (owner dev database, the suite truncates it), NEVER p9_owner_uat2 (owner's test copy).
  Never ports 8080, 8090 or 8784. dropdb every database you created at the end.
- Static files and templates are go:embed'ed: rebuild after any JS, CSS or template change before a server look.
- Scratch files only under /private/tmp/claude-501/s/262501309273/scratchpad/quick-nobutton/exec/ (your own
  subfolder; touch nothing else there). Screenshots only there, never in the repo. No image file in the repo.
- No Python anywhere (Go, shell or node only). No em or en dashes in prose, comments, commit messages or screen
  words. Few words on screens (this change adds no screen words).
- Every dated note reads: Amended 2026-12-09 (quick 261209-kdj, owner: "yes", no person button on the app bars).
  Notes describe the removal in words ("the person button", "the shared person menu"), never by pasting a template
  call or a selector that a gate below greps for.
- Amend each failing test with that dated note; keep its intent; delete no test function.
- Commits are path limited: git commit -m "..." -- <paths>. Each message ends with exactly this one trailer line
  and no other: Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
  No push, no merge, no migration. No repo file or commit may mention job applications, portfolios or hiring.
- Fix only what is listed. No redesign, no extra wording, no removal of account-menu.js script tags, no deletion of
  dead CSS that tests pin (phone.css `.app-topbar > .app-header`, app-bar.css `.app-topbar .app-header`).
- Out of scope: low.html.tmpl and moderate.html.tmpl markup and their menu tests; any Demo behaviour; the Welcome
  page's Log out; REQUIREMENTS.md wording.
</hard_rules>

<tasks>

<task type="tracer">
  <name>Task 1 (tracer): Settings Log out still asks first with no person button on the bar</name>
  <files>web/templates/account_header.html.tmpl, web/templates/settings.html.tmpl, web/templates/app_bar.html.tmpl, web/static/js/account-menu.js, web/logout_confirm_test.mjs, internal/api/handlers/no_person_button_e2e_test.go, web/places_contract_test.go, web/review34_part3_contract_test.go, web/app_bar_contract_test.go, web/chrome_contract_test.go, web/phone_markup_contract_test.go, web/demo_contract_test.go</files>
  <precondition>Local Postgres answers createdb and dropdb, and no database named p11_nobutton exists yet (if one does, stop and report, as the hard rules say).</precondition>
  <action>
One path end to end: the server draws Settings with the Log out box and no person menu, and the script still asks
first. These parts must land in one commit: removing the menu without the new define would silently stop the
Settings Log out from asking.

A. account_header.html.tmpl. Move the whole dialog element (id logout-confirm, its title, Cancel and Log out
buttons, unchanged byte for byte) out of the account_header_menu define into a new define named logout_confirm.
Place the new define AFTER the account_header_menu block's closing end action and BEFORE the file's bottom comment
and root header, so a text cut at the file's first end action does not move. In account_header_menu, where the
dialog was, call the new define with {{template "logout_confirm" .}} so the Low data view and the Moderator screen
draw exactly what they draw today. Add a dated note to the bottom comment: the top bar no longer calls the menu
block, so its one caller is this file's root header (Low data view, Moderator screen); the Log out box is its own
define, called by the menu block and by Settings, so each page draws it once.

B. settings.html.tmpl. Call {{template "logout_confirm" .}} once, as a direct child of body, just before the
settings-delete-confirm dialog's comment (around line 251), so account-menu.js's move to the body is a no-op. Add a
short dated note in a template comment beside it. Also amend the Moderator screen row comment (around line 46):
no app bar page draws the person menu on any size now, so this row is the moderator's way to the screen on the
phone and the laptop. Do not change the row markup.

C. app_bar.html.tmpl, real (non Demo) branch of app_topbar: delete the line with the div of class app-header that
wraps the shared person menu call. Keep the gear exactly as drawn (only under .Nav.ShowGear). Add a dated note to
the header comment, whose sentence placing the light and dark button "between the bell and the person button"
(D-08) is now false: the laptop corner reads the bell, the light and dark button, then the gear; Settings has no
gear; Log out lives in Settings.

D. account-menu.js. Replace the early return with a flag (for example hasMenu = trigger and panel both present).
Wire the menu part (trigger click, panel keydown, panel focusin) only when hasMenu. Guard closeMenu so it returns
when there is no panel. In onConfirmClose, only map focus back to the trigger when the panel exists and contains
the opener. The LOG OUT ASKS FIRST part (submit listener, dialog wiring, move to body, window.confirm fallback)
always runs. Amend the top Guard comment (its "none exist yet" is false now) and the LOG OUT ASKS FIRST comment
(the box is the logout_confirm define, drawn by the person menu and by Settings) with dated notes. No other
behaviour change.

E. web/logout_confirm_test.mjs (exists; add, do not replace). Give load() an option for a page with no person
button (no trigger, no panel in the element map) and one with no box (no dialog, title, cancel or yes). Add cases,
with a dated note in the header comment:
  1. no person button (Settings): a Log out form's submit is held, the box opens, the question takes focus;
  2. only the box's Log out button sends the form; a press on the backdrop or the question sends nothing;
  3. Cancel sends nothing and focus goes back to the Settings row button; Escape (native close) also sends nothing
     and does not throw;
  4. a page with no menu and no box (the Profile or map page shape) loads without throwing and other forms pass.
Keep every existing case unchanged.

F. New internal/api/handlers/no_person_button_e2e_test.go, package handlers_test, test TestNoPersonButtonOnAppBars,
reusing the m4l helpers with its own made up @example.com emails: one listed moderator (m4lServer with that email)
and two plain accounts, all onboarded with m4lOnboard and service.CurrentTermsVersion. As plain account A on a
client without the low cookie, GET /, /alerts, /profile, /u/(A's username), /u/(B's username), /settings,
/settings/blocked: each is 200, holds no id="account-menu-trigger" and no id="account-menu"; holds
class="app-topbar__gear" exactly once except /settings and /settings/blocked (zero). /settings holds
id="logout-confirm" exactly once, id="logout-confirm-yes" once, and its Log out form (action="/auth/logout").
On a separate client signed in with the low cookie, /low still holds id="account-menu-trigger" once and
id="logout-confirm" once. As the moderator, /moderate holds id="account-menu-trigger" once and id="logout-confirm"
once; /settings holds the Moderator screen row (the place-row link to /moderate) once and no account-menu-trigger.

G. Template contract tests this task breaks (web/, no database). Amend each with the dated note, keeping intent:
  - places_contract_test.go:126: order becomes bell, then the light and dark button, then the gear; and the top bar
    holds no person menu call.
  - review34_part3_contract_test.go:212: the top bar no longer wraps the menu; assert it calls no person menu at
    all, keep the checks that the define exists and that the root header still calls it once.
  - app_bar_contract_test.go:376: the Nearby order ends with id="theme-toggle" then the gear class; assert no
    id="account-menu-trigger" in the rendered bar.
  - chrome_contract_test.go around 169: the app_topbar block must not call the shared menu; the page must still
    not call the account header partial.
  - phone_markup_contract_test.go around 389 to 457: the page pair check drops the top bar and app-header pair (no
    page draws it now); keep the rule head checks (the dead phone rule stays pinned by name) and the theme toggle
    pair. If a test fatals reading a template file named logout_confirm, add a logout_confirm case to
    phoneExpandTemplate like the comment_delete_confirm case; otherwise add nothing (today phoneMarkupPages is index
    and profile, which no longer reach it).
  - demo_contract_test.go:338 (TestDemoNavHidesBellGearSearch): drop the person menu needle from the under Demo
    guard list and assert app_bar.html.tmpl holds no person menu call anywhere; the gear, search and mod-back
    needles stay under the guard.
Run go test ./web/ and fix whatever else fails for this same reason, the same way.

Then build, run the verify below, and commit the Task 1 paths (message for example: "fix(app-bar): no person button
on the real top bar; Settings Log out still asks"). Go handler tests outside the new one are expected red until
Task 3.
  </action>
  <verify>
    <automated>node --test web/logout_confirm_test.mjs web/account_menu_scroll_test.mjs web/show_menu_test.mjs && go build ./... && go vet ./... && go test ./web/ -count=1 && env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL='postgres://localhost:5432/p11_nobutton?sslmode=disable' go test ./internal/api/handlers/ -run 'TestNoPersonButtonOnAppBars' -count=1 -v 2>&1 | grep -q -- '--- PASS: TestNoPersonButtonOnAppBars'</automated>
    <automated>grep -c '{{template "account_header_menu" .}}' web/templates/app_bar.html.tmpl # [HEAD=1 EXPECT==0 @87c86ec7]</automated>
    <automated>grep -c '{{define "logout_confirm"}}' web/templates/account_header.html.tmpl # [HEAD=0 EXPECT==1 @87c86ec7]</automated>
    <automated>grep -c '{{template "logout_confirm" .}}' web/templates/account_header.html.tmpl # [HEAD=0 EXPECT==1 @87c86ec7]</automated>
    <automated>grep -c '{{template "logout_confirm" .}}' web/templates/settings.html.tmpl # [HEAD=0 EXPECT==1 @87c86ec7]</automated>
  </verify>
  <done>Top bar pages render no person button; Settings, /low and /moderate each render the Log out box once; the
script asks first on Settings with no menu, Cancel keeps the session; go test ./web/ green; the new e2e test passes
(not skipped); one path limited commit.</done>
</task>

<!-- planner-discipline-allow: app-topbar__gear -->
<task type="auto">
  <name>Task 2: The gear shows on the laptop as the bell's box, one rule shared with the Demo</name>
  <files>web/static/css/phone.css, web/static/css/app-bar.css, web/static/css/demo.css, web/sheet_contract_test.go, web/phone_layout_contract_test.go, web/layout_rules_contract_test.go, web/demo_contract_test.go</files>
  <action>
A. phone.css lines 20 to 31: take the gear's line out of the base hide list, so the rule head becomes
".app-bar, .app-topbar__title, .app-topbar__back, .sheet__handle-row, .report-view__title, .report-gone". Add a
dated note to the comment above it (the gear is on both sizes now). Leave the phone block gear rules (around line
557, 615, 622, 1274, 1277) untouched. If the comment above `.app-topbar > .app-header` (around line 530) says the
gear replaces the person button on the phone only, add a dated note that no page draws the header in the bar now
and the rule stays because a test pins it; do not delete the rule.

B. app-bar.css: directly after the bell rule (line 268 to 282), add a comment and an @media (min-width: 900px) block
holding .app-topbar__gear with exactly the declarations demo.css has today: display flex; flex none; align-items
center; justify-content center; width and height var(--touch-target-min); border 1px solid var(--color-border);
border-radius 8px; background var(--color-bg); color var(--color-text); text-decoration none. Keep it inside the
900px query: phone.css's phone gear rule sets no border or background, so an unscoped rule would leak onto the
phone. The bell has no hover or focus rule in any stylesheet, so the gear gets none. Fix the two app-bar.css
comments this makes false, with dated notes: the light and dark button comment (it now sits between the bell and
the gear) and the comment above `.app-topbar .app-header` (no page draws the person button in the bar now; the rule
stays because a test pins it). Do not delete that rule.

C. demo.css lines 370 to 389: delete the gear rule and its comment, so the real bar and the Demo share the
app-bar.css rule. If you leave a one line note there, call it "the gear rule" and do not name the selector.

D. CSS contract tests (web/), each amended with the dated note, intent kept:
  - sheet_contract_test.go:84: the exact base hide selector loses the gear (the head written in A).
  - phone_layout_contract_test.go:51: phoneBaseHideHeads loses the gear entry.
  - layout_rules_contract_test.go: sizeOnlyNamed drops the gear entry (it is no longer hidden on either size; if the
    walk still finds it, rewrite its reason instead) and the `.app-topbar > .app-header` reason says the rule is
    dead (no page draws the person button inside the top bar) and kept because tests pin it. touchControls keeps
    the gear.
  - demo_contract_test.go:870: the gear rule now lives in app-bar.css. Do not gate on a bare substring of the media
    query (app-bar.css already has one at line 473). Use the CSS parser the file already uses to find the rule in
    app-bar.css whose media is the 900px query and whose head is the gear class, and assert display flex and that
    its width, height, border, border-radius, background and color equal the bell rule's; assert demo.css holds no
    gear rule.
Run go test ./web/ and fix whatever else fails for this same reason, the same way. Commit the Task 2 paths (for
example: "fix(app-bar): the gear shows on the laptop as the bell's box").
  </action>
  <verify>
    <automated>go build ./... && go test ./web/ -count=1 && node --test web/*.mjs</automated>
    <automated>grep -c '^\.app-topbar__gear,$' web/static/css/phone.css # [HEAD=1 EXPECT==0 @87c86ec7]</automated>
    <automated>grep -c 'app-topbar__gear' web/static/css/demo.css # [HEAD=1 EXPECT==0 @87c86ec7]</automated>
    <automated>grep -c '^  \.app-topbar__gear {$' web/static/css/app-bar.css # [HEAD=0 EXPECT==1 @87c86ec7]</automated>
  </verify>
  <done>At 900px and up the gear is drawn as the bell's box by one app-bar.css rule used by the real bar and the
Demo; the phone gear is unchanged; go test ./web/ and every node test green; one path limited commit.</done>
</task>

<task type="auto">
  <name>Task 3: Go comments, the handler tests, the full gate and the WebKit look</name>
  <files>internal/api/handlers/chrome.go, internal/api/handlers/nav.go, internal/api/handlers/page_test.go, internal/api/handlers/auth_e2e_test.go, internal/api/handlers/places_e2e_test.go, internal/api/handlers/settings_people_e2e_test.go, internal/api/handlers/ways_in_e2e_test.go, internal/api/handlers/moderator_menu_e2e_test.go, internal/api/handlers/demo_drift_test.go</files>
  <action>
A. Comments only, no Go logic change, each with a dated note:
  - chrome.go MenuExtra doc (line 156 area): the item is drawn by the Settings row (both sizes) and by the person
    menu of the Low data view and the Moderator screen; the top bar has no person menu.
  - chrome.go withMenuFor doc (line 222 area): same correction.
  - nav.go ShowGear doc (line 87): the top bar draws the gear on both sizes, hidden on the Settings screens.
  - nav.go around line 74 only if it says the real bar's person menu opens Settings; leave the Demo comments.
  Bounded list: fix only these and what Tasks 1 and 2 named. Other "person button" or "person menu" mentions in
  the tree describe the Low data view, the Moderator screen or the Demo and stay.

B. Handler tests (package handlers and handlers_test), amended with the dated note, intent kept, none deleted:
  - page_test.go:214-219: assert absence ONLY of the menu specific tokens (id="account-menu-trigger",
    id="account-menu", aria-label="Account menu", aria-controls="account-menu", role="menu", role="menuitem").
    Generic tokens in that want list stay true on the map page (href="/settings" is now the gear, hidden,
    aria-expanded="false" is the bell's, method="post" may remain): keep those that still hold in the want list and
    drop only those that no longer appear (for example action="/auth/logout"); never turn a generic token into a
    must not. Keep the Cache-Control check and assert the gear is drawn.
  - auth_e2e_test.go:632: /profile carries no person menu: the menu specific tokens become must nots;
    action="/auth/logout" simply leaves the want list (not a must not); keep account-menu.js?v= and assert the gear.
  - places_e2e_test.go:465 and settings_people_e2e_test.go:157-161: /settings has no person menu; assert the Log
    out box once and the Settings Log out form instead.
  - ways_in_e2e_test.go:368, 415, 443: the top bar pages have no menu (assert absence; the Low data view check at
    443 keeps its menu assertions if that page is /low).
  - moderator_menu_e2e_test.go:329 onward: in the moderator and not listed subtests, the top bar pages (/,
    /alerts, /settings, /profile, /profile?part=updates, /u/m4lreader) assert no person menu (m4lMenu fatals on
    absence, so check before calling it); the moderator's way is the Settings row (already checked below);
    /low keeps the menu check ("Moderator screen Settings Log out" for the moderator, "My profile Settings Log
    out" otherwise) and stays last on its client; /moderate unchanged. The signed out subtest is unchanged.
  - demo_drift_test.go TestDemoPersonMenuMatchesReal (line 207): keep the name; it now renders app_topbar for a real
    nav (NavAlerts, using the TestDemoBellIsTheRealBell data struct) and demo_corner, and asserts both draw the
    gear to their own Settings address and neither draws account-menu-trigger, account-menu or a menuitem. Update
    its doc comment with the dated note.
  The list is a forecast: run the full suite and fix whatever else fails for this reason, the same way.

C. Full gate on p11_nobutton (migrated in Task 1): env -i PATH="$PATH" HOME="$HOME" TZ=UTC
DATABASE_URL='postgres://localhost:5432/p11_nobutton?sslmode=disable' go test ./... -p 1 -count=1 -v, written to
/private/tmp/claude-501/s/262501309273/scratchpad/quick-nobutton/exec/gate.log with the exit code appended; read
the log, count FAIL and SKIP lines (zero of each among database tests), plus go build ./..., go vet ./... and
node --test web/*.mjs. Commit the Task 3 paths (for example: "test(app-bar): no person button on the app bars").

D. WebKit look (Playwright WebKit only), after all three commits:
  1. createdb p11_nobutton_look; migrate it as in the hard rules; go build -o
     /private/tmp/claude-501/s/262501309273/scratchpad/quick-nobutton/exec/pinalert-server ./cmd/server; start it in
     the background with env -i PATH HOME ENV=development PORT=8798 BASE_URL=http://127.0.0.1:8798
     DATABASE_URL=(the look database) SESSION_SECRET=(a fresh random hex) and the log in the exec folder.
  2. Made up accounts only: seed two with seedAccount from
     /Users/swathivallabhaneni/code/pinalert/pinalert-browser-checks/lib/browser.js (env PINALERT_PORT=8798,
     PINALERT_DB=p11_nobutton_look, PINALERT_SESSION_SECRET=(same hex), PINALERT_LOG and PINALERT_CHECKS_WORK in the
     exec folder); give each a username, name and home area with psql on p11_nobutton_look only (as m4lOnboard
     does) if the onboarding gate sends them to /welcome. Post one made up report near the home area through
     /api/reports.
  3. Script in the exec folder; run it from /Users/swathivallabhaneni/code/pinalert/pinalert-browser-checks with
     PM=$(node lib/find-playwright.js) then NODE_PATH="$PM" node (script). Build every browser context through the
     harness (newCtx, or installRoutes on the context before any page loads, as signIn does) so the vendor
     scripts and map tiles resolve as in harness runs; the base URL is http://127.0.0.1:8798 (seedAccount writes
     its cookie for 127.0.0.1, not localhost). At 1280 and 390 wide, light and dark (colorScheme), signed in:
     - /alerts and /profile: no #account-menu-trigger in the DOM. At 1280: the gear is visible; its computed width,
       height, border (each side's width, style, colour), border-radius, background-color and color equal the
       bell's; left edges in order bell, then #theme-toggle, then the gear, with the gear last in the bar. At 390:
       the gear shows as before (borderless) and the light and dark button is hidden.
     - /settings at both sizes: press the Log out row; the dialog#logout-confirm is open; press Cancel; it closes,
       the page stays on /settings, and a reload stays signed in. On one size, at the very end, press Log out in the
       box and confirm the session ends.
     - / at 1280: open the made up report's pin; its popup's top edge is at or below the top bar's bottom edge.
     Screenshots only in the exec folder. Record each result (PASS or FAIL with the numbers) in the SUMMARY.
  4. Tear down: stop the server, dropdb p11_nobutton_look and p11_nobutton (only the databases you created),
     delete the server log, cookie and state files.
  </action>
  <verify>
    <automated>go build ./... && go vet ./... && node --test web/*.mjs && env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL='postgres://localhost:5432/p11_nobutton?sslmode=disable' go test ./... -p 1 -count=1</automated>
  </verify>
  <done>Full suite, vet, build and node tests green on a disposable database with no skipped database tests; the
WebKit look passed at 1280 and 390, light and dark, with results in the SUMMARY; the look server stopped and its
database dropped; three path limited commits in total, nothing pushed.</done>
</task>

</tasks>

<threat_model>
ASVS level 1; block on high.

## Trust Boundaries

| Boundary | Description |
|----------|-------------|
| browser to page handlers | signed in pages render per account chrome (MenuExtra, ViewOnly) from the server's own gate lookup |
| browser to /auth/logout | a form POST that ends the session; the Log out box only adds a client side ask |

## STRIDE Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation Plan |
|-----------|----------|-----------|----------|-------------|-----------------|
| T-kdj-01 | Information disclosure | Settings Moderator screen row (settings.html.tmpl, chrome.go withMenuFor) | medium | mitigate | the row stays server gated: withMenuFor sets MenuExtra only for acc.ListedModerator and withDefaults clears it; the moderator_menu_e2e_test not listed and signed out subtests keep scanning whole pages for any trace, and the new e2e checks the row for the moderator |
| T-kdj-02 | Elevation of privilege | /moderate | low | accept | removing a link changes no access: the moderator gate (service.IsModerator) still guards /moderate on the server; modSameAsUnknown checks stay |
| T-kdj-03 | Repudiation | Settings Log out without asking | low | mitigate | account-menu.js keeps the Log out part on pages with no menu; node cases and the WebKit look prove Cancel keeps the session and only the box's Log out sends |
| T-kdj-04 | Tampering | template output | low | accept | no new data reaches templates; html/template escaping unchanged; the dialog markup moves byte for byte |
| T-kdj-05 | Spoofing | /auth/logout form POST | low | accept | unchanged endpoint and form; existing session cookie and same site settings apply |
| T-kdj-SC | Tampering | npm/pip/cargo installs | high | accept | no package is installed (Go stdlib, existing modules, existing static scripts); Playwright is the owner's existing install found by find-playwright.js, outside the repo |
</threat_model>

<verification>
- The full suite under env -i on p11_nobutton, go build ./..., go vet ./... and node --test web/*.mjs are green; no
  database test skipped.
- The WebKit look passed at 1280 and 390, light and dark: gear equals the bell's box on the laptop, corner order
  bell, light and dark, gear; no person button on top bar pages; Settings Log out asks and Cancel keeps the session;
  the laptop popup pans clear of the top bar.
- Three path limited commits, each ending with exactly the one trailer line; nothing pushed or merged; no
  migration; no em or en dash, Python file or image file in the diff; every database created was dropped.
</verification>

<success_criteria>
- No person button on any real app bar page, on either size; the Low data view and the Moderator screen unchanged.
- The laptop gear is drawn by one app-bar.css rule shared with the Demo, matching the bell's box.
- Settings Log out asks first on both sizes; the Log out box is drawn once per page that has a Log out form.
- A listed moderator reaches the Moderator screen from Settings; nobody else sees it.
- Every failing test amended with the dated note, none deleted; new node cases and new e2e test pass.
</success_criteria>

<output>
Create `.planning/quick/261209-kdj-no-person-button-on-the-real-app-bars/261209-kdj-SUMMARY.md` when done
</output>
