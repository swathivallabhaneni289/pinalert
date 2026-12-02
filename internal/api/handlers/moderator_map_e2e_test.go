package handlers_test

// moderator_map_e2e_test.go pins quick 261201-mmp (owner 2026-12-01 on the
// moderator screen: "i think we should add like map option on the moderator
// page. if you click the symbol all the flagged reports will be shown there").
// The moderator answers carry each report's place, lat and lon, and
// approximate for a blurred one. The rule: a live report is exact; an ended
// one the public still sees, inside the 7 day window of See the ended report,
// follows the past view (exact, but a Rescue report takes the about 1 km cell
// centre of service.CoarsePoint); a report in no view (held, hidden by flags,
// removed) and any report past that window take the cell centre, for every
// category. Nobody but a moderator gets any of it.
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

// mmpQueue reads the five report arrays of /api/moderation/queue.
func mmpQueue(t *testing.T, e *v8nEnv) map[string][]mmpRow {
	t.Helper()
	status, body := v8nDo(t, e.mod1, e.srv.URL, http.MethodGet, "/api/moderation/queue", "")
	if status != http.StatusOK {
		t.Fatalf("GET /api/moderation/queue: %d %s", status, body)
	}
	var out map[string]json.RawMessage
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatalf("decoding the queue %s: %v", body, err)
	}
	lists := map[string][]mmpRow{}
	for _, key := range []string{"review", "flagged", "pending", "asks", "removed"} {
		var rows []mmpRow
		if err := json.Unmarshal(out[key], &rows); err != nil {
			t.Fatalf("decoding the %s list %s: %v", key, out[key], err)
		}
		lists[key] = rows
	}
	return lists
}

// mmpIn finds report id on one list of the queue.
func mmpIn(t *testing.T, lists map[string][]mmpRow, list string, id int64) mmpRow {
	t.Helper()
	for _, r := range lists[list] {
		if r.ID == id {
			return r
		}
	}
	t.Fatalf("report %d is not on the %s list: %+v", id, list, lists[list])
	return mmpRow{}
}

// mmpSubmitAt posts a low flood report at lat, lon as client.
func mmpSubmitAt(t *testing.T, e *v8nEnv, client *http.Client, lat, lon float64) int64 {
	t.Helper()
	body := p20Body("flood", "low")
	body["latitude"] = lat
	body["longitude"] = lon
	return submitReportGetID(t, client, e.srv.URL, body)
}

// mmpCheck sets the text check row of a report.
func mmpCheck(t *testing.T, e *v8nEnv, id int64, status string, needsReview bool) {
	t.Helper()
	verdict := any(nil)
	if status == "done" {
		verdict = "pass"
		if needsReview {
			verdict = "borderline"
		}
	}
	mustExecV8n(t, e.pool, `INSERT INTO moderation_checks (report_id, status, needs_review, verdict) VALUES ($1, $2, $3, $4)
		ON CONFLICT (report_id) DO UPDATE SET status = EXCLUDED.status, needs_review = EXCLUDED.needs_review, verdict = EXCLUDED.verdict`,
		id, status, needsReview, verdict)
}

// mmpCoarse is the cell centre of a stored point, failing when the point is
// its own centre (the test would prove nothing).
func mmpCoarse(t *testing.T, lat, lon float64) (float64, float64) {
	t.Helper()
	cLat, cLon, _ := service.CoarsePoint(lat, lon)
	if cLat == lat || cLon == lon {
		t.Fatalf("the fixture point %v,%v shares a coordinate with its cell centre %v,%v", lat, lon, cLat, cLon)
	}
	return cLat, cLon
}

// TestMmpEveryListAndKeep: the review, pending, asks and removed arrays and a
// Keep answer carry the place. Every fixture has a latitude that differs from
// its longitude, so a swap fails. A live report on the review list is exact;
// a held flood report (not checked yet, so in no view) carries only the cell
// centre with approximate true, like a removed one on the removed and asks
// lists; once Keep shows the held report, its answer is exact again.
func TestMmpEveryListAndKeep(t *testing.T) {
	e := v8nSetup(t)
	mmpLive(t, e)
	mmpCheck(t, e, e.report, "done", true)
	rLat, rLon := mmpStored(t, e, e.report)

	held := mmpSubmitAt(t, e, e.walker, 17.3851, 78.4867)
	mustExecV8n(t, e.pool, `UPDATE reports SET moderation_state = 'pending', created_at = now() - interval '1 hour', expires_at = now() + interval '5 hours' WHERE id = $1`, held)
	mmpCheck(t, e, held, "pending", false)
	hLat, hLon := mmpStored(t, e, held)
	if hLat != 17.3851 || hLon != 78.4867 {
		t.Fatalf("the held report is stored at %v,%v", hLat, hLon)
	}
	hcLat, hcLon := mmpCoarse(t, hLat, hLon)

	gone := mmpSubmitAt(t, e, e.target, 19.0760, 72.8777)
	mustExecV8n(t, e.pool, `UPDATE reports SET moderation_state = 'removed', removed_at = now(), removed_reason = 'spam' WHERE id = $1`, gone)
	mustExecV8n(t, e.pool, `INSERT INTO report_review_asks (report_id, account_id) SELECT r.id, s.account_id FROM reports r JOIN sessions s ON s.session_id = r.session_id WHERE r.id = $1`, gone)
	gLat, gLon := mmpStored(t, e, gone)
	gcLat, gcLon := mmpCoarse(t, gLat, gLon)

	lists := mmpQueue(t, e)
	review := mmpIn(t, lists, "review", e.report)
	if review.View != "active" {
		t.Fatalf("the review row reads view %q, want active", review.View)
	}
	mmpWant(t, "the review row", review, rLat, rLon, false)

	pending := mmpIn(t, lists, "pending", held)
	if pending.View != "none" {
		t.Fatalf("the held report reads view %q, want none", pending.View)
	}
	mmpWant(t, "a held flood report on the pending list", pending, hcLat, hcLon, true)
	mmpWant(t, "a held flood report in Find", mmpFind(t, e, held), hcLat, hcLon, true)

	for _, list := range []string{"removed", "asks"} {
		row := mmpIn(t, lists, list, gone)
		if row.View != "none" {
			t.Fatalf("the removed report on %s reads view %q, want none", list, row.View)
		}
		mmpWant(t, "a removed flood report on the "+list+" list", row, gcLat, gcLon, true)
	}

	status, body := v8nDo(t, e.mod1, e.srv.URL, http.MethodPost, "/api/moderation/reports/"+strconv.FormatInt(held, 10)+"/keep", "")
	if status != http.StatusOK {
		t.Fatalf("Keep the held report: %d %s", status, body)
	}
	var kept struct {
		Report mmpRow `json:"report"`
	}
	if err := json.Unmarshal([]byte(body), &kept); err != nil {
		t.Fatalf("decoding the Keep answer %s: %v", body, err)
	}
	if kept.Report.View != "active" {
		t.Fatalf("the kept report reads view %q, want active: %s", kept.Report.View, body)
	}
	mmpWant(t, "the Keep answer", kept.Report, hLat, hLon, false)
}

// mmpResolveAt stores the author's resolve vote on the report, made ago
// before now, so the report reads resolved with its closure at that time.
func mmpResolveAt(t *testing.T, e *v8nEnv, ago string) {
	t.Helper()
	mustExecV8n(t, e.pool, `INSERT INTO votes (report_id, account_id, kind, value, geohash_cell, created_at)
		SELECT $1, a.id, 'resolution', 'resolve', 'tdr1v8y', now() - $2::interval FROM accounts a WHERE a.email = $3`,
		e.report, ago, v8nAuthorEmail)
}

// TestMmpEndedPastTheWindow (quick 261201-mmp review): an ended report keeps
// its exact point only while the moderator's See the ended report can still
// open it, the rule of ReportService.Focus. A flood report that ended an hour
// ago, or was resolved an hour ago, is exact on the flagged row and in Find;
// one that ended 8 days ago, or whose closure is 8 days old, carries only the
// cell centre with approximate true.
func TestMmpEndedPastTheWindow(t *testing.T) {
	e := v8nSetup(t)
	w3yFlag(t, e, e.reader, e.report)
	lat, lon := mmpStored(t, e, e.report)
	cLat, cLon := mmpCoarse(t, lat, lon)

	mustExecV8n(t, e.pool, `UPDATE reports SET created_at = now() - interval '10 hours', expires_at = now() - interval '1 hour' WHERE id = $1`, e.report)
	ended := mmpFind(t, e, e.report)
	if ended.View != "past" {
		t.Fatalf("the ended flood report reads view %q, want past", ended.View)
	}
	mmpWant(t, "a flood report ended an hour ago, in Find", ended, lat, lon, false)
	mmpWant(t, "its flagged row", mmpFlagged(t, e, e.report), lat, lon, false)

	mustExecV8n(t, e.pool, `UPDATE reports SET created_at = now() - interval '8 days 8 hours', expires_at = now() - interval '8 days' WHERE id = $1`, e.report)
	old := mmpFind(t, e, e.report)
	if old.View != "past" {
		t.Fatalf("the old flood report reads view %q, want past", old.View)
	}
	mmpWant(t, "a flood report ended 8 days ago, in Find", old, cLat, cLon, true)
	mmpWant(t, "its flagged row", mmpFlagged(t, e, e.report), cLat, cLon, true)

	mmpLive(t, e)
	mmpResolveAt(t, e, "1 hour")
	resolved := mmpFind(t, e, e.report)
	if resolved.View != "resolved" {
		t.Fatalf("the resolved flood report reads view %q, want resolved", resolved.View)
	}
	mmpWant(t, "a flood report resolved an hour ago, in Find", resolved, lat, lon, false)

	mustExecV8n(t, e.pool, `DELETE FROM votes WHERE report_id = $1 AND kind = 'resolution'`, e.report)
	mustExecV8n(t, e.pool, `UPDATE reports SET created_at = now() - interval '9 days', expires_at = now() + interval '1 hour' WHERE id = $1`, e.report)
	mmpResolveAt(t, e, "8 days")
	stale := mmpFind(t, e, e.report)
	if stale.View != "resolved" {
		t.Fatalf("the long resolved flood report reads view %q, want resolved", stale.View)
	}
	mmpWant(t, "a flood report resolved 8 days ago, in Find", stale, cLat, cLon, true)
	mmpWant(t, "its flagged row", mmpFlagged(t, e, e.report), cLat, cLon, true)
}
