---
quick: 261202-mci
title: A clear moderator item, what was said, why it is here, what it is on
status: complete
base: 35a0c4c8
commits: 4
---

# Quick 261202-mci Summary

Owner, 2026-12-02: "i really cant tell what the complaint is and why is it reported and what was that comment"

The owner's comment was in Flagged comments only because the built in word check called it near the line (almost surely "crap", stored as the profanity category). The item showed a grey "Near the line" tag and nothing else.

## Commits

- 1e0cf83c plan
- 180bd6ad the comment list sends the check result and the count per reason
- c33a69c8 the moderator item says what was said, why it is here and what it is on
- db1a3496 a held comment says only that the check did not finish (JS, tests and comment notes)

## What changed

Server (moderator only, auth unchanged):
- CommentModerationQueue reads c.scores, c.model and flag_counts (three columns at the end of the SELECT, to keep the merge with 261201-mmp small).
- GET /api/moderation/comments gains `scores` and `model` (only for a settled near the line comment, the report rule; never for a held one) and `flag_counts` ([{reason, label, count}] in the dialog's order, never null).
- The stored check result holds categories, never the matched words, so the screen says "Word check: Swearing", not "crap".

Screen (moderate.js item builders, moderate.css):
- Comment item, three parts under small h3 labels: Comment (the words as a quote with a left bar, normal weight; "by voter.b · 59 min ago", the Hidden until checked chip on a held one, the Flagged by names under it), Why it's here, On the report (the report words quieter, "Flood · Medium", the removed or hidden line, View on the map under them). Keep comment and Remove comment unchanged.
- Why it's here, one plain line per reason: "Word check: Swearing" ("Word check: may be rude" when no category is known; "Text check: Hate 0.50" plus Show all scores for another model), "Flagged by 3 people" then each reason with its count and the notes, "Word check did not finish" (a report item adds Waiting N under it; a held comment shows that line only, no check line and no Waiting line, since the server sends it no result).
- Report items: the same Why it's here part replaces the Near the line tag and the reason chips (counts and notes kept). Asked to look again, Removed, History and the cards are unchanged.
- No name sits in Why it's here (the kcd rule); names stay in the who group.
- A comment whose report could not be read still gets On the report with "Flood report 3".

## Deviations

- Swagger: not changed. The moderator comment routes carry no swag directives on purpose and swagger_test pins them absent; docs/MODERATION.md names the new fields instead.
- commentMetaLine and the unused label names CHECK_RESULT_NAME, CHECK_STATUS_NAME and COMMENT_WHY_NAME were removed; the Comment label reuses COMMENT_WORD (the copy test wants each word once).
- .mod-part__label is a fifth label size part; the kcd type floor test and the stylesheet note say so.
- buildCommentRow was rewritten whole. A merge with 261201-mmp (places on rows) will most likely meet there first.
- Old pins amended with a note line, not deleted: kcd, vb9, w3y, lqw node tests; flag, moderate, kcd and names Go contracts; the allowed keys of TestModerateComments.

## Not in scope

- The comment card in the list still shows the server's reason word ("Near the line") as its third line.
- No live browser check was run; the owner's look at the item is still to do.

## Gate

- go build ./... and go vet ./...: clean. sqlc diff: clean. Swagger: swag init into scratch matches docs/ (docs.go, swagger.json, swagger.yaml unchanged).
- node --test web/*.mjs: 2127 of 2127 pass (after db1a3496).
- go test ./web/ -count=1 under env -i: ok (after db1a3496).
- Full go test ./... -p 1 -count=1 -v on a fresh p9_mci_gate under env -i with TZ=UTC, at c33a69c8: 22 packages ok, 2783 top level tests pass, 0 fail, 3 skip (TestGeocodeLive, TestOfficialLive, TestScreeningFixture, the opt in live checks); 7467 pass counting subtests. db1a3496 changes only web files, rerun with node and ./web above.
- Databases p9_mci_t1 and p9_mci_gate dropped. No server started.

## Review fix round (530d17f3)

- Reasons are drawn highest count first, ties in the order sent (the box's order). The API order is unchanged. A reason with no count (an older answer) keeps its place.
- A note in Why it's here is the quoted note alone. The reason caption from quick 261130-lqw is dropped, since the reasons are counted just above it. The Author's note caption on the Asks item is untouched.
- Tests: two new node tests (count order on a comment and a report, ties, an older answer; no caption on a comment or a report note); kcd, lqw and mci node pins and TestModerateShowsFlagNotesAsText amended with note lines.
- Gate: node --test web/*.mjs 2129 of 2129 pass. Full go test ./... -p 1 -count=1 -v on a fresh p9_mci_fix_gate under env -i with TZ=UTC: 22 packages ok, 2783 top level pass, 0 fail, 3 skip (the opt in live checks), 7467 pass counting subtests. p9_mci_fix_gate dropped. No server started.

## For the owner's viewing

- "Flagged by" shows twice on a flagged item: the names line under the by line, and "Flagged by N people" in Why it's here. The kcd rule keeps names out of Why it's here, so it was left.
- On a report item the facts line (for example "Traffic · Low · 17 min ago, Showing to everyone") sits right under Why it's here and can read as part of the reason. Moving it up under Posted by would match the comment item. Left as is.
- Follow up after quick 261201-mmp merges: the Flagged comments list card still shows the bare "Near the line"; give it "Word check: Swearing" or just "Word check".
