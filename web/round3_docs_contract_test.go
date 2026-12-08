package web

// Phase 9 round 3 (2026-10-30): pins for the doc lines the skeptic fixes changed,
// so a doc line cannot drift from the code it describes.

import (
	"os"
	"strings"
	"testing"
)

// TestTrustModelSaysARefusedCursorStartsTheListAgain pins SK-W02: the doc says
// what the list does with a refused cursor, and the script does it.
//
// Amended 2026-12-08 (owner: "all these should open in a new page instead of
// pop ups"): the list window and people-list.js are gone. The paged lists are
// the Followers and Following pages, so the doc names what
// people-list-page.js does (it starts again from the top quietly, since the
// owner's 2026-12-07 change) and the script is read for it.
func TestTrustModelSaysARefusedCursorStartsTheListAgain(t *testing.T) {
	trust := round2Doc(t, "TRUST-MODEL.md")
	for _, want := range []string{
		"the page reads the rows it already drew again from the top (an empty cursor)",
		"it never sends the dead cursor a second time",
		"a refused cursor reads the rows again from the top, quietly",
	} {
		if !strings.Contains(trust, want) {
			t.Errorf("docs/TRUST-MODEL.md lacks %q", want)
		}
	}
	script, err := os.ReadFile("static/js/people-list-page.js")
	if err != nil {
		t.Fatalf("reading people-list-page.js: %v", err)
	}
	if !strings.Contains(string(script), "return startAgain();") || !strings.Contains(string(script), "step('', 0)") {
		t.Error("people-list-page.js no longer starts the list again on a refused cursor")
	}
	tests, err := os.ReadFile("people_list_page_test.mjs")
	if err != nil {
		t.Fatalf("reading people_list_page_test.mjs: %v", err)
	}
	if !strings.Contains(string(tests), "test('a refused cursor reads the rows again from the top, quietly'") {
		t.Error("the test the doc names is gone from people_list_page_test.mjs")
	}
}

// TestModerationDocHasNoVisibilityBucket replaces
// TestModerationDocSaysWhatTheVisibilityBucketCharges (SK-I02). Amended
// 2026-12-01 (owner, quick 261201-jle): every profile is public, so the
// Visibility bucket and its route are gone, and the doc must not describe what
// the bucket charged.
func TestModerationDocHasNoVisibilityBucket(t *testing.T) {
	doc := round2Doc(t, "MODERATION.md")
	for _, gone := range []string{
		"takes a token for every request that asks for on",
		"takes a token only when the profile goes from off to on",
		"The Visibility row",
	} {
		if strings.Contains(doc, gone) {
			t.Errorf("docs/MODERATION.md still holds %q", gone)
		}
	}
}

// TestTrustModelSaysThePeopleCursorIsSealedAndBound pins SK-W03.
func TestTrustModelSaysThePeopleCursorIsSealedAndBound(t *testing.T) {
	trust := round2Doc(t, "TRUST-MODEL.md")
	for _, want := range []string{
		"The paging cursor is sealed by the server (AES-GCM under a random per process key, with a random nonce each time)",
		"the follow time inside it cannot be read",
		"a cursor issued on one list is refused on any other with the same calm sentence",
	} {
		if !strings.Contains(trust, want) {
			t.Errorf("docs/TRUST-MODEL.md lacks %q", want)
		}
	}
}
