package groups

// Subtree SQL lives here so every module scopes by the same definition of
// "this group and everything below it". Adjacency list + recursive CTE.
// ponytail: fine for hundreds of nodes per org (depth <= 4, single-row moves);
// past ~10k nodes per org authz p95 grows, then switch to a trigger-maintained
// path uuid[] column with a GIN index.

// SubtreeCTE is the body of a recursive CTE named name that lists the ids of
// the group rootParam (a placeholder such as "$1") and all its descendants.
// Use as: "WITH RECURSIVE " + SubtreeCTE("sub", "$1") + " SELECT ...".
func SubtreeCTE(name, rootParam string) string {
	return name + `(id) AS (
		SELECT id FROM groups WHERE id = ` + rootParam + `
		UNION
		SELECT c.id FROM groups c JOIN ` + name + ` s ON c.parent_id = s.id
	)`
}

// AncestorsCTE is the body of a recursive CTE named name that lists the ids of
// the group leafParam and all its ancestors.
func AncestorsCTE(name, leafParam string) string {
	return name + `(id, parent_id) AS (
		SELECT id, parent_id FROM groups WHERE id = ` + leafParam + `
		UNION
		SELECT p.id, p.parent_id FROM groups p JOIN ` + name + ` a ON p.id = a.parent_id
	)`
}

// MentoredSubtreeSQL selects the ids (as text) of every group a user mentors
// plus all their descendants. $1 = org id, $2 = user id. Single source for
// every mentor predicate.
const MentoredSubtreeSQL = `WITH RECURSIVE m(id) AS (
		SELECT g.id FROM groups g
		JOIN group_members gm ON gm.group_id = g.id AND gm.user_id = $2 AND gm.role = 'mentor'
		WHERE g.org_id = $1
		UNION
		SELECT c.id FROM groups c JOIN m ON c.parent_id = m.id
	)
	SELECT id::text FROM m`

// SubtreeStudentsSQL selects the user ids (as text) of the students in the
// subtree rooted at $1; a student of any descendant counts.
var SubtreeStudentsSQL = `WITH RECURSIVE ` + SubtreeCTE("sub", "$1") + `
	SELECT DISTINCT gm.user_id::text FROM group_members gm
	JOIN sub ON gm.group_id = sub.id WHERE gm.role = 'student'`
