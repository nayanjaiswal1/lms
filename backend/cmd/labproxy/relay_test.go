package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// wsPair returns a connected (client, server) websocket pair over httptest.
func wsPair(t *testing.T) (client, server *websocket.Conn) {
	t.Helper()
	serverCh := make(chan *websocket.Conn, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		serverCh <- c
	}))
	t.Cleanup(srv.Close)
	client, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	server = <-serverCh
	t.Cleanup(func() { _ = client.Close(); _ = server.Close() })
	return client, server
}

// A browser that stops answering must end the relay once its read deadline
// passes, instead of holding the lease and container connection forever.
func TestRelay_SilentSourceTimesOut(t *testing.T) {
	_, srcServer := wsPair(t)
	dstClient, _ := wsPair(t)

	done := make(chan struct{})
	go func() {
		relay(srcServer, dstClient, 50*time.Millisecond, nil, nil)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("relay did not return after the read timeout")
	}
}

// ttyd NUL-prefixed control frames are dropped; everything else is recorded
// and forwarded.
func TestRelay_FiltersControlFramesAndRecords(t *testing.T) {
	srcClient, srcServer := wsPair(t)
	dstClient, dstServer := wsPair(t)

	var recorded []string
	go relay(srcServer, dstClient, 0, func(b []byte) { recorded = append(recorded, string(b)) }, nil)

	_ = srcClient.WriteMessage(websocket.BinaryMessage, []byte{0x00, 'x'})
	_ = srcClient.WriteMessage(websocket.BinaryMessage, []byte("0hi"))

	_ = dstServer.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, got, err := dstServer.ReadMessage()
	if err != nil || string(got) != "0hi" {
		t.Fatalf("forwarded = %q, %v; want 0hi", got, err)
	}
	if len(recorded) != 1 || recorded[0] != "0hi" {
		t.Fatalf("recorded = %v; want only the non-control frame", recorded)
	}
}

// Refusals after the upgrade carry 4000+status so the client can tell a
// final failure (429) from a retryable one (502).
func TestCloseWithStatus_UsesApplicationCloseCode(t *testing.T) {
	client, server := wsPair(t)
	closeWithStatus(server, http.StatusTooManyRequests, "too many open terminals")

	_ = client.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, _, err := client.ReadMessage()
	ce, ok := err.(*websocket.CloseError)
	if !ok || ce.Code != closeCodeBase+http.StatusTooManyRequests {
		t.Fatalf("err = %v; want close code %d", err, closeCodeBase+http.StatusTooManyRequests)
	}
}

// Shutdown must refuse new connects and signal live relays exactly once.
func TestProxyHandler_BeginDrain(t *testing.T) {
	h := &ProxyHandler{drainCh: make(chan struct{})}
	if !h.track() {
		t.Fatal("track before drain should succeed")
	}
	h.wg.Done()
	h.beginDrain()
	h.beginDrain() // idempotent: a second close(drainCh) would panic
	if h.track() {
		t.Fatal("track after drain should be refused")
	}
	select {
	case <-h.drainCh:
	default:
		t.Fatal("drainCh not closed")
	}
}

// The tail written just before the session ends must reach Redis (close
// flushes), not wait for the next chunk boundary.
func TestTermRecorder_CloseFlushesTail(t *testing.T) {
	rdb := testRedis(t)
	const sid = "relay-test-tail"
	key := termHistoryKeyPrefix + sid
	t.Cleanup(func() { rdb.Del(context.Background(), key) })
	rdb.Del(context.Background(), key)

	rec := newTermRecorder(rdb, sid)
	rec.record([]byte("0echo hi"))
	rec.close()

	got, err := rdb.LRange(context.Background(), key, 0, -1).Result()
	if err != nil || len(got) != 1 {
		t.Fatalf("history = %v, %v; want one chunk", got, err)
	}
}
