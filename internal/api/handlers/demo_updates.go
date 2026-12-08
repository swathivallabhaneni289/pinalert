package handlers

// demo_updates.go is the Demo's practice bell (quick 261208-wsz plan 03,
// 2026-12-09): GET /demo/api/v/{visit}/updates and the three POSTs that read,
// remove and clear. They answer exactly what GetUpdates, MarkUpdatesRead,
// DismissUpdate and ClearUpdates answer, from the world's in memory rows, so
// updates.js runs unchanged on a Demo page once it is given the Demo base. The
// real routes read the signed in account and the database; these read the
// visit's world and nothing else, write no row, set no cookie and name no
// account.

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"pinalert/internal/demo"
	"pinalert/internal/service"
)

// demoGetUpdates answers GET /demo/api/v/{visit}/updates. The neighbour votes
// that have fallen due are cast first, so the one reached_live row is there the
// moment the report reads confirmed.
func demoGetUpdates(store *demo.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		world, ok := demoWorld(store, w, r)
		if !ok {
			return
		}
		if err := world.ApplyDue(r.Context()); err != nil {
			log.Printf("handlers: demoGetUpdates: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		page, err := world.Updates(r.Context(), service.BellListSize)
		if err != nil {
			log.Printf("handlers: demoGetUpdates: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		now := world.Now()
		resp := UpdatesResponse{Unread: page.Unread, Updates: make([]UpdateWire, 0, len(page.Items))}
		for _, item := range page.Items {
			resp.Updates = append(resp.Updates, updateWire(item, now))
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, resp)
	}
}

// demoUpdatesWrite is the one body of the three POSTs: it reads the real
// request struct with the real size cap and no unknown fields, hands it to act,
// and answers the real field error or 204.
func demoUpdatesWrite[T any](store *demo.Store, act func(*demo.World, T) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		world, ok := demoWorld(store, w, r)
		if !ok {
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxUpdatesBodyBytes)
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		var req T
		if err := dec.Decode(&req); err != nil {
			writeFieldError(w, http.StatusBadRequest, "body", "Request body is missing or malformed.")
			return
		}
		if err := act(world, req); err != nil {
			var ve service.ValidationError
			if errors.As(err, &ve) {
				writeFieldError(w, http.StatusBadRequest, ve.Field, ve.Message)
				return
			}
			log.Printf("handlers: demoUpdatesWrite: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// demoMarkUpdatesRead answers POST /demo/api/v/{visit}/updates/read.
func demoMarkUpdatesRead(store *demo.Store) http.HandlerFunc {
	return demoUpdatesWrite(store, func(world *demo.World, req MarkReadRequest) error {
		return world.MarkUpdatesRead(req.UpTo)
	})
}

// demoDismissUpdate answers POST /demo/api/v/{visit}/updates/dismiss.
func demoDismissUpdate(store *demo.Store) http.HandlerFunc {
	return demoUpdatesWrite(store, func(world *demo.World, req DismissUpdateRequest) error {
		return world.DismissUpdate(req.ID, req.CreatedAt)
	})
}

// demoClearUpdates answers POST /demo/api/v/{visit}/updates/clear.
func demoClearUpdates(store *demo.Store) http.HandlerFunc {
	return demoUpdatesWrite(store, func(world *demo.World, req ClearUpdatesRequest) error {
		return world.ClearUpdates(req.UpTo, req.CreatedAt)
	})
}
