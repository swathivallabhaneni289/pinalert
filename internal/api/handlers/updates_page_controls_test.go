// updates_page_controls_test.go proves the x and Clear all on the Updates page
// of My activity over the real router and a real Postgres (quick 261207-td2,
// owner 2026-12-07: "but the updates doesnt have clear all or x"). Every person
// here is made up and uses example.com.
package handlers_test

import (
	"fmt"
	"html"
	"net/http"
	"regexp"
	"strings"
	"testing"
)

// pageUpdateRow is one li of the Updates page, as the server wrote it.
type pageUpdateRow struct {
	ID        int64
	CreatedAt string // unescaped, as the script reads it
	Inner     string
}

var pageUpdateRowPattern = regexp.MustCompile(`(?s)<li class="urow[^"]*" data-update-id="(\d+)" data-created-at="([^"]*)"[^>]*>(.*?)</li>`)

func pageUpdateRows(t *testing.T, body string) []pageUpdateRow {
	t.Helper()
	var rows []pageUpdateRow
	for _, m := range pageUpdateRowPattern.FindAllStringSubmatch(body, -1) {
		var id int64
		if _, err := fmt.Sscan(m[1], &id); err != nil {
			t.Fatalf("row id %q: %v", m[1], err)
		}
		rows = append(rows, pageUpdateRow{ID: id, CreatedAt: html.UnescapeString(m[2]), Inner: m[3]})
	}
	return rows
}

func TestTd2PageRemoveOverHTTP(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	owner, _ := p907Person(t, srv, mailer, pool, "td2-owner@example.com", "pageowner", true)
	for i, name := range []string{"pagefanone", "pagefantwo", "pagefanthree"} {
		fan, _ := p907Person(t, srv, mailer, pool, fmt.Sprintf("td2-fan%d@example.com", i), name, true)
		p907Post(t, fan, srv, "/api/people/pageowner/follow", http.StatusNoContent)
	}

	got, raw := p32uPoll(t, "three followers", owner, srv.URL)
	if len(got.Updates) != 3 {
		t.Fatalf("three followers: %d bell rows, want 3, body %s", len(got.Updates), raw)
	}
	wire := dismissRowsOf(t, raw)

	body := getProfileQuery(t, owner, srv.URL, "part=updates")
	rows := pageUpdateRows(t, body)
	if len(rows) != 3 {
		t.Fatalf("the page holds %d rows, want 3", len(rows))
	}
	byID := map[int64]pageUpdateRow{}
	for _, r := range rows {
		byID[r.ID] = r
	}
	for _, w := range wire {
		r, ok := byID[w.ID]
		if !ok {
			t.Fatalf("the page lacks the bell's row %d", w.ID)
		}
		if r.CreatedAt != w.CreatedAt {
			t.Errorf("row %d: page created_at %q, bell created_at %q; they must match byte for byte", w.ID, r.CreatedAt, w.CreatedAt)
		}
		link := strings.Index(r.Inner, "</a>")
		x := strings.Index(r.Inner, `class="urow__remove" data-remove="`+fmt.Sprint(w.ID)+`"`)
		if link < 0 || x < 0 {
			t.Fatalf("row %d: no </a> (%d) or no x (%d) in %s", w.ID, link, x, r.Inner)
		}
		if x < link {
			t.Errorf("row %d: the x sits before the link ends, so it would be inside the anchor", w.ID)
		}
		if strings.Contains(r.Inner[:link], "urow__remove") {
			t.Errorf("row %d: the anchor holds the x", w.ID)
		}
		label := regexp.MustCompile(`data-remove="\d+" aria-label="([^"]*)"`).FindStringSubmatch(r.Inner)
		if label == nil {
			t.Fatalf("row %d: the x has no aria-label in %s", w.ID, r.Inner)
		}
		name := html.UnescapeString(label[1])
		if !strings.HasPrefix(name, "Remove ") || strings.Contains(name, "New.") {
			t.Errorf("row %d: x name %q must start with Remove and hold no New.", w.ID, name)
		}
	}
	if !strings.Contains(body, `id="updates-empty" hidden`) {
		t.Errorf("the page lacks the hidden updates-empty block")
	}

	// The page's own strings dismiss one row: 204, gone from the page and the bell.
	target := rows[0]
	resp := p32uPost(t, owner, srv.URL+"/api/updates/dismiss", dismissBody(target.ID, target.CreatedAt))
	p20Status(t, "the page's dismiss", resp, http.StatusNoContent)

	body = getProfileQuery(t, owner, srv.URL, "part=updates")
	if strings.Contains(body, fmt.Sprintf(`data-update-id="%d"`, target.ID)) {
		t.Errorf("the page still holds the removed row %d", target.ID)
	}
	for _, r := range rows[1:] {
		if !strings.Contains(body, fmt.Sprintf(`data-update-id="%d"`, r.ID)) {
			t.Errorf("the page lost the kept row %d", r.ID)
		}
	}
	got, raw = p32uPoll(t, "after the page dismiss", owner, srv.URL)
	if len(got.Updates) != 2 {
		t.Fatalf("after the page dismiss: %d bell rows, want 2, body %s", len(got.Updates), raw)
	}
	for _, w := range dismissRowsOf(t, raw) {
		if w.ID == target.ID {
			t.Errorf("the bell still holds the removed row %d", target.ID)
		}
	}
}

func TestTd2PageClearOverHTTP(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	owner, _ := p907Person(t, srv, mailer, pool, "td2-clr-owner@example.com", "clearpageowner", true)
	quiet, _ := p907Person(t, srv, mailer, pool, "td2-clr-quiet@example.com", "clearquiet", true)
	for i, name := range []string{"clearpagefanone", "clearpagefantwo", "clearpagefanthree"} {
		fan, _ := p907Person(t, srv, mailer, pool, fmt.Sprintf("td2-clr-fan%d@example.com", i), name, true)
		p907Post(t, fan, srv, "/api/people/clearpageowner/follow", http.StatusNoContent)
	}

	body := getProfileQuery(t, owner, srv.URL, "part=updates")
	if n := strings.Count(body, `id="updates-clear"`); n != 1 {
		t.Fatalf("the page holds %d Clear all buttons, want 1", n)
	}
	rows := pageUpdateRows(t, body)
	if len(rows) != 3 {
		t.Fatalf("the page holds %d rows, want 3", len(rows))
	}
	var upTo int64
	for _, r := range rows {
		if r.ID > upTo {
			upTo = r.ID
		}
	}

	resp := p32uPost(t, owner, srv.URL+"/api/updates/clear", clearBody(upTo, rows[0].CreatedAt))
	p20Status(t, "the page's clear", resp, http.StatusNoContent)

	body = getProfileQuery(t, owner, srv.URL, "part=updates")
	if n := strings.Count(body, `data-update-id=`); n != 0 {
		t.Errorf("after the clear the page holds %d rows, want 0", n)
	}
	if strings.Contains(body, `id="updates-clear"`) {
		t.Errorf("after the clear the page still draws Clear all")
	}
	if !strings.Contains(body, "No updates yet") {
		t.Errorf("after the clear the page lacks No updates yet")
	}
	got, raw := p32uPoll(t, "after the page clear", owner, srv.URL)
	if len(got.Updates) != 0 {
		t.Fatalf("after the page clear: %d bell rows, want 0, body %s", len(got.Updates), raw)
	}

	// An account with no rows draws neither control.
	body = getProfileQuery(t, quiet, srv.URL, "part=updates")
	if strings.Contains(body, `id="updates-clear"`) || strings.Contains(body, "urow__remove") {
		t.Errorf("an account with no rows draws Clear all or an x")
	}
}
