// feed.go holds the read-side shapes GET /api/reports returns: the view
// type, the listability predicate and the viewer's-own-vote lookup. Unlike
// visibility.go, this file deliberately DOES consume generated store
// types — it is the layer that turns 02-04's read path into the value the
// handler serialises, so this file's import set is NOT visibility.go's
// time-only parallelism seam and must not be held to that constraint.

package service

import (
	"context"
	"time"

	sqlcgen "pinalert/internal/store/sqlc"
)

// WrittenLabelThreshold is the one 30 minute constant behind the "Written 4
// hours ago" line: a report shows a written time only when it was uploaded
// more than this long after the client wrote it. Every surface reads it
// through WrittenAtForDisplay (D-19).
const WrittenLabelThreshold = 30 * time.Minute

// WrittenAtForDisplay returns a copy of the client written time when the
// upload came more than WrittenLabelThreshold after it was written, otherwise
// nil. It is display only: it never feeds Resolve, the listability filter, the
// order, created_at or expires_at (R-05). Clamping the stored value is
// ClampWrittenAt's job (04-17).
func WrittenAtForDisplay(createdAt time.Time, written *time.Time) *time.Time {
	if written == nil || createdAt.Sub(*written) <= WrittenLabelThreshold {
		return nil
	}
	w := *written
	return &w
}

// ReportView is what a read path returns; Report alone is what the write
// path returns, so a freshly submitted report is never handed a visibility
// nobody resolved. Visibility and VisibilityReason are Resolve's own answer
// and its own explanation, copied verbatim and never recomputed by a
// caller (TRUST-02, T-02-04). ViewerVote and IsOwnReport are
// viewer-specific and therefore make this type unsafe to cache across
// callers. ViewerVote is empty when the viewer has no standing content
// vote. Trust is built by BuildTrust from the same batched rows as the
// visibility. Unlike ViewerVote and IsOwnReport, it is viewer independent
// (D-21).
//
// View is ViewOf's answer for the report at the read's own clock. History is
// nil for active and disputed views and holds how the report ended for
// resolved and past views. ViewerResolution and UndosLeft are viewer specific
// like ViewerVote: ViewerResolution is the viewer's own standing resolution
// vote or empty, and UndosLeft is how many take backs the viewer has left on
// this report, UndoLimit when nothing was spent or the count was not read, and
// 0 once the report has faded, because nothing can be undone then.
// Approximate is true only when CoarsenFinishedRescue changed the report, so a
// reader can say the spot is a blurred one.
//
// WrittenAt and ViewerFlagged are viewer or display data filled from the
// batched extras read: WrittenAt is WrittenAtForDisplay's answer, ViewerFlagged
// is viewer specific like ViewerVote, and neither reaches the wire in this plan
// (04-17 adds written_at, 04-20 viewer_flagged).
type ReportView struct {
	Report
	Visibility       Visibility
	VisibilityReason ResolveReason
	View             FeedView
	History          *HistoryFacts
	ViewerVote       VoteValue
	ViewerResolution VoteValue
	IsOwnReport      bool
	UndosLeft        int
	Approximate      bool
	Trust            Trust
	WrittenAt        *time.Time
	ViewerFlagged    bool
	// ViewerFollows is true when the reader posted this report or holds a vote
	// row of any kind on it (ViewerFollows in follow.go, D-09, D-10). ViewerMuted
	// is true when the reader turned updates off for it (D-11). Both are viewer
	// specific like ViewerVote and never say who else follows or muted. Follows is
	// filled from the vote rows the read already holds and Muted from the one
	// batched extras read, so neither adds a round trip. Both stay false on the
	// finished views of the Past read.
	ViewerFollows bool
	ViewerMuted   bool
	// ConfirmedByPeople is the server authored Show Confirmed membership
	// (ConfirmedByPeople in confirmed.go). Resolve never reads it.
	ConfirmedByPeople bool
	// KeptByReliableFilter is the server authored membership of the opt in Only
	// Reliable reporters tick (KeptByReliableFilter in reliablefilter.go): true
	// when the reporter's tag is Reliable reporter or the report is serious.
	// Only the reader's own tick reads it; nothing is hidden by default and
	// Resolve never reads it.
	KeptByReliableFilter bool
	// CommentCount is the number of comments everyone can see on this report, a
	// reply included: clear and not deleted only, never a held comment, so every
	// reader gets the same number (D-03). It comes from the one batched extras read.
	CommentCount int
	// CommentsOpen is the server's word on whether people may still comment, reply
	// and like: true for an active or disputed report, false for a resolved, faded
	// or withheld one (CommentsOpen in comments.go). The page never decides it (D-15).
	CommentsOpen bool
	// ConfirmExtends is the server's word on whether a confirmation from a new
	// spot would still move this report's fade time (ConfirmExtends in expiry.go).
	// Display only, and never read by Resolve (backlog 999.12).
	ConfirmExtends bool
	// BeingChecked is true while flags from different places have the Being
	// checked mark on this serious report and no moderator has looked yet
	// (quick 261118-saj). It is the same for every reader, display only, never
	// read by Resolve, and says nothing about who flagged or how many did.
	BeingChecked bool
	// ReporterProfilePath is "/u/" plus the reporter's username, set only when the
	// reporter is a live account with a clear username, is not deleted and has not
	// blocked the reader, and only on a live view (Active or Disputed). Amended
	// 2026-12-08 (owner): the reader's own report carries it too. It is viewer dependent, so it sits on the row beside
	// IsOwnReport and must never move into Trust, which is built once and
	// compared byte for byte across the feed and the vote response (D-04, D-12).
	// Every finished view leaves it empty: report ids are sequential, so a
	// finished row tied to a username could be matched to its exact point
	// (D-20, review B1).
	ReporterProfilePath string
	// ReporterName is the reporter's display name, set only beside
	// ReporterProfilePath and under the same rule (quick 261201-juk). It is viewer
	// dependent like the path, never inside Trust (D-04, D-12), and empty on every
	// finished view (D-20).
	ReporterName string
	// reporterAccountID is the reporter's account, kept for service code that
	// needs it later (mute and follow notes). It is unexported and never
	// serialised, so no account id reaches the wire (T-09-34).
	reporterAccountID int64
}

// ReporterAccount is the reporter's account id, or 0 when the report has no
// account. It is for service code only; handlers must not put it on the wire.
func (v ReportView) ReporterAccount() int64 { return v.reporterAccountID }

// profilePathMap turns the profile path rows into account id to "/u/name".
func profilePathMap(rows []sqlcgen.PublicProfilePathsForViewerRow) map[int64]string {
	out := make(map[int64]string, len(rows))
	for _, r := range rows {
		out[r.ID] = "/u/" + r.Username
	}
	return out
}

// loadProfilePaths reads, in one batched query, which of the page's reporters
// have a profile the viewer may open. A viewer of 0 (nobody identified) reads
// nothing, and the viewer's own account is never asked for, because your own
// report links nowhere. It returns an empty map when there is nothing to ask.
func loadProfilePaths(ctx context.Context, q interface {
	PublicProfilePathsForViewer(ctx context.Context, arg sqlcgen.PublicProfilePathsForViewerParams) ([]sqlcgen.PublicProfilePathsForViewerRow, error)
}, viewerAccountID int64, reporterByReport map[int64]*int64) (map[int64]string, error) {
	if viewerAccountID == 0 {
		return nil, nil
	}
	seen := make(map[int64]struct{}, len(reporterByReport))
	accounts := make([]int64, 0, len(reporterByReport))
	for _, id := range reporterByReport {
		if id == nil {
			continue
		}
		if _, ok := seen[*id]; ok {
			continue
		}
		seen[*id] = struct{}{}
		accounts = append(accounts, *id)
	}
	if len(accounts) == 0 {
		return nil, nil
	}
	rows, err := q.PublicProfilePathsForViewer(ctx, sqlcgen.PublicProfilePathsForViewerParams{AccountIds: accounts, ViewerID: viewerAccountID})
	if err != nil {
		return nil, err
	}
	return profilePathMap(rows), nil
}

// ListableInAll reports whether a report with visibility v belongs in the Show
// menu's All read: Live, Provisional and Hidden together, which is the union of
// ListableInFeed(false) and ListableInFeed(true). The server sends every report
// with its view word and the client groups them (Live and Provisional first,
// Hidden last). Retracted never appears, because a resolved report is out of the
// live feed (D-12). ListableInFeed is untouched. Written as a switch with a fail
// closed default so a state added later can never leak in.
func (v Visibility) ListableInAll() bool {
	switch v {
	case VisibilityLive, VisibilityProvisional, VisibilityHidden:
		return true
	default:
		return false
	}
}

// ListableInFeed reports whether a report with visibility v should appear
// in GET /api/reports's result given includeDisputed. The flag selects
// between two DISJOINT views rather than widening one: exactly one of them
// contains any given non-retracted report, never both, never neither. The
// default view (includeDisputed false) is Live plus Provisional (D-08,
// D-09 — Provisional is dimmed and labelled client-side in 02-06, not
// filtered here). The disputed view (includeDisputed true) is Hidden
// alone, served to the list and the map pins together because one
// endpoint feeds both (D-10, D-11). Retracted appears in neither view,
// because D-12 removes a resolved report from the live feed and map
// immediately. It stays visible on two other surfaces: the Activity page and
// the Resolved group of the Past tab (D-25).
// "Show disputed" reveals disputed reports, not resolved ones — folding
// the two together is the likely future mistake this comment exists to
// prevent.
//
// Pre-existing consequence, made more visible by this partition and not a
// regression it introduces: D-06's critical-bypass rung sits above the
// dispute rung in Resolve(), so a critical or rescue-needed report stays
// Live however heavily it is disputed, and therefore never appears in the
// disputed view.
//
// This reverses a documented earlier choice: this function previously
// unioned Hidden into the default view instead of partitioning, matching
// 02-RESEARCH.md's data-flow diagram at the time. That additive reading
// was never required by D-10 or D-11's locked text in 02-CONTEXT.md — it
// was an interpretation carried into this function and the diagram one
// layer below the decision. The user reported the resulting symptom twice
// (02-UAT.md Test 9, ROADMAP.md backlog entry Phase 999.2) before this was
// corrected by gap-closure plan 02-12.
//
// Written as a switch with an explicit default so an unrecognised value
// fails closed rather than leaking into a feed.
func (v Visibility) ListableInFeed(includeDisputed bool) bool {
	switch v {
	case VisibilityLive, VisibilityProvisional:
		return !includeDisputed
	case VisibilityHidden:
		return includeDisputed
	case VisibilityRetracted:
		return false
	default:
		return false
	}
}

// ViewerContentVote returns the viewer's own standing content vote
// (confirm or dispute) for reportID, or the empty VoteValue when there is
// none. It reads the SAME batched slice BuildVoteTally reads, so the vote a
// viewer sees echoed back and the visibility the report shows are computed
// from one read and cannot disagree. It is deliberately scoped to
// VoteKindContent, because the field answers "is this report still true"
// and not "did you try to close it" (D-02's two separately-tracked
// signals). CurrentVotesForReports is already DISTINCT ON (report_id,
// account_id, kind), so at most one content row per viewer per report
// exists and returning the first match is exact rather than a heuristic. A
// viewerAccountID of 0 matches nothing because accounts.id is a BIGSERIAL
// starting at 1, which is what makes 0 a safe "no identified viewer"
// sentinel.
func ViewerContentVote(rows []sqlcgen.CurrentVotesForReportsRow, reportID int64, viewerAccountID int64) VoteValue {
	if viewerAccountID == 0 {
		return ""
	}
	for _, row := range rows {
		if row.ReportID != reportID || row.AccountID != viewerAccountID {
			continue
		}
		if VoteKind(row.Kind) != VoteKindContent {
			continue
		}
		v := VoteValue(row.Value)
		if v == VoteConfirm || v == VoteDispute {
			return v
		}
	}
	return ""
}
