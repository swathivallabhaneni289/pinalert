package service

import (
	"testing"
	"time"
)

// TestComposeProfileSelfNewHasNoSentenceAndNoStars pins the pure composition the
// Demo's practice profile shares with PeopleService.Profile (quick 261208-wsz).
func TestComposeProfileSelfNewHasNoSentenceAndNoStars(t *testing.T) {
	sig := ReporterSignal{Tag: ReporterNew, Label: "New", Sentence: "A new reporter."}
	p := ComposeProfile(ProfileFacts{
		AccountID: 7,
		Username:  "demo_visitor",
		Name:      "Demo visitor",
		CreatedAt: time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC),
		Signal:    sig,
		Self:      true,
	})
	if p.TagSentence != "" {
		t.Errorf("TagSentence = %q, want empty for a New reporter", p.TagSentence)
	}
	if p.StarsNumber != "" || p.StarsLabel != "" {
		t.Errorf("stars = %q / %q, want none", p.StarsNumber, p.StarsLabel)
	}
	if !p.IsSelf {
		t.Error("IsSelf false")
	}
	if p.AccountID() != 7 {
		t.Errorf("AccountID() = %d, want 7", p.AccountID())
	}
	if p.Initial != initialOf("demo_visitor") {
		t.Errorf("Initial = %q", p.Initial)
	}
}

func TestComposeProfileStarsFromOutcome(t *testing.T) {
	score := 72
	sig := ReporterSignal{Tag: ReporterReliable, Label: "Reliable", Sentence: "s", Score: &score}
	p := ComposeProfile(ProfileFacts{Username: "a_b", Signal: sig, Display: OutcomeStars(sig), Followers: 3, Following: 2})
	if want := StarsText(score); p.StarsNumber != want {
		t.Errorf("StarsNumber = %q, want %q", p.StarsNumber, want)
	}
	if p.StarsCount != "" {
		t.Errorf("StarsCount = %q, want empty with no raters", p.StarsCount)
	}
	if p.FollowersCount != 3 || p.FollowingCount != 2 || !p.Reliable {
		t.Errorf("counts or reliable wrong: %+v", p)
	}
	if p.TagSentence != "s" {
		t.Errorf("TagSentence = %q", p.TagSentence)
	}
}

func TestOutcomeStarsPrefersOutcomeScore(t *testing.T) {
	a, b := 40, 80
	if got := OutcomeStars(ReporterSignal{Score: &a, OutcomeScore: &b}); got != &b {
		t.Error("OutcomeScore not preferred")
	}
	if got := OutcomeStars(ReporterSignal{Score: &a}); got != &a {
		t.Error("Score not used")
	}
	if OutcomeStars(ReporterSignal{}) != nil {
		t.Error("want nil")
	}
}
