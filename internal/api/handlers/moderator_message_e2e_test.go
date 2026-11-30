package handlers_test

// moderator_message_e2e_test.go proves quick 261127-kn7 (owner 2026-11-27:
// "yes do both", and a message on every decision) end to end on Postgres: a
// moderator's optional message on a decision reaches the person who posted
// the report or wrote the comment, in their bell, their full updates list and
// their review ask box, marked From a moderator and never with a moderator's
// name, and reaches nobody else and no phone. Every person here is made up and
// uses example.com.

import (
	"context"
	"encoding/json"
	"html"
	"net/http"
	"net/http/cookiejar"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"pinalert/internal/api"
	"pinalert/internal/api/handlers"
	"pinalert/internal/service"
	sqlcgen "pinalert/internal/store/sqlc"
)

// kn7Env is v8nEnv with the switchable screener behind the report service, so
// the router hands it to both moderation services for the message, and with
// the comment moderation transaction set.
type kn7Env struct {
	*v8nEnv
	scr *p812Screener
}

// kn7Setup builds the v8n fixture on a server whose report service carries
// the switchable screener (the router takes the message screen from it) and
// whose comment decisions run in the real transaction.
func kn7Setup(t *testing.T) *kn7Env {
	t.Helper()
	scr := &p812Screener{outcome: "clear"}
	var pool *pgxpool.Pool
	tx := func(ctx context.Context, fn func(q service.CommentModerationQuerier) error) error {
		return service.PgxCommentModerationTx(pool)(ctx, fn)
	}
	tweak := p20Tweak(newP20Clock(), func(d *api.Deps) {
		d.ModeratorEmails = modAllowList(t, v8nModOneEmail+","+v8nModTwoEmail)
		d.CommentModerationTx = tx
		d.OnboardingGate = true
	})
	srv, mailer, p := newE2EServerWith(t, func(d *api.Deps, q *sqlcgen.Queries) {
		tweak(d, q)
		d.Reports = service.NewReportService(q, service.WithScreener(scr), service.WithReportSignals(d.Ratings))
		d.Comments = service.NewCommentService(q, service.WithCommentScreener(scr))
	})
	pool = p
	e := &v8nEnv{srv: srv, mailer: mailer, pool: pool}
	e.mod1 = newVerifiedClient(t, srv, mailer, v8nModOneEmail)
	e.mod2 = newVerifiedClient(t, srv, mailer, v8nModTwoEmail)
	v8nModeratorDone(t, pool, v8nModOneEmail, v8nModOneName)
	v8nModeratorDone(t, pool, v8nModTwoEmail, v8nModTwoName)
	for _, a := range []struct {
		client **http.Client
		email  string
		handle string
	}{
		{&e.author, v8nAuthorEmail, v8nAuthorHandle},
		{&e.reader, v8nReaderEmail, v8nReaderHandle},
		{&e.walker, v8nWalkerEmail, v8nWalkerHandle},
		{&e.target, v8nTargetEmail, v8nTargetHandle},
	} {
		*a.client = newVerifiedClient(t, srv, mailer, a.email)
		fillProfile(t, *a.client, srv, a.handle)
		v8nNormalDone(t, *a.client, srv.URL)
	}
	for _, c := range []*http.Client{e.mod1, e.mod2, e.author, e.reader, e.walker, e.target} {
		c.CheckRedirect = modNoFollow
	}
	mustExecV8n(t, pool, `UPDATE accounts SET profile_public = true, profile_public_at = now() WHERE email = $1`, v8nAuthorEmail)
	e.report = submitReportGetID(t, e.author, srv.URL, p20Body("flood", "low"))
	raw := p20Status(t, "reader comment", p812Send(t, e.reader, http.MethodPost,
		srv.URL+"/api/reports/"+strconv.FormatInt(e.report, 10)+"/comments", `{"words":"The water is knee deep here"}`), http.StatusCreated)
	var c handlers.CommentResponse
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatalf("decoding the comment %s: %v", raw, err)
	}
	e.comment = c.ID
	return &kn7Env{v8nEnv: e, scr: scr}
}

// kn7ReportPath is the moderator route of one report decision.
func kn7ReportPath(id int64, action string) string {
	return "/api/moderation/reports/" + strconv.FormatInt(id, 10) + "/" + action
}

// kn7CommentPath is the moderator route of one comment decision.
func kn7CommentPath(id int64, action string) string {
	return "/api/moderation/comments/" + strconv.FormatInt(id, 10) + "/" + action
}

// kn7Body is a JSON body from a map.
func kn7Body(t *testing.T, m map[string]any) string {
	t.Helper()
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("marshalling %v: %v", m, err)
	}
	return string(raw)
}

// kn7Decide sends one decision and requires the status.
func kn7Decide(t *testing.T, e *kn7Env, client *http.Client, path, body string, want int) string {
	t.Helper()
	status, raw := v8nDo(t, client, e.srv.URL, http.MethodPost, path, body)
	if status != want {
		t.Fatalf("POST %s %s: %d %s, want %d", path, body, status, raw, want)
	}
	return raw
}

// kn7Rows reads the caller's /api/updates rows as raw objects, so a test can
// tell a missing key from an empty one.
func kn7Rows(t *testing.T, e *kn7Env, client *http.Client) []map[string]any {
	t.Helper()
	status, raw := v8nDo(t, client, e.srv.URL, http.MethodGet, "/api/updates", "")
	if status != http.StatusOK {
		t.Fatalf("GET /api/updates: %d %s", status, raw)
	}
	var out struct {
		Updates []map[string]any `json:"updates"`
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatalf("decoding updates %s: %v", raw, err)
	}
	return out.Updates
}

// kn7Row is the caller's row of kind about report id, or nil.
func kn7Row(rows []map[string]any, kind string, id int64) map[string]any {
	for _, r := range rows {
		if r["kind"] != kind {
			continue
		}
		for _, key := range []string{"report_id", "review_report_id"} {
			if v, ok := r[key].(float64); ok && int64(v) == id {
				return r
			}
		}
	}
	return nil
}

// kn7RowsOfKind are the caller's rows of kind, whatever they link to.
func kn7RowsOfKind(rows []map[string]any, kind string) []map[string]any {
	var out []map[string]any
	for _, r := range rows {
		if r["kind"] == kind {
			out = append(out, r)
		}
	}
	return out
}

// kn7Box reads the author's review ask box of one report: the status and the
// decoded answer as raw keys.
func kn7Box(t *testing.T, e *kn7Env, client *http.Client, id int64) (int, map[string]any) {
	t.Helper()
	status, raw := v8nDo(t, client, e.srv.URL, http.MethodGet, "/api/reports/"+strconv.FormatInt(id, 10)+"/review-ask", "")
	var out map[string]any
	if status == http.StatusOK {
		if err := json.Unmarshal([]byte(raw), &out); err != nil {
			t.Fatalf("decoding the box %s: %v", raw, err)
		}
	}
	return status, out
}

// kn7Page reads one page as text.
func kn7Page(t *testing.T, e *kn7Env, client *http.Client, path string) string {
	t.Helper()
	_, body := v8nDo(t, client, e.srv.URL, http.MethodGet, path, "")
	return body
}

// kn7SignedOut is a client with no session.
func kn7SignedOut(t *testing.T) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookie jar: %v", err)
	}
	return &http.Client{Jar: jar, CheckRedirect: modNoFollow}
}

const kn7Words = "Please say which road is flooded."

// TestKn7MessageReachesTheAuthor is the tracer: a moderator's Remove with a
// reason and a message reaches the author's /api/updates row (its message and
// its label), the review ask answer and the full updates list, escaped. A
// Remove with no message carries no moderator_message key at all.
func TestKn7MessageReachesTheAuthor(t *testing.T) {
	e := kn7Setup(t)
	kn7Decide(t, e, e.mod1, kn7ReportPath(e.report, "remove"),
		kn7Body(t, map[string]any{"reason": "false", "message": kn7Words}), http.StatusOK)

	row := kn7Row(kn7Rows(t, e, e.author), "own_removed", e.report)
	if row == nil {
		t.Fatal("the author has no own_removed row")
	}
	if row["moderator_message"] != kn7Words {
		t.Errorf("own_removed moderator_message = %v, want %q", row["moderator_message"], kn7Words)
	}
	if label, _ := row["label"].(string); !strings.Contains(label, service.ModeratorMessagePrefix+kn7Words) {
		t.Errorf("own_removed label %q does not hold %q", label, service.ModeratorMessagePrefix+kn7Words)
	}
	status, box := kn7Box(t, e, e.author, e.report)
	if status != http.StatusOK || box["moderator_message"] != kn7Words {
		t.Errorf("the box: %d %v, want 200 with moderator_message %q", status, box, kn7Words)
	}
	page := kn7Page(t, e, e.author, "/profile?part=updates")
	if !strings.Contains(page, html.EscapeString(service.ModeratorMessagePrefix+kn7Words)) {
		t.Errorf("/profile?part=updates does not show the message")
	}

	// A Remove with no message: no key at all, on the row and in the box.
	other := submitReportGetID(t, e.author, e.srv.URL, p20Body("power_outage", "low"))
	kn7Decide(t, e, e.mod1, kn7ReportPath(other, "remove"), `{"reason":"spam"}`, http.StatusOK)
	row = kn7Row(kn7Rows(t, e, e.author), "own_removed", other)
	if row == nil {
		t.Fatal("the author has no own_removed row for the second report")
	}
	if _, has := row["moderator_message"]; has {
		t.Errorf("a Remove with no message carries moderator_message: %v", row)
	}
	if _, box := kn7Box(t, e, e.author, other); box == nil {
		t.Fatal("the second box did not open")
	} else if _, has := box["moderator_message"]; has {
		t.Errorf("the box of a Remove with no message carries moderator_message: %v", box)
	}
	if n := v8nCount(t, e.pool, `SELECT count(*) FROM moderation_action_messages`); n != 1 {
		t.Errorf("%d message rows, want 1", n)
	}
}

// TestKn7KeepRemovedAndRestoreCarryTheirOwnWords: Keep removed with message B
// after the author's ask shows B on own_stays_removed and in the box, while
// own_removed still shows A; a second moderator's Restore from the Removed
// list with C shows C on own_restored and the box answers 404.
func TestKn7KeepRemovedAndRestoreCarryTheirOwnWords(t *testing.T) {
	e := kn7Setup(t)
	const a, b, c = "Words A from the removal.", "Words B on keeping it removed.", "Words C on the restore."
	kn7Decide(t, e, e.mod1, kn7ReportPath(e.report, "remove"), kn7Body(t, map[string]any{"reason": "false", "message": a}), http.StatusOK)
	if status, raw := v8nDo(t, e.author, e.srv.URL, http.MethodPost,
		"/api/reports/"+strconv.FormatInt(e.report, 10)+"/review-ask", `{"note":"It was real"}`); status/100 != 2 {
		t.Fatalf("the ask: %d %s", status, raw)
	}
	kn7Decide(t, e, e.mod1, kn7ReportPath(e.report, "keep-removed"), kn7Body(t, map[string]any{"message": b}), http.StatusOK)
	rows := kn7Rows(t, e, e.author)
	if r := kn7Row(rows, "own_stays_removed", e.report); r == nil || r["moderator_message"] != b {
		t.Errorf("own_stays_removed = %v, want the words %q", r, b)
	}
	if r := kn7Row(rows, "own_removed", e.report); r == nil || r["moderator_message"] != a {
		t.Errorf("own_removed = %v, want the older words %q", r, a)
	}
	if _, box := kn7Box(t, e, e.author, e.report); box["moderator_message"] != b {
		t.Errorf("the box = %v, want %q", box, b)
	}

	kn7Decide(t, e, e.mod2, kn7ReportPath(e.report, "restore"), kn7Body(t, map[string]any{"message": c}), http.StatusOK)
	if r := kn7Row(kn7Rows(t, e, e.author), "own_restored", e.report); r == nil || r["moderator_message"] != c {
		t.Errorf("own_restored = %v, want %q", r, c)
	}
	if status, _ := kn7Box(t, e, e.author, e.report); status != http.StatusNotFound {
		t.Errorf("the box after the restore answered %d, want 404", status)
	}
	if label := kn7Row(kn7Rows(t, e, e.author), "own_restored", e.report)["label"].(string); strings.Contains(label, v8nModTwoName) {
		t.Errorf("the label names the moderator: %q", label)
	}
}

// TestKn7KeepWithAMessageTellsTheAuthor: Keep with a message on a showing
// flagged report gives the author own_looked_at with the words and its line;
// Keep with no message on another showing flagged report writes no row.
func TestKn7KeepWithAMessageTellsTheAuthor(t *testing.T) {
	e := kn7Setup(t)
	p20Status(t, "flag", p20Flag(t, e.walker, e.srv.URL, e.report, "spam", ""), http.StatusCreated)
	other := submitReportGetID(t, e.author, e.srv.URL, p20Body("power_outage", "low"))
	p20Status(t, "flag other", p20Flag(t, e.walker, e.srv.URL, other, "spam", ""), http.StatusCreated)

	kn7Decide(t, e, e.mod1, kn7ReportPath(e.report, "keep"), kn7Body(t, map[string]any{"message": kn7Words}), http.StatusOK)
	kn7Decide(t, e, e.mod1, kn7ReportPath(other, "keep"), `{}`, http.StatusOK)

	rows := kn7Rows(t, e, e.author)
	r := kn7Row(rows, "own_looked_at", e.report)
	if r == nil {
		t.Fatal("no own_looked_at row")
	}
	if r["moderator_message"] != kn7Words || r["event"] != service.OwnLookedAtLine {
		t.Errorf("own_looked_at = %v, want the words and %q", r, service.OwnLookedAtLine)
	}
	if n := v8nOwnNotices(t, e.pool, other); n != 0 {
		t.Errorf("a Keep with no message on a showing report wrote %d own rows, want 0", n)
	}
}

// TestKn7MessageRules: 281 letters answer 400 on message and change nothing; a
// refused screen answers 422 with the exact comment sentence and changes
// nothing; a borderline screen stores the message marked borderline; a 280
// emoji message, over 1024 bytes, is accepted; an unknown key answers 400 on
// all six routes; a message holding markup comes back as plain text and is
// escaped on the profile page.
func TestKn7MessageRules(t *testing.T) {
	e := kn7Setup(t)
	path := kn7ReportPath(e.report, "remove")
	audit := func() int { return v8nCount(t, e.pool, `SELECT count(*) FROM moderation_actions`) }

	status, raw := v8nDo(t, e.mod1, e.srv.URL, http.MethodPost, path,
		kn7Body(t, map[string]any{"reason": "false", "message": strings.Repeat("a", 281)}))
	p20WantFieldRaw(t, "281 letters", status, raw, http.StatusBadRequest, "message", service.ModMessageTooLongMessage)
	if audit() != 0 {
		t.Fatal("a too long message wrote an audit row")
	}

	e.scr.set("reject")
	status, raw = v8nDo(t, e.mod1, e.srv.URL, http.MethodPost, path,
		kn7Body(t, map[string]any{"reason": "false", "message": "some words"}))
	p20WantFieldRaw(t, "refused", status, raw, http.StatusUnprocessableEntity, "message", service.RejectMessage(service.RejectHateful))
	if audit() != 0 || v8nOwnNotices(t, e.pool, e.report) != 0 {
		t.Fatal("a refused message changed something")
	}
	if n := v8nCount(t, e.pool, `SELECT count(*) FROM reports WHERE id = $1 AND moderation_state = 'removed'`, e.report); n != 0 {
		t.Fatal("a refused message removed the report")
	}

	e.scr.set("borderline")
	kn7Decide(t, e, e.mod1, path, kn7Body(t, map[string]any{"reason": "false", "message": "near the line"}), http.StatusOK)
	if n := v8nCount(t, e.pool, `SELECT count(*) FROM moderation_action_messages WHERE screen = 'borderline' AND message = 'near the line'`); n != 1 {
		t.Errorf("%d borderline message rows, want 1", n)
	}

	e.scr.set("clear")
	emoji := submitReportGetID(t, e.author, e.srv.URL, p20Body("power_outage", "low"))
	long := strings.Repeat("\U0001F30A", 280)
	if len(long) <= 1024 {
		t.Fatalf("the emoji message is %d bytes, want over 1024", len(long))
	}
	kn7Decide(t, e, e.mod1, kn7ReportPath(emoji, "remove"), kn7Body(t, map[string]any{"reason": "other", "message": long}), http.StatusOK)

	for _, p := range []string{
		kn7ReportPath(e.report, "keep"), kn7ReportPath(e.report, "remove"), kn7ReportPath(e.report, "restore"),
		kn7ReportPath(e.report, "keep-removed"), kn7CommentPath(e.comment, "keep"), kn7CommentPath(e.comment, "remove"),
	} {
		if status, raw := v8nDo(t, e.mod1, e.srv.URL, http.MethodPost, p, `{"reason":"spam","note":"x"}`); status != http.StatusBadRequest {
			t.Errorf("POST %s with an unknown key: %d %s, want 400", p, status, raw)
		}
	}

	const markup = `<img src=x onerror=alert(1)>`
	marked := submitReportGetID(t, e.author, e.srv.URL, p20Body("road_blocked", "low"))
	kn7Decide(t, e, e.mod1, kn7ReportPath(marked, "remove"), kn7Body(t, map[string]any{"reason": "other", "message": markup}), http.StatusOK)
	if r := kn7Row(kn7Rows(t, e, e.author), "own_removed", marked); r == nil || r["moderator_message"] != markup {
		t.Errorf("the markup row = %v, want the words as plain text", r)
	}
	page := kn7Page(t, e, e.author, "/profile?part=updates")
	if strings.Contains(page, markup) || !strings.Contains(page, html.EscapeString(markup)) {
		t.Error("the profile page does not escape the message")
	}
}

// p20WantFieldRaw checks an error answer's status, field and message.
func p20WantFieldRaw(t *testing.T, label string, status int, raw string, want int, field, message string) {
	t.Helper()
	if status != want {
		t.Fatalf("%s: %d %s, want %d", label, status, raw, want)
	}
	var out handlers.ErrorResponse
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatalf("%s: decoding %s: %v", label, raw, err)
	}
	if out.Error.Field != field || out.Error.Message != message {
		t.Errorf("%s: field %q message %q, want %q %q", label, out.Error.Field, out.Error.Message, field, message)
	}
}

// TestKn7NobodyElseSeesTheMessage: as the reader, the walker and a signed out
// client, no page or answer holds the message words or the key, the review ask
// route answers 404, and no phone row exists for the author.
func TestKn7NobodyElseSeesTheMessage(t *testing.T) {
	e := kn7Setup(t)
	kn7Decide(t, e, e.mod1, kn7ReportPath(e.report, "remove"),
		kn7Body(t, map[string]any{"reason": "false", "message": kn7Words}), http.StatusOK)
	kn7NoOtherSees(t, e, kn7Words, map[string]*http.Client{"reader": e.reader, "walker": e.walker, "signed out": kn7SignedOut(t)}, nil)
	if n := v8nCount(t, e.pool, `SELECT count(*) FROM push_outbox o JOIN accounts a ON a.id = o.account_id WHERE a.email = $1`, v8nAuthorEmail); n != 0 {
		t.Errorf("%d phone rows for the author, want 0", n)
	}
}

// kn7 check modes of one client in kn7NoOtherSees.
const (
	// kn7All: no page or answer holds the words or the moderator_message key.
	kn7All = ""
	// kn7OwnRows: the client has a message of its own, so its own updates may
	// hold the key, never these words; public paths hold neither.
	kn7OwnRows = "own rows"
	// kn7PublicOnly: the words are the client's own, so only the public paths
	// are read, and they hold neither.
	kn7PublicOnly = "public only"
)

// kn7NoOtherSees reads every page and answer a message could leak on as each
// client and fails on the words or the key, as modes says for each client
// (kn7All when it is not named). The review ask box answers 404 (401 signed
// out) for every client. Amended 2026-11-27 (quick 261127-kn7 review): taken
// out of TestKn7NobodyElseSeesTheMessage so the checks also run while the
// report is showing.
func kn7NoOtherSees(t *testing.T, e *kn7Env, words string, clients map[string]*http.Client, modes map[string]string) {
	t.Helper()
	id := strconv.FormatInt(e.report, 10)
	public := []string{"/", "/?report=" + id, "/api/reports/" + id + "/comments", "/u/" + v8nAuthorHandle, "/api/people/" + v8nAuthorHandle + "/reports"}
	private := []string{"/api/updates", "/profile?part=updates"}
	for name, c := range clients {
		mode := modes[name]
		for _, p := range public {
			body := kn7Page(t, e, c, p)
			if strings.Contains(body, words) || strings.Contains(body, "moderator_message") {
				t.Errorf("GET %s as the %s holds the message", p, name)
			}
		}
		if mode != kn7PublicOnly {
			for _, p := range private {
				body := kn7Page(t, e, c, p)
				if strings.Contains(body, words) || (mode == kn7All && strings.Contains(body, "moderator_message")) {
					t.Errorf("GET %s as the %s holds the message", p, name)
				}
			}
		}
		if status, _ := kn7Box(t, e, c, e.report); status != http.StatusNotFound && status != http.StatusUnauthorized {
			t.Errorf("the box as the %s answered %d, want 404 (or 401 signed out)", name, status)
		}
	}
}

// TestKn7NobodyElseSeesAMessageOnAShowingReport (quick 261127-kn7 review): a
// removed report shows on no public page, so the checks above could not fail
// there. Here the report stays up: after a report Keep with a message and a
// comment Keep with a message, the public pages show the report and the
// comment (so a leak would be seen) and hold neither message, as the reader,
// the walker, the author where it is not theirs, and a signed out client.
func TestKn7NobodyElseSeesAMessageOnAShowingReport(t *testing.T) {
	e := kn7Setup(t)
	const commentWords = "Your comment stays up, thanks."
	p20Status(t, "flag", p20Flag(t, e.walker, e.srv.URL, e.report, "spam", ""), http.StatusCreated)
	kn7Decide(t, e, e.mod1, kn7ReportPath(e.report, "keep"), kn7Body(t, map[string]any{"message": kn7Words}), http.StatusOK)
	kn7FlagComment(t, e, e.walker, e.comment)
	kn7Decide(t, e, e.mod2, kn7CommentPath(e.comment, "keep"), kn7Body(t, map[string]any{"message": commentWords}), http.StatusOK)

	// The messages were stored and reached the two who posted, so the checks
	// below are about the right rows.
	if r := kn7Row(kn7Rows(t, e, e.author), "own_looked_at", e.report); r == nil || r["moderator_message"] != kn7Words {
		t.Fatalf("the author's own_looked_at = %v", r)
	}
	if r := kn7Row(kn7Rows(t, e, e.reader), "own_comment_kept", e.report); r == nil || r["moderator_message"] != commentWords {
		t.Fatalf("the writer's own_comment_kept = %v", r)
	}
	// The report and the comment are public, so a leak would show here.
	id := strconv.FormatInt(e.report, 10)
	if body := kn7Page(t, e, e.walker, "/api/people/"+v8nAuthorHandle+"/reports"); !strings.Contains(body, p20Desc) {
		t.Fatalf("the author's public reports do not show the report: %s", body)
	}
	if body := kn7Page(t, e, e.walker, "/api/reports/"+id+"/comments"); !strings.Contains(body, "The water is knee deep here") {
		t.Fatalf("the comments do not show the kept comment: %s", body)
	}

	// The reader wrote the comment and the author posted the report: each has
	// a message of their own, never the other's; on public pages neither shows.
	everyone := map[string]*http.Client{"reader": e.reader, "author": e.author, "walker": e.walker, "signed out": kn7SignedOut(t)}
	kn7NoOtherSees(t, e, kn7Words, everyone, map[string]string{"reader": kn7OwnRows, "author": kn7PublicOnly})
	kn7NoOtherSees(t, e, commentWords, everyone, map[string]string{"reader": kn7PublicOnly, "author": kn7OwnRows})
}

// kn7FlagComment flags one comment as the walker or the target.
func kn7FlagComment(t *testing.T, e *kn7Env, client *http.Client, id int64) {
	t.Helper()
	p20Status(t, "comment flag", p812Send(t, client, http.MethodPost,
		e.srv.URL+"/api/comments/"+strconv.FormatInt(id, 10)+"/flag", `{"reasons":["spam"]}`), http.StatusCreated)
}

// kn7PostComment posts a comment (a reply when replyTo is not 0) and returns
// its id.
func kn7PostComment(t *testing.T, e *kn7Env, client *http.Client, words string, replyTo int64) int64 {
	t.Helper()
	body := map[string]any{"words": words}
	if replyTo != 0 {
		body["reply_to"] = replyTo
	}
	raw := p20Status(t, "comment", p812Send(t, client, http.MethodPost,
		e.srv.URL+"/api/reports/"+strconv.FormatInt(e.report, 10)+"/comments", kn7Body(t, body)), http.StatusCreated)
	var c handlers.CommentResponse
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatalf("decoding the comment %s: %v", raw, err)
	}
	return c.ID
}

// TestKn7CommentMessagesReachTheWriter: comment Keep and Remove with a message
// reach the writer's /api/updates and full updates list with the line and the
// words; the report's author and the person replied to never see them; a
// Remove with no message gives the writer no row; no phone row exists.
//
// Amended 2026-11-27 (owner, quick 261127-qub, "yes" to telling the writer):
// every comment Remove now tells the writer, with its reason as "Why: ..."
// in the row's why and its label (before the message sentence); a Remove with
// no message gives exactly one row with a why and no message.
func TestKn7CommentMessagesReachTheWriter(t *testing.T) {
	e := kn7Setup(t)
	const keepWords, removeWords, replyWords = "Your comment stays, thanks.", "Please keep it kind.", "Words for the walker only."

	kn7FlagComment(t, e, e.walker, e.comment)
	kn7Decide(t, e, e.mod1, kn7CommentPath(e.comment, "keep"), kn7Body(t, map[string]any{"message": keepWords}), http.StatusOK)
	r := kn7Row(kn7Rows(t, e, e.reader), "own_comment_kept", e.report)
	if r == nil || r["moderator_message"] != keepWords || r["event"] != service.OwnCommentKeptLine {
		t.Fatalf("the writer's own_comment_kept = %v", r)
	}
	if label, _ := r["label"].(string); !strings.Contains(label, service.ModeratorMessagePrefix+keepWords) {
		t.Errorf("label %q lacks the message", label)
	}

	// The walker replies to the reader; a Remove of the reply with a message
	// reaches the walker only.
	reply := kn7PostComment(t, e, e.walker, "I saw it too", e.comment)
	kn7FlagComment(t, e, e.target, reply)
	kn7Decide(t, e, e.mod2, kn7CommentPath(reply, "remove"), kn7Body(t, map[string]any{"reason": "abusive", "message": replyWords}), http.StatusOK)
	if got := kn7RowsOfKind(kn7Rows(t, e, e.walker), "own_comment_removed"); len(got) != 1 || got[0]["moderator_message"] != replyWords || got[0]["why"] != "Why: Abusive" {
		t.Errorf("the walker's own_comment_removed = %v", got)
	}

	// A Remove needs no flag: a kept comment can still be removed.
	// Amended 2026-11-27 (owner, quick 261127-qub): every comment Remove here
	// carries one of the five reasons, which the route needs now.
	kn7Decide(t, e, e.mod1, kn7CommentPath(e.comment, "remove"), kn7Body(t, map[string]any{"reason": "spam", "message": removeWords}), http.StatusOK)
	r = kn7Row(kn7Rows(t, e, e.reader), "own_comment_removed", e.report)
	if r == nil || r["moderator_message"] != removeWords || r["event"] != service.OwnCommentRemovedLine || r["why"] != "Why: Spam" {
		t.Errorf("the writer's own_comment_removed = %v", r)
	}
	if label, _ := r["label"].(string); !strings.Contains(label, "Why: Spam. "+service.ModeratorMessagePrefix+removeWords) {
		t.Errorf("label %q lacks the why sentence right before the message", label)
	}
	page := kn7Page(t, e, e.reader, "/profile?part=updates")
	for _, w := range []string{keepWords, removeWords} {
		if !strings.Contains(page, html.EscapeString(service.ModeratorMessagePrefix+w)) {
			t.Errorf("the writer's full list lacks %q", w)
		}
	}
	if strings.Contains(page, replyWords) {
		t.Error("the person replied to sees the reply's message")
	}
	for name, c := range map[string]*http.Client{"author": e.author, "target": e.target} {
		for _, p := range []string{"/api/updates", "/profile?part=updates"} {
			body := kn7Page(t, e, c, p)
			for _, w := range []string{keepWords, removeWords, replyWords} {
				if strings.Contains(body, w) {
					t.Errorf("GET %s as the %s holds %q", p, name, w)
				}
			}
		}
	}
	if body := kn7Page(t, e, e.reader, "/api/updates"); strings.Contains(body, replyWords) {
		t.Error("the person replied to has the reply's message in the bell")
	}

	// A Remove with no message: the target's comment. Amended 2026-11-27
	// (owner, quick 261127-qub): the owner's choice is made
	// (service.CommentRemoveTellsWriterWithoutMessage is true), so the target
	// gets exactly one row, with its why and no message.
	plain := kn7PostComment(t, e, e.target, "Another view", 0)
	kn7FlagComment(t, e, e.walker, plain)
	// Amended 2026-11-30 (owner, quick 261130-vb9): Other now needs a message, so the no message case uses Spam.
	kn7Decide(t, e, e.mod1, kn7CommentPath(plain, "remove"), `{"reason":"spam"}`, http.StatusOK)
	got := kn7RowsOfKind(kn7Rows(t, e, e.target), "own_comment_removed")
	if len(got) != 1 || got[0]["why"] != "Why: Spam" {
		t.Errorf("a Remove with no message gave the writer %v, want one row with Why: Spam", got)
	}
	for _, r := range got {
		if _, has := r["moderator_message"]; has {
			t.Errorf("a Remove with no message carries a message: %v", r)
		}
	}

	if n := v8nCount(t, e.pool, `SELECT count(*) FROM push_outbox o JOIN accounts a ON a.id = o.account_id WHERE a.email IN ($1, $2, $3)`,
		v8nReaderEmail, v8nWalkerEmail, v8nTargetEmail); n != 0 {
		t.Errorf("%d phone rows for the writers, want 0", n)
	}
}

// TestKn7CommentMessageRules: on a comment route, 281 letters answer 400 on
// message, a refused screen 422 with the comment sentence, and a 280 emoji
// message (over 1024 bytes) is accepted; nothing changes on a refusal.
func TestKn7CommentMessageRules(t *testing.T) {
	e := kn7Setup(t)
	kn7FlagComment(t, e, e.walker, e.comment)
	path := kn7CommentPath(e.comment, "remove")
	audit := func() int { return v8nCount(t, e.pool, `SELECT count(*) FROM comment_moderation_actions`) }

	// Amended 2026-11-27 (owner, quick 261127-qub): the comment Remove bodies
	// carry a reason, so they still answer on message and not on reason.
	status, raw := v8nDo(t, e.mod1, e.srv.URL, http.MethodPost, path, kn7Body(t, map[string]any{"reason": "spam", "message": strings.Repeat("a", 281)}))
	p20WantFieldRaw(t, "281 letters", status, raw, http.StatusBadRequest, "message", service.ModMessageTooLongMessage)
	e.scr.set("reject")
	status, raw = v8nDo(t, e.mod1, e.srv.URL, http.MethodPost, kn7CommentPath(e.comment, "keep"), kn7Body(t, map[string]any{"message": "some words"}))
	p20WantFieldRaw(t, "refused", status, raw, http.StatusUnprocessableEntity, "message", service.RejectMessage(service.RejectHateful))
	if audit() != 0 {
		t.Fatal("a refused comment message wrote an audit row")
	}
	e.scr.set("clear")
	kn7Decide(t, e, e.mod1, path, kn7Body(t, map[string]any{"reason": "spam", "message": strings.Repeat("\U0001F30A", 280)}), http.StatusOK)
	if audit() != 1 || v8nCount(t, e.pool, `SELECT count(*) FROM comment_moderation_action_messages`) != 1 {
		t.Error("the 280 emoji message was not stored")
	}
}
