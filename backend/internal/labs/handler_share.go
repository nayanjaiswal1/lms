package labs

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/pagination"
)

type shareHandler struct {
	svc *ShareService
}

func (h *shareHandler) register(r chi.Router, authzSvc *authz.Service) {
	r.Get("/api/labs/sessions/{sessionID}/sharing", answer(func(ctx context.Context, c *auth.Claims, r *http.Request) (SessionSharing, error) {
		return h.svc.Sharing(ctx, c.UserID, chi.URLParam(r, "sessionID"))
	}))
	r.Put("/api/labs/sessions/{sessionID}/recording", h.setRecording)
	r.Post("/api/labs/attachments/{attachmentID}/decisions/{action}", answer(func(ctx context.Context, c *auth.Claims, r *http.Request) (Attachment, error) {
		return h.svc.Decide(ctx, c.UserID, chi.URLParam(r, "attachmentID"), chi.URLParam(r, "action"))
	}))
	r.Get("/api/labs/recordings", listed(func(ctx context.Context, c *auth.Claims, p pagination.Params) (pagination.Page[RecordingItem], error) {
		return h.svc.MyRecordings(ctx, c.UserID, p)
	}))
	r.Get("/api/labs/recordings/{recordingID}", answer(func(ctx context.Context, c *auth.Claims, r *http.Request) (RecordingReplay, error) {
		if c.ViewAs != nil {
			return RecordingReplay{}, ErrForbidden
		}
		return h.svc.Replay(ctx, c.OrgID, c.UserID, chi.URLParam(r, "recordingID"))
	}))
	r.Delete("/api/labs/recordings/{recordingID}", answer(func(ctx context.Context, c *auth.Claims, r *http.Request) (map[string]bool, error) {
		return map[string]bool{"ok": true}, h.svc.DeleteRecording(ctx, c.UserID, chi.URLParam(r, "recordingID"))
	}))

	r.With(authz.RequirePermission(authzSvc, PermAttach)).Group(func(r chi.Router) {
		r.Get("/api/labs/attach/sessions", listed(func(ctx context.Context, c *auth.Claims, p pagination.Params) (pagination.Page[WatchableSession], error) {
			return h.svc.WatchableSessions(ctx, c.OrgID, c.UserID, p)
		}))
		r.Get("/api/labs/attach/recordings", listed(func(ctx context.Context, c *auth.Claims, p pagination.Params) (pagination.Page[RecordingItem], error) {
			return h.svc.LearnerRecordings(ctx, c.OrgID, c.UserID, p)
		}))
		r.Post("/api/labs/sessions/{sessionID}/attachments", answer(func(ctx context.Context, c *auth.Claims, r *http.Request) (Attachment, error) {
			return h.svc.Request(ctx, c.OrgID, c.UserID, chi.URLParam(r, "sessionID"))
		}))
		r.Get("/api/labs/attachments/{attachmentID}", answer(func(ctx context.Context, c *auth.Claims, r *http.Request) (Attachment, error) {
			return h.svc.MentorAttachment(ctx, c.OrgID, c.UserID, chi.URLParam(r, "attachmentID"))
		}))
		r.Post("/api/labs/attachments/{attachmentID}/ws-token", answer(func(ctx context.Context, c *auth.Claims, r *http.Request) (map[string]string, error) {
			token, err := h.svc.MintToken(ctx, c.OrgID, c.UserID, chi.URLParam(r, "attachmentID"))
			return map[string]string{"attach_token": token}, err
		}))
		r.Post("/api/labs/attachments/{attachmentID}/leave", answer(func(ctx context.Context, c *auth.Claims, r *http.Request) (Attachment, error) {
			return h.svc.Leave(ctx, c.UserID, chi.URLParam(r, "attachmentID"))
		}))
	})
}

func answer[T any](fn func(ctx context.Context, c *auth.Claims, r *http.Request) (T, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := auth.RequireClaims(w, r)
		if !ok {
			return
		}
		out, err := fn(r.Context(), claims, r)
		if err != nil {
			writeDomainError(w, err)
			return
		}
		httputil.WriteJSON(w, http.StatusOK, out)
	}
}

func listed[T any](fn func(ctx context.Context, c *auth.Claims, p pagination.Params) (pagination.Page[T], error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := httputil.PageParams(w, r)
		if !ok {
			return
		}
		answer(func(ctx context.Context, c *auth.Claims, _ *http.Request) (pagination.Page[T], error) {
			return fn(ctx, c, p)
		})(w, r)
	}
}

func (h *shareHandler) setRecording(w http.ResponseWriter, r *http.Request) {
	var body struct {
		On *bool `json:"on"`
	}
	if !httputil.DecodeJSON(w, r, &body) {
		return
	}
	if body.On == nil {
		httputil.WriteError(w, http.StatusBadRequest, "on is required.")
		return
	}
	answer(func(ctx context.Context, c *auth.Claims, r *http.Request) (RecordingControl, error) {
		return h.svc.SetRecording(ctx, c.UserID, chi.URLParam(r, "sessionID"), *body.On)
	})(w, r)
}
