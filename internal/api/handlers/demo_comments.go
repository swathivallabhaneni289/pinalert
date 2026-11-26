// demo_comments.go is the Demo's report page API (quick 261127-03h, owner
// 2026-11-27: "i feel like we should have the comment section also"; Phase 5
// D-01: in the Demo a visitor can do everything a real user can, on pretend
// data). It serves the history "What happened so far" of a report in the
// visit's world.
//
// Each handler finds the world first (demoWorld, so an ended visit answers the
// Demo's own 404 on field visit), applies the neighbour votes that have fallen
// due, and then runs the real handler of the real route over the world's own
// service. The account the real handler reads is the world's one synthetic
// visitor account, set here in the request context and never taken from the
// path, the body or a cookie, the same idea as demoVisitor for the feed. So the
// query parsing, the refusals and the JSON shapes are the real ones, and
// nothing reaches the database or any outside service.
package handlers

import (
	"log"
	"net/http"

	"pinalert/internal/account"
	"pinalert/internal/demo"
)

// demoAccount is the account a Demo report page request runs as: the world's
// synthetic visitor, who has the username demo.VisitorUsername.
func demoAccount() account.Account {
	return account.Account{ID: demo.VisitorAccountID, HasUsername: true}
}

// asDemoVisitor returns r carrying the synthetic visitor account, whatever the
// request says.
func asDemoVisitor(r *http.Request) *http.Request {
	return r.WithContext(account.WithAccount(r.Context(), demoAccount()))
}

// demoTimeline answers GET /demo/api/v/{visit}/reports/{id}/timeline exactly as
// GET /api/reports/{id}/timeline does, from the world. The neighbour votes due
// by now are cast first, so the practice report's history is never behind the
// feed.
func demoTimeline(store *demo.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		world, ok := demoWorld(store, w, r)
		if !ok {
			return
		}
		if err := world.ApplyDue(r.Context()); err != nil {
			log.Printf("handlers: demoTimeline: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		ReportTimeline(world.Timeline).ServeHTTP(w, asDemoVisitor(r))
	}
}
