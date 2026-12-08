// updates.go is the HTTP surface of in app updates and report mutes (Phase 3.2,
// plan 07): the bell's poll, the read mark, the mute control and the muted list
// of Settings. Every route is in the gated group, so the account is the one the
// gate resolved and no request names an account (DEC-L: a cross site POST
// carries no session cookie, so no CSRF token is needed). Every id comes from
// the gate. No request carries a coordinate and no response carries one, an
// email, a session or account id, a voter cell or a description. Every rule
// lives in service.UpdatesService and service.MuteService; the words of a row are
// all written on the server, so the browser composes no sentence.

package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"pinalert/internal/account"
	"pinalert/internal/service"
)

const (
	// maxUpdatesBodyBytes caps the read mark POST body. A body is one id.
	maxUpdatesBodyBytes = 1024
	// muteNotFoundMessage is the 404 message of mute for a report that does not
	// exist or is not shown in any feed. Both read the same (T-03.2-06).
	muteNotFoundMessage = "This report is no longer available."
)

// UpdateWire is one row of the bell list or of the Updates part. It has no field
// for an account, a session, a voter cell, a coordinate, an email or a
// description, so a row cannot leak what the feed withholds (T-03.2-01).
//
// Amended 2026-11-20 (quick 261120-w7m, owner on the Phase 4 flag check): a row
// about the reader's own report carries that report's first line, category,
// severity and area to its author in every moderation state, held, under review
// and removed included. The author wrote the words, so nothing is withheld from
// them; every other row is as above.
type UpdateWire struct {
	// ID orders the list and is what the read mark sends back as up_to.
	ID int64 `json:"id" example:"41"`
	// Kind is the closed kind of the row.
	Kind string `json:"kind" enums:"reached_live,hidden,resolved,fading,reliable_nearby,comment_on_yours,reply_to_yours,followed_posted,more,own_shown,own_review,own_kept,own_removed,own_restored,own_stays_removed,own_looked_at,own_comment_kept,own_comment_removed,new_follower,comment_liked,own_comment_restored" example:"reached_live"`
	// ReportID is the report the row opens. It is absent for the rolled up row
	// and for a report that is no longer available, so a row never links to a
	// report the reader may not open.
	ReportID *int64 `json:"report_id,omitempty" example:"17"`
	// ReviewReportID is set only on the rows that say the reader's own report
	// was removed or stays removed, while it is still removed: the row opens
	// the reader's box for that report (why it was removed and Ask for
	// review, GET /reports/{id}/review-ask), never the report itself. Absent on
	// every other row. Amended 2026-11-20 (quick 261120-w7m): the row that
	// says the reader's own report is hidden while it is reviewed carries it
	// too, while the report is under review or removed.
	ReviewReportID *int64 `json:"review_report_id,omitempty" example:"17"`
	// Available is false when the report was held, removed or has gone since the
	// update was made.
	Available bool `json:"available" example:"true"`
	// Unread is true until the reader marks the row read.
	Unread bool `json:"unread" example:"true"`
	// Event is line 1: the event words, built on the server.
	Event string `json:"event" example:"Now confirmed"`
	// ReportLine is the first line of the report's text (Q1 owner confirmed
	// 2026-10-18). It is absent for a finished Rescue report, an unavailable
	// report and the rolled up row. It is never the whole description.
	ReportLine string `json:"report_line,omitempty" example:"Water over the bridge"`
	// Category is the page's own category word, empty when unavailable.
	Category string `json:"category" example:"Flood"`
	// Severity is the severity word, empty when unavailable.
	Severity string `json:"severity" example:"Critical"`
	// SeverityLevel is the raw closed value for the severity dot colour.
	SeverityLevel string `json:"severity_level" enums:"low,medium,critical,''" example:"critical"`
	// Area is the report's coarse area name, the short form phone alerts use
	// (quick 261119-sps, owner 2026-11-19). It is absent while no name is
	// known, for an unavailable report, a finished Rescue report, the rolled up
	// row and a row not about one report. It never holds a road, a house number
	// or a postcode.
	Area string `json:"area,omitempty" example:"Benz Circle"`
	// Trust is the trust sentence for the report now, chosen when the list is read.
	Trust string `json:"trust" example:"Confirmed by 3 people at different spots."`
	// When is how long ago, in the app's short words.
	When string `json:"when" example:"12 min ago"`
	// Label is the row's accessible name, built whole on the server (UI-SPEC P32-C8).
	Label string `json:"label" example:"New. Now confirmed. Flood, Critical. Confirmed by 3 people at different spots. 12 minutes ago"`
	// CreatedAt is when the update was written.
	CreatedAt time.Time `json:"created_at"`
	// MoreCount is how many changes the rolled up row stands for. Only that row
	// carries it.
	MoreCount int `json:"more_count,omitempty" example:"4"`
	// ModeratorMessage is a moderator's own words for the person who posted
	// the report or wrote the comment, on a row about a moderator's decision on
	// it. It is shown only to that person, marked as from a moderator, never
	// carries a moderator's name and is never in a phone note. Absent when the
	// decision had none.
	ModeratorMessage string `json:"moderator_message,omitempty" example:"Please say which road is flooded."`
	// Why is the reason a moderator picked when they removed the reader's own
	// comment (quick 261127-qub), in the words of the review box. It is shown
	// only to the comment's writer, never carries a moderator's name and is
	// never in a phone note. Absent on every other row.
	Why string `json:"why,omitempty" example:"Why: Spam"`
	// ProfilePath is set only on a new_follower row (quick 261207-imq): the
	// follower's profile, "/u/" plus their public username. The row opens it
	// instead of a report. Absent on every other row.
	ProfilePath string `json:"profile_path,omitempty" example:"/u/testingg"`
	// CommentID is set on a comment_liked row (quick 261207-niy): the liked
	// comment. The row opens /?report={report_id}&comment={comment_id}, with
	// &thread={thread_id} added when the comment is a reply. Amended 2026-12-08
	// (owner: "i think when we click the notification it shuld open the comment
	// section"): a comment_on_yours or reply_to_yours row carries it too, for
	// the newest comment the row is about that the reader's comment list still
	// shows, and opens the same address. Such a row with none left opens
	// /?report={report_id}&comments=open, the report at its comments. Absent on
	// every other row.
	CommentID *int64 `json:"comment_id,omitempty" example:"88"`
	// ThreadID is set only beside a comment_id that is a reply: the root of its
	// thread. Absent on every other row.
	ThreadID *int64 `json:"thread_id,omitempty" example:"80"`
}

// UpdatesResponse is the answer of GET /updates: the unread count capped at 99
// and the latest 10 rows, newest first.
type UpdatesResponse struct {
	Unread  int          `json:"unread" example:"3"`
	Updates []UpdateWire `json:"updates"`
}

// MarkReadRequest is the body of POST /updates/read: the id of the newest
// update the reader was shown. Only the caller's own rows up to it are marked.
type MarkReadRequest struct {
	UpTo int64 `json:"up_to" example:"41"`
}

// DismissUpdateRequest is the body of POST /updates/dismiss (quick 261207-mbh):
// the id of the row to remove from the bell and its created_at exactly as GET
// /updates sent it. A row raised again since then has a newer created_at and is
// left, so a stale tap never hides news.
type DismissUpdateRequest struct {
	ID        int64     `json:"id" example:"41"`
	CreatedAt time.Time `json:"created_at"`
}

// ClearUpdatesRequest is the body of POST /updates/clear (quick 261207-mbh):
// the largest id the list showed and the created_at of its first (newest) row,
// both exactly as GET /updates sent them. A row that arrived or was raised
// again after the list was drawn is left.
type ClearUpdatesRequest struct {
	UpTo      int64     `json:"up_to" example:"41"`
	CreatedAt time.Time `json:"created_at"`
}

// MutedReportWire is one row of the Muted reports window of Settings. An
// unavailable row carries report_id, available false and the mute time only:
// report_id is always present because Unmute needs it.
type MutedReportWire struct {
	ReportID      int64     `json:"report_id" example:"17"`
	Available     bool      `json:"available" example:"true"`
	Text          string    `json:"text" example:"Water over the bridge"`
	Category      string    `json:"category" example:"Flood"`
	Severity      string    `json:"severity" example:"Critical"`
	SeverityLevel string    `json:"severity_level" enums:"low,medium,critical,''" example:"critical"`
	MutedAt       time.Time `json:"muted_at"`
}

// MutedReportsResponse is the answer of GET /me/muted-reports.
type MutedReportsResponse struct {
	Reports []MutedReportWire `json:"reports"`
}

// relativeTimeLong is profileRelativeTime's rounding in whole words, for the
// accessible name of a row: "just now", "1 minute ago", "12 minutes ago",
// "1 hour ago", "3 hours ago", "1 day ago", "2 days ago" (UI-SPEC P32-C8).
func relativeTimeLong(t, now time.Time) string {
	diff := now.Sub(t)
	if diff < 0 {
		diff = 0
	}
	plural := func(n int, unit string) string {
		if n == 1 {
			return "1 " + unit + " ago"
		}
		return strconv.Itoa(n) + " " + unit + "s ago"
	}
	switch {
	case diff < time.Minute:
		return "just now"
	case diff < time.Hour:
		return plural(max(1, int(diff.Round(time.Minute)/time.Minute)), "minute")
	case diff < 24*time.Hour:
		return plural(max(1, int(diff.Round(time.Hour)/time.Hour)), "hour")
	default:
		return plural(max(1, int(diff.Round(24*time.Hour)/(24*time.Hour))), "day")
	}
}

// sentence ends s with a full stop unless it already ends a sentence, so an
// event line that carries its own final stop is not doubled.
func sentence(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	switch s[len(s)-1] {
	case '.', '!', '?':
		return s
	}
	return s + "."
}

// updateCategoryWord is the page's category word for a closed category, empty
// for the empty category of an unavailable row.
func updateCategoryWord(c service.Category) string {
	if c == "" {
		return ""
	}
	if w, ok := categoryLabels[c]; ok {
		return w
	}
	return categoryLabels[service.CategoryOther]
}

// updateSeverityWord is the severity word, empty for the empty severity of an
// unavailable row.
func updateSeverityWord(s service.Severity) string {
	if s == "" {
		return ""
	}
	return severityWord(s)
}

// updateSeverityLevel is the raw closed severity value for the dot colour, empty
// when there is none. Anything outside the closed set reads low, like the word.
func updateSeverityLevel(s service.Severity) string {
	switch s {
	case "":
		return ""
	case service.SeverityCritical, service.SeverityMedium:
		return string(s)
	default:
		return string(service.SeverityLow)
	}
}

// updateRowLabel is the accessible name of one row (UI-SPEC P32-C8): "New. "
// only when unread, line 1, the report line as its own sentence, "{Category},
// {Severity}.", the trust sentence and the time in full words. A part with no
// words is left out, so an unavailable row and the rolled up row read as their
// one line and their time.
//
// Amended 2026-11-19 (quick 261119-sps): the area follows the category and
// severity in the same sentence, "{Category}, {Severity}, {Area}.". A row with
// no area reads exactly as before, and a row with no category says no area.
func updateRowLabel(item service.UpdateItem, now time.Time) string {
	var parts []string
	if item.Unread {
		parts = append(parts, "New.")
	}
	if s := sentence(item.Event); s != "" {
		parts = append(parts, s)
	}
	follow := item.Kind == service.UpdateFollowedPosted
	if s := sentence(item.ReportLine); s != "" {
		// A follow row's report line is the "{Category}, {Severity}." sentence,
		// so its area joins that sentence.
		if follow && item.Category != "" && item.Area != "" {
			s = strings.TrimSuffix(s, ".") + ", " + item.Area + "."
		}
		parts = append(parts, s)
	}
	// A follow row's report line already is "{Category}, {Severity}." (UI-SPEC
	// 2a), so its label does not say it a second time (review K5, 2026-10-30).
	if item.Category != "" && !follow {
		what := updateCategoryWord(item.Category) + ", " + updateSeverityWord(item.Severity)
		if item.Area != "" {
			what += ", " + item.Area
		}
		parts = append(parts, what+".")
	}
	// Quick 261127-qub: a removed comment's reason, after the category
	// sentence and before the message.
	if s := sentence(item.Why); s != "" {
		parts = append(parts, s)
	}
	// Quick 261127-kn7: the moderator's message, after the category sentence
	// and before the time.
	if item.ModeratorMessage != "" {
		parts = append(parts, sentence(service.ModeratorMessagePrefix+item.ModeratorMessage))
	}
	if s := sentence(item.Trust); s != "" {
		parts = append(parts, s)
	}
	parts = append(parts, relativeTimeLong(item.CreatedAt, now))
	return strings.Join(parts, " ")
}

// updateWire maps one service row to its wire shape. All words come from the
// service row or the page tables; nothing is composed from a request.
func updateWire(item service.UpdateItem, now time.Time) UpdateWire {
	return UpdateWire{
		ID:               item.ID,
		Kind:             string(item.Kind),
		ReportID:         item.ReportID,
		ReviewReportID:   item.ReviewReportID,
		Available:        item.Available,
		Unread:           item.Unread,
		Event:            item.Event,
		ReportLine:       item.ReportLine,
		Category:         updateCategoryWord(item.Category),
		Severity:         updateSeverityWord(item.Severity),
		SeverityLevel:    updateSeverityLevel(item.Severity),
		Area:             item.Area,
		Trust:            item.Trust,
		When:             profileRelativeTime(item.CreatedAt, now),
		Label:            updateRowLabel(item, now),
		CreatedAt:        item.CreatedAt.UTC(),
		MoreCount:        item.MoreCount,
		ModeratorMessage: item.ModeratorMessage,
		Why:              item.Why,
		ProfilePath:      item.ProfilePath,
		CommentID:        item.CommentID,
		ThreadID:         item.ThreadID,
	}
}

// GetUpdates produces the handler of GET /updates.
//
// @Summary Read the bell: the unread count and the latest updates
// @Description Brings the signed in account's updates up to date and answers the unread count,
// @Description capped at 99, and the latest 10 updates, newest first. The poll itself is what
// @Description checks the reports you posted or voted on, so the bell polls this route. It takes
// @Description no parameter and no location. Every sentence is written by the server. A row about
// @Description a report that has ended (faded, resolved, held, removed or gone) is left out of the
// @Description list and of the unread count, and shows again if the report comes back. A Marked
// @Description resolved row stays while its report is resolved or open again, and a row about your
// @Description own report or comment stays in every state, with your own report's first line, type,
// @Description severity and area. A follow note whose person can no longer be named reads as an
// @Description update that is no longer available, with no detail. The answer is never cached. A row about a report carries the
// @Description report's coarse area name when one is known; when none is known yet, the server
// @Description looks it up once, after answering, so it shows on a later read.
// @Description Requires a session verified by email; an unverified caller receives 401.
// @Tags updates
// @Produce json
// @Success 200 {object} UpdatesResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /updates [get]
func GetUpdates(updates *service.UpdatesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		acc, ok := account.FromContext(r.Context())
		if !ok {
			// A route mounted outside the gated group, a programming error.
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		// The poll is the producer (D-04). A failed refresh is logged and the
		// stored list is still worth showing.
		if err := updates.Refresh(r.Context(), acc.ID); err != nil {
			log.Printf("handlers: GetUpdates: refresh: %v", err)
		}
		page, err := updates.List(r.Context(), acc.ID, service.BellListSize)
		if err != nil {
			log.Printf("handlers: GetUpdates: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		now := time.Now()
		resp := UpdatesResponse{Unread: page.Unread, Updates: make([]UpdateWire, 0, len(page.Items))}
		for _, item := range page.Items {
			resp.Updates = append(resp.Updates, updateWire(item, now))
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, resp)
		// Quick 261119-sps: after the answer is written, the area lookups of
		// up to three reports with no name yet start in the background. The
		// answer never waits for them; the name shows on the next poll.
		updates.StartAreaLookups(page.AreaMissing)
	}
}

// MarkUpdatesRead produces the handler of POST /updates/read.
//
// @Summary Mark your updates read up to an id
// @Description Marks the signed in account's own unread updates up to and including up_to as read.
// @Description Send the id of the newest update shown, so an update that arrived after the list
// @Description was drawn stays unread. It changes only your own rows. An up_to below 1 gets 400.
// @Description Requires a session verified by email; an unverified caller receives 401.
// @Tags updates
// @Accept json
// @Produce json
// @Param body body MarkReadRequest true "The id of the newest update shown"
// @Success 204 "Marked read"
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /updates/read [post]
func MarkUpdatesRead(updates *service.UpdatesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		acc, ok := account.FromContext(r.Context())
		if !ok {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxUpdatesBodyBytes)
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		var req MarkReadRequest
		if err := dec.Decode(&req); err != nil {
			writeFieldError(w, http.StatusBadRequest, "body", "Request body is missing or malformed.")
			return
		}

		if _, err := updates.MarkRead(r.Context(), acc.ID, req.UpTo); err != nil {
			var ve service.ValidationError
			if errors.As(err, &ve) {
				writeFieldError(w, http.StatusBadRequest, ve.Field, ve.Message)
				return
			}
			log.Printf("handlers: MarkUpdatesRead: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// DismissUpdate produces the handler of POST /updates/dismiss (quick
// 261207-mbh, owner 2026-12-07: "both"). It answers 204 for every well formed
// body whether or not a row changed, so an id that is not the caller's reads
// exactly like a missing one.
//
// @Summary Remove one update from your bell
// @Description Hides one of the signed in account's own rows from the bell and from My activity
// @Description and marks it read. Send the id and its created_at exactly as GET /updates sent
// @Description them: a row that was raised again after it was shown is left. An id that is not
// @Description yours or no longer exists answers the same 204 and changes nothing. A bad id or
// @Description a missing created_at gets 400.
// @Description Requires a session verified by email; an unverified caller receives 401.
// @Tags updates
// @Accept json
// @Produce json
// @Param body body DismissUpdateRequest true "The id of the update to remove and its created_at"
// @Success 204 "Removed"
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /updates/dismiss [post]
func DismissUpdate(updates *service.UpdatesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		acc, ok := account.FromContext(r.Context())
		if !ok {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxUpdatesBodyBytes)
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		var req DismissUpdateRequest
		if err := dec.Decode(&req); err != nil {
			writeFieldError(w, http.StatusBadRequest, "body", "Request body is missing or malformed.")
			return
		}

		if _, err := updates.Dismiss(r.Context(), acc.ID, req.ID, req.CreatedAt); err != nil {
			var ve service.ValidationError
			if errors.As(err, &ve) {
				writeFieldError(w, http.StatusBadRequest, ve.Field, ve.Message)
				return
			}
			log.Printf("handlers: DismissUpdate: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// ClearUpdates produces the handler of POST /updates/clear (quick 261207-mbh,
// owner 2026-12-07: "both", Clear all in the bell). Like DismissUpdate it
// answers 204 for every well formed body whether or not a row changed.
//
// @Summary Clear your bell
// @Description Hides every one of the signed in account's own rows at or below both values from
// @Description the bell and from My activity and marks them read. Send the largest id the list
// @Description showed as up_to and the created_at of its first row, exactly as GET /updates sent
// @Description them: a row that arrived or was raised again after the list was drawn is left. It
// @Description changes only your own rows and answers 204 whether or not a row changed. An up_to
// @Description below 1 or a missing created_at gets 400.
// @Description Requires a session verified by email; an unverified caller receives 401.
// @Tags updates
// @Accept json
// @Produce json
// @Param body body ClearUpdatesRequest true "The largest id shown and the newest created_at shown"
// @Success 204 "Cleared"
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /updates/clear [post]
func ClearUpdates(updates *service.UpdatesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		acc, ok := account.FromContext(r.Context())
		if !ok {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxUpdatesBodyBytes)
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		var req ClearUpdatesRequest
		if err := dec.Decode(&req); err != nil {
			writeFieldError(w, http.StatusBadRequest, "body", "Request body is missing or malformed.")
			return
		}

		if _, err := updates.Clear(r.Context(), acc.ID, req.UpTo, req.CreatedAt); err != nil {
			var ve service.ValidationError
			if errors.As(err, &ve) {
				writeFieldError(w, http.StatusBadRequest, ve.Field, ve.Message)
				return
			}
			log.Printf("handlers: ClearUpdates: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// MuteReport produces the handler of POST /reports/{id}/mute.
//
// @Summary Turn updates off for a report
// @Description Stops updates about one report for the signed in account only. Nobody else is told,
// @Description and the report itself does not change. Send no body or an empty object. A repeat
// @Description call changes nothing. A report that does not exist, or that is not shown in any
// @Description feed, gets 404.
// @Description Requires a session verified by email; an unverified caller receives 401.
// @Tags reports
// @Accept json
// @Produce json
// @Param id path int true "Report id"
// @Success 204 "Updates are off for this report"
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /reports/{id}/mute [post]
func MuteReport(mutes *service.MuteService) http.HandlerFunc {
	return muteHandler("MuteReport", mutes.Mute)
}

// UnmuteReport produces the handler of POST /reports/{id}/unmute.
//
// @Summary Turn updates back on for a report
// @Description Undoes a mute for the signed in account only. Send no body or an empty object. A
// @Description repeat call changes nothing. It works for a report that has since been held, removed
// @Description or gone, so a mute can always be cleared.
// @Description Requires a session verified by email; an unverified caller receives 401.
// @Tags reports
// @Accept json
// @Produce json
// @Param id path int true "Report id"
// @Success 204 "Updates are on again for this report"
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /reports/{id}/unmute [post]
func UnmuteReport(mutes *service.MuteService) http.HandlerFunc {
	return muteHandler("UnmuteReport", mutes.Unmute)
}

// muteHandler is the one body of mute and unmute: the account from the gate, the
// report id from the path, an empty body, one service call and a 204.
func muteHandler(name string, act func(ctx context.Context, accountID, reportID int64) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		acc, ok := account.FromContext(r.Context())
		if !ok {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		reportID, ok := parseReportID(w, r)
		if !ok {
			return
		}
		if !decodeEmptyBody(w, r) {
			return
		}
		if err := act(r.Context(), acc.ID, reportID); err != nil {
			if errors.Is(err, service.ErrReportNotFound) {
				writeFieldError(w, http.StatusNotFound, "id", muteNotFoundMessage)
				return
			}
			log.Printf("handlers: %s: %v", name, err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// GetMutedReports produces the handler of GET /me/muted-reports.
//
// @Summary List the reports you muted
// @Description Lists the signed in account's muted reports, newest mute first, for the Muted reports
// @Description window of Settings. A report that is held, removed or has gone shows available false
// @Description with no text, category or severity, and still carries report_id so the mute can be
// @Description undone. A finished Rescue report shows no text. The answer is never cached.
// @Description Requires a session verified by email; an unverified caller receives 401.
// @Tags me
// @Produce json
// @Success 200 {object} MutedReportsResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /me/muted-reports [get]
func GetMutedReports(mutes *service.MuteService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		acc, ok := account.FromContext(r.Context())
		if !ok {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		rows, err := mutes.MutedReports(r.Context(), acc.ID)
		if err != nil {
			log.Printf("handlers: GetMutedReports: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		resp := MutedReportsResponse{Reports: make([]MutedReportWire, 0, len(rows))}
		for _, row := range rows {
			wire := MutedReportWire{ReportID: row.ReportID, Available: row.Available, MutedAt: row.MutedAt.UTC()}
			if row.Available {
				wire.Text = row.Text
				wire.Category = updateCategoryWord(service.Category(row.Category))
				wire.Severity = updateSeverityWord(service.Severity(row.Severity))
				wire.SeverityLevel = updateSeverityLevel(service.Severity(row.Severity))
			}
			resp.Reports = append(resp.Reports, wire)
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, resp)
	}
}
