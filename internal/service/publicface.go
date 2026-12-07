// publicface.go keeps a listed moderator out of every place that names a person
// to others (owner 2026-12-01, quick 261201-jle). Every live account has a
// public profile, with one exception: an account whose email is in
// MODERATOR_EMAILS and that has a password set (the IsModerator rule) has no
// profile page, is never found in people search, is never named in a Followers
// or Following list and never gets a /u/ link, so its username is never shown.
//
// The rule lives in SQL as one argument, moderator_emails, on the seven queries
// that name a person, on the three bell reads that name a new follower (quick
// 261207-imq), on BellRowPeople, which names the people behind a comment, reply
// or like row (quick 261207-niy), and on FolloweeStanding, so a listed moderator's old
// follows end and their posts make no follow note (quick 261202-fal). The
// argument is NULL safe: a nil or empty list hides nobody. PublicFaceQueries
// fills it in on every call, so a service built over it never has to pass the
// list itself.

package service

import (
	"context"
	"sort"

	sqlcgen "pinalert/internal/store/sqlc"
)

// PublicFaceQueries is the generated Queries with the moderator list filled in
// on the queries that name a person. Every other query passes straight
// through. Build it once with HideModerators and give it to every service that
// shows people to others.
type PublicFaceQueries struct {
	*sqlcgen.Queries
	moderators []string
}

// HideModerators wraps q so the listed moderators (the set
// ParseModeratorEmails made) have no public face. A nil or empty set hides
// nobody.
func HideModerators(q *sqlcgen.Queries, moderators map[string]struct{}) *PublicFaceQueries {
	list := make([]string, 0, len(moderators))
	for email := range moderators {
		list = append(list, email)
	}
	sort.Strings(list)
	return &PublicFaceQueries{Queries: q, moderators: list}
}

// GetPersonByUsername reads a person for the profile page and every action
// keyed by a username. A listed moderator returns no row.
func (q *PublicFaceQueries) GetPersonByUsername(ctx context.Context, arg sqlcgen.GetPersonByUsernameParams) (sqlcgen.GetPersonByUsernameRow, error) {
	arg.ModeratorEmails = q.moderators
	return q.Queries.GetPersonByUsername(ctx, arg)
}

// SearchPublicPeople never finds a listed moderator.
func (q *PublicFaceQueries) SearchPublicPeople(ctx context.Context, arg sqlcgen.SearchPublicPeopleParams) ([]sqlcgen.SearchPublicPeopleRow, error) {
	arg.ModeratorEmails = q.moderators
	return q.Queries.SearchPublicPeople(ctx, arg)
}

// FollowersPage never names a listed moderator.
func (q *PublicFaceQueries) FollowersPage(ctx context.Context, arg sqlcgen.FollowersPageParams) ([]sqlcgen.FollowersPageRow, error) {
	arg.ModeratorEmails = q.moderators
	return q.Queries.FollowersPage(ctx, arg)
}

// FollowingPage never names a listed moderator.
func (q *PublicFaceQueries) FollowingPage(ctx context.Context, arg sqlcgen.FollowingPageParams) ([]sqlcgen.FollowingPageRow, error) {
	arg.ModeratorEmails = q.moderators
	return q.Queries.FollowingPage(ctx, arg)
}

// CountNamedFollowers counts the followers FollowersPage can name.
func (q *PublicFaceQueries) CountNamedFollowers(ctx context.Context, arg sqlcgen.CountNamedFollowersParams) (int64, error) {
	arg.ModeratorEmails = q.moderators
	return q.Queries.CountNamedFollowers(ctx, arg)
}

// CountNamedFollowing counts the followed people FollowingPage can name.
func (q *PublicFaceQueries) CountNamedFollowing(ctx context.Context, arg sqlcgen.CountNamedFollowingParams) (int64, error) {
	arg.ModeratorEmails = q.moderators
	return q.Queries.CountNamedFollowing(ctx, arg)
}

// PublicProfilePathsForViewer never gives a listed moderator a /u/ link.
func (q *PublicFaceQueries) PublicProfilePathsForViewer(ctx context.Context, arg sqlcgen.PublicProfilePathsForViewerParams) ([]sqlcgen.PublicProfilePathsForViewerRow, error) {
	arg.ModeratorEmails = q.moderators
	return q.Queries.PublicProfilePathsForViewer(ctx, arg)
}

// UpdatesForAccount never names a listed moderator in a follower row (quick
// 261207-imq).
func (q *PublicFaceQueries) UpdatesForAccount(ctx context.Context, arg sqlcgen.UpdatesForAccountParams) ([]sqlcgen.UpdatesForAccountRow, error) {
	arg.ModeratorEmails = q.moderators
	return q.Queries.UpdatesForAccount(ctx, arg)
}

// CountUpdatesForAccount counts the rows UpdatesForAccount can show.
func (q *PublicFaceQueries) CountUpdatesForAccount(ctx context.Context, arg sqlcgen.CountUpdatesForAccountParams) (int64, error) {
	arg.ModeratorEmails = q.moderators
	return q.Queries.CountUpdatesForAccount(ctx, arg)
}

// UnreadUpdateCount counts the unread rows UpdatesForAccount can show, so the
// bell number never counts a follower row that is hidden.
func (q *PublicFaceQueries) UnreadUpdateCount(ctx context.Context, arg sqlcgen.UnreadUpdateCountParams) (int64, error) {
	arg.ModeratorEmails = q.moderators
	return q.Queries.UnreadUpdateCount(ctx, arg)
}

// BellRowPeople never names a listed moderator behind a comment, reply or like
// row (quick 261207-niy).
func (q *PublicFaceQueries) BellRowPeople(ctx context.Context, arg sqlcgen.BellRowPeopleParams) ([]sqlcgen.BellRowPeopleRow, error) {
	arg.ModeratorEmails = q.moderators
	return q.Queries.BellRowPeople(ctx, arg)
}

// FolloweeStanding says a listed moderator is no longer followable, so the
// follow sweep ends their follows (reason unavailable) and neither the bell step
// nor the push worker makes a follow note for their posts.
func (q *PublicFaceQueries) FolloweeStanding(ctx context.Context, arg sqlcgen.FolloweeStandingParams) ([]sqlcgen.FolloweeStandingRow, error) {
	arg.ModeratorEmails = q.moderators
	return q.Queries.FolloweeStanding(ctx, arg)
}

// Every service that names a person to others takes the wrapper as well as the
// plain Queries, and so do the follow sweep and the push worker.
var (
	_ FollowSweepQuerier = (*PublicFaceQueries)(nil)
	_ PushWorkerQuerier  = (*PublicFaceQueries)(nil)
	_ PeopleQuerier      = (*PublicFaceQueries)(nil)
	_ RatingQuerier      = (*PublicFaceQueries)(nil)
	_ Querier            = (*PublicFaceQueries)(nil)
	_ VotingQuerier      = (*PublicFaceQueries)(nil)
	_ AuthQuerier        = (*PublicFaceQueries)(nil)
	_ UpdatesQuerier     = (*PublicFaceQueries)(nil)
)
