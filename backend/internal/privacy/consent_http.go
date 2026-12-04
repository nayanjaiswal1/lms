package privacy

import (
	"errors"
	"net/http"

	"github.com/nayanjaiswal1/kit/httputil"
)

func EnforceAIConsent(w http.ResponseWriter, r *http.Request, q rowQuerier, userID, deniedMessage string) bool {
	err := RequireAIConsent(r.Context(), q, userID)
	if err == nil {
		return true
	}
	if errors.Is(err, ErrAIConsentRequired) {
		httputil.WriteError(w, http.StatusForbidden, deniedMessage)
	} else {
		httputil.WriteError(w, http.StatusInternalServerError, "Could not verify your AI consent.")
	}
	return false
}
