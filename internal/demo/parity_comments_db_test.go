package demo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"pinalert/internal/moderation"
	"pinalert/internal/service"
	sqlcgen "pinalert/internal/store/sqlc"
	"pinalert/internal/testutil"
)

// TestDemoCommentParityWithSQL is the drift guard for the comment and history
// part of the in memory twin (quick 261127-03h, owner 2026-11-27: "we should
// have the comment section also"). It runs one scripted comment scenario twice,
// once on the real CommentService and TimelineService over a real database and
// once on the same services over a World's twin, and compares the answers step
// by step: List and ListReplies of the first root for four viewers (the
// reporter, A, E and viewer 0), the error each step gives, and each viewer's
// Nearby comment_count, viewer_follows and comments_open. At the end the
// history events are compared for the reporter and A. CommentsForReport is the
// one place that decides placeholders, held comments, reply mentions, the
// reporter tag and the counts, so this is the guard that the twin keeps every
// one of those rules.
//
// Ids are replaced by the step key that made them, and times are zeroed, so
// the two sides are compared by what they show and not by their numbers.
// InsertCommentUpdate is the one named exception and is not compared: the twin
// writes no bell row by design (the Demo has no bell).
//
// Both sides use the same stub screener, because the built in word check never
// answers unfinished: words with HOLDME are unfinished (held), BORDERME is
// borderline, REJECTME is refused, anything else is clear. The scores are those
// of p812Screener in internal/api/handlers/comments_e2e_test.go.
//
// The test needs DATABASE_URL (testutil.NewTestDB skips without it); the gate
// runs it on a fresh database and no skip is allowed there.
func TestDemoCommentParityWithSQL(t *testing.T) {
	pool := testutil.NewTestDB(t)
	scr := parityScreener{}

	reporterAt := [2]float64{baseLat, baseLon}
	at := map[string][2]float64{
		"reporter": reporterAt,
		"A":        {northOf(baseLat, 0.3), baseLon},
		"B":        {baseLat, eastOf(baseLat, baseLon, 0.6)},
		"C":        {northOf(baseLat, -0.32), eastOf(baseLat, baseLon, -0.32)},
		"N":        {northOf(baseLat, 0.5), baseLon},
		"E":        {northOf(baseLat, -0.5), baseLon},
	}
	names := map[string]string{
		"reporter": "par_reporter", "A": "par_bank", "B": "par_shelter", "C": "par_canal", "E": "par_upper",
	}

	// The database side: real accounts, sessions and usernames (screen clear);
	// N has no username.
	dbQ := sqlcgen.New(pool)
	dbReports := service.NewReportService(dbQ)
	db := commentRunner{
		label:    "database",
		reports:  dbReports,
		votes:    service.NewVotingService(dbQ),
		comments: service.NewCommentService(dbQ, service.WithCommentScreener(scr)),
		timeline: service.NewTimelineService(dbQ, dbReports),
		people:   map[string]actor{},
	}
	for name, p := range at {
		session := "cparity-" + strings.ToLower(name)
		acct := testutil.SeedReporterAccount(t, pool, "cparity-"+strings.ToLower(name)+"@example.test", session)
		if u, ok := names[name]; ok {
			testutil.SeedUsername(t, pool, acct, u, "clear")
		}
		db.people[name] = actor{name: name, lat: p[0], lon: p[1], account: acct, session: session}
	}

	// The world side: synthetic ids, the same services over the twin.
	w := NewWorld("cparitycparitycparityc"[:22], time.Now)
	world := commentRunner{
		label:    "world",
		reports:  w.Reports,
		votes:    w.Votes,
		comments: service.NewCommentService(w.q, service.WithCommentScreener(scr), service.WithCommentClock(w.Now)),
		timeline: service.NewTimelineService(w.q, w.Reports, service.WithTimelineClock(w.Now)),
		people:   map[string]actor{},
	}
	next := int64(3_000_000_001)
	for _, name := range []string{"reporter", "A", "B", "C", "N", "E"} {
		p := at[name]
		acct := next
		next++
		if u, ok := names[name]; ok {
			w.q.SetUsername(acct, u)
		}
		world.people[name] = actor{name: name, lat: p[0], lon: p[1], account: acct, session: w.SessionFor(acct)}
	}

	dbSteps, dbEvents := commentScenario(t, db)
	worldSteps, worldEvents := commentScenario(t, world)

	if len(dbSteps) != len(worldSteps) {
		t.Fatalf("the database run has %d steps and the world run %d", len(dbSteps), len(worldSteps))
	}
	for i := range dbSteps {
		if !reflect.DeepEqual(dbSteps[i], worldSteps[i]) {
			dj, _ := json.MarshalIndent(dbSteps[i], "", "  ")
			wj, _ := json.MarshalIndent(worldSteps[i], "", "  ")
			t.Fatalf("step %d (%s): the twin and the SQL disagree\ndatabase: %s\nworld:    %s", i+1, dbSteps[i].Label, dj, wj)
		}
	}
	if !reflect.DeepEqual(dbEvents, worldEvents) {
		t.Fatalf("the history disagrees\ndatabase: %+v\nworld:    %+v", dbEvents, worldEvents)
	}

	// Spot check: the scenario really showed a placeholder, a held comment and
	// the closed state, so the comparison above covered them.
	var placeholder, held, closed bool
	for _, s := range worldSteps {
		for _, v := range s.Viewers {
			if !v.List.Open && v.List.Err == "" {
				closed = true
			}
			for _, c := range v.List.Comments {
				if c.Deleted && len(c.Replies) > 0 {
					placeholder = true
				}
				if c.Held {
					held = true
				}
			}
		}
	}
	if !placeholder || !held || !closed {
		t.Fatalf("the scenario showed placeholder %t, held %t, closed %t; want all three", placeholder, held, closed)
	}
	if len(worldEvents["reporter"]) == 0 {
		t.Fatal("the history holds no event")
	}
}

// parityScreener answers by a marker word in the text.
type parityScreener struct{}

func (parityScreener) Screen(_ context.Context, text string) (moderation.Result, error) {
	switch {
	case strings.Contains(text, "HOLDME"):
		return moderation.Result{}, fmt.Errorf("provider down")
	case strings.Contains(text, "REJECTME"):
		return moderation.Result{Model: "test-model", Scores: map[string]float64{"hate": 0.95}}, nil
	case strings.Contains(text, "BORDERME"):
		return moderation.Result{Model: "test-model", Scores: map[string]float64{"hate": 0.5}}, nil
	}
	return moderation.Result{Model: "test-model", Scores: map[string]float64{"hate": 0.01}}, nil
}

// commentRunner is one side of the comparison.
type commentRunner struct {
	label    string
	reports  *service.ReportService
	votes    *service.VotingService
	comments *service.CommentService
	timeline *service.TimelineService
	people   map[string]actor
}

// commentSnap is one comment as a viewer is shown it, its id replaced by the
// step key that made it and its time left out.
type commentSnap struct {
	Key                               string
	Author, AuthorKind, ReplyToAuthor string
	IsOwn, IsReporter, CanDelete      bool
	ViewerLiked, ViewerFlagged        bool
	Deleted, Removed, Hidden, Held    bool
	Likes, ReplyCount                 int
	Words                             string
	Replies                           []commentSnap
}

// listSnap is one CommentList answer, or the error it gave.
type listSnap struct {
	Err                  string
	Comments             []commentSnap
	Count                int
	Open, More, ReadOnly bool
	NextAfter            string
}

// nearbySnap is the comment part of a viewer's Nearby view of the report.
type nearbySnap struct {
	Found         bool
	CommentCount  int
	ViewerFollows bool
	CommentsOpen  bool
}

type viewerSnap struct {
	List    listSnap
	Replies listSnap
	Nearby  nearbySnap
}

// commentStep is everything observed after one step.
type commentStep struct {
	Label   string
	Err     string
	Likes   string
	Viewers map[string]viewerSnap
}

// eventSnap is one history line without its time.
type eventSnap struct {
	Kind  service.TimelineKind
	Tone  string
	Text  string
	Yours bool
}

// commentErrName turns an error into a comparable word.
func commentErrName(err error) string {
	var rej service.CommentRejectedError
	switch {
	case err == nil:
		return ""
	case errors.As(err, &rej):
		return "rejected:" + string(rej.Reason)
	case errors.Is(err, service.ErrCommentsClosed):
		return "ErrCommentsClosed"
	case errors.Is(err, service.ErrCommentNeedsUsername):
		return "ErrCommentNeedsUsername"
	case errors.Is(err, service.ErrCommentGone):
		return "ErrCommentGone"
	case errors.Is(err, service.ErrCommentNotYours):
		return "ErrCommentNotYours"
	case errors.Is(err, service.ErrReportNotFound):
		return "ErrReportNotFound"
	}
	return err.Error()
}

// commentScenario runs the script on one side and returns every step's
// observations and the final history of the reporter and A.
func commentScenario(t *testing.T, r commentRunner) ([]commentStep, map[string][]eventSnap) {
	t.Helper()
	ctx := context.Background()
	p := r.people
	keys := map[int64]string{}
	ids := map[string]int64{}
	var out []commentStep

	posted, err := r.reports.SubmitChecked(ctx, p["reporter"].session, p["reporter"].account, service.SubmitInput{
		Category: service.CategoryFlood, Severity: service.SeverityMedium,
		Description: "Water is knee deep across the lane near the market",
		Latitude:    p["reporter"].lat, Longitude: p["reporter"].lon,
	})
	if err != nil {
		t.Fatalf("%s: SubmitChecked: %v", r.label, err)
	}
	report := posted.Report.ID

	snapComment := func(c service.CommentView) commentSnap {
		var conv func(c service.CommentView) commentSnap
		conv = func(c service.CommentView) commentSnap {
			key, ok := keys[c.ID]
			if !ok {
				key = "unknown"
			}
			s := commentSnap{
				Key: key, Author: c.Author, AuthorKind: c.AuthorKind, ReplyToAuthor: c.ReplyToAuthor,
				IsOwn: c.IsOwn, IsReporter: c.IsReporter, CanDelete: c.CanDelete,
				ViewerLiked: c.ViewerLiked, ViewerFlagged: c.ViewerFlagged,
				Deleted: c.Deleted, Removed: c.Removed, Hidden: c.Hidden, Held: c.Held,
				Likes: c.Likes, ReplyCount: c.ReplyCount, Words: c.Words,
			}
			for _, rep := range c.Replies {
				s.Replies = append(s.Replies, conv(rep))
			}
			return s
		}
		return conv(c)
	}
	snapList := func(l service.CommentList, err error) listSnap {
		if err != nil {
			return listSnap{Err: commentErrName(err)}
		}
		s := listSnap{Count: l.Count, Open: l.Open, More: l.More, ReadOnly: l.ReadOnly}
		if l.NextAfter != 0 {
			s.NextAfter = keys[l.NextAfter]
		}
		for _, c := range l.Comments {
			s.Comments = append(s.Comments, snapComment(c))
		}
		return s
	}
	observe := func(label string, err error, likes string) {
		res := commentStep{Label: label, Err: commentErrName(err), Likes: likes, Viewers: map[string]viewerSnap{}}
		viewers := map[string]int64{"reporter": p["reporter"].account, "A": p["A"].account, "E": p["E"].account, "viewer 0": 0}
		for name, acct := range viewers {
			var v viewerSnap
			v.List = snapList(r.comments.List(ctx, report, acct, 0))
			v.Replies = snapList(r.comments.ListReplies(ctx, report, acct, ids["a-root"], 0))
			views, err := r.reports.Nearby(ctx, service.NearbyQuery{
				Latitude: p["reporter"].lat, Longitude: p["reporter"].lon, RadiusKm: 2, ViewerAccountID: acct, All: true,
			})
			if err != nil {
				t.Fatalf("%s: Nearby for %s after %s: %v", r.label, name, label, err)
			}
			for _, rv := range views {
				if rv.ID == report {
					v.Nearby = nearbySnap{Found: true, CommentCount: rv.CommentCount, ViewerFollows: rv.ViewerFollows, CommentsOpen: rv.CommentsOpen}
				}
			}
			res.Viewers[name] = v
		}
		out = append(out, res)
	}
	post := func(key, who, words, replyTo string, hasUsername bool) {
		in := service.CommentInput{ReportID: report, AccountID: p[who].account, HasUsername: hasUsername, Words: words}
		if replyTo != "" {
			id, ok := ids[replyTo]
			if !ok {
				id = 999_999_999
			}
			in.ReplyTo = &id
		}
		view, err := r.comments.Post(ctx, in)
		if err == nil {
			keys[view.ID] = key
			ids[key] = view.ID
		}
		observe("post "+key, err, "")
	}
	like := func(label, who, key string, on bool) {
		var st service.LikeState
		var err error
		if on {
			st, err = r.comments.Like(ctx, ids[key], p[who].account)
		} else {
			st, err = r.comments.Unlike(ctx, ids[key], p[who].account)
		}
		observe(label, err, fmt.Sprintf("%d %t", st.Likes, st.ViewerLiked))
	}
	del := func(label, who, key string) {
		id, ok := ids[key]
		if !ok {
			id = 999_999_999
		}
		observe(label, r.comments.Delete(ctx, id, p[who].account), "")
	}

	// 1. The reporter's report, before any comment.
	observe("report posted", nil, "")
	// 2. A posts a root.
	post("a-root", "A", "Water is at the second step of the temple", "", true)
	// 3. B replies to it.
	post("b-reply", "B", "@par_bank Same on our side", "a-root", true)
	// 4. C replies to B's reply: it joins A's thread and names B.
	post("c-reply", "C", "@par_shelter Thank you, moving up now", "b-reply", true)
	// 5. The reporter posts a root.
	post("r-root", "reporter", "Still rising here, please stay off the lane", "", true)
	// 6. The account with no username: refused when it says so, and listed as
	// a new member when the caller vouches for it.
	post("n-refused", "N", "Is the bus stand dry?", "", false)
	post("n-root", "N", "Is the bus stand dry?", "", true)
	// 7. E posts a comment the check cannot finish: held, seen by E alone.
	post("e-held", "E", "HOLDME the water is near the school", "", true)
	// 8. A borderline comment is kept and shown.
	post("a-border", "A", "BORDERME the lane is a mess", "", true)
	// 9. A refused comment changes nothing.
	post("b-refused", "B", "REJECTME this is refused", "", true)
	// 10. Likes, a double like and an unlike.
	like("reporter likes a-root", "reporter", "a-root", true)
	like("reporter likes a-root again", "reporter", "a-root", true)
	like("A likes b-reply", "A", "b-reply", true)
	like("E likes a-root", "E", "a-root", true)
	like("E unlikes a-root", "E", "a-root", false)
	like("E unlikes a-root again", "E", "a-root", false)
	like("A likes e-held", "A", "e-held", true)
	// 11. B deletes the reply.
	del("B deletes b-reply", "B", "b-reply")
	// 12. A deletes the root that still has a shown reply: a placeholder.
	del("A deletes a-root", "A", "a-root")
	// 13. Someone else's comment, an unknown id and a second delete.
	del("E deletes r-root", "E", "r-root")
	del("A deletes an unknown comment", "A", "missing")
	del("A deletes a-root again", "A", "a-root")
	like("reporter likes the deleted a-root", "reporter", "a-root", true)
	// 14. A reply to the deleted root.
	post("r-reply", "reporter", "@par_bank Are you safe?", "a-root", true)
	// 15. The reporter resolves; then a post, a like, a list and a delete.
	_, err = r.votes.CastVote(ctx, service.CastVoteInput{
		ReportID: report, AccountID: p["reporter"].account, Kind: service.VoteKindResolution,
		Value: service.VoteResolve, LocationMissing: true,
	})
	observe("reporter resolves", err, "")
	post("c-closed", "C", "Is it over?", "", true)
	like("A likes r-root after the end", "A", "r-root", true)
	del("reporter deletes r-root after the end", "reporter", "r-root")

	events := map[string][]eventSnap{}
	for _, name := range []string{"reporter", "A"} {
		evs, err := r.timeline.Timeline(ctx, report, p[name].account)
		if err != nil {
			t.Fatalf("%s: Timeline for %s: %v", r.label, name, err)
		}
		for _, e := range evs {
			events[name] = append(events[name], eventSnap{Kind: e.Kind, Tone: e.Tone, Text: e.Text, Yours: e.Yours})
		}
	}
	return out, events
}
