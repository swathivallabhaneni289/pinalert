---
quick_id: 261202-fmk
status: complete
date: 2026-12-02
plan_head_before: 35a0c4c8
commits: 7
plan_head_after: 91d9ef2a
---

# Quick 261202-fmk: the flagged comment stays marked

Owner: "i think you know it should be more signficant of what comment is flagged".

## Commits (branch flag-mark-261202)

- e531eb22 plan
- cc0b6b3f tests first (9 failing before the build)
- ae95f99d the build

## What changed

- comments.js: a live comment a moderator's link names gets comment--flagged and a text tag "Flagged" after the author name. The mark stays until the comments close (the report closes or another one opens). Polls keep it. A list drawn again (after a Block) marks it again. A new link moves it. Removed, deleted or hidden comments keep the old 2 second soft fill and get no tag. A missing comment works as before. The scroll now centres the row between the pinned head row and the box. A row taller than that space starts under the head row. Reduced motion jumps instead of sliding. Only reveal() sets the mark.
- comments.css: the row gets the caution tint (--color-severity-medium-bg), a 3px left border (--color-tone-caution) and negative margins so the words do not move. Small text turns to the text colour. The tag is framed in the caution colour on the page background. In forced colours the bar is Highlight and the tag frame is CanvasText. No red tokens.
- Focus: unchanged. The laptop keeps the report panel. The phone sheet keeps its heading. Nothing focused the comment before.

## Tests

- web/comments_test.mjs: 3 vb9 tests amended (lasting mark, centred scroll 595), plus 8 fmk tests: the mark lasts through time and polls, the tag is in the reply's own head, close and a new link, no mark without a link or after a post or reply, a removed comment keeps the brief fill, the mark comes back after a block, centring and the tall case, and CSS pins.

## Gate

- go build, go vet: ok
- node --test web/*.mjs: 2130 pass, 0 fail
- go test ./web/ under env -i: ok
- go test ./... -p 1 -count=1 on fresh p9_fmk_gate under env -i: 22 packages ok, 7466 pass (2782 top level), 0 fail, 3 skips (live only tests). The database was dropped.

## Live check (port 9163, p9_fmk_live, both stopped and dropped)

- WebKit laptop light and dark, phone light and dark with reduced motion, root and reply links: one Flagged tag, tint and bar as specified, row centred (0 to 1px off), no sideways scroll. Still marked at 4.5 s.
- Chromium forced colours, laptop and phone: the bar and tag frame show in system colours.
- A link with no comment: nothing marked.
- iPhone 17 Pro simulator Safari, reply link: thread open, row centred (smooth scroll not cancelled), mark shown.

## Deviations

- None in scope. The plan ledger was moved out of the .git folder to the scratchpad.

## Left for the owner

- A look at the mark in light and dark on a phone and laptop.

## Review fix: Flagged only for a moderator and an open item

Finding: a crafted link put "Flagged" on any comment for any reader, and a cleared comment kept it.

Commits: 3f564428 plan, 91d9ef2a plan truth, 6e2136a1 tests first (12 failing before the fix), c8712c5a the fix.

- comments.js: a live linked comment gets today's brief soft fill at once. Only on a moderator's page (data-read-only, set for a listed moderator) is one GET sent to /api/moderation/comments (moderators only; anyone else gets 404). If that list still holds this comment of this report, the fill turns into the lasting mark and the Flagged tag. A reader asks nothing. A cleared comment, a 404, a failure or a bad answer keeps the fill only. Close or another link drops a late answer. Polls never ask again.
- "Open" means the moderator's open Comments list: an open flag, a borderline word check or a held check not finished. These are the comments a moderator link comes from. A comment beyond that list's limit gets the fill only.
- Tests: 6 new fmk fix tests (reader, cleared, other report, 404 or failure or junk, confirmed now or after 2 s, late answers). The tests that expect the mark now run as a moderator with a yes.

Gate: node --test web/*.mjs 2136 pass, 0 fail. go build, go vet ok. go test ./... -p 1 -count=1 on fresh p9_fmk_fix_gate under env -i: 22 packages ok, 7466 pass (2782 top level), 0 fail, 3 skips. Dropped.

Live (port 9167, p9_fmk_fix_live, stopped and dropped): WebKit laptop light, WebKit phone dark, Chromium forced colours. Reader with a link to a flagged or an unflagged comment: brief fill, no tag, no moderator request. Moderator, flagged comment: one tag "Flagged", 3px bar. Moderator, unflagged comment: fill only. Moderator after the flag was cleared: fill only.
