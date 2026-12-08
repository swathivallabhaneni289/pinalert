// reviewask.go is the HTTP surface of the author's box of quick 261118-rz6: why
// one's own removed report was removed, and Ask for review. Every rule lives in
// service.ReviewAskService. The routes are gated like the flag route, and a
// cross site POST carries no session cookie (DEC-L, SameSite=Lax).

package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"pinalert/internal/account"
	"pinalert/internal/service"
)

// maxReviewAskBodyBytes caps the ask body: a note of 200 characters of four
// bytes each, or of six byte JSON escapes, fits well inside 2 KiB.
const maxReviewAskBodyBytes = 2048

// ReviewAskRequest is the body of an ask for review: an optional note for the
// moderators, at most 200 characters after trimming. The note is stored as
// plain text, only moderators see it, and it is never sent to the text check.
type ReviewAskRequest struct {
	Note string `json:"note,omitempty" maxLength:"200" example:"The road really was flooded, I took the photo myself."`
}

// ReviewAskResponse is the author's box: the Why line, absent when the removal
// has no recorded reason, and the state. It never names who flagged, how many
// flagged, from where, or the moderator.
//
// Amended 2026-11-20 (quick 261120-w7m, owner on the Phase 4 flag check: show
// which report it is): the state in_review answers the author of a report
// under review, and every answer carries the author's own report: its whole
// text, the page's category and severity words, the coarse area when one is
// stored and when it was posted, in the server's words. Only the author is
// ever answered, so only the author sees these.
type ReviewAskResponse struct {
	Why   string `json:"why,omitempty" example:"Why: False"`
	State string `json:"state" enums:"in_review,can_ask,asked,no_asks_left" example:"can_ask"`
	// Text is the report's whole description.
	Text string `json:"text" example:"Water over the bridge near the market"`
	// Category is the page's own category word.
	Category string `json:"category" example:"Flood"`
	// Severity is the severity word.
	Severity string `json:"severity" example:"Critical"`
	// Area is the report's stored coarse area name, absent when none is
	// stored. It never holds a road, a house number or a postcode.
	Area string `json:"area,omitempty" example:"Benz Circle"`
	// Posted is when the report was posted, in the app's short words.
	Posted string `json:"posted" example:"Posted 2 hours ago"`
	// ModeratorMessage is a moderator's own words for the person who posted
	// the report, written on its removal or on keeping it removed. It is shown
	// only to that person, marked as from a moderator, never carries a
	// moderator's name and is never in a phone note. Absent while the report
	// is in review and when there is none.
	ModeratorMessage string `json:"moderator_message,omitempty" example:"Please say which road is flooded."`

	// Amended 2026-12-08 (owner: "i think this should whatever the details
	// are there while its posted", then "yes" to the report shown the way it
	// looks on the map): what the report's map card shows, for its author
	// only, so the box draws the report as that card.

	// CategoryKey is the closed category value the card's icon is drawn from.
	CategoryKey string `json:"category_key" enums:"flood,earthquake,fire,storm_cyclone,road_blocked,power_outage,shelter_open,traffic,rescue_needed,other" example:"flood"`
	// SeverityLevel is the closed severity value the card's tag and colours
	// are drawn from.
	SeverityLevel string `json:"severity_level" enums:"low,medium,critical" example:"critical"`
	// When is how long ago the report was posted, in the app's short words,
	// as the card's "{Category} · {when}" line reads.
	When string `json:"when" example:"2 hours ago"`
	// Name is the author's own display name, absent when they have none.
	Name string `json:"name,omitempty" example:"Ravi M"`
	// Username is the author's own username, absent when they have none.
	Username string `json:"username,omitempty" example:"ravi_m"`
	// ConfirmedText is the report's confirmed count as the trust object's
	// confirmed_text shows it: distinct places, 0 to 99, then 99+.
	ConfirmedText string `json:"confirmed_text" example:"3"`
	// DisputedText is the report's disputed count, with the same rule.
	DisputedText string `json:"disputed_text" example:"0"`
}

// reviewAskCategoryKey is the closed category value, other for anything
// outside the set, as the page's category word falls back.
func reviewAskCategoryKey(c service.Category) string {
	if _, ok := categoryLabels[c]; ok {
		return string(c)
	}
	return string(service.CategoryOther)
}

func reviewAskWire(box service.ReviewAskBox, now time.Time) ReviewAskResponse {
	return ReviewAskResponse{
		Why:              box.Why,
		State:            string(box.State),
		Text:             box.Report.Text,
		Category:         updateCategoryWord(box.Report.Category),
		Severity:         updateSeverityWord(box.Report.Severity),
		Area:             box.Report.Area,
		Posted:           "Posted " + profileRelativeTime(box.Report.CreatedAt, now),
		ModeratorMessage: box.ModeratorMessage,
		CategoryKey:      reviewAskCategoryKey(box.Report.Category),
		SeverityLevel:    updateSeverityLevel(box.Report.Severity),
		When:             profileRelativeTime(box.Report.CreatedAt, now),
		Name:             box.Report.AuthorName,
		Username:         box.Report.AuthorUsername,
		ConfirmedText:    box.Report.ConfirmedText,
		DisputedText:     box.Report.DisputedText,
	}
}

// reviewAskNotFound answers every report the caller may not ask about with the
// same 404, so nothing about it is revealed.
func reviewAskNotFound(w http.ResponseWriter) {
	writeFieldError(w, http.StatusNotFound, "report", service.FlagNotFoundMessage)
}

// ReviewAskState produces the handler of GET /reports/{id}/review-ask.
//
// @Summary Read the box of your own removed or under review report
// @Description For the author of a removed report: why it was removed (absent when no reason was recorded)
// @Description and whether they can ask a moderator to review it. A report can be asked about 3 times in
// @Description total, one at a time. For the author of a report hidden while a moderator reviews it: the
// @Description state in_review, with no Why and no ask. Every answer carries the author's own report: its
// @Description text, category, severity, coarse area (absent when none is stored) and when it was posted,
// @Description and what its map card shows: the closed category and severity values, the author's own
// @Description display name and username, and the confirmed and disputed counts as the trust object counts them.
// @Description It never names who flagged, how many flagged, from where, or the moderator. Any report that is
// @Description not the caller's own removed or under review report gets 404 with nothing revealed. Requires
// @Description a session verified by email; an unverified caller receives 401.
// @Tags reports
// @Produce json
// @Param id path int true "Report id"
// @Success 200 {object} ReviewAskResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /reports/{id}/review-ask [get]
func ReviewAskState(svc *service.ReviewAskService) http.HandlerFunc {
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
		box, err := svc.State(r.Context(), acc.ID, reportID)
		if err != nil {
			if errors.Is(err, service.ErrReportNotFound) {
				reviewAskNotFound(w)
				return
			}
			log.Printf("handlers: ReviewAskState: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, reviewAskWire(box, time.Now()))
	}
}

// ReviewAskCreate produces the handler of POST /reports/{id}/review-ask.
//
// @Summary Ask a moderator to review your own removed report
// @Description For the author of a removed report: asks a moderator to look again, with an optional note of at
// @Description most 200 characters that only moderators see. The note is never sent to the text check. A report
// @Description can be asked about 3 times in total, one at a time: an ask while one is open, or after 3, gets 409.
// @Description A moderator answers by restoring the report or keeping it removed, and the author is told in the
// @Description bell. Any report that is not the caller's own removed report gets 404 with nothing revealed.
// @Description Requires a session verified by email; an unverified caller receives 401.
// @Tags reports
// @Accept json
// @Produce json
// @Param id path int true "Report id"
// @Param body body ReviewAskRequest true "An optional note for the moderators"
// @Success 201 {object} ReviewAskResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /reports/{id}/review-ask [post]
func ReviewAskCreate(svc *service.ReviewAskService) http.HandlerFunc {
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
		r.Body = http.MaxBytesReader(w, r.Body, maxReviewAskBodyBytes)
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		var req ReviewAskRequest
		if err := dec.Decode(&req); err != nil {
			writeFieldError(w, http.StatusBadRequest, "body", "Request body is missing or malformed.")
			return
		}
		box, err := svc.Ask(r.Context(), acc.ID, reportID, req.Note)
		if err != nil {
			var ve service.ValidationError
			switch {
			case errors.As(err, &ve):
				writeFieldError(w, http.StatusBadRequest, ve.Field, ve.Message)
			case errors.Is(err, service.ErrReportNotFound):
				reviewAskNotFound(w)
			case errors.Is(err, service.ErrReviewAskOpen):
				writeFieldError(w, http.StatusConflict, "report", service.ReviewAskOpenMessage)
			case errors.Is(err, service.ErrReviewAskNoneLeft):
				writeFieldError(w, http.StatusConflict, "report", service.ReviewAskNoneLeftMessage)
			default:
				// The note is never logged: only the error, which carries none.
				log.Printf("handlers: ReviewAskCreate: report %d: %v", reportID, err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusCreated, reviewAskWire(box, time.Now()))
	}
}
