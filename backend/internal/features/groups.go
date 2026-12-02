package features

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/pagination"
	"github.com/mindforge/backend/internal/platformaudit"
)

// Feature groups (preview cohorts): a feature assigned to a group is available
// only to that group's members until it is removed from every group.

// previewableKeys are the keys a group can hold. A key belongs here only when
// everything that reaches the feature checks it: its REST routes mount
// RequireFeature, its pages call requireAccess, and its MCP tools map to it
// (mcpconnect scopeFeature or mcpTool.Feature). Any other key would only hide
// links, which is not a restriction. Each must also be in alwaysOrgEnabled and
// alwaysEntitled.
var previewableKeys = []string{
	"assessments",
	"captures",
	"certificates",
	"gitlab_integration",
	"knowledge_memory",
	"practice_ai",
	"system_design",
	"wiki",
}

const (
	maxGroupNameLen        = 60
	maxGroupDescriptionLen = 200

	actionGroupCreated        = "feature_group.created"
	actionOrgFeatureSet       = "org_feature.set"
	actionOrgFeatureCleared   = "org_feature.cleared"
	actionGroupFeatureAdded   = "feature_group.feature_added"
	actionGroupFeatureRemoved = "feature_group.feature_removed"
	actionGroupMemberAdded    = "feature_group.member_added"
	actionGroupMemberRemoved  = "feature_group.member_removed"
	actionOrgFlagSet          = "org_feature_flag.set"
	actionOrgFlagCleared      = "org_feature_flag.cleared"
)

// groupSlugPattern mirrors the feature_groups.slug CHECK constraint.
var groupSlugPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{1,31}$`)

var (
	ErrGroupNotFound   = errors.New("features: group not found")
	ErrGroupExists     = errors.New("features: group already exists")
	ErrUserNotFound    = errors.New("features: user not found")
	ErrEmailUnverified = errors.New("features: user has not verified their email")
)

// Group is one feature group with the keys it has in preview.
type Group struct {
	Slug        string   `json:"slug"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Features    []string `json:"features"`
	MemberCount int      `json:"member_count"`
}

// GroupMember is one account in a feature group.
type GroupMember struct {
	UserID  string    `json:"user_id"`
	Name    string    `json:"name"`
	Email   string    `json:"email"`
	AddedAt time.Time `json:"added_at"`
}

// ListGroups returns every group. The set is curated by platform staff, so it is not paginated.
func (r *Repo) ListGroups(ctx context.Context) ([]Group, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT g.slug, g.name, g.description,
		        ARRAY(SELECT feature_key FROM feature_group_features f WHERE f.group_slug = g.slug ORDER BY 1),
		        (SELECT count(*) FROM feature_group_members m WHERE m.group_slug = g.slug)
		   FROM feature_groups g ORDER BY g.slug`)
	if err != nil {
		return nil, fmt.Errorf("features: list groups: %w", err)
	}
	groups, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Group])
	if err != nil {
		return nil, fmt.Errorf("features: scan groups: %w", err)
	}
	return groups, nil
}

// ListGroupMembers pages through a group's members, newest first.
func (r *Repo) ListGroupMembers(ctx context.Context, slug string, p pagination.Params) (pagination.Page[GroupMember], error) {
	page, err := pagination.Query(ctx, r.pool, p, pagination.Keyset[GroupMember]{
		Select: `SELECT u.id, u.name, u.email, m.created_at
		           FROM feature_group_members m JOIN users u ON u.id = m.user_id
		          WHERE m.group_slug = $1`,
		Args:    []any{slug},
		TimeCol: "m.created_at",
		IDCol:   "m.user_id",
		Scan: func(rows pgx.Rows) (GroupMember, error) {
			var m GroupMember
			err := rows.Scan(&m.UserID, &m.Name, &m.Email, &m.AddedAt)
			return m, err
		},
		Key: func(m GroupMember) (time.Time, string) { return m.AddedAt, m.UserID },
	})
	if err != nil {
		return page, fmt.Errorf("features: list group members: %w", err)
	}
	return page, nil
}

// writeAudited runs one group write and its platform audit row in a
// transaction. A statement that changes nothing (a repeat) is not audited and
// reports changed = false.
func (r *Repo) writeAudited(ctx context.Context, actorID, action, targetUserID string, detail map[string]string, sql string, args ...any) (changed bool, err error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("features: %s: begin: %w", action, err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit

	tag, err := tx.Exec(ctx, sql, args...)
	if err != nil {
		return false, fmt.Errorf("features: %s: %w", action, err)
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}
	entry := platformaudit.Entry{ActorID: actorID, Action: action, After: detail}
	if targetUserID != "" {
		entry.TargetType, entry.TargetID = platformaudit.TargetUser, targetUserID
	} else {
		entry.TargetType, entry.TargetID = platformaudit.TargetFeatureGroup, detail["group"]
	}
	if err := platformaudit.Record(ctx, tx, entry); err != nil {
		return false, fmt.Errorf("features: %s: %w", action, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("features: %s: commit: %w", action, err)
	}
	return true, nil
}

func (r *Repo) requireGroup(ctx context.Context, slug string) error {
	var exists bool
	if err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM feature_groups WHERE slug = $1)`, slug).Scan(&exists); err != nil {
		return fmt.Errorf("features: find group: %w", err)
	}
	if !exists {
		return ErrGroupNotFound
	}
	return nil
}

// ListGroups returns every group and the keys any group can hold.
func (s *Service) ListGroups(ctx context.Context) ([]Group, []string, error) {
	groups, err := s.repo.ListGroups(ctx)
	if err != nil {
		return nil, nil, err
	}
	return groups, previewableKeys, nil
}

// ValidateGroup trims the input and returns the field errors, empty when valid.
func ValidateGroup(g *Group) map[string]string {
	g.Slug, g.Name, g.Description = strings.TrimSpace(g.Slug), strings.TrimSpace(g.Name), strings.TrimSpace(g.Description)
	fields := map[string]string{}
	if !groupSlugPattern.MatchString(g.Slug) {
		fields["slug"] = "Use 2 to 32 lowercase letters, digits or hyphens, starting with a letter."
	}
	if g.Name == "" || len([]rune(g.Name)) > maxGroupNameLen {
		fields["name"] = fmt.Sprintf("Enter a name of up to %d characters.", maxGroupNameLen)
	}
	if len([]rune(g.Description)) > maxGroupDescriptionLen {
		fields["description"] = fmt.Sprintf("Keep the description to %d characters or fewer.", maxGroupDescriptionLen)
	}
	return fields
}

// CreateGroup adds an empty group; the caller has run ValidateGroup.
func (s *Service) CreateGroup(ctx context.Context, actorID string, g Group) error {
	created, err := s.repo.writeAudited(ctx, actorID, actionGroupCreated, "", map[string]string{"group": g.Slug},
		`INSERT INTO feature_groups (slug, name, description) VALUES ($1, $2, $3) ON CONFLICT (slug) DO NOTHING`,
		g.Slug, g.Name, g.Description)
	if err == nil && !created {
		return ErrGroupExists
	}
	return err
}

// SetGroupFeature adds key to the group's preview, or removes it. Removing it
// from its last group releases the feature to everyone.
func (s *Service) SetGroupFeature(ctx context.Context, actorID, slug, key string, assigned bool) error {
	// Removal skips the key check, so a key retired from the code can still be cleared.
	if assigned && !slices.Contains(previewableKeys, key) {
		return ErrUnknownFeatureKey
	}
	if err := s.repo.requireGroup(ctx, slug); err != nil {
		return err
	}
	action, sql := actionGroupFeatureRemoved, `DELETE FROM feature_group_features WHERE group_slug = $1 AND feature_key = $2`
	if assigned {
		action, sql = actionGroupFeatureAdded, `INSERT INTO feature_group_features (group_slug, feature_key) VALUES ($1, $2) ON CONFLICT DO NOTHING`
	}
	_, err := s.repo.writeAudited(ctx, actorID, action, "", map[string]string{"group": slug, "feature": key}, sql, slug, key)
	return err
}

// ListGroupMembers pages through the members of an existing group.
func (s *Service) ListGroupMembers(ctx context.Context, slug string, p pagination.Params) (pagination.Page[GroupMember], error) {
	if err := s.repo.requireGroup(ctx, slug); err != nil {
		return pagination.Page[GroupMember]{}, err
	}
	return s.repo.ListGroupMembers(ctx, slug, p)
}

// AddGroupMember adds the active account with exactly this email. The email must
// be verified, so signing up with someone else's address gains nothing.
func (s *Service) AddGroupMember(ctx context.Context, actorID, slug, email string) error {
	if err := s.repo.requireGroup(ctx, slug); err != nil {
		return err
	}
	var userID string
	var verified bool
	err := s.repo.pool.QueryRow(ctx,
		`SELECT id, email_verified FROM users WHERE lower(email) = lower($1) AND status = 'active'
		  ORDER BY email_verified DESC LIMIT 1`, strings.TrimSpace(email),
	).Scan(&userID, &verified)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrUserNotFound
	}
	if err != nil {
		return fmt.Errorf("features: find group candidate: %w", err)
	}
	if !verified {
		return ErrEmailUnverified
	}
	_, err = s.repo.writeAudited(ctx, actorID, actionGroupMemberAdded, userID, map[string]string{"group": slug},
		`INSERT INTO feature_group_members (group_slug, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, slug, userID)
	return err
}

// RemoveGroupMember takes userID out of the group.
func (s *Service) RemoveGroupMember(ctx context.Context, actorID, slug, userID string) error {
	if err := s.repo.requireGroup(ctx, slug); err != nil {
		return err
	}
	_, err := s.repo.writeAudited(ctx, actorID, actionGroupMemberRemoved, userID, map[string]string{"group": slug},
		`DELETE FROM feature_group_members WHERE group_slug = $1 AND user_id = $2`, slug, userID)
	return err
}
