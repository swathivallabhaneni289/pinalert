---
quick: 261201-mbu
status: complete
plan_head_before: 4a0c51c0
commits: 4
plan_head_after: b3f16f98
---

# Quick 261201-mbu Summary

The map button now sits under the item's words, and the report Back on a page opened from a moderator link goes back to that list.

## Commits

- 1e858f86 plan
- aad60484 the View on the map button sits right under the item's words
- c06c3a62 the report Back goes back to the moderator list
- b3f16f98 review fix: Escape on a report still closes it (clicks made by script are ignored); the Space claim dropped

## What changed

1. moderate.js: a new appendMapButton puts View on the map (or See the ended report) in the lead group, under the words and before Posted by. It covers report items, History report items, Flagged comments items and History comment items. appendCommentReport keeps the On the report words but has no button. The gap is the lead's own 12px. The CSS rules (full width on the phone, at least 240px on the laptop, 44px tall) are unchanged; only a CSS comment was updated.
2. mod-back.js: window.PinalertModBack now also carries href, the Back to list address.
3. map.js: a new section, Back to the moderator list. A capture click listener on the document sends the open report's Back to that address. This applies to the phone report page's top row Back and the laptop panel's Back to the list. It runs before Leaflet's own close, so the report is not closed first. It ignores clicks made by script (isTrusted false), so trust.js Escape, which presses the same anchor, still closes. Space on Back is not part of this build (onMapKeydown unchanged). The address is checked again against a plain path plus ?part=<lower case word>. The rule applies across the whole page, like the top bar button.

## Unchanged

- The laptop bubble's X.
- A Hazard card.
- Escape and the browser back.
- The not available Back.
- Any page without the list word.

My activity Ended has no report Back (a link there only highlights a row), so nothing changed there.

## Deviations

- No commit ledger was written: writing to .git was refused, so the base is recorded by hand as 4a0c51c0.
- I amended the plan commit's subject to use the fix(quick-261201-mbu) form.
- Review fix round: Escape had gone to the list, because trust.js closes by pressing the same anchor; onModListBack now returns early on isTrusted false. Space on Back was never reachable in the panel or phone page (the Space handler listens on the map container only), so the Space branch was removed and the claim dropped; Space stays as before for everyone.
- Live check after the fix (WebKit, scratch copy on 9127, laptop and phone): a moderator's Escape on Back closes the report and stays on the page; Enter, click and tap on Back go to /moderate?part=comments; a reader's Escape and Back close as before.
- Left for the owner: on the laptop a flagged report item opens in the map bubble, whose X only closes; on the phone a comment item opens the comments sheet over the report, so Back to the list takes two taps.

## Tests

- web/mod_back_report_test.mjs (new, 9 tests): the panel and phone Back go to the list and Leaflet's close never runs. The cases that close as before are no word, a bad address, the bubble, a Hazard card and no open report. Clicks elsewhere are left alone, and the source wiring is pinned (capture listener, onMapKeydown unchanged). A click made by script closes as before.
- web/mod_back_test.mjs asserts href.
- Gate after the fix: node --test web/*.mjs 2122 pass, 0 fail; go test ./... on a fresh p9_mbu_fix_gate, 22 packages ok, 7466 pass (2782 top level), 0 fail, 3 skips (live only tests).
- The order pins were updated in moderate_views_test.mjs, moderate_history_test.mjs, moderate_contract_test.go, moderate_kcd_contract_test.go and moderate_history_contract_test.go. They failed before the code change.

## Self-Check: PASSED
