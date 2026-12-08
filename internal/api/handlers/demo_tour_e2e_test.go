// demo_tour_e2e_test.go proves the server's half of the Demo's guided tour
// (quick 261209-2jt, 2026-12-09; owner: "maybe we just automate it and just show
// everything around the main important features"): the Watch tour link in the
// strip, where it goes and where the tour script loads, and that the practice
// line the tour types is a line the Demo accepts and the pretend neighbours
// confirm. The tour script itself is checked by web/demo_tour_test.mjs.
package handlers_test

import (
	"io/fs"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"pinalert/internal/api/handlers"
	"pinalert/internal/demo"
	"pinalert/web"
)

var (
	demoTourTagRe   = regexp.MustCompile(`<a [^>]*demo-strip__tour[^>]*>`)
	demoTourClassRe = regexp.MustCompile(`class="([^"]*)"`)
	demoScriptRe    = regexp.MustCompile(`<script src="/static/js/([a-z0-9-]+\.js)`)
	demoVisitAttrRe = regexp.MustCompile(`data-visit="([^"]+)"`)
)

// TestDemoStripHasWatchTourLink pins the Watch tour link on the page's strip:
// one of two constant addresses by the from query, never a visit, hidden until
// the tour script shows it, and Exit demo unchanged next to it. The tour script
// loads right after demo.js and is the last script of Nearby. Two visits give
// two worlds, so the link starts the tour again in a new one.
func TestDemoStripHasWatchTourLink(t *testing.T) {
	srv := demoPageServer(t, handlers.DemoLimit{})
	for _, tc := range []struct{ query, tour, exit string }{
		{"", "/demo", "/login"},
		{"?from=welcome", "/demo?from=welcome", "/welcome"},
		{"?from=https://evil.example", "/demo", "/login"},
		{"?from=Welcome", "/demo", "/login"},
		{"?from=welcome&from=https://evil.example", "/demo?from=welcome", "/welcome"},
	} {
		resp, body := demoPageGet(t, http.DefaultClient, srv.URL+"/demo"+tc.query)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET /demo%s = %d, want 200", tc.query, resp.StatusCode)
		}
		if got := resp.Header.Values("Set-Cookie"); len(got) != 0 {
			t.Errorf("GET /demo%s set a cookie: %v", tc.query, got)
		}
		tags := demoTourTagRe.FindAllString(body, -1)
		if len(tags) != 1 {
			t.Fatalf("GET /demo%s has %d Watch tour links, want 1", tc.query, len(tags))
		}
		tag := tags[0]
		if m := demoTourClassRe.FindStringSubmatch(tag); m == nil || m[1] != "btn demo-strip__tour" {
			t.Errorf("GET /demo%s Watch tour class = %v, want btn demo-strip__tour", tc.query, m)
		}
		if !regexp.MustCompile(`\shidden[\s>]`).MatchString(tag) {
			t.Errorf("GET /demo%s Watch tour link is not drawn hidden: %s", tc.query, tag)
		}
		if m := demoHrefRe.FindStringSubmatch(tag); m == nil || m[1] != tc.tour {
			t.Errorf("GET /demo%s Watch tour goes to %v, want %q", tc.query, m, tc.tour)
		}
		if strings.Contains(tag, "v=") {
			t.Errorf("GET /demo%s Watch tour link names a visit: %s", tc.query, tag)
		}
		if !strings.Contains(body, ">Watch tour</a>") {
			t.Errorf("GET /demo%s has no Watch tour words", tc.query)
		}
		exit := demoExitRe.FindString(body)
		if m := demoHrefRe.FindStringSubmatch(exit); m == nil || m[1] != tc.exit {
			t.Errorf("GET /demo%s Exit goes to %v, want %q", tc.query, m, tc.exit)
		}
		// Watch tour comes right before Exit demo in the strip.
		if strings.Index(body, "demo-strip__tour") > strings.Index(body, "demo-strip__exit") {
			t.Errorf("GET /demo%s draws Watch tour after Exit demo", tc.query)
		}

		var scripts []string
		for _, m := range demoScriptRe.FindAllStringSubmatch(body, -1) {
			scripts = append(scripts, m[1])
		}
		n := len(scripts)
		if n < 2 || scripts[n-1] != "demo-tour.js" || scripts[n-2] != "demo.js" {
			t.Errorf("GET /demo%s loads %v, want demo-tour.js right after demo.js as the last script", tc.query, scripts)
		}
	}

	_, first := demoPageGet(t, http.DefaultClient, srv.URL+"/demo")
	_, second := demoPageGet(t, http.DefaultClient, srv.URL+"/demo")
	a, b := demoVisitAttrRe.FindStringSubmatch(first), demoVisitAttrRe.FindStringSubmatch(second)
	if a == nil || b == nil || a[1] == b[1] {
		t.Errorf("two GET /demo gave the visits %v and %v, want two different worlds", a, b)
	}
}

// TestDemoTourPracticeLineIsAccepted pins the line the tour types: the script
// holds exactly this text, the Demo API accepts it at the pretend position as a
// flood report, and the pretend neighbours make it Confirmed about 8 seconds
// later (the tour's second step can be satisfied).
func TestDemoTourPracticeLineIsAccepted(t *testing.T) {
	const line = "Water is knee deep on our street."
	raw, err := fs.ReadFile(web.StaticFS, "static/js/demo-tour.js")
	if err != nil {
		t.Fatalf("reading demo-tour.js: %v", err)
	}
	if !strings.Contains(string(raw), "var PRACTICE_LINE = '"+line+"';") {
		t.Fatalf("demo-tour.js does not hold the practice line %q", line)
	}

	d := newDemoE2E(t)
	before := tableCounts(t, d.pool)
	status, answer := d.do(http.MethodPost, "/reports", map[string]any{
		"category":    "flood",
		"severity":    "low",
		"description": line,
		"latitude":    demo.PretendLat,
		"longitude":   demo.PretendLon,
	})
	if status != http.StatusCreated {
		t.Fatalf("POST the tour's practice line = %d, want 201: %s", status, answer)
	}
	id := reportIDOf(mustDecodeAny(t, answer)["report"].(map[string]any))
	items, _ := d.feed()
	mine := itemByID(items, id)
	if mine == nil {
		t.Fatalf("the tour's practice report %d is not in the feed", id)
	}
	if confirmed, _ := mine["confirmed_by_people"].(bool); confirmed {
		t.Fatalf("the practice report reads confirmed before any neighbour voted")
	}
	d.advanceTouching(8*time.Second + time.Second)
	items, _ = d.feed()
	if confirmed, _ := itemByID(items, id)["confirmed_by_people"].(bool); !confirmed {
		t.Fatalf("the practice report does not read confirmed about 8 seconds after the post")
	}
	if got := tableCounts(t, d.pool); len(got) != len(before) {
		t.Fatalf("the table list changed: %v -> %v", before, got)
	}
	for table, n := range before {
		if got := tableCounts(t, d.pool)[table]; got != n {
			t.Errorf("the tour's practice post changed %s from %d to %d rows", table, n, got)
		}
	}
}
