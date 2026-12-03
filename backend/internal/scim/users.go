package scim

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/authz/sysrole"
	"github.com/mindforge/backend/internal/session"
)

const (
	memberActive    = "active"
	memberSuspended = "suspended"
	memberRemoved   = "removed"

	pgUnique = "23505"
	// pgRaise is a trigger's RAISE EXCEPTION (the last-owner guard on org_members).
	pgRaise = "P0001"
)

// Service is the SCIM resource store. Every method takes the org id of the
// authenticated token and scopes every query by it.
type Service struct {
	pool  *pgxpool.Pool
	cache *session.Cache
	// invalidatePerms drops the cached permission set for (user, org); wired
	// from authz.Service.InvalidateUser. May be nil in tests.
	invalidatePerms func(ctx context.Context, userID, orgID string) error
	baseURL         string
}

// NewService builds the store. baseURL is the public SCIM root (no trailing
// slash) used for meta.location.
func NewService(pool *pgxpool.Pool, cache *session.Cache, invalidatePerms func(context.Context, string, string) error, baseURL string) *Service {
	return &Service{pool: pool, cache: cache, invalidatePerms: invalidatePerms, baseURL: strings.TrimRight(baseURL, "/")}
}

// userRow is one org membership joined to its user.
type userRow struct {
	memberID, userID, email, name, status string
	externalID                            *string
	created, updated                      time.Time
}

const userSelect = `m.id, m.user_id, u.email::text, u.name, m.status, m.scim_external_id, m.created_at, m.updated_at`

func scanUser(row pgx.Row) (userRow, error) {
	var r userRow
	err := row.Scan(&r.memberID, &r.userID, &r.email, &r.name, &r.status, &r.externalID, &r.created, &r.updated)
	return r, err
}

func (s *Service) userResource(r userRow) User {
	given, family := splitName(r.name)
	return User{
		Schemas:     []string{SchemaUser},
		ID:          r.memberID,
		ExternalID:  r.externalID,
		UserName:    r.email,
		Name:        Name{Formatted: r.name, GivenName: given, FamilyName: family},
		DisplayName: r.name,
		Emails:      []Email{{Value: r.email, Type: "work", Primary: true}},
		Active:      r.status == memberActive,
		Meta:        Meta{ResourceType: "User", Created: r.created, LastModified: r.updated, Location: s.baseURL + "/Users/" + r.memberID},
	}
}

// splitName splits a display name at its first space; users.name is one field.
func splitName(name string) (given, family string) {
	g, f, _ := strings.Cut(strings.TrimSpace(name), " ")
	return g, strings.TrimSpace(f)
}

func joinName(given, family string) string {
	return strings.TrimSpace(strings.TrimSpace(given) + " " + strings.TrimSpace(family))
}

// ListUsers pages the org's non-removed members. start is 1-based.
func (s *Service) ListUsers(ctx context.Context, orgID string, f *filter, start, count int) ([]User, int, error) {
	where, args := "m.org_id = $1 AND m.status <> 'removed'", []any{orgID}
	if f != nil {
		args = append(args, f.value)
		switch f.attr {
		case "username":
			where += " AND u.email = $2"
		case "externalid":
			where += " AND m.scim_external_id = $2"
		case "id":
			where += " AND m.id = $2::uuid"
		}
	}
	var total int
	if err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM org_members m JOIN users u ON u.id = m.user_id WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("scim: count users: %w", err)
	}
	out := []User{}
	if count == 0 {
		return out, total, nil
	}
	args = append(args, count, start-1)
	rows, err := s.pool.Query(ctx,
		fmt.Sprintf(`SELECT %s FROM org_members m JOIN users u ON u.id = m.user_id WHERE %s
		 ORDER BY m.created_at, m.id LIMIT $%d OFFSET $%d`, userSelect, where, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("scim: list users: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		r, err := scanUser(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scim: scan user: %w", err)
		}
		out = append(out, s.userResource(r))
	}
	return out, total, rows.Err()
}

type queryer interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func getUserRow(ctx context.Context, db queryer, orgID, id string, forUpdate bool) (userRow, error) {
	if _, err := uuid.Parse(id); err != nil {
		return userRow{}, errNotFound("User")
	}
	q := `SELECT ` + userSelect + ` FROM org_members m JOIN users u ON u.id = m.user_id
	      WHERE m.org_id = $1 AND m.id = $2 AND m.status <> 'removed'`
	if forUpdate {
		q += ` FOR UPDATE OF m`
	}
	r, err := scanUser(db.QueryRow(ctx, q, orgID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return userRow{}, errNotFound("User")
	}
	if err != nil {
		return userRow{}, fmt.Errorf("scim: get user: %w", err)
	}
	return r, nil
}

// GetUser returns one member of the org.
func (s *Service) GetUser(ctx context.Context, orgID, id string) (User, error) {
	r, err := getUserRow(ctx, s.pool, orgID, id, false)
	if err != nil {
		return User{}, err
	}
	return s.userResource(r), nil
}

// NewUser is a create request.
type NewUser struct {
	UserName    string
	ExternalID  *string
	DisplayName string
	Given       string
	Family      string
	Active      *bool
}

func (n NewUser) displayName() string {
	switch {
	case strings.TrimSpace(n.DisplayName) != "":
		return strings.TrimSpace(n.DisplayName)
	case joinName(n.Given, n.Family) != "":
		return joinName(n.Given, n.Family)
	}
	local, _, _ := strings.Cut(n.UserName, "@")
	return local
}

// normalizeEmail validates userName as a bare email address and returns it.
func normalizeEmail(userName string) (string, *Error) {
	addr, err := mail.ParseAddress(strings.TrimSpace(userName))
	if err != nil || addr.Address != strings.TrimSpace(userName) || len(addr.Address) > 254 {
		return "", errInvalid("invalidValue", "userName must be the member's email address.")
	}
	return addr.Address, nil
}

// requireVerifiedDomain rejects an email whose domain the org has not proven it owns.
// Without it a token could pull any platform user into the org by email.
func requireVerifiedDomain(ctx context.Context, db queryer, orgID, email string) *Error {
	_, domain, _ := strings.Cut(email, "@")
	var ok bool
	if err := db.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM org_domains WHERE org_id = $1 AND verified AND lower(domain) = lower($2))`,
		orgID, domain).Scan(&ok); err != nil {
		return &Error{Status: 500, Detail: "Could not check the email domain."}
	}
	if !ok {
		return errInvalid("invalidValue", "The email domain "+domain+" is not a verified domain of this organisation.")
	}
	return nil
}

// seatAvailable locks the org row (serialising concurrent activations) and
// reports whether one more active member fits under seat_limit.
func seatAvailable(ctx context.Context, tx pgx.Tx, orgID string) (bool, error) {
	var limit *int
	var active int
	if err := tx.QueryRow(ctx,
		`SELECT o.seat_limit, (SELECT count(*) FROM org_members WHERE org_id = o.id AND status = 'active')
		 FROM organizations o WHERE o.id = $1 FOR UPDATE`, orgID).Scan(&limit, &active); err != nil {
		return false, fmt.Errorf("scim: seat check: %w", err)
	}
	return limit == nil || active < *limit, nil
}

var errSeats = &Error{Status: 403, Detail: "The organisation has no free seats."}

func uniqueViolation(err error) (constraint string, ok bool) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgUnique {
		return pgErr.ConstraintName, true
	}
	return "", false
}

// CreateUser provisions a member. An existing platform user with that email is
// linked rather than duplicated; a previously removed member is reinstated as a learner.
func (s *Service) CreateUser(ctx context.Context, orgID string, in NewUser) (User, error) {
	email, e := normalizeEmail(in.UserName)
	if e != nil {
		return User{}, e
	}
	active := in.Active == nil || *in.Active
	var memberID string
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		seat, err := seatAvailable(ctx, tx, orgID)
		if err != nil {
			return err
		}
		if e := requireVerifiedDomain(ctx, tx, orgID, email); e != nil {
			return e
		}
		var userID string
		err = tx.QueryRow(ctx,
			`INSERT INTO users (email, name, email_verified) VALUES ($1, $2, true)
			 ON CONFLICT (email) DO NOTHING RETURNING id`, email, in.displayName()).Scan(&userID)
		if errors.Is(err, pgx.ErrNoRows) {
			err = tx.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, email).Scan(&userID)
		}
		if err != nil {
			return fmt.Errorf("scim: resolve user: %w", err)
		}

		var prevRole, prevStatus string
		err = tx.QueryRow(ctx, `SELECT id, role, status FROM org_members WHERE org_id = $1 AND user_id = $2 FOR UPDATE`, orgID, userID).
			Scan(&memberID, &prevRole, &prevStatus)
		switch {
		case err == nil && prevStatus != memberRemoved:
			return errConflict("uniqueness", "A user with this userName already exists.")
		case err != nil && !errors.Is(err, pgx.ErrNoRows):
			return fmt.Errorf("scim: find membership: %w", err)
		}
		status := memberSuspended
		if active {
			if !seat {
				return errSeats
			}
			status = memberActive
		}
		if errors.Is(err, pgx.ErrNoRows) {
			err = tx.QueryRow(ctx,
				`INSERT INTO org_members (org_id, user_id, role, status, scim_external_id) VALUES ($1, $2, 'learner', $3, $4) RETURNING id`,
				orgID, userID, status, in.ExternalID).Scan(&memberID)
			prevRole = ""
		} else {
			_, err = tx.Exec(ctx,
				`UPDATE org_members SET role = 'learner', status = $2, scim_external_id = $3, updated_at = now() WHERE id = $1`,
				memberID, status, in.ExternalID)
		}
		if err != nil {
			return fmt.Errorf("scim: save membership: %w", err)
		}
		if err := sysrole.Sync(ctx, tx, orgID, userID, "learner", prevRole); err != nil {
			return fmt.Errorf("scim: sync roles: %w", err)
		}
		return writeAudit(ctx, tx, orgID, nil, "scim.user.provisioned", "member", &memberID, nil,
			map[string]any{"email": email, "status": status})
	})
	if c, ok := uniqueViolation(err); ok {
		if strings.Contains(c, "scim_external") {
			return User{}, errConflict("uniqueness", "A user with this externalId already exists.")
		}
		return User{}, errConflict("uniqueness", "A user with this userName already exists.")
	}
	if err != nil {
		return User{}, wrap("create user", err)
	}
	// A reinstated member may have held a role whose cached permissions are now stale.
	s.afterStatusChange(ctx, orgID, memberID)
	return s.GetUser(ctx, orgID, memberID)
}

// wrap leaves protocol errors alone and wraps everything else.
func wrap(what string, err error) error {
	var se *Error
	if errors.As(err, &se) {
		return se
	}
	return fmt.Errorf("scim: %s: %w", what, err)
}

// afterStatusChange drops the member's cached session version and permissions so
// a suspension or reinstatement applies on their next request.
func (s *Service) afterStatusChange(ctx context.Context, orgID, memberID string) {
	var userID string
	if err := s.pool.QueryRow(ctx, `SELECT user_id FROM org_members WHERE id = $1 AND org_id = $2`, memberID, orgID).Scan(&userID); err != nil {
		return
	}
	s.invalidateUser(ctx, orgID, userID)
}

func (s *Service) invalidateUser(ctx context.Context, orgID, userID string) {
	if s.cache != nil {
		s.cache.InvalidateVersionCache(ctx, userID)
	}
	if s.invalidatePerms != nil {
		_ = s.invalidatePerms(ctx, userID, orgID)
	}
}

// UpdateUser applies changes to a member. Absent attributes are left as they are.
func (s *Service) UpdateUser(ctx context.Context, orgID, id string, c UserChanges) (User, error) {
	var userID string
	var statusChanged bool
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		cur, err := getUserRow(ctx, tx, orgID, id, true)
		if err != nil {
			return err
		}
		userID = cur.userID
		after := map[string]any{}

		// users.name / users.email belong to the person, not to this org: only
		// change them while this is the person's sole membership.
		sole := false
		if c.UserName != nil || c.DisplayName != nil || c.GivenName != nil || c.FamilyName != nil {
			if err := tx.QueryRow(ctx,
				`SELECT NOT EXISTS (SELECT 1 FROM org_members WHERE user_id = $1 AND org_id <> $2 AND status <> 'removed')`,
				cur.userID, orgID).Scan(&sole); err != nil {
				return fmt.Errorf("scim: sole membership: %w", err)
			}
		}
		if c.UserName != nil && !strings.EqualFold(*c.UserName, cur.email) {
			email, e := normalizeEmail(*c.UserName)
			if e != nil {
				return e
			}
			if !sole {
				return errInvalid("mutability", "userName cannot change for a user who belongs to another organisation.")
			}
			if e := requireVerifiedDomain(ctx, tx, orgID, email); e != nil {
				return e
			}
			if _, err := tx.Exec(ctx, `UPDATE users SET email = $2, updated_at = now() WHERE id = $1`, cur.userID, email); err != nil {
				return err
			}
			after["email"] = email
		}
		if name, ok := c.newName(cur.name); ok && sole && name != cur.name {
			if _, err := tx.Exec(ctx, `UPDATE users SET name = $2, updated_at = now() WHERE id = $1`, cur.userID, name); err != nil {
				return err
			}
			after["name"] = name
		}
		if c.ExternalID.Set {
			if _, err := tx.Exec(ctx, `UPDATE org_members SET scim_external_id = $2, updated_at = now() WHERE id = $1`, cur.memberID, c.ExternalID.Value); err != nil {
				return err
			}
			after["external_id"] = c.ExternalID.Value
		}
		if c.Active != nil && *c.Active != (cur.status == memberActive) {
			next := memberSuspended
			if *c.Active {
				if seat, err := seatAvailable(ctx, tx, orgID); err != nil {
					return err
				} else if !seat {
					return errSeats
				}
				next = memberActive
			}
			if _, err := tx.Exec(ctx, `UPDATE org_members SET status = $2, updated_at = now() WHERE id = $1`, cur.memberID, next); err != nil {
				if isLastOwner(err) {
					return errLastOwner
				}
				return err
			}
			// Retire tokens the member already holds so a suspension is immediate.
			if _, err := tx.Exec(ctx, `UPDATE users SET session_version = session_version + 1 WHERE id = $1`, cur.userID); err != nil {
				return err
			}
			statusChanged = true
			after["status"] = next
		}
		if len(after) == 0 {
			return nil
		}
		action := "scim.user.updated"
		if _, ok := after["status"]; ok {
			action = map[string]string{memberSuspended: "scim.user.deactivated", memberActive: "scim.user.reactivated"}[after["status"].(string)]
		}
		return writeAudit(ctx, tx, orgID, nil, action, "member", &cur.memberID, map[string]any{"status": cur.status}, after)
	})
	if c, ok := uniqueViolation(err); ok {
		if strings.Contains(c, "scim_external") {
			return User{}, errConflict("uniqueness", "A user with this externalId already exists.")
		}
		return User{}, errConflict("uniqueness", "A user with this userName already exists.")
	}
	if err != nil {
		return User{}, wrap("update user", err)
	}
	if statusChanged {
		s.invalidateUser(ctx, orgID, userID)
	}
	return s.GetUser(ctx, orgID, id)
}

func isLastOwner(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == pgRaise && strings.Contains(pgErr.Message, "last active owner")
}

// newName resolves the name the changes ask for, given the current one.
func (c UserChanges) newName(current string) (string, bool) {
	switch {
	case c.DisplayName != nil && strings.TrimSpace(*c.DisplayName) != "":
		return strings.TrimSpace(*c.DisplayName), true
	case c.GivenName != nil || c.FamilyName != nil:
		g, f := splitName(current)
		if c.GivenName != nil {
			g = *c.GivenName
		}
		if c.FamilyName != nil {
			f = *c.FamilyName
		}
		if n := joinName(g, f); n != "" {
			return n, true
		}
	}
	return "", false
}

// DeactivateUser suspends the membership. Nothing is deleted; a repeat call is a no-op.
func (s *Service) DeactivateUser(ctx context.Context, orgID, id string) error {
	off := false
	_, err := s.UpdateUser(ctx, orgID, id, UserChanges{Active: &off})
	return err
}
