package sessions

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/notifications"
)

func validMeetingURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Host != "" && len(raw) <= 2048
}

func (s *Service) tellOther(ctx context.Context, sess Session, callerID, what string) {
	if s.notif == nil || sess.StudentID == nil {
		return
	}
	other := sess.MentorID
	if callerID == sess.MentorID {
		other = *sess.StudentID
	}
	err := s.repo.tx(ctx, func(tx pgx.Tx) error {
		var caller, timezone string
		if err := tx.QueryRow(ctx,
			`SELECT c.name, COALESCE((SELECT p.timezone FROM user_profiles p WHERE p.user_id = $2), '') FROM users c WHERE c.id = $1`,
			callerID, other).Scan(&caller, &timezone); err != nil {
			return fmt.Errorf("sessions: people to tell: %w", err)
		}
		body := fmt.Sprintf("%s %s \"%s\" on %s.", caller, what, sess.Title, whenText(sess.StartsAt, timezone))
		if sess.CancelReason != nil {
			body += " Reason: " + *sess.CancelReason
		}
		link, entity := "/sessions/"+sess.ID, "mentor_session"
		return s.notif.Notify(ctx, tx, notifications.New{
			OrgID: sess.OrgID, UserID: other, Type: "session_" + what, Title: "Session " + what, Body: &body, LinkURL: &link,
			EntityType: &entity, EntityID: &sess.ID, ActorUserID: &callerID, AlsoEmail: true,
			DedupeKey: fmt.Sprintf("session_%s:%s:%d", what, sess.ID, sess.StartsAt.Unix()),
		})
	})
	if err != nil {
		slog.ErrorContext(ctx, "sessions: the other person was not told", "session_id", sess.ID, "what", what, "err", err)
	}
}

func whenText(at time.Time, timezone string) string {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		loc = time.UTC
	}
	return at.In(loc).Format("Monday 2 January, 3:04 PM MST")
}
