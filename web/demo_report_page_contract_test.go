package web

// demo_report_page_contract_test.go pins the report page on the Demo page
// (quick 261127-03h, owner 2026-11-27: "i feel like we should have the comment
// section also"): demo.html.tmpl loads the real report page and comments
// scripts and stylesheets in the real page's order with the comment Delete box,
// and nothing of Share, Flag, Block, Mute or the stars; comments.js and
// report-page.js hide those controls on the Demo page; the real Nearby page and
// the profile page are unchanged.

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// dr03hStyles returns the local stylesheets a template links, in order.
func dr03hStyles(text string) []string {
	re := regexp.MustCompile(`<link rel="stylesheet" href="/static/css/([a-z0-9-]+\.css)`)
	var names []string
	for _, m := range re.FindAllStringSubmatch(text, -1) {
		names = append(names, m[1])
	}
	return names
}

// dr03hInOrder reports whether every name of want is in names, in that order.
func dr03hInOrder(names, want []string) bool {
	at := -1
	for _, w := range want {
		i := dm13Index(names, w)
		if i <= at {
			return false
		}
		at = i
	}
	return true
}

func TestDemoReportPageLoadsInTheRealOrder(t *testing.T) {
	demo := p13ReadTemplate(t, "demo.html.tmpl")
	index := p13ReadTemplate(t, "index.html.tmpl")

	styles := []string{"report-page.css", "comments.css", "report-panel.css"}
	for label, page := range map[string]string{"demo.html.tmpl": demo, "index.html.tmpl": index} {
		if got := dr03hStyles(page); !dr03hInOrder(got, styles) {
			t.Errorf("%s links %v, want %v in this order", label, got, styles)
		}
	}
	scripts := []string{"trust.js", "report-page.js", "comments.js", "report-form.js"}
	for label, page := range map[string]string{"demo.html.tmpl": demo, "index.html.tmpl": index} {
		if got := dm13Scripts(page); !dr03hInOrder(got, scripts) {
			t.Errorf("%s loads %v, want %v in this order", label, got, scripts)
		}
	}
	names := dm13Scripts(demo)
	if dm13Index(names, "comments.js") != dm13Index(names, "report-page.js")+1 {
		t.Errorf("the Demo page must load comments.js right after report-page.js: %v", names)
	}
}

func TestDemoReportPageHasTheDeleteBoxOnly(t *testing.T) {
	demo := p13ReadTemplate(t, "demo.html.tmpl")
	// A direct child of body: two space indent, outside the app shell.
	if !strings.Contains(demo, "\n  {{template \"comment_delete_confirm\"}}\n") {
		t.Error("demo.html.tmpl does not include the comment Delete box as a direct child of body")
	}
	if strings.Count(demo, `{{template "comment_delete_confirm"}}`) != 1 {
		t.Error("demo.html.tmpl must include the comment Delete box exactly once")
	}
	shellEnd := strings.Index(demo, `{{template "app_bottombar" .}}`)
	box := strings.Index(demo, `{{template "comment_delete_confirm"}}`)
	if shellEnd == -1 || box == -1 || box > shellEnd {
		t.Error("the comment Delete box must sit after the app shell, before the bottom bar include")
	}
	p13MustNotContain(t, "demo.html.tmpl", demo,
		`template "comment_block_confirm"`, `template "share_window.html.tmpl"`, `template "flag_dialog.html.tmpl"`,
		`id="rate-host"`, "share.css", "stars.css", "flag.css", "mute.css")
	for _, banned := range []string{"share.js", "stars.js", "flag.js", "mute.js"} {
		if dm13Index(dm13Scripts(demo), banned) != -1 {
			t.Errorf("the Demo page must not load %s", banned)
		}
	}
}

func TestDemoReportPageScriptsHideTheControls(t *testing.T) {
	comments := dm13Code(p13ReadStatic(t, "static/js/comments.js"))
	flagRule := regexp.MustCompile(`rec\.flag\.hidden = [^;]*\|\| demoPage;`)
	blockRule := regexp.MustCompile(`rec\.block\.hidden = [^;]*\|\| demoPage;`)
	if !flagRule.MatchString(comments) {
		t.Error("comments.js: the Flag hidden rule does not carry demoPage")
	}
	if !blockRule.MatchString(comments) {
		t.Error("comments.js: the Block hidden rule does not carry demoPage")
	}
	p13MustContain(t, "comments.js", comments, "var demoPage = isDemoPage();", "function apiBase()", "function isDemoPage()")

	page := dm13Code(p13ReadStatic(t, "static/js/report-page.js"))
	sync := jsFunctionBody(t, page, "syncShare()")
	if !strings.Contains(sync, "isDemoPage()") {
		t.Errorf("report-page.js: syncShare does not read isDemoPage(): %q", sync)
	}
}

func TestDemoReportPageRealPagesUnchanged(t *testing.T) {
	index := p13ReadTemplate(t, "index.html.tmpl")
	names := dm13Scripts(index)
	for _, want := range []string{"share.js", "stars.js", "flag.js", "mute.js", "comments.js", "report-page.js"} {
		if dm13Index(names, want) == -1 {
			t.Errorf("the real Nearby page no longer loads %s", want)
		}
	}
	p13MustContain(t, "index.html.tmpl", index,
		`{{template "share_window.html.tmpl" .}}`, `{{template "comment_block_confirm"}}`, `{{template "comment_delete_confirm"}}`)

	person := p13ReadTemplate(t, "person.html.tmpl")
	if dm13Index(dm13Scripts(person), "comments.js") == -1 {
		t.Error("the profile page no longer loads comments.js")
	}
	p13MustNotContain(t, "person.html.tmpl", person, "data-api-base", "data-demo")
}

// The UTF-8 bytes of the em and the en dash, written as bytes so this file
// holds neither.
var (
	emDash = string([]byte{0xe2, 0x80, 0x94})
	enDash = string([]byte{0xe2, 0x80, 0x93})
)

// TestDemoReportPageNoLongDashes pins that no file this quick task changed
// holds an em or an en dash (the project's wording rule). map.js is left out:
// it holds six long dashes in comments older than this task, which only
// changed two comments and one line there and added none (fix only this).
func TestDemoReportPageNoLongDashes(t *testing.T) {
	files := []string{
		"templates/demo.html.tmpl", "static/js/comments.js", "static/js/report-page.js",
		"comments_test.mjs", "report_page_test.mjs", "demo_contract_test.go", "report_page_contract_test.go",
		"demo_report_page_contract_test.go",
		"../internal/demo/memcomments.go", "../internal/demo/memcomments_test.go", "../internal/demo/memquerier.go",
		"../internal/demo/world.go", "../internal/demo/world_test.go", "../internal/demo/seed.go",
		"../internal/demo/seed_test.go", "../internal/demo/parity_comments_db_test.go",
		"../internal/api/handlers/demo.go", "../internal/api/handlers/demo_comments.go",
		"../internal/api/handlers/demo_comments_e2e_test.go", "../internal/api/handlers/demo_test.go",
	}
	for _, f := range files {
		raw, err := os.ReadFile(filepath.FromSlash(f))
		if err != nil {
			t.Fatalf("reading %s: %v", f, err)
		}
		if strings.Contains(string(raw), emDash) || strings.Contains(string(raw), enDash) {
			t.Errorf("%s holds an em or en dash", f)
		}
	}
}
