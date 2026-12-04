package orgs

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	kitmw "github.com/nayanjaiswal1/kit/middleware"

	"github.com/jackc/pgx/v5"
	"github.com/mindforge/backend/internal/auth"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/orgpolicy"
	"github.com/nayanjaiswal1/kit/httputil"
)

// Org security policies (required MFA, session limits, IP allowlist). Unlike
// the sign-in config next to it, these are applied directly by the holder of
// manage_security and audit-logged, not queued for platform approval: they only
// tighten access, and the lock-out guard protects the admin who sets them.

const (
	auditPolicyUpdated = "org_security_policy.updated"
	codeIPLockout      = "ip_lockout"
)

type authPolicyView struct {
	orgpolicy.Policy
	// MembersWithoutMFA is how many active members have no MFA enabled, so an
	// admin can see what switching the requirement on will affect.
	MembersWithoutMFA int `json:"members_without_mfa"`
	// MFADeadline is when members without MFA are locked out, nil if MFA is not required.
	MFADeadline *time.Time `json:"mfa_deadline"`
	// YourIP is the address the admin is connected from, for the allowlist form.
	YourIP string `json:"your_ip"`
}

type authPolicyRequest struct {
	orgpolicy.Policy
	// ConfirmLockout accepts an allowlist that excludes the admin's own address.
	ConfirmLockout bool `json:"confirm_lockout"`
}

func (h *Handler) policyView(r *http.Request, orgID string, p orgpolicy.Policy) (authPolicyView, error) {
	v := authPolicyView{Policy: p, YourIP: kitmw.ClientIP(r)}
	if d, ok := p.MFADeadline(); ok {
		v.MFADeadline = &d
	}
	if err := h.pool.QueryRow(r.Context(),
		`SELECT count(*) FROM org_members om
		 WHERE om.org_id = $1 AND om.status = 'active'
		   AND NOT EXISTS (SELECT 1 FROM user_mfa m WHERE m.user_id = om.user_id AND m.enabled_at IS NOT NULL)`,
		orgID,
	).Scan(&v.MembersWithoutMFA); err != nil {
		return v, fmt.Errorf("orgs: count members without mfa: %w", err)
	}
	return v, nil
}

func (h *Handler) handleGetAuthPolicy(w http.ResponseWriter, r *http.Request) {
	orgCtx, ok := apimiddleware.OrgCtxOr403(w, r)
	if !ok {
		return
	}
	p, err := orgpolicy.LoadFrom(r.Context(), h.pool, orgCtx.OrgID)
	if err == nil {
		var v authPolicyView
		if v, err = h.policyView(r, orgCtx.OrgID, p); err == nil {
			httputil.WriteJSON(w, http.StatusOK, v)
			return
		}
	}
	h.logPolicyErr(r, "load", err)
	httputil.WriteError(w, http.StatusInternalServerError, "Failed to load security policy.")
}

func (h *Handler) handlePutAuthPolicy(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	orgCtx, ok := apimiddleware.OrgCtxOr403(w, r)
	if !ok {
		return
	}
	var req authPolicyRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	next := req.Policy
	if err := next.Validate(); err != nil {
		httputil.WriteErrorCode(w, http.StatusUnprocessableEntity, "invalid_policy", err.Error())
		return
	}
	ip := kitmw.ClientIP(r)
	if !next.IPAllowed(ip) && !req.ConfirmLockout {
		httputil.WriteErrorCodeWithData(w, http.StatusConflict, codeIPLockout,
			"Your current IP address is not in this allowlist. Saving it would lock you out.",
			map[string]string{"your_ip": ip})
		return
	}

	var saved orgpolicy.Policy
	err := withTx(r.Context(), h.pool, func(tx pgx.Tx) error {
		before, err := orgpolicy.LoadFrom(r.Context(), tx, orgCtx.OrgID)
		if err != nil {
			return err
		}
		if err := orgpolicy.Save(r.Context(), tx, orgCtx.OrgID, next); err != nil {
			return err
		}
		if saved, err = orgpolicy.LoadFrom(r.Context(), tx, orgCtx.OrgID); err != nil {
			return err
		}
		ipAddr := ip
		writeAuditLog(r.Context(), tx, auditEntry{
			OrgID:       orgCtx.OrgID,
			ActorUserID: &claims.UserID,
			Action:      auditPolicyUpdated,
			TargetType:  "org_auth_config",
			TargetID:    &orgCtx.OrgID,
			BeforeState: before,
			AfterState:  saved,
			IPAddress:   &ipAddr,
		})
		return nil
	})
	if err != nil {
		h.logPolicyErr(r, "save", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to save security policy.")
		return
	}
	h.policy.Invalidate(r.Context(), orgCtx.OrgID)

	v, err := h.policyView(r, orgCtx.OrgID, saved)
	if err != nil {
		h.logPolicyErr(r, "view", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Saved, but failed to reload the policy.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, v)
}

func (h *Handler) logPolicyErr(r *http.Request, op string, err error) {
	if err != nil && !errors.Is(err, orgpolicy.ErrInvalid) {
		slog.ErrorContext(r.Context(), "orgs: security policy "+op, "err", err)
	}
}
