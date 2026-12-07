// people_search_test.go pins SearchPublicPeople (quick 261130-w8x, owner
// 2026-11-30: "let people also use that search bar on the mainpage to find
// users also"). The search shows only the people whose profile /u/{username}
// would open for the viewer, in a fixed order, at most row_limit of them, and
// the text is matched as plain characters.
package store_test

import (
	"context"
	"reflect"
	"slices"
	"sort"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	sqlcgen "pinalert/internal/store/sqlc"
	"pinalert/internal/testutil"
)

func searchNames(t *testing.T, q *sqlcgen.Queries, viewer int64, term string, limit int32) []string {
	t.Helper()
	rows, err := q.SearchPublicPeople(context.Background(), sqlcgen.SearchPublicPeopleParams{
		ViewerID: viewer, Term: term, RowLimit: limit,
		// Amended 2026-12-01 (owner, quick 261201-jle): s-ravi-p is a listed
		// moderator, the one account that is never found.
		ModeratorEmails: []string{"s-ravi-p@example.com"},
	})
	if err != nil {
		t.Fatalf("SearchPublicPeople(%q): %v", term, err)
	}
	out := []string{}
	for _, r := range rows {
		if r.Username == nil {
			t.Fatalf("SearchPublicPeople(%q) returned a row with no username", term)
		}
		out = append(out, *r.Username)
	}
	return out
}

func nameAccount(t *testing.T, pool *pgxpool.Pool, id int64, name string) {
	t.Helper()
	testutil.MustExec(t, pool, `UPDATE accounts SET display_name = $2 WHERE id = $1`, id, name)
}

func TestSearchPublicPeople(t *testing.T) {
	pool := testutil.NewTestDB(t)
	q := sqlcgen.New(pool)
	viewer := testutil.SeedPerson(t, pool, "s-viewer@example.com", "viewer_x", false)

	t.Run("visibility", func(t *testing.T) {
		found := testutil.SeedPerson(t, pool, "s-ravi-k@example.com", "ravi_k", true)
		nameAccount(t, pool, found, "Ravi Kumar")
		// Amended 2026-12-01 (owner, quick 261201-jle): ravi_p was a private
		// profile; every profile is public now, so it is a listed moderator
		// (searchNames passes its email), which is never found.
		testutil.SeedPerson(t, pool, "s-ravi-p@example.com", "ravi_p", false)
		deleted := testutil.SeedPerson(t, pool, "s-ravi-d@example.com", "ravi_d", true)
		markDeleted(t, pool, deleted)
		pending := testutil.SeedPerson(t, pool, "s-ravi-q@example.com", "ravi_q", true)
		testutil.SeedUsername(t, pool, pending, "ravi_q", "pending")
		blocker := testutil.SeedPerson(t, pool, "s-ravi-b@example.com", "ravi_b", true)
		testutil.SeedBlock(t, pool, blocker, viewer)
		blocked := testutil.SeedPerson(t, pool, "s-ravi-v@example.com", "ravi_v", true)
		testutil.SeedBlock(t, pool, viewer, blocked)

		// Amended 2026-12-07 (owner: "i should be able to see it but it should
		// show its blocked"): the person the viewer blocked (ravi_v) is found;
		// the person who blocked the viewer (ravi_b) is not.
		if got := searchNames(t, q, viewer, "ravi", 5); !reflect.DeepEqual(got, []string{"ravi_k", "ravi_v"}) {
			t.Errorf("search ravi = %v, want ravi_k and ravi_v", got)
		}
		// The blocks hide only between the two people: a third person finds both.
		other := testutil.SeedPerson(t, pool, "s-other@example.com", "other_o", false)
		got := searchNames(t, q, other, "ravi", 5)
		sort.Strings(got)
		if !reflect.DeepEqual(got, []string{"ravi_b", "ravi_k", "ravi_v"}) {
			t.Errorf("search ravi by a third person = %v, want ravi_b, ravi_k, ravi_v", got)
		}
	})

	t.Run("order", func(t *testing.T) {
		for _, p := range []struct{ email, username, name string }{
			{"s-devi-r@example.com", "devi_r", "Devi Kiran"},
			{"s-kiran-m@example.com", "kiran_m", "Someone"},
			{"s-anu-k@example.com", "anu_k", "Kiran Anu"},
			{"s-kiran@example.com", "kiran", "Other"},
		} {
			id := testutil.SeedPerson(t, pool, p.email, p.username, true)
			nameAccount(t, pool, id, p.name)
		}
		want := []string{"kiran", "kiran_m", "anu_k", "devi_r"}
		if got := searchNames(t, q, viewer, "kiran", 5); !reflect.DeepEqual(got, want) {
			t.Errorf("search kiran = %v, want %v", got, want)
		}
	})

	t.Run("name words", func(t *testing.T) {
		if got := searchNames(t, q, viewer, "kir", 5); !slices.Contains(got, "devi_r") {
			t.Errorf("search kir = %v, want devi_r (a word of the name starts with kir)", got)
		}
		got := searchNames(t, q, viewer, "ira", 5)
		if slices.Contains(got, "devi_r") || slices.Contains(got, "anu_k") {
			t.Errorf("search ira = %v, a name word must start with the text", got)
		}
	})

	t.Run("cap", func(t *testing.T) {
		for _, u := range []string{"cap_g", "cap_c", "cap_a", "cap_f", "cap_e", "cap_b", "cap_d"} {
			testutil.SeedPerson(t, pool, "s-"+u+"@example.com", u, true)
		}
		want := []string{"cap_a", "cap_b", "cap_c", "cap_d", "cap_e"}
		if got := searchNames(t, q, viewer, "cap", 5); !reflect.DeepEqual(got, want) {
			t.Errorf("search cap = %v, want %v", got, want)
		}
	})

	t.Run("plain characters", func(t *testing.T) {
		testutil.SeedPerson(t, pool, "s-ab-x@example.com", "ab_x", true)
		testutil.SeedPerson(t, pool, "s-abc@example.com", "abc", true)
		if got := searchNames(t, q, viewer, "ab_", 5); !reflect.DeepEqual(got, []string{"ab_x"}) {
			t.Errorf("search ab_ = %v, want only ab_x (_ is a plain character)", got)
		}
		if got := searchNames(t, q, viewer, "a%", 5); len(got) != 0 {
			t.Errorf("search a%% = %v, want nothing (%% is a plain character)", got)
		}
	})

	t.Run("columns", func(t *testing.T) {
		var fields []string
		rt := reflect.TypeOf(sqlcgen.SearchPublicPeopleRow{})
		for i := 0; i < rt.NumField(); i++ {
			fields = append(fields, rt.Field(i).Name)
		}
		if want := []string{"ID", "Username", "DisplayName"}; !reflect.DeepEqual(fields, want) {
			t.Errorf("SearchPublicPeopleRow fields = %v, want %v (no email, home area or counts)", fields, want)
		}
	})
}
