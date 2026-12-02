---
quick: 261201-mbu
title: View on the map up, and report Back to the moderator list
base: 4a0c51c0
---

# Quick 261201-mbu

Owner, 2026-12-01: "so maybe can we move that view on the map to somewhere up? and when we click the back option it should move us back to the list"

## Task 1: the map button under the item's words

- moderate.js, item view only. The View on the map button (See the ended report for an ended report) goes inside the lead group, right under the item's words and before Posted by. This applies to report items (buildRow, including a History report item), Flagged comments items (buildCommentRow) and History comment items (buildHistoryCommentRow).
- appendCommentReport draws only the On the report block, with no button.
- The gap is the lead's own 12px. The existing align-self rules keep the button full width on the phone and at least 240px on the laptop.
- Tests first: the kcd order and lead pins in moderate_views_test.mjs and moderate_history_test.mjs, and the Go order contracts (kcd, p426, history).

## Task 2: report Back goes to the moderator list

- mod-back.js adds href (the Back to list address) to the frozen window.PinalertModBack.
- map.js gets one rule for both sizes, read when Back is pressed. Back means the close anchor where it is Back: the phone report page's top row, or the laptop panel's Back to the list. Pressing it by a real click, tap or Enter (a trusted click; a click made by script, like trust.js Escape, is left alone) does window.location.assign to the Back to list address when all of these hold:
  - PinalertModBack.href is a plain path with ?part=<word>;
  - the report shows in the phone page or the laptop panel;
  - the open card is a crowd report (not a Hazard card).
- The rule is page-wide, like the top bar button that stays for the page's life.
- Unchanged: the laptop bubble's X, Escape, the browser back, the not available Back, and every page without the list word.
- My activity Ended: a link there highlights a row and opens no report view, so it has no report Back. Nothing changes there; its top bar Back to list already shows.
- Tests first: mod_back_test.mjs asserts href. A new web/mod_back_report_test.mjs cuts the rule out of map.js and checks the cases with the word and without it: phone, panel, bubble, Hazard card, bad href, and a click made by script. Space on Back is not part of this build: the panel and phone page sit outside the map container, where the Space handler listens (pre-existing).

## Gate

go build, go vet, node --test web/*.mjs, go test ./web/, and the full go test ./... -p 1 on a fresh p9_mbu_gate database under env -i with TZ=UTC.
