package web

// Phase 8 review fixes, round 2 (08-REVIEW-FIX-SKEPTIC.md): pins for the
// written words the skeptic pass found untrue.

import (
	"strings"
	"testing"
)

// TestTrustModelSharingPageFields (SK-02): the public page shows the What is
// happening pick for a Critical report (share.go sets Happening), and its one
// sentence names how many people confirmed the report (ConfirmedSentence), so
// TRUST-MODEL's Sharing bullet must list the pick and must not say the page
// has no trust facts at all. SETUP.md and the Policy already say so.
//
// Amended 2026-12-09 (owner, quick 261210-009): the setup text moved to SETUP.md, so this points there.
func TestTrustModelSharingPageFields(t *testing.T) {
	doc := strings.Join(strings.Fields(r08tReadRepo(t, "../docs/TRUST-MODEL.md")), " ")
	if strings.Contains(doc, "a username, a comment or the trust facts") {
		t.Errorf("TRUST-MODEL.md says the public page has no trust facts; its sentence names the confirmation count")
	}
	// Amended 2026-10-29 (round 3, SK2-04): the sentence names the confirm
	// count only for a confirmed report; an Ended, Resolved or unconfirmed one
	// names none, so the doc must not promise a number for every state.
	if strings.Contains(doc, "(the sentence names how many people nearby confirmed it;") {
		t.Errorf("TRUST-MODEL.md says the sentence always names the confirm count; only a confirmed report's does")
	}
	r08tMust(t, "TRUST-MODEL.md", doc,
		"the severity, the What is happening pick for a Critical report, and when it was posted and ended",
		"a comment, or the trust details beyond the one sentence (for a confirmed report the sentence names how many people nearby confirmed it; the cells, the votes and the scores are never shown)",
		"(`TestSharePageShowsOnlyAllowedFields`)")
	// Amended 2026-11-27 (owner, quick 261127-sji): the page shows the
	// reporter's words, so the Sharing bullet no longer lists them among the
	// fields the page lacks, and it carries the dated note.
	if strings.Contains(doc, "It has no field for the reporter's words") {
		t.Errorf("TRUST-MODEL.md says the public page has no field for the reporter's words; it shows them")
	}
	r08tMust(t, "TRUST-MODEL.md", doc,
		"Amended 2026-11-27 (owner, quick 261127-sji): the page shows the reporter's words")
}
