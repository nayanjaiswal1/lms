package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	termHistoryKeyPrefix = "lab:term:"

	termHistoryMaxChunks = 100
	termChunkBytes       = 2048
	termHistoryTTL       = 2 * time.Hour
	termFlushInterval    = 2 * time.Second

	ttydOutputPrefix = '0'
)

type termRecorder struct {
	rdb    *redis.Client
	key    string
	frames chan []byte
	done   chan struct{}
	buf    []byte
}

const termFrameQueue = 256

func newTermRecorder(rdb *redis.Client, sessionID string) *termRecorder {
	t := &termRecorder{
		rdb:    rdb,
		key:    termHistoryKeyPrefix + sessionID,
		frames: make(chan []byte, termFrameQueue),
		done:   make(chan struct{}),
	}
	go t.run()
	return t
}

func (t *termRecorder) record(frame []byte) {
	if len(frame) < 2 || frame[0] != ttydOutputPrefix {
		return
	}
	select {
	case t.frames <- frame[1:]:
	default:
	}
}

func (t *termRecorder) close() {
	close(t.frames)
	<-t.done
}

func (t *termRecorder) run() {
	defer close(t.done)
	ticker := time.NewTicker(termFlushInterval)
	defer ticker.Stop()
	for {
		select {
		case f, ok := <-t.frames:
			if !ok {
				t.flush()
				return
			}
			t.buf = append(t.buf, f...)
			if len(t.buf) >= termChunkBytes {
				t.flush()
			}
		case <-ticker.C:
			t.flush()
		}
	}
}

func (t *termRecorder) flush() {
	if len(t.buf) == 0 {
		return
	}

	data := []byte(redact(string(t.buf)))
	t.buf = nil

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	pipe := t.rdb.Pipeline()
	for len(data) > 0 {
		n := min(len(data), termChunkBytes)
		pipe.LPush(ctx, t.key, string(data[:n]))
		data = data[n:]
	}
	pipe.LTrim(ctx, t.key, 0, termHistoryMaxChunks-1)
	pipe.Expire(ctx, t.key, termHistoryTTL)
	if _, err := pipe.Exec(ctx); err != nil {
		slog.Warn("labproxy: terminal history flush", "key", t.key, "error", err)
	}
}
