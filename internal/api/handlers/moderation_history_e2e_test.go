package handlers_test

// moderation_history_e2e_test.go proves the History read of quick 261127-kn7
// (owner 2026-11-27: "in the history we should be able to change the date, day
// or year", "i dont want them to be clumped up together") end to end on
// Postgres, reusing kn7Setup. Decisions are moved by SQL onto fixed past days,
// so the test never meets India midnight. Every person here is made up and
// uses example.com.

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"pinalert/internal/service"
)

type kn7HistoryAnswer struct {
	Day       string           `json:"day"`
	Today     string           `json:"today"`
	FirstDay  string           `json:"first_day"`
	Count     int64            `json:"count"`
	Decisions []map[string]any `json:"decisions"`
}

func kn7History(t *testing.T, e *kn7Env, day string) (int, kn7HistoryAnswer, string) {
	t.Helper()
	path := "/api/moderation/history"
	if day != "" {
		path += "?day=" + day
	}
	status, raw := v8nDo(t, e.mod1, e.srv.URL, http.MethodGet, path, "")
	var out kn7HistoryAnswer
	if status == http.StatusOK {
		if err := json.Unmarshal([]byte(raw), &out); err != nil {
			t.Fatalf("decoding %s: %v", raw, err)
		}
	}
	return status, out, raw
}

// kn7India is hh:mm:ss India time on day.
func kn7India(t *testing.T, day string, hh, mm, ss int) time.Time {
	t.Helper()
	d, err := time.ParseInLocation("2006-01-02", day, service.DecisionHistoryZone)
	if err != nil {
		t.Fatal(err)
	}
	return d.Add(time.Duration(hh)*time.Hour + time.Duration(mm)*time.Minute + time.Duration(ss)*time.Second)
}

func TestKn7HistoryListsEveryDecisionByDay(t *testing.T) {
	e := kn7Setup(t)
	const day, next, early = "2026-10-15", "2026-10-16", "2026-09-05"
	p20Status(t, "flag", p20Flag(t, e.walker, e.srv.URL, e.report, "spam", ""), http.StatusCreated)
	kn7Decide(t, e, e.mod1, kn7ReportPath(e.report, "keep"), `{}`, http.StatusOK)
	kn7Decide(t, e, e.mod1, kn7ReportPath(e.report, "remove"), kn7Body(t, map[string]any{"reason": "false", "message": kn7Words}), http.StatusOK)
	if status, raw := v8nDo(t, e.author, e.srv.URL, http.MethodPost,
		"/api/reports/"+strconv.FormatInt(e.report, 10)+"/review-ask", `{}`); status/100 != 2 {
		t.Fatalf("the ask: %d %s", status, raw)
	}
	kn7Decide(t, e, e.mod2, kn7ReportPath(e.report, "keep-removed"), `{}`, http.StatusOK)
	kn7Decide(t, e, e.mod2, kn7ReportPath(e.report, "restore"), `{}`, http.StatusOK)
	kn7FlagComment(t, e, e.walker, e.comment)
	kn7Decide(t, e, e.mod1, kn7CommentPath(e.comment, "keep"), kn7Body(t, map[string]any{"message": "It stays."}), http.StatusOK)
	// Amended 2026-11-27 (owner, quick 261127-qub): a comment Remove needs a
	// reason.
	kn7Decide(t, e, e.mod2, kn7CommentPath(e.comment, "remove"), `{"reason":"spam"}`, http.StatusOK)

	for action, at := range map[string]time.Time{
		"keep":         kn7India(t, early, 12, 0, 0),
		"remove":       kn7India(t, day, 10, 0, 0),
		"keep_removed": kn7India(t, day, 10, 1, 0),
		"restore":      kn7India(t, day, 10, 2, 0),
	} {
		mustExecV8n(t, e.pool, `UPDATE moderation_actions SET created_at = $1 WHERE action = $2`, at, action)
	}
	mustExecV8n(t, e.pool, `UPDATE comment_moderation_actions SET created_at = $1 WHERE action = 'keep'`, kn7India(t, day, 23, 59, 59))
	mustExecV8n(t, e.pool, `UPDATE comment_moderation_actions SET created_at = $1 WHERE action = 'remove'`, kn7India(t, next, 0, 0, 0))
	mustExecV8n(t, e.pool, `UPDATE comments SET deleted_at = now(), body = '' WHERE id = $1`, e.comment)

	status, h, raw := kn7History(t, e, day)
	if status != http.StatusOK {
		t.Fatalf("GET history: %d %s", status, raw)
	}
	if h.Day != day || h.FirstDay != early || h.Count != 4 || len(h.Decisions) != 4 {
		t.Fatalf("history of %s = %+v", day, h)
	}
	wantActions := []string{"keep", "restore", "keep_removed", "remove"}
	keys := map[float64]bool{}
	for i, d := range h.Decisions {
		if d["action"] != wantActions[i] {
			t.Errorf("decision %d action %v, want %s", i, d["action"], wantActions[i])
		}
		keys[d["key"].(float64)] = true
		for _, k := range []string{"key", "item", "item_id", "report_id", "category", "words", "item_at", "state", "action", "at", "item_last_action_id"} {
			if _, ok := d[k]; !ok {
				t.Errorf("decision %d lacks %s", i, k)
			}
		}
		for k := range d {
			for _, bad := range []string{"email", "session", "account", "flagger"} {
				if strings.Contains(k, bad) {
					t.Errorf("decision key %q names %s", k, bad)
				}
			}
		}
	}
	if len(keys) != 4 {
		t.Errorf("keys are not distinct: %v", keys)
	}
	c := h.Decisions[0]
	if c["item"] != "comment" || c["state"] != "deleted" || c["words"] != "" || c["message"] != "It stays." || c["decided_by"] != v8nModOneName {
		t.Errorf("the comment decision = %v", c)
	}
	rm := h.Decisions[3]
	if rm["item"] != "report" || rm["reason"] != "false" || rm["message"] != kn7Words || rm["decided_by"] != v8nModOneName || rm["severity"] != "low" {
		t.Errorf("the remove = %v", rm)
	}
	if h.Decisions[1]["decided_by"] != v8nModTwoName {
		t.Errorf("the restore names %v, want %s", h.Decisions[1]["decided_by"], v8nModTwoName)
	}
	if !strings.Contains(raw, `"item_last_action_id"`) {
		t.Error("no item_last_action_id")
	}

	if _, h, _ := kn7History(t, e, next); len(h.Decisions) != 1 || h.Decisions[0]["action"] != "remove" || h.Decisions[0]["item"] != "comment" {
		t.Errorf("history of %s = %+v, want the comment remove at India midnight", next, h)
	}
	if _, h, _ := kn7History(t, e, early); len(h.Decisions) != 1 || h.Decisions[0]["action"] != "keep" {
		t.Errorf("history of %s = %+v, want the keep 40 days before", early, h)
	}
	if _, h, _ := kn7History(t, e, ""); h.Day != h.Today || h.Day == "" {
		t.Errorf("no day: day %q today %q, want today", h.Day, h.Today)
	}

	// 101 decisions on one day: 100 rows and a count of 101.
	const busy = "2026-10-20"
	var mod int64
	if err := e.pool.QueryRow(t.Context(), `SELECT id FROM accounts WHERE email = $1`, v8nModOneEmail).Scan(&mod); err != nil {
		t.Fatal(err)
	}
	mustExecV8n(t, e.pool, `INSERT INTO moderation_actions (report_id, moderator_account_id, action, created_at)
		SELECT $1, $2, 'keep', $3::timestamptz + g * interval '1 second' FROM generate_series(1, 101) g`,
		e.report, mod, kn7India(t, busy, 8, 0, 0))
	if _, h, _ := kn7History(t, e, busy); len(h.Decisions) != 100 || h.Count != 101 {
		t.Errorf("a busy day: %d rows and count %d, want 100 and 101", len(h.Decisions), h.Count)
	}

	tomorrow := time.Now().In(service.DecisionHistoryZone).AddDate(0, 0, 1).Format("2006-01-02")
	for _, bad := range []string{"2026-02-30", "2026-11-1", "x", tomorrow} {
		status, _, raw := kn7History(t, e, bad)
		p20WantFieldRaw(t, "day "+bad, status, raw, http.StatusBadRequest, "day", service.ModHistoryDayMessage)
	}
}

func TestKn7HistoryIsForModeratorsOnly(t *testing.T) {
	e := kn7Setup(t)
	for name, c := range map[string]*http.Client{"author": e.author, "reader": e.reader, "signed out": kn7SignedOut(t)} {
		t.Run(name, func(t *testing.T) {
			modSameAsUnknown(t, c, e.srv.URL, http.MethodGet, "/api/moderation/history?day=2026-11-01", "/api/no-such-route")
		})
	}
	resp := p812Send(t, e.mod1, http.MethodPost, e.srv.URL+"/api/moderation/history", "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed || resp.Header.Get("Allow") != http.MethodGet {
		t.Errorf("POST as a moderator: %d Allow %q, want 405 GET", resp.StatusCode, resp.Header.Get("Allow"))
	}
	resp = p812Send(t, e.mod1, http.MethodGet, e.srv.URL+"/api/moderation/history", "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("GET: %d Cache-Control %q, want 200 no-store", resp.StatusCode, resp.Header.Get("Cache-Control"))
	}
}
