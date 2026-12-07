// people_search.go finds people by name or username for the Nearby search box
// (quick 261130-w8x, owner 2026-11-30: "i think we should let people also use
// that search bar on the mainpage to find users also"). It shows only the
// people whose profile /u/{username} would open for the searcher: every live
// account (all are public since quick 261201-jle) with a username screened
// clear, not deleted, not a listed moderator, not someone who blocked the
// searcher (amended 2026-12-07: a person the searcher blocked is still found)
// (SearchPublicPeople). A match carries the username, the name and the
// Reliable reporter flag and nothing else. Search only reads: it never runs the
// evaluate on touch of Profile, so a search never ends anyone's follows.

package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	sqlcgen "pinalert/internal/store/sqlc"
)

const (
	// PeopleSearchMinRunes and PeopleSearchMaxRunes bound the search text in
	// characters, after the trim, the leading @ and the space collapse.
	PeopleSearchMinRunes = 2
	PeopleSearchMaxRunes = 40
	// PeopleSearchLimit is the most people one search answers.
	PeopleSearchLimit = 5
)

// PeopleSearchTextMessage answers a search text that is too short or too long.
const PeopleSearchTextMessage = "Search text must be between 2 and 40 characters."

// ErrPeopleSearchText is returned for a search text outside 2 to 40 characters.
var ErrPeopleSearchText = errors.New("service: people search text out of range")

// PersonMatch is one person found by Search.
type PersonMatch struct {
	Username string
	Name     string
	Reliable bool
}

// normalisePeopleSearch drops control characters other than spaces (a NUL
// would reach Postgres and fail the query), trims the text, drops one leading
// @, collapses inner spaces and lowercases it.
func normalisePeopleSearch(raw string) string {
	s := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && !unicode.IsSpace(r) {
			return -1
		}
		return r
	}, raw)
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "@")
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

// Search returns at most PeopleSearchLimit people the viewer may find whose
// username starts with the text or whose name has a word that starts with it,
// exact username first, then username prefix, then name. No match is a non
// nil empty list.
func (s *PeopleService) Search(ctx context.Context, viewerID int64, raw string) ([]PersonMatch, error) {
	term := normalisePeopleSearch(raw)
	if n := utf8.RuneCountInString(term); n < PeopleSearchMinRunes || n > PeopleSearchMaxRunes {
		return nil, ErrPeopleSearchText
	}
	rows, err := s.q.SearchPublicPeople(ctx, sqlcgen.SearchPublicPeopleParams{
		ViewerID: viewerID,
		Term:     term,
		RowLimit: PeopleSearchLimit,
	})
	if err != nil {
		return nil, fmt.Errorf("service: Search: reading people: %w", err)
	}
	out := make([]PersonMatch, 0, len(rows))
	if len(rows) == 0 {
		return out, nil
	}
	ids := make([]int64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	signals, err := LoadReporterSignals(ctx, s.q, s.signals, ids, s.now().UTC())
	if err != nil {
		return nil, fmt.Errorf("service: Search: reading the tags: %w", err)
	}
	for _, r := range rows {
		if r.Username == nil {
			continue
		}
		m := PersonMatch{Username: *r.Username, Reliable: signals[r.ID].Tag == ReporterReliable}
		if r.DisplayName != nil {
			m.Name = *r.DisplayName
		}
		out = append(out, m)
	}
	return out, nil
}
