package service_test

// people_search_test.go proves PeopleService.Search (quick 261130-w8x, owner
// 2026-11-30: "let people also use that search bar on the mainpage to find
// users also"): the text is normalised and measured in characters, the
// Reliable flag is read, nothing is written, and a match carries only the
// username, the name and the flag. The tests skip without DATABASE_URL.

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"pinalert/internal/service"
	"pinalert/internal/testutil"
)

func TestPeopleSearch(t *testing.T) {
	pool, people := newPeople(t)
	ctx := context.Background()
	now := time.Now().UTC()

	viewer := testutil.SeedPerson(t, pool, "ps-viewer@example.com", "ps_viewer", false)
	kiran := testutil.SeedPerson(t, pool, "ps-kiran@example.com", "kiran", true)
	devi := testutil.SeedPerson(t, pool, "ps-devi@example.com", "devi_r", true)
	testutil.MustExec(t, pool, `UPDATE accounts SET display_name = 'Kiran K' WHERE id = $1`, kiran)
	testutil.MustExec(t, pool, `UPDATE accounts SET display_name = 'Devi Kiran' WHERE id = $1`, devi)
	testutil.SeedPublicReporter(t, pool, "ps-rel@example.com", "rel_rep", "sess-ps-rel", now)

	names := func(t *testing.T, list []service.PersonMatch) []string {
		t.Helper()
		out := []string{}
		for _, m := range list {
			out = append(out, m.Username)
		}
		return out
	}

	t.Run("normalising", func(t *testing.T) {
		plain, err := people.Search(ctx, viewer, "kiran")
		if err != nil {
			t.Fatalf("Search kiran: %v", err)
		}
		odd, err := people.Search(ctx, viewer, "  @KIRAN ")
		if err != nil {
			t.Fatalf("Search @KIRAN: %v", err)
		}
		if !reflect.DeepEqual(plain, odd) {
			t.Errorf("Search %q = %v, want the answer of kiran %v", "  @KIRAN ", odd, plain)
		}
		if got := names(t, plain); !reflect.DeepEqual(got, []string{"kiran", "devi_r"}) {
			t.Errorf("Search kiran = %v, want kiran then devi_r", got)
		}
		spaced, err := people.Search(ctx, viewer, "devi   kiran")
		if err != nil {
			t.Fatalf("Search devi   kiran: %v", err)
		}
		if got := names(t, spaced); !reflect.DeepEqual(got, []string{"devi_r"}) {
			t.Errorf("Search %q = %v, want devi_r (inner spaces collapse)", "devi   kiran", got)
		}
	})

	t.Run("length in characters", func(t *testing.T) {
		for _, raw := range []string{"", "a", "@", " @ a ", strings.Repeat("k", 41)} {
			if _, err := people.Search(ctx, viewer, raw); !errors.Is(err, service.ErrPeopleSearchText) {
				t.Errorf("Search %q: err = %v, want ErrPeopleSearchText", raw, err)
			}
		}
		telugu := strings.Repeat("అ", 40)
		got, err := people.Search(ctx, viewer, telugu)
		if err != nil {
			t.Fatalf("Search of 40 Telugu characters (%d bytes): %v", len(telugu), err)
		}
		if got == nil || len(got) != 0 {
			t.Errorf("Search of 40 Telugu characters = %#v, want a non nil empty list", got)
		}
	})

	t.Run("reliable", func(t *testing.T) {
		got, err := people.Search(ctx, viewer, "rel_rep")
		if err != nil || len(got) != 1 || !got[0].Reliable {
			t.Errorf("Search rel_rep = %v, %v; want one Reliable match", got, err)
		}
		got, err = people.Search(ctx, viewer, "kiran")
		if err != nil || len(got) == 0 || got[0].Username != "kiran" || got[0].Reliable {
			t.Errorf("Search kiran = %v, %v; want kiran first and not Reliable", got, err)
		}
		if got[0].Name != "Kiran K" {
			t.Errorf("Search kiran name = %q, want Kiran K", got[0].Name)
		}
	})

	t.Run("no write", func(t *testing.T) {
		follower := testutil.SeedPerson(t, pool, "ps-follower@example.com", "ps_follower", false)
		testutil.SeedFollow(t, pool, follower, kiran, now.Add(-time.Hour))
		if _, err := people.Search(ctx, viewer, "kiran"); err != nil {
			t.Fatalf("Search kiran: %v", err)
		}
		var active int
		if err := pool.QueryRow(ctx,
			"SELECT count(*) FROM account_follows WHERE followee_id = $1 AND ended_at IS NULL", kiran).Scan(&active); err != nil {
			t.Fatalf("counting follows: %v", err)
		}
		if active != 1 {
			t.Errorf("active follows of kiran after a search = %d, want 1 (Search never ends a follow)", active)
		}
	})

	t.Run("fields", func(t *testing.T) {
		var fields []string
		rt := reflect.TypeOf(service.PersonMatch{})
		for i := 0; i < rt.NumField(); i++ {
			if rt.Field(i).IsExported() {
				fields = append(fields, rt.Field(i).Name)
			}
		}
		if want := []string{"Username", "Name", "Reliable"}; !reflect.DeepEqual(fields, want) {
			t.Errorf("PersonMatch exported fields = %v, want %v", fields, want)
		}
	})
}
