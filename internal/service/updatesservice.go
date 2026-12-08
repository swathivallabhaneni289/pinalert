// updatesservice.go is UpdatesService (plan 03.2-03): the lazy producer of in
// app updates (Refresh), the reader that writes every word at read time (List)
// and the read marks (MarkRead, and Dismiss and Clear for the x on a bell row
// and Clear all). It owns no rule of its own. Whether a report is
// Live, Hidden or withheld is the resolver's answer, and whether that answer is
// news is DecideUpdate's. Every call here is keyed by the account id passed in
// and nothing reads a request context, so Phase 3.3's write time trigger can
// call the same code (D-29).

package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	sqlcgen "pinalert/internal/store/sqlc"
)

// updatesCeilingWindow is the window the hourly ceiling counts over (D-16).
const updatesCeilingWindow = time.Hour

// bellReportsToCheckCap bounds BellReportsToCheck (quick 261207-sz9): the most
// reports one List checks for having ended. The reports of the oldest rows past
// it are not checked and their rows are left out.
const bellReportsToCheckCap = 200

// UpdatesQuerier is the store surface of UpdatesService. Small enough to fake
// without a database. The last four methods belong to the Reliable alert step
// that plan 13 adds to Refresh; they are listed now so the fake and the
// assertion below do not change then.
type UpdatesQuerier interface {
	FollowedOpenReports(ctx context.Context, arg sqlcgen.FollowedOpenReportsParams) ([]sqlcgen.FollowedOpenReportsRow, error)
	UpdateCursorsForReports(ctx context.Context, arg sqlcgen.UpdateCursorsForReportsParams) ([]sqlcgen.UpdateCursorsForReportsRow, error)
	InsertBaselineCursor(ctx context.Context, arg sqlcgen.InsertBaselineCursorParams) error
	AdoptCursorState(ctx context.Context, arg sqlcgen.AdoptCursorStateParams) (int64, error)
	AdvanceCursorAndInsertUpdate(ctx context.Context, arg sqlcgen.AdvanceCursorAndInsertUpdateParams) (int64, error)
	MarkFadingAndInsertUpdate(ctx context.Context, arg sqlcgen.MarkFadingAndInsertUpdateParams) (int64, error)
	PruneUpdates(ctx context.Context, arg sqlcgen.PruneUpdatesParams) error
	PruneCursors(ctx context.Context, arg sqlcgen.PruneCursorsParams) error
	UpdatesForAccount(ctx context.Context, arg sqlcgen.UpdatesForAccountParams) ([]sqlcgen.UpdatesForAccountRow, error)
	CountUpdatesForAccount(ctx context.Context, arg sqlcgen.CountUpdatesForAccountParams) (int64, error)
	UnreadUpdateCount(ctx context.Context, arg sqlcgen.UnreadUpdateCountParams) (int64, error)
	MarkUpdatesRead(ctx context.Context, arg sqlcgen.MarkUpdatesReadParams) (int64, error)
	// DismissUpdate hides one of the account's own rows (quick 261207-mbh).
	DismissUpdate(ctx context.Context, arg sqlcgen.DismissUpdateParams) (int64, error)
	// ClearUpdates hides every one of the account's own rows inside two bounds
	// (quick 261207-mbh).
	ClearUpdates(ctx context.Context, arg sqlcgen.ClearUpdatesParams) (int64, error)
	ReportsForUpdates(ctx context.Context, reportIds []int64) ([]sqlcgen.ReportsForUpdatesRow, error)
	CurrentVotesForReports(ctx context.Context, reportIds []int64) ([]sqlcgen.CurrentVotesForReportsRow, error)
	ReporterAccountsForReports(ctx context.Context, reportIds []int64) ([]sqlcgen.ReporterAccountsForReportsRow, error)
	// BellReportsToCheck is the reports behind the account's bell rows that
	// leave the bell once the report has ended (quick 261207-sz9).
	BellReportsToCheck(ctx context.Context, arg sqlcgen.BellReportsToCheckParams) ([]int64, error)
	GetAccountHomeCell(ctx context.Context, id int64) (*string, error)
	GetAlertSettings(ctx context.Context, accountID int64) (sqlcgen.GetAlertSettingsRow, error)
	AlertsFromReporterInWindow(ctx context.Context, arg sqlcgen.AlertsFromReporterInWindowParams) (int64, error)
	// InsertReliableAlert writes the note and, in the same statement and only when
	// the note row is written, seeds the reader's cursor so the note counts toward
	// the one update per report per hour (D-12, W3).
	InsertReliableAlert(ctx context.Context, arg sqlcgen.InsertReliableAlertParams) (int64, error)
	// MutedPeopleIDs is the set of people the reader muted (Phase 9 plan 18,
	// D-12). The Reliable reporter alert skips their reports; nothing else reads
	// it here.
	MutedPeopleIDs(ctx context.Context, muterID int64) ([]int64, error)
	// BlockedEitherWayIDs is the set of people with a block between them and the
	// reader in either direction (quick 261103-jal, F1). The Reliable reporter
	// alert skips their reports, the way the worker's person check does.
	BlockedEitherWayIDs(ctx context.Context, accountID int64) ([]int64, error)
	// The follow note (Phase 9 plan 22, D-09). NotifyFollowsFor lists the
	// reader's Notify me follows, FolloweeStanding says who is still followable,
	// InsertFollowedPostedAlert writes the note, and for the list
	// PublicProfilePathsForViewer names the people the reader may still see and
	// ActiveFollowsAmong says which follows are still active.
	NotifyFollowsFor(ctx context.Context, arg sqlcgen.NotifyFollowsForParams) ([]sqlcgen.NotifyFollowsForRow, error)
	FolloweeStanding(ctx context.Context, arg sqlcgen.FolloweeStandingParams) ([]sqlcgen.FolloweeStandingRow, error)
	InsertFollowedPostedAlert(ctx context.Context, arg sqlcgen.InsertFollowedPostedAlertParams) (int64, error)
	PublicProfilePathsForViewer(ctx context.Context, arg sqlcgen.PublicProfilePathsForViewerParams) ([]sqlcgen.PublicProfilePathsForViewerRow, error)
	ActiveFollowsAmong(ctx context.Context, arg sqlcgen.ActiveFollowsAmongParams) ([]int64, error)
	// Quick 261127-kn7: the moderator decisions behind the reader's own rows,
	// with their messages, one batched read each per page and only when the
	// page holds a row of that sort (moderatorMessagesForPage).
	// BellRowPeople names the people behind the comment and reply rows of one
	// page (quick 261207-niy). List reads it once per page, and only when the
	// page holds such a row.
	BellRowPeople(ctx context.Context, arg sqlcgen.BellRowPeopleParams) ([]sqlcgen.BellRowPeopleRow, error)
	// BellRowComments picks the comment each comment and reply row of one page
	// opens the report at (owner, 2026-12-08). List reads it once per page, and
	// only when the page holds such a row.
	BellRowComments(ctx context.Context, arg sqlcgen.BellRowCommentsParams) ([]sqlcgen.BellRowCommentsRow, error)
	ModeratorMessagesForReports(ctx context.Context, reportIds []int64) ([]sqlcgen.ModeratorMessagesForReportsRow, error)
	CommentModeratorMessagesForAccount(ctx context.Context, arg sqlcgen.CommentModeratorMessagesForAccountParams) ([]sqlcgen.CommentModeratorMessagesForAccountRow, error)
}

var _ UpdatesQuerier = (*sqlcgen.Queries)(nil)

// NearbyReader is the one method of ReportService that the Reliable alert step
// of plan 13 needs: the resolved reports around a point. UpdatesService holds
// it now so the constructor does not change then.
type NearbyReader interface {
	Nearby(ctx context.Context, q NearbyQuery) ([]ReportView, error)
}

// UpdatesService produces and reads in app updates.
type UpdatesService struct {
	q       UpdatesQuerier
	reports NearbyReader
	now     func() time.Time
	// The background area lookup of quick 261119-sps (updatesarea.go). Unset
	// leaves StartAreaLookups doing nothing.
	areaStore   UpdatesAreaStore
	areaNamer   AreaNamer
	areaSpacing time.Duration
	areaDone    func()
}

// UpdatesOption configures an UpdatesService at construction time.
type UpdatesOption func(*UpdatesService)

// WithUpdatesClock overrides the clock. Tests use it to pin time; production
// code never needs it.
func WithUpdatesClock(fn func() time.Time) UpdatesOption {
	return func(s *UpdatesService) {
		s.now = fn
	}
}

// NewUpdatesService stores the querier and the reports reader and never
// dereferences either. reports may be nil. A caller that holds a possibly nil
// *ReportService must pass an untyped nil in that case, because a typed nil
// pointer stored in the interface is not a nil interface (the PlaceSearch
// comment in router.go says the same).
func NewUpdatesService(q UpdatesQuerier, reports NearbyReader, opts ...UpdatesOption) *UpdatesService {
	s := &UpdatesService{q: q, reports: reports, now: time.Now, areaSpacing: updatesAreaLookupSpacing}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// Refresh brings one account's updates up to date. It is lazy: the caller (the
// poll of the bell) asks, and time events such as fading are judged now, with no
// ticker and no scheduler (D-12). The order is part of the specification:
//
//  1. Prune the account's updates older than the retention window and its
//     cursors of reports that expired before that edge (D-16).
//
//  2. Read the followed open reports once (derived, never stored).
//
//  3. Read the votes, the reporters and the account's cursors once each over
//     those ids.
//
//  4. Per report resolve it exactly as the feed does (BuildVoteTally, Resolve
//     with the moderation state, ViewOf) and write only what DecideUpdate says:
//     a silent baseline, a silent adoption, one state event or one fading event.
//
//  5. Run the follow note step (refreshFollowedPosts), then the Reliable
//     reporter alert step (refreshReliableAlerts). An empty followed set ends
//     step 2 to 4 early; neither alert step depends on it.
func (s *UpdatesService) Refresh(ctx context.Context, accountID int64) error {
	now := s.now().UTC()

	edge := now.Add(-UpdatesRetention)
	if err := s.q.PruneUpdates(ctx, sqlcgen.PruneUpdatesParams{AccountID: accountID, Edge: edge}); err != nil {
		return fmt.Errorf("service: Refresh: pruning updates: %w", err)
	}
	if err := s.q.PruneCursors(ctx, sqlcgen.PruneCursorsParams{AccountID: accountID, Edge: edge}); err != nil {
		return fmt.Errorf("service: Refresh: pruning cursors: %w", err)
	}

	if err := s.refreshFollowed(ctx, accountID, now); err != nil {
		return err
	}

	// The follow note step (PROF-03, D-09) runs before the Reliable reporter step
	// because follow wins the one first alert slot a report has per account: a
	// person who follows a Reliable reporter with the bell on gets the follow
	// note, never two. The follow phone note is queued only from a written follow
	// row, so the Reliable row must never take that slot. The step hands back the
	// people it covers, and the Reliable step skips their reports (review WR-02,
	// which replaces W3: a follow note not written this time, for example over
	// the hourly ceiling, is tried again on a later poll). When the follow step
	// fails or hits its read cap it cannot say whom it covered, so the Reliable
	// step waits for the next refresh. The first error is the one returned.
	follow, followErr := s.refreshFollowedPosts(ctx, accountID, now)

	// The Reliable reporter alert step (NOTIF-05, D-26) comes last, with the same
	// now. It measures from the account's home area and writes only through
	// MayNotifyAboutReport and InsertReliableAlert, and it ends quietly when the
	// reader has no home area, so every update above works without it (D-28).
	var reliableErr error
	if followErr == nil && !follow.truncated {
		reliableErr = s.refreshReliableAlerts(ctx, accountID, now, follow)
	}
	if followErr != nil {
		return fmt.Errorf("service: Refresh: follow notes: %w", followErr)
	}
	if reliableErr != nil {
		return fmt.Errorf("service: Refresh: reliable alerts: %w", reliableErr)
	}
	return nil
}

// refreshFollowed is step 2 to 4 of Refresh. The resolver call lives in this one
// function body together with the moderation state, which is what
// TestResolveCallersMentionModeration checks.
func (s *UpdatesService) refreshFollowed(ctx context.Context, accountID int64, now time.Time) error {
	followed, err := s.q.FollowedOpenReports(ctx, sqlcgen.FollowedOpenReportsParams{
		AccountID: accountID,
		Now:       now,
		RowCap:    FollowedReportsCap,
	})
	if err != nil {
		return fmt.Errorf("service: Refresh: reading followed reports: %w", err)
	}
	if len(followed) == 0 {
		return nil
	}

	ids := make([]int64, 0, len(followed))
	for _, row := range followed {
		ids = append(ids, row.ID)
	}

	voteRows, err := s.q.CurrentVotesForReports(ctx, ids)
	if err != nil {
		return fmt.Errorf("service: Refresh: reading votes: %w", err)
	}
	votesByReport := voteRowsByReport(voteRows)

	reporterRows, err := s.q.ReporterAccountsForReports(ctx, ids)
	if err != nil {
		return fmt.Errorf("service: Refresh: reading reporters: %w", err)
	}
	reporterByReport := make(map[int64]*int64, len(reporterRows))
	for _, rr := range reporterRows {
		reporterByReport[rr.ReportID] = rr.ReporterAccountID
	}

	cursorRows, err := s.q.UpdateCursorsForReports(ctx, sqlcgen.UpdateCursorsForReportsParams{AccountID: accountID, ReportIds: ids})
	if err != nil {
		return fmt.Errorf("service: Refresh: reading cursors: %w", err)
	}
	cursorByReport := make(map[int64]UpdateCursor, len(cursorRows))
	for _, c := range cursorRows {
		cursorByReport[c.ReportID] = UpdateCursor{
			LastState:    Visibility(c.LastState),
			LastUpdateAt: timePtr(c.LastUpdateAt),
			AdoptedAt:    c.AdoptedAt,
			FadingFor:    timePtr(c.FadingFor),
		}
	}

	for _, row := range followed {
		reportVotes := votesByReport[row.ID]
		meta := ReportMeta{Severity: Severity(row.Severity), Category: Category(row.Category), Moderation: ModerationState(row.ModerationState)}
		tally := BuildVoteTally(reportVotes, row.ID, reporterByReport[row.ID])
		vis, _ := Resolve(meta, tally, now)
		view := ViewOf(vis, row.ExpiresAt, now)

		// The account's own latest vote on this report, of any kind: the newest
		// row among those the account cast (D-13).
		var ownLatest *time.Time
		for _, v := range reportVotes {
			if v.AccountID == accountID && (ownLatest == nil || v.CreatedAt.After(*ownLatest)) {
				at := v.CreatedAt
				ownLatest = &at
			}
		}

		var cursor *UpdateCursor
		if c, ok := cursorByReport[row.ID]; ok {
			cursor = &c
		}

		d := DecideUpdate(DecideInput{
			Cursor:          cursor,
			Visibility:      vis,
			View:            view,
			ExpiresAt:       row.ExpiresAt,
			OwnLatestVoteAt: ownLatest,
			// Amended 2026-12-09 (owner: "If we blocked it, just keep it hidden.
			// We don't have to see it."): a report whose poster this account
			// blocked is treated like a muted one, so no bell row, no fading row
			// and no change note is written about it while the block stands.
			Muted: row.Muted || row.ReporterBlocked,
			Now:   now,
		})

		switch d.Action {
		case DecideBaseline:
			err = s.q.InsertBaselineCursor(ctx, sqlcgen.InsertBaselineCursorParams{
				AccountID: accountID,
				ReportID:  row.ID,
				State:     string(d.NewState),
				Now:       now,
			})
		case DecideAdopt:
			_, err = s.q.AdoptCursorState(ctx, sqlcgen.AdoptCursorStateParams{
				NewState:  string(d.NewState),
				Now:       now,
				AccountID: accountID,
				ReportID:  row.ID,
				OldState:  string(cursor.LastState),
			})
		case DecideEvent:
			_, err = s.q.AdvanceCursorAndInsertUpdate(ctx, sqlcgen.AdvanceCursorAndInsertUpdateParams{
				NewState:    string(d.NewState),
				Now:         now,
				AccountID:   accountID,
				ReportID:    row.ID,
				OldState:    string(cursor.LastState),
				GapEdge:     now.Add(-UpdateReportGap),
				HourEdge:    now.Add(-updatesCeilingWindow),
				Kind:        string(d.Kind),
				Ceiling:     UpdatesHourlyCeiling,
				BucketStart: HourBucket(now),
			})
		case DecideFading:
			_, err = s.q.MarkFadingAndInsertUpdate(ctx, sqlcgen.MarkFadingAndInsertUpdateParams{
				ExpiresAt:   row.ExpiresAt,
				Now:         now,
				AccountID:   accountID,
				ReportID:    row.ID,
				GapEdge:     now.Add(-UpdateReportGap),
				HourEdge:    now.Add(-updatesCeilingWindow),
				Ceiling:     UpdatesHourlyCeiling,
				BucketStart: HourBucket(now),
			})
		default:
			continue
		}
		// No row back from either insert means another request moved the cursor
		// first or the hour gap blocked it; both are the normal answer.
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("service: Refresh: writing report %d: %w", row.ID, err)
		}
	}
	return nil
}

// timePtr turns a nullable timestamp column into a pointer to a copy, nil for
// NULL. The address of the field is never taken, because a NULL column would
// then become a non nil pointer to the zero time.
func timePtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

// bellReportFacts holds the facts of the reports one List reads (quick
// 261207-sz9): each report is read once per request, the candidates first and
// then only the page reports the first round did not cover.
type bellReportFacts struct {
	reports   map[int64]sqlcgen.ReportsForUpdatesRow
	votes     map[int64][]sqlcgen.CurrentVotesForReportsRow
	reporters map[int64]*int64
	asked     map[int64]struct{}
}

func newBellReportFacts() *bellReportFacts {
	return &bellReportFacts{
		reports:   make(map[int64]sqlcgen.ReportsForUpdatesRow),
		votes:     make(map[int64][]sqlcgen.CurrentVotesForReportsRow),
		reporters: make(map[int64]*int64),
		asked:     make(map[int64]struct{}),
	}
}

// load reads the reports, votes and reporters of the ids not asked before and
// merges them in. It makes no call when every id was asked already.
func (f *bellReportFacts) load(ctx context.Context, q UpdatesQuerier, ids []int64) error {
	var fresh []int64
	for _, id := range ids {
		if _, done := f.asked[id]; done {
			continue
		}
		f.asked[id] = struct{}{}
		fresh = append(fresh, id)
	}
	if len(fresh) == 0 {
		return nil
	}
	reportRows, err := q.ReportsForUpdates(ctx, fresh)
	if err != nil {
		return fmt.Errorf("service: List: reading reports: %w", err)
	}
	for _, r := range reportRows {
		f.reports[r.ID] = r
	}
	voteRows, err := q.CurrentVotesForReports(ctx, fresh)
	if err != nil {
		return fmt.Errorf("service: List: reading votes: %w", err)
	}
	for id, rows := range voteRowsByReport(voteRows) {
		f.votes[id] = rows
	}
	reporterRows, err := q.ReporterAccountsForReports(ctx, fresh)
	if err != nil {
		return fmt.Errorf("service: List: reading reporters: %w", err)
	}
	for _, rr := range reporterRows {
		f.reporters[rr.ReportID] = rr.ReporterAccountID
	}
	return nil
}

// bellReportStates works out which of the reports behind the account's bell
// rows are live and which are resolved (quick 261207-sz9, owner 2026-12-07:
// "i think the notifications if they're no longer available they should
// disappear"). Each report is resolved with Resolve and ViewOf exactly as the
// feed does, so no SQL decides a report's visibility (TRUST-02). Live is the
// feed's Active or Disputed, resolved is its Resolved; a held, removed, past or
// missing report is in neither list. Both slices are never nil.
func (s *UpdatesService) bellReportStates(ctx context.Context, accountID int64, since, now time.Time, facts *bellReportFacts) (live, resolved []int64, err error) {
	live = []int64{}
	resolved = []int64{}
	ids, err := s.q.BellReportsToCheck(ctx, sqlcgen.BellReportsToCheckParams{
		AccountID: accountID,
		Since:     since,
		Now:       now,
		RowCap:    bellReportsToCheckCap,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("service: List: reading the reports to check: %w", err)
	}
	if err := facts.load(ctx, s.q, ids); err != nil {
		return nil, nil, err
	}
	for _, id := range ids {
		rep, ok := facts.reports[id]
		if !ok {
			continue
		}
		meta := ReportMeta{Severity: Severity(rep.Severity), Category: Category(rep.Category), Moderation: ModerationState(rep.ModerationState)}
		tally := BuildVoteTally(facts.votes[id], id, facts.reporters[id])
		vis, _ := Resolve(meta, tally, now)
		switch ViewOf(vis, rep.ExpiresAt, now) {
		case FeedViewActive, FeedViewDisputed:
			live = append(live, id)
		case FeedViewResolved:
			resolved = append(resolved, id)
		}
	}
	return live, resolved, nil
}

// UpToMessage is the API message for a mark read call whose up_to is not a
// positive id. It is for the API only and is never shown on a screen.
const UpToMessage = "Send the id of the newest update shown."

// RemoveIDMessage is the API message for a remove call whose id is not a
// positive id (quick 261207-mbh). API only, never shown on a screen.
const RemoveIDMessage = "Send the id of the update to remove."

// ShownAtMessage is the API message for a remove or clear call with no
// created_at (quick 261207-mbh). API only, never shown on a screen.
const ShownAtMessage = "Send created_at exactly as the list showed it."

// UpdateItem is one row of an updates list. It has no field for a description
// beyond ReportLine, a coordinate, a session id, a voter cell or an account id,
// so a row cannot leak what the feed withholds (T-03.2-01). Every word is built
// when the list is read and none is stored.
type UpdateItem struct {
	ID   int64
	Kind UpdateKind
	// ReportID is nil for the rolled up row and for an unavailable report, so a
	// row never links to a report the reader may not open.
	ReportID  *int64
	Available bool
	Unread    bool
	CreatedAt time.Time
	// Event is line 1: the event words, the unavailable line or the rolled up
	// line.
	Event string
	// ReportLine is the first line of the report's description, empty for a
	// finished Rescue report, an unavailable report and the rolled up row.
	ReportLine string
	Category   Category
	Severity   Severity
	// Trust is the trust sentence chosen from the live trust object.
	Trust     string
	MoreCount int
	// ReviewReportID is set only on the removed and stays removed rows about
	// the reader's own report while that report is still removed (quick
	// 261118-rz6, which replaced vvb's Policy link): the row opens the author's
	// box for that report, never the report itself, so it is kept apart from
	// ReportID, which a row opens. Amended 2026-11-20 (quick 261120-w7m): the
	// hidden while reviewed row (own_review) sets it too, while the report is
	// under review or removed.
	ReviewReportID *int64
	// Area is the report's stored coarse area name cut by AreaWords (quick
	// 261119-sps, owner 2026-11-19). It is empty whenever the row hides the
	// report's own words (an unavailable report, a finished Rescue report, the
	// rolled up row), on a row not about one report, and while no name is
	// stored. The reader's own report rows carry it like any other row.
	// Amended 2026-11-20 (quick 261120-w7m): a row about the reader's own
	// report carries it, with the report line, category and severity, in
	// every moderation state when the reader is the author (not for a
	// finished Rescue report, and not once the report is gone).
	Area string
	// ModeratorMessage is the moderator's message on the decision that made
	// this row (quick 261127-kn7): set only on a row about the reader's own
	// report while the reader is its author, or on a row about the reader's own
	// comment, and only when that decision carried one. It is for the person
	// who posted only, never carries a moderator's name and is never pushed.
	ModeratorMessage string
	// Why is the reason line of a comment Remove (quick 261127-qub, owner
	// 2026-11-27): set only on the reader's own own_comment_removed row,
	// RemovalWhyLine of the matching decision's reason ("Why: Spam"), and ""
	// when that decision has no known reason (a removal before 00030). Report
	// rows and own_comment_kept never carry it. Like ModeratorMessage it is for
	// the comment's writer only, names no moderator and is never pushed.
	Why string
	// ProfilePath is set only on a new_follower row (quick 261207-imq): "/u/"
	// plus the follower's public username, the page the row opens instead of a
	// report. Every other row leaves it empty.
	ProfilePath string
	// CommentID and ThreadID are set only on a comment_liked row that may be
	// opened (quick 261207-niy): the liked comment and, when it is a reply, its
	// thread root. The row opens the report at that comment. Every other row
	// leaves them nil.
	//
	// Amended 2026-12-08 (owner: "i think when we click the notification it
	// shuld open the comment section"): a comment_on_yours or reply_to_yours row
	// that may be opened carries them too, for the newest comment the row is
	// about that the reader's comment list shows (BellRowComments), worked out
	// at read time. When no such comment is left they stay nil and the row
	// opens the report at its comments with no comment named.
	CommentID *int64
	ThreadID  *int64
}

// UpdatesPage is one list read: the newest rows, the unread count capped at
// UnreadCountCap and the number of rows kept.
type UpdatesPage struct {
	Items  []UpdateItem
	Unread int
	Total  int
	// AreaMissing lists, newest row first and once each, the reports of rows
	// that would carry an area but have no stored name and whose one lookup
	// was never tried (quick 261119-sps). StartAreaLookups takes it after the
	// answer is written.
	AreaMissing []int64
}

// List returns the account's newest updates, newest first, with the unread
// count and the kept total. The words are built here from the report's current
// facts (D-15): the rows hold a kind and a report id only. A report that is
// held, removed or missing reads as unavailable with no detail (D-05), decided
// by the same Resolve the feed uses, with the moderation state set in this
// function body.
//
// Amended 2026-12-07 (quick 261207-imq): the follower row holds the
// follower's account id and no report; List reads its name in the same
// statement.
//
// Amended 2026-12-07 (owner: "maybe say this user commented. like how Instagram
// deals with these"; quick 261207-niy): a comment or reply row names the newest
// person behind it whom the reader may see named, with "and 1 other" or "and N
// others" when more people stand behind it. The names come from one batched
// read per page (BellRowPeople), made only when the page holds such a row, and
// nothing is stored. When nobody may be named, or the report is a finished
// Rescue report (it lists no comments), the row keeps its old words and still
// shows.
//
// Amended 2026-12-07 (owner: "it should just say liked your comment"; quick
// 261207-niy): the like row (comment_liked) is read the same way, with "{username}
// liked your comment" and the same "and N others", and carries the liked
// comment's id and thread root so it opens the report at that comment. It has
// no old words: on a finished Rescue report it reads as no longer available, and
// a like row nobody may be named behind is left out of that one answer.
//
// Amended 2026-12-08 (owner, on the bell row "{username} replied to your
// comment": "i think when we click the notification it shuld open the comment
// section"): a comment or reply row carries the id of the newest comment it is
// about that the reader's comment list shows, and its thread root for a reply,
// so it opens the report at that comment the way a like row does. One batched
// read per page (BellRowComments), made only when the page holds such a row,
// and nothing is stored. With no such comment left the row carries none and
// opens the report at its comments.
//
// Amended 2026-11-20 (quick 261120-w7m, owner on the Phase 4 flag check): the
// rows about the reader's own report are the exception. They show the report's
// first line, category, severity and area to its author in every moderation
// state, since the author wrote it.
func (s *UpdatesService) List(ctx context.Context, accountID int64, limit int) (UpdatesPage, error) {
	now := s.now().UTC()
	since := now.Add(-UpdatesRetention)
	if limit <= 0 {
		limit = BellListSize
	}
	if limit > ActivityUpdatesListSize {
		limit = ActivityUpdatesListSize
	}

	// Quick 261207-sz9 (owner, 2026-12-07: "i think the notifications if they're
	// no longer available they should disappear"): one resolution per read. The
	// three reads below leave out rows about an ended report with these two
	// lists, so the drawn rows, the total and the red number always agree.
	facts := newBellReportFacts()
	live, resolved, err := s.bellReportStates(ctx, accountID, since, now, facts)
	if err != nil {
		return UpdatesPage{}, err
	}

	rows, err := s.q.UpdatesForAccount(ctx, sqlcgen.UpdatesForAccountParams{AccountID: accountID, Since: since, RowLimit: int32(limit), LiveReportIds: live, ResolvedReportIds: resolved})
	if err != nil {
		return UpdatesPage{}, fmt.Errorf("service: List: reading updates: %w", err)
	}
	unread, err := s.q.UnreadUpdateCount(ctx, sqlcgen.UnreadUpdateCountParams{AccountID: accountID, Since: since, Cap: UnreadCountCap, LiveReportIds: live, ResolvedReportIds: resolved})
	if err != nil {
		return UpdatesPage{}, fmt.Errorf("service: List: counting unread: %w", err)
	}
	total, err := s.q.CountUpdatesForAccount(ctx, sqlcgen.CountUpdatesForAccountParams{AccountID: accountID, Since: since, LiveReportIds: live, ResolvedReportIds: resolved})
	if err != nil {
		return UpdatesPage{}, fmt.Errorf("service: List: counting updates: %w", err)
	}
	page := UpdatesPage{Items: make([]UpdateItem, 0, len(rows)), Unread: int(unread), Total: int(total)}

	var ids []int64
	seen := make(map[int64]struct{}, len(rows))
	for _, row := range rows {
		if row.ReportID == nil || UpdateKind(row.Kind) == UpdateMore {
			continue
		}
		if _, dup := seen[*row.ReportID]; !dup {
			seen[*row.ReportID] = struct{}{}
			ids = append(ids, *row.ReportID)
		}
	}

	if err := facts.load(ctx, s.q, ids); err != nil {
		return UpdatesPage{}, err
	}
	reportByID, votesByReport, reporterByReport := facts.reports, facts.votes, facts.reporters

	// The names of the follow notes (plan 09-22, D-09, D-20, research Q9). One
	// read of the reporters' public usernames and one of the reader's active
	// follows, and only when the page holds a follow note, so every other list
	// costs nothing more. A follow note names its person only while the person is
	// public with a clear username and does not block the reader, and the reader
	// still follows them; the words are built here at read time and nothing is
	// stored.
	followNames, activeFollows, err := s.followNoteNames(ctx, accountID, rows, reporterByReport)
	if err != nil {
		return UpdatesPage{}, err
	}

	// Quick 261207-niy: the people behind the comment and reply rows of this
	// page, read only when the page holds such a row.
	rowNames, err := s.commentRowPeople(ctx, accountID, rows)
	if err != nil {
		return UpdatesPage{}, err
	}

	// Owner, 2026-12-08: the comment each comment and reply row of this page
	// opens at, read only when the page holds such a row.
	rowComments, err := s.commentRowComments(ctx, accountID, rows)
	if err != nil {
		return UpdatesPage{}, err
	}

	// Quick 261127-kn7: the moderator decisions behind the own rows of this
	// page, read only when the page holds such a row.
	reportDecisions, commentDecisions, err := s.moderatorMessagesForPage(ctx, accountID, rows)
	if err != nil {
		return UpdatesPage{}, err
	}

	// areaOf is the area a row about rep carries (quick 261119-sps): the stored
	// name cut by AreaWords, or nothing for a finished Rescue report, whose row
	// shows no report words either. A row that would carry an area while no
	// name is stored and the lookup was never tried puts its report on
	// AreaMissing, once.
	missingSeen := make(map[int64]struct{})
	areaOf := func(rep sqlcgen.ReportsForUpdatesRow, finishedRescue bool) string {
		if finishedRescue {
			return ""
		}
		if rep.AreaName != nil {
			if name := AreaWords(*rep.AreaName); name != "" {
				return name
			}
		}
		if !rep.AreaLookupTried {
			if _, dup := missingSeen[rep.ID]; !dup {
				missingSeen[rep.ID] = struct{}{}
				page.AreaMissing = append(page.AreaMissing, rep.ID)
			}
		}
		return ""
	}

	for _, row := range rows {
		kind := UpdateKind(row.Kind)
		item := UpdateItem{
			ID:        row.ID,
			Kind:      kind,
			Unread:    !row.ReadAt.Valid,
			CreatedAt: row.CreatedAt,
		}

		if kind == UpdateMore {
			item.Available = true
			item.MoreCount = int(row.MoreCount)
			item.Event = MoreLine(int(row.MoreCount))
			page.Items = append(page.Items, item)
			continue
		}
		if kind == UpdateNewFollower {
			// The follower row (quick 261207-imq) holds the follower's account id,
			// not a report. The SQL rule shows it only while the follow is active
			// and the follower's profile can be opened, so an empty name cannot
			// happen; skip the row if it ever does.
			name := ""
			if row.ActorUsername != nil {
				name = *row.ActorUsername
			}
			if name == "" {
				continue
			}
			item.Available = true
			item.Event = NewFollowerLine(name)
			item.ProfilePath = "/u/" + name
			page.Items = append(page.Items, item)
			continue
		}
		if row.ReportID == nil {
			// An event row always names a report; one that does not reads as gone.
			item.Event = UnavailableLine
			page.Items = append(page.Items, item)
			continue
		}

		rep, ok := reportByID[*row.ReportID]
		unavailable := !ok
		var (
			vis     Visibility
			view    FeedView
			tally   VoteTally
			reportV []sqlcgen.CurrentVotesForReportsRow
			meta    ReportMeta
		)
		if ok {
			reportV = votesByReport[rep.ID]
			meta = ReportMeta{Severity: Severity(rep.Severity), Category: Category(rep.Category), Moderation: ModerationState(rep.ModerationState)}
			tally = BuildVoteTally(reportV, rep.ID, reporterByReport[rep.ID])
			vis, _ = Resolve(meta, tally, now)
			view = ViewOf(vis, rep.ExpiresAt, now)
			unavailable = vis == VisibilityWithheld
		}
		finished := view == FeedViewResolved || view == FeedViewPast
		// The same rule as CoarsenFinishedRescue, which drops the report line.
		finishedRescue := finished && meta.Category == CategoryRescueNeeded
		// The rows about the reader's own report (quick 261117-vvb, quick
		// 261118-rz6) are told whatever the report's state, because the state
		// is their news: one fixed line, no report words, category or trust,
		// and never the no longer available line. The shown, kept and back
		// rows open the report only while it is not withheld (it may have been
		// removed since); the hidden row opens nothing; the removed and stays
		// removed rows open the author's box while the report is still
		// removed, and nothing once it was restored.
		//
		// Amended 2026-11-20 (quick 261120-w7m, owner on the Phase 4 flag
		// check: "show which report it is" and "that report should be opened
		// up when you click the notification"): while the report exists and
		// the reader is its author, the row also carries the report's first
		// line, category, severity and area, whatever its moderation state,
		// because the reader wrote it. A finished Rescue report still shows
		// no line and no area, and a gone report reads as the one line. The
		// hidden row (own_review) now opens the author's box while the report
		// is under review or removed, and the report once it is not withheld.
		if kind.IsOwnReport() {
			item.Available = true
			item.Event = OwnReportLine(kind)
			switch kind {
			case UpdateOwnShown, UpdateOwnKept, UpdateOwnRestored, UpdateOwnLookedAt:
				if !unavailable {
					item.ReportID = row.ReportID
				}
			case UpdateOwnReview:
				switch {
				case ok && (meta.Moderation == ModerationReview || meta.Moderation == ModerationRemoved):
					item.ReviewReportID = row.ReportID
				case ok && !unavailable:
					item.ReportID = row.ReportID
				}
			case UpdateOwnRemoved, UpdateOwnStaysRemoved:
				if ok && meta.Moderation == ModerationRemoved {
					item.ReviewReportID = row.ReportID
				}
			}
			author := ok && reporterByReport[rep.ID] != nil && *reporterByReport[rep.ID] == accountID
			switch {
			case author:
				// The Rescue rule reads the report as it would be without its
				// moderation state: a withheld report has no feed view, but an
				// expired or resolved Rescue report keeps its words and area
				// to itself here too. Amended 2026-11-20 (w7m review): worked
				// out from the votes and the expiry directly, the way ViewOf
				// does for a report that is not withheld, so no second neutral
				// Resolve call sits beside reliability.go's.
				ownRescue := finishedRescue
				if unavailable && meta.Category == CategoryRescueNeeded {
					ownRescue = tally.isRetracted() || !rep.ExpiresAt.After(now)
				}
				item.Category = meta.Category
				item.Severity = meta.Severity
				item.ReportLine = ReportFirstLine(Report{
					ID:          rep.ID,
					Category:    meta.Category,
					Severity:    meta.Severity,
					Description: rep.Description,
					CreatedAt:   rep.CreatedAt,
					ExpiresAt:   rep.ExpiresAt,
				}, ownRescue)
				item.Area = areaOf(rep, ownRescue)
				// Quick 261127-kn7: the message of the decision that made
				// this row, for the author only.
				if action := ownKindAction(kind); action != "" {
					item.ModeratorMessage = pickRowMessage(reportDecisions, *row.ReportID, action, row.CreatedAt)
				}
			case ok && !unavailable:
				// Quick 261119-sps: the area only while the report is not
				// withheld or gone. item.Available is true on these rows
				// whatever the state, so it cannot be the test.
				item.Area = areaOf(rep, finishedRescue)
			}
			page.Items = append(page.Items, item)
			continue
		}
		// Quick 261127-kn7 (owner 2026-11-27): a row about the reader's own
		// comment, written only when a moderator's decision on it carried a
		// message. One fixed line and the message, whatever the report's
		// state. While the report exists and is not withheld the row opens it
		// and shows its category, severity and area; while it is withheld or
		// gone, none of them. Never the report's words and never the
		// comment's words. The decisions read are the reader's own comments'
		// only. Amended 2026-11-27 (owner, quick 261127-qub): a Remove always
		// writes own_comment_removed, with its Why line; a Keep only with a
		// message.
		if kind.IsOwnComment() {
			item.Available = true
			item.Event = OwnCommentLine(kind)
			if ok && !unavailable {
				item.ReportID = row.ReportID
				item.Category = meta.Category
				item.Severity = meta.Severity
				item.Area = areaOf(rep, finishedRescue)
			}
			if action := ownKindAction(kind); action != "" {
				// Quick 261127-qub: the decision gives the message and, for a
				// Remove, the reason line.
				if d, found := pickRowDecision(commentDecisions, *row.ReportID, action, row.CreatedAt); found {
					item.ModeratorMessage = d.Message
					if kind == UpdateOwnCommentRemoved {
						item.Why = RemovalWhyLine(d.Reason)
					}
				}
			}
			page.Items = append(page.Items, item)
			continue
		}
		if unavailable {
			// Held, removed or gone: no report id, no category, no trust line, no
			// text. The row still says something happened and is no longer there.
			item.Event = UnavailableLine
			page.Items = append(page.Items, item)
			continue
		}
		if kind == UpdateCommentLiked {
			// Quick 261207-niy: a like row on a finished Rescue report reads as
			// gone (that report lists no comments, 03.1 D-23), with no link and no
			// name; there are no fallback words for a like. A like row nobody may
			// be named behind (a like taken back between the two reads) is left
			// out of this one answer, and the next poll agrees.
			if finishedRescue {
				item.Event = UnavailableLine
				page.Items = append(page.Items, item)
				continue
			}
			if _, named := rowNames[row.ID]; !named {
				continue
			}
		}

		// A follow note reads as gone, with no username, no category and no report
		// link, as soon as any of three things stops being true: the report is still
		// live (Active or Disputed, so a Resolved or expired report never carries
		// its reporter's name or a way to its exact point, D-20), the person is
		// public with a clear username, and the reader still follows them. The row
		// itself stays as history (research Q9). Amended 2026-12-07 (owner: "i think
		// the notifications if they're no longer available they should disappear",
		// quick 261207-sz9): a follow note whose report has ended now leaves the
		// list in the three reads, so here only a follow that ended or a person who
		// can no longer be named reads as gone.
		var followName string
		if kind == UpdateFollowedPosted {
			live := view == FeedViewActive || view == FeedViewDisputed
			if reporter := reporterByReport[rep.ID]; reporter != nil {
				followName = followNames[*reporter]
				live = live && activeFollows[*reporter]
			} else {
				live = false
			}
			if !live || followName == "" {
				item.Event = UnavailableLine
				page.Items = append(page.Items, item)
				continue
			}
		}

		trust := BuildTrust(TrustInput{
			Rows:              reportV,
			ReportID:          rep.ID,
			ReporterAccountID: reporterByReport[rep.ID],
			Meta:              meta,
			Visibility:        vis,
			CreatedAt:         rep.CreatedAt,
			ExpiresAt:         rep.ExpiresAt,
			Now:               now,
			Reporter:          nil,
		})
		confirmed := ConfirmedByPeople(vis, view, tally)

		item.Available = true
		item.ReportID = row.ReportID
		item.Category = meta.Category
		item.Severity = meta.Severity
		item.Event = EventLine(kind)
		if kind == UpdateCommentOnYours || kind == UpdateReplyToYours || kind == UpdateCommentLiked {
			// Quick 261207-niy: the newest person behind the row, when the reader
			// may see one named and the report is not a finished Rescue report
			// (it lists no comments). Otherwise the old words stay.
			if p, named := rowNames[row.ID]; named && !finishedRescue {
				if line := NamedCommentLine(kind, p.Username, p.People-1); line != "" {
					item.Event = line
				}
			}
			if kind == UpdateCommentLiked {
				// The like row opens the report at the liked comment.
				item.CommentID = row.CommentID
				item.ThreadID = row.CommentThreadID
			}
			// Owner, 2026-12-08: a comment or reply row opens the report at the
			// newest comment it is about, when the list still shows one and the
			// report lists comments. Otherwise the ids stay nil and the row opens
			// the report at its comments.
			if target, found := rowComments[row.ID]; found && kind != UpdateCommentLiked && !finishedRescue {
				comment := target.CommentID
				item.CommentID = &comment
				item.ThreadID = target.ThreadID
			}
		}
		item.Trust = UpdateTrustLine(kind, trust, view, confirmed)
		item.Area = areaOf(rep, finishedRescue)
		if kind == UpdateFollowedPosted {
			// Line 1 names the person and the report's own text is never shown
			// (UI-SPEC 2a). Amended 2026-12-07 (owner: "instead of showing the
			// same thing twice ... simplify"): no line 2, because the type line
			// under it already says the category, severity and area.
			item.Event = FollowedPostedLine(followName)
			page.Items = append(page.Items, item)
			continue
		}
		// Q1 owner confirmed 2026-10-18: rows show the report's first line. If the
		// owner says no, delete this one assignment.
		item.ReportLine = ReportFirstLine(Report{
			ID:          rep.ID,
			Category:    meta.Category,
			Severity:    meta.Severity,
			Description: rep.Description,
			CreatedAt:   rep.CreatedAt,
			ExpiresAt:   rep.ExpiresAt,
		}, finished)
		page.Items = append(page.Items, item)
	}
	return page, nil
}

// rowPeople is the answer of BellRowPeople for one row: the newest person who
// may be named and how many people may be named behind the row.
type rowPeople struct {
	Username string
	People   int
}

// commentRowPeople reads, for the comment, reply and like rows of one page, the
// people behind each row (quick 261207-niy). The map is keyed by update id. It
// is nil, and no read is made, when the page holds no such row.
func (s *UpdatesService) commentRowPeople(ctx context.Context, accountID int64, rows []sqlcgen.UpdatesForAccountRow) (map[int64]rowPeople, error) {
	var ids []int64
	for _, row := range rows {
		if k := UpdateKind(row.Kind); k == UpdateCommentOnYours || k == UpdateReplyToYours || k == UpdateCommentLiked {
			ids = append(ids, row.ID)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	got, err := s.q.BellRowPeople(ctx, sqlcgen.BellRowPeopleParams{AccountID: accountID, UpdateIds: ids})
	if err != nil {
		return nil, fmt.Errorf("service: List: reading the people behind comment rows: %w", err)
	}
	out := make(map[int64]rowPeople, len(got))
	for _, g := range got {
		out[g.UpdateID] = rowPeople{Username: g.Username, People: int(g.People)}
	}
	return out, nil
}

// rowComment is the answer of BellRowComments for one row: the comment the row
// opens at and, for a reply, its thread root.
type rowComment struct {
	CommentID int64
	ThreadID  *int64
}

// commentRowComments reads, for the comment and reply rows of one page, the
// comment each row opens the report at (owner, 2026-12-08: "i think when we
// click the notification it shuld open the comment section"). The map is keyed
// by update id and has no entry for a row with no comment the reader's list
// still shows. It is nil, and no read is made, when the page holds no such row.
func (s *UpdatesService) commentRowComments(ctx context.Context, accountID int64, rows []sqlcgen.UpdatesForAccountRow) (map[int64]rowComment, error) {
	var ids []int64
	for _, row := range rows {
		if k := UpdateKind(row.Kind); k == UpdateCommentOnYours || k == UpdateReplyToYours {
			ids = append(ids, row.ID)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	got, err := s.q.BellRowComments(ctx, sqlcgen.BellRowCommentsParams{AccountID: accountID, UpdateIds: ids})
	if err != nil {
		return nil, fmt.Errorf("service: List: reading the comments behind comment rows: %w", err)
	}
	out := make(map[int64]rowComment, len(got))
	for _, g := range got {
		out[g.UpdateID] = rowComment{CommentID: g.CommentID, ThreadID: g.ThreadID}
	}
	return out, nil
}

// followNoteNames reads, for the follow notes of one page, which reporters the
// reader may still see named and which of them the reader still follows. The
// first map is account id to username (a live account, clear username, not a
// listed moderator, not blocking the reader; PublicProfilePathsForViewer is the one place that rule
// lives), the second is the set of people with an active follow from the reader.
// Both are nil when the page has no follow note, and neither read is made then.
// Reading a map for an account that is not in it gives the empty answer, so a
// person who was hidden, was deleted, blocked the reader or is no longer
// followed reads as gone.
func (s *UpdatesService) followNoteNames(ctx context.Context, accountID int64, rows []sqlcgen.UpdatesForAccountRow, reporterByReport map[int64]*int64) (map[int64]string, map[int64]bool, error) {
	var people []int64
	seen := map[int64]struct{}{}
	for _, row := range rows {
		if UpdateKind(row.Kind) != UpdateFollowedPosted || row.ReportID == nil {
			continue
		}
		reporter := reporterByReport[*row.ReportID]
		if reporter == nil {
			continue
		}
		if _, dup := seen[*reporter]; dup {
			continue
		}
		seen[*reporter] = struct{}{}
		people = append(people, *reporter)
	}
	if len(people) == 0 {
		return nil, nil, nil
	}
	nameRows, err := s.q.PublicProfilePathsForViewer(ctx, sqlcgen.PublicProfilePathsForViewerParams{AccountIds: people, ViewerID: accountID})
	if err != nil {
		return nil, nil, fmt.Errorf("service: List: reading follow note names: %w", err)
	}
	names := make(map[int64]string, len(nameRows))
	for _, nr := range nameRows {
		names[nr.ID] = nr.Username
	}
	followRows, err := s.q.ActiveFollowsAmong(ctx, sqlcgen.ActiveFollowsAmongParams{FollowerID: accountID, FolloweeIds: people})
	if err != nil {
		return nil, nil, fmt.Errorf("service: List: reading follows: %w", err)
	}
	active := make(map[int64]bool, len(followRows))
	for _, id := range followRows {
		active[id] = true
	}
	return names, active, nil
}

// MarkRead marks the account's own unread updates up to and including upTo as
// read and returns how many it changed. The id comes from the newest update the
// reader was shown, so an update that arrived after the list was drawn stays
// unread.
func (s *UpdatesService) MarkRead(ctx context.Context, accountID, upTo int64) (int64, error) {
	if upTo <= 0 {
		return 0, ValidationError{Field: "up_to", Message: UpToMessage}
	}
	n, err := s.q.MarkUpdatesRead(ctx, sqlcgen.MarkUpdatesReadParams{Now: s.now().UTC(), AccountID: accountID, UpTo: upTo})
	if err != nil {
		return 0, fmt.Errorf("service: MarkRead: %w", err)
	}
	return n, nil
}

// Dismiss hides one of the account's own rows from the bell, its number and My
// activity (quick 261207-mbh, owner 2026-12-07: "both"). The row is marked read
// at the same time and never deleted (design calls 1 and 2). shownAt is the
// row's created_at exactly as the list showed it: a row raised again in place
// has a newer created_at and is left, so a stale tap never hides news (design
// call 6). A count of 0 is not an error: an id that is not the caller's, no
// longer exists, is already removed or was raised again all read the same.
func (s *UpdatesService) Dismiss(ctx context.Context, accountID, updateID int64, shownAt time.Time) (int64, error) {
	if updateID < 1 {
		return 0, ValidationError{Field: "id", Message: RemoveIDMessage}
	}
	if shownAt.IsZero() {
		return 0, ValidationError{Field: "created_at", Message: ShownAtMessage}
	}
	n, err := s.q.DismissUpdate(ctx, sqlcgen.DismissUpdateParams{
		Now: s.now().UTC(), AccountID: accountID, ID: updateID, ShownAt: shownAt,
	})
	if err != nil {
		return 0, fmt.Errorf("service: Dismiss: %w", err)
	}
	return n, nil
}

// Clear hides every one of the account's own rows at or below upTo (the largest
// id the list drew) and shownAt (the created_at of the list's first, newest
// row), like Dismiss for many rows (quick 261207-mbh, design calls 2 and 6). A
// row that arrived or was raised again after the list was drawn is left. A
// count of 0 is not an error.
func (s *UpdatesService) Clear(ctx context.Context, accountID, upTo int64, shownAt time.Time) (int64, error) {
	if upTo < 1 {
		return 0, ValidationError{Field: "up_to", Message: UpToMessage}
	}
	if shownAt.IsZero() {
		return 0, ValidationError{Field: "created_at", Message: ShownAtMessage}
	}
	n, err := s.q.ClearUpdates(ctx, sqlcgen.ClearUpdatesParams{
		Now: s.now().UTC(), AccountID: accountID, UpTo: upTo, ShownAt: shownAt,
	})
	if err != nil {
		return 0, fmt.Errorf("service: Clear: %w", err)
	}
	return n, nil
}

// ownKindAction is the moderator action whose decision an own row reports
// (quick 261127-kn7), "" for a row no decision makes (own_review) or any
// other kind.
func ownKindAction(k UpdateKind) string {
	switch k {
	case UpdateOwnShown, UpdateOwnKept, UpdateOwnLookedAt, UpdateOwnCommentKept:
		return ModerationActionKeep
	case UpdateOwnRemoved, UpdateOwnCommentRemoved:
		return ModerationActionRemove
	case UpdateOwnRestored, UpdateOwnCommentRestored:
		return ModerationActionRestore
	case UpdateOwnStaysRemoved:
		return ModerationActionKeepRemoved
	}
	return ""
}

// moderatorMessagesForPage reads the moderator decisions behind the own rows
// of one page (quick 261127-kn7): one read of the decisions on the reports of
// the own report rows, made only when the page holds one, and one read of the
// decisions on the reader's own comments on the reports of the own comment
// rows, made only when the page holds one.
func (s *UpdatesService) moderatorMessagesForPage(ctx context.Context, accountID int64, rows []sqlcgen.UpdatesForAccountRow) (reports, comments []decisionMessage, err error) {
	var reportIDs, commentReportIDs []int64
	seenR, seenC := map[int64]struct{}{}, map[int64]struct{}{}
	for _, row := range rows {
		if row.ReportID == nil {
			continue
		}
		kind := UpdateKind(row.Kind)
		if ownKindAction(kind) == "" {
			continue
		}
		switch {
		case kind.IsOwnReport():
			if _, dup := seenR[*row.ReportID]; !dup {
				seenR[*row.ReportID] = struct{}{}
				reportIDs = append(reportIDs, *row.ReportID)
			}
		case kind.IsOwnComment():
			if _, dup := seenC[*row.ReportID]; !dup {
				seenC[*row.ReportID] = struct{}{}
				commentReportIDs = append(commentReportIDs, *row.ReportID)
			}
		}
	}
	if len(reportIDs) > 0 {
		got, err := s.q.ModeratorMessagesForReports(ctx, reportIDs)
		if err != nil {
			return nil, nil, fmt.Errorf("service: List: reading moderator messages: %w", err)
		}
		for _, g := range got {
			reports = append(reports, decisionMessage{ReportID: g.ReportID, Action: g.Action, At: g.CreatedAt, Message: derefString(g.Message)})
		}
	}
	if len(commentReportIDs) > 0 {
		got, err := s.q.CommentModeratorMessagesForAccount(ctx, sqlcgen.CommentModeratorMessagesForAccountParams{
			AccountID: accountID, ReportIds: commentReportIDs,
		})
		if err != nil {
			return nil, nil, fmt.Errorf("service: List: reading comment moderator messages: %w", err)
		}
		for _, g := range got {
			// Quick 261127-qub: a comment Remove's reason too.
			comments = append(comments, decisionMessage{ReportID: g.ReportID, Action: g.Action, At: g.CreatedAt,
				Message: derefString(g.Message), Reason: RemovalReason(derefString(g.Reason))})
		}
	}
	return reports, comments, nil
}
