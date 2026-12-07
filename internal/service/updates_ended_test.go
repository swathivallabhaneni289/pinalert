// updates_ended_test.go is quick 261207-sz9 on a real database through the real
// Resolve: the owner said "i think the notifications if they're no longer
// available they should disappear". Every way a report can end is tried
// against every kind of bell row that names it, and at every step the red
// number must equal the unread rows drawn and the total the rows kept. Every
// person is made up, at example.com.
package service

import (
	"context"
	"sort"
	"strings"
	"testing"
	"time"
)

// sz9Rig is one reader with one report and one more, each holding the rows the
// tests look at, all inserted directly.
type sz9Rig struct {
	*followRig
	reader           int64
	reporter         int64
	session          string
	report, reliable int64
}

// sz9Setup builds the rig with reports of this severity and moderation.
func sz9Setup(t *testing.T, severity Severity, moderation string) *sz9Rig {
	t.Helper()
	r := &sz9Rig{followRig: newFollowRig(t)}
	r.reporter, r.session = r.newReporter("sz9.reporter")
	r.reader = r.follower("sz9.reader")
	created := r.base.Add(-3 * time.Hour)
	r.report = r.pushDBRig.report(r.session, severity, created, moderation)
	r.reliable = r.pushDBRig.report(r.session, severity, created, moderation)
	at := r.base.Add(-time.Hour)
	for i, kind := range []string{"reached_live", "hidden", "resolved", "fading", "comment_on_yours", "reply_to_yours", "own_shown", "own_comment_kept"} {
		r.row(r.report, kind, at.Add(time.Duration(i)*time.Minute))
	}
	r.row(r.reliable, "reliable_nearby", at.Add(10*time.Minute))
	// One row read, so the red number is not just the total.
	r.mustExec(`UPDATE updates SET read_at = $2 WHERE account_id = $1 AND kind = 'own_shown'`, r.reader, r.base)
	return r
}

func (r *sz9Rig) mustExec(sql string, args ...any) {
	r.t.Helper()
	if _, err := r.pool.Exec(context.Background(), sql, args...); err != nil {
		r.t.Fatalf("%s: %v", sql, err)
	}
}

func (r *sz9Rig) row(report int64, kind string, at time.Time) {
	r.t.Helper()
	r.mustExec(`INSERT INTO updates (account_id, report_id, kind, created_at) VALUES ($1, $2, $3, $4)`, r.reader, report, kind, at)
}

// setExpiry sets the expiry of both reports; setModeration their moderation state.
func (r *sz9Rig) setExpiry(at time.Time) {
	r.t.Helper()
	r.mustExec(`UPDATE reports SET expires_at = $1 WHERE id = ANY($2)`, at, []int64{r.report, r.reliable})
}

func (r *sz9Rig) setModeration(state string) {
	r.t.Helper()
	r.mustExec(`UPDATE reports SET moderation_state = $1 WHERE id = ANY($2)`, state, []int64{r.report, r.reliable})
}

// resolveVote casts the reporter's resolution vote on both reports.
func (r *sz9Rig) resolveVote(value string, at time.Time) {
	r.t.Helper()
	for _, id := range []int64{r.report, r.reliable} {
		r.vote(id, r.reporter, "resolution", value, "tdr1v8y", at)
	}
}

// kinds reads the list and returns its kinds sorted, failing when the total is
// not the drawn rows or the red number is not the unread drawn rows.
func (r *sz9Rig) kinds() []string {
	r.t.Helper()
	page, err := r.updates.List(context.Background(), r.reader, ActivityUpdatesListSize)
	if err != nil {
		r.t.Fatalf("List: %v", err)
	}
	unread := 0
	out := make([]string, 0, len(page.Items))
	for _, it := range page.Items {
		out = append(out, string(it.Kind))
		if it.Unread {
			unread++
		}
	}
	if page.Total != len(page.Items) {
		r.t.Errorf("total %d but %d rows drawn", page.Total, len(page.Items))
	}
	if page.Unread != unread {
		r.t.Errorf("unread %d but %d unread rows drawn", page.Unread, unread)
	}
	sort.Strings(out)
	return out
}

func (r *sz9Rig) stored() int {
	r.t.Helper()
	return r.count(`SELECT COUNT(*) FROM updates WHERE account_id = $1`, r.reader)
}

func (r *sz9Rig) want(label string, want ...string) {
	r.t.Helper()
	got := r.kinds()
	w := append([]string(nil), want...)
	sort.Strings(w)
	if strings.Join(got, ",") != strings.Join(w, ",") {
		r.t.Errorf("%s:\n got  %v\n want %v", label, got, w)
	}
}

var (
	sz9AllKinds  = []string{"reached_live", "hidden", "resolved", "fading", "comment_on_yours", "reply_to_yours", "own_shown", "own_comment_kept", "reliable_nearby"}
	sz9KeptKinds = []string{"own_shown", "own_comment_kept"}
)

// TestBellRowsLeaveWhenTheReportEnds: each way a report ends, against every
// kind of row, through the real resolver.
func TestBellRowsLeaveWhenTheReportEnds(t *testing.T) {
	t.Run("faded, the owner's case, and live again", func(t *testing.T) {
		r := sz9Setup(t, SeverityLow, "clear")
		r.want("live", sz9AllKinds...)
		stored := r.stored()
		r.setExpiry(r.cur.Add(-time.Minute))
		r.want("faded", sz9KeptKinds...)
		r.setExpiry(r.cur.Add(3 * time.Hour))
		r.want("live again", sz9AllKinds...)
		if n := r.stored(); n != stored {
			t.Errorf("stored rows = %d, want %d (hidden, never deleted)", n, stored)
		}
	})

	t.Run("resolved, then the Undo", func(t *testing.T) {
		r := sz9Setup(t, SeverityLow, "clear")
		stored := r.stored()
		r.resolveVote("resolve", r.base.Add(-30*time.Minute))
		r.want("resolved", append([]string{"resolved"}, sz9KeptKinds...)...)
		r.resolveVote("unresolve", r.base.Add(-20*time.Minute))
		r.want("after the Undo", sz9AllKinds...)
		if n := r.stored(); n != stored {
			t.Errorf("stored rows = %d, want %d", n, stored)
		}
	})

	t.Run("resolved then faded keeps the resolved row", func(t *testing.T) {
		r := sz9Setup(t, SeverityLow, "clear")
		r.resolveVote("resolve", r.base.Add(-30*time.Minute))
		r.setExpiry(r.cur.Add(-time.Minute))
		r.want("resolved then faded", append([]string{"resolved"}, sz9KeptKinds...)...)
	})

	t.Run("faded after an Undo drops the resolved row", func(t *testing.T) {
		r := sz9Setup(t, SeverityLow, "clear")
		r.resolveVote("resolve", r.base.Add(-30*time.Minute))
		r.resolveVote("unresolve", r.base.Add(-20*time.Minute))
		r.setExpiry(r.cur.Add(-time.Minute))
		r.want("faded after an Undo", sz9KeptKinds...)
	})

	t.Run("removed, then restored", func(t *testing.T) {
		r := sz9Setup(t, SeverityLow, "clear")
		stored := r.stored()
		r.setModeration("removed")
		r.want("removed", sz9KeptKinds...)
		r.setModeration("clear")
		r.want("restored", sz9AllKinds...)
		if n := r.stored(); n != stored {
			t.Errorf("stored rows = %d, want %d", n, stored)
		}
	})

	t.Run("resolved then removed drops the resolved row too", func(t *testing.T) {
		r := sz9Setup(t, SeverityLow, "clear")
		r.resolveVote("resolve", r.base.Add(-30*time.Minute))
		r.setModeration("removed")
		r.want("resolved then removed", sz9KeptKinds...)
	})

	t.Run("held low report", func(t *testing.T) {
		r := sz9Setup(t, SeverityLow, "pending")
		r.want("held", sz9KeptKinds...)
		r.setModeration("clear")
		r.want("passed its check", sz9AllKinds...)
	})

	t.Run("held critical report is still shown", func(t *testing.T) {
		r := sz9Setup(t, SeverityCritical, "pending")
		r.want("pending critical", sz9AllKinds...)
	})

	t.Run("disputed report keeps every row", func(t *testing.T) {
		r := sz9Setup(t, SeverityLow, "clear")
		a, b := r.follower("sz9.dispute-a"), r.follower("sz9.dispute-b")
		for _, id := range []int64{r.report, r.reliable} {
			r.vote(id, a, "content", "dispute", "tdr1v8y", r.base.Add(-30*time.Minute))
			r.vote(id, b, "content", "dispute", "tdr1v8z", r.base.Add(-30*time.Minute))
		}
		r.want("disputed", sz9AllKinds...)
	})

	t.Run("comment_liked drops with its report", func(t *testing.T) {
		if !UpdateKind("comment_liked").Valid() {
			t.Skip("comment_liked does not exist yet: it is added by quick 261207-niy, and drops with no edit here because it is not on the kept list")
		}
		r := sz9Setup(t, SeverityLow, "clear")
		_, err := r.pool.Exec(context.Background(),
			`INSERT INTO updates (account_id, report_id, kind, created_at) VALUES ($1, $2, 'comment_liked', $3)`,
			r.reader, r.report, r.base.Add(-5*time.Minute))
		if err != nil {
			t.Skipf("the like row needs more columns than this test knows (%v): check it after quick 261207-niy merges", err)
		}
		r.want("like row while live", append([]string{"comment_liked"}, sz9AllKinds...)...)
		r.setExpiry(r.cur.Add(-time.Minute))
		r.want("like row after the report faded", sz9KeptKinds...)
	})
}
