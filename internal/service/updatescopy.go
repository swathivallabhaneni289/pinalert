// updatescopy.go is the one home of the words of an update (plan 03.2-02).
// Every word an update shows is written here or comes from the trust object at
// read time; nothing is stored. An update carries no description beyond the
// report's first line, no place name, no coordinate and no account (D-15 as
// amended by the owner's Q1 answer of 2026-10-18: rows show the report's first
// line, and only through the Rescue blur in ReportFirstLine). Every string is
// built from the constants in this file and integers, so no report text enters
// an event line, and no line is built from a time, so two reads a moment apart
// stay equal.
//
// Amended 2026-12-07 (owner: "maybe say this user commented. like how Instagram
// deals with these"; quick 261207-niy): the first line of a comment or reply
// row may now name a person. The name is read at read time from the accounts
// table (BellRowPeople), never stored, and only for a person the reader may see
// named (NamedCommentLine).

package service

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	// UnavailableLine is line 1 of a row whose report was held, removed or has
	// gone since the update was made. The list builder (plan 03) uses it, so an
	// update never leaks what the feed now withholds (Pitfall 9). Since quick
	// 261207-sz9 (owner, 2026-12-07: "i think the notifications if they're no
	// longer available they should disappear") a row about a report that has
	// ended leaves the list instead, so this line is left for a follow note whose
	// person can no longer be named.
	UnavailableLine = "This report is no longer available"
	// UnconfirmedLine is the trust line of a Reliable reporter note while the
	// report is active and not confirmed by people (owner amendment
	// 2026-10-18).
	UnconfirmedLine = "Not confirmed yet."
)

// EventLine is the first line of an update row for an event kind (UI-SPEC A3).
// The disputed line replaces D-15's older Hidden by disputes wording: since Phase 3.4 a
// disputed report is not hidden, it sits at the bottom of All marked Disputed.
// The rolled up marker and any unknown kind have no event line.
//
// Amended 2026-12-07 (owner: "maybe say this user commented. like how Instagram
// deals with these"; quick 261207-niy): the two comment lines are now the
// fallback, used when nobody behind the row may be named (NamedCommentLine).
// The like row (comment_liked, quick 261207-niy) has no line here: it always
// needs a name, so it is never shown without one.
func EventLine(k UpdateKind) string {
	switch k {
	case UpdateReachedLive:
		return "Now confirmed"
	case UpdateHidden:
		return "Now disputed"
	case UpdateResolved:
		return "Marked resolved"
	case UpdateFading:
		return "Fades in about an hour"
	case UpdateReliableNearby:
		return "Reported nearby by a Reliable reporter."
	case UpdateCommentOnYours:
		return "New comment on your report"
	case UpdateReplyToYours:
		return "New reply to your comment"
	case UpdateFollowedPosted:
		// The follow note's line names the person, and the row stores no name:
		// the list builder builds the line with FollowedPostedLine and the
		// username it reads then (Phase 9, D-09). A username shows only when its
		// screen is clear, so this function, which knows no username, has no
		// line of its own for the kind.
		return ""
	default:
		return ""
	}
}

// The lines of the rows about the reader's own report (quick 261117-vvb,
// owner 2026-11-17). Each row is this line and its time, never a trust line,
// and never reads as no longer available.
//
// Amended 2026-11-20 (quick 261120-w7m, owner on the Phase 4 flag check: "show
// which report it is, because they're gonna be multiple reports"): while the
// report still exists and the reader is its author, the row also carries the
// report's first line, category, severity and area, whatever its moderation
// state (the list builder fills them; a finished Rescue report still shows no
// line and no area). A report that is gone reads as this one line only.
//
// OwnReviewLine is written only by the flag hide (internal/service/flag.go,
// three places flagged the report), so it says why: people flagged it.
const (
	OwnShownLine   = "Your report passed the text check and is now showing."
	OwnReviewLine  = "Your report is hidden while it's reviewed, because people flagged it."
	OwnKeptLine    = "Your report is showing again. Sorry for the wait."
	OwnRemovedLine = "Your report was removed after review."
	// The two rows of quick 261118-rz6 (owner 2026-11-18).
	OwnRestoredLine     = "Your report is back."
	OwnStaysRemovedLine = "Your report stays removed."
	// The three rows of quick 261127-kn7 (owner 2026-11-27), written only when
	// the decision carries a moderator's message.
	OwnLookedAtLine       = "A moderator looked at your report and kept it."
	OwnCommentKeptLine    = "A moderator looked at your comment and kept it."
	OwnCommentRemovedLine = "A moderator removed your comment."
	// Owner 2026-12-08 ("yes" to a Restore of a removed comment): the row of
	// every comment Restore.
	OwnCommentRestoredLine = "A moderator restored your comment."
)

// OwnReportLine is the one line of a row about the reader's own report, and
// the empty string for any other kind.
func OwnReportLine(k UpdateKind) string {
	switch k {
	case UpdateOwnShown:
		return OwnShownLine
	case UpdateOwnReview:
		return OwnReviewLine
	case UpdateOwnKept:
		return OwnKeptLine
	case UpdateOwnRemoved:
		return OwnRemovedLine
	case UpdateOwnRestored:
		return OwnRestoredLine
	case UpdateOwnStaysRemoved:
		return OwnStaysRemovedLine
	case UpdateOwnLookedAt:
		return OwnLookedAtLine
	}
	return ""
}

// OwnCommentLine is the one line of a row about the reader's own comment
// (quick 261127-kn7), and the empty string for any other kind.
func OwnCommentLine(k UpdateKind) string {
	switch k {
	case UpdateOwnCommentKept:
		return OwnCommentKeptLine
	case UpdateOwnCommentRemoved:
		return OwnCommentRemovedLine
	case UpdateOwnCommentRestored:
		return OwnCommentRestoredLine
	}
	return ""
}

// NewFollowerLine is the one line of the follower row: the follower's public
// username, a space and the locked words, with no trailing period (quick
// 261207-imq, owner 2026-12-07: "testingg started following you"). The caller
// passes a username only when its screen is clear.
func NewFollowerLine(username string) string {
	return username + " started following you"
}

// NamedCommentLine is line 1 of a comment or reply row that names a person
// (quick 261207-niy, owner 2026-12-07: "maybe say this user commented. like how
// Instagram deals with these"). The locked words, with no trailing period:
// "{username} commented on your report", "{username} replied to your comment",
// and with more than one person "{username} and 1 other ..." or "{username} and
// N others ...", and the like row "{username} liked your comment" in the same
// pattern. others is the number of people besides the one named; a
// negative number counts as 0. It answers "" for an empty username or any other
// kind, so the caller keeps EventLine's words then. The caller passes a username
// only when the reader may see that person named.
func NamedCommentLine(k UpdateKind, username string, others int) string {
	var verb string
	switch k {
	case UpdateCommentOnYours:
		verb = "commented on your report"
	case UpdateReplyToYours:
		verb = "replied to your comment"
	case UpdateCommentLiked:
		// Quick 261207-niy (owner: "it should just say liked your comment").
		verb = "liked your comment"
	default:
		return ""
	}
	if username == "" {
		return ""
	}
	switch {
	case others <= 0:
	case others == 1:
		username += " and 1 other"
	default:
		username += " and " + strconv.Itoa(others) + " others"
	}
	return username + " " + verb
}

// FollowedPostedLine is line 1 of a follow note: "{username} posted a report."
// (Phase 9, D-09, UI-SPEC 2a). The caller passes a username only when its
// screen is clear.
func FollowedPostedLine(username string) string {
	return username + " posted a report."
}

// FollowedPostedDetail is line 2 of a follow note: "{Category}, {Severity}."
// (Phase 9, D-09, UI-SPEC 2a). Both words are the page's own words, built by
// the caller from the report's current facts.
func FollowedPostedDetail(category, severity string) string {
	return category + ", " + severity + "."
}

// UpdateTrustLine is line 3 of an update row (UI-SPEC A3 line 3). It is chosen
// at read time from the current trust object and view, and nothing about it is
// stored (D-15), so a count can never be stale. For the Reliable reporter note
// the owner amendment of 2026-10-18 applies: the note comes at posting, so the
// same row reads "Not confirmed yet." while the report is active and not
// confirmed by people, and reads the confirmed sentence once people nearby
// confirm it. The list builder shows UnavailableLine instead once the report is
// held, removed or gone, so this function never has to explain a withheld one.
//
// For every event kind the line is non empty, because the confirmed sentence
// is non empty for any count. The rolled up marker and an unknown kind have no
// trust line.
func UpdateTrustLine(k UpdateKind, t Trust, view FeedView, confirmedByPeople bool) string {
	switch k {
	case UpdateReliableNearby, UpdateFollowedPosted:
		// The follow note reads exactly like the Reliable reporter note: both
		// come at posting, so both say Not confirmed yet. until people nearby
		// confirm the report (Phase 9, D-09, UI-SPEC 2a).
		switch view {
		case FeedViewActive:
			if confirmedByPeople {
				return t.ConfirmedSentence
			}
			return UnconfirmedLine
		case FeedViewDisputed:
			return t.DisputedSentence
		default:
			return leadOrConfirmed(t)
		}
	case UpdateHidden:
		return t.DisputedSentence
	case UpdateReachedLive, UpdateCommentOnYours, UpdateReplyToYours, UpdateCommentLiked:
		// A comment row answers the report's trust now, the same line a
		// reached_live row answers (Phase 8, D-16): the row never repeats the
		// comment's words.
		return t.ConfirmedSentence
	case UpdateResolved, UpdateFading:
		return leadOrConfirmed(t)
	default:
		return ""
	}
}

// leadOrConfirmed is the lead sentence when the trust object has one and the
// confirmed sentence otherwise.
func leadOrConfirmed(t Trust) string {
	if t.LeadSentence != "" {
		return t.LeadSentence
	}
	return t.ConfirmedSentence
}

// MoreLine is the text of the rolled up row of D-16: "And 1 more change" and
// "And N more changes".
func MoreLine(n int) string {
	if n == 1 {
		return "And 1 more change"
	}
	return "And " + strconv.Itoa(n) + " more changes"
}

// ReportFirstLine is the first line of a report's description, trimmed and cut
// to ReportLineMaxRunes runes. It is the one place an update reads report
// text. The text comes only through CoarsenFinishedRescue, so a finished Rescue
// report shows no text (D-23, D-28), and an unfinished one and every other
// category show the line. If the owner's Q1 answer changes to no, the list
// builder in plan 03 stops filling the field; nothing changes here.
func ReportFirstLine(r Report, finished bool) string {
	coarse, _ := CoarsenFinishedRescue(r, finished, nil)
	text := strings.TrimSpace(coarse.Description)
	if i := strings.IndexAny(text, "\r\n"); i >= 0 {
		text = text[:i]
	}
	text = strings.TrimSpace(text)
	if utf8.RuneCountInString(text) <= ReportLineMaxRunes {
		return text
	}
	runes := []rune(text)
	return string(runes[:ReportLineMaxRunes])
}
