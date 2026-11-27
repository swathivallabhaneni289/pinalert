package web

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// Phase 8 plan 04 (D-05, D-06, SC5): the public status page a shared link opens.
// These contract tests read the embedded template and stylesheet only; the
// served page is proved end to end in internal/api/handlers.

const (
	publicPageTemplate = "templates/share_status.html.tmpl"
	publicPageCSS      = "static/css/public.css"
)

var publicTemplateComment = regexp.MustCompile(`(?s)\{\{/\*.*?\*/\}\}`)

// publicPageMarkup returns the template text with its leading comment removed,
// so the checks below read markup and actions only.
func publicPageMarkup(t *testing.T) string {
	t.Helper()
	raw, err := fs.ReadFile(TemplatesFS, publicPageTemplate)
	if err != nil {
		t.Fatalf("reading %s: %v", publicPageTemplate, err)
	}
	return publicTemplateComment.ReplaceAllString(string(raw), "")
}

// TestPublicPageHasNoScript pins that the page runs no script at all and does
// not call app_head, which would register the service worker for a reader who
// has no account (UI-SPEC 6a).
func TestPublicPageHasNoScript(t *testing.T) {
	markup := publicPageMarkup(t)
	if !strings.Contains(markup, `{{define "share_status"}}`) {
		t.Errorf("%s does not define share_status", publicPageTemplate)
	}
	for _, banned := range []string{"<script", "app_head", "theme.js", "onclick=", "onload=", "javascript:"} {
		if strings.Contains(strings.ToLower(markup), banned) {
			t.Errorf("%s holds %q: the public page carries no script", publicPageTemplate, banned)
		}
	}
	// The preview tags: the title is the h1 text, the description the fixed line.
	for _, want := range []string{
		`<meta name="robots" content="noindex, nofollow">`,
		`<meta property="og:title" content="{{.Title}}">`,
		`<meta property="og:description" content="{{.OGDescription}}">`,
		`<meta property="og:url" content="{{.CanonicalURL}}">`,
		`<meta property="og:type" content="website">`,
		`<meta property="og:image" content="{{.OGImageURL}}">`,
		`<h1 class="public-title">{{.Title}}</h1>`,
		`<title>{{.Title}} · Pinalert</title>`,
		`href="/login">Sign in to see more</a>`,
	} {
		if !strings.Contains(markup, want) {
			t.Errorf("%s does not contain %q", publicPageTemplate, want)
		}
	}
	// The page names no field that could hold the reporter's words or a place.
	//
	// Amended 2026-11-27 (owner, quick 261127-sji): the page reads the
	// reporter's words only as .Words, in the body
	// (TestSjiPublicPageWordsInBodyOnly). Every entry below stays banned,
	// .Description included.
	for _, banned := range []string{".Description", ".Latitude", ".Longitude", ".Distance", ".Username", ".Email", ".Comments"} {
		if strings.Contains(markup, banned) {
			t.Errorf("%s reads %q: the public page shows no such field", publicPageTemplate, banned)
		}
	}
}

// TestPublicPageControlsMeetTouchTarget pins that the three buttons of the page
// (Sign in to see more, Disclaimer, Policy) are at least the 44px token high.
func TestPublicPageControlsMeetTouchTarget(t *testing.T) {
	raw, err := fs.ReadFile(StaticFS, publicPageCSS)
	if err != nil {
		t.Fatalf("reading %s: %v", publicPageCSS, err)
	}
	rules := parseCSSRules(string(raw))
	rule, ok := ruleBySelector(rules, ".public-page .btn")
	if !ok {
		t.Fatalf("%s has no .public-page .btn rule", publicPageCSS)
	}
	if got := declsOf(rule.declBody)["min-height"]; got != "var(--touch-target-min)" {
		t.Errorf(".public-page .btn min-height = %q, want var(--touch-target-min)", got)
	}
	markup := publicPageMarkup(t)
	for _, want := range []string{
		`class="btn btn--primary public-signin" href="/login"`,
		`class="btn" href="/disclaimer"`,
		`class="btn" href="/policy"`,
	} {
		if !strings.Contains(markup, want) {
			t.Errorf("%s does not draw %q as a .btn", publicPageTemplate, want)
		}
	}
}

// TestSjiPublicPageWordsInBodyOnly (owner, quick 261127-sji, 2026-11-27): the
// page shows the reporter's words as one paragraph that opens the box column,
// and only in the body, so the head and the link preview never carry them. The
// rule is a plain reading paragraph: no display, no opacity, no white-space and
// no line clamp, and long words wrap.
func TestSjiPublicPageWordsInBodyOnly(t *testing.T) {
	markup := publicPageMarkup(t)
	for _, once := range []string{"{{.Words}}", "{{if .Words}}"} {
		if got := strings.Count(markup, once); got != 1 {
			t.Errorf("%s holds %q %d times, want 1", publicPageTemplate, once, got)
		}
	}
	head, body, ok := strings.Cut(markup, "</head>")
	if !ok {
		t.Fatalf("%s has no </head>", publicPageTemplate)
	}
	if strings.Contains(head, ".Words") {
		t.Errorf("%s reads .Words in the head: the preview must carry none of the words", publicPageTemplate)
	}
	const para = `<p class="public-words">{{.Words}}</p>`
	main := strings.Index(body, `<div class="public-main">`)
	at := strings.Index(body, para)
	tooMany := strings.Index(body, "{{if .TooMany}}")
	if main < 0 || at < 0 || tooMany < 0 || !(main < at && at < tooMany) {
		t.Errorf("%s: %q is at %d, want after <div class=\"public-main\"> (%d) and before {{if .TooMany}} (%d)", publicPageTemplate, para, at, main, tooMany)
	}

	raw, err := fs.ReadFile(StaticFS, publicPageCSS)
	if err != nil {
		t.Fatalf("reading %s: %v", publicPageCSS, err)
	}
	rule, ok := ruleBySelector(parseCSSRules(string(raw)), ".public-words")
	if !ok {
		t.Fatalf("%s has no .public-words rule", publicPageCSS)
	}
	decls := declsOf(rule.declBody)
	for name, want := range map[string]string{
		"margin":        "0 0 var(--space-md)",
		"max-width":     "72ch",
		"color":         "var(--color-text)",
		"font-size":     "var(--font-size-heading)",
		"line-height":   "var(--line-height-body)",
		"font-weight":   "var(--font-weight-regular)",
		"overflow-wrap": "anywhere",
	} {
		if got := decls[name]; got != want {
			t.Errorf(".public-words %s = %q, want %q", name, got, want)
		}
	}
	for name := range decls {
		if name == "display" || name == "opacity" || name == "white-space" || strings.Contains(name, "line-clamp") {
			t.Errorf(".public-words sets %s: the words are a plain paragraph", name)
		}
	}
}
