package messaging

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound         = errors.New("messaging: not found")
	ErrForbidden        = errors.New("messaging: forbidden")
	ErrMuted            = errors.New("messaging: sender is muted")
	ErrEditWindowClosed = errors.New("messaging: edit window closed (15 minutes)")
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) tx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("messaging: begin tx: %w", err)
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback(ctx)
		return fmt.Errorf("messaging.tx: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("messaging: commit tx: %w", err)
	}
	return nil
}

func (r *Repo) ListMessages(ctx context.Context, orgID, groupID, userID string, f ListMessagesFilter) ([]GroupMessage, error) {
	limit := f.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	conds := []string{
		"m.group_id = $1",
		"m.parent_id IS NULL",
		"m.deleted_at IS NULL",
		"EXISTS(SELECT 1 FROM groups g WHERE g.id = $1 AND g.org_id = $2)",
	}
	args := []any{groupID, orgID}
	idx := 3

	if f.Before != "" {
		conds = append(conds, fmt.Sprintf("(m.created_at, m.id) < (SELECT created_at, id FROM group_messages WHERE id = $%d)", idx))
		args = append(args, f.Before)
		idx++
	}
	if f.Type != "" {
		conds = append(conds, fmt.Sprintf("m.type = $%d", idx))
		args = append(args, f.Type)
		idx++
	}
	if f.Unresolved {
		conds = append(conds, "m.is_resolved = false")
	}
	if f.Pinned {
		conds = append(conds, "m.is_pinned = true")
	}

	query := `SELECT m.id, m.group_id, m.sender_id, u.name,
		m.parent_id,
		CASE WHEN m.deleted_at IS NOT NULL THEN '[deleted]' ELSE m.body END,
		m.type, m.is_pinned, m.is_resolved, m.edited_at, m.created_at,
		(SELECT COUNT(*) FROM group_messages r WHERE r.parent_id = m.id AND r.deleted_at IS NULL)
	FROM group_messages m
	JOIN users u ON u.id = m.sender_id
	WHERE ` + strings.Join(conds, " AND ") +
		` ORDER BY m.created_at DESC, m.id DESC LIMIT $` + strconv.Itoa(idx)
	args = append(args, limit)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("messaging: list messages: %w", err)
	}
	defer rows.Close()

	msgs := []GroupMessage{}
	ids := []string{}
	for rows.Next() {
		var m GroupMessage
		if err := rows.Scan(&m.ID, &m.GroupID, &m.SenderID, &m.SenderName,
			&m.ParentID, &m.Body, &m.Type, &m.IsPinned, &m.IsResolved,
			&m.EditedAt, &m.CreatedAt, &m.ReplyCount); err != nil {
			return nil, fmt.Errorf("messaging: scan message: %w", err)
		}
		m.Reactions = []ReactionCount{}
		msgs = append(msgs, m)
		ids = append(ids, m.ID)
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}
	if len(ids) == 0 {
		return msgs, nil
	}

	reactionRows, err := r.pool.Query(ctx,
		`SELECT target_id, reaction, COUNT(*) AS cnt,
		        bool_or(user_id = $1) AS user_reacted
		 FROM content_reactions
		 WHERE target_type = 'group_message' AND target_id = ANY($2::uuid[])
		 GROUP BY target_id, reaction`,
		userID, ids)
	if err != nil {
		return nil, fmt.Errorf("messaging: load reactions: %w", err)
	}
	defer reactionRows.Close()

	reactionMap := map[string][]ReactionCount{}
	for reactionRows.Next() {
		var msgID string
		var rc ReactionCount
		if err := reactionRows.Scan(&msgID, &rc.Reaction, &rc.Count, &rc.UserReacted); err != nil {
			return nil, fmt.Errorf("messaging: scan reaction: %w", err)
		}
		reactionMap[msgID] = append(reactionMap[msgID], rc)
	}
	if reactionRows.Err() != nil {
		return nil, reactionRows.Err()
	}

	for i, m := range msgs {
		if rcs, ok := reactionMap[m.ID]; ok {
			msgs[i].Reactions = rcs
		}
	}
	return msgs, nil
}

func (r *Repo) GetMessage(ctx context.Context, orgID, msgID string) (GroupMessage, error) {
	var m GroupMessage
	err := r.pool.QueryRow(ctx,
		`SELECT m.id, m.group_id, m.sender_id, u.name, m.parent_id,
		        CASE WHEN m.deleted_at IS NOT NULL THEN '[deleted]' ELSE m.body END,
		        m.type, m.is_pinned, m.is_resolved, m.edited_at, m.created_at, 0
		 FROM group_messages m
		 JOIN users u ON u.id = m.sender_id
		 WHERE m.id = $1
		   AND EXISTS(SELECT 1 FROM groups g WHERE g.id = m.group_id AND g.org_id = $2)`,
		msgID, orgID,
	).Scan(&m.ID, &m.GroupID, &m.SenderID, &m.SenderName, &m.ParentID,
		&m.Body, &m.Type, &m.IsPinned, &m.IsResolved, &m.EditedAt, &m.CreatedAt, &m.ReplyCount)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return GroupMessage{}, ErrNotFound
		}
		return GroupMessage{}, fmt.Errorf("messaging: get message: %w", err)
	}
	m.Reactions = []ReactionCount{}
	return m, nil
}

func (r *Repo) CreateMessage(ctx context.Context, orgID, groupID, senderID string, body string, msgType MessageType, parentID *string) (GroupMessage, error) {
	var m GroupMessage
	m.GroupID = groupID
	m.SenderID = senderID
	m.Body = body
	m.Type = msgType
	m.ParentID = parentID

	err := r.pool.QueryRow(ctx,
		`INSERT INTO group_messages (group_id, sender_id, parent_id, body, type)
		 SELECT $1, $2, $3, $4, $5
		 WHERE EXISTS (SELECT 1 FROM groups g WHERE g.id = $1 AND g.org_id = $6)
		   AND NOT EXISTS (SELECT 1 FROM group_mutes gm WHERE gm.group_id = $1 AND gm.user_id = $2 AND gm.muted_until > now())
		 RETURNING id, created_at`,
		groupID, senderID, parentID, body, msgType, orgID,
	).Scan(&m.ID, &m.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			var muted bool
			if err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM group_mutes WHERE group_id = $1 AND user_id = $2 AND muted_until > now())`,
				groupID, senderID).Scan(&muted); err != nil {
				return GroupMessage{}, fmt.Errorf("messaging: check mute: %w", err)
			}
			if muted {
				return GroupMessage{}, ErrMuted
			}
			return GroupMessage{}, ErrNotFound
		}
		return GroupMessage{}, fmt.Errorf("messaging: create message: %w", err)
	}
	m.Reactions = []ReactionCount{}
	return m, nil
}

func (r *Repo) UpdateMessage(ctx context.Context, orgID, msgID, senderID, body string) (GroupMessage, error) {
	var m GroupMessage
	err := r.pool.QueryRow(ctx,
		`UPDATE group_messages m
		 SET body = $1, edited_at = now()
		 FROM users u
		 WHERE m.id = $2
		   AND m.sender_id = $3
		   AND m.sender_id = u.id
		   AND m.deleted_at IS NULL
		   AND now() - m.created_at <= interval '15 minutes'
		   AND NOT EXISTS (SELECT 1 FROM group_mutes gm WHERE gm.group_id = m.group_id AND gm.user_id = $3 AND gm.muted_until > now())
		   AND EXISTS(SELECT 1 FROM groups g WHERE g.id = m.group_id AND g.org_id = $4)
		 RETURNING m.id, m.group_id, m.sender_id, u.name, m.parent_id,
		           m.body, m.type, m.is_pinned, m.is_resolved, m.edited_at, m.created_at`,
		body, msgID, senderID, orgID,
	).Scan(&m.ID, &m.GroupID, &m.SenderID, &m.SenderName, &m.ParentID,
		&m.Body, &m.Type, &m.IsPinned, &m.IsResolved, &m.EditedAt, &m.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			var exists bool
			_ = r.pool.QueryRow(ctx,
				`SELECT EXISTS(SELECT 1 FROM group_messages WHERE id = $1 AND sender_id = $2 AND deleted_at IS NULL)`,
				msgID, senderID).Scan(&exists)
			if exists {
				return GroupMessage{}, ErrEditWindowClosed
			}
			return GroupMessage{}, ErrNotFound
		}
		return GroupMessage{}, fmt.Errorf("messaging: update message: %w", err)
	}
	m.Reactions = []ReactionCount{}
	return m, nil
}

func (r *Repo) SoftDeleteMessage(ctx context.Context, orgID, msgID, userID string, canModerate bool) error {
	var senderID string
	var deletedAt *string
	err := r.pool.QueryRow(ctx,
		`SELECT sender_id, deleted_at::text FROM group_messages m
		 WHERE m.id = $1
		   AND EXISTS(SELECT 1 FROM groups g WHERE g.id = m.group_id AND g.org_id = $2)`,
		msgID, orgID).Scan(&senderID, &deletedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("messaging: check message: %w", err)
	}
	if deletedAt != nil {
		return ErrNotFound
	}
	if senderID != userID && !canModerate {
		return ErrForbidden
	}
	_, err = r.pool.Exec(ctx,
		`UPDATE group_messages SET deleted_at = now() WHERE id = $1`, msgID)
	return err
}

func (r *Repo) ToggleReaction(ctx context.Context, orgID, msgID, userID string, reaction Reaction) (bool, error) {
	tag, err := r.pool.Exec(ctx,
		`INSERT INTO content_reactions (target_type, target_id, user_id, reaction)
		 SELECT 'group_message', m.id, $2, $3 FROM group_messages m
		 WHERE m.id = $1
		   AND EXISTS(SELECT 1 FROM groups g WHERE g.id = m.group_id AND g.org_id = $4)
		 ON CONFLICT (target_type, target_id, user_id, reaction) DO NOTHING`,
		msgID, userID, reaction, orgID)
	if err != nil {
		return false, fmt.Errorf("messaging: toggle reaction: %w", err)
	}
	if tag.RowsAffected() == 1 {
		return true, nil
	}
	tag, err = r.pool.Exec(ctx,
		`DELETE FROM content_reactions cr
		 WHERE cr.target_type = 'group_message' AND cr.target_id = $1 AND cr.user_id = $2 AND cr.reaction = $3
		   AND EXISTS(SELECT 1 FROM group_messages m JOIN groups g ON g.id = m.group_id
		              WHERE m.id = cr.target_id AND g.org_id = $4)`,
		msgID, userID, reaction, orgID)
	if err != nil {
		return false, fmt.Errorf("messaging: remove reaction: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return false, ErrNotFound
	}
	return false, nil
}

func (r *Repo) ResolveMessage(ctx context.Context, orgID, msgID string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE group_messages SET is_resolved = true
		 WHERE id = $1
		   AND EXISTS(SELECT 1 FROM groups g WHERE g.id = group_id AND g.org_id = $2)`,
		msgID, orgID)
	if err != nil {
		return fmt.Errorf("messaging: resolve message: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) TogglePinMessage(ctx context.Context, orgID, msgID string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE group_messages SET is_pinned = NOT is_pinned
		 WHERE id = $1
		   AND EXISTS(SELECT 1 FROM groups g WHERE g.id = group_id AND g.org_id = $2)`,
		msgID, orgID)
	if err != nil {
		return fmt.Errorf("messaging: toggle pin: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) PromoteToFAQ(ctx context.Context, orgID, courseID, msgID, createdBy, question, answer string) (CourseFAQ, error) {
	var faq CourseFAQ
	err := r.pool.QueryRow(ctx,
		`INSERT INTO course_faqs (course_id, org_id, question, answer, source_message_id, created_by, position)
		 VALUES ($1, $2, $3, $4, $5, $6,
		   COALESCE((SELECT MAX(position)+1 FROM course_faqs WHERE course_id = $1 AND org_id = $2), 0))
		 RETURNING id, course_id, org_id, question, answer, ai_generated, source_message_id, position, created_at, updated_at`,
		courseID, orgID, question, answer, msgID, createdBy,
	).Scan(&faq.ID, &faq.CourseID, &faq.OrgID, &faq.Question, &faq.Answer,
		&faq.AIGenerated, &faq.SourceMessageID, &faq.Position, &faq.CreatedAt, &faq.UpdatedAt)
	if err != nil {
		return CourseFAQ{}, fmt.Errorf("messaging: promote to faq: %w", err)
	}
	return faq, nil
}

func (r *Repo) ListFAQs(ctx context.Context, orgID, courseID string) ([]CourseFAQ, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, course_id, org_id, question, answer, ai_generated, source_message_id, position, created_at, updated_at
		 FROM course_faqs
		 WHERE course_id = $1 AND org_id = $2
		 ORDER BY position`, courseID, orgID)
	if err != nil {
		return nil, fmt.Errorf("messaging: list faqs: %w", err)
	}
	defer rows.Close()
	out := []CourseFAQ{}
	for rows.Next() {
		var f CourseFAQ
		if err := rows.Scan(&f.ID, &f.CourseID, &f.OrgID, &f.Question, &f.Answer,
			&f.AIGenerated, &f.SourceMessageID, &f.Position, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, fmt.Errorf("messaging: scan faq: %w", err)
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (r *Repo) CreateFAQ(ctx context.Context, orgID, courseID, createdBy, question, answer string) (CourseFAQ, error) {
	var faq CourseFAQ
	err := r.pool.QueryRow(ctx,
		`INSERT INTO course_faqs (course_id, org_id, question, answer, created_by, position)
		 VALUES ($1, $2, $3, $4, $5,
		   COALESCE((SELECT MAX(position)+1 FROM course_faqs WHERE course_id = $1 AND org_id = $2), 0))
		 RETURNING id, course_id, org_id, question, answer, ai_generated, source_message_id, position, created_at, updated_at`,
		courseID, orgID, question, answer, createdBy,
	).Scan(&faq.ID, &faq.CourseID, &faq.OrgID, &faq.Question, &faq.Answer,
		&faq.AIGenerated, &faq.SourceMessageID, &faq.Position, &faq.CreatedAt, &faq.UpdatedAt)
	if err != nil {
		return CourseFAQ{}, fmt.Errorf("messaging: create faq: %w", err)
	}
	return faq, nil
}

func (r *Repo) UpdateFAQ(ctx context.Context, orgID, faqID string, question, answer *string) (CourseFAQ, error) {
	var faq CourseFAQ
	err := r.pool.QueryRow(ctx,
		`UPDATE course_faqs
		 SET question   = COALESCE($1, question),
		     answer     = COALESCE($2, answer),
		     updated_at = now()
		 WHERE id = $3 AND org_id = $4
		 RETURNING id, course_id, org_id, question, answer, ai_generated, source_message_id, position, created_at, updated_at`,
		question, answer, faqID, orgID,
	).Scan(&faq.ID, &faq.CourseID, &faq.OrgID, &faq.Question, &faq.Answer,
		&faq.AIGenerated, &faq.SourceMessageID, &faq.Position, &faq.CreatedAt, &faq.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return CourseFAQ{}, ErrNotFound
		}
		return CourseFAQ{}, fmt.Errorf("messaging: update faq: %w", err)
	}
	return faq, nil
}

func (r *Repo) DeleteFAQ(ctx context.Context, orgID, faqID string) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM course_faqs WHERE id = $1 AND org_id = $2`, faqID, orgID)
	if err != nil {
		return fmt.Errorf("messaging: delete faq: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) ReorderFAQs(ctx context.Context, orgID, courseID string, faqIDs []string) error {
	if len(faqIDs) == 0 {
		return nil
	}
	positions := make([]int, len(faqIDs))
	for i := range positions {
		positions[i] = i
	}
	return r.tx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`UPDATE course_faqs cf
			 SET position   = u.pos,
			     updated_at = now()
			 FROM unnest($1::uuid[], $2::int[]) AS u(id, pos)
			 WHERE cf.id = u.id AND cf.course_id = $3 AND cf.org_id = $4`,
			faqIDs, positions, courseID, orgID)
		if err != nil {
			return fmt.Errorf("messaging: reorder faqs: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return nil
	})
}

func (r *Repo) SimilarFAQs(ctx context.Context, orgID, courseID, question string, threshold float64, limit int) ([]SimilarFAQ, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, question, answer, similarity(question, $3) AS sim
		 FROM course_faqs
		 WHERE org_id = $1 AND course_id = $2 AND similarity(question, $3) > $4
		 ORDER BY sim DESC
		 LIMIT $5`,
		orgID, courseID, question, threshold, limit)
	if err != nil {
		return nil, fmt.Errorf("messaging: similar faqs: %w", err)
	}
	defer rows.Close()

	out := []SimilarFAQ{}
	for rows.Next() {
		var f SimilarFAQ
		if err := rows.Scan(&f.ID, &f.Question, &f.Answer, &f.Similarity); err != nil {
			return nil, fmt.Errorf("messaging: similar faqs: %w", err)
		}
		out = append(out, f)
	}
	if rows.Err() != nil {
		return nil, fmt.Errorf("messaging: similar faqs: %w", rows.Err())
	}
	return out, nil
}

func (r *Repo) MuteSender(ctx context.Context, orgID, actorID, msgID string, hours int) error {
	return r.tx(ctx, func(tx pgx.Tx) error {
		var groupID, senderID string
		err := tx.QueryRow(ctx,
			`SELECT m.group_id::text, m.sender_id::text FROM group_messages m JOIN groups g ON g.id = m.group_id AND g.org_id = $2
			 WHERE m.id = $1`, msgID, orgID).Scan(&groupID, &senderID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("messaging: mute lookup: %w", err)
		}
		if senderID == actorID {
			return ErrForbidden
		}
		action := "group_member.muted"
		if hours == 0 {
			action = "group_member.unmuted"
			_, err = tx.Exec(ctx, `DELETE FROM group_mutes WHERE group_id = $1 AND user_id = $2`, groupID, senderID)
		} else {
			_, err = tx.Exec(ctx,
				`INSERT INTO group_mutes (group_id, user_id, muted_until, muted_by) VALUES ($1, $2, now() + make_interval(hours => $3), $4)
				 ON CONFLICT (group_id, user_id) DO UPDATE SET muted_until = EXCLUDED.muted_until, muted_by = EXCLUDED.muted_by`,
				groupID, senderID, hours, actorID)
		}
		if err != nil {
			return fmt.Errorf("messaging: save mute: %w", err)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO audit_logs (org_id, actor_user_id, action, target_type, target_id, after_state)
			 VALUES ($1, $2, $3, 'user', $4, jsonb_build_object('group_id', $5::text, 'hours', $6::int))`,
			orgID, actorID, action, senderID, groupID, hours); err != nil {
			return fmt.Errorf("messaging: audit mute: %w", err)
		}
		return nil
	})
}
