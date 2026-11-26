package demo

// memcomments_test.go pins the report page part of the in memory twin (quick
// 261127-03h): the vote log behind the history.

import (
	"context"
	"testing"
	"time"

	sqlcgen "pinalert/internal/store/sqlc"
)

func TestTimelineVoteLogMemQuerier(t *testing.T) {
	ctx := context.Background()
	w := seededWorld(t)
	if w.Timeline == nil {
		t.Fatal("a world must carry the real history service")
	}

	// The first seed report has three confirmations, the second two.
	all, err := w.q.TimelineVoteLog(ctx, sqlcgen.TimelineVoteLogParams{ReportID: 1, RowCap: 100})
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("report 1 vote log has %d rows, want 3", len(all))
	}
	for i, row := range all {
		if i > 0 && row.ID <= all[i-1].ID {
			t.Fatalf("vote log not in id order: %+v", all)
		}
		if row.Kind == "" || row.Value == "" || row.GeohashCell == "" || row.CreatedAt.IsZero() {
			t.Fatalf("row %d lacks a column: %+v", i, row)
		}
	}
	other, err := w.q.TimelineVoteLog(ctx, sqlcgen.TimelineVoteLogParams{ReportID: 2, RowCap: 100})
	if err != nil {
		t.Fatal(err)
	}
	if len(other) != 2 {
		t.Fatalf("report 2 vote log has %d rows, want 2", len(other))
	}
	for _, row := range other {
		for _, mine := range all {
			if row.ID == mine.ID {
				t.Fatalf("vote %d is in the log of both reports", row.ID)
			}
		}
	}

	capped, err := w.q.TimelineVoteLog(ctx, sqlcgen.TimelineVoteLogParams{ReportID: 1, RowCap: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(capped) != 2 || capped[0].ID != all[0].ID || capped[1].ID != all[1].ID {
		t.Fatalf("capped log = %+v, want the first two of %+v", capped, all)
	}
	none, err := w.q.TimelineVoteLog(ctx, sqlcgen.TimelineVoteLogParams{ReportID: 9999, RowCap: 100})
	if err != nil || len(none) != 0 {
		t.Fatalf("an unknown report's log = %v, %v, want empty", none, err)
	}
}

func TestTimelineThroughTheWorld(t *testing.T) {
	ctx := context.Background()
	w := NewWorld("abcdefghijklmnopqrstuv", time.Now)
	res, err := w.PostPractice(ctx, practiceInput())
	if err != nil {
		t.Fatal(err)
	}
	events, err := w.Timeline.Timeline(ctx, res.Report.ID, VisitorAccountID)
	if err != nil {
		t.Fatalf("Timeline: %v", err)
	}
	if len(events) == 0 || events[0].Kind != "posted" {
		t.Fatalf("the practice report history = %+v, want it to start with posted", events)
	}
}
