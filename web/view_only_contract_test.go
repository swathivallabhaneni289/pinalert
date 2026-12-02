package web

// Quick 261124-v8n (owner 2026-11-24): a moderator account is view only. Every
// page it can open marks its root element data-read-only when the server drew
// it for such an account, and main.css hides the controls the server refuses
// for it. The rendered pages are checked in
// internal/api/handlers/moderator_view_only_e2e_test.go; this pins the source.

import (
	"strings"
	"testing"
)

func TestV8nReadOnlyPagesAndRules(t *testing.T) {
	const mark = `<html lang="en"{{if .Chrome.ViewOnly}} data-read-only{{end}}>`
	for _, page := range []string{"index.html.tmpl", "low.html.tmpl", "person.html.tmpl", "settings.html.tmpl", "alerts.html.tmpl", "profile.html.tmpl", "moderate.html.tmpl"} {
		if n := strings.Count(p421ReadTemplate(t, page), mark); n != 1 {
			t.Errorf("%s holds the read only mark %d times, want 1", page, n)
		}
	}
	css := p421ReadStatic(t, "css/main.css")
	for _, sel := range []string{
		"[data-open-report]", "#low-report", ".vote-controls", ".vote-takeback", ".vote-note", ".vote-error",
		".flag-control", ".report-page__share", ".composer", ".comment__reply", ".comment__dot", ".comment__like",
		".comment__more-wrap", "#person-actions", ".person-more-wrap", `.app-topbar__link[href="/me"]`, `.app-bar__item[href="/me"]`,
		`#settings-activity-box > a[href="/profile"]`,
		"#settings-alerts-section", `section[aria-labelledby="settings-people-title"]`,
	} {
		if !strings.Contains(css, "html[data-read-only] "+sel+":not([hidden])") {
			t.Errorf("main.css does not hide %s on a read only page", sel)
		}
	}
	// Amended 2026-12-02 (owner, quick 261202-nyr): no Your rating on profile
	// pages, so its read only rule is gone with it.
	if strings.Contains(css, "#person-rating") {
		t.Errorf("main.css still hides the removed #person-rating")
	}
	if strings.Contains(css, "!important") {
		t.Errorf("main.css must not use !important")
	}
}
