package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/mindforge/backend/internal/labshare"
	"github.com/redis/go-redis/v9"
)

const (
	ttydInputPrefix  = '0'
	ttydResizePrefix = '1'

	shareTailBytes   = 16 << 10
	shareWatchLease  = 30 * time.Second
	recordMergeSpan  = 100 * time.Millisecond
	recordEventBytes = 4096
	shareOpTimeout   = time.Second
)

type termSize struct {
	Cols int `json:"columns"`
	Rows int `json:"rows"`
}

type shareFrame struct {
	at     time.Time
	output []byte
	size   termSize
}

type termShare struct {
	rdb       *redis.Client
	sessionID string
	terminal  string
	frames    chan shareFrame
	done      chan struct{}

	size         termSize
	tail         []byte
	watchedUntil time.Time

	recording *labshare.Recording
	partial   []byte
	partialAt time.Time
	events    [][]byte
	maxBytes  int
}

func newTermShare(rdb *redis.Client, sessionID string, container *lockedConn) *termShare {
	t := &termShare{
		rdb:       rdb,
		sessionID: sessionID,
		terminal:  uuid.NewString()[:8],
		frames:    make(chan shareFrame, termFrameQueue),
		done:      make(chan struct{}),
		maxBytes:  labshare.MaxRecordBytes,
	}
	go t.run(container)
	return t
}

func (t *termShare) enqueue(f shareFrame) {
	f.at = time.Now()
	select {
	case t.frames <- f:
	default:
	}
}

func (t *termShare) output(frame []byte) {
	if len(frame) >= 2 && frame[0] == ttydOutputPrefix {
		t.enqueue(shareFrame{output: frame[1:]})
	}
}

func (t *termShare) browserFrame(frame []byte) {
	if len(frame) == 0 {
		return
	}
	switch frame[0] {
	case ttydResizePrefix:
		frame = frame[1:]
	case '{':
	default:
		return
	}
	var size termSize
	if json.Unmarshal(frame, &size) == nil && size.Cols > 0 && size.Rows > 0 {
		t.enqueue(shareFrame{size: size})
	}
}

func (t *termShare) close() {
	close(t.frames)
	<-t.done
}

func (t *termShare) run(container *lockedConn) {
	defer close(t.done)
	sub := t.rdb.Subscribe(context.Background(), labshare.TerminalChannel(t.sessionID))
	defer func() { _ = sub.Close() }()
	requests := sub.Channel()
	tick := time.NewTicker(termFlushInterval)
	defer tick.Stop()

	t.refreshRecording()
	t.publish(labshare.Message{Kind: labshare.KindOpened})
	for {
		select {
		case f, ok := <-t.frames:
			if !ok {
				t.flushRecording()
				t.publish(labshare.Message{Kind: labshare.KindClosed})
				return
			}
			t.handleFrame(f)
		case m, ok := <-requests:
			if !ok {
				requests = nil
				continue
			}
			t.handleRequest(m.Payload, container)
		case <-tick.C:
			t.flushRecording()
			t.refreshRecording()
		}
	}
}

func (t *termShare) handleFrame(f shareFrame) {
	watched := time.Now().Before(t.watchedUntil)
	if f.size.Cols > 0 {
		t.size = f.size
		if watched {
			t.publish(labshare.Message{Kind: labshare.KindResize})
		}
		t.recordEvent(f.at, "r", fmt.Sprintf("%dx%d", f.size.Cols, f.size.Rows))
		return
	}
	t.tail = append(t.tail, f.output...)
	if extra := len(t.tail) - shareTailBytes; extra > 0 {
		t.tail = append([]byte(nil), t.tail[extra:]...)
	}
	if watched {
		t.publish(labshare.Message{Kind: labshare.KindOutput, Data: f.output})
	}
	t.recordOutput(f)
}

func (t *termShare) handleRequest(payload string, container *lockedConn) {
	var m labshare.Message
	if err := json.Unmarshal([]byte(payload), &m); err != nil {
		slog.Warn("labproxy: malformed share request", "session", t.sessionID, "error", err)
		return
	}
	switch m.Kind {
	case labshare.KindWatch:
		t.watchedUntil = time.Now().Add(shareWatchLease)
		if m.Viewer != "" {
			t.publish(labshare.Message{Kind: labshare.KindSnapshot, Viewer: m.Viewer, Data: t.tail})
		}
	case labshare.KindInput:
		if m.Terminal != t.terminal || len(m.Data) == 0 {
			return
		}
		if err := container.WriteMessage(websocket.BinaryMessage, append([]byte{ttydInputPrefix}, m.Data...)); err != nil {
			slog.Warn("labproxy: shared input write", "session", t.sessionID, "error", err)
		}
	}
}

func (t *termShare) publish(m labshare.Message) {
	m.Terminal, m.Cols, m.Rows = t.terminal, t.size.Cols, t.size.Rows
	ctx, cancel := context.WithTimeout(context.Background(), shareOpTimeout)
	defer cancel()
	if err := labshare.Publish(ctx, t.rdb, labshare.ViewerChannel(t.sessionID), m); err != nil {
		slog.Warn("labproxy: publish terminal share", "session", t.sessionID, "error", err)
	}
}

func (t *termShare) refreshRecording() {
	ctx, cancel := context.WithTimeout(context.Background(), shareOpTimeout)
	defer cancel()
	rec, err := labshare.LiveRecording(ctx, t.rdb, t.sessionID)
	if err != nil {
		slog.Warn("labproxy: recording state", "session", t.sessionID, "error", err)
		rec = nil
	}
	started := rec != nil && (t.recording == nil || *t.recording != *rec)
	t.recording = rec
	if rec == nil {
		t.partial, t.events = nil, nil
	}
	if started && t.size.Cols > 0 {
		t.recordEvent(time.Now(), "r", fmt.Sprintf("%dx%d", t.size.Cols, t.size.Rows))
	}
}

func (t *termShare) recordOutput(f shareFrame) {
	if t.recording == nil {
		return
	}
	if len(t.partial) > 0 && (f.at.Sub(t.partialAt) > recordMergeSpan || len(t.partial) >= recordEventBytes) {
		t.sealOutput()
	}
	if len(t.partial) == 0 {
		t.partialAt = f.at
	}
	t.partial = append(t.partial, f.output...)
}

func (t *termShare) sealOutput() {
	whole := completeUTF8(t.partial)
	if whole > 0 {
		t.addEvent(t.partialAt, "o", redact(string(t.partial[:whole])))
	}
	t.partial = append([]byte(nil), t.partial[whole:]...)
}

func completeUTF8(b []byte) int {
	for i := len(b) - 1; i >= 0 && i >= len(b)-utf8.UTFMax; i-- {
		if utf8.RuneStart(b[i]) {
			if !utf8.FullRune(b[i:]) {
				return i
			}
			break
		}
	}
	return len(b)
}

func (t *termShare) recordEvent(at time.Time, kind, data string) {
	if t.recording == nil {
		return
	}
	t.sealOutput()
	t.addEvent(at, kind, data)
}

func (t *termShare) addEvent(at time.Time, kind, data string) {
	event, err := json.Marshal([]any{max(at.Sub(t.recording.StartedAt).Milliseconds(), 0), kind, data, t.terminal})
	if err != nil {
		slog.Error("labproxy: encode recording event", "session", t.sessionID, "error", err)
		return
	}
	t.events = append(t.events, event)
}

func (t *termShare) flushRecording() {
	if t.recording == nil {
		return
	}
	t.sealOutput()
	if len(t.events) == 0 {
		return
	}
	events := t.events
	t.events = nil
	ctx, cancel := context.WithTimeout(context.Background(), shareOpTimeout)
	defer cancel()
	on, err := labshare.Append(ctx, t.rdb, t.sessionID, *t.recording, t.maxBytes, events)
	if err != nil {
		slog.Warn("labproxy: store recording", "session", t.sessionID, "error", err)
		return
	}
	if !on {
		t.recording, t.partial = nil, nil
	}
}
