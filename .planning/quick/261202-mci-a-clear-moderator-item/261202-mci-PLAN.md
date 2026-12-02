---
quick: 261202-mci
title: A clear moderator item, what was said, why it is here, what it is on
base: 35a0c4c8
---

# Quick 261202-mci

Owner, 2026-12-02, on a Flagged comments item: "i really cant tell what the complaint is and why is it reported and what was that comment"

The comment was not flagged by people. The built in word check called it near the line (needs_review), and the item only showed a grey "Near the line" tag.

## Task 1: the comment list sends what the check found and the count per reason

- comment_moderation.sql CommentModerationQueue adds three columns at the end: c.scores, c.model, and flag_counts (a jsonb object of reason to open flag count, the ReviewQueue shape).
- The service sends scores and model only for a comment the check called near the line (not pending, needs_review), as for a report. FlagCounts holds the reasons in the FlagReasons order with their labels and counts.
- The moderator only answer GET /api/moderation/comments gains scores and model (omitempty) and flag_counts ([{reason, label, count}], never null). Moderator auth stays. The stored result holds categories (for example profanity), never the matched words, so the screen names the category (Swearing).
- Swagger: the moderator comment routes carry no swag directives on purpose (swagger_test pins them absent), so the spec is unchanged; docs/MODERATION.md names the new fields.
- Tests first: an e2e test of the answer (a near the line comment with scores and model, a flagged one with two flags on one reason), sqlc diff clean.

## Task 2: the item in three labelled parts

moderate.js item builders and moderate.css only (the parallel quick 261201-mmp changes list heads and rows).

- A comment item reads, each part a labelled group under a small h3:
  1. Comment: the words as a quote (left bar, normal weight), then "by {username} · {time}" with the Hidden until checked chip on a held comment; the Flagged by names line stays under it (owner, w3y).
  2. Why it's here: one line per reason. "Word check: Swearing" (the found categories; "Word check: may be rude" when none is known), "Flagged by N people" then each reason with its count and the notes people wrote, quoted, "Word check did not finish".
  3. On the report: the report words in a quieter style, "Flood · Medium", the removed or hidden line, and View on the map under them.
  Then Keep comment and Remove comment, unchanged.
- A report item keeps its words, its map button and who, and its evidence becomes the same Why it's here part in place of the bare Near the line tag and the reason chips (counts and notes kept). Another model keeps its numbers and Show all scores. Asks, removed, history and the cards keep their own facts.
- No names in Why it's here (kcd rule). The quote bar is a border, so forced colours keep it.
- Tests first: node tests for each reason kind's words and the three parts; the old kcd, vb9, lqw and Go contract pins amended with a note line.

## Gate

go build, go vet, sqlc diff, node --test web/*.mjs, go test ./web/ under env -i, and the full go test ./... -p 1 -count=1 on a fresh p9_mci_gate database under env -i with TZ=UTC.
