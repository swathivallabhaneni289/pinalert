package handlers

import (
	"sort"
	"strconv"
	"time"

	"pinalert/internal/service"
)

// The parts of My activity (Phase 3.4, D-18, UI-SPEC Surface 3). The keys are
// the only part values the page accepts from the address, matched exactly and
// case sensitively, so a hand typed or hostile value can never reach a link or
// a class name (T-34-30).
//
// Amended 2026-11-17 (quick 261117-vuf, owner, 7.1 UAT: "can we like shorten
// those names", "You'll see the post twice, right?"): Posted left, because your
// posts are on your profile. The list shows three parts, Confirmed, Disputed and
// Ended. Updates is no longer a part of the list: it is the screen the bell's
// "See all updates" opens (/profile?part=updates), drawn alone.
//
// Amended 2026-12-07 (quick 261207-wgp, owner: "just add the updates to my
// activity now"): Updates is a part of the list and the laptop stack again,
// first, so the list shows four parts. The bell's screen is unchanged. Posted
// stays gone.
const (
	activityPartUpdates   = "updates"
	activityPartConfirmed = "confirmed"
	activityPartDisputed  = "disputed"
	activityPartResolved  = "resolved"
	activityPartEnded     = "ended"
)

// The old six tab values of quick task 261013-wm5. They are read only aliases
// now: a bookmark with one of them lands on the part that holds the same cards
// (D-18). All, resolved and not-resolved have no part of their own and land on
// the list. Amended 2026-11-17 (quick 261117-vuf): posts held the posts, whose
// part left, so it lands on the list too.
const (
	activityTabVotes    = "votes"
	activityTabDisputes = "disputes"
)

// Card kinds. The kind picks the tag, the action phrase, the icon and the
// event colour of one card, and the part the card is listed in. Amended
// 2026-11-17 (quick 261117-vuf): the post kind left with Posted.
const (
	activityKindVote    = "vote"
	activityKindDispute = "dispute"
	activityKindResolve = "resolve"
)

// The status words of a report row (UI-SPEC P34-C12). The two moderation words
// are the Phase 4 words and are kept as they were built.
const (
	statusOngoing  = "Ongoing"
	statusResolved = "Resolved"
	statusDisputed = "Disputed"
	statusExpired  = "Expired"
	statusHeld     = "Waiting for a text check"
	statusRemoved  = "Removed after review"
)

// activityPartSpec is one part's fixed words: its key, its name, the hub icon
// (the file name without .svg) and the plain words its empty state shows.
// Amended 2026-12-09 (owner: "you can remove lines - Reports you said are
// true. and similar ones"): the one line under each part's title is gone.
type activityPartSpec struct {
	Key        string
	Name       string
	Icon       string
	EmptyTitle string
	EmptyText  string
}

// activityPartSpecs lists the parts in the order buildActivityPage builds them
// (D-18). Amended 2026-11-17 (quick 261117-vuf): Posted left and the names are
// one word each. Updates stays first here so its screen can still be built and
// filled. Amended 2026-12-07 (quick 261207-wgp): it is first in the list and the
// laptop stack too; activityShownParts keeps it alone only on its own screen.
var activityPartSpecs = []activityPartSpec{
	{activityPartUpdates, "Updates", "bell",
		"No updates yet", "Changes on reports you posted or voted on will show here."},
	{activityPartConfirmed, "Confirmed", "check-circle",
		"No confirmations yet", "Reports you confirm will appear here."},
	{activityPartDisputed, "Disputed", "circle-x",
		"No disputes yet", "Reports you dispute will appear here."},
	// Added 2026-12-09 (owner: "i think my activity should have marked resolve
	// also"): the reports the account has marked resolved and not taken back,
	// with the Mark resolved button's own icon.
	{activityPartResolved, "Marked resolved", "shield-check",
		"Nothing marked resolved yet", "Reports you mark resolved will appear here."},
	{activityPartEnded, "Ended", "history",
		"No ended reports nearby", "Nothing in this area was resolved or faded out in the last 7 days."},
}

// The hub summary words that do not depend on the rows (P34-C13).
const (
	hubUpdatesNone     = "No updates yet"
	hubConfirmedNone   = "Nothing confirmed yet"
	hubDisputedNone    = "Nothing disputed yet"
	hubResolvedNone    = "Nothing marked resolved yet"
	hubEndedSummary    = "Last 7 days, near your area"
	hubLatestPrefix    = "Latest: "
	activityPartPrefix = "/profile?part="
)

// Quick 261117-lq0 (owner, 2026-11-17): My activity is no longer a main place.
// activityTitle is its phone top bar title on the list, and settingsHref is
// where its back arrow goes on the list and on a part, because Settings is
// where My activity is opened from now. Amended 2026-11-17 (quick 261117-vuf):
// Settings holds one My activity row now, and the Updates screen, which the
// bell opens, takes its back arrow to Nearby (nearbyHref), where the bell is.
//
// Amended 2026-12-07 (quick 261207-wgp, owner: "just add the updates to my
// activity now"): the list's Updates row opens the same screen with from=activity
// (activityFromParam, activityFromList), and that one takes its back arrow to
// the list (activityListHref). The bell's address has no from and keeps Nearby.
const (
	activityTitle = "My activity"
	settingsHref  = "/settings"
	nearbyHref    = "/"

	activityFromParam = "from"
	activityFromList  = "activity"
	activityListHref  = "/profile"
)

// activityPartHref is the address of one part screen. The key is always one of
// the part constants, never the raw request value.
func activityPartHref(key string) string {
	return activityPartPrefix + key
}

// activityBackHref is the back arrow of a part screen (not the list, which
// always goes to Settings). The Updates screen goes to My activity when the
// address says from=activity exactly, and to Nearby otherwise; every other part
// goes to Settings. The match is exact and case sensitive and the raw value is
// only compared, never written into the page (quick 261207-wgp, T-wgp-01).
//
// Amended 2026-12-08 (owner: "everything in my activity should like updates and
// small arrow to open and same thing for confirmed, disputed and ended"): every
// row of the list opens its part with from=activity, so any part screen opened
// from the list goes back to My activity; without it the Updates screen still
// goes to Nearby and the others to Settings.
func activityBackHref(part, rawFrom string) string {
	if rawFrom == activityFromList {
		return activityListHref
	}
	if part != activityPartUpdates {
		return settingsHref
	}
	return nearbyHref
}

// activityShownParts is the parts the page draws (quick 261117-vuf, owner
// 2026-11-17): on the Updates screen only Updates, on both sizes. Amended
// 2026-12-07 (quick 261207-wgp, owner: "just add the updates to my activity
// now"): everywhere else, the list and the three part screens, every part in
// order with Updates first. The hub and the laptop stack range over exactly
// these.
func activityShownParts(parts []activityPart, current string) []activityPart {
	if current != activityPartUpdates {
		return parts
	}
	shown := make([]activityPart, 0, 1)
	for _, p := range parts {
		if p.Key == activityPartUpdates {
			shown = append(shown, p)
		}
	}
	return shown
}

// parseActivityPart turns the raw part and tab values of the address into a part
// key, or the empty string for the list. Only an exact match counts: an empty,
// unknown, upper case or padded value gives the list. A valid part wins over the
// old tab value; the tab values votes and disputes are read only aliases of
// Confirmed and Disputed (D-18, T-34-30). Amended 2026-11-17 (quick
// 261117-vuf): part=posted and tab=posts are no part now and give the list.
func parseActivityPart(rawPart, rawTab string) string {
	for _, spec := range activityPartSpecs {
		if rawPart == spec.Key {
			return spec.Key
		}
	}
	switch rawTab {
	case activityTabVotes:
		return activityPartConfirmed
	case activityTabDisputes:
		return activityPartDisputed
	}
	return ""
}

// activityPart is one part of the page: its words, its address, how many cards
// it holds and the cards themselves. Summary is the hub row's one line.
// ShowCount is false for Ended nearby, whose rows are a read the browser
// makes; Updates shows 0 until Phase 3.2 fills it. Amended 2026-11-18 (owner on
// the 7.1 UAT, "showing 0 ... looks odd"): a part with no rows shows no count,
// so ShowCount is also false when Count is 0.
type activityPart struct {
	Key        string
	Name       string
	Icon       string
	Summary    string
	Count      int
	ShowCount  bool
	Href       string
	Rows       []profileReport
	EmptyTitle string
	EmptyText  string
	Current    bool
	// The next four are filled only for the Updates part, by fillUpdatesPart
	// (Phase 3.2). Updates are its rows, NewCount is how many are unread (capped
	// at 99, the hub's "{N} new" tag), UpdatesCut is true when more updates are
	// kept than are listed (the "Showing the newest 50." line) and UpdatesFailed
	// is true when the read failed (the part shows its error state).
	Updates       []activityUpdateRow
	NewCount      int
	UpdatesCut    bool
	UpdatesFailed bool
}

// activityUpdateRow is one row of the Updates part. Every word is written on the
// server by the same code the bell reads (D-05), so the page works before any
// script runs. Href is empty for a row that is not a link: the rolled up row and
// a report that is no longer available (UI-SPEC A3). It holds no account,
// session, cell or coordinate.
type activityUpdateRow struct {
	ID        int64
	Href      string
	Available bool
	Unread    bool
	IsMore    bool
	Event     string
	// ReportLine is the first line of the report's text under the Rescue rule.
	ReportLine string
	Category   string
	Severity   string
	// SeverityClass is the closed class of the severity dot, empty when the row
	// has none.
	SeverityClass string
	// Area is the report's coarse area name, drawn after the severity on the
	// type line, under the same rules as the bell's (quick 261119-sps).
	Area  string
	Trust string
	When  string
	// Label is the row's accessible name (UI-SPEC P32-C8).
	Label string
	// CreatedAt is the row's created_at exactly as GET /api/updates writes it
	// (RFC 3339 with nanoseconds, UTC). The x and Clear all send it back
	// verbatim as the dismiss and clear bound (quick 261207-td2).
	CreatedAt string
	// RemoveLabel is the x's accessible name: Remove plus the row's words
	// without the leading New. (quick 261207-td2).
	RemoveLabel string
	// OwnPlain marks the plain row that says the reader's own report is hidden
	// for review. Unlike the other plain rows it carries the new mark while
	// unread, as the bell does (quick 261117-vvb review, 2026-11-18). Amended
	// 2026-11-20 (quick 261120-w7m): that row is a box button or a link while
	// its report exists, so the flag only draws as a plain row once the report
	// is gone.
	OwnPlain bool
	// ReviewReportID is set only on the removed and stays removed rows while
	// the reader's report is still removed (quick 261118-rz6): the row is a
	// button that opens the reader's box for that report, and carries the new
	// mark while unread like a link row. Zero on every other row. Amended
	// 2026-11-20 (quick 261120-w7m): the hidden while reviewed row carries it
	// too, while the report is under review or removed.
	ReviewReportID int64
	// ModeratorMessage is the moderator's message on the decision behind the
	// row (quick 261127-kn7), set only on the reader's own report and comment
	// rows. The template marks it as from a moderator.
	ModeratorMessage string
	// Why is the reason line of the reader's own removed comment (quick
	// 261127-qub), "Why: Spam", set only on that row.
	Why string
}

// updateSeverityClass is the closed lookup behind the severity dot class: only
// the three known severities give a class, so no stored value is ever written
// into a class attribute.
func updateSeverityClass(s service.Severity) string {
	switch s {
	case service.SeverityLow:
		return "sev-low"
	case service.SeverityMedium:
		return "sev-medium"
	case service.SeverityCritical:
		return "sev-critical"
	default:
		return ""
	}
}

// updateRemoveLabel is the Updates page x's accessible name: "Remove " plus the
// row's label with its leading "New." dropped, as the bell's removeLabel does
// (quick 261207-td2). It reads a copy, so the row itself keeps its unread mark.
func updateRemoveLabel(item service.UpdateItem, now time.Time) string {
	item.Unread = false
	return "Remove " + updateRowLabel(item, now)
}

// updatesHubSummary is the hub row's one line for the newest update: "{Line 1}
// · {Category}" for an event row, and the row's own line for the Reliable note,
// the follow note (Phase 9, D-09: its line already names the person and the
// category), an unavailable report and the rolled up row (UI-SPEC B2).
//
// Amended 2026-11-20 (quick 261120-w7m): a row about the reader's own report
// now carries a category, but its line is a whole sentence, so the summary
// stays that one line as before.
//
// Amended 2026-11-27 (quick 261127-kn7): a row about the reader's own comment
// is a whole sentence too.
//
// Amended 2026-12-07 (quick 261207-imq): a follower row has no category, so its
// summary is the event line itself, "{username} started following you".
//
// Amended 2026-12-07 (quick 261207-niy): a like row has a category, so its
// summary is the event plus the category, like a comment row.
func updatesHubSummary(item service.UpdateItem) string {
	switch {
	case item.Kind == service.UpdateReliableNearby, item.Kind == service.UpdateFollowedPosted, !item.Available, item.Kind == service.UpdateMore, item.Category == "", item.Kind.IsOwnReport(), item.Kind.IsOwnComment():
		return item.Event
	default:
		return item.Event + " · " + updateCategoryWord(item.Category)
	}
}

// fillUpdatesPart puts the answer of UpdatesService.List into the Updates part
// of the view (D-05). It touches no other part. With failed true the part is
// flagged and shows no rows; the page still renders (UI-SPEC B3 error state).
// buildActivityPage keeps its signature and its empty Updates part, so the Profile
// handler calls this after it.
func fillUpdatesPart(view *activityPageView, page service.UpdatesPage, failed bool, now time.Time) {
	for i := range view.Parts {
		p := &view.Parts[i]
		if p.Key != activityPartUpdates {
			continue
		}
		if failed {
			p.UpdatesFailed = true
			return
		}
		rows := make([]activityUpdateRow, 0, len(page.Items))
		for _, item := range page.Items {
			row := activityUpdateRow{
				ID:               item.ID,
				Available:        item.Available,
				Unread:           item.Unread,
				IsMore:           item.Kind == service.UpdateMore,
				OwnPlain:         item.Available && item.Kind == service.UpdateOwnReview,
				Event:            item.Event,
				ReportLine:       item.ReportLine,
				Category:         updateCategoryWord(item.Category),
				Severity:         updateSeverityWord(item.Severity),
				SeverityClass:    updateSeverityClass(item.Severity),
				Area:             item.Area,
				Trust:            item.Trust,
				When:             profileRelativeTime(item.CreatedAt, now),
				Label:            updateRowLabel(item, now),
				CreatedAt:        item.CreatedAt.UTC().Format(time.RFC3339Nano),
				RemoveLabel:      updateRemoveLabel(item, now),
				ModeratorMessage: item.ModeratorMessage,
				Why:              item.Why,
			}
			if item.Available && item.ReportID != nil && item.Kind != service.UpdateMore {
				row.Href = "/?report=" + strconv.FormatInt(*item.ReportID, 10)
			}
			// Quick 261118-rz6 (replacing vvb's Policy link): the rows that say
			// the reader's own report was removed or stays removed open the
			// reader's box while it is still removed, like the bell's rows. The
			// other rows about the reader's own report link only through
			// ReportID above, so the hidden row stays a plain row.
			// Amended 2026-11-20 (quick 261120-w7m): the hidden row opens the
			// box too while the report is under review or removed, and links
			// to the report once it is showing; it is plain only once the
			// report is gone. OwnPlain then only matters on that plain row.
			if item.ReviewReportID != nil {
				row.ReviewReportID = *item.ReviewReportID
			}
			// Quick 261207-imq: a follower row opens the follower's profile, never
			// a report. The template is unchanged; it links a row by Href.
			if item.Kind == service.UpdateNewFollower && item.Available && item.ProfilePath != "" {
				row.Href = item.ProfilePath
			}
			// Quick 261207-niy: a like row opens the report at the liked
			// comment, the address map.js reads (/?report=R&comment=C, plus
			// &thread=T for a reply), set after the generic report address.
			if item.Kind == service.UpdateCommentLiked && item.Available && item.ReportID != nil && item.CommentID != nil {
				row.Href = "/?report=" + strconv.FormatInt(*item.ReportID, 10) + "&comment=" + strconv.FormatInt(*item.CommentID, 10)
				if item.ThreadID != nil {
					row.Href += "&thread=" + strconv.FormatInt(*item.ThreadID, 10)
				}
			}
			// Owner, 2026-12-08 ("i think when we click the notification it
			// shuld open the comment section"): a comment or reply row opens the
			// report at the newest comment it is about, or at its comments when
			// none is left, never the bare report, the bell's rule.
			if (item.Kind == service.UpdateCommentOnYours || item.Kind == service.UpdateReplyToYours) && item.Available && item.ReportID != nil {
				row.Href = commentRowHref(*item.ReportID, item.CommentID, item.ThreadID)
			}
			rows = append(rows, row)
		}
		p.Updates = rows
		p.Count = len(rows)
		p.ShowCount = p.Count > 0
		p.NewCount = page.Unread
		p.UpdatesCut = page.Total > len(rows)
		if len(page.Items) > 0 {
			p.Summary = updatesHubSummary(page.Items[0])
		}
		return
	}
}

// commentRowHref is the address a comment or reply row opens (owner,
// 2026-12-08: "i think when we click the notification it shuld open the
// comment section"). With a comment it is the address map.js reads for a
// comment, /?report=R&comment=C plus &thread=T for a reply, as the like row
// has. With none it is /?report=R&comments=open, which map.js reads once to
// open the report at its comments. Built from integers and fixed words only,
// the same rule as the bell's rowHref in updates.js.
func commentRowHref(reportID int64, commentID, threadID *int64) string {
	href := "/?report=" + strconv.FormatInt(reportID, 10)
	if commentID == nil {
		return href + "&comments=open"
	}
	href += "&comment=" + strconv.FormatInt(*commentID, 10)
	if threadID != nil {
		href += "&thread=" + strconv.FormatInt(*threadID, 10)
	}
	return href
}

// activityPageView is what buildActivityPage hands the Profile handler: every
// part in the order of activityPartSpecs and the key of the part the address
// asked for (empty for the list). Amended 2026-11-17 (quick 261117-vuf): the
// reporter record card left with Posted, and activityShownParts picks the parts
// a screen draws.
type activityPageView struct {
	Parts       []activityPart
	CurrentPart string
}

// CurrentName is the name of the current part, empty on the list. The phone top
// bar shows it as the title of a part screen.
func (v activityPageView) CurrentName() string {
	for _, p := range v.Parts {
		if p.Key == v.CurrentPart {
			return p.Name
		}
	}
	return ""
}

// activityEntry carries one card with the event time its position is sorted on.
type activityEntry struct {
	card profileReport
	at   time.Time
}

// partOfKind is the one part a card of this kind is listed in (D-21): a confirm
// vote only in Confirmed and a dispute only in Disputed. Added 2026-12-09: a
// resolve mark only in Marked resolved, so a report the account confirmed and
// then marked resolved has one card in each of the two parts.
func partOfKind(kind string) string {
	if kind == activityKindDispute {
		return activityPartDisputed
	}
	if kind == activityKindResolve {
		return activityPartResolved
	}
	return activityPartConfirmed
}

// buildActivityPage is the whole My activity view model: every card is in
// exactly one part, cards are ordered newest event first with ties by report id,
// and each part carries a real count of its cards and the hub row's one line.
// current is the part key from parseActivityPart; any other value reads as the
// list. Nothing here changes a trust figure, it only places cards.
//
// Amended 2026-11-17 (quick 261117-vuf): the account's own posts are no longer
// cards here (they are on the profile), so page.Posts is not read, and the
// reporter record card built from them left too. Every card is a voted card, and
// a voted card never offers Reopen, whatever the report's state (W-09,
// T-wm5-05): the page has no Reopen control at all now.
func buildActivityPage(page service.ActivityPage, current string, now time.Time) (activityPageView, error) {
	known := false
	for _, spec := range activityPartSpecs {
		if current == spec.Key {
			known = true
		}
	}
	if !known {
		current = ""
	}

	entries := make([]activityEntry, 0, len(page.Votes))
	for _, vr := range page.Votes {
		pr, err := newProfileReport(vr.ActivityReport, now)
		if err != nil {
			return activityPageView{}, err
		}
		pr.When = profileRelativeTime(vr.VotedAt, now)
		if vr.Vote == service.VoteDispute {
			pr.Kind = activityKindDispute
			pr.Tag = "Your dispute"
			pr.Action = "You disputed this report"
			pr.WhenText = "You disputed " + pr.When
		} else if vr.Vote == service.VoteResolve {
			pr.Kind = activityKindResolve
			pr.Tag = "Your resolve"
			pr.Action = "You marked this report resolved"
			pr.WhenText = "You marked it resolved " + pr.When
		} else {
			pr.Kind = activityKindVote
			pr.Tag = "Your vote"
			pr.Action = "You confirmed this report"
			pr.WhenText = "You confirmed " + pr.When
		}
		// The disc shows the report's own category glyph on every card (UI-SPEC
		// 3a); the part the card is in already says what the person did.
		pr.IconGlyph = pr.CategoryGlyph
		entries = append(entries, activityEntry{card: pr, at: vr.VotedAt})
	}

	sort.SliceStable(entries, func(i, j int) bool {
		if !entries[i].at.Equal(entries[j].at) {
			return entries[i].at.After(entries[j].at)
		}
		return entries[i].card.ReportID > entries[j].card.ReportID
	})

	rowsByPart := make(map[string][]profileReport, len(activityPartSpecs))
	for _, e := range entries {
		key := partOfKind(e.card.Kind)
		rowsByPart[key] = append(rowsByPart[key], e.card)
	}

	parts := make([]activityPart, 0, len(activityPartSpecs))
	for _, spec := range activityPartSpecs {
		rows := rowsByPart[spec.Key]
		p := activityPart{
			Key:  spec.Key,
			Name: spec.Name,
			Icon: spec.Icon,
			// Amended 2026-12-07 (quick 261207-wgp), then 2026-12-08 (owner: "same
			// thing for confirmed, disputed and ended"): every row of the list opens
			// its part screen with its back arrow to My activity. Built from the
			// constants, never from a request value (T-wgp-02).
			Href:       activityPartHref(spec.Key) + "&" + activityFromParam + "=" + activityFromList,
			Rows:       rows,
			Count:      len(rows),
			EmptyTitle: spec.EmptyTitle,
			EmptyText:  spec.EmptyText,
			Current:    spec.Key == current,
		}
		switch spec.Key {
		case activityPartUpdates:
			// Phase 3.2: fillUpdatesPart fills the rows, the count, the "{N} new"
			// tag and the summary after this; here it starts as the empty part,
			// which shows no count.
			p.Summary = hubUpdatesNone
		case activityPartConfirmed:
			p.ShowCount = len(rows) > 0
			p.Summary = latestSummary(rows, hubConfirmedNone)
		case activityPartDisputed:
			p.ShowCount = len(rows) > 0
			p.Summary = latestSummary(rows, hubDisputedNone)
		case activityPartResolved:
			p.ShowCount = len(rows) > 0
			p.Summary = latestSummary(rows, hubResolvedNone)
		case activityPartEnded:
			p.Summary = hubEndedSummary
		}
		parts = append(parts, p)
	}

	return activityPageView{Parts: parts, CurrentPart: current}, nil
}

// latestSummary is the hub line of a voted part: the text of the newest card
// whose text is shown. A finished Rescue report of someone else shows only its
// coarse title, so a card with real text is preferred and the coarse title is
// the fallback when every card is coarse.
func latestSummary(rows []profileReport, none string) string {
	if len(rows) == 0 {
		return none
	}
	for _, r := range rows {
		if !r.Approximate {
			return hubLatestPrefix + r.Description
		}
	}
	return hubLatestPrefix + rows[0].Description
}
