---
quick_id: 261127-lp0
slug: comment-menu-escape-and-the-reply-box-st
phase: quick
plan: 261127-lp0
subsystem: web comments (report panel, phone report page, profile report window, Demo)
tags: [comments, escape, keyboard, scroll, counter, wrapping]
status: complete
date: 2026-11-27
requires: [quick 261127-03h]
provides:
  - Escape closes the innermost open thing first in the report panel
  - the comment box stays in view above the phone bottom bar and the keyboard
  - the "N too many" counter past 280 letters
  - whole usernames at their natural break points
affects: [web/static/js/trust.js, web/static/js/comments.js, web/static/css/comments.css]
tech-stack:
  added: []
  patterns:
    - "data-escape-first: a self marking element owns Escape while focus is inside it, and trust.js stands aside"
    - "revealComposer scrolls only its own scroller (feed.js revealRowInListPane pattern), focus with preventScroll where it does"
key-files:
  created:
    - web/comment_escape_test.mjs
  modified:
    - web/static/js/trust.js
    - web/static/js/comments.js
    - web/static/css/comments.css
    - web/comments_test.mjs
    - web/comments_contract_test.go
    - web/trust_contract_test.go
decisions:
  - "The over limit counter sits on a small box of the page colour, because no one token clears 4.5:1 on every severity tint in both themes"
  - "startReply focuses the field with preventScroll only where revealComposer scrolls the box itself, because WebKit's caret reveal cancelled the smooth reveal"
  - "The counter's reveal runs in onInput after autosize, so the field's new height is counted"
metrics:
  duration: about 75 minutes
  completed: 2026-11-27
actuals:
  tokens: 16160
  tasks: 2
  commits: 3
plan_head_before: 0ba320da11da7a832839c3e1c0d276f18f379d1c
plan_head_after: a059c4b38c756407c98abd0613f9ac78134b83ed
---

# Quick 261127-lp0: the comment menu's Escape and the Reply box

**Summary:** Escape now closes an open comment menu or drops a reply before it closes the panel, through a `data-escape-first` marker that trust.js respects. The comment box scrolls itself into view above the phone's bottom bar. Past the limit the counter reads "N too many". A wbr lets a username move to the next line whole.

These fixes apply to the real Nearby page, the profile's report window and the Demo, because the three share this code.

## Commits

| Sha | What |
|-----|------|
| 2d9eea4d | fix(quick-261127-lp0): Escape closes the comment menu or the reply first |
| f63fd3c2 | fix(quick-261127-lp0): the comment box stays in view, the over limit counter, whole usernames |
| a059c4b3 | fix(quick-261127-lp0): the reveal survives WebKit's caret scroll and the field's growth |

Base 0ba320da, head a059c4b3, 3 commits. Each commit is path limited and ends with the Opus 5.5 trailer. This SUMMARY is not committed.

## What changed

**Bug 1, Escape.**
- trust.js `closeOneLevel` reads the active element once, right after the locked page guard. It returns false while that element is inside `[data-escape-first]`.
- comments.js:
  - sets `ESCAPE_FIRST` on an open More menu (openMenu, closeMenu);
  - sets it on the box while it holds a reply (startReply, clearReplyTarget);
  - a form level Escape now drops the reply from Cancel reply (focus goes to the field) and from Post. Before, only the text field handled Escape.
- No other file changed. The single document key listener stays as it was.

**Bug 2, the box in view.**
- `revealComposer` uses `composerScroller`. It skips a hidden box, the laptop's pinned (fixed) box, and any ancestor that does not really overflow.
- It scrolls only that scroller's `scrollTo`. The scroll is smooth, or instant with reduced motion. It keeps the box's `scroll-margin-bottom` (16px) above both the scroller's bottom and the visual viewport. A tall box stops where its top meets the view's top.
- It runs once per change:
  - after Reply;
  - after the error line shows;
  - when the counter first shows, after autosize;
  - on a visualViewport resize while the field has focus. The listener is added on focus and removed on blur and in close().

**Bug 3, the counter.**
- "N too many" below zero, with the class `composer__counter--over`.
- The status line speaks it once, on crossing (band `COUNTER_OVER`).
- Post still sends, and the server's own sentence, "A comment can be up to 280 letters.", shows in the error line.

**Bug 4, whole usernames.** A `wbr` between the comment head and the words. `overflow-wrap: anywhere` stays as the last resort, and comments.css now says so.

## Cases that failed at HEAD (0ba320da)

I ran web/comment_escape_test.mjs on the unchanged code first. The output is in /private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/lp0/build/escape-at-head.txt.

| Case | At HEAD |
|------|---------|
| 1. More by click, Escape | failed: the panel closed (1 close, want 0) |
| 2. More by ArrowDown, Escape | failed: the panel closed |
| 3. Reply, Escape in the field | failed: the reply stayed, because trust.js stopped the key and closed the panel |
| 4. Reply, Escape on Cancel or Post | failed: the reply stayed |
| 5. Delete box and Block box | passed (already correct, as the plan read) |
| 6. Share window | passed (already correct) |
| 7. Nothing open, one Escape closes | passed |
| 8. Demo, the menu and the reply | failed |

## Deviations from Plan

**1. [Rule 1 - Bug] The smooth reveal after Reply stopped short in WebKit**
- **Found during:** the live look after Task 2.
- **Issue:** at 390x844 the box ended at 795 with the bar at 779. A per frame probe showed why: WebKit reveals the caret one frame after `focus()`. That 4px scroll cancelled the smooth `scrollTo`, so the scroller stopped at 1136 instead of 1168. Chromium was fine, and so was reduced motion.
- **Fix:** where `composerScroller()` finds the box's own scroller, startReply calls `input.focus({ preventScroll: true })`. Every other host, including the laptop's pinned box, keeps plain `input.focus()` and the browser's own scroll. The plan said "keep input.focus() as it is"; its reason, that hosts this code does not know keep the browser's scroll, still holds.
- **Commit:** a059c4b3.

**2. [Rule 1 - Bug] The counter's reveal measured the field before autosize**
- **Found during:** the live look. A pasted 281 letters left the counter at 836, under the bar at 779.
- **Fix:** `writeCounter` returns whether the counter just appeared, and `onInput` reveals after `autosize()`. The reveal pin now names onInput, not writeCounter.
- **Commit:** a059c4b3.
- **Tests:** new node cases k and l.

**3. Orchestrator rules over the plan**
- **Databases:** p9_lp0_build_live and p9_lp0_build_gate, both dropped. The plan's p9_lp0_live and p9_lp0_web were not used.
- **Port:** 8931.
- **Not done here:** no ledger or sentinel files in .git, and no STATE, ROADMAP or requirements writes.

**4. A break chance before the Reporter tag: added, then removed (no net change)**
- At 320 wide, singhnagar_updates showed 2 rects. I added a wbr before the tag, but the name still broke.
- A closer probe showed the name is 156px on a 152px line. It is longer than the line, so the cut is the intended last resort.
- Per CSS Text 3 there is a break chance around an atomic inline such as the inline-block tag, so the extra wbr was taken out again before commit. Not checked live: the Demo data has no name that fits alone but not with its tag.

## Live look results

The probes are in /private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/lp0/build/look (phone.cjs, laptop.cjs, probe-smooth.cjs, probe-name.cjs, result-phone.json, result-laptop.json, shots/). They ran on /demo against the built binary on port 8931.

**Phone, WebKit touch:** 390x844 light, 320x568 light, 390x844 dark, and 390x844 light with reduced motion. All 20 checks passed after the fix.
- **Reply on relief_volunteer's reply, page scrolled to its end:**
  - the box ends at 763 with the bar at 779 (390 wide), and at 487 with the bar at 503 (320 wide);
  - the field has focus and the Replying to row shows.
- **281 letters:**
  - the counter reads "1 too many" with the over class, at 744 to 764, above the bar;
  - after Post the refusal line "A comment can be up to 280 letters." is in view at 720 to 740, and the words stay.
- **Counter colours:**
  - light: rgb(192, 57, 43) on rgb(255, 255, 255), display table;
  - dark: rgb(229, 105, 92) on rgb(11, 13, 16).
- **Reduced motion:** the box was in view at 60ms, so the scroll is instant.
- **Usernames:**
  - at 390 every `.comment__author` and `.comment__mention` has exactly one rect, including relief_volunteer, which the 03h look saw cut;
  - at 320 every name narrower than its line has one rect. singhnagar_updates (156px on a 152px line) and @singhnagar_updates (152px on 152px) are cut as the last resort, since neither fits the line.

**Laptop, 1280x800, Chromium and WebKit, light and dark:** 28 of 28 checks passed.
- More by mouse, then Escape: the menu closes, the panel stays and focus is on More. A second Escape closes the panel.
- More by ArrowDown, then Escape: focus returns to More, the cr1280 check from look2.
- Reply, then Escape: the reply is dropped and the panel stays.
- Escape on Cancel reply drops the reply and puts focus in the field. The next Escape closes the panel.
- Delete box, then Escape: only the box closes, focus is on More, and the panel stays.
- The box is `position: fixed` there, so no reveal scroll happens.
- No console errors in the laptop runs. The only console errors in the whole look were the expected 400s from the refused posts in the phone runs.

## The colour choice, for the owner

Past the limit, the counter's words are drawn in the app's refusal colour on a small box of the page colour. The box is a small visual addition, and I chose it for contrast:
- the phone sheet is tinted by severity;
- on the dark Low and Medium tints the refusal colour measures only about 4.2:1;
- no single colour clears 4.5:1 on every tint in both themes;
- on the page colour it clears 4.5:1 in light (about 5.4) and in dark (about 6.0). TestComposerOverLimitColour pins this in all four theme sources.

## Tests

- **Node:** `node --test web/*.mjs` ran 1906 tests: 1906 pass, 0 fail, 0 skipped (the 03h run had 1850).
- **New node tests:**
  - web/comment_escape_test.mjs, 8 cases;
  - web/comments_test.mjs, 13 new tests: lp0 a to l (c and d share one), the counter, and the wbr. A reply and a poll rewrite are covered.
- **Go contract tests:**
  - new: TestCommentEscapeFirstMarker, TestComposerOverLimitColour, TestComposerRevealScrollsItsOwnBox, TestUsernameWrapsWhole;
  - amended: TestTrustDisclosure, with the note "Amended 2026-11-27 (quick 261127-lp0)". Both closeOneLevel order lists gain `'[data-escape-first]'` right after `'data-modal-open'`, and a pin was added for the guarded `active.closest('[data-escape-first]')`. Nothing was weakened.
- **The gate:** `go build ./...` and `go vet ./...` are clean. `go test ./... -p 1 -count=1 -v` ran on the fresh p9_lp0_build_gate under `env -i`. The log is /private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/fefc08a9-6ce3-4606-b577-9eda746a5402/scratchpad/lp0/build/go-test.log.
  - exit 0, and 22 packages ok;
  - 7241 PASS lines (tests and subtests), 0 FAIL;
  - 3 SKIP by design: TestGeocodeLive, TestOfficialLive and TestScreeningFixture.
- **Files the plan told me not to touch:** `git diff --quiet 0ba320da --` is clean on phone.css, report-panel.css, main.css, map.js, share.js, flag.js, report-page.js, the templates, go.mod and go.sum.
- **Long dashes:** none in any changed file.

## What was not checked

- **The real signed in page:** not looked at live. The Block box and the Share window are covered by node cases 5 and 6 and by the plan's reading of the code. The live look ran on the Demo, which has no Block or Share.
- **The profile's report window:** not looked at live. person_report_window_test.mjs passes.
- **The iPhone simulator:** not done, because it was not cleared for this run. The real keyboard path, the visualViewport resize reveal, is covered only by node case g. With preventScroll on the focus, the browser no longer scrolls the field on the phone report page, so on a real iPhone the box relies on revealComposer and that resize reveal. Suggested owner check: tap Reply at the end of the page, let the keyboard open, and confirm the box ends above the keyboard.
- **Forced colours:** not looked at. The words carry the meaning there.

## Known Stubs

None.

## Threat Flags

None. No new endpoints and no new sinks: the counter words are built from a number and a constant through `Pinalert.setText`, and revealComposer scrolls only its own scroller.

## Self-Check: PASSED

- Files: web/comment_escape_test.mjs exists. Every modified file is committed, and `git status` is clean apart from this SUMMARY.
- Commits: 2d9eea4d, f63fd3c2 and a059c4b3 are on comment-fixes-261127, and 3 commits were counted from 0ba320da.
- Databases: p9_lp0_build_live and p9_lp0_build_gate are dropped, and no p9_lp0 database is left.
- Server: the scratch server on 8931 is stopped and its log is deleted.

## Review

Review fixes in 99bef01e (path limited, Opus 5.5 trailer). This section is not committed.

- **Superseded:** 99bef01e replaces the frontmatter decision "startReply focuses the field with preventScroll" and Deviation 1. Reply now focuses plainly and reveals two frames later.
- **Frontmatter:** `commits: 3` and `plan_head_after` stay at the build. This follows the 03h precedent, which did not count its review fix 90b6b109.
- **Not served live:** the instant keyboard reveal (onViewportResize) and the comment edits went in after the last live runs. The keyboard probe ran with reduced motion, where that reveal was already instant, so its numbers stand.

| # | Finding | Outcome |
|---|---------|---------|
| 1 | warning: the profile report window's sticky box | Fixed in 99bef01e |
| 2 | warning: the box under the iPhone keyboard at the page end | Code in 99bef01e, not checked on a real iPhone |
| 3 | nit: Escape from the profile window's comment field | Skipped, out of scope |
| 4 | warning: the counter under the bar while typing by keys | Fixed in 99bef01e |
| 5 | warning: Post under the bar while the field grows | Fixed in 99bef01e |
| 6 | nit: refusal red or caution amber for "N too many" | Left as built, open question |

**1. Sticky box.** Confirmed: person.css pins the profile window's box with `position: sticky`, and composerScroller skipped only `fixed`. composerScroller now returns null for sticky too, so that host gets a plain focus and no scroll. Live, on /u/ravi.k (WebKit 390x844, Chromium 1280x800): after typing 130 letters and a window resize, there were no scrollTo calls and no scroll of `.report-window__main` or `.report-window__comments`. That page has no comments, so the column may not overflow. Node cases c, d, k and m cover sticky.

**4 and 5. One cause.** I measured it on the Demo in both engines:
- autosize sets the field to `height: auto` for a moment. The box shrinks with it, so the scroller's end moves up.
- WebKit clamps a scroller at its end then and does not give the scroll back. The probe went from 876 to 804 after `height: auto`, and stayed at 804 once the height was set again. Chromium put it back to 876.
- So every key at the end of the page moved the page back by the field's extra height.
- On top of that, the next key's caret scroll stopped any smooth reveal, in both engines.

The fixes:
- autosize holds the box's height (`min-height`) while it measures;
- a new line in the field reveals the box;
- reveals while typing and when the keyboard opens are instant.

Per key typing (keyboard.type, never fill), Reply at the page end, then 20 to 285 letters:

Keys after which the box was under the bar, out of 265, with a059c4b3 and with 99bef01e:

| Run | a059c4b3 | 99bef01e |
|-----|----------|----------|
| WebKit 390x844, reduced motion | 101 | 0 |
| WebKit 390x844, smooth | 102 | 0 |
| WebKit 320x568, smooth | 88 | 0 |
| WebKit 320x568, reduced motion | not run | 0 |
| Chromium 390x844, smooth | 254 | 0 |
| Chromium 320x568, reduced motion | 217 | 0 |
| Chromium 320x568, smooth | not run | 0 |

After the fix there are 5 scrollTo calls in each run (Reply, three new lines, the counter) and 7 scroll events in total, so the page does not move on each key. At 285 letters the box ends at 764 with the bar at 779 (390 wide), and at 488 with the bar at 503 (320 wide). Node cases o and p cover this. Case f is amended for the honest fake.

**2. Keyboard.** The finding holds in code: at the page end the scroller has no room left, so the resize reveal was clamped. With preventScroll, Safari was also asked not to lift the field. Changes:
- Reply now focuses plainly again on every host, so a phone keeps its own lift above the keyboard.
- The reveal runs two frames later (afterCaretScroll), after WebKit's caret scroll. Live in WebKit and Chromium, the smooth Reply reveal now finishes: the box ends at 763 with the bar at 779 (390 wide), and at 487 with the bar at 503 (320 wide).
- While the field has focus and the keyboard covers the scroller, an empty `aria-hidden` block after the box gives the scroll that much room. It goes when the keyboard closes, on blur and on close.

What was checked:
- With a faked visualViewport (only the visual viewport shrinks, as on iPhone), WebKit 390x844 with a 336px keyboard: the block was 271px, and the box ended at 492 with the keyboard top at 508. It went when the keyboard closed and on blur.

Not checked:
- **A real iPhone in the simulator.** It was not cleared for this run: booting it and switching off the hardware keyboard both write outside the worktree and the scratch folder. Suggested owner check: on the phone report page, scroll to the end, tap Reply on the last reply, let the keyboard open, and confirm the whole box sits above it.
- **At 320x568 the sheet starts at 259.** A 260px keyboard leaves only 49px of the sheet above it, and the box is 107px tall. No scroll inside the sheet can show the box there. It depends on Safari's own lift, which the plain focus allows again.

Node cases n, q and r cover this. Case k is amended: every host gets a plain focus.

**3. Profile window Escape.** Pre-existing, and not caused by lp0. The finding itself says it is out of scope, and the rule is to fix only what is asked. It is left for a later task.

**6. Colour.** No token is named "warning". The build uses `--color-tone-bad` on a small box of the page colour, on purpose; comments.css gives the reason, and TestComposerOverLimitColour pins it. Contrast on the page colour, recomputed:

| Colour | Light | Dark |
|--------|-------|------|
| tone-bad, as built | #C0392B on #FFFFFF, 5.44:1 | #E5695C on #0B0D10, 6.03:1 |
| tone-caution, the alternative | #946200 on #FFFFFF, 5.24:1 | #E5A93B on #0B0D10, 9.33:1 |

Both pass. This is left for the owner to choose. A swap changes one token and its pin.

**Tests:**
- Node: `node --test web/*.mjs` ran 1912 tests, all passing (1906 before). New cases are m to r. Against the old comments.js, 7 cases fail: c and d, k, m, n, o, p and q.
- Go: TestComposerRevealScrollsItsOwnBox is amended with the note "Amended 2026-11-27 (quick 261127-lp0, review)". It pins:
  - sticky in composerScroller;
  - the plain focus and afterCaretScroll in startReply, and no preventScroll there;
  - the two frames;
  - the min-height hold;
  - the keyboard room and its removal in watchViewport;
  - the instant reveals.
- Gate: `go build ./...` and `go vet ./...` are clean. `go test ./... -p 1 -count=1 -v` on the fresh p9_lp0_fix_gate under `env -i` exited 0, with 22 packages ok, 7241 PASS and 0 FAIL. The 3 SKIP are by design: TestGeocodeLive, TestOfficialLive and TestScreeningFixture.
- Scratch: databases p9_lp0_fix_live and p9_lp0_fix_gate, port 8935. Both databases are dropped and the server is stopped.
