// viewonly.go holds the one refusal of a moderator account's writes (owner
// 2026-11-24, quick 261124-v8n). A moderator account looks at the flags and the
// map; it does not post, vote, flag, comment or follow. The server refuses those
// writes in one place, api.refuseViewOnlyWrites, a middleware on the gated route
// group, and the profile write refuses a username or a home area from such an
// account with the same answer.

package handlers

import "net/http"

// ViewOnlyMessage is the one sentence a refused write of a moderator account
// answers, the same on every refused route.
const ViewOnlyMessage = "Moderator accounts can only view."

// ViewOnlyField is the field of the refusal's error envelope.
const ViewOnlyField = "account"

// WriteViewOnly writes the refusal: 403 with the house error envelope and the
// one sentence. It never names the account, the address or the list.
func WriteViewOnly(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	writeFieldError(w, http.StatusForbidden, ViewOnlyField, ViewOnlyMessage)
}
