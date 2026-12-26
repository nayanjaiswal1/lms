UPDATE public.roles SET description = v.new
  FROM (VALUES
    ('member', 'Standard learner — courses, practice, tools', 'Standard learner: courses, practice and tools'),
    ('tenant_admin', 'Full organisation administration', 'Runs the whole organization'),
    ('org_owner', 'Organisation owner — security settings on top of tenant_admin', 'Everything a tenant admin can do, plus security settings'),
    ('support_agent', 'Support ticket queue — view, reply, triage, and get notified', 'Reads, answers and sorts support tickets')
  ) AS v(name, old, new)
 WHERE roles.is_system AND roles.name = v.name AND roles.description = v.old;
