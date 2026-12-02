---
quick: 261202-ral
status: complete
completed: 2026-12-02
branch: remove-all-261202
plan_head_before: d57d882c
commits: 7
---

# Quick 261202-ral: a small Remove all in the Followers head

Owner 2026-12-02: "can you place remove all followers somewhere else and keep it small".

## Built

- Your own Followers page: Remove all left the row under the card. It is a small
  outlined button at the end of the head, after the search, in one row with it
  (`.people-page__tools`, outside the `role="search"` landmark). User-minus glyph and
  "Remove all" in the critical red; `aria-label="Remove all followers"`.
- Phone 44px (beside the 44px search); laptop 32px with a clear `::after` layer
  above and below to 44px. Focus ring; forced colours ButtonText border and glyph.
- Same id, same ask-first box and focus return. Superseded by the review fixes: the
  JS now holds the button's place while loading or searching. Show more stays under the card.
- Laptop: the search and the button wrap as one piece (first round: seen at 960px;
  superseded, see the review fixes: now one line from about 925px). Phone 320px: the button wraps under the
  search at the row end (the search would clip its placeholder otherwise); 375px
  and up keep one row.
- Settings window (`#people-list-remove-all`): unreachable. Settings opens that
  window only for Muted and Blocked people; nothing else mounts it. Left as is.

## Tests and docs

- people_list_page_contract_test.go: new TestPeopleListPageRemoveAllInHead (failed
  first), guard and laptop search pins amended.
- layout_rules_contract_test.go: `.people-page__remove-all` in the 44px list.
- f3c_forced_colours_contract_test.go: `.app-icon--user-minus` listed under `.app-icon`.
- 09-UI-SPEC.md lines 306 and 539 amended.

## Checked

iPhone 17 Pro simulator Safari at 402px (one row) and 320px dark (wraps, at end);
1280, 1100 and 960px in an iframe in the same Safari (Mac Safari remote automation
is off). Ask-first box opens with focus on its question; Cancel closes it.

## Gate (first round, superseded below)

go build and go vet clean. node --test web/*.mjs: 2176 pass, 0 fail. go test ./web/
under env -i: ok, 800 pass, 0 fail. go test ./... -p 1 -count=1 on fresh p9_ral_gate
under env -i, TZ=UTC: 22 packages ok, 7486 pass, 0 fail, 3 skip (live network
tests). p9_ral_view and p9_ral_gate dropped; server on 9211 and safaridriver 8811
stopped.

## Commits

- 39fed7b4 plan
- 39e4c93d tests first
- 423eb5a8 the small Remove all
- c1b2c19b UI-SPEC
- b9f5f086 review: tests first, Remove all keeps its place
- 68b96cd7 review: the fix
- ec91cebd review: docs

## Review fixes (2026-12-02)

| Finding | Done |
|---|---|
| Search moved when Remove all showed or hid (major, medium) | Fixed. Remove all is held (`.is-held`, visibility hidden, out of tab order and the accessibility tree) while the list loads, on an error, on No one matches and while a search is typed. `hidden` only means no followers. The server draws it held when the follower count is above 0. |
| Laptop head wraps just above 900px (minor) | Partly. Search starts at 170px (was 240). Seed name: one line from about 925px (was 995); long name: from about 1100px (was 1180). Target not met: one line at 900px with the seed name needs a 130 to 145px start, which clips the "Search this list" placeholder (it needs 169px). 150px gives one line from about 905px with a clipped placeholder near that width. Either way a wrap no longer jumps, because the slot is held. Orchestrator's call. |
| Stale docs (low) | 09-VERIFICATION item 9 amended; CSS head comment says the search row wraps as one piece; UI-SPEC 306 notes the held place. |

Live WebKit and Chromium on 9215, search input x, y and width on first paint, list, typing, result, No one matches and clear:
1440 x969 w320, 1000 x604 w245, 960 x604 w205, 900 x429 y159 w320, 390 x16 w231, 320 x16 w288. No change in any state; head and card y stay put.

Known trade-offs: at 320px the held button keeps an empty spot under the search while searching. After Remove all the button goes and the search moves once (on purpose). If the server count is above 0 but the list comes back empty, the button drops once on load.

Live flow: Cancel returns focus to Remove all; Remove all empties the list, count 0, button hidden, still hidden after reload. Tab from the search skips a held button.

Gate: go build and vet clean. node --test web/*.mjs: 2178 pass, 0 fail. go test ./... -p 1 -count=1 -v on fresh p9_ral_fix_gate, env -i, TZ=UTC: 22 packages ok, 7486 pass, 0 fail, 3 skip (live network and fixture). p9_ral_fix_view and p9_ral_fix_gate dropped; server on 9215 stopped.
