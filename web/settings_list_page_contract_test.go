package web

// The Settings list pages (owner 2026-12-08: "i think the blocked page should
// open in like a new page instead of pop up", then, of the People and reports
// rows of Settings: "all these should open in a new page instead of pop
// ups"). Muted reports, Muted people and Blocked people are each a page,
// /settings/muted-reports, /settings/muted-people and /settings/blocked, in the
// shell of the Followers and Following page. These tests read the shipped
// template, stylesheet and script from the embedded trees. The rendered page
// is proven over the real router by settings_list_page_e2e_test.go.

import (
	"os"
	"strings"
	"testing"
)

// TestSettingsListPageTemplate pins the page: the shell of the Followers and
// Following page (the top bar, the people page classes and stylesheet, the
// laptop Back to Settings, the card with four loading rows, the empty and the
// error state), the title and the words written by the server from the kind,
// the stylesheet of the Muted reports rows, and no window of any kind.
func TestSettingsListPageTemplate(t *testing.T) {
	page := p421ReadTemplate(t, "settings_list_page.html.tmpl")
	p421InOrder(t, "the Settings list page", page,
		`<meta name="robots" content="noindex">`,
		`<title>{{.PageTitle}}</title>`,
		`href="/static/css/updates.css?v={{.AssetVersion}}"`,
		`href="/static/css/people-list-page.css?v={{.AssetVersion}}"`,
		`<div class="top-chrome">`, `{{template "app_topbar" .}}`,
		`<div id="notice-live" class="visually-hidden" role="status" aria-live="polite"></div>`,
		`<main id="settings-list" class="people-page settings-list" data-kind="{{.Kind}}">`,
		`<div class="people-page__head settings-list__head">`,
		`<a id="settings-list-back" class="btn people-page__back" href="/settings" aria-label="Back" data-history-back><span class="app-icon app-icon--arrow-left" aria-hidden="true"></span></a>`,
		`<h1 id="settings-list-title" class="settings-list__title">{{.Words.Title}}</h1>`,
		`<p class="inline-error" id="settings-list-error" role="alert" hidden></p>`,
		`<div class="people-page__card">`,
		`<div id="settings-list-loading" class="people-page__loading" aria-hidden="true">`,
		`<ul id="settings-list-rows" class="people-page__list{{if eq .Kind "muted-reports"}} muted-list{{end}}" hidden></ul>`,
		`<div id="settings-list-empty" hidden>`,
		`<h2 id="settings-list-empty-title" tabindex="-1">{{.Words.EmptyTitle}}</h2>`,
		`<p>{{.Words.EmptyLine}}</p>`,
		`<div id="settings-list-load-error" hidden>`,
		`<h2>{{.Words.ErrorTitle}}</h2>`,
		`<p>Check your connection and try again.</p>`,
		`<button type="button" class="btn" id="settings-list-retry">Try again</button>`,
		`</main>`,
		`{{template "app_bottombar" .}}`,
		`<script src="/static/js/app-bar.js?v={{.AssetVersion}}" defer></script>`,
		`<script src="/static/js/settings-list-page.js?v={{.AssetVersion}}" defer></script>`,
	)
	if got := strings.Count(page, `class="skeleton-row"`); got != 4 {
		t.Errorf("the loading state holds %d skeleton rows, want 4", got)
	}
	// The rows are filled by the script, so the list region holds no link and
	// nothing here can name a person.
	list := page[strings.Index(page, `id="settings-list-rows"`):strings.Index(page, `id="settings-list-empty"`)]
	if strings.Contains(list, "<a ") || strings.Contains(list, "href=") {
		t.Errorf("the list region holds a link: %s", list)
	}
	// A page, not a window: no dialog, no X, no aria-haspopup, no list window.
	for _, gone := range []string{`role="dialog"`, "app-window", `aria-label="Close"`, "aria-haspopup", "people_list_window", "people-list.js", "<dialog"} {
		if strings.Contains(page, gone) {
			t.Errorf("settings_list_page.html.tmpl holds %q: it is a page", gone)
		}
	}
}

// TestSettingsListPageWords pins the words each kind writes: the title is the
// row's label, and the empty and error words are the ones the windows had.
func TestSettingsListPageWords(t *testing.T) {
	raw, err := os.ReadFile("../internal/api/handlers/settings_list_page.go")
	if err != nil {
		t.Fatalf("reading settings_list_page.go: %v", err)
	}
	handler := string(raw)
	for _, want := range []string{
		`SettingsListMutedReports = "muted-reports"`,
		`SettingsListMutedPeople  = "muted-people"`,
		`SettingsListBlocked      = "blocked"`,
		`Title:      "Muted reports",`, `EmptyTitle: "No muted reports",`,
		`EmptyLine:  "Reports you mute show here, with a way to turn them back on.",`,
		`ErrorTitle: "Couldn't load muted reports",`,
		`Title:      "Muted people",`, `EmptyTitle: "No muted people",`,
		`EmptyLine:  "People you mute show here, with a way to unmute them.",`,
		`Title:      "Blocked people",`, `EmptyTitle: "No blocked people",`,
		`EmptyLine:  "People you block show here, with a way to unblock them.",`,
		`ErrorTitle: "Couldn't load this list",`,
		`navFor(NavSettings, navTitle(words.Title), navBack("/settings"))`,
	} {
		if !strings.Contains(handler, want) {
			t.Errorf("settings_list_page.go lacks %q", want)
		}
	}
}

// TestSettingsListPageScript pins settings-list-page.js: the three list
// addresses, the two undo addresses and the report unmute address, every word
// and message the windows had, and no markup sink.
func TestSettingsListPageScript(t *testing.T) {
	raw := p421ReadStatic(t, "js/settings-list-page.js")
	js := stripJSComments(raw)
	for _, want := range []string{
		"'/api/me/muted-reports'", "'/api/me/muted-people'", "'/api/me/blocked'",
		"'/unblock'", "'/unmute'", "'/api/reports/'", "encodeURIComponent",
		"'Unblock'", "'Unmute'", "' is unblocked.'", "' is unmuted.'",
		"'Couldn\\'t unblock. Try again.'", "'Couldn\\'t unmute. Try again.'",
		"'That person is no longer listed under that name. The list is up to date now.'",
		"'You\\'re offline, so this wasn\\'t saved. Try again when you have a signal.'",
		"'This report is no longer available'", "'Updates are on again for that report.'",
		"'Couldn\\'t turn updates back on. Try again.'", "'Unmute this report'",
		"'Pinalert-Changed'", "/^[1-9][0-9]{0,17}$/",
		"textContent", "createElement", "window.PinalertSettingsListPage = ",
	} {
		if !strings.Contains(js, want) {
			t.Errorf("settings-list-page.js lacks %q", want)
		}
	}
	for _, banned := range []string{
		"innerHTML", "outerHTML", "insertAdjacentHTML", "document.write", "DOMParser", "eval(", "new Function",
		"localStorage", "sessionStorage", "geolocation", "location.assign", "location.href",
	} {
		if strings.Contains(js, banned) {
			t.Errorf("settings-list-page.js uses %q", banned)
		}
	}
	for _, dash := range []rune{0x2013, 0x2014} {
		if strings.ContainsRune(raw, dash) {
			t.Errorf("settings-list-page.js holds the dash character U+%04X", dash)
		}
	}
}

// TestSettingsListPageStyles pins the few rules the page adds to the shared
// stylesheet: the head is the laptop's (the phone top bar carries the Back and
// the title), a plain people row has the link's spacing and no hover fill, and
// the empty and error states sit in the same box as on the Followers page.
func TestSettingsListPageStyles(t *testing.T) {
	css := stripCSSComments(p421ReadStatic(t, "css/people-list-page.css"))
	for _, want := range []string{
		".settings-list__head {\n  display: none;\n}",
		".settings-list__head {\n    display: flex;\n  }",
		".people-page__plain {",
		".settings-list .people-page__row:hover {\n    background: transparent;\n  }",
		".settings-list .muted-row:not([hidden]) {",
		".people-page #settings-list-empty .empty-state,\n  .people-page #settings-list-load-error .error-state {",
		".people-page #settings-list-empty .empty-state h2 {",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("people-list-page.css lacks %q", want)
		}
	}
}

// TestSettingsPeopleScriptKeepsCountsFresh pins what is left of
// settings-people.js: the rows are links, so it opens nothing and adds no
// click handler; it loads Settings again when the browser brings it back from
// its back-forward cache, so the counts are the server's.
func TestSettingsPeopleScriptKeepsCountsFresh(t *testing.T) {
	js := stripJSComments(p421ReadStatic(t, "js/settings-people.js"))
	for _, want := range []string{"window.addEventListener('pageshow', onShow)", "evt.persisted === true", "window.location.reload()"} {
		if !strings.Contains(js, want) {
			t.Errorf("settings-people.js lacks %q", want)
		}
	}
	for _, gone := range []string{"addEventListener('click'", "PinalertPeopleList", "openList", "refreshCounts", "fetch(", "innerHTML"} {
		if strings.Contains(js, gone) {
			t.Errorf("settings-people.js still holds %q", gone)
		}
	}
	page := p421ReadTemplate(t, "settings.html.tmpl")
	if !strings.Contains(page, `<script src="/static/js/settings-people.js?v={{.AssetVersion}}" defer></script>`) {
		t.Errorf("settings.html.tmpl no longer loads settings-people.js")
	}
}
