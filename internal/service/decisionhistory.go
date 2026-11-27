// decisionhistory.go is the moderator's History (quick 261127-kn7, owner
// 2026-11-27: "the keep report things also should be stored somewhere", "in
// the history we should be able to change the date, day or year to check these
// reports", "i dont want them to be clumped up together"): every moderator
// decision on a report or a comment, one India day at a time, newest first,
// one entry per decision.
package service

import (
	"context"
	"errors"
	"regexp"
	"sort"
	"time"

	sqlcgen "pinalert/internal/store/sqlc"
)

// DecisionHistoryZone is the day History reads in: India time (Asia/Kolkata,
// UTC+5:30 all year, no daylight saving). It is a fixed offset, like
// profileDateZone, so the server needs no time zone database. A day runs from
// 00:00 India time (included) to the next day's 00:00 (not included).
var DecisionHistoryZone = time.FixedZone("Asia/Kolkata", 5*3600+30*60)

// DecisionHistoryLimit is the most decisions History shows for one day.
const DecisionHistoryLimit = 100

// ModHistoryDayMessage answers a day History cannot read.
const ModHistoryDayMessage = "Pick a day up to today."

// ErrHistoryDay is a day that is not a whole calendar day up to today.
var ErrHistoryDay = errors.New("service: history day is not a day up to today")

// historyDayPattern is the only shape a day may have: YYYY-MM-DD.
var historyDayPattern = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)

const historyDayLayout = "2006-01-02"

// ParseHistoryDay reads the day History is asked for. "" is today in India
// time. Anything else must be exactly YYYY-MM-DD, a real calendar day (it
// formats back to itself, so 2026-02-30 is refused) and not after today;
// otherwise ErrHistoryDay. start and end are that day's India midnights.
func ParseHistoryDay(s string, now time.Time) (day string, start, end time.Time, err error) {
	today := now.In(DecisionHistoryZone).Format(historyDayLayout)
	if s == "" {
		s = today
	}
	if len(s) != 10 || !historyDayPattern.MatchString(s) {
		return "", time.Time{}, time.Time{}, ErrHistoryDay
	}
	start, perr := time.ParseInLocation(historyDayLayout, s, DecisionHistoryZone)
	if perr != nil || start.Format(historyDayLayout) != s || s > today {
		return "", time.Time{}, time.Time{}, ErrHistoryDay
	}
	return s, start, start.AddDate(0, 0, 1), nil
}

// DecisionHistoryQuerier is the slice of the generated queries History uses.
type DecisionHistoryQuerier interface {
	ReportDecisionHistory(ctx context.Context, arg sqlcgen.ReportDecisionHistoryParams) ([]sqlcgen.ReportDecisionHistoryRow, error)
	CommentDecisionHistory(ctx context.Context, arg sqlcgen.CommentDecisionHistoryParams) ([]sqlcgen.CommentDecisionHistoryRow, error)
	DecisionHistoryCounts(ctx context.Context, arg sqlcgen.DecisionHistoryCountsParams) (sqlcgen.DecisionHistoryCountsRow, error)
	DecisionHistoryFirstAt(ctx context.Context) (sqlcgen.DecisionHistoryFirstAtRow, error)
}

var _ DecisionHistoryQuerier = (*sqlcgen.Queries)(nil)

// The two items a decision is about.
const (
	DecisionItemReport  = "report"
	DecisionItemComment = "comment"
)

// DecisionStateDeleted is the State of a comment its writer deleted.
const DecisionStateDeleted = "deleted"

// ModerationDecision is one decision as History shows it to moderators.
//
// Key is the audit row id times 2 for a report decision and times 2 plus 1
// for a comment decision, so no two decisions share a key and it is a whole
// number the screen's address can carry. ItemID is the report or comment id
// and ReportID the report (a comment's report). Severity is set for reports
// only. Words is the report's description or the comment's words as stored
// (empty for a deleted comment). State is the report's moderation state now,
// or for a comment deleted when it was deleted, else its moderation state.
// DecidedBy is the deciding moderator's name, empty for a deleted moderator
// account. ItemLastActionID is the newest decision on the item now.
type ModerationDecision struct {
	Key              int64
	Item             string
	ItemID           int64
	ReportID         int64
	Category         Category
	Severity         Severity
	Words            string
	ItemAt           time.Time
	State            string
	Action           string
	Reason           RemovalReason
	Message          string
	MessageScreen    string
	DecidedBy        string
	At               time.Time
	ItemLastActionID int64
}

// ModerationHistory is one day of History. Day is the day shown, Today is
// today in India time and FirstDay the India day of the oldest decision, ""
// when there is none. Decisions is never nil. Count is every decision of the
// day, which may be more than the DecisionHistoryLimit shown.
type ModerationHistory struct {
	Day       string
	Today     string
	FirstDay  string
	Decisions []ModerationDecision
	Count     int64
}

// DecisionHistoryService reads History.
type DecisionHistoryService struct {
	q   DecisionHistoryQuerier
	now func() time.Time
}

// DecisionHistoryOption configures a DecisionHistoryService.
type DecisionHistoryOption func(*DecisionHistoryService)

// WithDecisionHistoryClock replaces the clock, for tests.
func WithDecisionHistoryClock(now func() time.Time) DecisionHistoryOption {
	return func(s *DecisionHistoryService) { s.now = now }
}

// NewDecisionHistoryService builds the service over q.
func NewDecisionHistoryService(q DecisionHistoryQuerier, opts ...DecisionHistoryOption) *DecisionHistoryService {
	s := &DecisionHistoryService{q: q, now: time.Now}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// History reads one day. Steps: parse the day (ErrHistoryDay); read both
// lists of that day, each capped at DecisionHistoryLimit, and the counts; merge
// newest first, then the higher key first; cut to DecisionHistoryLimit; read
// the first day.
func (s *DecisionHistoryService) History(ctx context.Context, day string) (ModerationHistory, error) {
	now := s.now()
	d, start, end, err := ParseHistoryDay(day, now)
	if err != nil {
		return ModerationHistory{}, err
	}
	out := ModerationHistory{Day: d, Today: now.In(DecisionHistoryZone).Format(historyDayLayout), Decisions: []ModerationDecision{}}

	reports, err := s.q.ReportDecisionHistory(ctx, sqlcgen.ReportDecisionHistoryParams{DayStart: start, DayEnd: end, RowLimit: DecisionHistoryLimit})
	if err != nil {
		return ModerationHistory{}, err
	}
	comments, err := s.q.CommentDecisionHistory(ctx, sqlcgen.CommentDecisionHistoryParams{DayStart: start, DayEnd: end, RowLimit: DecisionHistoryLimit})
	if err != nil {
		return ModerationHistory{}, err
	}
	counts, err := s.q.DecisionHistoryCounts(ctx, sqlcgen.DecisionHistoryCountsParams{DayStart: start, DayEnd: end})
	if err != nil {
		return ModerationHistory{}, err
	}
	first, err := s.q.DecisionHistoryFirstAt(ctx)
	if err != nil {
		return ModerationHistory{}, err
	}

	for _, r := range reports {
		out.Decisions = append(out.Decisions, ModerationDecision{
			Key: r.ID * 2, Item: DecisionItemReport, ItemID: r.ReportID, ReportID: r.ReportID,
			Category: Category(r.Category), Severity: Severity(r.Severity), Words: r.Description,
			ItemAt: r.ItemAt, State: r.ModerationState, Action: r.Action,
			Reason: RemovalReason(derefString(r.Reason)), Message: derefString(r.Message),
			MessageScreen: derefString(r.MessageScreen), DecidedBy: derefString(r.DecidedBy),
			At: r.CreatedAt, ItemLastActionID: r.ItemLastActionID,
		})
	}
	for _, c := range comments {
		state := c.ModerationState
		if c.Deleted {
			state = DecisionStateDeleted
		}
		// Amended 2026-11-27 (owner, quick 261127-qub): a comment Remove carries
		// its reason too, "" for a Keep and for a Remove made before 00030.
		out.Decisions = append(out.Decisions, ModerationDecision{
			Key: c.ID*2 + 1, Item: DecisionItemComment, ItemID: c.CommentID, ReportID: c.ReportID,
			Category: Category(c.Category), Words: c.Body, ItemAt: c.ItemAt, State: state, Action: c.Action,
			Reason: RemovalReason(derefString(c.Reason)), Message: derefString(c.Message), MessageScreen: derefString(c.MessageScreen),
			DecidedBy: derefString(c.DecidedBy), At: c.CreatedAt, ItemLastActionID: c.ItemLastActionID,
		})
	}
	sort.SliceStable(out.Decisions, func(i, j int) bool {
		a, b := out.Decisions[i], out.Decisions[j]
		if !a.At.Equal(b.At) {
			return a.At.After(b.At)
		}
		return a.Key > b.Key
	})
	if len(out.Decisions) > DecisionHistoryLimit {
		out.Decisions = out.Decisions[:DecisionHistoryLimit]
	}
	out.Count = counts.ReportCount + counts.CommentCount
	if first.HasDecision {
		out.FirstDay = first.FirstAt.In(DecisionHistoryZone).Format(historyDayLayout)
	}
	return out, nil
}
