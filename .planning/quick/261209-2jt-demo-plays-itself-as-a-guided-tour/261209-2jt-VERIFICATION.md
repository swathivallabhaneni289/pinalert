---
phase: quick-261209-2jt
verified: 2026-12-09
status: human_needed
score: 8/8 plan truths verified in code and node tests; 0 gaps
behavior_unverified: 0
gaps: []
human_verification:
  - test: "Watch the tour once on a real phone and once on a laptop, from Try the demo, at normal motion and then with Reduce motion on"
    expected: "About 73 seconds, one caption per step, steady ring on each control, Stop always there, ends on My activity with Now try it yourself"
    why_human: "The verifier ran no browser and started no server; the look at both sizes rests on the executor's Playwright WebKit run (SUMMARY 03). Pacing and look are an owner judgment."
  - test: "Go handler e2e tests (internal/api/handlers/demo_tour_e2e_test.go) green on the orchestrator's gate"
    expected: "TestDemoStripHasWatchTourLink, TestDemoTourPracticeLineIsAccepted, TestDemoTourTargets, TestDemoTourTwoRunsStayUnderLimits, TestDemoEveryPageLoadsTourScriptAndWatchTour, TestDemoTourHandOverAddressesKeepTheVisit all pass"
    why_human: "These need a database, which the verifier was told not to use. They compile (go vet clean) but were not run here."
---

# Quick 261209-2jt: the Demo plays itself as a guided tour, verification

Branch quick-261209-2jt, commits 14bfe443, bdafd219, bde7e044, 50a99e12 on top of aa187b57.

## What was run (no database, no server)

- node --test web/demo_tour_test.mjs: 103 of 103 pass.
- node --test web/demo_steps_test.mjs: 45 of 45 pass.
- go test ./ in web/ (contract tests, no database): ok, includes TestDemoTourScriptLoadsOnlyOnDemoPages and TestDemoTourReadsAHandOverOnlyFromItsClosedList.
- go vet ./internal/api/handlers/: clean (the database tests compile; not run).
- Read all of web/static/js/demo-tour.js (1283 lines), the demo.js, app.js, strip template, demo_page.go and demo.css diffs.

## Must-haves against the code

| Check | Result | Evidence |
|-------|--------|----------|
| Order of steps matches the goal: post Flood one line, neighbours confirm, confirm nearby, Too far to vote, history and comments, mark resolved, bell, Official alerts, Profile, Settings, My activity, end | VERIFIED | NEARBY_BEATS, ALERTS_BEATS, PROFILE_BEATS, SETTINGS_BEATS, ACTIVITY_BEATS in demo-tour.js; the practice line is one sentence; far report is only looked at (pickTooFarLine), never voted on; resolve is on run.nearId, not the practice report |
| Drives only real controls, sends no request | VERIFIED | Only .click(), input events and setAttribute of a /demo link. No fetch, XHR, sendBeacon, /api, storage, cookie, history or innerHTML in the file (grep, and a node test that scans the non comment code) |
| Loads only on Demo templates | VERIFIED | demo-tour.js is named in exactly the 7 Demo page templates (demo, demo_alerts, demo_person, demo_settings, demo_activity, demo_people_list, demo_settings_list), each right after demo.js; no other template or Go file serves it; contract test green |
| Stop clears every timer, observer and subscription | VERIFIED | stop() calls clearWork (all timers, all subs, ring ResizeObserver, gate), unring, removes the keydown, resize, pagehide, pageshow and report-posted listeners, disconnects the bar ResizeObserver, removes the bar, restores the step line, shows Watch tour. All timers go through later(), which holds them on the run and ignores a callback of a stopped run. Node tests cover Stop at any moment, pagehide and pageshow |
| Stop visible and reachable, leaves the visitor in the Demo | VERIFIED | Bar z-index 1300 above the 1200 top layer; id demo-tour added to LOCK_EXEMPT_IDS in app.js; capture phase Tab keeping onto Next and Stop; Stop navigates nowhere |
| Reduced motion never advances without Next | VERIFIED, one note | Every tap, type, look, close, go and end beat goes through gate(), which stores gateFn and waits for Next. Note: the toast-gone wait beat (waits up to 9 s for the real resolve toast to leave) and the look until-wait (neighbours confirming) run on their own, but they press nothing; the next ring then waits for Next. Node tests plus the executor's 48 Next press WebKit run support this |
| Watch tour, fresh world, one control | VERIFIED | demoTourHref returns one of two constants and never a visit; the strip link is drawn hidden and shown by the script after Stop, the end, or a page reached with a visit going; CSS has a [hidden] rule so .btn display does not beat it |
| 3 step line fits | VERIFIED | setTourPlaying hides the line without touching hiddenForVisit, so Hide steps and steps=off keep their meaning; returns with the true step after Stop or the end; demo_steps tests green |
| Reload starts fresh; hand over never resumes | VERIFIED | dropVisit drops tour with v and steps; chooseBeats resumes only on a closed list of 5 words, matching path and matching visit; a pressed link gets its own address back at once |
| Demo back arrow rule, Exit demo | VERIFIED (code) | No change to the back arrow code or Exit href in the diff; WebKit look in SUMMARY 03 reports both still work |
| Same on phone and laptop | VERIFIED (code) | Gear on phone, person menu then Settings item on laptop, phone report view versus laptop Open full report each handled by when() rules and covered by node tests |

## Repo rules on git diff aa187b57..HEAD

- No em or en dash in any added line or commit message.
- No hiring, portfolio or job application wording. The only hit of a wide word scan is the ordinary word "resumes" in tour code comments and test names, which is about resuming a tour, not a job.
- No Python file, no migration, no deleted file, no image.
- All 4 commits carry the Co-Authored-By trailer.
- The untracked plan and summary files in the task directory mention the forbidden words only as a rule against them; they are not part of the git diff.

## Anti-patterns

None blocking. No TODO, FIXME or XXX markers added. No stubs: every beat finds a real element and every unfound target ends the tour quietly after 8 seconds.

## Gaps

None.

## Human verification

See the frontmatter: one owner look at both sizes (pace and look), and the database backed Go e2e tests on the orchestrator's gate.
