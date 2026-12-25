package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5"
	"github.com/mindforge/backend/internal/labshare"
)

const (
	viewerReadLimitBytes = 64 << 10
	viewerRecheck        = 2 * time.Second
	viewerKeepalive      = 10 * time.Second

	attachEndedMessage = "watching has ended"
)

var errAttachEnded = errors.New("labproxy: attachment is not active")

type viewerInput struct {
	Terminal string `json:"terminal"`
	Data     string `json:"data"`
}

type viewerState struct {
	Kind     string `json:"kind"`
	CanWrite bool   `json:"can_write"`
}

func (h *ProxyHandler) attachmentCanWrite(ctx context.Context, claims *wsClaims) (bool, error) {
	var canWrite bool
	err := h.pool.QueryRow(ctx,
		`SELECT a.can_write
		 FROM lab_attachments a JOIN lab_sessions s ON s.id = a.session_id
		 WHERE a.id = $1 AND a.session_id = $2 AND a.mentor_id = $3 AND a.status = 'active'
		   AND s.status IN ('running', 'paused')`,
		claims.AttachmentID, claims.SessionID, claims.UserID,
	).Scan(&canWrite)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, errAttachEnded
	}
	if err != nil {
		return false, fmt.Errorf("labproxy: read attachment: %w", err)
	}
	return canWrite, nil
}

func (h *ProxyHandler) ServeAttach(w http.ResponseWriter, r *http.Request) {
	if !h.track() {
		writeJSONError(w, http.StatusServiceUnavailable, "service draining")
		return
	}
	defer h.wg.Done()

	tokenStr := wsTokenFromProtocols(r)
	if tokenStr == "" {
		writeJSONError(w, http.StatusUnauthorized, "missing attach token")
		return
	}
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer func() { _ = conn.Close() }()
	conn.SetReadLimit(viewerReadLimitBytes)

	claims, err := validateToken(tokenStr, h.jwtSecret, h.jwtIssuer, labshare.TokenType)
	if err != nil || claims.AttachmentID == "" || !h.consumeToken(r.Context(), tokenStr) {
		closeWithStatus(conn, http.StatusUnauthorized, "unauthorized")
		return
	}
	canWrite, err := h.attachmentCanWrite(r.Context(), claims)
	if errors.Is(err, errAttachEnded) {
		closeWithStatus(conn, http.StatusGone, attachEndedMessage)
		return
	}
	if err != nil {
		slog.Error("labproxy: attach check", "error", err)
		closeWithStatus(conn, http.StatusServiceUnavailable, "terminal service unavailable")
		return
	}

	lease, err := h.conns.acquire(r.Context(), claims.UserID)
	if err != nil {
		slog.Error("labproxy: attach slot check", "error", err)
		closeWithStatus(conn, http.StatusServiceUnavailable, "terminal service unavailable")
		return
	}
	if lease == nil {
		closeWithStatus(conn, http.StatusTooManyRequests, "too many open terminals")
		return
	}
	defer lease.Release()

	h.serveViewer(r.Context(), lease.Ctx, conn, claims, canWrite)
}

func (h *ProxyHandler) serveViewer(ctx, leaseCtx context.Context, conn *websocket.Conn, claims *wsClaims, canWrite bool) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	sub := h.rdb.Subscribe(ctx, labshare.ViewerChannel(claims.SessionID))
	defer func() { _ = sub.Close() }()
	if _, err := sub.Receive(ctx); err != nil {
		slog.Error("labproxy: attach subscribe", "session", claims.SessionID, "error", err)
		closeWithStatus(conn, http.StatusServiceUnavailable, "terminal service unavailable")
		return
	}

	inputDone := make(chan struct{})
	go func() {
		defer close(inputDone)
		defer cancel()
		h.viewerInput(ctx, conn, claims)
	}()
	defer func() {
		cancel()
		_ = conn.Close()
		<-inputDone
	}()

	send := func(v any) bool {
		_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
		return conn.WriteJSON(v) == nil
	}
	viewer := uuid.NewString()
	watch := func(snapshotFor string) {
		if err := labshare.Publish(ctx, h.rdb, labshare.TerminalChannel(claims.SessionID),
			labshare.Message{Kind: labshare.KindWatch, Viewer: snapshotFor}); err != nil {
			slog.Warn("labproxy: attach watch", "session", claims.SessionID, "error", err)
		}
		if err := h.rdb.Set(ctx, labshare.PresenceKey(claims.AttachmentID), 1, labshare.PresenceTTL).Err(); err != nil {
			slog.Warn("labproxy: attach presence", "session", claims.SessionID, "error", err)
		}
	}
	recheck := func() bool {
		now, err := h.attachmentCanWrite(ctx, claims)
		if errors.Is(err, errAttachEnded) {
			closeWithStatus(conn, http.StatusGone, attachEndedMessage)
			return false
		}
		if err != nil {
			slog.Warn("labproxy: attach recheck", "session", claims.SessionID, "error", err)
			closeWithStatus(conn, http.StatusServiceUnavailable, "terminal service unavailable")
			return false
		}
		if now == canWrite {
			return true
		}
		canWrite = now
		return send(viewerState{Kind: "state", CanWrite: now})
	}

	if !send(viewerState{Kind: "state", CanWrite: canWrite}) {
		return
	}
	watch(viewer)

	checks, keepalive, pings := time.NewTicker(viewerRecheck), time.NewTicker(viewerKeepalive), time.NewTicker(pingInterval)
	defer checks.Stop()
	defer keepalive.Stop()
	defer pings.Stop()
	messages := sub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case <-leaseCtx.Done():
			closeWithStatus(conn, http.StatusServiceUnavailable, "terminal slot lost")
			return
		case <-h.drainCh:
			_ = conn.WriteControl(websocket.CloseMessage,
				websocket.FormatCloseMessage(websocket.CloseGoingAway, "server restarting"), time.Now().Add(writeWait))
			return
		case <-checks.C:
			if !recheck() {
				return
			}
		case <-keepalive.C:
			watch("")
		case <-pings.C:
			if conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(writeWait)) != nil {
				return
			}
		case raw, ok := <-messages:
			if !ok {
				return
			}
			var m labshare.Message
			if err := json.Unmarshal([]byte(raw.Payload), &m); err != nil {
				slog.Warn("labproxy: malformed share message", "session", claims.SessionID, "error", err)
				continue
			}
			switch m.Kind {
			case labshare.KindCheck:
				if !recheck() {
					return
				}
				continue
			case labshare.KindOpened:
				watch(viewer)
				continue
			case labshare.KindSnapshot:
				if m.Viewer != viewer {
					continue
				}
			}
			if !send(m) {
				return
			}
		}
	}
}

func (h *ProxyHandler) viewerInput(ctx context.Context, conn *websocket.Conn, claims *wsClaims) {
	_ = conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error { return conn.SetReadDeadline(time.Now().Add(pongWait)) })
	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			return
		}
		_ = conn.SetReadDeadline(time.Now().Add(pongWait))
		var in viewerInput
		if json.Unmarshal(raw, &in) != nil || in.Terminal == "" || in.Data == "" {
			continue
		}
		allowed, err := h.attachmentCanWrite(ctx, claims)
		if err != nil || !allowed {
			continue
		}
		if err := labshare.Publish(ctx, h.rdb, labshare.TerminalChannel(claims.SessionID),
			labshare.Message{Kind: labshare.KindInput, Terminal: in.Terminal, Data: []byte(in.Data)}); err != nil {
			slog.Warn("labproxy: publish shared input", "session", claims.SessionID, "error", err)
		}
	}
}
