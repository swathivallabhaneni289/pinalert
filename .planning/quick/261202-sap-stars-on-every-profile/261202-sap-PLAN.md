# Quick 261202-sap: the Stars cell on every profile

Owner decision 2026-12-02, profile page /u/{username}: "the star line should be under
all profiles", "i think it show their rating also on their profile".

## Build
1. `#person-stars` is drawn on every profile (yours and others, laptop and phone).
   With a shown value it is as today (icon, number, count or Stars).
2. No shown value: the same cell, class `person-stars--none`, an outlined star
   (`star.svg`) in `--color-text-muted`, the number span hidden and empty, the word
   "No ratings". Group name "No ratings yet." Not a link, not tappable.
3. A New reporter's profile tag sentence is empty (service), so "Not rated yet." is
   never drawn beside the cell. JSON `tag_sentence` reads "" for them; no field added,
   the stars fields keep their values. Other tag sentences unchanged.
4. person.js `drawStars` toggles the two states (never removes the cell), and sets the
   label "No ratings yet." on the empty state. Same for refresh() and the catch-up.
5. Unchanged: MayRate, Your rating, the display math, the tags, trust lines, the
   Followers and Following pages.

## Tests first
- Service: a New reporter with no ratings has an empty TagSentence.
- Contract: template draws the cell unconditionally, with the none state.
- Node: a rating saved then removed switches value to No ratings and back, cell kept,
  label follows; catch-up path the same.
- e2e: a page with no ratings holds the cell with No ratings and no "Not rated yet.".

## Docs
09-CONTEXT D-02, 09-UI-SPEC 1c, docs/TRUST-MODEL.md, the template and service
comments: "Amended 2026-12-02 (owner, quick 261202-sap)".

## Gate
go build, go vet, node --test web/*.mjs, go test ./web/, full go test ./... -p 1 on a
fresh p9_sap_gate, all under env -i TZ=UTC. Port 9191 for the look check.
