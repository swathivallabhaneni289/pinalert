package handlers_test

// moderator_names_e2e_test.go pins quick 261126-w3y (owner 2026-11-26, looking
// at the moderator screen: "i think we should see the name of the reporter who
// flagged it also? do you think an admin should see who reported it?", then
// "yeah do both"). The moderator answers name who posted and who flagged, under
// the public name rule of comments: a deleted account reads Deleted account, a
// username that passed the screen reads as itself, anything else reads New
// member. Only open flags count, newest first, at most 20 names; the count is
// the flag total the answer already carries. A report with no bound account has
// no poster. Nobody who is not a moderator sees anything new.
//
// It reuses the v8nSetup fixture of moderator_view_only_e2e_test.go: two name
// only moderators and four normal accounts (author, reader, walker, target),
// one report of the author and one comment of the reader on it.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"pinalert/internal/service"
	"pinalert/internal/testutil"
)

// w3yRow is the part of one moderator report row these tests read. PostedBy is
// a pointer so an absent key reads nil.
type w3yRow struct {
	ID        int64    `json:"id"`
	PostedBy  *string  `json:"posted_by"`
	FlaggedBy []string `json:"flagged_by"`
	Flags     struct {
		Total int64 `json:"total"`
	} `json:"flags"`
}

// w3yQueue reads GET /api/moderation/queue as client and returns the five lists
// and the raw body.
func w3yQueue(t *testing.T, e *v8nEnv, client *http.Client) (map[string][]w3yRow, string) {
	t.Helper()
	status, body := v8nDo(t, client, e.srv.URL, http.MethodGet, "/api/moderation/queue", "")
	if status != http.StatusOK {
		t.Fatalf("GET /api/moderation/queue: %d %s", status, body)
	}
	var lists struct {
		Asks    []w3yRow `json:"asks"`
		Review  []w3yRow `json:"review"`
		Flagged []w3yRow `json:"flagged"`
		Pending []w3yRow `json:"pending"`
		Removed []w3yRow `json:"removed"`
	}
	if err := json.Unmarshal([]byte(body), &lists); err != nil {
		t.Fatalf("decoding the queue %s: %v", body, err)
	}
	return map[string][]w3yRow{"asks": lists.Asks, "review": lists.Review, "flagged": lists.Flagged,
		"pending": lists.Pending, "removed": lists.Removed}, body
}

// w3yRowIn returns the row with id in list, failing when it is missing.
func w3yRowIn(t *testing.T, lists map[string][]w3yRow, list string, id int64, body string) w3yRow {
	t.Helper()
	for _, r := range lists[list] {
		if r.ID == id {
			return r
		}
	}
	t.Fatalf("report %d is not on the %s list: %s", id, list, body)
	return w3yRow{}
}

// w3yFind reads the Find answer of one report as a moderator.
func w3yFind(t *testing.T, e *v8nEnv, id int64) (w3yRow, string) {
	t.Helper()
	status, body := v8nDo(t, e.mod1, e.srv.URL, http.MethodGet, "/api/moderation/reports/"+strconv.FormatInt(id, 10), "")
	if status != http.StatusOK {
		t.Fatalf("Find %d: %d %s", id, status, body)
	}
	var out struct {
		Report w3yRow `json:"report"`
	}
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatalf("decoding Find %s: %v", body, err)
	}
	return out.Report, body
}

// w3yWant checks one row's names and flag total.
func w3yWant(t *testing.T, label string, r w3yRow, postedBy string, flaggedBy []string, total int64) {
	t.Helper()
	if postedBy == "" {
		if r.PostedBy != nil {
			t.Errorf("%s: posted_by = %q, want no key", label, *r.PostedBy)
		}
	} else if r.PostedBy == nil || *r.PostedBy != postedBy {
		got := "<absent>"
		if r.PostedBy != nil {
			got = *r.PostedBy
		}
		t.Errorf("%s: posted_by = %q, want %q", label, got, postedBy)
	}
	if r.FlaggedBy == nil {
		t.Errorf("%s: flagged_by is null or absent, want a list", label)
	}
	if strings.Join(r.FlaggedBy, "|") != strings.Join(flaggedBy, "|") {
		t.Errorf("%s: flagged_by = %q, want %q", label, r.FlaggedBy, flaggedBy)
	}
	if r.Flags.Total != total {
		t.Errorf("%s: flags.total = %d, want %d", label, r.Flags.Total, total)
	}
}

// w3yFlag flags a report through the public route.
func w3yFlag(t *testing.T, e *v8nEnv, client *http.Client, id int64) {
	t.Helper()
	p20Status(t, "flag", p20Flag(t, client, e.srv.URL, id, "spam", ""), http.StatusCreated)
}

// w3yNoPrivate fails when a moderator body holds a real name or an address.
func w3yNoPrivate(t *testing.T, label, body string) {
	t.Helper()
	// fillProfile gives every normal account the display name Test Person.
	for _, secret := range []string{"Test Person", "@example.com", "example.com"} {
		if strings.Contains(body, secret) {
			t.Errorf("%s holds %q", label, secret)
		}
	}
}

// w3yDelete deletes the account of client through POST /api/me/delete.
func w3yDelete(t *testing.T, e *v8nEnv, client *http.Client) {
	t.Helper()
	if status, body := v8nDo(t, client, e.srv.URL, http.MethodPost, "/api/me/delete", `{"confirm": true}`); status != http.StatusNoContent {
		t.Fatalf("POST /api/me/delete: %d %s, want 204", status, body)
	}
}

// TestW3yReportNamesForModerators: the flagged row and the Find answer name the
// poster and the open flaggers, newest first, under the name rule, and a
// dismissed flag drops out of both the names and the total.
func TestW3yReportNamesForModerators(t *testing.T) {
	e := v8nSetup(t)
	for _, c := range []*http.Client{e.reader, e.walker, e.target} {
		w3yFlag(t, e, c, e.report)
	}
	all := []string{v8nTargetHandle, v8nWalkerHandle, v8nReaderHandle}

	lists, body := w3yQueue(t, e, e.mod1)
	w3yWant(t, "flagged row", w3yRowIn(t, lists, "flagged", e.report, body), v8nAuthorHandle, all, 3)
	w3yNoPrivate(t, "the queue", body)
	found, findBody := w3yFind(t, e, e.report)
	w3yWant(t, "Find", found, v8nAuthorHandle, all, 3)
	w3yNoPrivate(t, "the Find answer", findBody)

	t.Run("a pending screen or no username reads New member", func(t *testing.T) {
		mustExecV8n(t, e.pool, `UPDATE accounts SET username_screen = 'pending' WHERE email = $1 OR email = $2`, v8nWalkerEmail, v8nAuthorEmail)
		mustExecV8n(t, e.pool, `UPDATE accounts SET username = NULL, username_screen = NULL WHERE email = $1`, v8nTargetEmail)
		found, body := w3yFind(t, e, e.report)
		w3yWant(t, "Find", found, service.CommentAuthorNewMember,
			[]string{service.CommentAuthorNewMember, service.CommentAuthorNewMember, v8nReaderHandle}, 3)
		w3yNoPrivate(t, "the Find answer", body)
		mustExecV8n(t, e.pool, `UPDATE accounts SET username_screen = 'clear' WHERE email = $1 OR email = $2`, v8nWalkerEmail, v8nAuthorEmail)
		mustExecV8n(t, e.pool, `UPDATE accounts SET username = $2, username_screen = 'clear' WHERE email = $1`, v8nTargetEmail, v8nTargetHandle)
		found, _ = w3yFind(t, e, e.report)
		w3yWant(t, "Find after the screens cleared", found, v8nAuthorHandle, all, 3)
	})

	t.Run("a dismissed flag counts nowhere", func(t *testing.T) {
		mustExecV8n(t, e.pool, `UPDATE report_flags SET dismissed_at = now()
			WHERE report_id = $1 AND account_id = (SELECT id FROM accounts WHERE email = $2)`, e.report, v8nReaderEmail)
		lists, body := w3yQueue(t, e, e.mod2)
		w3yWant(t, "flagged row", w3yRowIn(t, lists, "flagged", e.report, body), v8nAuthorHandle,
			[]string{v8nTargetHandle, v8nWalkerHandle}, 2)
	})

	t.Run("a deleted flagger and a deleted poster read Deleted account", func(t *testing.T) {
		w3yDelete(t, e, e.walker)
		found, _ := w3yFind(t, e, e.report)
		w3yWant(t, "Find after the walker left", found, v8nAuthorHandle,
			[]string{v8nTargetHandle, service.CommentAuthorDeletedAccount}, 2)
		w3yDelete(t, e, e.author)
		found, body := w3yFind(t, e, e.report)
		w3yWant(t, "Find after the author left", found, service.CommentAuthorDeletedAccount,
			[]string{v8nTargetHandle, service.CommentAuthorDeletedAccount}, 2)
		w3yNoPrivate(t, "the Find answer", body)
	})
}

// TestW3yFlaggersCapAndNoPoster: 22 open flags give the newest 20 names in
// order with a total of 22; a report with no bound account behind it, with no
// session row or with a session that has no account, has no posted_by key.
func TestW3yFlaggersCapAndNoPoster(t *testing.T) {
	e := v8nSetup(t)
	id := submitReportGetID(t, e.author, e.srv.URL, p20Body("flood", "low"))
	var want []string
	for i := 1; i <= 22; i++ {
		handle := fmt.Sprintf("w3y_flagger_%02d", i)
		acc := testutil.SeedPerson(t, e.pool, fmt.Sprintf("w3y-flagger-%02d@example.com", i), handle, false)
		// Flagger 22 is the newest.
		mustExecV8n(t, e.pool, `INSERT INTO report_flags (report_id, account_id, reasons, created_at)
			VALUES ($1, $2, ARRAY['spam'], now() - make_interval(mins => $3))`, id, acc, 23-i)
		if i >= 3 {
			want = append([]string{handle}, want...)
		}
	}
	lists, body := w3yQueue(t, e, e.mod1)
	w3yWant(t, "the 22 flag row", w3yRowIn(t, lists, "flagged", id, body), v8nAuthorHandle, want, 22)

	now := time.Now().UTC()
	readerID := int64(v8nCount(t, e.pool, `SELECT id FROM accounts WHERE email = $1`, v8nReaderEmail))
	mustExecV8n(t, e.pool, `INSERT INTO sessions (session_id) VALUES ('w3y-session-without-account')`)
	for _, session := range []string{"w3y-no-session-row", "w3y-session-without-account"} {
		orphan := testutil.InsertStoredReport(t, e.pool, testutil.StoredReport{
			SessionID: session, Category: "flood", Severity: "low", Description: "water on the road",
			Latitude: 12.9784, Longitude: 77.6408, CreatedAt: now, ExpiresAt: now.Add(6 * time.Hour),
		})
		mustExecV8n(t, e.pool, `INSERT INTO report_flags (report_id, account_id, reasons) VALUES ($1, $2, ARRAY['spam'])`, orphan, readerID)
		lists, body := w3yQueue(t, e, e.mod1)
		w3yWant(t, session, w3yRowIn(t, lists, "flagged", orphan, body), "", []string{v8nReaderHandle}, 1)
		var raw struct {
			Flagged []map[string]any `json:"flagged"`
		}
		if err := json.Unmarshal([]byte(body), &raw); err != nil {
			t.Fatalf("decoding: %v", err)
		}
		for _, r := range raw.Flagged {
			if int64(r["id"].(float64)) == orphan {
				if _, ok := r["posted_by"]; ok {
					t.Errorf("%s: the row carries a posted_by key", session)
				}
			}
		}
	}
}

// TestW3yRemovedAndAskRows: after Remove the Removed row names the poster and no
// flagger (Remove closes the flags), and after the author asks for a review the
// Review asks row names the same poster.
func TestW3yRemovedAndAskRows(t *testing.T) {
	e := v8nSetup(t)
	w3yFlag(t, e, e.reader, e.report)
	if status := v8nReportAct(t, e.mod1, e.srv.URL, e.report, "remove", 0); status != http.StatusOK {
		t.Fatalf("Remove: %d", status)
	}
	lists, body := w3yQueue(t, e, e.mod2)
	w3yWant(t, "removed row", w3yRowIn(t, lists, "removed", e.report, body), v8nAuthorHandle, []string{}, 0)
	p20Status(t, "ask for review", p812Send(t, e.author, http.MethodPost,
		e.srv.URL+"/api/reports/"+strconv.FormatInt(e.report, 10)+"/review-ask", `{}`), http.StatusCreated)
	lists, body = w3yQueue(t, e, e.mod2)
	w3yWant(t, "asks row", w3yRowIn(t, lists, "asks", e.report, body), v8nAuthorHandle, []string{}, 0)
	w3yNoPrivate(t, "the queue", body)
}

// w3yComment is the part of one comment of the moderator list these tests read.
type w3yComment struct {
	ID        int64    `json:"id"`
	PostedBy  *string  `json:"posted_by"`
	FlaggedBy []string `json:"flagged_by"`
	Flags     int      `json:"flags"`
}

func w3yCommentItem(t *testing.T, e *v8nEnv, id int64) w3yComment {
	t.Helper()
	status, body := v8nDo(t, e.mod1, e.srv.URL, http.MethodGet, "/api/moderation/comments", "")
	if status != http.StatusOK {
		t.Fatalf("GET /api/moderation/comments: %d %s", status, body)
	}
	w3yNoPrivate(t, "the comment list", body)
	var out struct {
		Comments []w3yComment `json:"comments"`
	}
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatalf("decoding the comment list %s: %v", body, err)
	}
	for _, c := range out.Comments {
		if c.ID == id {
			return c
		}
	}
	t.Fatalf("comment %d is not on the list: %s", id, body)
	return w3yComment{}
}

func w3yWantComment(t *testing.T, label string, c w3yComment, postedBy string, flaggedBy []string) {
	t.Helper()
	if c.PostedBy == nil || *c.PostedBy != postedBy {
		t.Errorf("%s: posted_by = %v, want %q", label, c.PostedBy, postedBy)
	}
	if c.FlaggedBy == nil || strings.Join(c.FlaggedBy, "|") != strings.Join(flaggedBy, "|") {
		t.Errorf("%s: flagged_by = %#v, want %q", label, c.FlaggedBy, flaggedBy)
	}
	if c.Flags != len(flaggedBy) {
		t.Errorf("%s: flags = %d, want %d", label, c.Flags, len(flaggedBy))
	}
}

// TestW3yCommentNames: the comment list names the writer and the open
// flaggers, newest first; a pending screen reads New member; a flagger who
// deletes their account takes their comment flag with them.
func TestW3yCommentNames(t *testing.T) {
	e := v8nSetup(t)
	for _, c := range []*http.Client{e.walker, e.target} {
		p20Status(t, "comment flag", p812Send(t, c, http.MethodPost,
			e.srv.URL+"/api/comments/"+strconv.FormatInt(e.comment, 10)+"/flag", `{"reasons":["spam"]}`), http.StatusCreated)
	}
	w3yWantComment(t, "the comment", w3yCommentItem(t, e, e.comment), v8nReaderHandle, []string{v8nTargetHandle, v8nWalkerHandle})

	mustExecV8n(t, e.pool, `UPDATE accounts SET username_screen = 'pending' WHERE email = $1 OR email = $2`, v8nReaderEmail, v8nTargetEmail)
	w3yWantComment(t, "pending screens", w3yCommentItem(t, e, e.comment), service.CommentAuthorNewMember,
		[]string{service.CommentAuthorNewMember, v8nWalkerHandle})
	mustExecV8n(t, e.pool, `UPDATE accounts SET username_screen = 'clear' WHERE email = $1 OR email = $2`, v8nReaderEmail, v8nTargetEmail)

	w3yDelete(t, e, e.walker)
	w3yWantComment(t, "after the walker left", w3yCommentItem(t, e, e.comment), v8nReaderHandle, []string{v8nTargetHandle})
}

// TestW3yNothingNewForAnyoneElse: the author, the reader and a signed out
// client never see posted_by, flagged_by or the handles of the two who only
// flagged, on any public read, and the moderator routes answer them 404.
func TestW3yNothingNewForAnyoneElse(t *testing.T) {
	e := v8nSetup(t)
	for _, c := range []*http.Client{e.walker, e.target} {
		w3yFlag(t, e, c, e.report)
		p20Status(t, "comment flag", p812Send(t, c, http.MethodPost,
			e.srv.URL+"/api/comments/"+strconv.FormatInt(e.comment, 10)+"/flag", `{"reasons":["spam"]}`), http.StatusCreated)
	}
	// The moderator does see them, so the absence below is not an empty fixture.
	if _, body := w3yQueue(t, e, e.mod1); !strings.Contains(body, v8nWalkerHandle) {
		t.Fatalf("the moderator queue does not name the walker: %s", body)
	}

	id := strconv.FormatInt(e.report, 10)
	paths := []string{"/api/updates", "/", "/?report=" + id, "/profile?part=updates", "/u/" + v8nAuthorHandle,
		"/api/people/" + v8nAuthorHandle + "/reports", "/api/reports/" + id + "/comments"}
	signedOut := &http.Client{CheckRedirect: modNoFollow}
	for name, c := range map[string]*http.Client{"author": e.author, "reader": e.reader, "signed out": signedOut} {
		for _, path := range paths {
			_, body := v8nDo(t, c, e.srv.URL, http.MethodGet, path, "")
			for _, banned := range []string{"posted_by", "flagged_by", v8nWalkerHandle, v8nTargetHandle} {
				if strings.Contains(body, banned) {
					t.Errorf("GET %s as %s holds %q", path, name, banned)
				}
			}
		}
	}
	for name, c := range map[string]*http.Client{"author": e.author, "reader": e.reader} {
		for _, path := range []string{"/api/moderation/queue", "/api/moderation/reports/" + id, "/api/moderation/comments"} {
			if status, _ := v8nDo(t, c, e.srv.URL, http.MethodGet, path, ""); status != http.StatusNotFound {
				t.Errorf("GET %s as %s: %d, want 404", path, name, status)
			}
		}
	}
}
