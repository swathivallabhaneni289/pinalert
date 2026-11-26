---
quick_id: 261126-x3r
slug: the-demo-shows-the-next-step-to-try
date: 2026-11-26
status: complete
subsystem: Demo
tags: [demo, ui, accessibility, guidance]
key-files:
  modified:
    - web/templates/demo.html.tmpl
    - web/static/css/demo.css
    - web/static/js/demo.js
    - internal/api/handlers/demo_page.go
    - web/chrome_contract_test.go
    - web/demo_contract_test.go
  created:
    - web/demo_steps_test.mjs
    - web/demo_steps_contract_test.go
    - internal/api/handlers/demo_steps_e2e_test.go
plan_head_before: 07ccd5e46c5c46b66fc0f1a73deaba5535d5fd8c
plan_head_after: 0be7aa41034851e3fc2cddc183cfc10656269cb9
commits: 3
actuals:
  tasks: 3
  commits: 3
---

# Quick 261126-x3r: the Demo shows the next step to try

The owner on 2026-11-26: "i think the demo should guide us on what to do like give it a hint maybe".

The Demo's Nearby page now has one quiet line right under the Demo strip, the same on phone and laptop.
It says what to try next and moves on by itself:

| When | The line says |
|------|---------------|
| Nothing done yet | Step 1 of 3: Post a practice report |
| A practice report is posted | Step 2 of 3: Watch people nearby confirm it |
| The practice report reached Confirmed | Step 3 of 3: Confirm or dispute a report near you |
| All three done | That's it. Look around, or exit the demo. |

A small X (spoken name "Hide steps", 44px) hides it for the rest of the visit. A reload starts the Demo
fresh and shows Step 1 again. The Demo strip, its words "Demo. Nothing here is real." and Exit demo are
unchanged.

## What changed

- **web/templates/demo.html.tmpl.** A `div#demo-steps` between the Demo strip and the top bar: the text
  `p#demo-steps-text` (role status, aria-live polite, server rendered Step 1) and the X button with the
  house X icon. The wrapper gets `hidden` when `StepsHidden` is true. The top comment says it is on this
  page only.
- **web/static/css/demo.css.** A "Demo steps line" section: a 44px min height row, 16px start, 4px end,
  page background with a hairline under it, label size in regular weight, the X styled like the window
  close button (8px corner, 20px icon, surface on hover). Forced colours: CanvasText line and border,
  ButtonText X. Tokens only, no hex, no opacity, no pill.
- **web/static/js/demo.js.**
  - The strip token `--disclaimer-bar-height` now counts the strip plus the shown line, and the
    ResizeObserver watches both, so on the phone the floating top bar, chips, list sheet and opened
    report all start below the line.
  - A step section: `STEP_LINES`, three latched flags (posted from the post event or an own report in
    the feed; confirmed from the own report's `confirmed_by_people`; voted from another report's
    `your_vote` of confirm or dispute). The line shows the first step not done. Writes go through
    `Pinalert.setText`, only when the step changes, on the next tick, and never call `focus()`. It
    starts only on a Demo page that draws `#demo-steps`; elsewhere it subscribes to nothing.
  - Hide steps: hides the line, remeasures at once, and when focus was in the line moves it to the All
    chip, else the open report's close button, else Exit demo.
  - The address query is read at the top of the script, before `dropVisit`. After the X, a capture
    click listener adds `steps=off` (before any `#`) to clicked `/demo` links that carry `v=` and no
    `steps=`. My activity and Official alerts carry it on when they arrived with exactly `steps=off` for
    their own visit. `dropVisit` now takes `steps` off together with `v`.
- **internal/api/handlers/demo_page.go.** `StepsHidden` on the view model and the constants
  `demoStepsParam` and `demoStepsHidden`. Only `DemoPage` sets it, for exactly `steps=off` on a reused
  living visit. The value is only compared, never written into the page.

## Item 4, my choice

Only the Demo's Nearby page draws the line. My activity and Official alerts never show it, and their
templates are untouched. A step done elsewhere in the visit still counts when the visitor comes back to
Nearby, because the line reads the visit's own feed from the server (checked live: posted, went to My
activity and back, the line showed the right step).

## How each bullet of the plan was met

- **The four lines word for word**: in `STEP_LINES`, pinned by `TestDemoStepsScript` and the node test
  "the four lines are word for word"; Step 1 in the template, pinned by `TestDemoStepsMarkup`.
- **First step not done, out of order counts, steps stay done**: node tests for each step, vote first
  then post then Confirmed (straight to "That's it.", Step 3 never shown), the latch when a later state
  drops the report, and a return to Nearby with a confirmed own report showing Step 3.
- **Not counted**: an own report's vote, a resolution with no vote, a null vote (Too far). Over HTTP,
  `TestDemoStepsSignalsOverHTTP` shows a too far confirm is refused (403) and `your_vote` stays null.
- **Polite, next tick, never focus**: node tests for setText only, one write per change, the practice
  announcement written before the step text with two real subscribers, and no focus call.
- **Hide steps for the visit, reload fresh**: node tests for hide, the token shrinking, no writes while
  hidden, the three focus targets, carry and no carry cases, the arrived hidden Nearby, My activity with
  the same or another visit and other `steps` values, dropVisit keeping `from` and `post`, and a fresh
  load at Step 1. Go: `TestDemoStepsHiddenOnlyForALivingVisit`.
- **Only in the Demo**: `TestDemoStepsOnlyOnDemoNearby` (templates) and
  `TestDemoStepsRenderedOnlyOnDemoNearby` (rendered Demo Nearby, Demo My activity, real Nearby, Low data).
- **Styles and wording**: `TestDemoStepsStyles` (44px row and X, 8px corner, forced colours, no hex),
  `TestDemoStepsNoLongDash`, `TestDemoStepsStripUnchanged`.
- **Not touched**: demo_strip, demo_activity and demo_alerts templates, votes.js, app.js, sheet.js,
  index and low templates, every moderate, official, alerts and login_gate file. No SQL, no migration,
  no API route.

## Amended tests

- `web/chrome_contract_test.go`, TestDisclaimerBarOnEveryFullPage: demo.html.tmpl moves to a new
  opening kind `demo+steps+top` (strip, step line, top bar). The Demo's alerts and activity pages keep
  `demo+top`. Note "Amended 2026-11-26 (owner, quick 261126-x3r)".
- `web/demo_contract_test.go`, TestDemoPageMarkup: `id="demo-steps"` added to the order between the
  strip and the top bar, with the same dated note.

No other test was changed.

## Tests

- `go build ./...` and `go vet ./...`: clean.
- `node --test web/*.mjs`: 1837 pass, 0 fail, 0 skipped (28 new in web/demo_steps_test.mjs).
- `go test ./... -p 1 -count=1 -v` on a fresh p9_x3r_build_gate database under env -i: exit 0,
  7180 PASS, 0 FAIL, 3 SKIP (TestGeocodeLive, TestOfficialLive, TestScreeningFixture, by design). Log:
  /private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/x3r/build/go-test.log
- New Go tests: TestDemoStepsOnlyOnDemoNearby, TestDemoStepsMarkup, TestDemoStepsScript,
  TestDemoStepsStyles, TestDemoStepsNoLongDash, TestDemoStepsStripUnchanged,
  TestDemoStepsRenderedOnlyOnDemoNearby, TestDemoStepsHiddenOnlyForALivingVisit,
  TestDemoStepsSignalsOverHTTP.

## Live look

A scratch server on port 8861 with a fresh p9_x3r_build_live database, Playwright WebKit at 320x568 and
390x844 touch and 1280x800, light and dark, plus Chromium forced colours: 98 checks, 97 passed as
written (96 of 97 in the main run plus one extra laptop check); the one miss was a wrong expectation
of mine (see Deviations). Checked:

- the line sits right under the strip; the top bar, chips, map controls, list sheet at every snap,
  Report button and bottom bar are all below it; the token equals strip plus line; nothing scrolls
  sideways; the X is 44px and its icon lines up with Exit demo;
- in order on the phone: post gives Step 2, Step 3 came at Confirmed after 8 s, a confirm gives
  "That's it.";
- out of order on the laptop (dark): a dispute first keeps Step 1, a far report says "Too far to vote"
  and the line stays, post gives Step 2, then "That's it." directly at Confirmed;
- X with the keyboard on the laptop: focus on All, token back to the strip; My activity has no line and
  its address lost v and steps; back on Nearby still hidden; a reload shows Step 1;
- X with the keyboard on the phone during Step 2 with the report open: focus on the report's close
  button, never the page;
- X with a tap at 320; My activity and back without X shows the right step;
- the Post a report window at 320x568: Post report in view and not covered; on the laptop the window
  starts below the line;
- forced colours in Chromium: the line and X follow the system colours.

Screenshots (scratch only, not in the repo), in
/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/x3r/build/look/
(p320-light.png, p320-dark.png, p390-light.png, p390-dark.png, l1280-light.png, l1280-dark.png,
p390-step2.png, p390-step3.png, p390-done.png, l1280-dark-done.png, p320-post-window.png,
l1280-post-window.png, forced-colours.png). The server was stopped, the database dropped and the server
log deleted.

## Deviations from Plan

1. **The phone's Post a report window covers the strip and the line.** The plan said the window
   "starts at the token" on the phone. In modal.css only the laptop rule (900px and wider) uses the
   token; on the phone the window has always been full screen over the Demo strip. That is unchanged
   and was not touched (fix only what is asked). Post report stays reachable at 320x568. My live check
   expected the phone window below the line, which was wrong; the laptop window does start below it.
2. **The dash check fix.** The first version of web/demo_steps_contract_test.go held the two dash
   characters themselves; I replaced them with Go \u escapes (u2014 and u2013) and amended that unpushed test
   commit before going on.
3. **Not done on purpose, per the orchestrator:** this SUMMARY is not committed, and STATE.md,
   ROADMAP.md and REQUIREMENTS.md were not updated (quick task in a shared repo).

4. **A ledger file written and removed.** I first wrote the commit ledger file
   gsd-plan-head-before-261126-x3r inside the main repo's .git/worktrees/demo-hint folder, which is
   outside the worktree; I removed it again before handing back.

Checked and fine: votes.js writes `your_vote` into the store by itself only after the server answered
200 (showSavedButNotRefreshed), so a refused vote never sets the voted step.

## After merge

- docs/OFFICIAL-ALERTS.md "Demo" section, one line (another task owns that file now): "Nearby in the
  Demo shows a step line: post, watch it confirm, confirm or dispute one; Hide steps hides it for the
  visit."
- A middle click or "open in new tab" on a Demo link after Hide steps does not carry `steps=off` (only
  a click does), so that new tab shows the line. That is harmless and was left as it is.

## Commits

- a239d2bc feat(quick-261126-x3r): the Demo's Nearby page shows the next step to try
- 2cc80378 feat(quick-261126-x3r): Hide steps keeps the line hidden for the rest of the visit
- 0be7aa41 test(quick-261126-x3r): the step line contracts and the feed signals it reads
- 5b6a0053 fix(quick-261126-x3r): review fixes, done steps stay done after a resolve or a return
- 28e04ca4 fix(quick-261126-x3r): review fixes, test header says the post moment order

## Self-Check: PASSED

## Review

Fixed in 5b6a0053 (fix(quick-261126-x3r): review fixes, done steps stay done after a resolve or a
return) and 28e04ca4 (the node test file header).

1. Warning, the step flags lived only in the page's memory and the listed own report: FIXED. The
   finding was right. Post, then Mark resolved before the second neighbour vote, held the line on Step
   2, and a trip to My activity and back showed Step 1 again. Now the Demo world keeps the visit's
   progress (`World.Steps`: posted, confirmed, voted, each set once and never cleared; confirmed is set
   in ApplyDue when a practice report reaches the agreement threshold, which still happens after a
   resolve because the neighbours keep voting). It reaches the page two ways:
   - the Demo's Nearby page casts the due neighbour votes, then draws `data-posted`,
     `data-confirmed` and `data-voted` on `#demo-steps`, and demo.js starts its flags from them, so a
     return from My activity or Official alerts never shows a done step as to do;
   - every Demo feed answer sends a `Demo-Steps` header (for example `posted,confirmed`). app.js keeps
     it as `state.demoSteps` on a Demo page only, applied with the rows so a stale answer cannot set
     it, and demo.js adds it in. So the line moves on even when the own report is not listed (Mark
     resolved, a chip, Show: Disputed). The real feed never sends the header; a Go test checks that
     only demoNearby sets it.
   I did not take the other route (go back to Step 1 when the own report is resolved), because it
   would take a done step back and disagree with the neighbours' votes that still land.
   Tests: node tests for the page marks, the header moving Step 2 on with the report absent, a smaller
   answer never taking a step back; a database free HTTP test for post, resolve, neighbours, My
   activity, back (`TestDemoStepsSurviveResolveAndReturn`), and `TestDemoStepsHeaderOnlyFromTheDemoFeed`.
   Live check on a scratch copy (port 8865, WebKit, 320, 390 and 1280 wide, dark), with the practice
   report posted and resolved through the Demo API from the page, not the Report form (the post event
   path is covered by the node tests): Step 2 after the post, still Step 2 right after the resolve with the report gone from the list, Step 3 once the
   neighbours voted, and Step 3 again straight after My activity and back.

2. Nit, the step line is spoken before the practice toast at the post moment: KEPT THE ORDER, FIXED
   THE COMMENTS. The finding was right about the order and the comment. The after write feed answer is
   read before the post event, so Step 2 comes first, then the toast a tick later. Both orders are
   fine to hear; I corrected the demo.js comment and the node test file header (28e04ca4) to say exactly that and added a node test that drives the
   after write notify, then the post event, and pins step line first, toast second. The confirmed
   moment keeps the practice announcement first.

3. Nit, the wrapped line at 320 px is tight: FIXED. `.demo-steps` now has the strip's 4px block
   padding. The 44px X would then have made every row 8px taller, so it gets `margin-block: -4px` and
   reaches into that padding. Measured live: a one line row is still 45px (54 to 99) at 390 and 1280;
   at 320 a wrapped line is 48px with the words 4px under the strip and about 5px above the line's
   border, and the X stays centred.

Full checks after the fixes: every web/*.mjs node test passes, and `go test -p 1 ./...` passes on a
fresh scratch database (p9_x3r_fix_2, dropped after).
