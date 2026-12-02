// ratings.go is the service behind tapped star ratings of a reporter (Phase 9,
// plan 09-13, D-02, D-14, D-21, D-22, D-23, W1, W4). It decides who may rate,
// writes and clears a rating under the once a day rule, supplies the counted
// tallies to every reporter tag read as a SignalSource, and lets a moderator
// remove ratings and restore the follows they cost.
//
// Raters count by distinct voter cell of their qualifying vote, one counted
// rating per cell, the same independence rule confirmations follow (D-21): the
// counting lives in RatingTalliesForReporters, and the arithmetic lives in
// stars.go and reporter.go. Every call is keyed by the account id the verified
// gate passes in, never by a request value. Follows end only through
// endFollowsOf (review W1), softly, so a removal can bring them back.

package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"

	sqlcgen "pinalert/internal/store/sqlc"
)

// RatingChangeGap is how long a rater waits before changing or removing a
// rating they wrote (UI-SPEC 3a): a first rating is free, any later change,
// including Remove my rating, needs this long since the rater's last change.
const RatingChangeGap = 24 * time.Hour

// ModeratorRatingsCap bounds the moderator's list of one reporter's ratings.
const ModeratorRatingsCap = 200

// ErrRatingNotAllowed is the one answer for a rating that cannot be written:
// yourself, a reporter you blocked, a rater who never voted on one of the
// reporter's reports, a rater a moderator removed, or a rating a moderator
// removed. It never says which (P9-C28), so it is not an oracle about who voted
// on whom.
var ErrRatingNotAllowed = errors.New("service: rating not allowed")

// ErrRatingTooSoon is returned when a rating is changed or removed again inside
// RatingChangeGap.
var ErrRatingTooSoon = errors.New("service: rating changed too recently")

// The three sentences of P9-C28.
const (
	RatingNotAllowedMessage = "You can't rate this person right now."
	RatingTooSoonMessage    = "You can change this rating again tomorrow."
	RatingStarsMessage      = "Choose 1 to 5 stars."
)

// RatingQuerier is the narrow store surface of RatingService: the rating
// queries and the person reads that decide visibility. Amended 2026-12-02
// (owner, quick 261202-fal): a rating no longer ends or restores a follow, so
// the tag reads, the follow end and the tag_lost restore are no longer here.
type RatingQuerier interface {
	RaterMayRate(ctx context.Context, arg sqlcgen.RaterMayRateParams) (bool, error)
	GetRating(ctx context.Context, arg sqlcgen.GetRatingParams) (sqlcgen.GetRatingRow, error)
	UpsertRating(ctx context.Context, arg sqlcgen.UpsertRatingParams) (int64, error)
	ClearRating(ctx context.Context, arg sqlcgen.ClearRatingParams) (int64, error)
	RatingTalliesForReporters(ctx context.Context, accountIds []int64) ([]sqlcgen.RatingTalliesForReportersRow, error)
	ModeratorRatingsForReporter(ctx context.Context, arg sqlcgen.ModeratorRatingsForReporterParams) ([]sqlcgen.ModeratorRatingsForReporterRow, error)
	RemoveRating(ctx context.Context, arg sqlcgen.RemoveRatingParams) (time.Time, error)
	RemoveRatingsByRater(ctx context.Context, arg sqlcgen.RemoveRatingsByRaterParams) ([]sqlcgen.RemoveRatingsByRaterRow, error)
	MarkRaterRemoved(ctx context.Context, arg sqlcgen.MarkRaterRemovedParams) (int64, error)
	GetPersonByUsername(ctx context.Context, arg sqlcgen.GetPersonByUsernameParams) (sqlcgen.GetPersonByUsernameRow, error)
	GetPersonByID(ctx context.Context, id int64) (sqlcgen.GetPersonByIDRow, error)
	GetAccountIDByUsername(ctx context.Context, username string) (int64, error)
	PersonRelation(ctx context.Context, arg sqlcgen.PersonRelationParams) (sqlcgen.PersonRelationRow, error)
}

// The generated Queries value satisfies the narrow querier.
var _ RatingQuerier = (*sqlcgen.Queries)(nil)

// RatingService applies the rating rules. It is the SignalSource every tag read
// plugs in, so a tapped rating reaches the feed, the vote response, Past and
// Focus, Activity, the dispatcher and the profile through the one seam of
// plan 09-03.
type RatingService struct {
	q   RatingQuerier
	now func() time.Time
}

// RatingOption configures a RatingService.
type RatingOption func(*RatingService)

// WithRatingClock replaces the clock, for tests.
func WithRatingClock(now func() time.Time) RatingOption {
	return func(s *RatingService) {
		if now != nil {
			s.now = now
		}
	}
}

// NewRatingService stores the querier. It never dereferences it, so a router
// built with a nil store still constructs.
func NewRatingService(q RatingQuerier, opts ...RatingOption) *RatingService {
	s := &RatingService{q: q, now: time.Now}
	for _, o := range opts {
		o(s)
	}
	return s
}

// The service is a SignalSource.
var _ SignalSource = (*RatingService)(nil)

// SignalOptions reads the counted tallies of the accounts and returns them as
// WithRatings (D-02, D-21, D-22). The tallies come back whether the reporter's
// profile is on or off, with the flag, because while it is off the ratings can
// only lower the points. No ids means no query and no options.
func (s *RatingService) SignalOptions(ctx context.Context, accountIDs []int64, now time.Time) ([]SignalOption, error) {
	if len(accountIDs) == 0 {
		return nil, nil
	}
	rows, err := s.q.RatingTalliesForReporters(ctx, accountIDs)
	if err != nil {
		return nil, fmt.Errorf("service: SignalOptions: reading the rating tallies: %w", err)
	}
	tallies := make(map[int64]RatingTally, len(rows))
	for _, r := range rows {
		tallies[r.ReporterID] = RatingTally{Raters: int(r.Raters), TapSum: int(r.TapSum), ProfilePublic: r.ProfilePublic}
	}
	return []SignalOption{WithRatings(tallies)}, nil
}

// MayRate says whether the rater may rate the reporter now (D-23): not yourself;
// the reporter is a live account with a clear username and not deleted; no block in
// either direction; the rater was not removed by a moderator; and the rater cast
// a confirm, dispute, resolve or reopen vote on one of the reporter's reports,
// from any cell (a witness at the scene qualifies). An unresolve alone does not.
func (s *RatingService) MayRate(ctx context.Context, raterID, reporterID int64) (bool, error) {
	if raterID == reporterID {
		return false, nil
	}
	person, err := s.q.GetPersonByID(ctx, reporterID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("service: MayRate: reading the reporter: %w", err)
	}
	rel, err := s.q.PersonRelation(ctx, sqlcgen.PersonRelationParams{ViewerID: raterID, OtherID: reporterID})
	if err != nil {
		return false, fmt.Errorf("service: MayRate: reading the relation: %w", err)
	}
	if !publicFace(person.Username, person.UsernameScreen, person.ProfilePublic, rel.BlockedViewer) || rel.ViewerBlocked {
		return false, nil
	}
	ok, err := s.q.RaterMayRate(ctx, sqlcgen.RaterMayRateParams{RaterID: raterID, ReporterID: reporterID})
	if err != nil {
		return false, fmt.Errorf("service: MayRate: checking the votes: %w", err)
	}
	return ok, nil
}

// YourRating returns the rater's own live rating of the reporter and true, or
// 0 and false when there is none (never written, cleared, or removed by a
// moderator). It is the rater's own row only.
func (s *RatingService) YourRating(ctx context.Context, raterID, reporterID int64) (int, bool, error) {
	row, err := s.q.GetRating(ctx, sqlcgen.GetRatingParams{RaterID: raterID, ReporterID: reporterID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, false, nil
		}
		return 0, false, fmt.Errorf("service: YourRating: reading the rating: %w", err)
	}
	if row.ClearedAt.Valid || row.RemovedAt.Valid {
		return 0, false, nil
	}
	return int(row.Stars), true, nil
}

// Rate writes the rater's rating of the person with this username (D-02).
//
// Order of the answers: stars outside 1 to 5 is a ValidationError on stars with
// RatingStarsMessage; a malformed, unknown, moderator, pending or deleted person,
// or one who blocked the rater, is ErrPersonNotFound (the same answer as
// Profile); yourself, a person you blocked, a rater who has not voted on one of
// their reports, a rater a moderator removed, or a rating a moderator removed is
// ErrRatingNotAllowed; a different value inside RatingChangeGap of the last
// change is ErrRatingTooSoon. The same value again succeeds and changes
// nothing, including its time. Amended 2026-12-02 (owner, quick 261202-fal):
// a rating no longer ends any follow, whatever it does to the tag (it used to
// end them with reason tag_lost, D-21).
func (s *RatingService) Rate(ctx context.Context, raterID int64, username string, stars int) error {
	if stars < 1 || stars > 5 {
		return ValidationError{Field: "stars", Message: RatingStarsMessage}
	}
	name, ok := canonicalUsername(username)
	if !ok {
		return ErrPersonNotFound
	}
	person, err := s.q.GetPersonByUsername(ctx, sqlcgen.GetPersonByUsernameParams{Username: name})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPersonNotFound
		}
		return fmt.Errorf("service: Rate: reading the person: %w", err)
	}
	if person.ID == raterID {
		return ErrRatingNotAllowed
	}
	rel, err := s.q.PersonRelation(ctx, sqlcgen.PersonRelationParams{ViewerID: raterID, OtherID: person.ID})
	if err != nil {
		return fmt.Errorf("service: Rate: reading the relation: %w", err)
	}
	if !publicFace(person.Username, person.UsernameScreen, person.ProfilePublic, rel.BlockedViewer) {
		return ErrPersonNotFound
	}
	if rel.ViewerBlocked {
		return ErrRatingNotAllowed
	}
	eligible, err := s.q.RaterMayRate(ctx, sqlcgen.RaterMayRateParams{RaterID: raterID, ReporterID: person.ID})
	if err != nil {
		return fmt.Errorf("service: Rate: checking the votes: %w", err)
	}
	if !eligible {
		return ErrRatingNotAllowed
	}

	now := s.now().UTC()
	rows, err := s.q.UpsertRating(ctx, sqlcgen.UpsertRatingParams{
		RaterID:      raterID,
		ReporterID:   person.ID,
		Stars:        int16(stars),
		Now:          now,
		ChangeCutoff: now.Add(-RatingChangeGap),
	})
	if err != nil {
		return fmt.Errorf("service: Rate: writing the rating: %w", err)
	}
	if rows == 0 {
		cur, err := s.q.GetRating(ctx, sqlcgen.GetRatingParams{RaterID: raterID, ReporterID: person.ID})
		if err != nil {
			return fmt.Errorf("service: Rate: reading the refused rating: %w", err)
		}
		if cur.RemovedAt.Valid {
			return ErrRatingNotAllowed
		}
		return ErrRatingTooSoon
	}
	return nil
}

// Clear removes the rater's own rating of the person with this username (Remove
// my rating). It works whether or not the person can be seen, so a rater can
// always take a rating back; a well formed username that matches nobody, a
// rating that does not exist, one already cleared and one a moderator removed
// all succeed and change nothing, and only a malformed username is
// ErrPersonNotFound. It follows the same once a day rule as a change: inside
// RatingChangeGap of the last change it is ErrRatingTooSoon. Like Rate, it ends
// no follow (quick 261202-fal).
func (s *RatingService) Clear(ctx context.Context, raterID int64, username string) error {
	name, ok := canonicalUsername(username)
	if !ok {
		return ErrPersonNotFound
	}
	reporterID, err := s.q.GetAccountIDByUsername(ctx, name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return fmt.Errorf("service: Clear: resolving the username: %w", err)
	}

	now := s.now().UTC()
	rows, err := s.q.ClearRating(ctx, sqlcgen.ClearRatingParams{
		RaterID:      raterID,
		ReporterID:   reporterID,
		Now:          now,
		ChangeCutoff: now.Add(-RatingChangeGap),
	})
	if err != nil {
		return fmt.Errorf("service: Clear: clearing the rating: %w", err)
	}
	if rows == 0 {
		cur, err := s.q.GetRating(ctx, sqlcgen.GetRatingParams{RaterID: raterID, ReporterID: reporterID})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			return fmt.Errorf("service: Clear: reading the refused clear: %w", err)
		}
		if cur.RemovedAt.Valid || cur.ClearedAt.Valid {
			return nil
		}
		return ErrRatingTooSoon
	}
	return nil
}

// ModeratorRating is one row of the moderator's read of a reporter's ratings.
// It is the one place a rater's name is read; no public page carries it.
type ModeratorRating struct {
	RaterUsername string
	Stars         int
	UpdatedAt     time.Time
	Removed       bool
	Cleared       bool
}

// accountByUsername resolves a well formed username to a live account id,
// whether or not its profile is on, for the moderator reads and removals. A
// malformed or unknown username is ErrPersonNotFound.
func (s *RatingService) accountByUsername(ctx context.Context, username string) (int64, error) {
	name, ok := canonicalUsername(username)
	if !ok {
		return 0, ErrPersonNotFound
	}
	id, err := s.q.GetAccountIDByUsername(ctx, name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrPersonNotFound
		}
		return 0, fmt.Errorf("service: resolving a username: %w", err)
	}
	return id, nil
}

// ModeratorList lists the ratings a reporter holds, newest first, at most
// ModeratorRatingsCap, with removed and cleared rows marked (D-14). The caller
// has already checked that the account is a moderator.
func (s *RatingService) ModeratorList(ctx context.Context, reporterUsername string) ([]ModeratorRating, error) {
	reporterID, err := s.accountByUsername(ctx, reporterUsername)
	if err != nil {
		return nil, err
	}
	rows, err := s.q.ModeratorRatingsForReporter(ctx, sqlcgen.ModeratorRatingsForReporterParams{
		ReporterID: reporterID,
		RowLimit:   ModeratorRatingsCap,
	})
	if err != nil {
		return nil, fmt.Errorf("service: ModeratorList: listing: %w", err)
	}
	out := make([]ModeratorRating, 0, len(rows))
	for _, r := range rows {
		out = append(out, ModeratorRating{
			RaterUsername: r.RaterUsername,
			Stars:         int(r.Stars),
			UpdatedAt:     r.UpdatedAt,
			Removed:       r.Removed,
			Cleared:       r.Cleared,
		})
	}
	return out, nil
}

// ModeratorRemove removes one rating (D-14, G2): the row stays with the
// moderator's id and the time, it stops counting, and the rater cannot write it
// back. Removing a rating that is not there, or is already removed, succeeds and
// changes nothing. The caller has already checked that the account is a
// moderator, and passes its id.
//
// Amended 2026-12-02 (owner, quick 261202-fal: "everything should be there for
// all accounts"): a rating no longer ends a follow, so a removal has no follow
// to end or restore; the tag_lost follows that ended before that date stay
// ended.
func (s *RatingService) ModeratorRemove(ctx context.Context, moderatorID int64, reporterUsername, raterUsername string) error {
	reporterID, err := s.accountByUsername(ctx, reporterUsername)
	if err != nil {
		return err
	}
	raterID, err := s.accountByUsername(ctx, raterUsername)
	if err != nil {
		return err
	}
	now := s.now().UTC()
	if _, err := s.q.RemoveRating(ctx, sqlcgen.RemoveRatingParams{
		Now: now, ModeratorID: moderatorID, RaterID: raterID, ReporterID: reporterID,
	}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Nothing left to remove: a missing, live or already removed rating.
			return nil
		}
		return fmt.Errorf("service: ModeratorRemove: removing the rating: %w", err)
	}
	log.Printf("service: ratings: moderator %d removed a rating of account %d", moderatorID, reporterID)
	return nil
}

// ModeratorRemoveRater removes every rating one rater gave and marks the rater
// removed, so they can never rate again (D-14, G2, W4). The rater is marked
// first, so their ratings stop counting at once even if a later step fails. It
// returns how many ratings it removed; a repeat removes 0 and succeeds. The
// caller has already checked that the account is a moderator, and passes its
// id. Amended 2026-12-02 (quick 261202-fal): no follow is ended or restored.
func (s *RatingService) ModeratorRemoveRater(ctx context.Context, moderatorID int64, raterUsername string) (int64, error) {
	raterID, err := s.accountByUsername(ctx, raterUsername)
	if err != nil {
		return 0, err
	}
	now := s.now().UTC()
	if _, err := s.q.MarkRaterRemoved(ctx, sqlcgen.MarkRaterRemovedParams{Now: now, ModeratorID: moderatorID, RaterID: raterID}); err != nil {
		return 0, fmt.Errorf("service: ModeratorRemoveRater: marking the rater: %w", err)
	}
	removed, err := s.q.RemoveRatingsByRater(ctx, sqlcgen.RemoveRatingsByRaterParams{Now: now, ModeratorID: moderatorID, RaterID: raterID})
	if err != nil {
		return 0, fmt.Errorf("service: ModeratorRemoveRater: removing the ratings: %w", err)
	}
	log.Printf("service: ratings: moderator %d removed %d ratings of one rater", moderatorID, len(removed))
	return int64(len(removed)), nil
}

// Tally returns the counted rating tally of one reporter and true, or a zero
// tally and false when no rating counts (quick 261202-pst). The profile reads
// it for the shown stars only; the tag reads the same rows through
// SignalOptions with the MinRatersForStars gate.
func (s *RatingService) Tally(ctx context.Context, reporterID int64) (RatingTally, bool, error) {
	rows, err := s.q.RatingTalliesForReporters(ctx, []int64{reporterID})
	if err != nil {
		return RatingTally{}, false, fmt.Errorf("service: Tally: reading the rating tally: %w", err)
	}
	for _, r := range rows {
		if r.ReporterID == reporterID {
			return RatingTally{Raters: int(r.Raters), TapSum: int(r.TapSum), ProfilePublic: r.ProfilePublic}, true, nil
		}
	}
	return RatingTally{}, false, nil
}
