---
quick: 261202-shs
type: quick
autonomous: true
files_modified:
  - web/static/css/person.css
  - web/static/js/person.js
  - web/person_more_sheet_test.mjs
  - web/person_band_contract_test.go
  - web/labels_contract_test.go
---

# Quick 261202-shs: a smooth phone sheet

Owner 2026-12-02, iPhone, someone's profile, the ellipsis menu as a bottom sheet: "the
sheet looks off, can you make the placement more smooth but it works well".

What is off: the sheet stops above the bottom bar; the first item shows a thick ring cut by
the screen edge after a tap; it looks abrupt (square rows, a strip above Mute, no handle,
Cancel is just a row).

Under 900px only. The laptop popover does not change. The Your rating control (quick
261202-nyr, built in parallel) is not touched.

## Tasks

1. Tests first (fail first).
   - `web/person_more_sheet_test.mjs`: a tap open puts focus on the sheet (tabindex -1),
     not on Mute; a keyboard open (ArrowDown, or Enter with click detail 0) still puts
     focus on Mute; open removes `data-sheet-away` after the start frame; close sets
     `aria-expanded` false and `data-sheet-away` at once and puts the menu home when the
     slide ends; reduced motion closes at once; a second open during the slide finishes it
     first. The fake timers flush the slide; the old close checks wait for it.
   - `web/person_band_contract_test.go`: the sheet `bottom` is `0`, the bottom padding adds
     `env(safe-area-inset-bottom)`, the sheet and dim z-index are above the phone bottom bar
     (`body > .app-bar` in phone.css), 16px top corners, a transform transition, the away
     state, a reduced motion block with `transition: none`, the handle, rounded rows,
     Cancel as an outlined button, no outline on the focused sheet.
2. CSS (`person.css`): bottom 0 with safe area padding, 16px corners, side padding, a 40 by
   4px handle (`::before`, decorative), 56px rounded rows with a press highlight, Cancel an
   outlined centred button after a gap, slide up 240ms ease out and dim fade, reduced
   motion shows at once, forced colours edges. Comment "Amended 2026-12-02 (owner, quick
   261202-shs)".
3. JS (`person.js`): open marks the sheet and dim away, forces a frame, then removes it;
   close marks away and hides after the slide (at once under reduced motion); a tap open
   focuses the sheet, a keyboard open focuses the first item; items do nothing during the
   slide down.
4. Check in Playwright WebKit at 390x844, touch, opening with a tap. Gate as given.
