---
quick_id: 261123-q7r
slug: moderator-page-uses-the-whole-screen
date: 2026-11-23
status: complete
commits: [82f4b0b6]
---

# Quick 261123-q7r: the moderator screen uses the whole screen

The moderator screen is no longer one centred 640px column. From 900px it uses the full width of the
window, with every section in its own band laid out like the laptop Settings page. On the phone each
section starts with a full width hairline.

## What changed

- **web/templates/moderate.html.tmpl.** Four kinds of wrapper were added. Ids, words and order are unchanged.
  - `div.mod-head` holds the title, its line, Refresh lists and the refresh error.
  - `div.mod-band` holds the Find a report form and #mod-find-result.
  - Each of the seven sections now holds a `div.mod-section__head` (the heading and its line) and a
    `div.mod-section__body` (the form, rows, empty line and hint).
  - The section count is still 7, h2 is still 9 and mod-section__line is still 4. The theme toggle
    include is untouched.
- **web/static/css/moderate.css.**
  - **Phone, below 900px.**
    - One column, at most 640px, as before.
    - Find a report and every section start with a hairline across the full column width (negative
      side margins undo the page padding), with --space-xl above and below it.
    - A heading and its line are --space-sm apart, and the head sits --space-md above its body.
    - Cards keep --space-md padding, with --space-12 between their parts.
  - **Laptop, a new min-width 900px block.**
    - The page is full width.
    - The head band has the title and its line on the left, Refresh lists at the right end and the
      error line under it.
    - Find a report and the sections are Settings bands: a hairline on top, a 260px title column,
      content on the right, 40px apart, and the Settings padding.
    - Find a report: the label is the left column title. The field (up to 480px) has Find report
      beside it, with the help line under it. A found report is a card in the right column.
    - Ratings: the label sits above the field, with Show ratings beside the field.
    - Lists are a card grid, `repeat(auto-fill, minmax(min(100%, 380px), 1fr))`, aligned at the top,
      with --space-lg gaps and --space-lg card padding.
    - Every band has a right inset of `calc(var(--touch-target-min) + var(--space-lg) + var(--space-md))`
      (the inset low.css uses). That keeps it clear of the person button and the light/dark button.
  - **Room in the cards.** The flag notes block sits --space-12 below the flag counts, and "What
    people wrote:" sits --space-sm above the first note. The `.mod-row p` rule had zeroed that margin.
  - **Forced colours.** The band hairlines are drawn in CanvasText.
  - **Header comment.** It no longer says "One centred column of 640px". It now lists the named values,
    including 260px, 40px, 380px and 480px, with dated comments that quote the owner.
- **web/static/js/moderate.js.** The section is found with `heading.closest('section')` instead of
  `heading.parentNode` (lines 187, 195, 211 and 212), so aria-busy stays on the section element.
  - The hint insertion uses `firstShown.parentNode`, which is now the section body. That still works.
  - The row neighbour lookups stay inside the `ol`.
  - No other walk of the DOM structure depends on the section shape.
- **Tests.**
  - **web/moderate_contract_test.go, TestModerateStylesheet.** The 900px block is now cut out of the
    phone base and read on purpose. The amendments carry dated notes:
    - laptop pins: a full width page, 260px | 1fr bands that are 40px apart with a top hairline and
      margin 0, the card grid on the lists and on #mod-find-result, card padding, and the right inset
      on the sections and the head band;
    - phone pins: the section and band hairline with --space-xl;
    - the card gap goes from --space-sm to --space-12.
  - **web/moderate_remove_test.mjs.**
    - The fake page now mirrors the head and body wrappers, and `load` takes a `hold` option.
    - A new case checks that aria-busy lands on the section element while the lists load, not on
      either wrapper, that busy is cleared afterwards, and that the hint sits in the section body.
  - The other pins (moderate_ratings, flag, phase4_gates, no_underline, layout_rules, chrome,
    harness_p4_findings, review34_part3, theme) stayed green without changes.

## Test results

- `node --test web/*.mjs`: 1748 tests, 1748 pass, 0 fail, 0 skipped. That is 1747 before plus the new case.
- `go build ./...` and `go vet ./...`: clean.
- `go test ./... -p 1 -count=1 -v`, run under `env -i` on the scratch database p9_q7r (dropped afterwards):
  - 2545 top level tests pass and 0 fail.
  - 3 tests are skipped. All three need live keys or a live network: TestGeocodeLive, TestOfficialLive
    and TestScreeningFixture. No database test was skipped.

## Live look

- **Server.** The scratch server ran on port 8787 against p9_q7r_live, with ENV=development, the log
  mailer and MODERATOR_EMAILS=voter.b@example.com. All the people were made up example.com accounts
  from cmd/seedprofiles. The database and server were removed afterwards.
- **Data through the API.**
  - Six reports were posted: three at 1000 characters, the longest the app accepts, and three short.
  - Each report was flagged from three accounts at three places about 400 m apart, with reasons and
    notes.
  - The moderator removed two reports, and the author of one asked for review with a two line note.
  - Two comments were posted and flagged.
  - ravi.k's six seeded ratings were looked up under Ratings.
- **Data through SQL**, on p9_q7r_live only, because there is no API path without a moderation key.
  Three `moderation_checks` rows were added as borderline with needs_review, which fills Flagged by the
  automatic check. Three more were added as pending, which fills Text check not finished.
- **Counts on the page.** Asks 1, automatic 3, people 8, unfinished 3, removed 2, comments 2,
  ratings 6, and one found report.
- **Sizes and browser.** Playwright WebKit at 320x700 and 390x844 (touch), 899x800, 900x800, 1280x800
  and 1440x900, in light and dark.

**Results:**

- Nothing scrolls sideways at any size.
- Every band and section has a 1px solid hairline on top at every size.
- **From 900px:**
  - The bands are the full window width (900, 1280 and 1440).
  - The people cards are 1 column at 900 and 2 columns at 1280 and 1440, 424 and 504px wide.
  - Keep and Remove sit on one line, 8px apart.
  - Find report and Show ratings sit beside their fields, 8px apart. Both fields are 480px at 1280
    and 1440.
  - The layout matches the laptop Settings page: titles at x 24, content from x 324.
- **Fonts.**
  - Every visible input, button, label, paragraph, heading and list item uses the body font.
  - The smallest text on the page is 14px, the label size.
  - The page title is 24px, the display size.
  - Section headings are 18px at weight 600.
- **Light and dark switch.** At 1440 the light/dark button still switches the page, from white to the
  dark background.
- **Floating buttons, checked with rectangles at the top, middle and bottom of the page** (text by its
  text box, rows and controls by their box):
  - 899, 900, 1280 and 1440: no overlap with the person button or the light/dark button, in both themes.
  - 320 and 390, top of the page: no overlap.
  - 320 and 390, middle and bottom: rows, fields, buttons and text all scroll under the person
    button. See Deviations and Review fixes.
- **Actions at 1440**, all of which worked:
  - Keep took the row out: 8 rows became 7.
  - Remove opened the Why remove? box. Spam, then Remove, took the row out (7 became 6) and closed the box.
  - Keep removed took the ask out: 1 became 0.
  - Restore took the removed row out: 2 became 1.
  - Show ratings listed 6 rows.

Screenshots, all in the scratchpad and none in the repo:

- `/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/2574caf2-6d41-4dbd-95b5-bd3c870af095/scratchpad/q7r/shots/mod-1440-light-top.png`
  beside `/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/2574caf2-6d41-4dbd-95b5-bd3c870af095/scratchpad/q7r/shots/settings-1440-light.png`
- `/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/2574caf2-6d41-4dbd-95b5-bd3c870af095/scratchpad/q7r/shots/mod-1440-light-middle.png`
- `/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/2574caf2-6d41-4dbd-95b5-bd3c870af095/scratchpad/q7r/shots/mod-1280-light-middle.png`
- `/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/2574caf2-6d41-4dbd-95b5-bd3c870af095/scratchpad/q7r/shots/mod-1440-dark-bottom.png`
- `/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/2574caf2-6d41-4dbd-95b5-bd3c870af095/scratchpad/q7r/shots/mod-390-light-top.png`
- `/private/tmp/claude-501/-Users-swathivallabhaneni-code-pinalert/2574caf2-6d41-4dbd-95b5-bd3c870af095/scratchpad/q7r/shots/act-1440-why-box.png`
- the same folder also holds mod-{320,390,899,900,1280,1440}-{light,dark}-{top,middle,bottom,full}.png
  and settings-1280-light.png.

## Deviations

1. **Phone overlap: the plan's rectangle check fails at 320 and 390, at the middle and bottom of the
   page.** Once the page is scrolled, the person button covers rows and also fields, buttons and
   text: for example the Find a report field and its help line, Keep removed and Restore, the section
   lines, the ask notes and the row text.
   - The button sits in the sticky top wrapper, so it stays at the top right at every scroll position.
   - This was already true before this change, by about the same amount. The old build was measured
     in the review (see Review fixes).
   - The plan asks for phone rows "one per line, full width" and forms "as they are".
   - Keeping the rows clear would take a right gutter of about 60px on a 320px screen. That would break
     the full width rows, so it was not added.
   - The top of the phone page is clear: the title and its line keep their padding for the button.
   - The light/dark button is hidden on the phone, as before.
2. **Named values not on the plan's list.** 380px is the card minimum and 480px is the field cap. Both
   come from the plan's own text, and both are named in the moderate.css header comment.
3. **Two small spacing rules added in the cards** (Rule 2, the owner's "room everywhere" addition). The
   flag notes block now sits --space-12 below the flag counts, and the "What people wrote:" line sits
   --space-sm above the first note. Before this, the `.mod-row p` rule had zeroed that line's margin and
   the parts touched.
4. **The Find a report label is at heading size only on the laptop**, where it is the left column title.
   On the phone it keeps its form label look ("Forms stay as they are").
5. **Forced colours was checked in the stylesheet only, not rendered.** The live look rendered light and
   dark at every size but did not emulate forced colours. The CanvasText hairline rule is in the
   source; the source checks in TestModerateStylesheet keep system colours inside the forced colours
   block.

## Review fixes

One finding: on the phone, once the page is scrolled, the person button covers rows and also fields,
buttons and text. Deviation 1 had said only cards.

- **Confirmed.** WebKit sweep every 20px of scroll, on a filled scratch copy (port 8789, database
  p9_q7r_fix, made up example.com people, dropped afterwards). The counts are row, control and text hits.

  | Width | This build | Old build (b3822aeb code) |
  |-------|------------|---------------------------|
  | 320 touch | 499, 145, 368 | 482, 143, 362 |
  | 390 touch | 394, 93, 307 | 413, 94, 346 |
  | 900 | 0, 0, 0 | 0, 0, 0 |
  | 1440 | 0, 0, 0 | 0, 0, 0 |

  The old build fails the same way, so this did not start here. The laptop inset works.
- **Fixed.** Deviation 1 and the floating buttons result now say what is covered.
- **Skipped: the layout change itself.** It needs the owner. The plan asks for phone rows that are
  "one per line, full width", and also says nothing may sit under the button. Both cannot hold. The
  choices, in plain words:
  - a right margin of about 60px on phone rows, so they all get narrower;
  - a solid strip across the top, so the page scrolls under a bar and not under a floating circle.
    That changes the shared person button header on this page, which by design has no bar behind it;
  - leave it and accept the overlap on the phone.

  Recommendation: the solid strip, because it keeps rows full width. It is a separate quick task for
  the owner to pick, not part of this one.
- **Tests after the review.** `node --test web/*.mjs`: 1748 pass, 0 fail. `go test ./... -p 1
  -count=1` on p9_q7r_fix: 2545 pass, 0 fail, 3 skipped (TestGeocodeLive, TestOfficialLive and
  TestScreeningFixture, which need live keys or network).
