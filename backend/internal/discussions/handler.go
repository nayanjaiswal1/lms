package discussions

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/ratelimit"
)

const (
	PermModerate = "messaging.moderate"
	postsPerHour = 30
	maxSearch    = 100
)

type Handler struct {
	svc     *Service
	perms   *authz.Service
	limiter *ratelimit.Limiter
}

func New(pool *pgxpool.Pool, notif *notifications.Service, perms *authz.Service, limiter *ratelimit.Limiter) *Handler {
	return &Handler{svc: NewService(pool, notif), perms: perms, limiter: limiter}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get("/api/courses/{courseID}/discussions", h.list)
	r.Post("/api/courses/{courseID}/discussions", h.create)
	r.Route("/api/discussions/{id}", func(r chi.Router) {
		r.Get("/", h.get)
		r.Delete("/", h.remove)
		r.Patch("/", h.flags)
		r.Get("/replies", h.replies)
		r.Post("/replies", h.reply)
		r.Delete("/replies/{replyID}", h.remove)
		r.Put("/vote", h.vote)
		r.Put("/accepted", h.accept)
		r.Put("/subscription", h.subscription)
	})
}

var writeErr = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrNotFound:  {Status: http.StatusNotFound, Message: "Not found."},
	ErrForbidden: {Status: http.StatusForbidden, Message: "You can't do this here."},
	ErrLocked:    {Status: http.StatusConflict, Message: "This discussion is locked, so it takes no more replies."},
}, "Something went wrong.")

func (h *Handler) viewer(w http.ResponseWriter, r *http.Request) (Viewer, bool) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return Viewer{}, false
	}
	for _, name := range []string{"id", "courseID", "replyID"} {
		if v := chi.URLParam(r, name); v != "" && uuid.Validate(v) != nil {
			writeErr(w, ErrNotFound)
			return Viewer{}, false
		}
	}
	mod, err := h.perms.HasPermission(r.Context(), claims.UserID, claims.OrgID, PermModerate)
	if err != nil {
		writeErr(w, err)
		return Viewer{}, false
	}
	return Viewer{OrgID: claims.OrgID, UserID: claims.UserID, Moderator: mod}, true
}

func (h *Handler) allowPost(w http.ResponseWriter, r *http.Request, userID string) bool {
	allowed, wait := h.limiter.Allow(r.Context(), "rl:discussions:"+userID, postsPerHour, time.Hour)
	if !allowed {
		w.Header().Set("Retry-After", strconv.Itoa(ratelimit.RetryAfterSeconds(wait)))
		httputil.WriteError(w, http.StatusTooManyRequests, "You are posting too fast. Please wait a little.")
	}
	return allowed
}

func respond(w http.ResponseWriter, status int, data any, err error) {
	if err != nil {
		writeErr(w, err)
		return
	}
	if data == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	httputil.WriteJSON(w, status, data)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	v, ok := h.viewer(w, r)
	if !ok {
		return
	}
	p, ok := httputil.PageParams(w, r)
	if !ok {
		return
	}
	f := ListFilter{
		ModuleID: httputil.QueryStr(r, "module_id"), Tag: httputil.QueryStr(r, "tag"),
		Search: strings.TrimSpace(httputil.QueryStr(r, "q")), Pinned: httputil.QueryBool(r, "pinned"),
	}
	if len(f.Search) > maxSearch {
		httputil.WriteError(w, http.StatusBadRequest, "The search is too long.")
		return
	}
	page, err := h.svc.List(r.Context(), v, chi.URLParam(r, "courseID"), f, p)
	respond(w, http.StatusOK, page, err)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	v, ok := h.viewer(w, r)
	if !ok {
		return
	}
	var in ThreadInput
	if !httputil.DecodeJSON(w, r, &in) {
		return
	}
	fields := in.Validate()
	if in.ModuleID != nil && uuid.Validate(*in.ModuleID) != nil {
		fields["module_id"] = "Unknown lesson."
	}
	if len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}
	if !h.allowPost(w, r, v.UserID) {
		return
	}
	id, err := h.svc.Create(r.Context(), v, chi.URLParam(r, "courseID"), in)
	respond(w, http.StatusCreated, map[string]string{"id": id}, err)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	v, ok := h.viewer(w, r)
	if !ok {
		return
	}
	t, err := h.svc.Get(r.Context(), v, chi.URLParam(r, "id"))
	respond(w, http.StatusOK, map[string]any{"thread": t, "can_moderate": v.Moderator}, err)
}

func (h *Handler) replies(w http.ResponseWriter, r *http.Request) {
	v, ok := h.viewer(w, r)
	if !ok {
		return
	}
	p, ok := httputil.PageParams(w, r)
	if !ok {
		return
	}
	page, err := h.svc.Replies(r.Context(), v, chi.URLParam(r, "id"), p)
	respond(w, http.StatusOK, page, err)
}

func (h *Handler) reply(w http.ResponseWriter, r *http.Request) {
	v, ok := h.viewer(w, r)
	if !ok {
		return
	}
	var in struct {
		Body string `json:"body"`
	}
	if !httputil.DecodeJSON(w, r, &in) {
		return
	}
	in.Body = strings.TrimSpace(in.Body)
	if !validBody(in.Body) {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"body": "Write up to 10,000 characters."})
		return
	}
	if !h.allowPost(w, r, v.UserID) {
		return
	}
	id, err := h.svc.Reply(r.Context(), v, chi.URLParam(r, "id"), in.Body)
	respond(w, http.StatusCreated, map[string]string{"id": id}, err)
}

func (h *Handler) vote(w http.ResponseWriter, r *http.Request) {
	v, ok := h.viewer(w, r)
	if !ok {
		return
	}
	var in struct {
		TargetID string `json:"target_id"`
		Value    int    `json:"value"`
	}
	if !httputil.DecodeJSON(w, r, &in) {
		return
	}
	if uuid.Validate(in.TargetID) != nil || in.Value < -1 || in.Value > 1 {
		httputil.WriteError(w, http.StatusUnprocessableEntity, "Invalid vote.")
		return
	}
	mine, err := h.svc.Vote(r.Context(), v, chi.URLParam(r, "id"), in.TargetID, in.Value)
	respond(w, http.StatusOK, map[string]int{"my_vote": mine}, err)
}

func (h *Handler) accept(w http.ResponseWriter, r *http.Request) {
	v, ok := h.viewer(w, r)
	if !ok {
		return
	}
	var in struct {
		ReplyID *string `json:"reply_id"`
	}
	if !httputil.DecodeJSON(w, r, &in) {
		return
	}
	respond(w, http.StatusNoContent, nil, h.svc.Accept(r.Context(), v, chi.URLParam(r, "id"), in.ReplyID))
}

func (h *Handler) subscription(w http.ResponseWriter, r *http.Request) {
	v, ok := h.viewer(w, r)
	if !ok {
		return
	}
	var in struct {
		Subscribed bool `json:"subscribed"`
	}
	if !httputil.DecodeJSON(w, r, &in) {
		return
	}
	respond(w, http.StatusNoContent, nil, h.svc.SetSubscribed(r.Context(), v, chi.URLParam(r, "id"), in.Subscribed))
}

func (h *Handler) flags(w http.ResponseWriter, r *http.Request) {
	v, ok := h.viewer(w, r)
	if !ok {
		return
	}
	var in Flags
	if !httputil.DecodeJSON(w, r, &in) {
		return
	}
	respond(w, http.StatusNoContent, nil, h.svc.SetFlags(r.Context(), v, chi.URLParam(r, "id"), in))
}

func (h *Handler) remove(w http.ResponseWriter, r *http.Request) {
	v, ok := h.viewer(w, r)
	if !ok {
		return
	}
	respond(w, http.StatusNoContent, nil, h.svc.Delete(r.Context(), v, chi.URLParam(r, "id"), chi.URLParam(r, "replyID")))
}
