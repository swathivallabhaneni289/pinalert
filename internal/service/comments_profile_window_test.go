// comments_profile_window_test.go proves quick 261124-f3c (owner 2026-11-24:
// "yes for the comments"): the comments of a finished report that ended more
// than HistoryWindow (7 days) ago stay readable, read only, while the report
// still opens on its reporter's public profile for the viewer, by the profile
// reports rule itself (ProfileReportGate). A private profile, a block either
// way, a report the profile does not list, a withheld report and a finished
// Rescue report keep the 7 day rule, and every write is still refused there.
// The tests run on a real database and skip without DATABASE_URL.
//
// Every person here is made up and uses example.com. Helpers carry the prefix
// f3c so they never collide with other files.
package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pinalert/internal/service"
	sqlcgen "pinalert/internal/store/sqlc"
	"pinalert/internal/testutil"
)

const f3cDay = 24 * time.Hour

type f3cRig struct {
	pool     *pgxpool.Pool
	q        *sqlcgen.Queries
	now      time.Time
	session  string
	reporter int64
	viewer   int64
	comments *service.CommentService
}

func newF3cRig(t *testing.T) *f3cRig {
	t.Helper()
	pool := testutil.NewTestDB(t)
	q := sqlcgen.New(pool)
	now := time.Now().UTC().Truncate(time.Second)
	r := &f3cRig{pool: pool, q: q, now: now, session: "f3c-reporter-session"}
	r.reporter = testutil.SeedPerson(t, pool, "f3c-reporter@example.com", "f3c.reporter", true)
	testutil.MustExec(t, pool, "INSERT INTO sessions (session_id, account_id) VALUES ($1, $2)", r.session, r.reporter)
	r.viewer = testutil.SeedPerson(t, pool, "f3c-viewer@example.com", "f3c.viewer", false)

	clock := func() time.Time { return now }
	reports := service.NewReportService(q, service.WithReportClock(clock))
	comments := service.NewCommentService(q, service.WithCommentClock(clock))
	people := service.NewPeopleService(q, service.WithPeopleCommentAuthors(comments))
	comments.SetProfileOpener(service.NewProfileReportGate(people, reports))
	r.comments = comments
	return r
}

// ended stores a report by the reporter that ended endedAgo before now and was
// created eight hours before it ended, with one clear comment, and returns the
// report id.
func (r *f3cRig) ended(t *testing.T, category, moderation string, endedAgo time.Duration, words string) int64 {
	t.Helper()
	expires := r.now.Add(-endedAgo)
	id := testutil.InsertStoredReport(t, r.pool, testutil.StoredReport{
		SessionID: r.session, Category: category, Severity: "low", Description: "water on the service road",
		Latitude: 16.5062, Longitude: 80.6480,
		CreatedAt: expires.Add(-8 * time.Hour), ExpiresAt: expires,
		ModerationState: moderation,
	})
	testutil.SeedComment(t, r.pool, testutil.CommentSeed{ReportID: id, AccountID: r.viewer, Body: words})
	return id
}

// readable requires the viewer's list to hold words, closed.
func (r *f3cRig) readable(t *testing.T, reportID, viewer int64, words string) {
	t.Helper()
	list, err := r.comments.List(context.Background(), reportID, viewer, 0)
	if err != nil {
		t.Fatalf("List(report %d): %v, want the comments", reportID, err)
	}
	if list.Open {
		t.Errorf("List(report %d).Open = true, want closed (read only)", reportID)
	}
	if len(list.Comments) != 1 || list.Comments[0].Words != words || list.Count != 1 {
		t.Fatalf("List(report %d) = %+v, want the one comment %q", reportID, list, words)
	}
	replies, err := r.comments.ListReplies(context.Background(), reportID, viewer, list.Comments[0].ID, 0)
	if err != nil {
		t.Fatalf("ListReplies(report %d): %v, want the thread", reportID, err)
	}
	if replies.Open || len(replies.Comments) != 1 {
		t.Errorf("ListReplies(report %d) = %+v, want the root, closed", reportID, replies)
	}
}

// notFound requires both reads to answer ErrReportNotFound.
func (r *f3cRig) notFound(t *testing.T, reportID, viewer int64) {
	t.Helper()
	if _, err := r.comments.List(context.Background(), reportID, viewer, 0); !errors.Is(err, service.ErrReportNotFound) {
		t.Errorf("List(report %d) error = %v, want ErrReportNotFound", reportID, err)
	}
	if _, err := r.comments.ListReplies(context.Background(), reportID, viewer, 1, 0); !errors.Is(err, service.ErrReportNotFound) {
		t.Errorf("ListReplies(report %d) error = %v, want ErrReportNotFound", reportID, err)
	}
}

func TestProfileCommentsReadableFor30Days(t *testing.T) {
	r := newF3cRig(t)
	day8 := r.ended(t, "flood", "clear", 8*f3cDay, "words at day 8")
	day29 := r.ended(t, "traffic", "clear", 29*f3cDay, "words at day 29")
	day31 := r.ended(t, "flood", "clear", 31*f3cDay, "words at day 31")
	day3 := r.ended(t, "flood", "clear", 3*f3cDay, "words at day 3")

	t.Run("day 8 and day 29 are readable and closed", func(t *testing.T) {
		r.readable(t, day8, r.viewer, "words at day 8")
		r.readable(t, day29, r.viewer, "words at day 29")
	})
	t.Run("day 31 is not found", func(t *testing.T) {
		r.notFound(t, day31, r.viewer)
	})
	t.Run("inside 7 days nothing changed", func(t *testing.T) {
		r.readable(t, day3, r.viewer, "words at day 3")
	})
	t.Run("without the profile rule day 8 keeps the 7 day rule", func(t *testing.T) {
		plain := service.NewCommentService(r.q, service.WithCommentClock(func() time.Time { return r.now }))
		if _, err := plain.List(context.Background(), day8, r.viewer, 0); !errors.Is(err, service.ErrReportNotFound) {
			t.Errorf("List without an opener error = %v, want ErrReportNotFound", err)
		}
	})
}

func TestProfileCommentsWritesStayRefusedAtDay8(t *testing.T) {
	ctx := context.Background()
	r := newF3cRig(t)
	day8 := r.ended(t, "flood", "clear", 8*f3cDay, "words at day 8")
	list, err := r.comments.List(ctx, day8, r.viewer, 0)
	if err != nil || len(list.Comments) != 1 {
		t.Fatalf("List = %+v, %v, want the one comment", list, err)
	}
	commentID := list.Comments[0].ID

	if _, err := r.comments.Post(ctx, service.CommentInput{ReportID: day8, AccountID: r.viewer, HasUsername: true, Words: "a new comment"}); !errors.Is(err, service.ErrReportNotFound) {
		t.Errorf("Post error = %v, want ErrReportNotFound", err)
	}
	if _, err := r.comments.Post(ctx, service.CommentInput{ReportID: day8, AccountID: r.viewer, HasUsername: true, Words: "a reply", ReplyTo: &commentID}); !errors.Is(err, service.ErrReportNotFound) {
		t.Errorf("Post reply error = %v, want ErrReportNotFound", err)
	}
	if _, err := r.comments.Like(ctx, commentID, r.reporter); !errors.Is(err, service.ErrReportNotFound) {
		t.Errorf("Like error = %v, want ErrReportNotFound", err)
	}
	if _, err := r.comments.Unlike(ctx, commentID, r.reporter); !errors.Is(err, service.ErrReportNotFound) {
		t.Errorf("Unlike error = %v, want ErrReportNotFound", err)
	}
	flag := service.FlagInput{AccountID: r.reporter, Reasons: []service.FlagReason{service.FlagSpam}}
	if err := r.comments.Flag(ctx, commentID, r.reporter, flag); !errors.Is(err, service.ErrReportNotFound) {
		t.Errorf("Flag error = %v, want ErrReportNotFound", err)
	}
	var stored int
	if err := r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM comments WHERE report_id = $1", day8).Scan(&stored); err != nil {
		t.Fatalf("counting comments: %v", err)
	}
	if stored != 1 {
		t.Errorf("comments on the report = %d, want 1 (nothing new stored)", stored)
	}
}

func TestProfileCommentsNotFoundAtDay8(t *testing.T) {
	t.Run("the profile is private", func(t *testing.T) {
		r := newF3cRig(t)
		day8 := r.ended(t, "flood", "clear", 8*f3cDay, "words at day 8")
		testutil.MustExec(t, r.pool, "UPDATE accounts SET profile_public = false WHERE id = $1", r.reporter)
		r.notFound(t, day8, r.viewer)
		// The same rule as the page: your own profile always opens, so the
		// reporter still reads the comments of their own report.
		r.readable(t, day8, r.reporter, "words at day 8")
	})
	t.Run("the reporter blocked the viewer", func(t *testing.T) {
		r := newF3cRig(t)
		day8 := r.ended(t, "flood", "clear", 8*f3cDay, "words at day 8")
		testutil.MustExec(t, r.pool, "INSERT INTO person_blocks (blocker_id, blocked_id) VALUES ($1, $2)", r.reporter, r.viewer)
		r.notFound(t, day8, r.viewer)
	})
	t.Run("the viewer blocked the reporter", func(t *testing.T) {
		r := newF3cRig(t)
		day8 := r.ended(t, "flood", "clear", 8*f3cDay, "words at day 8")
		testutil.MustExec(t, r.pool, "INSERT INTO person_blocks (blocker_id, blocked_id) VALUES ($1, $2)", r.viewer, r.reporter)
		r.notFound(t, day8, r.viewer)
	})
	t.Run("a report the profile does not list", func(t *testing.T) {
		r := newF3cRig(t)
		day8 := r.ended(t, "flood", "clear", 8*f3cDay, "words at day 8")
		// One hundred newer reports push it past the profile's cap of 100.
		testutil.MustExec(t, r.pool,
			`INSERT INTO reports (session_id, category, severity, description, latitude, longitude, geohash, created_at, expires_at, moderation_state)
			 SELECT $1, 'flood', 'low', 'water on the service road', 16.5062, 80.6480, 'tek0ewx', $2::timestamptz - make_interval(mins => g), $2::timestamptz - make_interval(mins => g) + interval '8 hours', 'clear'
			 FROM generate_series(1, 100) AS g`, r.session, r.now.Add(-2*f3cDay))
		r.notFound(t, day8, r.viewer)
	})
	t.Run("a withheld report", func(t *testing.T) {
		r := newF3cRig(t)
		day8 := r.ended(t, "flood", "removed", 8*f3cDay, "words at day 8")
		r.notFound(t, day8, r.viewer)
		r.notFound(t, day8, r.reporter)
	})
	t.Run("a finished Rescue report keeps its comments hidden", func(t *testing.T) {
		r := newF3cRig(t)
		day8 := r.ended(t, "rescue_needed", "clear", 8*f3cDay, "words at day 8")
		r.notFound(t, day8, r.viewer)
		day3 := r.ended(t, "rescue_needed", "clear", 3*f3cDay, "words at day 3")
		list, err := r.comments.List(context.Background(), day3, r.viewer, 0)
		if err != nil || len(list.Comments) != 0 || list.Open {
			t.Errorf("List(finished Rescue inside 7 days) = %+v, %v, want an empty closed list", list, err)
		}
	})
}

// TestProfileReportGateFollowsTheProfileList pins that the gate is the profile
// list itself: whatever row opens on the profile opens its comments, and
// nothing else does.
func TestProfileReportGateFollowsTheProfileList(t *testing.T) {
	ctx := context.Background()
	r := newF3cRig(t)
	day8 := r.ended(t, "flood", "clear", 8*f3cDay, "words at day 8")
	day31 := r.ended(t, "flood", "clear", 31*f3cDay, "words at day 31")

	q := sqlcgen.New(r.pool)
	clock := func() time.Time { return r.now }
	reports := service.NewReportService(q, service.WithReportClock(clock))
	people := service.NewPeopleService(q)
	gate := service.NewProfileReportGate(people, reports)

	profile, err := people.Profile(ctx, r.viewer, "f3c.reporter")
	if err != nil {
		t.Fatalf("Profile: %v", err)
	}
	page, err := reports.ReportsOnProfile(ctx, profile, service.ProfileQuery{ViewerAccountID: r.viewer, Now: r.now})
	if err != nil {
		t.Fatalf("ReportsOnProfile: %v", err)
	}
	listed := map[int64]bool{}
	for _, row := range page.Rows {
		if row.Opens {
			listed[row.View.Report.ID] = true
		}
	}
	for _, id := range []int64{day8, day31} {
		opens, err := gate.OpensOnProfile(ctx, id, r.reporter, r.viewer, r.now)
		if err != nil {
			t.Fatalf("OpensOnProfile(%d): %v", id, err)
		}
		if opens != listed[id] {
			t.Errorf("OpensOnProfile(%d) = %v, the profile list opens it: %v", id, opens, listed[id])
		}
	}
	if !listed[day8] || listed[day31] {
		t.Errorf("profile list opens day 8: %v, day 31: %v; want true and false", listed[day8], listed[day31])
	}
}

// TestProfileCommentsReadOnlyPastTheWindow pins the review fix of quick
// 261124-f3c: at day 8 the list answers ReadOnly, and Flag and BlockableAuthor
// are refused there, so the page offers neither. A closed report inside the 7
// days is not read only, and Flag and Block still work on it (a safety action
// follows Flag's rule, never the open one).
func TestProfileCommentsReadOnlyPastTheWindow(t *testing.T) {
	ctx := context.Background()
	r := newF3cRig(t)
	day8 := r.ended(t, "flood", "clear", 8*f3cDay, "words at day 8")
	day4 := r.ended(t, "flood", "clear", 4*f3cDay, "words at day 4")
	flag := service.FlagInput{AccountID: r.reporter, Reasons: []service.FlagReason{service.FlagSpam}}

	t.Run("day 8 is read only and refuses Flag and Block", func(t *testing.T) {
		list, err := r.comments.List(ctx, day8, r.reporter, 0)
		if err != nil || len(list.Comments) != 1 {
			t.Fatalf("List = %+v, %v, want the one comment", list, err)
		}
		if !list.ReadOnly || list.Open {
			t.Errorf("List ReadOnly = %v, Open = %v, want true and false", list.ReadOnly, list.Open)
		}
		commentID := list.Comments[0].ID
		replies, err := r.comments.ListReplies(ctx, day8, r.reporter, commentID, 0)
		if err != nil || !replies.ReadOnly {
			t.Errorf("ListReplies = %+v, %v, want ReadOnly", replies, err)
		}
		if err := r.comments.Flag(ctx, commentID, r.reporter, flag); !errors.Is(err, service.ErrReportNotFound) {
			t.Errorf("Flag error = %v, want ErrReportNotFound", err)
		}
		if _, err := r.comments.BlockableAuthor(ctx, commentID, r.reporter); !errors.Is(err, service.ErrCommentGone) {
			t.Errorf("BlockableAuthor error = %v, want ErrCommentGone", err)
		}
	})
	t.Run("a closed report inside 7 days is not read only and keeps Flag and Block", func(t *testing.T) {
		list, err := r.comments.List(ctx, day4, r.reporter, 0)
		if err != nil || len(list.Comments) != 1 {
			t.Fatalf("List = %+v, %v, want the one comment", list, err)
		}
		if list.ReadOnly || list.Open {
			t.Errorf("List ReadOnly = %v, Open = %v, want false and false", list.ReadOnly, list.Open)
		}
		commentID := list.Comments[0].ID
		author, err := r.comments.BlockableAuthor(ctx, commentID, r.reporter)
		if err != nil || author != r.viewer {
			t.Errorf("BlockableAuthor = %d, %v, want %d", author, err, r.viewer)
		}
		if err := r.comments.Flag(ctx, commentID, r.reporter, flag); err != nil {
			t.Errorf("Flag error = %v, want nil", err)
		}
	})
}
