package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/labheartbeat"
	"github.com/redis/go-redis/v9"
)

// wsTokenType must match labs.WSTokenType (internal/labs/service.go) — the
// value MintWSToken stamps on every token it issues. Checked in addition to
// Issuer so that a future config accident pointing this process's issuer
// string at the same value the main API's ordinary login tokens use still
// can't be mistaken for a lab WS token: nothing else in the codebase ever
// sets `typ` to this value. Duplicated as a literal instead of imported
// because cmd/labproxy is a separate deploy unit deliberately kept free of
// the main backend's dependency graph (no Docker/K8s client, no business
// logic) — see NewProxyHandler's doc comment.
const wsTokenType = "lab_ws"

// ttydCredentialUser must match labs.TTYDCredentialUser
// (internal/labs/credential.go) — duplicated as a literal for the same
// reason wsTokenType is (see its doc comment above): cmd/labproxy is a
// separate deploy unit deliberately kept free of the main backend's
// dependency graph.
const ttydCredentialUser = "mindforge"

// deriveContainerCredential must stay byte-for-byte identical to
// labs.DeriveContainerCredential (internal/labs/credential.go): both
// processes independently recompute the same per-session ttyd credential
// from the session ID and the shared LAB_TOKEN_SECRET,
// never stored in the database or handed to the browser. See that
// function's doc comment for the full rationale (docs/labs.md "Proxy ↔
// Container Channel Security"; docs/debug-labs.md Phase 0).
// containerCredentialDomain prefixes the ttyd credential's HMAC input — must
// match the copy in the other process (internal/labs/credential.go ↔
// cmd/labproxy/proxy.go). Domain separation: the secret also signs auth JWTs
// and the student can read their own credential inside the container, so the
// HMAC input must never be able to coincide with a JWT signing input.
const containerCredentialDomain = "mindforge/container-credential/v1:"

// ideCredentialDomain must match labs.ideCredentialDomain
// (internal/labs/credential.go) — a distinct domain from the ttyd one so the
// two credentials never coincide.
const ideCredentialDomain = "mindforge/container-credential/ide/v1:"

// deriveIDECredential must stay byte-for-byte identical to
// labs.DeriveIDECredential.
func deriveIDECredential(secret, sessionID string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ideCredentialDomain + sessionID))
	return hex.EncodeToString(mac.Sum(nil))
}

// deriveContainerCredential must stay byte-for-byte identical to
// labs.DeriveContainerCredential.
func deriveContainerCredential(secret, sessionID string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(containerCredentialDomain + sessionID))
	return hex.EncodeToString(mac.Sum(nil))
}

type wsClaims struct {
	SessionID string `json:"session_id"`
	UserID    string `json:"user_id"`
	Type      string `json:"typ"`
	jwt.RegisteredClaims
}

type labSession struct {
	ID            string
	UserID        string
	Status        string
	ContainerHost *string
}

// ProxyHandler upgrades browser WebSocket connections and relays them to the
// per-session ttyd container. It tracks live connections via a WaitGroup so
// main.go can wait for a clean drain on shutdown.
type ProxyHandler struct {
	pool          *pgxpool.Pool
	rdb           *redis.Client
	jwtSecret     string
	jwtIssuer     string
	previewDomain string
	// publicPathPrefix is the path the edge strips before labproxy (LABPROXY_PUBLIC_PATH_PREFIX, e.g. "/lab-ws"); used only for path-mode IDE URLs.
	publicPathPrefix string
	// idePathMode enables /ide/ (ServeIDEPath), which serves student-controlled
	// IDE content on the app's own origin. Off unless LABPROXY_IDE_PATH_MODE is
	// set: a container that replaces the IDE process could otherwise run script
	// with the viewer's app-origin session.
	idePathMode bool
	upgrader    websocket.Upgrader
	conns       *connLimiter

	// trackMu orders track() against beginDrain() so wg.Add never races wg.Wait.
	trackMu  sync.Mutex
	wg       sync.WaitGroup
	draining atomic.Bool
	// drainCh is closed by beginDrain; live relays send CloseGoingAway so
	// clients reconnect to another replica instead of waiting out the 90s drain.
	drainCh chan struct{}
}

// NewProxyHandler constructs a ProxyHandler with all dependencies injected.
// This process never touches Docker or the Kubernetes API — resuming a
// paused container is the main API's job (labs.Service.MintWSToken), done
// before it ever hands out the token requests here are authenticated with.
// previewDomain is LABPROXY_PREVIEW_DOMAIN — the suffix preview subdomains
// (p<port>-<sessionID>.<previewDomain>) are matched against; see host.go and
// preview_host.go.
func NewProxyHandler(pool *pgxpool.Pool, rdb *redis.Client, jwtSecret, jwtIssuer, previewDomain string, allowedOrigins []string) *ProxyHandler {
	return &ProxyHandler{
		pool:          pool,
		rdb:           rdb,
		conns:         newConnLimiter(rdb),
		drainCh:       make(chan struct{}),
		jwtSecret:     jwtSecret,
		jwtIssuer:     jwtIssuer,
		previewDomain: previewDomain,
		upgrader: websocket.Upgrader{
			HandshakeTimeout: 10 * time.Second,
			// Only the marker is echoed back; the token subprotocol is never selected.
			Subprotocols: []string{wsAuthProtocol},
			CheckOrigin:  func(r *http.Request) bool { return originAllowed(r, allowedOrigins) },
		},
	}
}

// rejectIfDraining answers 503 and reports true once shutdown has begun, so
// no new preview or terminal request starts while connections are draining.
func (h *ProxyHandler) rejectIfDraining(w http.ResponseWriter) bool {
	if !h.draining.Load() {
		return false
	}
	writeJSONError(w, http.StatusServiceUnavailable, "service draining")
	return true
}

// Terminal WebSocket timing. The browser leg is probed with ping/pong so a
// silently dead client (laptop closed, NAT dropped) frees its lease and
// container connection within pongWait; writes never block longer than writeWait.
const (
	pingInterval = 25 * time.Second
	pongWait     = 60 * time.Second
	writeWait    = 10 * time.Second
	dialTimeout  = 10 * time.Second
	// closeCodeBase + HTTP status is the application close code sent when a
	// terminal connect is refused after the upgrade (4401, 4429, 4503, ...),
	// so the client can tell a retryable failure from a terminal one.
	closeCodeBase = 4000
)

// track registers a live request for drain accounting; false means shutdown has
// begun and the request must be refused.
func (h *ProxyHandler) track() bool {
	h.trackMu.Lock()
	defer h.trackMu.Unlock()
	if h.draining.Load() {
		return false
	}
	h.wg.Add(1)
	return true
}

// beginDrain refuses new requests and tells live relays to close.
func (h *ProxyHandler) beginDrain() {
	h.trackMu.Lock()
	defer h.trackMu.Unlock()
	if h.draining.CompareAndSwap(false, true) {
		close(h.drainCh)
	}
}

// closeWithStatus sends the application close frame for an HTTP-style status.
func closeWithStatus(conn *websocket.Conn, status int, reason string) {
	_ = conn.WriteControl(websocket.CloseMessage,
		websocket.FormatCloseMessage(closeCodeBase+status, reason), time.Now().Add(writeWait))
}

// ServeHTTP handles the full lifecycle of a proxied lab session:
// upgrade → JWT validation → session load → slot lease → ttyd dial → relay.
// Refusals after the upgrade are close frames (closeWithStatus): browsers
// cannot read the HTTP status of a failed WebSocket handshake.
func (h *ProxyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !h.track() {
		writeJSONError(w, http.StatusServiceUnavailable, "service draining")
		return
	}
	defer h.wg.Done()

	tokenStr := wsTokenFromProtocols(r)
	if tokenStr == "" {
		writeJSONError(w, http.StatusUnauthorized, "missing session token")
		return
	}

	browserConn, upgradeErr := h.upgrader.Upgrade(w, r, nil)
	if upgradeErr != nil {
		// Upgrade writes the HTTP error itself; just return.
		return
	}
	defer func() { _ = browserConn.Close() }()
	browserConn.SetReadLimit(wsReadLimitBytes)

	sess, status, msg := h.authorizeSession(r.Context(), tokenStr)
	if status != 0 {
		closeWithStatus(browserConn, status, msg)
		return
	}

	lease, leaseErr := h.conns.acquire(r.Context(), sess.UserID)
	if leaseErr != nil {
		slog.Error("labproxy: terminal slot check", "error", leaseErr)
		closeWithStatus(browserConn, http.StatusServiceUnavailable, "terminal service unavailable")
		return
	}
	if lease == nil {
		closeWithStatus(browserConn, http.StatusTooManyRequests, "too many open terminals")
		return
	}
	defer lease.Release()

	containerConn, dialErr := h.dialTTYD(r.Context(), sess)
	if dialErr != nil {
		slog.Error("labproxy: dial container",
			"host", *sess.ContainerHost, "session", sess.ID, "error", dialErr)
		closeWithStatus(browserConn, http.StatusBadGateway, "container unreachable")
		return
	}
	defer func() { _ = containerConn.Close() }()
	containerConn.SetReadLimit(wsReadLimitBytes)

	h.relaySession(r.Context(), lease.Ctx, sess, browserConn, containerConn)
}

// relaySession pumps frames both ways until either side ends, the browser stops
// answering pings, the slot lease is lost, or the process drains; then it closes
// both connections and waits for the pumps so nothing outlives the request.
func (h *ProxyHandler) relaySession(ctx, leaseCtx context.Context, sess labSession, browser, container *websocket.Conn) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	stopHeartbeat := h.startHeartbeat(sess.ID)
	defer stopHeartbeat()
	rec := newTermRecorder(h.rdb, sess.ID)

	_ = browser.SetReadDeadline(time.Now().Add(pongWait))
	browser.SetPongHandler(func(string) error {
		return browser.SetReadDeadline(time.Now().Add(pongWait))
	})

	// ttyd started with -c rejects the init frame unless AuthToken carries the
	// base64 credential. The browser must never hold it, so the proxy fills it in.
	authToken := base64.StdEncoding.EncodeToString([]byte(ttydCredentialUser + ":" + deriveContainerCredential(h.jwtSecret, sess.ID)))

	var pumps sync.WaitGroup
	pump := func(fn func()) {
		pumps.Add(1)
		go func() {
			defer pumps.Done()
			defer cancel()
			fn()
		}()
	}
	// browser -> container
	pump(func() {
		relay(browser, container, pongWait, nil, func(msg []byte) []byte { return withTTYDAuthToken(msg, authToken) })
	})
	// container -> browser: also feeds the terminal history ring buffer.
	pump(func() { relay(container, browser, 0, rec.record, nil) })
	pump(func() { pingLoop(ctx, browser) })

	select {
	case <-ctx.Done():
	case <-leaseCtx.Done():
		slog.Warn("labproxy: slot lease lost, closing terminal", "session", sess.ID)
		closeWithStatus(browser, http.StatusServiceUnavailable, "terminal slot lost")
	case <-h.drainCh:
		_ = browser.WriteControl(websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseGoingAway, "server restarting"), time.Now().Add(writeWait))
	}
	cancel()
	_ = browser.Close()
	_ = container.Close()
	pumps.Wait()
	rec.close()
}

// pingLoop probes the browser leg until ctx ends or a ping cannot be written.
func pingLoop(ctx context.Context, conn *websocket.Conn) {
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(writeWait)); err != nil {
				return
			}
		}
	}
}

// dialTTYD opens the upstream ttyd WebSocket for sess. The "tty" subprotocol is
// required (ttyd otherwise never spawns the shell), and the basic-auth
// credential matches the -c user:pass entrypoint.sh gives ttyd
// (docs/labs.md "Proxy ↔ Container Channel Security").
func (h *ProxyHandler) dialTTYD(ctx context.Context, sess labSession) (*websocket.Conn, error) {
	ttydDialer := &websocket.Dialer{Subprotocols: []string{"tty"}, HandshakeTimeout: dialTimeout}
	cred := deriveContainerCredential(h.jwtSecret, sess.ID)
	authHeader := http.Header{"Authorization": {
		"Basic " + base64.StdEncoding.EncodeToString([]byte(ttydCredentialUser+":"+cred)),
	}}
	conn, _, err := ttydDialer.DialContext(ctx, "ws://"+*sess.ContainerHost+"/ws", authHeader)
	return conn, err
}

// startHeartbeat refreshes last_active_at every 5s until stop is called.
func (h *ProxyHandler) startHeartbeat(sessionID string) (stop func()) {
	done := make(chan struct{})
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				h.writeHeartbeat(context.Background(), sessionID)
			case <-done:
				return
			}
		}
	}()
	return func() { close(done) }
}

// relay copies WebSocket messages from src to dst until either connection
// closes or encounters an error. Control frames with a null byte prefix are
// filtered to avoid confusing ttyd. A non-zero readTimeout re-arms src's read
// deadline per message; every write to dst is bounded by writeWait.
func relay(src, dst *websocket.Conn, readTimeout time.Duration, onMsg func([]byte), rewrite func([]byte) []byte) {
	for {
		if readTimeout > 0 {
			_ = src.SetReadDeadline(time.Now().Add(readTimeout))
		}
		msgType, msg, err := src.ReadMessage()
		if err != nil {
			return
		}
		if len(msg) > 0 && msg[0] == 0x00 {
			continue
		}
		if onMsg != nil {
			onMsg(msg)
		}
		if rewrite != nil && msgType == websocket.TextMessage {
			msg = rewrite(msg)
		}
		_ = dst.SetWriteDeadline(time.Now().Add(writeWait))
		if err := dst.WriteMessage(msgType, msg); err != nil {
			return
		}
	}
}

// withTTYDAuthToken sets AuthToken on ttyd's JSON init frame ({"AuthToken":…,
// "columns":…,"rows":…}); any other frame, or one that is not valid JSON, passes
// through unchanged.
func withTTYDAuthToken(msg []byte, token string) []byte {
	if len(msg) == 0 || msg[0] != '{' {
		return msg
	}
	var init map[string]any
	if err := json.Unmarshal(msg, &init); err != nil {
		return msg
	}
	init["AuthToken"] = token
	out, err := json.Marshal(init)
	if err != nil {
		return msg
	}
	return out
}

// wsAuthProtocol is the Sec-WebSocket-Protocol marker the browser offers
// alongside the session token ("mf-lab, <token>"), keeping the token out of the
// URL (access logs, Referer, history).
const wsAuthProtocol = "mf-lab"

// wsTokenFromProtocols returns the offered subprotocol that is not the marker,
// requiring the marker to be present.
func wsTokenFromProtocols(r *http.Request) string {
	protos := websocket.Subprotocols(r)
	token, marker := "", false
	for _, p := range protos {
		if p == wsAuthProtocol {
			marker = true
		} else if token == "" {
			token = p
		}
	}
	if !marker {
		return ""
	}
	return token
}

// validateWSToken parses and validates a signed HS256 JWT, returning the embedded
// claims on success. Extracted as a standalone function so it can be unit-tested
// without a running HTTP server.
func validateWSToken(tokenStr, secret, issuer string) (*wsClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &wsClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("labproxy: unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, fmt.Errorf("labproxy: parse token: %w", err)
	}
	if !token.Valid {
		return nil, fmt.Errorf("labproxy: token not valid")
	}
	claims, ok := token.Claims.(*wsClaims)
	if !ok {
		return nil, fmt.Errorf("labproxy: unexpected claims type")
	}
	if claims.Issuer != issuer {
		return nil, fmt.Errorf("labproxy: issuer mismatch: got %q, want %q",
			claims.Issuer, issuer)
	}
	if claims.Type != wsTokenType {
		return nil, fmt.Errorf("labproxy: unexpected token type: got %q, want %q",
			claims.Type, wsTokenType)
	}
	return claims, nil
}

// previewHeartbeatDebounce bounds how often preview traffic (HTTP passthrough
// and WebSocket upgrades — see previewTarget in preview.go, the single
// choke point every preview request resolves through) is allowed to write
// last_active_at. Matches the terminal relay's own 5s ticker interval
// (ServeHTTP above) so both paths keep a session's idle clock alive at the
// same granularity, without a DB write on literally every preview request —
// a student's app can easily fire many requests per second.
const previewHeartbeatDebounce = 5 * time.Second

// writeHeartbeat records activity for sessionID in Redis (labheartbeat),
// which the server's lab jobs flush to last_active_at once a minute. Called on
// the terminal relay's own ticker (already interval-bound, so no further
// debounce needed there) and, via heartbeatPreview below, once per debounce
// window for preview traffic. A failed write is logged and swallowed — a
// heartbeat miss costs nothing worse than a session idle-pausing a little
// earlier than ideal, never a failed request.
func (h *ProxyHandler) writeHeartbeat(ctx context.Context, sessionID string) {
	if err := labheartbeat.Touch(ctx, h.rdb, h.pool, sessionID); err != nil {
		slog.Warn("labproxy: heartbeat", "session", sessionID, "error", err)
	}
}

// heartbeatPreview is writeHeartbeat's debounced counterpart for preview
// traffic (docs/debug-labs.md "Pre-existing problems": only the terminal
// relay updated last_active_at, so a student working only in the preview
// pane got idle-paused). Redis SetNX provides the debounce — the same
// primitive VerifyTask's rate limit already uses (service.go) — so at most
// one process across every replica writes the DB per session per window,
// no matter how many preview requests land inside it. Best-effort: a Redis
// error fails open (heartbeat skipped this round, not the request), since
// this must never block or fail the preview response it rides along with.
func (h *ProxyHandler) heartbeatPreview(ctx context.Context, sessionID string) {
	key := "lab:preview-heartbeat:" + sessionID
	set, err := h.rdb.SetNX(ctx, key, 1, previewHeartbeatDebounce).Result()
	if err != nil {
		slog.Warn("labproxy: preview heartbeat debounce check", "session", sessionID, "error", err)
		return
	}
	if !set {
		return
	}
	h.writeHeartbeat(ctx, sessionID)
}

// tokenIsLive checks the Redis registry MintWSToken writes every token into
// (labs.Service.MintWSToken's doc comment) — a second factor alongside the
// JWT signature/expiry that lets a specific token be revoked (DEL) without
// needing to end the session it belongs to. Fails CLOSED on a Redis error
// (audit M-20): without the registry a revoked token could not be told from
// a live one, so a Redis outage rejects new terminal connects (existing
// relays are unaffected) rather than accepting possibly-revoked tokens.
// Used by preview, whose token is reused across requests.
func (h *ProxyHandler) tokenIsLive(ctx context.Context, tokenStr string) bool {
	_, err := h.rdb.Get(ctx, wsTokenKeyPrefix+tokenStr).Result()
	if err == redis.Nil {
		return false
	}
	if err != nil {
		slog.Warn("labproxy: token registry check failed, failing closed", "error", err)
		return false
	}
	return true
}

// consumeToken atomically takes the token out of the registry (GETDEL), so a
// terminal token authorises exactly one connect and a leaked one is useless
// after the owner's own connect. Same fail-closed behaviour as tokenIsLive.
func (h *ProxyHandler) consumeToken(ctx context.Context, tokenStr string) bool {
	_, err := h.rdb.GetDel(ctx, wsTokenKeyPrefix+tokenStr).Result()
	if err == redis.Nil {
		return false
	}
	if err != nil {
		slog.Warn("labproxy: token registry consume failed, failing closed", "error", err)
		return false
	}
	return true
}

// wsTokenKeyPrefix must match labs.WSTokenKeyPrefix (internal/labs/service.go).
const wsTokenKeyPrefix = "lab:wstoken:"

// authorizeSession validates the WebSocket token (consuming it) and loads its
// session; a non-zero status is the rejection to answer with.
func (h *ProxyHandler) authorizeSession(ctx context.Context, tokenStr string) (sess labSession, status int, msg string) {
	claims, err := validateWSToken(tokenStr, h.jwtSecret, h.jwtIssuer)
	if err != nil {
		slog.Warn("labproxy: invalid token", "error", err)
		return labSession{}, http.StatusUnauthorized, "unauthorized"
	}
	if !h.consumeToken(ctx, tokenStr) {
		return labSession{}, http.StatusUnauthorized, "token revoked or expired"
	}

	err = h.pool.QueryRow(ctx,
		`SELECT id, user_id, status, container_host
		 FROM lab_sessions WHERE id=$1`,
		claims.SessionID,
	).Scan(&sess.ID, &sess.UserID, &sess.Status, &sess.ContainerHost)
	if err != nil {
		return labSession{}, http.StatusNotFound, "session not found"
	}

	// IDOR guard: token's user_id must match the session's owner.
	if sess.UserID != claims.UserID {
		return labSession{}, http.StatusForbidden, "forbidden"
	}

	// labproxy has no Docker/Kubernetes API access — resuming a paused
	// container is the main API's job, done synchronously inside
	// labs.Service.MintWSToken before it ever hands out the token this
	// request is authenticated with (see that method's own doc comment).
	// The client always mints a fresh token before connecting, so reaching
	// here with status still "paused" means the token is stale (session got
	// idle-paused again after minting) rather than something this process
	// can fix — reject and let the client re-mint, which resumes it.
	if sess.Status != "running" {
		return labSession{}, http.StatusConflict, "session not running — mint a fresh session_token and reconnect"
	}
	if sess.ContainerHost == nil || *sess.ContainerHost == "" {
		return labSession{}, http.StatusServiceUnavailable, "container not ready"
	}
	return sess, 0, ""
}
