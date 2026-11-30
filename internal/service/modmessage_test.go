package service

// modmessage_test.go proves the pure parts of quick 261127-kn7 with no
// database: the message rule, the bell row pick and the own kind actions.

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestKn7CleanModeratorMessage(t *testing.T) {
	for name, raw := range map[string]string{"blank": "", "spaces": "   \n\t ", "joiners only": "‍‌ ‍"} {
		got, err := CleanModeratorMessage(raw)
		if err != nil || got != "" {
			t.Errorf("%s: %q %v, want no message and no error", name, got, err)
		}
	}
	if got, err := CleanModeratorMessage("  Line one\r\nLine two  "); err != nil || got != "Line one\nLine two" {
		t.Errorf("CRLF: %q %v, want LF and trimmed", got, err)
	}
	emoji := strings.Repeat("\U0001F30A", 280)
	if got, err := CleanModeratorMessage(emoji); err != nil || got != emoji {
		t.Errorf("280 emoji: %v, want accepted", err)
	}
	if _, err := CleanModeratorMessage(strings.Repeat("a", 281)); !errors.Is(err, ErrModMessageTooLong) {
		t.Errorf("281: %v, want ErrModMessageTooLong", err)
	}
	for name, raw := range map[string]string{"control": "bad\x07bell", "direction override": "abc‮def"} {
		if _, err := CleanModeratorMessage(raw); !errors.Is(err, ErrModMessageCharacters) {
			t.Errorf("%s: %v, want ErrModMessageCharacters", name, err)
		}
	}
	if ModeratorMessageMaxRunes != 280 {
		t.Errorf("ModeratorMessageMaxRunes = %d, want 280", ModeratorMessageMaxRunes)
	}
}

func TestKn7ScreenModeratorMessage(t *testing.T) {
	ctx := context.Background()
	msg, screen, err := screenModeratorMessage(ctx, nil, " ")
	if msg != nil || screen != nil || err != nil {
		t.Errorf("no message: %v %v %v, want nil, nil, nil", msg, screen, err)
	}
	msg, screen, err = screenModeratorMessage(ctx, nil, " Some words ")
	if err != nil || msg == nil || *msg != "Some words" || screen == nil || *screen != ModMessageScreenClear {
		t.Errorf("nil screener: %v %v %v, want the words as clear", msg, screen, err)
	}
	if _, _, err := screenModeratorMessage(ctx, nil, strings.Repeat("a", 281)); !errors.Is(err, ErrModMessageTooLong) {
		t.Errorf("281 letters: %v", err)
	}
}

func TestKn7PickRowMessage(t *testing.T) {
	at := time.Date(2026, 11, 27, 10, 0, 0, 123000, time.UTC)
	rows := []decisionMessage{
		{ReportID: 1, Action: ModerationActionRemove, At: at, Message: "The words."},
		{ReportID: 1, Action: ModerationActionKeep, At: at.Add(-time.Hour), Message: ""},
		{ReportID: 2, Action: ModerationActionRemove, At: at, Message: "Other report."},
	}
	if got := pickRowMessage(rows, 1, ModerationActionRemove, at); got != "The words." {
		t.Errorf("equal time, action and report: %q", got)
	}
	if got := pickRowMessage(rows, 1, ModerationActionRemove, at.Add(time.Microsecond)); got != "" {
		t.Errorf("one microsecond apart: %q, want none", got)
	}
	if got := pickRowMessage(rows, 1, ModerationActionRestore, at); got != "" {
		t.Errorf("another action: %q, want none", got)
	}
	if got := pickRowMessage(rows, 3, ModerationActionRemove, at); got != "" {
		t.Errorf("another report: %q, want none", got)
	}
	if got := pickRowMessage(rows, 1, ModerationActionKeep, at.Add(-time.Hour)); got != "" {
		t.Errorf("a decision with no message: %q, want none", got)
	}
}

func TestKn7OwnKindActions(t *testing.T) {
	want := map[UpdateKind]string{
		UpdateOwnShown: "keep", UpdateOwnKept: "keep", UpdateOwnLookedAt: "keep",
		UpdateOwnRemoved: "remove", UpdateOwnRestored: "restore", UpdateOwnStaysRemoved: "keep_removed",
		UpdateOwnCommentKept: "keep", UpdateOwnCommentRemoved: "remove",
		UpdateOwnReview: "", UpdateReachedLive: "", UpdateMore: "",
	}
	for k, w := range want {
		if got := ownKindAction(k); got != w {
			t.Errorf("ownKindAction(%q) = %q, want %q", k, got, w)
		}
	}
	if OwnReportLine(UpdateOwnLookedAt) != "A moderator looked at your report and kept it." {
		t.Errorf("own_looked_at line = %q", OwnReportLine(UpdateOwnLookedAt))
	}
	if OwnCommentLine(UpdateOwnCommentKept) != "A moderator looked at your comment and kept it." ||
		OwnCommentLine(UpdateOwnCommentRemoved) != "A moderator removed your comment." {
		t.Error("the own comment lines changed")
	}
	if ModeratorMessagePrefix != "From a moderator: " {
		t.Errorf("ModeratorMessagePrefix = %q", ModeratorMessagePrefix)
	}
}

// TestQubPickRowDecision (quick 261127-qub, owner 2026-11-27): the decision a
// row was written by gives its reason and its message under the match rule of
// pickRowMessage, and nothing matches another time, action or report.
func TestQubPickRowDecision(t *testing.T) {
	at := time.Date(2026, 11, 27, 10, 0, 0, 123000, time.UTC)
	rows := []decisionMessage{
		{ReportID: 1, Action: ModerationActionRemove, At: at, Message: "The words.", Reason: RemovalSpam},
		{ReportID: 1, Action: ModerationActionKeep, At: at.Add(-time.Hour)},
	}
	if d, ok := pickRowDecision(rows, 1, ModerationActionRemove, at); !ok || d.Reason != RemovalSpam || d.Message != "The words." {
		t.Errorf("the match = %+v %v, want spam and the words", d, ok)
	}
	if d, ok := pickRowDecision(rows, 1, ModerationActionKeep, at.Add(-time.Hour)); !ok || d.Reason != "" || d.Message != "" {
		t.Errorf("the Keep = %+v %v, want no reason and no words", d, ok)
	}
	for name, got := range map[string]bool{
		"another time": func() bool {
			_, ok := pickRowDecision(rows, 1, ModerationActionRemove, at.Add(time.Microsecond))
			return ok
		}(),
		"another action": func() bool { _, ok := pickRowDecision(rows, 1, ModerationActionRestore, at); return ok }(),
		"another report": func() bool { _, ok := pickRowDecision(rows, 2, ModerationActionRemove, at); return ok }(),
	} {
		if got {
			t.Errorf("%s matched", name)
		}
	}
}

// TestModMessageHasWords is quick 261130-vb9 (owner 2026-11-30, "yes it should
// have a written"): a Remove with reason Other needs a message with at least one
// visible character, the same rule as a flag note's (flagNoteHasWords).
func TestModMessageHasWords(t *testing.T) {
	for _, s := range []string{"", "   ", "​", "́", "\n\t"} {
		if ModMessageHasWords(s) {
			t.Errorf("ModMessageHasWords(%q) = true, want false", s)
		}
	}
	for _, s := range []string{"a", "!", "వరద", "\U0001F30A"} {
		if !ModMessageHasWords(s) {
			t.Errorf("ModMessageHasWords(%q) = false, want true", s)
		}
	}
	if ModMessageNeededMessage != "Write why you removed it." {
		t.Errorf("ModMessageNeededMessage = %q", ModMessageNeededMessage)
	}
}
