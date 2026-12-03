// Package orgpolicy holds an org's security policies — required MFA, session
// lifetime and idle timeout, sign-in IP allowlist — and the pure rules that
// decide whether a request, a session or an account satisfies them. The
// middleware, the sign-in MFA gate and the org-switch handler all ask it, so the
// rules live in one place.
package orgpolicy

import (
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"time"
)

// Limits mirrored from the org_auth_config CHECK constraints.
const (
	MaxAllowlistEntries = 100
	MinSessionMax       = 15
	MaxSessionMax       = 43200
	MinSessionIdle      = 5
	MaxSessionIdle      = 10080
	MaxGraceDays        = 90
)

// Violation codes. They are the `code` of the 403/401 body, so the frontend can
// route the user to the right place.
const (
	CodeIPBlocked      = "org_ip_blocked"
	CodeMFARequired    = "org_mfa_required"
	CodeSessionExpired = "org_session_expired"
)

// Policy is one org's security policy. The zero value enforces nothing.
type Policy struct {
	RequireMFA       bool       `json:"require_mfa"`
	MFAGraceDays     int        `json:"mfa_grace_days"`
	MFARequiredSince *time.Time `json:"mfa_required_since"`
	SessionMaxMin    *int       `json:"session_max_minutes"`
	SessionIdleMin   *int       `json:"session_idle_minutes"`
	IPAllowlist      []string   `json:"ip_allowlist"`
}

// None reports whether the policy enforces nothing, so callers can skip work.
func (p Policy) None() bool {
	return !p.RequireMFA && p.SessionMaxMin == nil && p.SessionIdleMin == nil && len(p.IPAllowlist) == 0
}

// IPAllowed reports whether ip may use the org. An empty allowlist allows all;
// an unparseable address is denied when a list is set.
func (p Policy) IPAllowed(ip string) bool {
	if len(p.IPAllowlist) == 0 {
		return true
	}
	addr, err := netip.ParseAddr(strings.TrimSpace(ip))
	if err != nil {
		return false
	}
	addr = addr.Unmap()
	for _, c := range p.IPAllowlist {
		if pfx, err := netip.ParsePrefix(c); err == nil && pfx.Contains(addr) {
			return true
		}
	}
	return false
}

// MFADeadline is the moment members without MFA are locked out; ok is false
// when MFA is not required.
func (p Policy) MFADeadline() (deadline time.Time, ok bool) {
	if !p.RequireMFA || p.MFARequiredSince == nil {
		return time.Time{}, false
	}
	return p.MFARequiredSince.Add(time.Duration(p.MFAGraceDays) * 24 * time.Hour), true
}

// MFAEnforced reports whether a member without MFA must enrol now: the
// requirement is on and its grace period is over.
func (p Policy) MFAEnforced(now time.Time) bool {
	d, ok := p.MFADeadline()
	return ok && !now.Before(d)
}

// SessionExpired reports whether a session started at `started`, last active at
// `lastSeen` (zero = unknown), has outlived the policy.
func (p Policy) SessionExpired(started, lastSeen, now time.Time) bool {
	if p.SessionMaxMin != nil && now.Sub(started) >= time.Duration(*p.SessionMaxMin)*time.Minute {
		return true
	}
	if p.SessionIdleMin != nil && !lastSeen.IsZero() && now.Sub(lastSeen) >= time.Duration(*p.SessionIdleMin)*time.Minute {
		return true
	}
	return false
}

// ErrInvalid wraps every validation failure of an update.
var ErrInvalid = errors.New("invalid security policy")

// Validate checks and normalises a policy an admin submitted: allowlist entries
// become canonical masked CIDRs (a bare address is a single-host range), and the
// idle timeout may not exceed the maximum lifetime.
func (p *Policy) Validate() error {
	if p.MFAGraceDays < 0 || p.MFAGraceDays > MaxGraceDays {
		return fmt.Errorf("%w: MFA grace period must be 0–%d days", ErrInvalid, MaxGraceDays)
	}
	if p.SessionMaxMin != nil && (*p.SessionMaxMin < MinSessionMax || *p.SessionMaxMin > MaxSessionMax) {
		return fmt.Errorf("%w: session lifetime must be %d–%d minutes", ErrInvalid, MinSessionMax, MaxSessionMax)
	}
	if p.SessionIdleMin != nil && (*p.SessionIdleMin < MinSessionIdle || *p.SessionIdleMin > MaxSessionIdle) {
		return fmt.Errorf("%w: idle timeout must be %d–%d minutes", ErrInvalid, MinSessionIdle, MaxSessionIdle)
	}
	if p.SessionMaxMin != nil && p.SessionIdleMin != nil && *p.SessionIdleMin > *p.SessionMaxMin {
		return fmt.Errorf("%w: idle timeout cannot be longer than the session lifetime", ErrInvalid)
	}
	list, err := NormalizeCIDRs(p.IPAllowlist)
	if err != nil {
		return err
	}
	p.IPAllowlist = list
	return nil
}

// NormalizeCIDRs canonicalises and de-duplicates an allowlist, always returning
// a non-nil slice.
func NormalizeCIDRs(in []string) ([]string, error) {
	out := make([]string, 0, len(in))
	seen := make(map[string]bool, len(in))
	for _, raw := range in {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		var pfx netip.Prefix
		if strings.Contains(s, "/") {
			p, err := netip.ParsePrefix(s)
			if err != nil {
				return nil, fmt.Errorf("%w: %q is not a valid CIDR range", ErrInvalid, s)
			}
			pfx = p
		} else {
			a, err := netip.ParseAddr(s)
			if err != nil {
				return nil, fmt.Errorf("%w: %q is not a valid IP address", ErrInvalid, s)
			}
			pfx = netip.PrefixFrom(a, a.BitLen())
		}
		pfx = netip.PrefixFrom(pfx.Addr().Unmap(), pfx.Bits()).Masked()
		if pfx.Addr().Is4In6() || !pfx.IsValid() {
			return nil, fmt.Errorf("%w: %q is not a valid CIDR range", ErrInvalid, s)
		}
		key := pfx.String()
		if !seen[key] {
			seen[key] = true
			out = append(out, key)
		}
	}
	if len(out) > MaxAllowlistEntries {
		return nil, fmt.Errorf("%w: at most %d IP ranges are allowed", ErrInvalid, MaxAllowlistEntries)
	}
	return out, nil
}
