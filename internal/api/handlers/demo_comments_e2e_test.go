// demo_comments_e2e_test.go proves the Demo's report page routes end to end
// over the real router and a real Postgres (quick 261127-03h, owner
// 2026-11-27: "we should have the comment section also"): the history of a
// sample report and of the practice report is served from the visit's world,
// and an unknown report or visit answers the real 404s.
package handlers_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
	"time"
)

// demoTimelineEvents reads the history of one report on the Demo.
func (d *demoE2E) demoTimelineEvents(reportID int64) (int, []map[string]any, []byte) {
	d.t.Helper()
	status, raw := d.do(http.MethodGet, "/reports/"+strconv.FormatInt(reportID, 10)+"/timeline", nil)
	if status != http.StatusOK {
		return status, nil, raw
	}
	var out struct {
		Events []map[string]any `json:"events"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		d.t.Fatalf("decoding the Demo history %s: %v", raw, err)
	}
	return status, out.Events, raw
}

func TestDemoReportPageHistoryOverHTTP(t *testing.T) {
	d := newDemoE2E(t)
	items, _ := d.feed()
	near := nearSeedReports(items)
	if len(near) == 0 {
		t.Fatal("no near seed report in the Demo feed")
	}
	status, events, raw := d.demoTimelineEvents(reportIDOf(near[0]))
	if status != http.StatusOK || len(events) == 0 {
		t.Fatalf("a seed report's history = %d %s, want 200 with events", status, raw)
	}

	practiceID, _ := d.postPractice()
	d.clock.Advance(20 * time.Second)
	status, events, raw = d.demoTimelineEvents(practiceID)
	if status != http.StatusOK {
		t.Fatalf("the practice report's history = %d %s, want 200", status, raw)
	}
	confirmed := 0
	for _, e := range events {
		if e["kind"] == "confirmed" {
			confirmed++
		}
	}
	if confirmed == 0 {
		t.Fatalf("the practice report's history after the neighbours voted holds no confirmation: %s", raw)
	}

	status, raw = d.do(http.MethodGet, "/reports/987654/timeline", nil)
	if status != http.StatusNotFound || mustDecodeAny(t, raw)["error"].(map[string]any)["field"] != "report" {
		t.Fatalf("an unknown report's history = %d %s, want 404 on field report", status, raw)
	}

	resp, err := d.client.Get(d.srv.URL + "/demo/api/v/AAAAAAAAAAAAAAAAAAAAAA/reports/1/timeline")
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound || body["error"].(map[string]any)["field"] != "visit" {
		t.Fatalf("an unknown visit's history = %d %v, want 404 on field visit", resp.StatusCode, body)
	}
}
