---
quick_id: 261127-kcd
slug: the-moderator-screen-is-readable-calm-an
date: 2026-11-27
type: quick
---

# The moderator screen is readable, calm and accessible

## Why

The owner on 2026-11-27, looking at the moderator screen on a test copy, phone and laptop:

- "can you make the complain in bold and that should be the first thing to be seen clearly and
  then who reported it and who flagged and i think we can display it better without using too
  much text and making it more detailed to look at everything"
- "all the text in the moderator page is like too small with no designing rules. i think we can
  design it better by making it more accessible"

The proposal the owner went on with, without objecting:
1. The item's own words (the report's description, or the comment's words) come first, in bold.
2. Then "Posted by <name>" and "Flagged by a, b and N more".
3. Then the flags, as small labels with counts (for example "False or a hoax 2", "Spam 1"), plus
   the notes people wrote.
4. Then category, severity, age and status, in one quiet line.
5. Then Keep and Remove. The sentence "Keep clears the flags; Remove hides it and tells the
   author." goes.

## Today (checked 2026-11-27 on this branch, HEAD a4e7b5c5)

- **The item view, top to bottom:**
  - "Report 7" with the severity chip, then a "Showing to everyone" chip;
  - "Flood · 41 min ago";
  - "Posted by ravi.k", then "Flagged by ...";
  - the report words at 16px regular;
  - "3 people flagged this." with a bullet list "Spam or gibberish: 2";
  - "What people wrote:" with the notes;
  - Keep report and Remove report;
  - the does sentence;
  - View on the main page.

  Eleven moderate.css rules set 14px (label) text: `grep -c 'font-size: var(--font-size-label)'`
  gives 11.
- **The code.** `buildRow`, `buildIdLine`, `buildFlags`, `buildFlagNotes`, `buildScores`,
  `buildUnfinished`, `buildAnswerParts`, `buildCommentRow` and `drawItem` are in
  web/static/js/moderate.js. The rows are the `.mod-row` rules of web/static/css/moderate.css.
- **The text check.** It is the word check `pinalert-wordlist-3` (`WordListModel` in
  internal/moderation/wordlist.go). The number goes up on every list edit. Its keys are hate,
  harassment, sexual and profanity, scored 1 or 0.5. The server already sends `model` on every row
  (`modRowJSON`, omitempty), but moderate.js never reads it. `SCORE_WORDS` has no profanity, so a
  card today says "profanity 0.50".
- **Comments.** The comment list sends `flag_reasons` as distinct labels with no count per reason,
  plus `held`, `needs_review` and `flags`. No server change is in scope, so comment labels carry
  words only.
- **Lengths.** A report runs to 1000 characters; 280 is the comment limit (`CommentMaxRunes`).

Note: the design judge's text reached this planner cut off, in the middle of the chip order ("3.
moderation p"). Everything up to that point is built as the judge wrote it. Each part after it is
rebuilt here from the code and from the fixed WHAT TO BUILD brief, and is marked "(rebuilt)":
- the rest of the chip order;
- the evidence of each part;
- the wording table;
- the test list.

The orchestrator can overrule any rebuilt item before the build starts.

## The design (fixed)

### Type scale

Only the main.css tokens are used:

| Token | Size | Line height |
|---|---|---|
| label | 14px | 1.4 |
| body | 16px | 1.5 |
| heading | 18px | 1.3 |
| display | 24px | 1.2 |

- Caption (12px) never appears on this screen.
- Weights are 400 and 600 only. "Bold" always means 600.

**The floor rule** (pinned by the new Go test): every font-size in moderate.css, in every block,
is body, heading or display. The only exceptions are these four exact label (14px) selectors:
- `.mod-row__meta`: the item facts line and the Ratings time line;
- `.mod-row__state:not([hidden])`: the state chip and the card's Hidden mark;
- `.mod-flag-note__reasons`: a note's caption, and "Author's note";
- `.mod-card__meta`: card line 1.

chrome.css draws `.inline-note` at 14px, so add
`.mod-page .inline-note:not([hidden]) { font-size: var(--font-size-body); line-height: var(--line-height-body) }`.
This raises the gone line and the Find notes.

- **Page.**
  - The h1 "Moderator screen" stays display 600.
  - Refresh lists is a `.btn`: body 600, 44px.
  - Errors are `.inline-error` at body.
- **Menu.**
  - A row label is body 400. The open row is 600.
  - The count is body 600 with `font-variant-numeric: tabular-nums`. It keeps the hidden ", ".
  - The chevron is 20px.
  - The phone row padding becomes `var(--space-sm) var(--space-12)`, as `.place-row` in
    places.css. The laptop override then needs no padding of its own.
- **Part head.**
  - The h2 is heading 600 on the phone and display on the laptop (unchanged).
  - The count "(3)" is body 600.
  - `.mod-section__line` becomes body 400 in --color-text (it was 14px).
  - `.mod-empty`, `.mod-cap` and `.mod-gone` are body (cap and gone were 14px).
- **Card.**
  - Line 1, `.mod-card__meta`: label 400 (it was 600), so the words are the heaviest thing on the
    card.
  - Line 2, `.mod-card__text`: body 600 (it was 400), still cut to 2 lines.
  - Line 3, `.mod-card__signal`: body 400 (it was 14px).
  - The Hidden mark: the chip, label 600.
- **Item.**
  - The top row h2 "Report 7" (or "Comment 12"): body 600 on both widths.
  - The place ("2 of 3"): body 400 in --color-text.
  - The words, `.mod-row__text`: font-size heading (18px), line-height body (1.5), weight 600,
    `overflow-wrap: anywhere`, never clamped. This holds on both widths, and no laptop rule changes
    the size.
  - The people lines and the decided line: body 400.
  - Labels: body 400, with the count at 600 and tabular-nums.
  - A note caption: label 400 in --color-text-muted (on --color-bg only, never on
    --color-surface).
  - A note's text: body.
  - The "Show all scores" summary: body 600, 44px. Score rows: body.
  - The facts line: label 400. The chip: label 600.
  - The keep note: body 400.
  - Buttons: `.btn`, body 600.
  - View on the main page: body 600, 44px.
- **Find and Ratings.**
  - The labels become body 600 (`.mod-find label`).
  - The input is body.
  - `.mod-find__help` and `.mod-find__status` become body (they were 14px).
  - `#mod-ratings-list .mod-row__id` becomes body 600 (it was 14px).
  - The input takes the app field look of auth.css `.login-field`:
    - border `1px solid var(--color-text-muted)`, which is about 4.8 to 1 on the page, so the field
      edge passes 3 to 1;
    - radius 6px;
    - padding `0 var(--space-sm)`;
    - min-height 44px.
- **The boxes.** Why remove? and Remove all are unchanged.

### Spacing

One scale on this screen: 4 (xs), 8 (sm), 12, 16 (md) and 24 (lg). 32 (xl) appears only as the
laptop views' left inset (unchanged).

| Where | Space |
|---|---|
| Phone gutter | 16 |
| Between the item's groups | 24 |
| Inside the lead group | 12 |
| Inside the who and facts groups | 4 |
| Between evidence parts | 12 |
| Between labels | 8 |
| Between notes | 8 |
| Between action buttons, both widths | 12 |
| Between cards | 12 (was 8) |
| Card padding | 16 |
| Between card lines | 4 |
| Top row to the item | 24 |

The item gets one named length on the laptop: `.mod-item` max-width 640px from 900px up. 640px is
already in the header list. Add 6px (the app's button and field corner, used by the label and the
field) to the header's list of named values.

### The item view: one shape for every part (people, check, pending, asks, removed, comments, Find), phone and laptop

**Template.** Add a slot inside `#mod-item-view .mod-item__top`, between Back and the place:
`<div class="mod-item__name" id="mod-item-name"></div>`. The order becomes Back,
`#mod-item-name`, `p#mod-item-place`, then `div#mod-item`. The existing in-order pin of the item
view still passes.

**drawItem.**
1. Clear `#mod-item-name` first, on every draw: a new item, after a decision, after a 409, on
   moving on, and when it returns null. A stale "Report 6" must never stay.
2. `buildRow` and `buildCommentRow` make the h2 and keep it on the entry:
   - `h2.mod-row__id`, tabindex -1;
   - id `mod-<slug>-<id>-name` for a report, `mod-comment-<id>-name` for a comment.
3. drawItem appends that h2 to the slot before it calls getElementById.
4. The row keeps `role=group` and its `aria-labelledby` pointing at the h2. Focus lands on the h2
   as today.
5. moderate.js reads the slot with `getElementById('mod-item-name')` and adds it to the guard
   next to `itemPlace`.

**Top row CSS.**
- `.mod-item__top:not([hidden])`: flex, flex-wrap wrap, align-items center, gap --space-sm.
- `.mod-item__top`: margin-bottom --space-lg.
- Back stays 44px. The slot and the place get min-width 0.
- The laptop rule `.mod-item .mod-row__id` stops matching once the h2 leaves `.mod-item`. Replace it
  with `.mod-item__top .mod-row__id`: body, 600, margin 0. Put it outside the laptop block, so the
  name is body size on both widths.
- `.mod-row__id:focus { outline: none }` stays.

**The item has no frame.** `.mod-item > .mod-row` sets border 0, background none, padding 0 and
gap --space-lg, so everything starts at Back's left edge.
- Its specificity (0,2,0) beats the pinned base `.mod-row` frame and the forced colours `.mod-row`
  border, both (0,1,0).
- The Ratings rows keep their frame.
- On the laptop, `.mod-item` has max-width 640px and stays left aligned beside the menu.

**Children of the row, in this order:**
1. `div.mod-row__lead`: flex column, gap --space-12. It holds:
   - `p.mod-row__text`, the words. A comment adds `mod-row__text--comment`, which keeps pre-line.
   - `div.mod-row__who`: flex column, gap --space-xs, left out when empty. It holds:
     - `p.mod-row__people` "Posted by <name>";
     - `p.mod-row__people` "Flagged by a, b and N more", with the quick 261126-w3y rules unchanged;
     - then `p.mod-row__by` ("Removed by Asha", "Kept by", "Restored by", "Kept removed by"), on
       asks, removed and Find, as today.

     The lines lose the `mod-row__meta` class. `appendPeopleLines` takes the who holder in place of
     the row and uses the class `'mod-row__people'`. Names appear only in this group, never next to
     a reason or a note. Every line has `overflow-wrap: anywhere`.
2. `div.mod-row__evidence`: flex column, gap --space-12, left out when empty. The content of each
   part is in the next section.
   - `ul.mod-tags`: flex, flex-wrap wrap, gap --space-sm, no list style, margin 0, padding 0, and an
     aria-label naming the list.
   - `li.mod-tag`:
     - body size, padding `var(--space-xs) var(--space-sm)`, radius 6px, max-width 100%,
       `overflow-wrap: anywhere`;
     - fill --color-surface, text --color-text, no border;
     - no cursor and no hover, so it never reads as a button.
   - Inside each label: the words, then `span.visually-hidden` ", ", then `span.mod-tag__count`
     (600, tabular-nums). A label without a count holds only its words.
3. `div.mod-row__facts`: flex column, gap --space-xs.
   - `p.mod-row__meta`: flex, flex-wrap wrap, align-items center, gap `var(--space-xs) var(--space-sm)`.
     It holds:
     - a span with "<Category> · <Severity> · <age>[ · Written <x>]" (`severityWord` of the cards,
       `Pinalert.writtenLine`); for a comment, `commentMetaLine` ("Flood report 3 · 41 min ago");
     - then `span.visually-hidden` ", ";
     - then at most one `span.mod-row__state`.
   - Then `p.mod-row__keep-note` "Once kept, flags can't hide it again.", only when the report's
     moderation is 'review' and the row has Keep.
4. `div.mod-row__actions`: stays a direct child of the row, so showRowError still puts the error
   right after it.
   - Phone: one column, full width, gap --space-12. Delete the 360px two column block.
   - Laptop: `repeat(2, minmax(0, 240px))`, gap --space-12.
   - Button labels are as today: Keep report, Remove report, Restore, Keep removed, Keep comment and
     Remove comment.
5. `p.inline-error.mod-row__error`: only after a failed send (unchanged).
6. `a.mod-row__link` "View on the main page": as wide as its words, only when `mainPageHref` gives a
   link.

The PinalertTrust severity label leaves the item; severity is now a word in the facts line. trust.js
stays loaded, and the `window.PinalertTrust` guard stays.

### The chip (at most one), in priority order

1. Moderation 'removed': "Removed". This is the one 'Removed' literal of the Ratings words
   (`RATING_REMOVED_WORD`): declare `REMOVED_WORD = RATING_REMOVED_WORD` after it, because
   `TestModeratorRatingsSection` wants "Removed" quoted exactly once in moderate.js.
2. Moderation 'review': "Hidden by flags".
3. Moderation 'pending' and not serious: "Hidden until checked" (today "Held, shown to no one").
   - This is the judge's own word for the held state. The judge names the two hidden states
     "Hidden by flags" and "Hidden until checked", and rejects one "Hidden" word for both.
   - The constant keeps its name `HELD_WORD`, so the `moderationWord` pin holds; only its words
     change.
4. (rebuilt) `being_checked` on an active or disputed report: "Still showing" (owner approved in
   quick 261118-saj and pinned; keep the exact line `var STILL_SHOWING_WORD = 'Still showing';` and
   `report.being_checked === true`).
5. (rebuilt) Otherwise `visibility_word` as sent ("Showing to everyone", "Disputed", "Resolved",
   "Expired", "No longer in any view").
6. (rebuilt) A withheld report sends no word: no chip.

(rebuilt) A comment gets "Hidden until checked" when `held` is true, and no chip otherwise.

`moderationWord(report)` keeps its body and its pins (items 1 to 3). A new `stateWord(report)` adds
items 4 and 5.

`mainPageHref` tests the moderation state, not the chip words: no link when the report's id is not
a whole number, or when `report.moderation === 'removed' || hiddenFromPublic(report)`. It gives
exactly the links it gives today; the vx7 node tests prove it.

### The evidence of each part (rebuilt)

People (and a found report in the flagged list):
- `ul.mod-tags` named "Flag reasons": one label per reason the server sends, with its count, in
  the server's order. A reason with a count under 1 or with no label is skipped.
- Then `ul.mod-flag-notes` named "What people wrote" (aria-label; the visible head "What people
  wrote:" goes). Each `li.mod-flag-note` holds:
  - `p.mod-flag-note__reasons`, the caption with that flag's reasons;
  - `p.mod-flag-note__text`, the note.

  Keep the hairline on the left of each note.
- The sentence "N people flagged this." goes. The Flagged by line and the counts carry the total.

Check (and a found report in the review list):
- `ul.mod-tags` named "Check result", starting with "Near the line". The report is in the review
  list; there is no verdict field.
- The word check (`report.model` starts with `pinalert-wordlist-`, a prefix match, because the
  number goes up on every list edit):
  - one label per scored key, in `sortedScores` order, with the word only (for example
    "Swearing");
  - no number;
  - no Show all scores.
- Any other model:
  - the top `TOP_SCORES` keys as labels, the word plus the score `toFixed(2)` as the count;
  - then the existing `details.mod-row__all-scores` "Show all scores", with every score in
    `ul.mod-scores`.
- Add `'profanity'` to `SCORE_ORDER` (last) and `'profanity': 'Swearing'` to `SCORE_WORDS`.
- `signalLine` drops the number for the word check, so its card says "Swearing". Any other model
  keeps `scoreLine`.

Pending (and a found report in the pending list):
- `ul.mod-tags` named "Check status", with two labels: "Check not finished" and the card's
  `waitingLine` ("Waiting 41 min", or "Waiting under a minute").
- These go: "The text check hasn't finished.", the "Posted ..." line, and the held and serious
  sentences. The chip says held or showing.

Review asks:
- `ul.mod-tags` named "Why it was removed", with the reason word (`REASON_WORDS`), when it is
  known.
- When the author wrote a note: `div.mod-flag-note.mod-row__ask-note` with
  `p.mod-flag-note__reasons` "Author's note" and `p.mod-flag-note__text` holding the note (pre-line).
- The prefixes "Why: " and "Note: " go.

Removed:
- `ul.mod-tags` named "Why it was removed", with the reason word, when it is known. As today, an
  unknown reason shows nothing.
- A found removed report:
  - shows its chip "Removed" and, when known, its decided line;
  - the sentence "Removed after review." goes;
  - there are still no buttons, as today.

Comments:
- `ul.mod-tags` named "Why it is here", holding:
  - each `flag_reasons` word as sent, with no count (the list sends none);
  - then "Near the line" when `needs_review` is true;
  - then "Check not finished" when `held` is true.
- The joined reasons chip and "N people flagged this." go.
- The card keeps its signal as today.

Find: the evidence of each list the report is in, in `LISTS` order, as `buildWhy` does today.

### Menu rows, cards, Find and Ratings

- These use the same type scale and spacing rules as above.
- Counts are readable.
- Cards still hold no button and no names. The Removed card keeps "<Reason> · by <moderator>"
  exactly as today (quick 261124-v8n).
- The Find help line stays.
- The Ratings tool keeps its framed rows and its behaviour.

### Headings and structure

- One h1 per view.
  - On the laptop the h1 "Moderator screen" is always in view.
  - On the phone, a part or an item view today hides the whole `.mod-side`, h1 included. Instead:
    - hide everything in `.mod-side` except `.mod-head`;
    - hide everything in `.mod-head` except the h1;
    - clip the h1 (the `.visually-hidden` pattern of main.css, restated with lengths 1px and 0;
      no custom property).

    That way the h1 stays for screen readers while the part's h2 or the item's h2 is the first
    heading in view. In web/layout_rules_contract_test.go, replace the named entry
    `.mod-page:not([data-mod-view="menu"]) .mod-side` with one entry for each new display none
    selector, with a dated note. The `.mod-views` entry stays.
- Each section is an h2.
- Lists are real lists: menu, cards, labels, notes, scores.

### Accessibility and house rules

- Contrast is at least 4.5 to 1 for text and 3 to 1 for UI parts, in light, dark and forced colours.
  - The labels use --color-text on --color-surface.
  - Muted text sits only on --color-bg.
  - In forced colours, add `.mod-tag` to the `1px solid CanvasText` border list. Its fill drops
    there, and without a border it would vanish.
- Every target is at least 44px. The focus ring is the global `:focus-visible` one (main.css).
- At 200 percent text and at 320px wide: no sideways scroll, nothing cut, nothing touching.
- Reduced motion: moderate.css adds no motion. `TestModerateStylesheet` bans "transition" and
  "animation" there, and the `.btn` transition already stops under chrome.css's reduced-motion
  block. Never put a reduced-motion rule in moderate.css.
- House rules:
  - tokens only;
  - no pill buttons (the 12px chip radius stays pinned to trust.css `.visibility-tag`; it is a tag,
    not a button);
  - no gradients, emoji or new icons;
  - no hint text, no long dashes;
  - a calm look, consistent with Settings and the report page.
- Same features on phone and laptop; only the placement differs.

### Rejected (do not build)

- Laptop words at 24px.
- A 6px state chip.
- "All scores" in place of "Show all scores".
- "Keep" and "Remove" alone as button labels.
- "Being checked" in place of "Still showing".
- One "Hidden" word for two states.
- Dropping the Find help.
- A framed item.
- An inset bar on the open menu row.

## Wording (rebuilt from the design above)

| Where | Today | After |
|---|---|---|
| Item name | "Report 7" inside the item | "Report 7" in the top row, beside Back |
| Who | "Posted by", "Flagged by" before the words | the same words, after the words |
| People evidence | "3 people flagged this.", "Spam or gibberish: 2", "What people wrote:" | label "Spam or gibberish 2"; the notes with their caption; no sentence; no visible head |
| Check evidence | "The check scored this text:", "Hate 0.62", Show all scores | labels "Near the line", "Hate 0.62", plus Show all scores; the word check: "Near the line", "Swearing", with no number and no Show all scores |
| Pending evidence | "The text check hasn't finished.", "Posted 2 h ago.", the held or serious sentence | labels "Check not finished", "Waiting 2 h" |
| Review ask | "Why: False", "Note: I took the photo myself." | label "False"; caption "Author's note" over the note |
| Removed | "Why: Spam" | label "Spam" |
| Comment | chip "Flagged by people · Near the line", "2 people flagged this.", bullets | labels: the flag reasons, then "Near the line", then "Check not finished" when they apply |
| Facts | "Flood · 41 min ago", a separate Written line, a severity chip, a visibility chip | "Flood · Critical · 41 min ago · Written 2 h ago" with one chip |
| Chip | "Removed after review", "Held, shown to no one" | "Removed", "Hidden until checked"; the other words stay |
| Does sentences | the five report sentences and the comment sentence | gone; only "Once kept, flags can't hide it again." on a report hidden by flags |
| Found removed report | "Removed after review." | gone |
| Word check card | "profanity 0.50" | "Swearing" |
| Buttons, toasts, boxes, empty lines, part lines, Find and Ratings words | as today | as today |

Labels the screen reader hears (aria-label, not shown): "Flag reasons", "What people wrote",
"Check result", "Check status", "Why it was removed" and "Why it is here".

## Task 1: the item view and the cards (template and moderate.js)

**Files**
- web/templates/moderate.html.tmpl
- web/static/js/moderate.js
- web/moderate_views_test.mjs: the fake gets the slot; the w3y helpers are amended; the new kcd
  block goes at the end.
- web/moderate_remove_test.mjs and web/moderate_ratings_test.mjs: the fake gets the slot; the
  pinned words are amended.
- web/moderate_contract_test.go: the JS and template pins.
- web/flag_contract_test.go (`TestModerateShowsFlagNotesAsText`)
- web/moderate_names_contract_test.go (`TestW3yPeopleLinesInTheItemViewOnly`)
- web/moderate_kcd_contract_test.go (new): the JS and template half.

**Steps**
1. **The template slot,** as above. Change nothing else in the template.
2. **moderate.js.** Build the item shape, the chip, the evidence of each part, the word check, the
   card signal and drawItem exactly as in the design.
   - **Constants out:**
     - the `does` of every `LISTS` entry;
     - `HIDDEN_BY_FLAGS_DOES`, `NOT_LISTED_DOES`, `COMMENT_DOES`;
     - `SCORED_INTRO`, `UNFINISHED_INTRO`, `HELD_LINE`, `SERIOUS_PENDING_LINE`;
     - `REMOVED_SENTENCE`, `NOTES_HEAD`, `WHY_PREFIX`, `NOTE_PREFIX`.
   - **Functions out:** `flaggedLine`, `postedLine`, `buildIdLine`. `whyLine` becomes a reason word
     helper.
   - **Constants in:**
     - `KEEP_NOTE`, `NEAR_LINE_WORD`, `CHECK_WAITING_WORD`, `ASK_NOTE_CAPTION`, `WORD_CHECK_PREFIX`;
     - the six list names.

     Each literal appears once.
   - **Functions in:** small helpers built only from `makeEl` and `Pinalert.setText`:
     - `stateWord(report)`;
     - `isWordCheck(report)`;
     - one tags builder (name, list of `{words, count}`);
     - one facts builder;
     - one name builder.
   - **Keep these names and statements,** so the existing pins stay meaningful:
     - `buildFlags(report)` with `var notes = buildFlagNotes(flags.notes);` and
       `block.appendChild(notes)`;
     - in `buildFlagNotes(notes)`: `typeof n.note !== 'string'`, `Pinalert.setText(text, n.note)`,
       `Pinalert.setText(reasons, labels.join(', '))` and `'mod-flag-note__text'`;
     - `buildScores(report)` with `sortedScores(`, `TOP_SCORES`, `SHOW_ALL_SCORES`,
       `createElement('details')` and `createElement('summary')`;
     - `moderationWord(report)` as it is;
     - `appendPeopleLines`, `postedByLine`, `flaggedByLine` and `decidedLine`.
   - **Write `buildRow` and `buildCommentRow` in drawn order,** so the source order is the DOM
     order: lead (text, then who), evidence, facts, actions (or `buildAnswerParts`), link.
     `buildAnswerParts` then adds only its evidence and its buttons: split it, or pass in the
     evidence holder.
3. **Guards that must keep passing:**
   - a line that reads `.description` holds `Pinalert.setText(`;
   - a line that reads `.label` or `.visibility_word` holds `Pinalert.setText(`, `typeof ` or `var `;
   - `'href'` occurs exactly 2 times and `fetch(` once;
   - `addEventListener(` occurs exactly 8 times;
   - no `textContent`, `innerHTML`, `.style.` or `createTextNode`;
   - the names severity-label and visibility-tag never appear.
4. **Comment text.**
   - The contract tests slice a function from `function X` to the next `\n  function `, so a comment
     above a function belongs to the one before it.
   - Keep author, username, email and account out of `buildCommentRow`, `buildCommentFlags` (or its
     successor) and every comment between them and the next function.
   - Dated notes ("Amended 2026-11-27 (owner, quick 261127-kcd): ...") must not quote any dropped
     sentence or prefix word for word, because the gone checks use `strings.Contains` on the whole
     file.

**Tests**
- **Amend, each with "Amended 2026-11-27 (owner, quick 261127-kcd): ...":**
  - `TestModerateRowStructure`:
    - the new `buildRow` order;
    - `stateWord` in place of `buildIdLine` and the severity label;
    - `buildFlags` without `flaggedLine(` and `': '`;
    - `buildScores` without `SCORED_INTRO`;
    - `buildUnfinished` with `CHECK_WAITING_WORD` and `waitingLine(`;
    - the SCORE_WORDS pairs plus `'profanity': 'Swearing'`.
  - `TestModerateScreenCopy`:
    - move to the gone list: the five report does sentences and the comment does sentence; "The
      check scored this text:", "The text check hasn't finished.", the held and serious sentences;
      "Removed after review", "Removed after review." and "What people wrote:";
    - move to the gone list, in quoted form: `'1 person flagged this.'`,
      `' people flagged this.'`, `'Posted '`, `'Why: '` and `'Note: '`;
    - add to the once list: "Once kept, flags can't hide it again.", "Near the line", "Check not
      finished" and "Author's note";
    - move "Held, shown to no one" to the gone list, and add "Hidden until checked" to the once list;
    - keep "Still showing", "Hidden by flags" and "Show all scores";
    - the template counts stay as they are.
  - `TestModerateCommentsSection`: `buildCommentRow` drops `words.join(REASON_JOINER)` and
    `'mod-row__does'`. Keep the ban list.
  - `TestModerateViewsMarkup`: the slot sits in order between Back and the place.
  - flag_contract_test.go `TestModerateShowsFlagNotesAsText`: `NOTES_NAME` is used as the notes
    list's aria-label, in place of `NOTES_HEAD`.
  - moderate_names_contract_test.go: `appendPeopleLines` uses `'mod-row__people'`.
  - moderate_views_test.mjs w3y helpers and tests: the people lines follow the words inside
    `.mod-row__lead`, with the class `mod-row__people`.
  - moderate_remove_test.mjs:
    - the review ask shows the label "False" and the caption "Author's note" over the note;
    - Removed shows the labels "False" and "Text check";
    - the Still showing, Hidden by flags and Showing to everyone chip checks keep their meaning.
  - The three fakes get `make('div', 'mod-item-name', itemView)` before the place.
- **New node tests, appended at the end of moderate_views_test.mjs as one block named
  `kcd: ...`:**
  - **Order, for each part (people, check, pending, asks, removed, comments, Find):**
    - the slot holds the h2 and the row's aria-labelledby names it;
    - the row's first child is `.mod-row__lead`, whose first child is `.mod-row__text`;
    - then the who lines, then `.mod-row__evidence` (when it has content), then
      `.mod-row__facts`, then `.mod-row__actions`, then the link when there is one.
  - **The chip:** at most one `.mod-row__state` in every item. Cover the priority cases: removed,
    review, held, serious pending, being checked, a plain active report, a withheld report and a
    held comment.
  - **The labels:**
    - flag reasons with counts and the hidden ", ";
    - the word check (`model: 'pinalert-wordlist-7'`): "Near the line" and "Swearing", no number,
      no details;
    - another model: numbers and Show all scores;
    - pending: "Check not finished" and the waiting label;
    - an ask: the reason and "Author's note";
    - removed: the reason;
    - a comment: its words, "Near the line" and "Check not finished".
  - **No does sentence on any item.** "Once kept, flags can't hide it again." appears only on a
    report hidden by flags.
  - **The heading slot is cleared and refilled:**
    - opening a second item;
    - after Keep moves on;
    - after a 409;
    - when the address names an item that is gone (the slot is empty).
  - **Names only in the who group,** never inside `.mod-row__evidence` or `.mod-row__facts`, with
    names in the data.
  - **Cards:** a word check card says "Swearing"; the Removed card keeps "Spam · by Asha"; no card
    holds a button or a name.
  - **mainPageHref:**
    - no link for removed, review and held reports;
    - a link for a serious pending active report;
    - the existing vx7 tests ('View on the main page carries the open list, check for the check
      list', 'a found report links with list=find') pass unchanged.
  - **Markup as text:** a label or note that looks like markup is drawn as plain text and adds no
    element.
- **web/moderate_kcd_contract_test.go, names starting `TestKcd`:**
  - the template slot, in order;
  - `drawItem` reads and clears the slot before it builds;
  - `buildRow` and `buildCommentRow` hold `'mod-row__lead'`, then the text class (`'mod-row__text'`
    for a report, `'mod-row__text mod-row__text--comment'` for a comment), then `'mod-row__who'`,
    `'mod-row__evidence'`, `'mod-row__facts'`, `'mod-row__actions'` and `MAIN_PAGE_LINK_TEXT`
    (reports only), in that order;
  - `'pinalert-wordlist-'` and `report.model` are present, and `'profanity': 'Swearing'` occurs
    once;
  - `mainPageHref` holds `hiddenFromPublic(report)` and no `moderationWord(`;
  - `signalLine` reads the word check.

**Verify** (from the worktree root; each gate was measured at HEAD a4e7b5c5)
- `node --test web/*.mjs`
- `go test ./web/ -count=1`
- `grep -c 'id="mod-item-name"' web/templates/moderate.html.tmpl` [HEAD=0 EXPECT=1]
- `grep -c "'profanity': 'Swearing'" web/static/js/moderate.js` [HEAD=0 EXPECT=1]
- `grep -c "pinalert-wordlist-" web/static/js/moderate.js` [HEAD=0 EXPECT>=1]
- `grep -c "report.model" web/static/js/moderate.js` [HEAD=0 EXPECT>=1]
- `grep -c "mod-row__does" web/static/js/moderate.js` [HEAD=2 EXPECT=0]
- `grep -c "Remove hides it and tells the author." web/static/js/moderate.js` [HEAD=5 EXPECT=0]
- `grep -c "The check scored this text:" web/static/js/moderate.js` [HEAD=1 EXPECT=0]
- `grep -c "Removed after review" web/static/js/moderate.js` [HEAD=2 EXPECT=0]
- `grep -c "Once kept, flags can't hide it again." web/static/js/moderate.js` [HEAD=0 EXPECT=1]
- `grep -c "createSeverityLabel" web/static/js/moderate.js` [HEAD=1 EXPECT=0]
- `grep -c "'Removed'" web/static/js/moderate.js` [HEAD=1 EXPECT=1]
- `grep -c "'Still showing'" web/static/js/moderate.js` [HEAD=1 EXPECT=1]
- `grep -c "'Hidden until checked'" web/static/js/moderate.js` [HEAD=0 EXPECT=1]
- `grep -c "Held, shown to no one" web/static/js/moderate.js` [HEAD=1 EXPECT=0]
- `grep -c "addEventListener(" web/static/js/moderate.js` [HEAD=8 EXPECT=8]
- `grep -o "'href'" web/static/js/moderate.js | wc -l` [HEAD=2 EXPECT=2]

**Done**
- Every part's item reads: the words in bold, then who, then the labels, then one quiet line with
  at most one chip, then the buttons and the link.
- The cards say "Swearing" for the word check.
- No does sentence is left. All the node and web Go tests pass.
- Commit: `feat(quick-261127-kcd): the item view puts the words first, then who, labels and one quiet line`.

## Task 2: the type scale and the layout (moderate.css)

**Files**
- web/static/css/moderate.css
- web/moderate_contract_test.go (`TestModerateStylesheet`)
- web/moderate_kcd_contract_test.go (the CSS half)
- web/layout_rules_contract_test.go (the named entries for the phone h1 rule)

**Steps**
1. **Apply the type scale, spacing, top row, unframed item and child groups,** exactly as in the
   design.
   - Split today's grouped rule
     (`.mod-row__meta, .mod-row__written, .mod-row__why, .mod-row__why-line, .mod-scores, .mod-row__does, .mod-row__done`)
     into its own rules:
     - `.mod-row__meta` stays at label;
     - the score rows become body;
     - the rest go with their classes.
   - Remove the rules whose classes left: `.mod-row__written`, `.mod-row__why`,
     `.mod-row__why-line`, `.mod-row__does`, `.mod-row__done`, `.mod-flag-notes__head`,
     `.mod-flag-notes-block` and `.mod-row__reason`.
   - Delete the `@media (min-width: 360px)` block.
   - Replace the laptop `.mod-item .mod-row__id` rule.
   - The new rules: the `.mod-tags` and `.mod-tag` rules, `.mod-tag__count`, `.mod-row__lead`,
     `.mod-row__who`, `.mod-row__evidence`, `.mod-row__facts`, `.mod-row__keep-note`,
     `.mod-item > .mod-row`, `.mod-item__top .mod-row__id`, `.mod-page .inline-note:not([hidden])`,
     and tabular-nums on `.mod-menu__count`.
   - Every rule that sets a display other than none on a mod class carries `:not([hidden])`.
2. **The phone h1,** as in Headings and structure.
3. **The header comment.** Add a dated note "Amended 2026-11-27 (owner, quick 261127-kcd: "all the
   text in the moderator page is like too small with no designing rules"): ..." that names:
   - the floor rule and its four label selectors;
   - the unframed item;
   - the 6px corner (the app's button and field) in the named lengths;
   - the removed 360px block.
4. **Forced colours:** add `.mod-tag` to the `1px solid CanvasText` border list.

**Tests**
- **Amend `TestModerateStylesheet`,** with dated notes:
  - the 360px block is no longer required: drop it from the `t.Fatal` check, and assert it is
    absent;
  - the phone `.mod-row__actions:not([hidden])` stays `minmax(0, 1fr)`, with gap
    `var(--space-12)`;
  - `.mod-list:not([hidden])` gap becomes `var(--space-12)`;
  - `.mod-row__text` font-size becomes `var(--font-size-heading)`, and it is still never clamped;
  - `.mod-find input` border-radius becomes 6px;
  - add `.mod-tag` to the forced colours border list.

  Everything else stays, including the `.mod-row` frame pins, which are now the Ratings rows, and
  the `.mod-row__state` radius taken from trust.css.
- **New `TestKcd...` CSS tests in web/moderate_kcd_contract_test.go:**
  - **The floor rule.** Read every rule in moderate.css, media blocks included:
    - each font-size is body, heading or display;
    - label appears only on the exact four selectors, and each of the four exists at label;
    - caption never appears.
  - **The type of the parts:**
    - `.mod-row__text` is heading, line-height body, weight semibold, overflow-wrap anywhere;
    - no rule in the 900px block sets a font-size on `.mod-row__text`;
    - `.mod-page .inline-note:not([hidden])` is body;
    - `.mod-section__line`, `.mod-card__signal`, `.mod-cap`, `.mod-gone`, `.mod-find__help`,
      `.mod-find__status`, `.mod-item__place` and `#mod-ratings-list .mod-row__id` are body;
    - `.mod-card__text` is weight semibold and `.mod-card__meta` is weight regular.
  - **The item:**
    - `.mod-item > .mod-row` has border 0, padding 0, background none and gap var(--space-lg);
    - the 900px block gives `.mod-item` max-width 640px and `.mod-row__actions:not([hidden])`
      `repeat(2, minmax(0, 240px))`;
    - `.mod-item__top` has margin-bottom var(--space-lg).
  - **The labels:**
    - `.mod-tag` has radius 6px, background var(--color-surface), color var(--color-text), no
      border and no cursor;
    - `.mod-tag__count` and `.mod-menu__count` hold tabular-nums.
  - **44px:** min-height var(--touch-target-min) on `.mod-row__all-scores summary`,
    `.mod-row__link:not([hidden])` and `.mod-find input`.
  - **No motion:** no transition and no animation in moderate.css.
- web/layout_rules_contract_test.go: replace the `.mod-side` entry with the new display none
  selectors of the phone h1 rule, with a dated note; `TestSizeOnlyElementsAreNamed` passes.

**Verify**
- `go test ./web/ -count=1` and `node --test web/*.mjs`
- `grep -c 'font-size: var(--font-size-label)' web/static/css/moderate.css` [HEAD=11 EXPECT=4]
- `grep -c 'font-size-caption' web/static/css/moderate.css` [HEAD=0 EXPECT=0]
- `grep -c '@media (min-width: 360px)' web/static/css/moderate.css` [HEAD=1 EXPECT=0]
- `grep -c 'tabular-nums' web/static/css/moderate.css` [HEAD=0 EXPECT>=2]
- `grep -c '\.mod-tag' web/static/css/moderate.css` [HEAD=0 EXPECT>=3]
- `grep -c 'transition\|animation' web/static/css/moderate.css` [HEAD=0 EXPECT=0]

**Done**
- Every text on the screen is 16px or larger, except the four quiet 14px parts.
- The words are 18px semibold. The item is unframed with one left edge. The buttons sit side by
  side on the laptop and stack full width on the phone.
- The web tests pass.
- Commit: `feat(quick-261127-kcd): the moderator screen reads at 16px with one type scale and even spacing`.

## Task 3: the full suite, a live look and the summary

**Steps**
1. **The suite database,** created once with the guard:
   `psql -lqt | cut -d'|' -f1 | grep -qw p9_kcd_go && { echo "p9_kcd_go exists, refusing"; exit 1; } || createdb p9_kcd_go`
   Stop if it refuses; never reuse a database you did not just create.
2. **The full suite, after the last code commit:**
   - `go build ./... && go vet ./...`
   - `node --test web/*.mjs`
   - `env -i PATH="$PATH" HOME="$HOME" TZ=UTC DATABASE_URL='postgres://localhost:5432/p9_kcd_go?sslmode=disable' go test ./... -p 1 -count=1`

   Only the 3 live checks that need a key may skip: TestGeocodeLive, TestOfficialLive and
   TestScreeningFixture. Every privacy, two moderator and 404 test passes unchanged.
3. **No long dashes** in anything this run added:
   `git diff a4e7b5c5 -- . ':!.planning' | grep '^+' | grep -c -e $'\xe2\x80\x93' -e $'\xe2\x80\x94'` [EXPECT=0]
4. **A focused live look** (the owner wants it done soon; cap it at about 40 browser steps):
   - **Server.** Run your own server on the one port the orchestrator gives the executor for this
     run (never 8080, 8090, 8784, 8792, or 8831 to 8895).
     - Database: a fresh `p9_kcd_live`, made with the same guard.
     - Run it under `env -i` with ENV=development and the log mailer.
     - MODERATOR_EMAILS holds two made up example.com addresses.
   - **Data.** Migrate and seed with `go run ./cmd/seedprofiles`, then add made up moderation data
     by SQL on that database:
     - a report flagged by people, with three reasons, two notes and 25 flaggers;
     - a report hidden by flags;
     - a Critical report being checked ("Still showing");
     - a word check report scored profanity with model pinalert-wordlist-3;
     - a held pending report and a serious pending one;
     - a review ask with a note;
     - a removed report with a reason;
     - a flagged comment and a held comment;
     - a 1000 character report.
   - **Playwright WebKit** (NODE_PATH as quick 261125-mds used) at 390x844 touch and 1280x800,
     light and dark, plus 320px wide once. Look at:
     - the menu;
     - one list of cards;
     - an item of each part;
     - Remove through the Why remove? box;
     - Keep moving on;
     - Find;
     - Ratings.
   - **Probes, in the page's JavaScript:**
     - every text node's computed font-size is at least 16px, except the four 14px parts;
     - the text contrast is at least 4.5 to 1 and the field and chip edges at least 3 to 1, in light
       and dark;
     - every button, link and summary is at least 44px tall;
     - nothing scrolls sideways at 320px, and none at 200 percent text (root font-size 200%);
     - the words are the first and heaviest text of the item.
   - **Forced colours in Chromium,** once: the labels and the chip keep their edge.
   - Screenshots go only in your own scratchpad subfolder, never in the repo. Do not drive the
     iPhone simulator.
   - Tear down the server and drop `p9_kcd_live`.
5. **Drop the suite database:** `dropdb p9_kcd_go`.
6. **Summary.** Write `261127-kcd-SUMMARY.md` in this folder and commit it, path limited. It covers:
   - what changed;
   - the test counts;
   - the live look with screenshot paths and probe results;
   - any deviation;
   - how each bullet of this plan was met, the rebuilt items included.

**Done**
- The full suite is green and the live look passed.
- Both databases are dropped and the server is stopped.
- The summary is committed: `docs(quick-261127-kcd): summary, the moderator screen is readable, calm and accessible`.

## Rules

- **Where.** Work only in /Users/swathivallabhaneni/code/pinalert/.claude/worktrees/mod-design
  (branch mod-design-261127).
  - Use absolute paths, or `(cd /Users/swathivallabhaneni/code/pinalert/.claude/worktrees/mod-design && ...)`.
  - If the Write or Edit tool refuses a path there, edit a copy in your scratch folder and cp it in.
  - Never touch the main checkout or another worktree, and never write into a .git folder.
  - Never push, merge, rebase or stash.
- **Fix only this.**
  - Do not touch demo*, official* or alerts files.
  - No server, SQL, migration, API or write route change.
  - No change to other pages, the person menu or the phone top bar.
  - Keep every confirm box (Why remove?, Remove all), the two moderator handling and Already
    handled exactly as they are.
- **Databases.** Only fresh local databases named `p9_kcd_*`: refuse a name that exists, and drop
  each at the end. Never touch pinalert_test, pinalert, p9_owner_uat, p9_owner_uat2 or any database
  that is not local. Tests and migrations run under `env -i` with only PATH, HOME, TZ=UTC,
  DATABASE_URL and what the server needs.
- **No Python.** Do not run python or python3 at all, not even --version.
- **People.** Made up people only, with @example.com addresses.
- **Wording.**
  - Plain everyday words.
  - No long dashes (em or en) in code, comments, docs or commits.
  - Keep wording neutral about the project's purpose, as the owner's wording rule asks.
- **Commits.** Path limited:
  `git -C /Users/swathivallabhaneni/code/pinalert/.claude/worktrees/mod-design add -- <paths>` then
  `git -C /Users/swathivallabhaneni/code/pinalert/.claude/worktrees/mod-design commit -F <msgfile> -- <paths>`.
  - Subject like `feat(quick-261127-kcd): ...`, a short body, and the last line exactly
    `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
  - Never commit STATE.md, ROADMAP.md, REQUIREMENTS.md, images or scratchpad files.
  - No raster images in the repo.
