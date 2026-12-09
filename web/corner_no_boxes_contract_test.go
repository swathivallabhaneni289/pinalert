package web

import "testing"

// TestLaptopCornerHasNoBoxes pins the owner's word of 2026-12-09 ("remove
// these boxes", with a picture of the bell, the light and dark button and the
// gear, each in a bordered square): in the laptop bar the three draw no border
// and no background, at rest, on hover and when pressed. They keep the 44 by
// 44 target and the 8px corner that shapes the focus ring. The three real
// controls are buttons, whose own border and background the browser draws
// unless a rule says otherwise, so their rules must say border 0 and
// background none. The Demo's gear is a link and draws neither by itself, so
// its rule must only not add them. The phone rules are not read here: the
// phone is unchanged.
func TestLaptopCornerHasNoBoxes(t *testing.T) {
	for _, c := range []struct {
		file, media, head string
		button            bool
	}{
		{"static/css/app-bar.css", "", ".app-topbar__bell", true},
		{"static/css/app-bar.css", "", ".app-topbar .theme-toggle", true},
		{"static/css/app-bar.css", "", ".app-topbar .account-trigger", true},
		{"static/css/demo.css", "@media (min-width: 900px)", ".app-topbar__gear", false},
	} {
		d := p31mRule(t, c.file, c.media, c.head).Decls
		border, hasBorder := d["border"]
		bg, hasBg := d["background"]
		if c.button {
			if border != "0" {
				t.Errorf("%s %s: border = %q, want 0", c.file, c.head, border)
			}
			if bg != "none" {
				t.Errorf("%s %s: background = %q, want none", c.file, c.head, bg)
			}
		} else {
			if hasBorder && border != "0" {
				t.Errorf("%s %s: border = %q, want none drawn", c.file, c.head, border)
			}
			if hasBg && bg != "none" {
				t.Errorf("%s %s: background = %q, want none drawn", c.file, c.head, bg)
			}
		}
		for _, prop := range []string{"border-color", "border-width", "background-color"} {
			if v, ok := d[prop]; ok {
				t.Errorf("%s %s: %s = %q brings a box back", c.file, c.head, prop, v)
			}
		}
		if shadow, ok := d["box-shadow"]; ok && shadow != "none" {
			t.Errorf("%s %s: box-shadow = %q, want none", c.file, c.head, shadow)
		}
		if d["border-radius"] != "8px" {
			t.Errorf("%s %s: border-radius = %q, want 8px for the focus ring", c.file, c.head, d["border-radius"])
		}
	}
	// auth.css gives the light and dark button a fill on hover and when
	// pressed; in the bar both are taken away.
	for _, head := range []string{".app-topbar .theme-toggle:hover", ".app-topbar .theme-toggle:active"} {
		if bg := p31mRule(t, "static/css/app-bar.css", "", head).Decls["background"]; bg != "none" {
			t.Errorf("app-bar.css %s: background = %q, want none", head, bg)
		}
	}
}
