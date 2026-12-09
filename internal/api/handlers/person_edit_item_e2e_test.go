// person_edit_item_e2e_test.go proves, over the real router and a real Postgres,
// quick 261209-m8f (owner: "yes", Edit profile moves into More on your own
// page): your own profile draws More beside the counts with Edit profile as its
// one item, and no Edit profile button or action row; another person's page
// draws no Edit profile item and keeps Mute, Block and Cancel. Every package
// level identifier added here carries the m8f prefix.
package handlers_test

import (
	"net/http"
	"regexp"
	"strings"
	"testing"
)

// m8fMenuSource returns the source of the element with id person-more-menu, from
// its opening tag to its closing div. The menu holds buttons only, so the first
// closing div after it is its own.
func m8fMenuSource(t *testing.T, body string) string {
	t.Helper()
	start := strings.Index(body, `id="person-more-menu"`)
	if start < 0 {
		t.Fatalf("the page draws no #person-more-menu")
	}
	end := strings.Index(body[start:], "</div>")
	if end < 0 {
		t.Fatalf("the #person-more-menu is not closed")
	}
	return body[start : start+end]
}

// m8fItems returns the ids of the role="menuitem" buttons of a menu, in order.
func m8fItems(menu string) []string {
	re := regexp.MustCompile(`<button[^>]*id="([^"]+)"[^>]*role="menuitem"[^>]*>`)
	var ids []string
	for _, m := range re.FindAllStringSubmatch(menu, -1) {
		ids = append(ids, m[1])
	}
	return ids
}

func TestM8fEditProfileInMore(t *testing.T) {
	srv, mailer, pool := p907Server(t)
	owner, _ := p907Reporter(t, srv, mailer, pool, "m8f-owner@example.com", "m8f_owner")
	viewer, _ := p907Person(t, srv, mailer, pool, "m8f-viewer@example.com", "m8f_viewer", false)

	// GET /me follows its redirect to /u/<username>.
	status, own, _ := p907Do(t, owner, http.MethodGet, srv.URL+"/me", "")
	if status != http.StatusOK {
		t.Fatalf("GET /me: status = %d, want 200, body %s", status, own)
	}
	if !strings.Contains(own, `data-self="true"`) {
		t.Fatalf("GET /me did not land on your own page")
	}
	if !p908Shown(own, "person-more") {
		t.Errorf("More is not shown on your own page")
	}
	more, _ := p908Tag(own, "person-more")
	for _, want := range []string{`aria-haspopup="menu"`, `aria-controls="person-more-menu"`} {
		if !strings.Contains(more, want) {
			t.Errorf("More lacks %s, tag %s", want, more)
		}
	}
	// More sits after the counts and before the tag line.
	moreAt := strings.Index(own, `id="person-more"`)
	followingAt := strings.Index(own, `id="person-following-button"`)
	tagLineAt := strings.Index(own, `id="person-tag-line"`)
	if !(followingAt >= 0 && followingAt < moreAt && moreAt < tagLineAt) {
		t.Errorf("More is not between the Following count and the tag line (%d, %d, %d)", followingAt, moreAt, tagLineAt)
	}

	// The menu holds Edit profile, then Cancel (hidden until the phone sheet).
	menu := m8fMenuSource(t, own)
	items := m8fItems(menu)
	if len(items) != 2 || items[0] != "person-edit-item" || items[1] != "person-more-cancel" {
		t.Errorf("the own page menu items = %v, want [person-edit-item person-more-cancel]", items)
	}
	if strings.Count(menu, `role="menuitem"`) != 2 {
		t.Errorf("the own page menu holds %d menuitems, want exactly 2", strings.Count(menu, `role="menuitem"`))
	}
	if !strings.Contains(menu, `role="menuitem">Edit profile</button>`) {
		t.Errorf("the Edit profile item does not read Edit profile")
	}
	if p908Shown(menu, "person-more-cancel") {
		t.Errorf("Cancel must be hidden on the page")
	}
	// Nothing of the other items, no action row, no old button.
	for _, banned := range []string{
		`id="person-mute-item"`, `id="person-remove-follower"`, `id="person-block"`,
		`id="person-follow"`, `id="person-unfollow"`, `id="person-bell"`,
		`id="person-actions"`, `id="person-edit"`,
	} {
		if strings.Contains(own, banned) {
			t.Errorf("your own page draws %s", banned)
		}
	}
	for _, want := range []string{`id="person-edit-panel"`, `id="person-edit-done"`} {
		if !strings.Contains(own, want) {
			t.Errorf("your own page lacks %s", want)
		}
	}

	// Another person's page: no Edit profile, the usual menu.
	status, other, _ := p907Do(t, viewer, http.MethodGet, srv.URL+"/u/m8f_owner", "")
	if status != http.StatusOK {
		t.Fatalf("GET /u/m8f_owner: status = %d, want 200, body %s", status, other)
	}
	if strings.Contains(other, `id="person-edit-item"`) || strings.Contains(other, "Edit profile") {
		t.Errorf("another person's page draws Edit profile")
	}
	otherItems := m8fItems(m8fMenuSource(t, other))
	want := []string{"person-mute-item", "person-remove-follower", "person-block", "person-more-cancel"}
	if strings.Join(otherItems, ",") != strings.Join(want, ",") {
		t.Errorf("another person's menu items = %v, want %v", otherItems, want)
	}
}
