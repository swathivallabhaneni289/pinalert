// people_search.go serves GET /api/people?q=, the people half of the Nearby
// search box (quick 261130-w8x, owner 2026-11-30: "i think we should let
// people also use that search bar on the mainpage to find users also"). The
// route is the collection path, never a literal segment under
// /api/people/{username}, so no username is shadowed.

package handlers

import (
	"errors"
	"log"
	"net/http"

	"pinalert/internal/account"
	"pinalert/internal/service"
)

// PersonMatchResponse is one person found by the search: the username, the
// name and whether the person reads Reliable reporter now. Nothing else.
type PersonMatchResponse struct {
	Username string `json:"username" example:"asha_k"`
	Name     string `json:"name" example:"Asha K"`
	Reliable bool   `json:"reliable" example:"true"`
}

// PeopleSearchResponse is the answer of GET /people. People is never null.
type PeopleSearchResponse struct {
	People []PersonMatchResponse `json:"people"`
}

// SearchPeople produces the handler of GET /people.
//
// @Summary Find people by name or username
// @Description Returns at most 5 people with a public profile whose username starts with q or whose
// @Description name has a word that starts with q: an exact username first, then a username prefix,
// @Description then a name word. A leading @ is ignored and the match ignores case. People with a
// @Description private profile, a deleted account, a username still being checked, or a block either
// @Description way with the caller never appear. Each person has only the username, the name and the
// @Description reliable flag. Requires a session verified by email; an unverified caller receives 401.
// @Tags people
// @Produce json
// @Param q query string true "2 to 40 characters"
// @Success 200 {object} PeopleSearchResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 429 {object} RateLimitResponse "Blocked by a limit, see Retry-After"
// @Header 429 {integer} Retry-After "Whole seconds to wait before trying again"
// @Failure 500 {object} ErrorResponse
// @Router /people [get]
func SearchPeople(people *service.PeopleService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		acc, ok := account.FromContext(r.Context())
		if !ok {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		matches, err := people.Search(r.Context(), acc.ID, r.URL.Query().Get("q"))
		if errors.Is(err, service.ErrPeopleSearchText) {
			writeFieldError(w, http.StatusBadRequest, "q", service.PeopleSearchTextMessage)
			return
		}
		if err != nil {
			log.Printf("handlers: SearchPeople: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		out := PeopleSearchResponse{People: make([]PersonMatchResponse, 0, len(matches))}
		for _, m := range matches {
			out.People = append(out.People, PersonMatchResponse{Username: m.Username, Name: m.Name, Reliable: m.Reliable})
		}
		writeJSON(w, http.StatusOK, out)
	}
}
