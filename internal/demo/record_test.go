package demo

import (
	"context"
	"strings"
	"testing"
	"time"
	"unicode"

	"pinalert/internal/service"
	sqlcgen "pinalert/internal/store/sqlc"
)

func recordWorld(t *testing.T) *World {
	t.Helper()
	w := NewWorld("abcdefghijklmnopqrstuv", time.Now)
	SeedSetup(w)
	return w
}

func TestSeedSetupWritesTheVisitorRecord(t *testing.T) {
	w := recordWorld(t)
	ctx := context.Background()

	rows, err := w.q.ProfileReportCandidates(ctx, sqlcgen.ProfileReportCandidatesParams{
		AccountID: VisitorAccountID, Since: w.Now().Add(-service.ProfileReportsWindow), RowLimit: 100})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != len(visitorRecord) {
		t.Fatalf("the visitor has %d record rows, want %d", len(rows), len(visitorRecord))
	}
	now := w.Now()
	for _, row := range rows {
		age := now.Sub(row.CreatedAt)
		if age <= service.HistoryWindow+day {
			t.Errorf("report %d is only %v old, it would reach the feed windows", row.ID, age)
		}
		if age >= service.ProfileReportsWindow {
			t.Errorf("report %d is %v old, past the profile window", row.ID, age)
		}
		if row.AreaName == nil || *row.AreaName == "" {
			t.Errorf("report %d has no stored area name", row.ID)
		}
	}
	// Newest first: the 9 day report is first, the 24 day report last.
	if rows[0].Description != visitorRecord[0].description || rows[len(rows)-1].Description != visitorRecord[len(visitorRecord)-1].description {
		t.Errorf("order wrong: %q ... %q", rows[0].Description, rows[len(rows)-1].Description)
	}
	for i, rr := range visitorRecord {
		if rr.place.name != *rows[i].AreaName {
			t.Errorf("row %d area = %q, want %q", i, *rows[i].AreaName, rr.place.name)
		}
	}

	if got := w.Activity(); len(got.Posted)+len(got.Confirmed)+len(got.Disputed)+len(got.Resolved) != 0 {
		t.Errorf("the record leaked into Activity: %+v", got)
	}
	if st := w.Steps(); st.Posted || st.Confirmed || st.Voted {
		t.Errorf("the record leaked into the step line: %+v", st)
	}
	if len(w.plans) != 0 || w.ownConfirmed {
		t.Errorf("the record planned neighbour votes or set ownConfirmed: plans=%d own=%v", len(w.plans), w.ownConfirmed)
	}
	if off := w.offset.Load(); off != 0 {
		t.Errorf("clock offset = %d after SeedSetup, want 0", off)
	}
	// Practice posting keeps its free slots: the seed takes ids 1 to 20, the
	// record the next five, and the world holds 40.
	if free := MaxReportsPerWorld - w.q.reportCount(); free < 10 {
		t.Errorf("only %d free report slots are left for practice", free)
	}
}

func TestVisitorProfileHasStarsAndATag(t *testing.T) {
	w := recordWorld(t)
	p, err := w.VisitorProfile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if p.StarsNumber == "" {
		t.Errorf("no stars: tag %q", p.TagWord)
	}
	if p.TagWord == "" {
		t.Error("no tag word")
	}
	if p.Username != VisitorUsername || p.Name != VisitorName || p.HomeAreaName != PretendPlace || !p.IsSelf {
		t.Errorf("header wrong: %+v", p)
	}
	if p.FollowersCount != 3 || p.FollowingCount != 2 {
		t.Errorf("counts = %d / %d, want 3 / 2", p.FollowersCount, p.FollowingCount)
	}
}

func TestVisitorRecordDescriptionsHaveNoPersonalData(t *testing.T) {
	banned := []string{"Road No", "Door No", "H.No", "Flat", "@"}
	for _, rr := range visitorRecord {
		d := rr.description
		if len([]rune(d)) >= 200 || digitRun.MatchString(d) {
			t.Errorf("description too long or holds a digit run: %q", d)
		}
		for _, b := range banned {
			if strings.Contains(d, b) {
				t.Errorf("description holds %q: %q", b, d)
			}
		}
		for _, ch := range d {
			if !(ch >= 0x20 && ch < 0x7f) && !unicode.Is(unicode.Telugu, ch) {
				t.Errorf("description holds the character %q: %q", ch, d)
			}
		}
	}
}

func TestVisitorFollowersAndFollowingAreInOrder(t *testing.T) {
	w := NewWorld("abcdefghijklmnopqrstuv", time.Now)
	got := strings.Join(w.VisitorFollowers(), ",")
	if got != "budameru_watch,relief_volunteer,canal_side_home" {
		t.Errorf("followers = %s", got)
	}
	got = strings.Join(w.VisitorFollowing(), ",")
	if got != "budameru_watch,relief_volunteer" {
		t.Errorf("following = %s", got)
	}
}

func TestVisitorProfileOpenerOnlyOpensTheVisitorsOwnRecord(t *testing.T) {
	w := recordWorld(t)
	ctx := context.Background()
	rows, _ := w.q.ProfileReportCandidates(ctx, sqlcgen.ProfileReportCandidatesParams{
		AccountID: VisitorAccountID, Since: w.Now().Add(-service.ProfileReportsWindow), RowLimit: 100})
	id := rows[0].ID
	o := visitorProfileOpener{w: w}
	if ok, err := o.OpensOnProfile(ctx, id, VisitorAccountID, VisitorAccountID, w.Now()); err != nil || !ok {
		t.Errorf("own record: ok=%v err=%v", ok, err)
	}
	if ok, _ := o.OpensOnProfile(ctx, id, SeedReporterAccountBase, VisitorAccountID, w.Now()); ok {
		t.Error("someone else's report opened")
	}
	if ok, _ := o.OpensOnProfile(ctx, 1, VisitorAccountID, VisitorAccountID, w.Now()); ok {
		t.Error("a report that is not in the record opened")
	}
	// The comments of a record row load through the real service.
	if _, err := w.Comments.List(ctx, id, VisitorAccountID, 0); err != nil {
		t.Errorf("comments of a record row: %v", err)
	}
}
