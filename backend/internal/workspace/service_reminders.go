package workspace

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/notifications"
)

func (s *Service) RunInactivitySweep(ctx context.Context) (int, error) {
	now := s.now()
	members, err := s.repo.ListActiveMembersLastActivity(ctx)
	if err != nil {
		return 0, err
	}
	year, week := now.ISOWeek()

	sent := 0
	for _, m := range members {
		age := now.Sub(m.LastActive)
		var stage, body string
		switch {
		case age >= InactivitySuggestAfter:
			stage, body = "14d", "A team member has had no activity for 14+ days — consider whether they should be removed."
		case age >= InactivityAlertAfter:
			stage, body = "7d", "A team member has had no activity for 7+ days."
		default:
			continue
		}
		recipients, err := s.repo.ListManagerUserIDs(ctx, s.pool, m.ProjectID)
		if err != nil {
			return sent, err
		}
		if len(recipients) == 0 {
			continue
		}
		notifyErr := s.repo.InTx(ctx, func(tx pgx.Tx) error {
			return s.notif.NotifyMany(ctx, tx, notifications.New{
				OrgID: m.OrgID, Type: "workspace_member_inactive", Title: "Inactive team member", Body: &body,
				EntityType: strPtr("project_member"), EntityID: &m.UserID,
				DedupeKey: fmt.Sprintf("workspace_member_inactive:%s:%s:%s:%d-%02d", m.ProjectID, m.UserID, stage, year, week),
			}, recipients)
		})
		if notifyErr != nil {
			slog.ErrorContext(ctx, "workspace: inactivity sweep notify", "project_id", m.ProjectID, "user_id", m.UserID, "error", notifyErr)
			continue
		}
		sent++
	}
	return sent, nil
}

func (s *Service) SendBriefReminders(ctx context.Context) (int, error) {
	now := s.now()
	questions, err := s.repo.ListUnansweredQuestionsOlderThan(ctx, now.Add(-QuestionReminderAfter))
	if err != nil {
		return 0, err
	}

	sent := 0
	for _, q := range questions {
		age := now.Sub(q.CreatedAt)
		var recipients []string
		var stage, body string
		if age >= QuestionAssumptionAfter {
			recipients, err = s.repo.ListManagerUserIDs(ctx, s.pool, q.ProjectID)
			if err != nil {
				return sent, err
			}
			stage = "5d"
			body = "A clarifying question has been unanswered for 5+ days — you may record it as an assumption."
		} else {
			ownerID, err := s.repo.GetProjectOwnerUserID(ctx, s.pool, q.ProjectID)
			if err != nil {
				return sent, err
			}
			if ownerID == "" {
				continue
			}
			recipients = []string{ownerID}
			stage = "3d"
			body = "A clarifying question is waiting for your answer."
		}
		if len(recipients) == 0 {
			continue
		}
		notifyErr := s.repo.InTx(ctx, func(tx pgx.Tx) error {
			return s.notif.NotifyMany(ctx, tx, notifications.New{
				OrgID: q.OrgID, Type: "workspace_question_reminder", Title: "Question needs an answer", Body: &body,
				EntityType: strPtr("requirement_question"), EntityID: &q.ID,
				DedupeKey: fmt.Sprintf("workspace_question_reminder:%s:%s", q.ID, stage),
			}, recipients)
		})
		if notifyErr != nil {
			slog.ErrorContext(ctx, "workspace: send brief reminder", "question_id", q.ID, "error", notifyErr)
			continue
		}
		sent++
	}
	return sent, nil
}

func (s *Service) SendDocReviewReminders(ctx context.Context) (int, error) {
	now := s.now()
	docs, err := s.repo.ListStaleInReviewDocs(ctx, now.Add(-DocReviewReminderAfter))
	if err != nil {
		return 0, err
	}

	sent := 0
	for _, d := range docs {
		age := now.Sub(d.IdleSince)
		var recipients []string
		var stage, body string
		if age >= DocReviewEscalateAfter {
			recipients, err = s.repo.ListManagerUserIDs(ctx, s.pool, d.ProjectID)
			if err != nil {
				return sent, err
			}
			stage = "5d"
			body = fmt.Sprintf("%s's spec review has been idle for 5+ days.", d.Key)
		} else {
			assignees, aerr := s.repo.ListAssigneesByItem(ctx, s.pool, d.ItemID)
			if aerr != nil {
				return sent, aerr
			}
			recipients = reviewerIDs(assignees)
			stage = "3d"
			body = fmt.Sprintf("%s's spec is waiting for your review.", d.Key)
		}
		if len(recipients) == 0 {
			continue
		}
		notifyErr := s.repo.InTx(ctx, func(tx pgx.Tx) error {
			return s.notif.NotifyMany(ctx, tx, notifications.New{
				OrgID: d.OrgID, Type: "workspace_doc_review_reminder", Title: "Spec review reminder", Body: &body,
				EntityType: strPtr("work_item"), EntityID: &d.ItemID,
				DedupeKey: fmt.Sprintf("workspace_doc_review_reminder:%s:%s", d.ItemID, stage),
			}, recipients)
		})
		if notifyErr != nil {
			slog.ErrorContext(ctx, "workspace: send doc review reminder", "item_id", d.ItemID, "error", notifyErr)
			continue
		}
		sent++
	}
	return sent, nil
}
