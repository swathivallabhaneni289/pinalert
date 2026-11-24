package service

// onboarding_state_v8n_test.go is quick 261124-v8n (owner 2026-11-24, "i think
// it should just ask for name"): the one onboarding rule for both kinds of
// account. No database.

import (
	"strings"
	"testing"
)

func TestV8nOnboardingRuleForBothKinds(t *testing.T) {
	done := func(s OnboardingState) OnboardingState {
		s.TermsVersion = CurrentTermsVersion
		s.FirstRunDone = true
		return s
	}
	cases := []struct {
		name string
		s    OnboardingState
		want bool
	}{
		{"moderator with a name only", done(OnboardingState{Moderator: true, HasName: true}), true},
		{"moderator with all three", done(OnboardingState{Moderator: true, HasName: true, HasUsername: true, HasHomeArea: true}), true},
		{"moderator with no name", done(OnboardingState{Moderator: true, HasUsername: true, HasHomeArea: true}), false},
		{"moderator with nothing", done(OnboardingState{Moderator: true}), false},
		{"moderator on older terms", OnboardingState{Moderator: true, HasName: true, TermsVersion: "2020-01-01", FirstRunDone: true}, false},
		{"moderator with the flow not finished", OnboardingState{Moderator: true, HasName: true, TermsVersion: CurrentTermsVersion}, false},
		{"normal account with a name only", done(OnboardingState{HasName: true}), false},
		{"normal account with no home area", done(OnboardingState{HasName: true, HasUsername: true}), false},
		{"normal account with all three", done(OnboardingState{HasName: true, HasUsername: true, HasHomeArea: true}), true},
	}
	for _, c := range cases {
		if got := OnboardingDone(c.s); got != c.want {
			t.Errorf("%s: OnboardingDone(%+v) = %v, want %v", c.name, c.s, got, c.want)
		}
	}
	if !ProfileComplete(OnboardingState{Moderator: true, HasName: true}) || ProfileComplete(OnboardingState{HasName: true}) {
		t.Errorf("ProfileComplete must ask a moderator for the name only and everyone else for all three")
	}
}

func TestV8nProfileIncompleteSentences(t *testing.T) {
	if got := ProfileIncompleteMessageFor(true); got != "Add your name." {
		t.Errorf("moderator sentence = %q", got)
	}
	if got := ProfileIncompleteMessageFor(false); got != ProfileIncompleteMessage {
		t.Errorf("normal sentence = %q, want %q", got, ProfileIncompleteMessage)
	}
	for _, s := range []string{ModeratorProfileIncompleteMessage, ProfileIncompleteMessage} {
		if strings.ContainsRune(s, rune(0x2014)) || strings.ContainsRune(s, rune(0x2013)) {
			t.Errorf("%q contains a dash character", s)
		}
	}
}
