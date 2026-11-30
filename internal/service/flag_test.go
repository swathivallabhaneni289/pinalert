package service_test

// flag_test.go proves the flag rules of plan 04-20 (D-09, R-01, R-04) without
// a database: the five reasons and their copy, the order of the checks inside
// FlagService.Flag, and the fact that the service can only read one report row
// and insert one flag row.

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"pinalert/internal/moderation"
	"pinalert/internal/service"
	sqlcgen "pinalert/internal/store/sqlc"
)

// The generated Queries value must satisfy the narrow flag querier, because
// NewRouter passes deps.Sessions to NewFlagService.
var _ service.FlagQuerier = (*sqlcgen.Queries)(nil)

// fakeFlagQuerier is the in memory FlagQuerier of these tests.
type fakeFlagQuerier struct {
	row       sqlcgen.ReportVoteContextRow
	readErr   error
	insertErr error
	calls     []string
	inserted  []sqlcgen.InsertReportFlagParams
}

func (f *fakeFlagQuerier) ReportVoteContext(_ context.Context, _ int64) (sqlcgen.ReportVoteContextRow, error) {
	f.calls = append(f.calls, "ReportVoteContext")
	if f.readErr != nil {
		return sqlcgen.ReportVoteContextRow{}, f.readErr
	}
	return f.row, nil
}

func (f *fakeFlagQuerier) InsertReportFlag(_ context.Context, arg sqlcgen.InsertReportFlagParams) (int64, error) {
	f.calls = append(f.calls, "InsertReportFlag")
	if f.insertErr != nil {
		return 0, f.insertErr
	}
	f.inserted = append(f.inserted, arg)
	return 1, nil
}

func TestServerCopyFlag(t *testing.T) {
	messages := []struct {
		name string
		got  string
		want string
	}{
		{"FlagReasonMessage", service.FlagReasonMessage, "Choose a reason to continue."},
		{"FlagOwnReportMessage", service.FlagOwnReportMessage, "You can't flag your own report."},
		{"FlagNotFoundMessage", service.FlagNotFoundMessage, "This report is no longer available."},
		{"FlagAlreadyMessage", service.FlagAlreadyMessage, "You already flagged this report. Moderators will see it."},
		// Quick 261130-kns (owner, 2026-11-30: "if they pick something else
		// they should answer what it is"): the answer to Something else with
		// no note.
		{"FlagNoteNeededMessage", service.FlagNoteNeededMessage, "Tell the moderators what it is."},
	}
	for _, m := range messages {
		t.Run(m.name, func(t *testing.T) {
			if m.got != m.want {
				t.Errorf("%s = %q, want %q", m.name, m.got, m.want)
			}
			assertServerCopy(t, m.got)
		})
	}

	labels := map[service.FlagReason]string{
		service.FlagSpam:      "Spam or gibberish",
		service.FlagAbusive:   "Abusive or hateful",
		service.FlagFalse:     "False or a hoax",
		service.FlagDangerous: "Dangerous or illegal",
		service.FlagOther:     "Something else",
	}
	for reason, want := range labels {
		t.Run("label "+string(reason), func(t *testing.T) {
			got := service.FlagReasonLabel(reason)
			if got != want {
				t.Errorf("FlagReasonLabel(%q) = %q, want %q", reason, got, want)
			}
			assertServerCopy(t, got)
		})
	}
	if got := service.FlagReasonLabel("hoax"); got != "" {
		t.Errorf("FlagReasonLabel(hoax) = %q, want the empty string", got)
	}

	// Quick 261130-kns: only Something else needs a note.
	for _, r := range service.FlagReasons {
		if got, want := r.NeedsNote(), r == service.FlagOther; got != want {
			t.Errorf("%q.NeedsNote() = %v, want %v", r, got, want)
		}
	}
}

// TestFlagOtherNeedsNote pins quick 261130-kns (owner, 2026-11-30: "if they
// pick something else they should answer what it is"): reason other with an
// empty or blank note is refused on field note, every other reason still needs
// no note, and the reasons and length rules still come first.
func TestFlagOtherNeedsNote(t *testing.T) {
	r := func(xs ...service.FlagReason) []service.FlagReason { return xs }
	needed := service.ValidationError{Field: "note", Message: service.FlagNoteNeededMessage}
	tests := []struct {
		name        string
		in          service.FlagInput
		wantErr     *service.ValidationError
		wantReasons []service.FlagReason
		wantNote    string
	}{
		{name: "other with no note", in: service.FlagInput{Reasons: r("other")}, wantErr: &needed},
		{name: "other with spaces", in: service.FlagInput{Reasons: r("other"), Note: "   "}, wantErr: &needed},
		{name: "other with a tab and a newline", in: service.FlagInput{Reasons: r("other"), Note: "\t\n"}, wantErr: &needed},
		{name: "other and spam with no note", in: service.FlagInput{Reasons: r("other", "spam")}, wantErr: &needed},
		// Review fix: a note with no visible character looks empty to a
		// moderator, so with Something else it counts as no note.
		{name: "other with zero width spaces", in: service.FlagInput{Reasons: r("other"), Note: "\u200b\u200b"}, wantErr: &needed},
		{name: "other with joiners, a word joiner and a byte order mark", in: service.FlagInput{Reasons: r("other"), Note: " \u200c\u200d\u2060\ufeff "}, wantErr: &needed},
		{name: "other with a lone accent", in: service.FlagInput{Reasons: r("other"), Note: "\u0301"}, wantErr: &needed},
		{name: "other with a word after a zero width space", in: service.FlagInput{Reasons: r("other"), Note: "\u200bAdvert"}, wantReasons: r("other"), wantNote: "\u200bAdvert"},
		{name: "other with a Telugu word", in: service.FlagInput{Reasons: r("other"), Note: "\u0c2a\u0c4d\u0c30\u0c15\u0c1f\u0c28"}, wantReasons: r("other"), wantNote: "\u0c2a\u0c4d\u0c30\u0c15\u0c1f\u0c28"},
		{name: "other with an emoji", in: service.FlagInput{Reasons: r("other"), Note: "\U0001f695"}, wantReasons: r("other"), wantNote: "\U0001f695"},
		{name: "spam with a zero width space keeps it as before", in: service.FlagInput{Reasons: r("spam"), Note: "\u200b"}, wantReasons: r("spam"), wantNote: "\u200b"},
		{name: "other with a note", in: service.FlagInput{Reasons: r("other"), Note: "  It is an advert. "}, wantReasons: r("other"), wantNote: "It is an advert."},
		{name: "other with a 301 character note is too long", in: service.FlagInput{Reasons: r("other"), Note: strings.Repeat("a", 301)}, wantErr: &service.ValidationError{Field: "note", Message: service.FlagNoteTooLongMessage}},
		{name: "unknown reason comes first", in: service.FlagInput{Reasons: r("other", "hoax")}, wantErr: &service.ValidationError{Field: "reasons", Message: service.FlagReasonsBadMessage}},
		{name: "spam with no note", in: service.FlagInput{Reasons: r("spam")}, wantReasons: r("spam")},
		{name: "abusive with no note", in: service.FlagInput{Reasons: r("abusive")}, wantReasons: r("abusive")},
		{name: "false with no note", in: service.FlagInput{Reasons: r("false")}, wantReasons: r("false")},
		{name: "dangerous with no note", in: service.FlagInput{Reasons: r("dangerous")}, wantReasons: r("dangerous")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			reasons, note, err := service.ValidateFlagInput(tc.in)
			if tc.wantErr != nil {
				var ve service.ValidationError
				if !errors.As(err, &ve) || ve != *tc.wantErr {
					t.Fatalf("err = %v, want %+v", err, *tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("err = %v, want nil", err)
			}
			if !reflect.DeepEqual(reasons, tc.wantReasons) {
				t.Errorf("reasons = %v, want %v", reasons, tc.wantReasons)
			}
			if note != tc.wantNote {
				t.Errorf("note = %q, want %q", note, tc.wantNote)
			}
		})
	}
}

// TestFlagServiceOtherNeedsNote: a Something else flag with no words is
// refused before the report is read, with no text check and no insert, while
// one with words is still screened, so a hateful note is still refused (quick
// 261130-kns).
func TestFlagServiceOtherNeedsNote(t *testing.T) {
	other := int64(9)
	clearRow := sqlcgen.ReportVoteContextRow{Severity: "low", Category: "flood", ModerationState: "clear", ReporterAccountID: &other, ExpiresAt: time.Now().Add(time.Hour)}
	hateful := moderation.Result{Model: "m", Scores: map[string]float64{"hate": 0.99}}
	flag := func(svc *service.FlagService, reasons []service.FlagReason, note string) error {
		return svc.Flag(context.Background(), service.FlagInput{ReportID: 41, AccountID: 7, Reasons: reasons, Note: note})
	}

	t.Run("other with no note touches nothing", func(t *testing.T) {
		for _, note := range []string{"", "  \n"} {
			q := &fakeFlagQuerier{row: clearRow}
			scr := &fakeTextScreener{}
			err := flag(service.NewFlagService(q, service.WithFlagScreener(scr)), []service.FlagReason{service.FlagOther}, note)
			var ve service.ValidationError
			if !errors.As(err, &ve) || ve.Field != "note" || ve.Message != service.FlagNoteNeededMessage {
				t.Errorf("note %q: err = %v, want the note needed error", note, err)
			}
			if len(q.calls) != 0 || scr.calls != 0 || len(q.inserted) != 0 {
				t.Errorf("note %q: calls %v, screens %d, inserts %d, want none", note, q.calls, scr.calls, len(q.inserted))
			}
		}
	})
	t.Run("other with a note is screened and stored", func(t *testing.T) {
		q := &fakeFlagQuerier{row: clearRow}
		scr := &fakeTextScreener{}
		if err := flag(service.NewFlagService(q, service.WithFlagScreener(scr)), []service.FlagReason{service.FlagOther}, "  It is an advert.  "); err != nil {
			t.Fatalf("err = %v", err)
		}
		want := sqlcgen.InsertReportFlagParams{ReportID: 41, AccountID: 7, Reasons: []string{"other"}, Note: strPtr("It is an advert.")}
		if scr.calls != 1 || len(q.inserted) != 1 || !reflect.DeepEqual(q.inserted[0], want) {
			t.Errorf("screens %d, inserted %+v, want 1 and %+v", scr.calls, q.inserted, want)
		}
	})
	t.Run("other with a hateful note is still refused", func(t *testing.T) {
		q := &fakeFlagQuerier{row: clearRow}
		scr := &fakeTextScreener{result: hateful}
		err := flag(service.NewFlagService(q, service.WithFlagScreener(scr)), []service.FlagReason{service.FlagOther}, "some hateful words here")
		var nr service.FlagNoteRejectedError
		if !errors.As(err, &nr) || scr.calls != 1 || len(q.inserted) != 0 {
			t.Errorf("err = %v, screens %d, inserts %d, want a refused note, 1 screen and no insert", err, scr.calls, len(q.inserted))
		}
	})
	t.Run("spam with no note is stored with no note", func(t *testing.T) {
		q := &fakeFlagQuerier{row: clearRow}
		scr := &fakeTextScreener{}
		if err := flag(service.NewFlagService(q, service.WithFlagScreener(scr)), []service.FlagReason{service.FlagSpam}, ""); err != nil {
			t.Fatalf("err = %v", err)
		}
		want := sqlcgen.InsertReportFlagParams{ReportID: 41, AccountID: 7, Reasons: []string{"spam"}}
		if scr.calls != 0 || len(q.inserted) != 1 || !reflect.DeepEqual(q.inserted[0], want) {
			t.Errorf("screens %d, inserted %+v, want 0 and %+v", scr.calls, q.inserted, want)
		}
	})
}

// TestServerCopyReviewHide pins the words of quick 261117-vvb: the four bell
// rows about the reader's own report, as the owner agreed them on 2026-11-17,
// and the flag route's position refusal.
//
// Amended 2026-11-20 (owner on the Phase 4 flag check: "happened because
// someone reported it"): the hidden row says why, because people flagged it.
func TestServerCopyReviewHide(t *testing.T) {
	lines := []struct {
		kind service.UpdateKind
		want string
	}{
		{service.UpdateOwnShown, "Your report passed the text check and is now showing."},
		{service.UpdateOwnReview, "Your report is hidden while it's reviewed, because people flagged it."},
		{service.UpdateOwnKept, "Your report is showing again. Sorry for the wait."},
		{service.UpdateOwnRemoved, "Your report was removed after review."},
	}
	for _, l := range lines {
		t.Run(string(l.kind), func(t *testing.T) {
			got := service.OwnReportLine(l.kind)
			if got != l.want {
				t.Errorf("OwnReportLine(%q) = %q, want %q", l.kind, got, l.want)
			}
			assertServerCopy(t, got)
			if got == service.UnavailableLine {
				t.Errorf("%q reads as no longer available", l.kind)
			}
		})
	}
	if got := service.FlagPositionMessage; got != "Your location could not be read. Try again." {
		t.Errorf("FlagPositionMessage = %q", got)
	}
	assertServerCopy(t, service.FlagPositionMessage)
	if service.FlagHideThreshold != 3 {
		t.Errorf("FlagHideThreshold = %d, want 3 (owner, 2026-11-17)", service.FlagHideThreshold)
	}
}

// TestValidateFlagPosition: a position is optional, and one outside the map is
// refused on its own field before anything is read (quick 261117-vvb).
func TestValidateFlagPosition(t *testing.T) {
	base := service.FlagInput{ReportID: 1, AccountID: 2, Reasons: []service.FlagReason{service.FlagSpam}}
	cases := []struct {
		name  string
		pos   *service.FlagPosition
		field string
	}{
		{"no position", nil, ""},
		{"inside the map", &service.FlagPosition{Latitude: 12.95, Longitude: 77.61}, ""},
		{"the corners", &service.FlagPosition{Latitude: -90, Longitude: 180}, ""},
		{"latitude too far north", &service.FlagPosition{Latitude: 90.1, Longitude: 0}, "latitude"},
		{"longitude too far west", &service.FlagPosition{Latitude: 0, Longitude: -180.1}, "longitude"},
		{"a NaN latitude", &service.FlagPosition{Latitude: nan(), Longitude: 0}, "latitude"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := base
			in.Position = c.pos
			_, _, err := service.ValidateFlagInput(in)
			var ve service.ValidationError
			switch {
			case c.field == "" && err != nil:
				t.Errorf("error = %v, want none", err)
			case c.field != "" && (!errors.As(err, &ve) || ve.Field != c.field || ve.Message != service.FlagPositionMessage):
				t.Errorf("error = %v, want a %s validation error", err, c.field)
			}
		})
	}
	// A refused position makes no read and no write.
	q := &fakeFlagQuerier{}
	in := base
	in.Position = &service.FlagPosition{Latitude: 91, Longitude: 0}
	if err := service.NewFlagService(q).Flag(context.Background(), in); err == nil || len(q.calls) != 0 {
		t.Errorf("Flag with a bad position: error %v, calls %v; want an error and no call", err, q.calls)
	}
}

// nan is a NaN computed at run time.
func nan() float64 {
	zero := 0.0
	return zero / zero
}

// TestFlagStoresOnlyTheCell: the plain querier path stores the place cell of
// the position at the voter precision, and nil with no position.
func TestFlagStoresOnlyTheCell(t *testing.T) {
	other := int64(9)
	row := sqlcgen.ReportVoteContextRow{Severity: "low", Category: "flood", ModerationState: "clear", ReporterAccountID: &other, ExpiresAt: time.Now().Add(time.Hour)}
	q := &fakeFlagQuerier{row: row}
	svc := service.NewFlagService(q)
	ctx := context.Background()
	if err := svc.Flag(ctx, service.FlagInput{ReportID: 1, AccountID: 2, Reasons: []service.FlagReason{service.FlagSpam},
		Position: &service.FlagPosition{Latitude: 12.9716, Longitude: 77.5946}}); err != nil {
		t.Fatalf("Flag: %v", err)
	}
	if err := svc.Flag(ctx, service.FlagInput{ReportID: 1, AccountID: 3, Reasons: []service.FlagReason{service.FlagSpam}}); err != nil {
		t.Fatalf("Flag: %v", err)
	}
	if len(q.inserted) != 2 {
		t.Fatalf("%d inserts, want 2", len(q.inserted))
	}
	if c := q.inserted[0].FlaggerCell; c == nil || *c != "tdr1v9q" {
		t.Errorf("cell = %v, want tdr1v9q", c)
	}
	if c := q.inserted[1].FlaggerCell; c != nil {
		t.Errorf("cell with no position = %q, want nil", *c)
	}
}

func TestFlagReasons(t *testing.T) {
	want := []service.FlagReason{"spam", "abusive", "false", "dangerous", "other"}
	if !reflect.DeepEqual(service.FlagReasons, want) {
		t.Fatalf("FlagReasons = %v, want %v", service.FlagReasons, want)
	}
	seen := map[string]service.FlagReason{}
	for _, r := range service.FlagReasons {
		if !r.Valid() {
			t.Errorf("%q should be valid", r)
		}
		label := service.FlagReasonLabel(r)
		if label == "" {
			t.Errorf("%q has no label", r)
		}
		if prev, dup := seen[label]; dup {
			t.Errorf("label %q is shared by %q and %q", label, prev, r)
		}
		seen[label] = r
	}
	for _, bad := range []service.FlagReason{"", "Spam", "hoax", "spam "} {
		if bad.Valid() {
			t.Errorf("%q should not be valid", bad)
		}
	}
}

func TestFlagServiceRules(t *testing.T) {
	const reportID, accountID int64 = 41, 7
	other := int64(9)
	self := accountID

	row := func(sev service.Severity, cat service.Category, mod service.ModerationState, reporter *int64) sqlcgen.ReportVoteContextRow {
		return sqlcgen.ReportVoteContextRow{
			Severity:          string(sev),
			Category:          string(cat),
			ModerationState:   string(mod),
			ReporterAccountID: reporter,
			ExpiresAt:         time.Now().Add(time.Hour),
		}
	}
	expired := row(service.SeverityLow, service.CategoryFlood, service.ModerationClear, &other)
	expired.ExpiresAt = time.Now().Add(-time.Hour)

	boom := errors.New("boom")

	tests := []struct {
		name       string
		reason     service.FlagReason
		note       string // Amended 2026-11-30 (owner, quick 261130-kns): other needs a note
		row        sqlcgen.ReportVoteContextRow
		readErr    error
		insertErr  error
		wantErr    error // matched with errors.Is
		wantVal    bool  // a ValidationError on field reason
		wantOther  bool  // a wrapped, non sentinel error
		wantCalls  []string
		wantInsert int
	}{
		{name: "invalid reason makes no call", reason: "hoax", row: row("low", "flood", "clear", &other), wantVal: true, wantCalls: nil},
		{name: "empty reason makes no call", reason: "", row: row("low", "flood", "clear", &other), wantVal: true, wantCalls: nil},
		{name: "missing report", reason: service.FlagSpam, readErr: pgx.ErrNoRows, wantErr: service.ErrReportNotFound, wantCalls: []string{"ReportVoteContext"}},
		{name: "read error is wrapped", reason: service.FlagSpam, readErr: boom, wantErr: boom, wantOther: true, wantCalls: []string{"ReportVoteContext"}},
		{name: "removed low report", reason: service.FlagSpam, row: row(service.SeverityLow, service.CategoryFlood, service.ModerationRemoved, &other), wantErr: service.ErrReportNotFound, wantCalls: []string{"ReportVoteContext"}},
		{name: "removed critical report", reason: service.FlagSpam, row: row(service.SeverityCritical, service.CategoryFlood, service.ModerationRemoved, &other), wantErr: service.ErrReportNotFound, wantCalls: []string{"ReportVoteContext"}},
		{name: "pending low report", reason: service.FlagSpam, row: row(service.SeverityLow, service.CategoryFlood, service.ModerationPending, &other), wantErr: service.ErrReportNotFound, wantCalls: []string{"ReportVoteContext"}},
		{name: "pending critical report is published", reason: service.FlagFalse, row: row(service.SeverityCritical, service.CategoryFlood, service.ModerationPending, &other), wantCalls: []string{"ReportVoteContext", "InsertReportFlag"}, wantInsert: 1},
		{name: "pending low rescue needed is published", reason: service.FlagDangerous, row: row(service.SeverityLow, service.CategoryRescueNeeded, service.ModerationPending, &other), wantCalls: []string{"ReportVoteContext", "InsertReportFlag"}, wantInsert: 1},
		{name: "clear report", reason: service.FlagAbusive, row: row(service.SeverityLow, service.CategoryFlood, service.ModerationClear, &other), wantCalls: []string{"ReportVoteContext", "InsertReportFlag"}, wantInsert: 1},
		// Amended 2026-11-30 (owner, quick 261130-kns): Something else now
		// carries a note, so this case still reaches the insert.
		{name: "zero moderation value reads as clear", reason: service.FlagOther, note: "an advert", row: row(service.SeverityLow, service.CategoryFlood, "", &other), wantCalls: []string{"ReportVoteContext", "InsertReportFlag"}, wantInsert: 1},
		{name: "own report", reason: service.FlagSpam, row: row(service.SeverityLow, service.CategoryFlood, service.ModerationClear, &self), wantErr: service.ErrFlagOwnReport, wantCalls: []string{"ReportVoteContext"}},
		{name: "own removed report reads as not found", reason: service.FlagSpam, row: row(service.SeverityLow, service.CategoryFlood, service.ModerationRemoved, &self), wantErr: service.ErrReportNotFound, wantCalls: []string{"ReportVoteContext"}},
		{name: "report with no reporter account", reason: service.FlagSpam, row: row(service.SeverityLow, service.CategoryFlood, service.ModerationClear, nil), wantCalls: []string{"ReportVoteContext", "InsertReportFlag"}, wantInsert: 1},
		{name: "expired report can still be flagged", reason: service.FlagSpam, row: expired, wantCalls: []string{"ReportVoteContext", "InsertReportFlag"}, wantInsert: 1},
		{name: "repeat flag", reason: service.FlagSpam, row: row(service.SeverityLow, service.CategoryFlood, service.ModerationClear, &other), insertErr: pgx.ErrNoRows, wantErr: service.ErrAlreadyFlagged, wantCalls: []string{"ReportVoteContext", "InsertReportFlag"}},
		{name: "insert error is wrapped", reason: service.FlagSpam, row: row(service.SeverityLow, service.CategoryFlood, service.ModerationClear, &other), insertErr: boom, wantErr: boom, wantOther: true, wantCalls: []string{"ReportVoteContext", "InsertReportFlag"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			q := &fakeFlagQuerier{row: tc.row, readErr: tc.readErr, insertErr: tc.insertErr}
			svc := service.NewFlagService(q)
			// Amended 2026-10-22 by plan 04-31 (owner): a flag carries a set of
			// reasons. Each case sends its one reason as a one element set, and
			// the empty case sends no reason at all.
			var reasons []service.FlagReason
			if tc.reason != "" {
				reasons = []service.FlagReason{tc.reason}
			}
			err := svc.Flag(context.Background(), service.FlagInput{ReportID: reportID, AccountID: accountID, Reasons: reasons, Note: tc.note})

			switch {
			case tc.wantVal:
				var ve service.ValidationError
				// Amended 2026-10-22 by plan 04-31 (owner): the field is reasons, and
				// an unknown reason has its own message; no reason at all keeps
				// FlagReasonMessage.
				wantMsg := service.FlagReasonsBadMessage
				if tc.reason == "" {
					wantMsg = service.FlagReasonMessage
				}
				if !errors.As(err, &ve) || ve.Field != "reasons" || ve.Message != wantMsg {
					t.Errorf("err = %v, want ValidationError on reasons with %q", err, wantMsg)
				}
			case tc.wantErr != nil:
				if !errors.Is(err, tc.wantErr) {
					t.Errorf("err = %v, want errors.Is %v", err, tc.wantErr)
				}
				if tc.wantOther {
					for _, s := range []error{service.ErrReportNotFound, service.ErrFlagOwnReport, service.ErrAlreadyFlagged} {
						if errors.Is(err, s) {
							t.Errorf("err = %v must not be the sentinel %v", err, s)
						}
					}
				}
			default:
				if err != nil {
					t.Errorf("err = %v, want nil", err)
				}
			}

			if fmt.Sprint(q.calls) != fmt.Sprint(tc.wantCalls) {
				t.Errorf("calls = %v, want %v", q.calls, tc.wantCalls)
			}
			if len(q.inserted) != tc.wantInsert {
				t.Fatalf("inserted %d flags, want %d", len(q.inserted), tc.wantInsert)
			}
			if tc.wantInsert == 1 {
				want := sqlcgen.InsertReportFlagParams{ReportID: reportID, AccountID: accountID, Reasons: []string{string(tc.reason)}}
				if tc.note != "" {
					want.Note = strPtr(tc.note)
				}
				if !reflect.DeepEqual(q.inserted[0], want) {
					t.Errorf("inserted %+v, want %+v", q.inserted[0], want)
				}
			}
		})
	}
}

func TestFlagQuerierCannotWriteReports(t *testing.T) {
	typ := reflect.TypeOf((*service.FlagQuerier)(nil)).Elem()
	if typ.NumMethod() != 2 {
		t.Fatalf("FlagQuerier has %d methods, want 2", typ.NumMethod())
	}
	var names []string
	for i := 0; i < typ.NumMethod(); i++ {
		names = append(names, typ.Method(i).Name)
	}
	sort.Strings(names)
	if fmt.Sprint(names) != "[InsertReportFlag ReportVoteContext]" {
		t.Errorf("FlagQuerier methods = %v, want InsertReportFlag and ReportVoteContext", names)
	}
}

// TestValidateFlagInput pins the shape rules of plan 04-31: at least one
// reason, every reason known and none twice, the set returned in the dialog's
// order, and a note of at most 300 characters after trimming, where empty
// means none.
func TestValidateFlagInput(t *testing.T) {
	r := func(xs ...service.FlagReason) []service.FlagReason { return xs }
	long300 := strings.Repeat("అ", 300) // 300 Telugu letters, 900 bytes
	tests := []struct {
		name        string
		in          service.FlagInput
		wantReasons []service.FlagReason
		wantNote    string
		wantField   string
		wantMsg     string
	}{
		{name: "no reasons", in: service.FlagInput{}, wantField: "reasons", wantMsg: service.FlagReasonMessage},
		{name: "empty list", in: service.FlagInput{Reasons: r()}, wantField: "reasons", wantMsg: service.FlagReasonMessage},
		{name: "unknown reason", in: service.FlagInput{Reasons: r("spam", "hoax")}, wantField: "reasons", wantMsg: service.FlagReasonsBadMessage},
		{name: "empty reason", in: service.FlagInput{Reasons: r("")}, wantField: "reasons", wantMsg: service.FlagReasonsBadMessage},
		{name: "duplicate reason", in: service.FlagInput{Reasons: r("false", "false")}, wantField: "reasons", wantMsg: service.FlagReasonsBadMessage},
		// Amended 2026-11-30 (owner, quick 261130-kns): these three send
		// Something else, which now needs a note, so each carries one.
		{name: "one reason", in: service.FlagInput{Reasons: r("other"), Note: "an advert"}, wantReasons: r("other"), wantNote: "an advert"},
		{name: "set is put in dialog order", in: service.FlagInput{Reasons: r("other", "spam", "false"), Note: "an advert"}, wantReasons: r("spam", "false", "other"), wantNote: "an advert"},
		{name: "all five", in: service.FlagInput{Reasons: r("dangerous", "other", "false", "abusive", "spam"), Note: "an advert"}, wantReasons: r("spam", "abusive", "false", "dangerous", "other"), wantNote: "an advert"},
		{name: "note is trimmed", in: service.FlagInput{Reasons: r("false"), Note: "  old photo from 2019 \n"}, wantReasons: r("false"), wantNote: "old photo from 2019"},
		{name: "blank note means none", in: service.FlagInput{Reasons: r("false"), Note: " \t\n "}, wantReasons: r("false"), wantNote: ""},
		{name: "300 characters after trimming", in: service.FlagInput{Reasons: r("false"), Note: "  " + long300 + "  "}, wantReasons: r("false"), wantNote: long300},
		{name: "301 characters", in: service.FlagInput{Reasons: r("false"), Note: long300 + "a"}, wantField: "note", wantMsg: service.FlagNoteTooLongMessage},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			reasons, note, err := service.ValidateFlagInput(tc.in)
			if tc.wantField != "" {
				var ve service.ValidationError
				if !errors.As(err, &ve) || ve.Field != tc.wantField || ve.Message != tc.wantMsg {
					t.Fatalf("err = %v, want ValidationError on %s with %q", err, tc.wantField, tc.wantMsg)
				}
				return
			}
			if err != nil {
				t.Fatalf("err = %v, want nil", err)
			}
			if !reflect.DeepEqual(reasons, tc.wantReasons) {
				t.Errorf("reasons = %v, want %v", reasons, tc.wantReasons)
			}
			if note != tc.wantNote {
				t.Errorf("note = %q, want %q", note, tc.wantNote)
			}
		})
	}
}

// TestFlagServiceNote pins how the note is stored and screened (plan 04-31):
// the set and the trimmed note reach the insert, a blank note is NULL and is
// never screened, a note goes through the description's abuse screen but not
// its gibberish rule, so a one word note is stored (owner, 2026-10-23), an
// abusive note is refused and stores nothing, a note
// whose check did not finish is still stored, and a 404 or a 403 never costs
// a screener call.
func TestFlagServiceNote(t *testing.T) {
	other := int64(9)
	self := int64(7)
	clearRow := sqlcgen.ReportVoteContextRow{Severity: "low", Category: "flood", ModerationState: "clear", ReporterAccountID: &other, ExpiresAt: time.Now().Add(time.Hour)}
	own := clearRow
	own.ReporterAccountID = &self
	hateful := moderation.Result{Model: "m", Scores: map[string]float64{"hate": 0.99}}
	borderline := moderation.Result{Model: "m", Scores: map[string]float64{"harassment": 0.5}}

	tests := []struct {
		name        string
		row         sqlcgen.ReportVoteContextRow
		readErr     error
		note        string
		screen      moderation.Result
		screenErr   error
		noScreener  bool
		wantReject  service.RejectReason
		wantErr     error
		wantScreens int
		wantNote    *string
		wantInsert  int
	}{
		{name: "no note is NULL and not screened", row: clearRow, wantInsert: 1},
		{name: "blank note is NULL and not screened", row: clearRow, note: "   ", wantInsert: 1},
		{name: "a note is trimmed, screened once and stored", row: clearRow, note: "  The photo is from 2019.  ", wantScreens: 1, wantNote: strPtr("The photo is from 2019."), wantInsert: 1},
		{name: "a one word note fake is stored", row: clearRow, note: "fake", wantScreens: 1, wantNote: strPtr("fake"), wantInsert: 1},
		{name: "a one word note duplicate is stored", row: clearRow, note: " duplicate ", wantScreens: 1, wantNote: strPtr("duplicate"), wantInsert: 1},
		{name: "a short note old is stored", row: clearRow, note: "old", wantScreens: 1, wantNote: strPtr("old"), wantInsert: 1},
		{name: "a one word note is stored without a screener", row: clearRow, note: "fake", noScreener: true, wantNote: strPtr("fake"), wantInsert: 1},
		{name: "a hateful note is refused", row: clearRow, note: "some hateful words here", screen: hateful, wantScreens: 1, wantReject: service.RejectHateful},
		{name: "a borderline note is stored", row: clearRow, note: "some sharp words here", screen: borderline, wantScreens: 1, wantNote: strPtr("some sharp words here"), wantInsert: 1},
		{name: "an unfinished check still stores the note", row: clearRow, note: "the water has gone down", screenErr: &moderation.CallError{Transient: true}, wantScreens: 1, wantNote: strPtr("the water has gone down"), wantInsert: 1},
		{name: "own report is not screened", row: own, note: "some words here", wantErr: service.ErrFlagOwnReport},
		{name: "missing report is not screened", readErr: pgx.ErrNoRows, note: "some words here", wantErr: service.ErrReportNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			q := &fakeFlagQuerier{row: tc.row, readErr: tc.readErr}
			scr := &fakeTextScreener{result: tc.screen, err: tc.screenErr}
			svc := service.NewFlagService(q, service.WithFlagScreener(scr))
			if tc.noScreener {
				svc = service.NewFlagService(q)
			}
			// Amended 2026-11-30 (owner, quick 261130-kns): Something else now
			// needs a note, so the set is false and dangerous and the no note
			// and blank note cases still test a NULL note.
			err := svc.Flag(context.Background(), service.FlagInput{
				ReportID: 41, AccountID: self, Reasons: []service.FlagReason{"dangerous", "false"}, Note: tc.note,
			})
			switch {
			case tc.wantReject != "":
				var nr service.FlagNoteRejectedError
				if !errors.As(err, &nr) || nr.Reason != tc.wantReject || !errors.Is(err, service.ErrFlagNoteRejected) {
					t.Errorf("err = %v, want FlagNoteRejectedError %q", err, tc.wantReject)
				}
			case tc.wantErr != nil:
				if !errors.Is(err, tc.wantErr) {
					t.Errorf("err = %v, want %v", err, tc.wantErr)
				}
			default:
				if err != nil {
					t.Errorf("err = %v, want nil", err)
				}
			}
			if scr.calls != tc.wantScreens {
				t.Errorf("screener calls = %d, want %d", scr.calls, tc.wantScreens)
			}
			if len(q.inserted) != tc.wantInsert {
				t.Fatalf("inserted %d flags, want %d", len(q.inserted), tc.wantInsert)
			}
			if tc.wantInsert == 1 {
				want := sqlcgen.InsertReportFlagParams{ReportID: 41, AccountID: self, Reasons: []string{"false", "dangerous"}, Note: tc.wantNote}
				if !reflect.DeepEqual(q.inserted[0], want) {
					t.Errorf("inserted %+v, want %+v", q.inserted[0], want)
				}
			}
		})
	}
}

// TestScreenAbuseSkipsGibberish pins the split of plan 04-31's follow up
// (owner, 2026-10-23): ScreenAbuse, which the Flag note uses, never applies
// the gibberish rule, while CheckText, which the report description uses,
// still does, and both refuse abuse the same way.
func TestScreenAbuseSkipsGibberish(t *testing.T) {
	ctx := context.Background()
	pass := &fakeTextScreener{result: moderation.Result{Model: "m", Scores: map[string]float64{"hate": 0.01}}}
	for _, text := range []string{"fake", "duplicate", "old", "asdfffffffffffff"} {
		if got := service.ScreenAbuse(ctx, pass, text); got.Outcome != service.TextClear {
			t.Errorf("ScreenAbuse(%q) = %+v, want clear", text, got)
		}
		if got := service.ScreenAbuse(ctx, nil, text); got.Outcome != service.TextClear {
			t.Errorf("ScreenAbuse(%q) with no screener = %+v, want clear", text, got)
		}
		if got := service.CheckText(ctx, pass, text); got.Outcome != service.TextRejected || got.Reason != service.RejectGibberish {
			t.Errorf("CheckText(%q) = %+v, want the gibberish reject it always gave", text, got)
		}
	}
	for _, tc := range []struct {
		key  string
		want service.RejectReason
	}{{"hate", service.RejectHateful}, {"harassment", service.RejectHarassing}, {"sexual", service.RejectSexual}} {
		abusive := &fakeTextScreener{result: moderation.Result{Model: "m", Scores: map[string]float64{tc.key: 0.99}}}
		if got := service.ScreenAbuse(ctx, abusive, "fake"); got.Outcome != service.TextRejected || got.Reason != tc.want {
			t.Errorf("ScreenAbuse with %s 0.99 = %+v, want rejected %s", tc.key, got, tc.want)
		}
	}
}
