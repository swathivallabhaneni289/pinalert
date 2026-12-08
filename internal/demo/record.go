package demo

import (
	"context"
	"fmt"
	"time"

	"pinalert/internal/service"
)

// record.go is the Demo visitor's past record (quick 261208-wsz, 2026-12-09,
// owner: "yes build both"): five older reports under the visitor's own account,
// written straight through the real SubmitChecked and CastVote with the world
// clock moved into the past, so the Demo's own profile has a record, stars and
// rows to open, the way a real profile does. The record lives only in the
// world's memory and is older than service.HistoryWindow plus a day, so it is
// never in the feed, Ended nearby, Past, My activity or the step line, and no
// neighbour vote is planned for it.

// VisitorName is the visitor's name on the practice profile: a role word,
// never a person's name.
const VisitorName = "Demo visitor"

// recordReport is one report of the past record.
type recordReport struct {
	age             time.Duration
	place           seedPlace
	metres, bearing float64
	category        service.Category
	severity        service.Severity
	description     string
	confirms        int
}

const day = 24 * time.Hour

// visitorRecord is the record, oldest last. Every age is older than
// service.HistoryWindow plus a day and younger than service.ProfileReportsWindow,
// so the rows show on the profile (30 days) and weigh in the tag (90 days). Four
// reports are confirmed by three neighbours each; the last one fades unconfirmed.
var visitorRecord = []recordReport{
	{9 * day, placeSingh, 250, 60, service.CategoryFlood, service.SeverityMedium,
		"Water entered the ground floor homes on this lane. It is draining slowly now.", 3},
	{12 * day, placePayak, 200, 120, service.CategoryRoadBlocked, service.SeverityLow,
		"A fallen tree blocks half the road near the bus stop. Bikes can pass on one side.", 3},
	{16 * day, placeAjit, 300, 200, service.CategoryPowerOutage, service.SeverityMedium,
		"Power is off in these streets after the storm. Shops are closed.", 3},
	{20 * day, placeSingh, 350, 300, service.CategoryTraffic, service.SeverityLow,
		"Traffic is slow at the junction because the signal is off.", 3},
	{24 * day, placeRaja, 200, 30, service.CategoryOther, service.SeverityLow,
		"Drinking water is being handed out at the community hall.", 0},
}

// visitorFollowers and visitorFollowing are the pretend people on the visitor's
// follower and following lists, in the order they are listed.
var (
	visitorFollowers = []int64{SeedCommenterAccountBase + 1, SeedCommenterAccountBase + 2, SeedCommenterAccountBase + 5}
	visitorFollowing = []int64{SeedCommenterAccountBase + 1, SeedCommenterAccountBase + 2}
)

// VisitorFollowers is the usernames of the pretend people who follow the visitor.
func (w *World) VisitorFollowers() []string { return handlesOf(visitorFollowers) }

// VisitorFollowing is the usernames of the pretend people the visitor follows.
func (w *World) VisitorFollowing() []string { return handlesOf(visitorFollowing) }

func handlesOf(ids []int64) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, seedHandles[id])
	}
	return out
}

// SeedVisitorRecord writes the visitor's past record into w. It posts through
// SubmitChecked, never PostPractice, and touches none of the visitor's activity
// lists or the neighbour plans, so the step line and My activity stay fresh. The
// clock is put back to the wall clock before it returns.
func SeedVisitorRecord(w *World) error {
	defer w.SetClockOffset(0)
	ctx := context.Background()
	session := w.SessionFor(VisitorAccountID)

	for n, rr := range visitorRecord {
		lat, lon := offsetPoint(rr.place.lat, rr.place.lon, rr.metres, rr.bearing)
		w.SetClockOffset(-rr.age)
		res, err := w.Reports.SubmitChecked(ctx, session, VisitorAccountID, service.SubmitInput{
			Category:    rr.category,
			Severity:    rr.severity,
			Description: rr.description,
			Latitude:    lat,
			Longitude:   lon,
		})
		if err != nil {
			return fmt.Errorf("demo record: report %d (%s): %w", n, rr.place.name, err)
		}
		w.q.setAreaName(res.Report.ID, rr.place.name)

		for i := 0; i < rr.confirms; i++ {
			vLat, vLon := offsetPoint(lat, lon, neighbourMetres[i], neighbourBearings[i])
			w.SetClockOffset(-rr.age + time.Duration(i+1)*10*time.Minute)
			if _, err := w.Votes.CastVote(ctx, service.CastVoteInput{
				ReportID:  res.Report.ID,
				AccountID: NeighbourAccountBase + int64(i+1),
				Kind:      service.VoteKindContent,
				Value:     service.VoteConfirm,
				Latitude:  vLat,
				Longitude: vLon,
			}); err != nil {
				return fmt.Errorf("demo record: confirm %d on report %d (%s): %w", i+1, n, rr.place.name, err)
			}
		}
	}
	return nil
}

// VisitorProfile is the visitor's own profile, composed by the same pure
// composer the real profile read uses, from the world's own record: the signal
// is read through service.LoadReporterSignals over the twin, with no signal
// source, as the people service reads it when it has none.
func (w *World) VisitorProfile(ctx context.Context) (service.PersonProfile, error) {
	now := w.Now()
	signals, err := service.LoadReporterSignals(ctx, w.q, nil, []int64{VisitorAccountID}, now)
	if err != nil {
		return service.PersonProfile{}, fmt.Errorf("demo: the visitor's tag: %w", err)
	}
	sig := signals[VisitorAccountID]
	return service.ComposeProfile(service.ProfileFacts{
		AccountID:    VisitorAccountID,
		Username:     VisitorUsername,
		Name:         VisitorName,
		HomeAreaName: PretendPlace,
		CreatedAt:    now.AddDate(0, -2, 0),
		Signal:       sig,
		Followers:    len(visitorFollowers),
		Following:    len(visitorFollowing),
		Display:      service.OutcomeStars(sig),
		Raters:       0,
		Self:         true,
	}), nil
}

// visitorProfileOpener is the one gate the Demo wires for the record rows: the
// comments of a finished report that ended more than HistoryWindow ago open only
// for the visitor, on a report the visitor's own profile lists as opening.
type visitorProfileOpener struct{ w *World }

var _ service.ProfileOpener = visitorProfileOpener{}

func (o visitorProfileOpener) OpensOnProfile(ctx context.Context, reportID, reporterAccountID, viewerAccountID int64, now time.Time) (bool, error) {
	if reporterAccountID != VisitorAccountID || viewerAccountID != VisitorAccountID {
		return false, nil
	}
	page, err := o.w.Reports.ProfileReports(ctx, service.ProfileQuery{
		AccountID:       VisitorAccountID,
		ViewerAccountID: VisitorAccountID,
		Centre:          &service.GeoPoint{Lat: PretendLat, Lon: PretendLon},
		Now:             now,
	})
	if err != nil {
		// ErrProfileReadUnavailable and every other error close the gate with the
		// error, as ProfileReportGate does.
		return false, err
	}
	for _, row := range page.Rows {
		if row.Opens && row.View.Report.ID == reportID {
			return true, nil
		}
	}
	return false, nil
}
