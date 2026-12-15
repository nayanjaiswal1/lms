package notifications_test

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/stretchr/testify/require"
)

type noopHandler struct{}

func (noopHandler) Handle(context.Context, jobs.Job) error { return nil }

func deliveryService(pool *pgxpool.Pool) *notifications.Service {
	reg := jobs.NewRegistry()
	reg.Register("email.send", noopHandler{})
	reg.Register(notifications.PushSendHandler, noopHandler{})
	return notifications.NewService(pool, reg, notifications.Delivery{
		BackendURL: "https://api.example.test", UnsubscribeSecret: strings.Repeat("s", 32), PushPublicKey: "pub",
	})
}

func setPrefs(t *testing.T, pool *pgxpool.Pool, userID, timezone, prefs string) {
	t.Helper()
	_, err := pool.Exec(context.Background(),
		`INSERT INTO user_profiles (user_id, timezone, notifications) VALUES ($1, $2, $3::jsonb)`, userID, timezone, prefs)
	require.NoError(t, err)
}

func addPushSubscription(t *testing.T, pool *pgxpool.Pool, userID string) {
	t.Helper()
	_, err := pool.Exec(context.Background(),
		`INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth) VALUES ($1, 'https://push.example.test/'||$2, 'k', 'a')`, userID, userID)
	require.NoError(t, err)
}

func notify(t *testing.T, pool *pgxpool.Pool, svc *notifications.Service, n notifications.New) {
	t.Helper()
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	require.NoError(t, err)
	require.NoError(t, svc.Notify(ctx, tx, n))
	require.NoError(t, tx.Commit(ctx))
}

func jobCount(t *testing.T, pool *pgxpool.Pool, handler, userID string) int {
	t.Helper()
	var n int
	require.NoError(t, pool.QueryRow(context.Background(),
		`SELECT count(*) FROM jobs WHERE handler = $1 AND (payload->>'user_id' = $2 OR payload->>'to' = (SELECT email FROM users WHERE id::text = $2))`,
		handler, userID).Scan(&n))
	return n
}

func TestNotifyHonoursPerCategoryChannelPrefs(t *testing.T) {
	pool := testPool(t)
	orgID, userID := seedOrgAndUser(t, pool)
	setPrefs(t, pool, userID, "UTC", `{"email.assignments": false, "push.labs": false}`)
	addPushSubscription(t, pool, userID)
	svc := deliveryService(pool)

	notify(t, pool, svc, notifications.New{OrgID: orgID, UserID: userID, Type: "assignment_due", Title: "Due", DedupeKey: "a1", AlsoEmail: true})
	require.Equal(t, 0, jobCount(t, pool, "email.send", userID), "email.assignments=false must suppress the email")
	require.Equal(t, 1, jobCount(t, pool, notifications.PushSendHandler, userID), "push for assignments is still on")

	notify(t, pool, svc, notifications.New{OrgID: orgID, UserID: userID, Type: "lab_provisioning_unstable", Title: "Lab", DedupeKey: "l1", AlsoEmail: true})
	require.Equal(t, 1, jobCount(t, pool, "email.send", userID))
	require.Equal(t, 1, jobCount(t, pool, notifications.PushSendHandler, userID), "push.labs=false must suppress the push")

	var body string
	require.NoError(t, pool.QueryRow(context.Background(),
		`SELECT payload->'template_data'->>'body' FROM jobs WHERE handler = 'email.send' AND payload->>'to' = (SELECT email FROM users WHERE id = $1)`,
		userID).Scan(&body))
	require.Contains(t, body, "k=email.labs", "every category email carries its own unsubscribe link")

	unread, err := svc.UnreadCount(context.Background(), userID)
	require.NoError(t, err)
	require.Equal(t, 2, unread, "suppressed channels still leave the in-app notification")
}

func TestNotifyDefersPushInsideQuietHours(t *testing.T) {
	pool := testPool(t)
	orgID, userID := seedOrgAndUser(t, pool)
	kolkata, err := time.LoadLocation("Asia/Kolkata")
	require.NoError(t, err)
	h := time.Now().In(kolkata).Hour()
	setPrefs(t, pool, userID, "Asia/Kolkata", `{"quiet_start": `+strconv.Itoa(h)+`, "quiet_end": `+strconv.Itoa((h+1)%24)+`}`)
	addPushSubscription(t, pool, userID)

	notify(t, pool, deliveryService(pool), notifications.New{OrgID: orgID, UserID: userID, Type: "path_reminder", Title: "Study", DedupeKey: "q1"})

	var runAt time.Time
	require.NoError(t, pool.QueryRow(context.Background(),
		`SELECT run_at FROM jobs WHERE handler = $1 AND payload->>'user_id' = $2`, notifications.PushSendHandler, userID).Scan(&runAt))
	require.True(t, runAt.After(time.Now()), "push inside quiet hours must wait for the window to end")
	require.Equal(t, (h+1)%24, runAt.In(kolkata).Hour())
	require.Equal(t, 0, runAt.In(kolkata).Minute())
}
