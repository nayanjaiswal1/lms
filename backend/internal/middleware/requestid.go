package middleware

import (
	"context"
	"net/http"
	"regexp"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
)

// RequestIDHeader carries the id that ties one request to its log lines.
const RequestIDHeader = "X-Request-Id"

// safeRequestID bounds what we accept from a caller: an id lands in logs, so
// it must not carry newlines or arbitrary text.
var safeRequestID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// RequestID keeps a well-formed incoming X-Request-Id (so an id minted by the
// gateway or frontend survives end to end) or mints a UUID, echoes it on the
// response and stores it under chi's RequestIDKey, so chimiddleware.Logger prints it and
// chimiddleware.GetReqID reads it.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(RequestIDHeader)
		if !safeRequestID.MatchString(id) {
			id = uuid.NewString()
		}
		w.Header().Set(RequestIDHeader, id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), middleware.RequestIDKey, id)))
	})
}
