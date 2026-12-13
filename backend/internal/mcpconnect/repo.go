package mcpconnect

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/nayanjaiswal1/kit/authtoken"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound     = errors.New("mcpconnect: not found")
	ErrExpired      = errors.New("mcpconnect: expired")
	ErrInvalidGrant = errors.New("mcpconnect: invalid grant")
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) OrgAIConnectorEnabled(ctx context.Context, orgID string) (bool, error) {
	var raw []byte
	err := r.pool.QueryRow(ctx,
		`SELECT COALESCE(ai_connector, '{}'::jsonb) FROM org_settings WHERE org_id = $1`,
		orgID,
	).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("mcpconnect: org ai connector enabled: %w", err)
	}

	enabled := true
	if len(raw) > 2 {
		type aiConnectorJSON struct {
			Enabled *bool `json:"enabled"`
		}
		var parsed aiConnectorJSON
		if err := json.Unmarshal(raw, &parsed); err != nil {
			return false, fmt.Errorf("mcpconnect: unmarshal ai connector config: %w", err)
		}
		if parsed.Enabled != nil {
			enabled = *parsed.Enabled
		}
	}
	return enabled, nil
}

func (r *Repo) RegisterClient(ctx context.Context, clientID, clientName string, redirectURIs []string) (Client, error) {
	c := Client{ClientID: clientID, ClientName: clientName, RedirectURIs: redirectURIs}
	err := r.pool.QueryRow(ctx,
		`INSERT INTO mcp_clients (client_id, client_name, redirect_uris)
		 VALUES ($1,$2,$3) RETURNING created_at`,
		c.ClientID, c.ClientName, c.RedirectURIs,
	).Scan(&c.CreatedAt)
	if err != nil {
		return Client{}, fmt.Errorf("mcpconnect: register client: %w", err)
	}
	return c, nil
}

func (r *Repo) GetClient(ctx context.Context, clientID string) (Client, error) {
	var c Client
	err := r.pool.QueryRow(ctx,
		`SELECT client_id, client_name, redirect_uris, created_at FROM mcp_clients WHERE client_id = $1`,
		clientID,
	).Scan(&c.ClientID, &c.ClientName, &c.RedirectURIs, &c.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Client{}, ErrNotFound
		}
		return Client{}, fmt.Errorf("mcpconnect: get client: %w", err)
	}
	return c, nil
}

func (r *Repo) InsertAuthCode(ctx context.Context, code AuthCode) error {
	payloadJSON, err := json.Marshal(map[string]interface{}{
		"client_id":      code.ClientID,
		"scopes":         code.Scopes,
		"code_challenge": code.CodeChallenge,
		"redirect_uri":   code.RedirectURI,
	})
	if err != nil {
		return fmt.Errorf("mcpconnect: marshal auth code payload: %w", err)
	}

	_, err = r.pool.Exec(ctx,
		`INSERT INTO auth_tokens (purpose, token_hash, org_id, user_id, payload, expires_at)
		 VALUES ('mcp_auth_code', $1, $2, $3, $4::jsonb, $5)`,
		authtoken.Hash(code.Code), code.OrgID, code.UserID, string(payloadJSON), code.ExpiresAt,
	)
	if err != nil {
		return fmt.Errorf("mcpconnect: insert auth code: %w", err)
	}
	return nil
}

func (r *Repo) ConsumeAuthCode(ctx context.Context, code string) (AuthCode, error) {
	var ac AuthCode
	var payloadRaw []byte
	err := r.pool.QueryRow(ctx,
		`DELETE FROM auth_tokens WHERE purpose = 'mcp_auth_code' AND token_hash = $1
		 RETURNING token_hash, org_id, user_id, payload, expires_at`,
		authtoken.Hash(code),
	).Scan(&ac.Code, &ac.OrgID, &ac.UserID, &payloadRaw, &ac.ExpiresAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AuthCode{}, ErrInvalidGrant
		}
		return AuthCode{}, fmt.Errorf("mcpconnect: consume auth code: %w", err)
	}
	ac.Code = code
	if time.Now().After(ac.ExpiresAt) {
		return AuthCode{}, ErrExpired
	}

	type authCodePayload struct {
		ClientID      string   `json:"client_id"`
		Scopes        []string `json:"scopes"`
		CodeChallenge string   `json:"code_challenge"`
		RedirectURI   string   `json:"redirect_uri"`
	}
	var payload authCodePayload
	if err := json.Unmarshal(payloadRaw, &payload); err != nil {
		return AuthCode{}, fmt.Errorf("mcpconnect: unmarshal auth code payload: %w", err)
	}

	ac.ClientID = payload.ClientID
	ac.Scopes = payload.Scopes
	ac.CodeChallenge = payload.CodeChallenge
	ac.RedirectURI = payload.RedirectURI

	return ac, nil
}

func (r *Repo) UpsertConnection(ctx context.Context, orgID, userID, clientID string, scopes []string, refreshTokenHash string, refreshExpiresAt time.Time) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx,
		`INSERT INTO mcp_connections (org_id, user_id, client_id, scopes, refresh_token_hash, refresh_token_expires_at, status)
		 VALUES ($1,$2,$3,$4,$5,$6,'active')
		 ON CONFLICT (user_id, client_id) DO UPDATE
		   SET scopes = EXCLUDED.scopes,
		       refresh_token_hash = EXCLUDED.refresh_token_hash,
		       refresh_token_expires_at = EXCLUDED.refresh_token_expires_at,
		       previous_refresh_token_hash = NULL,
		       status = 'active',
		       revoked_at = NULL
		 RETURNING id`,
		orgID, userID, clientID, scopes, refreshTokenHash, refreshExpiresAt,
	).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("mcpconnect: upsert connection: %w", err)
	}
	return id, nil
}

func (r *Repo) ActiveConnectionScopes(ctx context.Context, userID, clientID string) ([]string, error) {
	var scopes []string
	err := r.pool.QueryRow(ctx,
		`SELECT scopes FROM mcp_connections WHERE user_id = $1 AND client_id = $2 AND status = 'active'`,
		userID, clientID).Scan(&scopes)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("mcpconnect: active connection scopes: %w", err)
	}
	return scopes, nil
}

type connectionRow struct {
	ID       string
	OrgID    string
	UserID   string
	ClientID string
	Scopes   []string
	Status   string
}

func liveConnectionPredicate(conn string) string {
	return ` AND EXISTS (SELECT 1 FROM users u WHERE u.id = ` + conn + `.user_id AND u.status = 'active')
	 AND EXISTS (SELECT 1 FROM org_members om WHERE om.org_id = ` + conn + `.org_id AND om.user_id = ` + conn + `.user_id AND om.status = 'active')`
}

const refreshTokenMatch = `(refresh_token_hash = $1 OR (previous_refresh_token_hash = $1
	AND refresh_rotated_at IS NOT NULL AND (last_used_at IS NULL OR last_used_at < refresh_rotated_at)))`

func (r *Repo) GetConnectionByRefreshHash(ctx context.Context, hash string) (connectionRow, error) {
	var c connectionRow
	err := r.pool.QueryRow(ctx,
		`SELECT id, org_id, user_id, client_id, scopes, status FROM mcp_connections
		 WHERE `+refreshTokenMatch+` AND status = 'active' AND refresh_token_expires_at > now()`+
			liveConnectionPredicate("mcp_connections"),
		hash,
	).Scan(&c.ID, &c.OrgID, &c.UserID, &c.ClientID, &c.Scopes, &c.Status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return connectionRow{}, ErrInvalidGrant
		}
		return connectionRow{}, fmt.Errorf("mcpconnect: get connection by refresh hash: %w", err)
	}
	return c, nil
}

func (r *Repo) RotateRefreshToken(ctx context.Context, connectionID, oldHash, newHash string, newExpiresAt time.Time) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE mcp_connections
		 SET previous_refresh_token_hash = refresh_token_hash,
		     refresh_token_hash = $3,
		     refresh_token_expires_at = $4,
		     refresh_rotated_at = now()
		 WHERE id = $1 AND `+strings.ReplaceAll(refreshTokenMatch, "$1", "$2")+` AND status = 'active'`,
		connectionID, oldHash, newHash, newExpiresAt,
	)
	if err != nil {
		return fmt.Errorf("mcpconnect: rotate refresh token: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrInvalidGrant
	}
	return nil
}

func (r *Repo) RevokeOnRefreshReuse(ctx context.Context, hash string) (bool, error) {
	tag, err := r.pool.Exec(ctx,
		`UPDATE mcp_connections SET status = 'revoked', revoked_at = now()
		 WHERE previous_refresh_token_hash = $1 AND status = 'active'`,
		hash,
	)
	if err != nil {
		return false, fmt.Errorf("mcpconnect: revoke on refresh reuse: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (r *Repo) RevokeByTokenHash(ctx context.Context, hash string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mcpconnect: revoke by token: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx,
		`UPDATE mcp_connections SET status = 'revoked', revoked_at = now()
		 WHERE (refresh_token_hash = $1 OR previous_refresh_token_hash = $1) AND status = 'active'`,
		hash,
	); err != nil {
		return fmt.Errorf("mcpconnect: revoke by token: connection: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`DELETE FROM auth_tokens WHERE purpose = 'mcp_access_token' AND token_hash = $1`,
		hash,
	); err != nil {
		return fmt.Errorf("mcpconnect: revoke by token: access token: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("mcpconnect: revoke by token: commit: %w", err)
	}
	return nil
}

func (r *Repo) InsertAccessToken(ctx context.Context, connectionID, tokenHash string, expiresAt time.Time) error {
	payloadJSON, err := json.Marshal(map[string]interface{}{
		"connection_id": connectionID,
	})
	if err != nil {
		return fmt.Errorf("mcpconnect: marshal access token payload: %w", err)
	}

	_, err = r.pool.Exec(ctx,
		`INSERT INTO auth_tokens (purpose, token_hash, payload, expires_at)
		 VALUES ('mcp_access_token', $1, $2::jsonb, $3)`,
		tokenHash, string(payloadJSON), expiresAt,
	)
	if err != nil {
		return fmt.Errorf("mcpconnect: insert access token: %w", err)
	}
	return nil
}

func (r *Repo) GetConnectionByAccessHash(ctx context.Context, hash string) (connectionRow, error) {
	var payloadRaw []byte
	err := r.pool.QueryRow(ctx,
		`SELECT payload FROM auth_tokens
		 WHERE purpose = 'mcp_access_token' AND token_hash = $1 AND expires_at > now()`,
		hash,
	).Scan(&payloadRaw)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return connectionRow{}, ErrInvalidGrant
		}
		return connectionRow{}, fmt.Errorf("mcpconnect: get access token: %w", err)
	}

	type accessTokenPayload struct {
		ConnectionID string `json:"connection_id"`
	}
	var payload accessTokenPayload
	if err := json.Unmarshal(payloadRaw, &payload); err != nil {
		return connectionRow{}, fmt.Errorf("mcpconnect: unmarshal access token payload: %w", err)
	}

	var c connectionRow
	err = r.pool.QueryRow(ctx,
		`SELECT id, org_id, user_id, client_id, scopes, status
		 FROM mcp_connections WHERE id = $1 AND status = 'active'`+
			liveConnectionPredicate("mcp_connections"),
		payload.ConnectionID,
	).Scan(&c.ID, &c.OrgID, &c.UserID, &c.ClientID, &c.Scopes, &c.Status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return connectionRow{}, ErrInvalidGrant
		}
		return connectionRow{}, fmt.Errorf("mcpconnect: get connection by access token: %w", err)
	}

	_, _ = r.pool.Exec(ctx, `UPDATE mcp_connections SET last_used_at = now() WHERE id = $1`, c.ID)
	return c, nil
}

func (r *Repo) ListMyConnections(ctx context.Context, userID string) ([]Connection, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT mc.id, mc.client_id, cl.client_name, mc.scopes, mc.status, mc.last_used_at, mc.created_at
		 FROM mcp_connections mc
		 JOIN mcp_clients cl ON cl.client_id = mc.client_id
		 WHERE mc.user_id = $1 AND mc.status = 'active'
		 ORDER BY mc.created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("mcpconnect: list my connections: %w", err)
	}
	defer rows.Close()

	var conns []Connection
	for rows.Next() {
		var c Connection
		if err := rows.Scan(&c.ID, &c.ClientID, &c.ClientName, &c.Scopes, &c.Status, &c.LastUsedAt, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("mcpconnect: scan connection: %w", err)
		}
		conns = append(conns, c)
	}
	return conns, rows.Err()
}

func (r *Repo) RevokeConnections(ctx context.Context, userID string, ids []string) (int64, error) {
	tag, err := r.pool.Exec(ctx,
		`UPDATE mcp_connections SET status = 'revoked', revoked_at = now()
		 WHERE id = ANY($1::uuid[]) AND user_id = $2 AND status = 'active'`,
		ids, userID,
	)
	if err != nil {
		return 0, fmt.Errorf("mcpconnect: revoke connections: %w", err)
	}
	return tag.RowsAffected(), nil
}

func (r *Repo) InsertActionLog(ctx context.Context, e ActionLogEntry) error {
	argsJSON, err := json.Marshal(e.Args)
	if err != nil {
		return fmt.Errorf("mcpconnect: insert action log: marshal args: %w", err)
	}
	var beforeJSON, afterJSON []byte
	if e.BeforeState != nil {
		b, err := json.Marshal(*e.BeforeState)
		if err != nil {
			return fmt.Errorf("mcpconnect: insert action log: marshal before state: %w", err)
		}
		beforeJSON = b
	}
	if e.AfterState != nil {
		b, err := json.Marshal(*e.AfterState)
		if err != nil {
			return fmt.Errorf("mcpconnect: insert action log: marshal after state: %w", err)
		}
		afterJSON = b
	}

	var targetType, targetID *string
	if e.TargetType != "" {
		targetType = &e.TargetType
	}
	if e.TargetID != "" {
		targetID = &e.TargetID
	}

	_, err = r.pool.Exec(ctx,
		`INSERT INTO audit_logs (org_id, actor_user_id, source, action, target_type, target_id, before_state, after_state, connection_id, revertible, args)
		 VALUES ($1, $2, 'mcp', $3, $4, $5, $6::jsonb, $7::jsonb, $8, $9, $10::jsonb)`,
		e.OrgID, e.UserID, e.ToolName, targetType, targetID, beforeJSON, afterJSON, e.ConnectionID, e.Revertible, argsJSON,
	)
	if err != nil {
		return fmt.Errorf("mcpconnect: insert action log: %w", err)
	}
	return nil
}

const actionLogColumns = `id, action as tool_name, target_type, target_id, before_state, after_state, revertible, reverted_at, reverted_by, connection_id, created_at, args`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanActionLogEntry(row rowScanner) (ActionLogEntry, error) {
	var e ActionLogEntry
	var targetType, targetID, revertedBy *string
	if err := row.Scan(&e.ID, &e.ToolName, &targetType, &targetID,
		&e.BeforeState, &e.AfterState, &e.Revertible, &e.RevertedAt, &revertedBy, &e.ConnectionID, &e.CreatedAt, &e.Args); err != nil {
		return ActionLogEntry{}, err
	}
	if targetType != nil {
		e.TargetType = *targetType
	}
	if targetID != nil {
		e.TargetID = *targetID
	}
	e.RevertedBy = revertedBy
	return e, nil
}

func (r *Repo) ListActionLog(ctx context.Context, userID string, cursorCreatedAt time.Time, cursorID string, limit int) ([]ActionLogEntry, error) {
	var rows pgx.Rows
	var err error
	if cursorID == "" {
		rows, err = r.pool.Query(ctx,
			`SELECT `+actionLogColumns+`
			 FROM audit_logs
			 WHERE source = 'mcp' AND actor_user_id = $1
			 ORDER BY created_at DESC, id DESC
			 LIMIT $2`,
			userID, limit)
	} else {
		rows, err = r.pool.Query(ctx,
			`SELECT `+actionLogColumns+`
			 FROM audit_logs
			 WHERE source = 'mcp' AND actor_user_id = $1 AND (created_at, id) < ($2, $3::bigint)
			 ORDER BY created_at DESC, id DESC
			 LIMIT $4`,
			userID, cursorCreatedAt, cursorID, limit)
	}
	if err != nil {
		return nil, fmt.Errorf("mcpconnect: list action log: %w", err)
	}
	defer rows.Close()

	var entries []ActionLogEntry
	for rows.Next() {
		e, err := scanActionLogEntry(rows)
		if err != nil {
			return nil, fmt.Errorf("mcpconnect: scan action log: %w", err)
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func (r *Repo) GetActionLogEntry(ctx context.Context, userID, entryID string) (ActionLogEntry, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+actionLogColumns+` FROM audit_logs WHERE source = 'mcp' AND id = $1 AND actor_user_id = $2`,
		entryID, userID)
	e, err := scanActionLogEntry(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ActionLogEntry{}, ErrNotFound
		}
		return ActionLogEntry{}, fmt.Errorf("mcpconnect: get action log entry: %w", err)
	}
	e.UserID = userID
	return e, nil
}

func (r *Repo) MarkReverted(ctx context.Context, entryID, userID string) (ActionLogEntry, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE audit_logs SET reverted_at = now(), reverted_by = $2
		 WHERE source = 'mcp' AND id = $1 AND actor_user_id = $2 AND reverted_at IS NULL
		 RETURNING `+actionLogColumns,
		entryID, userID)
	e, err := scanActionLogEntry(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ActionLogEntry{}, ErrNotFound
		}
		return ActionLogEntry{}, fmt.Errorf("mcpconnect: mark action log reverted: %w", err)
	}
	e.UserID = userID
	return e, nil
}
