// moderation.go is the moderator page and API of D-08. Every handler here is
// reached only through requireModerator in internal/api, which puts the
// moderator's account in the request context. There are no swag directives on
// purpose: this is an internal surface and stays out of the public API
// reference (RESEARCH Area B Routes row).

package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"log"
	"net/http"
	"time"

	"pinalert/internal/account"
	"pinalert/internal/service"
)

// ModeratePath is the address of the moderator screen. A listed moderator's
// sign in answers it and the person menu links to it (quick 261124-m4l); the
// router registers the page on it.
const ModeratePath = "/moderate"

// moderateTemplateName is the file executed by ModeratePage.
const moderateTemplateName = "moderate.html.tmpl"

// moderatePageViewModel is exactly what moderate.html.tmpl reads. It carries
// no report text: the lists are filled by script from the JSON API.
type moderatePageViewModel struct {
	AssetVersion string
	Email        string
	Chrome       Chrome
}

// ModeratePage renders the moderator screen shell. It is only reachable
// through requireModerator, so the context always holds the moderator's
// account; a miss is a routing bug and answers 500, like Page.
func ModeratePage(tmpl *template.Template, cfg PageConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Skeptic SK-I03 (2026-10-30): the same marker the moderator API handlers
		// check in modGuard. Without it the page answers what the group answers
		// without it, the plain not found, judged before the method.
		if !account.IsModerator(r.Context()) {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		acc, ok := account.FromContext(r.Context())
		if !ok {
			log.Printf("handlers: ModeratePage: no verified account in request context")
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		vm := moderatePageViewModel{
			AssetVersion: cfg.AssetVersion,
			Email:        acc.Email,
			// Quick 261124-m4l: on this screen the person menu's extra item is
			// the way back to the map, Nearby, in place of Moderator screen.
			Chrome: cfg.Chrome.withDefaults().withMenuBackToMap(),
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if err := tmpl.ExecuteTemplate(w, moderateTemplateName, vm); err != nil {
			log.Printf("handlers: ModeratePage: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
	}
}

// modFlagReasonJSON is one reason of a row's flags, with the dialog label.
type modFlagReasonJSON struct {
	Reason string `json:"reason"`
	Label  string `json:"label"`
	Count  int64  `json:"count"`
}

// modFlagNoteReasonJSON is one reason a noted flag gave, with its label.
type modFlagNoteReasonJSON struct {
	Reason string `json:"reason"`
	Label  string `json:"label"`
}

// modFlagNoteJSON is one open flag that carries a note: the note text and the
// reasons the same flag gave. It names nobody (T-04-04, plan 04-31). The
// screen puts the note on the page as text, never as markup.
type modFlagNoteJSON struct {
	Reasons []modFlagNoteReasonJSON `json:"reasons"`
	Note    string                  `json:"note"`
}

// modFlagsJSON is the open flag total and the per reason counts. Reasons holds
// only the reasons chosen at least once and is never null; a reason counts
// once per flag it appears in. Notes holds the open flags with a note, newest
// first, at most 20, and is never null.
type modFlagsJSON struct {
	Total   int64               `json:"total"`
	Reasons []modFlagReasonJSON `json:"reasons"`
	Notes   []modFlagNoteJSON   `json:"notes"`
}

// modRowJSON is the ModRow of the wire contract. It names no author, flagger,
// email, account or session (T-04-04). Amended 2026-11-26 (owner, quick
// 261126-w3y: "yeah do both"): posted_by and flagged_by name who posted and who
// flagged under the public name rule, on these moderator only routes; still no
// email, account, session or real name.
type modRowJSON struct {
	ID             int64              `json:"id"`
	Category       string             `json:"category"`
	Severity       string             `json:"severity"`
	Description    string             `json:"description"`
	CreatedAt      time.Time          `json:"created_at"`
	ExpiresAt      time.Time          `json:"expires_at"`
	WrittenAt      *time.Time         `json:"written_at,omitempty"`
	Serious        bool               `json:"serious"`
	Moderation     string             `json:"moderation"`
	View           string             `json:"view"`
	VisibilityWord string             `json:"visibility_word,omitempty"`
	Scores         map[string]float64 `json:"scores,omitempty"`
	Model          string             `json:"model,omitempty"`
	Flags          modFlagsJSON       `json:"flags"`
	// RemovedReason is the closed reason of the current removal (spam,
	// abusive, false, dangerous, other, text_check), absent when the report is
	// not removed or has none recorded (quick 261118-rz6).
	RemovedReason string `json:"removed_reason,omitempty"`
	// AskNote is the author's note on an open ask for review, only on a row of
	// the asks list and absent when they wrote none. It names nobody.
	AskNote string `json:"ask_note,omitempty"`
	// BeingChecked is true while flags have the Being checked mark on this
	// serious report, which is still showing (quick 261118-saj). Always present.
	BeingChecked bool `json:"being_checked"`
	// LastActionID is the id of the newest moderator decision on the report, 0
	// when it has none (quick 261124-v8n). The screen sends it back as
	// seen_action with its next decision. Always present.
	LastActionID int64 `json:"last_action_id"`
	// DecidedAction and DecidedBy are that decision's action and the deciding
	// moderator's name, shown on the moderator screen only as "by <name>".
	// Absent when there is no decision; DecidedBy is absent too when the
	// moderator account was deleted.
	DecidedAction string `json:"decided_action,omitempty"`
	DecidedBy     string `json:"decided_by,omitempty"`
	// PostedBy is the shown name of who posted the report, absent for a
	// report with no bound account behind it. FlaggedBy holds the shown names
	// of the newest 20 open flags, newest first, never null; flags.total is
	// the count (quick 261126-w3y).
	PostedBy  string   `json:"posted_by,omitempty"`
	FlaggedBy []string `json:"flagged_by"`
	modPlaceJSON
}

// modPlaceJSON is a report's place on the moderator map (quick 261201-mmp,
// owner 2026-12-01: "if you click the symbol all the flagged reports will be
// shown there"), on the moderator routes only: lat and lon in degrees, and
// approximate true when the point is the centre of an about 1 km cell: a
// report the public cannot see, or an ended Rescue report
// (service.ModerationRow.Latitude). Never more precise than what the
// moderator can already see. The keys are absent, never 0, on a row that has
// no place (HasPlace false).
type modPlaceJSON struct {
	Lat         *float64 `json:"lat,omitempty"`
	Lon         *float64 `json:"lon,omitempty"`
	Approximate bool     `json:"approximate,omitempty"`
}

// modPlaceOf copies a row's place, or nothing when it has none.
func modPlaceOf(r service.ModerationRow) modPlaceJSON {
	if !r.HasPlace {
		return modPlaceJSON{}
	}
	lat, lon := r.Latitude, r.Longitude
	return modPlaceJSON{Lat: &lat, Lon: &lon, Approximate: r.Approximate}
}

// modCountsJSON holds the heading counts, which come from the store's uncapped
// count query and never from the length of a list.
type modCountsJSON struct {
	Asks    int64 `json:"asks"`
	Review  int64 `json:"review"`
	Flagged int64 `json:"flagged"`
	Pending int64 `json:"pending"`
	Removed int64 `json:"removed"`
}

// modQueueJSON is the answer of GET /api/moderation/queue. Asks and Removed
// are quick 261118-rz6: the open asks for review, oldest first, and the
// reports removed in the last 30 days, newest first.
type modQueueJSON struct {
	Asks    []modRowJSON  `json:"asks"`
	Review  []modRowJSON  `json:"review"`
	Flagged []modRowJSON  `json:"flagged"`
	Pending []modRowJSON  `json:"pending"`
	Removed []modRowJSON  `json:"removed"`
	Counts  modCountsJSON `json:"counts"`
}

// modFindJSON is the answer of GET /api/moderation/reports/{id}.
type modFindJSON struct {
	Report modRowJSON `json:"report"`
	Lists  []string   `json:"lists"`
}

// modFlagNotesToJSON copies the noted flags of a report or a comment, never
// nil. A report row and a comment item share it (quick 261130-lqw), so both
// send the same {reasons: [{reason, label}], note} entries.
func modFlagNotesToJSON(notes []service.ModerationFlagNote) []modFlagNoteJSON {
	out := make([]modFlagNoteJSON, 0, len(notes))
	for _, fn := range notes {
		nr := make([]modFlagNoteReasonJSON, 0, len(fn.Reasons))
		for _, x := range fn.Reasons {
			nr = append(nr, modFlagNoteReasonJSON{Reason: string(x.Reason), Label: x.Label})
		}
		out = append(out, modFlagNoteJSON{Reasons: nr, Note: fn.Note})
	}
	return out
}

// modRowToJSON copies a service row field by field.
func modRowToJSON(r service.ModerationRow) modRowJSON {
	reasons := make([]modFlagReasonJSON, 0, len(r.FlagReasons))
	for _, fr := range r.FlagReasons {
		reasons = append(reasons, modFlagReasonJSON{Reason: string(fr.Reason), Label: fr.Label, Count: fr.Count})
	}
	notes := modFlagNotesToJSON(r.FlagNotes)
	return modRowJSON{
		ID:             r.ID,
		Category:       string(r.Category),
		Severity:       string(r.Severity),
		Description:    r.Description,
		CreatedAt:      r.CreatedAt,
		ExpiresAt:      r.ExpiresAt,
		WrittenAt:      r.WrittenAt,
		Serious:        r.Serious,
		Moderation:     string(r.Moderation),
		View:           r.View,
		VisibilityWord: r.VisibilityWord,
		Scores:         r.Scores,
		Model:          r.Model,
		Flags:          modFlagsJSON{Total: r.FlagTotal, Reasons: reasons, Notes: notes},
		RemovedReason:  string(r.RemovedReason),
		AskNote:        r.AskNote,
		BeingChecked:   r.BeingChecked,
		LastActionID:   r.LastActionID,
		DecidedAction:  r.DecidedAction,
		DecidedBy:      r.DecidedBy,
		PostedBy:       r.PostedBy,
		FlaggedBy:      nonNilStrings(r.FlaggedBy),
		modPlaceJSON:   modPlaceOf(r),
	}
}

// nonNilStrings returns s, or an empty slice for nil, so a list key is never
// null on the wire.
func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func modRowsToJSON(rows []service.ModerationRow) []modRowJSON {
	out := make([]modRowJSON, 0, len(rows))
	for _, r := range rows {
		out = append(out, modRowToJSON(r))
	}
	return out
}

// modGuard runs the checks every moderator JSON handler starts with: the
// moderator marker that only requireModerator sets (review WR-E03), the method
// (a wrong one answers 405 with Allow, reachable only by a moderator), and the
// account that requireModerator put in the context. It sets Cache-Control:
// no-store and returns the moderator's account.
func modGuard(w http.ResponseWriter, r *http.Request, method string) (account.Account, bool) {
	// Review WR-E03 (2026-10-30): an account that passed requireVerifiedAccount
	// alone is in the context too, so the account check below cannot tell a
	// moderator from anyone else; this marker does. A request without it gets the
	// group's plain not found, judged before the method, so a person who is not
	// a moderator never sees a 405 either.
	if !account.IsModerator(r.Context()) {
		http.NotFound(w, r)
		return account.Account{}, false
	}
	if r.Method != method {
		w.Header().Set("Allow", method)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return account.Account{}, false
	}
	acc, ok := account.FromContext(r.Context())
	if !ok {
		// A route mounted outside the moderator group, a programming error.
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return account.Account{}, false
	}
	w.Header().Set("Cache-Control", "no-store")
	return acc, true
}

// ModerationQueue produces the handler of GET /api/moderation/queue: the three
// lists and their heading counts.
func ModerationQueue(svc *service.ModerationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := modGuard(w, r, http.MethodGet); !ok {
			return
		}
		q, err := svc.Queues(r.Context())
		if err != nil {
			log.Printf("handlers: ModerationQueue: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, modQueueJSON{
			Asks:    modRowsToJSON(q.Asks),
			Review:  modRowsToJSON(q.Review),
			Flagged: modRowsToJSON(q.Flagged),
			Pending: modRowsToJSON(q.Pending),
			Removed: modRowsToJSON(q.Removed),
			Counts: modCountsJSON{
				Asks: q.Counts.Asks, Review: q.Counts.Review, Flagged: q.Counts.Flagged,
				Pending: q.Counts.Pending, Removed: q.Counts.Removed,
			},
		})
	}
}

// modActionJSON is the answer of Keep and Remove: the report as it is now.
type modActionJSON struct {
	Report modRowJSON `json:"report"`
}

// maxModMessageBodyBytes caps every decision body (quick 261127-kn7): a
// reason slug, a seen_action and a message of up to 280 code points, which
// in emoji is over 1024 bytes. It replaced maxModRemoveBodyBytes (1024).
const maxModMessageBodyBytes = 4096

// modRemoveRequest is the Remove body (quick 261118-rz6): one of the five
// reasons a moderator picks, spam, abusive, false, dangerous or other.
//
// Amended 2026-11-24 (quick 261124-v8n): SeenAction is the last_action_id the
// screen showed for the report, optional; see modDecisionRequest.
//
// Amended 2026-11-27 (owner, quick 261127-kn7): Message is the moderator's
// optional message for the person who posted the report, "" for none.
//
// Amended 2026-11-27 (owner, quick 261127-qub): it is the comment Remove body
// too, with the same five reasons and the same answers; Message is then for
// the comment's writer.
//
// Amended 2026-11-30 (owner, quick 261130-vb9): with reason other, Message
// must have a visible character (modRemoveReason).
type modRemoveRequest struct {
	Reason     string `json:"reason"`
	SeenAction *int64 `json:"seen_action"`
	Message    string `json:"message"`
}

// modDecisionRequest is the optional body of Keep, Restore and Keep removed
// and of the comment Keep and Remove (quick 261124-v8n): the last_action_id the
// screen showed for the item. With it, a decision another moderator recorded
// since is answered 409 and nothing changes. No body, or an empty object, keeps
// the behaviour of an older page.
//
// Amended 2026-11-27 (owner, quick 261127-kn7): it replaced modSeenRequest and
// carries the moderator's optional message, "" for none.
//
// Amended 2026-11-27 (owner, quick 261127-qub): the comment Remove reads
// modRemoveRequest now; this is the comment Keep body only on the comment
// side, and it still refuses a reason key.
type modDecisionRequest struct {
	SeenAction *int64 `json:"seen_action"`
	Message    string `json:"message"`
}

// modDecision reads the optional modDecisionRequest body and answers 400
// itself for a body that is not one. It returns the context to act with and
// the message.
func modDecision(w http.ResponseWriter, r *http.Request) (context.Context, string, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxModMessageBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var req modDecisionRequest
	if err := dec.Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeFieldError(w, http.StatusBadRequest, "body", "Request body is malformed.")
		return nil, "", false
	}
	return withSeen(r.Context(), req.SeenAction), req.Message, true
}

// withSeen puts a sent seen_action into ctx for the service.
func withSeen(ctx context.Context, seen *int64) context.Context {
	if seen == nil {
		return ctx
	}
	return service.WithSeenModerationAction(ctx, *seen)
}

// modRemoveReason reads the Remove body and answers 400 itself for a body that
// is missing or malformed, or a reason that is not one of the five. It returns
// the message too (quick 261127-kn7). Amended 2026-11-30 (owner, quick
// 261130-vb9: "yes it should have a written"): reason other with no visible
// character in the message answers 400 on message, after the reason check and
// before the service runs, so nothing is read or written. The rule lives here,
// not in RemoveWithMessage, so Go callers may still remove with Other alone.
func modRemoveReason(w http.ResponseWriter, r *http.Request) (service.RemovalReason, context.Context, string, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxModMessageBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var req modRemoveRequest
	if err := dec.Decode(&req); err != nil {
		writeFieldError(w, http.StatusBadRequest, "body", "Request body is missing or malformed.")
		return "", nil, "", false
	}
	reason := service.RemovalReason(req.Reason)
	if !reason.ModeratorValid() {
		writeFieldError(w, http.StatusBadRequest, "reason", service.RemovalReasonMessage)
		return "", nil, "", false
	}
	if reason == service.RemovalOther && !service.ModMessageHasWords(req.Message) {
		writeFieldError(w, http.StatusBadRequest, "message", service.ModMessageNeededMessage)
		return "", nil, "", false
	}
	return reason, withSeen(r.Context(), req.SeenAction), req.Message, true
}

// writeModMessageError answers a refused moderator message (quick
// 261127-kn7): 400 on field message for a message too long or with bad
// characters, 422 with the comment sentence for a message the word check
// refused. It reports whether err was one of them.
func writeModMessageError(w http.ResponseWriter, err error) bool {
	var rejected service.ModMessageRejectedError
	switch {
	case errors.Is(err, service.ErrModMessageTooLong):
		writeFieldError(w, http.StatusBadRequest, "message", service.ModMessageTooLongMessage)
	case errors.Is(err, service.ErrModMessageCharacters):
		writeFieldError(w, http.StatusBadRequest, "message", service.ModMessageCharactersMessage)
	case errors.As(err, &rejected):
		writeFieldError(w, http.StatusUnprocessableEntity, "message", service.RejectMessage(rejected.Reason))
	default:
		return false
	}
	return true
}

// modAct is the shared body of the report POST handlers. act is
// svc.KeepWithMessage, svc.RemoveWithMessage, svc.RestoreWithMessage or
// svc.KeepRemovedWithMessage, logErr writes the one log line of the calling
// handler for an error that is neither a 404 nor a 409, and withReason reads
// the Remove body's reason first (quick 261118-rz6). Amended 2026-11-24 (quick
// 261124-v8n): the other actions read the optional body, and every action
// passes the seen_action it carries on to the service, which answers 409 when
// another decision was recorded since. Amended 2026-11-27 (owner, quick
// 261127-kn7): every action passes the moderator's message on too, and a
// refused message answers 400 or 422 on field message with nothing changed.
func modAct(logErr func(error), withReason bool, act func(ctx context.Context, id, moderatorID int64, reason service.RemovalReason, message string) (service.ModerationRow, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		acc, ok := modGuard(w, r, http.MethodPost)
		if !ok {
			return
		}
		id, ok := parseReportID(w, r)
		if !ok {
			return
		}
		var reason service.RemovalReason
		var ctx context.Context
		var message string
		if withReason {
			if reason, ctx, message, ok = modRemoveReason(w, r); !ok {
				return
			}
		} else if ctx, message, ok = modDecision(w, r); !ok {
			return
		}
		row, err := act(ctx, id, acc.ID, reason, message)
		if err != nil {
			if writeModMessageError(w, err) {
				return
			}
			switch {
			case errors.Is(err, service.ErrRemovalReasonMissing):
				writeFieldError(w, http.StatusBadRequest, "reason", service.RemovalReasonMessage)
			case errors.Is(err, service.ErrReportNotFound):
				writeFieldError(w, http.StatusNotFound, "id", service.ModNotFoundMessage)
			case errors.Is(err, service.ErrAlreadyHandled):
				writeFieldError(w, http.StatusConflict, "id", service.ModAlreadyHandledMessage)
			default:
				logErr(err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
			return
		}
		writeJSON(w, http.StatusOK, modActionJSON{Report: modRowToJSON(row)})
	}
}

// noReason adapts an action that takes no reason to modAct.
func noReason(act func(ctx context.Context, id, moderatorID int64, message string) (service.ModerationRow, error)) func(ctx context.Context, id, moderatorID int64, _ service.RemovalReason, message string) (service.ModerationRow, error) {
	return func(ctx context.Context, id, moderatorID int64, _ service.RemovalReason, message string) (service.ModerationRow, error) {
		return act(ctx, id, moderatorID, message)
	}
}

// ModerationKeep produces the handler of POST /api/moderation/reports/{id}/keep.
func ModerationKeep(svc *service.ModerationService) http.HandlerFunc {
	return modAct(func(err error) { log.Printf("handlers: ModerationKeep: %v", err) }, false, noReason(svc.KeepWithMessage))
}

// ModerationRemove produces the handler of POST /api/moderation/reports/{id}/remove.
// Since quick 261118-rz6 its body must name one of the five reasons, else 400.
func ModerationRemove(svc *service.ModerationService) http.HandlerFunc {
	return modAct(func(err error) { log.Printf("handlers: ModerationRemove: %v", err) }, true, svc.RemoveWithMessage)
}

// ModerationRestore produces the handler of POST
// /api/moderation/reports/{id}/restore (quick 261118-rz6): a removed report is
// shown again; any other answers 409.
func ModerationRestore(svc *service.ModerationService) http.HandlerFunc {
	return modAct(func(err error) { log.Printf("handlers: ModerationRestore: %v", err) }, false, noReason(svc.RestoreWithMessage))
}

// ModerationKeepRemoved produces the handler of POST
// /api/moderation/reports/{id}/keep-removed (quick 261118-rz6): an open ask
// for review is answered no; a report with no open ask answers 409.
func ModerationKeepRemoved(svc *service.ModerationService) http.HandlerFunc {
	return modAct(func(err error) { log.Printf("handlers: ModerationKeepRemoved: %v", err) }, false, noReason(svc.KeepRemovedWithMessage))
}

// ModerationReport produces the handler of GET /api/moderation/reports/{id}:
// any report by id, listed or not, with the lists it is in.
func ModerationReport(svc *service.ModerationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := modGuard(w, r, http.MethodGet); !ok {
			return
		}
		id, ok := parseReportID(w, r)
		if !ok {
			return
		}
		row, lists, err := svc.Find(r.Context(), id)
		if err != nil {
			if errors.Is(err, service.ErrReportNotFound) {
				writeFieldError(w, http.StatusNotFound, "id", service.ModNotFoundMessage)
				return
			}
			log.Printf("handlers: ModerationReport: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, modFindJSON{Report: modRowToJSON(row), Lists: lists})
	}
}

// --- Comments (Phase 8 plan 13, D-12, D-14). Like the report handlers above,
// these are an internal surface behind requireModerator and carry no swag
// directives. ---

// modCommentJSON is one comment of the moderator list. It names no author,
// flagger, email or account (T-08-65): a moderator reads the words and the
// report they sit on. Amended 2026-11-26 (owner, quick 261126-w3y): posted_by
// and flagged_by name who wrote it and who flagged it under the public name
// rule; still no email, account or real name. Amended 2026-11-30 (owner, quick
// 261130-lqw: "they should answer what it is"): flag_notes carries what the
// flaggers wrote, as a report's flags.notes does, for moderators only.
// Amended 2026-11-30 (owner, quick 261130-vb9: "but these complaints doesnt
// let me see the main report"): report carries the report the comment is
// on (its words, category, severity and view, never a person), and
// thread_id the thread root of a reply, for moderators only.
type modCommentJSON struct {
	ID       int64 `json:"id"`
	ReportID int64 `json:"report_id"`
	// ThreadID is the thread root of a reply, absent for a top level
	// comment (quick 261130-vb9).
	ThreadID int64 `json:"thread_id,omitempty"`
	// Report is the comment's report with modRowJSON's key names, so the
	// screen builds its link as for a report item. Absent only when the
	// report could not be read (quick 261130-vb9).
	Report      *modCommentReportJSON `json:"report,omitempty"`
	Category    string                `json:"category"`
	Words       string                `json:"words"`
	At          time.Time             `json:"at"`
	Reasons     []string              `json:"reasons"`
	FlagReasons []string              `json:"flag_reasons"`
	// FlagNotes sits beside flag_reasons because a comment's flags is already
	// the count. Each entry is the same {reasons: [{reason, label}], note} as a
	// report's flags.notes: the open flags with a note, newest first, at most
	// 20. Never null, and it names nobody (quick 261130-lqw, owner 2026-11-30).
	FlagNotes   []modFlagNoteJSON `json:"flag_notes"`
	Held        bool              `json:"held"`
	NeedsReview bool              `json:"needs_review"`
	Flags       int               `json:"flags"`
	// LastActionID is the id of the newest moderator decision on the comment,
	// 0 when it has none (quick 261124-v8n), sent back as seen_action.
	LastActionID int64 `json:"last_action_id"`
	// PostedBy is the shown name of the comment's writer and FlaggedBy the
	// shown names of the newest 20 open flags, newest first, never null; flags
	// is the count (quick 261126-w3y).
	PostedBy  string   `json:"posted_by,omitempty"`
	FlaggedBy []string `json:"flagged_by"`
	// Scores and Model are the check result of a comment the check called
	// near the line, with modRowJSON's key names, absent otherwise; the
	// scores are categories, never comment text. FlagCounts is each reason of
	// the open flags with its count, the shape of a report's flags.reasons,
	// in the dialog's order, never null (quick 261202-mci, owner 2026-12-02:
	// "i really cant tell what the complaint is and why is it reported").
	Scores     map[string]float64  `json:"scores,omitempty"`
	Model      string              `json:"model,omitempty"`
	FlagCounts []modFlagReasonJSON `json:"flag_counts"`
}

// modCommentReportJSON) is the report a listed comment is on (quick
// 261130-vb9, owner 2026-11-30: "but these complaints doesnt let me see the
// main report"). Its keys are modRowJSON's, and view and visibility_word come
// from the same buildRows as a report item's. It never carries who posted or
// flagged the report, its flags or its scores.
type modCommentReportJSON struct {
	ID             int64  `json:"id"`
	Category       string `json:"category"`
	Severity       string `json:"severity"`
	Description    string `json:"description"`
	Serious        bool   `json:"serious"`
	Moderation     string `json:"moderation"`
	View           string `json:"view"`
	VisibilityWord string `json:"visibility_word,omitempty"`
	// The report's place under the same rule as a report row (quick
	// 261201-mmp), so the Flagged comments map has one pin per report.
	modPlaceJSON
}

// modFlagCountsToJSON copies a comment's per reason counts (quick
// 261202-mci). The slice is never nil.
func modFlagCountsToJSON(counts []service.ModerationFlagCount) []modFlagReasonJSON {
	out := make([]modFlagReasonJSON, 0, len(counts))
	for _, fr := range counts {
		out = append(out, modFlagReasonJSON{Reason: string(fr.Reason), Label: fr.Label, Count: fr.Count})
	}
	return out
}

// modRemovedCommentJSON is one comment of the Removed part (owner 2026-12-08,
// on the moderator screen: "i think removed comments should also be placed in
// the removed section in the moderator and it should have a dropdown for
// comments and reports"). Its keys are modCommentJSON's for what a Flagged
// comments item draws, over the flags the Remove closed, plus the removal:
// removed_reason (absent for a Remove made before migration 00030),
// removed_at and decided_by, the removing moderator's name with a report
// row's key name (absent for a deleted moderator account). It carries no
// account id, email or session, and no decision id: a removed comment has no
// action on this screen. Amended 2026-12-08 (owner, asked whether a mistaken
// comment Remove should be undone: "yes"): it has Restore, so it carries
// last_action_id, the id of its Remove, as a Flagged comments item does.
type modRemovedCommentJSON struct {
	ID            int64                 `json:"id"`
	ReportID      int64                 `json:"report_id"`
	ThreadID      int64                 `json:"thread_id,omitempty"`
	Report        *modCommentReportJSON `json:"report,omitempty"`
	Category      string                `json:"category"`
	Words         string                `json:"words"`
	At            time.Time             `json:"at"`
	PostedBy      string                `json:"posted_by,omitempty"`
	FlaggedBy     []string              `json:"flagged_by"`
	Flags         int                   `json:"flags"`
	FlagCounts    []modFlagReasonJSON   `json:"flag_counts"`
	FlagNotes     []modFlagNoteJSON     `json:"flag_notes"`
	RemovedReason string                `json:"removed_reason,omitempty"`
	RemovedAt     time.Time             `json:"removed_at"`
	DecidedBy     string                `json:"decided_by,omitempty"`
	// LastActionID is the id of the Remove, sent back as seen_action by
	// Restore (owner 2026-12-08: "yes" to a Restore of a removed comment).
	LastActionID int64 `json:"last_action_id"`
}

// modCommentsJSON is the answer of GET /api/moderation/comments. Amended
// 2026-12-08 (owner: "i think removed comments should also be placed in the
// removed section in the moderator and it should have a dropdown for comments
// and reports"): removed holds the comments a moderator removed in the last
// 30 days, newest removal first, at most 100, and removed_count how many there
// are before that cap.
type modCommentsJSON struct {
	Comments     []modCommentJSON        `json:"comments"`
	Removed      []modRemovedCommentJSON `json:"removed"`
	RemovedCount int64                   `json:"removed_count"`
}

// modCommentReportOf is the report a listed comment is on, from the one
// batched read of the comments' reports, or nil when it could not be read
// (quick 261130-vb9).
func modCommentReportOf(byReport map[int64]service.ModerationRow, reportID int64) *modCommentReportJSON {
	row, ok := byReport[reportID]
	if !ok {
		return nil
	}
	return &modCommentReportJSON{
		ID:             row.ID,
		Category:       string(row.Category),
		Severity:       string(row.Severity),
		Description:    row.Description,
		Serious:        row.Serious,
		Moderation:     string(row.Moderation),
		View:           row.View,
		VisibilityWord: row.VisibilityWord,
		modPlaceJSON:   modPlaceOf(row),
	}
}

// modCommentActionJSON is the answer of a comment Keep or Remove.
type modCommentActionJSON struct {
	ID     int64  `json:"id"`
	Action string `json:"action"`
}

// ModerationComments produces the handler of GET /api/moderation/comments: the
// comments that people flagged, that the check called near the line, or whose
// check did not finish, newest first. Amended 2026-11-30 (owner, quick
// 261130-vb9): reports reads the comments' reports once, over their distinct
// ids, so each item carries its report; nil (tests only) leaves it out.
// Amended 2026-12-08 (owner: "i think removed comments should also be placed
// in the removed section in the moderator and it should have a dropdown for
// comments and reports"): the answer also carries the removed comments of the
// Removed part and their count, and the one report read covers both lists.
func ModerationComments(svc *service.CommentModerationService, reports *service.ModerationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := modGuard(w, r, http.MethodGet); !ok {
			return
		}
		items, err := svc.Queue(r.Context())
		if err != nil {
			log.Printf("handlers: ModerationComments: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		removed, err := svc.Removed(r.Context())
		if err != nil {
			log.Printf("handlers: ModerationComments: removed: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		byReport := map[int64]service.ModerationRow{}
		if reports != nil && len(items)+len(removed.Items) > 0 {
			ids := make([]int64, 0, len(items)+len(removed.Items))
			for _, it := range items {
				ids = append(ids, it.ReportID)
			}
			for _, it := range removed.Items {
				ids = append(ids, it.ReportID)
			}
			byReport, err = reports.CommentReports(r.Context(), ids)
			if err != nil {
				log.Printf("handlers: ModerationComments: reports: %v", err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}
		}
		out := modCommentsJSON{
			Comments:     make([]modCommentJSON, 0, len(items)),
			Removed:      make([]modRemovedCommentJSON, 0, len(removed.Items)),
			RemovedCount: removed.Total,
		}
		for _, it := range removed.Items {
			out.Removed = append(out.Removed, modRemovedCommentJSON{
				ID:            it.ID,
				ReportID:      it.ReportID,
				ThreadID:      it.ThreadID,
				Report:        modCommentReportOf(byReport, it.ReportID),
				Category:      it.Category,
				Words:         it.Words,
				At:            it.At,
				PostedBy:      it.PostedBy,
				FlaggedBy:     nonNilStrings(it.FlaggedBy),
				Flags:         it.Flags,
				FlagCounts:    modFlagCountsToJSON(it.FlagCounts),
				FlagNotes:     modFlagNotesToJSON(it.FlagNotes),
				RemovedReason: string(it.RemovedReason),
				RemovedAt:     it.RemovedAt,
				DecidedBy:     it.DecidedBy,
				LastActionID:  it.LastActionID,
			})
		}
		for _, it := range items {
			out.Comments = append(out.Comments, modCommentJSON{
				ID:          it.ID,
				ReportID:    it.ReportID,
				ThreadID:    it.ThreadID,
				Report:      modCommentReportOf(byReport, it.ReportID),
				Category:    it.Category,
				Words:       it.Words,
				At:          it.At,
				Reasons:     it.Reasons,
				FlagReasons: it.FlagReasons,
				FlagNotes:   modFlagNotesToJSON(it.FlagNotes),
				Held:        it.Held,
				NeedsReview: it.NeedsReview,
				Flags:       it.Flags,

				LastActionID: it.LastActionID,
				PostedBy:     it.PostedBy,
				FlaggedBy:    nonNilStrings(it.FlaggedBy),
				Scores:       it.Scores,
				Model:        it.Model,
				FlagCounts:   modFlagCountsToJSON(it.FlagCounts),
			})
		}
		writeJSON(w, http.StatusOK, out)
	}
}

// modCommentAct is the shared body of the two comment POST handlers. act is
// svc.KeepWithMessage or svc.RemoveWithMessage and action names the act in
// the answer. Amended 2026-11-27 (owner, quick 261127-kn7): the body may carry
// the moderator's message, and a refused one answers 400 or 422 on message.
// Amended 2026-11-27 (owner, quick 261127-qub: "multiple choice of why i
// removed that"): withReason reads the body with modRemoveReason, as modAct
// does for a report Remove, so a comment Remove without one of the five
// reasons answers 400 on field reason and changes nothing. The order stays
// the guard (404), the id, the body, then the service. Amended 2026-12-08
// (owner: "yes" to a Restore of a removed comment): Restore is the third.
func modCommentAct(logErr func(error), action string, withReason bool, act func(ctx context.Context, moderatorID, commentID int64, reason service.RemovalReason, message string) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		acc, ok := modGuard(w, r, http.MethodPost)
		if !ok {
			return
		}
		id, ok := parseCommentID(w, r)
		if !ok {
			return
		}
		var reason service.RemovalReason
		var ctx context.Context
		var message string
		if withReason {
			if reason, ctx, message, ok = modRemoveReason(w, r); !ok {
				return
			}
		} else if ctx, message, ok = modDecision(w, r); !ok {
			return
		}
		if err := act(ctx, acc.ID, id, reason, message); err != nil {
			if writeModMessageError(w, err) {
				return
			}
			switch {
			case errors.Is(err, service.ErrRemovalReasonMissing):
				writeFieldError(w, http.StatusBadRequest, "reason", service.RemovalReasonMessage)
			case errors.Is(err, service.ErrCommentGone):
				writeFieldError(w, http.StatusNotFound, "id", service.ModCommentNotFoundMessage)
			case errors.Is(err, service.ErrAlreadyHandled):
				writeFieldError(w, http.StatusConflict, "id", service.ModCommentAlreadyHandledMessage)
			default:
				logErr(err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
			return
		}
		writeJSON(w, http.StatusOK, modCommentActionJSON{ID: id, Action: action})
	}
}

// ModerationCommentKeep produces the handler of POST
// /api/moderation/comments/{id}/keep.
func ModerationCommentKeep(svc *service.CommentModerationService) http.HandlerFunc {
	return modCommentAct(func(err error) { log.Printf("handlers: ModerationCommentKeep: %v", err) },
		service.ModerationActionKeep, false,
		func(ctx context.Context, moderatorID, commentID int64, _ service.RemovalReason, message string) error {
			return svc.KeepWithMessage(ctx, moderatorID, commentID, message)
		})
}

// ModerationCommentRemove produces the handler of POST
// /api/moderation/comments/{id}/remove.
func ModerationCommentRemove(svc *service.CommentModerationService) http.HandlerFunc {
	return modCommentAct(func(err error) { log.Printf("handlers: ModerationCommentRemove: %v", err) },
		service.ModerationActionRemove, true, svc.RemoveWithMessage)
}

// ModerationCommentRestore produces the handler of POST
// /api/moderation/comments/{id}/restore (owner 2026-12-08, asked whether a
// mistaken comment Remove should be undone: "yes"): a removed comment is shown
// again, as ModerationRestore shows a removed report. Its body is a Keep's:
// seen_action and an optional message, never a reason. An unknown id answers
// 404; a comment that is not removed, that its writer deleted, or whose report
// is removed answers 409 in the words of Keep and Remove.
func ModerationCommentRestore(svc *service.CommentModerationService) http.HandlerFunc {
	return modCommentAct(func(err error) { log.Printf("handlers: ModerationCommentRestore: %v", err) },
		service.ModerationActionRestore, false,
		func(ctx context.Context, moderatorID, commentID int64, _ service.RemovalReason, message string) error {
			return svc.RestoreWithMessage(ctx, moderatorID, commentID, message)
		})
}

// modDecisionJSON is one decision of History (quick 261127-kn7), for
// moderators only. key is the decision's own number (the audit row id times
// 2, plus 1 for a comment decision); item_id is the report or comment id;
// item_last_action_id is the newest decision on the item now, sent back as
// seen_action. No key names an email, a session, an account or a flagger.
type modDecisionJSON struct {
	Key              int64     `json:"key"`
	Item             string    `json:"item"`
	ItemID           int64     `json:"item_id"`
	ReportID         int64     `json:"report_id"`
	Category         string    `json:"category"`
	Severity         string    `json:"severity,omitempty"`
	Words            string    `json:"words"`
	ItemAt           time.Time `json:"item_at"`
	State            string    `json:"state"`
	Action           string    `json:"action"`
	Reason           string    `json:"reason,omitempty"`
	Message          string    `json:"message,omitempty"`
	MessageScreen    string    `json:"message_screen,omitempty"`
	DecidedBy        string    `json:"decided_by,omitempty"`
	At               time.Time `json:"at"`
	ItemLastActionID int64     `json:"item_last_action_id"`
}

// modHistoryJSON is the answer of GET /api/moderation/history (quick
// 261127-kn7): one India day of decisions, newest first, at most
// service.DecisionHistoryLimit, with the day's whole count, today and the
// first day with a decision (absent when there is none).
type modHistoryJSON struct {
	Day       string            `json:"day"`
	Today     string            `json:"today"`
	FirstDay  string            `json:"first_day,omitempty"`
	Decisions []modDecisionJSON `json:"decisions"`
	Count     int64             `json:"count"`
}

// ModerationHistory produces the handler of GET /api/moderation/history
// (quick 261127-kn7, owner 2026-11-27): ?day=YYYY-MM-DD, or today in India
// time without it. A day that is not a whole day up to today answers 400 on
// field day. Everyone but a moderator gets the group's plain 404.
func ModerationHistory(svc *service.DecisionHistoryService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := modGuard(w, r, http.MethodGet); !ok {
			return
		}
		h, err := svc.History(r.Context(), r.URL.Query().Get("day"))
		if err != nil {
			if errors.Is(err, service.ErrHistoryDay) {
				writeFieldError(w, http.StatusBadRequest, "day", service.ModHistoryDayMessage)
				return
			}
			log.Printf("handlers: ModerationHistory: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		out := modHistoryJSON{Day: h.Day, Today: h.Today, FirstDay: h.FirstDay, Count: h.Count,
			Decisions: make([]modDecisionJSON, 0, len(h.Decisions))}
		for _, d := range h.Decisions {
			out.Decisions = append(out.Decisions, modDecisionJSON{
				Key: d.Key, Item: d.Item, ItemID: d.ItemID, ReportID: d.ReportID,
				Category: string(d.Category), Severity: string(d.Severity), Words: d.Words,
				ItemAt: d.ItemAt.UTC(), State: d.State, Action: d.Action, Reason: string(d.Reason),
				Message: d.Message, MessageScreen: d.MessageScreen, DecidedBy: d.DecidedBy,
				At: d.At.UTC(), ItemLastActionID: d.ItemLastActionID,
			})
		}
		writeJSON(w, http.StatusOK, out)
	}
}
