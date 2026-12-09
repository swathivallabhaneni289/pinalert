package web

import (
	"strings"
	"testing"
)

// TestTopbarMenuMatchesHeaderMenu (owner, quick 261209-kdj, 2026-12-09: "wait we
// have 2 profiles in our project?", then "i think the log out should be
// there"): the laptop top bar draws its own menu, topbar_account_menu, which
// opens from the gear and has no My profile. The root header of the Low data
// view and the moderator screen keeps account_header_menu. The menu markup was
// written once so the two callers could not drift (code review part 3 WR-05);
// this test keeps that promise for what they share: the button's tag, and
// everything from the server drawn extra item to the end of the Log out box.
func TestTopbarMenuMatchesHeaderMenu(t *testing.T) {
	whole := p421ReadTemplate(t, "account_header.html.tmpl")
	block := func(name string) string {
		t.Helper()
		_, rest, ok := strings.Cut(whole, `{{define "`+name+`"}}`)
		body, _, closed := strings.Cut(rest, "\n{{end}}\n")
		if !ok || !closed {
			t.Fatalf("account_header.html.tmpl has no whole %s block", name)
		}
		return body
	}
	header, top := block("account_header_menu"), block("topbar_account_menu")

	// The button: the same tag, only its glyph differs.
	button := func(name, body string) (string, string) {
		t.Helper()
		start := strings.Index(body, "<button")
		end := strings.Index(body, "</button>")
		if start == -1 || end < start {
			t.Fatalf("%s has no button", name)
		}
		tag, glyph, _ := strings.Cut(body[start:end], ">")
		return tag, strings.TrimSpace(glyph)
	}
	headerTag, headerGlyph := button("account_header_menu", header)
	topTag, topGlyph := button("topbar_account_menu", top)
	if headerTag != topTag {
		t.Errorf("the two menu buttons differ:\n%s\n%s", headerTag, topTag)
	}
	if headerGlyph != `<span class="auth-icon auth-icon--user" aria-hidden="true"></span>` {
		t.Errorf("the root header's button lost its person glyph: %s", headerGlyph)
	}
	if topGlyph != `<span class="app-icon app-icon--settings" aria-hidden="true"></span>` {
		t.Errorf("the top bar's button does not show the gear the bar's other buttons use: %s", topGlyph)
	}

	// From the extra item on, the two menus are the same markup: the extra
	// item, Settings, Log out and the Log out box.
	shared := func(name, body string) string {
		t.Helper()
		i := strings.Index(body, "    {{with .Chrome.MenuExtra}}")
		if i == -1 {
			t.Fatalf("%s has no extra item block", name)
		}
		return body[i:]
	}
	if a, b := shared("account_header_menu", header), shared("topbar_account_menu", top); a != b {
		t.Errorf("the items after My profile or the Log out box differ between the two menus:\n--- account_header_menu\n%s\n--- topbar_account_menu\n%s", a, b)
	}
	if !strings.Contains(shared("topbar_account_menu", top), `<dialog id="logout-confirm" class="logout-confirm"`) {
		t.Errorf("the top bar menu lost the Log out box")
	}
}
