package demo

import (
	"context"
	"errors"
	"testing"
	"time"

	"pinalert/internal/service"
)

// confirmedPracticeWorld posts a practice report in a seeded world, lets the
// pretend neighbours confirm it and returns the world, its clock and the
// report's id.
func confirmedPracticeWorld(t *testing.T) (*World, *fakeClock, int64) {
	t.Helper()
	clk := newFakeClock()
	w := NewWorld("abcdefghijklmnopqrstuv", clk.Now)
	SeedSetup(w)
	ctx := context.Background()
	res, err := w.PostPractice(ctx, practiceInput())
	if err != nil {
		t.Fatal(err)
	}
	clk.Advance(8 * time.Second)
	if err := w.ApplyDue(ctx); err != nil {
		t.Fatal(err)
	}
	return w, clk, res.Report.ID
}

// A fresh seeded world has no bell rows at all. The record's reports are older
// than the bell's 7 day window, but the test reads the row list itself, so the
// bell rule never silently leans on their age.
func TestFreshWorldHasNoBellRows(t *testing.T) {
	w := NewWorld("abcdefghijklmnopqrstuv", time.Now)
	SeedSetup(w)
	ctx := context.Background()
	if err := w.ApplyDue(ctx); err != nil {
		t.Fatal(err)
	}
	if n := w.UpdateRowCount(); n != 0 {
		t.Fatalf("a fresh world holds %d bell rows, want 0", n)
	}
	page, err := w.Updates(ctx, service.BellListSize)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 0 || page.Unread != 0 || page.Total != 0 {
		t.Fatalf("a fresh bell is not empty: %+v", page)
	}
}

func TestBellRowAppearsOnceAtTheThreshold(t *testing.T) {
	clk := newFakeClock()
	w := NewWorld("abcdefghijklmnopqrstuv", clk.Now)
	ctx := context.Background()
	if _, err := w.PostPractice(ctx, practiceInput()); err != nil {
		t.Fatal(err)
	}
	// Before the threshold, one neighbour has confirmed and there is no row: the
	// real bell has none for a single confirmation. Amended 2026-12-09: the
	// steps follow NeighbourInterval (now 2 s, they were a fixed 4 s).
	clk.Advance(NeighbourInterval)
	if err := w.ApplyDue(ctx); err != nil {
		t.Fatal(err)
	}
	if n := w.UpdateRowCount(); n != 0 {
		t.Fatalf("one confirmation made %d rows, want 0", n)
	}
	clk.Advance(NeighbourInterval)
	if err := w.ApplyDue(ctx); err != nil {
		t.Fatal(err)
	}
	if n := w.UpdateRowCount(); n != 1 {
		t.Fatalf("at the threshold the world holds %d rows, want 1", n)
	}
	// Later reads never add a second row for the same report.
	clk.Advance(time.Minute)
	if err := w.ApplyDue(ctx); err != nil {
		t.Fatal(err)
	}
	if n := w.UpdateRowCount(); n != 1 {
		t.Fatalf("a later read made it %d rows, want 1", n)
	}
}

func TestBellRowWordsComeFromTheService(t *testing.T) {
	w, _, id := confirmedPracticeWorld(t)
	ctx := context.Background()
	page, err := w.Updates(ctx, service.BellListSize)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Unread != 1 || page.Total != 1 {
		t.Fatalf("page = %+v, want one unread row", page)
	}
	item := page.Items[0]
	v := viewOf(t, w, id)
	if item.Kind != service.UpdateReachedLive || !item.Available || !item.Unread {
		t.Errorf("row = %+v", item)
	}
	if item.ReportID == nil || *item.ReportID != id {
		t.Errorf("report id = %v, want %d", item.ReportID, id)
	}
	if item.Event != service.EventLine(service.UpdateReachedLive) {
		t.Errorf("event = %q", item.Event)
	}
	if want := service.UpdateTrustLine(service.UpdateReachedLive, v.Trust, v.View, v.ConfirmedByPeople); item.Trust != want || item.Trust == "" {
		t.Errorf("trust = %q, want %q", item.Trust, want)
	}
	if want := service.ReportFirstLine(v.Report, false); item.ReportLine != want || item.ReportLine == "" {
		t.Errorf("report line = %q, want %q", item.ReportLine, want)
	}
	if item.Category != v.Category || item.Severity != v.Severity {
		t.Errorf("category and severity = %v %v, want %v %v", item.Category, item.Severity, v.Category, v.Severity)
	}
	if item.Area != "" || item.ProfilePath != "" || item.ReviewReportID != nil {
		t.Errorf("a practice row carries more than the real one does: %+v", item)
	}
}

func TestBellReadDismissAndClear(t *testing.T) {
	w, clk, _ := confirmedPracticeWorld(t)
	ctx := context.Background()
	page, _ := w.Updates(ctx, service.BellListSize)
	item := page.Items[0]

	// Mark read.
	var ve service.ValidationError
	if err := w.MarkUpdatesRead(0); !errors.As(err, &ve) || ve.Field != "up_to" || ve.Message != service.UpToMessage {
		t.Fatalf("MarkUpdatesRead(0) = %v", err)
	}
	if err := w.MarkUpdatesRead(item.ID); err != nil {
		t.Fatal(err)
	}
	page, _ = w.Updates(ctx, service.BellListSize)
	if page.Unread != 0 || len(page.Items) != 1 || page.Items[0].Unread {
		t.Fatalf("after read: %+v", page)
	}

	// Dismiss: the two field errors, a stale created_at that leaves the row,
	// then the real one.
	if err := w.DismissUpdate(0, item.CreatedAt); !errors.As(err, &ve) || ve.Field != "id" || ve.Message != service.RemoveIDMessage {
		t.Fatalf("DismissUpdate(0) = %v", err)
	}
	if err := w.DismissUpdate(item.ID, time.Time{}); !errors.As(err, &ve) || ve.Field != "created_at" || ve.Message != service.ShownAtMessage {
		t.Fatalf("DismissUpdate no created_at = %v", err)
	}
	if err := w.DismissUpdate(item.ID+50, item.CreatedAt); err != nil {
		t.Fatalf("an unknown id answers no error, got %v", err)
	}
	if err := w.DismissUpdate(item.ID, item.CreatedAt.Add(-time.Second)); err != nil {
		t.Fatal(err)
	}
	if page, _ = w.Updates(ctx, service.BellListSize); len(page.Items) != 1 {
		t.Fatalf("a created_at older than the row's must leave it, got %d rows", len(page.Items))
	}
	if err := w.DismissUpdate(item.ID, item.CreatedAt); err != nil {
		t.Fatal(err)
	}
	if page, _ = w.Updates(ctx, service.BellListSize); len(page.Items) != 0 {
		t.Fatalf("after dismiss: %+v", page)
	}

	// Clear: a second practice report, then Clear all with the list's own bounds.
	res, err := w.PostPractice(ctx, practiceInput2())
	if err != nil {
		t.Fatal(err)
	}
	_ = res
	clk.Advance(8 * time.Second)
	if err := w.ApplyDue(ctx); err != nil {
		t.Fatal(err)
	}
	page, _ = w.Updates(ctx, service.BellListSize)
	if len(page.Items) != 1 {
		t.Fatalf("the second report should add one row, got %+v", page)
	}
	next := page.Items[0]
	if err := w.ClearUpdates(0, next.CreatedAt); !errors.As(err, &ve) || ve.Field != "up_to" || ve.Message != service.UpToMessage {
		t.Fatalf("ClearUpdates(0) = %v", err)
	}
	if err := w.ClearUpdates(next.ID, time.Time{}); !errors.As(err, &ve) || ve.Field != "created_at" || ve.Message != service.ShownAtMessage {
		t.Fatalf("ClearUpdates no created_at = %v", err)
	}
	// A bound below the row leaves it, as a row that arrived after the list was drawn.
	if err := w.ClearUpdates(next.ID-1, next.CreatedAt); err != nil {
		t.Fatal(err)
	}
	if page, _ = w.Updates(ctx, service.BellListSize); len(page.Items) != 1 {
		t.Fatalf("a row above up_to must stay, got %d rows", len(page.Items))
	}
	if err := w.ClearUpdates(next.ID, next.CreatedAt); err != nil {
		t.Fatal(err)
	}
	if page, _ = w.Updates(ctx, service.BellListSize); len(page.Items) != 0 || page.Unread != 0 {
		t.Fatalf("after clear: %+v", page)
	}
}

// practiceInput2 is a second practice report, so the clock and the plan of the
// first stay out of the way.
func practiceInput2() service.SubmitInput {
	in := practiceInput()
	in.Description = "Water is rising near the underpass"
	return in
}

func TestBellRowLeavesWhenTheReportEnds(t *testing.T) {
	w, clk, _ := confirmedPracticeWorld(t)
	ctx := context.Background()
	if page, _ := w.Updates(ctx, service.BellListSize); len(page.Items) != 1 {
		t.Fatalf("setup: %+v", page)
	}
	// A medium report lives 8 hours without a further confirmation.
	clk.Advance(9 * time.Hour)
	page, err := w.Updates(ctx, service.BellListSize)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 0 || page.Unread != 0 || page.Total != 0 {
		t.Fatalf("an ended report must leave the bell, got %+v", page)
	}
}

func TestBellRowsAgeOutAfterTheRetention(t *testing.T) {
	w, clk, _ := confirmedPracticeWorld(t)
	ctx := context.Background()
	clk.Advance(service.UpdatesRetention + time.Hour)
	if got := len(w.updateRows()); got != 0 {
		t.Fatalf("a row past the retention is still listed: %d", got)
	}
	if page, _ := w.Updates(ctx, service.BellListSize); len(page.Items) != 0 {
		t.Fatalf("page = %+v", page)
	}
}
