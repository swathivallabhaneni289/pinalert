// updates_named_rows_test.go proves BellRowPeople (quick 261207-niy, owner
// 2026-12-07: "maybe say this user commented. like how Instagram deals with
// these"): the newest person behind each comment and reply row of a page, and
// how many such people there are, with every person the reader may not see
// named left out of both. Every person here is made up and uses example.com.
// The tests skip without DATABASE_URL.
package store_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	sqlcgen "pinalert/internal/store/sqlc"
	"pinalert/internal/testutil"
)

var nrT = time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)

// nrComment inserts a clear top level comment by account on the report, seen
// by the server at `at` (created and checked both), and returns its id.
func nrComment(t *testing.T, pool *pgxpool.Pool, report, account int64, at time.Time) int64 {
	t.Helper()
	id := testutil.SeedComment(t, pool, testutil.CommentSeed{ReportID: report, AccountID: account})
	testutil.MustExec(t, pool, `UPDATE comments SET created_at = $2 WHERE id = $1`, id, at)
	return id
}

// nrReply inserts a clear reply to root by account, seen at `at`.
func nrReply(t *testing.T, pool *pgxpool.Pool, report, account, root int64, at time.Time) int64 {
	t.Helper()
	id := testutil.SeedComment(t, pool, testutil.CommentSeed{ReportID: report, AccountID: account, ParentID: root})
	testutil.MustExec(t, pool, `UPDATE comments SET created_at = $2 WHERE id = $1`, id, at)
	return id
}

// nrRow inserts one comment kind row for the reader and returns its id. It is
// created at `at`; readAt nil leaves it unread.
func nrRow(t *testing.T, pool *pgxpool.Pool, reader, report int64, kind string, at time.Time, readAt *time.Time) int64 {
	t.Helper()
	var id int64
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO updates (account_id, report_id, kind, created_at, read_at) VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		reader, report, kind, at, readAt).Scan(&id); err != nil {
		t.Fatalf("inserting a %s row: %v", kind, err)
	}
	return id
}

// nrAsk runs BellRowPeople for the reader and the update ids, with the given
// listed moderator emails, and returns the answers by update id.
func nrAsk(t *testing.T, q *sqlcgen.Queries, reader int64, ids []int64, moderators []string) map[int64]sqlcgen.BellRowPeopleRow {
	t.Helper()
	got, err := q.BellRowPeople(context.Background(), sqlcgen.BellRowPeopleParams{AccountID: reader, UpdateIds: ids, ModeratorEmails: moderators})
	if err != nil {
		t.Fatalf("BellRowPeople: %v", err)
	}
	out := make(map[int64]sqlcgen.BellRowPeopleRow, len(got))
	for _, g := range got {
		out[g.UpdateID] = g
	}
	return out
}

func TestBellRowPeopleNamesTheCommenters(t *testing.T) {
	pool := testutil.NewTestDB(t)
	q := sqlcgen.New(pool)

	t.Run("two commenters behind one unread row", func(t *testing.T) {
		reader := testutil.SeedPerson(t, pool, "niy-s1-reader@example.com", "s1reader", true)
		older := testutil.SeedPerson(t, pool, "niy-s1-older@example.com", "s1older", true)
		newer := testutil.SeedPerson(t, pool, "niy-s1-newer@example.com", "s1newer", true)
		rep := updReport(t, pool, "sess-niy-s1", nrT.Add(5*time.Hour))
		nrComment(t, pool, rep, older, nrT.Add(-3*time.Minute))
		nrComment(t, pool, rep, newer, nrT.Add(-1*time.Minute))
		row := nrRow(t, pool, reader, rep, "comment_on_yours", nrT.Add(-1*time.Minute), nil)

		got := nrAsk(t, q, reader, []int64{row}, nil)[row]
		if got.Username != "s1newer" || got.People != 2 {
			t.Errorf("answer = %+v, want s1newer and 2 people", got)
		}
	})

	t.Run("a read row keeps its people and the next row has only the later one", func(t *testing.T) {
		reader := testutil.SeedPerson(t, pool, "niy-s2-reader@example.com", "s2reader", true)
		c1 := testutil.SeedPerson(t, pool, "niy-s2-c1@example.com", "s2one", true)
		c2 := testutil.SeedPerson(t, pool, "niy-s2-c2@example.com", "s2two", true)
		c3 := testutil.SeedPerson(t, pool, "niy-s2-c3@example.com", "s2three", true)
		rep := updReport(t, pool, "sess-niy-s2", nrT.Add(5*time.Hour))
		nrComment(t, pool, rep, c1, nrT.Add(-5*time.Minute))
		nrComment(t, pool, rep, c2, nrT.Add(-4*time.Minute))
		readAt := nrT.Add(-2 * time.Minute)
		old := nrRow(t, pool, reader, rep, "comment_on_yours", nrT.Add(-4*time.Minute), &readAt)
		// A comment after the read mark belongs to the next row.
		nrComment(t, pool, rep, c3, nrT.Add(-1*time.Minute))
		next := nrRow(t, pool, reader, rep, "comment_on_yours", nrT.Add(-1*time.Minute), nil)

		got := nrAsk(t, q, reader, []int64{old, next}, nil)
		if g := got[old]; g.Username != "s2two" || g.People != 2 {
			t.Errorf("old row = %+v, want s2two and 2 people", g)
		}
		if g := got[next]; g.Username != "s2three" || g.People != 1 {
			t.Errorf("next row = %+v, want s2three and 1 person", g)
		}
	})

	t.Run("a held comment counts from when it cleared", func(t *testing.T) {
		reader := testutil.SeedPerson(t, pool, "niy-s3-reader@example.com", "s3reader", true)
		c1 := testutil.SeedPerson(t, pool, "niy-s3-c1@example.com", "s3one", true)
		c2 := testutil.SeedPerson(t, pool, "niy-s3-c2@example.com", "s3two", true)
		rep := updReport(t, pool, "sess-niy-s3", nrT.Add(5*time.Hour))
		readAt := nrT.Add(-2 * time.Minute)
		nrComment(t, pool, rep, c1, nrT.Add(-5*time.Minute))
		old := nrRow(t, pool, reader, rep, "comment_on_yours", nrT.Add(-4*time.Minute), &readAt)
		// Written before the read mark, cleared by its check after it.
		held := nrComment(t, pool, rep, c2, nrT.Add(-10*time.Minute))
		testutil.MustExec(t, pool, `UPDATE comments SET checked_at = $2 WHERE id = $1`, held, nrT.Add(-1*time.Minute))
		next := nrRow(t, pool, reader, rep, "comment_on_yours", nrT.Add(-1*time.Minute), nil)

		got := nrAsk(t, q, reader, []int64{old, next}, nil)
		if g := got[old]; g.Username != "s3one" || g.People != 1 {
			t.Errorf("old row = %+v, want only s3one", g)
		}
		if g := got[next]; g.Username != "s3two" || g.People != 1 {
			t.Errorf("next row = %+v, want only s3two (counted from when it cleared)", g)
		}
	})

	// Each case below adds one person who may not be named, newer than a good
	// commenter. The good one is named and counted alone.
	cases := []struct {
		name string
		// bad makes the unnameable commenter; it returns the account id and
		// may add the comment itself (then it returns add false).
		bad func(t *testing.T, reader, rep, badID int64)
		// comment writes the bad person's comment; nil means a plain clear one.
		comment    func(t *testing.T, rep, badID int64) int64
		moderators func(email string) []string
	}{
		{name: "a pending username", bad: func(t *testing.T, _, _, b int64) {
			testutil.SeedUsername(t, pool, b, fmt.Sprintf("pend%d", b), "pending")
		}},
		{name: "a deleted account", bad: func(t *testing.T, _, _, b int64) {
			testutil.MustExec(t, pool, `UPDATE accounts SET deleted_at = now() WHERE id = $1`, b)
		}},
		{name: "a block by the reader", bad: func(t *testing.T, reader, _, b int64) {
			testutil.SeedBlock(t, pool, reader, b)
		}},
		{name: "a block of the reader", bad: func(t *testing.T, reader, _, b int64) {
			testutil.SeedBlock(t, pool, b, reader)
		}},
		{name: "a person the reader muted", bad: func(t *testing.T, reader, _, b int64) {
			testutil.SeedMute(t, pool, reader, b)
		}},
		{name: "a listed moderator", bad: func(t *testing.T, _, _, b int64) {
			testutil.MustExec(t, pool, `UPDATE accounts SET password_hash = '$argon2id$x' WHERE id = $1`, b)
		}, moderators: func(email string) []string { return []string{email} }},
		{name: "a removed comment", comment: func(t *testing.T, rep, b int64) int64 {
			return testutil.SeedComment(t, pool, testutil.CommentSeed{ReportID: rep, AccountID: b, State: "removed"})
		}},
		{name: "a deleted comment", comment: func(t *testing.T, rep, b int64) int64 {
			return testutil.SeedComment(t, pool, testutil.CommentSeed{ReportID: rep, AccountID: b, Deleted: true})
		}},
		{name: "a held comment", comment: func(t *testing.T, rep, b int64) int64 {
			return testutil.SeedComment(t, pool, testutil.CommentSeed{ReportID: rep, AccountID: b, State: "pending"})
		}},
	}
	for i, c := range cases {
		t.Run("not named or counted: "+c.name, func(t *testing.T) {
			tag := fmt.Sprintf("niy-x%d", i)
			reader := testutil.SeedPerson(t, pool, tag+"-reader@example.com", fmt.Sprintf("xr%d", i), true)
			good := testutil.SeedPerson(t, pool, tag+"-good@example.com", fmt.Sprintf("xg%d", i), true)
			bad := testutil.SeedPerson(t, pool, tag+"-bad@example.com", fmt.Sprintf("xb%d", i), true)
			rep := updReport(t, pool, "sess-"+tag, nrT.Add(5*time.Hour))
			nrComment(t, pool, rep, good, nrT.Add(-5*time.Minute))
			if c.comment != nil {
				id := c.comment(t, rep, bad)
				testutil.MustExec(t, pool, `UPDATE comments SET created_at = $2 WHERE id = $1`, id, nrT.Add(-2*time.Minute))
			} else {
				nrComment(t, pool, rep, bad, nrT.Add(-2*time.Minute))
			}
			if c.bad != nil {
				c.bad(t, reader, rep, bad)
			}
			var mods []string
			if c.moderators != nil {
				mods = c.moderators(tag + "-bad@example.com")
			}
			row := nrRow(t, pool, reader, rep, "comment_on_yours", nrT.Add(-1*time.Minute), nil)

			got, ok := nrAsk(t, q, reader, []int64{row}, mods)[row]
			if !ok || got.Username != fmt.Sprintf("xg%d", i) || got.People != 1 {
				t.Errorf("answer = %+v (found %v), want only the good commenter", got, ok)
			}
		})
	}

	t.Run("the reader's own comment is not counted", func(t *testing.T) {
		reader := testutil.SeedPerson(t, pool, "niy-s4-reader@example.com", "s4reader", true)
		rep := updReport(t, pool, "sess-niy-s4", nrT.Add(5*time.Hour))
		nrComment(t, pool, rep, reader, nrT.Add(-2*time.Minute))
		row := nrRow(t, pool, reader, rep, "comment_on_yours", nrT.Add(-1*time.Minute), nil)
		if got, ok := nrAsk(t, q, reader, []int64{row}, nil)[row]; ok {
			t.Errorf("answer = %+v, want no row for a page with nobody to name", got)
		}
	})

	t.Run("a reply row counts only replies to the reader's own comments", func(t *testing.T) {
		reader := testutil.SeedPerson(t, pool, "niy-s5-reader@example.com", "s5reader", true)
		c1 := testutil.SeedPerson(t, pool, "niy-s5-c1@example.com", "s5one", true)
		c2 := testutil.SeedPerson(t, pool, "niy-s5-c2@example.com", "s5two", true)
		c3 := testutil.SeedPerson(t, pool, "niy-s5-c3@example.com", "s5three", true)
		rep := updReport(t, pool, "sess-niy-s5", nrT.Add(5*time.Hour))
		mine := nrComment(t, pool, rep, reader, nrT.Add(-20*time.Minute))
		other := nrComment(t, pool, rep, c3, nrT.Add(-19*time.Minute))
		nrReply(t, pool, rep, c1, mine, nrT.Add(-5*time.Minute))
		nrReply(t, pool, rep, c2, other, nrT.Add(-3*time.Minute)) // answers someone else
		nrComment(t, pool, rep, c2, nrT.Add(-2*time.Minute))      // top level, not a reply
		row := nrRow(t, pool, reader, rep, "reply_to_yours", nrT.Add(-1*time.Minute), nil)

		got := nrAsk(t, q, reader, []int64{row}, nil)[row]
		if got.Username != "s5one" || got.People != 1 {
			t.Errorf("answer = %+v, want only s5one", got)
		}
	})

	t.Run("another account's row and a row of another kind answer nothing", func(t *testing.T) {
		reader := testutil.SeedPerson(t, pool, "niy-s6-reader@example.com", "s6reader", true)
		stranger := testutil.SeedPerson(t, pool, "niy-s6-stranger@example.com", "s6stranger", true)
		c1 := testutil.SeedPerson(t, pool, "niy-s6-c1@example.com", "s6one", true)
		rep := updReport(t, pool, "sess-niy-s6", nrT.Add(5*time.Hour))
		nrComment(t, pool, rep, c1, nrT.Add(-2*time.Minute))
		row := nrRow(t, pool, reader, rep, "comment_on_yours", nrT.Add(-1*time.Minute), nil)
		live := nrRow(t, pool, reader, rep, "reached_live", nrT.Add(-1*time.Minute), nil)

		if got := nrAsk(t, q, stranger, []int64{row}, nil); len(got) != 0 {
			t.Errorf("another account's id answered %+v", got)
		}
		got := nrAsk(t, q, reader, []int64{row, live}, nil)
		if _, ok := got[live]; ok {
			t.Errorf("a reached_live row answered %+v", got[live])
		}
		if _, ok := got[row]; !ok {
			t.Errorf("the comment row answered nothing")
		}
	})
}
