// profilereports.go is the server read behind a profile's Recent reports (plan
// 09-05, PROF-02, D-06, D-07): the person's reports from the last 30 days,
// newest first, at most 100, through the same loadReadContext, classify and view
// builders as Past and Focus. There is no second visibility rule here and no SQL
// predicate on moderation or view: a withheld report fails closed in classify
// and is never listed (T-09-18).
//
// A live report keeps its exact point and its words, as on the map, because the
// same point is already public while the report is live (T-09-17). A finished
// report (resolved or expired) is blurred by the profile coarsener inside
// buildFinishedView, and every time except the end date is cleared.
//
// Amended 2026-11-23 (owner, Phase 9 check 1: "they should also open right?"):
// a finished report on a profile now carries its id and its words again, so the
// profile can open it like a post, with its comments beside it. This ends the
// D-20 protection for profile rows: with the id, Focus (/?report=ID, which does
// not blur a non Rescue report) gives the exact point and the times, and the
// words may name the place. The coarse area and the date only rule now hold on
// the profile surface only. The owner accepted this when profiles were opt
// in; since 2026-12-01 every profile is public and the Policy says so (quick
// 261201-jle). A
// finished Rescue report keeps the 03.1 D-23 rule: no id and no words, so it
// does not open. Every row, live and finished, carries its confirmed and
// disputed counts in View.Trust.

package service

import (
	"context"
	"errors"
	"math"
	"strconv"
	"time"

	sqlcgen "pinalert/internal/store/sqlc"
)

const (
	// ProfileReportsWindow is how far back a profile lists reports (D-07).
	ProfileReportsWindow = 30 * 24 * time.Hour
	// ProfileReportsCap is the most rows a profile lists (D-07).
	ProfileReportsCap = 100
	// ProfileReportsCutText says the list was cut at the cap.
	ProfileReportsCutText = "Showing the newest 100."
	// DisputedMayNotBeTrueLine is the Nearby wording for a disputed report.
	DisputedMayNotBeTrueLine = "Disputed: may not be true"
)

// The five status values of a profile row and their words.
const (
	ProfileStatusOngoing      = "ongoing"
	ProfileStatusNotConfirmed = "not_confirmed"
	ProfileStatusDisputed     = "disputed"
	ProfileStatusResolved     = "resolved"
	ProfileStatusExpired      = "expired"

	ProfileStatusWordOngoing      = "Ongoing"
	ProfileStatusWordNotConfirmed = "Not confirmed yet"
	ProfileStatusWordDisputed     = "Disputed"
	ProfileStatusWordResolved     = "Resolved"
	ProfileStatusWordExpired      = "Expired"
)

// profileDateZone is the zone an end date is shown in: India Standard Time, a
// fixed offset so no time zone database is needed.
var profileDateZone = time.FixedZone("IST", 5*3600+30*60)

// ErrProfileReadUnavailable is returned when the service's querier cannot read
// profile candidates. The real querier always can.
var ErrProfileReadUnavailable = errors.New("service: profile reports are not available on this querier")

// profileCandidateReader is the one read ProfileReports adds. It is its own
// small interface, like VotingQuerier, so the many fakes of Querier need no new
// method; the generated *sqlcgen.Queries satisfies it.
type profileCandidateReader interface {
	ProfileReportCandidates(ctx context.Context, arg sqlcgen.ProfileReportCandidatesParams) ([]sqlcgen.ProfileReportCandidatesRow, error)
}

// ProfileQuery is one profile list read. AccountID is the person whose reports
// are listed; ViewerAccountID is the reader from the gate. Centre is the
// reader's own centre, nil when none is known, and Now is the instant to judge
// against (zero means the service clock).
type ProfileQuery struct {
	AccountID       int64
	ViewerAccountID int64
	Centre          *GeoPoint
	Now             time.Time
}

// ProfileReportRow is one listed report. A live row carries the full view. A
// finished row carries a blurred view with no time: its CreatedAt, ExpiresAt
// and closure time are cleared here, so the profile itself shows a date only.
// The row's words are filled by the service, not by the browser.
//
// Amended 2026-11-23 (owner, Phase 9 check 1: "they should also open right?"):
// a finished row keeps its id and its description, except a finished Rescue
// row, which keeps neither (03.1 D-23). Opens says the row may be opened on the
// profile: true for every row that carries an id. ConfirmedCount and
// DisputedCount are the trust panel's N and M (distinct places, Trust), and
// ConfirmedText and DisputedText are their capped numerals; every row carries
// them. AreaLine is now written for a live row too.
type ProfileReportRow struct {
	View           ReportView
	Live           bool
	Opens          bool
	Status         string
	StatusWord     string
	FinishedTitle  string
	AreaLine       string
	DistanceText   string
	DisputedLine   string
	ConfirmedCount int
	DisputedCount  int
	ConfirmedText  string
	DisputedText   string
	// EndedOn is the end date only, such as "12 October 2026", never a time (D-20).
	EndedOn string
}

// withCounts copies the confirmed and disputed counts of the row's trust
// object onto the row (quick 261123-p5w).
func (row ProfileReportRow) withCounts() ProfileReportRow {
	t := row.View.Trust
	row.ConfirmedCount, row.DisputedCount = t.ConfirmedPlaces, t.DisputedPlaces
	row.ConfirmedText, row.DisputedText = t.ConfirmedText, t.DisputedText
	if row.ConfirmedText == "" {
		row.ConfirmedText = trustCountText(t.ConfirmedPlaces)
	}
	if row.DisputedText == "" {
		row.DisputedText = trustCountText(t.DisputedPlaces)
	}
	return row
}

// ProfileReportsPage is the list and whether it was cut at the cap.
type ProfileReportsPage struct {
	Rows    []ProfileReportRow
	Cut     bool
	CutText string
}

// ProfileReports lists one person's reports from the last ProfileReportsWindow.
// The order is part of the specification: one candidate read, then the shared
// loadReadContext and classify, then a live view from baseView or a finished
// view from buildFinishedView with the profile coarsener.
func (s *ReportService) ProfileReports(ctx context.Context, q ProfileQuery) (ProfileReportsPage, error) {
	reader, ok := s.q.(profileCandidateReader)
	if !ok {
		return ProfileReportsPage{}, ErrProfileReadUnavailable
	}
	now := q.Now
	if now.IsZero() {
		now = s.now()
	}
	now = now.UTC()

	rows, err := reader.ProfileReportCandidates(ctx, sqlcgen.ProfileReportCandidatesParams{
		AccountID: q.AccountID,
		Since:     now.Add(-ProfileReportsWindow),
		RowLimit:  int32(ProfileReportsCap + 1),
	})
	if err != nil {
		return ProfileReportsPage{}, err
	}
	page := ProfileReportsPage{Rows: []ProfileReportRow{}}
	if len(rows) == 0 {
		return page, nil
	}
	if len(rows) > ProfileReportsCap {
		rows = rows[:ProfileReportsCap]
		page.Cut = true
		page.CutText = ProfileReportsCutText
	}

	cands := make([]historyCandidate, 0, len(rows))
	areas := make(map[int64]string, len(rows))
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		r := reportFromNearbyRow(sqlcgen.NearbyReportsRow{
			ID:                    row.ID,
			Category:              row.Category,
			Severity:              row.Severity,
			Description:           row.Description,
			Latitude:              row.Latitude,
			Longitude:             row.Longitude,
			Geohash:               row.Geohash,
			ShelterCapacityStatus: row.ShelterCapacityStatus,
			ShelterHeadcount:      row.ShelterHeadcount,
			CreatedAt:             row.CreatedAt,
			ExpiresAt:             row.ExpiresAt,
		})
		// The candidate read measured no distance. The service sets one below,
		// to the exact point of a live report and to the coarse point of a
		// finished one, never to a finished report's exact point.
		r.DistanceKm = nil
		cands = append(cands, historyCandidate{report: r, expired: !r.ExpiresAt.After(now)})
		ids = append(ids, r.ID)
		if row.AreaName != nil {
			areas[r.ID] = *row.AreaName
		}
	}

	rc, err := s.loadReadContext(ctx, ids, now, true, q.ViewerAccountID)
	if err != nil {
		return ProfileReportsPage{}, err
	}

	for _, c := range cands {
		cl := classify(c, rc, now)
		in := viewInput{
			Report:          c.report,
			Class:           cl,
			Signals:         rc.signals,
			ViewerAccountID: q.ViewerAccountID,
			Now:             now,
			ProfileCoarse:   true,
			ProfileCentre:   q.Centre,
		}
		switch cl.view {
		case FeedViewActive, FeedViewDisputed:
			page.Rows = append(page.Rows, liveProfileRow(in, q.Centre, areas[c.report.ID]).withCounts())
		case FeedViewResolved, FeedViewPast:
			page.Rows = append(page.Rows, finishedProfileRow(in, areas[c.report.ID]).withCounts())
		default:
			// FeedViewNone, and anything a later view adds, is never listed.
		}
	}
	return page, nil
}

// profileAreaLine is the rough area line of a row, "Near" and the area words,
// or empty when the report stored no area.
func profileAreaLine(areaName string) string {
	if areaName == "" {
		return ""
	}
	if area := AreaWords(areaName); area != "" {
		return "Near " + area
	}
	return ""
}

// liveProfileRow builds a live row: the exact point and the words as on the map.
// Since quick 261123-p5w it also carries the rough area line, which the opened
// report shows.
func liveProfileRow(in viewInput, centre *GeoPoint, areaName string) ProfileReportRow {
	v := baseView(in)
	row := ProfileReportRow{View: v, Live: true, Opens: true, AreaLine: profileAreaLine(areaName)}
	if centre != nil {
		d := haversineKm(centre.Lat, centre.Lon, v.Latitude, v.Longitude)
		row.View.DistanceKm = &d
		row.DistanceText = DistanceWords(d)
	}
	switch {
	case v.View == FeedViewDisputed:
		row.Status, row.StatusWord = ProfileStatusDisputed, ProfileStatusWordDisputed
		row.DisputedLine = DisputedMayNotBeTrueLine
	case v.ConfirmedByPeople:
		row.Status, row.StatusWord = ProfileStatusOngoing, ProfileStatusWordOngoing
	default:
		row.Status, row.StatusWord = ProfileStatusNotConfirmed, ProfileStatusWordNotConfirmed
	}
	return row
}

// finishedProfileRow builds a finished row through buildFinishedView, the one
// place every finished view leaves the service (T-31-25), then clears every
// time. The end date is read before the times are cleared.
//
// Amended 2026-11-23 (owner, Phase 9 check 1: "they should also open right?"):
// the id and the description stay, so the profile can open the report with its
// comments. The profile coarsener empties the description, so it is put back
// here from the stored report. A finished Rescue report keeps the 03.1 D-23
// rule and carries neither, so it does not open.
func finishedProfileRow(in viewInput, areaName string) ProfileReportRow {
	endedAt := in.Report.ExpiresAt
	status, word := ProfileStatusExpired, ProfileStatusWordExpired
	if in.Class.view == FeedViewResolved {
		endedAt = in.Class.closure.At
		status, word = ProfileStatusResolved, ProfileStatusWordResolved
	}
	v := buildFinishedView(in)

	row := ProfileReportRow{
		Status:        status,
		StatusWord:    word,
		FinishedTitle: CategoryWord(v.Category) + ", " + SeverityWord(v.Severity),
		EndedOn:       endedAt.In(profileDateZone).Format("2 January 2006"),
		AreaLine:      profileAreaLine(areaName),
	}
	if v.DistanceKm != nil {
		n := int(math.Round(*v.DistanceKm))
		if n < 1 {
			n = 1
		}
		row.DistanceText = "About " + strconv.Itoa(n) + " km"
	}

	if in.Report.Category == CategoryRescueNeeded {
		// A finished Rescue report names a person in danger at a spot, so on a
		// profile it keeps no id (Focus is never one call away) and no words
		// (03.1 D-23). It is listed, and it does not open.
		v.Report.ID = 0
		v.Report.Description = ""
	} else {
		v.Report.Description = in.Report.Description
		row.Opens = v.Report.ID != 0
	}
	// The creation and expiry times and the closure time stay on the server, so
	// the profile shows the end date only (D-20, kept for the profile surface).
	v.Report.CreatedAt = time.Time{}
	v.Report.ExpiresAt = time.Time{}
	v.WrittenAt = nil
	if v.History != nil {
		h := *v.History
		h.At = time.Time{}
		h.LifetimeText = ""
		v.History = &h
	}
	row.View = v
	return row
}

// ReportsOnProfile is the profile reports rule after the profile gate (quick
// 261124-f3c): profile is what PeopleService.Profile answered this viewer,
// which already refuses an unknown, moderator, pending or deleted person and one
// who blocked the viewer. A person the viewer blocked lists nothing and is
// ErrPersonNotFound; anyone else gets ProfileReports of the profile's own
// account, whatever q.AccountID holds. GET /api/people/{username}/reports, the
// profile page and ProfileReportGate all read through it, so the list and the
// comments it opens follow one rule.
func (s *ReportService) ReportsOnProfile(ctx context.Context, profile PersonProfile, q ProfileQuery) (ProfileReportsPage, error) {
	if profile.BlockedByYou {
		return ProfileReportsPage{}, ErrPersonNotFound
	}
	q.AccountID = profile.AccountID()
	return s.ProfileReports(ctx, q)
}

// ProfileReportGate is the whole profile reports rule for one person and one
// viewer: PeopleService.Profile, then ReportsOnProfile (quick 261124-f3c). The
// comment service asks it whether a finished report that ended more than
// HistoryWindow ago still opens on its reporter's profile, so its comments stay
// readable, read only, for as long as the profile lists it (owner 2026-11-24:
// "yes for the comments").
type ProfileReportGate struct {
	people  *PeopleService
	reports *ReportService
}

var _ ProfileOpener = (*ProfileReportGate)(nil)

// NewProfileReportGate stores the two services. It never dereferences them.
func NewProfileReportGate(people *PeopleService, reports *ReportService) *ProfileReportGate {
	return &ProfileReportGate{people: people, reports: reports}
}

// OpensOnProfile reports whether the report is a row the viewer could open on
// the profile of the account that filed it, at now: the reporter has a
// username, the viewer may see that profile, the viewer did not block the
// reporter, and the report is listed there as a row that opens (a finished
// Rescue row never does, 03.1 D-23). Every refusal is false with no error. The
// viewer's own profile always opens, as it does on the page.
func (g *ProfileReportGate) OpensOnProfile(ctx context.Context, reportID, reporterAccountID, viewerAccountID int64, now time.Time) (bool, error) {
	if g == nil || g.people == nil || g.reports == nil {
		return false, nil
	}
	username, err := g.people.MyUsername(ctx, reporterAccountID)
	if err != nil {
		if errors.Is(err, ErrPersonNotFound) {
			return false, nil
		}
		return false, err
	}
	profile, err := g.people.Profile(ctx, viewerAccountID, username)
	if err != nil {
		if errors.Is(err, ErrPersonNotFound) {
			return false, nil
		}
		return false, err
	}
	page, err := g.reports.ReportsOnProfile(ctx, profile, ProfileQuery{ViewerAccountID: viewerAccountID, Now: now})
	if err != nil {
		if errors.Is(err, ErrPersonNotFound) {
			return false, nil
		}
		return false, err
	}
	for _, row := range page.Rows {
		if row.Opens && row.View.Report.ID == reportID {
			return true, nil
		}
	}
	return false, nil
}
