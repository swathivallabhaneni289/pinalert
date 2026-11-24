package web

// f3c_phone_bar_contract_test.go pins quick 261124-f3c part 2 (owner
// 2026-11-24: "do the second one also, the fixes that you've mentioned at the
// top bar on the moderator screen"): under 900px the two pages with no app bar,
// the Moderator screen and the Low data view, get a solid top bar like the
// phone title bar of Settings, Alerts and a profile, with the person button in
// it, and the laptop is untouched. Helpers carry the prefix f3c.

import (
	"strings"
	"testing"
)

const f3cPhoneMedia = "(max-width: 899.98px)"

func TestF3cPhoneBarOnPagesWithNoAppBar(t *testing.T) {
	chrome := p16ParseCSS("static/css/chrome.css", p16ReadStatic(t, "static/css/chrome.css"))
	phone := p16ParseCSS("static/css/phone.css", p16ReadStatic(t, "static/css/phone.css"))
	appBar := p16ParseCSS("static/css/app-bar.css", p16ReadStatic(t, "static/css/app-bar.css"))

	bar := p16Rule(t, chrome, f3cPhoneMedia, "body > .top-chrome:has(> .app-header)")
	for prop, want := range map[string]string{
		"box-sizing": "border-box",
		// The same height and background tokens as the phone title bar.
		"height":     "var(--app-topbar-height)",
		"background": "var(--color-bg)",
	} {
		if got := bar.Decls[prop]; got != want {
			t.Errorf("the phone bar %s = %q, want %q", prop, got, want)
		}
	}
	if base := p16Rule(t, appBar, "", ".app-topbar"); base.Decls["min-height"] != "var(--app-topbar-height)" || base.Decls["background"] != "var(--color-bg)" {
		t.Errorf("the title bar no longer uses the tokens this bar copies: %v", base.Decls)
	}
	// The phone title bar has no hairline, so this bar draws none either.
	if title := p16Rule(t, phone, f3cPhoneMedia, ".top-chrome > .app-topbar"); title.Decls["border-bottom"] != "0" {
		t.Errorf("the phone title bar border-bottom = %q; this bar copies its none", title.Decls["border-bottom"])
	} else if _, has := bar.Decls["border-bottom"]; has {
		t.Error("the phone bar draws a hairline the phone title bar does not have")
	}

	// The person button sits in the bar, 8px in, centred in the 60px bar, the
	// slot the phone title bar gives its last control (8px padding).
	header := p16Rule(t, chrome, f3cPhoneMedia, "body > .top-chrome > .app-header")
	if header.Decls["top"] != "var(--space-sm)" || header.Decls["right"] != "var(--space-sm)" {
		t.Errorf("the person button on the phone bar = top %q right %q, want var(--space-sm) both", header.Decls["top"], header.Decls["right"])
	}
	if pos, has := header.Decls["position"]; has {
		t.Errorf("the phone rule sets position %q; the button keeps hanging off .top-chrome", pos)
	}
	if title := p16Rule(t, phone, f3cPhoneMedia, ".top-chrome > .app-topbar"); !strings.HasPrefix(title.Decls["padding"], "var(--space-sm) var(--space-sm) var(--space-sm)") {
		t.Errorf("the phone title bar padding %q no longer puts its last control 8px in", title.Decls["padding"])
	}

	// A focused control scrolls clear of the bar. Amended 2026-11-25 (quick
	// 261124-f3c review): WebKit honours this for buttons; a text field focused
	// while it sits under the bar can stop about 4px short.
	pad := p16Rule(t, chrome, f3cPhoneMedia, "html:has(body > .top-chrome > .app-header)")
	if pad.Decls["scroll-padding-top"] != "calc(var(--app-topbar-height) + var(--space-sm))" {
		t.Errorf("scroll-padding-top = %q", pad.Decls["scroll-padding-top"])
	}

	// Amended 2026-11-25 (quick 261124-f3c review): with the person button in
	// the bar, the Low data row's Reload goes back to the right edge.
	if row := p31mRule(t, "static/css/low.css", "@media "+f3cPhoneMedia, ".low-topbar:not([hidden])"); row.Decls["padding-right"] != "var(--space-md)" {
		t.Errorf("the Low data row's phone padding-right = %q, want var(--space-md)", row.Decls["padding-right"])
	}

	// The laptop is untouched: every rule of the bar lives under 900px only,
	// and the shared base rule of the person button is unchanged.
	for _, r := range p16AllCSS(t) {
		if strings.Contains(r.Head, ".top-chrome:has(> .app-header)") || strings.Contains(r.Head, "body > .top-chrome > .app-header") {
			if r.Media != "@media "+f3cPhoneMedia {
				t.Errorf("%s: rule %q is outside the phone media (%q)", r.File, r.Head, r.Media)
			}
		}
	}
	auth := p16ParseCSS("static/css/auth.css", p16ReadStatic(t, "static/css/auth.css"))
	base := p16Rule(t, auth, "", ".app-header")
	if base.Decls["top"] != "calc(100% + var(--space-md))" || base.Decls["right"] != "var(--space-md)" || base.Decls["position"] != "absolute" {
		t.Errorf("the laptop person button moved: %v", base.Decls)
	}

	// The head matches only the two pages with no app bar: they draw the
	// account header straight in .top-chrome and load chrome.css; every other
	// page wraps it in the app top bar.
	for _, page := range []string{"templates/moderate.html.tmpl", "templates/low.html.tmpl"} {
		raw, err := TemplatesFS.ReadFile(page)
		if err != nil {
			t.Fatalf("reading embedded %s: %v", page, err)
		}
		p16MustContain(t, page, string(raw), "<div class=\"top-chrome\">\n    {{template \"account_header.html.tmpl\" .}}\n  </div>", "/static/css/chrome.css")
	}
}
