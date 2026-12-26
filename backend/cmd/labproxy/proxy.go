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
	"github.com/nayanjaiswal1/kit/authtoken"
	"github.com/redis/go-redis/v9"
)

const wsTokenType = "lab_ws"

const ttydCredentialUser = "mindforge"

const containerCredentialDomain = "mindforge/container-credential/v1:"

const ideCredentialDomain = "mindforge/container-credential/ide/v1:"

func deriveIDECredential(secret, sessionID string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ideCredentialDomain + sessionID))
	return hex.EncodeToString(mac.Sum(nil))
}

func deriveContainerCredential(secret, sessionID string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(containerCredentialDomain + sessionID))
	return hex.EncodeToString(mac.Sum(nil))
}

type wsClaims struct {
	SessionID string `json:"session_id"`
	UserID    string `json:"user_id"`
	Type      string `json:"typ"`

	AttachmentID string `json:"attachment_id,omitempty"`
	jwt.RegisteredClaims
}

type labSession struct {
	ID            string
	UserID        string
	Status        string
	ContainerHost *string
}

type ProxyHandler struct {
	pool          *pgxpool.Pool
	rdb           *redis.Client
	jwtSecret     string
	jwtIssuer     string
	previewDomain string

	publicPathPrefix string

	idePathMode bool
	upgrader    websocket.Upgrader
	conns       *connLimiter

	trackMu  sync.Mutex
	wg       sync.WaitGroup
	draining atomic.Bool

	drainCh chan struct{}
}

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

			Subprotocols: []string{wsAuthProtocol},
			CheckOrigin:  func(r *http.Request) bool { return originAllowed(r, allowedOrigins) },
		},
	}
}

func (h *ProxyHandler) rejectIfDraining(w http.ResponseWriter) bool {
	if !h.draining.Load() {
		return false
	}
	writeJSONError(w, http.StatusServiceUnavailable, "service draining")
	return true
}

const (
	pingInterval = 25 * time.Second
	pongWait     = 60 * time.Second
	writeWait    = 10 * time.Second
	dialTimeout  = 10 * time.Second

	closeCodeBase = 4000
)

func (h *ProxyHandler) track() bool {
	h.trackMu.Lock()
	defer h.trackMu.Unlock()
	if h.draining.Load() {
		return false
	}
	h.wg.Add(1)
	return true
}

func (h *ProxyHandler) beginDrain() {
	h.trackMu.Lock()
	defer h.trackMu.Unlock()
	if h.draining.CompareAndSwap(false, true) {
		close(h.drainCh)
	}
}

func closeWithStatus(conn *websocket.Conn, status int, reason string) {
	_ = conn.WriteControl(websocket.CloseMessage,
		websocket.FormatCloseMessage(closeCodeBase+status, reason), time.Now().Add(writeWait))
}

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

func (h *ProxyHandler) relaySession(ctx, leaseCtx context.Context, sess labSession, browser, container *websocket.Conn) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	stopHeartbeat := h.startHeartbeat(sess.ID)
	defer stopHeartbeat()
	rec := newTermRecorder(h.rdb, sess.ID)
	input := &lockedConn{Conn: container}
	share := newTermShare(h.rdb, sess.ID, input)

	_ = browser.SetReadDeadline(time.Now().Add(pongWait))
	browser.SetPongHandler(func(string) error {
		return browser.SetReadDeadline(time.Now().Add(pongWait))
	})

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

	pump(func() {
		relay(browser, input, pongWait, share.browserFrame, func(msg []byte) []byte { return withTTYDAuthToken(msg, authToken) })
	})

	pump(func() {
		relay(container, browser, 0, func(msg []byte) { rec.record(msg); share.output(msg) }, nil)
	})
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
	share.close()
}

type messageWriter interface {
	SetWriteDeadline(t time.Time) error
	WriteMessage(messageType int, data []byte) error
}

type lockedConn struct {
	*websocket.Conn
	mu sync.Mutex
}

func (c *lockedConn) SetWriteDeadline(time.Time) error { return nil }

func (c *lockedConn) WriteMessage(messageType int, data []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	_ = c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
	return c.Conn.WriteMessage(messageType, data)
}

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

func (h *ProxyHandler) dialTTYD(ctx context.Context, sess labSession) (*websocket.Conn, error) {
	ttydDialer := &websocket.Dialer{Subprotocols: []string{"tty"}, HandshakeTimeout: dialTimeout}
	cred := deriveContainerCredential(h.jwtSecret, sess.ID)
	authHeader := http.Header{"Authorization": {
		"Basic " + base64.StdEncoding.EncodeToString([]byte(ttydCredentialUser+":"+cred)),
	}}
	conn, _, err := ttydDialer.DialContext(ctx, "ws://"+*sess.ContainerHost+"/ws", authHeader)
	return conn, err
}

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

func relay(src *websocket.Conn, dst messageWriter, readTimeout time.Duration, onMsg func([]byte), rewrite func([]byte) []byte) {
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

const wsAuthProtocol = "mf-lab"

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

func validateWSToken(tokenStr, secret, issuer string) (*wsClaims, error) {
	return validateToken(tokenStr, secret, issuer, wsTokenType)
}

func validateToken(tokenStr, secret, issuer, tokenType string) (*wsClaims, error) {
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
	if claims.Type != tokenType {
		return nil, fmt.Errorf("labproxy: unexpected token type: got %q, want %q",
			claims.Type, tokenType)
	}
	return claims, nil
}

const previewHeartbeatDebounce = 5 * time.Second

func (h *ProxyHandler) writeHeartbeat(ctx context.Context, sessionID string) {
	if err := labheartbeat.Touch(ctx, h.rdb, h.pool, sessionID); err != nil {
		slog.Warn("labproxy: heartbeat", "session", sessionID, "error", err)
	}
}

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

func (h *ProxyHandler) tokenIsLive(ctx context.Context, tokenStr string) bool {
	_, err := h.rdb.Get(ctx, wsTokenKeyPrefix+authtoken.Hash(tokenStr)).Result()
	if err == redis.Nil {
		return false
	}
	if err != nil {
		slog.Warn("labproxy: token registry check failed, failing closed", "error", err)
		return false
	}
	return true
}

func (h *ProxyHandler) consumeToken(ctx context.Context, tokenStr string) bool {
	_, err := h.rdb.GetDel(ctx, wsTokenKeyPrefix+authtoken.Hash(tokenStr)).Result()
	if err == redis.Nil {
		return false
	}
	if err != nil {
		slog.Warn("labproxy: token registry consume failed, failing closed", "error", err)
		return false
	}
	return true
}

const wsTokenKeyPrefix = "lab:wstoken:"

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

	if sess.UserID != claims.UserID {
		return labSession{}, http.StatusForbidden, "forbidden"
	}

	if sess.Status != "running" {
		return labSession{}, http.StatusConflict, "session not running — mint a fresh session_token and reconnect"
	}
	if sess.ContainerHost == nil || *sess.ContainerHost == "" {
		return labSession{}, http.StatusServiceUnavailable, "container not ready"
	}
	return sess, 0, ""
}
