package demo

import (
	"context"
	"time"

	"pinalert/internal/service"
)

// updates.go is the Demo's practice bell (quick 261208-wsz plan 03, 2026-12-09,
// owner: "yes build both"): the rows behind the bell and the Updates screen,
// held only in the world's memory. The real bell has no row for a single
// neighbour's confirmation. A report reaching Live writes one reached_live row
// and the trust sentence of that row gives the count, so the world appends
// exactly one row, when a practice report first reaches
// service.IndependentAgreementThreshold in ApplyDue, and nothing else. The past
// record of SeedVisitorRecord posts through SubmitChecked and casts its votes
// directly, never through ApplyDue, so it makes no row and a fresh visit's bell
// is empty.
//
// Each method mirrors the real service.UpdatesService method of the same job,
// with the same validation errors, so the Demo's routes answer what the real
// ones do.

// worldUpdate is one bell row of the world. It holds a kind's report id and the
// flags, never a word: the words are built when the list is read, as the real
// list builds them.
type worldUpdate struct {
	id        int64
	reportID  int64
	createdAt time.Time
	read      bool
	removed   bool
}

// addUpdateLocked appends the reached_live row of one practice report. The
// caller holds w.mu. A report never gets a second row.
func (w *World) addUpdateLocked(reportID int64) {
	for _, u := range w.updates {
		if u.reportID == reportID {
			return
		}
	}
	w.nextUpdateID++
	w.updates = append(w.updates, worldUpdate{
		id:        w.nextUpdateID,
		reportID:  reportID,
		createdAt: w.Now().UTC().Truncate(time.Microsecond),
	})
}

// updateRows is the rows the bell may show, newest first: not removed and
// within service.UpdatesRetention. The age filter is the real list's.
func (w *World) updateRows() []worldUpdate {
	w.mu.Lock()
	defer w.mu.Unlock()
	since := w.Now().UTC().Add(-service.UpdatesRetention)
	rows := make([]worldUpdate, 0, len(w.updates))
	for i := len(w.updates) - 1; i >= 0; i-- {
		u := w.updates[i]
		if u.removed || !u.createdAt.After(since) {
			continue
		}
		rows = append(rows, u)
	}
	return rows
}

// UpdateRowCount is how many bell rows the world holds, removed ones included.
// It is for tests that check which reports make a row.
func (w *World) UpdateRowCount() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.updates)
}

// Updates reads the bell as the real UpdatesService.List does for these rows:
// newest first, cut to limit, with the unread count capped at
// service.UnreadCountCap and the kept total. A row stays only while its report
// is Active or Disputed (quick 261207-sz9: a row about an ended report leaves
// the list). The words come from the service functions the real list calls, so
// a change there reaches the Demo. The caller runs ApplyDue first.
func (w *World) Updates(ctx context.Context, limit int) (service.UpdatesPage, error) {
	if limit <= 0 {
		limit = service.BellListSize
	}
	if limit > service.ActivityUpdatesListSize {
		limit = service.ActivityUpdatesListSize
	}
	rows := w.updateRows()
	page := service.UpdatesPage{Items: make([]service.UpdateItem, 0, len(rows))}
	for _, u := range rows {
		res, err := w.Reports.Focus(ctx, service.FocusQuery{
			ReportID:        u.reportID,
			Latitude:        PretendLat,
			Longitude:       PretendLon,
			ViewerAccountID: VisitorAccountID,
		})
		if err != nil {
			return service.UpdatesPage{}, err
		}
		if res.Status != service.FocusOK || res.View == nil {
			continue
		}
		v := res.View
		if v.View != service.FeedViewActive && v.View != service.FeedViewDisputed {
			continue
		}
		id := u.reportID
		item := service.UpdateItem{
			ID:         u.id,
			Kind:       service.UpdateReachedLive,
			ReportID:   &id,
			Available:  true,
			Unread:     !u.read,
			CreatedAt:  u.createdAt,
			Event:      service.EventLine(service.UpdateReachedLive),
			ReportLine: service.ReportFirstLine(v.Report, false),
			Category:   v.Category,
			Severity:   v.Severity,
			Trust:      service.UpdateTrustLine(service.UpdateReachedLive, v.Trust, v.View, v.ConfirmedByPeople),
		}
		page.Total++
		if item.Unread && page.Unread < service.UnreadCountCap {
			page.Unread++
		}
		if len(page.Items) < limit {
			page.Items = append(page.Items, item)
		}
	}
	return page, nil
}

// MarkUpdatesRead marks the world's unread rows up to and including upTo as
// read, as UpdatesService.MarkRead does: an upTo below 1 is the same field error.
func (w *World) MarkUpdatesRead(upTo int64) error {
	if upTo <= 0 {
		return service.ValidationError{Field: "up_to", Message: service.UpToMessage}
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	for i := range w.updates {
		if u := &w.updates[i]; u.id <= upTo && !u.removed {
			u.read = true
		}
	}
	return nil
}

// DismissUpdate removes one row from the bell, as UpdatesService.Dismiss does:
// the same two field errors, and no error for an id that is not there, is
// already removed or was raised again after shownAt (the row's created_at is
// newer), so a stale tap never hides news.
func (w *World) DismissUpdate(id int64, shownAt time.Time) error {
	if id < 1 {
		return service.ValidationError{Field: "id", Message: service.RemoveIDMessage}
	}
	if shownAt.IsZero() {
		return service.ValidationError{Field: "created_at", Message: service.ShownAtMessage}
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	for i := range w.updates {
		u := &w.updates[i]
		if u.id == id && !u.removed && !u.createdAt.After(shownAt) {
			u.removed, u.read = true, true
		}
	}
	return nil
}

// ClearUpdates removes every row at or below both bounds, as
// UpdatesService.Clear does: upTo is the largest id the list drew and shownAt
// the created_at of its newest row. A row that arrived after the list was drawn
// stays.
func (w *World) ClearUpdates(upTo int64, shownAt time.Time) error {
	if upTo < 1 {
		return service.ValidationError{Field: "up_to", Message: service.UpToMessage}
	}
	if shownAt.IsZero() {
		return service.ValidationError{Field: "created_at", Message: service.ShownAtMessage}
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	for i := range w.updates {
		u := &w.updates[i]
		if u.id <= upTo && !u.createdAt.After(shownAt) && !u.removed {
			u.removed, u.read = true, true
		}
	}
	return nil
}
