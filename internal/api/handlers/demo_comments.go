// demo_comments.go is the Demo's report page API (quick 261127-03h, owner
// 2026-11-27: "i feel like we should have the comment section also"; Phase 5
// D-01: in the Demo a visitor can do everything a real user can, on pretend
// data). It serves the history "What happened so far" of a report in the
// visit's world, and its comments: the list, a post or a reply, a like, an
// unlike and a delete of the visitor's own comment. A comment's Flag and
// Block, Share and Mute have no Demo route (TestDemoNoFlagOrMuteRoutes).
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
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"pinalert/internal/account"
	"pinalert/internal/demo"
	"pinalert/internal/service"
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

// demoListComments answers GET /demo/api/v/{visit}/reports/{id}/comments
// exactly as GET /api/reports/{id}/comments does, from the world: the real
// ListComments handler, so the after, replies_of and reply_after values and
// the answer are the real ones.
func demoListComments(store *demo.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		world, ok := demoWorld(store, w, r)
		if !ok {
			return
		}
		if err := world.ApplyDue(r.Context()); err != nil {
			log.Printf("handlers: demoListComments: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		ListComments(world.Comments).ServeHTTP(w, asDemoVisitor(r))
	}
}

// demoPostComment answers POST /demo/api/v/{visit}/reports/{id}/comments like
// the real route: strict JSON under the same size cap, the same refusals and
// 201 with the comment. The comment is the visitor's, posted through the
// world. A full world answers 429 on field comment.
func demoPostComment(store *demo.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		world, ok := demoWorld(store, w, r)
		if !ok {
			return
		}
		reportID, ok := parseReportID(w, r)
		if !ok {
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxCommentBodyBytes)
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		var req PostCommentRequest
		if err := dec.Decode(&req); err != nil {
			writeFieldError(w, http.StatusBadRequest, "body", "Request body is missing or malformed.")
			return
		}
		if req.ReplyTo != nil && *req.ReplyTo <= 0 {
			writeFieldError(w, http.StatusBadRequest, "reply_to", "Reply target must be a number.")
			return
		}

		view, err := world.PostComment(r.Context(), reportID, req.Words, req.ReplyTo)
		if err != nil {
			if errors.Is(err, demo.ErrWorldFull) {
				writeFieldError(w, http.StatusTooManyRequests, "comment", demoFullMessage)
				return
			}
			if writeCommentError(w, err) {
				return
			}
			log.Printf("handlers: demoPostComment: report=%d: %v", reportID, err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusCreated, commentResponse(view))
	}
}

// demoCommentAction answers POST /demo/api/v/{visit}/comments/{id}/like,
// unlike or delete like the real route, as the visitor.
func demoCommentAction(store *demo.Store, verb string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		world, ok := demoWorld(store, w, r)
		if !ok {
			return
		}
		commentID, ok := parseCommentID(w, r)
		if !ok {
			return
		}
		var (
			st  service.LikeState
			err error
		)
		switch verb {
		case "like":
			st, err = world.LikeComment(r.Context(), commentID)
		case "unlike":
			st, err = world.UnlikeComment(r.Context(), commentID)
		default:
			err = world.DeleteComment(r.Context(), commentID)
		}
		if err != nil {
			if writeCommentError(w, err) {
				return
			}
			log.Printf("handlers: demoCommentAction: comment=%d %s: %v", commentID, verb, err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		if verb == "delete" {
			writeJSON(w, http.StatusOK, DeleteCommentResponse{Deleted: true})
			return
		}
		writeJSON(w, http.StatusOK, LikeResponse{Likes: st.Likes, ViewerLiked: st.ViewerLiked})
	}
}
