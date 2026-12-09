package web

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// demoTourTemplates are the seven Demo templates that load the guided tour's
// script (quick 261209-2jt plan 03, 2026-12-09). Every other template, the real
// pages included, must not.
var demoTourTemplates = []string{
	"demo.html.tmpl", "demo_alerts.html.tmpl", "demo_person.html.tmpl", "demo_settings.html.tmpl",
	"demo_activity.html.tmpl", "demo_people_list.html.tmpl", "demo_settings_list.html.tmpl",
}

// TestDemoTourScriptLoadsOnlyOnDemoPages pins that the tour script is named by
// exactly the seven Demo templates, each once, right after demo.js (which it
// needs first), and by no other template, so no real page loads it. On every
// Demo template but the Official alerts one it is the last script; there
// official-alerts.js stays after it.
func TestDemoTourScriptLoadsOnlyOnDemoPages(t *testing.T) {
	entries, err := fs.ReadDir(TemplatesFS, "templates")
	if err != nil {
		t.Fatalf("read templates: %v", err)
	}
	isDemoTemplate := map[string]bool{}
	for _, name := range demoTourTemplates {
		isDemoTemplate[name] = true
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".tmpl") {
			continue
		}
		text := p13ReadTemplate(t, e.Name())
		named := strings.Contains(text, "demo-tour.js")
		if named && !isDemoTemplate[e.Name()] {
			t.Errorf("%s names demo-tour.js, but only the seven Demo templates may load the tour script", e.Name())
		}
	}
	for _, name := range demoTourTemplates {
		text := p13ReadTemplate(t, name)
		if n := strings.Count(text, "demo-tour.js"); n != 1 {
			t.Errorf("%s names demo-tour.js %d times, want exactly once (its script tag)", name, n)
		}
		scripts := dm13Scripts(text)
		at := dm13Index(scripts, "demo-tour.js")
		demo := dm13Index(scripts, "demo.js")
		if at == -1 || demo == -1 || at != demo+1 {
			t.Errorf("%s loads %v, want demo-tour.js immediately after demo.js", name, scripts)
			continue
		}
		last := len(scripts) - 1
		if name == "demo_alerts.html.tmpl" {
			if scripts[last] != "official-alerts.js" || at != last-1 {
				t.Errorf("%s loads %v, want demo-tour.js then official-alerts.js last", name, scripts)
			}
			continue
		}
		if at != last {
			t.Errorf("%s loads %v, want demo-tour.js as the last script", name, scripts)
		}
		if !strings.Contains(text, `<script src="/static/js/demo-tour.js?v={{.AssetVersion}}" defer></script>`) {
			t.Errorf("%s does not load demo-tour.js with the asset version and defer, like the other scripts", name)
		}
	}
}

// TestDemoTourReadsAHandOverOnlyFromItsClosedList pins the hand over rule in
// the script: the arrived tour word is compared only with the closed list of the
// six constant words (amended 2026-12-09: end added, the tour ends back on
// the map), the page path only with the constant paths, and the word
// is never written anywhere (the words written into a link come from the beat
// list's own constants).
func TestDemoTourReadsAHandOverOnlyFromItsClosedList(t *testing.T) {
	code := dm13Code(p13ReadStatic(t, "static/js/demo-tour.js"))
	p13MustContain(t, "demo-tour.js", code,
		"var HANDOVER_KEYS = ['start', 'alerts', 'profile', 'settings', 'activity', 'end'];",
		"var HANDOVER_PATHS = ['/demo', '/demo/alerts', '/demo/profile', '/demo/settings', '/demo/activity', '/demo'];",
		"HANDOVER_KEYS.indexOf(word)")
	// The arrived word is read once, and only into the comparison.
	if n := strings.Count(code, "arrivedParam('tour')"); n != 1 {
		t.Errorf("demo-tour.js reads the arrived tour word %d times, want exactly once", n)
	}
	// What a link is given is a beat constant, never the arrived word or the
	// address: withHandOver takes the key of the beat.
	p13MustContain(t, "demo-tour.js", code, "withHandOver(link, beat.handover)", "'tour=' + key")
	p13MustNotContain(t, "demo-tour.js", code, "'tour=' + word", "'tour=' + arrived", "location.search", "location.href",
		"location.hash", "document.URL", "document.referrer")
	// Every go beat names one of the six words.
	re := regexp.MustCompile(`handover: '([a-z]+)'`)
	found := re.FindAllStringSubmatch(code, -1)
	if len(found) < 5 {
		t.Fatalf("demo-tour.js has %d go beats with a hand over word, want at least 5", len(found))
	}
	allowed := map[string]bool{"start": true, "alerts": true, "profile": true, "settings": true, "activity": true, "end": true}
	for _, m := range found {
		if !allowed[m[1]] {
			t.Errorf("a go beat names the hand over word %q, outside the closed list", m[1])
		}
	}
	// Only a link of the Demo is rewritten.
	p13MustContain(t, "demo-tour.js", code, `var DEMO_HREF_RE = /^\/demo(?:[/?#]|$)/;`)
}
