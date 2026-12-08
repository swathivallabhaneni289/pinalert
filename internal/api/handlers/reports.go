// Package handlers implements the HTTP handlers for Pinalert's JSON API.
// Handlers decode/encode only — all validation, expiry computation, and
// geo-math live in internal/service; all SQL lives behind the sqlc-generated
// Querier. This file also declares the public JSON report shape explicitly,
// field by field, so a column added to the store later cannot silently
// start appearing in a response (see 01-RESEARCH.md's Security Domain:
// report read paths must never return session_id).
package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"pinalert/internal/account"
	"pinalert/internal/service"
	"pinalert/internal/session"
)

// maxSubmitBodyBytes caps the POST body so an unbounded request can't be
// used as a cheap denial-of-service vector.
const maxSubmitBodyBytes = 64 * 1024

// Nearby-query radius defaults and bounds (FOUND-03): a single request must
// never be able to demand an arbitrarily wide Haversine evaluation.
const (
	defaultRadiusKm = 10.0
	minRadiusKm     = 0.1
	maxRadiusKm     = 50.0
)

// SubmitReportRequest is the raw JSON shape a client posts to POST
// /api/reports. Every field that the server itself computes (id, geohash,
// created_at, expires_at) is deliberately absent here — decode with
// DisallowUnknownFields so an attempt to set one of them is a loud 400, not
// a silently dropped field. Exported and hand-declared field by field (never
// aliasing a store row) so swag can document it by name and so a column
// added to the store later cannot silently change this contract. Both
// coordinates are pointers so an absent key or a JSON null can be told apart
// from a real 0, the same as CastVoteRequest.
type SubmitReportRequest struct {
	// Category is one of the nine categories a new report can use (internal/service.PostableCategories). rescue_needed was retired on 2026-10-16 and is refused with 400 on the field category.
	Category string `json:"category" enums:"flood,earthquake,fire,storm_cyclone,road_blocked,power_outage,shelter_open,traffic,other" example:"flood"`
	// Severity affects triage ordering only; self-declaring critical never bypasses the provisional-visibility gate (internal/service.Severities).
	Severity string `json:"severity" enums:"low,medium,critical" example:"medium"`
	// Description is a free text account of the report, 10 to 1000 characters after trimming, counted as characters rather than bytes.
	Description string `json:"description" example:"Water rising fast near the market bridge."`
	// Latitude must be between -90 and 90. Required: a post that leaves it out or sends null is refused with 400 on the field latitude.
	Latitude *float64 `json:"latitude" example:"13.0827"`
	// Longitude must be between -180 and 180. Required: a post that leaves it out or sends null is refused with 400 on the field longitude.
	Longitude *float64 `json:"longitude" example:"80.2707"`
	// ShelterCapacityStatus is required when category is shelter_open and forbidden for every other category (internal/service.CapacityStatuses).
	ShelterCapacityStatus *string `json:"shelter_capacity_status,omitempty" enums:"available,limited,full,closed" example:"available"`
	// ShelterHeadcount is optional and only valid alongside category shelter_open.
	ShelterHeadcount *int `json:"shelter_headcount,omitempty" example:"42"`
	// Happening is the optional What is happening pick. It is accepted only with severity critical; with any other severity, or with a value outside the list, the post is refused with 400 on the field happening. A saved report written before this field existed has none and still posts.
	Happening *string `json:"happening,omitempty" enums:"water_rising,people_trapped,fire,building_collapsed,landslide,medical_emergency,other" example:"people_trapped"`
	// Optional retry key: 16 to 64 letters, digits or hyphens. Sending the same key again returns the report already stored instead of storing it twice.
	RequestID *string `json:"request_id,omitempty" minLength:"16" maxLength:"64" example:"5f0c2a9e-8d1b-4c7e-9a33-2b6f1e4d7c10"`
	// Optional, display only: when the device wrote the report, RFC 3339. A value that cannot be read is ignored, a future one is set to the server time and one older than 14 days is set to 14 days before it. It never changes created_at, expires_at, the order or the fade.
	WrittenAt *string `json:"written_at,omitempty" format:"date-time" example:"2026-09-05T10:03:00.000Z"`
	// Optional, sent by the device queue with a saved report: the id, in digits, of the account the report was saved under, the same id the signed in page already shows. When it is present and is not the signed in account the post is refused with 409 on the field expected_account_id and nothing is stored. Leave it out for a fresh post.
	ExpectedAccountID *string `json:"expected_account_id,omitempty" pattern:"^[0-9]+$" example:"42"`
}

// expectedAccountMessage is the 409 message for a saved report posted under an
// account other than the one it was saved under. It names neither account.
const expectedAccountMessage = "This report was saved under a different account than the one signed in now. Sign in to that account to send it."

// ReportResponse is the public JSON shape of a report returned by POST
// /api/reports (the GET /api/reports element shape is FeedReportResponse
// below). Declared field by field rather than reusing any store row type —
// see package doc comment. It never includes session_id (threat register
// T-01-02).
type ReportResponse struct {
	ID int64 `json:"id" example:"42"`
	// rescue_needed appears only on a report stored before 2026-10-16 (internal/service.Categories).
	Category    string  `json:"category" enums:"flood,earthquake,fire,storm_cyclone,road_blocked,power_outage,shelter_open,traffic,rescue_needed,other" example:"flood"`
	Severity    string  `json:"severity" enums:"low,medium,critical" example:"critical"`
	Description string  `json:"description" example:"Water rising fast near the market bridge."`
	Latitude    float64 `json:"latitude" example:"13.0827"`
	Longitude   float64 `json:"longitude" example:"80.2707"`
	Geohash     string  `json:"geohash" example:"tdr1qgzp"`
	// ShelterCapacityStatus is present only for shelter_open reports.
	ShelterCapacityStatus *string `json:"shelter_capacity_status,omitempty" enums:"available,limited,full,closed" example:"available"`
	ShelterHeadcount      *int    `json:"shelter_headcount,omitempty" example:"42"`
	CreatedAt             string  `json:"created_at" example:"2026-09-05T14:03:00.000Z"`
	ExpiresAt             string  `json:"expires_at" example:"2026-09-06T14:03:00.000Z"`
	// DistanceKm is present only in GET /api/reports responses (nil on the report just submitted).
	DistanceKm *float64 `json:"distance_km,omitempty" example:"1.42"`
	// Held is true only when the text check could not finish and the report is not
	// serious, so it is stored but shown in no feed or map until a background check
	// finishes. A published report, borderline text included, carries false. Never omitted.
	Held bool `json:"held" example:"false"`
}

// SubmitReportResponse wraps the single report created by a successful
// POST /api/reports.
type SubmitReportResponse struct {
	Report ReportResponse `json:"report"`
}

// FeedReportResponse is the public JSON shape of a report returned by GET
// /api/reports: the twelve fields ReportResponse also carries, plus the
// read-only fields the resolver and the viewer's own standing contribute (the
// visibility, the view, the history of a finished report and the viewer's own
// vote, resolution and take backs), plus the trust object (D-21).
// Hand-declared field by field, never embedding ReportResponse and never
// aliasing a store row, exactly as this file's package doc comment
// requires: each public JSON shape is declared explicitly so a change to
// one can never silently alter the other. The duplication with
// ReportResponse is deliberate for that same reason.
type FeedReportResponse struct {
	ID int64 `json:"id" example:"42"`
	// rescue_needed appears only on a report stored before 2026-10-16 (internal/service.Categories).
	Category    string  `json:"category" enums:"flood,earthquake,fire,storm_cyclone,road_blocked,power_outage,shelter_open,traffic,rescue_needed,other" example:"flood"`
	Severity    string  `json:"severity" enums:"low,medium,critical" example:"critical"`
	Description string  `json:"description" example:"Water rising fast near the market bridge."`
	Latitude    float64 `json:"latitude" example:"13.0827"`
	Longitude   float64 `json:"longitude" example:"80.2707"`
	Geohash     string  `json:"geohash" example:"tdr1qgzp"`
	// ShelterCapacityStatus is present only for shelter_open reports.
	ShelterCapacityStatus *string `json:"shelter_capacity_status,omitempty" enums:"available,limited,full,closed" example:"available"`
	ShelterHeadcount      *int    `json:"shelter_headcount,omitempty" example:"42"`
	CreatedAt             string  `json:"created_at" example:"2026-09-05T14:03:00.000Z"`
	ExpiresAt             string  `json:"expires_at" example:"2026-09-06T14:03:00.000Z"`
	// True while a confirmation from someone at a new spot would still move expires_at later. The map popup then ends its fade line with unless confirmed again. False for a finished report and once the report has reached the longest life it can have.
	ConfirmExtends bool     `json:"confirm_extends" example:"true"`
	DistanceKm     *float64 `json:"distance_km,omitempty" example:"1.42"`
	// Visibility is the resolver's own answer, serialised verbatim from
	// service.ReportView.Visibility; the client renders it and never
	// recomputes it (TRUST-02, T-02-04). "retracted" is one of the four
	// values of the shared type. It never appears in the active or the
	// disputed view (D-12) and appears only in the past view, where the
	// report is listed as resolved (D-25).
	Visibility string `json:"visibility" enums:"hidden,provisional,live,retracted" example:"live"`
	// VisibilityReason is the resolver's own explanation for Visibility
	// above, from the SAME closed slug set votes.go's CastVoteResponse.Reason
	// declares, so 02-06's display-copy mapping has one contract to key off
	// regardless of which endpoint delivered it.
	VisibilityReason string `json:"visibility_reason" enums:"resolved,critical_bypasses_gates,disputed,awaiting_second_independent_confirmation,confirmed" example:"confirmed"`
	// YourVote is the calling account's own current content vote on this
	// report: confirm, dispute, or null. Deliberately without omitempty,
	// so the key is always present and explicitly null when the caller has
	// no standing content vote. It is viewer-specific, which makes this
	// response uncacheable across callers.
	YourVote *string `json:"your_vote" enums:"confirm,dispute" example:"confirm"`
	// IsOwnReport is true when the calling account submitted this report.
	// 02-05 omits the confirm/dispute controls when true (D-03) rather than
	// rendering a button that will 403. That is a convenience for the client,
	// never the control: service.VotingService.CastVote refuses the
	// self-vote server-side and 02-03b returns 403 for it regardless of
	// what the client renders. Derived from a reporter account id the
	// server looks up and never serialises: this response carries a
	// boolean, never an account id or an email (T-01-02).
	IsOwnReport bool `json:"is_own_report" example:"false"`
	// ReporterProfilePath is the path of the reporter's public profile. It is
	// present only for a reporter who has not blocked you (your own report
	// too, since 2026-12-08), and only while the report is active or disputed. It sits
	// on the row beside is_own_report and never inside trust, so the feed and the
	// vote response still build equal trust objects. Omitted when absent.
	ReporterProfilePath string `json:"reporter_profile_path,omitempty" example:"/u/ravi.k"`
	// ReporterName is the reporter's display name, sent only beside
	// reporter_profile_path and under the same rule, for the card's top line.
	// Display only. Omitted when absent.
	ReporterName string `json:"reporter_name,omitempty" example:"Ravi Kumar"`
	// Trust is the server built trust object the vote response also carries
	// for this report (D-21). It is always present, the same for every
	// viewer, and never contains an identifier.
	Trust TrustResponse `json:"trust"`
	// View is the one tab this report belongs to right now, from the
	// resolver's own answer at the read's clock: active, disputed, resolved
	// (closed by a resolve) or past (ran out its time). The client renders
	// it and never recomputes it.
	View string `json:"view" enums:"active,disputed,resolved,past" example:"active"`
	// History says how a finished report ended. It is null for an active or
	// a disputed report and the key is always present.
	History *HistoryResponse `json:"history"`
	// Approximate is true when the position and the geohash are a blurred
	// point and the description is empty, which is how a finished Rescue
	// report leaves the API (D-23).
	Approximate bool `json:"approximate" example:"false"`
	// YourResolution is the calling account's own standing resolution vote on
	// this report, or null. The key is always present.
	YourResolution *string `json:"your_resolution" enums:"resolve,reopen,unresolve" example:"resolve"`
	// UndosLeft is how many take backs the calling account has left on this
	// report, from 0 to 2.
	UndosLeft int `json:"undos_left" minimum:"0" maximum:"2" example:"2"`
	// Present only when the report was uploaded more than 30 minutes after it was written. Display only: created_at still drives the age and the expiry.
	WrittenAt *string `json:"written_at,omitempty" format:"date-time" example:"2026-09-05T10:03:00.000Z"`
	// ViewerFlagged is true when the calling account has flagged this report.
	// It is viewer specific like your_vote, so it never says who flagged or how
	// many did, and the author's own feed always reads false unless the author
	// flagged it, which the server refuses. It is filled from the one batched
	// extras read, so the feed's round trips stay constant.
	ViewerFlagged bool `json:"viewer_flagged" example:"false"`
	// ViewerFollows is true when the calling account posted this report or voted
	// on it in any way (confirm, dispute, resolve, reopen or unresolve) or has a
	// clear comment on it. It is
	// viewer specific like your_vote, so it never says who else follows or how
	// many do. It is computed from the vote rows the read already holds, so the
	// feed's round trips stay constant. Always present.
	ViewerFollows bool `json:"viewer_follows" example:"true"`
	// ViewerMuted is true when the calling account turned updates off for this
	// report. It is viewer specific, never says who else muted, and is filled
	// from the one batched extras read. Always present.
	ViewerMuted bool `json:"viewer_muted" example:"false"`
	// CommentCount is the number of comments everyone can see on this report, a
	// reply included. A comment still held for a check or deleted is not counted,
	// so every reader gets the same number. It is filled from the one batched
	// extras read, so the feed's round trips stay constant. Always present.
	CommentCount int `json:"comment_count" example:"3"`
	// CommentsOpen is the server's word on whether people may still comment,
	// reply and like on this report: true while it is active or disputed, false
	// once it is resolved, faded or taken down. The client never decides it.
	// Always present.
	CommentsOpen bool `json:"comments_open" example:"true"`
	// ConfirmedByPeople is the server authored Show Confirmed membership: true only
	// for an active report that people at different nearby spots have confirmed
	// (and whose disputes are not a majority). It is not the same as visibility
	// live: a Critical report is shown at once but is confirmed only once people
	// confirm it. The client renders it and never recomputes it (TRUST-02). Always
	// present.
	ConfirmedByPeople bool `json:"confirmed_by_people" example:"true"`
	// KeptByReliableFilter is the server authored membership of the opt in Only
	// Reliable reporters tick: true when the reporter's tag is Reliable reporter
	// or the report is serious (critical, or Rescue needed stored before that
	// category was retired). Only the reader's own tick reads it. It never
	// filters, hides or reorders anything by default. Always present.
	KeptByReliableFilter bool `json:"kept_by_reliable_filter" example:"false"`
	// BeingChecked is true while people in different places have flagged this
	// Critical report and no moderator has looked yet. The report stays shown
	// with a small mark that reads Being checked, and it sends no phone
	// notification until a moderator keeps or removes it. Only a boolean: it
	// never says how many flagged, where from or who. The same for every reader.
	// Always present.
	BeingChecked bool `json:"being_checked" example:"false"`
}

// HistoryResponse is how a finished report ended. State is resolved or
// expired. The other keys are present only where they apply: closed_by and
// closed_text for a resolved report, outcome, outcome_label and lifetime_text
// for one that expired. The server builds every text; the client only shows it.
type HistoryResponse struct {
	State        string `json:"state" enums:"resolved,expired" example:"resolved"`
	At           string `json:"at" example:"2026-09-05T14:03:00.000Z"`
	ClosedBy     string `json:"closed_by,omitempty" enums:"you,poster,people,poster_and_people,you_and_people" example:"poster"`
	ClosedText   string `json:"closed_text,omitempty" example:"Resolved by the poster"`
	Outcome      string `json:"outcome,omitempty" enums:"corroborated,contradicted,unconfirmed,neutral" example:"corroborated"`
	OutcomeLabel string `json:"outcome_label,omitempty" example:"Confirmed by 3 people nearby"`
	LifetimeText string `json:"lifetime_text,omitempty" example:"after 6 hrs"`
}

// RecentResponse is what happened lately when the active tab is empty: how
// many reports near the reader were resolved and how many faded in the last 24
// hours.
type RecentResponse struct {
	Resolved24h int `json:"resolved_24h" example:"2"`
	Expired24h  int `json:"expired_24h" example:"1"`
}

// CutResponse says how complete each group of the past view is. Resolved and
// Expired are true when that group had more than 25 entries kept and the list
// shows the newest 25. ResolvedPartial and ExpiredPartial are separate: true when
// the area had more reports than the server could read for that group, so some
// are not shown even when fewer than 25 are. The open read feeds the resolved
// group only; the expired read feeds both groups.
type CutResponse struct {
	Resolved        bool `json:"resolved" example:"false"`
	Expired         bool `json:"expired" example:"false"`
	ResolvedPartial bool `json:"resolved_partial" example:"false"`
	ExpiredPartial  bool `json:"expired_partial" example:"false"`
}

// FocusResponse answers a report link. Status is ok (report is the report),
// too_old (it ended more than seven days ago) or unavailable (no such report,
// or one no tab lists). Report is null unless status is ok. Not found and every
// unlisted state share the one unavailable word so the answer never reveals
// why.
type FocusResponse struct {
	Status string              `json:"status" enums:"ok,too_old,unavailable" example:"ok"`
	Report *FeedReportResponse `json:"report"`
}

// ReportListResponse wraps what GET /api/reports returns for one view:
// the tab echoed back, the reports of that tab and the optional recent, cut
// and focus objects.
type ReportListResponse struct {
	// View is the tab these reports belong to. resolved is only an alias of
	// past on the way in and is answered as past. all is the Show menu's All:
	// the reports carry their own view word, active or disputed.
	View string `json:"view" enums:"all,active,disputed,past" example:"active"`
	// Reports is never null. The past view lists the resolved group first and
	// then the expired group, each newest first.
	Reports []FeedReportResponse `json:"reports"`
	// Recent is present only on an active or all, unfiltered view with no reports.
	Recent *RecentResponse `json:"recent,omitempty"`
	// Cut is present only on the past view.
	Cut *CutResponse `json:"cut,omitempty"`
	// Focus is present only when the report parameter was sent.
	Focus *FocusResponse `json:"focus,omitempty"`
}

// reportToResponse maps the report SubmitChecked stored, and whether it is
// held, onto the wire shape of POST /api/reports. DistanceKm stays nil.
func reportToResponse(res service.SubmitResult) ReportResponse {
	r := res.Report
	var capacityStatus *string
	if r.ShelterCapacityStatus != nil {
		v := string(*r.ShelterCapacityStatus)
		capacityStatus = &v
	}
	return ReportResponse{
		ID:                    r.ID,
		Category:              string(r.Category),
		Severity:              string(r.Severity),
		Description:           r.Description,
		Latitude:              r.Latitude,
		Longitude:             r.Longitude,
		Geohash:               r.Geohash,
		ShelterCapacityStatus: capacityStatus,
		ShelterHeadcount:      r.ShelterHeadcount,
		CreatedAt:             r.CreatedAt.Format(rfc3339Milli),
		ExpiresAt:             r.ExpiresAt.Format(rfc3339Milli),
		Held:                  res.Held,
	}
}

// reportViewToResponse maps a service.ReportView (a report plus the
// resolver's answer and the viewer's own standing) onto the wire shape
// GET /api/reports returns. YourVote is nil exactly when v.ViewerVote is
// the empty service.VoteValue (no standing content vote); otherwise it
// points at the vote's string value. YourResolution follows the same rule
// for v.ViewerResolution. Deliberately not deduplicated with
// reportToResponse, the same reason FeedReportResponse and ReportResponse
// are declared as two separate structs above.
//
// This is the one function that builds a FeedReportResponse, so the approximate
// guard below covers every path that puts a report on the wire (D-23). The
// service already blanks the description of a blurred report; this is the
// second, independent line of defence.
func reportViewToResponse(v service.ReportView) FeedReportResponse {
	var capacityStatus *string
	if v.ShelterCapacityStatus != nil {
		s := string(*v.ShelterCapacityStatus)
		capacityStatus = &s
	}
	var yourVote *string
	if v.ViewerVote != "" {
		s := string(v.ViewerVote)
		yourVote = &s
	}
	var yourResolution *string
	if v.ViewerResolution != "" {
		s := string(v.ViewerResolution)
		yourResolution = &s
	}
	description := v.Description
	if v.Approximate && description != "" {
		log.Printf("handlers: reportViewToResponse: report %d is approximate but still carried a description; blanked", v.ID)
		description = ""
	}
	// The threshold was already applied by the service; the handler never
	// compares times (D-19).
	var writtenAt *string
	if v.WrittenAt != nil {
		s := v.WrittenAt.UTC().Format(rfc3339Milli)
		writtenAt = &s
	}
	return FeedReportResponse{
		ID:                    v.ID,
		Category:              string(v.Category),
		Severity:              string(v.Severity),
		Description:           description,
		Latitude:              v.Latitude,
		Longitude:             v.Longitude,
		Geohash:               v.Geohash,
		ShelterCapacityStatus: capacityStatus,
		ShelterHeadcount:      v.ShelterHeadcount,
		CreatedAt:             v.CreatedAt.Format(rfc3339Milli),
		ExpiresAt:             v.ExpiresAt.Format(rfc3339Milli),
		ConfirmExtends:        v.ConfirmExtends,
		DistanceKm:            v.DistanceKm,
		Visibility:            string(v.Visibility),
		VisibilityReason:      string(v.VisibilityReason),
		YourVote:              yourVote,
		IsOwnReport:           v.IsOwnReport,
		ReporterProfilePath:   v.ReporterProfilePath,
		ReporterName:          v.ReporterName,
		Trust:                 trustToResponse(v.Trust),
		View:                  string(v.View),
		History:               historyToResponse(v.History),
		Approximate:           v.Approximate,
		YourResolution:        yourResolution,
		UndosLeft:             v.UndosLeft,
		WrittenAt:             writtenAt,
		ViewerFlagged:         v.ViewerFlagged,
		ViewerFollows:         v.ViewerFollows,
		ViewerMuted:           v.ViewerMuted,
		CommentCount:          v.CommentCount,
		CommentsOpen:          v.CommentsOpen,
		ConfirmedByPeople:     v.ConfirmedByPeople,
		KeptByReliableFilter:  v.KeptByReliableFilter,
		BeingChecked:          v.BeingChecked,
	}
}

// parseWrittenAt reads the optional written_at of a submission. Nil and an
// empty string give nil, and so does any value that is not RFC 3339: an
// unreadable value is ignored, never an error (R-05). The fractional seconds
// of toISOString are accepted by time.RFC3339. The result is in UTC.
func parseWrittenAt(s *string) *time.Time {
	if s == nil || *s == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339, *s)
	if err != nil {
		return nil
	}
	t = t.UTC()
	return &t
}

// historyToResponse maps the service's history facts onto the wire object, or
// nil for a report that has none. The time is written in UTC with
// milliseconds, like every other time on the wire.
func historyToResponse(h *service.HistoryFacts) *HistoryResponse {
	if h == nil {
		return nil
	}
	return &HistoryResponse{
		State:        h.State,
		At:           h.At.UTC().Format(rfc3339Milli),
		ClosedBy:     string(h.ClosedBy),
		ClosedText:   h.ClosedText,
		Outcome:      string(h.Outcome),
		OutcomeLabel: h.OutcomeLabel,
		LifetimeText: h.LifetimeText,
	}
}

const rfc3339Milli = "2006-01-02T15:04:05.000Z07:00"

// ErrorDetail names the single input field that failed validation (or
// "body" for a malformed request) and a user-safe message.
type ErrorDetail struct {
	Field   string `json:"field" example:"category"`
	Message string `json:"message" example:"Choose a category to continue."`
}

// ErrorResponse is the JSON shape of every 400 and 500 response this API
// returns. Exported so swag can document it by name.
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// SubmitReport handles POST /api/reports: decode, validate, check the posting
// limits, screen the description and persist under the caller's session id.
// Reaching this handler at all requires a signed in session (an account signed
// in with an email and a password), and the access gate in internal/api/gate.go
// (01.1-04) refuses a caller who is not signed in with 401 before this function ever runs. The
// order is the specification: an optional expected_account_id that is not the
// signed in account is refused with 409 straight after decoding, before
// anything else (WR-W09). A body without a latitude or a longitude, or with
// null for either, is refused with 400 naming the missing field right after
// that account check, so it stores nothing and uses no allowance. Then
// validation (a 400 costs nothing), then the
// IP backstop, the submit attempt bucket and the serious or other allowance (a
// 429 stores nothing), then the text check and insert, giving the allowance
// back on every outcome except a stored report. A ValidationError maps to
// 400 with the offending field named. Directly after validation, a request id
// this account already used answers 200 with the stored report before any limit
// or text check (step 3), and a repeat found only at insert answers 200 too and
// gives its allowance back, so a retry costs nothing (D-19, R-05). A description
// the text check refuses maps
// to 422 on the field description with the one exported message for the reason,
// and nothing is stored. Any other error maps to a generic 500 with the detail
// logged server side only, so database errors never reach a client. A 201 body
// carries held, true when the text check could not finish and the report is
// not serious (D-02).
//
// @Summary Submit a new emergency report
// @Description Creates a location-tagged report under the caller's session. Requires a signed in
// @Description session (an account signed in with an email and a password); a session that is not
// @Description signed in is refused with 401. id, geohash, created_at
// @Description and expires_at are computed server-side and can never be set by the client.
// @Description latitude and longitude are both required. A post that leaves either out or sends null for it is refused with 400 on that field, and nothing is stored.
// @Description The description is checked before anything is stored. Text that looks hateful, like harassment, sexual, or like random characters is refused with 422 naming the problem, and nothing is stored.
// @Description When the check cannot finish in time, a critical report is published at once and checked again in the background; any other report is stored but held off every feed until a background check finishes, and held is true.
// @Description Posting is limited per verified account, with separate allowances for serious reports (critical) and for every other report.
// @Description A blocked post gets 429 with a Retry-After header and stores nothing, and a rejected or failed post does not use the allowance.
// @Description An optional request_id makes a retry safe: a repeated key answers 200 with the stored report and is checked before any limit or text check.
// @Description An optional written_at is display only and never changes created_at or expires_at.
// @Description An optional expected_account_id, sent by the device queue with a saved report, names the account the report was saved under. When it is not the signed in account the post gets 409 on the field expected_account_id before any other check, stores nothing and uses no allowance; the answer names neither account. A post without it is not checked.
// @Description The category rescue_needed is no longer accepted for a new report and is refused with 400 on the field category. Reports already stored with it keep their rules and still appear in GET /api/reports.
// @Tags reports
// @Accept json
// @Produce json
// @Param body body SubmitReportRequest true "Report to submit"
// @Success 201 {object} SubmitReportResponse
// @Success 200 {object} SubmitReportResponse "This retry key was already used: the stored report, nothing stored again"
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse "expected_account_id is not the signed in account; nothing was stored"
// @Failure 422 {object} ErrorResponse "The text check refused the description; nothing was stored"
// @Failure 429 {object} RateLimitResponse "Blocked by a limit, see Retry-After"
// @Header 429 {integer} Retry-After "Whole seconds to wait before trying again"
// @Failure 500 {object} ErrorResponse
// @Router /reports [post]
func SubmitReport(svc *service.ReportService, gate *RateGate) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionID, ok := session.FromContext(r.Context())
		if !ok {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		// The gate already resolved a verified account, so a missing one is a
		// programming error, the same shape NearbyReports uses.
		acc, ok := account.FromContext(r.Context())
		if !ok {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxSubmitBodyBytes)
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()

		var req SubmitReportRequest
		if err := dec.Decode(&req); err != nil {
			writeFieldError(w, http.StatusBadRequest, "body", "Request body is missing or malformed.")
			return
		}

		// Right after decoding: a saved report that names the account it was saved under is
		// refused when that is not the signed in account (WR-W09). Both ways a
		// saved report is posted name it: a send from the device queue, and the
		// form's Edit and resend of a saved row (WR-02). A report typed in the
		// form and posted at once names no account and is not checked, so it is
		// stored under whichever account the cookie holds when it arrives; the
		// check guards saved reports only. It runs before validation, the
		// replay lookup (keyed by the cookie's account) and the limits, so it
		// stores nothing, costs no allowance and is never answered with another
		// account's report. The answer names neither account.
		if req.ExpectedAccountID != nil && *req.ExpectedAccountID != strconv.FormatInt(acc.ID, 10) {
			writeFieldError(w, http.StatusConflict, "expected_account_id", expectedAccountMessage)
			return
		}

		in, err := submitInputFrom(req)
		if err != nil {
			writeSubmitError(w, err)
			return
		}

		if err := service.ValidateSubmitInput(in); err != nil {
			writeSubmitError(w, err)
			return
		}

		// Step 3: a request id this account already used answers 200 with the
		// stored report before any bucket is touched or the text is checked, so a
		// retry after a lost answer costs nothing (D-19, R-05). The account is the
		// verified one from the request context, never the body or the session.
		replay, found, err := svc.FindReplay(r.Context(), acc.ID, in.RequestID)
		if err != nil {
			log.Printf("handlers: SubmitReport: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		if found {
			writeJSON(w, http.StatusOK, SubmitReportResponse{Report: reportToResponse(replay)})
			return
		}

		// Steps 4 and 5: the IP backstop, the submit attempt bucket and the
		// serious or other allowance. The bucket depends on the decoded body, so
		// the gate runs here and never as route middleware (R-04). A repeat found
		// only at insert (two sends racing) answers 200 below and leaves stored
		// false, so the deferred refund gives its allowance back.
		serious := service.ReportMeta{Severity: in.Severity, Category: in.Category}.Serious()
		refund, ok := gate.AdmitReport(w, r, acc.ID, serious)
		if !ok {
			return
		}
		// Every outcome after the reservation except a stored new report gives
		// the allowance back, so a 422, a 400 or a 500 costs nothing. A held 201
		// is stored and keeps its cost.
		stored := false
		defer func() {
			if !stored {
				refund()
			}
		}()

		res, err := svc.SubmitChecked(r.Context(), sessionID, acc.ID, in)
		if err != nil {
			writeSubmitError(w, err)
			return
		}

		if res.Replayed {
			writeJSON(w, http.StatusOK, SubmitReportResponse{Report: reportToResponse(res)})
			return
		}

		stored = true
		writeJSON(w, http.StatusCreated, SubmitReportResponse{Report: reportToResponse(res)})
	}
}

// submitInputFrom converts the decoded body of a report post into the service's
// input. It reads nothing from the request. It refuses only a missing or null
// coordinate, because SubmitInput has no way to hold an absent one; every other
// check is still service.ValidateSubmitInput's. SubmitReport and the Demo's post
// route (demo.go) share it, so a body means the same thing on both (plan 05-10)
// and both refuse with one status, field and sentence.
func submitInputFrom(req SubmitReportRequest) (service.SubmitInput, error) {
	if req.Latitude == nil {
		return service.SubmitInput{}, service.ValidationError{Field: "latitude", Message: "latitude is required."}
	}
	if req.Longitude == nil {
		return service.SubmitInput{}, service.ValidationError{Field: "longitude", Message: "longitude is required."}
	}
	var capacityStatus *service.CapacityStatus
	if req.ShelterCapacityStatus != nil {
		cs := service.CapacityStatus(*req.ShelterCapacityStatus)
		capacityStatus = &cs
	}

	in := service.SubmitInput{
		Category:              service.Category(req.Category),
		Severity:              service.Severity(req.Severity),
		Description:           req.Description,
		Latitude:              *req.Latitude,
		Longitude:             *req.Longitude,
		ShelterCapacityStatus: capacityStatus,
		ShelterHeadcount:      req.ShelterHeadcount,
		WrittenAt:             service.ClampWrittenAt(parseWrittenAt(req.WrittenAt), time.Now().UTC()),
	}
	if req.RequestID != nil {
		in.RequestID = *req.RequestID
	}
	if req.Happening != nil {
		h := service.Happening(*req.Happening)
		in.Happening = &h
	}
	return in, nil
}

// writeSubmitError maps a refusal of the validation or of SubmitChecked onto the
// one answer every report post gives: 422 on the field description for text the
// check refused, 400 naming the field for a validation error, and a generic 500
// with the detail logged server side only for anything else. SubmitReport and
// the Demo's post route share it (plan 05-10).
func writeSubmitError(w http.ResponseWriter, err error) {
	var tr service.TextRejectedError
	if errors.As(err, &tr) {
		writeFieldError(w, http.StatusUnprocessableEntity, "description", service.RejectMessage(tr.Reason))
		return
	}
	var ve service.ValidationError
	if errors.As(err, &ve) {
		writeFieldError(w, http.StatusBadRequest, ve.Field, ve.Message)
		return
	}
	log.Printf("handlers: SubmitReport: %v", err)
	http.Error(w, "internal server error", http.StatusInternalServerError)
}

// NearbyReports handles GET /api/reports: parse lat/lon/radius_km/view/
// category/report (and the older show_disputed) from the query string, run the
// indexed bbox+Haversine reads plus the resolver over them via svc, and return
// the reports of one view nearest-first (the past view newest-first). This is
// the one endpoint that serves the map, the list, the Past tab, the counts for
// an empty Active tab and a report link (01-RESEARCH.md Pattern 3, D-05): there
// is no separate route per tab. Reaching this handler also requires a verified
// session (see SubmitReport's doc comment); the gate refuses an unverified
// reader with 401 before any report data is looked up.
//
// @Summary List the reports near a point for one view: all, active, disputed or past
// @Description Runs the indexed bounding-box prefilter followed by exact Haversine distance,
// @Description then resolves each report fresh via the shared resolver. This single endpoint serves
// @Description the map, the list, the Past tab, the counts for an empty Active tab and a report link;
// @Description there is no separate route per tab.
// @Description all is the Show menu's All: active and disputed reports in one answer, nearest first. Every
// @Description report carries its own view word, so a client that groups by it lists disputed ones last.
// @Description A resolved, expired, held or removed report is never in all.
// @Description The view parameter picks the tab. active (the default) is Live and Provisional reports,
// @Description nearest first. disputed is only reports currently hidden by disputes, replacing the
// @Description default view rather than adding to it; a critical or rescue-needed report stays Live
// @Description however heavily it is disputed, so it appears only in the active view. past is what was
// @Description resolved and what ran out its time in the last seven days, the resolved group first and
// @Description then the expired group, each newest first and cut at 25 with the cut object saying so.
// @Description resolved is accepted as a read only alias of past and answered as past. A resolved
// @Description (retracted) report is never returned by the active or the disputed view; it is listed
// @Description only in the past view, and no past entry changes an active count.
// @Description show_disputed=true still selects the disputed view so old links keep working; sent with
// @Description another view it is refused with 400 on the field view.
// @Description The category parameter keeps one report category in the chosen view and is refused with
// @Description 400 when it is not one of the ten known categories. rescue_needed is still accepted here
// @Description so reports stored before 2026-10-16 can be found.
// @Description The report parameter is a report id from a link. When it is sent the focus object answers
// @Description it: ok with that report even when it lies outside the radius and outside the seven day
// @Description window, too_old when it ended more than seven days ago, or unavailable when there is no such
// @Description report or no tab lists it. Not found and every unlisted state share the one unavailable
// @Description answer. The reports array still holds the reader's own area.
// @Description recent ({resolved_24h, expired_24h}) is present only when the view is active or all, no category
// @Description was sent and there are no reports, so an empty tab can say what happened lately.
// @Description A finished Rescue report never leaves the API exact on the past view or on a link: its
// @Description description is empty, its latitude, longitude and geohash are a blurred point,
// @Description approximate is true and distance_km is measured to that point. A live Rescue report and
// @Description finished Flood, Shelter and Power reports stay exact.
// @Description Every report carries your_vote, your_resolution, undos_left and is_own_report relative to
// @Description the calling verified account. Requires a signed in
// @Description session (an account signed in with an email and a password); a session that is not
// @Description signed in is refused with 401 and receives no report data.
// @Description Every report also carries a trust object: how many people at different nearby spots confirmed and disputed it, counted once per spot and not once per vote.
// @Description lat, lon and radius_km must be finite numbers; NaN is refused with 400 and the name of the parameter.
// @Tags reports
// @Produce json
// @Param lat query number true "Latitude of the query center (required, -90 to 90)"
// @Param lon query number true "Longitude of the query center (required, -180 to 180)"
// @Param radius_km query number false "Search radius in kilometers (defaults to 10, bounded to 0.1-50)" minimum(0.1) maximum(50) default(10)
// @Param view query string false "Which tab to list: active (the default), all, disputed or past. all is active and disputed together. resolved is an alias of past." Enums(all,active,disputed,past,resolved)
// @Param show_disputed query boolean false "Older way to select the disputed view. true selects disputed; with another view it is refused (defaults to false)"
// @Param category query string false "Keep only this report category in the chosen view (default: all)" Enums(flood,earthquake,fire,storm_cyclone,road_blocked,power_outage,shelter_open,traffic,rescue_needed,other)
// @Param report query integer false "A report id from a link; answered in the focus object" minimum(1)
// @Success 200 {object} ReportListResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /reports [get]
func NearbyReports(svc *service.ReportService) http.HandlerFunc {
	return nearbyHandler(svc, func(r *http.Request) (int64, bool) {
		acc, ok := account.FromContext(r.Context())
		if !ok {
			return 0, false
		}
		return acc.ID, true
	}, svc.Nearby)
}

// nearbyReadFunc reads the Live, Provisional and (optionally) Hidden reports
// around a point as service.ReportService.Nearby does.
type nearbyReadFunc func(ctx context.Context, q service.NearbyQuery) ([]service.ReportView, error)

// nearbyHandler is the whole of GET /api/reports: the query parsing, the view
// choice, the reads and the response. NearbyReports calls it with the gate's
// verified account; the Demo's feed route (demo.go) calls it with its world's
// services and the visitor's synthetic account, so the two routes parse the same
// query, refuse it with the same sentences and answer in the same shape (plan
// 05-10). viewer says which account the reads are for and false means there is
// none, which is a programming error and answers 500. nearby is the read of the
// default, disputed and all views.
func nearbyHandler(svc *service.ReportService, viewer func(*http.Request) (int64, bool), nearby nearbyReadFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Reaching this handler at all means the gate already resolved a
		// verified account, so a missing one is a programming error (a
		// route mounted outside the gated group), not a client condition,
		// the same shape SubmitReport uses for a missing session id.
		viewerID, ok := viewer(r)
		if !ok {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		// UAT gap 3 (02-UAT.md, closed by 02-09): this feed response is a
		// personalised, freshness-critical view. It carries your_vote,
		// is_own_report, and a visibility recomputed fresh on every read
		// (service.Resolve), so an uncached-but-cacheable JSON response
		// is eligible for a browser's own heuristic caching, and a fresh
		// fetch() could still be answered from a pre-vote snapshot even on
		// a page that DID re-run its JavaScript after a Back navigation.
		// Set before any query-parameter parsing below, so every exit path
		// from this handler (the 200, every 400 from the validators that
		// follow, and the 500 above) carries it. Cross-reference page.go's
		// DEC-Q header, which applies the same reasoning to the document
		// itself.
		//
		// Deliberately NOT set inside writeJSON: that helper is also called
		// by auth.go's routes, this file's own submit route
		// and error helper, and votes.go's cast-vote route, six call
		// sites across three files nobody examined for this change.
		// Blanket-applying a cache directive there would silently change
		// the response contract of five endpoints whose only stated
		// purpose here is a feed-freshness fix.
		w.Header().Set("Cache-Control", "no-store")

		q := r.URL.Query()

		lat, ok := parseCoordinate(w, q, "lat", -90, 90)
		if !ok {
			return
		}
		lon, ok := parseCoordinate(w, q, "lon", -180, 180)
		if !ok {
			return
		}

		radiusKm := defaultRadiusKm
		if raw := q.Get("radius_km"); raw != "" {
			parsed, err := strconv.ParseFloat(raw, 64)
			// ParseFloat accepts the unsigned words NaN and nan, and NaN
			// passes every < and > range check below, so refuse it here.
			if err != nil || math.IsNaN(parsed) {
				writeFieldError(w, http.StatusBadRequest, "radius_km", "radius_km must be a number.")
				return
			}
			radiusKm = parsed
		}
		if radiusKm < minRadiusKm || radiusKm > maxRadiusKm {
			writeFieldError(w, http.StatusBadRequest, "radius_km",
				"radius_km must be between 0.1 and 50.")
			return
		}

		// The default view is deliberately closed: omitting a parameter must
		// never widen the result, and an unparseable value is rejected rather
		// than silently treated as the default, because silently ignoring a
		// filter the caller asked for is how a user ends up trusting a view
		// that is not the view they requested (D-04, D-17, D-28). All three
		// parameters are checked before the service is reached.
		view, problem := parseFeedView(q)
		if problem != nil {
			writeFieldError(w, http.StatusBadRequest, problem.Field, problem.Message)
			return
		}
		category, problem := parseCategory(q)
		if problem != nil {
			writeFieldError(w, http.StatusBadRequest, problem.Field, problem.Message)
			return
		}
		reportID, hasReport, problem := parseReportParam(q)
		if problem != nil {
			writeFieldError(w, http.StatusBadRequest, problem.Field, problem.Message)
			return
		}

		// ViewerAccountID comes from the gate's context, never from the
		// query string: a client cannot ask what some other account
		// voted, resolved or took back.
		resp := ReportListResponse{View: string(view)}
		var views []service.ReportView
		switch view {
		case service.FeedViewPast:
			page, err := svc.History(r.Context(), service.HistoryQuery{
				Latitude:        lat,
				Longitude:       lon,
				RadiusKm:        radiusKm,
				ViewerAccountID: viewerID,
				Category:        category,
			})
			if err != nil {
				log.Printf("handlers: NearbyReports: %v", err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}
			views = page.Reports
			resp.Cut = &CutResponse{
				Resolved:        page.ResolvedCut,
				Expired:         page.ExpiredCut,
				ResolvedPartial: page.ResolvedPartial,
				ExpiredPartial:  page.ExpiredPartial,
			}
		default:
			found, err := nearby(r.Context(), service.NearbyQuery{
				Latitude:        lat,
				Longitude:       lon,
				RadiusKm:        radiusKm,
				ViewerAccountID: viewerID,
				IncludeDisputed: view == service.FeedViewDisputed,
				All:             view == feedViewAll,
				Category:        category,
			})
			if err != nil {
				log.Printf("handlers: NearbyReports: %v", err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}
			views = found
		}

		// The counts for an empty Active tab (D-12) and an empty All: only the
		// unfiltered active or all view, and only when it came back empty, so a page with
		// reports and every filtered page cost nothing extra.
		if (view == service.FeedViewActive || view == feedViewAll) && category == "" && len(views) == 0 {
			// The reader goes in so a report whose poster the reader blocked is
			// not counted (owner 2026-12-09: "If we blocked it, just keep it
			// hidden. We don't have to see it.").
			counts, err := svc.RecentHistoryCounts(r.Context(), service.RecentQuery{
				Latitude:        lat,
				Longitude:       lon,
				RadiusKm:        radiusKm,
				ViewerAccountID: viewerID,
			})
			if err != nil {
				log.Printf("handlers: NearbyReports: %v", err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}
			resp.Recent = &RecentResponse{Resolved24h: counts.Resolved, Expired24h: counts.Expired}
		}

		// The report link (D-11, D-28): one more read with the same centre
		// and the same gate account.
		if hasReport {
			res, err := svc.Focus(r.Context(), service.FocusQuery{
				ReportID:        reportID,
				Latitude:        lat,
				Longitude:       lon,
				ViewerAccountID: viewerID,
			})
			if err != nil {
				log.Printf("handlers: NearbyReports: %v", err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}
			focus := &FocusResponse{Status: string(res.Status)}
			if res.Status == service.FocusOK && res.View != nil {
				mapped := reportViewToResponse(*res.View)
				focus.Report = &mapped
			}
			resp.Focus = focus
		}

		responses := make([]FeedReportResponse, 0, len(views))
		for _, v := range views {
			responses = append(responses, reportViewToResponse(v))
		}
		resp.Reports = responses
		writeJSON(w, http.StatusOK, resp)
	}
}

// feedViewAll is the request only word for the Show menu's All (D-14). It is a
// read mode of GET /api/reports and not a tab, so it is deliberately not in
// service.FeedViews, whose Valid() other callers rely on to mean the four
// partition words. Every report in an all answer still carries its own view
// word (active or disputed).
const feedViewAll service.FeedView = "all"

// paramProblem names the one query parameter that failed validation and the
// message the 400 carries.
type paramProblem struct {
	Field   string
	Message string
}

// parseFeedView reads the view and the older show_disputed parameter and
// returns the one view they select. Pure and strict: matching is case
// sensitive, a blank value is the same as absent, resolved is a read only alias
// of past, and show_disputed=true is the disputed view and disagrees with any
// other explicit view. show_disputed is read first so a non boolean value keeps
// naming its own field (D-04, D-05, D-28).
func parseFeedView(q url.Values) (service.FeedView, *paramProblem) {
	showDisputed := false
	if raw := q.Get("show_disputed"); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return "", &paramProblem{Field: "show_disputed", Message: "show_disputed must be true or false."}
		}
		showDisputed = parsed
	}

	view := service.FeedViewActive
	explicit := false
	switch raw := q.Get("view"); raw {
	case "":
		// Absent or blank: the default view.
	case "active":
		explicit = true
	case "all":
		view = feedViewAll
		explicit = true
	case "disputed":
		view = service.FeedViewDisputed
		explicit = true
	case "past", "resolved":
		view = service.FeedViewPast
		explicit = true
	default:
		return "", &paramProblem{Field: "view", Message: "view must be all, active, disputed or past."}
	}

	if showDisputed {
		if explicit && view != service.FeedViewDisputed {
			return "", &paramProblem{Field: "view", Message: "view and show_disputed disagree."}
		}
		view = service.FeedViewDisputed
	}
	return view, nil
}

// parseCategory reads the optional category filter: absent or blank means all,
// anything else must be exactly one of service.Categories, rescue_needed
// included, so a report stored before it was retired can still be found.
func parseCategory(q url.Values) (service.Category, *paramProblem) {
	raw := q.Get("category")
	if raw == "" {
		return "", nil
	}
	c := service.Category(raw)
	if !c.Valid() {
		return "", &paramProblem{Field: "category", Message: "category must be one of the report categories."}
	}
	return c, nil
}

// parseReportParam reads the optional report id of a link. It returns the id
// and whether one was sent. Only plain decimal digits that fit an int64 and
// are not zero are a report id.
func parseReportParam(q url.Values) (id int64, sent bool, problem *paramProblem) {
	raw := q.Get("report")
	if raw == "" {
		return 0, false, nil
	}
	bad := &paramProblem{Field: "report", Message: "report must be a report id."}
	for _, ch := range raw {
		if ch < '0' || ch > '9' {
			return 0, false, bad
		}
	}
	parsed, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || parsed < 1 {
		return 0, false, bad
	}
	return parsed, true, nil
}

// parseCoordinate reads and range-checks a required numeric query
// parameter, writing the 400 response itself and returning ok=false on any
// failure so the caller can just early-return.
func parseCoordinate(w http.ResponseWriter, q map[string][]string, name string, min, max float64) (value float64, ok bool) {
	raw := ""
	if vals, present := q[name]; present && len(vals) > 0 {
		raw = vals[0]
	}
	if raw == "" {
		writeFieldError(w, http.StatusBadRequest, name, name+" is required.")
		return 0, false
	}
	parsed, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(parsed) {
		writeFieldError(w, http.StatusBadRequest, name, name+" must be a number.")
		return 0, false
	}
	if parsed < min || parsed > max {
		writeFieldError(w, http.StatusBadRequest, name, name+" is out of range.")
		return 0, false
	}
	return parsed, true
}

func writeFieldError(w http.ResponseWriter, status int, field, message string) {
	writeJSON(w, status, ErrorResponse{Error: ErrorDetail{Field: field, Message: message}})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("handlers: writing JSON response: %v", err)
	}
}
