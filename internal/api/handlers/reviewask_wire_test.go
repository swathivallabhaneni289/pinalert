package handlers

// reviewask_wire_test.go pins the wire of the owner's 2026-12-08 change to the
// review box (the report shown as its map card): the answer carries the
// closed category and severity values the card draws from, the card's time,
// the author's own name and username and the two counts, and an unknown
// category reads other. It needs no database.

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"pinalert/internal/service"
)

func TestReviewAskWireCarriesTheCard(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	box := service.ReviewAskBox{
		State: service.ReviewAskInReview,
		Report: service.ReviewAskReport{
			Text: "Cars stuck at the flyover", Category: service.CategoryTraffic, Severity: service.SeverityLow,
			Area: "Benz Circle", CreatedAt: now.Add(-9 * time.Minute),
			AuthorName: "Ravi M", AuthorUsername: "ravi_m",
			ConfirmedPlaces: 3, ConfirmedText: "3", DisputedText: "0",
		},
	}
	got := reviewAskWire(box, now)
	want := ReviewAskResponse{
		State: "in_review", Text: "Cars stuck at the flyover", Category: "Traffic", Severity: "Low", Area: "Benz Circle",
		Posted: "Posted 9 min ago", CategoryKey: "traffic", SeverityLevel: "low", When: "9 min ago",
		Name: "Ravi M", Username: "ravi_m", ConfirmedText: "3", DisputedText: "0",
	}
	if got != want {
		t.Errorf("wire = %+v\nwant %+v", got, want)
	}

	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("encoding: %v", err)
	}
	for _, key := range []string{`"category_key":"traffic"`, `"severity_level":"low"`, `"when":"9 min ago"`, `"name":"Ravi M"`, `"username":"ravi_m"`, `"confirmed_text":"3"`, `"disputed_text":"0"`} {
		if !strings.Contains(string(raw), key) {
			t.Errorf("the answer lacks %s: %s", key, raw)
		}
	}

	// An account with no name and no username sends neither key, and a
	// category outside the closed set reads other, as its word does.
	box.Report.AuthorName, box.Report.AuthorUsername = "", ""
	box.Report.Category, box.Report.Severity = "volcano", service.SeverityCritical
	got = reviewAskWire(box, now)
	if got.CategoryKey != "other" || got.Category != "Other" || got.SeverityLevel != "critical" {
		t.Errorf("unknown category: key %q word %q level %q", got.CategoryKey, got.Category, got.SeverityLevel)
	}
	raw, _ = json.Marshal(got)
	for _, key := range []string{`"name"`, `"username"`} {
		if strings.Contains(string(raw), key) {
			t.Errorf("the answer carries %s with nothing in it: %s", key, raw)
		}
	}
}
