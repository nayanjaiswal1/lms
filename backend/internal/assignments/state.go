package assignments

import (
	"github.com/mindforge/backend/internal/groups"
	"github.com/mindforge/backend/internal/topics"
)

const (
	StateNotStarted = "not_started"
	StateInProgress = "in_progress"
	StateCompleted  = "completed"
)

var progressJoin = `
	LEFT JOIN LATERAL (
		SELECT count(cm.id) AS total,
		       count(cm.id) FILTER (WHERE mp.status = 'completed') AS done,
		       count(cm.id) FILTER (WHERE mp.status IS NOT NULL AND mp.status <> 'not_started') AS touched
		FROM course_modules cm
		LEFT JOIN module_progress mp ON mp.module_id = cm.id AND mp.user_id = l.user_id
		WHERE l.content_type = 'course' AND cm.course_id = l.content_id AND cm.deleted_at IS NULL
	) cp ON true
	LEFT JOIN LATERAL (
		SELECT count(si.id) AS total,
		       count(si.id) FILTER (WHERE ` + topics.DoneSQL("ut") + `) AS done
		FROM path_items si
		LEFT JOIN user_topics ut ON ut.topic_key = si.topic_key AND ut.user_id = l.user_id
		WHERE l.content_type = 'path' AND si.path_id = l.content_id
	) pp ON true`

const (
	totalExpr = `CASE WHEN l.content_type = 'course' THEN cp.total ELSE pp.total END`
	doneExpr  = `CASE WHEN l.content_type = 'course' THEN cp.done ELSE pp.done END`
	stateExpr = `CASE
		WHEN ` + totalExpr + ` > 0 AND ` + doneExpr + ` = ` + totalExpr + ` THEN 'completed'
		WHEN CASE WHEN l.content_type = 'course' THEN cp.touched ELSE pp.done END > 0 THEN 'in_progress'
		ELSE 'not_started' END`
)

func recipientsCTE(pred string) string {
	return `gtree(root_id, id) AS (
		SELECT g.id, g.id FROM groups g
		JOIN content_assignments ca ON ca.assignee_type = 'group' AND ca.assignee_id = g.id AND ca.org_id = g.org_id
		WHERE ` + pred + `
		UNION
		SELECT t.root_id, c.id FROM groups c JOIN gtree t ON c.parent_id = t.id
	), recips AS (
		SELECT ca.id AS assignment_id, ca.org_id, ca.content_type, ca.content_id, ca.due_at,
		       ca.remind_days_before, ca.assignee_id AS user_id
		FROM content_assignments ca
		WHERE ca.assignee_type = 'user' AND ` + pred + `
		UNION
		SELECT ca.id, ca.org_id, ca.content_type, ca.content_id, ca.due_at,
		       ca.remind_days_before, gm.user_id
		FROM content_assignments ca
		JOIN gtree t ON t.root_id = ca.assignee_id
		JOIN group_members gm ON gm.group_id = t.id AND gm.role = '` + groups.RoleStudent + `'
		WHERE ca.assignee_type = 'group' AND ` + pred + `
	), prog AS (
		SELECT l.assignment_id, l.org_id, l.content_type, l.content_id, l.due_at, l.remind_days_before,
		       l.user_id, ` + totalExpr + ` AS total, ` + doneExpr + ` AS done, ` + stateExpr + ` AS state
		FROM recips l
		JOIN org_members om ON om.org_id = l.org_id AND om.user_id = l.user_id AND om.status = 'active'
		` + progressJoin + `
	)`
}
