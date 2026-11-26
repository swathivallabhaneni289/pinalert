package service

// moderation_names_test.go pins quick 261126-w3y (owner 2026-11-26, "yeah do
// both"): the one name rule of the moderator screen and the reader of the
// flaggers column. No database; the store side runs in
// internal/api/handlers/moderator_names_e2e_test.go.

import (
	"reflect"
	"testing"
)

func w3yStr(s string) *string { return &s }

// TestW3yModeratorShownName: a deleted account reads Deleted account whatever
// else it has, a username that passed the screen reads as itself, and no
// username (a pending screen, a name only account, a legacy one) reads New
// member.
func TestW3yModeratorShownName(t *testing.T) {
	cases := []struct {
		name     string
		username *string
		deleted  bool
		want     string
	}{
		{"deleted", nil, true, CommentAuthorDeletedAccount},
		{"deleted wins over a username", w3yStr("asha_r"), true, CommentAuthorDeletedAccount},
		{"clear username", w3yStr("asha_r"), false, "asha_r"},
		{"no username", nil, false, CommentAuthorNewMember},
		{"empty username", w3yStr(""), false, CommentAuthorNewMember},
	}
	for _, c := range cases {
		if got := moderatorShownName(c.username, c.deleted); got != c.want {
			t.Errorf("%s: moderatorShownName = %q, want %q", c.name, got, c.want)
		}
	}
	if CommentAuthorDeletedAccount != "Deleted account" || CommentAuthorNewMember != "New member" {
		t.Errorf("the placeholder words moved: %q, %q", CommentAuthorDeletedAccount, CommentAuthorNewMember)
	}
}

// TestW3yDecodeFlaggerNames: the order is kept, an empty column or '[]' gives
// an empty slice that is never nil, and bad JSON is an error.
func TestW3yDecodeFlaggerNames(t *testing.T) {
	got, err := decodeFlaggerNames([]byte(`[{"username":"ravi_k","deleted":false},{"username":null,"deleted":false},{"username":null,"deleted":true},{"username":"asha_r","deleted":false}]`))
	if err != nil {
		t.Fatalf("decoding: %v", err)
	}
	want := []string{"ravi_k", CommentAuthorNewMember, CommentAuthorDeletedAccount, "asha_r"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("decoded %q, want %q", got, want)
	}
	for _, raw := range [][]byte{nil, {}, []byte(`[]`)} {
		got, err := decodeFlaggerNames(raw)
		if err != nil {
			t.Fatalf("decoding %q: %v", raw, err)
		}
		if got == nil || len(got) != 0 {
			t.Errorf("decoding %q gave %#v, want an empty non nil slice", raw, got)
		}
	}
	if _, err := decodeFlaggerNames([]byte(`{not json`)); err == nil {
		t.Error("bad JSON decoded without an error")
	}
}
