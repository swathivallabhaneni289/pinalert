package handlers_test

// moderator_map_e2e_test.go pins quick 261201-mmp (owner 2026-12-01 on the
// moderator screen: "i think we should add like map option on the moderator
// page. if you click the symbol all the flagged reports will be shown there").
// The moderator answers carry each report's place, lat and lon, and
// approximate for a blurred one. The place is the one the moderator's View on
// the map already shows: the stored point for a live report and for every
// category but Rescue, and the centre of the about 1 km cell of
// service.CoarsePoint for a Rescue report that is not live (ended, or removed
// and so in no view). Nobody but a moderator gets any of it.
//
// It reuses the v8nSetup fixture of moderator_view_only_e2e_test.go.

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"pinalert/internal/service"
)

// mmpRow is the part of a moderator report row these tests read. The place
// keys are pointers, so an absent key reads nil.
type mmpRow struct {
	ID          int64    `json:"id"`
	View        string   `json:"view"`
	Lat         *float64 `json:"lat"`
	Lon         *float64 `json:"lon"`
	Approximate *bool    `json:"approximate"`
}

// mmpStored reads the stored point of a report.
func mmpStored(t *testing.T, e *v8nEnv, id int64) (float64, float64) {
	t.Helper()
	var lat, lon float64
	if err := e.pool.QueryRow(context.Background(), `SELECT latitude, longitude FROM reports WHERE id = $1`, id).Scan(&lat, &lon); err != nil {
		t.Fatalf("reading the place of report %d: %v", id, err)
	}
	return lat, lon
}

// mmpWant checks one row's place: lat and lon exactly, and approximate true
// only when approx is set (absent otherwise).
func mmpWant(t *testing.T, label string, r mmpRow, lat, lon float64, approx bool) {
	t.Helper()
	if r.Lat == nil || r.Lon == nil {
		t.Fatalf("%s: no place (lat %v, lon %v)", label, r.Lat, r.Lon)
	}
	if *r.Lat != lat || *r.Lon != lon {
		t.Errorf("%s: place %v,%v, want %v,%v", label, *r.Lat, *r.Lon, lat, lon)
	}
	switch {
	case approx && (r.Approximate == nil || !*r.Approximate):
		t.Errorf("%s: approximate = %v, want true", label, r.Approximate)
	case !approx && r.Approximate != nil:
		t.Errorf("%s: approximate = %v, want no key", label, *r.Approximate)
	}
}

func mmpFind(t *testing.T, e *v8nEnv, id int64) mmpRow {
	t.Helper()
	status, body := v8nDo(t, e.mod1, e.srv.URL, http.MethodGet, "/api/moderation/reports/"+strconv.FormatInt(id, 10), "")
	if status != http.StatusOK {
		t.Fatalf("Find %d: %d %s", id, status, body)
	}
	var out struct {
		Report mmpRow `json:"report"`
	}
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatalf("decoding Find %s: %v", body, err)
	}
	return out.Report
}

func mmpFlagged(t *testing.T, e *v8nEnv, id int64) mmpRow {
	t.Helper()
	status, body := v8nDo(t, e.mod1, e.srv.URL, http.MethodGet, "/api/moderation/queue", "")
	if status != http.StatusOK {
		t.Fatalf("GET /api/moderation/queue: %d %s", status, body)
	}
	var out struct {
		Flagged []mmpRow `json:"flagged"`
	}
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatalf("decoding the queue %s: %v", body, err)
	}
	for _, r := range out.Flagged {
		if r.ID == id {
			return r
		}
	}
	t.Fatalf("report %d is not on the flagged list: %s", id, body)
	return mmpRow{}
}

// mmpCommentReport reads the report object of one listed comment.
func mmpCommentReport(t *testing.T, e *v8nEnv, commentID int64) mmpRow {
	t.Helper()
	status, body := v8nDo(t, e.mod1, e.srv.URL, http.MethodGet, "/api/moderation/comments", "")
	if status != http.StatusOK {
		t.Fatalf("GET /api/moderation/comments: %d %s", status, body)
	}
	var out struct {
		Comments []struct {
			ID     int64   `json:"id"`
			Report *mmpRow `json:"report"`
		} `json:"comments"`
	}
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatalf("decoding the comment list %s: %v", body, err)
	}
	for _, c := range out.Comments {
		if c.ID == commentID {
			if c.Report == nil {
				t.Fatalf("comment %d has no report: %s", commentID, body)
			}
			return *c.Report
		}
	}
	t.Fatalf("comment %d is not on the list: %s", commentID, body)
	return mmpRow{}
}

// mmpLive puts the report in its live window, by the real clock the moderator
// service reads.
func mmpLive(t *testing.T, e *v8nEnv) {
	t.Helper()
	mustExecV8n(t, e.pool, `UPDATE reports SET created_at = now() - interval '1 hour', expires_at = now() + interval '5 hours' WHERE id = $1`, e.report)
}

// TestMmpPlaceOnModeratorRows: the flagged row, Find and the comment's report
// carry the stored point of a live report, with no approximate key.
func TestMmpPlaceOnModeratorRows(t *testing.T) {
	e := v8nSetup(t)
	mmpLive(t, e)
	w3yFlag(t, e, e.reader, e.report)
	p20Status(t, "comment flag", p812Send(t, e.walker, http.MethodPost,
		e.srv.URL+"/api/comments/"+strconv.FormatInt(e.comment, 10)+"/flag", `{"reasons":["spam"]}`), http.StatusCreated)
	lat, lon := mmpStored(t, e, e.report)

	mmpWant(t, "the flagged row", mmpFlagged(t, e, e.report), lat, lon, false)
	mmpWant(t, "Find", mmpFind(t, e, e.report), lat, lon, false)
	mmpWant(t, "the comment's report", mmpCommentReport(t, e, e.comment), lat, lon, false)
}

// TestMmpRescuePlace: a live Rescue report is exact; an ended one and a
// removed one carry service.CoarsePoint with approximate true, in the flagged
// row, in Find and on the comment's report alike.
func TestMmpRescuePlace(t *testing.T) {
	e := v8nSetup(t)
	mmpLive(t, e)
	w3yFlag(t, e, e.reader, e.report)
	p20Status(t, "comment flag", p812Send(t, e.walker, http.MethodPost,
		e.srv.URL+"/api/comments/"+strconv.FormatInt(e.comment, 10)+"/flag", `{"reasons":["spam"]}`), http.StatusCreated)
	// Rescue needed is retired for new reports, so the stored row is changed.
	mustExecV8n(t, e.pool, `UPDATE reports SET category = 'rescue_needed' WHERE id = $1`, e.report)
	lat, lon := mmpStored(t, e, e.report)
	cLat, cLon, _ := service.CoarsePoint(lat, lon)
	if cLat == lat && cLon == lon {
		t.Fatalf("the fixture point %v,%v is its own cell centre; the test would prove nothing", lat, lon)
	}

	live := mmpFind(t, e, e.report)
	if live.View != "active" {
		t.Fatalf("the live Rescue report reads view %q, want active", live.View)
	}
	mmpWant(t, "a live Rescue report", live, lat, lon, false)

	mustExecV8n(t, e.pool, `UPDATE reports SET created_at = now() - interval '10 hours', expires_at = now() - interval '1 hour' WHERE id = $1`, e.report)
	ended := mmpFind(t, e, e.report)
	if ended.View == "active" || ended.View == "disputed" {
		t.Fatalf("the ended Rescue report reads view %q", ended.View)
	}
	mmpWant(t, "an ended Rescue report", ended, cLat, cLon, true)
	mmpWant(t, "its flagged row", mmpFlagged(t, e, e.report), cLat, cLon, true)
	mmpWant(t, "its comment's report", mmpCommentReport(t, e, e.comment), cLat, cLon, true)

	mmpLive(t, e)
	mustExecV8n(t, e.pool, `UPDATE reports SET moderation_state = 'removed', removed_at = now() WHERE id = $1`, e.report)
	mmpWant(t, "a removed Rescue report", mmpFind(t, e, e.report), cLat, cLon, true)
}

// TestMmpNothingForAnyoneElse: the author and a reader get the plain 404 on
// the three moderator reads, with no place key in it.
func TestMmpNothingForAnyoneElse(t *testing.T) {
	e := v8nSetup(t)
	w3yFlag(t, e, e.reader, e.report)
	id := strconv.FormatInt(e.report, 10)
	for name, c := range map[string]*http.Client{"author": e.author, "reader": e.reader} {
		for _, path := range []string{"/api/moderation/queue", "/api/moderation/reports/" + id, "/api/moderation/comments"} {
			status, body := v8nDo(t, c, e.srv.URL, http.MethodGet, path, "")
			if status != http.StatusNotFound {
				t.Errorf("GET %s as %s: %d, want 404", path, name, status)
			}
			for _, banned := range []string{`"lat"`, `"lon"`, "approximate"} {
				if strings.Contains(body, banned) {
					t.Errorf("GET %s as %s holds %s", path, name, banned)
				}
			}
		}
	}
}
