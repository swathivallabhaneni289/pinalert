// historyread.go holds the history reads of the report service (plan 03.1-06):
// the viewer fields every read path fills, and the reads behind the Past tab,
// the empty Active tab counts and a report link. Membership of every view comes
// from Resolve and ViewOf only. There is no second visibility authority here
// and no SQL predicate behind it (T-02-04, D-03).

package service

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"

	sqlcgen "pinalert/internal/store/sqlc"
)

// HistoryQuery is one Past read: a centre, a radius, the viewer from the gate
// and an optional category chip ("" means all). Defaults and bounds on RadiusKm
// are the handler's job, like NearbyQuery.
type HistoryQuery struct {
	Latitude        float64
	Longitude       float64
	RadiusKm        float64
	ViewerAccountID int64
	Category        Category
}

// HistoryPage is the Past read: the Resolved group first, then the Expired
// group, each at most HistoryGroupCap long. ResolvedCut and ExpiredCut are true
// when that group had more than HistoryGroupCap entries kept, so the cap line is
// honest. ResolvedPartial and ExpiredPartial are separate: true when a candidate
// read that feeds the group was truncated, so reports that belong in the group
// may be missing even when fewer than HistoryGroupCap were kept (WR-02). The
// open read feeds Resolved only; the expired read feeds both groups.
type HistoryPage struct {
	Reports         []ReportView
	ResolvedCut     bool
	ExpiredCut      bool
	ResolvedPartial bool
	ExpiredPartial  bool
}

// historyCandidate is one report the Past read may list. expired says it came
// from the expired set, which is the only place a Past entry can come from.
type historyCandidate struct {
	report  Report
	expired bool
}

// readContext is what one request's batched reads gave: the reporter account of
// each report, the reporters' composed signals and the vote rows by report.
type readContext struct {
	reporterByReport map[int64]*int64
	signals          map[int64]ReporterSignal
	votesByReport    map[int64][]sqlcgen.CurrentVotesForReportsRow
	// extrasByReport holds the stored moderation state of each candidate, from
	// the one ReportExtrasForReports read (R-01).
	extrasByReport map[int64]sqlcgen.ReportExtrasForReportsRow
	// profilePaths maps a reporter account to "/u/username" for the reporters the
	// viewer may open. Only Focus fills it (the one read that shows a live report
	// to an identified reader); every other read leaves it nil (D-04, D-20).
	profilePaths map[int64]string
	// reporterNames maps the same accounts to their display names (quick
	// 261201-juk). Filled only beside profilePaths.
	reporterNames map[int64]string
}

// The three candidate row types are the same twelve columns as NearbyReports,
// in the same order, so each converts to NearbyReportsRow and shares its mapper.
// A column added to one query and not the others fails to compile here.
func reportFromExpiredRow(row sqlcgen.ExpiredReportsInWindowRow) Report {
	return reportFromNearbyRow(sqlcgen.NearbyReportsRow(row))
}

func reportFromOpenRow(row sqlcgen.OpenReportsInAreaRow) Report {
	return reportFromNearbyRow(sqlcgen.NearbyReportsRow(row))
}

func reportFromFocusRow(row sqlcgen.ReportForFocusRow) Report {
	return reportFromNearbyRow(sqlcgen.NearbyReportsRow(row))
}

// candidateSet is what the two candidate reads gave. ExpiredTruncated and
// OpenTruncated say a read had more rows than its cap, so rows that belong in a
// view were dropped. The reads are asked for cap+1 rows: getting the cap+1th
// row back proves something was dropped, and getting exactly the cap proves
// nothing was. The queries carry no vote predicate (history.sql point (d)), so
// a truncated open read can hold live reports that crowd resolved ones out, and
// the service cannot tell which. It says so instead of staying silent (WR-02).
type candidateSet struct {
	Candidates       []historyCandidate
	ExpiredTruncated bool
	OpenTruncated    bool
}

// historyCandidates runs the two bounded candidate reads and returns the
// expired ones first, then the open ones, each id once (Pitfall 9). The two
// sets are separate reads with separate caps so live reports can never crowd
// expired ones out (Pitfall 2). Both take the one instant the caller judges
// against. A read that returned more than its cap is trimmed to the cap and flagged on the result.
func (s *ReportService) historyCandidates(ctx context.Context, lat, lon, radiusKm float64, now, windowStart time.Time) (candidateSet, error) {
	latMin, latMax, lonMin, lonMax := BoundingBox(lat, lon, radiusKm)
	expired, err := s.q.ExpiredReportsInWindow(ctx, sqlcgen.ExpiredReportsInWindowParams{
		Lat:         lat,
		Lon:         lon,
		Now:         now,
		WindowStart: windowStart,
		LatMin:      latMin,
		LatMax:      latMax,
		LonMin:      lonMin,
		LonMax:      lonMax,
		RadiusKm:    radiusKm,
		RowCap:      int32(HistoryExpiredCandidateCap + 1),
	})
	if err != nil {
		return candidateSet{}, err
	}
	open, err := s.q.OpenReportsInArea(ctx, sqlcgen.OpenReportsInAreaParams{
		Lat:      lat,
		Lon:      lon,
		Now:      now,
		LatMin:   latMin,
		LatMax:   latMax,
		LonMin:   lonMin,
		LonMax:   lonMax,
		RadiusKm: radiusKm,
		RowCap:   int32(HistoryOpenCandidateCap + 1),
	})
	if err != nil {
		return candidateSet{}, err
	}
	truncatedExpired := len(expired) > HistoryExpiredCandidateCap
	if truncatedExpired {
		expired = expired[:HistoryExpiredCandidateCap]
	}
	truncatedOpen := len(open) > HistoryOpenCandidateCap
	if truncatedOpen {
		open = open[:HistoryOpenCandidateCap]
	}
	out := make([]historyCandidate, 0, len(expired)+len(open))
	seen := make(map[int64]struct{}, len(expired)+len(open))
	for _, row := range expired {
		if _, ok := seen[row.ID]; ok {
			continue
		}
		seen[row.ID] = struct{}{}
		out = append(out, historyCandidate{report: reportFromExpiredRow(row), expired: true})
	}
	for _, row := range open {
		if _, ok := seen[row.ID]; ok {
			continue
		}
		seen[row.ID] = struct{}{}
		out = append(out, historyCandidate{report: reportFromOpenRow(row)})
	}
	return candidateSet{
		Candidates:       out,
		ExpiredTruncated: truncatedExpired,
		OpenTruncated:    truncatedOpen,
	}, nil
}

// loadReadContext runs the batched reads of a request over the given report
// ids, in the same order Nearby does: reporter accounts once, then (only when
// withSignals and there is at least one account) the reporters' history, then
// the current votes once over the ids and the history ids, then the signals.
// Without withSignals only the reporter and vote reads run, which is all a
// count needs.
//
// viewerAccountID goes to the one extras read, which answers the viewer's own
// mute (D-11). Focus passes the reader. History and RecentHistoryCounts pass 0:
// the Past tab and the counts need only the moderation state, and the Past
// tab's views carry neither viewer_follows nor viewer_muted (History clears
// ViewerFollows), so no viewer flag or mute is read for them.
//
// Amended 2026-12-09 (owner: "If we blocked it, just keep it hidden. We don't
// have to see it."): History and RecentHistoryCounts now pass the reader too,
// because the same read answers whether the reader blocked each poster
// (reporter_blocked, read by classify). The Past views still carry neither
// viewer_follows nor viewer_muted (History clears the one and never sets the
// other). Their comment count now leaves out the comments of people the reader
// blocked, the same count the feed and a report link give that reader.
func (s *ReportService) loadReadContext(ctx context.Context, ids []int64, now time.Time, withSignals bool, viewerAccountID int64) (readContext, error) {
	reporterRows, err := s.q.ReporterAccountsForReports(ctx, ids)
	if err != nil {
		return readContext{}, err
	}
	reporterByReport := make(map[int64]*int64, len(reporterRows))
	for _, rr := range reporterRows {
		reporterByReport[rr.ReportID] = rr.ReporterAccountID
	}

	var accounts []int64
	var history []sqlcgen.ReporterHistoryReportsRow
	if withSignals {
		accounts = pageReporterAccounts(ids, reporterByReport)
		if len(accounts) > 0 {
			history, err = s.q.ReporterHistoryReports(ctx, reporterHistoryParams(accounts, now))
			if err != nil {
				return readContext{}, err
			}
		}
	}

	voteRows, err := s.q.CurrentVotesForReports(ctx, voteReadIDs(ids, history))
	if err != nil {
		return readContext{}, err
	}
	// One extras read over the candidate ids, never the history ids. The viewer
	// id is the caller's: 0 for History and the counts, which need only the
	// moderation state (R-01), and the reader for Focus, for the mute (D-11).
	extraRows, err := s.q.ReportExtrasForReports(ctx, sqlcgen.ReportExtrasForReportsParams{ReportIds: ids, ViewerAccountID: viewerAccountID})
	if err != nil {
		return readContext{}, err
	}
	extrasByReport := make(map[int64]sqlcgen.ReportExtrasForReportsRow, len(extraRows))
	for _, ex := range extraRows {
		extrasByReport[ex.ReportID] = ex
	}
	rc := readContext{
		reporterByReport: reporterByReport,
		votesByReport:    voteRowsByReport(voteRows),
		extrasByReport:   extrasByReport,
	}
	if withSignals {
		rc.signals, err = reporterSignalsWith(ctx, s.signals, accounts, history, voteRows, now)
		if err != nil {
			return readContext{}, err
		}
	}
	return rc, nil
}

// classified is the one answer the resolver gives for one candidate: the
// visibility and reason from Resolve, the view from ViewOf and, for a resolved
// view, the closure replayed from the same rows.
type classified struct {
	visibility Visibility
	reason     ResolveReason
	view       FeedView
	tally      VoteTally
	closure    Closure
	reporterID *int64
	votes      []sqlcgen.CurrentVotesForReportsRow
	// commentCount and viewerCommented come from the one extras read (D-03,
	// PAGE-02); both are zero for a candidate with no extras row.
	commentCount    int
	viewerCommented bool
	// beingChecked is the Being checked mark from the same extras read (quick
	// 261118-saj); false for a candidate with no extras row.
	beingChecked bool
}

// classify asks the one resolver about one candidate. Nothing here re derives a
// rung: Resolve decides the visibility, ViewOf the view and ClosureOf the
// closure, all at the request's single now (D-03, D-25). The resolver sees the
// stored moderation state, so a held or removed report answers withheld and has
// the none view. A candidate with no extras row also gets the none view before
// Resolve, so it fails closed.
//
// Amended 2026-12-09 (owner: "If we blocked it, just keep it hidden. We don't
// have to see it."): a candidate whose poster the reader blocked also gets the
// none view before Resolve, so Focus answers it unavailable (the same answer a
// removed report gives), and History, the empty Active tab counts, the profile
// list and the follow note read leave it out. The flag is the reader's own and
// comes from the one extras read, which therefore must be given the reader.
func classify(c historyCandidate, rc readContext, now time.Time) classified {
	r := c.report
	reporterID := rc.reporterByReport[r.ID]
	votes := rc.votesByReport[r.ID]
	ex, ok := rc.extrasByReport[r.ID]
	if !ok || ex.ReporterBlocked {
		return classified{view: FeedViewNone, reporterID: reporterID, votes: votes}
	}
	tally := BuildVoteTally(votes, r.ID, reporterID)
	meta := ReportMeta{Severity: r.Severity, Category: r.Category, Moderation: ModerationState(ex.ModerationState)}
	vis, reason := Resolve(meta, tally, now)
	view := ViewOf(vis, r.ExpiresAt, now)
	out := classified{visibility: vis, reason: reason, view: view, tally: tally, reporterID: reporterID, votes: votes, commentCount: int(ex.CommentCount), viewerCommented: ex.ViewerCommented, beingChecked: ex.BeingChecked}
	if view == FeedViewResolved {
		out.closure = ClosureOf(votes, r.ID, reporterID)
	}
	return out
}

// inHistory says whether a classified candidate is listed in the window: a
// resolved one whose current closure began after the window start, or an
// expired one that came from the expired set. Active and disputed candidates,
// and anything ViewOf does not list, are never history.
func (c classified) inHistory(fromExpiredSet bool, windowStart time.Time) bool {
	switch c.view {
	case FeedViewResolved:
		return c.closure.At.After(windowStart)
	case FeedViewPast:
		return fromExpiredSet
	default:
		return false
	}
}

// viewInput is everything one report view is built from.
type viewInput struct {
	Report          Report
	Class           classified
	Signals         map[int64]ReporterSignal
	ViewerAccountID int64
	Centre          GeoPoint
	Now             time.Time
	// ProfileCoarse is set only by the profile read (plan 09-05, D-07): the
	// finished view is then blurred with CoarsenFinishedForProfile, at precision 5
	// for every category (Rescue too since review IN-T01), and its distance is measured
	// from ProfileCentre, which is nil when the reader gave no centre.
	ProfileCoarse bool
	ProfileCentre *GeoPoint
	// ProfilePaths maps a reporter account to the path of the profile the viewer
	// may open (D-04). Nil on every read that does not link a name.
	ProfilePaths map[int64]string
	// ReporterNames maps the same accounts to their display names, read only for
	// the accounts ProfilePaths holds (quick 261201-juk).
	ReporterNames map[int64]string
}

// baseView builds the fields every read path fills, the same way Nearby does:
// the resolver's answer, the viewer's own votes and the trust object.
func baseView(in viewInput) ReportView {
	r := in.Report
	c := in.Class
	meta := ReportMeta{Severity: r.Severity, Category: r.Category}
	isOwn := in.ViewerAccountID != 0 && c.reporterID != nil && *c.reporterID == in.ViewerAccountID
	// Built first so the reliable tick reads the tag from the same trust object
	// the report carries.
	trust := BuildTrust(TrustInput{
		Rows:              c.votes,
		ReportID:          r.ID,
		ReporterAccountID: c.reporterID,
		Meta:              meta,
		Visibility:        c.visibility,
		CreatedAt:         r.CreatedAt,
		ExpiresAt:         r.ExpiresAt,
		Now:               in.Now,
		Reporter:          reporterSignalRef(in.Signals, c.reporterID),
	})
	var reporterAccount int64
	var profilePath, reporterName string
	// Amended 2026-12-08 (owner: "my report should also open with my username
	// and the ring like anyother report"): the reader's own report carries its
	// path and name too; finished views still clear both below (D-20).
	if c.reporterID != nil {
		reporterAccount = *c.reporterID
		profilePath = in.ProfilePaths[reporterAccount]
		if profilePath != "" {
			reporterName = in.ReporterNames[reporterAccount]
		}
	}
	return ReportView{
		ReporterProfilePath: profilePath,
		ReporterName:        reporterName,
		reporterAccountID:   reporterAccount,
		Report:              r,
		Visibility:          c.visibility,
		VisibilityReason:    c.reason,
		View:                c.view,
		ViewerVote:          ViewerContentVote(c.votes, r.ID, in.ViewerAccountID),
		ViewerResolution:    ViewerResolution(c.votes, r.ID, in.ViewerAccountID),
		IsOwnReport:         isOwn,
		// The reader's follow state from the vote rows already held (D-09, D-10).
		// ViewerMuted is set by Focus from its extras read; History leaves both
		// false.
		ViewerFollows: ViewerFollows(c.votes, r.ID, in.ViewerAccountID, isOwn, c.viewerCommented),
		// Server authored Show Confirmed membership, as Nearby fills it. A finished
		// report is never active, so it is false; a linked active report is exact.
		ConfirmedByPeople: ConfirmedByPeople(c.visibility, c.view, c.tally),
		Trust:             trust,
		// Server authored Only Reliable reporters membership, as Nearby fills it
		// (NOTIF-04, D-26).
		KeptByReliableFilter: KeptByReliableFilter(trust.Reporter.Tag, meta),
		// The real comment count and the server's open state (D-03, D-15), from the
		// extras row and the visibility the resolver already gave.
		CommentCount: c.commentCount,
		CommentsOpen: CommentsOpen(c.visibility, r.ExpiresAt, in.Now),
		// The server's word on the popup's promise (backlog 999.12): false on every
		// finished view by construction.
		ConfirmExtends: ConfirmExtends(r.Severity, c.visibility, r.CreatedAt, r.ExpiresAt, in.Now),
		// The Being checked mark, display only (quick 261118-saj).
		BeingChecked: c.beingChecked,
	}
}

// buildFinishedView builds the view of a resolved or past report: the base
// fields, the history facts and then the one coarsening of a finished Rescue
// report. Every finished view leaves the service through here, so no read path
// can forget the blur (T-31-25, D-23). The distance is measured from the query
// centre to the coarse point. The profile read sets ProfileCoarse, which picks
// the profile coarsener (every category blurred) instead of the Rescue one.
func buildFinishedView(in viewInput) ReportView {
	v := baseView(in)
	// No finished view links a username (D-20, review B1): report ids are
	// sequential, so a finished row tied to a name could be matched to its exact
	// point. Every finished view leaves the service through here.
	v.ReporterProfilePath = ""
	v.ReporterName = ""
	c := in.Class
	outcome := OutcomeNeutral
	if c.view == FeedViewPast {
		meta := ReportMeta{Severity: in.Report.Severity, Category: in.Report.Category}
		outcome = ClassifyOutcome(meta, c.tally, in.Report.ExpiresAt, in.Now)
	}
	viewerIsReporter := in.ViewerAccountID != 0 && c.reporterID != nil && *c.reporterID == in.ViewerAccountID
	v.History = BuildHistoryFacts(c.view, c.closure, viewerIsReporter, outcome, c.tally.ConfirmCells, in.Report.CreatedAt, in.Report.ExpiresAt)
	if in.ProfileCoarse {
		v.Report = CoarsenFinishedForProfile(v.Report, in.ProfileCentre)
		v.Approximate = true
	} else {
		centre := in.Centre
		v.Report, v.Approximate = CoarsenFinishedRescue(v.Report, true, &centre)
	}
	// A blurred report lists no comments (CommentService.List, 03.1 D-23), so
	// its views say 0 as well: the count matches the list, and it tells no
	// stranger how much a rescue was discussed (review WR-S03).
	if v.Approximate {
		v.CommentCount = 0
	}
	return v
}

// RecentQuery is the area of a 24 hour count read. ViewerAccountID is the
// reader from the gate (amended 2026-12-09, owner: "If we blocked it, just keep
// it hidden. We don't have to see it."): a report whose poster the reader
// blocked is not counted, so the counts match what Ended nearby lists for the
// same reader. 0 blocks nobody.
type RecentQuery struct {
	Latitude        float64
	Longitude       float64
	RadiusKm        float64
	ViewerAccountID int64
}

// RecentCounts is what the empty Active tab says happened lately (D-12): how
// many reports were resolved and how many faded in the last RecentWindow.
type RecentCounts struct {
	Resolved int
	Expired  int
}

// RecentHistoryCounts counts what was resolved and what faded in the last
// RecentWindow near the centre, from real data (D-12). It is its own method so
// the pinned empty page of Nearby still costs zero extra reads (Pitfall 4): the
// handler calls it only when the view is active, no category is set and Nearby
// returned nothing. It reuses the two candidate reads with a 24 hour window
// start, then makes one reporter read and one vote read, because BuildVoteTally
// needs the reporter id. It reads no reporter history and no undo counts, and
// both empty candidate sets return zeros after the two candidate reads.
//
// The counts can under report. When a candidate read was truncated
// (see candidateSet), reports that belong in the count may be outside the
// set, and with no vote predicate in SQL the service cannot know how many. The
// wire shape has no field for this, so the counts stay as read here. History
// carries the same fact on its partial flags.
func (s *ReportService) RecentHistoryCounts(ctx context.Context, q RecentQuery) (RecentCounts, error) {
	now := s.now().UTC()
	windowStart := now.Add(-RecentWindow)

	set, err := s.historyCandidates(ctx, q.Latitude, q.Longitude, q.RadiusKm, now, windowStart)
	if err != nil {
		return RecentCounts{}, err
	}
	cands := set.Candidates
	if len(cands) == 0 {
		return RecentCounts{}, nil
	}
	ids := make([]int64, 0, len(cands))
	for _, c := range cands {
		ids = append(ids, c.report.ID)
	}
	rc, err := s.loadReadContext(ctx, ids, now, false, q.ViewerAccountID)
	if err != nil {
		return RecentCounts{}, err
	}
	var out RecentCounts
	for _, c := range cands {
		cl := classify(c, rc, now)
		if !cl.inHistory(c.expired, windowStart) {
			continue
		}
		switch cl.view {
		case FeedViewResolved:
			out.Resolved++
		case FeedViewPast:
			out.Expired++
		}
	}
	return out, nil
}

// FocusStatus is the answer word of a report link read. The words are the wire
// words.
type FocusStatus string

const (
	// FocusOK means the report is shown. It holds outside the radius and outside
	// the history window when the report is still listed in some view.
	FocusOK FocusStatus = "ok"
	// FocusTooOld means the report ended more than HistoryWindow ago. It reveals
	// only that an id once existed.
	FocusTooOld FocusStatus = "too_old"
	// FocusUnavailable is the one answer for an id that does not exist and for
	// any state no view lists, so a later moderation state is never revealed
	// (T-31-26).
	FocusUnavailable FocusStatus = "unavailable"
)

// FocusQuery is one report link read. ViewerAccountID comes from the gate. The
// centre is the reader's own, used for the distance and for the blur of a
// finished Rescue report.
type FocusQuery struct {
	ReportID        int64
	Latitude        float64
	Longitude       float64
	ViewerAccountID int64
}

// FocusResult is a status and, only for FocusOK, the view.
type FocusResult struct {
	Status FocusStatus
	View   *ReportView
}

// Focus reads one report by id for a /?report=ID link (D-11, D-28). The order
// is part of the specification:
//
//  1. Capture now once. ReportForFocus reads the row with no expiry, area or
//     radius predicate. pgx.ErrNoRows is FocusUnavailable; any other error is
//     returned.
//  2. A report whose expiry is at or before now minus HistoryWindow is
//     FocusTooOld, and no further read runs.
//  3. Reporter, history, votes and signals like a one report History, then
//     classify with the same Resolve, ViewOf and ClosureOf.
//  4. A view of none is FocusUnavailable. A resolved report whose closure is
//     older than the window is FocusTooOld. A disputed report is shown, because
//     a link opens any report that some tab lists.
//  5. Finished views go through buildFinishedView, so a finished Rescue report
//     is blurred on this path exactly like History. Live views carry the same
//     fields Nearby fills.
//  6. attachUndos for the one view.
func (s *ReportService) Focus(ctx context.Context, q FocusQuery) (FocusResult, error) {
	now := s.now().UTC()
	windowStart := now.Add(-HistoryWindow)

	row, err := s.q.ReportForFocus(ctx, sqlcgen.ReportForFocusParams{
		Lat:      q.Latitude,
		Lon:      q.Longitude,
		ReportID: q.ReportID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return FocusResult{Status: FocusUnavailable}, nil
	}
	if err != nil {
		return FocusResult{}, err
	}
	if !row.ExpiresAt.After(windowStart) {
		return FocusResult{Status: FocusTooOld}, nil
	}

	r := reportFromFocusRow(row)
	rc, err := s.loadReadContext(ctx, []int64{r.ID}, now, true, q.ViewerAccountID)
	if err != nil {
		return FocusResult{}, err
	}
	cand := historyCandidate{report: r, expired: !r.ExpiresAt.After(now)}
	cl := classify(cand, rc, now)
	// The profile link of a live report (D-04). A finished view clears it in
	// buildFinishedView, so the read is skipped when the view is not live.
	if cl.view == FeedViewActive || cl.view == FeedViewDisputed {
		rc.profilePaths, err = loadProfilePaths(ctx, s.q, q.ViewerAccountID, rc.reporterByReport)
		if err != nil {
			return FocusResult{}, err
		}
		rc.reporterNames, err = loadReporterNames(ctx, s.q, rc.profilePaths)
		if err != nil {
			return FocusResult{}, err
		}
	}
	in := viewInput{
		Report:          r,
		Class:           cl,
		Signals:         rc.signals,
		ViewerAccountID: q.ViewerAccountID,
		Centre:          GeoPoint{Lat: q.Latitude, Lon: q.Longitude},
		Now:             now,
		ProfilePaths:    rc.profilePaths,
		ReporterNames:   rc.reporterNames,
	}

	var view ReportView
	switch cl.view {
	case FeedViewResolved:
		if !cl.closure.At.After(windowStart) {
			return FocusResult{Status: FocusTooOld}, nil
		}
		view = buildFinishedView(in)
	case FeedViewPast:
		view = buildFinishedView(in)
	case FeedViewActive, FeedViewDisputed:
		view = baseView(in)
	default:
		return FocusResult{Status: FocusUnavailable}, nil
	}

	// The reader's own mute, from the one extras read above (D-11). A viewer of 0
	// reads false, because no mute row can belong to account 0.
	view.ViewerMuted = rc.extrasByReport[r.ID].ViewerMuted

	one := []ReportView{view}
	if err := s.attachUndos(ctx, q.ViewerAccountID, one, now); err != nil {
		return FocusResult{}, err
	}
	return FocusResult{Status: FocusOK, View: &one[0]}, nil
}

// History is the Past read: what was resolved and what faded in the last
// HistoryWindow near the centre. The order is part of the specification:
//
//  1. Capture now once from the service clock, which WithReportClock can pin,
//     and derive the window start from it. The same now goes to both candidate
//     reads, to Resolve, to ViewOf, to ClosureOf and to ClassifyOutcome, so a
//     report can never be in two groups or none (Pitfall 9).
//  2. ExpiredReportsInWindow and OpenReportsInArea, each with its own candidate
//     cap, de duplicated by id. Both empty returns an empty page and no other
//     read runs.
//  3. ReporterAccountsForReports once, ReporterHistoryReports once when there
//     are accounts, CurrentVotesForReports once over the candidate ids and the
//     history ids, ReporterSignals once.
//  4. Per candidate: tally, Resolve, ViewOf. A resolved view is kept when its
//     closure began inside the window, a past view only from the expired set.
//     A category mismatch is skipped here, before any cap, so counts are
//     honest (D-17).
//  5. Sort each group (Resolved by closure time, Expired by expiry time, newest
//     first, ties by id descending), cap each at HistoryGroupCap and set its cut
//     flag, set its partial flag when a candidate read that feeds the group was
//     truncated, then build each kept view with buildFinishedView.
//  6. attachUndos over the kept views: one conditional ResolutionUndoCounts.
//
// The cost is a Nearby read plus one report read, and the browser does not poll
// it. Membership comes from the resolver only: there is no SQL predicate on a
// vote or a visibility (T-31-29).
func (s *ReportService) History(ctx context.Context, q HistoryQuery) (HistoryPage, error) {
	now := s.now().UTC()
	windowStart := now.Add(-HistoryWindow)

	set, err := s.historyCandidates(ctx, q.Latitude, q.Longitude, q.RadiusKm, now, windowStart)
	if err != nil {
		return HistoryPage{}, err
	}
	cands := set.Candidates
	if len(cands) == 0 {
		return HistoryPage{Reports: []ReportView{}}, nil
	}
	ids := make([]int64, 0, len(cands))
	for _, c := range cands {
		ids = append(ids, c.report.ID)
	}
	rc, err := s.loadReadContext(ctx, ids, now, true, q.ViewerAccountID)
	if err != nil {
		return HistoryPage{}, err
	}

	type kept struct {
		cand  historyCandidate
		class classified
		key   time.Time
	}
	var resolved, expired []kept
	for _, c := range cands {
		cl := classify(c, rc, now)
		if !cl.inHistory(c.expired, windowStart) {
			continue
		}
		if q.Category != "" && c.report.Category != q.Category {
			continue
		}
		switch cl.view {
		case FeedViewResolved:
			resolved = append(resolved, kept{cand: c, class: cl, key: cl.closure.At})
		case FeedViewPast:
			expired = append(expired, kept{cand: c, class: cl, key: c.report.ExpiresAt})
		}
	}
	order := func(group []kept) {
		sort.SliceStable(group, func(i, j int) bool {
			if !group[i].key.Equal(group[j].key) {
				return group[i].key.After(group[j].key)
			}
			return group[i].cand.report.ID > group[j].cand.report.ID
		})
	}
	order(resolved)
	order(expired)

	// A group is cut only when it had more than HistoryGroupCap entries kept. It is
	// partial when a candidate read that can feed it was truncated, because then
	// reports are missing from the set (WR-02). The two never mix: a partial group
	// is not claimed to hold more than the cap. A past entry can only come from the
	// expired set. A resolved entry can come from either set: an open report
	// closed by people, or an expired report whose closure stands.
	page := HistoryPage{
		ResolvedPartial: set.OpenTruncated || set.ExpiredTruncated,
		ExpiredPartial:  set.ExpiredTruncated,
	}
	if len(resolved) > HistoryGroupCap {
		resolved = resolved[:HistoryGroupCap]
		page.ResolvedCut = true
	}
	if len(expired) > HistoryGroupCap {
		expired = expired[:HistoryGroupCap]
		page.ExpiredCut = true
	}

	centre := GeoPoint{Lat: q.Latitude, Lon: q.Longitude}
	page.Reports = make([]ReportView, 0, len(resolved)+len(expired))
	for _, group := range [][]kept{resolved, expired} {
		for _, k := range group {
			v := buildFinishedView(viewInput{
				Report:          k.cand.report,
				Class:           k.class,
				Signals:         rc.signals,
				ViewerAccountID: q.ViewerAccountID,
				Centre:          centre,
				Now:             now,
			})
			// A finished report gets no more updates, so the Past tab carries no
			// follow state; ViewerMuted is never set here (baseView leaves it
			// false; since 2026-12-09 the extras read has the reader, for the
			// block, and its mute is still not copied).
			v.ViewerFollows = false
			page.Reports = append(page.Reports, v)
		}
	}
	if err := s.attachUndos(ctx, q.ViewerAccountID, page.Reports, now); err != nil {
		return HistoryPage{}, err
	}
	return page, nil
}

// attachUndos fills UndosLeft on every view and reads the undo counts only
// when they can matter (D-22). A faded view, one whose expiry has passed or
// whose view is Past, gets 0 and never reads: nothing can be undone on it. A
// view is a candidate when it has not expired and the viewer either has a
// standing resolution row on it or posted it, which are the only two cases
// where a take back or a poster's reopen can exist. The common page has no
// candidate, so it returns at once and costs zero reads. Every other live view
// reads UndoLimit, because nothing the viewer did can have spent the budget. The viewer comes from the gate, never from a query value
// (T-31-27); 0 means no identified viewer and never reads.
func (s *ReportService) attachUndos(ctx context.Context, viewerAccountID int64, views []ReportView, now time.Time) error {
	for i := range views {
		views[i].UndosLeft = UndoLimit
		if !views[i].ExpiresAt.After(now) || views[i].View == FeedViewPast {
			// A faded report cannot be changed by a take back or a reopen, so
			// there is nothing left to undo whatever was spent (IN-02).
			views[i].UndosLeft = 0
		}
	}
	if viewerAccountID == 0 {
		return nil
	}
	var ids []int64
	for _, v := range views {
		if !v.ExpiresAt.After(now) {
			continue
		}
		if v.ViewerResolution == "" && !v.IsOwnReport {
			continue
		}
		ids = append(ids, v.ID)
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := s.q.ResolutionUndoCounts(ctx, undoCountParams(viewerAccountID, ids))
	if err != nil {
		return err
	}
	for i := range views {
		for _, row := range rows {
			if row.ReportID != views[i].ID {
				continue
			}
			views[i].UndosLeft = UndosLeft(UndosUsed(row, views[i].IsOwnReport))
			break
		}
	}
	return nil
}
