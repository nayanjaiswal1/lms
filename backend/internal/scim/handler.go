package scim

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/ratelimit"
)

const (
	// Root is where the SCIM API is mounted. It is outside /api because IdPs are
	// given one base URL and append /Users, /Groups, ...
	Root = "/scim/v2"

	maxBodyBytes = 1 << 20
	// requestsPerMinute caps one org's token; IdP full syncs are bursty but bounded.
	requestsPerMinute = 600
)

// Handler serves the SCIM API. It authenticates with the org bearer token, not a session.
type Handler struct {
	svc     *Service
	tokens  *Tokens
	limiter *ratelimit.Limiter
}

// NewHandler builds the SCIM handler.
func NewHandler(svc *Service, tokens *Tokens, limiter *ratelimit.Limiter) *Handler {
	return &Handler{svc: svc, tokens: tokens, limiter: limiter}
}

// RegisterRoutes mounts the SCIM routes on the public router: authorisation is the
// org's bearer token, resolved to exactly one org for every query.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route(Root, func(r chi.Router) {
		r.Use(h.authenticate)
		r.Get("/ServiceProviderConfig", h.serviceProviderConfig)
		r.Get("/ResourceTypes", h.resourceTypes)
		r.Get("/Schemas", h.schemas)

		r.Get("/Users", h.listUsers)
		r.Post("/Users", h.createUser)
		r.Get("/Users/{id}", h.getUser)
		r.Put("/Users/{id}", h.replaceUser)
		r.Patch("/Users/{id}", h.patchUser)
		r.Delete("/Users/{id}", h.deleteUser)

		r.Get("/Groups", h.listGroups)
		r.Post("/Groups", h.createGroup)
		r.Get("/Groups/{id}", h.getGroup)
		r.Put("/Groups/{id}", h.replaceGroup)
		r.Patch("/Groups/{id}", h.patchGroup)
		r.Delete("/Groups/{id}", h.deleteGroup)
	})
}

type principalKey struct{}

func writeSCIM(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", MediaType)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeErr(w http.ResponseWriter, e *Error) { writeSCIM(w, e.Status, e.body()) }

// fail renders err: a *Error as itself, anything else as a logged 500 that does
// not leak internals.
func fail(w http.ResponseWriter, r *http.Request, err error) {
	var e *Error
	if errors.As(err, &e) {
		writeErr(w, e)
		return
	}
	slog.ErrorContext(r.Context(), "scim request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	writeErr(w, &Error{Status: http.StatusInternalServerError, Detail: "Internal error."})
}

func (h *Handler) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const bearer = "bearer "
		hdr := r.Header.Get("Authorization")
		if len(hdr) <= len(bearer) || !strings.EqualFold(hdr[:len(bearer)], bearer) {
			w.Header().Set("WWW-Authenticate", `Bearer realm="scim"`)
			writeErr(w, &Error{Status: http.StatusUnauthorized, Detail: "A bearer token is required."})
			return
		}
		p, err := h.tokens.Authenticate(r.Context(), strings.TrimSpace(hdr[len(bearer):]))
		if errors.Is(err, ErrInvalidToken) {
			w.Header().Set("WWW-Authenticate", `Bearer realm="scim"`)
			writeErr(w, &Error{Status: http.StatusUnauthorized, Detail: "The bearer token is invalid or has been revoked."})
			return
		}
		if err != nil {
			fail(w, r, err)
			return
		}
		if allowed, retry := h.limiter.Allow(r.Context(), "rl:scim:"+p.TokenID, requestsPerMinute, time.Minute); !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(ratelimit.RetryAfterSeconds(retry)))
			writeErr(w, &Error{Status: http.StatusTooManyRequests, Detail: "Too many requests."})
			return
		}
		next.ServeHTTP(w, r.WithContext(withPrincipal(r.Context(), p)))
	})
}

// decode reads a bounded JSON body into v.
func decode(w http.ResponseWriter, r *http.Request, v any) *Error {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err != nil {
		return &Error{Status: http.StatusRequestEntityTooLarge, ScimType: "invalidSyntax", Detail: "The request body is too large."}
	}
	if err := json.Unmarshal(body, v); err != nil {
		return errInvalid("invalidSyntax", "The request body is not valid JSON.")
	}
	return nil
}

// page parses startIndex (1-based) and count per RFC 7644 §3.4.2.4.
func page(r *http.Request) (start, count int) {
	start, count = 1, DefaultPageSize
	q := r.URL.Query()
	if v, err := strconv.Atoi(q.Get("startIndex")); err == nil && v > 1 {
		start = v
	}
	if c := q.Get("count"); c != "" {
		if v, err := strconv.Atoi(c); err == nil {
			count = max(0, min(v, MaxPageSize))
		}
	}
	return start, count
}

func list(w http.ResponseWriter, resources any, total, start, n int) {
	writeSCIM(w, http.StatusOK, ListResponse{
		Schemas: []string{SchemaList}, TotalResults: total, StartIndex: start, ItemsPerPage: n, Resources: resources,
	})
}

// --- users ---

type userBody struct {
	UserName    string  `json:"userName"`
	ExternalID  *string `json:"externalId"`
	DisplayName string  `json:"displayName"`
	Name        Name    `json:"name"`
	Active      *bool   `json:"active"`
}

func (b userBody) newUser() NewUser {
	display := b.DisplayName
	if display == "" {
		display = b.Name.Formatted
	}
	return NewUser{UserName: b.UserName, ExternalID: b.ExternalID, DisplayName: display, Given: b.Name.GivenName, Family: b.Name.FamilyName, Active: b.Active}
}

func (b userBody) changes() UserChanges {
	c := UserChanges{UserName: &b.UserName, Active: b.Active}
	if b.ExternalID != nil {
		c.ExternalID = some(*b.ExternalID)
	} else {
		c.ExternalID = optString{Set: true}
	}
	if d := b.newUser().displayName(); d != "" && (b.DisplayName != "" || b.Name.Formatted != "") {
		c.DisplayName = &d
	}
	if b.Name.GivenName != "" {
		c.GivenName = &b.Name.GivenName
	}
	if b.Name.FamilyName != "" {
		c.FamilyName = &b.Name.FamilyName
	}
	return c
}

func (h *Handler) listUsers(w http.ResponseWriter, r *http.Request) {
	p := principal(r.Context())
	f, e := parseFilter(r.URL.Query().Get("filter"), "userName", "externalId", "id")
	if e != nil {
		writeErr(w, e)
		return
	}
	start, count := page(r)
	users, total, err := h.svc.ListUsers(r.Context(), p.OrgID, f, start, count)
	if err != nil {
		fail(w, r, err)
		return
	}
	list(w, users, total, start, len(users))
}

func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) {
	var b userBody
	if e := decode(w, r, &b); e != nil {
		writeErr(w, e)
		return
	}
	u, err := h.svc.CreateUser(r.Context(), principal(r.Context()).OrgID, b.newUser())
	if err != nil {
		fail(w, r, err)
		return
	}
	w.Header().Set("Location", u.Meta.Location)
	writeSCIM(w, http.StatusCreated, u)
}

func (h *Handler) getUser(w http.ResponseWriter, r *http.Request) {
	u, err := h.svc.GetUser(r.Context(), principal(r.Context()).OrgID, chi.URLParam(r, "id"))
	if err != nil {
		fail(w, r, err)
		return
	}
	writeSCIM(w, http.StatusOK, u)
}

func (h *Handler) replaceUser(w http.ResponseWriter, r *http.Request) {
	var b userBody
	if e := decode(w, r, &b); e != nil {
		writeErr(w, e)
		return
	}
	u, err := h.svc.UpdateUser(r.Context(), principal(r.Context()).OrgID, chi.URLParam(r, "id"), b.changes())
	if err != nil {
		fail(w, r, err)
		return
	}
	writeSCIM(w, http.StatusOK, u)
}

func (h *Handler) patchUser(w http.ResponseWriter, r *http.Request) {
	var req PatchRequest
	if e := decode(w, r, &req); e != nil {
		writeErr(w, e)
		return
	}
	if e := req.validate(); e != nil {
		writeErr(w, e)
		return
	}
	var c UserChanges
	for _, o := range req.Operations {
		if e := c.applyUserOp(o); e != nil {
			writeErr(w, e)
			return
		}
	}
	u, err := h.svc.UpdateUser(r.Context(), principal(r.Context()).OrgID, chi.URLParam(r, "id"), c)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeSCIM(w, http.StatusOK, u)
}

func (h *Handler) deleteUser(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.DeactivateUser(r.Context(), principal(r.Context()).OrgID, chi.URLParam(r, "id")); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- groups ---

type groupBody struct {
	DisplayName string      `json:"displayName"`
	ExternalID  *string     `json:"externalId"`
	Members     []MemberRef `json:"members"`
}

func (b groupBody) memberIDs() []string {
	ids := make([]string, 0, len(b.Members))
	for _, m := range b.Members {
		ids = append(ids, m.Value)
	}
	return ids
}

func (h *Handler) listGroups(w http.ResponseWriter, r *http.Request) {
	p := principal(r.Context())
	f, e := parseFilter(r.URL.Query().Get("filter"), "displayName", "externalId", "id")
	if e != nil {
		writeErr(w, e)
		return
	}
	start, count := page(r)
	// excludedAttributes=members lets IdPs skip the (large) members arrays when listing.
	withMembers := !strings.Contains(strings.ToLower(r.URL.Query().Get("excludedAttributes")), "members")
	groups, total, err := h.svc.ListGroups(r.Context(), p.OrgID, f, start, count, withMembers)
	if err != nil {
		fail(w, r, err)
		return
	}
	list(w, groups, total, start, len(groups))
}

func (h *Handler) createGroup(w http.ResponseWriter, r *http.Request) {
	var b groupBody
	if e := decode(w, r, &b); e != nil {
		writeErr(w, e)
		return
	}
	p := principal(r.Context())
	g, err := h.svc.CreateGroup(r.Context(), p.OrgID, p.TokenID, NewGroup{DisplayName: b.DisplayName, ExternalID: b.ExternalID, Members: b.memberIDs()})
	if err != nil {
		fail(w, r, err)
		return
	}
	w.Header().Set("Location", g.Meta.Location)
	writeSCIM(w, http.StatusCreated, g)
}

func (h *Handler) getGroup(w http.ResponseWriter, r *http.Request) {
	g, err := h.svc.GetGroup(r.Context(), principal(r.Context()).OrgID, chi.URLParam(r, "id"))
	if err != nil {
		fail(w, r, err)
		return
	}
	writeSCIM(w, http.StatusOK, g)
}

func (h *Handler) replaceGroup(w http.ResponseWriter, r *http.Request) {
	var b groupBody
	if e := decode(w, r, &b); e != nil {
		writeErr(w, e)
		return
	}
	ids := b.memberIDs()
	c := GroupChanges{DisplayName: &b.DisplayName, Replace: &ids, ExternalID: optString{Set: true, Value: b.ExternalID}}
	g, err := h.svc.UpdateGroup(r.Context(), principal(r.Context()).OrgID, chi.URLParam(r, "id"), c)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeSCIM(w, http.StatusOK, g)
}

func (h *Handler) patchGroup(w http.ResponseWriter, r *http.Request) {
	var req PatchRequest
	if e := decode(w, r, &req); e != nil {
		writeErr(w, e)
		return
	}
	if e := req.validate(); e != nil {
		writeErr(w, e)
		return
	}
	var c GroupChanges
	for _, o := range req.Operations {
		if e := c.applyGroupOp(o); e != nil {
			writeErr(w, e)
			return
		}
	}
	g, err := h.svc.UpdateGroup(r.Context(), principal(r.Context()).OrgID, chi.URLParam(r, "id"), c)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeSCIM(w, http.StatusOK, g)
}

func (h *Handler) deleteGroup(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.DeleteGroup(r.Context(), principal(r.Context()).OrgID, chi.URLParam(r, "id")); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
