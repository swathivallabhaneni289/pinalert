package web

// Phase 9 round 2 (2026-10-30): the docs handoffs of the first fix round. These
// tests read the shipped docs and the shipped constants, so a doc line cannot
// drift from the code it describes.

import (
	"os"
	"strings"
	"testing"
)

func round2Doc(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile("../docs/" + name)
	if err != nil {
		t.Fatalf("reading docs/%s: %v", name, err)
	}
	return strings.Join(strings.Fields(string(raw)), " ")
}

// TestModerationDocNamesTheProfilePage was
// TestModerationDocNamesTheVisibilityBucketAndTheProfilePage. It pins the note
// that /u/{username} shares the People reads bucket and answers a 429 page, and
// the words "first written" for the restore window (WR-S01).
//
// Amended 2026-12-02 (owner, quick 261202-fal): a removal restores no follow any
// more, so the doc says that and no longer describes a restore window.
//
// Amended 2026-12-01 (owner, quick 261201-jle): the Visibility bucket went with
// the profile switch, so its rate table row and main.go constants are gone and
// the doc must not name them.
func TestModerationDocNamesTheProfilePage(t *testing.T) {
	doc := round2Doc(t, "MODERATION.md")
	main, err := os.ReadFile("../cmd/server/main.go")
	if err != nil {
		t.Fatalf("reading cmd/server/main.go: %v", err)
	}
	for _, gone := range []string{"visibilityBurst", "visibilityEvery"} {
		if strings.Contains(string(main), gone) || strings.Contains(doc, gone) {
			t.Errorf("%s is still named in cmd/server/main.go or docs/MODERATION.md", gone)
		}
	}
	if strings.Contains(doc, "rate_visibility") {
		t.Error("docs/MODERATION.md still names the rate_visibility field")
	}
	for _, want := range []string{
		"Phase 9 added four people rows; three remain.",
		"The profile page `/u/{username}` takes its token from the People reads bucket",
		"the page answers a 429 page with Retry-After, never JSON",
		"A removal touches no follow.",
		"those old tag_lost follows now stay ended",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("docs/MODERATION.md lacks %q", want)
		}
	}
	if strings.Contains(doc, "since the earliest removed rating was first written are restored") {
		t.Error("docs/MODERATION.md still describes the tag_lost restore window")
	}
}

// TestDocsSayAProfileBlursFinishedRescueAtPrecisionFive pins that no doc sends a
// finished Rescue report on a profile through the precision 6 blur (IN-T01).
func TestDocsSayAProfileBlursFinishedRescueAtPrecisionFive(t *testing.T) {
	trust := round2Doc(t, "TRUST-MODEL.md")
	for _, want := range []string{
		"a finished Rescue report is blurred the same way and shows no text (it takes the precision 5 cell too",
		"Phase 9's followable profile does not use that function",
		"through `CoarsenFinishedForProfile`",
		"A person's profile does not use this blur",
	} {
		if !strings.Contains(trust, want) {
			t.Errorf("docs/TRUST-MODEL.md lacks %q", want)
		}
	}
	if strings.Contains(trust, "Phase 9's followable profiles show finished reports, so they call `CoarsenFinishedRescue`") {
		t.Error("docs/TRUST-MODEL.md still sends profiles through CoarsenFinishedRescue")
	}
	for _, name := range []string{"MODERATION.md", "PUSH.md"} {
		doc := round2Doc(t, name)
		for _, bad := range []string{"CoarsenFinishedRescue", "precision 6 cell"} {
			if strings.Contains(doc, bad) {
				t.Errorf("docs/%s mentions %q; a profile's finished Rescue report is at precision 5", name, bad)
			}
		}
	}
}
