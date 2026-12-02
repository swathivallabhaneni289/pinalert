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
//
// Amended 2026-11-27 (owner, quick 261127-kcd: the words first, "then who
// reported it and who flagged"): appendPeopleLines fills the who group under
// the item's words, not the row, and its lines carry the class
// mod-row__people only, no longer the meta style.
func TestW3yPeopleLinesInTheItemViewOnly(t *testing.T) {
	js := p426ReadJS(t)

	posted := jsFunctionBody(t, js, "postedByLine(name)")
	flagged := jsFunctionBody(t, js, "flaggedByLine(names, total)")
	people := jsFunctionBody(t, js, "appendPeopleLines(holder, postedBy, flaggedBy, total)")
	p426WantAll(t, "postedByLine", posted, "POSTED_BY_PREFIX")
	p426WantAll(t, "flaggedByLine", flagged, "FLAGGED_BY_PREFIX", "FLAGGERS_MORE_SUFFIX", "FLAGGERS_SHOWN", "toCount(total)")
	p426WantAll(t, "appendPeopleLines", people, "Pinalert.setText(", "'mod-row__people'",
		"postedByLine(postedBy)", "flaggedByLine(flaggedBy, total)", "holder.appendChild(line)")
	p426WantNone(t, "appendPeopleLines", people, "mod-row__meta")
	p426WantNone(t, "the people helpers", posted+flagged+people, "innerHTML", "textContent", "createTextNode", "'href'")

	p426WantAll(t, "moderate.js", js, "'Posted by '", "'Flagged by '", "'\\u00a0more'", "FLAGGERS_SHOWN = 3")

	// Amended 2026-11-27 (owner, quick 261127-kn7): buildRow takes opts.
	p426WantAll(t, "buildRow", jsFunctionBody(t, js, "buildRow(report, listKey, lists, opts)"),
		"appendPeopleLines(who, report.posted_by, report.flagged_by, (report.flags || {}).total)")
	// Amended 2026-12-02 (owner, quick 261202-mci): a comment item says by and
	// the name in its by line, in the who group, and Flagged by under it.
	p426WantAll(t, "buildCommentRow", jsFunctionBody(t, js, "buildCommentRow(item)"),
		"buildByline(item.posted_by, item.at, ", "appendPeopleLines(who, '', item.flagged_by, item.flags)")
	p426WantAll(t, "buildByline", jsFunctionBody(t, js, "buildByline(name, at, state)"), "BY_PREFIX", "Pinalert.setText(",
		"Pinalert.relativeTime(at)")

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
