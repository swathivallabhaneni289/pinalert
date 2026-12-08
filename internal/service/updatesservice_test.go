// updatesservice_test.go proves UpdatesService (plan 03.2-03) with a fake
// querier and no database: Refresh turns the resolver's current answer into at
// most one stored update per report per hour, silently on first sight and on
// the reader's own action, and List writes every word at read time.

package service

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	sqlcgen "pinalert/internal/store/sqlc"
)

// fakeUpdatesCall is one recorded querier call: its name, whether it carried an
// account id and which, and its params.
type fakeUpdatesCall struct {
	Name    string
	HasAcct bool
	Acct    int64
	Params  any
}

// fakeUpdatesQuerier records every call in order and returns canned rows. It
// also implements the alert methods of plan 13 with zero values.
type fakeUpdatesQuerier struct {
	calls []fakeUpdatesCall

	followed  []sqlcgen.FollowedOpenReportsRow
	cursors   []sqlcgen.UpdateCursorsForReportsRow
	votes     []sqlcgen.CurrentVotesForReportsRow
	reporters []sqlcgen.ReporterAccountsForReportsRow
	updates   []sqlcgen.UpdatesForAccountRow
	reports   []sqlcgen.ReportsForUpdatesRow

	unread, total int64
	markedRows    int64

	advanceErr  error
	fadingErr   error
	followedErr error

	// Quick 261127-kn7: the moderator decisions the two message reads answer.
	modMessages        []sqlcgen.ModeratorMessagesForReportsRow
	commentModMessages []sqlcgen.CommentModeratorMessagesForAccountRow

	// Quick 261207-niy: the people BellRowPeople answers.
	people []sqlcgen.BellRowPeopleRow
	// Owner, 2026-12-08: the comments BellRowComments answers.
	rowComments []sqlcgen.BellRowCommentsRow
	// Quick 261207-sz9: the reports BellReportsToCheck answers, and its error.
	toCheck    []int64
	toCheckErr error
}

func (f *fakeUpdatesQuerier) rec(name string, acct int64, hasAcct bool, params any) {
	f.calls = append(f.calls, fakeUpdatesCall{Name: name, HasAcct: hasAcct, Acct: acct, Params: params})
}

// named returns the recorded calls with this name, in order.
func (f *fakeUpdatesQuerier) named(name string) []fakeUpdatesCall {
	var out []fakeUpdatesCall
	for _, c := range f.calls {
		if c.Name == name {
			out = append(out, c)
		}
	}
	return out
}

// names returns every recorded call name in order.
func (f *fakeUpdatesQuerier) names() []string {
	out := make([]string, 0, len(f.calls))
	for _, c := range f.calls {
		out = append(out, c.Name)
	}
	return out
}

func (f *fakeUpdatesQuerier) FollowedOpenReports(_ context.Context, a sqlcgen.FollowedOpenReportsParams) ([]sqlcgen.FollowedOpenReportsRow, error) {
	f.rec("FollowedOpenReports", a.AccountID, true, a)
	return f.followed, f.followedErr
}

func (f *fakeUpdatesQuerier) UpdateCursorsForReports(_ context.Context, a sqlcgen.UpdateCursorsForReportsParams) ([]sqlcgen.UpdateCursorsForReportsRow, error) {
	f.rec("UpdateCursorsForReports", a.AccountID, true, a)
	return f.cursors, nil
}

func (f *fakeUpdatesQuerier) InsertBaselineCursor(_ context.Context, a sqlcgen.InsertBaselineCursorParams) error {
	f.rec("InsertBaselineCursor", a.AccountID, true, a)
	return nil
}

func (f *fakeUpdatesQuerier) AdoptCursorState(_ context.Context, a sqlcgen.AdoptCursorStateParams) (int64, error) {
	f.rec("AdoptCursorState", a.AccountID, true, a)
	return 1, nil
}

func (f *fakeUpdatesQuerier) AdvanceCursorAndInsertUpdate(_ context.Context, a sqlcgen.AdvanceCursorAndInsertUpdateParams) (int64, error) {
	f.rec("AdvanceCursorAndInsertUpdate", a.AccountID, true, a)
	if f.advanceErr != nil {
		return 0, f.advanceErr
	}
	return 1, nil
}

func (f *fakeUpdatesQuerier) MarkFadingAndInsertUpdate(_ context.Context, a sqlcgen.MarkFadingAndInsertUpdateParams) (int64, error) {
	f.rec("MarkFadingAndInsertUpdate", a.AccountID, true, a)
	if f.fadingErr != nil {
		return 0, f.fadingErr
	}
	return 1, nil
}

func (f *fakeUpdatesQuerier) PruneUpdates(_ context.Context, a sqlcgen.PruneUpdatesParams) error {
	f.rec("PruneUpdates", a.AccountID, true, a)
	return nil
}

func (f *fakeUpdatesQuerier) PruneCursors(_ context.Context, a sqlcgen.PruneCursorsParams) error {
	f.rec("PruneCursors", a.AccountID, true, a)
	return nil
}

func (f *fakeUpdatesQuerier) UpdatesForAccount(_ context.Context, a sqlcgen.UpdatesForAccountParams) ([]sqlcgen.UpdatesForAccountRow, error) {
	f.rec("UpdatesForAccount", a.AccountID, true, a)
	return f.updates, nil
}

func (f *fakeUpdatesQuerier) CountUpdatesForAccount(_ context.Context, a sqlcgen.CountUpdatesForAccountParams) (int64, error) {
	f.rec("CountUpdatesForAccount", a.AccountID, true, a)
	return f.total, nil
}

func (f *fakeUpdatesQuerier) UnreadUpdateCount(_ context.Context, a sqlcgen.UnreadUpdateCountParams) (int64, error) {
	f.rec("UnreadUpdateCount", a.AccountID, true, a)
	return f.unread, nil
}

func (f *fakeUpdatesQuerier) MarkUpdatesRead(_ context.Context, a sqlcgen.MarkUpdatesReadParams) (int64, error) {
	f.rec("MarkUpdatesRead", a.AccountID, true, a)
	return f.markedRows, nil
}

// DismissUpdate records the call (quick 261207-mbh). Every embedding fake
// inherits it.
func (f *fakeUpdatesQuerier) DismissUpdate(_ context.Context, a sqlcgen.DismissUpdateParams) (int64, error) {
	f.rec("DismissUpdate", a.AccountID, true, a)
	return f.markedRows, nil
}

// ClearUpdates records the call (quick 261207-mbh).
func (f *fakeUpdatesQuerier) ClearUpdates(_ context.Context, a sqlcgen.ClearUpdatesParams) (int64, error) {
	f.rec("ClearUpdates", a.AccountID, true, a)
	return f.markedRows, nil
}

func (f *fakeUpdatesQuerier) ReportsForUpdates(_ context.Context, ids []int64) ([]sqlcgen.ReportsForUpdatesRow, error) {
	f.rec("ReportsForUpdates", 0, false, ids)
	return f.reports, nil
}

func (f *fakeUpdatesQuerier) CurrentVotesForReports(_ context.Context, ids []int64) ([]sqlcgen.CurrentVotesForReportsRow, error) {
	f.rec("CurrentVotesForReports", 0, false, ids)
	return f.votes, nil
}

func (f *fakeUpdatesQuerier) ReporterAccountsForReports(_ context.Context, ids []int64) ([]sqlcgen.ReporterAccountsForReportsRow, error) {
	f.rec("ReporterAccountsForReports", 0, false, ids)
	return f.reporters, nil
}

// BellReportsToCheck records the call (quick 261207-sz9). A nil toCheck means
// the first round reads nothing.
func (f *fakeUpdatesQuerier) BellReportsToCheck(_ context.Context, a sqlcgen.BellReportsToCheckParams) ([]int64, error) {
	f.rec("BellReportsToCheck", a.AccountID, true, a)
	return f.toCheck, f.toCheckErr
}

func (f *fakeUpdatesQuerier) GetAccountHomeCell(_ context.Context, id int64) (*string, error) {
	f.rec("GetAccountHomeCell", id, true, nil)
	return nil, nil
}

func (f *fakeUpdatesQuerier) GetAlertSettings(_ context.Context, id int64) (sqlcgen.GetAlertSettingsRow, error) {
	f.rec("GetAlertSettings", id, true, nil)
	return sqlcgen.GetAlertSettingsRow{}, nil
}

func (f *fakeUpdatesQuerier) AlertsFromReporterInWindow(_ context.Context, a sqlcgen.AlertsFromReporterInWindowParams) (int64, error) {
	f.rec("AlertsFromReporterInWindow", a.RecipientID, true, a)
	return 0, nil
}

func (f *fakeUpdatesQuerier) InsertReliableAlert(_ context.Context, a sqlcgen.InsertReliableAlertParams) (int64, error) {
	f.rec("InsertReliableAlert", a.AccountID, true, a)
	return 0, nil
}

// Amended 2026-10-29 by Phase 9 plan 18 (D-12): the fake gained MutedPeopleIDs.
// It answers an empty set and records nothing, so no existing call order
// assertion changes; a test that needs a muted set uses mutedFake.
func (f *fakeUpdatesQuerier) MutedPeopleIDs(_ context.Context, _ int64) ([]int64, error) {
	return nil, nil
}

// Amended 2026-11-03 by quick 261103-jal (follow up F1): the fake gained
// BlockedEitherWayIDs. It answers an empty set and records nothing.
func (f *fakeUpdatesQuerier) BlockedEitherWayIDs(_ context.Context, _ int64) ([]int64, error) {
	return nil, nil
}

// Amended 2026-10-29 by Phase 9 plan 22 (D-09): the fake gained the five reads of
// the follow note. Each answers nothing and records nothing, so no existing call
// order assertion changes; the tests of the follow note use followFake
// (updatesfollow_test.go), which overrides them.
func (f *fakeUpdatesQuerier) NotifyFollowsFor(_ context.Context, _ sqlcgen.NotifyFollowsForParams) ([]sqlcgen.NotifyFollowsForRow, error) {
	return nil, nil
}

func (f *fakeUpdatesQuerier) FolloweeStanding(_ context.Context, _ sqlcgen.FolloweeStandingParams) ([]sqlcgen.FolloweeStandingRow, error) {
	return nil, nil
}

func (f *fakeUpdatesQuerier) InsertFollowedPostedAlert(_ context.Context, _ sqlcgen.InsertFollowedPostedAlertParams) (int64, error) {
	return 0, pgx.ErrNoRows
}

func (f *fakeUpdatesQuerier) PublicProfilePathsForViewer(_ context.Context, _ sqlcgen.PublicProfilePathsForViewerParams) ([]sqlcgen.PublicProfilePathsForViewerRow, error) {
	return nil, nil
}

func (f *fakeUpdatesQuerier) ActiveFollowsAmong(_ context.Context, _ sqlcgen.ActiveFollowsAmongParams) ([]int64, error) {
	return nil, nil
}

// ModeratorMessagesForReports answers the decisions of the given reports
// (quick 261127-kn7) and records the call.
func (f *fakeUpdatesQuerier) ModeratorMessagesForReports(_ context.Context, ids []int64) ([]sqlcgen.ModeratorMessagesForReportsRow, error) {
	f.rec("ModeratorMessagesForReports", 0, false, ids)
	var out []sqlcgen.ModeratorMessagesForReportsRow
	for _, m := range f.modMessages {
		for _, id := range ids {
			if m.ReportID == id {
				out = append(out, m)
			}
		}
	}
	return out, nil
}

// CommentModeratorMessagesForAccount answers the decisions on the reader's
// comments (quick 261127-kn7) and records the call.
func (f *fakeUpdatesQuerier) CommentModeratorMessagesForAccount(_ context.Context, a sqlcgen.CommentModeratorMessagesForAccountParams) ([]sqlcgen.CommentModeratorMessagesForAccountRow, error) {
	f.rec("CommentModeratorMessagesForAccount", a.AccountID, true, a)
	var out []sqlcgen.CommentModeratorMessagesForAccountRow
	for _, m := range f.commentModMessages {
		for _, id := range a.ReportIds {
			if m.ReportID == id {
				out = append(out, m)
			}
		}
	}
	return out, nil
}

// newTestUpdatesService builds a service over q with the clock pinned.
func newTestUpdatesService(q UpdatesQuerier) *UpdatesService {
	return NewUpdatesService(q, nil, WithUpdatesClock(func() time.Time { return updatesNow }))
}

func pgTS(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

// followedRow builds one followed report row.
func followedRow(id int64, sev Severity, cat Category, expires time.Time, mod ModerationState, muted bool) sqlcgen.FollowedOpenReportsRow {
	return sqlcgen.FollowedOpenReportsRow{
		ID: id, Severity: string(sev), Category: string(cat),
		CreatedAt: updatesNow.Add(-3 * time.Hour), ExpiresAt: expires,
		ModerationState: string(mod), Muted: muted,
	}
}

// confirmVote is one content confirm vote by another account from a cell.
func confirmVote(reportID, account int64, cell string, at time.Time) sqlcgen.CurrentVotesForReportsRow {
	return sqlcgen.CurrentVotesForReportsRow{
		ReportID: reportID, AccountID: account, Kind: string(VoteKindContent),
		Value: string(VoteConfirm), GeohashCell: cell, CreatedAt: at,
	}
}

func cursorRow(reportID int64, state Visibility, lastUpdate *time.Time, adopted time.Time, fadingFor *time.Time) sqlcgen.UpdateCursorsForReportsRow {
	row := sqlcgen.UpdateCursorsForReportsRow{ReportID: reportID, LastState: string(state), AdoptedAt: adopted}
	if lastUpdate != nil {
		row.LastUpdateAt = pgTS(*lastUpdate)
	}
	if fadingFor != nil {
		row.FadingFor = pgTS(*fadingFor)
	}
	return row
}

func TestRefreshBaselinesSilently(t *testing.T) {
	f := &fakeUpdatesQuerier{
		followed: []sqlcgen.FollowedOpenReportsRow{
			followedRow(1, SeverityLow, CategoryFlood, updatesNow.Add(5*time.Hour), ModerationClear, false),
		},
	}
	if err := newTestUpdatesService(f).Refresh(context.Background(), 7); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	base := f.named("InsertBaselineCursor")
	if len(base) != 1 {
		t.Fatalf("InsertBaselineCursor calls = %d, want 1 (calls %v)", len(base), f.names())
	}
	p := base[0].Params.(sqlcgen.InsertBaselineCursorParams)
	if p.AccountID != 7 || p.ReportID != 1 || p.State != string(VisibilityProvisional) || !p.Now.Equal(updatesNow) {
		t.Errorf("baseline params = %+v", p)
	}
	for _, n := range []string{"AdvanceCursorAndInsertUpdate", "MarkFadingAndInsertUpdate", "AdoptCursorState"} {
		if got := f.named(n); len(got) != 0 {
			t.Errorf("%s was called %d times on a first look", n, len(got))
		}
	}
}

func TestRefreshAnnouncesStateChange(t *testing.T) {
	adopted := updatesNow.Add(-5 * time.Hour)
	f := &fakeUpdatesQuerier{
		followed: []sqlcgen.FollowedOpenReportsRow{
			followedRow(1, SeverityLow, CategoryFlood, updatesNow.Add(5*time.Hour), ModerationClear, false),
		},
		cursors: []sqlcgen.UpdateCursorsForReportsRow{cursorRow(1, VisibilityProvisional, nil, adopted, nil)},
		votes: []sqlcgen.CurrentVotesForReportsRow{
			confirmVote(1, 20, "cell-a", updatesNow.Add(-30*time.Minute)),
			confirmVote(1, 21, "cell-b", updatesNow.Add(-20*time.Minute)),
		},
		reporters: []sqlcgen.ReporterAccountsForReportsRow{{ReportID: 1}},
	}
	if err := newTestUpdatesService(f).Refresh(context.Background(), 7); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	adv := f.named("AdvanceCursorAndInsertUpdate")
	if len(adv) != 1 {
		t.Fatalf("AdvanceCursorAndInsertUpdate calls = %d, want 1 (calls %v)", len(adv), f.names())
	}
	p := adv[0].Params.(sqlcgen.AdvanceCursorAndInsertUpdateParams)
	if p.AccountID != 7 || p.ReportID != 1 {
		t.Errorf("ids = %d/%d", p.AccountID, p.ReportID)
	}
	if p.OldState != string(VisibilityProvisional) || p.NewState != string(VisibilityLive) || p.Kind != string(UpdateReachedLive) {
		t.Errorf("states = %q -> %q kind %q", p.OldState, p.NewState, p.Kind)
	}
	if !p.Now.Equal(updatesNow) || !p.GapEdge.Equal(updatesNow.Add(-time.Hour)) || !p.HourEdge.Equal(updatesNow.Add(-time.Hour)) {
		t.Errorf("times = now %v gap %v hour %v", p.Now, p.GapEdge, p.HourEdge)
	}
	if !p.BucketStart.Equal(HourBucket(updatesNow)) || p.Ceiling != UpdatesHourlyCeiling {
		t.Errorf("bucket %v ceiling %d", p.BucketStart, p.Ceiling)
	}
}

func TestRefreshOwnActionAdopts(t *testing.T) {
	adopted := updatesNow.Add(-5 * time.Hour)
	f := &fakeUpdatesQuerier{
		// Critical reports resolve Live with no votes.
		followed: []sqlcgen.FollowedOpenReportsRow{
			followedRow(2, SeverityCritical, CategoryFlood, updatesNow.Add(5*time.Hour), ModerationClear, false),
		},
		cursors: []sqlcgen.UpdateCursorsForReportsRow{cursorRow(2, VisibilityProvisional, nil, adopted, nil)},
		votes: []sqlcgen.CurrentVotesForReportsRow{
			confirmVote(2, 7, "cell-own", updatesNow.Add(-time.Minute)),
		},
	}
	if err := newTestUpdatesService(f).Refresh(context.Background(), 7); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	ad := f.named("AdoptCursorState")
	if len(ad) != 1 {
		t.Fatalf("AdoptCursorState calls = %d, want 1 (calls %v)", len(ad), f.names())
	}
	p := ad[0].Params.(sqlcgen.AdoptCursorStateParams)
	if p.OldState != string(VisibilityProvisional) || p.NewState != string(VisibilityLive) || p.AccountID != 7 || p.ReportID != 2 {
		t.Errorf("adopt params = %+v", p)
	}
	if len(f.named("AdvanceCursorAndInsertUpdate")) != 0 {
		t.Error("the reader's own action produced an update")
	}
}

func TestRefreshSkipsMutedAndWithheld(t *testing.T) {
	adopted := updatesNow.Add(-5 * time.Hour)
	exp := updatesNow.Add(5 * time.Hour)
	f := &fakeUpdatesQuerier{
		followed: []sqlcgen.FollowedOpenReportsRow{
			followedRow(1, SeverityCritical, CategoryFlood, exp, ModerationClear, true),   // muted
			followedRow(2, SeverityLow, CategoryFlood, exp, ModerationRemoved, false),     // removed
			followedRow(3, SeverityLow, CategoryFlood, exp, ModerationPending, false),     // held
			followedRow(4, SeverityCritical, CategoryFlood, exp, ModerationRemoved, true), // both
		},
		cursors: []sqlcgen.UpdateCursorsForReportsRow{
			cursorRow(1, VisibilityProvisional, nil, adopted, nil),
			cursorRow(2, VisibilityProvisional, nil, adopted, nil),
			cursorRow(3, VisibilityLive, nil, adopted, nil),
		},
	}
	if err := newTestUpdatesService(f).Refresh(context.Background(), 7); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	for _, n := range []string{"InsertBaselineCursor", "AdoptCursorState", "AdvanceCursorAndInsertUpdate", "MarkFadingAndInsertUpdate"} {
		if got := f.named(n); len(got) != 0 {
			t.Errorf("%s was called %d times for muted or withheld reports", n, len(got))
		}
	}
}

func TestRefreshFading(t *testing.T) {
	expires := updatesNow.Add(40 * time.Minute)
	last := updatesNow.Add(-2 * time.Hour)
	f := &fakeUpdatesQuerier{
		followed: []sqlcgen.FollowedOpenReportsRow{
			followedRow(5, SeverityCritical, CategoryFlood, expires, ModerationClear, false),
		},
		cursors: []sqlcgen.UpdateCursorsForReportsRow{cursorRow(5, VisibilityLive, &last, updatesNow.Add(-6*time.Hour), nil)},
	}
	if err := newTestUpdatesService(f).Refresh(context.Background(), 7); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	fd := f.named("MarkFadingAndInsertUpdate")
	if len(fd) != 1 {
		t.Fatalf("MarkFadingAndInsertUpdate calls = %d, want 1 (calls %v)", len(fd), f.names())
	}
	p := fd[0].Params.(sqlcgen.MarkFadingAndInsertUpdateParams)
	if !p.ExpiresAt.Equal(expires) || p.AccountID != 7 || p.ReportID != 5 {
		t.Errorf("fading params = %+v", p)
	}
	if !p.GapEdge.Equal(updatesNow.Add(-time.Hour)) || !p.HourEdge.Equal(updatesNow.Add(-time.Hour)) ||
		!p.BucketStart.Equal(HourBucket(updatesNow)) || p.Ceiling != UpdatesHourlyCeiling {
		t.Errorf("fading edges = %+v", p)
	}
	if len(f.named("AdvanceCursorAndInsertUpdate")) != 0 {
		t.Error("a fading change also wrote a state event")
	}
}

func TestRefreshPrunesFirst(t *testing.T) {
	f := &fakeUpdatesQuerier{}
	if err := newTestUpdatesService(f).Refresh(context.Background(), 7); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	names := f.names()
	if len(names) < 3 || names[0] != "PruneUpdates" || names[1] != "PruneCursors" || names[2] != "FollowedOpenReports" {
		t.Fatalf("call order = %v, want PruneUpdates, PruneCursors, FollowedOpenReports first", names)
	}
	edge := updatesNow.Add(-UpdatesRetention)
	pu := f.calls[0].Params.(sqlcgen.PruneUpdatesParams)
	pc := f.calls[1].Params.(sqlcgen.PruneCursorsParams)
	if !pu.Edge.Equal(edge) || !pc.Edge.Equal(edge) {
		t.Errorf("prune edges = %v and %v, want %v", pu.Edge, pc.Edge, edge)
	}
	fo := f.calls[2].Params.(sqlcgen.FollowedOpenReportsParams)
	if fo.RowCap != FollowedReportsCap || !fo.Now.Equal(updatesNow) {
		t.Errorf("followed params = %+v", fo)
	}
	// An empty followed set stops before the batched reads.
	for _, n := range []string{"CurrentVotesForReports", "ReporterAccountsForReports", "UpdateCursorsForReports"} {
		if got := f.named(n); len(got) != 0 {
			t.Errorf("%s ran for an empty followed set", n)
		}
	}
}

func TestRefreshKeyedByAccountOnly(t *testing.T) {
	adopted := updatesNow.Add(-5 * time.Hour)
	last := updatesNow.Add(-2 * time.Hour)
	exp := updatesNow.Add(40 * time.Minute)
	f := &fakeUpdatesQuerier{
		followed: []sqlcgen.FollowedOpenReportsRow{
			followedRow(1, SeverityLow, CategoryFlood, updatesNow.Add(5*time.Hour), ModerationClear, false),
			followedRow(2, SeverityCritical, CategoryFlood, exp, ModerationClear, false),
			followedRow(3, SeverityCritical, CategoryFlood, updatesNow.Add(5*time.Hour), ModerationClear, false),
		},
		cursors: []sqlcgen.UpdateCursorsForReportsRow{
			cursorRow(2, VisibilityLive, &last, adopted, nil),
			cursorRow(3, VisibilityProvisional, nil, adopted, nil),
		},
		votes: []sqlcgen.CurrentVotesForReportsRow{confirmVote(3, 4242, "cell-x", updatesNow.Add(-time.Hour))},
	}
	const account = 91
	if err := newTestUpdatesService(f).Refresh(context.Background(), account); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	seen := map[string]bool{}
	for _, c := range f.calls {
		seen[c.Name] = true
		if c.HasAcct && c.Acct != account {
			t.Errorf("%s was keyed by account %d, want %d", c.Name, c.Acct, account)
		}
	}
	for _, n := range []string{"PruneUpdates", "InsertBaselineCursor", "MarkFadingAndInsertUpdate", "AdvanceCursorAndInsertUpdate"} {
		if !seen[n] {
			t.Errorf("scenario never reached %s, so the check proves less than it should", n)
		}
	}
}

func TestRefreshNoRowsIsNotAnError(t *testing.T) {
	adopted := updatesNow.Add(-5 * time.Hour)
	last := updatesNow.Add(-2 * time.Hour)
	f := &fakeUpdatesQuerier{
		followed: []sqlcgen.FollowedOpenReportsRow{
			followedRow(1, SeverityCritical, CategoryFlood, updatesNow.Add(5*time.Hour), ModerationClear, false),
			followedRow(2, SeverityCritical, CategoryFlood, updatesNow.Add(40*time.Minute), ModerationClear, false),
		},
		cursors: []sqlcgen.UpdateCursorsForReportsRow{
			cursorRow(1, VisibilityProvisional, nil, adopted, nil),
			cursorRow(2, VisibilityLive, &last, adopted, nil),
		},
		advanceErr: pgx.ErrNoRows,
		fadingErr:  pgx.ErrNoRows,
	}
	if err := newTestUpdatesService(f).Refresh(context.Background(), 7); err != nil {
		t.Fatalf("Refresh returned %v for a lost insert race", err)
	}

	f2 := &fakeUpdatesQuerier{
		followed:   f.followed,
		cursors:    f.cursors,
		advanceErr: errors.New("connection reset by peer"),
	}
	err := newTestUpdatesService(f2).Refresh(context.Background(), 7)
	if err == nil || !strings.Contains(err.Error(), "service: Refresh") {
		t.Fatalf("Refresh error = %v, want a wrapped service: Refresh error", err)
	}
}

func TestUpdatesServiceHasNoTimer(t *testing.T) {
	// Time events are evaluated lazily on each refresh (D-12): the service file
	// holds no ticker, timer or goroutine.
	src := mustReadFile(t, "updatesservice.go")
	for _, banned := range []string{"time.NewTicker", "time.Tick(", "time.AfterFunc", "go func"} {
		if strings.Contains(src, banned) {
			t.Errorf("updatesservice.go contains %q", banned)
		}
	}
	if strings.ContainsRune(src, rune(0x2013)) || strings.ContainsRune(src, rune(0x2014)) {
		t.Error("updatesservice.go holds a dash character")
	}
}

func mustReadFile(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(b)
}

// ---- List and MarkRead ----

func updateRow(id int64, reportID *int64, kind UpdateKind, read bool, more int32) sqlcgen.UpdatesForAccountRow {
	row := sqlcgen.UpdatesForAccountRow{
		ID: id, ReportID: reportID, Kind: string(kind),
		CreatedAt: updatesNow.Add(-time.Duration(id) * time.Minute), MoreCount: more,
	}
	if read {
		row.ReadAt = pgTS(updatesNow.Add(-time.Second))
	}
	return row
}

func i64(v int64) *int64 { return &v }

func reportRow(id int64, sev Severity, cat Category, desc string, expires time.Time, mod ModerationState) sqlcgen.ReportsForUpdatesRow {
	return sqlcgen.ReportsForUpdatesRow{
		ID: id, Severity: string(sev), Category: string(cat), Description: desc,
		CreatedAt: updatesNow.Add(-3 * time.Hour), ExpiresAt: expires, ModerationState: string(mod),
	}
}

func TestUpdatesForAccount(t *testing.T) {
	exp := updatesNow.Add(5 * time.Hour)
	f := &fakeUpdatesQuerier{
		updates: []sqlcgen.UpdatesForAccountRow{
			updateRow(30, i64(1), UpdateReachedLive, false, 0),
			updateRow(29, i64(2), UpdateReliableNearby, true, 0), // critical, nobody confirmed
			updateRow(28, i64(3), UpdateReliableNearby, true, 0), // low, confirmed by two cells
			updateRow(27, i64(4), UpdateReliableNearby, true, 0), // low, unconfirmed
			updateRow(26, nil, UpdateMore, false, 4),
		},
		unread: 99, total: 120,
		reports: []sqlcgen.ReportsForUpdatesRow{
			reportRow(1, SeverityLow, CategoryFlood, "Water over the road", exp, ModerationClear),
			reportRow(2, SeverityCritical, CategoryFire, "Smoke near the market", exp, ModerationClear),
			reportRow(3, SeverityLow, CategoryRoadBlocked, "Bridge closed", exp, ModerationClear),
			reportRow(4, SeverityLow, CategoryPowerOutage, "No power", exp, ModerationClear),
		},
		votes: []sqlcgen.CurrentVotesForReportsRow{
			confirmVote(1, 20, "c1", updatesNow.Add(-time.Hour)),
			confirmVote(1, 21, "c2", updatesNow.Add(-time.Hour)),
			confirmVote(1, 22, "c3", updatesNow.Add(-time.Hour)),
			confirmVote(3, 20, "c1", updatesNow.Add(-time.Hour)),
			confirmVote(3, 21, "c2", updatesNow.Add(-time.Hour)),
		},
		reporters: []sqlcgen.ReporterAccountsForReportsRow{{ReportID: 1}, {ReportID: 2}, {ReportID: 3}, {ReportID: 4}},
	}
	page, err := newTestUpdatesService(f).List(context.Background(), 7, 10)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if page.Unread != 99 || page.Total != 120 || len(page.Items) != 5 {
		t.Fatalf("page = unread %d total %d items %d", page.Unread, page.Total, len(page.Items))
	}

	list := f.named("UpdatesForAccount")[0].Params.(sqlcgen.UpdatesForAccountParams)
	if list.RowLimit != 10 || !list.Since.Equal(updatesNow.Add(-UpdatesRetention)) || list.AccountID != 7 {
		t.Errorf("list params = %+v", list)
	}
	un := f.named("UnreadUpdateCount")[0].Params.(sqlcgen.UnreadUpdateCountParams)
	if un.Cap != UnreadCountCap || !un.Since.Equal(updatesNow.Add(-UpdatesRetention)) {
		t.Errorf("unread params = %+v", un)
	}
	for _, n := range []string{"ReportsForUpdates", "CurrentVotesForReports", "ReporterAccountsForReports"} {
		if got := f.named(n); len(got) != 1 {
			t.Errorf("%s ran %d times, want once", n, len(got))
		}
	}

	it := page.Items[0]
	if it.ID != 30 || it.Kind != UpdateReachedLive || !it.Available || it.ReportID == nil || *it.ReportID != 1 || !it.Unread {
		t.Errorf("reached live item = %+v", it)
	}
	if it.Event != "Now confirmed" || it.Trust != "Confirmed by 3 people at different spots." {
		t.Errorf("reached live words = %q / %q", it.Event, it.Trust)
	}
	if it.Category != CategoryFlood || it.Severity != SeverityLow || it.ReportLine != "Water over the road" {
		t.Errorf("reached live facts = %q %q %q", it.Category, it.Severity, it.ReportLine)
	}

	crit := page.Items[1]
	if crit.Event != "Reported nearby by a Reliable reporter." || crit.Trust != "Not confirmed yet." || crit.Unread {
		t.Errorf("critical reliable row = %+v", crit)
	}
	confirmed := page.Items[2]
	if confirmed.Trust != "Confirmed by 2 people at different spots." {
		t.Errorf("low reliable row after two confirms trust = %q", confirmed.Trust)
	}
	unconfirmed := page.Items[3]
	if unconfirmed.Trust != "Not confirmed yet." {
		t.Errorf("low reliable row before confirms trust = %q", unconfirmed.Trust)
	}

	more := page.Items[4]
	if more.Kind != UpdateMore || more.Event != "And 4 more changes" || more.MoreCount != 4 || more.ReportID != nil {
		t.Errorf("more item = %+v", more)
	}
}

func TestReliableRowReadsLiveWordsAndAfterRemoval(t *testing.T) {
	// The words are never stored: the same low report row read before and after
	// the report is removed gives different words (owner amendment 2026-10-18).
	exp := updatesNow.Add(5 * time.Hour)
	base := func(mod ModerationState) *fakeUpdatesQuerier {
		return &fakeUpdatesQuerier{
			updates:   []sqlcgen.UpdatesForAccountRow{updateRow(1, i64(4), UpdateReliableNearby, false, 0)},
			reports:   []sqlcgen.ReportsForUpdatesRow{reportRow(4, SeverityLow, CategoryFlood, "Water rising", exp, mod)},
			reporters: []sqlcgen.ReporterAccountsForReportsRow{{ReportID: 4}},
		}
	}
	page, err := newTestUpdatesService(base(ModerationClear)).List(context.Background(), 7, 10)
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("List: %v %v", page, err)
	}
	if page.Items[0].Trust != "Not confirmed yet." {
		t.Errorf("before removal trust = %q", page.Items[0].Trust)
	}
	page, err = newTestUpdatesService(base(ModerationRemoved)).List(context.Background(), 7, 10)
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("List: %v %v", page, err)
	}
	if page.Items[0].Event != UnavailableLine || page.Items[0].Available {
		t.Errorf("after removal = %+v", page.Items[0])
	}
}

func TestListUnavailableRows(t *testing.T) {
	exp := updatesNow.Add(5 * time.Hour)
	f := &fakeUpdatesQuerier{
		updates: []sqlcgen.UpdatesForAccountRow{
			updateRow(5, i64(1), UpdateReachedLive, false, 0), // removed
			updateRow(4, i64(2), UpdateReachedLive, false, 0), // pending, not serious
			updateRow(3, i64(3), UpdateReachedLive, false, 0), // missing from ReportsForUpdates
			updateRow(2, i64(4), UpdateReachedLive, false, 0), // pending but serious: still shown
		},
		reports: []sqlcgen.ReportsForUpdatesRow{
			reportRow(1, SeverityCritical, CategoryFlood, "secret removed text", exp, ModerationRemoved),
			reportRow(2, SeverityLow, CategoryFlood, "secret held text", exp, ModerationPending),
			reportRow(4, SeverityCritical, CategoryFlood, "Serious and pending", exp, ModerationPending),
		},
		reporters: []sqlcgen.ReporterAccountsForReportsRow{{ReportID: 1}, {ReportID: 2}, {ReportID: 4}},
	}
	page, err := newTestUpdatesService(f).List(context.Background(), 7, 10)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for i := 0; i < 3; i++ {
		it := page.Items[i]
		if it.Available || it.ReportID != nil || it.Event != "This report is no longer available" {
			t.Errorf("row %d not unavailable: %+v", i, it)
		}
		if it.Category != "" || it.Severity != "" || it.Trust != "" || it.ReportLine != "" {
			t.Errorf("row %d leaks detail: %+v", i, it)
		}
	}
	if !page.Items[3].Available || page.Items[3].ReportID == nil {
		t.Errorf("serious pending report should still be available: %+v", page.Items[3])
	}
}

func TestListReportLineRule(t *testing.T) {
	exp := updatesNow.Add(5 * time.Hour)
	past := updatesNow.Add(-time.Hour)
	f := &fakeUpdatesQuerier{
		updates: []sqlcgen.UpdatesForAccountRow{
			updateRow(5, i64(1), UpdateReachedLive, false, 0), // active flood
			updateRow(4, i64(2), UpdateReachedLive, false, 0), // active rescue
			updateRow(3, i64(3), UpdateResolved, false, 0),    // expired rescue
			updateRow(2, i64(4), UpdateResolved, false, 0),    // multi line description
		},
		reports: []sqlcgen.ReportsForUpdatesRow{
			reportRow(1, SeverityLow, CategoryFlood, "Water over the road", exp, ModerationClear),
			reportRow(2, SeverityCritical, CategoryRescueNeeded, "Two people on a roof", exp, ModerationClear),
			reportRow(3, SeverityCritical, CategoryRescueNeeded, "Family at 12 Lake Road", past, ModerationClear),
			reportRow(4, SeverityLow, CategoryFlood, "First line\nSecond line", exp, ModerationClear),
		},
		reporters: []sqlcgen.ReporterAccountsForReportsRow{{ReportID: 1}, {ReportID: 2}, {ReportID: 3}, {ReportID: 4}},
	}
	page, err := newTestUpdatesService(f).List(context.Background(), 7, 10)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	want := []string{"Water over the road", "Two people on a roof", "", "First line"}
	for i, w := range want {
		if page.Items[i].ReportLine != w {
			t.Errorf("row %d ReportLine = %q, want %q", i, page.Items[i].ReportLine, w)
		}
	}
	if !page.Items[2].Available {
		t.Error("an expired report is still a real report, only its text is blurred")
	}
}

func TestListBatchesReadsAndSkipsThemForOnlyMoreRows(t *testing.T) {
	f := &fakeUpdatesQuerier{
		updates: []sqlcgen.UpdatesForAccountRow{updateRow(1, nil, UpdateMore, false, 1)},
	}
	page, err := newTestUpdatesService(f).List(context.Background(), 7, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].Event != "And 1 more change" {
		t.Errorf("items = %+v", page.Items)
	}
	for _, n := range []string{"ReportsForUpdates", "CurrentVotesForReports", "ReporterAccountsForReports"} {
		if got := f.named(n); len(got) != 0 {
			t.Errorf("%s ran for a list with only a rolled up row", n)
		}
	}
	list := f.named("UpdatesForAccount")[0].Params.(sqlcgen.UpdatesForAccountParams)
	if list.RowLimit != BellListSize {
		t.Errorf("a zero limit should default to the bell size, got %d", list.RowLimit)
	}
}

// BellRowPeople records the call and answers the canned people (quick
// 261207-niy). Every embedding fake inherits it.
func (f *fakeUpdatesQuerier) BellRowPeople(_ context.Context, a sqlcgen.BellRowPeopleParams) ([]sqlcgen.BellRowPeopleRow, error) {
	f.rec("BellRowPeople", a.AccountID, true, a)
	return f.people, nil
}

// BellRowComments records the call and answers the canned comments (owner,
// 2026-12-08). Every embedding fake inherits it.
func (f *fakeUpdatesQuerier) BellRowComments(_ context.Context, a sqlcgen.BellRowCommentsParams) ([]sqlcgen.BellRowCommentsRow, error) {
	f.rec("BellRowComments", a.AccountID, true, a)
	return f.rowComments, nil
}

// TestListAsksForCommentTargetsOnlyWithCommentRows pins the read budget of the
// comment a comment or reply row opens at (owner, 2026-12-08: "i think when we
// click the notification it shuld open the comment section"): no comment or
// reply row on the page means no BellRowComments call, a like row alone makes
// none either, one call carries just the comment and reply rows' ids, and an
// answer fills the row's comment and thread while no answer leaves both nil.
func TestListAsksForCommentTargetsOnlyWithCommentRows(t *testing.T) {
	exp := updatesNow.Add(5 * time.Hour)
	reports := []sqlcgen.ReportsForUpdatesRow{
		reportRow(1, SeverityLow, CategoryFlood, "Water over the road", exp, ModerationClear),
		reportRow(2, SeverityLow, CategoryFlood, "Bridge closed", exp, ModerationClear),
	}
	reporters := []sqlcgen.ReporterAccountsForReportsRow{{ReportID: 1}, {ReportID: 2}}

	t.Run("no comment or reply row makes no call", func(t *testing.T) {
		liked := updateRow(6, i64(2), UpdateCommentLiked, false, 0)
		liked.CommentID = i64(88)
		f := &fakeUpdatesQuerier{
			updates:   []sqlcgen.UpdatesForAccountRow{liked, updateRow(5, i64(1), UpdateReachedLive, false, 0)},
			reports:   reports,
			reporters: reporters,
			people:    []sqlcgen.BellRowPeopleRow{{UpdateID: 6, Username: "carol_c", People: 1}},
		}
		page, err := newTestUpdatesService(f).List(context.Background(), 7, 10)
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if got := f.named("BellRowComments"); len(got) != 0 {
			t.Errorf("BellRowComments ran %d times for a page with no comment or reply row", len(got))
		}
		if page.Items[0].CommentID == nil || *page.Items[0].CommentID != 88 {
			t.Errorf("the like row's comment = %v, want 88 as before", page.Items[0].CommentID)
		}
		if page.Items[1].CommentID != nil || page.Items[1].ThreadID != nil {
			t.Errorf("a reached_live row carries a comment: %+v", page.Items[1])
		}
	})

	t.Run("one call for the comment and reply rows, each filled from its own answer", func(t *testing.T) {
		f := &fakeUpdatesQuerier{
			updates: []sqlcgen.UpdatesForAccountRow{
				updateRow(8, i64(2), UpdateReachedLive, false, 0),
				updateRow(7, i64(2), UpdateReplyToYours, false, 0),
				updateRow(5, i64(1), UpdateCommentOnYours, false, 0),
			},
			reports:   reports,
			reporters: reporters,
			rowComments: []sqlcgen.BellRowCommentsRow{
				{UpdateID: 7, CommentID: 91, ThreadID: i64(80)},
				{UpdateID: 5, CommentID: 70},
			},
		}
		page, err := newTestUpdatesService(f).List(context.Background(), 7, 10)
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		calls := f.named("BellRowComments")
		if len(calls) != 1 {
			t.Fatalf("BellRowComments ran %d times, want 1", len(calls))
		}
		p := calls[0].Params.(sqlcgen.BellRowCommentsParams)
		if p.AccountID != 7 || len(p.UpdateIds) != 2 || p.UpdateIds[0] != 7 || p.UpdateIds[1] != 5 {
			t.Errorf("params = %+v, want account 7 and updates 7 and 5", p)
		}
		if got := page.Items[0]; got.CommentID != nil || got.ThreadID != nil {
			t.Errorf("the reached_live row carries a comment: %+v", got)
		}
		reply := page.Items[1]
		if reply.CommentID == nil || *reply.CommentID != 91 || reply.ThreadID == nil || *reply.ThreadID != 80 {
			t.Errorf("reply row comment %v thread %v, want 91 and 80", reply.CommentID, reply.ThreadID)
		}
		comment := page.Items[2]
		if comment.CommentID == nil || *comment.CommentID != 70 || comment.ThreadID != nil {
			t.Errorf("comment row comment %v thread %v, want 70 and none", comment.CommentID, comment.ThreadID)
		}
		if comment.ReportID == nil || *comment.ReportID != 1 || !comment.Available {
			t.Errorf("comment row report %v available %v, want report 1 and available", comment.ReportID, comment.Available)
		}
	})

	t.Run("no answer leaves the row with no comment, still opening the report", func(t *testing.T) {
		f := &fakeUpdatesQuerier{
			updates:   []sqlcgen.UpdatesForAccountRow{updateRow(5, i64(1), UpdateReplyToYours, false, 0)},
			reports:   reports,
			reporters: reporters,
		}
		page, err := newTestUpdatesService(f).List(context.Background(), 7, 10)
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		got := page.Items[0]
		if got.CommentID != nil || got.ThreadID != nil {
			t.Errorf("comment %v thread %v, want none", got.CommentID, got.ThreadID)
		}
		if got.ReportID == nil || *got.ReportID != 1 || !got.Available {
			t.Errorf("report %v available %v, want report 1 and available", got.ReportID, got.Available)
		}
	})
}

// TestListAsksForNamesOnlyWithCommentRows pins the read budget of quick
// 261207-niy: no comment or reply row on the page means no BellRowPeople call,
// one such row means one call for just that row's id, and an answer names the
// row while no answer leaves the old words.
func TestListAsksForNamesOnlyWithCommentRows(t *testing.T) {
	exp := updatesNow.Add(5 * time.Hour)
	reports := []sqlcgen.ReportsForUpdatesRow{
		reportRow(1, SeverityLow, CategoryFlood, "Water over the road", exp, ModerationClear),
		reportRow(2, SeverityLow, CategoryFlood, "Bridge closed", exp, ModerationClear),
	}
	reporters := []sqlcgen.ReporterAccountsForReportsRow{{ReportID: 1}, {ReportID: 2}}

	t.Run("no comment row makes no call", func(t *testing.T) {
		f := &fakeUpdatesQuerier{
			updates:   []sqlcgen.UpdatesForAccountRow{updateRow(5, i64(1), UpdateReachedLive, false, 0)},
			reports:   reports,
			reporters: reporters,
		}
		if _, err := newTestUpdatesService(f).List(context.Background(), 7, 10); err != nil {
			t.Fatalf("List: %v", err)
		}
		if got := f.named("BellRowPeople"); len(got) != 0 {
			t.Errorf("BellRowPeople ran %d times for a page with no comment row", len(got))
		}
	})

	t.Run("one comment row makes one call for its own id", func(t *testing.T) {
		f := &fakeUpdatesQuerier{
			updates: []sqlcgen.UpdatesForAccountRow{
				updateRow(6, i64(2), UpdateReachedLive, false, 0),
				updateRow(5, i64(1), UpdateCommentOnYours, false, 0),
			},
			reports:   reports,
			reporters: reporters,
			people:    []sqlcgen.BellRowPeopleRow{{UpdateID: 5, Username: "carol_c", People: 3}},
		}
		page, err := newTestUpdatesService(f).List(context.Background(), 7, 10)
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		calls := f.named("BellRowPeople")
		if len(calls) != 1 {
			t.Fatalf("BellRowPeople ran %d times, want 1", len(calls))
		}
		p := calls[0].Params.(sqlcgen.BellRowPeopleParams)
		if len(p.UpdateIds) != 1 || p.UpdateIds[0] != 5 || p.AccountID != 7 {
			t.Errorf("params = %+v, want account 7 and only update 5", p)
		}
		if got := page.Items[1].Event; got != "carol_c and 2 others commented on your report" {
			t.Errorf("comment row Event = %q", got)
		}
		if got := page.Items[0].Event; got != "Now confirmed" {
			t.Errorf("reached_live row Event = %q, want it unchanged", got)
		}
	})

	t.Run("no answer keeps today's words", func(t *testing.T) {
		f := &fakeUpdatesQuerier{
			updates:   []sqlcgen.UpdatesForAccountRow{updateRow(5, i64(1), UpdateReplyToYours, false, 0)},
			reports:   reports,
			reporters: reporters,
		}
		page, err := newTestUpdatesService(f).List(context.Background(), 7, 10)
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if got := page.Items[0].Event; got != "New reply to your comment" {
			t.Errorf("Event = %q, want today's words", got)
		}
	})
}

func TestMarkReadValidates(t *testing.T) {
	f := &fakeUpdatesQuerier{markedRows: 3}
	s := newTestUpdatesService(f)

	for _, bad := range []int64{0, -5} {
		_, err := s.MarkRead(context.Background(), 7, bad)
		var ve ValidationError
		if !errors.As(err, &ve) || ve.Field != "up_to" || ve.Message != UpToMessage {
			t.Errorf("MarkRead(%d) error = %v, want a ValidationError on up_to", bad, err)
		}
	}
	if len(f.calls) != 0 {
		t.Fatalf("an invalid up_to reached the store: %v", f.names())
	}

	n, err := s.MarkRead(context.Background(), 7, 42)
	if err != nil || n != 3 {
		t.Fatalf("MarkRead = %d, %v", n, err)
	}
	p := f.named("MarkUpdatesRead")[0].Params.(sqlcgen.MarkUpdatesReadParams)
	if p.AccountID != 7 || p.UpTo != 42 || !p.Now.Equal(updatesNow) {
		t.Errorf("mark params = %+v", p)
	}
	if UpToMessage != "Send the id of the newest update shown." {
		t.Errorf("UpToMessage = %q", UpToMessage)
	}
}

// TestDismissValidates (quick 261207-mbh): a bad id and a missing created_at
// are refused before the store is reached, and a good call passes the account,
// the id, the shown time and the service clock through.
func TestDismissValidates(t *testing.T) {
	f := &fakeUpdatesQuerier{markedRows: 1}
	s := newTestUpdatesService(f)
	shown := time.Date(2026, 12, 7, 9, 0, 0, 123456000, time.UTC)

	for _, bad := range []int64{0, -1} {
		_, err := s.Dismiss(context.Background(), 7, bad, shown)
		var ve ValidationError
		if !errors.As(err, &ve) || ve.Field != "id" || ve.Message != RemoveIDMessage {
			t.Errorf("Dismiss(id %d) error = %v, want a ValidationError on id", bad, err)
		}
	}
	_, err := s.Dismiss(context.Background(), 7, 5, time.Time{})
	var ve ValidationError
	if !errors.As(err, &ve) || ve.Field != "created_at" || ve.Message != ShownAtMessage {
		t.Errorf("Dismiss(zero time) error = %v, want a ValidationError on created_at", err)
	}
	if len(f.calls) != 0 {
		t.Fatalf("an invalid call reached the store: %v", f.names())
	}

	n, err := s.Dismiss(context.Background(), 7, 5, shown)
	if err != nil || n != 1 {
		t.Fatalf("Dismiss = %d, %v", n, err)
	}
	p := f.named("DismissUpdate")[0].Params.(sqlcgen.DismissUpdateParams)
	if p.AccountID != 7 || p.ID != 5 || !p.ShownAt.Equal(shown) || !p.Now.Equal(updatesNow) {
		t.Errorf("dismiss params = %+v", p)
	}
}

// TestClearValidates (quick 261207-mbh): a bad up_to and a missing created_at
// are refused before the store is reached, and a good call passes the account,
// both bounds and the service clock through.
func TestClearValidates(t *testing.T) {
	f := &fakeUpdatesQuerier{markedRows: 4}
	s := newTestUpdatesService(f)
	shown := time.Date(2026, 12, 7, 9, 0, 0, 123456000, time.UTC)

	for _, bad := range []int64{0, -3} {
		_, err := s.Clear(context.Background(), 7, bad, shown)
		var ve ValidationError
		if !errors.As(err, &ve) || ve.Field != "up_to" || ve.Message != UpToMessage {
			t.Errorf("Clear(up_to %d) error = %v, want a ValidationError on up_to", bad, err)
		}
	}
	_, err := s.Clear(context.Background(), 7, 9, time.Time{})
	var ve ValidationError
	if !errors.As(err, &ve) || ve.Field != "created_at" || ve.Message != ShownAtMessage {
		t.Errorf("Clear(zero time) error = %v, want a ValidationError on created_at", err)
	}
	if len(f.calls) != 0 {
		t.Fatalf("an invalid call reached the store: %v", f.names())
	}

	n, err := s.Clear(context.Background(), 7, 9, shown)
	if err != nil || n != 4 {
		t.Fatalf("Clear = %d, %v", n, err)
	}
	p := f.named("ClearUpdates")[0].Params.(sqlcgen.ClearUpdatesParams)
	if p.AccountID != 7 || p.UpTo != 9 || !p.ShownAt.Equal(shown) || !p.Now.Equal(updatesNow) {
		t.Errorf("clear params = %+v", p)
	}
}

// TestKn7ListSetsTheMessageOnOwnRowsOnly (quick 261127-kn7): the message of
// the decision with the row's own time and action reaches the author's own
// report rows only, never an event row and never a reader who is not the
// author; own_looked_at opens the report; the decisions are read once per
// page.
func TestKn7ListSetsTheMessageOnOwnRowsOnly(t *testing.T) {
	exp := updatesNow.Add(5 * time.Hour)
	looked := updateRow(3, i64(1), UpdateOwnLookedAt, false, 0)
	removed := updateRow(2, i64(2), UpdateOwnRemoved, false, 0)
	event := updateRow(1, i64(1), UpdateReachedLive, false, 0)
	f := &fakeUpdatesQuerier{
		updates: []sqlcgen.UpdatesForAccountRow{looked, removed, event},
		reports: []sqlcgen.ReportsForUpdatesRow{
			reportRow(1, SeverityLow, CategoryFlood, "Water over the road", exp, ModerationClear),
			reportRow(2, SeverityLow, CategoryFlood, "Removed words", exp, ModerationRemoved),
		},
		reporters: []sqlcgen.ReporterAccountsForReportsRow{{ReportID: 1, ReporterAccountID: i64(7)}, {ReportID: 2, ReporterAccountID: i64(7)}},
		modMessages: []sqlcgen.ModeratorMessagesForReportsRow{
			{ReportID: 1, Action: ModerationActionKeep, CreatedAt: looked.CreatedAt, Message: kn7Ptr("We looked.")},
			{ReportID: 2, Action: ModerationActionRemove, CreatedAt: removed.CreatedAt, Message: kn7Ptr("Say which road.")},
			{ReportID: 2, Action: ModerationActionKeep, CreatedAt: removed.CreatedAt.Add(-time.Hour), Message: kn7Ptr("Older words.")},
		},
	}
	page, err := newTestUpdatesService(f).List(context.Background(), 7, 10)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if got := page.Items[0]; got.ModeratorMessage != "We looked." || got.ReportID == nil || got.Event != OwnLookedAtLine {
		t.Errorf("own_looked_at = %+v, want the words, a link and its line", got)
	}
	if got := page.Items[1]; got.ModeratorMessage != "Say which road." {
		t.Errorf("own_removed = %+v, want its own decision's words", got)
	}
	if got := page.Items[2]; got.ModeratorMessage != "" {
		t.Errorf("an event row carries %q", got.ModeratorMessage)
	}
	if n := len(f.named("ModeratorMessagesForReports")); n != 1 {
		t.Errorf("ModeratorMessagesForReports ran %d times, want 1", n)
	}
	if n := len(f.named("CommentModeratorMessagesForAccount")); n != 0 {
		t.Errorf("CommentModeratorMessagesForAccount ran %d times for a page with no comment row", n)
	}

	// Not the author: the own row is still told, but without the words.
	f.calls = nil
	page, err = newTestUpdatesService(f).List(context.Background(), 8, 10)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, it := range page.Items {
		if it.ModeratorMessage != "" {
			t.Errorf("a reader who is not the author got %q on %s", it.ModeratorMessage, it.Kind)
		}
	}
}

// TestKn7ListWriterRows (quick 261127-kn7): a row about the reader's own
// comment carries its line and its decision's message; while the report is
// withheld it has no link, category or area and never the report's words.
// A page with no own row reads no decision.
func TestKn7ListWriterRows(t *testing.T) {
	exp := updatesNow.Add(5 * time.Hour)
	kept := updateRow(2, i64(1), UpdateOwnCommentKept, false, 0)
	gone := updateRow(1, i64(2), UpdateOwnCommentRemoved, false, 0)
	f := &fakeUpdatesQuerier{
		updates: []sqlcgen.UpdatesForAccountRow{kept, gone},
		reports: []sqlcgen.ReportsForUpdatesRow{
			reportRow(1, SeverityLow, CategoryFlood, "Shown words", exp, ModerationClear),
			reportRow(2, SeverityLow, CategoryFire, "Secret removed words", exp, ModerationRemoved),
		},
		reporters: []sqlcgen.ReporterAccountsForReportsRow{{ReportID: 1, ReporterAccountID: i64(9)}, {ReportID: 2, ReporterAccountID: i64(9)}},
		commentModMessages: []sqlcgen.CommentModeratorMessagesForAccountRow{
			{ReportID: 1, Action: ModerationActionKeep, CreatedAt: kept.CreatedAt, Message: kn7Ptr("Thanks, it stays.")},
			{ReportID: 2, Action: ModerationActionRemove, CreatedAt: gone.CreatedAt, Message: kn7Ptr("Please be kind.")},
		},
	}
	page, err := newTestUpdatesService(f).List(context.Background(), 7, 10)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	k, g := page.Items[0], page.Items[1]
	if !k.Available || k.Event != OwnCommentKeptLine || k.ModeratorMessage != "Thanks, it stays." || k.ReportID == nil || k.Category != CategoryFlood {
		t.Errorf("own_comment_kept = %+v", k)
	}
	if k.ReportLine != "" {
		t.Errorf("own_comment_kept carries report words %q", k.ReportLine)
	}
	if !g.Available || g.Event != OwnCommentRemovedLine || g.ModeratorMessage != "Please be kind." {
		t.Errorf("own_comment_removed = %+v", g)
	}
	if g.ReportID != nil || g.Category != "" || g.Severity != "" || g.Area != "" || g.ReportLine != "" || g.Trust != "" {
		t.Errorf("a row on a withheld report leaks: %+v", g)
	}
	calls := f.named("CommentModeratorMessagesForAccount")
	if len(calls) != 1 || calls[0].Acct != 7 {
		t.Errorf("comment decisions read %v, want once for the reader", calls)
	}
	if n := len(f.named("ModeratorMessagesForReports")); n != 0 {
		t.Errorf("ModeratorMessagesForReports ran %d times for a page with no own report row", n)
	}

	f2 := &fakeUpdatesQuerier{
		updates:   []sqlcgen.UpdatesForAccountRow{updateRow(1, i64(1), UpdateReachedLive, false, 0)},
		reports:   []sqlcgen.ReportsForUpdatesRow{reportRow(1, SeverityLow, CategoryFlood, "Shown words", exp, ModerationClear)},
		reporters: []sqlcgen.ReporterAccountsForReportsRow{{ReportID: 1}},
	}
	if _, err := newTestUpdatesService(f2).List(context.Background(), 7, 10); err != nil {
		t.Fatalf("List: %v", err)
	}
	if n := len(f2.named("ModeratorMessagesForReports")) + len(f2.named("CommentModeratorMessagesForAccount")); n != 0 {
		t.Errorf("a page with no own row read decisions %d times", n)
	}
}

// kn7Ptr is a pointer to s.
func kn7Ptr(s string) *string { return &s }

// TestQubListWriterWhy (quick 261127-qub, owner 2026-11-27): the writer's
// own_comment_removed row reads the reason of its decision as "Why: Spam",
// with no message when the decision had none; an own_comment_kept row and a
// report's own_removed row carry no Why, and neither does a Remove made
// before 00030 (no reason stored).
func TestQubListWriterWhy(t *testing.T) {
	exp := updatesNow.Add(5 * time.Hour)
	gone := updateRow(3, i64(1), UpdateOwnCommentRemoved, false, 0)
	kept := updateRow(2, i64(2), UpdateOwnCommentKept, false, 0)
	old := updateRow(1, i64(3), UpdateOwnCommentRemoved, false, 0)
	own := updateRow(4, i64(4), UpdateOwnRemoved, false, 0)
	spam := "spam"
	f := &fakeUpdatesQuerier{
		updates: []sqlcgen.UpdatesForAccountRow{gone, kept, old, own},
		reports: []sqlcgen.ReportsForUpdatesRow{
			reportRow(1, SeverityLow, CategoryFlood, "Shown words", exp, ModerationClear),
			reportRow(2, SeverityLow, CategoryFlood, "Shown words", exp, ModerationClear),
			reportRow(3, SeverityLow, CategoryFlood, "Shown words", exp, ModerationClear),
			reportRow(4, SeverityLow, CategoryFlood, "Removed words", exp, ModerationRemoved),
		},
		reporters: []sqlcgen.ReporterAccountsForReportsRow{{ReportID: 1, ReporterAccountID: i64(9)}, {ReportID: 2, ReporterAccountID: i64(9)}, {ReportID: 3, ReporterAccountID: i64(9)}, {ReportID: 4, ReporterAccountID: i64(7)}},
		commentModMessages: []sqlcgen.CommentModeratorMessagesForAccountRow{
			{ReportID: 1, Action: ModerationActionRemove, CreatedAt: gone.CreatedAt, Reason: &spam},
			{ReportID: 2, Action: ModerationActionKeep, CreatedAt: kept.CreatedAt, Message: kn7Ptr("It stays.")},
			{ReportID: 3, Action: ModerationActionRemove, CreatedAt: old.CreatedAt},
		},
	}
	page, err := newTestUpdatesService(f).List(context.Background(), 7, 10)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	byKind := map[int64]UpdateItem{}
	for _, it := range page.Items {
		byKind[it.ID] = it
	}
	if g := byKind[gone.ID]; g.Why != "Why: Spam" || g.ModeratorMessage != "" || g.Event != OwnCommentRemovedLine {
		t.Errorf("own_comment_removed = %+v, want Why: Spam and no message", g)
	}
	if k := byKind[kept.ID]; k.Why != "" {
		t.Errorf("own_comment_kept carries Why %q", k.Why)
	}
	if o := byKind[old.ID]; o.Why != "" {
		t.Errorf("a Remove with no stored reason carries Why %q", o.Why)
	}
	if r := byKind[own.ID]; r.Why != "" {
		t.Errorf("a report own_removed row carries Why %q", r.Why)
	}
}
