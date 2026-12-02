package orgs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
	"github.com/mindforge/backend/internal/jobs"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/pagination"
	"github.com/mindforge/backend/internal/platformaudit"
)

// Org change requests: an org owner's security change (sign-in config, AI
// connector, domains, activation) is applied immediately only by platform
// staff; for everyone else it is queued as a request that staff approve. Both
// paths run the same apply* function, so behaviour cannot drift.

// Change request kinds, mirrored from the org_change_requests.kind CHECK.
const (
	kindAuthConfig     = "auth_config"
	kindAIConnector    = "ai_connector_config"
	kindDomainAdd      = "domain_add"
	kindDomainAutoJoin = "domain_auto_join"
	kindDomainRemove   = "domain_remove"
	kindOrgActivate    = "org_activate"
)

// Change request statuses, mirrored from the org_change_requests.status CHECK.
const (
	crPending   = "pending"
	crApproved  = "approved"
	crRejected  = "rejected"
	crCancelled = "cancelled"
)

const (
	maxDecisionNoteLen = 500
	// Frontend paths for the e-mail links; mirror frontend/lib/routes.ts.
	platformChangeRequestsPath = "/platform/change-requests"
	orgSettingsPath            = "/org/settings"
)

var (
	ErrChangeNotPending = errors.New("change request is not pending")
	ErrDuplicatePending = errors.New("an identical change request is already pending")
	ErrSelfDecision     = errors.New("cannot decide your own change request")
)

var kindLabels = map[string]string{
	kindAuthConfig:     "update sign-in settings",
	kindAIConnector:    "change the AI connector setting",
	kindDomainAdd:      "add a domain",
	kindDomainAutoJoin: "change domain auto-join",
	kindDomainRemove:   "remove a domain",
	kindOrgActivate:    "activate the organization",
}

// dbx is the query surface shared by *pgxpool.Pool and pgx.Tx, so one apply
// function serves the direct path and the transactional approval path.
type dbx interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func withTx(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("orgs: begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("orgs: commit tx: %w", err)
	}
	return nil
}

// ─── payloads + apply ────────────────────────────────────────────────────────

type authConfigPayload struct {
	SSOEnabled     *bool    `json:"sso_enabled"`
	SSOProvider    *string  `json:"sso_provider"`
	AllowedDomains []string `json:"allowed_domains"`
}

type aiConnectorPayload struct {
	Enabled bool `json:"enabled"`
}

// domainAddPayload carries Target (the lower-cased domain) only so the
// pending-uniqueness index can tell two different domains apart.
type domainAddPayload struct {
	AddDomainRequest
	Target string `json:"target"`
}

type domainAutoJoinPayload struct {
	Target  string `json:"target"` // domain id
	Enabled bool   `json:"enabled"`
}

type domainRemovePayload struct {
	Target string `json:"target"` // domain id
}

func validateDomainTarget(id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return ErrNotFound
	}
	return nil
}

func loadAuthConfig(ctx context.Context, db dbx, orgID string) (*OrgAuthConfig, error) {
	cfg := &OrgAuthConfig{OrgID: orgID}
	var domains []string
	if err := db.QueryRow(ctx,
		`SELECT sso_enabled, sso_provider, password_policy, allowed_domains
		 FROM org_auth_config WHERE org_id = $1`, orgID,
	).Scan(&cfg.SSOEnabled, &cfg.SSOProvider, &cfg.PasswordPolicy, &domains); err != nil {
		return nil, fmt.Errorf("orgs: load auth config: %w", err)
	}
	if domains == nil {
		domains = []string{}
	}
	cfg.AllowedDomains = domains
	return cfg, nil
}

func applyAuthConfig(ctx context.Context, db dbx, orgID, actorID string, p authConfigPayload) (*OrgAuthConfig, error) {
	// Re-checked here so a request queued before the provider was withdrawn cannot apply.
	if err := validateSSOProvider(p.SSOProvider); err != nil {
		return nil, err
	}
	if _, err := db.Exec(ctx,
		`INSERT INTO org_auth_config (org_id, sso_enabled, sso_provider, allowed_domains)
		 VALUES ($1, COALESCE($2::boolean, false), $3::text, COALESCE($4::text[], '{}'))
		 ON CONFLICT (org_id) DO UPDATE
		   SET sso_enabled    = COALESCE($2::boolean, org_auth_config.sso_enabled),
		       sso_provider   = COALESCE($3::text, org_auth_config.sso_provider),
		       allowed_domains = COALESCE($4::text[], org_auth_config.allowed_domains),
		       updated_at     = now()`,
		orgID, p.SSOEnabled, p.SSOProvider, p.AllowedDomains,
	); err != nil {
		return nil, fmt.Errorf("orgs: update auth config: %w", err)
	}
	writeAuditLog(ctx, db, auditEntry{
		OrgID:       orgID,
		ActorUserID: &actorID,
		Action:      "org_auth_config.updated",
		TargetType:  "org_auth_config",
		TargetID:    &orgID,
	})
	return loadAuthConfig(ctx, db, orgID)
}

func applyAIConnector(ctx context.Context, db dbx, orgID, actorID string, p aiConnectorPayload) (map[string]any, error) {
	if err := upsertAIConnectorSettings(ctx, db, orgID, &AIConnectorSettings{Enabled: &p.Enabled}); err != nil {
		return nil, err
	}
	writeAuditLog(ctx, db, auditEntry{
		OrgID:       orgID,
		ActorUserID: &actorID,
		Action:      "org_ai_connector_config.updated",
		TargetType:  "org_ai_connector_config",
		TargetID:    &orgID,
	})
	return map[string]any{"enabled": p.Enabled}, nil
}

// applyStored replays a stored request through the same apply functions the
// direct handlers use.
func (h *Handler) applyStored(ctx context.Context, db dbx, kind, orgID, actorID string, raw []byte) (any, error) {
	switch kind {
	case kindAuthConfig:
		var p authConfigPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, fmt.Errorf("orgs: decode %s payload: %w", kind, err)
		}
		return applyAuthConfig(ctx, db, orgID, actorID, p)
	case kindAIConnector:
		var p aiConnectorPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, fmt.Errorf("orgs: decode %s payload: %w", kind, err)
		}
		return applyAIConnector(ctx, db, orgID, actorID, p)
	case kindDomainAdd:
		var p domainAddPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, fmt.Errorf("orgs: decode %s payload: %w", kind, err)
		}
		return h.domSvc.Add(ctx, db, orgID, actorID, p.AddDomainRequest)
	case kindDomainAutoJoin:
		var p domainAutoJoinPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, fmt.Errorf("orgs: decode %s payload: %w", kind, err)
		}
		return h.domSvc.SetAutoJoin(ctx, db, orgID, p.Target, p.Enabled)
	case kindDomainRemove:
		var p domainRemovePayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, fmt.Errorf("orgs: decode %s payload: %w", kind, err)
		}
		return nil, h.domSvc.Remove(ctx, db, orgID, p.Target)
	case kindOrgActivate:
		return h.orgSvc.Activate(ctx, db, orgID, actorID)
	}
	return nil, fmt.Errorf("orgs: unknown change request kind %q", kind)
}

// ─── gate: direct apply for staff, request for everyone else ─────────────────

type gatedChange struct {
	kind     string
	payload  any
	okStatus int
	validate func() error // boundary check run before queueing; nil when the body has none
	apply    func(ctx context.Context, db dbx, orgID, actorID string) (any, error)
}

func (h *Handler) gate(w http.ResponseWriter, r *http.Request, c gatedChange) {
	ctx := r.Context()
	claims, ok := auth.GetClaims(ctx)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	orgCtx, ok := apimiddleware.OrgCtxOr403(w, r)
	if !ok {
		return
	}

	if apimiddleware.IsPlatformStaff(ctx, h.pool, claims.UserID) {
		var res any
		err := withTx(ctx, h.pool, func(tx pgx.Tx) (e error) {
			res, e = c.apply(ctx, tx, orgCtx.OrgID, claims.UserID)
			return e
		})
		if err != nil {
			h.writeGatedError(w, r, err)
			return
		}
		if c.okStatus == http.StatusNoContent {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		httputil.WriteJSON(w, c.okStatus, res)
		return
	}

	if c.validate != nil {
		if err := c.validate(); err != nil {
			h.writeGatedError(w, r, err)
			return
		}
	}
	cr, err := h.createChangeRequest(ctx, orgCtx.OrgID, claims.UserID, c.kind, c.payload)
	if err != nil {
		h.writeGatedError(w, r, err)
		return
	}
	httputil.WriteJSON(w, http.StatusAccepted, map[string]any{"pending": true, "change_request": cr})
}

func (h *Handler) writeGatedError(w http.ResponseWriter, r *http.Request, err error) {
	slog.WarnContext(r.Context(), "orgs: gated change failed", "error", err)
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, ErrDuplicatePending):
		httputil.WriteError(w, http.StatusConflict, "An identical change request is already awaiting approval.")
	case errors.Is(err, ErrChangeNotPending):
		httputil.WriteError(w, http.StatusConflict, "This change request has already been decided or cancelled.")
	case errors.Is(err, ErrSelfDecision):
		httputil.WriteError(w, http.StatusForbidden, "You cannot decide a change request you created.")
	case err.Error() == "invalid_domain":
		httputil.WriteError(w, http.StatusUnprocessableEntity, "Invalid domain name.")
	case err.Error() == "public_email_domain":
		httputil.WriteError(w, http.StatusUnprocessableEntity, "Public email domains cannot be used for org verification.")
	case err.Error() == "invalid_verification_method":
		httputil.WriteError(w, http.StatusUnprocessableEntity, "Verification method must be dns_txt.")
	case err.Error() == "domain_not_verified_or_not_found":
		httputil.WriteError(w, http.StatusNotFound, "Domain not found or not yet verified.")
	case errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation:
		httputil.WriteError(w, http.StatusConflict, "That domain is already registered.")
	default:
		h.mapOrgError(w, err)
	}
}

// ─── repo ────────────────────────────────────────────────────────────────────

type personRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ChangeRequest is the API shape of one org_change_requests row.
type ChangeRequest struct {
	ID           string          `json:"id"`
	OrgID        string          `json:"org_id"`
	OrgName      string          `json:"org_name"`
	Kind         string          `json:"kind"`
	Payload      json.RawMessage `json:"payload"`
	Status       string          `json:"status"`
	RequestedBy  personRef       `json:"requested_by"`
	DecidedBy    *personRef      `json:"decided_by"`
	DecisionNote *string         `json:"decision_note"`
	CreatedAt    time.Time       `json:"created_at"`
	DecidedAt    *time.Time      `json:"decided_at"`
}

const changeRequestSelect = `
	SELECT c.id, c.org_id, o.name, c.kind, c.payload, c.status,
	       c.requested_by, ru.name, c.decided_by, du.name, c.decision_note, c.created_at, c.decided_at
	  FROM org_change_requests c
	  JOIN organizations o ON o.id = c.org_id
	  JOIN users ru ON ru.id = c.requested_by
	  LEFT JOIN users du ON du.id = c.decided_by`

func scanChangeRequest(row pgx.CollectableRow) (ChangeRequest, error) {
	var (
		c         ChangeRequest
		decidedID *string
		decidedNm *string
	)
	if err := row.Scan(&c.ID, &c.OrgID, &c.OrgName, &c.Kind, &c.Payload, &c.Status,
		&c.RequestedBy.ID, &c.RequestedBy.Name, &decidedID, &decidedNm, &c.DecisionNote, &c.CreatedAt, &c.DecidedAt); err != nil {
		return c, err
	}
	if decidedID != nil {
		c.DecidedBy = &personRef{ID: *decidedID}
		if decidedNm != nil {
			c.DecidedBy.Name = *decidedNm
		}
	}
	return c, nil
}

func getChangeRequest(ctx context.Context, db dbx, id string) (*ChangeRequest, error) {
	rows, err := db.Query(ctx, changeRequestSelect+` WHERE c.id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("orgs: get change request: %w", err)
	}
	c, err := pgx.CollectOneRow(rows, scanChangeRequest)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("orgs: get change request: scan: %w", err)
	}
	return &c, nil
}

type changeRequestFilter struct {
	OrgID  string // "" = every org
	Status string // "" = every status
}

func listChangeRequests(ctx context.Context, db dbx, f changeRequestFilter, p pagination.Params) (pagination.Page[ChangeRequest], error) {
	var orgID *string
	if f.OrgID != "" {
		orgID = &f.OrgID
	}
	page, err := pagination.Query(ctx, db, p, pagination.Keyset[ChangeRequest]{
		Select: changeRequestSelect + `
		 WHERE ($1::uuid IS NULL OR c.org_id = $1::uuid)
		   AND ($2 = '' OR c.status = $2)`,
		Args:    []any{orgID, f.Status},
		TimeCol: "c.created_at",
		IDCol:   "c.id",
		Scan:    func(row pgx.Rows) (ChangeRequest, error) { return scanChangeRequest(row) },
		Key:     func(c ChangeRequest) (time.Time, string) { return c.CreatedAt, c.ID },
	})
	if err != nil {
		return pagination.Page[ChangeRequest]{}, fmt.Errorf("orgs: list change requests: %w", err)
	}
	return page, nil
}

func (h *Handler) createChangeRequest(ctx context.Context, orgID, userID, kind string, payload any) (*ChangeRequest, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("orgs: marshal change request payload: %w", err)
	}
	var id string
	err = withTx(ctx, h.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx,
			`INSERT INTO org_change_requests (org_id, kind, payload, requested_by)
			 VALUES ($1, $2, $3, $4) RETURNING id`,
			orgID, kind, raw, userID,
		).Scan(&id); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
				return ErrDuplicatePending
			}
			return fmt.Errorf("orgs: insert change request: %w", err)
		}
		return h.notifyStaffOfRequest(ctx, tx, id, orgID, userID, kind)
	})
	if err != nil {
		return nil, err
	}
	return getChangeRequest(ctx, h.pool, id)
}

// decideChangeRequest approves (applying the change) or rejects a pending
// request in one transaction. The row is locked first, so two staff members
// deciding at once cannot both win and the change is applied exactly once.
func (h *Handler) decideChangeRequest(ctx context.Context, id, deciderID string, approve bool, note string) (*ChangeRequest, error) {
	err := withTx(ctx, h.pool, func(tx pgx.Tx) error {
		var (
			orgID, kind, status, requestedBy string
			payload                          []byte
		)
		err := tx.QueryRow(ctx,
			`SELECT org_id, kind, payload, status, requested_by
			   FROM org_change_requests WHERE id = $1 FOR UPDATE`, id,
		).Scan(&orgID, &kind, &payload, &status, &requestedBy)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("orgs: lock change request: %w", err)
		}
		if status != crPending {
			return ErrChangeNotPending
		}
		if requestedBy == deciderID {
			return ErrSelfDecision
		}

		newStatus := crRejected
		if approve {
			if _, err := h.applyStored(ctx, tx, kind, orgID, deciderID, payload); err != nil {
				return err
			}
			newStatus = crApproved
		}
		var noteArg *string
		if note != "" {
			noteArg = &note
		}
		if _, err := tx.Exec(ctx,
			`UPDATE org_change_requests
			    SET status = $2, decided_by = $3, decided_at = now(), decision_note = $4
			  WHERE id = $1`,
			id, newStatus, deciderID, noteArg,
		); err != nil {
			return fmt.Errorf("orgs: mark change request %s: %w", newStatus, err)
		}
		writeAuditLog(ctx, tx, auditEntry{
			OrgID:       orgID,
			ActorUserID: &deciderID,
			Action:      "org_change_request." + newStatus,
			TargetType:  "org_change_request",
			TargetID:    &id,
			AfterState:  map[string]any{"kind": kind, "requested_by": requestedBy, "note": note},
		})
		if err := platformaudit.Record(ctx, tx, platformaudit.Entry{
			ActorID: deciderID, Action: "org_change_request." + newStatus,
			TargetType: platformaudit.TargetChangeReq, TargetID: id,
			After: map[string]any{"org_id": orgID, "kind": kind, "requested_by": requestedBy, "note": note},
		}); err != nil {
			return err
		}
		return h.notifyRequesterOfDecision(ctx, tx, id, kind, newStatus, requestedBy, note)
	})
	if err != nil {
		return nil, err
	}
	return getChangeRequest(ctx, h.pool, id)
}

func (h *Handler) cancelChangeRequest(ctx context.Context, orgID, id, actorID string) (*ChangeRequest, error) {
	err := withTx(ctx, h.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`UPDATE org_change_requests SET status = 'cancelled', decided_at = now()
			  WHERE id = $1 AND org_id = $2 AND status = 'pending'`, id, orgID)
		if err != nil {
			return fmt.Errorf("orgs: cancel change request: %w", err)
		}
		if tag.RowsAffected() == 0 {
			var exists bool
			if err := tx.QueryRow(ctx,
				`SELECT EXISTS(SELECT 1 FROM org_change_requests WHERE id = $1 AND org_id = $2)`, id, orgID,
			).Scan(&exists); err != nil {
				return fmt.Errorf("orgs: cancel change request: lookup: %w", err)
			}
			if !exists {
				return ErrNotFound
			}
			return ErrChangeNotPending
		}
		writeAuditLog(ctx, tx, auditEntry{
			OrgID:       orgID,
			ActorUserID: &actorID,
			Action:      "org_change_request.cancelled",
			TargetType:  "org_change_request",
			TargetID:    &id,
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return getChangeRequest(ctx, h.pool, id)
}

// ─── notifications ───────────────────────────────────────────────────────────
//
// E-mail jobs queued in the caller's transaction, keyed per request and
// recipient so a retry never mails twice (same pattern as accessrequests).

func (h *Handler) notifyStaffOfRequest(ctx context.Context, db dbx, id, orgID, requesterID, kind string) error {
	subject := "New organization change request"
	body := fmt.Sprintf("An organization owner asked to %s.\n\nReview it: %s%s",
		kindLabels[kind], h.cfg.FrontendURL, platformChangeRequestsPath)
	if _, err := db.Exec(ctx,
		`INSERT INTO jobs (handler, status, priority, payload, idempotency_key)
		 SELECT $1, 'queued', $2,
		        jsonb_build_object('type', 'notification', 'to', u.email, 'to_name', u.name,
		                           'template_data', jsonb_build_object('subject', $3::text,
		                               'body', ($4::text || E'\n\nOrganization: ' || o.name))),
		        'org_change_request:' || $5::text || ':' || u.id
		  FROM users u, organizations o
		 WHERE u.platform_role IN ('super_admin', 'platform_admin') AND u.status = 'active'
		   AND u.id <> $6 AND o.id = $7
		ON CONFLICT (idempotency_key) DO NOTHING`,
		emailSendHandler, jobs.PriorityNormal, subject, body, id, requesterID, orgID,
	); err != nil {
		return fmt.Errorf("orgs: notify staff of change request: %w", err)
	}
	return nil
}

func (h *Handler) notifyRequesterOfDecision(ctx context.Context, db dbx, id, kind, status, requesterID, note string) error {
	subject := "Your organization change request was " + status
	body := fmt.Sprintf("Your request to %s was %s.", kindLabels[kind], status)
	if note != "" {
		body += "\n\nNote from the reviewer: " + note
	}
	body += fmt.Sprintf("\n\nOrganization settings: %s%s", h.cfg.FrontendURL, orgSettingsPath)
	if _, err := db.Exec(ctx,
		`INSERT INTO jobs (handler, status, priority, payload, idempotency_key)
		 SELECT $1, 'queued', $2,
		        jsonb_build_object('type', 'notification', 'to', u.email, 'to_name', u.name,
		                           'template_data', jsonb_build_object('subject', $3::text, 'body', $4::text)),
		        'org_change_request_decision:' || $5::text
		  FROM users u WHERE u.id = $6
		ON CONFLICT (idempotency_key) DO NOTHING`,
		emailSendHandler, jobs.PriorityNormal, subject, body, id, requesterID,
	); err != nil {
		return fmt.Errorf("orgs: notify requester of decision: %w", err)
	}
	return nil
}

// ─── HTTP: org side ──────────────────────────────────────────────────────────

var changeRequestStatuses = map[string]bool{"": true, crPending: true, crApproved: true, crRejected: true, crCancelled: true}

// GET /api/orgs/{id}/change-requests?status=
func (h *Handler) handleOrgListChangeRequests(w http.ResponseWriter, r *http.Request) {
	orgCtx, ok := apimiddleware.OrgCtxOr403(w, r)
	if !ok {
		return
	}
	status := httputil.QueryStr(r, "status")
	if !changeRequestStatuses[status] {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"status": "Unknown status."})
		return
	}
	p, ok := httputil.PageParams(w, r)
	if !ok {
		return
	}
	page, err := listChangeRequests(r.Context(), h.pool, changeRequestFilter{OrgID: orgCtx.OrgID, Status: status}, p)
	if err != nil {
		h.writeGatedError(w, r, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

// DELETE /api/orgs/{id}/change-requests/{rid}
func (h *Handler) handleOrgCancelChangeRequest(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	orgCtx, ok := apimiddleware.OrgCtxOr403(w, r)
	if !ok {
		return
	}
	rid := chi.URLParam(r, "rid")
	if _, err := uuid.Parse(rid); err != nil {
		httputil.WriteError(w, http.StatusNotFound, "Change request not found.")
		return
	}
	cr, err := h.cancelChangeRequest(r.Context(), orgCtx.OrgID, rid, claims.UserID)
	if err != nil {
		h.writeGatedError(w, r, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, cr)
}

// ─── HTTP: platform staff side ───────────────────────────────────────────────

// GET /api/admin/change-requests?status=pending|all|approved|rejected|cancelled&org_id=
func (h *Handler) handleAdminListChangeRequests(w http.ResponseWriter, r *http.Request) {
	status := httputil.QueryStrDef(r, "status", crPending)
	if status == "all" {
		status = ""
	}
	if !changeRequestStatuses[status] {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"status": "Unknown status."})
		return
	}
	orgID := httputil.QueryStr(r, "org_id")
	if orgID != "" {
		if _, err := uuid.Parse(orgID); err != nil {
			httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"org_id": "Invalid organization id."})
			return
		}
	}
	p, ok := httputil.PageParams(w, r)
	if !ok {
		return
	}
	page, err := listChangeRequests(r.Context(), h.pool, changeRequestFilter{OrgID: orgID, Status: status}, p)
	if err != nil {
		h.writeGatedError(w, r, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

// POST /api/admin/change-requests/{id}/approve | /reject  body {note}
func (h *Handler) handleDecideChangeRequest(approve bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := auth.GetClaims(r.Context())
		if !ok {
			httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
			return
		}
		id := chi.URLParam(r, "id")
		if _, err := uuid.Parse(id); err != nil {
			httputil.WriteError(w, http.StatusNotFound, "Change request not found.")
			return
		}
		var req struct {
			Note string `json:"note"`
		}
		if !httputil.DecodeJSONAllowEmpty(w, r, &req) {
			return
		}
		note := strings.TrimSpace(req.Note)
		switch {
		case !approve && note == "":
			httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"note": "Tell the requester why it was rejected."})
			return
		case utf8.RuneCountInString(note) > maxDecisionNoteLen:
			httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"note": "Keep the note under 500 characters."})
			return
		}
		cr, err := h.decideChangeRequest(r.Context(), id, claims.UserID, approve, note)
		if err != nil {
			h.writeGatedError(w, r, err)
			return
		}
		httputil.WriteJSON(w, http.StatusOK, cr)
	}
}
