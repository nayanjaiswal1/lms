-- Wiki and Workspaces are invite-only for learners: the member role no longer
-- carries content.wiki / projects.view. A project member or invitee still gets
-- both surfaces via /api/me/permissions (authz.handler_me) and the wiki front gate.
DELETE FROM role_permissions
 WHERE role_id = (SELECT id FROM roles WHERE name = 'member' AND org_id IS NULL)
   AND permission_id IN (SELECT id FROM permissions WHERE code IN ('content.wiki', 'projects.view'));
