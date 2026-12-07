package service

// updates_new_follower_test.go proves the follower bell row (quick 261207-imq,
// owner 2026-12-07: "yes add it, bell only"): one row when someone starts
// following you, worded "{username} started following you", opening the
// follower's profile, shown only while it is still true, never naming a listed
// moderator and never reaching a phone. The database tests skip without
// DATABASE_URL. Every person here is made up and uses example.com.

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	sqlcgen "pinalert/internal/store/sqlc"
	"pinalert/internal/testutil"
)

// TestNewFollowerLineIsTheLockedWording pins the owner's words.
func TestNewFollowerLineIsTheLockedWording(t *testing.T) {
	got := NewFollowerLine("testingg")
	if got != "testingg started following you" {
		t.Errorf("NewFollowerLine = %q, want %q", got, "testingg started following you")
	}
	if strings.HasSuffix(got, ".") {
		t.Errorf("the line %q ends with a period; the locked wording has none", got)
	}
	for _, r := range got {
		if r == rune(0x2013) || r == rune(0x2014) {
			t.Errorf("the line %q holds a long dash", got)
		}
	}
}

// followerScene is a followed person (b) and a follower (a) with a clear public
// username each, plus the services that act on them over the plain querier.
type followerScene struct {
	t       *testing.T
	pool    *pgxpool.Pool
	q       *sqlcgen.Queries
	people  *PeopleService
	updates *UpdatesService
	a, b    int64
}

func newFollowerScene(t *testing.T) *followerScene {
	t.Helper()
	pool := testutil.NewTestDB(t)
	q := sqlcgen.New(pool)
	s := &followerScene{t: t, pool: pool, q: q}
	s.people = NewPeopleService(q)
	s.updates = NewUpdatesService(q, nil)
	s.a = testutil.SeedPerson(t, pool, "imq-follower@example.com", "testingg", true)
	s.b = testutil.SeedPerson(t, pool, "imq-followed@example.com", "bellperson", true)
	return s
}

func (s *followerScene) follow() {
	s.t.Helper()
	if err := s.people.Follow(context.Background(), s.a, "bellperson"); err != nil {
		s.t.Fatalf("Follow: %v", err)
	}
}

func (s *followerScene) list() UpdatesPage {
	s.t.Helper()
	return s.listWith(s.updates)
}

func (s *followerScene) listWith(u *UpdatesService) UpdatesPage {
	s.t.Helper()
	page, err := u.List(context.Background(), s.b, BellListSize)
	if err != nil {
		s.t.Fatalf("List: %v", err)
	}
	return page
}

// wantGone says the row and its number are both gone and agree.
func (s *followerScene) wantGone(what string) {
	s.t.Helper()
	page := s.list()
	if len(page.Items) != 0 || page.Unread != 0 || page.Total != 0 {
		s.t.Errorf("%s: items %d, unread %d, total %d; want 0, 0, 0", what, len(page.Items), page.Unread, page.Total)
	}
}

func (s *followerScene) wantOneRow(what string) UpdateItem {
	s.t.Helper()
	page := s.list()
	if len(page.Items) != 1 || page.Total != 1 {
		s.t.Fatalf("%s: items %d, total %d; want 1, 1", what, len(page.Items), page.Total)
	}
	return page.Items[0]
}

func TestNewFollowerBellRow(t *testing.T) {
	s := newFollowerScene(t)
	s.follow()
	page := s.list()
	if len(page.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(page.Items))
	}
	item := page.Items[0]
	if item.Kind != UpdateNewFollower {
		t.Errorf("Kind = %q, want %q", item.Kind, UpdateNewFollower)
	}
	if item.Event != "testingg started following you" {
		t.Errorf("Event = %q", item.Event)
	}
	if item.ProfilePath != "/u/testingg" {
		t.Errorf("ProfilePath = %q, want /u/testingg", item.ProfilePath)
	}
	if item.ReportID != nil || item.ReviewReportID != nil {
		t.Errorf("a follower row carries a report id")
	}
	if item.Category != "" || item.Trust != "" || item.Area != "" || item.ReportLine != "" || item.Severity != "" {
		t.Errorf("a follower row carries report words: %+v", item)
	}
	if !item.Available || !item.Unread {
		t.Errorf("Available = %v, Unread = %v; want both true", item.Available, item.Unread)
	}
	if page.Unread != 1 {
		t.Errorf("Unread = %d, want 1", page.Unread)
	}
}

func TestNewFollowerRowGoesAwayWhenItStopsBeingTrue(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name string
		end  func(s *followerScene)
	}{
		{"the follower unfollows", func(s *followerScene) {
			if err := s.people.Unfollow(ctx, s.a, "bellperson"); err != nil {
				t.Fatalf("Unfollow: %v", err)
			}
		}},
		{"the followed person removes the follower", func(s *followerScene) {
			if err := s.people.RemoveFollower(ctx, s.b, "testingg"); err != nil {
				t.Fatalf("RemoveFollower: %v", err)
			}
		}},
		{"the followed person removes all followers", func(s *followerScene) {
			if _, err := s.people.RemoveAllFollowers(ctx, s.b); err != nil {
				t.Fatalf("RemoveAllFollowers: %v", err)
			}
		}},
		{"the follower blocks the followed person", func(s *followerScene) {
			if err := s.people.Block(ctx, s.a, "bellperson"); err != nil {
				t.Fatalf("Block: %v", err)
			}
		}},
		{"the followed person blocks the follower", func(s *followerScene) {
			if err := s.people.Block(ctx, s.b, "testingg"); err != nil {
				t.Fatalf("Block: %v", err)
			}
		}},
		{"a block row sits beside an active follow", func(s *followerScene) {
			// The race the follow sweep exists for: the follow stays active.
			testutil.SeedBlock(t, s.pool, s.b, s.a)
		}},
		{"the followed person mutes the follower", func(s *followerScene) {
			if err := s.people.Mute(ctx, s.b, "testingg"); err != nil {
				t.Fatalf("Mute: %v", err)
			}
		}},
		{"the follower deletes the account", func(s *followerScene) {
			svc := NewAccountDeletionService(s.q, PgxAccountTx(s.pool))
			if err := svc.DeleteAccount(ctx, s.a); err != nil {
				t.Fatalf("DeleteAccount: %v", err)
			}
			var n int
			if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM updates WHERE actor_id = $1`, s.a).Scan(&n); err != nil || n != 0 {
				t.Errorf("rows that still name the deleted account = %d, %v; want 0", n, err)
			}
		}},
		{"the follower's username is not clear", func(s *followerScene) {
			testutil.MustExec(t, s.pool, `UPDATE accounts SET username_screen = 'pending' WHERE id = $1`, s.a)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := newFollowerScene(t)
			s.follow()
			s.wantOneRow("before")
			if page := s.list(); page.Unread != 1 {
				t.Fatalf("before: unread = %d, want 1", page.Unread)
			}
			c.end(s)
			s.wantGone("after")
		})
	}
}

func TestNewFollowerRowComesBackOnce(t *testing.T) {
	ctx := context.Background()
	s := newFollowerScene(t)
	s.follow()
	first := s.wantOneRow("first follow")

	// Unfollow then follow again: the same row, the same id.
	if err := s.people.Unfollow(ctx, s.a, "bellperson"); err != nil {
		t.Fatalf("Unfollow: %v", err)
	}
	s.wantGone("after the unfollow")
	s.follow()
	if again := s.wantOneRow("after the re follow"); again.ID != first.ID {
		t.Errorf("row id after a re follow = %d, want the same %d", again.ID, first.ID)
	}

	// Mute then unmute: the same row again.
	if err := s.people.Mute(ctx, s.b, "testingg"); err != nil {
		t.Fatalf("Mute: %v", err)
	}
	s.wantGone("after the mute")
	if err := s.people.Unmute(ctx, s.b, "testingg"); err != nil {
		t.Fatalf("Unmute: %v", err)
	}
	if again := s.wantOneRow("after the unmute"); again.ID != first.ID {
		t.Errorf("row id after an unmute = %d, want the same %d", again.ID, first.ID)
	}

	// Amended 2026-12-07 (owner: "it's saying 12 minutes ago when I click the
	// follow"): after the reader has read it, an unfollow and a follow bring
	// the one row back new, so it says the new follow's time.
	testutil.MustExec(t, s.pool, `UPDATE updates SET read_at = now() WHERE account_id = $1`, s.b)
	if err := s.people.Unfollow(ctx, s.a, "bellperson"); err != nil {
		t.Fatalf("Unfollow: %v", err)
	}
	s.follow()
	page := s.list()
	if len(page.Items) != 1 || page.Unread != 1 || !page.Items[0].Unread || page.Items[0].ID != first.ID {
		t.Errorf("after reading, a re follow: items %d, unread %d; want the same row, new, and 1 unread", len(page.Items), page.Unread)
	}
	var n int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM updates WHERE account_id = $1 AND actor_id = $2`, s.b, s.a).Scan(&n); err != nil || n != 1 {
		t.Errorf("rows for the pair = %d, %v; want 1", n, err)
	}
}

// TestNewFollowerRowHidesAListedModerator: a listed moderator can follow people
// but is never named. Only the wrapper hides them: the same data over the plain
// querier shows the row.
func TestNewFollowerRowHidesAListedModerator(t *testing.T) {
	s := newFollowerScene(t)
	s.follow()
	listed := map[string]struct{}{"imq-follower@example.com": {}}

	plain := s.listWith(NewUpdatesService(s.q, nil))
	if len(plain.Items) != 1 || plain.Unread != 1 {
		t.Fatalf("over the plain querier: items %d, unread %d; want 1 and 1 (the test must show the wrapper is what hides it)", len(plain.Items), plain.Unread)
	}
	hidden := s.listWith(NewUpdatesService(HideModerators(s.q, listed), nil))
	if len(hidden.Items) != 0 || hidden.Unread != 0 || hidden.Total != 0 {
		t.Errorf("over HideModerators: items %d, unread %d, total %d; want 0, 0, 0", len(hidden.Items), hidden.Unread, hidden.Total)
	}
	// An unrelated listed email hides nobody.
	other := map[string]struct{}{"someone-else@example.com": {}}
	if page := s.listWith(NewUpdatesService(HideModerators(s.q, other), nil)); len(page.Items) != 1 || page.Unread != 1 {
		t.Errorf("an unrelated list: items %d, unread %d; want 1 and 1", len(page.Items), page.Unread)
	}
}

// TestNewFollowerRowIsNeverPushed: B has a live subscription and every alert
// on, A follows B, and after a refresh, a list and a dispatcher sweep the
// outbox holds nothing at all.
func TestNewFollowerRowIsNeverPushed(t *testing.T) {
	r := newFollowPushRig(t)
	ctx := context.Background()
	b, _ := r.reader("imqb", 0, 5, true, true, true)
	testutil.SeedUsername(t, r.pool, b, "bellperson", "clear")
	testutil.MustExec(t, r.pool, `UPDATE accounts SET profile_public = true, profile_public_at = now() WHERE id = $1`, b)
	a, _ := r.newReporter("testingg")

	people := NewPeopleService(r.q)
	if err := people.Follow(ctx, a, "bellperson"); err != nil {
		t.Fatalf("Follow: %v", err)
	}
	if err := r.updates.Refresh(ctx, b); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	r.cur = r.cur.Add(time.Minute)
	page, err := r.updates.List(ctx, b, BellListSize)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].Kind != UpdateNewFollower {
		t.Fatalf("the bell holds %d items, want the one follower row", len(page.Items))
	}
	if err := r.d.SweepOnce(ctx); err != nil {
		t.Fatalf("SweepOnce: %v", err)
	}
	if n := r.count(`SELECT COUNT(*) FROM push_outbox`); n != 0 {
		t.Errorf("push_outbox holds %d rows, want 0", n)
	}
}
