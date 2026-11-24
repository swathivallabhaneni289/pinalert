package handlers

// welcome_step_v8n_test.go is quick 261124-v8n: the steps and the ending of the
// first time flow for a moderator account and for everyone else, and that the
// page and the gate read the account into the one predicate the same way. No
// database.

import (
	"testing"

	"pinalert/internal/account"
	"pinalert/internal/service"
)

func TestV8nWelcomeStepsForAModerator(t *testing.T) {
	current := service.CurrentTermsVersion
	cases := []struct {
		name      string
		acc       account.Account
		wantStart int
		wantAfter int
	}{
		{"new moderator", account.Account{ListedModerator: true}, 1, 3},
		{"agreed, flow not finished", account.Account{ListedModerator: true, TermsVersion: current}, 3, 3},
		{"older terms, flow not finished", account.Account{ListedModerator: true, TermsVersion: "2020-01-01"}, 1, 3},
		{"current terms, finished, no name", account.Account{ListedModerator: true, TermsVersion: current, FirstRunDone: true}, 3, 3},
		{"older terms, finished before", account.Account{ListedModerator: true, TermsVersion: "2020-01-01", FirstRunDone: true}, 2, 3},
	}
	for _, c := range cases {
		if got := welcomeStartStep(c.acc); got != c.wantStart {
			t.Errorf("%s: start step = %d, want %d", c.name, got, c.wantStart)
		}
		if got := welcomeAfterTermsStep(c.acc); got != c.wantAfter {
			t.Errorf("%s: step after Agree = %d, want %d", c.name, got, c.wantAfter)
		}
	}
	mod := account.Account{ListedModerator: true}
	if got := welcomeStepsFor(mod); len(got) != 3 || got[0] != "Welcome" || got[1] != "Disclaimer and policy" || got[2] != "About you" {
		t.Errorf("moderator steps = %v", got)
	}
	if welcomeAboutStep(mod) != 3 || welcomeLandOn(mod) != ModeratePath {
		t.Errorf("moderator About step %d and ending %q, want 3 and %q", welcomeAboutStep(mod), welcomeLandOn(mod), ModeratePath)
	}
	normal := account.Account{}
	if got := welcomeStepsFor(normal); len(got) != 4 || got[2] != "Your location" {
		t.Errorf("normal steps = %v", got)
	}
	if welcomeAboutStep(normal) != 4 || welcomeLandOn(normal) != "/" {
		t.Errorf("normal About step %d and ending %q, want 4 and /", welcomeAboutStep(normal), welcomeLandOn(normal))
	}
}

func TestV8nWelcomeStateCarriesTheModerator(t *testing.T) {
	mod := account.Account{ListedModerator: true, TermsVersion: service.CurrentTermsVersion, FirstRunDone: true, HasName: true}
	if s := OnboardingStateOf(mod); !s.Moderator || !service.OnboardingDone(s) {
		t.Errorf("a name only moderator must be done through OnboardingStateOf: %+v", s)
	}
	if !service.OnboardingDone(welcomeOnboardingState(mod)) {
		t.Errorf("the page must read the moderator the way the gate does")
	}
	plain := mod
	plain.ListedModerator = false
	if service.OnboardingDone(OnboardingStateOf(plain)) {
		t.Errorf("the same row for a normal account must not be done")
	}
}
