package groups

func SubtreeCTE(name, rootParam string) string {
	return name + `(id) AS (
		SELECT id FROM groups WHERE id = ` + rootParam + `
		UNION
		SELECT c.id FROM groups c JOIN ` + name + ` s ON c.parent_id = s.id
	)`
}

func AncestorsCTE(name, leafParam string) string {
	return name + `(id, parent_id) AS (
		SELECT id, parent_id FROM groups WHERE id = ` + leafParam + `
		UNION
		SELECT p.id, p.parent_id FROM groups p JOIN ` + name + ` a ON p.id = a.parent_id
	)`
}

const MentoredSubtreeSQL = `WITH RECURSIVE m(id) AS (
		SELECT g.id FROM groups g
		JOIN group_members gm ON gm.group_id = g.id AND gm.user_id = $2 AND gm.role = 'mentor'
		WHERE g.org_id = $1
		UNION
		SELECT c.id FROM groups c JOIN m ON c.parent_id = m.id
	)
	SELECT id::text FROM m`

var SubtreeStudentsSQL = `WITH RECURSIVE ` + SubtreeCTE("sub", "$1") + `
	SELECT DISTINCT gm.user_id::text FROM group_members gm
	JOIN sub ON gm.group_id = sub.id WHERE gm.role = 'student'`
