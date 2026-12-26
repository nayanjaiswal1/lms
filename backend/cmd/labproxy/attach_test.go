package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/labshare"
	"github.com/mindforge/backend/internal/testdomain"
	"github.com/nayanjaiswal1/kit/authtoken"
)

const attachTestSecret = "attach-test-secret-at-least-32-chars"

type attachRig struct {
	t                               *testing.T
	pool                            *pgxpool.Pool
	h                               *ProxyHandler
	url                             string
	sessionID, mentorID, attachment string
	learner, container              *websocket.Conn
	typed                           chan string
}

func (r *attachRig) scan(sql string, args ...any) (id string) {
	r.t.Helper()
	if err := r.pool.QueryRow(context.Background(), sql, args...).Scan(&id); err != nil {
		r.t.Fatalf("%s: %v", sql, err)
	}
	return id
}

func (r *attachRig) set(columns string) {
	r.t.Helper()
	if _, err := r.pool.Exec(context.Background(), `UPDATE lab_attachments SET `+columns+` WHERE id = $1`, r.attachment); err != nil {
		r.t.Fatal(err)
	}
	if err := labshare.Publish(context.Background(), r.h.rdb, labshare.ViewerChannel(r.sessionID), labshare.Message{Kind: labshare.KindCheck}); err != nil {
		r.t.Fatal(err)
	}
}

func newAttachRig(t *testing.T) *attachRig {
	r := &attachRig{t: t, pool: testPool(t), typed: make(chan string, 16)}
	orgID := r.scan(`INSERT INTO organizations (slug, name) VALUES ('attach', 'Attach') RETURNING id`)
	learnerID := r.scan(`INSERT INTO users (email, name) VALUES ('l@` + testdomain.Domain + `', 'L') RETURNING id`)
	r.mentorID = r.scan(`INSERT INTO users (email, name) VALUES ('m@` + testdomain.Domain + `', 'M') RETURNING id`)
	labID := r.scan(`INSERT INTO lab_definitions (org_id, title, lab_type, environment, created_by, scope)
		VALUES ($1, 'Lab', 'terminal', 'mindforge/lab-python-web:1', $2, 'standalone') RETURNING id`, orgID, r.mentorID)
	versionID := r.scan(`INSERT INTO lab_task_versions (lab_id, version, tasks, published_by) VALUES ($1, 1, '[]', $2) RETURNING id`, labID, r.mentorID)
	r.sessionID = r.scan(`INSERT INTO lab_sessions (lab_id, task_version_id, user_id, org_id, status, expires_at)
		VALUES ($1, $2, $3, $4, 'running', now() + interval '1 hour') RETURNING id`, labID, versionID, learnerID, orgID)
	r.attachment = r.scan(`INSERT INTO lab_attachments (org_id, session_id, mentor_id, status, expires_at)
		VALUES ($1, $2, $3, 'active', now() + interval '5 minutes') RETURNING id`, orgID, r.sessionID, r.mentorID)

	r.h = NewProxyHandler(r.pool, testRedis(t), attachTestSecret, "iss", "", nil)
	srv := httptest.NewServer(newRootHandler(r.h, "preview.test"))
	t.Cleanup(srv.Close)
	r.url = "ws" + strings.TrimPrefix(srv.URL, "http")

	var browser, container *websocket.Conn
	r.learner, browser = wsPair(t)
	container, r.container = wsPair(t)
	go r.h.relaySession(context.Background(), context.Background(), labSession{ID: r.sessionID, UserID: learnerID}, browser, container)
	go func() {
		for {
			_, msg, err := r.container.ReadMessage()
			if err != nil {
				return
			}
			if msg[0] == ttydInputPrefix {
				r.typed <- string(msg[1:])
			}
		}
	}()
	if err := r.learner.WriteMessage(websocket.TextMessage, []byte(`{"AuthToken":"","columns":100,"rows":30}`)); err != nil {
		t.Fatal(err)
	}
	r.print("before you came\r\n")
	return r
}

func (r *attachRig) print(text string) {
	r.t.Helper()
	if err := r.container.WriteMessage(websocket.BinaryMessage, []byte("0"+text)); err != nil {
		r.t.Fatal(err)
	}
	_ = r.learner.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, got, err := r.learner.ReadMessage(); err != nil || string(got) != "0"+text {
		r.t.Fatalf("learner sees %q, %v", got, err)
	}
}

func (r *attachRig) token(claims wsClaims) string {
	r.t.Helper()
	claims.RegisteredClaims = jwt.RegisteredClaims{Issuer: "iss", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute))}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(attachTestSecret))
	if err != nil {
		r.t.Fatal(err)
	}
	if err := r.h.rdb.Set(context.Background(), wsTokenKeyPrefix+authtoken.Hash(token), 1, time.Minute).Err(); err != nil {
		r.t.Fatal(err)
	}
	return token
}

func (r *attachRig) attach() *websocket.Conn {
	r.t.Helper()
	return r.dial("/attach", r.token(wsClaims{SessionID: r.sessionID, UserID: r.mentorID, Type: labshare.TokenType, AttachmentID: r.attachment}))
}

func (r *attachRig) dial(path, token string) *websocket.Conn {
	r.t.Helper()
	conn, _, err := (&websocket.Dialer{Subprotocols: []string{wsAuthProtocol, token}}).Dial(r.url+path, http.Header{})
	if err != nil {
		r.t.Fatalf("dial %s: %v", path, err)
	}
	r.t.Cleanup(func() { _ = conn.Close() })
	return conn
}

type viewerMessage struct {
	labshare.Message
	CanWrite bool `json:"can_write"`
}

func (r *attachRig) await(conn *websocket.Conn, what string, match func(viewerMessage) bool) viewerMessage {
	r.t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			r.t.Fatalf("waiting for %s: %v", what, err)
		}
		var m viewerMessage
		if err := json.Unmarshal(raw, &m); err != nil {
			r.t.Fatal(err)
		}
		if match(m) {
			return m
		}
	}
}

func (r *attachRig) expectClose(conn *websocket.Conn, status int) {
	r.t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		_, _, err := conn.ReadMessage()
		if err == nil {
			continue
		}
		if !websocket.IsCloseError(err, closeCodeBase+status) {
			r.t.Fatalf("closed with %v; want %d", err, closeCodeBase+status)
		}
		return
	}
}

func (r *attachRig) send(conn *websocket.Conn, terminal, data string) {
	r.t.Helper()
	if err := conn.WriteJSON(viewerInput{Terminal: terminal, Data: data}); err != nil {
		r.t.Fatal(err)
	}
}

func (r *attachRig) expectNothingTyped(why string) {
	r.t.Helper()
	select {
	case got := <-r.typed:
		r.t.Fatalf("%s: container received %q", why, got)
	case <-time.After(400 * time.Millisecond):
	}
}

func TestAttach_WatchesAndTypesOnlyWithALiveGrant(t *testing.T) {
	r := newAttachRig(t)
	viewer := r.attach()
	snap := r.await(viewer, "snapshot", func(m viewerMessage) bool { return m.Kind == labshare.KindSnapshot })
	if string(snap.Data) != "before you came\r\n" || snap.Cols != 100 || snap.Rows != 30 {
		t.Fatalf("snapshot = %q %dx%d", snap.Data, snap.Cols, snap.Rows)
	}
	r.print("live line\r\n")
	r.await(viewer, "live output", func(m viewerMessage) bool {
		return m.Kind == labshare.KindOutput && string(m.Data) == "live line\r\n"
	})

	r.send(viewer, snap.Terminal, "rm -rf /\r")
	if err := viewer.WriteMessage(websocket.BinaryMessage, []byte("0raw ttyd frame")); err != nil {
		t.Fatal(err)
	}
	r.expectNothingTyped("no grant")

	r.set(`can_write = true`)
	r.await(viewer, "grant", func(m viewerMessage) bool { return m.Kind == "state" && m.CanWrite })
	r.send(viewer, "another", "x")
	r.send(viewer, snap.Terminal, "ls\r")
	select {
	case got := <-r.typed:
		if got != "ls\r" {
			t.Fatalf("container received %q", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("granted input never reached the container")
	}

	if _, err := r.pool.Exec(context.Background(), `UPDATE lab_attachments SET can_write = false`); err != nil {
		t.Fatal(err)
	}
	r.send(viewer, snap.Terminal, "after revoke\r")
	r.expectNothingTyped("revoked on the open connection, before any nudge")

	r.set(`status = 'ended'`)
	r.expectClose(viewer, http.StatusGone)
}

func TestAttach_RefusesEveryStateButActive(t *testing.T) {
	r := newAttachRig(t)
	for _, status := range []string{"requested", "declined", "expired", "ended"} {
		r.set(`status = '` + status + `'`)
		r.expectClose(r.attach(), http.StatusGone)
	}
	r.set(`status = 'active'`)

	learnerToken := r.token(wsClaims{SessionID: r.sessionID, UserID: r.mentorID, Type: wsTokenType, AttachmentID: r.attachment})
	r.expectClose(r.dial("/attach", learnerToken), http.StatusUnauthorized)
	attachToken := r.token(wsClaims{SessionID: r.sessionID, UserID: r.mentorID, Type: labshare.TokenType, AttachmentID: r.attachment})
	r.expectClose(r.dial("/ws", attachToken), http.StatusUnauthorized)

	someoneElse := r.scan(`INSERT INTO users (email, name) VALUES ('x@` + testdomain.Domain + `', 'X') RETURNING id`)
	stolen := r.token(wsClaims{SessionID: r.sessionID, UserID: someoneElse, Type: labshare.TokenType, AttachmentID: r.attachment})
	r.expectClose(r.dial("/attach", stolen), http.StatusGone)

	viewer := r.attach()
	r.await(viewer, "state", func(m viewerMessage) bool { return m.Kind == "state" })
	if _, err := r.pool.Exec(context.Background(), `UPDATE lab_sessions SET status = 'expired'`); err != nil {
		t.Fatal(err)
	}
	r.expectClose(viewer, http.StatusGone)
}

func TestAttach_ProxyRoleMayReadGrants(t *testing.T) {
	pool := testPool(t)
	conn, err := pool.Acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(t.Context(), `SET ROLE labproxy`); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = conn.Exec(context.Background(), `RESET ROLE`) }()
	if _, err := conn.Exec(t.Context(),
		`SELECT a.can_write FROM lab_attachments a JOIN lab_sessions s ON s.id = a.session_id WHERE a.status = 'active' AND s.status = 'running'`); err != nil {
		t.Fatalf("labproxy role: %v", err)
	}
	if _, err := conn.Exec(t.Context(), `UPDATE lab_attachments SET can_write = true`); err == nil {
		t.Fatal("labproxy must not be able to change grants")
	}
}

func TestTermShare_RecordsOutputNeverKeystrokes(t *testing.T) {
	rdb := testRedis(t)
	ctx := context.Background()
	const session, recording = "share-test-session", "share-test-recording"
	t.Cleanup(func() { _ = labshare.Forget(ctx, rdb, session, recording) })
	if err := labshare.Forget(ctx, rdb, session, recording); err != nil {
		t.Fatal(err)
	}
	if err := labshare.StartRecording(ctx, rdb, session, recording, time.Now()); err != nil {
		t.Fatal(err)
	}
	_, container := wsPair(t)
	share := newTermShare(rdb, session, &lockedConn{Conn: container})
	share.browserFrame([]byte(`1{"columns":90,"rows":20}`))
	share.browserFrame([]byte("0my-typed-password"))
	share.output([]byte("0caf\xc3"))
	share.output([]byte("0\xa9 export API_TOKEN=abc123456"))
	share.close()

	lines, err := labshare.Buffered(ctx, rdb, recording)
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Join(lines, "\n")
	if strings.Contains(all, "my-typed-password") || strings.Contains(all, "abc123456") {
		t.Fatalf("recording holds a secret: %s", all)
	}
	if !strings.Contains(all, `"r","90x20"`) || !strings.Contains(all, "café") {
		t.Fatalf("recording = %s", all)
	}
}
