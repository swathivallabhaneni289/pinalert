package demo

// memcomments.go is the part of the in memory twin that the report page reads
// and writes (quick 261127-03h, owner 2026-11-27: "we should have the comment
// section also"): the vote log behind the history "What happened so far" and
// every comment query the real CommentService calls. Each method names the
// query it mirrors in internal/store/queries. The rules stay in the real
// services; this file only hands them the rows the SQL would.
//
// The one deliberate difference from the SQL is InsertCommentUpdate, which
// writes nothing: the Demo has no bell (Phase 5 plan 05-20 item 6), so no bell
// row, no phone note and no ReportChanged call can come from a Demo comment.
// TestDemoCommentParityWithSQL compares everything else and leaves that one
// out by name.

import (
	"context"
	"errors"
	"sort"
	"time"

	"pinalert/internal/service"
	sqlcgen "pinalert/internal/store/sqlc"
)

var _ service.TimelineQuerier = (*memQuerier)(nil)
var _ service.CommentQuerier = (*memQuerier)(nil)

// memComment is one stored comment. The whole insert parameter set is kept as
// given, as memReport does, so no database only type is named here; the words
// are emptied in place by a delete.
type memComment struct {
	id        int64
	p         sqlcgen.InsertCommentParams
	createdAt time.Time
	deletedAt *time.Time
}

// memLike is one row of comment_likes: one like per account per comment.
type memLike struct {
	comment, account int64
}

// errCommentFlagsAreNotInTheDemo answers InsertCommentFlag. No Demo route
// reaches it: a comment's Flag has no route and is hidden in the Demo.
var errCommentFlagsAreNotInTheDemo = errors.New("demo: comment flags are not part of the Demo")

// TimelineVoteLog mirrors votes.sql TimelineVoteLog: every vote of one report,
// oldest first by id, at most RowCap rows. The account and the cell stay inside
// the service, as they do for the SQL.
func (m *memQuerier) TimelineVoteLog(_ context.Context, arg sqlcgen.TimelineVoteLogParams) ([]sqlcgen.TimelineVoteLogRow, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []sqlcgen.TimelineVoteLogRow{}
	for _, v := range m.votes {
		if v.reportID != arg.ReportID {
			continue
		}
		out = append(out, sqlcgen.TimelineVoteLogRow{
			ID:          v.id,
			AccountID:   v.accountID,
			Kind:        v.kind,
			Value:       v.value,
			GeohashCell: v.cell,
			CreatedAt:   v.createdAt,
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	if arg.RowCap >= 0 && int(arg.RowCap) < len(out) {
		out = out[:arg.RowCap]
	}
	return out, nil
}

// findComment returns the index of the comment with id, or -1. The caller
// holds the lock.
func (m *memQuerier) findComment(id int64) int {
	for i := range m.comments {
		if m.comments[i].id == id {
			return i
		}
	}
	return -1
}

// nameAndScreen is the author's username and username screen as the accounts
// row holds them: the name and "clear" for an account with a username, both
// nil for one without. The caller holds the lock.
func (m *memQuerier) nameAndScreen(accountID int64) (*string, *string) {
	name, ok := m.names[accountID]
	if !ok {
		return nil, nil
	}
	screen := "clear"
	return &name, &screen
}

// commentShown is the one visibility rule of CommentsForReport for a viewer: a
// comment is shown when it is not deleted and it is clear, or it is pending
// and the viewer wrote it. The Demo has no blocks. ReportExtrasForReports'
// count is the viewer 0 case of the same rule without the pending branch, which
// commentCountLocked writes out on its own.
func commentShown(c memComment, viewer int64) bool {
	if c.deletedAt != nil {
		return false
	}
	switch c.p.ModerationState {
	case "clear":
		return true
	case "pending":
		return c.p.AccountID == viewer
	}
	return false
}

// commentCountLocked is comment_count and viewer_commented of
// ReportExtrasForReports: the report's comments that are clear and not
// deleted, and whether the viewer has one of them. The caller holds the lock.
func (m *memQuerier) commentCountLocked(reportID, viewer int64) (int32, bool) {
	var n int32
	commented := false
	for _, c := range m.comments {
		if c.p.ReportID != reportID || c.deletedAt != nil || c.p.ModerationState != "clear" {
			continue
		}
		n++
		if c.p.AccountID == viewer {
			commented = true
		}
	}
	return n, commented
}

// likesOf is the like count of a comment and whether account gave one. The
// caller holds the lock.
func (m *memQuerier) likesOf(commentID, account int64) (int32, bool) {
	var n int32
	for k := range m.likes {
		if k.comment == commentID {
			n++
		}
	}
	_, liked := m.likes[memLike{commentID, account}]
	return n, liked
}

// InsertComment mirrors comments.sql InsertComment: one row with the next id
// and created_at stamped from the world clock (the column default is the
// database clock). The foreign keys are kept: a comment on a report that does
// not exist, or whose parent or answered comment does not exist, is an error.
// A world holding MaxCommentsPerWorld comments refuses with ErrWorldFull and
// stores nothing.
func (m *memQuerier) InsertComment(_ context.Context, arg sqlcgen.InsertCommentParams) (sqlcgen.InsertCommentRow, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.find(arg.ReportID); !ok {
		return sqlcgen.InsertCommentRow{}, errors.New("demo: comment on a report that does not exist")
	}
	if arg.ParentID != nil && m.findComment(*arg.ParentID) < 0 {
		return sqlcgen.InsertCommentRow{}, errors.New("demo: reply under a comment that does not exist")
	}
	if arg.ReplyToID != nil && m.findComment(*arg.ReplyToID) < 0 {
		return sqlcgen.InsertCommentRow{}, errors.New("demo: reply to a comment that does not exist")
	}
	if len(m.comments) >= MaxCommentsPerWorld {
		return sqlcgen.InsertCommentRow{}, ErrWorldFull
	}
	m.lastComment++
	c := memComment{id: m.lastComment, p: arg, createdAt: stamp(m.now())}
	m.comments = append(m.comments, c)
	return sqlcgen.InsertCommentRow{ID: c.id, CreatedAt: c.createdAt}, nil
}

// CommentTarget mirrors comments.sql CommentTarget: one comment with its
// report, author, thread position, deleted flag and state, plus the author's
// username and screen. The Demo has no deleted accounts. No row when there is
// no such comment.
func (m *memQuerier) CommentTarget(_ context.Context, commentID int64) (sqlcgen.CommentTargetRow, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := m.findComment(commentID)
	if i < 0 {
		return sqlcgen.CommentTargetRow{}, errNoRows
	}
	c := m.comments[i]
	name, screen := m.nameAndScreen(c.p.AccountID)
	return sqlcgen.CommentTargetRow{
		ID:                   c.id,
		ReportID:             c.p.ReportID,
		AccountID:            c.p.AccountID,
		ParentID:             c.p.ParentID,
		ReplyToID:            c.p.ReplyToID,
		Deleted:              c.deletedAt != nil,
		ModerationState:      c.p.ModerationState,
		AuthorUsername:       name,
		AuthorUsernameScreen: screen,
		AuthorDeleted:        false,
	}, nil
}

// CommentsForReport mirrors comments.sql CommentsForReport, the one place that
// decides what a viewer sees of a report's comments, CTE by CTE:
//
//   - shown is commentShown;
//   - roots have no parent, an id above AfterID, and are shown, or are deleted
//     or removed with at least one shown reply (a placeholder), in id order, at
//     most RootCap;
//   - replies are shown, of a listed root, with an id above ReplyAfter, at most
//     ReplyCap per root in id order.
//
// Each row carries the account and the words only when shown; gone, held, the
// author name and kind, the answered author, the reporter tag, the likes and
// the uncapped count of shown replies follow the column notes of the SQL. The
// order is by thread: each root, then its replies by id. No report, no rows
// (the JOIN on reports).
func (m *memQuerier) CommentsForReport(_ context.Context, arg sqlcgen.CommentsForReportParams) ([]sqlcgen.CommentsForReportRow, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rep, ok := m.find(arg.ReportID)
	if !ok {
		return []sqlcgen.CommentsForReportRow{}, nil
	}
	viewer := arg.ViewerAccountID

	var visible []memComment
	for _, c := range m.comments {
		if c.p.ReportID == arg.ReportID {
			visible = append(visible, c)
		}
	}
	sort.SliceStable(visible, func(i, j int) bool { return visible[i].id < visible[j].id })

	shownReplies := func(rootID int64) int32 {
		var n int32
		for _, r := range visible {
			if r.p.ParentID != nil && *r.p.ParentID == rootID && commentShown(r, viewer) {
				n++
			}
		}
		return n
	}

	var roots []memComment
	for _, c := range visible {
		if arg.RootCap >= 0 && len(roots) >= int(arg.RootCap) {
			break
		}
		if c.p.ParentID != nil || c.id <= arg.AfterID {
			continue
		}
		placeholder := (c.deletedAt != nil || c.p.ModerationState == "removed") && shownReplies(c.id) > 0
		if commentShown(c, viewer) || placeholder {
			roots = append(roots, c)
		}
	}

	var listed []memComment
	for _, root := range roots {
		listed = append(listed, root)
		taken := 0
		for _, r := range visible {
			if r.p.ParentID == nil || *r.p.ParentID != root.id || !commentShown(r, viewer) || r.id <= arg.ReplyAfter {
				continue
			}
			if arg.ReplyCap >= 0 && taken >= int(arg.ReplyCap) {
				break
			}
			listed = append(listed, r)
			taken++
		}
	}

	reporter := m.reporterOf(rep)
	out := make([]sqlcgen.CommentsForReportRow, 0, len(listed))
	for _, c := range listed {
		shown := commentShown(c, viewer)
		row := sqlcgen.CommentsForReportRow{
			ID:        c.id,
			ParentID:  c.p.ParentID,
			ReplyToID: c.p.ReplyToID,
			CreatedAt: c.createdAt,
		}
		if c.p.ParentID == nil {
			row.ShownReplies = shownReplies(c.id)
		}
		if !shown {
			switch {
			case c.deletedAt != nil:
				row.Gone = "deleted"
			case c.p.ModerationState == "removed":
				row.Gone = "removed"
			default:
				row.Gone = "hidden"
			}
			out = append(out, row)
			continue
		}
		row.AccountID = c.p.AccountID
		row.Body = c.p.Body
		row.Held = c.p.ModerationState == "pending"
		if name, ok := m.names[c.p.AccountID]; ok {
			row.AuthorUsername = &name
			row.AuthorKind = "user"
		} else {
			row.AuthorKind = "new_member"
		}
		if c.p.ParentID != nil && c.p.ReplyToID != nil {
			if j := m.findComment(*c.p.ReplyToID); j >= 0 {
				answered := m.comments[j]
				if answered.deletedAt == nil && answered.p.ModerationState == "clear" {
					if name, ok := m.names[answered.p.AccountID]; ok {
						row.ReplyToAuthor = &name
					}
				}
			}
		}
		row.IsReporter = reporter != nil && *reporter == c.p.AccountID
		row.Likes, row.ViewerLiked = m.likesOf(c.id, viewer)
		out = append(out, row)
	}
	return out, nil
}

// MarkCommentDeleted mirrors comments.sql MarkCommentDeleted: the author's own
// comment that is not deleted yet loses its words and gets deleted_at from the
// passed instant; one row. Anything else changes nothing; zero rows.
func (m *memQuerier) MarkCommentDeleted(_ context.Context, arg sqlcgen.MarkCommentDeletedParams) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := m.findComment(arg.CommentID)
	if i < 0 || m.comments[i].p.AccountID != arg.AccountID || m.comments[i].deletedAt != nil {
		return 0, nil
	}
	at := stamp(arg.Now.Time)
	m.comments[i].p.Body = ""
	m.comments[i].deletedAt = &at
	return 1, nil
}

// LikeComment mirrors comments.sql LikeComment: one like per account per
// comment, so a second call changes nothing (zero rows). The foreign key is
// kept: a like on a comment that does not exist is an error.
func (m *memQuerier) LikeComment(_ context.Context, arg sqlcgen.LikeCommentParams) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.findComment(arg.CommentID) < 0 {
		return 0, errors.New("demo: like on a comment that does not exist")
	}
	k := memLike{arg.CommentID, arg.AccountID}
	if _, ok := m.likes[k]; ok {
		return 0, nil
	}
	m.likes[k] = struct{}{}
	return 1, nil
}

// UnlikeComment mirrors comments.sql UnlikeComment: the like goes, one row, or
// zero rows when there was none.
func (m *memQuerier) UnlikeComment(_ context.Context, arg sqlcgen.UnlikeCommentParams) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := memLike{arg.CommentID, arg.AccountID}
	if _, ok := m.likes[k]; !ok {
		return 0, nil
	}
	delete(m.likes, k)
	return 1, nil
}

// CommentLikeState mirrors comments.sql CommentLikeState: every like of the
// comment, and whether the account gave one.
func (m *memQuerier) CommentLikeState(_ context.Context, arg sqlcgen.CommentLikeStateParams) (sqlcgen.CommentLikeStateRow, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n, liked := m.likesOf(arg.CommentID, arg.AccountID)
	return sqlcgen.CommentLikeStateRow{Likes: n, ViewerLiked: liked}, nil
}

// InsertCommentFlag stands in for comments.sql InsertCommentFlag and refuses:
// the Demo has no comment flags and no route reaches this.
func (m *memQuerier) InsertCommentFlag(_ context.Context, _ sqlcgen.InsertCommentFlagParams) (int64, error) {
	return 0, errCommentFlagsAreNotInTheDemo
}

// CommentForNotify mirrors comments.sql CommentForNotify: the comment's
// report, author, thread position, state and deleted flag, the author of the
// answered comment (nil for a top level comment) and the report's reporter
// account (the sessions LEFT JOIN). No row when there is no such comment.
func (m *memQuerier) CommentForNotify(_ context.Context, commentID int64) (sqlcgen.CommentForNotifyRow, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := m.findComment(commentID)
	if i < 0 {
		return sqlcgen.CommentForNotifyRow{}, errNoRows
	}
	c := m.comments[i]
	rep, ok := m.find(c.p.ReportID)
	if !ok {
		return sqlcgen.CommentForNotifyRow{}, errNoRows
	}
	row := sqlcgen.CommentForNotifyRow{
		ID:                c.id,
		ReportID:          c.p.ReportID,
		AccountID:         c.p.AccountID,
		ParentID:          c.p.ParentID,
		ReplyToID:         c.p.ReplyToID,
		ModerationState:   c.p.ModerationState,
		Deleted:           c.deletedAt != nil,
		ReporterAccountID: m.reporterOf(rep),
	}
	if c.p.ReplyToID != nil {
		if j := m.findComment(*c.p.ReplyToID); j >= 0 {
			author := m.comments[j].p.AccountID
			row.ReplyToAuthorID = &author
		}
	}
	return row, nil
}

// InsertCommentUpdate stands in for comments.sql InsertCommentUpdate and
// writes nothing, answering zero rows: the Demo has no bell (05-20 item 6), so
// a Demo comment or reply makes no bell row, no phone note and, because the
// service pokes its notifier only for a row written, no ReportChanged call.
// This is the one deliberate difference from the SQL.
func (m *memQuerier) InsertCommentUpdate(_ context.Context, _ sqlcgen.InsertCommentUpdateParams) (int64, error) {
	return 0, nil
}

// commentTotal is the number of stored comments, deleted ones included.
func (m *memQuerier) commentTotal() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.comments)
}
