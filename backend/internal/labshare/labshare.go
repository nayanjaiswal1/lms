package labshare

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	TokenType      = "lab_attach_ws"
	PresenceTTL    = 90 * time.Second
	MaxRecordBytes = 5 << 20

	recordTTL = 24 * time.Hour
)

const (
	KindOutput   = "output"
	KindResize   = "resize"
	KindSnapshot = "snapshot"
	KindOpened   = "opened"
	KindClosed   = "closed"
	KindCheck    = "check"
	KindWatch    = "watch"
	KindInput    = "input"
)

type Message struct {
	Kind     string `json:"kind"`
	Terminal string `json:"terminal,omitempty"`
	Viewer   string `json:"viewer,omitempty"`
	Data     []byte `json:"data,omitempty"`
	Cols     int    `json:"cols,omitempty"`
	Rows     int    `json:"rows,omitempty"`
}

func ViewerChannel(sessionID string) string   { return "lab:share:out:" + sessionID }
func TerminalChannel(sessionID string) string { return "lab:share:in:" + sessionID }
func PresenceKey(attachmentID string) string  { return "lab:share:seen:" + attachmentID }

func Publish(ctx context.Context, rdb *redis.Client, channel string, m Message) error {
	b, err := json.Marshal(m)
	if err != nil {
		return fmt.Errorf("labshare.Publish: encode: %w", err)
	}
	if err := rdb.Publish(ctx, channel, b).Err(); err != nil {
		return fmt.Errorf("labshare.Publish: %w", err)
	}
	return nil
}

type Recording struct {
	ID        string
	StartedAt time.Time
	run       string
}

func (r Recording) encode() string {
	return r.ID + "|" + strconv.FormatInt(r.StartedAt.UnixMilli(), 10) + "|" + r.run
}

func liveKey(sessionID string) string   { return "lab:rec:live:" + sessionID }
func dataKey(recordingID string) string { return "lab:rec:data:" + recordingID }
func metaKey(recordingID string) string { return "lab:rec:meta:" + recordingID }

func StartRecording(ctx context.Context, rdb *redis.Client, sessionID string, recordingID string, startedAt time.Time) error {
	rec := Recording{ID: recordingID, StartedAt: startedAt, run: uuid.NewString()}
	if err := rdb.Set(ctx, liveKey(sessionID), rec.encode(), recordTTL).Err(); err != nil {
		return fmt.Errorf("labshare.StartRecording: %w", err)
	}
	return nil
}

func StopRecording(ctx context.Context, rdb *redis.Client, sessionID string) error {
	if err := rdb.Del(ctx, liveKey(sessionID)).Err(); err != nil {
		return fmt.Errorf("labshare.StopRecording: %w", err)
	}
	return nil
}

func LiveRecording(ctx context.Context, rdb *redis.Client, sessionID string) (*Recording, error) {
	raw, err := rdb.Get(ctx, liveKey(sessionID)).Result()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("labshare.LiveRecording: %w", err)
	}
	parts := strings.Split(raw, "|")
	if len(parts) != 3 {
		return nil, fmt.Errorf("labshare.LiveRecording: malformed marker for session %s", sessionID)
	}
	started, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return nil, fmt.Errorf("labshare.LiveRecording: malformed marker for session %s", sessionID)
	}
	return &Recording{ID: parts[0], StartedAt: time.UnixMilli(started), run: parts[2]}, nil
}

var appendEvents = redis.NewScript(`
if redis.call('GET', KEYS[1]) ~= ARGV[1] then return 0 end
local total = tonumber(redis.call('HGET', KEYS[3], 'bytes') or '0')
local cap = tonumber(ARGV[2])
local on = 1
for i = 4, #ARGV do
  local size = #ARGV[i] + 1
  if total + size > cap then
    redis.call('HSET', KEYS[3], 'full', '1')
    redis.call('DEL', KEYS[1])
    on = 0
    break
  end
  redis.call('RPUSH', KEYS[2], ARGV[i])
  total = total + size
end
redis.call('HSET', KEYS[3], 'bytes', total)
redis.call('EXPIRE', KEYS[2], ARGV[3])
redis.call('EXPIRE', KEYS[3], ARGV[3])
return on`)

func Append(ctx context.Context, rdb *redis.Client, sessionID string, rec Recording, maxBytes int, events [][]byte) (bool, error) {
	args := make([]any, 0, len(events)+3)
	args = append(args, rec.encode(), maxBytes, int(recordTTL.Seconds()))
	for _, e := range events {
		args = append(args, e)
	}
	on, err := appendEvents.Run(ctx, rdb, []string{liveKey(sessionID), dataKey(rec.ID), metaKey(rec.ID)}, args...).Int()
	if err != nil {
		return false, fmt.Errorf("labshare.Append: %w", err)
	}
	return on == 1, nil
}

func RecordingFull(ctx context.Context, rdb *redis.Client, recordingID string) (bool, error) {
	full, err := rdb.HExists(ctx, metaKey(recordingID), "full").Result()
	if err != nil {
		return false, fmt.Errorf("labshare.RecordingFull: %w", err)
	}
	return full, nil
}

func Buffered(ctx context.Context, rdb *redis.Client, recordingID string) ([]string, error) {
	lines, err := rdb.LRange(ctx, dataKey(recordingID), 0, -1).Result()
	if err != nil {
		return nil, fmt.Errorf("labshare.Buffered: %w", err)
	}
	return lines, nil
}

func DropBuffer(ctx context.Context, rdb *redis.Client, recordingID string) error {
	if err := rdb.Del(ctx, dataKey(recordingID), metaKey(recordingID)).Err(); err != nil {
		return fmt.Errorf("labshare.DropBuffer: %w", err)
	}
	return nil
}

var stopIfCurrent = redis.NewScript(`
local v = redis.call('GET', KEYS[1])
if v and string.sub(v, 1, #ARGV[1] + 1) == ARGV[1] .. '|' then return redis.call('DEL', KEYS[1]) end
return 0`)

func Forget(ctx context.Context, rdb *redis.Client, sessionID, recordingID string) error {
	if err := stopIfCurrent.Run(ctx, rdb, []string{liveKey(sessionID)}, recordingID).Err(); err != nil {
		return fmt.Errorf("labshare.Forget: %w", err)
	}
	return DropBuffer(ctx, rdb, recordingID)
}
