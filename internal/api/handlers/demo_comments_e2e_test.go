// demo_comments_e2e_test.go proves the Demo's report page routes end to end
// over the real router and a real Postgres (quick 261127-03h, owner
// 2026-11-27: "we should have the comment section also"): the history of a
// sample report and of the practice report is served from the visit's world,
// and an unknown report or visit answers the real 404s. Task 2 adds the
// comments: post, reply, like, unlike and delete as the visitor, the real
// letter limit and word check, read only comments on an ended report, no row
// written anywhere, the real answer shapes and two visits kept apart.
package handlers_test

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"pinalert/internal/api"
	"pinalert/internal/api/handlers"
	"pinalert/internal/demo"
	"pinalert/internal/service"
	sqlcgen "pinalert/internal/store/sqlc"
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

// ---- Task 2 (quick 261127-03h): the comments over HTTP. ----

// demoHarassmentEntry is the first entry under [harassment] in the built in
// word list, read from disk at test time so no refused word is written in a Go
// file.
func demoHarassmentEntry(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "moderation", "wordlist", "en.txt"))
	if err != nil {
		t.Fatal(err)
	}
	in := false
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			in = line == "[harassment]"
			continue
		}
		if in {
			return strings.TrimPrefix(line, "+")
		}
	}
	t.Fatal("en.txt has no [harassment] entry")
	return ""
}

// demoComment posts one practice comment, or a reply when replyTo is above 0.
func (d *demoE2E) demoComment(reportID int64, words string, replyTo int64) (int, []byte) {
	d.t.Helper()
	body := map[string]any{"words": words}
	if replyTo > 0 {
		body["reply_to"] = replyTo
	}
	return d.do(http.MethodPost, "/reports/"+strconv.FormatInt(reportID, 10)+"/comments", body)
}

// demoCommentList reads the comments of one report on the Demo.
func (d *demoE2E) demoCommentList(reportID int64) map[string]any {
	d.t.Helper()
	status, raw := d.do(http.MethodGet, "/reports/"+strconv.FormatInt(reportID, 10)+"/comments", nil)
	if status != http.StatusOK {
		d.t.Fatalf("GET Demo comments of %d = %d %s, want 200", reportID, status, raw)
	}
	return mustDecodeAny(d.t, raw)
}

func (d *demoE2E) demoCommentAction(commentID int64, verb string) (int, []byte) {
	d.t.Helper()
	return d.do(http.MethodPost, "/comments/"+strconv.FormatInt(commentID, 10)+"/"+verb, nil)
}

func commentIDOf(t *testing.T, raw []byte) int64 {
	t.Helper()
	id, ok := mustDecodeAny(t, raw)["id"].(float64)
	if !ok || id <= 0 {
		t.Fatalf("a comment answer with no id: %s", raw)
	}
	return int64(id)
}

func fieldError(t *testing.T, raw []byte) (string, string) {
	t.Helper()
	e, _ := mustDecodeAny(t, raw)["error"].(map[string]any)
	field, _ := e["field"].(string)
	msg, _ := e["message"].(string)
	return field, msg
}

func TestDemoCommentsOverHTTP(t *testing.T) {
	d := newDemoE2E(t)
	items, _ := d.feed()
	near := nearSeedReports(items)
	if len(near) == 0 {
		t.Fatal("no near seed report in the Demo feed")
	}
	reportID := reportIDOf(near[0])

	status, raw := d.demoComment(reportID, "Water is at the second step here too", 0)
	if status != http.StatusCreated {
		t.Fatalf("a practice comment = %d %s, want 201", status, raw)
	}
	root := mustDecodeAny(t, raw)
	if root["is_own"] != true || root["author"] != demo.VisitorUsername {
		t.Fatalf("the practice comment = %s, want is_own and the author %s", raw, demo.VisitorUsername)
	}
	rootID := commentIDOf(t, raw)

	status, raw = d.demoComment(reportID, "@"+demo.VisitorUsername+" Still rising", rootID)
	if status != http.StatusCreated {
		t.Fatalf("a practice reply = %d %s, want 201", status, raw)
	}
	if mustDecodeAny(t, raw)["reply_to_author"] != demo.VisitorUsername {
		t.Fatalf("the practice reply = %s, want reply_to_author %s", raw, demo.VisitorUsername)
	}
	replyID := commentIDOf(t, raw)

	for i := 0; i < 2; i++ {
		status, raw = d.demoCommentAction(rootID, "like")
		if status != http.StatusOK || mustDecodeAny(t, raw)["likes"] != float64(1) || mustDecodeAny(t, raw)["viewer_liked"] != true {
			t.Fatalf("like %d = %d %s, want one like", i+1, status, raw)
		}
	}
	status, raw = d.demoCommentAction(rootID, "unlike")
	if status != http.StatusOK || mustDecodeAny(t, raw)["likes"] != float64(0) {
		t.Fatalf("unlike = %d %s, want 0 likes", status, raw)
	}

	if status, raw = d.demoCommentAction(replyID, "delete"); status != http.StatusOK || mustDecodeAny(t, raw)["deleted"] != true {
		t.Fatalf("deleting your own reply = %d %s, want 200", status, raw)
	}

	status, raw = d.demoComment(reportID, strings.Repeat("a", service.CommentMaxRunes+1), 0)
	if field, msg := fieldError(t, raw); status != http.StatusBadRequest || field != "words" || msg != service.CommentTooLongMessage {
		t.Fatalf("281 letters = %d %s, want 400 on words with the too long sentence", status, raw)
	}
	status, raw = d.demoComment(reportID, "", 0)
	if field, _ := fieldError(t, raw); status != http.StatusBadRequest || field != "words" {
		t.Fatalf("empty words = %d %s, want 400 on words", status, raw)
	}
	status, raw = d.demoComment(reportID, "Water is rising near the bridge, "+demoHarassmentEntry(t), 0)
	if field, msg := fieldError(t, raw); status != http.StatusUnprocessableEntity || field != "words" ||
		msg != service.RejectMessage(service.RejectHarassing) {
		t.Fatalf("an abusive practice comment = %d, field %q message %q, want 422 on words with the refusal sentence", status, field, msg)
	}

	// The visitor's own practice report, once resolved, takes no comment.
	practiceID, _ := d.postPractice()
	if status, raw = d.demoComment(practiceID, "Practice words on my own report", 0); status != http.StatusCreated {
		t.Fatalf("a comment on the open practice report = %d %s", status, raw)
	}
	if status, raw = d.vote(practiceID, "resolve"); status != http.StatusOK {
		t.Fatalf("resolving the practice report = %d %s", status, raw)
	}
	status, raw = d.demoComment(practiceID, "One more after it ended", 0)
	if field, msg := fieldError(t, raw); status != http.StatusConflict || field != "comments" || msg != service.CommentsClosedMessage {
		t.Fatalf("a comment on the resolved practice report = %d %s, want 409 on comments", status, raw)
	}
	if list := d.demoCommentList(practiceID); list["comments_open"] != false {
		t.Fatalf("the resolved practice report's list says comments_open %v, want false", list["comments_open"])
	}
}

func TestDemoCommentsWriteNothing(t *testing.T) {
	d := newDemoE2E(t)
	before := tableCounts(t, d.pool)
	for _, must := range []string{"comments", "comment_likes", "comment_flags", "updates"} {
		if _, ok := before[must]; !ok {
			t.Fatalf("the table list %v lacks %s: the count would prove nothing", before, must)
		}
	}
	items, _ := d.feed()
	near := nearSeedReports(items)
	if len(near) == 0 {
		t.Fatal("no near seed report in the Demo feed")
	}
	reportID := reportIDOf(near[0])
	d.demoCommentList(reportID)
	status, raw := d.demoComment(reportID, "Water is at the second step here too", 0)
	if status != http.StatusCreated {
		t.Fatalf("a practice comment = %d %s", status, raw)
	}
	rootID := commentIDOf(t, raw)
	if status, raw = d.demoComment(reportID, "@"+demo.VisitorUsername+" Still rising", rootID); status != http.StatusCreated {
		t.Fatalf("a practice reply = %d %s", status, raw)
	}
	for _, verb := range []string{"like", "unlike", "delete"} {
		if status, raw := d.demoCommentAction(rootID, verb); status != http.StatusOK {
			t.Fatalf("%s = %d %s", verb, status, raw)
		}
	}
	if status, _, raw := d.demoTimelineEvents(reportID); status != http.StatusOK {
		t.Fatalf("the history = %d %s", status, raw)
	}
	if got := tableCounts(t, d.pool); !reflect.DeepEqual(before, got) {
		t.Fatalf("Demo comments changed the table row counts\nbefore: %v\nafter:  %v", before, got)
	}
}

func TestDemoCommentShapesMatchReal(t *testing.T) {
	d := newDemoE2E(t)

	// The real side: one account reports, another comments, the reporter
	// replies, then the reporter likes the comment and deletes the reply.
	reporter := newVerifiedClient(t, d.srv, d.mailer, "cshape-reporter@example.com")
	fillProfile(t, reporter, d.srv, "cshape_reporter")
	commenter := newVerifiedClient(t, d.srv, d.mailer, "cshape-commenter@example.com")
	fillProfile(t, commenter, d.srv, "cshape_commenter")
	realPost := postReport(t, reporter, d.srv.URL, map[string]any{
		"category":    "flood",
		"severity":    "low",
		"description": "Water rising near the bridge",
		"latitude":    demo.PretendLat,
		"longitude":   demo.PretendLon,
	})
	realPostRaw, _ := io.ReadAll(realPost.Body)
	realPost.Body.Close()
	if realPost.StatusCode != http.StatusCreated {
		t.Fatalf("real POST /api/reports = %d: %s", realPost.StatusCode, realPostRaw)
	}
	realID := strconv.FormatInt(int64(mustDecodeAny(t, realPostRaw)["report"].(map[string]any)["id"].(float64)), 10)
	status, realRootRaw := demoPostJSON(t, commenter, d.srv.URL+"/api/reports/"+realID+"/comments", map[string]any{"words": "Water is at the second step here too"})
	if status != http.StatusCreated {
		t.Fatalf("real comment = %d %s", status, realRootRaw)
	}
	realRootID := strconv.FormatInt(commentIDOf(t, realRootRaw), 10)
	status, realReplyRaw := demoPostJSON(t, reporter, d.srv.URL+"/api/reports/"+realID+"/comments",
		map[string]any{"words": "@cshape_commenter Still rising", "reply_to": commentIDOf(t, realRootRaw)})
	if status != http.StatusCreated {
		t.Fatalf("real reply = %d %s", status, realReplyRaw)
	}
	resp, err := reporter.Get(d.srv.URL + "/api/reports/" + realID + "/comments")
	if err != nil {
		t.Fatal(err)
	}
	realListRaw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("real list = %d %s", resp.StatusCode, realListRaw)
	}
	status, realLikeRaw := demoPostJSON(t, reporter, d.srv.URL+"/api/comments/"+realRootID+"/like", map[string]any{})
	if status != http.StatusOK {
		t.Fatalf("real like = %d %s", status, realLikeRaw)
	}
	status, realDeleteRaw := demoPostJSON(t, reporter, d.srv.URL+"/api/comments/"+strconv.FormatInt(commentIDOf(t, realReplyRaw), 10)+"/delete", map[string]any{})
	if status != http.StatusOK {
		t.Fatalf("real delete = %d %s", status, realDeleteRaw)
	}

	// The Demo side, the same steps on the visitor's own practice report.
	practiceID, _ := d.postPractice()
	status, demoRootRaw := d.demoComment(practiceID, "Water is at the second step here too", 0)
	if status != http.StatusCreated {
		t.Fatalf("Demo comment = %d %s", status, demoRootRaw)
	}
	demoRootID := commentIDOf(t, demoRootRaw)
	status, demoReplyRaw := d.demoComment(practiceID, "@"+demo.VisitorUsername+" Still rising", demoRootID)
	if status != http.StatusCreated {
		t.Fatalf("Demo reply = %d %s", status, demoReplyRaw)
	}
	status, demoListRaw := d.do(http.MethodGet, "/reports/"+strconv.FormatInt(practiceID, 10)+"/comments", nil)
	if status != http.StatusOK {
		t.Fatalf("Demo list = %d %s", status, demoListRaw)
	}
	status, demoLikeRaw := d.demoCommentAction(demoRootID, "like")
	if status != http.StatusOK {
		t.Fatalf("Demo like = %d %s", status, demoLikeRaw)
	}
	status, demoDeleteRaw := d.demoCommentAction(commentIDOf(t, demoReplyRaw), "delete")
	if status != http.StatusOK {
		t.Fatalf("Demo delete = %d %s", status, demoDeleteRaw)
	}

	check := func(name string, real, demoRaw []byte) {
		t.Helper()
		rs, ds := demoShape(mustDecodeAny(t, real)), demoShape(mustDecodeAny(t, demoRaw))
		if !reflect.DeepEqual(rs, ds) {
			rj, _ := json.Marshal(rs)
			dj, _ := json.Marshal(ds)
			t.Errorf("%s: the Demo answer has a different shape from the real one\nreal: %s\ndemo: %s", name, rj, dj)
		}
	}
	check("comment list", realListRaw, demoListRaw)
	check("comment post", realRootRaw, demoRootRaw)
	check("reply post", realReplyRaw, demoReplyRaw)
	check("like", realLikeRaw, demoLikeRaw)
	check("delete", realDeleteRaw, demoDeleteRaw)
}

func TestDemoCommentsIsolated(t *testing.T) {
	clock := &demoClock{}
	store := demo.NewStore(demo.WithStoreClock(clock.Now), demo.WithWorldSetup(demo.SeedSetup))
	one, err := store.Create()
	if err != nil {
		t.Fatal(err)
	}
	two, err := store.Create()
	if err != nil {
		t.Fatal(err)
	}
	srv, mailer, pool := newE2EServerWith(t, func(deps *api.Deps, _ *sqlcgen.Queries) {
		deps.Demo = store
	})
	a := &demoE2E{t: t, srv: srv, mailer: mailer, pool: pool, clock: clock, visit: one.ID, client: &http.Client{}}
	b := &demoE2E{t: t, srv: srv, mailer: mailer, pool: pool, clock: clock, visit: two.ID, client: &http.Client{}}

	items, _ := a.feed()
	near := nearSeedReports(items)
	if len(near) == 0 {
		t.Fatal("no near seed report in the Demo feed")
	}
	reportID := reportIDOf(near[0])
	countOf := func(d *demoE2E) float64 {
		t.Helper()
		feed, _ := d.feed()
		it := itemByID(feed, reportID)
		if it == nil {
			t.Fatalf("report %d is not in the feed", reportID)
		}
		n, _ := it["comment_count"].(float64)
		return n
	}
	beforeB := countOf(b)
	status, raw := a.demoComment(reportID, "Only in the first visit", 0)
	if status != http.StatusCreated {
		t.Fatalf("a practice comment = %d %s", status, raw)
	}
	if got := countOf(a); got != beforeB+1 {
		t.Fatalf("the first visit's comment_count = %v, want %v", got, beforeB+1)
	}
	if got := countOf(b); got != beforeB {
		t.Fatalf("the second visit's comment_count moved from %v to %v", beforeB, got)
	}
	list := b.demoCommentList(reportID)
	for _, c := range list["comments"].([]any) {
		if c.(map[string]any)["words"] == "Only in the first visit" {
			t.Fatal("the first visit's comment is in the second visit's list")
		}
	}
}

// TestDemoReportPageRendered reads the rendered /demo page (Task 3, no
// database): it loads the report page and comments scripts and holds the
// comment Delete box, and holds no Block box, Share window, flag dialog or
// rate host.
func TestDemoReportPageRendered(t *testing.T) {
	srv := demoPageServer(t, handlers.DemoLimit{})
	resp, body := demoPageGet(t, http.DefaultClient, srv.URL+"/demo")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /demo = %d, want 200", resp.StatusCode)
	}
	for _, want := range []string{`src="/static/js/report-page.js`, `src="/static/js/comments.js`,
		`href="/static/css/comments.css`, `id="comment-delete-confirm"`} {
		if !strings.Contains(body, want) {
			t.Errorf("the rendered Demo page lacks %s", want)
		}
	}
	for _, banned := range []string{`id="comment-block-confirm"`, `id="share-window"`, `id="flag-dialog"`, `id="rate-host"`,
		`src="/static/js/share.js`, `src="/static/js/stars.js`, `src="/static/js/flag.js`, `src="/static/js/mute.js`} {
		if strings.Contains(body, banned) {
			t.Errorf("the rendered Demo page holds %s", banned)
		}
	}
}
