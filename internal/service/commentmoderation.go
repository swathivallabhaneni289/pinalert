// commentmoderation.go is the moderator side of comments (Phase 8 plan 13,
// D-12, D-14): the list of comments that need a human decision, and Keep and
// Remove with their audit rows. It is a sibling of moderation.go, not a part of
// it, because the report side is keyed and locked by report while a comment
// carries its own check columns.

package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"

	sqlcgen "pinalert/internal/store/sqlc"
)

// The reason words of the moderator list, one per way a comment gets there. A
// comment can carry several.
const (
	// CommentReasonFlagged marks a comment that people flagged.
	CommentReasonFlagged = "Flagged by people"
	// CommentReasonNearLine marks a comment the text check called near the line.
	CommentReasonNearLine = "Near the line"
	// CommentReasonCheckPending marks a held comment whose check did not finish.
	CommentReasonCheckPending = "Check not finished"
)

// The two server messages of the comment moderation API. They stay inside the
// closed character set the server copy test checks.
const (
	// ModCommentAlreadyHandledMessage answers a Keep on a comment that is in no
	// list any more.
	ModCommentAlreadyHandledMessage = "This comment was already handled. Refresh the lists."
	// ModCommentNotFoundMessage answers an id that is not a live comment.
	ModCommentNotFoundMessage = "No comment found with that id. Check the id and try again."
)

// CommentModerationQueueLimit bounds the moderator list of comments.
const CommentModerationQueueLimit = 200

// CommentModerationQuerier is the slice of the generated queries the comment
// moderation service uses, declared here in the consumer.
type CommentModerationQuerier interface {
	CommentModerationQueue(ctx context.Context, rowLimit int32) ([]sqlcgen.CommentModerationQueueRow, error)
	LockCommentForModeration(ctx context.Context, commentID int64) (sqlcgen.LockCommentForModerationRow, error)
	KeepComment(ctx context.Context, commentID int64) (int64, error)
	// Amended 2026-11-27 (owner, quick 261127-qub): RemoveComment stores the
	// moderator's reason with the removal.
	RemoveComment(ctx context.Context, arg sqlcgen.RemoveCommentParams) (int64, error)
	DismissCommentFlags(ctx context.Context, commentID int64) (int64, error)
	InsertCommentModerationAction(ctx context.Context, arg sqlcgen.InsertCommentModerationActionParams) error
	// Quick 261124-v8n: the newest decision id of each listed comment, and of
	// one comment after its row lock (WithSeenModerationAction).
	LatestCommentModerationActionIDs(ctx context.Context, commentIds []int64) ([]sqlcgen.LatestCommentModerationActionIDsRow, error)
	LatestCommentModerationActionID(ctx context.Context, commentID int64) (int64, error)
	// Quick 261127-kn7: the writer's own bell row, written only when the
	// decision carries a message.
	InsertOwnCommentUpdate(ctx context.Context, arg sqlcgen.InsertOwnCommentUpdateParams) (int64, error)
	// Quick 261126-w3y: who wrote and who flagged each listed comment, for the
	// moderator list only.
	CommentModerationNames(ctx context.Context, commentIds []int64) ([]sqlcgen.CommentModerationNamesRow, error)
	// Owner 2026-12-08: the comments of the Removed part, with their names,
	// the flags the Remove closed and the uncapped total.
	RemovedCommentQueue(ctx context.Context) ([]sqlcgen.RemovedCommentQueueRow, error)
	// Owner 2026-12-08 ("yes" to a Restore of a removed comment): shows a
	// removed comment again.
	RestoreComment(ctx context.Context, commentID int64) (int64, error)
}

var _ CommentModerationQuerier = (*sqlcgen.Queries)(nil)

// CommentModerationTxFunc runs fn inside one database transaction with a
// querier bound to it, commits when fn returns nil and rolls back otherwise.
type CommentModerationTxFunc func(ctx context.Context, fn func(q CommentModerationQuerier) error) error

// PgxCommentModerationTx builds the production CommentModerationTxFunc over a
// pool.
func PgxCommentModerationTx(db TxBeginner) CommentModerationTxFunc {
	return func(ctx context.Context, fn func(q CommentModerationQuerier) error) error {
		return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
			return fn(sqlcgen.New(tx))
		})
	}
}

// CommentModerationItem is one comment as the moderator list shows it. It holds
// no author, flagger, email or account (T-08-65): a moderator reads the words
// and the report they sit on, nothing about who wrote them. Amended
// 2026-11-26 (owner, quick 261126-w3y): PostedBy and FlaggedBy name who wrote
// it and who flagged it under the public name rule, for moderators only; still
// no email, account or real name.
type CommentModerationItem struct {
	ID       int64
	ReportID int64
	// ThreadID is the id of the thread root a reply sits under, 0 for a top
	// level comment (quick 261130-vb9, owner 2026-11-30: "but these
	// complaints doesnt let me see the main report"), so the moderator's
	// link can open the reply's thread.
	ThreadID int64
	// Category is the category slug of the comment's report.
	Category string
	// Words is the comment text as stored.
	Words string
	At    time.Time
	// Reasons are the CommentReason words that put the comment in the list, in
	// the order flagged, near the line, check not finished. Never nil.
	Reasons []string
	// FlagReasons are the dialog labels of the distinct reasons people gave,
	// in the dialog's order. Never nil, empty when nobody flagged.
	FlagReasons []string
	// FlagNotes are the open flags with a note, newest first, at most 20, each
	// with its reasons and their labels. Never nil. It names nobody (quick
	// 261130-lqw, owner 2026-11-30: "they should answer what it is").
	FlagNotes []ModerationFlagNote
	// Held is true for a comment whose check has not finished.
	Held bool
	// NeedsReview is true for a comment the check called near the line.
	NeedsReview bool
	// Flags is the number of open flags.
	Flags int
	// LastActionID is the id of the newest moderator decision on the comment,
	// 0 when it has none (quick 261124-v8n). The screen sends it back with the
	// next Keep or Remove.
	LastActionID int64
	// PostedBy is the shown name of the comment's writer (moderatorShownName)
	// and FlaggedBy the shown names of the newest 20 open flags, newest first,
	// never nil; the count is Flags (quick 261126-w3y).
	PostedBy  string
	FlaggedBy []string
	// Scores and Model are the stored check result of a comment the check
	// called near the line (not held, NeedsReview), as a report row carries
	// them; nil and empty otherwise. The scores are categories, never comment
	// text. FlagCounts is each reason of the open flags with how many chose
	// it, in the FlagReasons order, never nil (quick 261202-mci, owner
	// 2026-12-02: "i really cant tell what the complaint is and why is it
	// reported").
	Scores     map[string]float64
	Model      string
	FlagCounts []ModerationFlagCount
}

// CommentModerationService is the moderator side of comments (D-12, D-14).
//
// Steps of Queue: read the list once (CommentModerationQueue, bounded by
// CommentModerationQueueLimit) and name the reasons of each row.
//
// Steps of Keep and Remove, all inside one transaction (the tx func):
//  1. LockCommentForModeration takes the comment row lock and reads its state.
//     No row or a deleted comment is ErrCommentGone; a removed one is
//     ErrAlreadyHandled (amended 2026-11-24, quick 261124-v8n), and so is any
//     comment decided since the screen saw it (WithSeenModerationAction). Keep of a
//     comment that is clear, not marked and not flagged has nothing to keep and
//     is ErrAlreadyHandled, so a double tap writes one audit row.
//  2. The change: KeepComment clears the review mark and releases a held
//     comment, RemoveComment withdraws the comment.
//  3. DismissCommentFlags closes the open flags.
//  4. InsertCommentModerationAction writes the audit row. A failure anywhere
//     rolls every write of the act back.
//
// After the commit, Keep of a comment that was held tells its recipient once
// through the notifier (the bell row of D-16; a second call is a no-op). A
// failure of that is logged with the comment id only and does not undo the Keep.
//
// Without a tx func (tests only) the same steps run on the plain querier.
//
// Amended 2026-11-27 (owner, quick 261127-kn7: "yes do both", and a message on
// every decision): Keep and Remove each have a WithMessage form. The writer is
// told only through a message: step 4 also writes the message, and then
// InsertOwnCommentUpdate gives the writer own_comment_kept or
// own_comment_removed in the same transaction. Without a message the writer is
// told nothing, as before (CommentRemoveTellsWriterWithoutMessage). Amended
// 2026-11-27 (owner, quick 261127-qub): a Remove now always tells the writer,
// with its reason; only a Keep needs a message for that.
//
// Amended 2026-11-27 (owner, quick 261127-qub: "when i remove it should give
// me a text box for the moderator to explain why or like maybe multiple choice
// of why i removed that"): Remove needs one of the five RemovalReasons, checked
// before anything else, and step 2 stores it on the comment (removed_reason)
// and step 4 on the audit row. A Keep carries no reason.
//
// Amended 2026-12-08 (owner, asked whether a mistaken comment Remove should
// be undone: "yes"): Restore shows a removed comment again, with its own
// steps (see Restore), and always tells the writer through
// own_comment_restored.
type CommentModerationService struct {
	q        CommentModerationQuerier
	tx       CommentModerationTxFunc
	notifier CommentVisibleNotifier
	// screener checks the moderator's optional message (quick 261127-kn7,
	// WithCommentModerationScreener). Nil passes everything.
	screener TextScreener
}

// NewCommentModerationService builds the service. tx may be nil (tests only) and
// n may be nil when nobody needs telling.
func NewCommentModerationService(q CommentModerationQuerier, tx CommentModerationTxFunc, n CommentVisibleNotifier, opts ...CommentModerationOption) *CommentModerationService {
	s := &CommentModerationService{q: q, tx: tx, notifier: n}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// commentModerationReasons names why a row is in the list.
func commentModerationReasons(r sqlcgen.CommentModerationQueueRow) []string {
	out := make([]string, 0, 3)
	if r.OpenFlags > 0 {
		out = append(out, CommentReasonFlagged)
	}
	if r.NeedsReview {
		out = append(out, CommentReasonNearLine)
	}
	if r.Pending {
		out = append(out, CommentReasonCheckPending)
	}
	return out
}

// commentFlagLabels turns the stored flag reasons into dialog labels, in the
// FlagReasons order. A reason the dialog does not know is skipped.
func commentFlagLabels(stored []string) []string {
	have := make(map[string]struct{}, len(stored))
	for _, s := range stored {
		have[s] = struct{}{}
	}
	out := make([]string, 0, len(stored))
	for _, fr := range FlagReasons {
		if _, ok := have[string(fr)]; ok {
			out = append(out, FlagReasonLabel(fr))
		}
	}
	return out
}

// Queue returns the comments that need a decision, newest first. The slice is
// never nil.
func (s *CommentModerationService) Queue(ctx context.Context) ([]CommentModerationItem, error) {
	rows, err := s.q.CommentModerationQueue(ctx, CommentModerationQueueLimit)
	if err != nil {
		return nil, err
	}
	out := make([]CommentModerationItem, 0, len(rows))
	// Quick 261124-v8n: one batched read of the newest decision id of every
	// row, none when the list is empty.
	latest := map[int64]int64{}
	// Quick 261126-w3y: one batched read of who wrote and who flagged, none
	// when the list is empty either.
	names := map[int64]sqlcgen.CommentModerationNamesRow{}
	if len(rows) > 0 {
		ids := make([]int64, 0, len(rows))
		for _, r := range rows {
			ids = append(ids, r.ID)
		}
		got, err := s.q.LatestCommentModerationActionIDs(ctx, ids)
		if err != nil {
			return nil, err
		}
		for _, g := range got {
			latest[g.CommentID] = g.ID
		}
		nameRows, err := s.q.CommentModerationNames(ctx, ids)
		if err != nil {
			return nil, err
		}
		for _, n := range nameRows {
			names[n.CommentID] = n
		}
	}
	for _, r := range rows {
		postedBy := ""
		flaggedBy := []string{}
		if n, ok := names[r.ID]; ok {
			postedBy = moderatorShownName(n.PosterUsername, n.PosterDeleted)
			got, err := decodeFlaggerNames(n.Flaggers)
			if err != nil {
				return nil, fmt.Errorf("service: decoding flaggers of comment %d: %w", r.ID, err)
			}
			flaggedBy = got
		}
		// Quick 261130-lqw: the notes people wrote, read like a report's.
		notes, err := decodeFlagNotes(r.FlagNotes)
		if err != nil {
			return nil, fmt.Errorf("service: decoding flag notes of comment %d: %w", r.ID, err)
		}
		var threadID int64
		if r.ParentID != nil {
			threadID = *r.ParentID
		}
		// Quick 261202-mci: what the check found and the count per reason.
		scores, model, err := commentCheckResult(r)
		if err != nil {
			return nil, fmt.Errorf("service: decoding check scores of comment %d: %w", r.ID, err)
		}
		counts, err := decodeFlagCounts(r.FlagCounts)
		if err != nil {
			return nil, fmt.Errorf("service: decoding flag counts of comment %d: %w", r.ID, err)
		}
		out = append(out, CommentModerationItem{
			ThreadID:    threadID,
			ID:          r.ID,
			ReportID:    r.ReportID,
			Category:    r.Category,
			Words:       r.Body,
			At:          r.CreatedAt,
			Reasons:     commentModerationReasons(r),
			FlagReasons: commentFlagLabels(r.FlagReasons),
			FlagNotes:   notes,
			Held:        r.Pending,
			NeedsReview: r.NeedsReview,
			Flags:       int(r.OpenFlags),

			LastActionID: latest[r.ID],
			PostedBy:     postedBy,
			FlaggedBy:    flaggedBy,
			Scores:       scores,
			Model:        model,
			FlagCounts:   counts,
		})
	}
	return out, nil
}

// RemovedCommentItem is one comment of the Removed part (owner 2026-12-08, on
// the moderator screen: "i think removed comments should also be placed in the
// removed section in the moderator and it should have a dropdown for comments
// and reports"), drawn as a Flagged comments item with the removal added. The
// flags are the ones the Remove closed, since a Remove leaves none open. It
// holds no account id, email or session; PostedBy, FlaggedBy and DecidedBy are
// shown names for moderators only.
type RemovedCommentItem struct {
	ID       int64
	ReportID int64
	// ThreadID is the thread root of a reply, 0 for a top level comment.
	ThreadID int64
	// Category is the category slug of the comment's report.
	Category string
	// Words is the comment text as stored, and At when it was written.
	Words string
	At    time.Time
	// PostedBy is the shown name of the writer (moderatorShownName).
	PostedBy string
	// Flags is the number of flags the Remove closed; FlaggedBy the shown
	// names of the newest 20 of them, newest first; FlagCounts each of their
	// reasons with how many chose it, in the FlagReasons order; FlagNotes
	// the ones with a note, newest first, at most 20. None is ever nil.
	Flags      int
	FlaggedBy  []string
	FlagCounts []ModerationFlagCount
	FlagNotes  []ModerationFlagNote
	// RemovedReason is the reason the moderator picked, "" for a Remove made
	// before migration 00030. RemovedAt is when the Remove was made.
	RemovedReason RemovalReason
	RemovedAt     time.Time
	// DecidedBy is the removing moderator's name, "" for a deleted moderator
	// account, as a report row's DecidedBy.
	DecidedBy string
	// LastActionID is the id of that Remove, the newest decision on the
	// comment, sent back as seen_action by Restore (owner 2026-12-08).
	LastActionID int64
}

// RemovedComments is the answer of Removed: the listed comments, newest
// removal first, at most 100, and Total, how many there are before that cap.
type RemovedComments struct {
	Items []RemovedCommentItem
	Total int64
}

// Removed returns the comments a moderator removed in the last 30 days,
// newest removal first, at most 100, with the uncapped total
// (RemovedCommentQueue, one read). Items is never nil.
func (s *CommentModerationService) Removed(ctx context.Context) (RemovedComments, error) {
	out := RemovedComments{Items: []RemovedCommentItem{}}
	rows, err := s.q.RemovedCommentQueue(ctx)
	if err != nil {
		return out, err
	}
	for _, r := range rows {
		out.Total = r.Total
		flaggedBy, err := decodeFlaggerNames(r.Flaggers)
		if err != nil {
			return out, fmt.Errorf("service: decoding flaggers of removed comment %d: %w", r.ID, err)
		}
		notes, err := decodeFlagNotes(r.FlagNotes)
		if err != nil {
			return out, fmt.Errorf("service: decoding flag notes of removed comment %d: %w", r.ID, err)
		}
		counts, err := decodeFlagCounts(r.FlagCounts)
		if err != nil {
			return out, fmt.Errorf("service: decoding flag counts of removed comment %d: %w", r.ID, err)
		}
		var threadID int64
		if r.ParentID != nil {
			threadID = *r.ParentID
		}
		out.Items = append(out.Items, RemovedCommentItem{
			ID:            r.ID,
			ReportID:      r.ReportID,
			ThreadID:      threadID,
			Category:      r.Category,
			Words:         r.Body,
			At:            r.CreatedAt,
			PostedBy:      moderatorShownName(r.PosterUsername, r.PosterDeleted),
			Flags:         int(r.FlagTotal),
			FlaggedBy:     flaggedBy,
			FlagCounts:    counts,
			FlagNotes:     notes,
			RemovedReason: RemovalReason(derefString(r.RemovedReason)),
			RemovedAt:     r.RemovedAt,
			DecidedBy:     derefString(r.DecidedBy),
			LastActionID:  r.LastActionID,
		})
	}
	return out, nil
}

// commentCheckResult is the check result a moderator sees for one listed
// comment (quick 261202-mci): the stored scores and model of a comment the
// check called near the line and has settled, the rule of a report row (done
// and needs review). A held comment, or one the check passed, sends none.
func commentCheckResult(r sqlcgen.CommentModerationQueueRow) (map[string]float64, string, error) {
	if r.Pending || !r.NeedsReview {
		return nil, "", nil
	}
	var scores map[string]float64
	if len(r.Scores) > 0 {
		if err := json.Unmarshal(r.Scores, &scores); err != nil {
			return nil, "", err
		}
	}
	return scores, derefString(r.Model), nil
}

// decodeFlagCounts reads a flag_counts column, a JSON object of reason to
// open flag count, into the reasons chosen at least once, in the FlagReasons
// order with their dialog labels. A reason the dialog does not know is
// skipped. The slice is never nil (quick 261202-mci).
func decodeFlagCounts(raw []byte) ([]ModerationFlagCount, error) {
	out := []ModerationFlagCount{}
	var counts map[string]int64
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &counts); err != nil {
			return nil, err
		}
	}
	for _, reason := range FlagReasons {
		if n := counts[string(reason)]; n >= 1 {
			out = append(out, ModerationFlagCount{Reason: reason, Label: FlagReasonLabel(reason), Count: n})
		}
	}
	return out, nil
}

// inTx runs fn inside the configured transaction, or on the plain querier when
// there is none.
func (s *CommentModerationService) inTx(ctx context.Context, fn func(q CommentModerationQuerier) error) error {
	if s.tx == nil {
		return fn(s.q)
	}
	return s.tx(ctx, fn)
}

// CommentRemoveTellsWriterWithoutMessage decides whether a comment Remove with
// no message still gives the writer an own_comment_removed bell row (quick
// 261127-kn7). Amended 2026-11-27 (owner, quick 261127-qub, "yes" to telling
// the writer): it is true, so every comment Remove tells the writer, with the
// reason the moderator picked (UpdateItem.Why) and any message; a Keep still
// tells the writer only with a message. The Policy says so.
const CommentRemoveTellsWriterWithoutMessage = true

// ownCommentUpdateFor is the writer's own bell row for a comment decision, ""
// for none: own_comment_kept for a Keep with a message, own_comment_removed
// for a Remove with a message (or, when
// CommentRemoveTellsWriterWithoutMessage is true, for any Remove), and
// own_comment_restored for every Restore (owner 2026-12-08), as a Remove.
func ownCommentUpdateFor(action string, hasMessage bool) UpdateKind {
	switch {
	case action == ModerationActionKeep && hasMessage:
		return UpdateOwnCommentKept
	case action == ModerationActionRemove && (hasMessage || CommentRemoveTellsWriterWithoutMessage):
		return UpdateOwnCommentRemoved
	case action == ModerationActionRestore:
		return UpdateOwnCommentRestored
	}
	return ""
}

// act is the shared body of Keep and Remove. It reports whether the comment was
// held when the act ran. Amended 2026-11-27 (owner, quick 261127-kn7): message
// and screen are the moderator's cleaned and screened message (nil for none),
// written by the same statement as the audit row; only with a message does the
// writer get their own bell row, in the same transaction (ownCommentUpdateFor).
// Amended 2026-11-27 (owner, quick 261127-qub): reason is the moderator's
// reason of a Remove, stored on the comment and on the audit row; a Keep
// passes "" and its audit row carries none. A Remove now always gives the
// writer their own bell row; a Keep only with a message.
func (s *CommentModerationService) act(ctx context.Context, moderatorID, commentID int64, action string, reason RemovalReason, message, screen *string) (wasHeld bool, err error) {
	err = s.inTx(ctx, func(q CommentModerationQuerier) error {
		wasHeld = false
		st, err := q.LockCommentForModeration(ctx, commentID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrCommentGone
			}
			return err
		}
		if st.Deleted {
			return ErrCommentGone
		}
		// Quick 261124-v8n (more than one moderator): a comment another
		// moderator already removed is already handled, a 409 and not a not
		// found, and so is any comment decided since this moderator's screen
		// was drawn. Nothing changes and the author is not told twice.
		if st.ModerationState == "removed" {
			return ErrAlreadyHandled
		}
		if err := checkSeenAction(ctx, func() (int64, error) { return q.LatestCommentModerationActionID(ctx, commentID) }); err != nil {
			return err
		}
		if action == ModerationActionKeep && st.ModerationState == "clear" && !st.NeedsReview && st.OpenFlags == 0 {
			return ErrAlreadyHandled
		}
		wasHeld = st.ModerationState == "pending"

		var changed int64
		if action == ModerationActionKeep {
			changed, err = q.KeepComment(ctx, commentID)
		} else {
			changed, err = q.RemoveComment(ctx, sqlcgen.RemoveCommentParams{
				RemovedReason: string(reason), CommentID: commentID,
			})
		}
		if err != nil {
			return err
		}
		if changed == 0 {
			return ErrCommentGone
		}
		if _, err := q.DismissCommentFlags(ctx, commentID); err != nil {
			return err
		}
		var auditReason *string
		if action == ModerationActionRemove {
			r := string(reason)
			auditReason = &r
		}
		if err := q.InsertCommentModerationAction(ctx, sqlcgen.InsertCommentModerationActionParams{
			CommentID: commentID, ModeratorAccountID: moderatorID, Action: action,
			Reason: auditReason, Message: message, MessageScreen: screen,
		}); err != nil {
			return err
		}
		if kind := ownCommentUpdateFor(action, message != nil); kind != "" {
			if _, err := q.InsertOwnCommentUpdate(ctx, sqlcgen.InsertOwnCommentUpdateParams{
				Kind: string(kind), CommentID: commentID,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	return wasHeld, nil
}

// Keep clears the review mark of a comment, dismisses its open flags and
// releases a held comment into the normal rules. See the steps on
// CommentModerationService. ErrCommentGone is an unknown, deleted or removed
// comment; ErrAlreadyHandled is a comment that needs no decision.
func (s *CommentModerationService) Keep(ctx context.Context, moderatorID, commentID int64) error {
	return s.KeepWithMessage(ctx, moderatorID, commentID, "")
}

// KeepWithMessage is Keep with the moderator's optional message (quick
// 261127-kn7), cleaned and screened before the transaction. With a message the
// writer gets own_comment_kept. "" is Keep exactly.
func (s *CommentModerationService) KeepWithMessage(ctx context.Context, moderatorID, commentID int64, message string) error {
	msg, screen, err := screenModeratorMessage(ctx, s.screener, message)
	if err != nil {
		return err
	}
	wasHeld, err := s.act(ctx, moderatorID, commentID, ModerationActionKeep, "", msg, screen)
	if err != nil {
		return err
	}
	if wasHeld && s.notifier != nil {
		if err := s.notifier.NotifyCommentVisible(ctx, commentID); err != nil {
			log.Printf("service: CommentModerationService.Keep: notifying for comment %d: %v", commentID, err)
		}
	}
	return nil
}

// Remove withdraws a comment for everyone and dismisses its open flags. See the
// steps on CommentModerationService. ErrCommentGone is an unknown, deleted or
// already removed comment.
//
// Amended 2026-11-27 (owner, quick 261127-qub: "multiple choice of why i
// removed that"): reason must be one of the five RemovalReasons, as for a
// report Remove, stored on the comment and on the audit row; any other reason
// returns ErrRemovalReasonMissing before anything is read or written.
func (s *CommentModerationService) Remove(ctx context.Context, moderatorID, commentID int64, reason RemovalReason) error {
	return s.RemoveWithMessage(ctx, moderatorID, commentID, reason, "")
}

// RemoveWithMessage is Remove with the moderator's optional message (quick
// 261127-kn7), cleaned and screened before the transaction. With a message the
// writer gets own_comment_removed. "" is Remove exactly. Amended 2026-11-27
// (owner, quick 261127-qub): the reason is checked first, before the message
// is screened, as the report RemoveWithMessage does.
func (s *CommentModerationService) RemoveWithMessage(ctx context.Context, moderatorID, commentID int64, reason RemovalReason, message string) error {
	if !reason.ModeratorValid() {
		return ErrRemovalReasonMissing
	}
	msg, screen, err := screenModeratorMessage(ctx, s.screener, message)
	if err != nil {
		return err
	}
	_, err = s.act(ctx, moderatorID, commentID, ModerationActionRemove, reason, msg, screen)
	return err
}

// Restore shows a removed comment again (owner 2026-12-08, asked whether a
// mistaken comment Remove should be undone from the moderator's Removed part:
// "yes"), as a report Restore does. In one transaction, after the comment's
// row lock and the seen_action check of Keep and Remove: RestoreComment moves
// the comment to clear and clears its reason; its open flags are dismissed as
// a Keep dismisses them, so it does not come straight back to Flagged
// comments; one restore audit row is written with no reason; and the writer
// always gets own_comment_restored. An unknown id is ErrCommentGone. A comment
// that is not removed, that its writer deleted, or whose report is removed is
// ErrAlreadyHandled, and nothing is written.
func (s *CommentModerationService) Restore(ctx context.Context, moderatorID, commentID int64) error {
	return s.RestoreWithMessage(ctx, moderatorID, commentID, "")
}

// RestoreWithMessage is Restore with the moderator's optional message,
// cleaned and screened before the transaction, as KeepWithMessage. The
// message rides the audit row and shows on the writer's bell row.
func (s *CommentModerationService) RestoreWithMessage(ctx context.Context, moderatorID, commentID int64, message string) error {
	msg, screen, err := screenModeratorMessage(ctx, s.screener, message)
	if err != nil {
		return err
	}
	return s.inTx(ctx, func(q CommentModerationQuerier) error {
		st, err := q.LockCommentForModeration(ctx, commentID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrCommentGone
			}
			return err
		}
		if st.Deleted || st.ModerationState != "removed" {
			return ErrAlreadyHandled
		}
		if err := checkSeenAction(ctx, func() (int64, error) { return q.LatestCommentModerationActionID(ctx, commentID) }); err != nil {
			return err
		}
		n, err := q.RestoreComment(ctx, commentID)
		if err != nil {
			return err
		}
		if n == 0 {
			// The report the comment is on is removed.
			return ErrAlreadyHandled
		}
		if _, err := q.DismissCommentFlags(ctx, commentID); err != nil {
			return err
		}
		if err := q.InsertCommentModerationAction(ctx, sqlcgen.InsertCommentModerationActionParams{
			CommentID: commentID, ModeratorAccountID: moderatorID, Action: ModerationActionRestore,
			Message: msg, MessageScreen: screen,
		}); err != nil {
			return err
		}
		_, err = q.InsertOwnCommentUpdate(ctx, sqlcgen.InsertOwnCommentUpdateParams{
			Kind: string(ownCommentUpdateFor(ModerationActionRestore, msg != nil)), CommentID: commentID,
		})
		return err
	})
}
