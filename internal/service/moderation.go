// moderation.go holds the moderator side of D-08: the three lists, Find, Keep,
// Remove and the server list of moderator emails. Moderators and the author are
// the only people who see a held or removed report (R-01).

package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	sqlcgen "pinalert/internal/store/sqlc"
)

// The two server messages of the moderator API. They are the UI-SPEC copy and
// stay inside the closed character set the server copy test checks.
const (
	// ModAlreadyHandledMessage answers a Keep or Remove on a report that is no
	// longer where the moderator saw it.
	ModAlreadyHandledMessage = "This report was already handled. Refresh the lists."
	// ModNotFoundMessage answers an id that is not a report.
	ModNotFoundMessage = "No report found with that id. Check the id and try again."
)

// The actions written to moderation_actions. Restore and Keep removed are
// quick 261118-rz6.
const (
	ModerationActionKeep        = "keep"
	ModerationActionRemove      = "remove"
	ModerationActionRestore     = "restore"
	ModerationActionKeepRemoved = "keep_removed"
)

// ErrAlreadyHandled is returned by Keep and Remove for a report that is in no
// list (Keep) or already removed (Remove), by Restore for a report that is not
// removed and by Keep removed for a report with no open ask for review. The
// handler maps it to 409.
var ErrAlreadyHandled = errors.New("service: report already handled")

// RemovalReason is why a report was removed (quick 261118-rz6, owner
// 2026-11-18): one of the five a moderator picks, or RemovalTextCheck when the
// late text check removed it. It is stored on the report while it is removed
// and on the moderator's audit row.
type RemovalReason string

// The six removal reasons.
const (
	RemovalSpam      RemovalReason = "spam"
	RemovalAbusive   RemovalReason = "abusive"
	RemovalFalse     RemovalReason = "false"
	RemovalDangerous RemovalReason = "dangerous"
	RemovalOther     RemovalReason = "other"
	RemovalTextCheck RemovalReason = "text_check"
)

// RemovalReasons is the five reasons a moderator picks from, in the order the
// Remove box shows them. RemovalTextCheck is not one of them.
var RemovalReasons = []RemovalReason{RemovalSpam, RemovalAbusive, RemovalFalse, RemovalDangerous, RemovalOther}

// ModeratorValid reports whether r is one of the five reasons a moderator
// may pick. Comparison is exact.
func (r RemovalReason) ModeratorValid() bool {
	for _, x := range RemovalReasons {
		if x == r {
			return true
		}
	}
	return false
}

// RemovalReasonLabel is the one word the author's box and the moderator
// screen show for a reason, and the empty string for anything else.
func RemovalReasonLabel(r RemovalReason) string {
	switch r {
	case RemovalSpam:
		return "Spam"
	case RemovalAbusive:
		return "Abusive"
	case RemovalFalse:
		return "False"
	case RemovalDangerous:
		return "Dangerous"
	case RemovalOther:
		return "Other"
	case RemovalTextCheck:
		return "Text check"
	}
	return ""
}

// RemovalWhyLine is the line of the author's box, "Why: False", and the empty
// string when the removal has no known reason (a report removed before
// migration 00027).
func RemovalWhyLine(r RemovalReason) string {
	label := RemovalReasonLabel(r)
	if label == "" {
		return ""
	}
	return "Why: " + label
}

// ErrRemovalReasonMissing is returned by Remove when the reason is not one of
// the five a moderator picks. Nothing is written. The handler answers 400
// before it calls Remove; this is the service's own guard.
var ErrRemovalReasonMissing = errors.New("service: remove needs a reason")

// RemovalReasonMessage answers a Remove without a valid reason.
const RemovalReasonMessage = "Pick a reason."

// The view slugs a ModerationRow carries. The first four are the Phase 3.1
// FeedView values; ModViewNone is a report that is in no view at all (held,
// removed, or a visibility the partition does not list).
const (
	ModViewActive   = "active"
	ModViewDisputed = "disputed"
	ModViewResolved = "resolved"
	ModViewPast     = "past"
	ModViewNone     = "none"
)

// The visibility words of the moderation row, the UI-SPEC "State labels".
const (
	ModWordShowing  = "Showing to everyone"
	ModWordDisputed = "Disputed"
	ModWordResolved = "Resolved"
	ModWordExpired  = "Expired"
	ModWordNoView   = "No longer in any view"
)

// The slugs of the three lists, as Find reports which lists a report is in.
const (
	ModListReview  = "review"
	ModListFlagged = "flagged"
	ModListPending = "pending"
)

// ModerationQuerier is the slice of the generated queries the moderator service
// uses. It is declared here, in the consumer, the way VotingQuerier is.
// CurrentVotesForReports and ReporterAccountsForReports are also on Querier and
// VotingQuerier, deliberately: each consumer defines the interface it needs
// (the existing style in report.go).
type ModerationQuerier interface {
	ReviewQueue(ctx context.Context) ([]sqlcgen.ReviewQueueRow, error)
	FlagQueue(ctx context.Context) ([]sqlcgen.FlagQueueRow, error)
	PendingQueue(ctx context.Context) ([]sqlcgen.PendingQueueRow, error)
	ModerationQueueCounts(ctx context.Context) (sqlcgen.ModerationQueueCountsRow, error)
	ReportForModeration(ctx context.Context, reportID int64) (sqlcgen.ReportForModerationRow, error)
	ModerationStatusForReport(ctx context.Context, reportID int64) (sqlcgen.ModerationStatusForReportRow, error)
	LockModerationCheck(ctx context.Context, reportID int64) error
	LockReportModeration(ctx context.Context, reportID int64) (sqlcgen.LockReportModerationRow, error)
	KeepReport(ctx context.Context, reportID int64) error
	RemoveReport(ctx context.Context, arg sqlcgen.RemoveReportParams) error
	InsertModerationAction(ctx context.Context, arg sqlcgen.InsertModerationActionParams) error
	// Quick 261118-rz6: the Review asks and Removed lists, Restore and Keep
	// removed.
	ReviewAskQueue(ctx context.Context) ([]sqlcgen.ReviewAskQueueRow, error)
	RemovedQueue(ctx context.Context) ([]sqlcgen.RemovedQueueRow, error)
	RestoreReport(ctx context.Context, reportID int64) (int64, error)
	AnswerOpenReviewAsk(ctx context.Context, arg sqlcgen.AnswerOpenReviewAskParams) (int64, error)
	InsertOwnReportUpdate(ctx context.Context, arg sqlcgen.InsertOwnReportUpdateParams) (int64, error)
	CurrentVotesForReports(ctx context.Context, reportIds []int64) ([]sqlcgen.CurrentVotesForReportsRow, error)
	ReporterAccountsForReports(ctx context.Context, reportIds []int64) ([]sqlcgen.ReporterAccountsForReportsRow, error)
	// Quick 261124-v8n: the newest decision on each report (the id a screen
	// saw, the action and the deciding moderator's name) and the newest id of
	// one report, read after the row locks.
	LatestModerationActions(ctx context.Context, reportIds []int64) ([]sqlcgen.LatestModerationActionsRow, error)
	LatestModerationActionID(ctx context.Context, reportID int64) (int64, error)
	// Quick 261126-w3y: who posted and who flagged each report, for the
	// moderator screen only.
	ModerationNamesForReports(ctx context.Context, reportIds []int64) ([]sqlcgen.ModerationNamesForReportsRow, error)
	// Quick 261130-vb9 (owner, 2026-11-30: "but these complaints doesnt let me
	// see the main report"): the reports of the flagged comments, read once.
	CommentReportsForModeration(ctx context.Context, reportIds []int64) ([]sqlcgen.CommentReportsForModerationRow, error)
}

// seenActionKey is the context key of the decision id a moderator's screen saw
// (quick 261124-v8n). It is a type of its own so it never collides.
type seenActionKey struct{}

// WithSeenModerationAction returns a copy of ctx carrying the id of the newest
// decision the moderator's screen showed for the item being decided (a
// report's or a comment's last_action_id, 0 when it had none). Keep, Remove,
// Restore and Keep removed, and the comment Keep and Remove, read it after
// their row locks: when another decision was recorded since, they answer
// ErrAlreadyHandled and change nothing, so two moderators acting on one item
// make one change and the author gets one notice. Without it (an older page,
// a test) the check is skipped and the state checks alone decide, as before.
func WithSeenModerationAction(ctx context.Context, id int64) context.Context {
	return context.WithValue(ctx, seenActionKey{}, id)
}

// seenModerationAction reads what WithSeenModerationAction stored.
func seenModerationAction(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(seenActionKey{}).(int64)
	return id, ok
}

// checkSeenAction answers ErrAlreadyHandled when the screen saw a decision id
// and the newest recorded one differs. latest is read inside the transaction,
// after the row locks, so a decision that committed while this one waited is
// seen.
func checkSeenAction(ctx context.Context, latest func() (int64, error)) error {
	seen, ok := seenModerationAction(ctx)
	if !ok {
		return nil
	}
	now, err := latest()
	if err != nil {
		return err
	}
	if now != seen {
		return ErrAlreadyHandled
	}
	return nil
}

var _ ModerationQuerier = (*sqlcgen.Queries)(nil)

// ModerationTxFunc runs fn inside one database transaction with a querier
// bound to that transaction, commits when fn returns nil and rolls back
// otherwise. Keep and Remove run their lock, lookup, audit row and state
// change through it.
type ModerationTxFunc func(ctx context.Context, fn func(q ModerationQuerier) error) error

// TxBeginner is the part of a pgx pool that starts a transaction.
type TxBeginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// PgxModerationTx builds the production ModerationTxFunc over a pool.
func PgxModerationTx(db TxBeginner) ModerationTxFunc {
	return func(ctx context.Context, fn func(q ModerationQuerier) error) error {
		return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
			return fn(sqlcgen.New(tx))
		})
	}
}

// ModerationFlagCount is one reason with the number of open flags that chose
// it. Label is the dialog's own label for the reason (FlagReasonLabel).
type ModerationFlagCount struct {
	Reason FlagReason
	Label  string
	Count  int64
}

// ModerationFlagNote is one open flag that carries a note: the note, trimmed
// as stored, and the reasons the same flag gave, in the FlagReasons order with
// their dialog labels. It names nobody (T-04-04, plan 04-31).
type ModerationFlagNote struct {
	Reasons []ModerationFlagReason
	Note    string
}

// ModerationFlagReason is one reason of a flag with its dialog label.
type ModerationFlagReason struct {
	Reason FlagReason
	Label  string
}

// decodeFlagNotes reads the flag_notes column. A reason the dialog does not
// know is skipped rather than shown raw.
func decodeFlagNotes(raw []byte) ([]ModerationFlagNote, error) {
	out := []ModerationFlagNote{}
	if len(raw) == 0 {
		return out, nil
	}
	var stored []struct {
		Reasons []string `json:"reasons"`
		Note    string   `json:"note"`
	}
	if err := json.Unmarshal(raw, &stored); err != nil {
		return nil, err
	}
	for _, s := range stored {
		n := ModerationFlagNote{Reasons: []ModerationFlagReason{}, Note: s.Note}
		for _, r := range s.Reasons {
			if fr := FlagReason(r); fr.Valid() {
				n.Reasons = append(n.Reasons, ModerationFlagReason{Reason: fr, Label: FlagReasonLabel(fr)})
			}
		}
		out = append(out, n)
	}
	return out, nil
}

// moderatorShownName is the one name rule of the moderator screen (quick
// 261126-w3y), the public rule of comments: a deleted account reads
// CommentAuthorDeletedAccount, a username that passed the screen reads as the
// username, and anything else (a pending screen, no username at all) reads
// CommentAuthorNewMember. The store hands over the username only when the
// screen is clear and the account is not deleted, so a nil or empty username
// here is never shown.
func moderatorShownName(username *string, deleted bool) string {
	if deleted {
		return CommentAuthorDeletedAccount
	}
	if username != nil && *username != "" {
		return *username
	}
	return CommentAuthorNewMember
}

// decodeFlaggerNames reads the flaggers column of ModerationNamesForReports and
// CommentModerationNames, a JSON array of {username, deleted} newest first, and
// returns the shown names in the same order. The slice is never nil.
func decodeFlaggerNames(raw []byte) ([]string, error) {
	out := []string{}
	if len(raw) == 0 {
		return out, nil
	}
	var stored []struct {
		Username *string `json:"username"`
		Deleted  bool    `json:"deleted"`
	}
	if err := json.Unmarshal(raw, &stored); err != nil {
		return nil, err
	}
	for _, s := range stored {
		out = append(out, moderatorShownName(s.Username, s.Deleted))
	}
	return out, nil
}

// ModerationRow is one report as the moderator screen shows it. It holds no
// author, flagger, email, account or session (T-04-04). Amended 2026-11-26
// (owner, quick 261126-w3y): PostedBy and FlaggedBy name who posted and who
// flagged under the public name rule, for moderators only; still no email,
// account, session or real name.
type ModerationRow struct {
	ID          int64
	Category    Category
	Severity    Severity
	Description string
	CreatedAt   time.Time
	ExpiresAt   time.Time
	// WrittenAt is set only past the 30 minute gap (WrittenAtForDisplay).
	WrittenAt  *time.Time
	Serious    bool
	Moderation ModerationState
	// View is one of the ModView constants and VisibilityWord the matching
	// ModWord, empty for a report that is in no view.
	View           string
	VisibilityWord string
	// Scores and Model are set only while the check is done and needs review.
	Scores      map[string]float64
	Model       string
	FlagTotal   int64
	FlagReasons []ModerationFlagCount
	// FlagNotes are the open flags that carry a note, newest first, at most
	// 20, each with the reasons it came with. Never nil.
	FlagNotes []ModerationFlagNote
	// RemovedReason is the reason of the current removal, empty for a report
	// that is not removed or has no recorded reason (quick 261118-rz6).
	RemovedReason RemovalReason
	// AskNote is the author's note on an open ask for review, set only on a
	// row of the Review asks list and empty when they wrote none. It is for
	// moderators only and names nobody.
	AskNote string
	// BeingChecked is true while flags have the Being checked mark on this
	// serious report, which stays shown (quick 261118-saj). The screen tags it
	// Still showing. Read from the flagged list and the one report answer of
	// Find, Keep and Remove; false on the other lists.
	BeingChecked bool
	// LastActionID is the id of the newest moderator decision on the report,
	// 0 when it has none (quick 261124-v8n). The screen sends it back with the
	// next decision (WithSeenModerationAction).
	LastActionID int64
	// DecidedAction and DecidedBy are that decision's action (keep, remove,
	// restore, keep_removed) and the deciding moderator's name, both empty
	// when there is no decision; DecidedBy is empty too for a moderator account
	// that was deleted. Moderators only: no other page reads them.
	DecidedAction string
	DecidedBy     string
	// PostedBy is the shown name of who posted the report (moderatorShownName),
	// empty for a report with no bound account behind it. FlaggedBy holds the
	// shown names of the newest 20 open flags, newest first, never nil; the
	// count is FlagTotal (quick 261126-w3y). Moderators only.
	PostedBy  string
	FlaggedBy []string
	// Latitude and Longitude are the report's place on the moderator map
	// (quick 261201-mmp, owner 2026-12-01: "if you click the symbol all the
	// flagged reports will be shown there"), set by moderationPlace: the
	// stored point of a live report, the past view's blur of an ended one,
	// and the about 1 km cell centre of any report the public cannot see.
	// Approximate says the point is a cell centre. HasPlace is false when the
	// row was built without a place, and then the three are not sent.
	// Moderators only.
	Latitude    float64
	Longitude   float64
	Approximate bool
	HasPlace    bool
}

// ModerationQueues is the answer of Queues: the lists in their SQL order and
// the heading counts, which come from ModerationQueueCounts only. Asks and
// Removed are quick 261118-rz6.
type ModerationQueues struct {
	Asks    []ModerationRow
	Review  []ModerationRow
	Flagged []ModerationRow
	Pending []ModerationRow
	Removed []ModerationRow
	Counts  struct{ Asks, Review, Flagged, Pending, Removed int64 }
}

// ModerationService is the moderator side of D-08. Steps of the reads:
//  1. Queues reads the three lists and the counts. The counts come only from
//     ModerationQueueCounts, never from the length of a capped list.
//  2. All rows of the three lists go through one builder that makes one batched
//     vote read and one batched reporter read for the whole response, never one
//     per list and never one per row. An empty response reads nothing.
//  3. The builder asks Resolve for each report with the report's real
//     moderation state, so a held or removed report resolves to withheld. A
//     withheld report is in no view and has no visibility word; any other
//     report takes its view and word from ModerationViewOf.
//  4. Find reads one report by id (ErrReportNotFound for an unknown id), then
//     the lists it is in.
//
// Steps of the writes. Keep and Remove each run steps 5 or 6 inside one
// transaction (ModerationTxFunc) whose first statement is LockModerationCheck:
// the check row is locked before anything else, the same order the worker's
// FinishCheckAndSetState takes, so a moderator and the worker queue on that
// row and cannot deadlock (WR-S01). The lookup runs after the lock, so it sees
// whatever the worker committed while Keep or Remove waited.
//  5. Keep reads ModerationStatusForReport (ErrReportNotFound for an unknown
//     id). When the report is in none of the three lists, which includes a
//     removed report, it returns ErrAlreadyHandled. Otherwise it writes the
//     audit row (InsertModerationAction, action keep), then KeepReport, then,
//     after the commit, re-reads the report and builds its row. KeepReport
//     clears the automatic flag, dismisses the open people flags and releases
//     a pending report into the normal rules, so a held report enters the feed
//     with no separate Release action. The re-read row carries no scores
//     because the statement clears needs_review.
//  6. Remove does the same lookup. A report whose state is removed returns
//     ErrAlreadyHandled. Otherwise it writes the audit row (action remove),
//     then RemoveReport, which withholds any report, listed or not, serious or
//     not, from every feed, map, vote and history view, then re-reads. A
//     moderation Remove is the authority R-03 names, so it withdraws even a
//     serious report that was published while its check was pending. A
//     moderator may Keep or Remove their own report: no special rule.
//
// Amended 2026-11-17 (quick 261117-vvb). Right after LockModerationCheck the
// transaction takes the report's row lock (LockReportModeration), so the state
// it read is the state the change moves from. A report hidden for review is on
// the flagged list through its open flags; Keep releases it to clear and marks
// it so flags never hide it again, and Remove works as for any report. In the
// same transaction the author gets one bell row (ownUpdateForAction), so the
// row commits with the change or not at all. Since this lock, two moderators
// acting on a report with no check row also queue, on the report row.
//
// Two Claude's Discretion readings the owner can veto. First, the audit row is
// written in the same transaction as the state change and before it, so the
// two commit together: a failed state change rolls its audit row back,
// answers 500, and the moderator retries. Second, two moderators acting on
// one report at the same instant queue on its check row, and the second one
// then answers 409; a report with no check row (a seeded or older report that
// is only flagged) has nothing to lock, so both may pass the 409 check and
// write two audit rows, which is accepted for an owner run screen.
//
// Without WithModerationTx (the unit tests and the router tests that build no
// pool) the same steps run on the plain querier with no transaction.
//
// Amended 2026-11-27 (owner, quick 261127-kn7: "yes do both", and a message on
// every decision): Keep, Remove, Restore and Keep removed each have a
// WithMessage form. The moderator's optional message is cleaned and screened
// before the transaction (never under the row locks), written by the same
// statement as the audit row, and found by the author's own bell row through
// the shared transaction time. A Keep with a message on a showing report,
// which told the author nothing, writes own_looked_at.
type ModerationService struct {
	q   ModerationQuerier
	tx  ModerationTxFunc
	now func() time.Time
	// screener checks the moderator's optional message (quick 261127-kn7,
	// WithModerationScreener). Nil passes everything.
	screener TextScreener
}

// ModerationOption configures a ModerationService.
type ModerationOption func(*ModerationService)

// WithModerationClock replaces the clock, for tests.
func WithModerationClock(now func() time.Time) ModerationOption {
	return func(s *ModerationService) { s.now = now }
}

// WithModerationTx runs the Keep and Remove writes inside a transaction
// (PgxModerationTx in production). A nil tx leaves the plain querier.
func WithModerationTx(tx ModerationTxFunc) ModerationOption {
	return func(s *ModerationService) { s.tx = tx }
}

// NewModerationService builds the service over q.
func NewModerationService(q ModerationQuerier, opts ...ModerationOption) *ModerationService {
	s := &ModerationService{q: q, now: time.Now}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// errMoreThanOneModerator is the startup error for a MODERATOR_EMAILS that
// holds more than one item. It names no address (T-04-07).
var errMoreThanOneModerator = errors.New("only one moderator account is allowed; set a single address")

// ParseModeratorEmails turns the MODERATOR_EMAILS setting into the set of
// addresses allowed to open the moderator screen (D-08, T-04-07). Amended
// 2026-12-02 (owner, quick 261202-one): the setting holds at most one address,
// so the set has at most one entry.
//
// Steps:
//  1. Split raw on commas.
//  2. Trim each item and skip it when empty.
//  3. Refuse two or more non empty items, even the same address again, before
//     any item is checked, so the one account rule is the first error the
//     owner sees and the setting visibly holds one value.
//  4. Normalise the item with NormalizeEmail, the rule sign in uses, so a mixed
//     case entry still matches the stored address of the account.
//
// A bad entry returns a nil map and an error that names the entry by its 1
// based position among the items as written, empty ones included, and never by
// its value, so a mistyped address cannot reach a log (T-04-07). Two or more
// items return a nil map and errMoreThanOneModerator, which names no address. An
// empty or all blank setting returns an empty, non nil set and no error: nobody
// is a moderator.
func ParseModeratorEmails(raw string) (map[string]struct{}, error) {
	items := strings.Split(raw, ",")
	count := 0
	for _, item := range items {
		if strings.TrimSpace(item) != "" {
			count++
		}
	}
	if count > 1 {
		return nil, errMoreThanOneModerator
	}
	set := make(map[string]struct{})
	for i, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		email, err := NormalizeEmail(item)
		if err != nil {
			return nil, fmt.Errorf("entry %d is not a bare email address", i+1)
		}
		set[email] = struct{}{}
	}
	return set, nil
}

// IsModerator is the one moderator rule (D-08, quick 261124-m4l). An account
// is a moderator when it has a password and its stored email is in allowed,
// the set ParseModeratorEmails made from MODERATOR_EMAILS. An empty or nil set
// admits nobody. The stored email was normalised at sign in, so a plain key
// lookup is enough.
//
// The moderator gate (requireModerator), the page that answers a sign in and
// the person menu of every page all call this one function, so the three
// cannot drift. The caller supplies email and hasPassword from its own lookup
// of the session's account row, never from the request.
func IsModerator(allowed map[string]struct{}, email string, hasPassword bool) bool {
	if len(allowed) == 0 || !hasPassword {
		return false
	}
	_, listed := allowed[email]
	return listed
}

// ModerationViewOf names the view a report is in and the word the moderator
// screen shows for it. A withheld report is in no view (Phase 4's own wrap,
// since ViewOf knows nothing about moderation). Every other visibility goes
// through ViewOf once and its FeedView is mapped to a slug and a word;
// FeedViewNone, which is also what ViewOf answers for a visibility it does not
// list, maps to ModViewNone with ModWordNoView so the JSON never carries an
// empty view. No window length or membership rule is restated here.
func ModerationViewOf(vis Visibility, expiresAt, now time.Time) (view, word string) {
	if vis == VisibilityWithheld {
		return ModViewNone, ""
	}
	switch ViewOf(vis, expiresAt, now) {
	case FeedViewActive:
		return ModViewActive, ModWordShowing
	case FeedViewDisputed:
		return ModViewDisputed, ModWordDisputed
	case FeedViewResolved:
		return ModViewResolved, ModWordResolved
	case FeedViewPast:
		return ModViewPast, ModWordExpired
	}
	return ModViewNone, ModWordNoView
}

// moderationRecord holds the columns the four generated moderator row types
// share, so one builder serves all of them.
type moderationRecord struct {
	ID              int64
	Category        string
	Severity        string
	Description     string
	CreatedAt       time.Time
	ExpiresAt       time.Time
	ClientWrittenAt pgtype.Timestamptz
	ModerationState string
	CheckStatus     string
	Scores          []byte
	Model           string
	NeedsReview     bool
	OpenFlagTotal   int64
	FlagCounts      []byte
	FlagNotes       []byte
	// RemovedReason and AskNote are quick 261118-rz6: the reason of the
	// current removal, and the author's note on an open ask (asks list only).
	RemovedReason string
	AskNote       string
	// BeingChecked is the Being checked mark (quick 261118-saj), set by
	// recordFromFlag and recordFromDetail only.
	BeingChecked bool
	// Latitude and Longitude are the stored point (quick 261201-mmp); buildRows
	// applies the place rule before a row leaves the service. HasPlace says
	// the read selected them, so a zero point is never taken for a place.
	Latitude  float64
	Longitude float64
	HasPlace  bool
}

func derefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func recordFromReview(r sqlcgen.ReviewQueueRow) moderationRecord {
	return moderationRecord{r.ID, r.Category, r.Severity, r.Description, r.CreatedAt, r.ExpiresAt, r.ClientWrittenAt,
		r.ModerationState, r.CheckStatus, r.Scores, derefString(r.Model), r.NeedsReview, r.OpenFlagTotal, r.FlagCounts, r.FlagNotes, "", "", false, r.Latitude, r.Longitude, true}
}

func recordFromFlag(r sqlcgen.FlagQueueRow) moderationRecord {
	return moderationRecord{r.ID, r.Category, r.Severity, r.Description, r.CreatedAt, r.ExpiresAt, r.ClientWrittenAt,
		r.ModerationState, derefString(r.CheckStatus), r.Scores, derefString(r.Model), r.NeedsReview, r.OpenFlagTotal, r.FlagCounts, r.FlagNotes, "", "", r.BeingChecked, r.Latitude, r.Longitude, true}
}

func recordFromPending(r sqlcgen.PendingQueueRow) moderationRecord {
	return moderationRecord{r.ID, r.Category, r.Severity, r.Description, r.CreatedAt, r.ExpiresAt, r.ClientWrittenAt,
		r.ModerationState, r.CheckStatus, r.Scores, derefString(r.Model), r.NeedsReview, r.OpenFlagTotal, r.FlagCounts, r.FlagNotes, "", "", false, r.Latitude, r.Longitude, true}
}

func recordFromDetail(r sqlcgen.ReportForModerationRow) moderationRecord {
	return moderationRecord{r.ID, r.Category, r.Severity, r.Description, r.CreatedAt, r.ExpiresAt, r.ClientWrittenAt,
		r.ModerationState, derefString(r.CheckStatus), r.Scores, derefString(r.Model), r.NeedsReview, r.OpenFlagTotal, r.FlagCounts, r.FlagNotes,
		derefString(r.RemovedReason), "", r.BeingChecked, r.Latitude, r.Longitude, true}
}

// recordFromAsk and recordFromRemoved serve the two lists of quick
// 261118-rz6. Neither reads flag reasons or notes: a removed report's flags
// were dismissed when it was removed.
func recordFromAsk(r sqlcgen.ReviewAskQueueRow) moderationRecord {
	return moderationRecord{r.ID, r.Category, r.Severity, r.Description, r.CreatedAt, r.ExpiresAt, r.ClientWrittenAt,
		r.ModerationState, derefString(r.CheckStatus), r.Scores, derefString(r.Model), r.NeedsReview, r.OpenFlagTotal, nil, nil,
		derefString(r.RemovedReason), derefString(r.AskNote), false, r.Latitude, r.Longitude, true}
}

func recordFromRemoved(r sqlcgen.RemovedQueueRow) moderationRecord {
	return moderationRecord{r.ID, r.Category, r.Severity, r.Description, r.CreatedAt, r.ExpiresAt, r.ClientWrittenAt,
		r.ModerationState, derefString(r.CheckStatus), r.Scores, derefString(r.Model), r.NeedsReview, r.OpenFlagTotal, nil, nil,
		derefString(r.RemovedReason), "", false, r.Latitude, r.Longitude, true}
}

// recordFromCommentReport serves the report of a flagged comment (quick
// 261130-vb9). It reads the report's words, times and moderation state only:
// no check, no flags, so those fields stay zero.
func recordFromCommentReport(r sqlcgen.CommentReportsForModerationRow) moderationRecord {
	return moderationRecord{ID: r.ID, Category: r.Category, Severity: r.Severity, Description: r.Description,
		CreatedAt: r.CreatedAt, ExpiresAt: r.ExpiresAt, ClientWrittenAt: r.ClientWrittenAt, ModerationState: r.ModerationState,
		Latitude: r.Latitude, Longitude: r.Longitude, HasPlace: true}
}

// CommentReports reads the reports the given ids name, once, and builds each
// through buildRows, so its view, visibility word, serious and moderation are
// exactly a report item's (quick 261130-vb9, owner 2026-11-30: "but these
// complaints doesnt let me see the main report"). An empty ids reads nothing.
// Duplicate ids are read once. A report that is gone is left out of the map.
func (s *ModerationService) CommentReports(ctx context.Context, ids []int64) (map[int64]ModerationRow, error) {
	out := map[int64]ModerationRow{}
	if len(ids) == 0 {
		return out, nil
	}
	seen := make(map[int64]struct{}, len(ids))
	uniq := make([]int64, 0, len(ids))
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		uniq = append(uniq, id)
	}
	sort.Slice(uniq, func(i, j int) bool { return uniq[i] < uniq[j] })
	got, err := s.q.CommentReportsForModeration(ctx, uniq)
	if err != nil {
		return nil, err
	}
	recs := make([]moderationRecord, 0, len(got))
	for _, r := range got {
		recs = append(recs, recordFromCommentReport(r))
	}
	rows, err := s.buildRows(ctx, recs)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.ID] = row
	}
	return out, nil
}

// moderationPlace is the place a moderator row carries for the moderator map
// (quick 261201-mmp), never more precise than what a moderator can already
// see. A live report (view active or disputed) opens on the main map at its
// stored point. An ended one the public still sees (resolved, past) opens in
// the past view, where buildFinishedView blurs a Rescue report through
// CoarsenFinishedRescue and leaves every other category exact. A report in no
// view (held until the check runs, hidden by flags, removed, or ended past the
// Ended window) has no View on the map, so every category takes CoarsePoint's
// cell centre, about 1 km (orchestrator decision, 2026-12-02). The Ended
// window is ReportService.Focus's, the path of See the ended report: a report
// that expired HistoryWindow ago or more, or a resolved one whose closure
// (closureAt, read only for view resolved) is that old, opens nowhere (review,
// 2026-12-02). Any other view slug also takes the cell centre, so a new one
// can never leak the stored point. The blurs are the shared helpers, never a
// copy; approximate says one was applied.
func moderationPlace(category Category, lat, lon float64, view string, expiresAt, closureAt, now time.Time) (float64, float64, bool) {
	windowStart := now.Add(-HistoryWindow)
	coarse := func() (float64, float64, bool) {
		cLat, cLon, _ := CoarsePoint(lat, lon)
		return cLat, cLon, true
	}
	if !expiresAt.After(windowStart) {
		return coarse()
	}
	switch view {
	case ModViewActive, ModViewDisputed:
		return lat, lon, false
	case ModViewResolved:
		if !closureAt.After(windowStart) {
			return coarse()
		}
	case ModViewPast:
	default:
		return coarse()
	}
	r, blurred := CoarsenFinishedRescue(Report{Category: category, Latitude: lat, Longitude: lon}, true, nil)
	return r.Latitude, r.Longitude, blurred
}

// buildRows turns records into ModerationRows. An empty slice reads nothing.
// Otherwise it makes one CurrentVotesForReports and one
// ReporterAccountsForReports call over the distinct ids in ascending order,
// reads the clock once, and per record resolves the report the way Nearby
// does, with the real moderation state.
func (s *ModerationService) buildRows(ctx context.Context, recs []moderationRecord) ([]ModerationRow, error) {
	rows := make([]ModerationRow, 0, len(recs))
	if len(recs) == 0 {
		return rows, nil
	}

	seen := make(map[int64]struct{}, len(recs))
	ids := make([]int64, 0, len(recs))
	for _, rec := range recs {
		if _, dup := seen[rec.ID]; dup {
			continue
		}
		seen[rec.ID] = struct{}{}
		ids = append(ids, rec.ID)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	reporterRows, err := s.q.ReporterAccountsForReports(ctx, ids)
	if err != nil {
		return nil, err
	}
	reporterByReport := make(map[int64]*int64, len(reporterRows))
	for _, rr := range reporterRows {
		reporterByReport[rr.ReportID] = rr.ReporterAccountID
	}
	voteRows, err := s.q.CurrentVotesForReports(ctx, ids)
	if err != nil {
		return nil, err
	}
	votesByReport := voteRowsByReport(voteRows)
	// Quick 261124-v8n: one batched read of the newest decision of every row.
	actionRows, err := s.q.LatestModerationActions(ctx, ids)
	if err != nil {
		return nil, err
	}
	actionByReport := make(map[int64]sqlcgen.LatestModerationActionsRow, len(actionRows))
	for _, ar := range actionRows {
		actionByReport[ar.ReportID] = ar
	}
	// Quick 261126-w3y: one batched read of who posted and who flagged.
	nameRows, err := s.q.ModerationNamesForReports(ctx, ids)
	if err != nil {
		return nil, err
	}
	namesByReport := make(map[int64]sqlcgen.ModerationNamesForReportsRow, len(nameRows))
	for _, nr := range nameRows {
		namesByReport[nr.ReportID] = nr
	}
	now := s.now().UTC()

	for _, rec := range recs {
		meta := ReportMeta{
			Severity:   Severity(rec.Severity),
			Category:   Category(rec.Category),
			Moderation: ModerationState(rec.ModerationState),
		}
		tally := BuildVoteTally(votesByReport[rec.ID], rec.ID, reporterByReport[rec.ID])
		vis, _ := Resolve(meta, tally, now)

		row := ModerationRow{
			ID:          rec.ID,
			Category:    meta.Category,
			Severity:    meta.Severity,
			Description: rec.Description,
			CreatedAt:   rec.CreatedAt,
			ExpiresAt:   rec.ExpiresAt,
			WrittenAt:   WrittenAtForDisplay(rec.CreatedAt, writtenAtPtr(rec.ClientWrittenAt)),
			Serious:     meta.Serious(),
			Moderation:  meta.Moderation,
			FlagTotal:   rec.OpenFlagTotal,
			FlagReasons: []ModerationFlagCount{},
			FlagNotes:   []ModerationFlagNote{},
			AskNote:     rec.AskNote,
			// The Being checked mark, only ever on a shown serious report
			// (quick 261118-saj).
			BeingChecked: rec.BeingChecked && meta.Serious() && !meta.Withheld(),
		}
		if r := RemovalReason(rec.RemovedReason); RemovalReasonLabel(r) != "" {
			row.RemovedReason = r
		}
		if ar, ok := actionByReport[rec.ID]; ok {
			row.LastActionID = ar.ID
			row.DecidedAction = ar.Action
			row.DecidedBy = derefString(ar.DisplayName)
		}
		row.FlaggedBy = []string{}
		if nr, ok := namesByReport[rec.ID]; ok {
			if nr.HasPoster {
				row.PostedBy = moderatorShownName(nr.PosterUsername, nr.PosterDeleted)
			}
			flaggers, err := decodeFlaggerNames(nr.Flaggers)
			if err != nil {
				return nil, fmt.Errorf("service: decoding flaggers of report %d: %w", rec.ID, err)
			}
			row.FlaggedBy = flaggers
		}
		if meta.Withheld() {
			row.View = ModViewNone
		} else {
			row.View, row.VisibilityWord = ModerationViewOf(vis, rec.ExpiresAt, now)
		}
		if rec.HasPlace {
			// The closure is read from the votes already loaded, only when the
			// window cut needs it.
			var closureAt time.Time
			if row.View == ModViewResolved {
				closureAt = ClosureOf(votesByReport[rec.ID], rec.ID, reporterByReport[rec.ID]).At
			}
			row.Latitude, row.Longitude, row.Approximate = moderationPlace(meta.Category, rec.Latitude, rec.Longitude, row.View, rec.ExpiresAt, closureAt, now)
			row.HasPlace = true
		}

		if rec.CheckStatus == "done" && rec.NeedsReview {
			row.Model = rec.Model
			if len(rec.Scores) > 0 {
				if err := json.Unmarshal(rec.Scores, &row.Scores); err != nil {
					return nil, fmt.Errorf("service: decoding check scores of report %d: %w", rec.ID, err)
				}
			}
		}

		var counts map[string]int64
		if len(rec.FlagCounts) > 0 {
			if err := json.Unmarshal(rec.FlagCounts, &counts); err != nil {
				return nil, fmt.Errorf("service: decoding flag counts of report %d: %w", rec.ID, err)
			}
		}
		for _, reason := range FlagReasons {
			if n := counts[string(reason)]; n >= 1 {
				row.FlagReasons = append(row.FlagReasons, ModerationFlagCount{Reason: reason, Label: FlagReasonLabel(reason), Count: n})
			}
		}
		notes, err := decodeFlagNotes(rec.FlagNotes)
		if err != nil {
			return nil, fmt.Errorf("service: decoding flag notes of report %d: %w", rec.ID, err)
		}
		row.FlagNotes = notes
		rows = append(rows, row)
	}
	return rows, nil
}

// Queues reads the three lists and their counts. The three lists share one
// batched vote read and one batched reporter read.
func (s *ModerationService) Queues(ctx context.Context) (ModerationQueues, error) {
	var out ModerationQueues

	review, err := s.q.ReviewQueue(ctx)
	if err != nil {
		return out, err
	}
	flagged, err := s.q.FlagQueue(ctx)
	if err != nil {
		return out, err
	}
	pending, err := s.q.PendingQueue(ctx)
	if err != nil {
		return out, err
	}
	// Quick 261118-rz6: the Review asks and Removed lists share the same one
	// batched vote read and reporter read.
	asks, err := s.q.ReviewAskQueue(ctx)
	if err != nil {
		return out, err
	}
	removed, err := s.q.RemovedQueue(ctx)
	if err != nil {
		return out, err
	}
	counts, err := s.q.ModerationQueueCounts(ctx)
	if err != nil {
		return out, err
	}

	recs := make([]moderationRecord, 0, len(asks)+len(review)+len(flagged)+len(pending)+len(removed))
	for _, r := range asks {
		recs = append(recs, recordFromAsk(r))
	}
	for _, r := range review {
		recs = append(recs, recordFromReview(r))
	}
	for _, r := range flagged {
		recs = append(recs, recordFromFlag(r))
	}
	for _, r := range pending {
		recs = append(recs, recordFromPending(r))
	}
	for _, r := range removed {
		recs = append(recs, recordFromRemoved(r))
	}
	rows, err := s.buildRows(ctx, recs)
	if err != nil {
		return out, err
	}

	at := 0
	take := func(n int) []ModerationRow {
		part := rows[at : at+n]
		at += n
		return part
	}
	out.Asks = take(len(asks))
	out.Review = take(len(review))
	out.Flagged = take(len(flagged))
	out.Pending = take(len(pending))
	out.Removed = take(len(removed))
	out.Counts.Asks = counts.AsksCount
	out.Counts.Review = counts.ReviewCount
	out.Counts.Flagged = counts.FlaggedCount
	out.Counts.Pending = counts.PendingCount
	out.Counts.Removed = counts.RemovedCount
	return out, nil
}

// inTx runs fn inside the configured transaction, or on the plain querier
// when there is none.
func (s *ModerationService) inTx(ctx context.Context, fn func(q ModerationQuerier) error) error {
	if s.tx == nil {
		return fn(s.q)
	}
	return s.tx(ctx, fn)
}

// act is the shared body of Keep and Remove: the check row lock, the status
// lookup, the decision, the audit row and the state change inside one
// transaction, then the re-read, in that order. Amended 2026-11-27 (owner,
// quick 261127-kn7): message and screen are the moderator's cleaned and
// screened message (nil for none), written by the same statement as the audit
// row, and a Keep with a message that would tell the author nothing writes
// own_looked_at, so the author learns a moderator looked.
func (s *ModerationService) act(ctx context.Context, id, moderatorID int64, action string, reason RemovalReason, message, screen *string) (ModerationRow, error) {
	err := s.inTx(ctx, func(q ModerationQuerier) error {
		if err := q.LockModerationCheck(ctx, id); err != nil {
			return err
		}
		// Quick 261117-vvb: the report row is locked second, the order the
		// worker takes, so the state read here is the state the change below
		// moves from, and a flag that would hide the report waits for this
		// transaction. Most shown reports have no check row, so without this
		// lock nothing would be held for them.
		before, err := q.LockReportModeration(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrReportNotFound
			}
			return err
		}
		status, err := q.ModerationStatusForReport(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrReportNotFound
			}
			return err
		}
		// Quick 261124-v8n: a decision recorded since this moderator's screen
		// was drawn (another moderator's Keep, say, before this Remove) means
		// the item is already handled: nothing changes and the author is not
		// told twice.
		if err := checkSeenAction(ctx, func() (int64, error) { return q.LatestModerationActionID(ctx, id) }); err != nil {
			return err
		}
		switch action {
		case ModerationActionKeep:
			if !status.InReview && !status.InFlagged && !status.InPending {
				return ErrAlreadyHandled
			}
		case ModerationActionRemove:
			if ModerationState(status.ModerationState) == ModerationRemoved {
				return ErrAlreadyHandled
			}
		}

		var reasonArg *string
		if action == ModerationActionRemove {
			r := string(reason)
			reasonArg = &r
		}
		if err := q.InsertModerationAction(ctx, sqlcgen.InsertModerationActionParams{
			ReportID: id, ModeratorAccountID: moderatorID, Action: action, Reason: reasonArg,
			Message: message, MessageScreen: screen,
		}); err != nil {
			return err
		}
		if action == ModerationActionKeep {
			if err := q.KeepReport(ctx, id); err != nil {
				return err
			}
		} else if err := q.RemoveReport(ctx, sqlcgen.RemoveReportParams{ReportID: id, RemovedReason: string(reason)}); err != nil {
			return err
		}
		kind := ownUpdateForAction(action, before)
		if kind == "" && action == ModerationActionKeep && message != nil {
			kind = UpdateOwnLookedAt
		}
		if kind != "" {
			if _, err := q.InsertOwnReportUpdate(ctx, sqlcgen.InsertOwnReportUpdateParams{
				ReportID: id, Kind: string(kind),
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return ModerationRow{}, err
	}

	row, err := s.q.ReportForModeration(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ModerationRow{}, ErrReportNotFound
		}
		return ModerationRow{}, err
	}
	built, err := s.buildRows(ctx, []moderationRecord{recordFromDetail(row)})
	if err != nil {
		return ModerationRow{}, err
	}
	return built[0], nil
}

// ownUpdateForAction is the bell row the author gets for a Keep or Remove that
// is about to commit, from the report's locked state before it (quick
// 261117-vvb): Keep of a held report (pending and not serious) is own_shown,
// Keep of a report hidden for review is own_kept, and Remove of any report is
// own_removed. Keep of a shown report, including a pending serious one that was
// already showing, tells the author nothing. act returns ErrAlreadyHandled
// before this for a removed report, so a Remove is never told twice.
func ownUpdateForAction(action string, before sqlcgen.LockReportModerationRow) UpdateKind {
	meta := ReportMeta{
		Severity:   Severity(before.Severity),
		Category:   Category(before.Category),
		Moderation: ModerationState(before.ModerationState),
	}
	if action == ModerationActionRemove {
		if meta.Moderation == ModerationRemoved {
			return ""
		}
		return UpdateOwnRemoved
	}
	switch {
	case meta.Moderation == ModerationReview:
		return UpdateOwnKept
	case meta.Moderation == ModerationPending && meta.Withheld():
		return UpdateOwnShown
	}
	return ""
}

// Keep clears the automatic flag, dismisses the open people flags and releases
// a pending report into the normal rules. See the steps on ModerationService.
func (s *ModerationService) Keep(ctx context.Context, id, moderatorID int64) (ModerationRow, error) {
	return s.KeepWithMessage(ctx, id, moderatorID, "")
}

// KeepWithMessage is Keep with the moderator's optional message (quick
// 261127-kn7). The message is cleaned and screened before the transaction:
// ErrModMessageTooLong, ErrModMessageCharacters or ModMessageRejectedError
// change nothing. "" is no message and is Keep exactly.
func (s *ModerationService) KeepWithMessage(ctx context.Context, id, moderatorID int64, message string) (ModerationRow, error) {
	msg, screen, err := screenModeratorMessage(ctx, s.screener, message)
	if err != nil {
		return ModerationRow{}, err
	}
	return s.act(ctx, id, moderatorID, ModerationActionKeep, "", msg, screen)
}

// Remove withholds any report from every feed, map, vote and history view. See
// the steps on ModerationService. Quick 261118-rz6: it needs one of the five
// RemovalReasons, stored on the report and on the audit row; any other reason
// returns ErrRemovalReasonMissing before anything is read or written.
func (s *ModerationService) Remove(ctx context.Context, id, moderatorID int64, reason RemovalReason) (ModerationRow, error) {
	return s.RemoveWithMessage(ctx, id, moderatorID, reason, "")
}

// RemoveWithMessage is Remove with the moderator's optional message (quick
// 261127-kn7). The reason is checked first, then the message is cleaned and
// screened, then the decision runs, so a stale decision still answers 409
// after a good message.
func (s *ModerationService) RemoveWithMessage(ctx context.Context, id, moderatorID int64, reason RemovalReason, message string) (ModerationRow, error) {
	if !reason.ModeratorValid() {
		return ModerationRow{}, ErrRemovalReasonMissing
	}
	msg, screen, err := screenModeratorMessage(ctx, s.screener, message)
	if err != nil {
		return ModerationRow{}, err
	}
	return s.act(ctx, id, moderatorID, ModerationActionRemove, reason, msg, screen)
}

// Restore shows a removed report again (quick 261118-rz6, owner 2026-11-18),
// from the Review asks list or the Removed list. In one transaction, after the
// same two row locks as Keep and Remove (the check row, then the report row):
//  1. A report that is not removed returns ErrAlreadyHandled and writes
//     nothing, so a repeated or stale Restore answers 409.
//  2. RestoreReport moves it to clear, clears the reason and time of the
//     removal, dismisses open flags and stamps review_kept_at, so flags never
//     hide it again and it never sends a phone alert again. The time it lasts
//     is not changed: an expired report comes back into Past only.
//  3. An open ask for review, if any, is closed as restored.
//  4. The audit row (action restore) and the author's own_restored bell row,
//     which comes back unread when it was there before.
//
// Then the report is read again as the answer, like Keep and Remove.
func (s *ModerationService) Restore(ctx context.Context, id, moderatorID int64) (ModerationRow, error) {
	return s.RestoreWithMessage(ctx, id, moderatorID, "")
}

// RestoreWithMessage is Restore with the moderator's optional message (quick
// 261127-kn7), cleaned and screened before the transaction; the message rides
// the author's own_restored row.
func (s *ModerationService) RestoreWithMessage(ctx context.Context, id, moderatorID int64, message string) (ModerationRow, error) {
	msg, screen, err := screenModeratorMessage(ctx, s.screener, message)
	if err != nil {
		return ModerationRow{}, err
	}
	return s.answerRemoved(ctx, id, moderatorID, ModerationActionRestore, msg, screen)
}

// KeepRemoved answers an open ask for review with no (quick 261118-rz6). In
// one transaction after the two row locks: a report that is not removed, or
// has no open ask, returns ErrAlreadyHandled and writes nothing; otherwise the
// ask is closed as kept_removed, the audit row (action keep_removed) is
// written and the author gets own_stays_removed, which opens their box again
// so they may ask again while fewer than 3 asks are used. The report stays
// removed with its reason.
func (s *ModerationService) KeepRemoved(ctx context.Context, id, moderatorID int64) (ModerationRow, error) {
	return s.KeepRemovedWithMessage(ctx, id, moderatorID, "")
}

// KeepRemovedWithMessage is KeepRemoved with the moderator's optional message
// (quick 261127-kn7), cleaned and screened before the transaction; the message
// rides the author's own_stays_removed row and shows in their box.
func (s *ModerationService) KeepRemovedWithMessage(ctx context.Context, id, moderatorID int64, message string) (ModerationRow, error) {
	msg, screen, err := screenModeratorMessage(ctx, s.screener, message)
	if err != nil {
		return ModerationRow{}, err
	}
	return s.answerRemoved(ctx, id, moderatorID, ModerationActionKeepRemoved, msg, screen)
}

// The two answers an open ask gets, as stored on report_review_asks.
const (
	reviewAskAnswerRestored    = "restored"
	reviewAskAnswerKeptRemoved = "kept_removed"
)

// answerRemoved is the shared body of Restore and KeepRemoved. Amended
// 2026-11-27 (quick 261127-kn7): message and screen ride the audit row.
func (s *ModerationService) answerRemoved(ctx context.Context, id, moderatorID int64, action string, message, screen *string) (ModerationRow, error) {
	err := s.inTx(ctx, func(q ModerationQuerier) error {
		if err := q.LockModerationCheck(ctx, id); err != nil {
			return err
		}
		before, err := q.LockReportModeration(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrReportNotFound
			}
			return err
		}
		if ModerationState(before.ModerationState) != ModerationRemoved {
			return ErrAlreadyHandled
		}
		// Quick 261124-v8n: the same check as act (another moderator's Keep
		// removed before this Restore, say).
		if err := checkSeenAction(ctx, func() (int64, error) { return q.LatestModerationActionID(ctx, id) }); err != nil {
			return err
		}
		var kind UpdateKind
		switch action {
		case ModerationActionRestore:
			n, err := q.RestoreReport(ctx, id)
			if err != nil {
				return err
			}
			if n == 0 {
				return ErrAlreadyHandled
			}
			if _, err := q.AnswerOpenReviewAsk(ctx, sqlcgen.AnswerOpenReviewAskParams{
				ReportID: id, Answer: reviewAskAnswerRestored, ModeratorAccountID: moderatorID,
			}); err != nil {
				return err
			}
			kind = UpdateOwnRestored
		case ModerationActionKeepRemoved:
			n, err := q.AnswerOpenReviewAsk(ctx, sqlcgen.AnswerOpenReviewAskParams{
				ReportID: id, Answer: reviewAskAnswerKeptRemoved, ModeratorAccountID: moderatorID,
			})
			if err != nil {
				return err
			}
			if n == 0 {
				return ErrAlreadyHandled
			}
			kind = UpdateOwnStaysRemoved
		default:
			return fmt.Errorf("service: unknown answer %q", action)
		}
		if err := q.InsertModerationAction(ctx, sqlcgen.InsertModerationActionParams{
			ReportID: id, ModeratorAccountID: moderatorID, Action: action,
			Message: message, MessageScreen: screen,
		}); err != nil {
			return err
		}
		_, err = q.InsertOwnReportUpdate(ctx, sqlcgen.InsertOwnReportUpdateParams{ReportID: id, Kind: string(kind)})
		return err
	})
	if err != nil {
		return ModerationRow{}, err
	}
	row, err := s.q.ReportForModeration(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ModerationRow{}, ErrReportNotFound
		}
		return ModerationRow{}, err
	}
	built, err := s.buildRows(ctx, []moderationRecord{recordFromDetail(row)})
	if err != nil {
		return ModerationRow{}, err
	}
	return built[0], nil
}

// Find reads one report by id and the lists it is in, in the order review,
// flagged, pending. The list slice is never nil.
func (s *ModerationService) Find(ctx context.Context, id int64) (ModerationRow, []string, error) {
	row, err := s.q.ReportForModeration(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ModerationRow{}, nil, ErrReportNotFound
		}
		return ModerationRow{}, nil, err
	}
	status, err := s.q.ModerationStatusForReport(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ModerationRow{}, nil, ErrReportNotFound
		}
		return ModerationRow{}, nil, err
	}
	built, err := s.buildRows(ctx, []moderationRecord{recordFromDetail(row)})
	if err != nil {
		return ModerationRow{}, nil, err
	}
	lists := []string{}
	if status.InReview {
		lists = append(lists, ModListReview)
	}
	if status.InFlagged {
		lists = append(lists, ModListFlagged)
	}
	if status.InPending {
		lists = append(lists, ModListPending)
	}
	return built[0], lists, nil
}
