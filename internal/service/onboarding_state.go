// onboarding_state.go holds the one predicate that decides whether a signed in
// account has finished the first-time flow (Phase 7.1, D-06, D-08).

package service

import "errors"

// OnboardingState is what the predicate reads. The callers fill it from the
// account row: the terms version the person agreed to, the first-time flow
// flag, and whether each of the three profile fields is present.
//
// Amended 2026-11-24 (owner, quick 261124-v8n): Moderator is true for a
// moderator account, one that passes IsModerator (a password and an address in
// MODERATOR_EMAILS). The callers set it from account.Account.ListedModerator,
// which the gate works out from its own lookup, never from the request. A
// moderator account needs a name only: it has no username and no home area.
type OnboardingState struct {
	TermsVersion string
	FirstRunDone bool
	HasUsername  bool
	HasName      bool
	HasHomeArea  bool
	Moderator    bool
}

// ProfileComplete reports whether the required profile fields are present: a
// username, a name and a home area, or for a moderator account the name alone
// (quick 261124-v8n).
func ProfileComplete(s OnboardingState) bool {
	if s.Moderator {
		return s.HasName
	}
	return s.HasUsername && s.HasName && s.HasHomeArea
}

// OnboardingDone is the one predicate of research section 6. It is true only
// when the account agreed to CurrentTermsVersion, finished the first-time flow
// and has its required profile fields (ProfileComplete).
//
// It is called by api.onboarded (the gate), handlers.WelcomePage,
// api.moderatorSignInHome and AccountService.MarkFirstRunDone. Using one
// function in all of them is what stops an account from looping between / and
// /welcome (research Pitfall 3). /api/ paths keep passing requireOnboarded for
// every account, so a Phase 8 API route that needs a username must check it
// itself.
func OnboardingDone(s OnboardingState) bool {
	return s.TermsVersion == CurrentTermsVersion && s.FirstRunDone && ProfileComplete(s)
}

// ErrProfileIncomplete is returned when the first-time flow is finished
// without the required profile fields.
var ErrProfileIncomplete = errors.New("service: username, name and home area are required")

// ProfileIncompleteMessage is the sentence shown for ErrProfileIncomplete.
const ProfileIncompleteMessage = "Add your username, name and home area."

// ModeratorProfileIncompleteMessage is the sentence shown for
// ErrProfileIncomplete to a moderator account, which needs a name only (quick
// 261124-v8n).
const ModeratorProfileIncompleteMessage = "Add your name."

// ProfileIncompleteMessageFor is the sentence for ErrProfileIncomplete for the
// kind of account.
func ProfileIncompleteMessageFor(moderator bool) string {
	if moderator {
		return ModeratorProfileIncompleteMessage
	}
	return ProfileIncompleteMessage
}
