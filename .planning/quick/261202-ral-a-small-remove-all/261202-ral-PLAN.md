# Quick 261202-ral: a small Remove all in the head

Owner 2026-12-02, your own Followers page: "can you place remove all followers
somewhere else and keep it small".

Today `#people-page-remove-all` is a full size `.btn` "Remove all followers" in
`.people-page__actions` under the card, beside Show more.

## Build

1. people_list_page.html.tmpl: the head gets one row wrapper,
   `.people-page__tools`, holding the search (still `role="search"`) and,
   after it, the button. The button keeps its id and its guard (your own
   Followers page). Show more stays under the list. Comment gets
   "Amended 2026-12-02 (owner, quick 261202-ral)".
2. The button: `.people-page__remove-all`, outlined like `#person-more`, red
   text and the user-minus glyph, the word "Remove all",
   `aria-label="Remove all followers"`. 44px on the phone (the search row is
   44px), 32px on the laptop with a clear layer above and below for a 44px
   target. Focus ring; forced colours ButtonText.
3. CSS: the laptop flex and `margin-left: auto` move from the search to the
   wrapper. On the phone the wrapper is one row (search, then the button); it
   wraps only when the search would get under 176px (320px phones), the
   button then at the row end.
4. people-list-page.js: unchanged (same id, same show rules, same ask-first
   box).
5. The Settings window version (`#people-list-remove-all`): unreachable.
   Settings opens that window only for Muted and Blocked people, and no other
   page mounts it. Left as is.

## Tests first

- web/people_list_page_contract_test.go: the button sits in the head after the
  search, outside `role="search"` and outside `.people-page__actions`, is not
  a `.btn`, has the name; CSS pins for size, red, the layer, forced colours.
- web/layout_rules_contract_test.go: `.people-page__remove-all` joins the 44px
  list; the comment saying it is a `.btn` is amended.

## Docs

09-UI-SPEC.md lines 306 and 539: Amended 2026-12-02 (owner, quick 261202-ral).

## Gate

go build ./... ; go vet ./... ; node --test web/*.mjs ; go test ./web/
-count=1 under env -i ; go test ./... -p 1 -count=1 on a fresh p9_ral_gate
under env -i, TZ=UTC.
