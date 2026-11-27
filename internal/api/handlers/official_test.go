package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"pinalert/internal/account"
	"pinalert/internal/official"
)

// stubOfficial is a local OfficialReader double.
type stubOfficial struct {
	view   official.View
	err    error
	gotAcc int64
	gotLat *float64
	gotLon *float64
	alerts int
	kicks  int
}

func (s *stubOfficial) Alerts(_ context.Context, accountID int64, lat, lon *float64) (official.View, error) {
	s.alerts++
	s.gotAcc, s.gotLat, s.gotLon = accountID, lat, lon
	return s.view, s.err
}

func (s *stubOfficial) Kick() { s.kicks++ }

func officialRequest(t *testing.T, h http.Handler, target string, withAccount bool) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	if withAccount {
		req = req.WithContext(account.WithAccount(req.Context(), account.Account{ID: 17}))
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// TestOfficialRowZeroTimesAreEmpty pins WR-S04 of the Phase 5 review: a GDACS
// row with no from or to date sends empty times, never the year 1, and an
// ended hazard says so.
func TestOfficialRowZeroTimesAreEmpty(t *testing.T) {
	v := official.View{Groups: []official.Group{{Kind: "reader", Rows: []official.Row{
		{ID: 1, Source: "gdacs", Ended: true},
		{ID: 2, Source: "sachet", IssuedAt: time.Date(2026, 10, 29, 5, 40, 0, 0, time.UTC), ExpiresAt: time.Date(2026, 10, 29, 14, 35, 0, 0, time.UTC)},
	}}}}
	rows := officialViewToResponse(v).Groups[0].Rows
	if rows[0].IssuedAt != "" || rows[0].ExpiresAt != "" || !rows[0].Ended {
		t.Errorf("zero times sent as %q and %q, ended %t; want empty and ended", rows[0].IssuedAt, rows[0].ExpiresAt, rows[0].Ended)
	}
	if rows[1].IssuedAt != "2026-10-29T05:40:00Z" || rows[1].ExpiresAt != "2026-10-29T14:35:00Z" || rows[1].Ended {
		t.Errorf("set times sent as %q and %q, ended %t", rows[1].IssuedAt, rows[1].ExpiresAt, rows[1].Ended)
	}
}

func TestOfficialAlertsValidatesPosition(t *testing.T) {
	cases := []struct {
		name, query, field string
	}{
		{"lat without lon", "?lat=16.5", "lon"},
		{"lon without lat", "?lon=80.6", "lat"},
		{"lat out of range", "?lat=91&lon=80.6", "lat"},
		{"lon out of range", "?lat=16.5&lon=181", "lon"},
		{"lat not a number", "?lat=abc&lon=80.6", "lat"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			stub := &stubOfficial{}
			rec := officialRequest(t, OfficialAlerts(stub), "/api/official/alerts"+c.query, true)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
			}
			if body := decodeErrorBody(t, rec); body.Error.Field != c.field {
				t.Errorf("field = %q, want %q", body.Error.Field, c.field)
			}
			if stub.alerts != 0 || stub.kicks != 0 {
				t.Errorf("a refused request must not read or kick: %d %d", stub.alerts, stub.kicks)
			}
		})
	}
}

func TestOfficialAlertsNilServiceDegrades(t *testing.T) {
	rec := officialRequest(t, OfficialAlerts(nil), "/api/official/alerts", true)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
	if body := decodeErrorBody(t, rec); body.Error.Message != "Official alerts are not available right now." {
		t.Errorf("message = %q", body.Error.Message)
	}
}

func TestOfficialAlertsErrorIsNotAnEmptyList(t *testing.T) {
	stub := &stubOfficial{err: errors.New("boom 16.5062 80.6480")}
	rec := officialRequest(t, OfficialAlerts(stub), "/api/official/alerts?lat=16.5062&lon=80.6480", true)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "groups") || strings.Contains(rec.Body.String(), "boom") {
		t.Errorf("body = %s", rec.Body.String())
	}
	if stub.kicks != 0 {
		t.Errorf("a failed read must not kick")
	}
}

func TestOfficialAlertsNoAccountIsAnInternalError(t *testing.T) {
	rec := officialRequest(t, OfficialAlerts(&stubOfficial{}), "/api/official/alerts", false)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
}

func TestOfficialAlertsAnswersAndKicks(t *testing.T) {
	last := time.Date(2026, 10, 29, 6, 25, 0, 0, time.UTC)
	age := int64(240)
	stub := &stubOfficial{view: official.View{
		State: official.StateFresh, AgeSeconds: &age, LastSuccessAt: &last, AreaKnown: true, Count: 1,
		DistrictsLine: "Ntr district",
		Groups: []official.Group{{Kind: "reader", Label: "Where you are: Ntr district", Rows: []official.Row{{
			ID: 41, Source: "sachet", Level: "severe", LevelWord: "Severe", Badge: "Official", Headline: "Heavy rain",
			Issuer: "IMD Chennai", IssuedAt: last, ExpiresAt: last.Add(2 * time.Hour), GroupedCount: 1,
			Details: official.Details{SourceLine: "NDMA SACHET"},
		}}}},
		Banner: &official.Banner{Level: "severe", LevelWord: "Severe", EventPhrase: "Heavy rain warning", Area: "Ntr district", More: 0, AlertID: 41},
	}}
	rec := officialRequest(t, OfficialAlerts(stub), "/api/official/alerts?lat=16.5062&lon=80.6480", true)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q", cc)
	}
	if stub.kicks != 1 || stub.gotAcc != 17 {
		t.Errorf("kicks %d account %d", stub.kicks, stub.gotAcc)
	}
	if stub.gotLat == nil || stub.gotLon == nil || *stub.gotLat != 16.5062 || *stub.gotLon != 80.6480 {
		t.Errorf("position not passed: %v %v", stub.gotLat, stub.gotLon)
	}

	var got OfficialAlertsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decoding: %v", err)
	}
	if got.State != "fresh" || got.AgeSeconds == nil || *got.AgeSeconds != 240 || !got.AreaKnown || got.Count != 1 {
		t.Errorf("response = %+v", got)
	}
	if len(got.Groups) != 1 || got.Groups[0].Rows[0].ID != 41 || got.Groups[0].Rows[0].IssuedAt != "2026-10-29T06:25:00Z" {
		t.Errorf("groups = %+v", got.Groups)
	}
	if got.Banner == nil || got.Banner.EventPhrase != "Heavy rain warning" {
		t.Errorf("banner = %+v", got.Banner)
	}
}

func TestOfficialAlertsNoPositionPassesNil(t *testing.T) {
	stub := &stubOfficial{view: official.View{State: official.StateFresh, Groups: []official.Group{}}}
	rec := officialRequest(t, OfficialAlerts(stub), "/api/official/alerts", true)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if stub.gotLat != nil || stub.gotLon != nil {
		t.Errorf("a request with no position must pass nil")
	}
	// Arrays are [] and a missing time or banner is null.
	body := rec.Body.String()
	for _, want := range []string{`"groups":[]`, `"banner":null`, `"last_success_at":null`, `"age_seconds":null`} {
		if !strings.Contains(body, want) {
			t.Errorf("body lacks %s: %s", want, body)
		}
	}
}

// TestOfficialPinEndFields pins quick 261127-vlu: each pin carries the server's
// answer for the right side of the card's time line, from official.HazardEnd,
// so the map never works out an end from to_date. GDACS's todate is the date
// of its latest data, not an end.
func TestOfficialPinEndFields(t *testing.T) {
	now := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	ahead, passed, seen := now.Add(20*time.Hour), now.Add(-72*time.Hour), now.Add(-2*time.Hour)
	v := official.PinsView{State: official.StateFresh, Now: now, Pins: []official.StoredHazard{
		{ID: 1, EventType: "TC", IsCurrent: true, ToDate: ahead, LastSeenAt: now},
		{ID: 2, EventType: "FL", IsCurrent: true, ToDate: passed, LastSeenAt: now},
		{ID: 3, EventType: "EQ", IsCurrent: true, FromDate: now.Add(-3 * time.Hour), ToDate: now.Add(-3 * time.Hour), LastSeenAt: now},
		// Pins never returns a row like this; it only proves the mapping.
		{ID: 4, EventType: "FL", IsCurrent: false, ToDate: ahead, LastSeenAt: seen},
	}}
	raw, err := json.Marshal(officialPinsToResponse(v))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var got struct {
		Pins []struct {
			ID      int64   `json:"id"`
			Ended   *bool   `json:"ended"`
			Ongoing *bool   `json:"ongoing"`
			EndAt   *string `json:"end_at"`
		} `json:"pins"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(got.Pins) != 4 {
		t.Fatalf("pins = %s", raw)
	}
	for _, p := range got.Pins {
		if p.Ended == nil || p.Ongoing == nil || !strings.Contains(string(raw), `"end_at":`) {
			t.Fatalf("pin %d lacks ended, ongoing or end_at: %s", p.ID, raw)
		}
	}
	str := func(s *string) string {
		if s == nil {
			return "null"
		}
		return *s
	}
	for i, want := range []struct {
		ended, ongoing bool
		endAt          string
	}{
		{false, false, ahead.Format(time.RFC3339)},
		{false, true, "null"},
		{false, false, "null"},
		{true, false, seen.Format(time.RFC3339)},
	} {
		p := got.Pins[i]
		if *p.Ended != want.ended || *p.Ongoing != want.ongoing || str(p.EndAt) != want.endAt {
			t.Errorf("pin %d: ended %v ongoing %v end_at %s, want %v %v %s", p.ID, *p.Ended, *p.Ongoing, str(p.EndAt),
				want.ended, want.ongoing, want.endAt)
		}
	}
}

// TestOfficialRowOngoing pins quick 261127-vlu: a current GDACS row whose
// GDACS date has passed is sent with ongoing true and no expires_at.
func TestOfficialRowOngoing(t *testing.T) {
	v := official.View{Groups: []official.Group{{Kind: "reader", Rows: []official.Row{
		{ID: 1, Source: "gdacs", Ongoing: true},
		{ID: 2, Source: "gdacs"},
	}}}}
	raw, err := json.Marshal(officialViewToResponse(v))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var got struct {
		Groups []struct {
			Rows []map[string]any `json:"rows"`
		} `json:"groups"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	rows := got.Groups[0].Rows
	if rows[0]["ongoing"] != true || rows[0]["expires_at"] != "" || rows[0]["ended"] != false {
		t.Errorf("ongoing row = %v, want ongoing true, no expires_at, not ended", rows[0])
	}
	if rows[1]["ongoing"] != false {
		t.Errorf("row = %v, want ongoing false", rows[1])
	}
}
