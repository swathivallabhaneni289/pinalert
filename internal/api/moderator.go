package api

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5"

	"pinalert/internal/account"
	"pinalert/internal/service"
	"pinalert/internal/session"
	sqlcgen "pinalert/internal/store/sqlc"
)

// requireModerator is the gate of the moderator screen and its API (D-08,
// correction 2, T-04-06, T-04-07).
//
// It does its own account lookup and answers http.NotFound (the same bytes as
// chi's default for an unknown route) to every request that is not from a
// listed moderator: a logged out visitor, an unverified session, a verified
// account that is not on the list, and an API path alike. So the routes cannot
// be discovered. It never redirects and never answers 401.
//
// It sits outside requireVerifiedAccount on purpose, because that gate would
// answer an unverified visitor with a 302 or a 401 and so tell them the path
// exists. Its paths are registered with r.Handle, so a wrong method reaches
// this gate instead of chi's 405 with an Allow header.
//
// allowed holds the normalised addresses parsed once at startup from
// MODERATOR_EMAILS. An empty or nil set admits nobody. The email read from the
// store was normalised at sign in, so a plain key lookup is enough.
//
// On a refusal the gate writes nothing but the not found answer: no header of
// its own, and no log line that holds an email, the list or the session id.
func requireModerator(q *sqlcgen.Queries, allowed map[string]struct{}) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sessionID, ok := session.FromContext(r.Context())
			if !ok || q == nil || len(allowed) == 0 {
				http.NotFound(w, r)
				return
			}
			row, err := q.GetAccountBySessionID(r.Context(), sessionID)
			if err != nil {
				if !errors.Is(err, pgx.ErrNoRows) {
					log.Printf("api: requireModerator: looking up account for session: %v", err)
				}
				http.NotFound(w, r)
				return
			}
			// The one moderator rule (quick 261124-m4l), which the sign in
			// answer and the person menu also call. Phase 7.1 revision W1,
			// D-14: a session of an account with no password is signed out
			// (the deploy gap can leave one live), so it gets the same plain
			// not found as an address that is not listed.
			if !service.IsModerator(allowed, row.Email, row.HasPassword) {
				http.NotFound(w, r)
				return
			}
			// The marker is what the moderator handlers check (modGuard), so a
			// handler mounted outside this group refuses every request.
			ctx := account.WithModerator(account.WithAccount(r.Context(), account.Account{ID: row.ID, Email: row.Email, ListedModerator: true}))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// moderatorSignInHome answers whether the account a sign in just bound to
// sessionID should land on the moderator screen (quick 261124-m4l, owner
// 2026-11-24). It is true only when the account is a moderator under the one
// rule, service.IsModerator, and is onboarded under the one predicate the
// first time flow gate uses, so a moderator who has not agreed to the current
// terms or not finished the flow still meets /welcome first: /moderate sits
// outside requireOnboarded on purpose.
//
// It reads the fresh session's own account row, the same query both gates
// read. Any miss or error answers false, so the sign in keeps today's answer
// and never fails; the log line names no email, list or session id.
func moderatorSignInHome(q *sqlcgen.Queries, allowed map[string]struct{}) func(ctx context.Context, sessionID string) bool {
	return func(ctx context.Context, sessionID string) bool {
		if q == nil || len(allowed) == 0 {
			return false
		}
		row, err := q.GetAccountBySessionID(ctx, sessionID)
		if err != nil {
			if !errors.Is(err, pgx.ErrNoRows) {
				log.Printf("api: moderatorSignInHome: looking up account for session: %v", err)
			}
			return false
		}
		acc := accountFromRow(row, allowed)
		return acc.ListedModerator && onboarded(acc)
	}
}
