ALTER TABLE public.org_members
    ADD COLUMN active_role_id uuid REFERENCES public.roles(id) ON DELETE SET NULL;

CREATE VIEW public.acting_permissions AS
SELECT ep.user_id, ep.org_id, ep.code
FROM public.effective_permissions ep
JOIN public.org_members om ON om.org_id = ep.org_id AND om.user_id = ep.user_id
WHERE om.active_role_id IS NULL
   OR NOT EXISTS (
        SELECT 1 FROM public.org_feature_flags f
        WHERE f.org_id = om.org_id AND f.feature_key = 'role_switch' AND f.enabled)
   OR NOT EXISTS (
        SELECT 1 FROM public.user_roles ur
        JOIN public.roles r ON r.id = ur.role_id AND r.is_active
        WHERE ur.user_id = om.user_id AND ur.org_id = om.org_id AND ur.role_id = om.active_role_id)
   OR EXISTS (
        SELECT 1 FROM public.role_permissions rp
        JOIN public.permissions p ON p.id = rp.permission_id
        WHERE rp.role_id = om.active_role_id AND p.code = ep.code);
