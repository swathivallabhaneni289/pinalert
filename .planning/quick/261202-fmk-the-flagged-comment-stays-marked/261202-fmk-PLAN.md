---
quick_id: 261202-fmk
slug: the-flagged-comment-stays-marked
date: 2026-12-02
type: quick
must_haves:
  truths:
    - "A live comment a moderator's link names (?report=R&list=comments&comment=C&thread=T) stays marked until the report closes or another report opens: no 2 second fade, a poll keeps it, a list rebuilt after an error marks it again."
    - "The mark is a caution tint (--color-severity-medium-bg), a 3px bar down the row's left side (--color-tone-caution, a real border so forced colours keep it as Highlight), and a small text tag Flagged beside the author name, read by screen readers. Never the red alarm tokens."
    - "Only that comment's own row carries the mark; a root's replies stay unmarked. Only the link path (reveal) sets it: an ordinary open, a post or a reply never adds it."
    - "Review fix: the lasting mark and the Flagged tag need a moderator's page (data-read-only) and a yes from the moderator only list /api/moderation/comments for this comment of this report. Otherwise the brief soft fill and no tag; a reader sends no moderator request."
    - "The comment is scrolled to the middle of the visible band of the comments column (laptop) or sheet (phone), between the pinned head row and the pinned box; a taller comment starts under the head row. Smooth, or at once with reduced motion. A reply's thread opens first."
    - "Focus is as today: nothing moves focus to the comment."
    - "A removed, deleted or hidden comment keeps today's brief soft fill with no tag; a missing comment keeps today's behaviour (the named thread opens, nothing marked)."
  artifacts:
    - path: web/static/js/comments.js
      provides: "lasting mark comment--flagged with the Flagged tag, kept across polls and rebuilds, centred reveal"
    - path: web/static/css/comments.css
      provides: "tint, bar, tag, forced colours rules (Amended 2026-12-02, owner, quick 261202-fmk)"
    - path: web/comments_test.mjs
      provides: "fmk tests, written first"
---

# Quick 261202-fmk: the flagged comment stays marked

Owner 2026-12-02: "i think you know it should be more signficant of what comment is flagged".

## Task 1: tests first (RED)

In web/comments_test.mjs, amended vb9 tests and new fmk tests:
- the mark stays after 60 s; close() takes off the class and the tag
- exactly one Flagged tag, in that comment's head, words "Flagged"
- no tag or mark without reveal, after a post or a reply
- a placeholder keeps the 2 s soft fill and gets no tag; a missing comment is unchanged
- a poll keeps the mark; a rebuilt list marks it again
- the scroll centres the comment in the band, a tall one starts under the head row
- CSS pins: tint and bar tokens, no red tokens, forced colours Highlight bar, every rule on the row or the tag

## Task 2: build (GREEN)

comments.js: applyReveal splits live comments (lasting comment--flagged, tag added to the head) from placeholders (today's comment--linked timer). Store the id, mark again after render. revealLinked centres. comments.css: tint, bar, tag, forced colours.

## Task 3: gate and live check

go build, go vet, node --test web/*.mjs, go test ./web/, full go test on fresh p9_fmk_gate under env -i. Live check on port 9163 with a p9_fmk_live database in Mac Safari and the iPhone simulator, light, dark, forced colours, reduced motion. Stop the server, drop the databases.

## Task 4: review fix, the mark needs a moderator and an open item

Finding: any reader could put "Flagged" on any comment with a crafted link, and a cleared comment still showed it. Fix in comments.js: a live linked comment gets the brief fill at once; only on a view only (moderator) page is one GET sent to /api/moderation/comments (moderators only, others get 404); a yes for this comment id and report upgrades to the lasting mark. Stale answers (close, another link) are dropped. Tests first: reader sends nothing and gets no mark, cleared or refused or failed gives the brief fill only, confirmed marks, races.
