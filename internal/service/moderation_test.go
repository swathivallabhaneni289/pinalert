package service_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"pinalert/internal/service"
	sqlcgen "pinalert/internal/store/sqlc"
)

// TestParseModeratorEmails pins the rules of the MODERATOR_EMAILS parser
// (D-08, T-04-07, quick 261202-one): at most one address, trimmed and
// normalised with the sign in normaliser, empty items skipped, a bad entry
// named by position only, and a second address refused without naming either.
func TestParseModeratorEmails(t *testing.T) {
	ok := []struct {
		name string
		in   string
		want []string
	}{
		{"empty string", "", nil},
		{"only separators and spaces", "  ,  ", nil},
		{"one address", "mod@example.com", []string{"mod@example.com"}},
		{"mixed case is lowered", "Mod@Example.COM", []string{"mod@example.com"}},
		{"spaces around the address", "  Mod@Example.COM  ", []string{"mod@example.com"}},
		{"empty items are skipped", ",,mod@example.com,", []string{"mod@example.com"}},
	}
	for _, tc := range ok {
		t.Run(tc.name, func(t *testing.T) {
			got, err := service.ParseModeratorEmails(tc.in)
			if err != nil {
				t.Fatalf("ParseModeratorEmails(%q) error = %v, want nil", tc.in, err)
			}
			if got == nil {
				t.Fatalf("ParseModeratorEmails(%q) = nil map, want a non nil map", tc.in)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("ParseModeratorEmails(%q) has %d entries, want %d", tc.in, len(got), len(tc.want))
			}
			for _, w := range tc.want {
				if _, in := got[w]; !in {
					t.Errorf("ParseModeratorEmails(%q) is missing %q", tc.in, w)
				}
			}
		})
	}

	bad := []struct {
		name     string
		in       string
		position string
		secrets  []string
	}{
		{"display name form", "Someone <b@example.com>", "1", []string{"b@example.com", "Someone"}},
		{"not an address", "not an address", "1", []string{"not an address"}},
		{"position counts empty items", ",x", "2", []string{"x@"}},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			got, err := service.ParseModeratorEmails(tc.in)
			if err == nil {
				t.Fatalf("ParseModeratorEmails(%q) error = nil, want an error", tc.in)
			}
			if got != nil {
				t.Errorf("ParseModeratorEmails(%q) map = %v, want nil on error", tc.in, got)
			}
			if !strings.Contains(err.Error(), tc.position) {
				t.Errorf("error %q does not name position %s", err.Error(), tc.position)
			}
			for _, s := range tc.secrets {
				if strings.Contains(err.Error(), s) {
					t.Errorf("error %q leaks the entry text %q", err.Error(), s)
				}
			}
		})
	}
}

// TestParseModeratorEmailsOnlyOne pins the owner's rule of 2026-12-02 (quick
// 261202-one): MODERATOR_EMAILS holds one address. A second item is refused,
// even the same address again, and the error says why in plain words without
// naming any address.
func TestParseModeratorEmailsOnlyOne(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   string
	}{
		{"two different addresses", "one-a@example.com,one-b@example.com"},
		{"two with spaces and blank items", " one-a@example.com ,, one-b@example.com "},
		{"the same address twice", "one-a@example.com,One-A@Example.COM"},
		{"three addresses", "one-a@example.com,one-b@example.com,one-c@example.com"},
		{"a second item that is not an address", "one-a@example.com,not an address"},
		{"a first item that is not an address", "not an address,one-b@example.com"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := service.ParseModeratorEmails(tc.in)
			if err == nil {
				t.Fatalf("ParseModeratorEmails(%q) error = nil, want an error", tc.in)
			}
			if got != nil {
				t.Errorf("ParseModeratorEmails(%q) map = %v, want nil on error", tc.in, got)
			}
			if !strings.Contains(err.Error(), "only one moderator account is allowed") {
				t.Errorf("error %q does not say only one moderator account is allowed", err.Error())
			}
			for _, s := range []string{"one-a", "One-A", "one-b", "one-c", "@", "not an address"} {
				if strings.Contains(err.Error(), s) {
					t.Errorf("error %q leaks %q", err.Error(), s)
				}
			}
		})
	}
}

// TestNormalizeEmailMatchesSignIn pins that the exported wrapper returns what
// the sign in normaliser returns, so one person is one identity in both places.
func TestNormalizeEmailMatchesSignIn(t *testing.T) {
	got, err := service.NormalizeEmail(" Mod@Example.COM ")
	if err != nil || got != "mod@example.com" {
		t.Fatalf("NormalizeEmail(padded mixed case) = %q, %v, want mod@example.com, nil", got, err)
	}

	got, err = service.NormalizeEmail("Someone <a@example.com>")
	if got != "" {
		t.Errorf("NormalizeEmail(display name) = %q, want empty", got)
	}
	var ve service.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("NormalizeEmail(display name) error = %v, want a ValidationError", err)
	}
	want := service.ValidationError{Field: "email", Message: "Enter a valid email address."}
	if !reflect.DeepEqual(ve, want) {
		t.Errorf("NormalizeEmail(display name) error = %#v, want %#v", ve, want)
	}
}

// --- Task 2: the fake querier, the view words, the queues and Find ---

// modT0 is the fixed clock of the moderation service tests.
var modT0 = time.Date(2026, 10, 7, 9, 0, 0, 0, time.UTC)

// fakeModerationQuerier is the in memory service.ModerationQuerier. A missing
// id answers pgx.ErrNoRows. Every call is appended to calls by method name.
type fakeModerationQuerier struct {
	mu sync.Mutex

	review  []sqlcgen.ReviewQueueRow
	flagged []sqlcgen.FlagQueueRow
	pending []sqlcgen.PendingQueueRow
	counts  sqlcgen.ModerationQueueCountsRow

	reports  map[int64]sqlcgen.ReportForModerationRow
	statuses map[int64]sqlcgen.ModerationStatusForReportRow

	votes     []sqlcgen.CurrentVotesForReportsRow
	reporters []sqlcgen.ReporterAccountsForReportsRow

	insertErr error

	calls        []string
	voteArgs     [][]int64
	reporterArgs [][]int64
	inserts      []sqlcgen.InsertModerationActionParams
	kept         []int64
	removed      []int64
	ownRows      []sqlcgen.InsertOwnReportUpdateParams

	// Quick 261118-rz6.
	asks           []sqlcgen.ReviewAskQueueRow
	removedList    []sqlcgen.RemovedQueueRow
	removedReasons []string
	restored       []int64
	answers        []sqlcgen.AnswerOpenReviewAskParams
	noOpenAsk      bool
}

var _ service.ModerationQuerier = (*fakeModerationQuerier)(nil)

func (f *fakeModerationQuerier) record(name string) {
	f.calls = append(f.calls, name)
}

func (f *fakeModerationQuerier) count(name string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, c := range f.calls {
		if c == name {
			n++
		}
	}
	return n
}

func (f *fakeModerationQuerier) ReviewQueue(context.Context) ([]sqlcgen.ReviewQueueRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("ReviewQueue")
	return f.review, nil
}

func (f *fakeModerationQuerier) FlagQueue(context.Context) ([]sqlcgen.FlagQueueRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("FlagQueue")
	return f.flagged, nil
}

func (f *fakeModerationQuerier) PendingQueue(context.Context) ([]sqlcgen.PendingQueueRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("PendingQueue")
	return f.pending, nil
}

func (f *fakeModerationQuerier) ModerationQueueCounts(context.Context) (sqlcgen.ModerationQueueCountsRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("ModerationQueueCounts")
	return f.counts, nil
}

func (f *fakeModerationQuerier) ReportForModeration(_ context.Context, id int64) (sqlcgen.ReportForModerationRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("ReportForModeration")
	row, ok := f.reports[id]
	if !ok {
		return sqlcgen.ReportForModerationRow{}, pgx.ErrNoRows
	}
	return row, nil
}

func (f *fakeModerationQuerier) ModerationStatusForReport(_ context.Context, id int64) (sqlcgen.ModerationStatusForReportRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("ModerationStatusForReport")
	row, ok := f.statuses[id]
	if !ok {
		return sqlcgen.ModerationStatusForReportRow{}, pgx.ErrNoRows
	}
	return row, nil
}

func (f *fakeModerationQuerier) LockModerationCheck(context.Context, int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("LockModerationCheck")
	return nil
}

// LockReportModeration answers from the status row of the id, the same state
// the real lock reads (quick 261117-vvb). An unknown id is no row.
func (f *fakeModerationQuerier) LockReportModeration(_ context.Context, id int64) (sqlcgen.LockReportModerationRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("LockReportModeration")
	row, ok := f.statuses[id]
	if !ok {
		return sqlcgen.LockReportModerationRow{}, pgx.ErrNoRows
	}
	return sqlcgen.LockReportModerationRow{ModerationState: row.ModerationState, Severity: row.Severity, Category: row.Category}, nil
}

// InsertOwnReportUpdate records the author's bell row (quick 261117-vvb).
func (f *fakeModerationQuerier) InsertOwnReportUpdate(_ context.Context, arg sqlcgen.InsertOwnReportUpdateParams) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("InsertOwnReportUpdate")
	f.ownRows = append(f.ownRows, arg)
	return 1, nil
}

func (f *fakeModerationQuerier) KeepReport(_ context.Context, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("KeepReport")
	f.kept = append(f.kept, id)
	return nil
}

func (f *fakeModerationQuerier) RemoveReport(_ context.Context, arg sqlcgen.RemoveReportParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("RemoveReport")
	f.removed = append(f.removed, arg.ReportID)
	f.removedReasons = append(f.removedReasons, arg.RemovedReason)
	return nil
}

// The four methods of quick 261118-rz6. The two lists answer what the test
// set; Restore and the ask answer report one row unless the test set zero.
func (f *fakeModerationQuerier) ReviewAskQueue(context.Context) ([]sqlcgen.ReviewAskQueueRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("ReviewAskQueue")
	return f.asks, nil
}

func (f *fakeModerationQuerier) RemovedQueue(context.Context) ([]sqlcgen.RemovedQueueRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("RemovedQueue")
	return f.removedList, nil
}

func (f *fakeModerationQuerier) RestoreReport(_ context.Context, id int64) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("RestoreReport")
	f.restored = append(f.restored, id)
	return 1, nil
}

func (f *fakeModerationQuerier) AnswerOpenReviewAsk(_ context.Context, arg sqlcgen.AnswerOpenReviewAskParams) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("AnswerOpenReviewAsk")
	f.answers = append(f.answers, arg)
	if f.noOpenAsk {
		return 0, nil
	}
	return 1, nil
}

func (f *fakeModerationQuerier) InsertModerationAction(_ context.Context, arg sqlcgen.InsertModerationActionParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("InsertModerationAction")
	if f.insertErr != nil {
		return f.insertErr
	}
	f.inserts = append(f.inserts, arg)
	return nil
}

func (f *fakeModerationQuerier) CurrentVotesForReports(_ context.Context, ids []int64) ([]sqlcgen.CurrentVotesForReportsRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("CurrentVotesForReports")
	f.voteArgs = append(f.voteArgs, append([]int64(nil), ids...))
	return f.votes, nil
}

func (f *fakeModerationQuerier) ReporterAccountsForReports(_ context.Context, ids []int64) ([]sqlcgen.ReporterAccountsForReportsRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("ReporterAccountsForReports")
	f.reporterArgs = append(f.reporterArgs, append([]int64(nil), ids...))
	return f.reporters, nil
}

// LatestModerationActions and LatestModerationActionID (quick 261124-v8n)
// answer no decision and are not recorded in calls, so the call sequences the
// tests below pin are unchanged. The race and seen checks run on a real
// database (TestV8nTwoModeratorsOneReport and TestV8nTwoModeratorsOneComment
// in internal/api/handlers/moderator_view_only_e2e_test.go).
func (f *fakeModerationQuerier) LatestModerationActions(context.Context, []int64) ([]sqlcgen.LatestModerationActionsRow, error) {
	return nil, nil
}

func (f *fakeModerationQuerier) LatestModerationActionID(context.Context, int64) (int64, error) {
	return 0, nil
}

// ModerationNamesForReports (quick 261126-w3y) answers no names and is not
// recorded in calls either, so the pinned call sequences stay. The names are
// checked on a real database (TestW3y* in
// internal/api/handlers/moderator_names_e2e_test.go).
func (f *fakeModerationQuerier) ModerationNamesForReports(context.Context, []int64) ([]sqlcgen.ModerationNamesForReportsRow, error) {
	return nil, nil
}

// CommentReportsForModeration is quick 261130-vb9; no unit test here reads it.
func (f *fakeModerationQuerier) CommentReportsForModeration(context.Context, []int64) ([]sqlcgen.CommentReportsForModerationRow, error) {
	return nil, nil
}

func modStr(s string) *string { return &s }

// modReviewRow, modFlagRow, modPendingRow and modDetailRow build one row of
// each generated type: a low flood report created 30 minutes before modT0 that
// expires 6 hours after it, in the clear state.
func modReviewRow(id int64) sqlcgen.ReviewQueueRow {
	return sqlcgen.ReviewQueueRow{
		ID: id, Category: "flood", Severity: "low", Description: "Water rising on the main road",
		CreatedAt: modT0.Add(-30 * time.Minute), ExpiresAt: modT0.Add(6 * time.Hour),
		ModerationState: "clear", CheckStatus: "done", Verdict: modStr("pass"),
		Scores: []byte(`{"harassment":0.5,"hate":0.1}`), Model: modStr("omni-moderation-latest"), NeedsReview: true,
		FlagCounts: []byte(`{}`),
	}
}

func modFlagRow(id int64) sqlcgen.FlagQueueRow {
	return sqlcgen.FlagQueueRow{
		ID: id, Category: "flood", Severity: "low", Description: "Water rising on the main road",
		CreatedAt: modT0.Add(-30 * time.Minute), ExpiresAt: modT0.Add(6 * time.Hour),
		ModerationState: "clear", OpenFlagTotal: 3, FlagCounts: []byte(`{"abusive":1,"spam":2}`),
	}
}

func modPendingRow(id int64) sqlcgen.PendingQueueRow {
	return sqlcgen.PendingQueueRow{
		ID: id, Category: "flood", Severity: "low", Description: "Water rising on the main road",
		CreatedAt: modT0.Add(-30 * time.Minute), ExpiresAt: modT0.Add(6 * time.Hour),
		ModerationState: "pending", CheckStatus: "pending", FlagCounts: []byte(`{}`),
	}
}

func modDetailRow(id int64) sqlcgen.ReportForModerationRow {
	return sqlcgen.ReportForModerationRow{
		ID: id, Category: "flood", Severity: "low", Description: "Water rising on the main road",
		CreatedAt: modT0.Add(-30 * time.Minute), ExpiresAt: modT0.Add(6 * time.Hour),
		ModerationState: "clear", FlagCounts: []byte(`{}`),
	}
}

func modService(q service.ModerationQuerier) *service.ModerationService {
	return service.NewModerationService(q, service.WithModerationClock(func() time.Time { return modT0 }))
}

func TestModerationViewOf(t *testing.T) {
	hourAgo := modT0.Add(-time.Hour)
	monthAgo := modT0.Add(-30 * 24 * time.Hour)
	future := modT0.Add(time.Hour)
	tests := []struct {
		name     string
		vis      service.Visibility
		expires  time.Time
		wantView string
		wantWord string
	}{
		{"live unexpired", service.VisibilityLive, future, "active", "Showing to everyone"},
		{"provisional unexpired", service.VisibilityProvisional, future, "active", "Showing to everyone"},
		{"hidden unexpired", service.VisibilityHidden, future, "disputed", "Disputed"},
		{"retracted unexpired", service.VisibilityRetracted, future, "resolved", "Resolved"},
		{"retracted expired an hour ago", service.VisibilityRetracted, hourAgo, "resolved", "Resolved"},
		{"live expired an hour ago", service.VisibilityLive, hourAgo, "past", "Expired"},
		{"hidden expired an hour ago", service.VisibilityHidden, hourAgo, "past", "Expired"},
		{"live expired 30 days ago", service.VisibilityLive, monthAgo, "past", "Expired"},
		{"provisional expired 30 days ago", service.VisibilityProvisional, monthAgo, "past", "Expired"},
		{"hidden expired 30 days ago", service.VisibilityHidden, monthAgo, "past", "Expired"},
		{"retracted expired 30 days ago", service.VisibilityRetracted, monthAgo, "resolved", "Resolved"},
		{"unknown visibility", service.Visibility(""), future, "none", "No longer in any view"},
		{"withheld unexpired", service.VisibilityWithheld, future, "none", ""},
		{"withheld expired 30 days ago", service.VisibilityWithheld, monthAgo, "none", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			view, word := service.ModerationViewOf(tc.vis, tc.expires, modT0)
			if view != tc.wantView || word != tc.wantWord {
				t.Errorf("ModerationViewOf = (%q, %q), want (%q, %q)", view, word, tc.wantView, tc.wantWord)
			}
			if tc.vis != service.VisibilityWithheld {
				want := string(service.ViewOf(tc.vis, tc.expires, modT0))
				if want == "" {
					want = "none"
				}
				if view != want {
					t.Errorf("view %q differs from ViewOf %q", view, want)
				}
			}
		})
	}
}

func TestModerationQueuesBatchReads(t *testing.T) {
	t.Run("one batched read of each kind", func(t *testing.T) {
		f := &fakeModerationQuerier{
			review:  []sqlcgen.ReviewQueueRow{modReviewRow(1), modReviewRow(2)},
			flagged: []sqlcgen.FlagQueueRow{modFlagRow(2)},
			pending: []sqlcgen.PendingQueueRow{modPendingRow(3)},
			counts:  sqlcgen.ModerationQueueCountsRow{ReviewCount: 101, FlaggedCount: 1, PendingCount: 1},
		}
		got, err := modService(f).Queues(context.Background())
		if err != nil {
			t.Fatalf("Queues error = %v", err)
		}
		if n := f.count("CurrentVotesForReports"); n != 1 {
			t.Errorf("CurrentVotesForReports called %d times, want 1", n)
		}
		if n := f.count("ReporterAccountsForReports"); n != 1 {
			t.Errorf("ReporterAccountsForReports called %d times, want 1", n)
		}
		want := []int64{1, 2, 3}
		if !reflect.DeepEqual(f.voteArgs[0], want) || !reflect.DeepEqual(f.reporterArgs[0], want) {
			t.Errorf("batched ids = %v and %v, want %v", f.voteArgs[0], f.reporterArgs[0], want)
		}
		if got.Counts.Review != 101 || got.Counts.Flagged != 1 || got.Counts.Pending != 1 {
			t.Errorf("Counts = %+v, want 101, 1, 1", got.Counts)
		}
		if len(got.Review) != 2 {
			t.Errorf("len(Review) = %d, want 2 (the count is not the list length)", len(got.Review))
		}
		if len(got.Flagged) != 1 || got.Flagged[0].ID != 2 || len(got.Review) < 2 || got.Review[1].ID != 2 {
			t.Errorf("id 2 must appear in both Review and Flagged, got review %v flagged %v", got.Review, got.Flagged)
		}
		if len(got.Pending) != 1 || got.Pending[0].ID != 3 {
			t.Errorf("Pending = %v, want id 3", got.Pending)
		}
	})

	t.Run("empty lists make no batched read", func(t *testing.T) {
		f := &fakeModerationQuerier{}
		got, err := modService(f).Queues(context.Background())
		if err != nil {
			t.Fatalf("Queues error = %v", err)
		}
		if f.count("CurrentVotesForReports") != 0 || f.count("ReporterAccountsForReports") != 0 {
			t.Errorf("empty lists made batched reads: %v", f.calls)
		}
		if got.Review == nil || got.Flagged == nil || got.Pending == nil {
			t.Errorf("lists must be non nil: %+v", got)
		}
	})
}

func TestModerationRowMapping(t *testing.T) {
	ctx := context.Background()

	t.Run("scores and model only for a done needs_review check", func(t *testing.T) {
		f := &fakeModerationQuerier{review: []sqlcgen.ReviewQueueRow{modReviewRow(1)}}
		got, err := modService(f).Queues(ctx)
		if err != nil {
			t.Fatalf("Queues error = %v", err)
		}
		row := got.Review[0]
		if !reflect.DeepEqual(row.Scores, map[string]float64{"harassment": 0.5, "hate": 0.1}) || row.Model != "omni-moderation-latest" {
			t.Errorf("Scores = %v, Model = %q", row.Scores, row.Model)
		}
		if row.View != "active" || row.VisibilityWord != "Showing to everyone" {
			t.Errorf("view = %q, word = %q", row.View, row.VisibilityWord)
		}

		d := modDetailRow(2)
		d.CheckStatus, d.NeedsReview, d.Scores, d.Model = modStr("done"), false, []byte(`{"hate":0.9}`), modStr("m")
		f2 := &fakeModerationQuerier{
			reports:  map[int64]sqlcgen.ReportForModerationRow{2: d},
			statuses: map[int64]sqlcgen.ModerationStatusForReportRow{2: {ID: 2}},
		}
		found, _, err := modService(f2).Find(ctx, 2)
		if err != nil {
			t.Fatalf("Find error = %v", err)
		}
		if found.Scores != nil || found.Model != "" {
			t.Errorf("needs_review false: Scores = %v, Model = %q, want nil and empty", found.Scores, found.Model)
		}
	})

	t.Run("flag counts in dialog order with labels", func(t *testing.T) {
		f := &fakeModerationQuerier{flagged: []sqlcgen.FlagQueueRow{modFlagRow(1)}}
		got, err := modService(f).Queues(ctx)
		if err != nil {
			t.Fatalf("Queues error = %v", err)
		}
		row := got.Flagged[0]
		want := []service.ModerationFlagCount{
			{Reason: service.FlagSpam, Label: "Spam or gibberish", Count: 2},
			{Reason: service.FlagAbusive, Label: "Abusive or hateful", Count: 1},
		}
		if row.FlagTotal != 3 || !reflect.DeepEqual(row.FlagReasons, want) {
			t.Errorf("FlagTotal = %d, FlagReasons = %v, want 3 and %v", row.FlagTotal, row.FlagReasons, want)
		}
	})

	t.Run("empty and null flag counts give an empty non nil slice", func(t *testing.T) {
		for _, raw := range [][]byte{nil, []byte(`{}`), []byte(`null`)} {
			p := modPendingRow(1)
			p.FlagCounts = raw
			f := &fakeModerationQuerier{pending: []sqlcgen.PendingQueueRow{p}}
			got, err := modService(f).Queues(ctx)
			if err != nil {
				t.Fatalf("Queues(%q) error = %v", raw, err)
			}
			if got.Pending[0].FlagReasons == nil || len(got.Pending[0].FlagReasons) != 0 {
				t.Errorf("flag_counts %q gave %v, want a non nil empty slice", raw, got.Pending[0].FlagReasons)
			}
		}
	})

	t.Run("pending rows are withheld unless serious", func(t *testing.T) {
		low := modPendingRow(1)
		crit := modPendingRow(2)
		crit.Severity = "critical"
		removed := modPendingRow(3)
		removed.Severity, removed.ModerationState = "critical", "removed"
		f := &fakeModerationQuerier{pending: []sqlcgen.PendingQueueRow{low, crit, removed}}
		got, err := modService(f).Queues(ctx)
		if err != nil {
			t.Fatalf("Queues error = %v", err)
		}
		type want struct {
			serious bool
			view    string
			word    string
		}
		for i, w := range []want{{false, "none", ""}, {true, "active", "Showing to everyone"}, {true, "none", ""}} {
			r := got.Pending[i]
			if r.Serious != w.serious || r.View != w.view || r.VisibilityWord != w.word {
				t.Errorf("row %d: serious %v view %q word %q, want %+v", r.ID, r.Serious, r.View, r.VisibilityWord, w)
			}
		}
		if got.Pending[0].Moderation != service.ModerationPending || got.Pending[2].Moderation != service.ModerationRemoved {
			t.Errorf("moderation states = %q and %q", got.Pending[0].Moderation, got.Pending[2].Moderation)
		}
	})

	t.Run("written time only past the gap", func(t *testing.T) {
		far, near := modReviewRow(1), modReviewRow(2)
		far.ClientWrittenAt = pgtype.Timestamptz{Time: far.CreatedAt.Add(-4 * time.Hour), Valid: true}
		near.ClientWrittenAt = pgtype.Timestamptz{Time: near.CreatedAt.Add(-10 * time.Minute), Valid: true}
		f := &fakeModerationQuerier{review: []sqlcgen.ReviewQueueRow{far, near}}
		got, err := modService(f).Queues(ctx)
		if err != nil {
			t.Fatalf("Queues error = %v", err)
		}
		if got.Review[0].WrittenAt == nil {
			t.Error("a time written 4 hours earlier must show")
		}
		if got.Review[1].WrittenAt != nil {
			t.Error("a time written 10 minutes earlier must not show")
		}
	})
}

func TestModerationFind(t *testing.T) {
	ctx := context.Background()
	f := &fakeModerationQuerier{
		reports: map[int64]sqlcgen.ReportForModerationRow{1: modDetailRow(1), 2: modDetailRow(2)},
		statuses: map[int64]sqlcgen.ModerationStatusForReportRow{
			1: {ID: 1, InReview: true, InPending: true},
			2: {ID: 2},
		},
	}
	svc := modService(f)

	if _, _, err := svc.Find(ctx, 99); !errors.Is(err, service.ErrReportNotFound) {
		t.Errorf("unknown id error = %v, want ErrReportNotFound", err)
	}
	_, lists, err := svc.Find(ctx, 1)
	if err != nil || !reflect.DeepEqual(lists, []string{"review", "pending"}) {
		t.Errorf("Find(1) lists = %v, %v, want [review pending]", lists, err)
	}
	_, lists, err = svc.Find(ctx, 2)
	if err != nil || lists == nil || len(lists) != 0 {
		t.Errorf("Find(2) lists = %v, %v, want a non nil empty list", lists, err)
	}
}

// --- Task 3: copy, Keep and Remove ---

// TestServerCopyModeratorAPI pins the moderator API messages and the visibility
// words against the closed character set and the UI-SPEC "State labels" text.
func TestServerCopyModeratorAPI(t *testing.T) {
	exact := map[string]string{
		service.ModAlreadyHandledMessage: "This report was already handled. Refresh the lists.",
		service.ModNotFoundMessage:       "No report found with that id. Check the id and try again.",
		service.ModWordShowing:           "Showing to everyone",
		service.ModWordDisputed:          "Disputed",
		service.ModWordResolved:          "Resolved",
		service.ModWordExpired:           "Expired",
		service.ModWordNoView:            "No longer in any view",
	}
	for got, want := range exact {
		assertServerCopy(t, got)
		if got != want {
			t.Errorf("message = %q, want %q", got, want)
		}
	}
}

// modCallsAmong returns the recorded calls limited to the named methods.
func modCallsAmong(f *fakeModerationQuerier, names ...string) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	keep := map[string]bool{}
	for _, n := range names {
		keep[n] = true
	}
	var out []string
	for _, c := range f.calls {
		if keep[c] {
			out = append(out, c)
		}
	}
	return out
}

func TestModerationKeepRemoveDecisions(t *testing.T) {
	ctx := context.Background()
	writes := []string{"InsertModerationAction", "KeepReport", "RemoveReport"}

	newFake := func(status sqlcgen.ModerationStatusForReportRow) *fakeModerationQuerier {
		status.ID = 5
		return &fakeModerationQuerier{
			reports:  map[int64]sqlcgen.ReportForModerationRow{5: modDetailRow(5)},
			statuses: map[int64]sqlcgen.ModerationStatusForReportRow{5: status},
		}
	}

	t.Run("keep on an unknown id", func(t *testing.T) {
		f := newFake(sqlcgen.ModerationStatusForReportRow{})
		if _, err := modService(f).Keep(ctx, 99, 7); !errors.Is(err, service.ErrReportNotFound) {
			t.Errorf("error = %v, want ErrReportNotFound", err)
		}
		if got := modCallsAmong(f, writes...); len(got) != 0 {
			t.Errorf("a 404 wrote %v", got)
		}
	})

	t.Run("keep on a report in no list", func(t *testing.T) {
		f := newFake(sqlcgen.ModerationStatusForReportRow{ModerationState: "clear"})
		if _, err := modService(f).Keep(ctx, 5, 7); !errors.Is(err, service.ErrAlreadyHandled) {
			t.Errorf("error = %v, want ErrAlreadyHandled", err)
		}
		if got := modCallsAmong(f, writes...); len(got) != 0 {
			t.Errorf("a 409 wrote %v", got)
		}
	})

	t.Run("keep writes the audit row first", func(t *testing.T) {
		f := newFake(sqlcgen.ModerationStatusForReportRow{ModerationState: "clear", InFlagged: true})
		row, err := modService(f).Keep(ctx, 5, 7)
		if err != nil {
			t.Fatalf("Keep error = %v", err)
		}
		if row.ID != 5 {
			t.Errorf("row id = %d, want 5", row.ID)
		}
		want := []string{"InsertModerationAction", "KeepReport", "ReportForModeration"}
		if got := modCallsAmong(f, "InsertModerationAction", "KeepReport", "ReportForModeration", "RemoveReport"); !reflect.DeepEqual(got, want) {
			t.Errorf("calls = %v, want %v", got, want)
		}
		wantInsert := sqlcgen.InsertModerationActionParams{ReportID: 5, ModeratorAccountID: 7, Action: "keep"}
		if len(f.inserts) != 1 || f.inserts[0] != wantInsert {
			t.Errorf("audit row = %v, want %v", f.inserts, wantInsert)
		}
	})

	t.Run("remove on a removed report", func(t *testing.T) {
		f := newFake(sqlcgen.ModerationStatusForReportRow{ModerationState: "removed"})
		if _, err := modService(f).Remove(ctx, 5, 7, service.RemovalSpam); !errors.Is(err, service.ErrAlreadyHandled) {
			t.Errorf("error = %v, want ErrAlreadyHandled", err)
		}
		if got := modCallsAmong(f, writes...); len(got) != 0 {
			t.Errorf("a 409 wrote %v", got)
		}
	})

	t.Run("remove on an unknown id", func(t *testing.T) {
		f := newFake(sqlcgen.ModerationStatusForReportRow{})
		if _, err := modService(f).Remove(ctx, 99, 7, service.RemovalSpam); !errors.Is(err, service.ErrReportNotFound) {
			t.Errorf("error = %v, want ErrReportNotFound", err)
		}
		if got := modCallsAmong(f, writes...); len(got) != 0 {
			t.Errorf("a 404 wrote %v", got)
		}
	})

	t.Run("remove works on an unlisted report", func(t *testing.T) {
		f := newFake(sqlcgen.ModerationStatusForReportRow{ModerationState: "clear"})
		if _, err := modService(f).Remove(ctx, 5, 7, service.RemovalSpam); err != nil {
			t.Fatalf("Remove error = %v", err)
		}
		want := []string{"InsertModerationAction", "RemoveReport", "ReportForModeration"}
		if got := modCallsAmong(f, "InsertModerationAction", "KeepReport", "ReportForModeration", "RemoveReport"); !reflect.DeepEqual(got, want) {
			t.Errorf("calls = %v, want %v", got, want)
		}
		// Amended 2026-11-18 (quick 261118-rz6): the audit row carries the reason
		// picked, and the report is removed with it.
		if len(f.inserts) != 1 || f.inserts[0].ReportID != 5 || f.inserts[0].ModeratorAccountID != 7 ||
			f.inserts[0].Action != "remove" || f.inserts[0].Reason == nil || *f.inserts[0].Reason != "spam" {
			t.Errorf("audit row = %+v, want report 5, moderator 7, remove, reason spam", f.inserts)
		}
		if len(f.removedReasons) != 1 || f.removedReasons[0] != "spam" {
			t.Errorf("removed with reasons %v, want [spam]", f.removedReasons)
		}
	})

	t.Run("an audit failure stops the change", func(t *testing.T) {
		f := newFake(sqlcgen.ModerationStatusForReportRow{ModerationState: "clear"})
		boom := errors.New("audit insert failed")
		f.insertErr = boom
		_, err := modService(f).Remove(ctx, 5, 7, service.RemovalSpam)
		if !errors.Is(err, boom) || errors.Is(err, service.ErrAlreadyHandled) || errors.Is(err, service.ErrReportNotFound) {
			t.Errorf("error = %v, want the insert error and no sentinel", err)
		}
		if got := modCallsAmong(f, "RemoveReport"); len(got) != 0 {
			t.Errorf("RemoveReport ran after the audit failure: %v", got)
		}
	})

	// The writes run inside the transaction with the check row locked first,
	// and the re-read runs after it (WR-S01).
	txCase := func(t *testing.T, act func(*service.ModerationService) error, want []string, wantErr error, wantRolledBack bool) {
		t.Helper()
		f := newFake(sqlcgen.ModerationStatusForReportRow{ModerationState: "clear", InFlagged: true})
		var rolledBack bool
		tx := func(_ context.Context, fn func(service.ModerationQuerier) error) error {
			f.mu.Lock()
			f.record("begin")
			f.mu.Unlock()
			err := fn(f)
			f.mu.Lock()
			if err != nil {
				rolledBack = true
				f.record("rollback")
			} else {
				f.record("commit")
			}
			f.mu.Unlock()
			return err
		}
		s := service.NewModerationService(f, service.WithModerationClock(func() time.Time { return modT0 }), service.WithModerationTx(tx))
		if err := act(s); !errors.Is(err, wantErr) {
			t.Fatalf("error = %v, want %v", err, wantErr)
		}
		names := []string{"begin", "LockModerationCheck", "ModerationStatusForReport", "InsertModerationAction", "KeepReport", "RemoveReport", "commit", "rollback", "ReportForModeration"}
		if got := modCallsAmong(f, names...); !reflect.DeepEqual(got, want) {
			t.Errorf("calls = %v, want %v", got, want)
		}
		if rolledBack != wantRolledBack {
			t.Errorf("rolled back = %v, want %v", rolledBack, wantRolledBack)
		}
	}
	t.Run("keep locks the check first inside the transaction", func(t *testing.T) {
		txCase(t, func(s *service.ModerationService) error { _, err := s.Keep(ctx, 5, 7); return err },
			[]string{"begin", "LockModerationCheck", "ModerationStatusForReport", "InsertModerationAction", "KeepReport", "commit", "ReportForModeration"}, nil, false)
	})
	t.Run("remove locks the check first inside the transaction", func(t *testing.T) {
		txCase(t, func(s *service.ModerationService) error {
			_, err := s.Remove(ctx, 5, 7, service.RemovalSpam)
			return err
		},
			[]string{"begin", "LockModerationCheck", "ModerationStatusForReport", "InsertModerationAction", "RemoveReport", "commit", "ReportForModeration"}, nil, false)
	})
	// Amended 2026-11-17 (quick 261117-vvb): the report row lock right after
	// the check row lock is now what finds an unknown id, so the status read
	// is never reached.
	t.Run("a 404 inside the transaction rolls back", func(t *testing.T) {
		txCase(t, func(s *service.ModerationService) error { _, err := s.Keep(ctx, 99, 7); return err },
			[]string{"begin", "LockModerationCheck", "rollback"}, service.ErrReportNotFound, true)
	})
	t.Run("the report row is locked after the check row and before the status read", func(t *testing.T) {
		f := newFake(sqlcgen.ModerationStatusForReportRow{ModerationState: "review", InFlagged: true})
		if _, err := modService(f).Keep(ctx, 5, 7); err != nil {
			t.Fatalf("Keep error = %v", err)
		}
		want := []string{"LockModerationCheck", "LockReportModeration", "ModerationStatusForReport", "InsertModerationAction", "KeepReport", "InsertOwnReportUpdate"}
		if got := modCallsAmong(f, want...); !reflect.DeepEqual(got, want) {
			t.Errorf("calls = %v, want %v", got, want)
		}
	})

	// Quick 261117-vvb: the author's one bell row, chosen from the state the
	// report row lock read before the change.
	ownCases := []struct {
		name   string
		status sqlcgen.ModerationStatusForReportRow
		remove bool
		want   string
	}{
		{"keep of a held report", sqlcgen.ModerationStatusForReportRow{ModerationState: "pending", Severity: "low", Category: "flood", InPending: true}, false, "own_shown"},
		{"keep of a pending serious report that was already showing", sqlcgen.ModerationStatusForReportRow{ModerationState: "pending", Severity: "critical", Category: "flood", InPending: true}, false, ""},
		{"keep of a report hidden for review", sqlcgen.ModerationStatusForReportRow{ModerationState: "review", Severity: "low", Category: "flood", InFlagged: true}, false, "own_kept"},
		{"keep of a hidden critical report", sqlcgen.ModerationStatusForReportRow{ModerationState: "review", Severity: "critical", Category: "flood", InFlagged: true}, false, "own_kept"},
		{"keep of a shown flagged report", sqlcgen.ModerationStatusForReportRow{ModerationState: "clear", Severity: "low", Category: "flood", InFlagged: true}, false, ""},
		{"remove of a shown report", sqlcgen.ModerationStatusForReportRow{ModerationState: "clear", Severity: "low", Category: "flood"}, true, "own_removed"},
		{"remove of a held report", sqlcgen.ModerationStatusForReportRow{ModerationState: "pending", Severity: "low", Category: "flood", InPending: true}, true, "own_removed"},
		{"remove of a report hidden for review", sqlcgen.ModerationStatusForReportRow{ModerationState: "review", Severity: "low", Category: "flood", InFlagged: true}, true, "own_removed"},
	}
	for _, tc := range ownCases {
		t.Run("bell row: "+tc.name, func(t *testing.T) {
			f := newFake(tc.status)
			var err error
			if tc.remove {
				_, err = modService(f).Remove(ctx, 5, 7, service.RemovalSpam)
			} else {
				_, err = modService(f).Keep(ctx, 5, 7)
			}
			if err != nil {
				t.Fatalf("error = %v", err)
			}
			if tc.want == "" {
				if len(f.ownRows) != 0 {
					t.Errorf("bell rows = %v, want none", f.ownRows)
				}
				return
			}
			want := []sqlcgen.InsertOwnReportUpdateParams{{ReportID: 5, Kind: tc.want}}
			if !reflect.DeepEqual(f.ownRows, want) {
				t.Errorf("bell rows = %v, want %v", f.ownRows, want)
			}
		})
	}
	t.Run("bell row: a removed report is already handled and tells nobody again", func(t *testing.T) {
		f := newFake(sqlcgen.ModerationStatusForReportRow{ModerationState: "removed", Severity: "low", Category: "flood"})
		if _, err := modService(f).Remove(ctx, 5, 7, service.RemovalSpam); !errors.Is(err, service.ErrAlreadyHandled) {
			t.Fatalf("error = %v, want ErrAlreadyHandled", err)
		}
		if len(f.ownRows) != 0 {
			t.Errorf("bell rows = %v, want none", f.ownRows)
		}
	})
}
