package api

import (
	"net/http"

	"pinalert/internal/account"
	"pinalert/internal/api/handlers"
)

// viewOnlyOpenWrites are the writes of the gated group that stay open to a
// moderator account (owner 2026-11-24, quick 261124-v8n). Everything else that
// is not a GET or a HEAD is refused for such an account, so a route added later
// is refused by default until it is listed here on purpose.
//
//   - /api/me/consent and /api/me/first-run-done: the first time flow.
//   - /api/me/profile: the name write. The handler itself refuses a username
//     or a home area from a moderator account with the same answer.
//   - /auth/logout, /api/me/logout-all and /api/me/delete: Log out, Log out of
//     all devices and Delete account.
//   - /api/updates/read: marking the bell's own rows read, part of reading.
//   - /api/updates/dismiss: removing one of the bell's own rows (the x), the same
//     kind of housekeeping, seen by nobody else (quick 261207-mbh).
//   - /api/updates/clear: Clear all in the bell, the same housekeeping for many rows.
//   - /api/me/push/status and /api/me/push/unsubscribe: asking whether this
//     device is registered, and taking it off. Neither adds anything; push
//     subscribe and the alert distance stay refused.
//
// The moderator routes (/api/moderation/...) are a group of their own behind
// requireModerator and never pass through this middleware. Low data and the
// look (light or dark) are choices kept in the browser, with no write here.
var viewOnlyOpenWrites = map[string]struct{}{
	"/api/me/consent":          {},
	"/api/me/first-run-done":   {},
	"/api/me/profile":          {},
	"/auth/logout":             {},
	"/api/me/logout-all":       {},
	"/api/me/delete":           {},
	"/api/updates/read":        {},
	"/api/updates/dismiss":     {},
	"/api/updates/clear":       {},
	"/api/me/push/status":      {},
	"/api/me/push/unsubscribe": {},
}

// refuseViewOnlyWrites is the one gate of a moderator account's writes (quick
// 261124-v8n). It runs inside the gated group, after requireVerifiedAccount
// (which put the account and its ListedModerator mark in the context) and
// before every per route rate limit, so a refused write spends no token.
//
// GET and HEAD always pass: reading stays open. For any other method an account
// that is a moderator under service.IsModerator (account.Account.ListedModerator,
// worked out by the gate from its own lookup, never from the request) gets
// handlers.WriteViewOnly unless the exact path is in viewOnlyOpenWrites. Every
// other account passes unchanged.
func refuseViewOnlyWrites(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			next.ServeHTTP(w, r)
			return
		}
		acc, ok := account.FromContext(r.Context())
		if !ok || !acc.ListedModerator {
			next.ServeHTTP(w, r)
			return
		}
		if _, open := viewOnlyOpenWrites[r.URL.Path]; open {
			next.ServeHTTP(w, r)
			return
		}
		handlers.WriteViewOnly(w)
	})
}
