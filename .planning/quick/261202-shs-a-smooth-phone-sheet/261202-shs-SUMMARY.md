---
quick: 261202-shs
status: complete
commits: 6
plan_head_after: 8dbf60b9
plan_head_before: 9cfe67f3
---

# Quick 261202-shs: a smooth phone sheet Summary

The profile's phone More sheet now reaches the bottom edge of the screen over the bottom
bar, slides up and down in 240ms while the dim fades, and opens by tap with no ring on
Mute.

## Commits

- cb109dbb plan
- 51ec6ae5 failing pins (node sheet tests, person.css contract pins)
- edfb1e2b the build (person.css, person.js, one radius exemption)
- 1eb208d9 the 1px top edge kept (shows in dark), comment heads
- 89b27344 review fix: failing pins (no ring after a tap close, inert slide, touchstart)
- 8dbf60b9 review fix: focusVisible false after taps, inert slide down, touchstart, plan file list

## What changed (under 900px only)

- Placement: `bottom: 0`, padding adds `env(safe-area-inset-bottom)`, z-index 1071 and dim
  1070 over the bottom bar's 1010 (pinned by reading phone.css).
- Motion: `data-sheet-away` marks the start and end frames; transform 240ms
  `cubic-bezier(0.2, 0.8, 0.2, 1)`, dim fades on its colour (D-07 forbids opacity). Close
  hides and puts the menu home after 260ms; at once with reduced motion. Items do nothing
  while it slides down.
- Look: 16px top corners, 40 by 4px grey handle (`::before`, empty, never read), 12px side
  padding, 1px top edge line, 56px rows with 12px radius and a press fill, Cancel an outlined centred button
  after an 8px gap. Forced colours: handle CanvasText, Cancel ButtonText.
- Focus: a tap (click detail above 0) focuses the sheet (tabindex -1, no outline); Enter,
  Space or ArrowDown on More focuses Mute, whose ring sits inside the rounded row.
- Laptop popover unchanged (no tabindex, no handle, no transform). The Your rating code is
  untouched.

## Deviations

- `web/labels_contract_test.go`: the handle is exempted from the no fully rounded control
  rule for exactly its head, as the Nearby sheet's grabber already is.
- The dim fades on `background-color`, not `opacity`, because of TestNoOpacityText.

## Checks

- Playwright WebKit 390x844, touch, tap open, light and dark: sheet bottom 844 of 844, the
  point 8px above the bottom edge hits the sheet, mid slide translateY about 55px, focus on
  the sheet, Mute not :focus-visible; tap on the dim slides it down, then home; scroll
  position kept (120 before and after); keyboard open rings Mute inside the row (left 12).
  Reduced motion: transition 0s, Cancel closes at once. 1280 wide: popover as before.
- Gate: go build and vet clean; node --test web/*.mjs 2185 of 2185; go test ./web/ ok;
  go test ./... -p 1 -count=1 on fresh p9_shs_gate at 1eb208d9: 2802 PASS, 0 FAIL, 3 SKIP (the live
  network checks), 22 packages ok.

## Review fixes

- Major: after a tap close More showed a ring on iPhone (WebKit tap emulation). On the phone
  a tap open focuses the sheet with `{ focusVisible: false }`; a tapped Cancel, dim tap,
  tapped Mute (success and failure) and a tapped confirm box Cancel or Go put focus on More
  the same way. Escape, Tab, Enter and ArrowDown keep the plain focus and ring. The laptop
  popover keeps plain focus. The confirm box path was included: cheap, same cause.
- Nit: the sheet is `inert` while it slides down; removed when the slide ends.
- Nit: a passive no-op `touchstart` listener on the menu, so iPhone paints `:active`.
- Info: PLAN.md lists `web/labels_contract_test.go`. The old look server and p9_shs_look
  were already gone.
- WebKit emulation (390x844, detail 1 clicks): More not `:focus-visible`, outline none after
  tapped Cancel, dim, Mute and box Cancel; the sheet inert mid slide, not after; keyboard
  ArrowDown rings Mute, Escape and Enter on Cancel ring More; no console errors, light and dark.
- Gate at 8dbf60b9: node --test web/*.mjs 2197 of 2197; go test ./... -p 1 -count=1 on fresh
  p9_shs_fix_gate: 2802 PASS, 0 FAIL, 3 SKIP (live network and fixture), 22 packages ok.

## Self-Check: PASSED
