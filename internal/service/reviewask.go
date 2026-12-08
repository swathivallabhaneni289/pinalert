// reviewask.go is the author's side of quick 261118-rz6 (owner 2026-11-18): the
// author of a removed report sees why it was removed and may ask a moderator to
// review it, up to ReviewAskLimit times per report, one at a time. The
// moderator's side (the Review asks list, Restore and Keep removed) is in
// moderation.go.
//
// Amended 2026-11-20 (quick 261120-w7m, owner on the Phase 4 flag check: "show
// which report it is" and "that report should be opened up when you click the
// notification"): the box also answers the author while the report is under
// review (state in_review, no Why, no ask), and every answer carries the
// report itself for its author: the words, the category, the severity, the
// coarse area and when it was posted. The author wrote the report, so its own
// words are not withheld from them. Still never who flagged, how many, from
// where, or the moderator.
//
// Amended 2026-12-08 (owner: "i think this should whatever the details are
// there while its posted", then "yes" to showing the report the way it looks
// on the map): the report also carries what its map card shows, the author's
// own display name and username and the confirmed and disputed counts, counted
// as BuildTrust counts N and M. Still for the author only.

package service

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	sqlcgen "pinalert/internal/store/sqlc"
)

// ReviewAskLimit is the most asks for review one report can have in total,
// answered or not. The count carries over a Restore and a later Remove.
const ReviewAskLimit = 3

// ReviewAskNoteMaxChars is the longest note, counted in characters (Unicode
// code points) after trimming, as the box's maxlength counts them.
const ReviewAskNoteMaxChars = 200

// The plain lines of the author's API. They stay inside the closed character
// set the server copy test checks.
const (
	// ReviewAskOpenMessage answers an ask while one is open.
	ReviewAskOpenMessage = "You already asked. Wait for the answer."
	// ReviewAskNoneLeftMessage answers an ask after ReviewAskLimit asks.
	ReviewAskNoneLeftMessage = "No asks left."
	// ReviewAskNoteTooLongMessage answers a note over ReviewAskNoteMaxChars.
	ReviewAskNoteTooLongMessage = "Keep the note to 200 characters or fewer."
)

// ErrReviewAskOpen and ErrReviewAskNoneLeft are the two 409 answers of Ask.
var (
	ErrReviewAskOpen     = errors.New("service: an ask for review is already open")
	ErrReviewAskNoneLeft = errors.New("service: no asks for review left")
)

// ReviewAskState is the closed state of the author's box.
type ReviewAskState string

// The four states of the box. Amended 2026-11-20 (quick 261120-w7m): in_review
// joined the three of quick 261118-rz6.
const (
	// ReviewAskInReview: the report is hidden while a moderator reviews it
	// (moderation state review). The box shows the report and Close only.
	ReviewAskInReview ReviewAskState = "in_review"
	// ReviewAskCanAsk: the box offers the note and Ask for review.
	ReviewAskCanAsk ReviewAskState = "can_ask"
	// ReviewAskAsked: an ask is open, the box says Asked.
	ReviewAskAsked ReviewAskState = "asked"
	// ReviewAskNoneLeft: three asks were used and answered, the box says No
	// asks left.
	ReviewAskNoneLeft ReviewAskState = "no_asks_left"
)

// ReviewAskBox is what the author's box shows: the Why line (empty when the
// removal has no recorded reason and always empty in review) and the state.
// It never carries flag counts, who flagged, places or the moderator.
//
// Amended 2026-11-20 (quick 261120-w7m): it carries the report too, for its
// author only, so the author can tell which report the box is about. The box
// was built only for the author, so these fields are never filled for anyone
// else.
type ReviewAskBox struct {
	Why   string
	State ReviewAskState
	// Report is the author's own report: its words and type.
	Report ReviewAskReport
	// ModeratorMessage is the newest moderator message written on a remove or
	// keep removed decision since the newest restore (quick 261127-kn7), set
	// only while the report is removed, never while it is in review. It is for
	// the author only and never carries a moderator's name.
	ModeratorMessage string
}

// ReviewAskReport is the author's own report as the box shows it (quick
// 261120-w7m): the whole description, the closed category and severity, the
// stored coarse area name cut by AreaWords (empty while none is stored) and
// when it was posted. No coordinate, no vote and no flag.
//
// Amended 2026-12-08 (owner, the report shown as its map card): AuthorName and
// AuthorUsername are the author's own display name and username (empty when
// the account has none), and the four count fields are the card's trust line:
// ConfirmedPlaces and DisputedPlaces are Trust's N and M for the report, read
// from the same votes and counted the same way, and the two texts are their
// capped numerals. Still no single vote, no voter and no flag.
type ReviewAskReport struct {
	Text            string
	Category        Category
	Severity        Severity
	Area            string
	CreatedAt       time.Time
	AuthorName      string
	AuthorUsername  string
	ConfirmedPlaces int
	DisputedPlaces  int
	ConfirmedText   string
	DisputedText    string
}

// ReviewAskQuerier is the slice of the generated queries the author's side
// uses. LockReportModeration is the report row lock the flag hide, Keep,
// Remove, Restore and Keep removed take. CurrentVotesForReports is the one
// vote read every trust object is built from (amended 2026-12-08).
type ReviewAskQuerier interface {
	LockReportModeration(ctx context.Context, reportID int64) (sqlcgen.LockReportModerationRow, error)
	ReviewAskFacts(ctx context.Context, reportID int64) (sqlcgen.ReviewAskFactsRow, error)
	InsertReviewAsk(ctx context.Context, arg sqlcgen.InsertReviewAskParams) error
	CurrentVotesForReports(ctx context.Context, reportIds []int64) ([]sqlcgen.CurrentVotesForReportsRow, error)
}

var _ ReviewAskQuerier = (*sqlcgen.Queries)(nil)

// ReviewAskTxFunc runs fn inside one database transaction, like
// ModerationTxFunc.
type ReviewAskTxFunc func(ctx context.Context, fn func(q ReviewAskQuerier) error) error

// PgxReviewAskTx builds the production ReviewAskTxFunc over a pool.
func PgxReviewAskTx(db TxBeginner) ReviewAskTxFunc {
	return func(ctx context.Context, fn func(q ReviewAskQuerier) error) error {
		return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
			return fn(sqlcgen.New(tx))
		})
	}
}

// ReviewAskService serves the author's box. Steps:
//  1. State reads ReviewAskFacts for the report. Anything but the report's own
//     author asking about it while it is removed or under review returns
//     ErrReportNotFound, so a stranger, a shown report and a held report all
//     look the same as no report (404 with nothing revealed). Amended
//     2026-11-20 (quick 261120-w7m): a report under review answers its author
//     too, where it used to be a 404 like the rest.
//  2. Under review the state is in_review. Removed, the state is asked while
//     an ask is open, no asks left once ReviewAskLimit asks were made, and can
//     ask otherwise. Every state carries the report for its author.
//  3. Ask checks the note first (trimmed, at most ReviewAskNoteMaxChars), then
//     in one transaction locks the report row, reads the facts again under the
//     lock, refuses as in step 1 and also refuses a report under review (Ask
//     for review is only for a removed report, so in_review is the same 404),
//     answers ErrReviewAskOpen or ErrReviewAskNoneLeft, and otherwise stores
//     the ask. The lock makes two asks at once queue, so the second sees the
//     first and the cap of 3 holds.
//
// The note is plain text for moderators only: it is never sent to the text
// check, never logged and never in a public answer.
//
// Without WithReviewAskTx the same steps run on the plain querier.
type ReviewAskService struct {
	q  ReviewAskQuerier
	tx ReviewAskTxFunc
}

// NewReviewAskService builds the service over q. A nil tx runs Ask on the
// plain querier with no transaction.
func NewReviewAskService(q ReviewAskQuerier, tx ReviewAskTxFunc) *ReviewAskService {
	return &ReviewAskService{q: q, tx: tx}
}

// reviewAskBoxOf decides the box from the facts, or ErrReportNotFound.
func reviewAskBoxOf(f sqlcgen.ReviewAskFactsRow, accountID int64) (ReviewAskBox, error) {
	if f.AuthorAccountID == nil || *f.AuthorAccountID != accountID || f.AuthorDeleted {
		return ReviewAskBox{}, ErrReportNotFound
	}
	state := ModerationState(f.ModerationState)
	if state != ModerationRemoved && state != ModerationReview {
		return ReviewAskBox{}, ErrReportNotFound
	}
	// Only the author gets this far, so the report goes with the box.
	report := ReviewAskReport{
		Text:      f.Description,
		Category:  Category(f.Category),
		Severity:  Severity(f.Severity),
		Area:      AreaWords(derefString(f.AreaName)),
		CreatedAt: f.CreatedAt,
		// The author's own name and username (amended 2026-12-08).
		AuthorName:     strings.TrimSpace(derefString(f.AuthorDisplayName)),
		AuthorUsername: derefString(f.AuthorUsername),
	}
	if state == ModerationReview {
		return ReviewAskBox{State: ReviewAskInReview, Report: report}, nil
	}
	box := ReviewAskBox{Why: RemovalWhyLine(RemovalReason(derefString(f.RemovedReason))), Report: report, ModeratorMessage: derefString(f.ModeratorMessage)}
	switch {
	case f.AskOpen:
		box.State = ReviewAskAsked
	case f.AskTotal >= ReviewAskLimit:
		box.State = ReviewAskNoneLeft
	default:
		box.State = ReviewAskCanAsk
	}
	return box, nil
}

// reviewAskCounts is the card's trust line for one report (amended
// 2026-12-08): N and M exactly as BuildTrust counts them, the distinct places
// of the current confirms and disputes with the author's own content votes
// left out, and their capped numerals.
func reviewAskCounts(rows []sqlcgen.CurrentVotesForReportsRow, reportID int64, authorAccountID *int64) (confirmed, disputed int, confirmedText, disputedText string) {
	buckets := filterVoteRows(rows, reportID, authorAccountID)
	confirmed = independentCellCount(placeVoteCells(buckets.Confirms))
	disputed = independentCellCount(placeVoteCells(buckets.Disputes))
	return confirmed, disputed, trustCountText(confirmed), trustCountText(disputed)
}

// State is the author's box for one report. See the steps on the type.
// Amended 2026-12-08: once the author check has passed, it reads the report's
// current votes for the card's confirmed and disputed counts.
func (s *ReviewAskService) State(ctx context.Context, accountID, reportID int64) (ReviewAskBox, error) {
	f, err := s.q.ReviewAskFacts(ctx, reportID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ReviewAskBox{}, ErrReportNotFound
		}
		return ReviewAskBox{}, err
	}
	box, err := reviewAskBoxOf(f, accountID)
	if err != nil {
		return ReviewAskBox{}, err
	}
	rows, err := s.q.CurrentVotesForReports(ctx, []int64{reportID})
	if err != nil {
		return ReviewAskBox{}, err
	}
	r := &box.Report
	r.ConfirmedPlaces, r.DisputedPlaces, r.ConfirmedText, r.DisputedText = reviewAskCounts(rows, reportID, f.AuthorAccountID)
	return box, nil
}

// NormalizeReviewAskNote trims the note and checks its length. An empty note
// is no note (nil).
func NormalizeReviewAskNote(raw string) (*string, error) {
	note := strings.TrimSpace(raw)
	if utf8.RuneCountInString(note) > ReviewAskNoteMaxChars {
		return nil, ValidationError{Field: "note", Message: ReviewAskNoteTooLongMessage}
	}
	if note == "" {
		return nil, nil
	}
	return &note, nil
}

// Ask stores one ask for review and returns the box as it is now (asked). See
// the steps on the type.
func (s *ReviewAskService) Ask(ctx context.Context, accountID, reportID int64, rawNote string) (ReviewAskBox, error) {
	note, err := NormalizeReviewAskNote(rawNote)
	if err != nil {
		return ReviewAskBox{}, err
	}
	run := func(q ReviewAskQuerier) error {
		if _, err := q.LockReportModeration(ctx, reportID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrReportNotFound
			}
			return err
		}
		f, err := q.ReviewAskFacts(ctx, reportID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrReportNotFound
			}
			return err
		}
		box, err := reviewAskBoxOf(f, accountID)
		if err != nil {
			return err
		}
		switch box.State {
		case ReviewAskInReview:
			// Ask for review is only for a removed report (quick 261120-w7m
			// left POST as it was).
			return ErrReportNotFound
		case ReviewAskAsked:
			return ErrReviewAskOpen
		case ReviewAskNoneLeft:
			return ErrReviewAskNoneLeft
		}
		return q.InsertReviewAsk(ctx, sqlcgen.InsertReviewAskParams{ReportID: reportID, AccountID: accountID, Note: note})
	}
	if s.tx == nil {
		err = run(s.q)
	} else {
		err = s.tx(ctx, run)
	}
	if err != nil {
		return ReviewAskBox{}, err
	}
	return s.State(ctx, accountID, reportID)
}
