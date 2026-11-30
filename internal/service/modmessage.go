// modmessage.go is the moderator's optional message on a decision (quick
// 261127-kn7, owner 2026-11-27: "maybe we should also add text box like a
// comment section to this reports so the moderator can answer them", then
// "yes do both", and a message on every decision).
//
// One short message per decision, not a chat. It is the moderator's own words
// for the person who posted the report or wrote the comment, and moderators
// read it in History. It follows the comment text rule (CleanCommentBody) and
// the abuse screen comments get (ScreenAbuse); a refused message changes
// nothing. It reaches that person in the bell, the full updates list and the
// review ask box, marked with ModeratorMessagePrefix and never with a
// moderator's name, and never on a phone.
package service

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ModeratorMessageMaxRunes is the longest message, in code points, the same as
// a comment.
const ModeratorMessageMaxRunes = CommentMaxRunes

// ModeratorMessagePrefix comes before the moderator's words wherever the
// person sees them. web/static/js/updates.js holds the same literal once.
const ModeratorMessagePrefix = "From a moderator: "

// The two server messages of a message the rules refuse.
const (
	// ModMessageTooLongMessage answers a message over ModeratorMessageMaxRunes.
	ModMessageTooLongMessage = "A message can be up to 280 letters."
	// ModMessageCharactersMessage answers a message with characters the
	// comment rule refuses.
	ModMessageCharactersMessage = "This message has characters that can't be sent."
	// ModMessageNeededMessage answers a Remove with reason Other and no
	// visible character in its message (quick 261130-vb9, owner 2026-11-30:
	// "yes it should have a written").
	ModMessageNeededMessage = "Write why you removed it."
)

// ModMessageHasWords reports whether a moderator's message has at least one
// visible character: a letter, a number, a punctuation mark or a symbol. It is
// the flag note rule (flagNoteHasWords, quick 261130-kns), word for word, so a
// message of spaces or zero width characters is no message (quick 261130-vb9).
func ModMessageHasWords(s string) bool {
	return flagNoteHasWords(s)
}

// The word check results stored with a message.
const (
	ModMessageScreenClear      = "clear"
	ModMessageScreenBorderline = "borderline"
	ModMessageScreenUnfinished = "unfinished"
)

var (
	// ErrModMessageTooLong is a message over ModeratorMessageMaxRunes.
	ErrModMessageTooLong = errors.New("service: moderator message is too long")
	// ErrModMessageCharacters is a message holding a control character, an
	// invisible or direction format character, or a misplaced joiner.
	ErrModMessageCharacters = errors.New("service: moderator message has characters that cannot be sent")
	// ErrModMessageRejected is matched by ModMessageRejectedError.
	ErrModMessageRejected = errors.New("service: moderator message rejected by the word check")
)

// ModMessageRejectedError is a message the abuse screen refused. Nothing is
// written. RejectMessage(Reason) is the sentence to show, the same sentences
// comments get.
type ModMessageRejectedError struct {
	Reason RejectReason
}

func (e ModMessageRejectedError) Error() string {
	return fmt.Sprintf("service: moderator message rejected (%s)", e.Reason)
}

// Unwrap lets errors.Is(err, ErrModMessageRejected) match.
func (e ModMessageRejectedError) Unwrap() error {
	return ErrModMessageRejected
}

// CleanModeratorMessage returns the message ready to store under the comment
// text rule, "" for no message (blank, spaces or joiners only), or
// ErrModMessageTooLong or ErrModMessageCharacters.
func CleanModeratorMessage(raw string) (string, error) {
	s, err := CleanCommentBody(raw)
	switch {
	case err == nil:
		return s, nil
	case errors.Is(err, ErrCommentEmpty):
		return "", nil
	case errors.Is(err, ErrCommentTooLong):
		return "", ErrModMessageTooLong
	case errors.Is(err, ErrCommentCharacters):
		return "", ErrModMessageCharacters
	default:
		return "", err
	}
}

// screenModeratorMessage cleans raw and runs the abuse screen on it, before
// any decision transaction so the screen never runs under row locks. No
// message gives nil, nil and no screen call. A refused message is
// ModMessageRejectedError. A nil screener passes everything as clear.
func screenModeratorMessage(ctx context.Context, sc TextScreener, raw string) (message, screen *string, err error) {
	clean, err := CleanModeratorMessage(raw)
	if err != nil {
		return nil, nil, err
	}
	if clean == "" {
		return nil, nil, nil
	}
	check := ScreenAbuse(ctx, sc, clean)
	word := ModMessageScreenClear
	switch check.Outcome {
	case TextRejected:
		return nil, nil, ModMessageRejectedError{Reason: check.Reason}
	case TextBorderline:
		word = ModMessageScreenBorderline
	case TextUnfinished:
		word = ModMessageScreenUnfinished
	}
	return &clean, &word, nil
}

// WithModerationScreener sets the abuse screen the report decisions use for
// the moderator's message, the one comments use. A nil screener passes
// everything.
func WithModerationScreener(sc TextScreener) ModerationOption {
	return func(s *ModerationService) { s.screener = sc }
}

// CommentModerationOption configures a CommentModerationService.
type CommentModerationOption func(*CommentModerationService)

// WithCommentModerationScreener sets the abuse screen the comment decisions
// use for the moderator's message.
func WithCommentModerationScreener(sc TextScreener) CommentModerationOption {
	return func(s *CommentModerationService) { s.screener = sc }
}

// decisionMessage is one moderator decision as the bell reads it, from
// ModeratorMessagesForReports or CommentModeratorMessagesForAccount. Message
// is "" when the decision has none. Amended 2026-11-27 (owner, quick
// 261127-qub): Reason is the reason of a comment Remove, "" for any other
// decision, for a Remove made before 00030 and for every report decision.
type decisionMessage struct {
	ReportID int64
	Action   string
	At       time.Time
	Message  string
	Reason   RemovalReason
}

// pickRowMessage is the message an own bell row shows: the message of the
// decision on reportID whose action is action and whose time equals at
// exactly. The decision, its message and the bell row are written in one
// transaction, so they share one now(); a row the late text check wrote, or a
// row a later decision moved, never matches an older decision. "" when no
// decision matches or the matching one has no message.
func pickRowMessage(rows []decisionMessage, reportID int64, action string, at time.Time) string {
	d, _ := pickRowDecision(rows, reportID, action, at)
	return d.Message
}

// pickRowDecision is the decision an own bell row was written by (quick
// 261127-qub), under the same match rule as pickRowMessage, and false when
// none matches.
func pickRowDecision(rows []decisionMessage, reportID int64, action string, at time.Time) (decisionMessage, bool) {
	for _, r := range rows {
		if r.ReportID == reportID && r.Action == action && r.At.Equal(at) {
			return r, true
		}
	}
	return decisionMessage{}, false
}
