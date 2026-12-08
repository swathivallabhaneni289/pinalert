package handlers

// demo_activity.go is the Demo's My activity place (plan 05-19, D-05, UI-SPEC
// 4c). It shows what the visitor did in this visit and nothing else: the
// reports confirmed and the reports disputed, plus Ended, which the page fills
// from the visit's own reports route (amended 2026-11-17, quick 261117-vuf: the
// practice reports posted left with the real page's Posted). The
// parts, the cards and the empty states are the real page's: the cards are
// built by the same buildActivityPage and newProfileReport that the signed in
// page uses, from the same service shapes, so a card reads exactly as it would
// for a real account.
//
// Amended 2026-12-09 (quick 261208-wsz plan 03): the Updates part is drawn
// again, over the practice bell's rows (internal/demo/updates.go), so the list
// has the real five parts in the real order.
//
// What the Demo leaves out, because it has no account and no queue: the
// reporter record card, the Waiting to send strip and the moderation notes.
// Nothing is stored: the handler reads no session and no
// account, writes no row and sets no cookie, and the cards are built in memory
// from the world, so reloading the page (which starts a fresh world) empties it.

import (
	"context"
	"html/template"
	"log"
	"net/http"
	"strconv"

	"pinalert/internal/demo"
	"pinalert/internal/service"
	sqlcgen "pinalert/internal/store/sqlc"
)

// demoActivityTemplate is the template DemoActivityPage executes.
const demoActivityTemplate = "demo_activity.html.tmpl"

// demoActivityPath is the Demo's My activity address, without a query.
var demoActivityPath = demoNavHrefs[NavActivity]

// demoActivityViewModel is exactly what demo_activity.html.tmpl reads: the
// shared Demo page data, the parts in order and the key of the part the address
// asked for (empty for the list).
type demoActivityViewModel struct {
	demoViewModel
	Parts       []activityPart
	CurrentPart string
}

// DemoActivityPage handles GET /demo/activity: the visit's My activity. The
// visit is the one named by ?v= when it is valid and alive, else a new world,
// as for the Demo's other places. ?part= picks one of the five parts (the list
// otherwise); posted is not a part and reads as the list, like any other word.
// It is reached through DemoRoutes, behind the per IP visit
// limit.
func DemoActivityPage(tmpl *template.Template, store *demo.Store, cfg PageConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Amended 2026-12-09 (quick 261208-wsz plan 02): the Demo bar no longer
		// holds My activity, so the phone title is set here, as the real page does.
		vm, world, ok := newDemoPlaceModel(w, r, store, cfg, NavActivity, navTitle(activityTitle))
		if !ok {
			return
		}

		page, err := demoActivityData(r.Context(), world)
		if err != nil {
			log.Printf("handlers: DemoActivityPage: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		part := parseActivityPart(r.URL.Query().Get("part"), "")
		view, err := buildActivityPage(page, part, world.Now())
		if err != nil {
			log.Printf("handlers: DemoActivityPage: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		from := demoFromWord(r)
		listHref := demoPlaceHref(demoActivityPath, vm.Visit, from)
		// The five parts of the real list, Updates first, as activityPartSpecs
		// has them. Amended 2026-12-09 (quick 261208-wsz plan 03, owner: "yes
		// build both"): the Demo has the Updates part again, filled from the
		// practice bell's rows by the same fillUpdatesPart the real page calls
		// (it was skipped on 2026-11-17 and 2026-12-07 because the Demo had no
		// bell). A failed read shows the part's error state, as on the real page.
		updates, uerr := world.Updates(r.Context(), service.ActivityUpdatesListSize)
		if uerr != nil {
			log.Printf("handlers: DemoActivityPage: updates: %v", uerr)
		}
		fillUpdatesPart(&view, updates, uerr != nil, world.Now())
		for i := range view.Parts {
			p := &view.Parts[i]
			// The part screen's address stays in the Demo and in this visit. The
			// key is always one of the part constants, never the request value.
			// Amended 2026-12-09: a part opened from the list carries back=list,
			// so its back arrow returns to the list, as from=activity does on the
			// real page.
			p.Href = listHref + "&" + demoPartParam + "=" + p.Key + "&" + demoBackParam + "=" + demoBackList
			if p.Key == activityPartUpdates {
				// A row opens its practice report in the Demo, never a real
				// report address: the twin's ids are its own (T-wsz-10).
				for j := range p.Updates {
					p.Updates[j].Href = ""
					if j < len(updates.Items) && updates.Items[j].ReportID != nil {
						p.Updates[j].Href = vm.Nav.DemoLinks.ReportPrefix + strconv.FormatInt(*updates.Items[j].ReportID, 10)
					}
				}
			}
		}
		parts := activityShownParts(view.Parts, view.CurrentPart)
		// The back arrow mirrors activityBackHref: back=list goes to the list,
		// the list itself and every other part go to the Demo Settings, and the
		// Updates part, opened from the bell, goes to Nearby. The match on back
		// is exact and the value is only compared, never written into the page.
		// A bare list has no part, so it reads like any part but Updates.
		name := view.CurrentName()
		if name != "" {
			vm.Nav.Title = name
		}
		switch {
		case name != "" && r.URL.Query().Get(demoBackParam) == demoBackList:
			vm.Nav.BackHref = listHref
		case view.CurrentPart == activityPartUpdates:
			vm.Nav.BackHref = vm.Nav.DemoLinks.Nearby
		default:
			vm.Nav.BackHref = vm.Nav.DemoLinks.Settings
		}
		serveDemoPlace(w, tmpl, demoActivityTemplate, demoActivityViewModel{
			demoViewModel: vm,
			Parts:         parts,
			CurrentPart:   view.CurrentPart,
		})
	}
}

// demoPartParam is the query parameter that picks a part of My activity.
const demoPartParam = "part"

// demoBackParam and demoBackList (quick 261208-wsz plan 02, 2026-12-09): a part
// opened from the My activity list carries back=list, so its back arrow goes to
// the list. Only the exact word list counts, and it is never echoed; from stays
// free for from=welcome.
const (
	demoBackParam = "back"
	demoBackList  = "list"
)

// demoActivityData reads the visitor's activity out of a world as the service
// shape the real page is built from. The neighbour votes that have fallen due
// are cast first, so the cards show the world as of now. Each report is read
// with the real Focus read, not the Nearby one: a report the visitor resolved or
// one that has faded is no longer in Nearby, but it stays on the visitor's own
// page, as it does for a real account. A report the read cannot show is left
// out. The votes carry the time they were cast.
func demoActivityData(ctx context.Context, world *demo.World) (service.ActivityPage, error) {
	if err := world.ApplyDue(ctx); err != nil {
		return service.ActivityPage{}, err
	}
	act := world.Activity()

	voted := make([]int64, 0, len(act.Confirmed)+len(act.Disputed))
	voted = append(voted, act.Confirmed...)
	voted = append(voted, act.Disputed...)
	votes, err := world.VisitorVotes(ctx, voted)
	if err != nil {
		return service.ActivityPage{}, err
	}

	// Amended 2026-11-17 (quick 261117-vuf): the visitor's practice reports are
	// no longer cards here, as the real page no longer lists your own posts, so
	// they are not read.
	page := service.ActivityPage{Posts: []service.ActivityReport{}, Votes: []service.VotedReport{}}
	for _, id := range voted {
		v, standing := votes[id]
		if !standing || !v.Value.ValidFor(service.VoteKindContent) {
			continue
		}
		ar, ok, err := demoActivityReport(ctx, world, id)
		if err != nil {
			return service.ActivityPage{}, err
		}
		if ok {
			page.Votes = append(page.Votes, service.VotedReport{ActivityReport: ar, Vote: v.Value, VotedAt: v.At})
		}
	}

	// The reports the visitor marked resolved (2026-12-09), as the real page
	// reads them: the standing resolution vote is a resolve, and the visitor's
	// own practice reports are left out.
	own := make(map[int64]struct{}, len(act.Posted))
	for _, id := range act.Posted {
		own[id] = struct{}{}
	}
	marks, err := world.VisitorResolutionVotes(ctx, act.Resolved)
	if err != nil {
		return service.ActivityPage{}, err
	}
	for _, id := range act.Resolved {
		if _, mine := own[id]; mine {
			continue
		}
		v, standing := marks[id]
		if !standing || v.Value != service.VoteResolve {
			continue
		}
		ar, ok, err := demoActivityReport(ctx, world, id)
		if err != nil {
			return service.ActivityPage{}, err
		}
		if ok {
			page.Votes = append(page.Votes, service.VotedReport{ActivityReport: ar, Vote: v.Value, VotedAt: v.At})
		}
	}
	return page, nil
}

// demoActivityReport reads one report as the visitor sees it and shapes it as an
// Activity row. ok is false for a report the read cannot show.
func demoActivityReport(ctx context.Context, world *demo.World, id int64) (service.ActivityReport, bool, error) {
	res, err := world.Reports.Focus(ctx, service.FocusQuery{
		ReportID:        id,
		Latitude:        demo.PretendLat,
		Longitude:       demo.PretendLon,
		ViewerAccountID: demo.VisitorAccountID,
	})
	if err != nil {
		return service.ActivityReport{}, false, err
	}
	if res.Status != service.FocusOK || res.View == nil {
		return service.ActivityReport{}, false, nil
	}
	v := res.View

	row := sqlcgen.ReportsByAccountRow{
		ID:          v.ID,
		Category:    string(v.Category),
		Severity:    string(v.Severity),
		Description: v.Description,
		Latitude:    v.Latitude,
		Longitude:   v.Longitude,
		Geohash:     v.Geohash,
		CreatedAt:   v.CreatedAt,
		ExpiresAt:   v.ExpiresAt,
	}
	if v.ShelterCapacityStatus != nil {
		s := string(*v.ShelterCapacityStatus)
		row.ShelterCapacityStatus = &s
	}
	if v.ShelterHeadcount != nil {
		n := int32(*v.ShelterHeadcount)
		row.ShelterHeadcount = &n
	}
	return service.ActivityReport{
		Row:         row,
		Category:    v.Category,
		Severity:    v.Severity,
		Visibility:  v.Visibility,
		Reason:      v.VisibilityReason,
		Trust:       v.Trust,
		UndosLeft:   v.UndosLeft,
		Approximate: v.Approximate,
		WrittenAt:   v.WrittenAt,
	}, true, nil
}
