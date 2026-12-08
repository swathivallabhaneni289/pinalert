// review_ask_e2e_test.go proves quick 261118-rz6 over the real router and a
// real Postgres: Remove needs a reason, the author's bell row opens their box,
// the box API answers only the author of a removed report (404 for everyone
// and everything else), an ask while one is open or after 3 is a 409, the
// moderator sees the ask with the note under Review asks and answers Keep
// removed or Restore, the author's bell says so, a restored report is on
// Nearby again and three places cannot hide it, and the note is in no public
// answer. Amended 2026-11-20 (quick 261120-w7m): the box also answers the
// author of a report under review (in_review), and every answer carries the
// author's own report.
package handlers_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"pinalert/internal/api"
	"pinalert/internal/service"
)

// rzBox is the author's box answer. Amended 2026-11-20 (quick 261120-w7m): it
// carries the author's own report too.
type rzBox struct {
	Why      string `json:"why"`
	State    string `json:"state"`
	Text     string `json:"text"`
	Category string `json:"category"`
	Severity string `json:"severity"`
	Area     string `json:"area"`
	Posted   string `json:"posted"`
}

func rzBoxURL(baseURL string, id int64) string {
	return baseURL + "/api/reports/" + strconv.FormatInt(id, 10) + "/review-ask"
}

// rzGet reads the box and returns the status and the raw answer.
func rzGet(t *testing.T, client *http.Client, baseURL string, id int64) (int, []byte) {
	t.Helper()
	resp, err := client.Get(rzBoxURL(baseURL, id))
	if err != nil {
		t.Fatalf("GET box: %v", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading the box: %v", err)
	}
	return resp.StatusCode, raw
}

// rzAsk posts an ask with a raw body and returns the status and the raw answer.
func rzAsk(t *testing.T, client *http.Client, baseURL string, id int64, body string) (int, []byte) {
	t.Helper()
	resp, err := client.Post(rzBoxURL(baseURL, id), "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST ask: %v", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading the ask answer: %v", err)
	}
	return resp.StatusCode, raw
}

func rzDecodeBox(t *testing.T, raw []byte) rzBox {
	t.Helper()
	var b rzBox
	if err := json.Unmarshal(raw, &b); err != nil {
		t.Fatalf("decoding the box %s: %v", raw, err)
	}
	return b
}

// rzQueue reads the two lists of quick 261118-rz6 from the moderator queue.
func rzQueue(t *testing.T, client *http.Client, baseURL string) (asks, removed []map[string]any, counts map[string]float64, raw []byte) {
	t.Helper()
	status, _, _, raw := modGetQueue(t, client, baseURL)
	if status != http.StatusOK {
		t.Fatalf("queue status %d", status)
	}
	var out struct {
		Asks    []map[string]any   `json:"asks"`
		Removed []map[string]any   `json:"removed"`
		Counts  map[string]float64 `json:"counts"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decoding the queue: %v", err)
	}
	return out.Asks, out.Removed, out.Counts, raw
}

func TestReviewAskFlow(t *testing.T) {
	srv, mailer, pool := newE2EServerWith(t, p20Tweak(newP20Clock(), func(d *api.Deps) {
		d.ModeratorEmails = modAllowList(t, "rz6-mod@example.com")
	}))
	author := newVerifiedClient(t, srv, mailer, "rz6-author@example.com")
	stranger := newVerifiedClient(t, srv, mailer, "rz6-stranger@example.com")
	moderator := newVerifiedClient(t, srv, mailer, "rz6-mod@example.com")
	flaggers := make([]*http.Client, 3)
	for i := range flaggers {
		flaggers[i] = newVerifiedClient(t, srv, mailer, "rz6-flagger-"+strconv.Itoa(i)+"@example.com")
	}

	const descRemoved = "Bridge closed near the market, water over the deck"
	const note = "I took the photo myself this morning."
	removed := submitReportGetID(t, author, srv.URL, vvbBody(descRemoved))
	shown := submitReportGetID(t, author, srv.URL, vvbBody("Shelter open at the school hall"))
	held := submitReportGetID(t, author, srv.URL, vvbBody("Power out on the whole street"))
	review := submitReportGetID(t, author, srv.URL, vvbBody("Road blocked by a fallen tree"))
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `UPDATE reports SET moderation_state = 'pending' WHERE id = $1`, held); err != nil {
		t.Fatalf("holding: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE reports SET moderation_state = 'review' WHERE id = $1`, review); err != nil {
		t.Fatalf("hiding: %v", err)
	}

	t.Run("Remove without a reason is a 400 and changes nothing", func(t *testing.T) {
		for _, body := range []string{`{}`, `{"reason":""}`, `{"reason":"text_check"}`, `{"reason":"rude"}`} {
			status, out := modActionBody(t, moderator, srv.URL, removed, "remove", body)
			if status != http.StatusBadRequest || out.Error.Field != "reason" || out.Error.Message != service.RemovalReasonMessage {
				t.Errorf("remove with %s: %d %+v, want 400 on reason", body, status, out.Error)
			}
		}
		if status, out := modActionBody(t, moderator, srv.URL, removed, "remove", `{"reason":"spam","x":1}`); status != http.StatusBadRequest || out.Error.Field != "body" {
			t.Errorf("an unknown field: %d %+v, want 400 on body", status, out.Error)
		}
		var state string
		if err := pool.QueryRow(ctx, `SELECT moderation_state FROM reports WHERE id = $1`, removed).Scan(&state); err != nil || state != "clear" {
			t.Errorf("state after refused removes = %q, %v", state, err)
		}
	})

	t.Run("Remove with False, and the author's bell row opens the box", func(t *testing.T) {
		if status, out := modActionBody(t, moderator, srv.URL, removed, "remove", `{"reason":"false"}`); status != http.StatusOK || out.Report["removed_reason"] != "false" {
			t.Fatalf("remove: %d %+v", status, out)
		}
		rows, raw := vvbBell(t, author, srv.URL)
		row, ok := rows["own_removed"]
		if !ok || row.ReviewReportID == nil || *row.ReviewReportID != removed || row.ReportID != nil || row.Link != "" {
			t.Fatalf("own_removed row = %+v in %s", row, raw)
		}
		status, boxRaw := rzGet(t, author, srv.URL, removed)
		if status != http.StatusOK {
			t.Fatalf("GET box: %d %s", status, boxRaw)
		}
		// Amended 2026-11-20 (owner on the Phase 4 flag check: "show which
		// report it is"): the box carries the author's own report, its whole
		// text, type and posting time, where it used to carry no report words.
		box := rzDecodeBox(t, boxRaw)
		if box.Why != "Why: False" || box.State != "can_ask" {
			t.Errorf("box = %+v, want Why: False and can_ask", box)
		}
		if box.Text != descRemoved || box.Category != "Flood" || box.Severity != "Low" || box.Area != "" || !strings.HasPrefix(box.Posted, "Posted ") {
			t.Errorf("box report = %+v, want the author's own report with no area", box)
		}
		if row.ReportLine != descRemoved {
			t.Errorf("own_removed row report line %q, want %q", row.ReportLine, descRemoved)
		}
		if _, err := pool.Exec(ctx, `UPDATE reports SET area_name = 'Benz Circle' WHERE id = $1`, removed); err != nil {
			t.Fatalf("naming the area: %v", err)
		}
		if _, again := rzGet(t, author, srv.URL, removed); rzDecodeBox(t, again).Area != "Benz Circle" {
			t.Errorf("the box with a stored area: %s, want area Benz Circle", again)
		}
		for _, banned := range []string{"flag", "moderator", "spam"} {
			if strings.Contains(strings.ToLower(string(boxRaw)), strings.ToLower(banned)) {
				t.Errorf("the box carries %q: %s", banned, boxRaw)
			}
		}
	})

	// Amended 2026-11-20 (owner on the Phase 4 flag check: "that report should
	// be opened up when you click the notification"): GET on the author's own
	// report under review answers in_review with the report; a stranger and
	// the moderator still get 404 for it, and POST on it is still 404.
	t.Run("a stranger, a shown, a held and a hidden report all answer 404", func(t *testing.T) {
		cases := []struct {
			name   string
			client *http.Client
			id     int64
		}{
			{"a stranger", stranger, removed},
			{"the moderator", moderator, removed},
			{"a shown report", author, shown},
			{"a held report", author, held},
			{"a stranger on a report under review", stranger, review},
			{"the moderator on a report under review", moderator, review},
			{"no report", author, 999999},
		}
		for _, c := range cases {
			if status, raw := rzGet(t, c.client, srv.URL, c.id); status != http.StatusNotFound {
				t.Errorf("%s: GET %d %s, want 404", c.name, status, raw)
			}
			// Amended 2026-11-24 (owner, quick 261124-v8n): a moderator account
			// is view only, so its POST is refused before the route with the
			// one 403 of every refused write; it still learns nothing about the
			// report. Everyone else's POST is 404 as before.
			wantPost := http.StatusNotFound
			if c.client == moderator {
				wantPost = http.StatusForbidden
			}
			if status, raw := rzAsk(t, c.client, srv.URL, c.id, `{}`); status != wantPost {
				t.Errorf("%s: POST %d %s, want %d", c.name, status, raw, wantPost)
			}
		}
		status, raw := rzGet(t, author, srv.URL, review)
		if status != http.StatusOK {
			t.Fatalf("the author's GET on a report under review: %d %s, want 200", status, raw)
		}
		if box := rzDecodeBox(t, raw); box.State != "in_review" || box.Why != "" || box.Text != "Road blocked by a fallen tree" ||
			box.Category != "Flood" || box.Severity != "Low" || !strings.HasPrefix(box.Posted, "Posted ") {
			t.Errorf("the in_review box = %+v", box)
		}
		if status, raw := rzAsk(t, author, srv.URL, review, `{}`); status != http.StatusNotFound {
			t.Errorf("the author's POST on a report under review: %d %s, want 404", status, raw)
		}
		anon := &http.Client{}
		resp, err := anon.Get(rzBoxURL(srv.URL, removed))
		if err != nil {
			t.Fatalf("anonymous GET: %v", err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("anonymous GET: %d, want 401", resp.StatusCode)
		}
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM report_review_asks`).Scan(&n); err != nil || n != 0 {
			t.Errorf("%d asks stored by refused calls (%v)", n, err)
		}
	})

	t.Run("an ask with a note, then 409 while it is open; a too long note is a 400", func(t *testing.T) {
		if status, raw := rzAsk(t, author, srv.URL, removed, `{"note":"`+strings.Repeat("a", 201)+`"}`); status != http.StatusBadRequest {
			t.Errorf("a 201 character note: %d %s", status, raw)
		}
		status, raw := rzAsk(t, author, srv.URL, removed, `{"note":"  `+note+`  "}`)
		if status != http.StatusCreated {
			t.Fatalf("ask: %d %s", status, raw)
		}
		if box := rzDecodeBox(t, raw); box.State != "asked" || box.Why != "Why: False" {
			t.Errorf("ask answer = %+v", box)
		}
		if strings.Contains(string(raw), note) {
			t.Error("the ask answer echoes the note")
		}
		status, raw = rzAsk(t, author, srv.URL, removed, `{}`)
		if status != http.StatusConflict || !strings.Contains(string(raw), service.ReviewAskOpenMessage) {
			t.Errorf("a second ask while open: %d %s", status, raw)
		}
	})

	t.Run("the moderator sees the ask with the note and keeps it removed", func(t *testing.T) {
		asks, list, counts, _ := rzQueue(t, moderator, srv.URL)
		if len(asks) != 1 || int64(asks[0]["id"].(float64)) != removed || asks[0]["ask_note"] != note || asks[0]["removed_reason"] != "false" {
			t.Fatalf("asks = %+v", asks)
		}
		if len(list) != 1 || int64(list[0]["id"].(float64)) != removed || list[0]["ask_note"] != nil {
			t.Errorf("removed list = %+v", list)
		}
		if counts["asks"] != 1 || counts["removed"] != 1 {
			t.Errorf("counts = %+v", counts)
		}
		if status, out := modAction(t, moderator, srv.URL, removed, "keep-removed"); status != http.StatusOK || out.Report["moderation"] != "removed" {
			t.Fatalf("keep removed: %d %+v", status, out)
		}
		if status, _ := modAction(t, moderator, srv.URL, removed, "keep-removed"); status != http.StatusConflict {
			t.Errorf("a repeated keep removed: %d, want 409", status)
		}
		rows, raw := vvbBell(t, author, srv.URL)
		row, ok := rows["own_stays_removed"]
		if !ok || row.Event != "Your report stays removed." || row.ReviewReportID == nil || *row.ReviewReportID != removed {
			t.Errorf("own_stays_removed row = %+v in %s", row, raw)
		}
		if _, b := rzGet(t, author, srv.URL, removed); rzDecodeBox(t, b).State != "can_ask" {
			t.Errorf("after one answered ask the box is %s", b)
		}
	})

	t.Run("asks two and three, then 409 with no asks left", func(t *testing.T) {
		for i := 0; i < 2; i++ {
			if status, raw := rzAsk(t, author, srv.URL, removed, `{}`); status != http.StatusCreated {
				t.Fatalf("ask %d: %d %s", i+2, status, raw)
			}
			if status, _ := modAction(t, moderator, srv.URL, removed, "keep-removed"); status != http.StatusOK {
				t.Fatalf("keep removed %d: %d", i+2, status)
			}
		}
		if _, b := rzGet(t, author, srv.URL, removed); rzDecodeBox(t, b).State != "no_asks_left" {
			t.Errorf("after three asks the box is %s", b)
		}
		status, raw := rzAsk(t, author, srv.URL, removed, `{}`)
		if status != http.StatusConflict || !strings.Contains(string(raw), service.ReviewAskNoneLeftMessage) {
			t.Errorf("a fourth ask: %d %s", status, raw)
		}
		rows, _ := vvbBell(t, author, srv.URL)
		if _, ok := rows["own_stays_removed"]; !ok {
			t.Error("the stays removed row is gone")
		}
	})

	t.Run("the full updates list draws the box rows as buttons", func(t *testing.T) {
		page := getPageBody(t, author, srv.URL, "/profile?part=updates")
		for _, words := range []string{"Your report was removed after review.", "Your report stays removed."} {
			row := vvbRowOf(t, page, words)
			if !strings.Contains(row, `data-review-ask="`+strconv.FormatInt(removed, 10)+`"`) || strings.Contains(row, "href=") {
				t.Errorf("%q is not a box button: %s", words, row)
			}
		}
		if strings.Contains(page, note) {
			t.Error("the updates list carries the note")
		}
		if !strings.Contains(page, `id="review-ask-box"`) {
			t.Error("the page has no box")
		}
	})

	t.Run("Restore shows it again, the bell says it is back, and three places cannot hide it", func(t *testing.T) {
		if status, out := modAction(t, moderator, srv.URL, removed, "restore"); status != http.StatusOK || out.Report["moderation"] != "clear" {
			t.Fatalf("restore: %d %+v", status, out)
		}
		if status, _ := modAction(t, moderator, srv.URL, removed, "restore"); status != http.StatusConflict {
			t.Errorf("a repeated restore: %d, want 409", status)
		}
		rows, raw := vvbBell(t, author, srv.URL)
		back, ok := rows["own_restored"]
		if !ok || back.Event != "Your report is back." || back.ReportID == nil || *back.ReportID != removed {
			t.Errorf("own_restored row = %+v in %s", back, raw)
		}
		for _, kind := range []string{"own_removed", "own_stays_removed"} {
			if rows[kind].ReviewReportID != nil {
				t.Errorf("%s still opens the box of a shown report", kind)
			}
		}
		if status, _ := rzGet(t, author, srv.URL, removed); status != http.StatusNotFound {
			t.Errorf("the box of a restored report: %d, want 404", status)
		}
		inFeed := func() bool {
			_, ok := findFeedReport(decodeFeedResponse(t, getNearby(t, stranger, srv.URL, vvbLat, vvbLon, false)), removed)
			return ok
		}
		if !inFeed() {
			t.Fatal("the restored report is not on Nearby")
		}
		for k, f := range flaggers {
			vvbFlagAt(t, f, srv.URL, removed, k+1)
		}
		if !inFeed() {
			t.Error("flags from three places hid a restored report")
		}
		page := getPageBody(t, author, srv.URL, "/profile?part=updates")
		if !strings.Contains(vvbRowOf(t, page, "Your report is back."), `href="/?report=`+strconv.FormatInt(removed, 10)+`"`) {
			t.Error("the back row does not open the report")
		}
	})

	t.Run("Restore straight from the Removed list", func(t *testing.T) {
		if status, _ := modAction(t, moderator, srv.URL, shown, "remove"); status != http.StatusOK {
			t.Fatalf("remove: %d", status)
		}
		if status, _ := modAction(t, moderator, srv.URL, shown, "keep-removed"); status != http.StatusConflict {
			t.Errorf("keep removed with no ask: %d, want 409", status)
		}
		_, list, _, _ := rzQueue(t, moderator, srv.URL)
		if len(list) != 1 || int64(list[0]["id"].(float64)) != shown || list[0]["removed_reason"] != "spam" {
			t.Fatalf("removed list = %+v", list)
		}
		if status, _ := modAction(t, moderator, srv.URL, shown, "restore"); status != http.StatusOK {
			t.Fatalf("restore: %d", status)
		}
		asks, list, counts, _ := rzQueue(t, moderator, srv.URL)
		if len(asks) != 0 || len(list) != 0 || counts["asks"] != 0 || counts["removed"] != 0 {
			t.Errorf("after restore: asks %v removed %v counts %v", asks, list, counts)
		}
	})

	t.Run("the note is in no public answer", func(t *testing.T) {
		// The author has two reports with own rows now, so the raw bell is read.
		_, bellRaw := p32uPoll(t, "bell", author, srv.URL)
		bell := string(bellRaw)
		feed := getNearby(t, stranger, srv.URL, vvbLat, vvbLon, false)
		defer feed.Body.Close()
		var buf strings.Builder
		if _, err := io.Copy(&buf, feed.Body); err != nil {
			t.Fatalf("reading the feed: %v", err)
		}
		link, _ := h10Get(t, stranger, h10URL(srv.URL, vvbLat, vvbLon, "report="+strconv.FormatInt(removed, 10)))
		linkRaw, err := json.Marshal(link)
		if err != nil {
			t.Fatalf("encoding the link answer: %v", err)
		}
		for name, body := range map[string]string{"bell": bell, "feed": buf.String(), "report link": string(linkRaw)} {
			if strings.Contains(body, note) || strings.Contains(body, "ask_note") || strings.Contains(body, "removed_reason") {
				t.Errorf("the %s carries the note or the moderation fields", name)
			}
		}
	})
}

// TestReviewAskCardFields pins the owner's 2026-12-08 change to the box ("i
// think this should whatever the details are there while its posted", then
// "yes" to the report shown as its map card) over the real router: the
// author's box, under review and removed, carries the closed category and
// severity values, the card's time, the author's own display name and
// username and the confirmed and disputed counts as the trust object counts
// them (places, never the author's own vote); a stranger and the moderator
// get the same 404 as before, with none of it; and the bell rows stay as they
// were, with no name, username or count of the author.
func TestReviewAskCardFields(t *testing.T) {
	srv, mailer, pool := newE2EServerWith(t, p20Tweak(newP20Clock(), func(d *api.Deps) {
		d.ModeratorEmails = modAllowList(t, "rzc-mod@example.com")
	}))
	author := newVerifiedClient(t, srv, mailer, "rzc-author@example.com")
	stranger := newVerifiedClient(t, srv, mailer, "rzc-stranger@example.com")
	moderator := newVerifiedClient(t, srv, mailer, "rzc-mod@example.com")
	newVerifiedClient(t, srv, mailer, "rzc-voter-1@example.com")
	newVerifiedClient(t, srv, mailer, "rzc-voter-2@example.com")
	newVerifiedClient(t, srv, mailer, "rzc-voter-3@example.com")
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	exec(`UPDATE accounts SET display_name = 'Asha K', username = 'asha_kk', username_screen = 'clear' WHERE email = 'rzc-author@example.com'`)

	review := submitReportGetID(t, author, srv.URL, vvbBody("Cars stuck at the flyover"))
	removed := submitReportGetID(t, author, srv.URL, vvbBody("Road blocked by a fallen tree"))
	exec(`UPDATE reports SET moderation_state = 'review' WHERE id = $1`, review)
	if status, _ := modActionBody(t, moderator, srv.URL, removed, "remove", `{"reason":"false"}`); status != http.StatusOK {
		t.Fatalf("remove: %d", status)
	}
	// Two confirming places (two people in one), one disputing place, and the
	// author's own confirm, which never counts.
	for _, id := range []int64{review, removed} {
		for _, v := range []struct{ email, value, cell string }{
			{"rzc-author@example.com", "confirm", "tdr1v8a"},
			{"rzc-voter-1@example.com", "confirm", "tdr1v8a"},
			{"rzc-voter-2@example.com", "confirm", "tdr1v8a"},
			{"rzc-stranger@example.com", "confirm", "tdr1v8b"},
			{"rzc-voter-3@example.com", "dispute", "tdr1v8c"},
		} {
			exec(`INSERT INTO votes (report_id, account_id, kind, value, geohash_cell)
				SELECT $1, a.id, 'content', $2, $3 FROM accounts a WHERE a.email = $4`, id, v.value, v.cell, v.email)
		}
	}

	for _, c := range []struct {
		name, state string
		id          int64
	}{{"under review", "in_review", review}, {"removed", "can_ask", removed}} {
		status, raw := rzGet(t, author, srv.URL, c.id)
		if status != http.StatusOK {
			t.Fatalf("%s: GET %d %s", c.name, status, raw)
		}
		var box map[string]any
		if err := json.Unmarshal(raw, &box); err != nil {
			t.Fatalf("%s: decoding %s: %v", c.name, raw, err)
		}
		want := map[string]string{
			"state": c.state, "category": "Flood", "category_key": "flood", "severity": "Low", "severity_level": "low",
			"name": "Asha K", "username": "asha_kk", "confirmed_text": "2", "disputed_text": "1",
		}
		for key, value := range want {
			if box[key] != value {
				t.Errorf("%s: %s = %v, want %q", c.name, key, box[key], value)
			}
		}
		when, _ := box["when"].(string)
		if when == "" || box["posted"] != "Posted "+when {
			t.Errorf("%s: when %q and posted %v, want the posted time without its Posted word", c.name, when, box["posted"])
		}
		for _, banned := range []string{"flag", "moderator", "spam", "latitude", "geohash", "tdr1v8"} {
			if strings.Contains(strings.ToLower(string(raw)), banned) {
				t.Errorf("%s: the box carries %q: %s", c.name, banned, raw)
			}
		}

		for who, client := range map[string]*http.Client{"a stranger": stranger, "the moderator": moderator} {
			status, raw := rzGet(t, client, srv.URL, c.id)
			if status != http.StatusNotFound {
				t.Errorf("%s on the %s report: %d %s, want 404", who, c.name, status, raw)
			}
			for _, leak := range []string{"asha_kk", "Asha K", "confirmed_text", "disputed_text", "category_key", "Cars stuck", "Road blocked"} {
				if strings.Contains(string(raw), leak) {
					t.Errorf("%s on the %s report: the 404 carries %q: %s", who, c.name, leak, raw)
				}
			}
		}
	}

	// The bell rows about the author's own reports are as they were: no
	// name, username or count of the author on any row.
	_, bellRaw := p32uPoll(t, "bell", author, srv.URL)
	for _, leak := range []string{"asha_kk", "Asha K", "confirmed_text", "disputed_text", "category_key"} {
		if strings.Contains(string(bellRaw), leak) {
			t.Errorf("the bell carries %q: %s", leak, bellRaw)
		}
	}
}
