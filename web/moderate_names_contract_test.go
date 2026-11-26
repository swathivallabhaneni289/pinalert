package web

// moderate_names_contract_test.go pins quick 261126-w3y (owner 2026-11-26,
// "yeah do both") in the source of moderate.js: the one item view of a report
// and of a comment draws "Posted by" and "Flagged by" through one helper, as
// text only, and no card function reads the names. The drawing itself runs in
// web/moderate_views_test.mjs (the w3y tests).

import "testing"

// TestW3yPeopleLinesInTheItemViewOnly: the three helpers exist and draw text
// only in the meta style; buildRow and buildCommentRow call them; the card
// functions never mention the names.
func TestW3yPeopleLinesInTheItemViewOnly(t *testing.T) {
	js := p426ReadJS(t)

	posted := jsFunctionBody(t, js, "postedByLine(name)")
	flagged := jsFunctionBody(t, js, "flaggedByLine(names, total)")
	people := jsFunctionBody(t, js, "appendPeopleLines(row, postedBy, flaggedBy, total)")
	p426WantAll(t, "postedByLine", posted, "POSTED_BY_PREFIX")
	p426WantAll(t, "flaggedByLine", flagged, "FLAGGED_BY_PREFIX", "FLAGGERS_MORE_SUFFIX", "FLAGGERS_SHOWN", "toCount(total)")
	p426WantAll(t, "appendPeopleLines", people, "Pinalert.setText(", "'mod-row__meta mod-row__people'",
		"postedByLine(postedBy)", "flaggedByLine(flaggedBy, total)")
	p426WantNone(t, "the people helpers", posted+flagged+people, "innerHTML", "textContent", "createTextNode", "'href'")

	p426WantAll(t, "moderate.js", js, "'Posted by '", "'Flagged by '", "'\\u00a0more'", "FLAGGERS_SHOWN = 3")

	p426WantAll(t, "buildRow", jsFunctionBody(t, js, "buildRow(report, listKey, lists)"),
		"appendPeopleLines(row, report.posted_by, report.flagged_by, (report.flags || {}).total)")
	p426WantAll(t, "buildCommentRow", jsFunctionBody(t, js, "buildCommentRow(item)"),
		"appendPeopleLines(row, item.posted_by, item.flagged_by, item.flags)")

	for _, card := range []string{
		"buildCard(part, id, category, metaWords, age, hidden, signal)",
		"buildReportCard(list, report)",
		"buildCommentCard(item)",
		"signalLine(list, report)",
	} {
		p426WantNone(t, card, jsFunctionBody(t, js, card), "posted_by", "flagged_by", "appendPeopleLines",
			"postedByLine", "flaggedByLine")
	}
}
