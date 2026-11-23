---
quick_id: 261120-b4k
slug: the-author-s-report-box-is-a-window-with
date: 2026-11-20
status: complete
commits: [88e2a862]
---

# Quick 261120-b4k: the author's report box looks like the Settings windows, bigger, with an X

Owner on the Phase 4 flag check (2026-11-20): "maybe we should make the box bigger and instead of
close maybe we should have a symbol".

## What changed

- `web/templates/review_ask_box.html.tmpl`: still the native `<dialog id="review-ask-box"
  class="logout-confirm review-ask">` opened with `showModal()`. Inside it now has the window head
  (`app-window__head`): the title (`app-window__title`, Under review or Removed) on the left and the
  X on the right (`button.app-window__close`, `aria-label="Close"`, the `app-icon--x` span, the
  same markup as the Settings windows), then the window body (`app-window__body review-ask__body`)
  with the report block, the state line or Why, the note, the error line and the action row
  (`app-window__actions review-ask__actions`) holding only Ask for review. The Close button is
  gone. The X keeps the id `review-ask-close`, so updates.js closes the box and returns focus
  exactly as Close did.
- `web/static/css/updates.css`: `.logout-confirm.review-ask` fills the screen on the phone (inset 0,
  100% by 100%, no border or radius) and on the laptop (900px and up) is centred,
  `min(480px, 92%)` wide, `fit-content` tall up to 92%, 12px radius, `--shadow-window`. Display
  flex is set only on `[open]`, so a shut box stays hidden. The body scrolls (`min-height: 0`,
  `overflow-y: auto`) so the head and the X stay in view. The parts are spaced by the body's gap
  (16px) with their margins set to 0; the action row hides when Ask for review is hidden. The
  quick 261118-uoe stack rules and the title gap rule are gone. Forced colours draws an edge.
  The page lock and the backdrop still come from auth.css `.logout-confirm`.
- `web/templates/alerts.html.tmpl`, `web/templates/profile.html.tmpl`: load window.css (before
  updates.css and phone.css), as index, settings and person already did. All five pages that
  include the box now load it.
- `web/static/js/updates.js`: comments only (Close becomes the X). No logic change.
- Tests, with dated notes: `web/review_ask_buttons_contract_test.go` rewritten as
  `TestReviewAskBoxIsAWindow` (the head holds the title then the X, no Close button, two buttons
  only, the phone and laptop sizes, the shut box sets no display, the shared Log out box rules in
  auth.css unchanged, window.css on all five pages); `web/review_ask_contract_test.go` pins
  amended; `web/updates_test.mjs` fixture makes `review-ask-close` the X named Close, and a new
  case opens Under review from an Updates screen row, closes it with the X and with Escape and
  checks focus goes back to the row.

## Tests

- `node --test web/*.mjs`: 1747 pass, 0 fail.
- `go build ./...` and `go vet ./...`: clean.
- `go test ./... -p 1 -count=1 -v` under `env -i` on the scratch database p9_b4k (dropped after):
  2545 top level tests pass, 0 fail, 22 packages ok. 3 skips, all the live network ones
  (TestGeocodeLive, TestOfficialLive, TestScreeningFixture).

## Live look

Own server on port 8785, scratch database p9_b4k_live (seeded made up people, dropped after),
ENV=development, log mailer, MODERATOR_EMAILS=rater.six@example.com. ravi.k posted a short report
(18) and one at the 1000 character cap with a long unbroken word (17); voter.a, voter.b and
rater.one flagged both from three places about 400 m apart; rater.six then removed both. Playwright
WebKit at 390x844 (touch) and 1280x800, light and dark, from the bell and from the Updates screen.

- Phone: the box is 390 by 844 at 0,0 (full screen). Laptop: 480 wide at x 400, 12px radius,
  shadow; short Under review 258 tall, short Removed 448 tall, long one capped at 736 (92%).
- The X is 44 by 44, named Close, no words, in view in every case, also after the body scrolls to
  its end (long Removed body scrolls 140px on the phone, 192px on the laptop). No Close button.
- Title 24px, the head's 1px bottom border, the same X position (16px from the edge on the phone,
  24px on the laptop) as the Settings Muted reports window measured on the same build.
- Focus opens on the title with no ring on it or on the X. The X closes the box and focus goes to
  the bell (bell row) or back to the Updates row; Escape does the same.
- Nothing scrolls sideways. The page behind is locked: html overflow is hidden while the box is
  open and back to visible after, at every size. On the laptop a mouse wheel over the box left
  the page's scroll position unchanged; on the phone only the overflow lock was measured.
- Not checked: a real iPhone in Safari (the task forbade the simulator). That is left for the
  owner's look; Playwright WebKit has passed layouts before that iPhone Safari showed broken.
- Removed: Why: False, the note, Ask for review full width on the phone (358 of 358) and its own
  width on the laptop (158). Ask for review with a note shows Asked., focus moves to it, the
  action row hides, only the X is left.
- The shut box shows nothing on /, /profile, /profile?part=updates, /settings, /alerts and
  /u/ravi.k, and window.css is loaded on each.

Screenshots (scratchpad only, never in the repo), in
`/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/2574caf2-6d41-4dbd-95b5-bd3c870af095/scratchpad/b4k/shots/`:
`review-{long,short}-{bell,bell-end,updates}-{phone,laptop}-{light,dark}.png`,
`removed-{long,short}-{bell,bell-end,updates}-{phone,laptop}-{light,dark}.png`,
`asked-long-phone-light.png`, and the Settings window beside them
`settings-muted-{phone,laptop}-{light,dark}.png`.

## Deviations

- Implementation note, not a change of plan: window.css's laptop panel uses `height: auto`, which
  on a dialog with inset 0 stretched a short box to the full 92% on the first live run. The box
  uses `height: fit-content` (what the browser's own dialog uses), fixed before the commit.
- The box keeps the `logout-confirm` class (not a new dialog class) so the page lock
  (`html:has(.logout-confirm[open])`) and the backdrop of auth.css still hold it; updates.css
  cannot carry the backdrop colour itself (its house rules forbid `rgb(`). So the laptop backdrop
  stays the Log out box's 55% dim, where the Settings windows use 45%.
- Noted, not changed: in WebKit a plain Tab from the title lands on the dialog itself (Safari's
  plain Tab skips buttons); Option+Tab reaches the X with the 2px global ring. The unchanged Log
  out box does the same on this build, so it is existing behaviour, out of scope.
